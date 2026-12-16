package middleware

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/kazi/delivery-platform/internal/shared/response"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

const (
	AdminAccessKey    contextKey = "admin_access"
	MerchantAccessKey contextKey = "merchant_access"

	adminRBACCachePrefix = "rbac:admin:"
	adminRBACCacheTTL    = 60 * time.Second
)

// AdminAccess represents a resolved admin/staff member's effective RBAC profile.
type AdminAccess struct {
	UserID            uuid.UUID   `json:"user_id"`
	UserRole          string      `json:"user_role"` // admin | super_admin
	Status            string      `json:"status"`    // active | invited | suspended
	AdminRoles        []string    `json:"admin_roles"`
	Permissions       []string    `json:"permissions"`
	DeniedPermissions []string    `json:"denied_permissions"`
	ScopedCountryIDs  []uuid.UUID `json:"scoped_country_ids"`
	IsGlobalScope     bool        `json:"is_global_scope"`
}

// MerchantStaffAccess represents a resolved merchant owner or staff member's access to a store.
type MerchantStaffAccess struct {
	MerchantID     uuid.UUID `json:"merchant_id"`
	Role           string    `json:"role"` // owner | manager | cashier | kitchen | pharmacist | dispense | packer | staff
	IsOwner        bool      `json:"is_owner"`
	Status         string    `json:"status"` // active | invited | suspended
	Permissions    []string  `json:"permissions"`
	ActedByAdminID uuid.UUID `json:"acted_by_admin_id,omitempty"`
}

// GetAdminAccess retrieves AdminAccess attached by RequireAdminPermission.
func GetAdminAccess(r *http.Request) *AdminAccess {
	if v := r.Context().Value(AdminAccessKey); v != nil {
		if a, ok := v.(*AdminAccess); ok {
			return a
		}
	}
	return nil
}

// GetMerchantAccess retrieves MerchantStaffAccess attached by RequireMerchantPermission.
func GetMerchantAccess(r *http.Request) *MerchantStaffAccess {
	if v := r.Context().Value(MerchantAccessKey); v != nil {
		if a, ok := v.(*MerchantStaffAccess); ok {
			return a
		}
	}
	return nil
}

// normalizePerm canonicalizes legacy action aliases (read->view, write->edit, manage->*).
func normalizePerm(p string) string {
	p = strings.ToLower(strings.TrimSpace(p))
	if p == "" || p == "*" {
		return p
	}
	parts := strings.Split(p, ".")
	last := parts[len(parts)-1]
	switch last {
	case "read":
		parts[len(parts)-1] = "view"
	case "write":
		parts[len(parts)-1] = "edit"
	case "manage":
		parts[len(parts)-1] = "*"
	}
	return strings.Join(parts, ".")
}

// matchSinglePerm reports whether a single granted pattern covers a required permission.
// Supports "*", "module.*", "module.sub.*", and exact "module.action" (with read/view, write/edit aliases).
func matchSinglePerm(granted, required string) bool {
	g := normalizePerm(granted)
	req := normalizePerm(required)
	if g == "" || req == "" {
		return false
	}
	if g == "*" || g == req {
		return true
	}
	if strings.HasSuffix(g, ".*") {
		prefix := strings.TrimSuffix(g, ".*")
		if req == prefix || strings.HasPrefix(req, prefix+".") {
			return true
		}
	}
	return false
}

// HasPermission reports whether granted permissions satisfy the required permission.
func HasPermission(granted []string, required string) bool {
	if required == "" {
		return true
	}
	for _, g := range granted {
		if matchSinglePerm(g, required) {
			return true
		}
	}
	return false
}

// HasPermissionWithDeny checks granted permissions while honoring explicit denies.
func HasPermissionWithDeny(granted, denied []string, required string) bool {
	if required == "" {
		return true
	}
	for _, d := range denied {
		if matchSinglePerm(d, required) {
			return false
		}
	}
	return HasPermission(granted, required)
}

// IsPermissionSubset reports whether every permission in targetPerms is covered by actorPerms.
// Used to prevent privilege escalation when delegating roles or custom permissions.
func IsPermissionSubset(actorPerms, targetPerms []string) bool {
	for _, t := range targetPerms {
		tn := normalizePerm(t)
		if tn == "" {
			continue
		}
		if tn == "*" {
			if !HasPermission(actorPerms, "*") {
				return false
			}
			continue
		}
		if strings.HasSuffix(tn, ".*") {
			// Actor must either have "*" or the exact same wildcard or a broader wildcard
			covered := false
			for _, a := range actorPerms {
				an := normalizePerm(a)
				if an == "*" || an == tn {
					covered = true
					break
				}
				if strings.HasSuffix(an, ".*") {
					aPrefix := strings.TrimSuffix(an, ".*")
					tPrefix := strings.TrimSuffix(tn, ".*")
					if strings.HasPrefix(tPrefix, aPrefix+".") {
						covered = true
						break
					}
				}
			}
			if !covered {
				return false
			}
			continue
		}
		if !HasPermission(actorPerms, tn) {
			return false
		}
	}
	return true
}

// InvalidateAdminRBACCache evicts a single admin's cached RBAC profile.
func InvalidateAdminRBACCache(ctx context.Context, rdb *redis.Client, userID uuid.UUID) {
	if rdb == nil || userID == uuid.Nil {
		return
	}
	_ = rdb.Del(ctx, adminRBACCachePrefix+userID.String()).Err()
}

// InvalidateAllAdminRBACCache evicts all cached admin RBAC profiles (e.g., when a role is edited).
func InvalidateAllAdminRBACCache(ctx context.Context, rdb *redis.Client) {
	if rdb == nil {
		return
	}
	iter := rdb.Scan(ctx, 0, adminRBACCachePrefix+"*", 200).Iterator()
	var keys []string
	for iter.Next(ctx) {
		keys = append(keys, iter.Val())
	}
	if len(keys) > 0 {
		_ = rdb.Del(ctx, keys...).Err()
	}
}

func parseJSONStringArray(raw []byte) []string {
	if len(raw) == 0 {
		return nil
	}
	var out []string
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil
	}
	return out
}

func dedupeStrings(in []string) []string {
	seen := make(map[string]struct{}, len(in))
	out := make([]string, 0, len(in))
	for _, s := range in {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	return out
}

// ResolveAdminAccess loads (with Redis caching) an admin's effective status, roles, permissions, and country scope.
func ResolveAdminAccess(ctx context.Context, db *gorm.DB, rdb *redis.Client, userID uuid.UUID, jwtRole string) (*AdminAccess, error) {
	if userID == uuid.Nil {
		return nil, nil
	}
	cacheKey := adminRBACCachePrefix + userID.String()
	if rdb != nil {
		if cached, err := rdb.Get(ctx, cacheKey).Bytes(); err == nil && len(cached) > 0 {
			var acc AdminAccess
			if json.Unmarshal(cached, &acc) == nil {
				return &acc, nil
			}
		}
	}

	var uRow struct {
		Role      string     `gorm:"column:role"`
		Status    string     `gorm:"column:status"`
		CountryID *uuid.UUID `gorm:"column:country_id"`
	}
	if err := db.WithContext(ctx).Raw(
		`SELECT role, status, country_id FROM users WHERE id = ? AND deleted_at IS NULL`, userID,
	).Scan(&uRow).Error; err != nil {
		return nil, err
	}
	if uRow.Role == "" {
		return nil, nil
	}
	if uRow.Role != "admin" && uRow.Role != "super_admin" {
		return nil, nil
	}

	acc := &AdminAccess{
		UserID:        userID,
		UserRole:      uRow.Role,
		Status:        uRow.Status,
		IsGlobalScope: uRow.Role == "super_admin",
	}

	// Load admin_user_access if present
	var aua struct {
		Found             bool           `gorm:"column:found"`
		Status            string         `gorm:"column:status"`
		DirectPermissions []byte         `gorm:"column:direct_permissions"`
		DeniedPermissions []byte         `gorm:"column:denied_permissions"`
		ScopedCountryIDs  pq.StringArray `gorm:"column:scoped_country_ids;type:text[]"`
		IsGlobalScope     bool           `gorm:"column:is_global_scope"`
	}
	_ = db.WithContext(ctx).Raw(`
		SELECT true AS found, status, direct_permissions, denied_permissions, scoped_country_ids, is_global_scope
		FROM admin_user_access WHERE user_id = ?`, userID,
	).Scan(&aua).Error

	if aua.Found {
		if aua.Status != "" && aua.Status != "active" {
			acc.Status = aua.Status
		}
		if uRow.Role != "super_admin" {
			acc.IsGlobalScope = aua.IsGlobalScope
		}
		for _, cid := range aua.ScopedCountryIDs {
			if parsed, err := uuid.Parse(cid); err == nil {
				acc.ScopedCountryIDs = append(acc.ScopedCountryIDs, parsed)
			}
		}
		acc.DeniedPermissions = dedupeStrings(parseJSONStringArray(aua.DeniedPermissions))
	} else if uRow.Role != "super_admin" && uRow.CountryID != nil {
		acc.ScopedCountryIDs = []uuid.UUID{*uRow.CountryID}
		acc.IsGlobalScope = false
	}

	// Super admins always have full wildcard permissions and global scope (unless suspended)
	if uRow.Role == "super_admin" {
		acc.AdminRoles = []string{"super_admin"}
		acc.Permissions = []string{"*"}
		acc.DeniedPermissions = nil
		acc.IsGlobalScope = true
	} else {
		var roleRows []struct {
			Name        string `gorm:"column:name"`
			Permissions []byte `gorm:"column:permissions"`
		}
		_ = db.WithContext(ctx).Raw(`
			SELECT ar.name, ar.permissions
			FROM admin_user_roles aur
			JOIN admin_roles ar ON ar.id = aur.role_id
			WHERE aur.user_id = ?`, userID,
		).Scan(&roleRows).Error

		var perms []string
		for _, rr := range roleRows {
			acc.AdminRoles = append(acc.AdminRoles, rr.Name)
			perms = append(perms, parseJSONStringArray(rr.Permissions)...)
		}
		if aua.Found {
			perms = append(perms, parseJSONStringArray(aua.DirectPermissions)...)
		}
		// Backwards compatibility: legacy admin without any admin_user_access row and no assigned roles
		if !aua.Found && len(roleRows) == 0 {
			perms = append(perms, "*")
		}
		acc.Permissions = dedupeStrings(perms)
	}

	if rdb != nil {
		if raw, err := json.Marshal(acc); err == nil {
			_ = rdb.Set(ctx, cacheKey, raw, adminRBACCacheTTL).Err()
		}
	}
	return acc, nil
}

// RequireAdminPermission enforces:
// 1. Authenticated admin/super_admin with active status (immediate suspension enforcement)
// 2. Effective RBAC permission check (with explicit deny support)
// 3. Country scope enforcement (prevents cross-country X-Country-ID header spoofing)
func RequireAdminPermission(db *gorm.DB, rdb *redis.Client, requiredPerm string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userID := GetUserID(r)
			userRole := GetUserRole(r)
			if userID == uuid.Nil {
				response.Error(w, http.StatusUnauthorized, "Authentication required")
				return
			}
			if userRole != "admin" && userRole != "super_admin" {
				response.Error(w, http.StatusForbidden, "Admin access required")
				return
			}

			acc, err := ResolveAdminAccess(r.Context(), db, rdb, userID, userRole)
			if err != nil {
				response.Error(w, http.StatusInternalServerError, "Failed to resolve admin permissions")
				return
			}
			if acc == nil || acc.Status != "active" {
				response.Error(w, http.StatusForbidden, "Admin account is suspended or inactive")
				return
			}

			if !HasPermissionWithDeny(acc.Permissions, acc.DeniedPermissions, requiredPerm) {
				response.Error(w, http.StatusForbidden, fmt.Sprintf("Missing required permission: %s", requiredPerm))
				return
			}

			// Country scope enforcement for non-global admins
			if !acc.IsGlobalScope && len(acc.ScopedCountryIDs) > 0 {
				allowed := make(map[uuid.UUID]bool, len(acc.ScopedCountryIDs))
				for _, cid := range acc.ScopedCountryIDs {
					allowed[cid] = true
				}
				gc := GetGeoContext(r)
				reqHeader := strings.TrimSpace(r.Header.Get("X-Country-ID"))
				if strings.EqualFold(reqHeader, "all") {
					response.Error(w, http.StatusForbidden, "Global scope is not permitted for your account")
					return
				}
				if reqHeader != "" {
					if parsed, perr := uuid.Parse(reqHeader); perr == nil && !allowed[parsed] {
						response.Error(w, http.StatusForbidden, "Access denied for the requested country scope")
						return
					}
				} else if gc != nil && !allowed[gc.CountryID] {
					// Pin GeoContext to the admin's first scoped country
					pinned := *gc
					pinned.CountryID = acc.ScopedCountryIDs[0]
					pinned.IsGlobal = false
					r = r.WithContext(context.WithValue(r.Context(), geoContextKey, &pinned))
				}
			}

			ctx := context.WithValue(r.Context(), AdminAccessKey, acc)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// ResolveMerchantAccess resolves a user's store access (owner first, then active merchant_staff).
// If preferredMerchantID is non-nil, verifies ownership or active staff membership in that exact store.
func ResolveMerchantAccess(ctx context.Context, db *gorm.DB, userID, preferredMerchantID uuid.UUID) (*MerchantStaffAccess, error) {
	if managed := GetManagedMerchantAccess(ctx); managed != nil {
		if preferredMerchantID == uuid.Nil || preferredMerchantID == managed.MerchantID {
			return managed, nil
		}
	}
	if userID == uuid.Nil {
		return nil, nil
	}

	if preferredMerchantID != uuid.Nil {
		var ownedID string
		if err := db.WithContext(ctx).Raw(
			`SELECT id::text FROM merchants WHERE id = ? AND user_id = ? AND deleted_at IS NULL LIMIT 1`,
			preferredMerchantID, userID,
		).Scan(&ownedID).Error; err == nil && ownedID != "" {
			return &MerchantStaffAccess{
				MerchantID:  preferredMerchantID,
				Role:        "owner",
				IsOwner:     true,
				Status:      "active",
				Permissions: []string{"*"},
			}, nil
		}

		var staffRow struct {
			MerchantID  uuid.UUID `gorm:"column:merchant_id"`
			Role        string    `gorm:"column:role"`
			Status      string    `gorm:"column:status"`
			IsActive    bool      `gorm:"column:is_active"`
			Permissions []byte    `gorm:"column:permissions"`
		}
		if err := db.WithContext(ctx).Raw(`
			SELECT ms.merchant_id, ms.role, COALESCE(ms.status, CASE WHEN ms.is_active THEN 'active' ELSE 'suspended' END) AS status,
			       ms.is_active, ms.permissions
			FROM merchant_staff ms
			JOIN merchants m ON m.id = ms.merchant_id AND m.deleted_at IS NULL
			WHERE ms.merchant_id = ? AND ms.user_id = ?
			LIMIT 1`, preferredMerchantID, userID,
		).Scan(&staffRow).Error; err != nil {
			return nil, err
		}
		if staffRow.MerchantID != uuid.Nil {
			if staffRow.Status != "active" || !staffRow.IsActive {
				return &MerchantStaffAccess{
					MerchantID: staffRow.MerchantID,
					Role:       strings.ToLower(strings.TrimSpace(staffRow.Role)),
					IsOwner:    false,
					Status:     "suspended",
				}, nil
			}
			return &MerchantStaffAccess{
				MerchantID:  staffRow.MerchantID,
				Role:        strings.ToLower(strings.TrimSpace(staffRow.Role)),
				IsOwner:     false,
				Status:      "active",
				Permissions: dedupeStrings(parseJSONStringArray(staffRow.Permissions)),
			}, nil
		}
		return nil, nil
	}

	// Default resolution: owned store first
	var ownedID string
	if err := db.WithContext(ctx).Raw(
		`SELECT id::text FROM merchants WHERE user_id = ? AND deleted_at IS NULL ORDER BY created_at ASC LIMIT 1`,
		userID,
	).Scan(&ownedID).Error; err != nil {
		return nil, err
	}
	if ownedID != "" {
		if mid, err := uuid.Parse(ownedID); err == nil {
			return &MerchantStaffAccess{
				MerchantID:  mid,
				Role:        "owner",
				IsOwner:     true,
				Status:      "active",
				Permissions: []string{"*"},
			}, nil
		}
	}

	// Fallback: active staff membership
	var staffRow struct {
		MerchantID  uuid.UUID `gorm:"column:merchant_id"`
		Role        string    `gorm:"column:role"`
		Status      string    `gorm:"column:status"`
		IsActive    bool      `gorm:"column:is_active"`
		Permissions []byte    `gorm:"column:permissions"`
	}
	if err := db.WithContext(ctx).Raw(`
		SELECT ms.merchant_id, ms.role, COALESCE(ms.status, CASE WHEN ms.is_active THEN 'active' ELSE 'suspended' END) AS status,
		       ms.is_active, ms.permissions
		FROM merchant_staff ms
		JOIN merchants m ON m.id = ms.merchant_id AND m.deleted_at IS NULL
		WHERE ms.user_id = ? AND ms.is_active = true AND COALESCE(ms.status, 'active') = 'active'
		ORDER BY ms.created_at ASC LIMIT 1`, userID,
	).Scan(&staffRow).Error; err != nil {
		return nil, err
	}
	if staffRow.MerchantID == uuid.Nil {
		return nil, nil
	}
	role := strings.ToLower(strings.TrimSpace(staffRow.Role))
	if role == "" {
		role = "staff"
	}
	return &MerchantStaffAccess{
		MerchantID:  staffRow.MerchantID,
		Role:        role,
		IsOwner:     false,
		Status:      "active",
		Permissions: dedupeStrings(parseJSONStringArray(staffRow.Permissions)),
	}, nil
}

// RequireMerchantPermission enforces active store ownership or active merchant_staff permission.
func RequireMerchantPermission(db *gorm.DB, requiredPerm string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userID := GetUserID(r)
			if userID == uuid.Nil {
				response.Error(w, http.StatusUnauthorized, "Authentication required")
				return
			}

			if managed := GetManagedMerchantAccess(r.Context()); managed != nil {
				ctx := context.WithValue(r.Context(), MerchantAccessKey, managed)
				next.ServeHTTP(w, r.WithContext(ctx))
				return
			}

			var preferredMerchantID uuid.UUID
			if hdr := strings.TrimSpace(r.Header.Get("X-Merchant-ID")); hdr != "" {
				if parsed, err := uuid.Parse(hdr); err == nil {
					preferredMerchantID = parsed
				}
			}

			acc, err := ResolveMerchantAccess(r.Context(), db, userID, preferredMerchantID)
			if err != nil {
				response.Error(w, http.StatusInternalServerError, "Failed to resolve store access")
				return
			}
			if acc == nil {
				response.Error(w, http.StatusForbidden, "No active store membership found")
				return
			}
			if acc.Status != "active" {
				response.Error(w, http.StatusForbidden, "Staff membership is suspended or inactive")
				return
			}
			if !acc.IsOwner && !HasPermission(acc.Permissions, requiredPerm) {
				response.Error(w, http.StatusForbidden, fmt.Sprintf("Missing required store permission: %s", requiredPerm))
				return
			}

			ctx := context.WithValue(r.Context(), MerchantAccessKey, acc)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
