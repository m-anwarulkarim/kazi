package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/config"
	"github.com/kazi/delivery-platform/internal/email"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/shared/phone"
	"github.com/kazi/delivery-platform/internal/shared/security"
	"github.com/kazi/delivery-platform/internal/sms"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthService interface {
	Register(ctx context.Context, req *RegisterRequest) (*AuthResponse, error)
	Login(ctx context.Context, req *LoginRequest, userAgent, ip string) (*AuthResponse, error)
	LoginWithGoogle(ctx context.Context, req *GoogleLoginRequest, userAgent, ip string) (*AuthResponse, error)
	SendOTP(ctx context.Context, phone string) (string, error)
	VerifyOTP(ctx context.Context, req *VerifyOTPRequest, userAgent, ip string) (*AuthResponse, error)
	ResetPassword(ctx context.Context, req *ResetPasswordRequest) error
	RefreshToken(ctx context.Context, refreshToken string) (*AuthResponse, error)
	Logout(ctx context.Context, accessToken, refreshToken string) error
	GetProfile(ctx context.Context, userID uuid.UUID) (*UserPublicResponse, error)
	UpdateProfile(ctx context.Context, userID uuid.UUID, req *UpdateProfileRequest) (*UserPublicResponse, error)
	AddAddress(ctx context.Context, userID uuid.UUID, req *CreateAddressRequest) (*models.UserAddress, error)
	UpdateAddress(ctx context.Context, addressID, userID uuid.UUID, req *UpdateAddressRequest) (*models.UserAddress, error)
	SetDefaultAddress(ctx context.Context, addressID, userID uuid.UUID) (*models.UserAddress, error)
	GetAddresses(ctx context.Context, userID uuid.UUID) ([]models.UserAddress, error)
	DeleteAddress(ctx context.Context, addressID, userID uuid.UUID) error
	GetGoogleClientID() string
	SetMailer(mailer email.Mailer)
	GetOrCreateGuestUser(ctx context.Context, phone, name string, userAgent, ip string) (*models.User, *AuthResponse, error)
	IssueSessionForUser(ctx context.Context, userID uuid.UUID, userAgent, ip string) (*AuthResponse, error)
	SetReferralService(svc ReferralApplier)
}

// ReferralApplier is the minimal surface authService needs from the referral module (linking a
// just-registered user to whichever referral code they signed up with) — kept narrow so auth
// doesn't depend on the full referral.ReferralService.
type ReferralApplier interface {
	ApplyCode(ctx context.Context, newUserID uuid.UUID, code, phone string) error
}

type authService struct {
	repo        UserRepository
	rdb         *redis.Client
	profiles    profileCache
	cfg         *config.Config
	smsProvider sms.Provider
	mailer      email.Mailer
	referral    ReferralApplier
}

func NewAuthService(repo UserRepository, rdb *redis.Client, cfg *config.Config, smsProvider sms.Provider) AuthService {
	svc := &authService{repo: repo, rdb: rdb, cfg: cfg, smsProvider: smsProvider}
	if rdb != nil {
		svc.profiles = redisProfileCache{rdb: rdb}
	}
	return svc
}

func (s *authService) SetMailer(mailer email.Mailer) {
	s.mailer = mailer
}

func (s *authService) SetReferralService(svc ReferralApplier) {
	s.referral = svc
}

type TokenClaims struct {
	UserID string `json:"user_id"`
	Phone  string `json:"phone"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

func (s *authService) Register(ctx context.Context, req *RegisterRequest) (*AuthResponse, error) {
	countryCode, currency, timezone := resolveUserLocaleDefaults(req.CountryCode, req.Phone)
	normPhone, err := phone.NormalizeE164(req.Phone, countryCode)
	if err != nil {
		return nil, ErrInvalidPhone
	}

	existingPhone, err := s.repo.FindByPhone(ctx, normPhone)
	if err == nil && existingPhone != nil {
		return nil, ErrPhoneTaken
	}

	if req.Email != "" {
		existingEmail, err := s.repo.FindByEmail(ctx, req.Email)
		if err == nil && existingEmail != nil {
			return nil, ErrEmailTaken
		}
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// Requirement B: Registration must never grant a role. Always create RoleCustomer.
	user := &models.User{
		FullName:     req.FullName,
		Phone:        normPhone,
		PasswordHash: string(hashedPassword),
		CountryCode:  countryCode,
		Currency:     currency,
		Timezone:     timezone,
		Role:         RoleCustomer,
		Status:       StatusActive,
	}
	if req.Email != "" {
		em := strings.ToLower(strings.TrimSpace(req.Email))
		user.Email = &em
	}

	if err := s.repo.Create(ctx, user); err != nil {
		errStr := err.Error()
		if strings.Contains(errStr, "users_phone_key") || (strings.Contains(errStr, "duplicate key") && strings.Contains(errStr, "phone")) {
			return nil, ErrPhoneTaken
		}
		if strings.Contains(errStr, "users_email_key") || (strings.Contains(errStr, "duplicate key") && strings.Contains(errStr, "email")) {
			return nil, ErrEmailTaken
		}
		log.Printf("ERROR: repo.Create user failed: %v", err)
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// Auto-add customer role to user_active_roles
	s.seedCustomerRole(ctx, user.ID)

	// Every registered account (customer; later upgraded to merchant/driver by
	// their respective onboarding flows) gets exactly one base wallet. ON CONFLICT
	// DO NOTHING makes this safe to call again if a caller retries registration.
	s.provisionBaseWallet(ctx, user.ID, user.Currency)

	if s.mailer != nil && user.Email != nil && *user.Email != "" {
		toEmail := *user.Email
		fullName := user.FullName
		go func() {
			bgCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()
			_ = s.mailer.SendWelcomeEmail(bgCtx, toEmail, fullName)
		}()
	}

	// Best-effort: a missing/invalid/already-used referral code must never fail registration
	// itself, same fire-and-forget spirit as the welcome email above.
	if s.referral != nil && strings.TrimSpace(req.ReferralCode) != "" {
		if err := s.referral.ApplyCode(ctx, user.ID, req.ReferralCode, user.Phone); err != nil {
			log.Printf("referral: ApplyCode at registration failed for user %s: %v", user.ID, err)
		}
	}

	return s.generateAuthResponse(ctx, user, "", "")
}

func resolveUserLocaleDefaults(reqCountry, rawPhone string) (countryCode, currency, timezone string) {
	c := phone.ResolveCountry(reqCountry, rawPhone)
	switch c {
	case "GB":
		return "GB", "GBP", "Europe/London"
	case "US":
		return "US", "USD", "America/New_York"
	default:
		return "BD", "BDT", "Asia/Dhaka"
	}
}

func (s *authService) Login(ctx context.Context, req *LoginRequest, userAgent, ip string) (*AuthResponse, error) {
	var user *models.User
	var err error

	loginInput := strings.TrimSpace(req.Phone)
	if req.Email != "" {
		loginInput = strings.TrimSpace(req.Email)
	}

	if strings.Contains(loginInput, "@") {
		user, err = s.repo.FindByEmail(ctx, loginInput)
	} else if req.Phone != "" {
		user, err = s.repo.FindByPhone(ctx, req.Phone)
	} else if req.Email != "" {
		user, err = s.repo.FindByEmail(ctx, req.Email)
	} else {
		return nil, ErrIdentifierRequired
	}

	if err != nil {
		// A real lookup failure (database down) is not a wrong password.
		return nil, fmt.Errorf("login lookup failed: %w", err)
	}
	if user == nil {
		return nil, ErrInvalidCredentials
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, ErrInvalidCredentials
	}

	// Checked only after the password is right, so the response never reveals whether
	// an account exists to someone who does not know its password.
	if user.Status != StatusActive {
		return nil, ErrAccountDisabled
	}

	return s.generateAuthResponse(ctx, user, userAgent, ip)
}

type GoogleTokenInfo struct {
	Audience      string `json:"aud"`
	Email         string `json:"email"`
	EmailVerified string `json:"email_verified"`
	Name          string `json:"name"`
	Picture       string `json:"picture"`
	Sub           string `json:"sub"`
	ErrorDesc     string `json:"error_description"`
}

func verifyGoogleToken(ctx context.Context, idToken string) (*GoogleTokenInfo, error) {
	client := &http.Client{Timeout: 5 * time.Second}
	verifyURL := fmt.Sprintf("https://oauth2.googleapis.com/tokeninfo?id_token=%s", url.QueryEscape(idToken))
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, verifyURL, nil)
	if err != nil {
		return nil, err
	}

	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to reach Google tokeninfo endpoint: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var errResp struct {
			Error string `json:"error_description"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&errResp)
		return nil, fmt.Errorf("google token invalid: %s (status %d)", errResp.Error, resp.StatusCode)
	}

	var info GoogleTokenInfo
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return nil, fmt.Errorf("failed to decode Google tokeninfo: %w", err)
	}
	return &info, nil
}

var verifyGoogleTokenFn = verifyGoogleToken

func (s *authService) LoginWithGoogle(ctx context.Context, req *GoogleLoginRequest, userAgent, ip string) (*AuthResponse, error) {
	if strings.TrimSpace(req.IDToken) == "" {
		return nil, errors.New("google id_token is required")
	}
	if s.cfg == nil || strings.TrimSpace(s.cfg.GoogleClientID) == "" {
		return nil, errors.New("google authentication is not configured on this server")
	}

	tokenInfo, err := verifyGoogleTokenFn(ctx, req.IDToken)
	if err != nil {
		return nil, fmt.Errorf("google authentication failed: %w", err)
	}
	if tokenInfo.Audience != s.cfg.GoogleClientID {
		return nil, errors.New("google token audience mismatch: untrusted client")
	}
	if !strings.EqualFold(strings.TrimSpace(tokenInfo.EmailVerified), "true") {
		return nil, errors.New("google account email is not verified")
	}
	verifiedEmail := strings.ToLower(strings.TrimSpace(tokenInfo.Email))
	if verifiedEmail == "" {
		return nil, errors.New("google token did not contain a verified email")
	}

	// Never trust caller-supplied email; derive strictly from verified Google token claims.
	req.Email = verifiedEmail
	if req.FullName == "" && tokenInfo.Name != "" {
		req.FullName = tokenInfo.Name
	}
	if req.AvatarURL == "" && tokenInfo.Picture != "" {
		req.AvatarURL = tokenInfo.Picture
	}

	user, err := s.repo.FindByEmail(ctx, verifiedEmail)
	if err != nil {
		return nil, fmt.Errorf("database query error: %w", err)
	}

	if user != nil {
		if user.Status != StatusActive {
			return nil, ErrAccountDisabled
		}
		updated := false
		if (user.AvatarURL == nil || *user.AvatarURL == "") && req.AvatarURL != "" {
			user.AvatarURL = &req.AvatarURL
			updated = true
		}
		if user.FullName == "" && req.FullName != "" {
			user.FullName = req.FullName
			updated = true
		}
		if !user.EmailVerified {
			user.EmailVerified = true
			updated = true
		}
		if updated {
			_ = s.repo.Update(ctx, user)
		}
		return s.generateAuthResponse(ctx, user, userAgent, ip)
	}

	fullName := req.FullName
	if fullName == "" {
		parts := strings.Split(req.Email, "@")
		fullName = parts[0]
	}

	randomDigits := security.GenerateCryptoNumber(8)
	phonePlaceholder := fmt.Sprintf("+8809%s", randomDigits)

	newUser := &models.User{
		FullName:      fullName,
		Email:         &req.Email,
		Phone:         phonePlaceholder,
		Role:          RoleCustomer,
		AvatarURL:     &req.AvatarURL,
		Status:        StatusActive,
		EmailVerified: true,
		PhoneVerified: false,
	}

	if err := s.repo.Create(ctx, newUser); err != nil {
		return nil, fmt.Errorf("failed to create Google user: %w", err)
	}
	s.seedCustomerRole(ctx, newUser.ID)

	return s.generateAuthResponse(ctx, newUser, userAgent, ip)
}

func normalizeOTPPhone(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	country := phone.ResolveCountry("", trimmed)
	if norm, err := phone.NormalizeE164(trimmed, country); err == nil && norm != "" {
		return norm
	}
	// Recognize local UK mobile format (07XXXXXXXXX / 7XXXXXXXXX) even without +44 prefix
	if uk, err := phone.NormalizeUK(trimmed); err == nil && uk != "" {
		return "+44" + uk[1:]
	}
	return strings.NewReplacer(" ", "", "-", "", "(", "", ")", "").Replace(trimmed)
}

const maxOTPVerifyAttempts = 5

func (s *authService) verifyAndConsumeOTP(ctx context.Context, normPhone, code string) error {
	otpKey := fmt.Sprintf("otp:%s", normPhone)
	attemptsKey := fmt.Sprintf("otp_attempts:%s", normPhone)

	storedCode, err := s.rdb.Get(ctx, otpKey).Result()
	if err != nil || storedCode == "" {
		return ErrOTPExpired
	}

	if storedCode != code {
		attempts, _ := s.rdb.Incr(ctx, attemptsKey).Result()
		if attempts == 1 {
			_ = s.rdb.Expire(ctx, attemptsKey, 5*time.Minute).Err()
		}
		if attempts >= maxOTPVerifyAttempts {
			_ = s.rdb.Del(ctx, otpKey, attemptsKey).Err()
			return ErrOTPExpired
		}
		return ErrOTPIncorrect
	}

	_ = s.rdb.Del(ctx, otpKey, attemptsKey).Err()
	return nil
}

func (s *authService) SendOTP(ctx context.Context, rawPhone string) (string, error) {
	if s.rdb == nil {
		return "", errors.New("redis cache is unavailable")
	}

	normPhone := normalizeOTPPhone(rawPhone)
	if normPhone == "" {
		return "", ErrInvalidPhone
	}

	rateLimitKey := fmt.Sprintf("otp_rate:%s", normPhone)
	count, _ := s.rdb.Get(ctx, rateLimitKey).Int()
	if count >= 5 {
		return "", ErrOTPRateLimited
	}

	code, err := security.GenerateCryptoNumberE(6)
	if err != nil {
		return "", fmt.Errorf("failed to generate OTP: %w", err)
	}
	if s.cfg != nil && s.cfg.AppEnv == "development" {
		code = "123456"
	}

	otpKey := fmt.Sprintf("otp:%s", normPhone)
	attemptsKey := fmt.Sprintf("otp_attempts:%s", normPhone)
	if err := s.rdb.Set(ctx, otpKey, code, 2*time.Minute).Err(); err != nil {
		return "", fmt.Errorf("failed to save OTP to redis: %w", err)
	}
	_ = s.rdb.Del(ctx, attemptsKey).Err()

	pipe := s.rdb.Pipeline()
	pipe.Incr(ctx, rateLimitKey)
	pipe.Expire(ctx, rateLimitKey, 1*time.Hour)
	_, _ = pipe.Exec(ctx)

	if s.smsProvider != nil {
		msg := fmt.Sprintf("KAZI: Your OTP code is %s. Valid for 2 minutes.", code)
		if err := s.smsProvider.Send(normPhone, msg); err != nil {
			return code, fmt.Errorf("%w: %v", ErrOTPSendFailed, err)
		}
	}

	return code, nil
}

func (s *authService) VerifyOTP(ctx context.Context, req *VerifyOTPRequest, userAgent, ip string) (*AuthResponse, error) {
	if s.rdb == nil {
		return nil, errors.New("redis cache is unavailable")
	}

	normPhone := normalizeOTPPhone(req.Phone)
	if normPhone == "" {
		return nil, ErrInvalidPhone
	}

	if err := s.verifyAndConsumeOTP(ctx, normPhone, req.Code); err != nil {
		return nil, err
	}

	user, err := s.repo.FindByPhone(ctx, normPhone)
	if err != nil {
		return nil, err
	}

	if user == nil {
		countryCode, currency, timezone := resolveUserLocaleDefaults("", normPhone)
		user = &models.User{
			FullName:      "Customer",
			Phone:         normPhone,
			CountryCode:   countryCode,
			Currency:      currency,
			Timezone:      timezone,
			Role:          RoleCustomer,
			Status:        StatusActive,
			PhoneVerified: true,
		}
		if err := s.repo.Create(ctx, user); err != nil {
			return nil, fmt.Errorf("failed to auto-create user: %w", err)
		}
		s.seedCustomerRole(ctx, user.ID)
		s.provisionBaseWallet(ctx, user.ID, user.Currency)
	} else {
		if user.Status != StatusActive {
			return nil, ErrAccountDisabled
		}
		if !user.PhoneVerified {
			user.PhoneVerified = true
			_ = s.repo.Update(ctx, user)
		}
	}

	return s.generateAuthResponse(ctx, user, userAgent, ip)
}

func (s *authService) RefreshToken(ctx context.Context, refreshToken string) (*AuthResponse, error) {
	claims := &TokenClaims{}
	token, err := jwt.ParseWithClaims(refreshToken, claims, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrTokenSignatureInvalid
		}
		return []byte(s.cfg.JWTRefreshSecret), nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))

	if err != nil || !token.Valid {
		return nil, errors.New("invalid or expired refresh token")
	}

	userID, err := uuid.Parse(claims.UserID)
	if err != nil {
		return nil, errors.New("invalid user identity in token")
	}

	refreshHash := hashToken(refreshToken)
	session, err := s.repo.FindSessionByRefreshHash(ctx, refreshHash)
	if err != nil || session == nil || session.UserID != userID || time.Now().UTC().After(session.ExpiresAt) {
		return nil, errors.New("refresh token has been revoked or expired")
	}

	user, err := s.repo.FindByID(ctx, userID)
	if err != nil || user == nil || user.Status != StatusActive {
		return nil, errors.New("user session is no longer active")
	}

	// Single-use refresh token rotation: revoke the consumed session before issuing a fresh pair.
	_ = s.repo.RevokeSession(ctx, refreshHash)
	return s.generateAuthResponse(ctx, user, "", "")
}

func (s *authService) Logout(ctx context.Context, accessToken, refreshToken string) error {
	if s.rdb != nil && accessToken != "" {
		_ = s.rdb.Set(ctx, "jwt:blacklist:"+accessToken, "revoked", 15*time.Minute).Err()
	}
	if refreshToken != "" {
		hash := hashToken(refreshToken)
		_ = s.repo.RevokeSession(ctx, hash)
	}
	return nil
}

func (s *authService) GetProfile(ctx context.Context, userID uuid.UUID) (*UserPublicResponse, error) {
	if s.profiles != nil {
		if cached, ok := s.profiles.Get(ctx, userID); ok {
			return cached, nil
		}
	}
	user, err := s.repo.FindByID(ctx, userID)
	if err != nil || user == nil {
		return nil, errors.New("user not found")
	}
	resp := s.toPublicResponse(user)
	if s.profiles != nil {
		s.profiles.Set(ctx, userID, resp)
	}
	return resp, nil
}

func (s *authService) invalidateProfile(ctx context.Context, userID uuid.UUID) {
	if s.profiles != nil {
		s.profiles.Del(ctx, userID)
	}
}

// InvalidateProfile clears cached profile state for userID when roles or account metadata change.
func (s *authService) InvalidateProfile(ctx context.Context, userID uuid.UUID) {
	s.invalidateProfile(ctx, userID)
}

func (s *authService) UpdateProfile(ctx context.Context, userID uuid.UUID, req *UpdateProfileRequest) (*UserPublicResponse, error) {
	user, err := s.repo.FindByID(ctx, userID)
	if err != nil || user == nil {
		return nil, errors.New("user not found")
	}

	if req.FullName != "" {
		user.FullName = req.FullName
	}
	if req.Email != "" {
		em := strings.ToLower(strings.TrimSpace(req.Email))
		if existing, findErr := s.repo.FindByEmail(ctx, em); findErr == nil && existing != nil && existing.ID != userID {
			return nil, errors.New("users_email_key: email is already in use")
		}
		user.Email = &em
	}
	if req.AvatarURL != "" {
		user.AvatarURL = &req.AvatarURL
	}
	if req.NextOfKinName != "" {
		v := strings.TrimSpace(req.NextOfKinName)
		user.NextOfKinName = &v
	}
	if req.NextOfKinPhone != "" {
		v := strings.TrimSpace(req.NextOfKinPhone)
		user.NextOfKinPhone = &v
	}
	if strings.TrimSpace(req.CountryCode) != "" {
		cc, curr, tz := resolveUserLocaleDefaults(req.CountryCode, req.Phone)
		user.CountryCode = cc
		user.Currency = curr
		user.Timezone = tz
	}
	if strings.TrimSpace(req.Phone) != "" {
		targetCountry := phone.ResolveCountry(req.CountryCode, req.Phone)
		if strings.TrimSpace(req.CountryCode) == "" && strings.TrimSpace(user.CountryCode) != "" {
			targetCountry = phone.CanonicalCountry(user.CountryCode)
		}
		normPhone, perr := phone.NormalizeE164(req.Phone, targetCountry)
		if perr != nil {
			return nil, ErrInvalidPhone
		}
		if existing, findErr := s.repo.FindByPhone(ctx, normPhone); findErr == nil && existing != nil && existing.ID != userID {
			return nil, ErrPhoneTaken
		}
		user.Phone = normPhone
		if strings.TrimSpace(user.CountryCode) == "" {
			cc, curr, tz := resolveUserLocaleDefaults(targetCountry, normPhone)
			user.CountryCode = cc
			user.Currency = curr
			user.Timezone = tz
		}
	}

	if err := s.repo.Update(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to update profile: %w", err)
	}
	s.invalidateProfile(ctx, userID)

	return s.toPublicResponse(user), nil
}

func (s *authService) AddAddress(ctx context.Context, userID uuid.UUID, req *CreateAddressRequest) (*models.UserAddress, error) {
	lat := req.Latitude
	lng := req.Longitude
	address := &models.UserAddress{
		UserID:      userID,
		FullAddress: strings.TrimSpace(req.FullAddress),
		Location:    models.GeoPoint{Lat: lat, Lng: lng},
		Lat:         &lat,
		Lng:         &lng,
		IsDefault:   req.IsDefault,
	}
	if req.Label != "" {
		v := strings.TrimSpace(req.Label)
		address.Label = &v
	}
	if req.Street != "" {
		v := strings.TrimSpace(req.Street)
		address.Street = &v
	}
	if req.Area != "" {
		v := strings.TrimSpace(req.Area)
		address.Area = &v
	}
	if req.City != "" {
		v := strings.TrimSpace(req.City)
		address.City = &v
	}
	if req.FloorUnit != "" {
		v := strings.TrimSpace(req.FloorUnit)
		address.FloorUnit = &v
	}
	if req.BuildingName != "" {
		v := strings.TrimSpace(req.BuildingName)
		address.BuildingName = &v
	}
	if req.Landmark != "" {
		v := strings.TrimSpace(req.Landmark)
		address.Landmark = &v
	}
	if req.SafePlaceNote != "" {
		v := strings.TrimSpace(req.SafePlaceNote)
		address.SafePlaceNote = &v
	}
	if req.State != "" {
		v := strings.TrimSpace(req.State)
		address.State = &v
	}
	if req.PostalCode != "" {
		v := strings.ToUpper(strings.TrimSpace(req.PostalCode))
		address.PostalCode = &v
	}
	if req.Country != "" {
		address.Country = strings.ToUpper(strings.TrimSpace(req.Country))
	}

	if err := s.repo.CreateAddress(ctx, address); err != nil {
		return nil, fmt.Errorf("failed to save address: %w", err)
	}
	s.invalidateProfile(ctx, userID)
	return address, nil
}

func (s *authService) UpdateAddress(ctx context.Context, addressID, userID uuid.UUID, req *UpdateAddressRequest) (*models.UserAddress, error) {
	addr, err := s.repo.GetAddressByID(ctx, addressID, userID)
	if err != nil {
		return nil, err
	}
	if req.Label != nil {
		v := strings.TrimSpace(*req.Label)
		addr.Label = &v
	}
	if req.FullAddress != nil && strings.TrimSpace(*req.FullAddress) != "" {
		addr.FullAddress = strings.TrimSpace(*req.FullAddress)
	}
	if req.Street != nil {
		v := strings.TrimSpace(*req.Street)
		addr.Street = &v
	}
	if req.Area != nil {
		v := strings.TrimSpace(*req.Area)
		addr.Area = &v
	}
	if req.City != nil {
		v := strings.TrimSpace(*req.City)
		addr.City = &v
	}
	if req.State != nil {
		v := strings.TrimSpace(*req.State)
		addr.State = &v
	}
	if req.PostalCode != nil {
		v := strings.ToUpper(strings.TrimSpace(*req.PostalCode))
		addr.PostalCode = &v
	}
	if req.FloorUnit != nil {
		v := strings.TrimSpace(*req.FloorUnit)
		addr.FloorUnit = &v
	}
	if req.BuildingName != nil {
		v := strings.TrimSpace(*req.BuildingName)
		addr.BuildingName = &v
	}
	if req.Landmark != nil {
		v := strings.TrimSpace(*req.Landmark)
		addr.Landmark = &v
	}
	if req.SafePlaceNote != nil {
		v := strings.TrimSpace(*req.SafePlaceNote)
		addr.SafePlaceNote = &v
	}
	if req.Country != nil && strings.TrimSpace(*req.Country) != "" {
		addr.Country = strings.ToUpper(strings.TrimSpace(*req.Country))
	}
	if req.Latitude != nil && req.Longitude != nil {
		la, lo := *req.Latitude, *req.Longitude
		addr.Location = models.GeoPoint{Lat: la, Lng: lo}
		addr.Lat = &la
		addr.Lng = &lo
	}
	if req.IsDefault != nil {
		addr.IsDefault = *req.IsDefault
	}
	addr.UpdatedAt = time.Now().UTC()

	if err := s.repo.UpdateAddress(ctx, addr); err != nil {
		return nil, fmt.Errorf("failed to update address: %w", err)
	}
	s.invalidateProfile(ctx, userID)
	return addr, nil
}

func (s *authService) SetDefaultAddress(ctx context.Context, addressID, userID uuid.UUID) (*models.UserAddress, error) {
	addr, err := s.repo.SetDefaultAddress(ctx, addressID, userID)
	if err != nil {
		return nil, err
	}
	s.invalidateProfile(ctx, userID)
	return addr, nil
}

func (s *authService) GetAddresses(ctx context.Context, userID uuid.UUID) ([]models.UserAddress, error) {
	return s.repo.GetAddressesByUserID(ctx, userID)
}

func (s *authService) DeleteAddress(ctx context.Context, addressID, userID uuid.UUID) error {
	if err := s.repo.DeleteAddress(ctx, addressID, userID); err != nil {
		return err
	}
	s.invalidateProfile(ctx, userID)
	return nil
}

func (s *authService) generateAuthResponse(ctx context.Context, user *models.User, userAgent, ip string) (*AuthResponse, error) {
	accessDuration := 15 * time.Minute
	accessClaims := &TokenClaims{
		UserID: user.ID.String(),
		Phone:  user.Phone,
		Role:   user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(accessDuration)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    s.cfg.AppName,
		},
	}
	accessTokenObj := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)
	accessToken, err := accessTokenObj.SignedString([]byte(s.cfg.JWTAccessSecret))
	if err != nil {
		return nil, fmt.Errorf("failed to sign access token: %w", err)
	}

	refreshDuration := 7 * 24 * time.Hour
	refreshClaims := &TokenClaims{
		UserID: user.ID.String(),
		Phone:  user.Phone,
		Role:   user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(refreshDuration)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    s.cfg.AppName,
		},
	}
	refreshTokenObj := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)
	refreshToken, err := refreshTokenObj.SignedString([]byte(s.cfg.JWTRefreshSecret))
	if err != nil {
		return nil, fmt.Errorf("failed to sign refresh token: %w", err)
	}

	tokenHash := hashToken(accessToken)
	refreshHash := hashToken(refreshToken)
	cleanIP := strings.TrimSpace(ip)
	if host, _, err := net.SplitHostPort(cleanIP); err == nil {
		cleanIP = host
	}
	var ipPtr *string
	if net.ParseIP(cleanIP) != nil {
		ipPtr = &cleanIP
	}
	devJSON, _ := json.Marshal(map[string]string{"user_agent": userAgent})
	if len(devJSON) == 0 {
		devJSON = []byte(`{}`)
	}

	_ = s.repo.SaveSession(ctx, &models.UserSession{
		UserID:           user.ID,
		TokenHash:        tokenHash,
		RefreshTokenHash: &refreshHash,
		IPAddress:        ipPtr,
		DeviceInfo:       models.JSON(devJSON),
		ExpiresAt:        time.Now().Add(refreshDuration),
	})

	return &AuthResponse{
		User:         *s.toPublicResponse(user),
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    int64(accessDuration.Seconds()),
	}, nil
}

func (s *authService) toPublicResponse(user *models.User) *UserPublicResponse {
	email := ""
	if user.Email != nil {
		email = *user.Email
	}
	avatar := ""
	if user.AvatarURL != nil {
		avatar = *user.AvatarURL
	}
	nextOfKinName := ""
	if user.NextOfKinName != nil {
		nextOfKinName = *user.NextOfKinName
	}
	nextOfKinPhone := ""
	if user.NextOfKinPhone != nil {
		nextOfKinPhone = *user.NextOfKinPhone
	}

	availRoles, pendingRoles := s.resolveUserRoles(user)
	resp := &UserPublicResponse{
		ID:             user.ID,
		FullName:       user.FullName,
		Phone:          user.Phone,
		Email:          email,
		Role:           user.Role,
		CountryCode:    user.CountryCode,
		Currency:       user.Currency,
		Timezone:       user.Timezone,
		AvatarURL:      avatar,
		Status:         user.Status,
		PhoneVerified:  user.PhoneVerified,
		EmailVerified:  user.EmailVerified,
		Addresses:      user.Addresses,
		AvailableRoles: availRoles,
		PendingRoles:   pendingRoles,
		NextOfKinName:  nextOfKinName,
		NextOfKinPhone: nextOfKinPhone,
	}

	if db := s.DB(); db != nil && user.ID != uuid.Nil {
		// Enrich admin RBAC profile
		if user.Role == RoleAdmin || user.Role == RoleSuperAdmin {
			if acc, err := middleware.ResolveAdminAccess(context.Background(), db, s.rdb, user.ID, user.Role); err == nil && acc != nil {
				resp.AdminRoles = acc.AdminRoles
				resp.Permissions = acc.Permissions
				resp.DeniedPermissions = acc.DeniedPermissions
				resp.ScopedCountryIDs = acc.ScopedCountryIDs
				resp.IsGlobalScope = acc.IsGlobalScope
				resp.AdminStatus = acc.Status
			}
		}

		// Enrich merchant memberships (owned stores + active staff memberships)
		var memberships []MerchantMembership
		var ownedRows []struct {
			ID           uuid.UUID `gorm:"column:id"`
			BusinessName string    `gorm:"column:business_name"`
			BusinessType string    `gorm:"column:business_type"`
		}
		if err := db.Raw(
			`SELECT id, business_name, COALESCE(business_type, '') AS business_type
			 FROM merchants WHERE user_id = ? AND deleted_at IS NULL ORDER BY created_at ASC`, user.ID,
		).Scan(&ownedRows).Error; err == nil {
			for _, m := range ownedRows {
				memberships = append(memberships, MerchantMembership{
					MerchantID:   m.ID,
					BusinessName: m.BusinessName,
					BusinessType: m.BusinessType,
					Role:         "owner",
					IsOwner:      true,
					Status:       "active",
					Permissions:  []string{"*"},
				})
			}
		}

		var staffRows []struct {
			MerchantID   uuid.UUID `gorm:"column:merchant_id"`
			BusinessName string    `gorm:"column:business_name"`
			BusinessType string    `gorm:"column:business_type"`
			Role         string    `gorm:"column:role"`
			Status       string    `gorm:"column:status"`
			Permissions  []byte    `gorm:"column:permissions"`
		}
		if err := db.Raw(`
			SELECT ms.merchant_id, m.business_name, COALESCE(m.business_type, '') AS business_type,
			       ms.role, COALESCE(ms.status, CASE WHEN ms.is_active THEN 'active' ELSE 'suspended' END) AS status,
			       ms.permissions
			FROM merchant_staff ms
			JOIN merchants m ON m.id = ms.merchant_id AND m.deleted_at IS NULL
			WHERE ms.user_id = ? AND ms.is_active = true AND COALESCE(ms.status, 'active') = 'active'
			ORDER BY ms.created_at ASC`, user.ID,
		).Scan(&staffRows).Error; err == nil {
			for _, st := range staffRows {
				var perms []string
				_ = json.Unmarshal(st.Permissions, &perms)
				memberships = append(memberships, MerchantMembership{
					MerchantID:   st.MerchantID,
					BusinessName: st.BusinessName,
					BusinessType: st.BusinessType,
					Role:         strings.ToLower(strings.TrimSpace(st.Role)),
					IsOwner:      false,
					Status:       st.Status,
					Permissions:  perms,
				})
			}
		}
		if len(memberships) > 0 {
			resp.MerchantMemberships = memberships
		}
	}

	return resp
}

type userRoleStatusRow struct {
	Role       string `gorm:"column:role"`
	IsActive   bool   `gorm:"column:is_active"`
	IsApproved bool   `gorm:"column:is_approved"`
}

func (s *authService) seedCustomerRole(ctx context.Context, userID uuid.UUID) {
	db := s.DB()
	if db == nil || userID == uuid.Nil {
		return
	}
	_ = db.WithContext(ctx).Exec(
		`INSERT INTO user_active_roles (user_id, role, is_active, approved_at)
		 VALUES (?, ?, true, now())
		 ON CONFLICT (user_id, role) DO NOTHING`,
		userID, RoleCustomer,
	).Error
}

// provisionBaseWallet creates the single closed-loop base wallet every account gets at
// registration (customer, and merchant/driver once their onboarding upgrades this same
// user row). The wallets table has a UNIQUE(user_id), so ON CONFLICT DO NOTHING keeps
// this idempotent across retried registrations or re-invocation from an upgrade flow.
func (s *authService) provisionBaseWallet(ctx context.Context, userID uuid.UUID, currency string) {
	db := s.DB()
	if db == nil || userID == uuid.Nil {
		return
	}
	if currency == "" {
		currency = "BDT"
	}
	_ = db.WithContext(ctx).Exec(
		`INSERT INTO wallets (id, user_id, balance, currency, is_active, created_at, updated_at)
		 VALUES (gen_random_uuid(), ?, 0, ?, true, now(), now())
		 ON CONFLICT (user_id) DO NOTHING`,
		userID, currency,
	).Error
}

func (s *authService) resolveUserRoles(user *models.User) (availRoles, pendingRoles []string) {
	availSet := make(map[string]bool)
	pendingSet := make(map[string]bool)
	addAvail := func(r string) {
		r = normalizeRoleInput(r)
		if r == "" || availSet[r] {
			return
		}
		availSet[r] = true
		availRoles = append(availRoles, r)
	}

	var rawPending []string
	if db := s.DB(); db != nil && user.ID != uuid.Nil {
		var rows []userRoleStatusRow
		if err := db.Raw(
			`SELECT role, is_active, (approved_at IS NOT NULL) AS is_approved
			 FROM user_active_roles
			 WHERE user_id = ?
			 ORDER BY created_at ASC`,
			user.ID,
		).Scan(&rows).Error; err == nil {
			for _, row := range rows {
				if row.IsActive && row.IsApproved {
					addAvail(row.Role)
				} else {
					rawPending = append(rawPending, row.Role)
				}
			}
		}
		// Also grant merchant access if user is an active merchant_staff member
		var activeStaffCount int64
		if err := db.Raw(
			`SELECT COUNT(*) FROM merchant_staff ms
			 JOIN merchants m ON m.id = ms.merchant_id AND m.deleted_at IS NULL
			 WHERE ms.user_id = ? AND ms.is_active = true AND COALESCE(ms.status, 'active') = 'active'`,
			user.ID,
		).Scan(&activeStaffCount).Error; err == nil && activeStaffCount > 0 {
			addAvail(RoleMerchant)
		}
	}

	curRole := normalizeRoleInput(user.Role)
	if curRole != "" {
		addAvail(curRole)
	}
	if user.Status == StatusActive ||
		curRole == RoleMerchant || curRole == RoleDriver || curRole == RoleAdmin || curRole == RoleSuperAdmin ||
		availSet[RoleMerchant] || availSet[RoleDriver] || availSet[RoleAdmin] || availSet[RoleSuperAdmin] {
		addAvail(RoleCustomer)
	}

	for _, r := range rawPending {
		norm := normalizeRoleInput(r)
		if norm == "" || availSet[norm] || pendingSet[norm] {
			continue
		}
		pendingSet[norm] = true
		pendingRoles = append(pendingRoles, norm)
	}
	return availRoles, pendingRoles
}

func hashToken(token string) string {
	h := sha256.Sum256([]byte(token))
	return hex.EncodeToString(h[:])
}

func (s *authService) GetGoogleClientID() string {
	if s.cfg != nil {
		return s.cfg.GoogleClientID
	}
	return ""
}

func (s *authService) ResetPassword(ctx context.Context, req *ResetPasswordRequest) error {
	if s.rdb == nil {
		return errors.New("redis cache is unavailable")
	}

	normPhone := normalizeOTPPhone(req.Phone)
	if normPhone == "" {
		return ErrInvalidPhone
	}
	if err := s.verifyAndConsumeOTP(ctx, normPhone, req.Code); err != nil {
		return err
	}

	user, err := s.repo.FindByPhone(ctx, normPhone)
	if err != nil {
		return err
	}
	if user == nil {
		return errors.New("no account found with this phone number")
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}
	hashStr := string(hashed)
	user.PasswordHash = hashStr
	user.UpdatedAt = time.Now().UTC()

	if err := s.repo.Update(ctx, user); err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}
	s.invalidateProfile(ctx, user.ID)
	// Revoke all existing sessions and tokens issued prior to the password reset.
	_ = s.repo.RevokeAllUserSessions(ctx, user.ID)
	_ = middleware.RevokeUserTokensBefore(ctx, s.rdb, user.ID)
	return nil
}

func (s *authService) GetOrCreateGuestUser(ctx context.Context, rawPhone, name string, userAgent, ip string) (*models.User, *AuthResponse, error) {
	cleanPhone := normalizeOTPPhone(rawPhone)
	if cleanPhone == "" {
		return nil, nil, errors.New("phone number cannot be empty")
	}

	cleanName := strings.TrimSpace(name)
	if cleanName == "" {
		cleanName = "Guest Customer"
	}

	user, err := s.repo.FindByPhone(ctx, cleanPhone)
	if err != nil {
		return nil, nil, err
	}

	created := user == nil
	if user != nil && user.Status != StatusActive {
		return nil, nil, ErrAccountDisabled
	}
	if created {
		countryCode, currency, timezone := resolveUserLocaleDefaults("", cleanPhone)
		user = &models.User{
			FullName:      cleanName,
			Phone:         cleanPhone,
			CountryCode:   countryCode,
			Currency:      currency,
			Timezone:      timezone,
			Role:          RoleCustomer,
			Status:        StatusActive,
			PhoneVerified: true,
		}
		if err := s.repo.Create(ctx, user); err != nil {
			return nil, nil, fmt.Errorf("failed to create guest account: %w", err)
		}
		s.seedCustomerRole(ctx, user.ID)
		s.provisionBaseWallet(ctx, user.ID, user.Currency)
	} else if (user.FullName == "Customer" || user.FullName == "Guest Customer" || user.FullName == "") && cleanName != "Guest Customer" {
		user.FullName = cleanName
		_ = s.repo.Update(ctx, user)
		s.invalidateProfile(ctx, user.ID)
	}

	// The phone number is unverified here, so only the account created by this very request gets a
	// session. An existing account's owner signs in through OTP or password.
	if !created {
		return user, nil, nil
	}
	authResp, err := s.generateAuthResponse(ctx, user, userAgent, ip)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to generate session: %w", err)
	}

	return user, authResp, nil
}

func (s *authService) IssueSessionForUser(ctx context.Context, userID uuid.UUID, userAgent, ip string) (*AuthResponse, error) {
	user, err := s.repo.FindByID(ctx, userID)
	if err != nil || user == nil {
		return nil, errors.New("user not found")
	}
	if user.Status != StatusActive {
		return nil, ErrAccountDisabled
	}
	now := time.Now().UTC()
	user.LastLoginAt = &now
	_ = s.repo.Update(ctx, user)
	s.invalidateProfile(ctx, user.ID)
	return s.generateAuthResponse(ctx, user, userAgent, ip)
}

// DB exposes the underlying *gorm.DB for the multi-account handler.
func (s *authService) DB() *gorm.DB {
	if s == nil || s.repo == nil {
		return nil
	}
	return s.repo.DB()
}

// RDB exposes the underlying Redis client for package-internal handlers.
func (s *authService) RDB() *redis.Client {
	if s == nil {
		return nil
	}
	return s.rdb
}
