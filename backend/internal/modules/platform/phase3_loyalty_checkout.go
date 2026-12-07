// phase3_loyalty_checkout.go registers Phase 3 loyalty/checkout routes and handles customer loyalty & challenges.
package platform

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

func (h *Handler) RegisterPhase3LoyaltyRoutes(r chi.Router, authMw func(http.Handler) http.Handler) {
	r.Group(func(p chi.Router) {
		p.Use(authMw)
		p.Get("/overview", h.GetLoyaltyOverview)
		p.Put("/family-pool", h.ToggleFamilyLoyaltyPool)
		p.Post("/challenges/{id}/progress", h.CheckInChallengeProgress)
		p.Post("/challenges/{id}/claim", h.ClaimChallengeReward)
	})
}

func (h *Handler) RegisterPhase3OrderRoutes(r chi.Router, authMw, optMw func(http.Handler) http.Handler) {
	r.With(optMw).Post("/coupons/best", h.FindBestCoupon)
	r.With(optMw).Post("/multi-checkout", h.MultiMerchantCheckout)

	r.Group(func(p chi.Router) {
		p.Use(authMw)
		p.Get("/{id}/quick-edit-status", h.GetQuickEditStatus)
		p.Patch("/{id}/quick-edit", h.QuickEditOrder)
	})
}

func (h *Handler) RegisterPhase3AdminLoyaltyRoutes(p chi.Router) {
	p.Get("/loyalty/stats", h.AdminLoyaltyStats)

	p.Get("/loyalty/tiers", h.AdminListLoyaltyTiers)
	p.Post("/loyalty/tiers", h.AdminUpsertLoyaltyTier)
	p.Put("/loyalty/tiers/{id}", h.AdminUpsertLoyaltyTier)
	p.Delete("/loyalty/tiers/{id}", h.AdminDeleteLoyaltyTier)

	p.Get("/loyalty/challenges", h.AdminListChallenges)
	p.Post("/loyalty/challenges", h.AdminUpsertChallenge)
	p.Put("/loyalty/challenges/{id}", h.AdminUpsertChallenge)
	p.Patch("/loyalty/challenges/{id}/toggle", h.AdminToggleChallenge)
	p.Delete("/loyalty/challenges/{id}", h.AdminDeleteChallenge)

	p.Get("/loyalty/accounts", h.AdminListLoyaltyAccounts)
	p.Post("/loyalty/accounts/{user_id}/adjust", h.AdminAdjustLoyaltyPoints)
	p.Get("/loyalty/transactions", h.AdminListLoyaltyTransactions)
}

func ensureLoyaltyAccountTx(tx *gorm.DB, userID uuid.UUID) (accountID uuid.UUID, availablePts, lifetimePts int, familyPooled bool, tierName string, multiplier float64, err error) {
	var acct struct {
		ID              uuid.UUID
		AvailablePoints int
		LifetimePoints  int
		FamilyPooled    bool
	}
	_ = tx.Raw(`
		SELECT id, COALESCE(available_points, 0) AS available_points,
		       COALESCE(lifetime_points, 0) AS lifetime_points,
		       COALESCE(family_pooled, false) AS family_pooled
		FROM loyalty_accounts WHERE user_id = ? LIMIT 1`, userID,
	).Scan(&acct)
	if acct.ID == uuid.Nil {
		acct.ID = uuid.New()
		if insErr := tx.Exec(`
			INSERT INTO loyalty_accounts (id, user_id, total_points, available_points, lifetime_points, family_pooled)
			VALUES (?, ?, 0, 0, 0, false)
			ON CONFLICT (user_id) DO NOTHING`, acct.ID, userID,
		).Error; insErr != nil {
			return uuid.Nil, 0, 0, false, "Bronze", 1.0, insErr
		}
		_ = tx.Raw(`
			SELECT id, COALESCE(available_points, 0) AS available_points,
			       COALESCE(lifetime_points, 0) AS lifetime_points,
			       COALESCE(family_pooled, false) AS family_pooled
			FROM loyalty_accounts WHERE user_id = ? LIMIT 1`, userID,
		).Scan(&acct)
	}

	var matchedTier struct {
		ID         uuid.UUID
		Name       string
		Multiplier float64
	}
	_ = tx.Raw(`
		SELECT id, name, COALESCE(multiplier, 1.0)::float8 AS multiplier
		FROM loyalty_tiers
		WHERE min_points <= ?
		ORDER BY min_points DESC LIMIT 1`, acct.LifetimePoints,
	).Scan(&matchedTier)
	if matchedTier.ID != uuid.Nil {
		_ = tx.Exec(`UPDATE loyalty_accounts SET tier_id = ? WHERE id = ? AND (tier_id IS DISTINCT FROM ?)`, matchedTier.ID, acct.ID, matchedTier.ID).Error
		return acct.ID, acct.AvailablePoints, acct.LifetimePoints, acct.FamilyPooled, matchedTier.Name, matchedTier.Multiplier, nil
	}
	return acct.ID, acct.AvailablePoints, acct.LifetimePoints, acct.FamilyPooled, "Bronze", 1.0, nil
}

func awardOrderLoyaltyTx(tx *gorm.DB, userID uuid.UUID, totalBDT float64, refType string, refID uuid.UUID, note string) error {
	if userID == uuid.Nil || totalBDT < 10 {
		return nil
	}
	acctID, avail, _, _, _, mult, err := ensureLoyaltyAccountTx(tx, userID)
	if err != nil || acctID == uuid.Nil {
		return err
	}
	basePts := int(math.Floor(totalBDT / 20.0)) // 1 pt per à§³20 * tier multiplier
	if basePts < 1 {
		basePts = 1
	}
	pts := int(math.Round(float64(basePts) * math.Max(1.0, mult)))
	newAvail := avail + pts
	if err := tx.Exec(`
		UPDATE loyalty_accounts
		SET total_points = total_points + ?, available_points = ?, lifetime_points = lifetime_points + ?, updated_at = now()
		WHERE id = ?`, pts, newAvail, pts, acctID,
	).Error; err != nil {
		return err
	}
	if err := tx.Exec(`
		INSERT INTO loyalty_transactions (id, account_id, type, points, balance_after, reference_type, reference_id, description, created_at)
		VALUES (gen_random_uuid(), ?, 'earn', ?, ?, ?, ?, ?, now())`,
		acctID, pts, newAvail, refType, refID, note,
	).Error; err != nil {
		return err
	}
	_, _, _, _, _, _, err = ensureLoyaltyAccountTx(tx, userID)
	return err
}

func advanceChallengesTx(tx *gorm.DB, userID uuid.UUID, actions []string, delta int) error {
	if userID == uuid.Nil || len(actions) == 0 || delta <= 0 {
		return nil
	}
	var active []struct {
		ID          uuid.UUID
		TargetValue int
	}
	if err := tx.Raw(`
		SELECT id, COALESCE(target_value, 1) AS target_value
		FROM gamification_challenges
		WHERE is_active = true
		  AND (ends_at IS NULL OR ends_at > now())
		  AND LOWER(COALESCE(target_action, 'orders')) IN ?`, actions,
	).Scan(&active).Error; err != nil {
		return err
	}
	for _, ch := range active {
		initVal := delta
		if initVal > ch.TargetValue {
			initVal = ch.TargetValue
		}
		initCompleted := initVal >= ch.TargetValue
		if err := tx.Exec(`
			INSERT INTO user_challenge_progress (id, user_id, challenge_id, current_value, is_completed, reward_claimed)
			VALUES (gen_random_uuid(), ?, ?, ?, ?, false)
			ON CONFLICT (user_id, challenge_id) DO UPDATE
			SET current_value = LEAST(user_challenge_progress.current_value + ?, ?),
			    is_completed = (LEAST(user_challenge_progress.current_value + ?, ?) >= ?),
			    completed_at = CASE WHEN LEAST(user_challenge_progress.current_value + ?, ?) >= ? AND user_challenge_progress.completed_at IS NULL THEN now() ELSE user_challenge_progress.completed_at END,
			    updated_at = now()`,
			userID, ch.ID, initVal, initCompleted,
			delta, ch.TargetValue,
			delta, ch.TargetValue, ch.TargetValue,
			delta, ch.TargetValue, ch.TargetValue,
		).Error; err != nil {
			return err
		}
	}
	return nil
}

// â”€â”€ 1. Loyalty Overview, Challenges Claim & Family Pooling â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€

func (h *Handler) GetLoyaltyOverview(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	acctID, avail, lifetime, famPooled, tierName, mult, err := ensureLoyaltyAccountTx(h.db.WithContext(r.Context()), uid)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	var tiers []struct {
		ID         uuid.UUID       `json:"id"`
		Name       string          `json:"name"`
		NameBn     *string         `json:"name_bn"`
		MinPoints  int             `json:"min_points"`
		Multiplier float64         `json:"multiplier"`
		Benefits   json.RawMessage `json:"benefits"`
		SortOrder  int             `json:"sort_order"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT id, name, name_bn, min_points, COALESCE(multiplier, 1.0)::float8 AS multiplier, benefits, COALESCE(sort_order, 0) AS sort_order
		FROM loyalty_tiers ORDER BY min_points ASC`,
	).Scan(&tiers)

	var nextTierName string
	var nextTierMin int
	var prevTierMin int
	for _, t := range tiers {
		if t.MinPoints <= lifetime {
			prevTierMin = t.MinPoints
		} else if nextTierName == "" {
			nextTierName = t.Name
			nextTierMin = t.MinPoints
		}
	}
	tierProgress := 100
	if nextTierName != "" && nextTierMin > prevTierMin {
		tierProgress = int(math.Min(100, math.Max(0, float64(lifetime-prevTierMin)*100.0/float64(nextTierMin-prevTierMin))))
	}

	var challenges []struct {
		ID            uuid.UUID  `json:"id"`
		Title         string     `json:"title"`
		TitleBn       *string    `json:"title_bn"`
		Description   *string    `json:"description"`
		Type          string     `json:"type"`
		TargetAction  string     `json:"target_action"`
		TargetValue   int        `json:"target_value"`
		RewardPoints  int        `json:"reward_points"`
		CurrentValue  int        `json:"current_value"`
		IsCompleted   bool       `json:"is_completed"`
		RewardClaimed bool       `json:"reward_claimed"`
		EndsAt        *time.Time `json:"ends_at"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT gc.id, COALESCE(gc.title, 'Mission') AS title, gc.title_bn, gc.description,
		       COALESCE(gc.type, 'weekly') AS type, COALESCE(gc.target_action, 'orders') AS target_action,
		       COALESCE(gc.target_value, 1) AS target_value, COALESCE(gc.reward_points, 50) AS reward_points,
		       COALESCE(ucp.current_value, 0) AS current_value,
		       COALESCE(ucp.is_completed, false) AS is_completed,
		       COALESCE(ucp.reward_claimed, false) AS reward_claimed,
		       gc.ends_at
		FROM gamification_challenges gc
		LEFT JOIN user_challenge_progress ucp ON ucp.challenge_id = gc.id AND ucp.user_id = ?
		WHERE gc.is_active = true AND (gc.ends_at IS NULL OR gc.ends_at > now())
		ORDER BY gc.created_at DESC`, uid,
	).Scan(&challenges)

	// Family Point Pool lookup across family_accounts + approved family_members
	var famRow struct {
		ID   uuid.UUID
		Name string
	}
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT fa.id, fa.name
		FROM family_accounts fa
		LEFT JOIN family_members fm ON fm.family_id = fa.id
		WHERE fa.owner_id = ? OR fm.user_id = ?
		ORDER BY (fa.owner_id = ?) DESC LIMIT 1`, uid, uid, uid,
	).Scan(&famRow)

	var famPoolMembers []struct {
		UserID          uuid.UUID `json:"user_id"`
		FullName        string    `json:"full_name"`
		AvailablePoints int       `json:"available_points"`
		FamilyPooled    bool      `json:"family_pooled"`
	}
	famPoolTotal := 0
	if famRow.ID != uuid.Nil {
		_ = h.db.WithContext(r.Context()).Raw(`
			SELECT u.id AS user_id, COALESCE(u.full_name, 'Member') AS full_name,
			       COALESCE(la.available_points, 0) AS available_points,
			       COALESCE(la.family_pooled, false) AS family_pooled
			FROM users u
			LEFT JOIN loyalty_accounts la ON la.user_id = u.id
			WHERE u.id = (SELECT owner_id FROM family_accounts WHERE id = ?)
			   OR u.id IN (SELECT user_id FROM family_members WHERE family_id = ? AND is_approved = true)
			ORDER BY available_points DESC`, famRow.ID, famRow.ID,
		).Scan(&famPoolMembers)
		for _, m := range famPoolMembers {
			if m.FamilyPooled || m.UserID == uid {
				famPoolTotal += m.AvailablePoints
			}
		}
	}

	response.Success(w, http.StatusOK, "Loyalty overview", map[string]interface{}{
		"account_id":               acctID,
		"available_points":         avail,
		"lifetime_points":          lifetime,
		"tier_name":                tierName,
		"tier_multiplier":          mult,
		"next_tier_name":           nextTierName,
		"next_tier_min_points":     nextTierMin,
		"tier_progress_percent":    tierProgress,
		"family_pooled":            famPooled,
		"has_family":               famRow.ID != uuid.Nil,
		"family_name":              famRow.Name,
		"family_pool_total_points": famPoolTotal,
		"family_pool_members":      famPoolMembers,
		"tiers":                    tiers,
		"challenges":               challenges,
	})
}

func (h *Handler) ToggleFamilyLoyaltyPool(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var req struct {
		Enabled bool `json:"enabled"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	acctID, _, _, _, _, _, err := ensureLoyaltyAccountTx(h.db.WithContext(r.Context()), uid)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	_ = h.db.WithContext(r.Context()).Exec(`UPDATE loyalty_accounts SET family_pooled = ?, updated_at = now() WHERE id = ?`, req.Enabled, acctID).Error
	response.Success(w, http.StatusOK, "Family point pooling updated", map[string]bool{"family_pooled": req.Enabled})
}

func (h *Handler) CheckInChallengeProgress(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	chID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid challenge ID")
		return
	}
	txErr := h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		var ch struct {
			ID           uuid.UUID
			TargetAction string
			TargetValue  int
			IsActive     bool
			EndsAt       *time.Time
		}
		if err := tx.Raw(`
			SELECT id, LOWER(COALESCE(target_action, 'orders')) AS target_action,
			       COALESCE(target_value, 1) AS target_value,
			       COALESCE(is_active, false) AS is_active,
			       ends_at
			FROM gamification_challenges WHERE id = ? LIMIT 1`, chID,
		).Scan(&ch).Error; err != nil || ch.ID == uuid.Nil || !ch.IsActive {
			return fmt.Errorf("à¦šà§à¦¯à¦¾à¦²à§‡à¦žà§à¦œà¦Ÿà¦¿ à¦¸à¦•à§à¦°à¦¿à§Ÿ à¦¨à§‡à¦‡")
		}
		if ch.EndsAt != nil && ch.EndsAt.Before(time.Now().UTC()) {
			return fmt.Errorf("à¦à¦‡ à¦šà§à¦¯à¦¾à¦²à§‡à¦žà§à¦œà§‡à¦° à¦®à§‡à§Ÿà¦¾à¦¦ à¦¶à§‡à¦· à¦¹à§Ÿà§‡ à¦—à§‡à¦›à§‡")
		}
		if ch.TargetAction != "daily_checkin" {
			return fmt.Errorf("à¦à¦‡ à¦šà§à¦¯à¦¾à¦²à§‡à¦žà§à¦œà¦Ÿà¦¿ à¦®à§à¦¯à¦¾à¦¨à§à§Ÿà¦¾à¦² à¦šà§‡à¦•-à¦‡à¦¨ à¦¸à¦®à¦°à§à¦¥à¦¨ à¦•à¦°à§‡ à¦¨à¦¾")
		}

		// Guard against multiple check-ins on the same UTC day
		var existing struct {
			ID          uuid.UUID
			IsCompleted bool
			SameDay     bool
		}
		_ = tx.Raw(`
			SELECT id, COALESCE(is_completed, false) AS is_completed,
			       (DATE(updated_at AT TIME ZONE 'UTC') = CURRENT_DATE AND current_value > 0) AS same_day
			FROM user_challenge_progress
			WHERE user_id = ? AND challenge_id = ? LIMIT 1`, uid, ch.ID,
		).Scan(&existing)
		if existing.ID != uuid.Nil {
			if existing.IsCompleted {
				return fmt.Errorf("à¦à¦‡ à¦šà§à¦¯à¦¾à¦²à§‡à¦žà§à¦œà¦Ÿà¦¿ à¦‡à¦¤à¦¿à¦®à¦§à§à¦¯à§‡ à¦¸à¦®à§à¦ªà¦¨à§à¦¨ à¦¹à§Ÿà§‡à¦›à§‡")
			}
			if existing.SameDay {
				return fmt.Errorf("à¦†à¦œà¦•à§‡à¦° à¦šà§‡à¦•-à¦‡à¦¨ à¦‡à¦¤à¦¿à¦®à¦§à§à¦¯à§‡ à¦¸à¦®à§à¦ªà¦¨à§à¦¨ à¦¹à§Ÿà§‡à¦›à§‡, à¦†à¦—à¦¾à¦®à§€à¦•à¦¾à¦² à¦†à¦¬à¦¾à¦° à¦šà§‡à¦·à§à¦Ÿà¦¾ à¦•à¦°à§à¦¨")
			}
		}

		return tx.Exec(`
			INSERT INTO user_challenge_progress (id, user_id, challenge_id, current_value, is_completed, reward_claimed)
			VALUES (gen_random_uuid(), ?, ?, 1, (1 >= ?), false)
			ON CONFLICT (user_id, challenge_id) DO UPDATE
			SET current_value = LEAST(user_challenge_progress.current_value + 1, ?),
			    is_completed = (LEAST(user_challenge_progress.current_value + 1, ?) >= ?),
			    completed_at = CASE WHEN LEAST(user_challenge_progress.current_value + 1, ?) >= ? AND user_challenge_progress.completed_at IS NULL THEN now() ELSE user_challenge_progress.completed_at END,
			    updated_at = now()`,
			uid, ch.ID, ch.TargetValue,
			ch.TargetValue, ch.TargetValue, ch.TargetValue,
			ch.TargetValue, ch.TargetValue,
		).Error
	})
	if txErr != nil {
		if strings.HasPrefix(txErr.Error(), "ALLERGEN_GUARD_BLOCKED:") {
			response.Error(w, http.StatusConflict, strings.TrimSpace(strings.TrimPrefix(txErr.Error(), "ALLERGEN_GUARD_BLOCKED:")))
			return
		}
		response.Error(w, http.StatusBadRequest, txErr.Error())
		return
	}
	response.Success(w, http.StatusOK, "Mission progress updated", nil)
}

func (h *Handler) ClaimChallengeReward(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	chID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid challenge ID")
		return
	}
	var rewardPts int
	txErr := h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		var row struct {
			ProgressID    uuid.UUID
			Title         string
			TargetValue   int
			RewardPoints  int
			CurrentValue  int
			IsCompleted   bool
			RewardClaimed bool
		}
		if err := tx.Raw(`
			SELECT ucp.id AS progress_id, COALESCE(gc.title, 'Challenge') AS title,
			       COALESCE(gc.target_value, 1) AS target_value,
			       COALESCE(gc.reward_points, 0) AS reward_points,
			       COALESCE(ucp.current_value, 0) AS current_value,
			       COALESCE(ucp.is_completed, false) AS is_completed,
			       COALESCE(ucp.reward_claimed, false) AS reward_claimed
			FROM gamification_challenges gc
			JOIN user_challenge_progress ucp ON ucp.challenge_id = gc.id AND ucp.user_id = ?
			WHERE gc.id = ? FOR UPDATE`, uid, chID,
		).Scan(&row).Error; err != nil || row.ProgressID == uuid.Nil {
			return fmt.Errorf("à¦šà§à¦¯à¦¾à¦²à§‡à¦žà§à¦œ à¦ªà§à¦°à¦—à§à¦°à§‡à¦¸ à¦ªà¦¾à¦“à§Ÿà¦¾ à¦¯à¦¾à§Ÿà¦¨à¦¿")
		}
		if row.RewardClaimed {
			return fmt.Errorf("à¦à¦‡ à¦®à¦¿à¦¶à¦¨à§‡à¦° à¦°à¦¿à¦“à§Ÿà¦¾à¦°à§à¦¡ à¦‡à¦¤à¦¿à¦®à¦§à§à¦¯à§‡ à¦•à§à¦²à§‡à¦‡à¦® à¦•à¦°à¦¾ à¦¹à§Ÿà§‡à¦›à§‡")
		}
		if !row.IsCompleted && row.CurrentValue < row.TargetValue {
			return fmt.Errorf("à¦°à¦¿à¦“à§Ÿà¦¾à¦°à§à¦¡ à¦ªà§‡à¦¤à§‡ à¦†à¦—à§‡ à¦®à¦¿à¦¶à¦¨à¦Ÿà¦¿ (%d/%d) à¦¸à¦®à§à¦ªà§‚à¦°à§à¦£ à¦•à¦°à§à¦¨", row.CurrentValue, row.TargetValue)
		}

		acctID, avail, _, _, _, _, err := ensureLoyaltyAccountTx(tx, uid)
		if err != nil {
			return err
		}
		newAvail := avail + row.RewardPoints
		if err := tx.Exec(`UPDATE user_challenge_progress SET reward_claimed = true, is_completed = true, completed_at = COALESCE(completed_at, now()), updated_at = now() WHERE id = ?`, row.ProgressID).Error; err != nil {
			return err
		}
		if err := tx.Exec(`
			UPDATE loyalty_accounts
			SET total_points = total_points + ?, available_points = ?, lifetime_points = lifetime_points + ?, updated_at = now()
			WHERE id = ?`, row.RewardPoints, newAvail, row.RewardPoints, acctID,
		).Error; err != nil {
			return err
		}
		if err := tx.Exec(`
			INSERT INTO loyalty_transactions (id, account_id, type, points, balance_after, reference_type, reference_id, description, created_at)
			VALUES (gen_random_uuid(), ?, 'bonus', ?, ?, 'challenge', ?, ?, now())`,
			acctID, row.RewardPoints, newAvail, chID, fmt.Sprintf("Challenge Reward: %s", row.Title),
		).Error; err != nil {
			return err
		}
		_, _, _, _, _, _, _ = ensureLoyaltyAccountTx(tx, uid)
		rewardPts = row.RewardPoints
		return nil
	})
	if txErr != nil {
		if strings.HasPrefix(txErr.Error(), "ALLERGEN_GUARD_BLOCKED:") {
			response.Error(w, http.StatusConflict, strings.TrimSpace(strings.TrimPrefix(txErr.Error(), "ALLERGEN_GUARD_BLOCKED:")))
			return
		}
		response.Error(w, http.StatusBadRequest, txErr.Error())
		return
	}
	response.Success(w, http.StatusOK, fmt.Sprintf("+%d à¦ªà§Ÿà§‡à¦¨à§à¦Ÿ à¦°à¦¿à¦“à§Ÿà¦¾à¦°à§à¦¡ à¦•à§à¦²à§‡à¦‡à¦® à¦¹à§Ÿà§‡à¦›à§‡!", rewardPts), map[string]int{"reward_points": rewardPts})
}

// â”€â”€ Admin Loyalty Analytics, Tiers, Challenges, Members & Ledger â”€â”€â”€â”€
