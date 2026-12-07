// handler_multi_account.go defines multi-role/linked-account models, shared helpers, route registration, and role switching endpoints.
package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/shared/phone"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// ── Models ───────────────────────────────────────────────────

type UserActiveRole struct {
	ID         uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID     uuid.UUID  `gorm:"type:uuid;not null" json:"user_id"`
	Role       string     `gorm:"size:20;not null" json:"role"`
	IsActive   bool       `gorm:"default:true" json:"is_active"`
	AppliedAt  time.Time  `gorm:"default:now()" json:"applied_at"`
	ApprovedAt *time.Time `json:"approved_at,omitempty"`
	ApprovedBy *uuid.UUID `json:"approved_by,omitempty"`
	CreatedAt  time.Time  `gorm:"default:now()" json:"created_at"`
}

func (UserActiveRole) TableName() string { return "user_active_roles" }

type LinkedAccount struct {
	ID            uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	PrimaryUserID uuid.UUID  `gorm:"type:uuid;not null" json:"primary_user_id"`
	LinkedUserID  uuid.UUID  `gorm:"type:uuid;not null" json:"linked_user_id"`
	LinkType      string     `gorm:"size:20;default:'self'" json:"link_type"`
	Label         *string    `gorm:"size:50" json:"label,omitempty"`
	LinkedAt      time.Time  `gorm:"default:now()" json:"linked_at"`
	LinkedBy      *uuid.UUID `json:"linked_by,omitempty"`
	IsActive      bool       `gorm:"default:true" json:"is_active"`
}

func (LinkedAccount) TableName() string { return "linked_accounts" }

// ── Request / Response types ─────────────────────────────────

type SwitchRoleRequest struct {
	Role string `json:"role" validate:"required"`
}

type AddRoleRequest struct {
	Role string `json:"role" validate:"required"`
}

type LinkAccountRequest struct {
	Phone       string `json:"phone"`
	Password    string `json:"password,omitempty"`
	OTPCode     string `json:"otp_code,omitempty"`
	Code        string `json:"code,omitempty"`
	CountryCode string `json:"country_code,omitempty"`
	Label       string `json:"label,omitempty"`
	LinkType    string `json:"link_type,omitempty"`
}

type SendLinkedAccountOTPRequest struct {
	Phone       string `json:"phone"`
	CountryCode string `json:"country_code,omitempty"`
}

type CreateAccountWithOTPRequest struct {
	Phone       string `json:"phone"`
	OTPCode     string `json:"otp_code"`
	Code        string `json:"code,omitempty"`
	FullName    string `json:"full_name"`
	Password    string `json:"password,omitempty"`
	CountryCode string `json:"country_code,omitempty"`
	Email       string `json:"email,omitempty"`
	Label       string `json:"label,omitempty"`
	LinkType    string `json:"link_type,omitempty"`
	SwitchNow   bool   `json:"switch_now,omitempty"`
}

type RegisterSubAccountRequest struct {
	FullName    string `json:"full_name"`
	Phone       string `json:"phone"`
	CountryCode string `json:"country_code,omitempty"`
	Password    string `json:"password"`
	Email       string `json:"email,omitempty"`
	Label       string `json:"label,omitempty"`
	LinkType    string `json:"link_type,omitempty"`
}

type SwitchAccountRequest struct {
	UserID       string `json:"user_id"`
	TargetUserID string `json:"target_user_id,omitempty"`
}

type RoleInfo struct {
	Role       string     `json:"role"`
	Status     string     `json:"status"`
	IsActive   bool       `json:"is_active"`
	AppliedAt  time.Time  `json:"applied_at"`
	ApprovedAt *time.Time `json:"approved_at,omitempty"`
}

type LinkedAccountInfo struct {
	ID             uuid.UUID `json:"id" gorm:"column:id"`
	UserID         uuid.UUID `json:"user_id" gorm:"column:user_id"`
	FullName       string    `json:"full_name" gorm:"column:full_name"`
	Phone          string    `json:"phone" gorm:"column:phone"`
	Role           string    `json:"role" gorm:"column:role"`
	AvatarURL      *string   `json:"avatar_url,omitempty" gorm:"column:avatar_url"`
	Label          *string   `json:"label,omitempty" gorm:"column:label"`
	LinkType       string    `json:"link_type" gorm:"column:link_type"`
	AvailableRoles []string  `json:"available_roles,omitempty" gorm:"-"`
}

var errAlreadyLinked = errors.New("already_linked")

// ── Route registration ───────────────────────────────────────

func (h *AuthHandler) RegisterMultiAccountRoutes(r chi.Router, authMW func(http.Handler) http.Handler) {
	r.Group(func(protected chi.Router) {
		protected.Use(authMW)
		protected.Get("/auth/roles", h.ListMyRoles)
		protected.Post("/auth/roles/switch", h.SwitchRole)
		protected.Post("/auth/roles/add", h.AddRole)
		protected.Get("/auth/accounts", h.ListLinkedAccounts)
		protected.Post("/auth/accounts/link", h.LinkAccount)
		protected.Post("/auth/accounts/send-otp", h.SendLinkedAccountOTP)
		protected.Post("/auth/accounts/create-otp", h.CreateOrLinkAccountWithOTP)
		protected.Post("/auth/accounts/register-sub", h.RegisterSubAccount)
		protected.Post("/auth/accounts/switch", h.SwitchAccount)
		protected.Delete("/auth/accounts/{id}", h.UnlinkAccount)
	})
	registerAdminImpersonateRoutes(r, authMW, h)
}

// ── Helpers ──────────────────────────────────────────────────

func (h *AuthHandler) maDB() *gorm.DB {
	if h == nil || h.service == nil {
		return nil
	}
	type dbGetter interface{ DB() *gorm.DB }
	if g, ok := h.service.(dbGetter); ok {
		return g.DB()
	}
	return nil
}

func (h *AuthHandler) maRDB() *redis.Client {
	if h == nil || h.service == nil {
		return nil
	}
	type rdbGetter interface{ RDB() *redis.Client }
	if g, ok := h.service.(rdbGetter); ok {
		return g.RDB()
	}
	return nil
}

func (h *AuthHandler) invalidateProfile(ctx context.Context, userID uuid.UUID) {
	if h == nil || h.service == nil || userID == uuid.Nil {
		return
	}
	type profileInvalidator interface {
		InvalidateProfile(context.Context, uuid.UUID)
	}
	if inv, ok := h.service.(profileInvalidator); ok {
		inv.InvalidateProfile(ctx, userID)
	}
}

func requireAuthUserID(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized", map[string]interface{}{"code": "unauthorized"})
		return uuid.Nil, false
	}
	return userID, true
}

func normalizeRoleInput(raw string) string {
	role := strings.ToLower(strings.TrimSpace(raw))
	if role == "rider" {
		return RoleDriver
	}
	return role
}

func isValidRole(role string) bool {
	switch role {
	case RoleCustomer, RoleMerchant, RoleDriver, RoleAdmin, RoleSuperAdmin:
		return true
	default:
		return false
	}
}

func isAdminRole(role string) bool {
	r := normalizeRoleInput(role)
	return r == RoleAdmin || r == RoleSuperAdmin
}

func normalizeLinkType(raw string) (string, bool) {
	lt := strings.ToLower(strings.TrimSpace(raw))
	if lt == "" {
		return "self", true
	}
	switch lt {
	case "self", "family", "business":
		return lt, true
	default:
		return "", false
	}
}

func normalizeLabel(raw string) *string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil
	}
	if utf8.RuneCountInString(trimmed) > 50 {
		runes := []rune(trimmed)
		trimmed = string(runes[:50])
	}
	return &trimmed
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if trimmed := strings.TrimSpace(v); trimmed != "" {
			return trimmed
		}
	}
	return ""
}

func phonesMatch(a, b string) bool {
	ta := strings.TrimSpace(a)
	tb := strings.TrimSpace(b)
	if ta == "" || tb == "" {
		return false
	}
	if ta == tb {
		return true
	}
	va := phone.LookupVariants(ta)
	vb := phone.LookupVariants(tb)
	set := make(map[string]struct{}, len(va))
	for _, x := range va {
		set[x] = struct{}{}
	}
	for _, y := range vb {
		if _, ok := set[y]; ok {
			return true
		}
	}
	return false
}

func (h *AuthHandler) verifyStoredOTP(ctx context.Context, rawPhone, countryCode, code string) (string, error) {
	rdb := h.maRDB()
	if rdb == nil {
		return "", errors.New("redis cache is unavailable")
	}

	resolvedCountry := phone.ResolveCountry(countryCode, rawPhone)
	normPhone, err := phone.NormalizeE164(rawPhone, resolvedCountry)
	if err != nil {
		return "", ErrInvalidPhone
	}

	seen := make(map[string]struct{}, 8)
	keys := make([]string, 0, 8)
	addKey := func(p string) {
		p = strings.TrimSpace(p)
		if p == "" {
			return
		}
		k := "otp:" + p
		if _, ok := seen[k]; !ok {
			seen[k] = struct{}{}
			keys = append(keys, k)
		}
	}

	addKey(normPhone)
	addKey(rawPhone)
	for _, v := range phone.LookupVariants(rawPhone) {
		addKey(v)
	}

	cleanCode := strings.TrimSpace(code)
	for _, k := range keys {
		stored, getErr := rdb.Get(ctx, k).Result()
		if getErr == nil && stored != "" {
			if stored != cleanCode {
				return "", ErrOTPIncorrect
			}
			_ = rdb.Del(ctx, k)
			return normPhone, nil
		}
	}
	return "", ErrOTPExpired
}

func findUserByPhoneVariants(ctx context.Context, db *gorm.DB, rawPhone string) (*models.User, error) {
	variants := phone.LookupVariants(rawPhone)
	if len(variants) == 0 {
		return nil, nil
	}
	var user models.User
	err := db.WithContext(ctx).Where("phone IN ?", variants).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func hasAdminPrivilege(ctx context.Context, db *gorm.DB, userID uuid.UUID, primaryRole string) (bool, error) {
	if isAdminRole(primaryRole) {
		return true, nil
	}
	var cnt int64
	if err := db.WithContext(ctx).Raw(
		`SELECT COUNT(*) FROM user_active_roles WHERE user_id = ? AND role IN ('admin', 'super_admin') AND is_active = true`,
		userID,
	).Scan(&cnt).Error; err != nil {
		return false, err
	}
	return cnt > 0, nil
}

func upsertOrReactivateLink(
	ctx context.Context,
	db *gorm.DB,
	primaryUserID, linkedUserID uuid.UUID,
	linkType string,
	label *string,
	linkedBy uuid.UUID,
	failIfActive bool,
) (*LinkedAccount, bool, error) {
	var existing LinkedAccount
	res := db.WithContext(ctx).Raw(
		`SELECT id, primary_user_id, linked_user_id, link_type, label, linked_at, linked_by, is_active
		 FROM linked_accounts
		 WHERE (primary_user_id = ? AND linked_user_id = ?) OR (primary_user_id = ? AND linked_user_id = ?)
		 LIMIT 1`,
		primaryUserID, linkedUserID, linkedUserID, primaryUserID,
	).Scan(&existing)

	if res.Error == nil && res.RowsAffected > 0 {
		if existing.IsActive && failIfActive {
			return nil, false, errAlreadyLinked
		}
		wasInactive := !existing.IsActive
		newLabel := existing.Label
		if label != nil {
			newLabel = label
		}
		now := time.Now().UTC()
		if uerr := db.WithContext(ctx).Exec(
			`UPDATE linked_accounts
			 SET is_active = true, link_type = ?, label = ?, linked_at = ?, linked_by = ?
			 WHERE id = ?`,
			linkType, newLabel, now, linkedBy, existing.ID,
		).Error; uerr != nil {
			return nil, false, uerr
		}
		existing.IsActive = true
		existing.LinkType = linkType
		existing.Label = newLabel
		existing.LinkedAt = now
		existing.LinkedBy = &linkedBy
		return &existing, wasInactive, nil
	}

	if res.Error != nil {
		return nil, false, res.Error
	}

	newID := uuid.New()
	now := time.Now().UTC()
	if ierr := db.WithContext(ctx).Exec(
		`INSERT INTO linked_accounts (id, primary_user_id, linked_user_id, link_type, label, linked_at, linked_by, is_active)
		 VALUES (?, ?, ?, ?, ?, ?, ?, true)`,
		newID, primaryUserID, linkedUserID, linkType, label, now, linkedBy,
	).Error; ierr != nil {
		return nil, false, ierr
	}

	return &LinkedAccount{
		ID:            newID,
		PrimaryUserID: primaryUserID,
		LinkedUserID:  linkedUserID,
		LinkType:      linkType,
		Label:         label,
		LinkedAt:      now,
		LinkedBy:      &linkedBy,
		IsActive:      true,
	}, false, nil
}

func createCustomerAccount(
	ctx context.Context,
	db *gorm.DB,
	fullName, normPhone, rawPassword, countryCode, rawEmail string,
	phoneVerified bool,
) (*models.User, error) {
	cleanEmail := strings.ToLower(strings.TrimSpace(rawEmail))
	if cleanEmail != "" {
		var emailCnt int64
		if err := db.WithContext(ctx).Raw(`SELECT COUNT(*) FROM users WHERE LOWER(email) = LOWER(?)`, cleanEmail).Scan(&emailCnt).Error; err != nil {
			return nil, err
		}
		if emailCnt > 0 {
			return nil, ErrEmailTaken
		}
	}

	var passwordHash string
	if rawPassword != "" {
		hashed, err := bcrypt.GenerateFromPassword([]byte(rawPassword), bcrypt.DefaultCost)
		if err != nil {
			return nil, fmt.Errorf("failed to hash password: %w", err)
		}
		passwordHash = string(hashed)
	}

	cc, currency, timezone := resolveUserLocaleDefaults(countryCode, normPhone)
	newUser := &models.User{
		ID:            uuid.New(),
		FullName:      strings.TrimSpace(fullName),
		Phone:         normPhone,
		PasswordHash:  passwordHash,
		Locale:        "en",
		CountryCode:   cc,
		Currency:      currency,
		Timezone:      timezone,
		Role:          RoleCustomer,
		Status:        StatusActive,
		PhoneVerified: phoneVerified,
	}
	if cleanEmail != "" {
		newUser.Email = &cleanEmail
	}

	if err := db.WithContext(ctx).Create(newUser).Error; err != nil {
		errStr := err.Error()
		if strings.Contains(errStr, "users_phone_key") || (strings.Contains(errStr, "duplicate key") && strings.Contains(errStr, "phone")) {
			return nil, ErrPhoneTaken
		}
		if strings.Contains(errStr, "users_email_key") || (strings.Contains(errStr, "duplicate key") && strings.Contains(errStr, "email")) {
			return nil, ErrEmailTaken
		}
		return nil, err
	}

	_ = db.WithContext(ctx).Exec(
		`INSERT INTO user_active_roles (user_id, role, is_active, approved_at)
		 VALUES (?, ?, true, now())
		 ON CONFLICT (user_id, role) DO NOTHING`,
		newUser.ID, RoleCustomer,
	).Error

	return newUser, nil
}

// ── Handlers ─────────────────────────────────────────────────

func (h *AuthHandler) ListMyRoles(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireAuthUserID(w, r)
	if !ok {
		return
	}

	db := h.maDB()
	if db == nil {
		currentRole := normalizeRoleInput(middleware.GetUserRole(r))
		availRoles := []string{}
		pendingRoles := []string{}
		if h.service != nil {
			if profile, err := h.service.GetProfile(r.Context(), userID); err == nil && profile != nil {
				if profile.Role != "" {
					currentRole = normalizeRoleInput(profile.Role)
				}
				availRoles = append(availRoles, profile.AvailableRoles...)
				pendingRoles = append(pendingRoles, profile.PendingRoles...)
			}
		}
		if currentRole == "" {
			currentRole = RoleCustomer
		}
		if len(availRoles) == 0 {
			availRoles = append(availRoles, currentRole)
			if currentRole != RoleCustomer {
				availRoles = append(availRoles, RoleCustomer)
			}
		}
		roles := make([]RoleInfo, 0, len(availRoles)+len(pendingRoles))
		for _, role := range availRoles {
			roles = append(roles, RoleInfo{Role: role, Status: "active", IsActive: true})
		}
		for _, role := range pendingRoles {
			roles = append(roles, RoleInfo{Role: role, Status: "pending", IsActive: false})
		}
		response.Success(w, http.StatusOK, "Roles retrieved", map[string]interface{}{
			"current_role":    currentRole,
			"available_roles": availRoles,
			"pending_roles":   pendingRoles,
			"roles":           roles,
		})
		return
	}

	var userRow struct {
		Role   string `gorm:"column:role"`
		Status string `gorm:"column:status"`
	}
	userRes := db.WithContext(r.Context()).Raw(
		`SELECT role, status FROM users WHERE id = ? AND deleted_at IS NULL LIMIT 1`,
		userID,
	).Scan(&userRow)
	if userRes.Error != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to fetch user")
		return
	}
	if userRes.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "User not found")
		return
	}

	var dbRoles []UserActiveRole
	if err := db.WithContext(r.Context()).Raw(
		`SELECT id, user_id, role, is_active, applied_at, approved_at, approved_by, created_at
		 FROM user_active_roles
		 WHERE user_id = ?
		 ORDER BY created_at ASC`,
		userID,
	).Scan(&dbRoles).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to fetch roles")
		return
	}

	availSet := make(map[string]bool)
	pendingSet := make(map[string]bool)
	availRoles := make([]string, 0, len(dbRoles)+1)
	pendingRoles := make([]string, 0)
	out := make([]RoleInfo, 0, len(dbRoles)+1)
	roleSeenInOut := make(map[string]bool, len(dbRoles)+1)

	for _, ro := range dbRoles {
		norm := normalizeRoleInput(ro.Role)
		if norm == "" {
			continue
		}
		approved := ro.IsActive && ro.ApprovedAt != nil
		status := "pending"
		if approved {
			status = "active"
			if !availSet[norm] {
				availSet[norm] = true
				availRoles = append(availRoles, norm)
			}
		} else if !pendingSet[norm] {
			pendingSet[norm] = true
			pendingRoles = append(pendingRoles, norm)
		}
		roleSeenInOut[norm] = true
		out = append(out, RoleInfo{
			Role:       norm,
			Status:     status,
			IsActive:   ro.IsActive,
			AppliedAt:  ro.AppliedAt,
			ApprovedAt: ro.ApprovedAt,
		})
	}

	curRole := normalizeRoleInput(userRow.Role)
	ensureActive := func(r string) {
		if r == "" {
			return
		}
		if !availSet[r] {
			availSet[r] = true
			availRoles = append(availRoles, r)
		}
		if !roleSeenInOut[r] {
			roleSeenInOut[r] = true
			out = append(out, RoleInfo{
				Role:     r,
				Status:   "active",
				IsActive: true,
			})
		}
	}

	ensureActive(curRole)
	if userRow.Status == StatusActive ||
		curRole == RoleMerchant || curRole == RoleDriver || curRole == RoleAdmin || curRole == RoleSuperAdmin ||
		availSet[RoleMerchant] || availSet[RoleDriver] || availSet[RoleAdmin] || availSet[RoleSuperAdmin] {
		ensureActive(RoleCustomer)
	}

	filteredPending := make([]string, 0, len(pendingRoles))
	for _, r := range pendingRoles {
		if !availSet[r] {
			filteredPending = append(filteredPending, r)
		}
	}

	response.Success(w, http.StatusOK, "Roles retrieved", map[string]interface{}{
		"current_role":    curRole,
		"available_roles": availRoles,
		"pending_roles":   filteredPending,
		"roles":           out,
	})
}

func (h *AuthHandler) SwitchRole(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireAuthUserID(w, r)
	if !ok {
		return
	}
	db := h.maDB()
	if db == nil {
		response.Error(w, http.StatusInternalServerError, "Database unavailable")
		return
	}

	var req SwitchRoleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request")
		return
	}

	targetRole := normalizeRoleInput(req.Role)
	if !isValidRole(targetRole) {
		response.Error(w, http.StatusBadRequest, "Invalid role. Must be customer, merchant, driver, admin, or super_admin", map[string]interface{}{"code": "invalid_role"})
		return
	}

	var curUser struct {
		Role   string `gorm:"column:role"`
		Status string `gorm:"column:status"`
	}
	curRes := db.WithContext(r.Context()).Raw(
		`SELECT role, status FROM users WHERE id = ? AND deleted_at IS NULL LIMIT 1`,
		userID,
	).Scan(&curUser)
	if curRes.Error != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to verify user")
		return
	}
	if curRes.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "User not found")
		return
	}

	if curUser.Status != StatusActive {
		response.Error(w, http.StatusForbidden, "Account is disabled", map[string]interface{}{"code": "account_disabled"})
		return
	}

	curRole := normalizeRoleInput(curUser.Role)
	if targetRole != RoleCustomer && curRole != targetRole {
		var roleCount int64
		if err := db.WithContext(r.Context()).Raw(
			`SELECT COUNT(*) FROM user_active_roles
			 WHERE user_id = ? AND role = ? AND is_active = true AND approved_at IS NOT NULL`,
			userID, targetRole,
		).Scan(&roleCount).Error; err != nil {
			response.Error(w, http.StatusInternalServerError, "Failed to verify role")
			return
		}
		if roleCount == 0 {
			response.Error(w, http.StatusForbidden, "You don't have an approved active role for this portal. Complete onboarding first.", map[string]interface{}{"code": "role_not_approved"})
			return
		}
	}

	if err := db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		// Safety: ensure current role (especially admin / super_admin) is preserved in user_active_roles before switching.
		if isValidRole(curRole) {
			if err := tx.Exec(
				`INSERT INTO user_active_roles (user_id, role, is_active, approved_at)
				 VALUES (?, ?, true, now())
				 ON CONFLICT (user_id, role) DO UPDATE
				 SET is_active = true, approved_at = COALESCE(user_active_roles.approved_at, now())`,
				userID, curRole,
			).Error; err != nil {
				return err
			}
		}
		if targetRole == RoleCustomer {
			if err := tx.Exec(
				`INSERT INTO user_active_roles (user_id, role, is_active, approved_at)
				 VALUES (?, ?, true, now())
				 ON CONFLICT (user_id, role) DO UPDATE
				 SET is_active = true, approved_at = COALESCE(user_active_roles.approved_at, now())`,
				userID, RoleCustomer,
			).Error; err != nil {
				return err
			}
		}
		return tx.Exec(`UPDATE users SET role = ?, updated_at = now() WHERE id = ?`, targetRole, userID).Error
	}); err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to switch role")
		return
	}

	h.invalidateProfile(r.Context(), userID)

	authRes, err := h.service.IssueSessionForUser(r.Context(), userID, r.UserAgent(), r.RemoteAddr)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to refresh session")
		return
	}
	response.Success(w, http.StatusOK, "Role switched successfully", authRes)
}

func (h *AuthHandler) AddRole(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireAuthUserID(w, r)
	if !ok {
		return
	}
	db := h.maDB()
	if db == nil {
		response.Error(w, http.StatusInternalServerError, "Database unavailable")
		return
	}

	var req AddRoleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request")
		return
	}

	role := normalizeRoleInput(req.Role)
	if role != RoleMerchant && role != RoleDriver {
		response.Error(w, http.StatusBadRequest, "Can only apply for merchant or driver role", map[string]interface{}{"code": "invalid_role"})
		return
	}

	var verifiedCount int64
	if role == RoleMerchant {
		_ = db.WithContext(r.Context()).Raw(
			`SELECT COUNT(*) FROM merchants WHERE user_id = ? AND deleted_at IS NULL AND (status = 'active' OR is_verified = true)`,
			userID,
		).Scan(&verifiedCount).Error
	} else {
		_ = db.WithContext(r.Context()).Raw(
			`SELECT COUNT(*) FROM drivers WHERE user_id = ? AND deleted_at IS NULL AND is_verified = true`,
			userID,
		).Scan(&verifiedCount).Error
	}
	alreadyVerifiedPartner := verifiedCount > 0

	var existing UserActiveRole
	roleRes := db.WithContext(r.Context()).Raw(
		`SELECT id, user_id, role, is_active, applied_at, approved_at, approved_by, created_at
		 FROM user_active_roles WHERE user_id = ? AND role = ? LIMIT 1`,
		userID, role,
	).Scan(&existing)

	if roleRes.Error != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to check role status")
		return
	}

	if roleRes.RowsAffected > 0 {
		if existing.IsActive && existing.ApprovedAt != nil {
			response.Error(w, http.StatusConflict, "You already have this active role", map[string]interface{}{
				"code": "already_active",
				"role": role,
			})
			return
		}
		if alreadyVerifiedPartner {
			if uerr := db.WithContext(r.Context()).Exec(
				`UPDATE user_active_roles SET is_active = true, approved_at = COALESCE(approved_at, now()) WHERE id = ?`,
				existing.ID,
			).Error; uerr != nil {
				response.Error(w, http.StatusInternalServerError, "Failed to activate role")
				return
			}
			h.invalidateProfile(r.Context(), userID)
			response.Success(w, http.StatusOK, "Role activated", map[string]interface{}{
				"role":   role,
				"status": "approved",
			})
			return
		}
		if existing.IsActive {
			_ = db.WithContext(r.Context()).Exec(
				`UPDATE user_active_roles SET is_active = false WHERE id = ? AND approved_at IS NULL`,
				existing.ID,
			).Error
		}
		h.invalidateProfile(r.Context(), userID)
		response.Success(w, http.StatusOK, "Role application is pending onboarding", map[string]interface{}{
			"role":   role,
			"status": "pending_onboarding",
		})
		return
	}

	newID := uuid.New()
	if alreadyVerifiedPartner {
		if ierr := db.WithContext(r.Context()).Exec(
			`INSERT INTO user_active_roles (id, user_id, role, is_active, applied_at, approved_at, created_at)
			 VALUES (?, ?, ?, true, now(), now(), now())`,
			newID, userID, role,
		).Error; ierr != nil {
			response.Error(w, http.StatusInternalServerError, "Failed to add role")
			return
		}
		h.invalidateProfile(r.Context(), userID)
		response.Success(w, http.StatusCreated, "Role activated", map[string]interface{}{
			"role":   role,
			"status": "approved",
		})
		return
	}

	// Security fix: raw self-application must NEVER auto-approve or activate the partner role.
	if ierr := db.WithContext(r.Context()).Exec(
		`INSERT INTO user_active_roles (id, user_id, role, is_active, applied_at, approved_at, created_at)
		 VALUES (?, ?, ?, false, now(), NULL, now())`,
		newID, userID, role,
	).Error; ierr != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to submit role application")
		return
	}

	h.invalidateProfile(r.Context(), userID)
	response.Success(w, http.StatusCreated, "Role application submitted for onboarding", map[string]interface{}{
		"role":   role,
		"status": "pending_onboarding",
	})
}
