// Admin user & team management: create / list / edit / suspend / delete / reset-password / revoke sessions
// with granular RBAC permission checks, country scoping, anti-privilege-escalation, and last-Super-Admin lockout protection.
package admin

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func (h *AdminHandler) requirePerm(perm string) func(http.Handler) http.Handler {
	return middleware.RequireAdminPermission(h.db(), h.service.GetRDB(), perm)
}

// RegisterAdminUserRoutes mounts the admin-user management endpoints with granular RBAC enforcement.
func (h *AdminHandler) RegisterAdminUserRoutes(r chi.Router) {
	r.With(h.requirePerm("admin.roles.view")).Get("/admins", h.ListAdminUsers)
	r.With(h.requirePerm("admin.roles.view")).Get("/admins/{id}", h.GetAdminUser)
	r.With(h.requirePerm("admin.roles.create")).Post("/admins", h.CreateAdminUser)
	r.With(h.requirePerm("admin.roles.edit")).Put("/admins/{id}", h.UpdateAdminUser)
	r.With(h.requirePerm("admin.roles.delete")).Delete("/admins/{id}", h.DeleteAdminUser)
	r.With(h.requirePerm("admin.roles.edit")).Patch("/admins/{id}/status", h.UpdateAdminUserStatus)
	r.With(h.requirePerm("admin.roles.edit")).Post("/admins/{id}/reset-password", h.ResetAdminUserPassword)
	r.With(h.requirePerm("admin.roles.edit")).Delete("/admins/{id}/sessions", h.RevokeAdminUserSessions)
	r.With(h.requirePerm("admin.audit.view")).Get("/admin-activity", h.ListAdminActivity)
}

type adminUserRow struct {
	ID                uuid.UUID  `json:"id"`
	FullName          string     `json:"full_name"`
	Email             string     `json:"email"`
	Phone             string     `json:"phone"`
	Role              string     `json:"role"`
	Status            string     `json:"status"`
	LastLoginAt       *time.Time `json:"last_login_at"`
	CreatedAt         time.Time  `json:"created_at"`
	EmailVerified     bool       `json:"email_verified"`
	RoleID            *string    `json:"role_id,omitempty"`
	RoleName          *string    `json:"role_name,omitempty"`
	RoleDisplay       *string    `json:"role_display,omitempty"`
	RoleIDs           []string   `json:"role_ids"`
	RoleNames         []string   `json:"role_names"`
	DirectPermissions []string   `json:"direct_permissions"`
	DeniedPermissions []string   `json:"denied_permissions"`
	ScopedCountryIDs  []string   `json:"scoped_country_ids"`
	IsGlobalScope     bool       `json:"is_global_scope"`
	AccessStatus      string     `json:"access_status"`
}

func (h *AdminHandler) loadAdminUsers(ctx context.Context, singleID *uuid.UUID) ([]adminUserRow, error) {
	type rawRow struct {
		ID                uuid.UUID      `gorm:"column:id"`
		FullName          string         `gorm:"column:full_name"`
		Email             string         `gorm:"column:email"`
		Phone             string         `gorm:"column:phone"`
		Role              string         `gorm:"column:role"`
		Status            string         `gorm:"column:status"`
		LastLoginAt       *time.Time     `gorm:"column:last_login_at"`
		CreatedAt         time.Time      `gorm:"column:created_at"`
		EmailVerified     bool           `gorm:"column:email_verified"`
		AccessStatus      string         `gorm:"column:access_status"`
		DirectPermissions []byte         `gorm:"column:direct_permissions"`
		DeniedPermissions []byte         `gorm:"column:denied_permissions"`
		ScopedCountryIDs  pq.StringArray `gorm:"column:scoped_country_ids;type:text[]"`
		IsGlobalScope     bool           `gorm:"column:is_global_scope"`
	}

	var args []any
	where := `WHERE u.role IN ('admin','super_admin') AND u.deleted_at IS NULL`
	if singleID != nil {
		where += ` AND u.id = ?`
		args = append(args, *singleID)
	}

	var raws []rawRow
	if err := h.db().WithContext(ctx).Raw(`
		SELECT u.id, u.full_name, COALESCE(u.email,'') AS email, u.phone, u.role, u.status,
		       u.last_login_at, u.created_at, u.email_verified,
		       COALESCE(aua.status, u.status) AS access_status,
		       COALESCE(aua.direct_permissions, '[]'::jsonb) AS direct_permissions,
		       COALESCE(aua.denied_permissions, '[]'::jsonb) AS denied_permissions,
		       COALESCE(aua.scoped_country_ids, '{}'::uuid[]) AS scoped_country_ids,
		       COALESCE(aua.is_global_scope, u.role = 'super_admin') AS is_global_scope
		FROM users u
		LEFT JOIN admin_user_access aua ON aua.user_id = u.id
		`+where+`
		ORDER BY (u.role = 'super_admin') DESC, u.created_at DESC
	`, args...).Scan(&raws).Error; err != nil {
		return nil, err
	}

	if len(raws) == 0 {
		return []adminUserRow{}, nil
	}

	ids := make([]uuid.UUID, 0, len(raws))
	for _, rr := range raws {
		ids = append(ids, rr.ID)
	}

	var roleLinks []struct {
		UserID      uuid.UUID `gorm:"column:user_id"`
		RoleID      string    `gorm:"column:role_id"`
		RoleName    string    `gorm:"column:role_name"`
		RoleDisplay string    `gorm:"column:role_display"`
	}
	_ = h.db().WithContext(ctx).Raw(`
		SELECT ur.user_id, ar.id::text AS role_id, ar.name AS role_name, ar.display_name AS role_display
		FROM admin_user_roles ur
		JOIN admin_roles ar ON ar.id = ur.role_id
		WHERE ur.user_id IN ?
		ORDER BY ar.is_system DESC, ar.name ASC
	`, ids).Scan(&roleLinks).Error

	linksByUser := make(map[uuid.UUID][]struct {
		ID, Name, Display string
	})
	for _, rl := range roleLinks {
		linksByUser[rl.UserID] = append(linksByUser[rl.UserID], struct{ ID, Name, Display string }{
			ID: rl.RoleID, Name: rl.RoleName, Display: rl.RoleDisplay,
		})
	}

	out := make([]adminUserRow, 0, len(raws))
	for _, rr := range raws {
		var direct, denied []string
		_ = json.Unmarshal(rr.DirectPermissions, &direct)
		_ = json.Unmarshal(rr.DeniedPermissions, &denied)
		if direct == nil {
			direct = []string{}
		}
		if denied == nil {
			denied = []string{}
		}
		scoped := make([]string, 0, len(rr.ScopedCountryIDs))
		for _, cid := range rr.ScopedCountryIDs {
			scoped = append(scoped, cid)
		}

		row := adminUserRow{
			ID:                rr.ID,
			FullName:          rr.FullName,
			Email:             rr.Email,
			Phone:             rr.Phone,
			Role:              rr.Role,
			Status:            rr.AccessStatus,
			LastLoginAt:       rr.LastLoginAt,
			CreatedAt:         rr.CreatedAt,
			EmailVerified:     rr.EmailVerified,
			RoleIDs:           []string{},
			RoleNames:         []string{},
			DirectPermissions: direct,
			DeniedPermissions: denied,
			ScopedCountryIDs:  scoped,
			IsGlobalScope:     rr.IsGlobalScope || rr.Role == "super_admin",
			AccessStatus:      rr.AccessStatus,
		}
		if links := linksByUser[rr.ID]; len(links) > 0 {
			rid, rname, rdisp := links[0].ID, links[0].Name, links[0].Display
			row.RoleID = &rid
			row.RoleName = &rname
			row.RoleDisplay = &rdisp
			for _, l := range links {
				row.RoleIDs = append(row.RoleIDs, l.ID)
				row.RoleNames = append(row.RoleNames, l.Name)
			}
		}
		out = append(out, row)
	}
	return out, nil
}

// ListAdminUsers returns every admin & super_admin user with their roles, direct permissions, and country scope.
func (h *AdminHandler) ListAdminUsers(w http.ResponseWriter, r *http.Request) {
	rows, err := h.loadAdminUsers(r.Context(), nil)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "could not list admins")
		return
	}
	response.Success(w, http.StatusOK, "Admin users", rows)
}

// GetAdminUser returns a single admin user's RBAC profile.
func (h *AdminHandler) GetAdminUser(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	rows, err := h.loadAdminUsers(r.Context(), &id)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "could not load admin")
		return
	}
	if len(rows) == 0 {
		response.Error(w, http.StatusNotFound, "admin user not found")
		return
	}
	response.Success(w, http.StatusOK, "Admin user", rows[0])
}

// CreateAdminUserRequest is the admin-create payload.
type CreateAdminUserRequest struct {
	FullName          string   `json:"full_name" validate:"required,min=2,max=100"`
	Email             string   `json:"email"     validate:"required,email"`
	Phone             string   `json:"phone"     validate:"required"`
	Role              string   `json:"role"      validate:"required"` // super_admin | admin (legacy aliases mapped to admin + role)
	Password          string   `json:"password"`
	InviteMode        string   `json:"invite_mode"` // "set_now" | "generate" | "magic_link"
	ForceChange       bool     `json:"force_change_on_first_login"`
	RoleID            string   `json:"role_id"`
	RoleIDs           []string `json:"role_ids"`
	MenuPermissions   []string `json:"menu_permissions"`
	DirectPermissions []string `json:"direct_permissions"`
	DeniedPermissions []string `json:"denied_permissions"`
	ScopedCountryIDs  []string `json:"scoped_country_ids"`
	IsGlobalScope     *bool    `json:"is_global_scope"`
	Status            string   `json:"status"` // active | invited | suspended
}

// UpdateAdminUserRequest updates an existing admin's tier, roles, direct/denied permissions, country scope, or status.
type UpdateAdminUserRequest struct {
	FullName          *string  `json:"full_name"`
	Role              *string  `json:"role"`
	RoleIDs           []string `json:"role_ids"`
	DirectPermissions []string `json:"direct_permissions"`
	DeniedPermissions []string `json:"denied_permissions"`
	ScopedCountryIDs  []string `json:"scoped_country_ids"`
	IsGlobalScope     *bool    `json:"is_global_scope"`
	Status            *string  `json:"status"`
}

func containsPrivilegedPerm(perms []string) bool {
	for _, p := range perms {
		lp := strings.ToLower(strings.TrimSpace(p))
		if lp == "*" || strings.HasPrefix(lp, "admin.roles") {
			return true
		}
	}
	return false
}

func (h *AdminHandler) validateAdminPrivilegeEscalation(ctx context.Context, actor *middleware.AdminAccess, targetUserRole string, targetRoleIDs []uuid.UUID, directPerms []string) error {
	if actor == nil {
		return errors.New("unauthenticated actor")
	}
	isSuper := actor.UserRole == "super_admin"
	if targetUserRole == "super_admin" && !isSuper {
		return errors.New("only a Super Admin can assign or modify Super Admin accounts")
	}
	if !isSuper {
		if containsPrivilegedPerm(directPerms) {
			return errors.New("only a Super Admin can grant wildcard or role-management permissions")
		}
		if !middleware.IsPermissionSubset(actor.Permissions, directPerms) {
			return errors.New("cannot grant permissions you do not hold yourself")
		}
		if len(targetRoleIDs) > 0 {
			var roleRows []struct {
				Name        string `gorm:"column:name"`
				Permissions []byte `gorm:"column:permissions"`
			}
			if err := h.db().WithContext(ctx).Raw(
				`SELECT name, permissions FROM admin_roles WHERE id IN ?`, targetRoleIDs,
			).Scan(&roleRows).Error; err != nil {
				return err
			}
			for _, rr := range roleRows {
				var rPerms []string
				_ = json.Unmarshal(rr.Permissions, &rPerms)
				if rr.Name == "super_admin" || containsPrivilegedPerm(rPerms) {
					return errors.New("only a Super Admin can assign Super Admin or role-management roles")
				}
				if !middleware.IsPermissionSubset(actor.Permissions, rPerms) {
					return fmt.Errorf("cannot assign role %q because it exceeds your own permissions", rr.Name)
				}
			}
		}
	}
	return nil
}

// ensureNotLastSuperAdmin must be called inside a transaction whenever an active super_admin is being demoted, suspended, or deleted.
func ensureNotLastSuperAdmin(tx *gorm.DB, targetUserID uuid.UUID) error {
	var superAdminIDs []uuid.UUID
	if err := tx.Raw(`
		SELECT id FROM users
		WHERE role = 'super_admin' AND status = 'active' AND deleted_at IS NULL
		FOR UPDATE`,
	).Scan(&superAdminIDs).Error; err != nil {
		return err
	}
	remaining := 0
	for _, sid := range superAdminIDs {
		if sid != targetUserID {
			remaining++
		}
	}
	if remaining < 1 {
		return errors.New("cannot demote, suspend, or remove the last active Super Admin")
	}
	return nil
}

// CreateAdminUser creates an admin/staff user with roles, granular direct permissions, and optional country scope.
func (h *AdminHandler) CreateAdminUser(w http.ResponseWriter, r *http.Request) {
	var req CreateAdminUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.FullName = strings.TrimSpace(req.FullName)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	req.Phone = strings.TrimSpace(req.Phone)
	req.Role = strings.ToLower(strings.TrimSpace(req.Role))
	if req.FullName == "" || req.Email == "" || req.Phone == "" || req.Role == "" {
		response.Error(w, http.StatusBadRequest, "full_name, email, phone and role are required")
		return
	}
	if !isValidAdminRole(req.Role) {
		response.Error(w, http.StatusBadRequest, "unsupported role")
		return
	}

	actor := middleware.GetAdminAccess(r)
	actorID := middleware.GetUserID(r)
	if actor == nil || actorID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "authenticated admin required")
		return
	}

	// Map legacy sub-role strings (support/finance/manager/catalog_editor) into valid users.role = 'admin'
	dbUserRole := "admin"
	implicitRoleName := ""
	if req.Role == "super_admin" {
		dbUserRole = "super_admin"
	} else if req.Role != "admin" {
		implicitRoleName = req.Role
	}

	// Collect direct permissions (supports both direct_permissions and legacy menu_permissions)
	directPerms := req.DirectPermissions
	if len(directPerms) == 0 && len(req.MenuPermissions) > 0 {
		directPerms = req.MenuPermissions
	}
	if directPerms == nil {
		directPerms = []string{}
	}
	deniedPerms := req.DeniedPermissions
	if deniedPerms == nil {
		deniedPerms = []string{}
	}

	// Parse role_ids + role_id
	var parsedRoleIDs []uuid.UUID
	roleSeen := map[uuid.UUID]bool{}
	for _, raw := range append(req.RoleIDs, req.RoleID) {
		if rid, err := uuid.Parse(strings.TrimSpace(raw)); err == nil && !roleSeen[rid] {
			roleSeen[rid] = true
			parsedRoleIDs = append(parsedRoleIDs, rid)
		}
	}
	if len(parsedRoleIDs) == 0 && implicitRoleName != "" {
		var rid uuid.UUID
		if err := h.db().WithContext(r.Context()).Raw(`SELECT id FROM admin_roles WHERE name = ? LIMIT 1`, implicitRoleName).Scan(&rid).Error; err == nil && rid != uuid.Nil {
			parsedRoleIDs = append(parsedRoleIDs, rid)
		}
	}

	// Anti-privilege-escalation check
	if err := h.validateAdminPrivilegeEscalation(r.Context(), actor, dbUserRole, parsedRoleIDs, directPerms); err != nil {
		response.Error(w, http.StatusForbidden, err.Error())
		return
	}

	// Resolve password strategy
	var plainPassword string
	switch strings.ToLower(req.InviteMode) {
	case "", "set_now":
		if len(req.Password) < 8 {
			response.Error(w, http.StatusBadRequest, "password must be at least 8 characters")
			return
		}
		plainPassword = req.Password
	case "generate", "magic_link":
		plainPassword = generateStrongPassword(16)
	default:
		response.Error(w, http.StatusBadRequest, "invite_mode must be one of: set_now, generate, magic_link")
		return
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(plainPassword), bcrypt.DefaultCost)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "could not hash password")
		return
	}

	// Parse scoped_country_ids
	var scopedCountries pq.StringArray
	var primaryCountryID *uuid.UUID
	for _, rawCID := range req.ScopedCountryIDs {
		if cid, err := uuid.Parse(strings.TrimSpace(rawCID)); err == nil {
			scopedCountries = append(scopedCountries, cid.String())
			if primaryCountryID == nil {
				c := cid
				primaryCountryID = &c
			}
		}
	}
	isGlobal := dbUserRole == "super_admin" || len(scopedCountries) == 0
	if req.IsGlobalScope != nil && dbUserRole != "super_admin" {
		isGlobal = *req.IsGlobalScope
	}

	accessStatus := "active"
	if s := strings.ToLower(strings.TrimSpace(req.Status)); s == "invited" || s == "suspended" {
		accessStatus = s
	}
	userStatus := "active"
	if accessStatus == "suspended" {
		userStatus = "suspended"
	}

	directJSON, _ := json.Marshal(directPerms)
	deniedJSON, _ := json.Marshal(deniedPerms)

	var created *models.User
	txErr := h.db().WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		var existing models.User
		if err := tx.Where("phone = ? OR email = ?", req.Phone, req.Email).First(&existing).Error; err == nil {
			return errors.New("a user with this email or phone already exists")
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}

		emailPtr := req.Email
		user := &models.User{
			FullName:      req.FullName,
			Phone:         req.Phone,
			Email:         &emailPtr,
			PasswordHash:  string(hashed),
			Role:          dbUserRole,
			Status:        userStatus,
			EmailVerified: false,
			PhoneVerified: true,
			CountryCode:   "BD",
			CountryID:     primaryCountryID,
			Currency:      "BDT",
			Timezone:      "Asia/Dhaka",
			Locale:        "en",
		}
		if err := tx.Create(user).Error; err != nil {
			return fmt.Errorf("create user: %w", err)
		}
		if req.ForceChange {
			_ = tx.Exec(`
				INSERT INTO user_force_password_change (user_id, created_at)
				VALUES (?, now())
				ON CONFLICT (user_id) DO NOTHING`, user.ID).Error
		}
		if err := tx.Exec(`
			INSERT INTO admin_user_access (user_id, status, direct_permissions, denied_permissions, scoped_country_ids, is_global_scope, invited_by, created_at, updated_at)
			VALUES (?, ?, ?::jsonb, ?::jsonb, ?, ?, ?, now(), now())`,
			user.ID, accessStatus, string(directJSON), string(deniedJSON), scopedCountries, isGlobal, actorID,
		).Error; err != nil {
			return fmt.Errorf("create admin access: %w", err)
		}
		for _, rid := range parsedRoleIDs {
			_ = tx.Exec(`
				INSERT INTO admin_user_roles (id, user_id, role_id, assigned_by, created_at)
				VALUES (gen_random_uuid(), ?, ?, ?, now())
				ON CONFLICT DO NOTHING`, user.ID, rid, actorID).Error
		}
		if err := writeAudit(tx, actorID, "admin.user.create", "user", &user.ID, map[string]any{
			"role": dbUserRole, "email": req.Email, "invite_mode": req.InviteMode,
			"role_ids": parsedRoleIDs, "direct_permissions": directPerms, "scoped_country_ids": scopedCountries,
		}); err != nil {
			log.Printf("[admin] audit write failed: %v", err)
		}
		created = user
		return nil
	})
	if txErr != nil {
		msg := txErr.Error()
		status := http.StatusBadRequest
		if strings.Contains(msg, "create user") || strings.Contains(msg, "create admin access") {
			status = http.StatusInternalServerError
		}
		response.Error(w, status, msg)
		return
	}

	middleware.InvalidateAdminRBACCache(r.Context(), h.service.GetRDB(), created.ID)

	out := map[string]any{
		"id":           created.ID,
		"full_name":    created.FullName,
		"email":        safeEmail(created),
		"role":         created.Role,
		"status":       accessStatus,
		"invite_mode":  req.InviteMode,
		"force_change": req.ForceChange,
	}
	if strings.EqualFold(req.InviteMode, "generate") || strings.EqualFold(req.InviteMode, "magic_link") {
		out["temporary_password"] = plainPassword
	}
	response.Success(w, http.StatusCreated, "Admin user created", out)
}

// UpdateAdminUser edits an admin's role tier, RBAC roles, direct/denied permissions, country scope, and status.
func (h *AdminHandler) UpdateAdminUser(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	var req UpdateAdminUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid body")
		return
	}

	actor := middleware.GetAdminAccess(r)
	actorID := middleware.GetUserID(r)
	if actor == nil || actorID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "authenticated admin required")
		return
	}

	// Load current target
	var target struct {
		Role   string `gorm:"column:role"`
		Status string `gorm:"column:status"`
	}
	if err := h.db().WithContext(r.Context()).Raw(
		`SELECT role, status FROM users WHERE id = ? AND role IN ('admin','super_admin') AND deleted_at IS NULL`, id,
	).Scan(&target).Error; err != nil || target.Role == "" {
		response.Error(w, http.StatusNotFound, "admin user not found")
		return
	}

	// Only super_admin can edit a super_admin
	if target.Role == "super_admin" && actor.UserRole != "super_admin" {
		response.Error(w, http.StatusForbidden, "only a Super Admin can modify a Super Admin account")
		return
	}

	newRole := target.Role
	if req.Role != nil && strings.TrimSpace(*req.Role) != "" {
		nr := strings.ToLower(strings.TrimSpace(*req.Role))
		if nr != "admin" && nr != "super_admin" {
			response.Error(w, http.StatusBadRequest, "role must be admin or super_admin")
			return
		}
		if actorID == id && nr != target.Role {
			response.Error(w, http.StatusForbidden, "cannot change your own admin tier")
			return
		}
		newRole = nr
	}

	newStatus := ""
	if req.Status != nil && strings.TrimSpace(*req.Status) != "" {
		st := strings.ToLower(strings.TrimSpace(*req.Status))
		if st != "active" && st != "invited" && st != "suspended" {
			response.Error(w, http.StatusBadRequest, "status must be active, invited, or suspended")
			return
		}
		if actorID == id && st != "active" {
			response.Error(w, http.StatusForbidden, "cannot suspend your own account")
			return
		}
		newStatus = st
	}

	var parsedRoleIDs []uuid.UUID
	if req.RoleIDs != nil {
		seen := map[uuid.UUID]bool{}
		for _, raw := range req.RoleIDs {
			if rid, err := uuid.Parse(strings.TrimSpace(raw)); err == nil && !seen[rid] {
				seen[rid] = true
				parsedRoleIDs = append(parsedRoleIDs, rid)
			}
		}
	}

	// Anti-escalation checks
	if err := h.validateAdminPrivilegeEscalation(r.Context(), actor, newRole, parsedRoleIDs, req.DirectPermissions); err != nil {
		response.Error(w, http.StatusForbidden, err.Error())
		return
	}

	// Also ensure non-super-admin is not editing someone who already has higher privileges
	if actor.UserRole != "super_admin" {
		if targetAcc, err := middleware.ResolveAdminAccess(r.Context(), h.db(), nil, id, target.Role); err == nil && targetAcc != nil {
			if !middleware.IsPermissionSubset(actor.Permissions, targetAcc.Permissions) {
				response.Error(w, http.StatusForbidden, "cannot modify an admin with higher privileges than your own")
				return
			}
		}
	}

	txErr := h.db().WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		// Last-Super-Admin lockout protection
		demotingSuper := target.Role == "super_admin" && (newRole != "super_admin" || newStatus == "suspended")
		if demotingSuper {
			if err := ensureNotLastSuperAdmin(tx, id); err != nil {
				return err
			}
		}

		userUpdates := map[string]any{"updated_at": time.Now().UTC()}
		if req.FullName != nil && strings.TrimSpace(*req.FullName) != "" {
			userUpdates["full_name"] = strings.TrimSpace(*req.FullName)
		}
		if newRole != target.Role {
			userUpdates["role"] = newRole
		}
		if newStatus != "" {
			if newStatus == "suspended" {
				userUpdates["status"] = "suspended"
			} else if newStatus == "active" {
				userUpdates["status"] = "active"
			}
		}
		if err := tx.Model(&models.User{}).Where("id = ?", id).Updates(userUpdates).Error; err != nil {
			return err
		}

		// Upsert admin_user_access
		if err := tx.Exec(`
			INSERT INTO admin_user_access (user_id, status, direct_permissions, denied_permissions, scoped_country_ids, is_global_scope, created_at, updated_at)
			VALUES (?, 'active', '[]'::jsonb, '[]'::jsonb, '{}'::uuid[], ?, now(), now())
			ON CONFLICT (user_id) DO NOTHING`, id, newRole == "super_admin").Error; err != nil {
			return err
		}

		if newStatus != "" {
			if err := tx.Exec(`UPDATE admin_user_access SET status = ?, updated_at = now() WHERE user_id = ?`, newStatus, id).Error; err != nil {
				return err
			}
		}
		if req.DirectPermissions != nil {
			dj, _ := json.Marshal(req.DirectPermissions)
			if err := tx.Exec(`UPDATE admin_user_access SET direct_permissions = ?::jsonb, updated_at = now() WHERE user_id = ?`, string(dj), id).Error; err != nil {
				return err
			}
		}
		if req.DeniedPermissions != nil {
			dj, _ := json.Marshal(req.DeniedPermissions)
			if err := tx.Exec(`UPDATE admin_user_access SET denied_permissions = ?::jsonb, updated_at = now() WHERE user_id = ?`, string(dj), id).Error; err != nil {
				return err
			}
		}
		if req.ScopedCountryIDs != nil {
			var scoped pq.StringArray
			for _, raw := range req.ScopedCountryIDs {
				if cid, err := uuid.Parse(strings.TrimSpace(raw)); err == nil {
					scoped = append(scoped, cid.String())
				}
			}
			if err := tx.Exec(`UPDATE admin_user_access SET scoped_country_ids = ?, updated_at = now() WHERE user_id = ?`, scoped, id).Error; err != nil {
				return err
			}
		}
		if req.IsGlobalScope != nil {
			isGlob := *req.IsGlobalScope || newRole == "super_admin"
			if err := tx.Exec(`UPDATE admin_user_access SET is_global_scope = ?, updated_at = now() WHERE user_id = ?`, isGlob, id).Error; err != nil {
				return err
			}
		}
		if req.RoleIDs != nil {
			if err := tx.Exec(`DELETE FROM admin_user_roles WHERE user_id = ?`, id).Error; err != nil {
				return err
			}
			for _, rid := range parsedRoleIDs {
				if err := tx.Exec(`
					INSERT INTO admin_user_roles (id, user_id, role_id, assigned_by, created_at)
					VALUES (gen_random_uuid(), ?, ?, ?, now())
					ON CONFLICT DO NOTHING`, id, rid, actorID).Error; err != nil {
					return err
				}
			}
		}
		if newStatus == "suspended" {
			if err := tx.Exec(`DELETE FROM user_sessions WHERE user_id = ?`, id).Error; err != nil {
				return err
			}
		}

		_ = writeAudit(tx, actorID, "admin.user.update", "user", &id, map[string]any{
			"role": newRole, "status": newStatus, "role_ids": parsedRoleIDs,
			"direct_permissions": req.DirectPermissions, "scoped_country_ids": req.ScopedCountryIDs,
		})
		return nil
	})
	if txErr != nil {
		if strings.Contains(txErr.Error(), "last active Super Admin") {
			response.Error(w, http.StatusForbidden, txErr.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, txErr.Error())
		return
	}

	middleware.InvalidateAdminRBACCache(r.Context(), h.service.GetRDB(), id)
	response.Success(w, http.StatusOK, "Admin user updated", map[string]string{"status": "updated"})
}

// DeleteAdminUser demotes/removes an admin from the Admin Panel with last-Super-Admin lockout protection.
func (h *AdminHandler) DeleteAdminUser(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	actor := middleware.GetAdminAccess(r)
	actorID := middleware.GetUserID(r)
	if actor == nil || actorID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "authenticated admin required")
		return
	}
	if actorID == id {
		response.Error(w, http.StatusForbidden, "cannot remove your own admin account")
		return
	}

	var targetRole string
	if err := h.db().WithContext(r.Context()).Raw(
		`SELECT role FROM users WHERE id = ? AND role IN ('admin','super_admin') AND deleted_at IS NULL`, id,
	).Scan(&targetRole).Error; err != nil || targetRole == "" {
		response.Error(w, http.StatusNotFound, "admin user not found")
		return
	}
	if targetRole == "super_admin" && actor.UserRole != "super_admin" {
		response.Error(w, http.StatusForbidden, "only a Super Admin can remove a Super Admin")
		return
	}

	txErr := h.db().WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		if targetRole == "super_admin" {
			if err := ensureNotLastSuperAdmin(tx, id); err != nil {
				return err
			}
		}
		if err := tx.Exec(`UPDATE users SET role = 'customer', updated_at = now() WHERE id = ?`, id).Error; err != nil {
			return err
		}
		if err := tx.Exec(`DELETE FROM admin_user_roles WHERE user_id = ?`, id).Error; err != nil {
			return err
		}
		if err := tx.Exec(`DELETE FROM admin_user_access WHERE user_id = ?`, id).Error; err != nil {
			return err
		}
		if err := tx.Exec(`DELETE FROM user_sessions WHERE user_id = ?`, id).Error; err != nil {
			return err
		}
		_ = writeAudit(tx, actorID, "admin.user.delete", "user", &id, map[string]any{"previous_role": targetRole})
		return nil
	})
	if txErr != nil {
		if strings.Contains(txErr.Error(), "last active Super Admin") {
			response.Error(w, http.StatusForbidden, txErr.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, txErr.Error())
		return
	}

	middleware.InvalidateAdminRBACCache(r.Context(), h.service.GetRDB(), id)
	response.Success(w, http.StatusOK, "Admin access removed", map[string]string{"status": "deleted"})
}

// UpdateAdminUserStatusRequest sets suspend/active.
type UpdateAdminUserStatusRequest struct {
	Status string `json:"status" validate:"required"`
}

func (h *AdminHandler) UpdateAdminUserStatus(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	var req UpdateAdminUserStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid body")
		return
	}
	status := strings.ToLower(strings.TrimSpace(req.Status))
	if status != "active" && status != "suspended" {
		response.Error(w, http.StatusBadRequest, "status must be active or suspended")
		return
	}
	actor := middleware.GetAdminAccess(r)
	actorID := middleware.GetUserID(r)
	if actorID == id {
		response.Error(w, http.StatusForbidden, "cannot change your own status here")
		return
	}

	var targetRole string
	if err := h.db().WithContext(r.Context()).Raw(
		`SELECT role FROM users WHERE id = ? AND role IN ('admin','super_admin') AND deleted_at IS NULL`, id,
	).Scan(&targetRole).Error; err != nil || targetRole == "" {
		response.Error(w, http.StatusNotFound, "admin user not found")
		return
	}
	if targetRole == "super_admin" && (actor == nil || actor.UserRole != "super_admin") {
		response.Error(w, http.StatusForbidden, "only a Super Admin can suspend or reactivate a Super Admin")
		return
	}

	txErr := h.db().WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		if targetRole == "super_admin" && status == "suspended" {
			if err := ensureNotLastSuperAdmin(tx, id); err != nil {
				return err
			}
		}
		if err := tx.Exec(`UPDATE users SET status = ?, updated_at = now() WHERE id = ?`, status, id).Error; err != nil {
			return err
		}
		_ = tx.Exec(`
			INSERT INTO admin_user_access (user_id, status, direct_permissions, denied_permissions, scoped_country_ids, is_global_scope, created_at, updated_at)
			VALUES (?, ?, '[]'::jsonb, '[]'::jsonb, '{}'::uuid[], ?, now(), now())
			ON CONFLICT (user_id) DO UPDATE SET status = EXCLUDED.status, updated_at = now()`,
			id, status, targetRole == "super_admin").Error
		if status == "suspended" {
			_ = tx.Exec(`DELETE FROM user_sessions WHERE user_id = ?`, id).Error
		}
		_ = writeAudit(tx, actorID, "admin.user.status_change", "user", &id, map[string]any{"status": status})
		return nil
	})
	if txErr != nil {
		if strings.Contains(txErr.Error(), "last active Super Admin") {
			response.Error(w, http.StatusForbidden, txErr.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "status update failed")
		return
	}

	// Immediate suspension enforcement: clear Redis RBAC cache right away
	middleware.InvalidateAdminRBACCache(r.Context(), h.service.GetRDB(), id)
	response.Success(w, http.StatusOK, "Status updated", map[string]string{"status": status})
}

// ResetAdminUserPassword issues a new temporary password and returns it once (never stored in plaintext).
func (h *AdminHandler) ResetAdminUserPassword(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	actor := middleware.GetAdminAccess(r)
	actorID := middleware.GetUserID(r)
	if actorID == id {
		response.Error(w, http.StatusForbidden, "use the normal password-change flow for your own account")
		return
	}
	var targetRole string
	_ = h.db().WithContext(r.Context()).Raw(`SELECT role FROM users WHERE id = ? AND deleted_at IS NULL`, id).Scan(&targetRole)
	if targetRole == "super_admin" && (actor == nil || actor.UserRole != "super_admin") {
		response.Error(w, http.StatusForbidden, "only a Super Admin can reset another Super Admin's password")
		return
	}

	tmp := generateStrongPassword(16)
	hashed, err := bcrypt.GenerateFromPassword([]byte(tmp), bcrypt.DefaultCost)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "hash failed")
		return
	}
	if err := h.db().WithContext(r.Context()).Exec(
		`UPDATE users SET password_hash = ?, updated_at = now() WHERE id = ? AND role IN ('admin','super_admin')`,
		string(hashed), id,
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "password update failed")
		return
	}
	_ = h.db().WithContext(r.Context()).Exec(`
		INSERT INTO user_force_password_change (user_id, created_at)
		VALUES (?, now())
		ON CONFLICT (user_id) DO UPDATE SET created_at = now()`, id).Error
	_ = writeAudit(h.db(), actorID, "admin.user.reset_password", "user", &id, nil)
	response.Success(w, http.StatusOK, "Password reset — share this with the user securely", map[string]string{
		"temporary_password": tmp,
	})
}

// RevokeAdminUserSessions deletes refresh tokens / passkey sessions so the user is logged out of every device.
func (h *AdminHandler) RevokeAdminUserSessions(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	actorID := middleware.GetUserID(r)
	if err := h.db().WithContext(r.Context()).Exec(
		`DELETE FROM user_sessions WHERE user_id = ?`, id,
	).Error; err != nil {
		log.Printf("[admin] revoke sessions: %v", err)
	}
	middleware.InvalidateAdminRBACCache(r.Context(), h.service.GetRDB(), id)
	_ = writeAudit(h.db(), actorID, "admin.user.sessions_revoked", "user", &id, nil)
	response.Success(w, http.StatusOK, "All sessions revoked", nil)
}

// ── helpers ─────────────────────────────────────────────────────────

func isValidAdminRole(role string) bool {
	switch role {
	case "admin", "super_admin", "manager", "support", "finance", "catalog_editor", "operations", "country_manager", "catalog":
		return true
	}
	return false
}

func generateStrongPassword(n int) string {
	if n < 12 {
		n = 12
	}
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("Kazi-%d-%d", time.Now().UnixNano(), n)
	}
	return base64.RawURLEncoding.EncodeToString(b)[:n]
}

func safeEmail(u *models.User) string {
	if u == nil || u.Email == nil {
		return ""
	}
	return *u.Email
}

func writeAudit(tx *gorm.DB, actor uuid.UUID, action, resourceType string, resourceID *uuid.UUID, newVal map[string]any) error {
	var newJSON []byte
	if newVal != nil {
		newJSON, _ = json.Marshal(newVal)
	}
	q := tx.Exec(`
		INSERT INTO audit_logs (id, user_id, action, resource_type, resource_id, new_value, created_at)
		VALUES (gen_random_uuid(), ?, ?, ?, ?, ?::jsonb, now())`,
		actor, action, resourceType, resourceID, string(newJSON),
	)
	return q.Error
}

// ListAdminActivity returns the latest admin audit events (role changes, admin creation, password resets).
func (h *AdminHandler) ListAdminActivity(w http.ResponseWriter, r *http.Request) {
	limit := 50
	if n := r.URL.Query().Get("limit"); n != "" {
		if v, err := strconv.Atoi(n); err == nil && v > 0 && v <= 500 {
			limit = v
		}
	}
	userFilter := strings.TrimSpace(r.URL.Query().Get("user_id"))

	var rows []struct {
		ID           uuid.UUID  `json:"id"`
		UserID       uuid.UUID  `json:"user_id"`
		Action       string     `json:"action"`
		ResourceType *string    `json:"resource_type"`
		ResourceID   *uuid.UUID `json:"resource_id"`
		NewValue     string     `json:"new_value"`
		CreatedAt    time.Time  `json:"created_at"`
		ActorName    string     `json:"actor_name"`
		ActorEmail   string     `json:"actor_email"`
	}
	q := h.db().WithContext(r.Context()).Raw(`
		SELECT a.id, a.user_id, a.action, a.resource_type, a.resource_id,
		       COALESCE(a.new_value::text, '{}') AS new_value, a.created_at,
		       COALESCE(u.full_name, '') AS actor_name, COALESCE(u.email, '') AS actor_email
		FROM audit_logs a
		LEFT JOIN users u ON u.id = a.user_id
		WHERE ($1 = '' OR a.user_id::text = $1)
		  AND a.action LIKE 'admin.%'
		ORDER BY a.created_at DESC
		LIMIT $2`, userFilter, limit)
	if err := q.Scan(&rows).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "could not load activity")
		return
	}
	response.Success(w, http.StatusOK, "Admin activity", rows)
}
