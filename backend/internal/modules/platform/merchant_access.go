package platform

import (
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

// Merchant access resolution shared by every /restaurants/my/* endpoint in this package.
//
// Who may act for a merchant:
//   - admin / super_admin: only for a merchant they NAME explicitly (query ?merchant_id= or a JSON
//     merchant_id field) that exists. They are never silently mapped to "the oldest merchant".
//   - the merchant owner (merchants.user_id) - role "owner";
//   - an active merchant_staff row with role manager | cashier | kitchen.
//
// Per-endpoint role rules (documented here, enforced by merchantFixGate):
//
//	nearby-riders        owner, manager, cashier, kitchen, admin
//	dispatch-rider       owner, manager, cashier, kitchen, admin  (kitchen may call a rider for a ready order)
//	book-rider (paid)    owner, manager, cashier, admin           (kitchen must not spend money)
//	book-rider/estimate  owner, manager, cashier, admin           (same as booking; read-only fee preview)
//	rider-requests       owner, manager, cashier, admin           (contains customer phones and fees)
//	legacy resolveMerchantID callers (ads, catalog): owner, manager, admin
const (
	merchantFixRoleOwner   = "owner"
	merchantFixRoleAdmin   = "admin"
	merchantFixRoleManager = "manager"
	merchantFixRoleCashier = "cashier"
	merchantFixRoleKitchen = "kitchen"
	merchantFixRoleStaff   = "staff"
)

type merchantFixAccess struct {
	MerchantID uuid.UUID
	Role       string // owner | manager | cashier | kitchen | admin
	IsAdmin    bool   // caller is a platform admin (MerchantID may still be Nil: merchant not named)
}

func merchantFixIsAdminRole(role string) bool {
	role = strings.ToLower(strings.TrimSpace(role))
	return role == "admin" || role == "super_admin"
}

// merchantFixAccessFor resolves the merchant the caller acts for. bodyMerchantID is the optional
// merchant_id sent in a JSON body (admins only); the query parameter is always honoured as well.
func (h *Handler) merchantFixAccessFor(r *http.Request, bodyMerchantID string) merchantFixAccess {
	uid := middleware.GetUserID(r)
	if uid == uuid.Nil {
		return merchantFixAccess{}
	}
	ctx := r.Context()
	if mid, ok := middleware.GetManagedMerchantID(ctx); ok {
		return merchantFixAccess{
			MerchantID: mid,
			Role:       merchantFixRoleAdmin,
			IsAdmin:    true,
		}
	}
	acc := merchantFixAccess{IsAdmin: merchantFixIsAdminRole(middleware.GetUserRole(r))}

	if acc.IsAdmin {
		raw := strings.TrimSpace(r.URL.Query().Get("merchant_id"))
		if raw == "" {
			raw = strings.TrimSpace(bodyMerchantID)
		}
		if raw != "" {
			id, err := uuid.Parse(raw)
			if err != nil {
				return acc
			}
			var found struct {
				ID uuid.UUID `gorm:"column:id"`
			}
			_ = h.db.WithContext(ctx).Raw(`SELECT id FROM merchants WHERE id = ? AND deleted_at IS NULL`, id).Scan(&found)
			if found.ID != uuid.Nil {
				acc.MerchantID, acc.Role = found.ID, merchantFixRoleAdmin
			}
			return acc // an admin who named a merchant never falls back to something else
		}
	}

	var owned struct {
		ID uuid.UUID `gorm:"column:id"`
	}
	_ = h.db.WithContext(ctx).Raw(`SELECT id FROM merchants WHERE user_id = ? AND deleted_at IS NULL ORDER BY created_at ASC LIMIT 1`, uid).Scan(&owned)
	if owned.ID != uuid.Nil {
		acc.MerchantID, acc.Role = owned.ID, merchantFixRoleOwner
		return acc
	}

	var staff struct {
		MerchantID uuid.UUID `gorm:"column:merchant_id"`
		Role       string    `gorm:"column:role"`
	}
	_ = h.db.WithContext(ctx).Raw(`
		SELECT ms.merchant_id, ms.role
		FROM merchant_staff ms
		JOIN merchants m ON m.id = ms.merchant_id AND m.deleted_at IS NULL
		WHERE ms.user_id = ? AND ms.is_active = true AND COALESCE(ms.status, 'active') = 'active'
		ORDER BY ms.created_at ASC LIMIT 1`, uid).Scan(&staff)
	if staff.MerchantID != uuid.Nil {
		acc.MerchantID, acc.Role = staff.MerchantID, staff.Role
	}
	return acc
}

// merchantFixAccessForOrderMerchant reports the caller's role for one specific merchant (used by
// order-scoped endpoints, where the order - not the caller - decides the merchant). Admins are
// allowed for any merchant because the order id already identifies it unambiguously.
func (h *Handler) merchantFixRoleFor(r *http.Request, merchantID uuid.UUID) (role string, ok bool) {
	uid := middleware.GetUserID(r)
	if uid == uuid.Nil || merchantID == uuid.Nil {
		return "", false
	}
	if merchantFixIsAdminRole(middleware.GetUserRole(r)) {
		return merchantFixRoleAdmin, true
	}
	ctx := r.Context()
	var owns int64
	_ = h.db.WithContext(ctx).Raw(`SELECT COUNT(*) FROM merchants WHERE id = ? AND user_id = ? AND deleted_at IS NULL`, merchantID, uid).Scan(&owns)
	if owns > 0 {
		return merchantFixRoleOwner, true
	}
	var st string
	_ = h.db.WithContext(ctx).Raw(`
		SELECT ms.role FROM merchant_staff ms
		JOIN merchants m ON m.id = ms.merchant_id AND m.deleted_at IS NULL
		WHERE ms.merchant_id = ? AND ms.user_id = ? AND ms.is_active = true AND COALESCE(ms.status, 'active') = 'active'
		LIMIT 1`, merchantID, uid).Scan(&st)
	if st != "" {
		return st, true
	}
	return "", false
}

// resolveMerchantID keeps its historical signature for the callers in the ads/catalog files. It
// returns the merchant for the owner, an active manager, or an admin who named a merchant; cashiers
// and kitchen staff get Nil there (they have no catalog/ads rights).
func (h *Handler) resolveMerchantID(r *http.Request) uuid.UUID {
	acc := h.merchantFixAccessFor(r, "")
	switch acc.Role {
	case merchantFixRoleOwner, merchantFixRoleManager, merchantFixRoleAdmin:
		return acc.MerchantID
	}
	return uuid.Nil
}

func merchantFixBi(en, bn string) string { return en + " | " + bn }

func merchantFixFail(w http.ResponseWriter, status int, code, en, bn string) {
	response.Error(w, status, merchantFixBi(en, bn), map[string]interface{}{"code": code})
}

// merchantFixInternal logs the real error and returns a generic bilingual 500.
func merchantFixInternal(w http.ResponseWriter, op string, err error) {
	merchantFixLog(op, err)
	merchantFixFail(w, http.StatusInternalServerError, "internal",
		"Something went wrong. Please try again.", "")
}

// merchantFixDeny writes the 400/403 for a caller with no resolvable merchant.
func merchantFixDeny(w http.ResponseWriter, isAdmin bool) {
	if isAdmin {
		merchantFixFail(w, http.StatusBadRequest, "merchant_required",
			"Admins must name an existing merchant (merchant_id)", "")
		return
	}
	merchantFixFail(w, http.StatusForbidden, "no_merchant",
		"No restaurant is linked to this account", "")
}

// merchantFixGate returns true when acc resolved to a merchant and its role is allowed; otherwise it
// writes the error response and returns false.
func merchantFixGate(w http.ResponseWriter, acc merchantFixAccess, allowed ...string) bool {
	if acc.MerchantID == uuid.Nil {
		merchantFixDeny(w, acc.IsAdmin)
		return false
	}
	if acc.Role == merchantFixRoleAdmin {
		return true
	}
	for _, a := range allowed {
		if a == acc.Role {
			return true
		}
	}
	merchantFixFail(w, http.StatusForbidden, "staff_forbidden",
		"Your role does not have access to this action", "")
	return false
}
