// phase3_loyalty_admin.go handles admin management of loyalty tiers, gamification challenges, accounts, and point ledgers.
package platform

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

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
			return fmt.Errorf("à¦…à¦ªà¦°à§à¦¯à¦¾à¦ªà§à¦¤ à¦ªà§Ÿà§‡à¦¨à§à¦Ÿ à¦¬à§à¦¯à¦¾à¦²à§‡à¦¨à§à¦¸ (à¦¬à¦°à§à¦¤à¦®à¦¾à¦¨ à¦¬à§à¦¯à¦¾à¦²à§‡à¦¨à§à¦¸: %d)", avail)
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

// â”€â”€ 2. Auto-Savings Best Coupon Finder â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€
