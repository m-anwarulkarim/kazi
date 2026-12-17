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
	// ManageRiderHeader allows an authorized platform admin to operate inside
	// /rider/* on behalf of a specific rider without logging out of their Admin session.
	ManageRiderHeader = "X-Manage-Rider-ID"
	ManageRiderQuery  = "manage_rider_id"

	// PermRidersManagePanel is the granular RBAC permission for opening/managing
	// a rider's Rider Panel. Admins with riders.edit or drivers.edit also qualify
	// unless this permission is explicitly denied.
	PermRidersManagePanel = "riders.manage_panel"

	ManagedRiderKey contextKey = "managed_rider_access"
)

// ManagedRiderAccess represents a validated admin-override rider context.
type ManagedRiderAccess struct {
	DriverID       uuid.UUID
	DriverUserID   uuid.UUID
	CountryID      *uuid.UUID
	ActedByAdminID uuid.UUID
}

type managedRiderInfo struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	CountryID *uuid.UUID
}

type managedRiderDeps struct {
	resolveAdmin func(ctx context.Context, userID uuid.UUID, role string) (*AdminAccess, error)
	loadRider    func(ctx context.Context, targetID uuid.UUID) (*managedRiderInfo, error)
}

// GetManagedRiderAccess returns the validated admin-override rider context attached
// by ResolveManagedRider, or nil if the request is not operating in admin rider-manage mode.
func GetManagedRiderAccess(ctx context.Context) *ManagedRiderAccess {
	if ctx == nil {
		return nil
	}
	if v := ctx.Value(ManagedRiderKey); v != nil {
		if acc, ok := v.(*ManagedRiderAccess); ok && acc != nil && acc.DriverID != uuid.Nil {
			return acc
		}
	}
	return nil
}

// GetManagedRiderID returns the validated managed driver UUID from context if present.
func GetManagedRiderID(ctx context.Context) (uuid.UUID, bool) {
	if acc := GetManagedRiderAccess(ctx); acc != nil {
		return acc.DriverID, true
	}
	return uuid.Nil, false
}

// GetManagedRiderUserID returns the managed driver's backing user UUID from context if present.
func GetManagedRiderUserID(ctx context.Context) (uuid.UUID, bool) {
	if acc := GetManagedRiderAccess(ctx); acc != nil && acc.DriverUserID != uuid.Nil {
		return acc.DriverUserID, true
	}
	return uuid.Nil, false
}

// CanAdminManageRiderPanel enforces super_admin OR active admin with
// riders.manage_panel / riders.edit / drivers.edit (and no explicit deny on riders.manage_panel).
func CanAdminManageRiderPanel(acc *AdminAccess) bool {
	if acc == nil || acc.Status != "active" {
		return false
	}
	if acc.UserRole == "super_admin" {
		return true
	}
	if HasExplicitDeny(acc.DeniedPermissions, PermRidersManagePanel) {
		return false
	}
	return HasPermissionWithDeny(acc.Permissions, acc.DeniedPermissions, PermRidersManagePanel) ||
		HasPermissionWithDeny(acc.Permissions, acc.DeniedPermissions, "riders.edit") ||
		HasPermissionWithDeny(acc.Permissions, acc.DeniedPermissions, "drivers.edit")
}

// WithManagedRiderAccess attaches a validated ManagedRiderAccess into ctx (useful in tests & internal callers).
func WithManagedRiderAccess(ctx context.Context, acc *ManagedRiderAccess) context.Context {
	return context.WithValue(ctx, ManagedRiderKey, acc)
}

// ResolveManagedRider validates X-Manage-Rider-ID (or ?manage_rider_id= for WebSocket/SSE)
// for authenticated requests. Enforces strict RBAC + country scope for admins and blocks
// cross-rider spoofing (IDOR) for non-admin accounts.
func ResolveManagedRider(db *gorm.DB, rdb *redis.Client) func(http.Handler) http.Handler {
	deps := managedRiderDeps{
		resolveAdmin: func(ctx context.Context, userID uuid.UUID, role string) (*AdminAccess, error) {
			if db == nil {
				return nil, nil
			}
			return ResolveAdminAccess(ctx, db, rdb, userID, role)
		},
		loadRider: func(ctx context.Context, targetID uuid.UUID) (*managedRiderInfo, error) {
			if db == nil {
				return nil, nil
			}
			var row struct {
				ID        uuid.UUID  `gorm:"column:id"`
				UserID    uuid.UUID  `gorm:"column:user_id"`
				CountryID *uuid.UUID `gorm:"column:country_id"`
			}
			if err := db.WithContext(ctx).Raw(
				`SELECT id, user_id, country_id FROM drivers WHERE (id = ? OR user_id = ?) AND deleted_at IS NULL LIMIT 1`,
				targetID, targetID,
			).Scan(&row).Error; err != nil {
				return nil, err
			}
			if row.ID == uuid.Nil {
				return nil, nil
			}
			return &managedRiderInfo{ID: row.ID, UserID: row.UserID, CountryID: row.CountryID}, nil
		},
	}
	return resolveManagedRiderWithDeps(deps)
}

func resolveManagedRiderWithDeps(deps managedRiderDeps) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			raw := strings.TrimSpace(r.Header.Get(ManageRiderHeader))
			if raw == "" {
				raw = strings.TrimSpace(r.URL.Query().Get(ManageRiderQuery))
			}
			if raw == "" {
				next.ServeHTTP(w, r)
				return
			}

			targetID, err := uuid.Parse(raw)
			if err != nil || targetID == uuid.Nil {
				response.Error(w, http.StatusBadRequest, "Invalid X-Manage-Rider-ID header")
				return
			}

			userID := GetUserID(r)
			if userID == uuid.Nil {
				response.Error(w, http.StatusUnauthorized, "Authentication required for rider management context")
				return
			}

			userRole := strings.ToLower(strings.TrimSpace(GetUserRole(r)))
			if userRole != "admin" && userRole != "super_admin" {
				// Non-admin callers may never spoof another rider via X-Manage-Rider-ID.
				rider, rErr := deps.loadRider(r.Context(), targetID)
				if rErr != nil || rider == nil || rider.UserID != userID {
					response.Error(w, http.StatusForbidden, "Forbidden: you do not have access to manage this rider")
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
			if !CanAdminManageRiderPanel(adminAcc) {
				response.Error(w, http.StatusForbidden, "Forbidden: missing permission to manage rider panels")
				return
			}

			rider, err := deps.loadRider(r.Context(), targetID)
			if err != nil {
				response.Error(w, http.StatusInternalServerError, "Failed to load target rider")
				return
			}
			if rider == nil {
				response.Error(w, http.StatusNotFound, "Target rider not found")
				return
			}

			if !adminAcc.IsGlobalScope && rider.CountryID != nil {
				allowed := false
				for _, cid := range adminAcc.ScopedCountryIDs {
					if cid == *rider.CountryID {
						allowed = true
						break
					}
				}
				if !allowed {
					response.Error(w, http.StatusForbidden, "Forbidden: target rider is outside your country scope")
					return
				}
			}

			managed := &ManagedRiderAccess{
				DriverID:       rider.ID,
				DriverUserID:   rider.UserID,
				CountryID:      rider.CountryID,
				ActedByAdminID: userID,
			}
			ctx := WithManagedRiderAccess(r.Context(), managed)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
