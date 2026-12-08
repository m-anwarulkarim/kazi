package platform

import (
	"encoding/json"
	"fmt"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"net/http"
	"strings"
	"time"
)

func (h *Handler) ListFraudAlerts(w http.ResponseWriter, r *http.Request) {
	rows := make([]struct {
		ID             uuid.UUID       `json:"id"`
		UserID         *uuid.UUID      `json:"user_id,omitempty"`
		UserName       string          `json:"user_name"`
		UserPhone      string          `json:"user_phone"`
		OrderID        *uuid.UUID      `json:"order_id,omitempty"`
		OrderNumber    string          `json:"order_number"`
		AlertType      string          `json:"alert_type"`
		RiskScore      int             `json:"risk_score"`
		Details        json.RawMessage `json:"details"`
		Status         string          `json:"status"`
		ResolvedBy     *uuid.UUID      `json:"resolved_by,omitempty"`
		ResolvedByName string          `json:"resolved_by_name"`
		CreatedAt      time.Time       `json:"created_at"`
		UpdatedAt      time.Time       `json:"updated_at"`
	}, 0)
	if err := h.db.WithContext(r.Context()).Raw(`
		SELECT f.id, f.user_id,
		       COALESCE(cu.full_name, '') AS user_name,
		       COALESCE(cu.phone, '') AS user_phone,
		       f.order_id,
		       COALESCE(o.order_number, '') AS order_number,
		       f.alert_type, f.risk_score,
		       COALESCE(f.details, '{}'::jsonb) AS details,
		       f.status, f.resolved_by,
		       COALESCE(ru.full_name, '') AS resolved_by_name,
		       f.created_at, f.updated_at
		FROM fraud_alerts f
		LEFT JOIN users cu ON cu.id = f.user_id
		LEFT JOIN users ru ON ru.id = f.resolved_by
		LEFT JOIN orders o ON o.id = f.order_id
		ORDER BY f.created_at DESC LIMIT 100`,
	).Scan(&rows).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Fraud alerts", rows)
}

func (h *Handler) CreateFraudAlert(w http.ResponseWriter, r *http.Request) {
	var req struct {
		AlertType string                 `json:"alert_type"`
		RiskScore int                    `json:"risk_score"`
		Details   map[string]interface{} `json:"details"`
		UserID    string                 `json:"user_id"`
		OrderID   string                 `json:"order_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	alertType := strings.TrimSpace(req.AlertType)
	if alertType == "" {
		alertType = "manual_flag"
	}
	riskScore := req.RiskScore
	if riskScore < 0 {
		riskScore = 0
	} else if riskScore > 100 {
		riskScore = 100
	}

	var userPtr *uuid.UUID
	if parsed, err := uuid.Parse(strings.TrimSpace(req.UserID)); err == nil {
		var urow struct {
			ID uuid.UUID `gorm:"column:id"`
		}
		if err := h.db.WithContext(r.Context()).Raw(`SELECT id FROM users WHERE id = ?`, parsed).Scan(&urow).Error; err == nil && urow.ID != uuid.Nil {
			userPtr = &urow.ID
		}
	}
	var orderPtr *uuid.UUID
	if parsed, err := uuid.Parse(strings.TrimSpace(req.OrderID)); err == nil {
		orderPtr = &parsed
	}

	detailsMap := req.Details
	if detailsMap == nil {
		detailsMap = map[string]interface{}{}
	}
	detailsBytes, _ := json.Marshal(detailsMap)
	if len(detailsBytes) == 0 || string(detailsBytes) == "null" {
		detailsBytes = []byte("{}")
	}

	newID := uuid.New()
	if err := h.db.WithContext(r.Context()).Exec(`
		INSERT INTO fraud_alerts (id, user_id, order_id, alert_type, risk_score, details, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?::jsonb, 'open', now(), now())`,
		newID, userPtr, orderPtr, alertType, riskScore, string(detailsBytes),
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.writeAudit(r, "admin.fraud.create_alert", "fraud_alert", newID.String(), map[string]interface{}{
		"alert_type": alertType,
		"risk_score": riskScore,
		"user_id":    userPtr,
		"order_id":   orderPtr,
	})
	response.Success(w, http.StatusCreated, "Fraud alert created", map[string]interface{}{
		"id":         newID,
		"alert_type": alertType,
		"risk_score": riskScore,
		"status":     "open",
	})
}

func (h *Handler) UpdateFraudAlert(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid alert ID")
		return
	}
	var req struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	status := strings.ToLower(strings.TrimSpace(req.Status))
	validStatuses := map[string]bool{
		"open":          true,
		"investigating": true,
		"resolved":      true,
		"dismissed":     true,
	}
	if !validStatuses[status] {
		response.Error(w, http.StatusBadRequest, "Invalid status; must be one of open, investigating, resolved, dismissed")
		return
	}
	req.Status = status
	uid := middleware.GetUserID(r)
	var resolvedBy *uuid.UUID
	if uid != uuid.Nil {
		resolvedBy = &uid
	}
	res := h.db.WithContext(r.Context()).Exec(
		`UPDATE fraud_alerts SET status = ?, resolved_by = ?, updated_at = now() WHERE id = ?`,
		status, resolvedBy, id,
	)
	if res.Error != nil {
		response.Error(w, http.StatusInternalServerError, res.Error.Error())
		return
	}
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Fraud alert not found")
		return
	}
	h.writeAudit(r, "admin.fraud.update_alert", "fraud_alert", id.String(), req)
	response.Success(w, http.StatusOK, "Fraud alert updated", nil)
}

func (h *Handler) ScoreFraudRisk(w http.ResponseWriter, r *http.Request) {
	var req struct {
		UserID            string  `json:"user_id"`
		AmountBDT         float64 `json:"amount_bdt"`
		PaymentMethod     string  `json:"payment_method"`
		OrdersLast10m     int     `json:"orders_last_10m"`
		NewDevice         bool    `json:"new_device"`
		GeoDistanceKm     float64 `json:"geo_distance_km"`
		CouponAttempts24h int     `json:"coupon_attempts_24h"`
		SaveAlert         bool    `json:"save_alert"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON")
		return
	}

	cfg := h.loadSettingGroupMap(r.Context(), "fraud-check")
	blockThreshold := cfgIntSetting(cfg, "auto_block_score", 75)
	if blockThreshold < 50 {
		blockThreshold = 50
	} else if blockThreshold > 95 {
		blockThreshold = 95
	}
	maxVelocity := cfgIntSetting(cfg, "max_cod_orders_per_hour", 3)
	if maxVelocity < 1 {
		maxVelocity = 3
	}

	type fraudRule struct {
		Rule      string
		Label     string
		Points    int
		Triggered bool
		Reason    string
	}
	rules := []fraudRule{
		{
			Rule:      "high_value_cod",
			Label:     "High-value Cash on Delivery (>= BDT 5,000)",
			Points:    30,
			Triggered: req.AmountBDT >= 5000 && strings.ToLower(strings.TrimSpace(req.PaymentMethod)) == "cod",
			Reason:    fmt.Sprintf("High-value Cash on Delivery (BDT %.0f >= BDT 5,000)", req.AmountBDT),
		},
		{
			Rule:      "velocity",
			Label:     fmt.Sprintf("High order velocity (>= %d orders in 10m)", maxVelocity),
			Points:    35,
			Triggered: req.OrdersLast10m >= maxVelocity,
			Reason:    fmt.Sprintf("High order velocity (%d orders in 10m, limit %d)", req.OrdersLast10m, maxVelocity),
		},
		{
			Rule:      "new_device",
			Label:     "Unrecognized device fingerprint",
			Points:    15,
			Triggered: req.NewDevice,
			Reason:    "Unrecognized device fingerprint",
		},
		{
			Rule:      "geo_mismatch",
			Label:     "Geo-mismatch (> 25 km from usual area)",
			Points:    25,
			Triggered: req.GeoDistanceKm > 25,
			Reason:    fmt.Sprintf("Geo-mismatch (%.1f km from usual area)", req.GeoDistanceKm),
		},
		{
			Rule:      "coupon_abuse",
			Label:     "Coupon / promo abuse (>= 3 attempts in 24h)",
			Points:    25,
			Triggered: req.CouponAttempts24h >= 3,
			Reason:    fmt.Sprintf("Coupon / promo abuse (%d attempts in 24h)", req.CouponAttempts24h),
		},
	}

	score := 0
	reasons := make([]string, 0)
	ruleBreakdown := make([]map[string]interface{}, 0, len(rules))
	topRule := ""
	topPoints := 0

	for _, rl := range rules {
		if rl.Triggered {
			score += rl.Points
			reasons = append(reasons, rl.Reason)
			if rl.Points > topPoints {
				topPoints = rl.Points
				topRule = rl.Rule
			}
		}
		ruleBreakdown = append(ruleBreakdown, map[string]interface{}{
			"rule":      rl.Rule,
			"label":     rl.Label,
			"points":    rl.Points,
			"triggered": rl.Triggered,
		})
	}

	if score > 100 {
		score = 100
	}
	reviewThreshold := blockThreshold - 30
	if reviewThreshold < 40 {
		reviewThreshold = 40
	}
	verdict := "allow"
	if score >= blockThreshold {
		verdict = "block"
	} else if score >= reviewThreshold {
		verdict = "review"
	}

	respData := map[string]interface{}{
		"risk_score":       score,
		"verdict":          verdict,
		"reasons":          reasons,
		"rule_breakdown":   ruleBreakdown,
		"block_threshold":  blockThreshold,
		"review_threshold": reviewThreshold,
		"max_velocity":     maxVelocity,
	}

	if req.SaveAlert {
		alertType := topRule
		if alertType == "" {
			alertType = "risk_simulation"
		}
		var userPtr *uuid.UUID
		if parsed, err := uuid.Parse(strings.TrimSpace(req.UserID)); err == nil {
			var urow struct {
				ID uuid.UUID `gorm:"column:id"`
			}
			if err := h.db.WithContext(r.Context()).Raw(`SELECT id FROM users WHERE id = ?`, parsed).Scan(&urow).Error; err == nil && urow.ID != uuid.Nil {
				userPtr = &urow.ID
			}
		}
		detailsBytes, _ := json.Marshal(map[string]interface{}{
			"source":              "risk_scorer",
			"input_user_id":       strings.TrimSpace(req.UserID),
			"amount_bdt":          req.AmountBDT,
			"payment_method":      req.PaymentMethod,
			"orders_last_10m":     req.OrdersLast10m,
			"new_device":          req.NewDevice,
			"geo_distance_km":     req.GeoDistanceKm,
			"coupon_attempts_24h": req.CouponAttempts24h,
			"verdict":             verdict,
			"reasons":             reasons,
			"rule_breakdown":      ruleBreakdown,
			"block_threshold":     blockThreshold,
		})
		alertID := uuid.New()
		if err := h.db.WithContext(r.Context()).Exec(`
			INSERT INTO fraud_alerts (id, user_id, order_id, alert_type, risk_score, details, status, created_at, updated_at)
			VALUES (?, ?, NULL, ?, ?, ?::jsonb, 'open', now(), now())`,
			alertID, userPtr, alertType, score, string(detailsBytes),
		).Error; err != nil {
			response.Error(w, http.StatusInternalServerError, "Score computed but failed to save alert: "+err.Error())
			return
		}
		respData["alert_id"] = alertID
		h.writeAudit(r, "admin.fraud.score_save_alert", "fraud_alert", alertID.String(), map[string]interface{}{
			"alert_type": alertType,
			"risk_score": score,
			"verdict":    verdict,
		})
	}

	response.Success(w, http.StatusOK, "Fraud score computed", respData)
}

// SuspendUserForFraud bans or suspends a customer who triggered critical fraud risks.
func (h *Handler) SuspendUserForFraud(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid user ID")
		return
	}
	var req struct {
		Reason string `json:"reason"`
		Status string `json:"status"` // "suspended" or "banned"
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	newStatus := "suspended"
	if req.Status == "banned" {
		newStatus = "banned"
	}
	reason := strings.TrimSpace(req.Reason)
	if reason == "" {
		reason = "Suspended due to critical fraud risk flag"
	}

	res := h.db.WithContext(r.Context()).Exec(`UPDATE users SET status = ?, updated_at = now() WHERE id = ?`, newStatus, id)
	if res.Error != nil {
		response.Error(w, http.StatusInternalServerError, res.Error.Error())
		return
	}
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "User not found")
		return
	}

	// Auto-resolve all open fraud alerts for this user
	uid := middleware.GetUserID(r)
	var resolvedBy *uuid.UUID
	if uid != uuid.Nil {
		resolvedBy = &uid
	}
	_ = h.db.WithContext(r.Context()).Exec(`
		UPDATE fraud_alerts SET status = 'resolved', resolved_by = ?, updated_at = now() 
		WHERE user_id = ? AND status IN ('open', 'investigating')`, resolvedBy, id)

	h.writeAudit(r, "admin.fraud.suspend_user", "user", id.String(), map[string]interface{}{
		"status": newStatus,
		"reason": reason,
	})
	response.Success(w, http.StatusOK, fmt.Sprintf("User successfully %s", newStatus), map[string]interface{}{
		"user_id": id,
		"status":  newStatus,
	})
}

// CancelOrderForFraud cancels a fraudulent order immediately before food is prepared or dispatched.
func (h *Handler) CancelOrderForFraud(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid order ID")
		return
	}
	var req struct {
		Reason string `json:"reason"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	reason := strings.TrimSpace(req.Reason)
	if reason == "" {
		reason = "Cancelled due to high fraud risk detection"
	}
	uid := middleware.GetUserID(r)

	res := h.db.WithContext(r.Context()).Exec(`
		UPDATE orders 
		SET status = 'cancelled', cancelled_at = now(), cancel_reason = ?, cancelled_by = ?, updated_at = now() 
		WHERE id = ? AND status NOT IN ('delivered', 'cancelled')`, reason, uid.String(), id)
	if res.Error != nil {
		response.Error(w, http.StatusInternalServerError, res.Error.Error())
		return
	}
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusBadRequest, "Order cannot be cancelled (already delivered or cancelled)")
		return
	}

	h.writeAudit(r, "admin.fraud.cancel_order", "order", id.String(), map[string]interface{}{
		"reason": reason,
	})
	response.Success(w, http.StatusOK, "Order cancelled successfully due to fraud risk", nil)
}

// BulkUpdateFraudAlerts updates the status of multiple fraud alerts at once.
func (h *Handler) BulkUpdateFraudAlerts(w http.ResponseWriter, r *http.Request) {
	var req struct {
		IDs    []string `json:"ids"`
		Status string   `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.IDs) == 0 {
		response.Error(w, http.StatusBadRequest, "Invalid request: missing IDs")
		return
	}
	status := strings.ToLower(strings.TrimSpace(req.Status))
	validStatuses := map[string]bool{"open": true, "investigating": true, "resolved": true, "dismissed": true}
	if !validStatuses[status] {
		response.Error(w, http.StatusBadRequest, "Invalid status")
		return
	}
	uid := middleware.GetUserID(r)
	var resolvedBy *uuid.UUID
	if uid != uuid.Nil {
		resolvedBy = &uid
	}

	var parsedIDs []uuid.UUID
	for _, raw := range req.IDs {
		if u, err := uuid.Parse(raw); err == nil {
			parsedIDs = append(parsedIDs, u)
		}
	}
	if len(parsedIDs) == 0 {
		response.Error(w, http.StatusBadRequest, "No valid UUIDs provided")
		return
	}

	if err := h.db.WithContext(r.Context()).Exec(`
		UPDATE fraud_alerts SET status = ?, resolved_by = ?, updated_at = now() WHERE id IN ?`,
		status, resolvedBy, parsedIDs).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.writeAudit(r, "admin.fraud.bulk_update", "fraud_alerts", "bulk", map[string]interface{}{
		"status": status,
		"count":  len(parsedIDs),
	})
	response.Success(w, http.StatusOK, fmt.Sprintf("%d alerts updated to %s", len(parsedIDs), status), nil)
}

// GetUserFraudProfile retrieves lifetime ordering, return/cancellation stats, and trust level of a customer.
func (h *Handler) GetUserFraudProfile(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid user ID")
		return
	}

	var stats struct {
		TotalOrders     int    `gorm:"column:total_orders"`
		CompletedOrders int    `gorm:"column:completed_orders"`
		CancelledOrders int    `gorm:"column:cancelled_orders"`
		UserStatus      string `gorm:"column:user_status"`
		CreatedAt       string `gorm:"column:created_at"`
		TotalSpentPaisa int64  `gorm:"column:total_spent"`
		FraudAlertCount int    `gorm:"column:fraud_alerts"`
	}

	if err := h.db.WithContext(r.Context()).Raw(`
		SELECT 
			COALESCE(COUNT(o.id), 0) AS total_orders,
			COALESCE(COUNT(o.id) FILTER (WHERE o.status = 'delivered'), 0) AS completed_orders,
			COALESCE(COUNT(o.id) FILTER (WHERE o.status = 'cancelled'), 0) AS cancelled_orders,
			COALESCE(u.status, 'active') AS user_status,
			COALESCE(u.created_at::text, '') AS created_at,
			COALESCE(SUM(o.total_amount) FILTER (WHERE o.status = 'delivered'), 0) AS total_spent,
			(SELECT COUNT(*) FROM fraud_alerts f WHERE f.user_id = u.id) AS fraud_alerts
		FROM users u
		LEFT JOIN orders o ON o.user_id = u.id
		WHERE u.id = ?
		GROUP BY u.id, u.status, u.created_at`, id).Scan(&stats).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	cancelRate := 0.0
	if stats.TotalOrders > 0 {
		cancelRate = (float64(stats.CancelledOrders) / float64(stats.TotalOrders)) * 100.0
	}

	response.Success(w, http.StatusOK, "User fraud profile", map[string]interface{}{
		"user_id":          id,
		"total_orders":     stats.TotalOrders,
		"completed_orders": stats.CompletedOrders,
		"cancelled_orders": stats.CancelledOrders,
		"cancellation_pct": cancelRate,
		"user_status":      stats.UserStatus,
		"member_since":     stats.CreatedAt,
		"total_spent_bdt":  float64(stats.TotalSpentPaisa) / 100.0,
		"fraud_alerts":     stats.FraudAlertCount,
	})
}
