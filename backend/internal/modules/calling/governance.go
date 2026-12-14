package calling

import (
	"sync"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

type CallSystemSettings struct {
	ID                              int       `json:"id" gorm:"column:id"`
	MasterEnabled                   bool      `json:"master_enabled" gorm:"column:master_enabled"`
	AllowGuestToSupport             bool      `json:"allow_guest_to_support" gorm:"column:allow_guest_to_support"`
	AllowCustomerToSupport          bool      `json:"allow_customer_to_support" gorm:"column:allow_customer_to_support"`
	AllowCustomerToMerchantPreorder bool      `json:"allow_customer_to_merchant_preorder" gorm:"column:allow_customer_to_merchant_preorder"`
	AllowCustomerToMerchantOrder    bool      `json:"allow_customer_to_merchant_order" gorm:"column:allow_customer_to_merchant_order"`
	AllowCustomerRiderCalls         bool      `json:"allow_customer_rider_calls" gorm:"column:allow_customer_rider_calls"`
	AllowMerchantToSupport          bool      `json:"allow_merchant_to_support" gorm:"column:allow_merchant_to_support"`
	AllowMerchantToCustomer         bool      `json:"allow_merchant_to_customer" gorm:"column:allow_merchant_to_customer"`
	AllowMerchantToRider            bool      `json:"allow_merchant_to_rider" gorm:"column:allow_merchant_to_rider"`
	AllowRiderToSupport             bool      `json:"allow_rider_to_support" gorm:"column:allow_rider_to_support"`
	AllowRiderToMerchant            bool      `json:"allow_rider_to_merchant" gorm:"column:allow_rider_to_merchant"`
	MaskCustomerRiderPhone          bool      `json:"mask_customer_rider_phone" gorm:"column:mask_customer_rider_phone"`
	MaskCustomerMerchantPhone       bool      `json:"mask_customer_merchant_phone" gorm:"column:mask_customer_merchant_phone"`
	RecordingMode                   string    `json:"recording_mode" gorm:"column:recording_mode"` // all_calls | support_only | off
	RingTimeoutSec                  int       `json:"ring_timeout_sec" gorm:"column:ring_timeout_sec"`
	MaxCallDurationMin              int       `json:"max_call_duration_min" gorm:"column:max_call_duration_min"`
	PostDeliveryGraceMin            int       `json:"post_delivery_grace_min" gorm:"column:post_delivery_grace_min"`
	RateLimitPerMin                 int       `json:"rate_limit_per_min" gorm:"column:rate_limit_per_min"`
	Support24x7                     bool      `json:"support_24x7" gorm:"column:support_24x7"`
	SupportOpenHour                 int       `json:"support_open_hour" gorm:"column:support_open_hour"`
	SupportCloseHour                int       `json:"support_close_hour" gorm:"column:support_close_hour"`
	OfflineMessageBn                string    `json:"offline_message_bn" gorm:"column:offline_message_bn"`
	UpdatedAt                       time.Time `json:"updated_at" gorm:"column:updated_at"`
}

func defaultCallSettings() CallSystemSettings {
	return CallSystemSettings{
		ID:                              1,
		MasterEnabled:                   true,
		AllowGuestToSupport:             true,
		AllowCustomerToSupport:          true,
		AllowCustomerToMerchantPreorder: false,
		AllowCustomerToMerchantOrder:    true,
		AllowCustomerRiderCalls:         true,
		AllowMerchantToSupport:          true,
		AllowMerchantToCustomer:         true,
		AllowMerchantToRider:            true,
		AllowRiderToSupport:             true,
		AllowRiderToMerchant:            true,
		MaskCustomerRiderPhone:          true,
		MaskCustomerMerchantPhone:       true,
		RecordingMode:                   "all_calls",
		RingTimeoutSec:                  60,
		MaxCallDurationMin:              15,
		PostDeliveryGraceMin:            0,
		RateLimitPerMin:                 4,
		Support24x7:                     true,
		SupportOpenHour:                 8,
		SupportCloseHour:                23,
		OfflineMessageBn:                "Support line is currently closed — please call back later.",
	}
}


var callGovSchemaOnce sync.Once

func EnsureCallGovernanceSchema(db *gorm.DB) {
	if db == nil {
		return
	}
		callGovSchemaOnce.Do(func() {
stmts := []string{
		`CREATE TABLE IF NOT EXISTS call_system_settings (
			id INT PRIMARY KEY DEFAULT 1,
			master_enabled BOOLEAN NOT NULL DEFAULT true,
			allow_guest_to_support BOOLEAN NOT NULL DEFAULT true,
			allow_customer_to_support BOOLEAN NOT NULL DEFAULT true,
			allow_customer_to_merchant_preorder BOOLEAN NOT NULL DEFAULT false,
			allow_customer_to_merchant_order BOOLEAN NOT NULL DEFAULT true,
			allow_customer_rider_calls BOOLEAN NOT NULL DEFAULT true,
			allow_merchant_to_support BOOLEAN NOT NULL DEFAULT true,
			allow_merchant_to_customer BOOLEAN NOT NULL DEFAULT true,
			allow_merchant_to_rider BOOLEAN NOT NULL DEFAULT true,
			allow_rider_to_support BOOLEAN NOT NULL DEFAULT true,
			allow_rider_to_merchant BOOLEAN NOT NULL DEFAULT true,
			mask_customer_rider_phone BOOLEAN NOT NULL DEFAULT true,
			mask_customer_merchant_phone BOOLEAN NOT NULL DEFAULT true,
			recording_mode VARCHAR(24) NOT NULL DEFAULT 'all_calls',
			ring_timeout_sec INT NOT NULL DEFAULT 60,
			max_call_duration_min INT NOT NULL DEFAULT 15,
			post_delivery_grace_min INT NOT NULL DEFAULT 0,
			rate_limit_per_min INT NOT NULL DEFAULT 4,
			support_24x7 BOOLEAN NOT NULL DEFAULT true,
			support_open_hour INT NOT NULL DEFAULT 8,
			support_close_hour INT NOT NULL DEFAULT 23,
			offline_message_bn VARCHAR(255) NOT NULL DEFAULT 'Support line is currently closed — please call back later.',
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`INSERT INTO call_system_settings (id) VALUES (1) ON CONFLICT (id) DO NOTHING`,
		`ALTER TABLE merchants ADD COLUMN IF NOT EXISTS call_receive_mode VARCHAR(16) NOT NULL DEFAULT 'inherit'`,
		`ALTER TABLE merchants ADD COLUMN IF NOT EXISTS can_receive_preorder_calls BOOLEAN NOT NULL DEFAULT false`,
		`ALTER TABLE merchants ADD COLUMN IF NOT EXISTS can_call_customers BOOLEAN NOT NULL DEFAULT true`,
		`ALTER TABLE merchants ADD COLUMN IF NOT EXISTS can_call_riders BOOLEAN NOT NULL DEFAULT true`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS is_call_blocked BOOLEAN NOT NULL DEFAULT false`,
	}
	for _, s := range stmts {
		_ = db.Exec(s).Error
	}

	})
}


func (h *Handler) loadCallSettings(ctx context.Context) CallSystemSettings {
	cfg := defaultCallSettings()
	if h.db == nil {
		return cfg
	}
	_ = h.db.WithContext(ctx).Raw(`SELECT * FROM call_system_settings WHERE id = 1 LIMIT 1`).Scan(&cfg).Error
	if cfg.RingTimeoutSec < 15 {
		cfg.RingTimeoutSec = 60
	}
	if cfg.MaxCallDurationMin < 1 {
		cfg.MaxCallDurationMin = 15
	}
	if cfg.RateLimitPerMin < 1 {
		cfg.RateLimitPerMin = 4
	}
	if cfg.RecordingMode == "" {
		cfg.RecordingMode = "all_calls"
	}
	return cfg
}

// GetPublicCallPolicy exposes active calling permissions so Customer, Merchant & Rider UIs hide disabled call buttons automatically.
func (h *Handler) GetPublicCallPolicy(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	cfg := h.loadCallSettings(ctx)

	out := map[string]any{
		"settings": cfg,
	}

	if rawMID := strings.TrimSpace(r.URL.Query().Get("merchant_id")); rawMID != "" {
		if mid, err := uuid.Parse(rawMID); err == nil {
			var m struct {
				AcceptsWebCalls         bool   `gorm:"column:accepts_web_calls"`
				CallReceiveMode         string `gorm:"column:call_receive_mode"`
				CanReceivePreorderCalls bool   `gorm:"column:can_receive_preorder_calls"`
				CanCallCustomers        bool   `gorm:"column:can_call_customers"`
				CanCallRiders           bool   `gorm:"column:can_call_riders"`
			}
			if res := h.db.WithContext(ctx).Raw(`
				SELECT COALESCE(accepts_web_calls, true) AS accepts_web_calls,
				       COALESCE(call_receive_mode, 'inherit') AS call_receive_mode,
				       COALESCE(can_receive_preorder_calls, false) AS can_receive_preorder_calls,
				       COALESCE(can_call_customers, true) AS can_call_customers,
				       COALESCE(can_call_riders, true) AS can_call_riders
				FROM merchants WHERE id = ? AND deleted_at IS NULL LIMIT 1
			`, mid).Scan(&m); res.Error == nil && res.RowsAffected > 0 {
				storeAccepts := m.AcceptsWebCalls
				if m.CallReceiveMode == "force_on" {
					storeAccepts = true
				} else if m.CallReceiveMode == "force_off" {
					storeAccepts = false
				}
				canPreorder := cfg.MasterEnabled && storeAccepts && (cfg.AllowCustomerToMerchantPreorder || m.CanReceivePreorderCalls)
				out["merchant_policy"] = map[string]any{
					"store_accepts_calls":        storeAccepts,
					"call_receive_mode":          m.CallReceiveMode,
					"can_preorder_call":          canPreorder,
					"can_order_call":             cfg.MasterEnabled && storeAccepts && cfg.AllowCustomerToMerchantOrder,
					"merchant_can_call_customer": cfg.MasterEnabled && cfg.AllowMerchantToCustomer && m.CanCallCustomers,
					"merchant_can_call_rider":    cfg.MasterEnabled && cfg.AllowMerchantToRider && m.CanCallRiders,
				}
			}
		}
	}

	// If logged-in merchant requests without merchant_id, resolve their own store's outbound permissions
	if _, hasMP := out["merchant_policy"]; !hasMP {
		if uid := middleware.GetUserID(r); uid != uuid.Nil {
			var m struct {
				ID                      uuid.UUID `gorm:"column:id"`
				AcceptsWebCalls         bool      `gorm:"column:accepts_web_calls"`
				CallReceiveMode         string    `gorm:"column:call_receive_mode"`
				CanReceivePreorderCalls bool      `gorm:"column:can_receive_preorder_calls"`
				CanCallCustomers        bool      `gorm:"column:can_call_customers"`
				CanCallRiders           bool      `gorm:"column:can_call_riders"`
			}
			if res := h.db.WithContext(ctx).Raw(`
				SELECT id,
				       COALESCE(accepts_web_calls, true) AS accepts_web_calls,
				       COALESCE(call_receive_mode, 'inherit') AS call_receive_mode,
				       COALESCE(can_receive_preorder_calls, false) AS can_receive_preorder_calls,
				       COALESCE(can_call_customers, true) AS can_call_customers,
				       COALESCE(can_call_riders, true) AS can_call_riders
				FROM merchants WHERE user_id = ? AND deleted_at IS NULL ORDER BY created_at ASC LIMIT 1
			`, uid).Scan(&m); res.Error == nil && res.RowsAffected > 0 {
				out["merchant_policy"] = map[string]any{
					"merchant_id":                m.ID,
					"call_receive_mode":          m.CallReceiveMode,
					"merchant_can_call_customer": cfg.MasterEnabled && cfg.AllowMerchantToCustomer && m.CanCallCustomers,
					"merchant_can_call_rider":    cfg.MasterEnabled && cfg.AllowMerchantToRider && m.CanCallRiders,
				}
			}
		}
	}

	response.Success(w, http.StatusOK, "Call policy", out)
}

func (h *Handler) AdminGetCallSettings(w http.ResponseWriter, r *http.Request) {
	cfg := h.loadCallSettings(r.Context())
	response.Success(w, http.StatusOK, "Call system settings", cfg)
}

func (h *Handler) AdminUpdateCallSettings(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	cfg := h.loadCallSettings(ctx)
	if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid settings payload")
		return
	}
	if cfg.RingTimeoutSec < 15 {
		cfg.RingTimeoutSec = 15
	} else if cfg.RingTimeoutSec > 180 {
		cfg.RingTimeoutSec = 180
	}
	if cfg.MaxCallDurationMin < 1 {
		cfg.MaxCallDurationMin = 1
	} else if cfg.MaxCallDurationMin > 120 {
		cfg.MaxCallDurationMin = 120
	}
	if cfg.PostDeliveryGraceMin < 0 {
		cfg.PostDeliveryGraceMin = 0
	} else if cfg.PostDeliveryGraceMin > 120 {
		cfg.PostDeliveryGraceMin = 120
	}
	if cfg.RateLimitPerMin < 1 {
		cfg.RateLimitPerMin = 1
	} else if cfg.RateLimitPerMin > 30 {
		cfg.RateLimitPerMin = 30
	}
	mode := strings.ToLower(strings.TrimSpace(cfg.RecordingMode))
	if mode != "all_calls" && mode != "support_only" && mode != "off" {
		mode = "all_calls"
	}
	cfg.RecordingMode = mode

	if err := h.db.WithContext(ctx).Exec(`
		UPDATE call_system_settings SET
			master_enabled = ?,
			allow_guest_to_support = ?,
			allow_customer_to_support = ?,
			allow_customer_to_merchant_preorder = ?,
			allow_customer_to_merchant_order = ?,
			allow_customer_rider_calls = ?,
			allow_merchant_to_support = ?,
			allow_merchant_to_customer = ?,
			allow_merchant_to_rider = ?,
			allow_rider_to_support = ?,
			allow_rider_to_merchant = ?,
			mask_customer_rider_phone = ?,
			mask_customer_merchant_phone = ?,
			recording_mode = ?,
			ring_timeout_sec = ?,
			max_call_duration_min = ?,
			post_delivery_grace_min = ?,
			rate_limit_per_min = ?,
			support_24x7 = ?,
			support_open_hour = ?,
			support_close_hour = ?,
			offline_message_bn = ?,
			updated_at = NOW()
		WHERE id = 1
	`,
		cfg.MasterEnabled,
		cfg.AllowGuestToSupport,
		cfg.AllowCustomerToSupport,
		cfg.AllowCustomerToMerchantPreorder,
		cfg.AllowCustomerToMerchantOrder,
		cfg.AllowCustomerRiderCalls,
		cfg.AllowMerchantToSupport,
		cfg.AllowMerchantToCustomer,
		cfg.AllowMerchantToRider,
		cfg.AllowRiderToSupport,
		cfg.AllowRiderToMerchant,
		cfg.MaskCustomerRiderPhone,
		cfg.MaskCustomerMerchantPhone,
		cfg.RecordingMode,
		cfg.RingTimeoutSec,
		cfg.MaxCallDurationMin,
		cfg.PostDeliveryGraceMin,
		cfg.RateLimitPerMin,
		cfg.Support24x7,
		cfg.SupportOpenHour,
		cfg.SupportCloseHour,
		strings.TrimSpace(cfg.OfflineMessageBn),
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Calling policy updated", h.loadCallSettings(ctx))
}

// AdminUpdateMerchantCallPermissions lets Admin override call receive/outbound permissions for any specific store.
func (h *Handler) AdminUpdateMerchantCallPermissions(w http.ResponseWriter, r *http.Request) {
	mid, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid merchant ID")
		return
	}
	var req struct {
		CallReceiveMode         *string `json:"call_receive_mode"` // inherit | force_on | force_off
		CanReceivePreorderCalls *bool   `json:"can_receive_preorder_calls"`
		CanCallCustomers        *bool   `json:"can_call_customers"`
		CanCallRiders           *bool   `json:"can_call_riders"`
		AcceptsWebCalls         *bool   `json:"accepts_web_calls"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid payload")
		return
	}
	updates := map[string]any{}
	if req.CallReceiveMode != nil {
		m := strings.ToLower(strings.TrimSpace(*req.CallReceiveMode))
		if m != "force_on" && m != "force_off" {
			m = "inherit"
		}
		updates["call_receive_mode"] = m
	}
	if req.CanReceivePreorderCalls != nil {
		updates["can_receive_preorder_calls"] = *req.CanReceivePreorderCalls
	}
	if req.CanCallCustomers != nil {
		updates["can_call_customers"] = *req.CanCallCustomers
	}
	if req.CanCallRiders != nil {
		updates["can_call_riders"] = *req.CanCallRiders
	}
	if req.AcceptsWebCalls != nil {
		updates["accepts_web_calls"] = *req.AcceptsWebCalls
	}
	if len(updates) > 0 {
		_ = h.db.WithContext(r.Context()).Table("merchants").Where("id = ?", mid).Updates(updates).Error
	}
	response.Success(w, http.StatusOK, "Merchant call permissions updated", updates)
}

// AdminToggleUserCallBlock blocks or unblocks a user (Customer, Rider, or Merchant owner) from placing calls.
func (h *Handler) AdminToggleUserCallBlock(w http.ResponseWriter, r *http.Request) {
	uid, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid user ID")
		return
	}
	var req struct {
		Blocked bool `json:"blocked"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid payload")
		return
	}
	_ = h.db.WithContext(r.Context()).Exec(`UPDATE users SET is_call_blocked = ? WHERE id = ?`, req.Blocked, uid).Error
	msg := "User calls unblocked"
	if req.Blocked {
		msg = "User calls blocked"
	}
	response.Success(w, http.StatusOK, msg, map[string]any{"user_id": uid, "is_call_blocked": req.Blocked})
}

// AdminSupervisorJoin lets an Admin join ANY live active call (e.g., Customer↔Rider or Customer↔Store) as a supervisor.
func (h *Handler) AdminSupervisorJoin(w http.ResponseWriter, r *http.Request) {
	callID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid call ID")
		return
	}
	uid := middleware.GetUserID(r)
	ctx := r.Context()

	var call CallSessionDTO
	if res := h.db.WithContext(ctx).Raw(`SELECT `+callSelectCols+` FROM call_sessions WHERE id = ? AND status = 'active' LIMIT 1`, callID).Scan(&call); res.Error != nil || res.RowsAffected == 0 {
		response.Error(w, http.StatusConflict, "This call is no longer active")
		return
	}
	hydrateCallDTO(&call, true)

	supName := "KAZI Supervisor"
	var u struct {
		Name string `gorm:"column:name"`
	}
	if h.db.WithContext(ctx).Raw(`SELECT COALESCE(NULLIF(TRIM(full_name), ''), 'Supervisor') AS name FROM users WHERE id = ? LIMIT 1`, uid).Scan(&u).Error == nil && u.Name != "" {
		supName = u.Name + " (Supervisor)"
	}

	identity := fmt.Sprintf("sup-%s", uid.String()[:8])
	lkURL, token, err := mintLiveKitTokenForRequest(r, call.RoomName, identity, supName)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to mint supervisor token")
		return
	}

	response.Success(w, http.StatusOK, "Joined call as supervisor", map[string]any{
		"call":        call,
		"livekit_url": lkURL,
		"token":       token,
		"room_name":   call.RoomName,
	})
}

// AdminForceEndCall terminates any active or ringing call immediately.
func (h *Handler) AdminForceEndCall(w http.ResponseWriter, r *http.Request) {
	h.EndCall(w, r)
}

func isWithinSupportHours(cfg CallSystemSettings) bool {
	if cfg.Support24x7 {
		return true
	}
	loc := time.FixedZone("BDT", 6*3600)
	hr := time.Now().In(loc).Hour()
	if cfg.SupportOpenHour <= cfg.SupportCloseHour {
		return hr >= cfg.SupportOpenHour && hr <= cfg.SupportCloseHour
	}
	// Overnight window (e.g. 20 -> 4)
	return hr >= cfg.SupportOpenHour || hr <= cfg.SupportCloseHour
}

// hasActiveOrderOrRideBetween checks whether a Customer (custUID) and Rider (drvID) have an active order OR active ride
// (or one delivered/completed within graceMin minutes).
func (h *Handler) hasActiveOrderOrRideBetween(ctx context.Context, custUID, drvID uuid.UUID, graceMin int) bool {
	var ok bool
	if graceMin > 0 {
		_ = h.db.WithContext(ctx).Raw(`
			SELECT (
				EXISTS (
					SELECT 1 FROM orders
					WHERE user_id = ? AND driver_id = ?
					  AND (
					    LOWER(status) NOT IN ('delivered', 'completed', 'cancelled', 'canceled', 'refunded', 'failed')
					    OR updated_at >= NOW() - (? * INTERVAL '1 minute')
					  )
				)
				OR EXISTS (
					SELECT 1 FROM ride_trips
					WHERE rider_id = ? AND driver_id = ?
					  AND (
					    LOWER(status) NOT IN ('completed', 'cancelled', 'canceled', 'failed')
					    OR COALESCE(completed_at, created_at) >= NOW() - (? * INTERVAL '1 minute')
					  )
				)
			)
		`, custUID, drvID, graceMin, custUID, drvID, graceMin).Scan(&ok).Error
	} else {
		_ = h.db.WithContext(ctx).Raw(`
			SELECT (
				EXISTS (
					SELECT 1 FROM orders
					WHERE user_id = ? AND driver_id = ?
					  AND LOWER(status) NOT IN ('delivered', 'completed', 'cancelled', 'canceled', 'refunded', 'failed')
				)
				OR EXISTS (
					SELECT 1 FROM ride_trips
					WHERE rider_id = ? AND driver_id = ?
					  AND LOWER(status) NOT IN ('completed', 'cancelled', 'canceled', 'failed')
				)
			)
		`, custUID, drvID, custUID, drvID).Scan(&ok).Error
	}
	return ok
}

// validateCallGovernance centrally enforces Master Switch, User Call Block, Rate Limits, Support Hours,
// and all 10 Role-to-Role + Per-Merchant Permission Rules. Returns (httpStatus, errorMsgBn); (200, "") means allowed.
func (h *Handler) validateCallGovernance(
	ctx context.Context,
	cfg CallSystemSettings,
	callerID *uuid.UUID,
	callerRole string,
	targetType string,
	targetUserID *uuid.UUID,
	targetMerchantID *uuid.UUID,
	targetDriverID *uuid.UUID,
	orderID *uuid.UUID,
) (int, string) {
	// Admins always have full unrestricted authority
	if callerRole == "admin" {
		return http.StatusOK, ""
	}

	if !cfg.MasterEnabled {
		return http.StatusServiceUnavailable, "In-app calling service is temporarily unavailable"
	}

	// Check user block & rate limit if logged in
	if callerID != nil && *callerID != uuid.Nil {
		var blocked bool
		_ = h.db.WithContext(ctx).Raw(`SELECT COALESCE(is_call_blocked, false) FROM users WHERE id = ? LIMIT 1`, *callerID).Scan(&blocked).Error
		if blocked {
			return http.StatusForbidden, "Calling permissions have been suspended for your account"
		}

		var recentCount int64
		_ = h.db.WithContext(ctx).Raw(`
			SELECT COUNT(*) FROM call_sessions
			WHERE caller_id = ? AND started_at >= NOW() - INTERVAL '1 minute'
		`, *callerID).Scan(&recentCount).Error
		if int(recentCount) >= cfg.RateLimitPerMin {
			return http.StatusTooManyRequests, "Please wait 1 minute before calling again"
		}
	}

	// Calls to Support (Admin)
	if targetType == "admin" {
		if !isWithinSupportHours(cfg) {
			msg := strings.TrimSpace(cfg.OfflineMessageBn)
			if msg == "" {
				msg = "Support line is currently closed"
			}
			return http.StatusConflict, msg
		}
		if callerID == nil {
			if !cfg.AllowGuestToSupport {
				return http.StatusUnauthorized, "Please log in to call support"
			}
			return http.StatusOK, ""
		}
		switch callerRole {
		case "merchant":
			if !cfg.AllowMerchantToSupport {
				return http.StatusForbidden, "Support calls from merchants are currently disabled"
			}
		case "rider":
			if !cfg.AllowRiderToSupport {
				return http.StatusForbidden, "Support calls from riders are currently disabled"
			}
		default:
			if !cfg.AllowCustomerToSupport {
				return http.StatusForbidden, "Customer support calls are currently disabled"
			}
		}
		return http.StatusOK, ""
	}

	// Calls to Merchant (Store)
	if targetType == "merchant" && targetMerchantID != nil {
		var mp struct {
			AcceptsWebCalls         bool   `gorm:"column:accepts_web_calls"`
			CallReceiveMode         string `gorm:"column:call_receive_mode"`
			CanReceivePreorderCalls bool   `gorm:"column:can_receive_preorder_calls"`
		}
		_ = h.db.WithContext(ctx).Raw(`
			SELECT COALESCE(accepts_web_calls, true) AS accepts_web_calls,
			       COALESCE(call_receive_mode, 'inherit') AS call_receive_mode,
			       COALESCE(can_receive_preorder_calls, false) AS can_receive_preorder_calls
			FROM merchants WHERE id = ? LIMIT 1
		`, *targetMerchantID).Scan(&mp)

		effectiveAccept := mp.AcceptsWebCalls
		if mp.CallReceiveMode == "force_on" {
			effectiveAccept = true
		} else if mp.CallReceiveMode == "force_off" {
			effectiveAccept = false
		}
		if !effectiveAccept {
			return http.StatusConflict, "This store is not receiving calls right now"
		}

		if callerRole == "rider" {
			if !cfg.AllowRiderToMerchant {
				return http.StatusForbidden, "Rider-to-store calls are currently disabled"
			}
			if callerID == nil {
				return http.StatusUnauthorized, "Please log in to call the store"
			}
			var hasActive bool
			_ = h.db.WithContext(ctx).Raw(`
				SELECT EXISTS(
					SELECT 1 FROM orders o
					JOIN drivers d ON d.id = o.driver_id
					WHERE d.user_id = ? AND o.merchant_id = ?
					  AND LOWER(o.status) NOT IN ('delivered', 'completed', 'cancelled', 'canceled', 'refunded', 'failed')
				)
			`, *callerID, *targetMerchantID).Scan(&hasActive).Error
			if !hasActive {
				return http.StatusForbidden, "Riders can only call stores with an active pickup order"
			}
			return http.StatusOK, ""
		}

		// Customer -> Merchant: check if they have an active order with this store
		hasActiveStoreOrder := false
		if callerID != nil {
			_ = h.db.WithContext(ctx).Raw(`
				SELECT EXISTS(
					SELECT 1 FROM orders
					WHERE user_id = ? AND merchant_id = ?
					  AND LOWER(status) NOT IN ('delivered', 'completed', 'cancelled', 'canceled', 'refunded', 'failed')
				)
			`, *callerID, *targetMerchantID).Scan(&hasActiveStoreOrder).Error
		}
		if !hasActiveStoreOrder && orderID != nil {
			_ = h.db.WithContext(ctx).Raw(`
				SELECT EXISTS(
					SELECT 1 FROM orders
					WHERE id = ? AND merchant_id = ?
					  AND LOWER(status) NOT IN ('delivered', 'completed', 'cancelled', 'canceled', 'refunded', 'failed')
				)
			`, *orderID, *targetMerchantID).Scan(&hasActiveStoreOrder).Error
		}

		if hasActiveStoreOrder {
			if !cfg.AllowCustomerToMerchantOrder {
				return http.StatusForbidden, "Direct calls to the store are currently disabled — please call support"
			}
			return http.StatusOK, ""
		}

		// Pre-order store inquiry call
		if !cfg.AllowCustomerToMerchantPreorder && !mp.CanReceivePreorderCalls {
			return http.StatusForbidden, "Pre-order calls to this store are disabled — you can call from the tracking page after placing an order"
		}
		return http.StatusOK, ""
	}

	// Calls to Rider
	if targetType == "rider" && targetDriverID != nil {
		if callerID == nil {
			return http.StatusUnauthorized, "Please log in to call the rider"
		}
		if callerRole == "merchant" {
			if !cfg.AllowMerchantToRider {
				return http.StatusForbidden, "Merchant-to-rider calls are currently disabled"
			}
			var merchantAllowed bool
			_ = h.db.WithContext(ctx).Raw(`
				SELECT EXISTS(
					SELECT 1 FROM orders o
					JOIN merchants m ON m.id = o.merchant_id
					WHERE m.user_id = ?
					  AND COALESCE(m.can_call_riders, true) = true
					  AND o.driver_id = ?
					  AND LOWER(o.status) NOT IN ('delivered', 'completed', 'cancelled', 'canceled', 'refunded', 'failed')
				)
			`, *callerID, *targetDriverID).Scan(&merchantAllowed).Error
			if !merchantAllowed {
				return http.StatusForbidden, "Stores can only call the assigned rider of an active order"
			}
			return http.StatusOK, ""
		}

		// Customer -> Rider
		if !cfg.AllowCustomerRiderCalls {
			return http.StatusForbidden, "Direct customer-to-rider calls are currently disabled"
		}
		if !h.hasActiveOrderOrRideBetween(ctx, *callerID, *targetDriverID, cfg.PostDeliveryGraceMin) {
			return http.StatusForbidden, "Riders can only be called during an active delivery or ride"
		}
		return http.StatusOK, ""
	}

	// Calls to Customer
	if targetType == "customer" && targetUserID != nil {
		if callerID == nil {
			return http.StatusUnauthorized, "Please log in to call the customer"
		}
		if callerRole == "merchant" {
			if !cfg.AllowMerchantToCustomer {
				return http.StatusForbidden, "Merchant-to-customer calls are currently disabled"
			}
			var merchantAllowed bool
			_ = h.db.WithContext(ctx).Raw(`
				SELECT EXISTS(
					SELECT 1 FROM orders o
					JOIN merchants m ON m.id = o.merchant_id
					WHERE m.user_id = ?
					  AND COALESCE(m.can_call_customers, true) = true
					  AND o.user_id = ?
					  AND LOWER(o.status) NOT IN ('delivered', 'completed', 'cancelled', 'canceled', 'refunded', 'failed')
				)
			`, *callerID, *targetUserID).Scan(&merchantAllowed).Error
			if !merchantAllowed {
				return http.StatusForbidden, "Stores can only call customers with an active order"
			}
			return http.StatusOK, ""
		}

		if callerRole == "rider" {
			if !cfg.AllowCustomerRiderCalls {
				return http.StatusForbidden, "Direct rider-to-customer calls are currently disabled"
			}
			var drvID uuid.UUID
			_ = h.db.WithContext(ctx).Raw(`SELECT id FROM drivers WHERE user_id = ? LIMIT 1`, *callerID).Scan(&drvID).Error
			if drvID == uuid.Nil || !h.hasActiveOrderOrRideBetween(ctx, *targetUserID, drvID, cfg.PostDeliveryGraceMin) {
				return http.StatusForbidden, "Customers cannot be called after the delivery or ride is completed"
			}
			return http.StatusOK, ""
		}

		return http.StatusForbidden, "You do not have permission to call this customer"
	}

	return http.StatusOK, ""
}
