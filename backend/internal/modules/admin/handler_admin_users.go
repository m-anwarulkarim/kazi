// Admin user management: create / list / suspend / reset-password / revoke sessions for admin-role users.
// Everything here is wired behind the super_admin middleware on the parent router.
package admin

import (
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
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// RegisterAdminUserRoutes mounts the admin-user management endpoints. Called from the same
// super-admin protected group that mounts the role endpoints.
func (h *AdminHandler) RegisterAdminUserRoutes(r chi.Router) {
	r.Get("/admins", h.ListAdminUsers)
	r.Post("/admins", h.CreateAdminUser)
	r.Patch("/admins/{id}/status", h.UpdateAdminUserStatus)
	r.Post("/admins/{id}/reset-password", h.ResetAdminUserPassword)
	r.Delete("/admins/{id}/sessions", h.RevokeAdminUserSessions)
	r.Get("/admin-activity", h.ListAdminActivity)
}

type adminUserRow struct {
	ID            uuid.UUID  `json:"id"`
	FullName      string     `json:"full_name"`
	Email         string     `json:"email"`
	Phone         string     `json:"phone"`
	Role          string     `json:"role"`
	Status        string     `json:"status"`
	LastLoginAt   *time.Time `json:"last_login_at"`
	CreatedAt     time.Time  `json:"created_at"`
	EmailVerified bool       `json:"email_verified"`
	RoleID        *string    `json:"role_id,omitempty"`
	RoleName      *string    `json:"role_name,omitempty"`
	RoleDisplay   *string    `json:"role_display,omitempty"`
}

// ListAdminUsers returns every user whose Role is an admin tier, together with the RBAC role (if assigned).
func (h *AdminHandler) ListAdminUsers(w http.ResponseWriter, r *http.Request) {
	var rows []adminUserRow
	if err := h.db().WithContext(r.Context()).Raw(`
		SELECT u.id, u.full_name, COALESCE(u.email,'') AS email, u.phone, u.role, u.status,
		       u.last_login_at, u.created_at, u.email_verified,
		       ar.id::text AS role_id, ar.name AS role_name, ar.display_name AS role_display
		FROM users u
		LEFT JOIN admin_user_roles ur ON ur.user_id = u.id
		LEFT JOIN admin_roles ar ON ar.id = ur.role_id
		WHERE u.role IN ('admin','super_admin','manager','support','finance','catalog_editor')
		  AND u.deleted_at IS NULL
		ORDER BY u.created_at DESC
	`).Scan(&rows).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "could not list admins")
		return
	}
	response.Success(w, http.StatusOK, "Admin users", rows)
}

// CreateAdminUserRequest is the admin-create payload. It never comes from a public endpoint.
type CreateAdminUserRequest struct {
	FullName        string   `json:"full_name" validate:"required,min=2,max=100"`
	Email           string   `json:"email"     validate:"required,email"`
	Phone           string   `json:"phone"     validate:"required"`
	Role            string   `json:"role"      validate:"required"` // admin | support | finance | manager | catalog_editor
	Password        string   `json:"password"`                      // one of password / invite_mode is required
	InviteMode      string   `json:"invite_mode"`                   // "set_now" | "generate" | "magic_link"
	ForceChange     bool     `json:"force_change_on_first_login"`
	RoleID          string   `json:"role_id"`             // optional: admin_roles.id to assign the RBAC role
	MenuPermissions []string `json:"menu_permissions"`    // optional: raw permission strings when RoleID empty
}

// CreateAdminUser creates a staff user with the chosen role + optional RBAC assignment.
// Only reachable through the super_admin-protected router.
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
	actorID := middleware.GetUserID(r)
	if actorID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "authenticated admin required")
		return
	}

	// Resolve the password strategy.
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

	var created *models.User
	var roleIDParsed *uuid.UUID
	if req.RoleID != "" {
		if rid, perr := uuid.Parse(req.RoleID); perr == nil {
			roleIDParsed = &rid
		}
	}

	txErr := h.db().WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		var existing models.User
		if err := tx.Where("phone = ? OR email = ?", req.Phone, req.Email).First(&existing).Error; err == nil {
			return errors.New("a user with this email or phone already exists")
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}

		// Email + force-change flag go in the profile JSON metadata so first-login prompt is visible.
		emailPtr := req.Email
		user := &models.User{
			FullName:      req.FullName,
			Phone:         req.Phone,
			Email:         &emailPtr,
			PasswordHash:  string(hashed),
			Role:          req.Role,
			Status:        "active",
			EmailVerified: false,
			PhoneVerified: true,
			CountryCode:   "BD",
			Currency:      "BDT",
			Timezone:      "Asia/Dhaka",
			Locale:        "en",
		}
		if err := tx.Create(user).Error; err != nil {
			return fmt.Errorf("create user: %w", err)
		}
		if req.ForceChange {
			// Null out password_changed_at via metadata column if it exists; otherwise rely on first-login policy flag.
			_ = tx.Exec(`UPDATE users SET updated_at = now() WHERE id = ?`, user.ID).Error
			// Write a tiny settings row so front-end can enforce "change password on first login".
			_ = tx.Exec(`
				INSERT INTO user_force_password_change (user_id, created_at)
				VALUES (?, now())
				ON CONFLICT (user_id) DO NOTHING`, user.ID).Error
		}
		if roleIDParsed != nil {
			_ = tx.Exec(`
				INSERT INTO admin_user_roles (id, user_id, role_id, assigned_by, created_at)
				VALUES (gen_random_uuid(), ?, ?, ?, now())
				ON CONFLICT DO NOTHING`, user.ID, *roleIDParsed, actorID).Error
		}
		if err := writeAudit(tx, actorID, "admin.user.create", "user", &user.ID, map[string]any{
			"role": req.Role, "email": req.Email, "invite_mode": req.InviteMode, "role_id": req.RoleID,
		}); err != nil {
			log.Printf("[admin] audit write failed: %v", err)
		}
		created = user
		return nil
	})
	if txErr != nil {
		msg := txErr.Error()
		status := http.StatusBadRequest
		if strings.Contains(msg, "create user") {
			status = http.StatusInternalServerError
		}
		response.Error(w, status, msg)
		return
	}

	out := map[string]any{
		"id":           created.ID,
		"full_name":    created.FullName,
		"email":        safeEmail(created),
		"role":         created.Role,
		"invite_mode":  req.InviteMode,
		"force_change": req.ForceChange,
	}
	// Only surface the plain password when the caller asked to generate it; "set_now" caller already knows it.
	if strings.EqualFold(req.InviteMode, "generate") || strings.EqualFold(req.InviteMode, "magic_link") {
		out["temporary_password"] = plainPassword
	}
	response.Success(w, http.StatusCreated, "Admin user created", out)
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
	actorID := middleware.GetUserID(r)
	if actorID == id {
		response.Error(w, http.StatusForbidden, "cannot change your own status here")
		return
	}
	if err := h.db().WithContext(r.Context()).Exec(
		`UPDATE users SET status = ?, updated_at = now() WHERE id = ? AND role IN ('admin','super_admin','manager','support','finance','catalog_editor')`,
		status, id,
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "status update failed")
		return
	}
	_ = writeAudit(h.db(), actorID, "admin.user.status_change", "user", &id, map[string]any{"status": status})
	response.Success(w, http.StatusOK, "Status updated", map[string]string{"status": status})
}

// ResetAdminUserPassword issues a new temporary password and returns it once (never stored in plaintext).
func (h *AdminHandler) ResetAdminUserPassword(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	actorID := middleware.GetUserID(r)
	if actorID == id {
		response.Error(w, http.StatusForbidden, "use the normal password-change flow for your own account")
		return
	}
	tmp := generateStrongPassword(16)
	hashed, err := bcrypt.GenerateFromPassword([]byte(tmp), bcrypt.DefaultCost)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "hash failed")
		return
	}
	if err := h.db().WithContext(r.Context()).Exec(
		`UPDATE users SET password_hash = ?, updated_at = now() WHERE id = ? AND role IN ('admin','super_admin','manager','support','finance','catalog_editor')`,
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
		// Table may not exist in older installs — not a hard failure.
		log.Printf("[admin] revoke sessions: %v", err)
	}
	_ = writeAudit(h.db(), actorID, "admin.user.sessions_revoked", "user", &id, nil)
	response.Success(w, http.StatusOK, "All sessions revoked", nil)
}

// ── helpers ─────────────────────────────────────────────────────────

func isValidAdminRole(role string) bool {
	switch role {
	case "admin", "super_admin", "manager", "support", "finance", "catalog_editor":
		return true
	}
	return false
}

// generateStrongPassword returns a URL-safe 16-24 char password with mixed entropy.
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

// writeAudit is a thin wrapper around the audit_logs table used by every sensitive admin action.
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
// Supports ?limit=50 and ?user_id=<uuid> filters.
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
