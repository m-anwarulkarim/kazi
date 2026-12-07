package platform

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/modules/auth"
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
	basePts := int(math.Floor(totalBDT / 20.0)) // 1 pt per ৳20 * tier multiplier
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

// ── 1. Loyalty Overview, Challenges Claim & Family Pooling ──────────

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
			return fmt.Errorf("চ্যালেঞ্জটি সক্রিয় নেই")
		}
		if ch.EndsAt != nil && ch.EndsAt.Before(time.Now().UTC()) {
			return fmt.Errorf("এই চ্যালেঞ্জের মেয়াদ শেষ হয়ে গেছে")
		}
		if ch.TargetAction != "daily_checkin" {
			return fmt.Errorf("এই চ্যালেঞ্জটি ম্যানুয়াল চেক-ইন সমর্থন করে না")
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
				return fmt.Errorf("এই চ্যালেঞ্জটি ইতিমধ্যে সম্পন্ন হয়েছে")
			}
			if existing.SameDay {
				return fmt.Errorf("আজকের চেক-ইন ইতিমধ্যে সম্পন্ন হয়েছে, আগামীকাল আবার চেষ্টা করুন")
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
			return fmt.Errorf("চ্যালেঞ্জ প্রগ্রেস পাওয়া যায়নি")
		}
		if row.RewardClaimed {
			return fmt.Errorf("এই মিশনের রিওয়ার্ড ইতিমধ্যে ক্লেইম করা হয়েছে")
		}
		if !row.IsCompleted && row.CurrentValue < row.TargetValue {
			return fmt.Errorf("রিওয়ার্ড পেতে আগে মিশনটি (%d/%d) সম্পূর্ণ করুন", row.CurrentValue, row.TargetValue)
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
	response.Success(w, http.StatusOK, fmt.Sprintf("+%d পয়েন্ট রিওয়ার্ড ক্লেইম হয়েছে!", rewardPts), map[string]int{"reward_points": rewardPts})
}

// ── Admin Loyalty Analytics, Tiers, Challenges, Members & Ledger ────

func (h *Handler) AdminLoyaltyStats(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var stats struct {
		TotalMembers        int64 `json:"total_members"`
		ActiveMembers       int64 `json:"active_members"`
		FamilyPooledMembers int64 `json:"family_pooled_members"`
		AvailablePointsSum  int64 `json:"available_points_sum"`
		LifetimePointsSum   int64 `json:"lifetime_points_sum"`
		TotalTiers          int64 `json:"total_tiers"`
		TotalChallenges     int64 `json:"total_challenges"`
		ActiveChallenges    int64 `json:"active_challenges"`
		TotalCompletions    int64 `json:"total_completions"`
		TotalRewardsClaimed int64 `json:"total_rewards_claimed"`
		PointsIssued30d     int64 `json:"points_issued_30d"`
		PointsRedeemed30d   int64 `json:"points_redeemed_30d"`
	}

	_ = h.db.WithContext(ctx).Raw(`
		SELECT
			(SELECT COUNT(*) FROM loyalty_accounts) AS total_members,
			(SELECT COUNT(*) FROM loyalty_accounts WHERE lifetime_points > 0) AS active_members,
			(SELECT COUNT(*) FROM loyalty_accounts WHERE COALESCE(family_pooled, false) = true) AS family_pooled_members,
			(SELECT COALESCE(SUM(available_points), 0) FROM loyalty_accounts) AS available_points_sum,
			(SELECT COALESCE(SUM(lifetime_points), 0) FROM loyalty_accounts) AS lifetime_points_sum,
			(SELECT COUNT(*) FROM loyalty_tiers) AS total_tiers,
			(SELECT COUNT(*) FROM gamification_challenges) AS total_challenges,
			(SELECT COUNT(*) FROM gamification_challenges WHERE COALESCE(is_active, false) = true AND (ends_at IS NULL OR ends_at > now())) AS active_challenges,
			(SELECT COUNT(*) FROM user_challenge_progress WHERE is_completed = true) AS total_completions,
			(SELECT COUNT(*) FROM user_challenge_progress WHERE reward_claimed = true) AS total_rewards_claimed,
			(SELECT COALESCE(SUM(CASE WHEN points > 0 THEN points ELSE 0 END), 0) FROM loyalty_transactions WHERE created_at >= now() - interval '30 days') AS points_issued_30d,
			(SELECT COALESCE(SUM(CASE WHEN points < 0 THEN -points ELSE 0 END), 0) FROM loyalty_transactions WHERE created_at >= now() - interval '30 days') AS points_redeemed_30d
	`).Scan(&stats)

	response.Success(w, http.StatusOK, "Loyalty overview stats", stats)
}

func (h *Handler) AdminListLoyaltyTiers(w http.ResponseWriter, r *http.Request) {
	var rows []struct {
		ID          uuid.UUID       `json:"id"`
		Name        string          `json:"name"`
		NameBn      *string         `json:"name_bn"`
		MinPoints   int             `json:"min_points"`
		Multiplier  float64         `json:"multiplier"`
		Benefits    json.RawMessage `json:"benefits"`
		SortOrder   int             `json:"sort_order"`
		MemberCount int64           `json:"member_count"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT lt.id, lt.name, lt.name_bn, lt.min_points,
		       COALESCE(lt.multiplier, 1.0)::float8 AS multiplier,
		       COALESCE(lt.benefits, '[]'::jsonb) AS benefits,
		       COALESCE(lt.sort_order, 0) AS sort_order,
		       COUNT(la.id) AS member_count
		FROM loyalty_tiers lt
		LEFT JOIN loyalty_accounts la ON la.tier_id = lt.id
		GROUP BY lt.id
		ORDER BY lt.min_points ASC, lt.sort_order ASC`,
	).Scan(&rows)
	if rows == nil {
		rows = []struct {
			ID          uuid.UUID       `json:"id"`
			Name        string          `json:"name"`
			NameBn      *string         `json:"name_bn"`
			MinPoints   int             `json:"min_points"`
			Multiplier  float64         `json:"multiplier"`
			Benefits    json.RawMessage `json:"benefits"`
			SortOrder   int             `json:"sort_order"`
			MemberCount int64           `json:"member_count"`
		}{}
	}
	response.Success(w, http.StatusOK, "Loyalty tiers", rows)
}

func (h *Handler) AdminUpsertLoyaltyTier(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name       string   `json:"name"`
		NameBn     string   `json:"name_bn"`
		MinPoints  int      `json:"min_points"`
		Multiplier float64  `json:"multiplier"`
		Benefits   []string `json:"benefits"`
		SortOrder  int      `json:"sort_order"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Name) == "" {
		response.Error(w, http.StatusBadRequest, "Tier name is required")
		return
	}
	cleanName := strings.TrimSpace(req.Name)
	cleanNameBn := strings.TrimSpace(req.NameBn)
	if len(cleanName) > 50 {
		response.Error(w, http.StatusBadRequest, "Tier name must be 50 characters or less")
		return
	}
	if req.MinPoints < 0 {
		response.Error(w, http.StatusBadRequest, "Minimum points cannot be negative")
		return
	}
	if req.Multiplier < 1.0 {
		req.Multiplier = 1.0
	}
	if req.Multiplier > 9.9 {
		response.Error(w, http.StatusBadRequest, "Multiplier must be between 1.0 and 9.9")
		return
	}
	req.Multiplier = math.Round(req.Multiplier*10) / 10

	cleanBenefits := make([]string, 0, len(req.Benefits))
	for _, b := range req.Benefits {
		if trimmed := strings.TrimSpace(b); trimmed != "" {
			cleanBenefits = append(cleanBenefits, trimmed)
		}
	}
	benJSON, _ := json.Marshal(cleanBenefits)

	if rawID := chi.URLParam(r, "id"); rawID != "" {
		tid, err := uuid.Parse(rawID)
		if err != nil {
			response.Error(w, http.StatusBadRequest, "Invalid tier ID")
			return
		}
		var dupCount int64
		_ = h.db.WithContext(r.Context()).Raw(`SELECT COUNT(*) FROM loyalty_tiers WHERE LOWER(name) = LOWER(?) AND id <> ?`, cleanName, tid).Scan(&dupCount)
		if dupCount > 0 {
			response.Error(w, http.StatusConflict, "Another tier with this name already exists")
			return
		}
		res := h.db.WithContext(r.Context()).Exec(`
			UPDATE loyalty_tiers
			SET name = ?, name_bn = NULLIF(?, ''), min_points = ?, multiplier = ?, benefits = ?::jsonb, sort_order = ?, updated_at = now()
			WHERE id = ?`,
			cleanName, cleanNameBn, req.MinPoints, req.Multiplier, string(benJSON), req.SortOrder, tid,
		)
		if res.Error != nil {
			response.Error(w, http.StatusInternalServerError, res.Error.Error())
			return
		}
		if res.RowsAffected == 0 {
			response.Error(w, http.StatusNotFound, "Tier not found")
			return
		}
		h.writeAudit(r, "update_loyalty_tier", "loyalty_tiers", tid.String(), req)
		response.Success(w, http.StatusOK, "Tier updated", map[string]interface{}{"id": tid})
		return
	}

	var dupCount int64
	_ = h.db.WithContext(r.Context()).Raw(`SELECT COUNT(*) FROM loyalty_tiers WHERE LOWER(name) = LOWER(?)`, cleanName).Scan(&dupCount)
	if dupCount > 0 {
		response.Error(w, http.StatusConflict, "A tier with this name already exists")
		return
	}

	tid := uuid.New()
	if err := h.db.WithContext(r.Context()).Exec(`
		INSERT INTO loyalty_tiers (id, name, name_bn, min_points, multiplier, benefits, sort_order, updated_at)
		VALUES (?, ?, NULLIF(?, ''), ?, ?, ?::jsonb, ?, now())`,
		tid, cleanName, cleanNameBn, req.MinPoints, req.Multiplier, string(benJSON), req.SortOrder,
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	h.writeAudit(r, "create_loyalty_tier", "loyalty_tiers", tid.String(), req)
	response.Success(w, http.StatusCreated, "Tier created", map[string]interface{}{"id": tid})
}

func (h *Handler) AdminDeleteLoyaltyTier(w http.ResponseWriter, r *http.Request) {
	tid, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid tier ID")
		return
	}
	var deletedName string
	txErr := h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		if err := tx.Raw(`SELECT name FROM loyalty_tiers WHERE id = ? LIMIT 1`, tid).Scan(&deletedName).Error; err != nil || deletedName == "" {
			return gorm.ErrRecordNotFound
		}
		if err := tx.Exec(`UPDATE loyalty_accounts SET tier_id = NULL WHERE tier_id = ?`, tid).Error; err != nil {
			return err
		}
		res := tx.Exec(`DELETE FROM loyalty_tiers WHERE id = ?`, tid)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		// Reassign any unlinked accounts to their best eligible remaining tier
		return tx.Exec(`
			UPDATE loyalty_accounts la
			SET tier_id = (
				SELECT lt.id FROM loyalty_tiers lt
				WHERE lt.min_points <= COALESCE(la.lifetime_points, 0)
				ORDER BY lt.min_points DESC LIMIT 1
			), updated_at = now()
			WHERE la.tier_id IS NULL`).Error
	})
	if txErr != nil {
		if txErr == gorm.ErrRecordNotFound {
			response.Error(w, http.StatusNotFound, "Tier not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, txErr.Error())
		return
	}
	h.writeAudit(r, "delete_loyalty_tier", "loyalty_tiers", tid.String(), map[string]interface{}{"name": deletedName})
	response.Success(w, http.StatusOK, "Tier deleted", nil)
}

func (h *Handler) AdminListChallenges(w http.ResponseWriter, r *http.Request) {
	var rows []struct {
		ID                uuid.UUID  `json:"id"`
		Title             string     `json:"title"`
		TitleBn           *string    `json:"title_bn"`
		Description       *string    `json:"description"`
		Type              string     `json:"type"`
		TargetAction      string     `json:"target_action"`
		TargetValue       int        `json:"target_value"`
		RewardPoints      int        `json:"reward_points"`
		IsActive          bool       `json:"is_active"`
		StartsAt          *time.Time `json:"starts_at"`
		EndsAt            *time.Time `json:"ends_at"`
		CreatedAt         time.Time  `json:"created_at"`
		ParticipantsCount int64      `json:"participants_count"`
		CompletedCount    int64      `json:"completed_count"`
		ClaimedCount      int64      `json:"claimed_count"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT gc.id, COALESCE(gc.title, '') AS title, gc.title_bn, gc.description,
		       COALESCE(gc.type, 'weekly') AS type, COALESCE(gc.target_action, 'orders') AS target_action,
		       COALESCE(gc.target_value, 1) AS target_value, COALESCE(gc.reward_points, 50) AS reward_points,
		       COALESCE(gc.is_active, true) AS is_active, gc.starts_at, gc.ends_at, gc.created_at,
		       COUNT(ucp.id) AS participants_count,
		       COUNT(ucp.id) FILTER (WHERE ucp.is_completed = true) AS completed_count,
		       COUNT(ucp.id) FILTER (WHERE ucp.reward_claimed = true) AS claimed_count
		FROM gamification_challenges gc
		LEFT JOIN user_challenge_progress ucp ON ucp.challenge_id = gc.id
		GROUP BY gc.id
		ORDER BY gc.created_at DESC LIMIT 100`,
	).Scan(&rows)
	if rows == nil {
		rows = []struct {
			ID                uuid.UUID  `json:"id"`
			Title             string     `json:"title"`
			TitleBn           *string    `json:"title_bn"`
			Description       *string    `json:"description"`
			Type              string     `json:"type"`
			TargetAction      string     `json:"target_action"`
			TargetValue       int        `json:"target_value"`
			RewardPoints      int        `json:"reward_points"`
			IsActive          bool       `json:"is_active"`
			StartsAt          *time.Time `json:"starts_at"`
			EndsAt            *time.Time `json:"ends_at"`
			CreatedAt         time.Time  `json:"created_at"`
			ParticipantsCount int64      `json:"participants_count"`
			CompletedCount    int64      `json:"completed_count"`
			ClaimedCount      int64      `json:"claimed_count"`
		}{}
	}
	response.Success(w, http.StatusOK, "Gamification challenges", rows)
}

func parseOptionalTimestamp(raw string) (*time.Time, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, nil
	}
	layouts := []string{
		time.RFC3339,
		"2006-01-02T15:04",
		"2006-01-02",
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, trimmed); err == nil {
			if layout == "2006-01-02" {
				// End of day UTC for date-only input
				t = t.Add(23*time.Hour + 59*time.Minute + 59*time.Second)
			}
			utc := t.UTC()
			return &utc, nil
		}
	}
	return nil, fmt.Errorf("invalid date format")
}

func (h *Handler) AdminUpsertChallenge(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Title        string `json:"title"`
		TitleBn      string `json:"title_bn"`
		Description  string `json:"description"`
		Type         string `json:"type"`          // daily | weekly | monthly | milestone | streak
		TargetAction string `json:"target_action"` // orders | daily_checkin | referral | review
		TargetValue  int    `json:"target_value"`
		RewardPoints int    `json:"reward_points"`
		IsActive     *bool  `json:"is_active"`
		StartsAt     string `json:"starts_at"`
		EndsAt       string `json:"ends_at"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Title) == "" {
		response.Error(w, http.StatusBadRequest, "Challenge title is required")
		return
	}
	cType := strings.ToLower(strings.TrimSpace(req.Type))
	switch cType {
	case "daily", "weekly", "monthly", "milestone", "streak":
	default:
		cType = "weekly"
	}
	act := strings.ToLower(strings.TrimSpace(req.TargetAction))
	switch act {
	case "orders", "daily_checkin", "referral", "review":
	default:
		act = "orders"
	}
	if req.TargetValue < 1 {
		req.TargetValue = 1
	}
	if req.RewardPoints < 1 {
		req.RewardPoints = 50
	}
	active := true
	if req.IsActive != nil {
		active = *req.IsActive
	}
	endsAt, err := parseOptionalTimestamp(req.EndsAt)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid ends_at date format")
		return
	}
	startsAt, err := parseOptionalTimestamp(req.StartsAt)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid starts_at date format")
		return
	}
	if startsAt != nil && endsAt != nil && endsAt.Before(*startsAt) {
		response.Error(w, http.StatusBadRequest, "End date must be after start date")
		return
	}

	if rawID := chi.URLParam(r, "id"); rawID != "" {
		cid, err := uuid.Parse(rawID)
		if err != nil {
			response.Error(w, http.StatusBadRequest, "Invalid challenge ID")
			return
		}
		res := h.db.WithContext(r.Context()).Exec(`
			UPDATE gamification_challenges
			SET title = ?, title_bn = NULLIF(?, ''), description = NULLIF(?, ''),
			    type = ?, target_action = ?, target_value = ?, reward_points = ?,
			    is_active = ?, starts_at = COALESCE(?, starts_at), ends_at = ?, updated_at = now()
			WHERE id = ?`,
			strings.TrimSpace(req.Title), strings.TrimSpace(req.TitleBn), strings.TrimSpace(req.Description),
			cType, act, req.TargetValue, req.RewardPoints, active, startsAt, endsAt, cid,
		)
		if res.Error != nil {
			response.Error(w, http.StatusInternalServerError, res.Error.Error())
			return
		}
		if res.RowsAffected == 0 {
			response.Error(w, http.StatusNotFound, "Challenge not found")
			return
		}
		h.writeAudit(r, "update_challenge", "gamification_challenges", cid.String(), req)
		response.Success(w, http.StatusOK, "Challenge updated", map[string]interface{}{"id": cid})
		return
	}

	nowUTC := time.Now().UTC()
	if startsAt == nil {
		startsAt = &nowUTC
	}
	if endsAt == nil {
		defaultEnd := nowUTC.Add(30 * 24 * time.Hour)
		endsAt = &defaultEnd
	}

	cid := uuid.New()
	if err := h.db.WithContext(r.Context()).Exec(`
		INSERT INTO gamification_challenges
			(id, title, title_bn, description, type, target_action, target_value, reward_points, reward_type, starts_at, ends_at, is_active, updated_at)
		VALUES (?, ?, NULLIF(?, ''), NULLIF(?, ''), ?, ?, ?, ?, 'points', ?, ?, ?, now())`,
		cid, strings.TrimSpace(req.Title), strings.TrimSpace(req.TitleBn), strings.TrimSpace(req.Description),
		cType, act, req.TargetValue, req.RewardPoints, startsAt, endsAt, active,
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	h.writeAudit(r, "create_challenge", "gamification_challenges", cid.String(), req)
	response.Success(w, http.StatusCreated, "Challenge created", map[string]interface{}{"id": cid})
}

func (h *Handler) AdminToggleChallenge(w http.ResponseWriter, r *http.Request) {
	cid, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid challenge ID")
		return
	}
	var updated struct {
		ID       uuid.UUID `json:"id"`
		IsActive bool      `json:"is_active"`
	}
	err = h.db.WithContext(r.Context()).Raw(`
		UPDATE gamification_challenges
		SET is_active = NOT COALESCE(is_active, false), updated_at = now()
		WHERE id = ?
		RETURNING id, is_active`, cid,
	).Scan(&updated).Error
	if err != nil || updated.ID == uuid.Nil {
		response.Error(w, http.StatusNotFound, "Challenge not found")
		return
	}
	h.writeAudit(r, "toggle_challenge", "gamification_challenges", cid.String(), map[string]interface{}{"is_active": updated.IsActive})
	response.Success(w, http.StatusOK, "Challenge status updated", updated)
}

func (h *Handler) AdminDeleteChallenge(w http.ResponseWriter, r *http.Request) {
	cid, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid challenge ID")
		return
	}
	var title string
	_ = h.db.WithContext(r.Context()).Raw(`SELECT COALESCE(title, '') FROM gamification_challenges WHERE id = ? LIMIT 1`, cid).Scan(&title)
	res := h.db.WithContext(r.Context()).Exec(`DELETE FROM gamification_challenges WHERE id = ?`, cid)
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Challenge not found")
		return
	}
	h.writeAudit(r, "delete_challenge", "gamification_challenges", cid.String(), map[string]interface{}{"title": title})
	response.Success(w, http.StatusOK, "Challenge deleted", nil)
}

func (h *Handler) AdminListLoyaltyAccounts(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	tierIDStr := strings.TrimSpace(r.URL.Query().Get("tier_id"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 100 {
		limit = 25
	}
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if offset < 0 {
		offset = 0
	}

	where := []string{"1=1"}
	args := []interface{}{}
	if q != "" {
		like := "%" + q + "%"
		where = append(where, "(COALESCE(u.full_name, '') ILIKE ? OR COALESCE(u.phone, '') ILIKE ? OR COALESCE(u.email, '') ILIKE ?)")
		args = append(args, like, like, like)
	}
	if tierIDStr != "" && tierIDStr != "all" {
		if tid, err := uuid.Parse(tierIDStr); err == nil {
			where = append(where, "la.tier_id = ?")
			args = append(args, tid)
		}
	}
	whereSQL := strings.Join(where, " AND ")

	var total int64
	_ = h.db.WithContext(ctx).Raw(`
		SELECT COUNT(*)
		FROM loyalty_accounts la
		JOIN users u ON u.id = la.user_id
		WHERE `+whereSQL, args...,
	).Scan(&total)

	type accountRow struct {
		AccountID       uuid.UUID  `json:"account_id"`
		UserID          uuid.UUID  `json:"user_id"`
		FullName        string     `json:"full_name"`
		Phone           *string    `json:"phone"`
		Email           *string    `json:"email"`
		TierID          *uuid.UUID `json:"tier_id"`
		TierName        string     `json:"tier_name"`
		TierNameBn      *string    `json:"tier_name_bn"`
		AvailablePoints int        `json:"available_points"`
		LifetimePoints  int        `json:"lifetime_points"`
		FamilyPooled    bool       `json:"family_pooled"`
		UpdatedAt       time.Time  `json:"updated_at"`
	}
	rows := []accountRow{}
	queryArgs := append(append([]interface{}{}, args...), limit, offset)
	_ = h.db.WithContext(ctx).Raw(`
		SELECT la.id AS account_id, la.user_id,
		       COALESCE(u.full_name, 'Unnamed User') AS full_name,
		       u.phone, u.email, la.tier_id,
		       COALESCE(lt.name, 'Bronze') AS tier_name,
		       lt.name_bn AS tier_name_bn,
		       COALESCE(la.available_points, 0) AS available_points,
		       COALESCE(la.lifetime_points, 0) AS lifetime_points,
		       COALESCE(la.family_pooled, false) AS family_pooled,
		       la.updated_at
		FROM loyalty_accounts la
		JOIN users u ON u.id = la.user_id
		LEFT JOIN loyalty_tiers lt ON lt.id = la.tier_id
		WHERE `+whereSQL+`
		ORDER BY la.available_points DESC, la.updated_at DESC
		LIMIT ? OFFSET ?`, queryArgs...,
	).Scan(&rows)

	response.Success(w, http.StatusOK, "Loyalty accounts", map[string]interface{}{
		"accounts": rows,
		"total":    total,
		"limit":    limit,
		"offset":   offset,
	})
}

func (h *Handler) AdminAdjustLoyaltyPoints(w http.ResponseWriter, r *http.Request) {
	targetUserID, err := uuid.Parse(chi.URLParam(r, "user_id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid user ID")
		return
	}
	var req struct {
		Points int    `json:"points"` // positive to credit, negative to debit
		Reason string `json:"reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	if req.Points == 0 {
		response.Error(w, http.StatusBadRequest, "Points delta must be non-zero")
		return
	}
	if req.Points > 1000000 || req.Points < -1000000 {
		response.Error(w, http.StatusBadRequest, "Points adjustment out of allowed range")
		return
	}
	reason := strings.TrimSpace(req.Reason)
	if reason == "" {
		response.Error(w, http.StatusBadRequest, "Adjustment reason is required")
		return
	}

	adminID := middleware.GetUserID(r)
	var newAvail int
	var newLifetime int
	var newTier string

	txErr := h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		acctID, avail, lifetime, _, _, _, err := ensureLoyaltyAccountTx(tx, targetUserID)
		if err != nil {
			return err
		}
		if avail+req.Points < 0 {
			return fmt.Errorf("অপর্যাপ্ত পয়েন্ট ব্যালেন্স (বর্তমান ব্যালেন্স: %d)", avail)
		}
		newAvail = avail + req.Points
		lifetimeDelta := 0
		if req.Points > 0 {
			lifetimeDelta = req.Points
		}
		newLifetime = lifetime + lifetimeDelta

		if err := tx.Exec(`
			UPDATE loyalty_accounts
			SET total_points = GREATEST(0, total_points + ?),
			    available_points = ?,
			    lifetime_points = lifetime_points + ?,
			    updated_at = now()
			WHERE id = ?`, req.Points, newAvail, lifetimeDelta, acctID,
		).Error; err != nil {
			return err
		}
		if err := tx.Exec(`
			INSERT INTO loyalty_transactions (id, account_id, type, points, balance_after, reference_type, reference_id, description, created_at)
			VALUES (gen_random_uuid(), ?, 'adjustment', ?, ?, 'admin_adjust', ?, ?, now())`,
			acctID, req.Points, newAvail, adminID, fmt.Sprintf("Admin Adjustment: %s", reason),
		).Error; err != nil {
			return err
		}
		_, _, _, _, tierName, _, err := ensureLoyaltyAccountTx(tx, targetUserID)
		if err != nil {
			return err
		}
		newTier = tierName
		return nil
	})
	if txErr != nil {
		response.Error(w, http.StatusBadRequest, txErr.Error())
		return
	}

	h.writeAudit(r, "adjust_loyalty_points", "loyalty_accounts", targetUserID.String(), map[string]interface{}{
		"points":        req.Points,
		"reason":        reason,
		"balance_after": newAvail,
		"tier_name":     newTier,
	})
	response.Success(w, http.StatusOK, "Points adjusted successfully", map[string]interface{}{
		"available_points": newAvail,
		"lifetime_points":  newLifetime,
		"tier_name":        newTier,
	})
}

func (h *Handler) AdminListLoyaltyTransactions(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	txType := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("type")))
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 100 {
		limit = 30
	}
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if offset < 0 {
		offset = 0
	}

	where := []string{"1=1"}
	args := []interface{}{}
	if txType != "" && txType != "all" {
		where = append(where, "lt.type = ?")
		args = append(args, txType)
	}
	if q != "" {
		like := "%" + q + "%"
		where = append(where, "(COALESCE(u.full_name, '') ILIKE ? OR COALESCE(u.phone, '') ILIKE ? OR COALESCE(lt.description, '') ILIKE ?)")
		args = append(args, like, like, like)
	}
	whereSQL := strings.Join(where, " AND ")

	var total int64
	_ = h.db.WithContext(ctx).Raw(`
		SELECT COUNT(*)
		FROM loyalty_transactions lt
		JOIN loyalty_accounts la ON la.id = lt.account_id
		JOIN users u ON u.id = la.user_id
		WHERE `+whereSQL, args...,
	).Scan(&total)

	type txRow struct {
		ID            uuid.UUID `json:"id"`
		AccountID     uuid.UUID `json:"account_id"`
		UserID        uuid.UUID `json:"user_id"`
		FullName      string    `json:"full_name"`
		Phone         *string   `json:"phone"`
		Type          string    `json:"type"`
		Points        int       `json:"points"`
		BalanceAfter  int       `json:"balance_after"`
		ReferenceType *string   `json:"reference_type"`
		Description   *string   `json:"description"`
		CreatedAt     time.Time `json:"created_at"`
	}
	rows := []txRow{}
	queryArgs := append(append([]interface{}{}, args...), limit, offset)
	_ = h.db.WithContext(ctx).Raw(`
		SELECT lt.id, lt.account_id, la.user_id,
		       COALESCE(u.full_name, 'Unnamed User') AS full_name,
		       u.phone, COALESCE(lt.type, 'earn') AS type,
		       lt.points, lt.balance_after, lt.reference_type, lt.description, lt.created_at
		FROM loyalty_transactions lt
		JOIN loyalty_accounts la ON la.id = lt.account_id
		JOIN users u ON u.id = la.user_id
		WHERE `+whereSQL+`
		ORDER BY lt.created_at DESC
		LIMIT ? OFFSET ?`, queryArgs...,
	).Scan(&rows)

	response.Success(w, http.StatusOK, "Loyalty transactions", map[string]interface{}{
		"transactions": rows,
		"total":        total,
		"limit":        limit,
		"offset":       offset,
	})
}

// ── 2. Auto-Savings Best Coupon Finder ──────────────────────────────

func (h *Handler) FindBestCoupon(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var req struct {
		Subtotal    float64  `json:"subtotal"`
		DeliveryFee float64  `json:"delivery_fee"`
		MerchantIDs []string `json:"merchant_ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Subtotal <= 0 {
		response.Error(w, http.StatusBadRequest, "Valid subtotal required")
		return
	}
	subtotalPaisa := int64(math.Round(req.Subtotal * 100))
	deliveryPaisa := int64(math.Round(math.Max(0, req.DeliveryFee) * 100))

	var rows []struct {
		ID             uuid.UUID
		Code           string
		Title          string
		TitleBn        *string
		Type           string
		Value          int64
		MaxDiscount    *int64
		MinOrderAmount *int64
		MaxUsesTotal   *int
		MaxUsesPerUser *int
		UsedCount      int
	}
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT id, code, title, title_bn, COALESCE(type, 'fixed') AS type, value,
		       max_discount, min_order_amount, max_uses_total, max_uses_per_user, COALESCE(used_count, 0) AS used_count
		FROM coupons
		WHERE COALESCE(is_active, true) = true
		  AND starts_at <= now()
		  AND expires_at >= now()`).Scan(&rows)

	type candidate struct {
		ID         uuid.UUID `json:"id"`
		Code       string    `json:"code"`
		Title      string    `json:"title"`
		TitleBn    *string   `json:"title_bn,omitempty"`
		Type       string    `json:"type"`
		SavingsBDT float64   `json:"savings_bdt"`
	}
	eligible := make([]candidate, 0)
	for _, c := range rows {
		if c.MaxUsesTotal != nil && c.UsedCount >= *c.MaxUsesTotal {
			continue
		}
		if c.MinOrderAmount != nil && subtotalPaisa < *c.MinOrderAmount {
			continue
		}
		if uid != uuid.Nil && c.MaxUsesPerUser != nil && *c.MaxUsesPerUser > 0 {
			var myUses int64
			_ = h.db.WithContext(r.Context()).Raw(`SELECT COUNT(*) FROM coupon_usages WHERE coupon_id = ? AND user_id = ?`, c.ID, uid).Scan(&myUses)
			if int(myUses) >= *c.MaxUsesPerUser {
				continue
			}
		}

		var savPaisa int64
		switch c.Type {
		case "percentage":
			// Support both basis-point values (e.g. 1500 = 15%) and legacy plain percent (e.g. 15 = 15%).
			if c.Value > 100 {
				savPaisa = (subtotalPaisa * c.Value) / 10000
			} else {
				savPaisa = (subtotalPaisa * c.Value) / 100
			}
			if c.MaxDiscount != nil && *c.MaxDiscount > 0 && savPaisa > *c.MaxDiscount {
				savPaisa = *c.MaxDiscount
			}
		case "fixed":
			savPaisa = minInt64(subtotalPaisa, c.Value)
		case "free_delivery":
			savPaisa = deliveryPaisa
		}
		if savPaisa <= 0 {
			continue
		}
		eligible = append(eligible, candidate{
			ID:         c.ID,
			Code:       c.Code,
			Title:      c.Title,
			TitleBn:    c.TitleBn,
			Type:       c.Type,
			SavingsBDT: math.Round(float64(savPaisa)) / 100.0,
		})
	}
	sort.Slice(eligible, func(i, j int) bool {
		return eligible[i].SavingsBDT > eligible[j].SavingsBDT
	})
	var best interface{}
	bestSavings := 0.0
	if len(eligible) > 0 {
		best = eligible[0]
		bestSavings = eligible[0].SavingsBDT
	}
	response.Success(w, http.StatusOK, "Best coupon computed", map[string]interface{}{
		"best_coupon":      best,
		"savings_bdt":      bestSavings,
		"eligible_coupons": eligible,
	})
}

// ── 3. Multi-Merchant Unified Checkout ──────────────────────────────

func nextOrderCode() string {
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	return fmt.Sprintf("KZ-%s-%s", time.Now().Format("0102"), strings.ToUpper(hex.EncodeToString(b)))
}

func (h *Handler) MultiMerchantCheckout(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var req struct {
		Merchants []struct {
			MerchantID      string  `json:"merchant_id"`
			OrderType       string  `json:"order_type"` // delivery | pickup | dine_in
			DeliveryFeeBDT  float64 `json:"delivery_fee_bdt"`
			TipBDT          float64 `json:"tip_bdt"`
			DeliveryNote    string  `json:"delivery_note"`
			TableNumber     string  `json:"table_number"`
			CurbsideVehicle string  `json:"curbside_vehicle"`
			Items           []struct {
				ProductID string `json:"product_id"`
				Quantity  int    `json:"quantity"`
			} `json:"items"`
		} `json:"merchants"`
		DeliveryAddress string  `json:"delivery_address"`
		DeliveryLat     float64 `json:"delivery_lat"`
		DeliveryLng     float64 `json:"delivery_lng"`
		PaymentMethod   string  `json:"payment_method"` // cod | wallet | bkash | nagad | card | stripe | apple_pay | google_pay
		CouponCode      string  `json:"coupon_code"`
		CustomerName    string  `json:"customer_name"`
		CustomerPhone   string  `json:"customer_phone"`
		CustomerEmail   string  `json:"customer_email"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.Merchants) == 0 {
		response.Error(w, http.StatusBadRequest, "At least one merchant basket is required")
		return
	}
	payMethod := strings.ToLower(strings.TrimSpace(req.PaymentMethod))
	switch payMethod {
	case "wallet", "bkash", "nagad", "card", "bnpl", "stripe", "apple_pay", "google_pay":
	default:
		payMethod = "cod"
	}

	var authResp *auth.AuthResponse
	if uid == uuid.Nil {
		if payMethod == "wallet" {
			response.Error(w, http.StatusUnauthorized, "Authentication required for wallet payment")
			return
		}
		cleanPhone := strings.TrimSpace(req.CustomerPhone)
		if cleanPhone == "" {
			response.Error(w, http.StatusBadRequest, "Phone number is required for guest checkout")
			return
		}
		cleanName := strings.TrimSpace(req.CustomerName)
		if cleanName == "" {
			cleanName = "Guest Customer"
		}
		if h.authService == nil {
			response.Error(w, http.StatusUnauthorized, "Authentication required to place order")
			return
		}
		visitorIP := r.Header.Get("X-Forwarded-For")
		if visitorIP == "" {
			visitorIP = r.RemoteAddr
		}
		guestUser, aResp, gErr := h.authService.GetOrCreateGuestUser(r.Context(), cleanPhone, cleanName, r.UserAgent(), visitorIP)
		if gErr != nil {
			response.Error(w, http.StatusBadRequest, "Could not create guest account: "+gErr.Error())
			return
		}
		uid = guestUser.ID
		authResp = aResp
	}

	groupID := uuid.New()
	type createdOrderSummary struct {
		ID           uuid.UUID `json:"id"`
		OrderNumber  string    `json:"order_number"`
		MerchantID   uuid.UUID `json:"merchant_id"`
		MerchantName string    `json:"merchant_name"`
		TotalBDT     float64   `json:"total_bdt"`
		Status       string    `json:"status"`
	}
	created := make([]createdOrderSummary, 0, len(req.Merchants))
	var grandTotalPaisa int64

	txErr := h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		type builtItem struct {
			ProductID   uuid.UUID
			ProductName string
			Quantity    int
			UnitPaisa   int64
			TotalPaisa  int64
		}
		type builtMerchantOrder struct {
			MerchantID      uuid.UUID
			MerchantName    string
			CountryCode     string
			Currency        string
			OrderType       string
			SubtotalPaisa   int64
			DeliveryPaisa   int64
			TipPaisa        int64
			DiscountPaisa   int64
			TotalPaisa      int64
			DeliveryNote    string
			TableNumber     string
			CurbsideVehicle string
			Items           []builtItem
		}

		ordersToBuild := make([]builtMerchantOrder, 0, len(req.Merchants))
		allProductIDs := make([]uuid.UUID, 0, 8)
		var combinedSubPaisa int64

		for _, mReq := range req.Merchants {
			mid, err := uuid.Parse(strings.TrimSpace(mReq.MerchantID))
			if err != nil || len(mReq.Items) == 0 {
				return fmt.Errorf("অবৈধ মার্চেন্ট অথবা খালি আইটেম তালিকা")
			}
			var mRow struct {
				ID           uuid.UUID
				BusinessName string
				CountryCode  string
				Currency     string
			}
			if err := tx.Raw(`
				SELECT m.id, COALESCE(m.business_name, 'Store') AS business_name,
				       COALESCE(c.code, 'BD') AS country_code, COALESCE(c.currency, 'BDT') AS currency
				FROM merchants m
				LEFT JOIN countries c ON c.id = m.country_id
				WHERE m.id = ? LIMIT 1`, mid).Scan(&mRow).Error; err != nil || mRow.ID == uuid.Nil {
				return fmt.Errorf("মার্চেন্ট খুঁজে পাওয়া যায়নি")
			}

			oType := strings.ToLower(strings.TrimSpace(mReq.OrderType))
			if oType != "pickup" && oType != "dine_in" {
				oType = "delivery"
			}
			if oType == "delivery" && strings.TrimSpace(req.DeliveryAddress) == "" {
				return fmt.Errorf("ডেলিভারি ঠিকানা আবশ্যক")
			}

			var subPaisa int64
			items := make([]builtItem, 0, len(mReq.Items))
			for _, it := range mReq.Items {
				pid, err := uuid.Parse(strings.TrimSpace(it.ProductID))
				if err != nil || it.Quantity <= 0 {
					return fmt.Errorf("অবৈধ প্রোডাক্ট বা পরিমাণ")
				}
				var pRow struct {
					ID          uuid.UUID
					Name        string
					Price       int64
					IsAvailable bool
				}
				if err := tx.Raw(`
					SELECT id, name, price, COALESCE(is_available, true) AS is_available
					FROM products WHERE id = ? AND merchant_id = ? LIMIT 1`, pid, mid,
				).Scan(&pRow).Error; err != nil || pRow.ID == uuid.Nil {
					return fmt.Errorf("প্রোডাক্ট %s এই দোকানে পাওয়া যায়নি", it.ProductID)
				}
				if !pRow.IsAvailable {
					return fmt.Errorf("%s বর্তমানে স্টকে নেই", pRow.Name)
				}
				lineTotal := pRow.Price * int64(it.Quantity)
				subPaisa += lineTotal
				items = append(items, builtItem{
					ProductID:   pRow.ID,
					ProductName: pRow.Name,
					Quantity:    it.Quantity,
					UnitPaisa:   pRow.Price,
					TotalPaisa:  lineTotal,
				})
				allProductIDs = append(allProductIDs, pRow.ID)
			}

			delPaisa := int64(math.Round(math.Max(0, mReq.DeliveryFeeBDT) * 100))
			if oType != "delivery" {
				delPaisa = 0
			}
			tipPaisa := int64(math.Round(math.Max(0, mReq.TipBDT) * 100))
			combinedSubPaisa += subPaisa

			ordersToBuild = append(ordersToBuild, builtMerchantOrder{
				MerchantID:      mid,
				MerchantName:    mRow.BusinessName,
				CountryCode:     mRow.CountryCode,
				Currency:        mRow.Currency,
				OrderType:       oType,
				SubtotalPaisa:   subPaisa,
				DeliveryPaisa:   delPaisa,
				TipPaisa:        tipPaisa,
				DeliveryNote:    strings.TrimSpace(mReq.DeliveryNote),
				TableNumber:     strings.TrimSpace(mReq.TableNumber),
				CurbsideVehicle: strings.TrimSpace(mReq.CurbsideVehicle),
				Items:           items,
			})
		}

		// Phase 4 Allergen AI Guard server-side hard-block check
		if hardBlock, conflicts, _ := CheckUserAllergenConflicts(r.Context(), tx, uid, allProductIDs); hardBlock && len(conflicts) > 0 {
			parts := make([]string, 0, len(conflicts))
			for _, c := range conflicts {
				parts = append(parts, fmt.Sprintf("%s (%s)", c.ProductName, strings.Join(c.MatchedAllergens, ", ")))
			}
			return fmt.Errorf("ALLERGEN_GUARD_BLOCKED: অ্যালার্জেন সতর্কতা! আপনার প্রোফাইল অনুযায়ী নিচের আইটেমগুলোতে অ্যালার্জেন রয়েছে: %s", strings.Join(parts, "; "))
		}

		// Optional Coupon resolution across combined cart
		var couponID *uuid.UUID
		var couponCode string
		var totalDiscountPaisa int64
		if code := strings.ToUpper(strings.TrimSpace(req.CouponCode)); code != "" {
			var cRow struct {
				ID             uuid.UUID
				Type           string
				Value          int64
				MaxDiscount    *int64
				MinOrderAmount *int64
			}
			if err := tx.Raw(`
				SELECT id, COALESCE(type, 'fixed') AS type, value, max_discount, min_order_amount
				FROM coupons
				WHERE UPPER(code) = ? AND COALESCE(is_active, true) = true AND starts_at <= now() AND expires_at >= now()
				LIMIT 1`, code,
			).Scan(&cRow).Error; err == nil && cRow.ID != uuid.Nil {
				if cRow.MinOrderAmount == nil || combinedSubPaisa >= *cRow.MinOrderAmount {
					switch cRow.Type {
					case "percentage":
						totalDiscountPaisa = (combinedSubPaisa * cRow.Value) / 100
						if cRow.MaxDiscount != nil && *cRow.MaxDiscount > 0 && totalDiscountPaisa > *cRow.MaxDiscount {
							totalDiscountPaisa = *cRow.MaxDiscount
						}
					case "fixed":
						totalDiscountPaisa = minInt64(combinedSubPaisa, cRow.Value)
					}
					cid := cRow.ID
					couponID = &cid
					couponCode = code
				}
			}
		}

		// Distribute coupon discount proportionally & compute totals
		remDisc := totalDiscountPaisa
		for i := range ordersToBuild {
			if totalDiscountPaisa > 0 && combinedSubPaisa > 0 {
				var share int64
				if i == len(ordersToBuild)-1 {
					share = remDisc
				} else {
					share = (totalDiscountPaisa * ordersToBuild[i].SubtotalPaisa) / combinedSubPaisa
					remDisc -= share
				}
				ordersToBuild[i].DiscountPaisa = minInt64(ordersToBuild[i].SubtotalPaisa, share)
			}
			ordersToBuild[i].TotalPaisa = maxInt64(0, ordersToBuild[i].SubtotalPaisa+ordersToBuild[i].DeliveryPaisa+ordersToBuild[i].TipPaisa-ordersToBuild[i].DiscountPaisa)
			grandTotalPaisa += ordersToBuild[i].TotalPaisa
		}

		payStatus := "pending"
		if payMethod == "wallet" {
			walID, walBal, err := ensureWalletRowTx(tx, uid)
			if err != nil {
				return err
			}
			if walBal < grandTotalPaisa {
				return fmt.Errorf("ওয়ালেটে পর্যাপ্ত ব্যালেন্স নেই (প্রয়োজন ৳%.2f)", float64(grandTotalPaisa)/100.0)
			}
			newBal := walBal - grandTotalPaisa
			if err := tx.Exec(`UPDATE wallets SET balance = ?, updated_at = now() WHERE id = ?`, newBal, walID).Error; err != nil {
				return err
			}
			if err := tx.Exec(`
				INSERT INTO wallet_transactions (id, wallet_id, type, amount, balance_after, reference_type, reference_id, description, created_at)
				VALUES (gen_random_uuid(), ?, 'debit', ?, ?, 'multi_checkout', ?, ?, now())`,
				walID, grandTotalPaisa, newBal, groupID, fmt.Sprintf("Multi-Store Checkout (%d stores)", len(ordersToBuild)),
			).Error; err != nil {
				return err
			}
			payStatus = "paid"
		}

		for _, mo := range ordersToBuild {
			oid := uuid.New()
			ordNum := nextOrderCode()
			if err := tx.Exec(`
				INSERT INTO orders
					(id, order_number, user_id, merchant_id, status, order_type, payment_status, payment_method,
					 country_code, currency, delivery_address, delivery_note, subtotal, delivery_fee, discount_amount, tip_amount, total_amount,
					 coupon_id, promo_code, table_number, curbside_vehicle, checkout_group_id, created_at, updated_at)
				VALUES (?, ?, ?, ?, 'pending', ?, ?, ?, ?, ?, ?, NULLIF(?, ''), ?, ?, ?, ?, ?, ?, NULLIF(?, ''), NULLIF(?, ''), NULLIF(?, ''), ?, now(), now())`,
				oid, ordNum, uid, mo.MerchantID, mo.OrderType, payStatus, payMethod,
				mo.CountryCode, mo.Currency, strings.TrimSpace(req.DeliveryAddress), mo.DeliveryNote, mo.SubtotalPaisa, mo.DeliveryPaisa, mo.DiscountPaisa, mo.TipPaisa, mo.TotalPaisa,
				couponID, couponCode, mo.TableNumber, mo.CurbsideVehicle, groupID,
			).Error; err != nil {
				return err
			}
			for _, it := range mo.Items {
				if err := tx.Exec(`
					INSERT INTO order_items (id, order_id, product_id, product_name, quantity, unit_price, total_price)
					VALUES (gen_random_uuid(), ?, ?, ?, ?, ?, ?)`,
					oid, it.ProductID, it.ProductName, it.Quantity, it.UnitPaisa, it.TotalPaisa,
				).Error; err != nil {
					return err
				}
			}
			if err := tx.Exec(`
				INSERT INTO order_status_history (id, order_id, status, changed_by, changed_by_role, note, created_at)
				VALUES (gen_random_uuid(), ?, 'pending', ?, 'customer', 'Placed via Multi-Merchant Checkout', now())`,
				oid, uid,
			).Error; err != nil {
				return err
			}

			created = append(created, createdOrderSummary{
				ID:           oid,
				OrderNumber:  ordNum,
				MerchantID:   mo.MerchantID,
				MerchantName: mo.MerchantName,
				TotalBDT:     float64(mo.TotalPaisa) / 100.0,
				Status:       "pending",
			})
		}

		if couponID != nil && len(created) > 0 {
			if err := tx.Exec(`UPDATE coupons SET used_count = COALESCE(used_count, 0) + 1 WHERE id = ?`, *couponID).Error; err != nil {
				return err
			}
			if err := tx.Exec(`
				INSERT INTO coupon_usages (id, coupon_id, user_id, order_id, discount_amount, created_at)
				VALUES (gen_random_uuid(), ?, ?, ?, ?, now())`,
				*couponID, uid, created[0].ID, totalDiscountPaisa,
			).Error; err != nil {
				return err
			}
		}

		if err := awardOrderLoyaltyTx(tx, uid, float64(grandTotalPaisa)/100.0, "multi_checkout", groupID, fmt.Sprintf("Multi-Store Order (%d shops)", len(created))); err != nil {
			return err
		}
		if err := advanceChallengesTx(tx, uid, []string{"orders", "order"}, len(created)); err != nil {
			return err
		}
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
	if h.notifier != nil {
		for _, ord := range created {
			data := map[string]interface{}{
				"entity_type": "order",
				"order_id":    ord.ID.String(),
				"link_url":    "/orders/track/" + ord.ID.String(),
			}
			h.notifier.Notify(r.Context(), uid, "ORDER",
				"অর্ডার গ্রহণ করা হয়েছে! | Order Received!",
				fmt.Sprintf("আপনার অর্ডার #%s গৃহীত হয়েছে। রেস্তোরাঁ কনফার্মেশনের অপেক্ষায়। | Your order #%s has been placed.", ord.OrderNumber, ord.OrderNumber),
				data)
			h.notifier.NotifyMany(r.Context(), h.notifier.MerchantRecipients(r.Context(), ord.MerchantID),
				"ORDER", "নতুন অর্ডার এসেছে! | New Order!",
				fmt.Sprintf("নতুন অর্ডার #%s এসেছে। দ্রুত কনফার্ম করুন। | New order #%s arrived.", ord.OrderNumber, ord.OrderNumber),
				map[string]interface{}{"entity_type": "order", "order_id": ord.ID.String(), "link_url": "/merchant/orders"})
			h.notifier.NotifyMany(r.Context(), h.notifier.AdminRecipients(r.Context()),
				"ORDER", "New Order Placed",
				fmt.Sprintf("অর্ডার #%s (মোট: ৳%.2f) | Order #%s placed (Total: ৳%.2f)", ord.OrderNumber, ord.TotalBDT, ord.OrderNumber, ord.TotalBDT),
				map[string]interface{}{"entity_type": "order", "order_id": ord.ID.String(), "link_url": "/admin/orders"})
		}
	}

	payload := map[string]interface{}{
		"checkout_group_id": groupID,
		"grand_total_bdt":   float64(grandTotalPaisa) / 100.0,
		"orders":            created,
	}
	if authResp != nil {
		payload["access_token"] = authResp.AccessToken
		payload["refresh_token"] = authResp.RefreshToken
		payload["user"] = authResp.User
	}
	response.Success(w, http.StatusCreated, "Multi-merchant order placed successfully", payload)
}

// ── 4. Post-Checkout 2-Minute Quick Edit ────────────────────────────

const quickEditWindowSeconds = 120

func (h *Handler) GetQuickEditStatus(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	oid, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid order ID")
		return
	}
	var ord struct {
		ID              uuid.UUID `json:"id"`
		UserID          uuid.UUID `json:"-"`
		MerchantID      uuid.UUID `json:"merchant_id"`
		Status          string    `json:"status"`
		OrderType       string    `json:"order_type"`
		DeliveryNote    *string   `json:"delivery_note"`
		TableNumber     *string   `json:"table_number"`
		CurbsideVehicle *string   `json:"curbside_vehicle"`
		CreatedAt       time.Time `json:"created_at"`
	}
	if err := h.db.WithContext(r.Context()).Raw(`
		SELECT id, user_id, merchant_id, status, COALESCE(order_type, 'delivery') AS order_type,
		       delivery_note, table_number, curbside_vehicle, created_at
		FROM orders WHERE id = ? LIMIT 1`, oid,
	).Scan(&ord).Error; err != nil || ord.ID == uuid.Nil {
		response.Error(w, http.StatusNotFound, "Order not found")
		return
	}
	if ord.UserID != uid {
		response.Error(w, http.StatusForbidden, "Permission denied")
		return
	}
	elapsed := int(time.Since(ord.CreatedAt).Seconds())
	rem := quickEditWindowSeconds - elapsed
	if rem < 0 {
		rem = 0
	}
	canEdit := rem > 0 && (ord.Status == "pending" || ord.Status == "confirmed")

	var menu []struct {
		ID    uuid.UUID `json:"id"`
		Name  string    `json:"name"`
		Price int64     `json:"-"`
		BDT   float64   `json:"price_bdt"`
	}
	if canEdit {
		_ = h.db.WithContext(r.Context()).Raw(`
			SELECT id, name, price FROM products
			WHERE merchant_id = ? AND COALESCE(is_available, true) = true
			ORDER BY name ASC LIMIT 25`, ord.MerchantID,
		).Scan(&menu)
		for i := range menu {
			menu[i].BDT = float64(menu[i].Price) / 100.0
		}
	}

	response.Success(w, http.StatusOK, "Quick edit status", map[string]interface{}{
		"can_edit":             canEdit,
		"remaining_seconds":    rem,
		"delivery_note":        ord.DeliveryNote,
		"table_number":         ord.TableNumber,
		"curbside_vehicle":     ord.CurbsideVehicle,
		"order_type":           ord.OrderType,
		"quick_add_candidates": menu,
	})
}

func (h *Handler) QuickEditOrder(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	oid, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid order ID")
		return
	}
	var req struct {
		DeliveryNote    *string `json:"delivery_note"`
		TableNumber     *string `json:"table_number"`
		CurbsideVehicle *string `json:"curbside_vehicle"`
		AddItems        []struct {
			ProductID string `json:"product_id"`
			Quantity  int    `json:"quantity"`
		} `json:"add_items"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	var addedTotalBDT float64
	txErr := h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		var ord struct {
			ID            uuid.UUID
			UserID        uuid.UUID
			MerchantID    uuid.UUID
			Status        string
			PaymentMethod *string
			PaymentStatus string
			Subtotal      int64
			TotalAmount   int64
			CreatedAt     time.Time
		}
		if err := tx.Raw(`
			SELECT id, user_id, merchant_id, status, payment_method, payment_status, subtotal, total_amount, created_at
			FROM orders WHERE id = ? FOR UPDATE`, oid,
		).Scan(&ord).Error; err != nil || ord.ID == uuid.Nil {
			return fmt.Errorf("অর্ডার পাওয়া যায়নি")
		}
		if ord.UserID != uid {
			return fmt.Errorf("অনুমতি নেই")
		}
		if ord.Status != "pending" && ord.Status != "confirmed" {
			return fmt.Errorf("অর্ডারটি ইতিমধ্যে রান্নাঘরে/প্রস্তুত পর্যায়ে আছে, তাই এখন পরিবর্তন করা যাবে না")
		}
		if time.Since(ord.CreatedAt).Seconds() > quickEditWindowSeconds {
			return fmt.Errorf("অর্ডার দেওয়ার ২ মিনিট সময়সীমা শেষ হয়ে গেছে")
		}

		if req.DeliveryNote != nil {
			_ = tx.Exec(`UPDATE orders SET delivery_note = NULLIF(?, ''), updated_at = now() WHERE id = ?`, strings.TrimSpace(*req.DeliveryNote), oid).Error
		}
		if req.TableNumber != nil {
			_ = tx.Exec(`UPDATE orders SET table_number = NULLIF(?, ''), updated_at = now() WHERE id = ?`, strings.TrimSpace(*req.TableNumber), oid).Error
		}
		if req.CurbsideVehicle != nil {
			_ = tx.Exec(`UPDATE orders SET curbside_vehicle = NULLIF(?, ''), updated_at = now() WHERE id = ?`, strings.TrimSpace(*req.CurbsideVehicle), oid).Error
		}

		var deltaPaisa int64
		for _, it := range req.AddItems {
			if it.Quantity <= 0 {
				continue
			}
			pid, err := uuid.Parse(strings.TrimSpace(it.ProductID))
			if err != nil {
				return fmt.Errorf("অবৈধ আইটেম")
			}
			var prod struct {
				ID          uuid.UUID
				Name        string
				Price       int64
				IsAvailable bool
			}
			if err := tx.Raw(`
				SELECT id, name, price, COALESCE(is_available, true) AS is_available
				FROM products WHERE id = ? AND merchant_id = ? LIMIT 1`, pid, ord.MerchantID,
			).Scan(&prod).Error; err != nil || prod.ID == uuid.Nil {
				return fmt.Errorf("প্রোডাক্ট এই দোকানে পাওয়া যায়নি")
			}
			if !prod.IsAvailable {
				return fmt.Errorf("%s বর্তমানে উপলব্ধ নয়", prod.Name)
			}
			linePaisa := prod.Price * int64(it.Quantity)
			deltaPaisa += linePaisa
			if err := tx.Exec(`
				INSERT INTO order_items (id, order_id, product_id, product_name, quantity, unit_price, total_price)
				VALUES (gen_random_uuid(), ?, ?, ?, ?, ?, ?)`,
				oid, prod.ID, prod.Name, it.Quantity, prod.Price, linePaisa,
			).Error; err != nil {
				return err
			}
		}

		if deltaPaisa > 0 {
			if ord.PaymentMethod != nil && *ord.PaymentMethod == "wallet" && ord.PaymentStatus == "paid" {
				walID, walBal, err := ensureWalletRowTx(tx, uid)
				if err != nil {
					return err
				}
				if walBal < deltaPaisa {
					return fmt.Errorf("অতিরিক্ত আইটেম যোগ করতে ওয়ালেটে পর্যাপ্ত ব্যালেন্স নেই")
				}
				newBal := walBal - deltaPaisa
				if err := tx.Exec(`UPDATE wallets SET balance = ?, updated_at = now() WHERE id = ?`, newBal, walID).Error; err != nil {
					return err
				}
				_ = tx.Exec(`
					INSERT INTO wallet_transactions (id, wallet_id, type, amount, balance_after, reference_type, reference_id, description, created_at)
					VALUES (gen_random_uuid(), ?, 'debit', ?, ?, 'order_quick_edit', ?, 'Quick Edit Add-On Item', now())`,
					walID, deltaPaisa, newBal, oid,
				).Error
			}
			if err := tx.Exec(`
				UPDATE orders SET subtotal = subtotal + ?, total_amount = total_amount + ?, quick_edited_at = now(), updated_at = now()
				WHERE id = ?`, deltaPaisa, deltaPaisa, oid,
			).Error; err != nil {
				return err
			}
			addedTotalBDT = float64(deltaPaisa) / 100.0
		} else {
			_ = tx.Exec(`UPDATE orders SET quick_edited_at = now(), updated_at = now() WHERE id = ?`, oid).Error
		}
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
	response.Success(w, http.StatusOK, "অর্ডার কুইক-এডিট সম্পন্ন হয়েছে!", map[string]interface{}{
		"added_amount_bdt": addedTotalBDT,
	})
}
