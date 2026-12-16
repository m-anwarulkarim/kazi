package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

const (
	// ManageMerchantHeader allows an authorized platform admin to operate inside
	// /merchant/* on behalf of a specific store without logging out of their Admin session.
	ManageMerchantHeader = "X-Manage-Merchant-ID"
	ManageMerchantQuery  = "manage_merchant_id"

	// PermMerchantsManagePanel is the granular RBAC permission for opening/managing
	// a store's Merchant Panel. Admins with merchants.edit also qualify unless this
	// permission is explicitly denied.
	PermMerchantsManagePanel = "merchants.manage_panel"

	ManagedMerchantKey contextKey = "managed_merchant_access"
)

type managedStoreInfo struct {
	ID        uuid.UUID
	CountryID *uuid.UUID
}

type managedMerchantDeps struct {
	resolveAdmin    func(ctx context.Context, userID uuid.UUID, role string) (*AdminAccess, error)
	resolveMerchant func(ctx context.Context, userID, targetID uuid.UUID) (*MerchantStaffAccess, error)
	loadStore       func(ctx context.Context, targetID uuid.UUID) (*managedStoreInfo, error)
}

// GetManagedMerchantAccess returns the validated admin-override store context attached
// by ResolveManagedMerchant, or nil if the request is not operating in admin store-manage mode.
func GetManagedMerchantAccess(ctx context.Context) *MerchantStaffAccess {
	if ctx == nil {
		return nil
	}
	if v := ctx.Value(ManagedMerchantKey); v != nil {
		if acc, ok := v.(*MerchantStaffAccess); ok && acc != nil && acc.MerchantID != uuid.Nil {
			return acc
		}
	}
	return nil
}

// GetManagedMerchantID returns the validated managed merchant UUID from context if present.
func GetManagedMerchantID(ctx context.Context) (uuid.UUID, bool) {
	if acc := GetManagedMerchantAccess(ctx); acc != nil {
		return acc.MerchantID, true
	}
	return uuid.Nil, false
}

// HasExplicitDeny reports whether any deny rule covers the given permission.
func HasExplicitDeny(denied []string, perm string) bool {
	for _, d := range denied {
		if matchSinglePerm(d, perm) {
			return true
		}
	}
	return false
}

// CanAdminManageMerchantPanel enforces super_admin OR active admin with
// merchants.manage_panel / merchants.edit (and no explicit deny on merchants.manage_panel).
func CanAdminManageMerchantPanel(acc *AdminAccess) bool {
	if acc == nil || acc.Status != "active" {
		return false
	}
	if acc.UserRole == "super_admin" {
		return true
	}
	if HasExplicitDeny(acc.DeniedPermissions, PermMerchantsManagePanel) {
		return false
	}
	return HasPermissionWithDeny(acc.Permissions, acc.DeniedPermissions, PermMerchantsManagePanel) ||
		HasPermissionWithDeny(acc.Permissions, acc.DeniedPermissions, "merchants.edit")
}

// WithManagedMerchantAccess attaches a validated MerchantStaffAccess into ctx (useful in tests & internal callers).
func WithManagedMerchantAccess(ctx context.Context, acc *MerchantStaffAccess) context.Context {
	return context.WithValue(ctx, ManagedMerchantKey, acc)
}

// ResolveManagedMerchant validates X-Manage-Merchant-ID (or ?manage_merchant_id= for WebSocket/SSE)
// for authenticated requests. It enforces strict RBAC + country scope for admins and blocks
// cross-store spoofing (IDOR) for non-admin accounts.
func ResolveManagedMerchant(db *gorm.DB, rdb *redis.Client) func(http.Handler) http.Handler {
	deps := managedMerchantDeps{
		resolveAdmin: func(ctx context.Context, userID uuid.UUID, role string) (*AdminAccess, error) {
			if db == nil {
				return nil, nil
			}
			return ResolveAdminAccess(ctx, db, rdb, userID, role)
		},
		resolveMerchant: func(ctx context.Context, userID, targetID uuid.UUID) (*MerchantStaffAccess, error) {
			if db == nil {
				return nil, nil
			}
			return ResolveMerchantAccess(ctx, db, userID, targetID)
		},
		loadStore: func(ctx context.Context, targetID uuid.UUID) (*managedStoreInfo, error) {
			if db == nil {
				return nil, nil
			}
			var row struct {
				ID        uuid.UUID  `gorm:"column:id"`
				CountryID *uuid.UUID `gorm:"column:country_id"`
			}
			if err := db.WithContext(ctx).Raw(
				`SELECT id, country_id FROM merchants WHERE id = ? AND deleted_at IS NULL LIMIT 1`,
				targetID,
			).Scan(&row).Error; err != nil {
				return nil, err
			}
			if row.ID == uuid.Nil {
				return nil, nil
			}
			return &managedStoreInfo{ID: row.ID, CountryID: row.CountryID}, nil
		},
	}
	return resolveManagedMerchantWithDeps(deps)
}

func resolveManagedMerchantWithDeps(deps managedMerchantDeps) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			raw := strings.TrimSpace(r.Header.Get(ManageMerchantHeader))
			if raw == "" {
				raw = strings.TrimSpace(r.URL.Query().Get(ManageMerchantQuery))
			}
			if raw == "" {
				next.ServeHTTP(w, r)
				return
			}

			targetMerchantID, err := uuid.Parse(raw)
			if err != nil || targetMerchantID == uuid.Nil {
				response.Error(w, http.StatusBadRequest, "Invalid X-Manage-Merchant-ID header")
				return
			}

			userID := GetUserID(r)
			if userID == uuid.Nil {
				response.Error(w, http.StatusUnauthorized, "Authentication required for store management context")
				return
			}

			userRole := strings.ToLower(strings.TrimSpace(GetUserRole(r)))
			if userRole != "admin" && userRole != "super_admin" {
				// Non-admin callers may never spoof another store via X-Manage-Merchant-ID.
				ownAcc, rErr := deps.resolveMerchant(r.Context(), userID, targetMerchantID)
				if rErr != nil || ownAcc == nil || ownAcc.Status != "active" || ownAcc.MerchantID != targetMerchantID {
					response.Error(w, http.StatusForbidden, "Forbidden: you do not have access to manage this store")
					return
				}
				next.ServeHTTP(w, r)
				return
			}

			adminAcc, err := deps.resolveAdmin(r.Context(), userID, userRole)
			if err != nil {
				response.Error(w, http.StatusInternalServerError, "Failed to resolve admin permissions")
				return
			}
			if !CanAdminManageMerchantPanel(adminAcc) {
				response.Error(w, http.StatusForbidden, "Forbidden: missing permission to manage store merchant panels")
				return
			}

			store, err := deps.loadStore(r.Context(), targetMerchantID)
			if err != nil {
				response.Error(w, http.StatusInternalServerError, "Failed to load target store")
				return
			}
			if store == nil || store.ID == uuid.Nil {
				response.Error(w, http.StatusNotFound, "Target store not found")
				return
			}

			// Enforce country scope for non-global admins.
			if !adminAcc.IsGlobalScope && len(adminAcc.ScopedCountryIDs) > 0 {
				allowed := false
				if store.CountryID != nil && *store.CountryID != uuid.Nil {
					for _, cid := range adminAcc.ScopedCountryIDs {
						if cid == *store.CountryID {
							allowed = true
							break
						}
					}
				}
				if !allowed {
					response.Error(w, http.StatusForbidden, "Forbidden: target store is outside your assigned country scope")
					return
				}
			}

			managed := &MerchantStaffAccess{
				MerchantID:     store.ID,
				Role:           "owner",
				IsOwner:        true,
				Status:         "active",
				Permissions:    []string{"*"},
				ActedByAdminID: userID,
			}
			ctx := WithManagedMerchantAccess(r.Context(), managed)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
