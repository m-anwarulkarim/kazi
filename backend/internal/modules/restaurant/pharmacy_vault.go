package restaurant

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

// isPharmacyMerchant reports whether the merchant runs the pharmacy preset: either the built-in
// "pharmacy" type or an admin-created type whose base_type is pharmacy.
func isPharmacyMerchant(ctx context.Context, db *gorm.DB, m *models.Merchant) bool {
	if m == nil || m.BusinessType == nil {
		return false
	}
	bt := strings.ToLower(strings.TrimSpace(*m.BusinessType))
	if bt == "pharmacy" {
		return true
	}
	var base string
	_ = db.WithContext(ctx).Raw(`SELECT base_type FROM business_types WHERE slug = ?`, bt).Scan(&base).Error
	return base == "pharmacy"
}

// ensurePharmacyCode lazily creates the merchant's pharmacy code the first time it is needed,
// so the dashboard never has to show a placeholder. It returns the (possibly new) code, or "".
func ensurePharmacyCode(ctx context.Context, db *gorm.DB, m *models.Merchant) string {
	if m == nil {
		return ""
	}
	if m.PharmacyCode != nil && strings.TrimSpace(*m.PharmacyCode) != "" {
		return strings.TrimSpace(*m.PharmacyCode)
	}
	if db == nil || !isPharmacyMerchant(ctx, db, m) {
		return ""
	}
	code := generatePharmacyCode()
	if err := db.WithContext(ctx).Model(&models.Merchant{}).Where("id = ?", m.ID).Update("pharmacy_code", code).Error; err != nil {
		return ""
	}
	m.PharmacyCode = &code
	return code
}

type pharmacyOrderRow struct {
	ID              uuid.UUID `json:"id" gorm:"column:id"`
	OrderNumber     string    `json:"order_number" gorm:"column:order_number"`
	Status          string    `json:"status" gorm:"column:status"`
	TotalAmount     int64     `json:"total_amount_minor" gorm:"column:total_amount"`
	ItemsCount      int       `json:"items_count" gorm:"column:items_count"`
	HasPrescription bool      `json:"has_prescription" gorm:"column:has_prescription"`
	SealedBagReady  bool      `json:"sealed_bag_ready" gorm:"column:sealed_bag_ready"`
	CreatedAt       time.Time `json:"created_at" gorm:"column:created_at"`
}

// PharmacyOrders lists the merchant's orders for the Prescription Vault. By default only orders
// that carry a prescription are returned; scope=all returns every order.
func (h *RestaurantHandler) PharmacyOrders(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := middleware.GetUserID(r)
		if userID == uuid.Nil {
			response.Error(w, http.StatusUnauthorized, "Unauthorized")
			return
		}
		access, err := h.service.ResolveMerchantAccess(r.Context(), userID)
		if err != nil || access == nil {
			response.Error(w, http.StatusForbidden, "Merchant access required")
			return
		}
		onlyRx := r.URL.Query().Get("scope") != "all"
		limit := 100

		var rows []pharmacyOrderRow
		err = db.WithContext(r.Context()).Raw(`
			SELECT o.id, o.order_number, o.status, o.total_amount, o.created_at,
			       (SELECT COUNT(*) FROM order_items oi WHERE oi.order_id = o.id) AS items_count,
			       (COALESCE(o.prescription_url, '') <> '') AS has_prescription,
			       COALESCE((o.metadata->>'sealed_bag_ready')::boolean, false) AS sealed_bag_ready
			FROM orders o
			WHERE o.merchant_id = ?
			  AND (? = false OR COALESCE(o.prescription_url, '') <> '')
			ORDER BY o.created_at DESC
			LIMIT ?`, access.MerchantID, onlyRx, limit).Scan(&rows).Error
		if err != nil {
			response.Error(w, http.StatusInternalServerError, "Failed to load pharmacy orders")
			return
		}
		response.Success(w, http.StatusOK, "Pharmacy orders", rows)
	}
}

// SetSealedBag stores the "Sealed Bag Ready" flag on the order so it survives refreshes and is
// visible to everyone handling the order.
func (h *RestaurantHandler) SetSealedBag(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := middleware.GetUserID(r)
		if userID == uuid.Nil {
			response.Error(w, http.StatusUnauthorized, "Unauthorized")
			return
		}
		access, err := h.service.ResolveMerchantAccess(r.Context(), userID)
		if err != nil || access == nil {
			response.Error(w, http.StatusForbidden, "Merchant access required")
			return
		}
		var req struct {
			OrderID string `json:"order_id"`
			Ready   bool   `json:"ready"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.Error(w, http.StatusBadRequest, "Invalid request body")
			return
		}
		orderID, err := uuid.Parse(strings.TrimSpace(req.OrderID))
		if err != nil {
			response.Error(w, http.StatusBadRequest, "Invalid order_id")
			return
		}
		patch, _ := json.Marshal(map[string]interface{}{
			"sealed_bag_ready": req.Ready,
			"sealed_bag_by":    userID.String(),
			"sealed_bag_at":    time.Now().UTC().Format(time.RFC3339),
		})
		res := db.WithContext(r.Context()).Exec(`
			UPDATE orders SET metadata = COALESCE(metadata, '{}'::jsonb) || ?::jsonb, updated_at = now()
			WHERE id = ? AND merchant_id = ?`, string(patch), orderID, access.MerchantID)
		if res.Error != nil {
			response.Error(w, http.StatusInternalServerError, "Failed to update sealed bag status")
			return
		}
		if res.RowsAffected == 0 {
			response.Error(w, http.StatusNotFound, "Order not found")
			return
		}
		response.Success(w, http.StatusOK, "Sealed bag status updated", map[string]interface{}{
			"order_id": orderID, "sealed_bag_ready": req.Ready,
		})
	}
}

// ── Vault access mode ───────────────────────────────────────────────────────────────────────
//
// How a pharmacist opens a prescription is a per-store choice (merchants.config.prescription_vault_mode):
//
//	code    – the pharmacy code is required for every prescription (strictest)
//	session – the code is required once, then the vault stays unlocked for 30 minutes (default)
//	open    – no code; the signed-in merchant account is enough (every unlock is still audit-logged)
const (
	vaultModeCode    = "code"
	vaultModeSession = "session"
	vaultModeOpen    = "open"

	vaultSessionTTL = 30 * time.Minute
)

func normalizeVaultMode(m string) string {
	switch strings.ToLower(strings.TrimSpace(m)) {
	case vaultModeCode, vaultModeOpen:
		return strings.ToLower(strings.TrimSpace(m))
	default:
		return vaultModeSession
	}
}

func vaultModeFor(ctx context.Context, db *gorm.DB, merchantID uuid.UUID) string {
	var mode string
	_ = db.WithContext(ctx).Raw(`SELECT COALESCE(config->>'prescription_vault_mode', '') FROM merchants WHERE id = ?`, merchantID).Scan(&mode).Error
	return normalizeVaultMode(mode)
}

var (
	vaultSessMu sync.Mutex
	vaultSess   = map[string]time.Time{}
)

func vaultSessionKey(merchantID, userID uuid.UUID) string {
	return "pharm_vault:" + merchantID.String() + ":" + userID.String()
}

func (h *RestaurantHandler) vaultSessionActive(ctx context.Context, merchantID, userID uuid.UUID) bool {
	key := vaultSessionKey(merchantID, userID)
	if h.rdb != nil {
		if n, err := h.rdb.Exists(ctx, key).Result(); err == nil {
			return n > 0
		}
	}
	vaultSessMu.Lock()
	defer vaultSessMu.Unlock()
	exp, ok := vaultSess[key]
	return ok && time.Now().Before(exp)
}

func (h *RestaurantHandler) startVaultSession(ctx context.Context, merchantID, userID uuid.UUID) {
	key := vaultSessionKey(merchantID, userID)
	if h.rdb != nil {
		if err := h.rdb.Set(ctx, key, "1", vaultSessionTTL).Err(); err == nil {
			return
		}
	}
	vaultSessMu.Lock()
	vaultSess[key] = time.Now().Add(vaultSessionTTL)
	vaultSessMu.Unlock()
}

func (h *RestaurantHandler) clearVaultSession(ctx context.Context, merchantID, userID uuid.UUID) {
	key := vaultSessionKey(merchantID, userID)
	if h.rdb != nil {
		_ = h.rdb.Del(ctx, key).Err()
	}
	vaultSessMu.Lock()
	delete(vaultSess, key)
	vaultSessMu.Unlock()
}

// logVaultAccess records who opened which prescription (medical data: every access is auditable).
func logVaultAccess(ctx context.Context, db *gorm.DB, orderID, merchantID, userID uuid.UUID, how string) {
	ensurePrescriptionLogsTable(db)
	var name string
	_ = db.WithContext(ctx).Raw(`SELECT COALESCE(NULLIF(full_name, ''), phone, 'Staff') FROM users WHERE id = ?`, userID).Scan(&name).Error
	_ = db.WithContext(ctx).Exec(`
		INSERT INTO prescription_edit_logs (order_id, merchant_id, edited_by_user_id, edited_by_name, action_type, reason)
		VALUES (?, ?, ?, ?, 'unlock', ?)`, orderID, merchantID, userID, name, how).Error
}

// VaultSettings returns the store's vault mode plus whether this user's session is currently unlocked.
func (h *RestaurantHandler) VaultSettings(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := middleware.GetUserID(r)
		access, err := h.service.ResolveMerchantAccess(r.Context(), userID)
		if userID == uuid.Nil || err != nil || access == nil {
			response.Error(w, http.StatusForbidden, "Merchant access required")
			return
		}
		mode := vaultModeFor(r.Context(), db, access.MerchantID)
		response.Success(w, http.StatusOK, "Vault settings", map[string]interface{}{
			"mode":            mode,
			"session_minutes": int(vaultSessionTTL.Minutes()),
			"session_active":  mode == vaultModeOpen || h.vaultSessionActive(r.Context(), access.MerchantID, userID),
			"can_edit":        access.IsOwner(),
		})
	}
}

// UpdateVaultSettings lets the store owner choose the access mode.
func (h *RestaurantHandler) UpdateVaultSettings(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := middleware.GetUserID(r)
		access, err := h.service.ResolveMerchantAccess(r.Context(), userID)
		if userID == uuid.Nil || err != nil || access == nil {
			response.Error(w, http.StatusForbidden, "Merchant access required")
			return
		}
		if !access.IsOwner() {
			response.Error(w, http.StatusForbidden, "Only the store owner can change prescription access")
			return
		}
		var req struct {
			Mode string `json:"mode"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.Error(w, http.StatusBadRequest, "Invalid request body")
			return
		}
		mode := strings.ToLower(strings.TrimSpace(req.Mode))
		if mode != vaultModeCode && mode != vaultModeSession && mode != vaultModeOpen {
			response.Error(w, http.StatusBadRequest, "mode must be code, session or open")
			return
		}
		if err := db.WithContext(r.Context()).Exec(`
			UPDATE merchants
			SET config = jsonb_set(COALESCE(config, '{}'::jsonb), '{prescription_vault_mode}', to_jsonb(?::text)), updated_at = now()
			WHERE id = ?`, mode, access.MerchantID).Error; err != nil {
			response.Error(w, http.StatusInternalServerError, "Failed to save setting")
			return
		}
		h.clearVaultSession(r.Context(), access.MerchantID, userID)
		response.Success(w, http.StatusOK, "Vault settings updated", map[string]interface{}{"mode": mode})
	}
}

// LockVault ends the current user's unlocked session immediately.
func (h *RestaurantHandler) LockVault() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := middleware.GetUserID(r)
		access, err := h.service.ResolveMerchantAccess(r.Context(), userID)
		if userID == uuid.Nil || err != nil || access == nil {
			response.Error(w, http.StatusForbidden, "Merchant access required")
			return
		}
		h.clearVaultSession(r.Context(), access.MerchantID, userID)
		response.Success(w, http.StatusOK, "Vault locked", nil)
	}
}
