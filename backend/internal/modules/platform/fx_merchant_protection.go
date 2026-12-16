package platform

import (
	"context"
	"encoding/json"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

// MerchantFXProtection tracks a store's recorded operational FX rate (units of settlement_currency per 1 USD)
// vs the latest live market rate, shielding merchants from sudden intra-day FX rate drops.
type MerchantFXProtection struct {
	MerchantID         uuid.UUID  `gorm:"column:merchant_id;type:uuid;primaryKey" json:"merchant_id"`
	Policy             string     `gorm:"column:policy;type:varchar(24);not null;default:'protect_drop'" json:"policy"`
	BaseCurrency       string     `gorm:"column:base_currency;type:varchar(8);not null;default:'USD'" json:"base_currency"`
	SettlementCurrency string     `gorm:"column:settlement_currency;type:varchar(8);not null;default:'BDT'" json:"settlement_currency"`
	RecordedRate       float64    `gorm:"column:recorded_rate;not null" json:"recorded_rate"`
	LatestLiveRate     float64    `gorm:"column:latest_live_rate;not null" json:"latest_live_rate"`
	DropPct            float64    `gorm:"column:drop_pct;not null;default:0" json:"drop_pct"`
	DropAlertActive    bool       `gorm:"column:drop_alert_active;not null;default:false" json:"drop_alert_active"`
	ProtectedUntil     *time.Time `gorm:"column:protected_until" json:"protected_until,omitempty"`
	LastDecision       string     `gorm:"column:last_decision;type:varchar(24)" json:"last_decision,omitempty"`
	LastDecisionAt     *time.Time `gorm:"column:last_decision_at" json:"last_decision_at,omitempty"`
	UpdatedAt          time.Time  `gorm:"column:updated_at" json:"updated_at"`
}

func (MerchantFXProtection) TableName() string { return "merchant_fx_protections" }

// FXDropEvaluation is the pure decision outcome when comparing a merchant's recorded rate
// against a newly synced live market rate.
// Rate orientation: units of settlement_currency per 1 USD (e.g. 124.78 BDT/USD, 0.7776 GBP/USD).
// A LOWER live rate means fewer settlement units per USD -> unfavorable drop for merchant payout.
type FXDropEvaluation struct {
	NewRecordedRate float64
	LatestLiveRate  float64
	DropPct         float64
	DropAlertActive bool
	ProtectedUntil  *time.Time
}

// EvaluateFXRateDrop computes the deterministic FX protection state transition.
func EvaluateFXRateDrop(
	policy string,
	recordedRate float64,
	newLiveRate float64,
	now time.Time,
	graceHours int,
	existingProtectedUntil *time.Time,
) FXDropEvaluation {
	if newLiveRate <= 0 {
		return FXDropEvaluation{
			NewRecordedRate: recordedRate,
			LatestLiveRate:  recordedRate,
			DropPct:         0,
			DropAlertActive: false,
			ProtectedUntil:  existingProtectedUntil,
		}
	}
	if recordedRate <= 0 {
		return FXDropEvaluation{
			NewRecordedRate: newLiveRate,
			LatestLiveRate:  newLiveRate,
			DropPct:         0,
			DropAlertActive: false,
			ProtectedUntil:  nil,
		}
	}
	if graceHours <= 0 {
		graceHours = 24
	}

	dropPct := ((recordedRate - newLiveRate) / recordedRate) * 100.0
	roundedDrop := math.Round(dropPct*100) / 100

	switch strings.ToLower(strings.TrimSpace(policy)) {
	case "auto_sync":
		return FXDropEvaluation{
			NewRecordedRate: newLiveRate,
			LatestLiveRate:  newLiveRate,
			DropPct:         0,
			DropAlertActive: false,
			ProtectedUntil:  nil,
		}
	case "manual_lock":
		alert := dropPct > 0.05
		if !alert {
			roundedDrop = 0
		}
		return FXDropEvaluation{
			NewRecordedRate: recordedRate,
			LatestLiveRate:  newLiveRate,
			DropPct:         roundedDrop,
			DropAlertActive: alert,
			ProtectedUntil:  existingProtectedUntil,
		}
	default: // "protect_drop"
		if dropPct > 0.05 {
			until := now.Add(time.Duration(graceHours) * time.Hour)
			if existingProtectedUntil != nil && existingProtectedUntil.After(now) {
				until = *existingProtectedUntil
			}
			return FXDropEvaluation{
				NewRecordedRate: recordedRate,
				LatestLiveRate:  newLiveRate,
				DropPct:         roundedDrop,
				DropAlertActive: true,
				ProtectedUntil:  &until,
			}
		}
		// Rate recovered or moved in merchant's favor -> adopt new live rate cleanly
		return FXDropEvaluation{
			NewRecordedRate: newLiveRate,
			LatestLiveRate:  newLiveRate,
			DropPct:         0,
			DropAlertActive: false,
			ProtectedUntil:  nil,
		}
	}
}

// EvaluateMerchantFXProtections runs after every live FX sync to protect merchants from rate drops.
func (h *Handler) EvaluateMerchantFXProtections(ctx context.Context) {
	if h == nil || h.db == nil {
		return
	}
	cfg := h.LoadFXScheduleSettings(ctx)
	var rateRows []struct {
		Currency    string  `gorm:"column:currency"`
		RateFromUSD float64 `gorm:"column:rate_from_usd"`
	}
	if err := h.db.WithContext(ctx).Raw(`SELECT UPPER(currency) AS currency, COALESCE(rate_from_usd, 0) AS rate_from_usd FROM currency_rates WHERE is_active = true`).Scan(&rateRows).Error; err != nil {
		return
	}
	liveByCur := make(map[string]float64, len(rateRows))
	for _, r := range rateRows {
		if r.RateFromUSD > 0 {
			liveByCur[r.Currency] = r.RateFromUSD
		}
	}

	var protections []MerchantFXProtection
	if err := h.db.WithContext(ctx).Find(&protections).Error; err != nil {
		return
	}
	now := time.Now().UTC()
	for _, p := range protections {
		cur := strings.ToUpper(strings.TrimSpace(p.SettlementCurrency))
		liveRate, ok := liveByCur[cur]
		if !ok || liveRate <= 0 {
			continue
		}
		eval := EvaluateFXRateDrop(p.Policy, p.RecordedRate, liveRate, now, cfg.MerchantProtectionGraceHours, p.ProtectedUntil)
		_ = h.db.WithContext(ctx).Exec(`
			UPDATE merchant_fx_protections
			SET recorded_rate = ?, latest_live_rate = ?, drop_pct = ?,
			    drop_alert_active = ?, protected_until = ?, updated_at = now()
			WHERE merchant_id = ?
		`, eval.NewRecordedRate, eval.LatestLiveRate, eval.DropPct, eval.DropAlertActive, eval.ProtectedUntil, p.MerchantID).Error
	}
}

// ResolveMerchantProtectedFXRate returns the effective settlement_currency/USD rate for a merchant,
// honoring active rate-drop protection windows or manual locks.
func ResolveMerchantProtectedFXRate(ctx context.Context, db *gorm.DB, merchantID uuid.UUID) (float64, bool) {
	if db == nil || merchantID == uuid.Nil {
		return 0, false
	}
	var p MerchantFXProtection
	if err := db.WithContext(ctx).First(&p, "merchant_id = ?", merchantID).Error; err != nil {
		return 0, false
	}
	now := time.Now().UTC()
	if p.Policy == "manual_lock" || (p.DropAlertActive && p.ProtectedUntil != nil && p.ProtectedUntil.After(now)) {
		if p.RecordedRate > 0 {
			return p.RecordedRate, true
		}
	}
	if p.LatestLiveRate > 0 {
		return p.LatestLiveRate, false
	}
	return p.RecordedRate, false
}

func (h *Handler) ensureMerchantFXProtection(ctx context.Context, userID uuid.UUID) (*MerchantFXProtection, error) {
	var m struct {
		ID       uuid.UUID `gorm:"column:id"`
		Currency string    `gorm:"column:currency"`
	}
	if managedID, ok := middleware.GetManagedMerchantID(ctx); ok {
		if err := h.db.WithContext(ctx).Raw(`
			SELECT m.id, UPPER(COALESCE(NULLIF(TRIM(m.currency), ''), NULLIF(TRIM(c.currency_code), ''), 'BDT')) AS currency
			FROM merchants m
			LEFT JOIN countries c ON c.id = m.country_id
			WHERE m.id = ? AND m.deleted_at IS NULL
			LIMIT 1
		`, managedID).Scan(&m).Error; err != nil || m.ID == uuid.Nil {
			return nil, gorm.ErrRecordNotFound
		}
	} else if err := h.db.WithContext(ctx).Raw(`
		SELECT m.id, UPPER(COALESCE(NULLIF(TRIM(m.currency), ''), NULLIF(TRIM(c.currency_code), ''), 'BDT')) AS currency
		FROM merchants m
		LEFT JOIN countries c ON c.id = m.country_id
		WHERE m.user_id = ?
		   OR m.id IN (SELECT merchant_id FROM merchant_staff WHERE user_id = ? AND status = 'active')
		ORDER BY (m.user_id = ?) DESC, m.created_at ASC
		LIMIT 1
	`, userID, userID, userID).Scan(&m).Error; err != nil || m.ID == uuid.Nil {
		return nil, gorm.ErrRecordNotFound
	}

	var liveRate float64
	_ = h.db.WithContext(ctx).Raw(`SELECT COALESCE(rate_from_usd, 1.0) FROM currency_rates WHERE UPPER(currency) = ? LIMIT 1`, m.Currency).Scan(&liveRate).Error
	if liveRate <= 0 {
		liveRate = 1.0
	}

	var p MerchantFXProtection
	err := h.db.WithContext(ctx).First(&p, "merchant_id = ?", m.ID).Error
	if err != nil {
		p = MerchantFXProtection{
			MerchantID:         m.ID,
			Policy:             "protect_drop",
			BaseCurrency:       "USD",
			SettlementCurrency: m.Currency,
			RecordedRate:       liveRate,
			LatestLiveRate:     liveRate,
			DropPct:            0,
			DropAlertActive:    false,
			UpdatedAt:          time.Now().UTC(),
		}
		_ = h.db.WithContext(ctx).Create(&p).Error
	} else if strings.ToUpper(p.SettlementCurrency) != m.Currency {
		p.SettlementCurrency = m.Currency
		p.RecordedRate = liveRate
		p.LatestLiveRate = liveRate
		p.DropPct = 0
		p.DropAlertActive = false
		p.ProtectedUntil = nil
		_ = h.db.WithContext(ctx).Save(&p).Error
	}
	return &p, nil
}

// GetMyFXProtection serves GET /api/v1/restaurants/my/fx-protection
func (h *Handler) GetMyFXProtection(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	p, err := h.ensureMerchantFXProtection(r.Context(), userID)
	if err != nil {
		response.Error(w, http.StatusNotFound, "Store not found")
		return
	}
	cfg := h.LoadFXScheduleSettings(r.Context())
	response.Success(w, http.StatusOK, "Merchant FX protection status", map[string]interface{}{
		"protection":  p,
		"fx_schedule": cfg,
	})
}

// UpdateMyFXProtection serves PUT /api/v1/restaurants/my/fx-protection
func (h *Handler) UpdateMyFXProtection(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	p, err := h.ensureMerchantFXProtection(r.Context(), userID)
	if err != nil {
		response.Error(w, http.StatusNotFound, "Store not found")
		return
	}
	var body struct {
		Policy string `json:"policy"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	policy := strings.ToLower(strings.TrimSpace(body.Policy))
	if policy != "auto_sync" && policy != "protect_drop" {
		response.Error(w, http.StatusBadRequest, "policy must be 'protect_drop' or 'auto_sync'")
		return
	}
	p.Policy = policy
	if policy == "auto_sync" && p.LatestLiveRate > 0 {
		p.RecordedRate = p.LatestLiveRate
		p.DropPct = 0
		p.DropAlertActive = false
		p.ProtectedUntil = nil
	}
	p.UpdatedAt = time.Now().UTC()
	if err := h.db.WithContext(r.Context()).Save(p).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to update FX protection policy")
		return
	}
	response.Success(w, http.StatusOK, "FX protection policy updated", p)
}

// SubmitMyFXProtectionDecision serves POST /api/v1/restaurants/my/fx-protection/decision
func (h *Handler) SubmitMyFXProtectionDecision(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	p, err := h.ensureMerchantFXProtection(r.Context(), userID)
	if err != nil {
		response.Error(w, http.StatusNotFound, "Store not found")
		return
	}
	var body struct {
		Action string `json:"action"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	action := strings.ToLower(strings.TrimSpace(body.Action))
	now := time.Now().UTC()
	cfg := h.LoadFXScheduleSettings(r.Context())

	switch action {
	case "keep_recorded":
		until := now.Add(time.Duration(cfg.MerchantProtectionGraceHours) * time.Hour)
		p.ProtectedUntil = &until
		p.LastDecision = "keep_recorded"
		p.LastDecisionAt = &now
		p.DropAlertActive = false
	case "adopt_live":
		if p.LatestLiveRate > 0 {
			p.RecordedRate = p.LatestLiveRate
		}
		p.DropPct = 0
		p.DropAlertActive = false
		p.ProtectedUntil = nil
		p.LastDecision = "adopt_live"
		p.LastDecisionAt = &now
	default:
		response.Error(w, http.StatusBadRequest, "action must be 'keep_recorded' or 'adopt_live'")
		return
	}
	p.UpdatedAt = now
	if err := h.db.WithContext(r.Context()).Save(p).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to record FX decision")
		return
	}
	response.Success(w, http.StatusOK, "FX rate decision applied", p)
}
