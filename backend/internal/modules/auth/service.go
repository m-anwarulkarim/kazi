package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/config"
	"github.com/kazi/delivery-platform/internal/shared/security"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
)

type AuthService interface {
	Register(ctx context.Context, req *RegisterRequest) (*AuthResponse, error)
	Login(ctx context.Context, req *LoginRequest, userAgent, ip string) (*AuthResponse, error)
	LoginWithGoogle(ctx context.Context, req *GoogleLoginRequest, userAgent, ip string) (*AuthResponse, error)
	SendOTP(ctx context.Context, phone string) (string, error)
	VerifyOTP(ctx context.Context, req *VerifyOTPRequest, userAgent, ip string) (*AuthResponse, error)
	RefreshToken(ctx context.Context, refreshToken string) (*AuthResponse, error)
	Logout(ctx context.Context, accessToken, refreshToken string) error
	GetProfile(ctx context.Context, userID uint) (*UserPublicResponse, error)
	UpdateProfile(ctx context.Context, userID uint, req *UpdateProfileRequest) (*UserPublicResponse, error)
	AddAddress(ctx context.Context, userID uint, req *CreateAddressRequest) (*Address, error)
	GetAddresses(ctx context.Context, userID uint) ([]Address, error)
	DeleteAddress(ctx context.Context, addressID, userID uint) error
}

type authService struct {
	repo UserRepository
	rdb  *redis.Client
	cfg  *config.Config
}

func NewAuthService(repo UserRepository, rdb *redis.Client, cfg *config.Config) AuthService {
	return &authService{repo: repo, rdb: rdb, cfg: cfg}
}

type TokenClaims struct {
	UserID uint   `json:"user_id"`
	Phone  string `json:"phone"`
	Role   Role   `json:"role"`
	jwt.RegisteredClaims
}

func (s *authService) Register(ctx context.Context, req *RegisterRequest) (*AuthResponse, error) {
	// Check if phone already registered
	existingPhone, err := s.repo.FindByPhone(ctx, req.Phone)
	if err == nil && existingPhone != nil {
		return nil, errors.New("a user with this phone number already exists")
	}

	if req.Email != "" {
		existingEmail, err := s.repo.FindByEmail(ctx, req.Email)
		if err == nil && existingEmail != nil {
			return nil, errors.New("a user with this email address already exists")
		}
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	role := req.Role
	if role == "" {
		role = RoleCustomer
	}

	user := &User{
		FullName:     req.FullName,
		Phone:        req.Phone,
		Email:        req.Email,
		PasswordHash: string(hashedPassword),
		Role:         role,
		IsActive:     true,
		IsVerified:   false,
	}

	if err := s.repo.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return s.generateAuthResponse(ctx, user, "", "")
}

func (s *authService) Login(ctx context.Context, req *LoginRequest, userAgent, ip string) (*AuthResponse, error) {
	var user *User
	var err error

	if req.Phone != "" {
		user, err = s.repo.FindByPhone(ctx, req.Phone)
	} else if req.Email != "" {
		user, err = s.repo.FindByEmail(ctx, req.Email)
	} else {
		return nil, errors.New("phone number or email is required")
	}

	if err != nil || user == nil {
		return nil, errors.New("invalid credentials")
	}

	if !user.IsActive {
		return nil, errors.New("account is deactivated, please contact support")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, errors.New("invalid credentials")
	}

	return s.generateAuthResponse(ctx, user, userAgent, ip)
}

func (s *authService) LoginWithGoogle(ctx context.Context, req *GoogleLoginRequest, userAgent, ip string) (*AuthResponse, error) {
	if req.Email == "" {
		return nil, errors.New("email is required for Google login")
	}

	// 1. Check if user already exists with this email
	user, err := s.repo.FindByEmail(ctx, req.Email)
	if err != nil {
		return nil, fmt.Errorf("database query error: %w", err)
	}

	if user != nil {
		if !user.IsActive {
			return nil, errors.New("account is deactivated, please contact support")
		}
		updated := false
		if user.AvatarURL == "" && req.AvatarURL != "" {
			user.AvatarURL = req.AvatarURL
			updated = true
		}
		if user.FullName == "" && req.FullName != "" {
			user.FullName = req.FullName
			updated = true
		}
		if !user.IsVerified {
			user.IsVerified = true
			updated = true
		}
		if updated {
			_ = s.repo.Update(ctx, user)
		}
		return s.generateAuthResponse(ctx, user, userAgent, ip)
	}

	// 2. User does not exist, auto-create customer account
	fullName := req.FullName
	if fullName == "" {
		parts := strings.Split(req.Email, "@")
		fullName = parts[0]
	}

	// Generate a unique phone placeholder for DB uniqueness
	randomDigits := security.GenerateCryptoNumber(8)
	phonePlaceholder := fmt.Sprintf("+8809%s", randomDigits)

	newUser := &User{
		FullName:   fullName,
		Email:      req.Email,
		Phone:      phonePlaceholder,
		Role:       RoleCustomer,
		AvatarURL:  req.AvatarURL,
		IsActive:   true,
		IsVerified: true,
	}

	if err := s.repo.Create(ctx, newUser); err != nil {
		return nil, fmt.Errorf("failed to create Google user: %w", err)
	}

	return s.generateAuthResponse(ctx, newUser, userAgent, ip)
}

func (s *authService) SendOTP(ctx context.Context, phone string) (string, error) {
	if s.rdb == nil {
		return "", errors.New("redis cache is unavailable")
	}

	// Generate cryptographically secure 6-digit OTP code
	code := security.GenerateCryptoNumber(6)
	if s.cfg.AppEnv == "development" {
		code = "123456" // Fixed code for seamless local development
	}

	// Store OTP in Redis with 2 minutes TTL (120 seconds)
	otpKey := fmt.Sprintf("otp:%s", phone)
	err := s.rdb.Set(ctx, otpKey, code, 2*time.Minute).Err()
	if err != nil {
		return "", fmt.Errorf("failed to save OTP to redis: %w", err)
	}

	return code, nil
}

func (s *authService) VerifyOTP(ctx context.Context, req *VerifyOTPRequest, userAgent, ip string) (*AuthResponse, error) {
	if s.rdb == nil {
		return nil, errors.New("redis cache is unavailable")
	}

	otpKey := fmt.Sprintf("otp:%s", req.Phone)
	storedCode, err := s.rdb.Get(ctx, otpKey).Result()
	if err != nil || storedCode == "" {
		return nil, errors.New("OTP has expired or is invalid")
	}

	if storedCode != req.Code {
		return nil, errors.New("incorrect OTP verification code")
	}

	// Delete OTP after successful verification (single-use protection)
	_ = s.rdb.Del(ctx, otpKey)

	// Find or auto-register customer (Uber Bonjour style instant onboarding)
	user, err := s.repo.FindByPhone(ctx, req.Phone)
	if err != nil {
		return nil, err
	}

	if user == nil {
		user = &User{
			FullName:   "Customer",
			Phone:      req.Phone,
			Role:       RoleCustomer,
			IsActive:   true,
			IsVerified: true,
		}
		if err := s.repo.Create(ctx, user); err != nil {
			return nil, fmt.Errorf("failed to auto-create user: %w", err)
		}
	} else if !user.IsVerified {
		user.IsVerified = true
		_ = s.repo.Update(ctx, user)
	}

	return s.generateAuthResponse(ctx, user, userAgent, ip)
}

func (s *authService) RefreshToken(ctx context.Context, refreshToken string) (*AuthResponse, error) {
	claims := &TokenClaims{}
	token, err := jwt.ParseWithClaims(refreshToken, claims, func(t *jwt.Token) (interface{}, error) {
		return []byte(s.cfg.JWTRefreshSecret), nil
	})

	if err != nil || !token.Valid {
		return nil, errors.New("invalid or expired refresh token")
	}

	user, err := s.repo.FindByID(ctx, claims.UserID)
	if err != nil || user == nil || !user.IsActive {
		return nil, errors.New("user session is no longer active")
	}

	return s.generateAuthResponse(ctx, user, "", "")
}

func (s *authService) Logout(ctx context.Context, accessToken, refreshToken string) error {
	if s.rdb != nil && accessToken != "" {
		// Blacklist access token for 15 minutes in Redis
		_ = s.rdb.Set(ctx, "jwt:blacklist:"+accessToken, "revoked", 15*time.Minute).Err()
	}
	if refreshToken != "" {
		_ = s.repo.RevokeSession(ctx, refreshToken)
	}
	return nil
}

func (s *authService) GetProfile(ctx context.Context, userID uint) (*UserPublicResponse, error) {
	user, err := s.repo.FindByID(ctx, userID)
	if err != nil || user == nil {
		return nil, errors.New("user not found")
	}
	return s.toPublicResponse(user), nil
}

func (s *authService) UpdateProfile(ctx context.Context, userID uint, req *UpdateProfileRequest) (*UserPublicResponse, error) {
	user, err := s.repo.FindByID(ctx, userID)
	if err != nil || user == nil {
		return nil, errors.New("user not found")
	}

	if req.FullName != "" {
		user.FullName = req.FullName
	}
	if req.Email != "" {
		user.Email = req.Email
	}
	if req.AvatarURL != "" {
		user.AvatarURL = req.AvatarURL
	}

	if err := s.repo.Update(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to update profile: %w", err)
	}

	return s.toPublicResponse(user), nil
}

func (s *authService) AddAddress(ctx context.Context, userID uint, req *CreateAddressRequest) (*Address, error) {
	address := &Address{
		UserID:               userID,
		Label:                req.Label,
		AddressLine:          req.AddressLine,
		Latitude:             req.Latitude,
		Longitude:            req.Longitude,
		DeliveryInstructions: req.DeliveryInstructions,
		IsDefault:            req.IsDefault,
	}

	if err := s.repo.CreateAddress(ctx, address); err != nil {
		return nil, fmt.Errorf("failed to save address: %w", err)
	}
	return address, nil
}

func (s *authService) GetAddresses(ctx context.Context, userID uint) ([]Address, error) {
	return s.repo.GetAddressesByUserID(ctx, userID)
}

func (s *authService) DeleteAddress(ctx context.Context, addressID, userID uint) error {
	return s.repo.DeleteAddress(ctx, addressID, userID)
}

func (s *authService) generateAuthResponse(ctx context.Context, user *User, userAgent, ip string) (*AuthResponse, error) {
	// Access Token: 15 minutes TTL
	accessDuration := 15 * time.Minute
	accessClaims := &TokenClaims{
		UserID: user.ID,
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

	// Refresh Token: 7 days TTL
	refreshDuration := 7 * 24 * time.Hour
	refreshClaims := &TokenClaims{
		UserID: user.ID,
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

	// Persist session
	_ = s.repo.SaveSession(ctx, &Session{
		UserID:       user.ID,
		RefreshToken: uuid.New().String() + "-" + refreshToken[:min(len(refreshToken), 200)],
		UserAgent:    userAgent,
		IPAddress:    ip,
		ExpiresAt:    time.Now().Add(refreshDuration),
	})

	return &AuthResponse{
		User:         *s.toPublicResponse(user),
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    int64(accessDuration.Seconds()),
	}, nil
}

func (s *authService) toPublicResponse(user *User) *UserPublicResponse {
	return &UserPublicResponse{
		ID:         user.ID,
		FullName:   user.FullName,
		Phone:      user.Phone,
		Email:      user.Email,
		Role:       user.Role,
		AvatarURL:  user.AvatarURL,
		IsActive:   user.IsActive,
		IsVerified: user.IsVerified,
		IsVIP:      user.IsVIP,
		Addresses:  user.Addresses,
	}
}
