// handler_linked_accounts.go handles linked account discovery, OTP verification, sub-account registration, linking, switching, and unlinking.
package auth

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/shared/phone"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"golang.org/x/crypto/bcrypt"
)

func (h *AuthHandler) ListLinkedAccounts(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireAuthUserID(w, r)
	if !ok {
		return
	}
	db := h.maDB()
	if db == nil {
		response.Error(w, http.StatusInternalServerError, "Database unavailable")
		return
	}

	var accounts []LinkedAccountInfo
	err := db.WithContext(r.Context()).Raw(`
		SELECT la.id AS id, u.id AS user_id, u.full_name AS full_name, u.phone AS phone,
		       u.role AS role, u.avatar_url AS avatar_url, la.label AS label, la.link_type AS link_type
		FROM linked_accounts la
		JOIN users u ON u.id = la.linked_user_id
		WHERE la.primary_user_id = ? AND la.is_active = true AND u.deleted_at IS NULL
		UNION
		SELECT la.id AS id, u.id AS user_id, u.full_name AS full_name, u.phone AS phone,
		       u.role AS role, u.avatar_url AS avatar_url, la.label AS label, la.link_type AS link_type
		FROM linked_accounts la
		JOIN users u ON u.id = la.primary_user_id
		WHERE la.linked_user_id = ? AND la.is_active = true AND u.deleted_at IS NULL
		ORDER BY full_name
	`, userID, userID).Scan(&accounts).Error

	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to fetch linked accounts")
		return
	}

	if accounts == nil {
		accounts = []LinkedAccountInfo{}
	}

	if len(accounts) > 0 {
		userIDs := make([]uuid.UUID, 0, len(accounts))
		for _, acct := range accounts {
			userIDs = append(userIDs, acct.UserID)
		}
		var roleRows []struct {
			UserID uuid.UUID `gorm:"column:user_id"`
			Role   string    `gorm:"column:role"`
		}
		if rerr := db.WithContext(r.Context()).Raw(
			`SELECT user_id, role FROM user_active_roles
			 WHERE user_id IN ? AND is_active = true AND approved_at IS NOT NULL`,
			userIDs,
		).Scan(&roleRows).Error; rerr == nil {
			byUser := make(map[uuid.UUID][]string, len(accounts))
			seen := make(map[uuid.UUID]map[string]bool, len(accounts))
			for _, rr := range roleRows {
				norm := normalizeRoleInput(rr.Role)
				if norm == "" {
					continue
				}
				if seen[rr.UserID] == nil {
					seen[rr.UserID] = make(map[string]bool)
				}
				if !seen[rr.UserID][norm] {
					seen[rr.UserID][norm] = true
					byUser[rr.UserID] = append(byUser[rr.UserID], norm)
				}
			}
			for i := range accounts {
				uid := accounts[i].UserID
				if seen[uid] == nil {
					seen[uid] = make(map[string]bool)
				}
				roles := byUser[uid]
				if cur := normalizeRoleInput(accounts[i].Role); cur != "" && !seen[uid][cur] {
					seen[uid][cur] = true
					roles = append(roles, cur)
				}
				if !seen[uid][RoleCustomer] {
					seen[uid][RoleCustomer] = true
					roles = append(roles, RoleCustomer)
				}
				accounts[i].AvailableRoles = roles
			}
		}
	}

	response.Success(w, http.StatusOK, "Linked accounts retrieved", accounts)
}

func (h *AuthHandler) SendLinkedAccountOTP(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireAuthUserID(w, r); !ok {
		return
	}
	if h.service == nil {
		response.Error(w, http.StatusInternalServerError, "Auth service unavailable")
		return
	}

	var req SendLinkedAccountOTPRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request")
		return
	}

	if strings.TrimSpace(req.Phone) == "" {
		response.Error(w, http.StatusBadRequest, "Phone number is required", map[string]interface{}{"code": "invalid_phone"})
		return
	}

	country := phone.ResolveCountry(req.CountryCode, req.Phone)
	normPhone, err := phone.NormalizeE164(req.Phone, country)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Please enter a valid mobile number for your selected country", map[string]interface{}{"code": "invalid_phone"})
		return
	}

	code, err := h.service.SendOTP(r.Context(), normPhone)
	if err != nil {
		writeAuthError(w, "SendLinkedAccountOTP", err)
		return
	}

	result := map[string]interface{}{
		"phone":      normPhone,
		"expires":    120,
		"expires_in": 120,
	}
	if h.appEnv == "development" {
		result["dev_code"] = code
	}

	response.Success(w, http.StatusOK, "OTP sent successfully", result)
}

func (h *AuthHandler) CreateOrLinkAccountWithOTP(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireAuthUserID(w, r)
	if !ok {
		return
	}
	db := h.maDB()
	if db == nil {
		response.Error(w, http.StatusInternalServerError, "Database unavailable")
		return
	}

	var req CreateAccountWithOTPRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request")
		return
	}

	otpCode := firstNonEmpty(req.OTPCode, req.Code)
	if strings.TrimSpace(req.Phone) == "" || otpCode == "" {
		response.Error(w, http.StatusBadRequest, "Phone and OTP code are required", map[string]interface{}{"code": "validation_error"})
		return
	}

	linkType, validLT := normalizeLinkType(req.LinkType)
	if !validLT {
		response.Error(w, http.StatusBadRequest, "Invalid link_type. Must be self, family, or business", map[string]interface{}{"code": "invalid_link_type"})
		return
	}
	labelPtr := normalizeLabel(req.Label)

	// Check self-phone before consuming OTP.
	resolvedCountry := phone.ResolveCountry(req.CountryCode, req.Phone)
	normCandidate, perr := phone.NormalizeE164(req.Phone, resolvedCountry)
	if perr != nil {
		response.Error(w, http.StatusBadRequest, "Please enter a valid mobile number for your selected country", map[string]interface{}{"code": "invalid_phone"})
		return
	}

	var currentPhone string
	if err := db.WithContext(r.Context()).Raw(`SELECT phone FROM users WHERE id = ? AND deleted_at IS NULL LIMIT 1`, userID).Scan(&currentPhone).Error; err == nil && phonesMatch(currentPhone, normCandidate) {
		response.Error(w, http.StatusBadRequest, "Cannot link to your own account", map[string]interface{}{"code": "self_link"})
		return
	}

	normPhone, otpErr := h.verifyStoredOTP(r.Context(), req.Phone, req.CountryCode, otpCode)
	if otpErr != nil {
		if errors.Is(otpErr, ErrInvalidPhone) {
			response.Error(w, http.StatusBadRequest, "Please enter a valid mobile number for your selected country", map[string]interface{}{"code": "invalid_phone"})
			return
		}
		writeAuthError(w, "CreateOrLinkAccountWithOTP", otpErr)
		return
	}

	target, err := findUserByPhoneVariants(r.Context(), db, normPhone)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to look up phone number")
		return
	}

	wasCreated := false
	if target != nil {
		if target.ID == userID {
			response.Error(w, http.StatusBadRequest, "Cannot link to your own account", map[string]interface{}{"code": "self_link"})
			return
		}
		if target.DeletedAt != nil || target.Status != StatusActive {
			response.Error(w, http.StatusForbidden, "Target account is disabled or deleted", map[string]interface{}{"code": "account_disabled"})
			return
		}
		isAdmin, aerr := hasAdminPrivilege(r.Context(), db, target.ID, target.Role)
		if aerr != nil {
			response.Error(w, http.StatusInternalServerError, "Failed to validate target account")
			return
		}
		if isAdmin {
			response.Error(w, http.StatusForbidden, "Cannot link administrative accounts via self-service", map[string]interface{}{"code": "admin_link_forbidden"})
			return
		}
		if !target.PhoneVerified {
			_ = db.WithContext(r.Context()).Exec(`UPDATE users SET phone_verified = true, updated_at = now() WHERE id = ?`, target.ID).Error
			h.invalidateProfile(r.Context(), target.ID)
		}
	} else {
		if len(strings.TrimSpace(req.FullName)) < 2 {
			response.Error(w, http.StatusBadRequest, "Full name is required (minimum 2 characters)", map[string]interface{}{"code": "validation_error"})
			return
		}
		if req.Password != "" && len(req.Password) < 6 {
			response.Error(w, http.StatusBadRequest, "Password must be at least 6 characters", map[string]interface{}{"code": "validation_error"})
			return
		}
		createdUser, cerr := createCustomerAccount(r.Context(), db, req.FullName, normPhone, req.Password, req.CountryCode, req.Email, true)
		if cerr != nil {
			switch {
			case errors.Is(cerr, ErrPhoneTaken):
				response.Error(w, http.StatusConflict, "Phone number is already registered", map[string]interface{}{"code": "phone_taken"})
			case errors.Is(cerr, ErrEmailTaken):
				response.Error(w, http.StatusConflict, "Email is already registered", map[string]interface{}{"code": "email_taken"})
			default:
				response.Error(w, http.StatusInternalServerError, "Failed to create linked account")
			}
			return
		}
		target = createdUser
		wasCreated = true
	}

	link, reactivated, lerr := upsertOrReactivateLink(r.Context(), db, userID, target.ID, linkType, labelPtr, userID, true)
	if lerr != nil {
		if errors.Is(lerr, errAlreadyLinked) {
			response.Error(w, http.StatusConflict, "This account is already linked", map[string]interface{}{"code": "already_linked"})
			return
		}
		response.Error(w, http.StatusInternalServerError, "Failed to link account")
		return
	}

	linkedProfile, perr := h.service.GetProfile(r.Context(), target.ID)
	if perr != nil || linkedProfile == nil {
		linkedProfile = &UserPublicResponse{
			ID:            target.ID,
			FullName:      target.FullName,
			Phone:         target.Phone,
			Role:          target.Role,
			CountryCode:   target.CountryCode,
			Currency:      target.Currency,
			Timezone:      target.Timezone,
			Status:        target.Status,
			PhoneVerified: target.PhoneVerified,
		}
	}

	resData := map[string]interface{}{
		"link_id":     link.ID,
		"created":     wasCreated,
		"reactivated": reactivated,
		"linked_user": linkedProfile,
	}

	if req.SwitchNow {
		session, serr := h.service.IssueSessionForUser(r.Context(), target.ID, r.UserAgent(), r.RemoteAddr)
		if serr != nil {
			response.Error(w, http.StatusInternalServerError, "Account linked, but failed to issue session")
			return
		}
		resData["session"] = session
	}

	statusCode := http.StatusCreated
	msg := "Account created and linked"
	if !wasCreated {
		if reactivated {
			statusCode = http.StatusOK
			msg = "Account link reactivated"
		} else {
			msg = "Account linked successfully"
		}
	}
	response.Success(w, statusCode, msg, resData)
}

func (h *AuthHandler) RegisterSubAccount(w http.ResponseWriter, r *http.Request) {
	currentUserID, ok := requireAuthUserID(w, r)
	if !ok {
		return
	}
	db := h.maDB()
	if db == nil {
		response.Error(w, http.StatusInternalServerError, "Database unavailable")
		return
	}

	var req RegisterSubAccountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request")
		return
	}

	if strings.TrimSpace(req.Phone) == "" || req.Password == "" {
		response.Error(w, http.StatusBadRequest, "Phone and password are required", map[string]interface{}{"code": "validation_error"})
		return
	}

	country := phone.ResolveCountry(req.CountryCode, req.Phone)
	normPhone, err := phone.NormalizeE164(req.Phone, country)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Please enter a valid mobile number for your selected country", map[string]interface{}{"code": "invalid_phone"})
		return
	}

	linkType, validLT := normalizeLinkType(req.LinkType)
	if !validLT {
		response.Error(w, http.StatusBadRequest, "Invalid link_type. Must be self, family, or business", map[string]interface{}{"code": "invalid_link_type"})
		return
	}
	labelPtr := normalizeLabel(req.Label)

	var currentPhone string
	curPhoneRes := db.WithContext(r.Context()).Raw(`SELECT phone FROM users WHERE id = ? AND deleted_at IS NULL LIMIT 1`, currentUserID).Scan(&currentPhone)
	if curPhoneRes.Error != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to verify current user")
		return
	}
	if curPhoneRes.RowsAffected == 0 {
		response.Error(w, http.StatusUnauthorized, "Current user account not found", map[string]interface{}{"code": "unauthorized"})
		return
	}

	if phonesMatch(currentPhone, normPhone) {
		response.Error(w, http.StatusBadRequest, "Phone matches your currently signed-in account", map[string]interface{}{"code": "same_phone"})
		return
	}

	existing, err := findUserByPhoneVariants(r.Context(), db, normPhone)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to check phone number")
		return
	}

	if existing != nil {
		if existing.ID == currentUserID {
			response.Error(w, http.StatusBadRequest, "Phone matches your currently signed-in account", map[string]interface{}{"code": "same_phone"})
			return
		}
		isAdmin, aerr := hasAdminPrivilege(r.Context(), db, existing.ID, existing.Role)
		if aerr != nil {
			response.Error(w, http.StatusInternalServerError, "Failed to validate target account")
			return
		}
		if isAdmin {
			response.Error(w, http.StatusForbidden, "Cannot link administrative accounts via self-service", map[string]interface{}{"code": "admin_link_forbidden"})
			return
		}
		if existing.PasswordHash == "" {
			response.Error(w, http.StatusConflict, "Phone number is already registered without a password. Link via OTP instead.", map[string]interface{}{"code": "phone_taken"})
			return
		}
		if err := bcrypt.CompareHashAndPassword([]byte(existing.PasswordHash), []byte(req.Password)); err != nil {
			response.Error(w, http.StatusUnauthorized, "Incorrect password for this phone number", map[string]interface{}{"code": "invalid_credentials"})
			return
		}
		if existing.DeletedAt != nil || existing.Status != StatusActive {
			response.Error(w, http.StatusForbidden, "Account is currently disabled", map[string]interface{}{"code": "account_disabled"})
			return
		}

		if _, _, lerr := upsertOrReactivateLink(r.Context(), db, currentUserID, existing.ID, linkType, labelPtr, currentUserID, false); lerr != nil {
			response.Error(w, http.StatusInternalServerError, "Failed to link account")
			return
		}

		authRes, serr := h.service.IssueSessionForUser(r.Context(), existing.ID, r.UserAgent(), r.RemoteAddr)
		if serr != nil {
			response.Error(w, http.StatusInternalServerError, "Failed to sign in to linked account")
			return
		}
		response.Success(w, http.StatusOK, "Existing account linked and signed in", authRes)
		return
	}

	if len(strings.TrimSpace(req.FullName)) < 2 {
		response.Error(w, http.StatusBadRequest, "Full name is required (minimum 2 characters)", map[string]interface{}{"code": "validation_error"})
		return
	}
	if len(req.Password) < 6 {
		response.Error(w, http.StatusBadRequest, "Password must be at least 6 characters", map[string]interface{}{"code": "validation_error"})
		return
	}

	newUser, cerr := createCustomerAccount(r.Context(), db, req.FullName, normPhone, req.Password, req.CountryCode, req.Email, false)
	if cerr != nil {
		switch {
		case errors.Is(cerr, ErrPhoneTaken):
			response.Error(w, http.StatusConflict, "Phone number is already registered", map[string]interface{}{"code": "phone_taken"})
		case errors.Is(cerr, ErrEmailTaken):
			response.Error(w, http.StatusConflict, "Email is already registered", map[string]interface{}{"code": "email_taken"})
		default:
			response.Error(w, http.StatusInternalServerError, "Failed to create sub-account")
		}
		return
	}

	if _, _, lerr := upsertOrReactivateLink(r.Context(), db, currentUserID, newUser.ID, linkType, labelPtr, currentUserID, false); lerr != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to link new sub-account")
		return
	}

	authRes, serr := h.service.IssueSessionForUser(r.Context(), newUser.ID, r.UserAgent(), r.RemoteAddr)
	if serr != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to issue session for sub-account")
		return
	}
	response.Success(w, http.StatusCreated, "Sub-account registered and linked", authRes)
}

func (h *AuthHandler) LinkAccount(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireAuthUserID(w, r)
	if !ok {
		return
	}
	db := h.maDB()
	if db == nil {
		response.Error(w, http.StatusInternalServerError, "Database unavailable")
		return
	}

	var req LinkAccountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request")
		return
	}

	otpCode := firstNonEmpty(req.OTPCode, req.Code)
	if strings.TrimSpace(req.Phone) == "" || (req.Password == "" && otpCode == "") {
		response.Error(w, http.StatusBadRequest, "Phone and either password or OTP code are required", map[string]interface{}{"code": "validation_error"})
		return
	}

	linkType, validLT := normalizeLinkType(req.LinkType)
	if !validLT {
		response.Error(w, http.StatusBadRequest, "Invalid link_type. Must be self, family, or business", map[string]interface{}{"code": "invalid_link_type"})
		return
	}
	labelPtr := normalizeLabel(req.Label)

	var target *models.User
	if otpCode != "" {
		normPhone, otpErr := h.verifyStoredOTP(r.Context(), req.Phone, req.CountryCode, otpCode)
		if otpErr != nil {
			if errors.Is(otpErr, ErrInvalidPhone) {
				response.Error(w, http.StatusBadRequest, "Please enter a valid mobile number for your selected country", map[string]interface{}{"code": "invalid_phone"})
				return
			}
			writeAuthError(w, "LinkAccount", otpErr)
			return
		}
		var err error
		target, err = findUserByPhoneVariants(r.Context(), db, normPhone)
		if err != nil {
			response.Error(w, http.StatusInternalServerError, "Failed to look up target account")
			return
		}
		if target == nil {
			response.Error(w, http.StatusNotFound, "No account found with this phone number", map[string]interface{}{"code": "account_not_found"})
			return
		}
		if target.DeletedAt != nil || target.Status != StatusActive {
			response.Error(w, http.StatusForbidden, "Target account is disabled or deleted", map[string]interface{}{"code": "account_disabled"})
			return
		}
		if !target.PhoneVerified {
			_ = db.WithContext(r.Context()).Exec(`UPDATE users SET phone_verified = true, updated_at = now() WHERE id = ?`, target.ID).Error
			h.invalidateProfile(r.Context(), target.ID)
		}
	} else {
		lookupPhone := strings.TrimSpace(req.Phone)
		if strings.TrimSpace(req.CountryCode) != "" {
			norm, nerr := phone.NormalizeE164(req.Phone, phone.ResolveCountry(req.CountryCode, req.Phone))
			if nerr != nil {
				response.Error(w, http.StatusBadRequest, "Please enter a valid mobile number for your selected country", map[string]interface{}{"code": "invalid_phone"})
				return
			}
			lookupPhone = norm
		}
		var err error
		target, err = findUserByPhoneVariants(r.Context(), db, lookupPhone)
		if err != nil {
			response.Error(w, http.StatusInternalServerError, "Failed to look up target account")
			return
		}
		if target == nil || target.PasswordHash == "" {
			response.Error(w, http.StatusUnauthorized, "Invalid credentials for the account you're trying to link", map[string]interface{}{"code": "invalid_credentials"})
			return
		}
		if err := bcrypt.CompareHashAndPassword([]byte(target.PasswordHash), []byte(req.Password)); err != nil {
			response.Error(w, http.StatusUnauthorized, "Invalid credentials for the account you're trying to link", map[string]interface{}{"code": "invalid_credentials"})
			return
		}
		if target.DeletedAt != nil || target.Status != StatusActive {
			response.Error(w, http.StatusForbidden, "Target account is disabled or deleted", map[string]interface{}{"code": "account_disabled"})
			return
		}
	}

	if target.ID == userID {
		response.Error(w, http.StatusBadRequest, "Cannot link to your own account", map[string]interface{}{"code": "self_link"})
		return
	}

	isAdmin, aerr := hasAdminPrivilege(r.Context(), db, target.ID, target.Role)
	if aerr != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to validate target account")
		return
	}
	if isAdmin {
		response.Error(w, http.StatusForbidden, "Cannot link administrative accounts via self-service", map[string]interface{}{"code": "admin_link_forbidden"})
		return
	}

	link, reactivated, lerr := upsertOrReactivateLink(r.Context(), db, userID, target.ID, linkType, labelPtr, userID, true)
	if lerr != nil {
		if errors.Is(lerr, errAlreadyLinked) {
			response.Error(w, http.StatusConflict, "This account is already linked", map[string]interface{}{"code": "already_linked"})
			return
		}
		response.Error(w, http.StatusInternalServerError, "Failed to link account")
		return
	}

	linkedProfile, perr := h.service.GetProfile(r.Context(), target.ID)
	if perr != nil || linkedProfile == nil {
		linkedProfile = &UserPublicResponse{
			ID:            target.ID,
			FullName:      target.FullName,
			Phone:         target.Phone,
			Role:          target.Role,
			CountryCode:   target.CountryCode,
			Currency:      target.Currency,
			Timezone:      target.Timezone,
			Status:        target.Status,
			PhoneVerified: target.PhoneVerified,
		}
	}

	statusCode := http.StatusCreated
	msg := "Account linked successfully"
	if reactivated {
		statusCode = http.StatusOK
		msg = "Account link reactivated"
	}

	response.Success(w, statusCode, msg, map[string]interface{}{
		"id":          link.ID,
		"reactivated": reactivated,
		"linked_user": linkedProfile,
	})
}

func (h *AuthHandler) SwitchAccount(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireAuthUserID(w, r)
	if !ok {
		return
	}
	db := h.maDB()
	if db == nil {
		response.Error(w, http.StatusInternalServerError, "Database unavailable")
		return
	}

	var req SwitchAccountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request")
		return
	}

	rawTargetID := firstNonEmpty(req.UserID, req.TargetUserID)
	targetID, err := uuid.Parse(rawTargetID)
	if err != nil || targetID == uuid.Nil {
		response.Error(w, http.StatusBadRequest, "Invalid user ID")
		return
	}

	var count int64
	if err := db.WithContext(r.Context()).Raw(
		`SELECT COUNT(*) FROM linked_accounts
		 WHERE is_active = true
		   AND ((primary_user_id = ? AND linked_user_id = ?) OR (primary_user_id = ? AND linked_user_id = ?))`,
		userID, targetID, targetID, userID,
	).Scan(&count).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to verify linked account")
		return
	}
	if count == 0 {
		response.Error(w, http.StatusForbidden, "Account not linked", map[string]interface{}{"code": "account_not_linked"})
		return
	}

	var targetState struct {
		Status    string     `gorm:"column:status"`
		DeletedAt *time.Time `gorm:"column:deleted_at"`
	}
	stateRes := db.WithContext(r.Context()).Raw(
		`SELECT status, deleted_at FROM users WHERE id = ? LIMIT 1`,
		targetID,
	).Scan(&targetState)
	if stateRes.Error != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to verify target account")
		return
	}
	if stateRes.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Target account not found", map[string]interface{}{"code": "account_not_found"})
		return
	}
	if targetState.DeletedAt != nil || targetState.Status != StatusActive {
		response.Error(w, http.StatusForbidden, "Target account is disabled or deleted", map[string]interface{}{"code": "account_disabled"})
		return
	}

	authRes, err := h.service.IssueSessionForUser(r.Context(), targetID, r.UserAgent(), r.RemoteAddr)
	if err != nil {
		if errors.Is(err, ErrAccountDisabled) {
			response.Error(w, http.StatusForbidden, "Target account is disabled", map[string]interface{}{"code": "account_disabled"})
			return
		}
		response.Error(w, http.StatusInternalServerError, "Failed to switch account")
		return
	}
	response.Success(w, http.StatusOK, "Switched account successfully", authRes)
}

func (h *AuthHandler) UnlinkAccount(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireAuthUserID(w, r)
	if !ok {
		return
	}
	db := h.maDB()
	if db == nil {
		response.Error(w, http.StatusInternalServerError, "Database unavailable")
		return
	}

	linkID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid link ID")
		return
	}

	res := db.WithContext(r.Context()).Exec(
		`UPDATE linked_accounts SET is_active = false
		 WHERE id = ? AND (primary_user_id = ? OR linked_user_id = ?)`,
		linkID, userID, userID,
	)
	if res.Error != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to unlink account")
		return
	}
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Link not found")
		return
	}

	response.Success(w, http.StatusOK, "Account unlinked", map[string]interface{}{
		"id":       linkID,
		"unlinked": true,
	})
}
