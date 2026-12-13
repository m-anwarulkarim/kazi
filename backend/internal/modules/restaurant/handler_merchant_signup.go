package restaurant

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/email"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/modules/auth"
	sharedphone "github.com/kazi/delivery-platform/internal/shared/phone"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/kazi/delivery-platform/internal/shared/validator"
	"gorm.io/gorm"
)


type merchantSignupSession struct {
	ID           string `json:"id"`
	BusinessType string `json:"business_type"`
	// ServiceIDs: see signupSendPhoneReq.ServiceIDs. Already resolved/validated slugs, excluding
	// BusinessType itself (that is always the primary).
	ServiceIDs []string `json:"service_ids,omitempty"`
	// CustomType / CustomDetails are set when the merchant chose "Other" and wants admin to add a new type.
	CustomType    string   `json:"custom_type,omitempty"`
	CustomDetails string   `json:"custom_details,omitempty"`
	BusinessName  string   `json:"business_name"`
	FullName      string   `json:"full_name"`
	Phone         string   `json:"phone"`
	CountryCode   string   `json:"country_code"`
	Email         string   `json:"email"`
	PickupAddress string   `json:"pickup_address"`
	Latitude      *float64 `json:"latitude,omitempty"`
	Longitude     *float64 `json:"longitude,omitempty"`
	Password      string   `json:"password"`
	Channel       string   `json:"channel"`
	PhoneCode     string   `json:"phone_code"`
	EmailCode     string   `json:"email_code"`
	PhoneVerified bool     `json:"phone_verified"`
	CreatedAt     int64    `json:"created_at"`
}

var (
	signupMemMu sync.Mutex
	signupMem   = map[string]merchantSignupSession{}
)

func (h *RestaurantHandler) RegisterMerchantSignupRoutes(r chi.Router) {
	r.Get("/signup/business-types", h.SignupListBusinessTypes)
	r.Get("/signup/check-availability", h.SignupCheckAvailability)
	r.Get("/signup/session", h.SignupGetSession)
	r.Post("/signup/send-phone-code", h.SignupSendPhoneCode)
	r.Post("/signup/verify-phone", h.SignupVerifyPhone)
	r.Post("/signup/resend-email", h.SignupResendEmail)
	r.Post("/signup/complete", h.SignupComplete)
}

func (h *RestaurantHandler) checkPhoneOrEmailTaken(ctx context.Context, phoneRaw, emailAddr string) (phoneTaken, emailTaken bool) {
	db := h.service.GetDB()
	if db == nil {
		return false, false
	}
	if p := strings.TrimSpace(phoneRaw); p != "" {
		// Users are stored in E.164 (+8801XXXXXXXXX) while the form sends the local format,
		// so match every known representation of the same number.
		variants := sharedphone.LookupVariants(p)
		var cnt int64
		_ = db.WithContext(ctx).Table("users").Where("phone IN ? AND deleted_at IS NULL", variants).Count(&cnt).Error
		phoneTaken = cnt > 0
	}
	if e := strings.TrimSpace(emailAddr); e != "" {
		var cnt int64
		_ = db.WithContext(ctx).Table("users").Where("LOWER(email) = LOWER(?) AND deleted_at IS NULL", e).Count(&cnt).Error
		emailTaken = cnt > 0
	}
	return phoneTaken, emailTaken
}

func (h *RestaurantHandler) SignupCheckAvailability(w http.ResponseWriter, r *http.Request) {
	phone := strings.TrimSpace(r.URL.Query().Get("phone"))
	emailAddr := strings.TrimSpace(r.URL.Query().Get("email"))
	phoneTaken, emailTaken := h.checkPhoneOrEmailTaken(r.Context(), phone, emailAddr)
	response.Success(w, http.StatusOK, "Availability checked", map[string]bool{
		"phone_taken": phoneTaken,
		"email_taken": emailTaken,
	})
}

func (h *RestaurantHandler) SignupGetSession(w http.ResponseWriter, r *http.Request) {
	sid := strings.TrimSpace(r.URL.Query().Get("session_id"))
	if sid == "" {
		response.Error(w, http.StatusBadRequest, "session_id is required")
		return
	}
	sess, ok := h.loadSignupSession(r.Context(), sid)
	if !ok {
		response.Error(w, http.StatusNotFound, "Signup session expired or not found")
		return
	}
	step := "phone"
	if sess.PhoneVerified {
		step = "email"
	}
	response.Success(w, http.StatusOK, "Session loaded", map[string]interface{}{
		"session_id":     sess.ID,
		"step":           step,
		"business_type":  sess.BusinessType,
		"business_name":  sess.BusinessName,
		"full_name":      sess.FullName,
		"phone":          sess.Phone,
		"country_code":   sess.CountryCode,
		"email":          sess.Email,
		"pickup_address": sess.PickupAddress,
		"channel":        sess.Channel,
		"phone_verified": sess.PhoneVerified,
	})
}

func randomSixDigit() string {
	b := make([]byte, 4)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("%06d", time.Now().UnixNano()%1000000)
	}
	v := (int(b[0])<<24 | int(b[1])<<16 | int(b[2])<<8 | int(b[3])) & 0x7fffffff
	return fmt.Sprintf("%06d", v%1000000)
}

func (h *RestaurantHandler) saveSignupSession(ctx context.Context, s merchantSignupSession) {
	if h.rdb != nil {
		if raw, err := json.Marshal(s); err == nil {
			if err := h.rdb.Set(ctx, "merchant_signup:"+s.ID, raw, 20*time.Minute).Err(); err == nil {
				return
			}
		}
	}
	signupMemMu.Lock()
	signupMem[s.ID] = s
	signupMemMu.Unlock()
}

func (h *RestaurantHandler) loadSignupSession(ctx context.Context, id string) (*merchantSignupSession, bool) {
	if h.rdb != nil {
		if raw, err := h.rdb.Get(ctx, "merchant_signup:"+id).Bytes(); err == nil && len(raw) > 0 {
			var s merchantSignupSession
			if json.Unmarshal(raw, &s) == nil {
				return &s, true
			}
		}
	}
	signupMemMu.Lock()
	s, ok := signupMem[id]
	signupMemMu.Unlock()
	if !ok || time.Now().Unix()-s.CreatedAt > 1200 {
		return nil, false
	}
	return &s, true
}

func (h *RestaurantHandler) deleteSignupSession(ctx context.Context, id string) {
	if h.rdb != nil {
		_ = h.rdb.Del(ctx, "merchant_signup:"+id).Err()
	}
	signupMemMu.Lock()
	delete(signupMem, id)
	signupMemMu.Unlock()
}

type signupSendPhoneReq struct {
	BusinessType string `json:"business_type" validate:"required,min=2,max=30"`
	// Only used when BusinessType == "other": the merchant's own proposal, reviewed by admin.
	CustomType    string   `json:"custom_type" validate:"omitempty,max=80"`
	CustomDetails string   `json:"custom_details" validate:"omitempty,max=500"`
	BusinessName  string   `json:"business_name" validate:"required,min=2,max=200"`
	FullName      string   `json:"full_name" validate:"required,min=2,max=120"`
	Phone         string   `json:"phone" validate:"required,min=6,max=30"`
	CountryCode   string   `json:"country_code" validate:"omitempty,max=4"`
	Email         string   `json:"email" validate:"required,email"`
	PickupAddress string   `json:"pickup_address" validate:"required,min=4,max=400"`
	Latitude      *float64 `json:"latitude"`
	Longitude     *float64 `json:"longitude"`
	Password      string   `json:"password" validate:"required,min=6,max=100"`
	Channel       string   `json:"channel"`
	// ServiceIDs are extra service slugs beyond BusinessType, for a multi-service store (e.g. a
	// Superstore picking Grocery + Pharmacy). BusinessType always stays the single primary one.
	// Optional and additive: omitting it keeps the original single-service signup working exactly
	// as before.
	ServiceIDs []string `json:"service_ids,omitempty"`
}

func (h *RestaurantHandler) SignupSendPhoneCode(w http.ResponseWriter, r *http.Request) {
	var req signupSendPhoneReq
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	businessType := strings.ToLower(strings.TrimSpace(req.BusinessType))
	customType := strings.TrimSpace(req.CustomType)
	if businessType == CustomBusinessTypeSlug {
		if len([]rune(customType)) < 2 {
			response.Error(w, http.StatusBadRequest, "Please describe your business type (at least 2 characters).")
			return
		}
	} else {
		resolved := resolveBusinessTypeSlug(r.Context(), h.service.GetDB(), businessType)
		if resolved == "" {
			response.Error(w, http.StatusBadRequest, "Selected business type is not available.")
			return
		}
		businessType = resolved
		customType = ""
	}

	// Extra services (multi-service store) are only lightly normalized/deduped here; the real
	// "does this slug resolve to an active service" check happens later in SignupComplete via
	// resolveServiceAndVertical, same as the primary businessType, and any slug that doesn't
	// resolve is silently skipped there rather than failing the whole signup.
	var extraServiceSlugs []string
	if businessType != CustomBusinessTypeSlug {
		seen := map[string]bool{businessType: true}
		for _, raw := range req.ServiceIDs {
			s := strings.ToLower(strings.TrimSpace(raw))
			if s == "" || seen[s] {
				continue
			}
			seen[s] = true
			extraServiceSlugs = append(extraServiceSlugs, s)
		}
	}

	phoneTaken, emailTaken := h.checkPhoneOrEmailTaken(r.Context(), req.Phone, req.Email)
	if phoneTaken {
		response.Error(w, http.StatusConflict, "This mobile number is already registered. Please sign in or use another number.")
		return
	}
	if emailTaken {
		response.Error(w, http.StatusConflict, "This email address is already registered. Please sign in or use another email.")
		return
	}

	cc := strings.ToUpper(strings.TrimSpace(req.CountryCode))
	if cc == "" {
		// No country_code supplied: use the request's own resolved country
		// (GeoContextMiddleware — header/account/Host/DB-default), never a
		// hardcoded "BD".
		if gc := middleware.GetGeoContext(r); gc != nil && gc.CountryCode != "" {
			cc = gc.CountryCode
		} else {
			cc = "BD"
		}
	}
	channel := strings.ToLower(strings.TrimSpace(req.Channel))
	if channel != "whatsapp" {
		channel = "sms"
	}

	sess := merchantSignupSession{
		ID:            uuid.NewString(),
		BusinessType:  businessType,
		CustomType:    customType,
		CustomDetails: strings.TrimSpace(req.CustomDetails),
		BusinessName:  strings.TrimSpace(req.BusinessName),
		FullName:      strings.TrimSpace(req.FullName),
		Phone:         strings.TrimSpace(req.Phone),
		CountryCode:   cc,
		Email:         strings.TrimSpace(req.Email),
		PickupAddress: strings.TrimSpace(req.PickupAddress),
		Latitude:      req.Latitude,
		Longitude:     req.Longitude,
		Password:      req.Password,
		Channel:       channel,
		ServiceIDs:    extraServiceSlugs,
		PhoneCode:     randomSixDigit(),
		EmailCode:     randomSixDigit(),
		CreatedAt:     time.Now().Unix(),
	}
	h.saveSignupSession(r.Context(), sess)

	respPayload := map[string]interface{}{
		"session_id": sess.ID,
		"channel":    sess.Channel,
		"phone":      sess.Phone,
	}
	if strings.EqualFold(strings.TrimSpace(os.Getenv("APP_ENV")), "development") {
		respPayload["dev_code"] = sess.PhoneCode
	}
	response.Success(w, http.StatusOK, "Verification code sent to your phone", respPayload)
}

type signupVerifyPhoneReq struct {
	SessionID string `json:"session_id" validate:"required"`
	Code      string `json:"code" validate:"required,min=4,max=10"`
}

func (h *RestaurantHandler) SignupVerifyPhone(w http.ResponseWriter, r *http.Request) {
	var req signupVerifyPhoneReq
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	sess, ok := h.loadSignupSession(r.Context(), strings.TrimSpace(req.SessionID))
	if !ok {
		response.Error(w, http.StatusGone, "Signup session expired. Please start again.")
		return
	}

	code := strings.TrimSpace(req.Code)
	if code == "" || code != sess.PhoneCode {
		response.Error(w, http.StatusBadRequest, "Invalid phone verification code")
		return
	}

	sess.PhoneVerified = true
	sess.EmailCode = randomSixDigit()
	h.saveSignupSession(r.Context(), *sess)

	emailSent := h.trySendEmailOTP(r.Context(), sess.Email, sess.EmailCode)

	response.Success(w, http.StatusOK, "Phone verified", map[string]interface{}{
		"phone_verified": true,
		"email_sent":     emailSent,
		"email":          sess.Email,
	})
}

type signupResendEmailReq struct {
	SessionID string `json:"session_id" validate:"required"`
	Email     string `json:"email" validate:"omitempty,email"`
}

func (h *RestaurantHandler) SignupResendEmail(w http.ResponseWriter, r *http.Request) {
	var req signupResendEmailReq
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	sess, ok := h.loadSignupSession(r.Context(), strings.TrimSpace(req.SessionID))
	if !ok {
		response.Error(w, http.StatusGone, "Signup session expired. Please start again.")
		return
	}

	if newEmail := strings.TrimSpace(req.Email); newEmail != "" {
		if _, emailTaken := h.checkPhoneOrEmailTaken(r.Context(), "", newEmail); emailTaken {
			response.Error(w, http.StatusConflict, "This email address is already registered. Please use another email.")
			return
		}
		sess.Email = newEmail
	}
	sess.EmailCode = randomSixDigit()
	h.saveSignupSession(r.Context(), *sess)

	emailSent := h.trySendEmailOTP(r.Context(), sess.Email, sess.EmailCode)

	response.Success(w, http.StatusOK, "Email verification code sent", map[string]interface{}{
		"email_sent": emailSent,
		"email":      sess.Email,
	})
}

type signupCompleteReq struct {
	SessionID string `json:"session_id" validate:"required"`
	Code      string `json:"code" validate:"required,min=4,max=10"`
}

func (h *RestaurantHandler) SignupComplete(w http.ResponseWriter, r *http.Request) {
	var req signupCompleteReq
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if h.authService == nil {
		response.Error(w, http.StatusServiceUnavailable, "Auth service unavailable")
		return
	}

	sess, ok := h.loadSignupSession(r.Context(), strings.TrimSpace(req.SessionID))
	if !ok {
		response.Error(w, http.StatusGone, "Signup session expired. Please start again.")
		return
	}
	if !sess.PhoneVerified {
		response.Error(w, http.StatusBadRequest, "Please verify your phone number first")
		return
	}

	code := strings.TrimSpace(req.Code)
	if code == "" || code != sess.EmailCode {
		response.Error(w, http.StatusBadRequest, "Invalid email verification code")
		return
	}

	ctx := r.Context()
	// 1) Register or log in the user account
	authResp, regErr := h.authService.Register(ctx, &auth.RegisterRequest{
		FullName:    sess.FullName,
		Phone:       sess.Phone,
		Email:       sess.Email,
		Password:    sess.Password,
		CountryCode: sess.CountryCode,
	})
	if regErr != nil {
		loginResp, loginErr := h.authService.Login(ctx, &auth.LoginRequest{
			Phone:    sess.Phone,
			Password: sess.Password,
		}, r.UserAgent(), r.RemoteAddr)
		if loginErr != nil {
			msg := regErr.Error()
			switch msg {
			case "phone_taken":
				msg = "This mobile number is already registered. Please sign in or use another number."
			case "email_taken":
				msg = "This email address is already registered. Please sign in or use another email."
			}
			response.Error(w, http.StatusConflict, msg)
			return
		}
		authResp = loginResp
	}

	// Ensure we have userID and upgrade role to merchant
	var userID uuid.UUID
	if authResp != nil && authResp.User.ID != uuid.Nil {
		userID = authResp.User.ID
	} else {
		var uRow struct{ ID uuid.UUID }
		_ = h.service.GetDB().WithContext(ctx).Table("users").Select("id").Where("phone = ? OR LOWER(email) = LOWER(?)", sess.Phone, sess.Email).Take(&uRow).Error
		userID = uRow.ID
	}
	if userID == uuid.Nil {
		response.Error(w, http.StatusInternalServerError, "Could not resolve merchant user account")
		return
	}

	db := h.service.GetDB()
	models.EnsureOnboardingAuditSchema(db)

	// Resolve the signup country's row once: its id (for merchants.country_id),
	// and its own default_lat/default_lng as the no-GPS fallback — replacing
	// the old hardcoded Dhaka/London/New York switch with whatever each
	// country's own row says (countries migration 000138+).
	var countryRow struct {
		ID         string
		DefaultLat *float64
		DefaultLng *float64
	}
	_ = db.WithContext(ctx).Raw(
		`SELECT id::text AS id, default_lat, default_lng FROM countries WHERE UPPER(code) = ? AND deleted_at IS NULL LIMIT 1`,
		sess.CountryCode,
	).Scan(&countryRow)

	lat, lng := 23.8103, 90.4125 // last-resort default if even the country row has no coordinates
	if countryRow.DefaultLat != nil && countryRow.DefaultLng != nil {
		lat, lng = *countryRow.DefaultLat, *countryRow.DefaultLng
	}
	hasCoords := false
	if sess.Latitude != nil && sess.Longitude != nil && (*sess.Latitude != 0 || *sess.Longitude != 0) {
		lat = math.Round(*sess.Latitude*1e6) / 1e6
		lng = math.Round(*sess.Longitude*1e6) / 1e6
		hasCoords = true
	}

	// A pending custom type runs on the fallback preset until admin approves it.
	isCustomType := sess.BusinessType == CustomBusinessTypeSlug && sess.CustomType != ""
	dbBusinessType := sess.BusinessType
	if isCustomType {
		dbBusinessType = fallbackBaseType
	}
	metaMap := map[string]interface{}{"vertical": dbBusinessType}
	cfgMap := map[string]interface{}{"vertical": dbBusinessType, "needs_location": !hasCoords}
	if isCustomType {
		metaMap["requested_business_type"] = sess.CustomType
		cfgMap["requested_business_type"] = sess.CustomType
	}
	metaJSON, _ := json.Marshal(metaMap)
	cfgJSON, _ := json.Marshal(cfgMap)
	var createdAppID, createdMerchantID *uuid.UUID

	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`UPDATE users SET role = 'merchant', email_verified = true, updated_at = now() WHERE id = ? AND role = 'customer'`, userID).Error; err != nil {
			return err
		}
		if tx.Migrator().HasTable("user_active_roles") {
			_ = tx.Exec(`
				INSERT INTO user_active_roles (user_id, role, is_active, approved_at)
				VALUES (?, 'merchant', true, now())
				ON CONFLICT (user_id, role) DO UPDATE SET is_active = true, approved_at = COALESCE(user_active_roles.approved_at, now())
			`, userID).Error
		}

		// Create onboarding application if user doesn't already have one
		var appCount int64
		_ = tx.Model(&models.MerchantOnboardingApplication{}).Where("user_id = ?", userID).Count(&appCount).Error
		if appCount == 0 {
			app := &models.MerchantOnboardingApplication{
				UserID:       userID,
				BusinessName: sess.BusinessName,
				BusinessType: dbBusinessType,
				CountryCode:  sess.CountryCode,
				StorePhone:   &sess.Phone,
				FullAddress:  &sess.PickupAddress,
				Latitude:     &lat,
				Longitude:    &lng,
				Metadata:     models.JSON(metaJSON),
				Status:       models.MerchantOnboardingPending,
			}
			if err := tx.Create(app).Error; err != nil {
				return err
			}
			createdAppID = &app.ID
		}

		// Create merchant store row so merchant panel opens immediately in the chosen vertical
		var existingMerchantCount int64
		_ = tx.Model(&models.Merchant{}).Where("user_id = ? AND deleted_at IS NULL", userID).Count(&existingMerchantCount).Error
		if existingMerchantCount == 0 {
			var countryIDPtr *uuid.UUID
			if countryRow.ID != "" {
				if parsed, pErr := uuid.Parse(strings.TrimSpace(countryRow.ID)); pErr == nil {
					countryIDPtr = &parsed
				}
			}

			// Resolve the matching services-tree row for this business type
			// (migration 000139/000141's slug/alias mapping) so the merchant
			// gets a real vertical_id/service_id from day one, not just the
			// legacy business_type string.
			serviceID, verticalID := resolveServiceAndVertical(ctx, tx, dbBusinessType)

			m := &models.Merchant{
				UserID:       userID,
				BusinessName: sess.BusinessName,
				Slug:         fmt.Sprintf("%s-%s", dbBusinessType, uuid.NewString()[:8]),
				BusinessType: &dbBusinessType,
				CountryID:    countryIDPtr,
				ServiceID:    serviceID,
				VerticalID:   verticalID,
				Status:       "pending",
				IsVerified:   false,
				Phone:        &sess.Phone,
				Email:        &sess.Email,
				FullAddress:  &sess.PickupAddress,
				Location:     models.GeoPoint{Lat: lat, Lng: lng},
				Config:       models.JSON(cfgJSON),
			}
			if err := tx.Create(m).Error; err != nil {
				return err
			}
			createdMerchantID = &m.ID
			if err := tx.Exec(`UPDATE merchants SET location = ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography WHERE id = ?`, lng, lat, m.ID).Error; err != nil {
				return err
			}
			if serviceID != nil {
				if err := tx.Exec(`
					INSERT INTO merchant_services (merchant_id, service_id, is_primary)
					VALUES (?, ?, true)
					ON CONFLICT (merchant_id, service_id) DO UPDATE SET is_primary = true
				`, m.ID, *serviceID).Error; err != nil {
					return err
				}
			}
			// Additional services for a multi-service store (e.g. Grocery + Pharmacy); unknown
			// slugs are silently skipped rather than failing the whole signup.
			for _, extraSlug := range sess.ServiceIDs {
				extraServiceID, _ := resolveServiceAndVertical(ctx, tx, extraSlug)
				if extraServiceID == nil {
					continue
				}
				if err := tx.Exec(`
					INSERT INTO merchant_services (merchant_id, service_id, is_primary)
					VALUES (?, ?, false)
					ON CONFLICT (merchant_id, service_id) DO NOTHING
				`, m.ID, *extraServiceID).Error; err != nil {
					return err
				}
			}
		}
		if isCustomType {
			if err := tx.Exec(`
				INSERT INTO business_type_requests (user_id, merchant_id, application_id, requested_name, details)
				VALUES (?, ?, ?, ?, ?)`, userID, createdMerchantID, createdAppID, sess.CustomType, sess.CustomDetails).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Could not create merchant account: "+err.Error())
		return
	}

	h.deleteSignupSession(ctx, sess.ID)

	// Log in freshly so JWT & user reflect role='merchant'
	finalAuth, loginErr := h.authService.Login(ctx, &auth.LoginRequest{
		Phone:    sess.Phone,
		Password: sess.Password,
	}, r.UserAgent(), r.RemoteAddr)
	if loginErr != nil {
		response.Error(w, http.StatusInternalServerError, "Account created, please sign in")
		return
	}

	response.Success(w, http.StatusCreated, "Merchant account created", finalAuth)
}

func (h *RestaurantHandler) trySendEmailOTP(ctx context.Context, toEmail, code string) bool {
	db := h.service.GetDB()
	if db == nil {
		return false
	}
	var cfg email.SMTPConfig
	var raw string
	if err := db.WithContext(ctx).Raw(`SELECT value FROM system_settings WHERE key = 'email:smtp:config' LIMIT 1`).Scan(&raw).Error; err == nil && raw != "" {
		_ = json.Unmarshal([]byte(raw), &cfg)
	}
	if !cfg.Enabled {
		if strings.EqualFold(os.Getenv("SMTP_ENABLED"), "true") {
			port, _ := strconv.Atoi(os.Getenv("SMTP_PORT"))
			if port == 0 {
				port = 587
			}
			cfg = email.SMTPConfig{
				Enabled:    true,
				Host:       os.Getenv("SMTP_HOST"),
				Port:       port,
				Encryption: os.Getenv("SMTP_ENCRYPTION"),
				Username:   os.Getenv("SMTP_USERNAME"),
				Password:   os.Getenv("SMTP_PASSWORD"),
				FromEmail:  os.Getenv("SMTP_FROM_EMAIL"),
				FromName:   os.Getenv("SMTP_FROM_NAME"),
			}
		}
	}
	mailer := email.NewSMTPMailer(cfg, nil)
	if !mailer.IsConfigured() {
		return false
	}
	return mailer.SendOTPEmail(ctx, toEmail, code) == nil
}

// legacyBusinessTypeServiceAlias maps a handful of pre-services-tree
// business_type slugs onto the "grocery" service — the same mapping
// migration 000141 uses to backfill existing merchants — so a brand-new
// signup with one of these legacy slugs still gets scoped service_id/
// vertical_id instead of being left unscoped.
var legacyBusinessTypeServiceAlias = map[string]string{
	"grocery_mart": "grocery",
	"retail":       "grocery",
	"super_store":  "grocery",
	"pound_store":  "grocery",
	"corner_shop":  "grocery",
}

// resolveServiceAndVertical looks up the services-tree row matching a
// merchant's business_type (by direct slug match, falling back to the legacy
// alias table above), returning its service_id/vertical_id so new merchants
// are scoped from day one instead of only carrying the legacy business_type
// string. Returns (nil, nil) if nothing matches — the merchant is still
// created, just without vertical scoping, exactly like before this field
// existed.
func resolveServiceAndVertical(ctx context.Context, db *gorm.DB, businessType string) (*uuid.UUID, *uuid.UUID) {
	slug := strings.ToLower(strings.TrimSpace(businessType))
	if slug == "" {
		return nil, nil
	}
	var row struct {
		ID         string
		VerticalID string `gorm:"column:vertical_id"`
	}
	err := db.WithContext(ctx).Raw(
		`SELECT id::text AS id, vertical_id::text AS vertical_id FROM services WHERE slug = ? AND is_active = true LIMIT 1`,
		slug,
	).Scan(&row).Error
	if (err != nil || row.ID == "") && legacyBusinessTypeServiceAlias[slug] != "" {
		err = db.WithContext(ctx).Raw(
			`SELECT id::text AS id, vertical_id::text AS vertical_id FROM services WHERE slug = ? AND is_active = true LIMIT 1`,
			legacyBusinessTypeServiceAlias[slug],
		).Scan(&row).Error
	}
	if err != nil || row.ID == "" {
		return nil, nil
	}
	serviceID, sErr := uuid.Parse(row.ID)
	if sErr != nil {
		return nil, nil
	}
	var verticalID *uuid.UUID
	if row.VerticalID != "" {
		if v, vErr := uuid.Parse(row.VerticalID); vErr == nil {
			verticalID = &v
		}
	}
	return &serviceID, verticalID
}
