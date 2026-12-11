package auth

import (
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
)

type RegisterRequest struct {
	FullName     string `json:"full_name" validate:"required,min=2,max=100"`
	Phone        string `json:"phone" validate:"required,min=10,max=20"`
	Email        string `json:"email,omitempty" validate:"omitempty,email"`
	Password     string `json:"password" validate:"required,min=6,max=72"`
	Role         string `json:"role,omitempty"`
	CountryCode  string `json:"country_code,omitempty"`
	ReferralCode string `json:"referral_code,omitempty"`
}

type LoginRequest struct {
	Phone    string `json:"phone,omitempty"`
	Email    string `json:"email,omitempty"`
	Password string `json:"password" validate:"required"`
}

type SendOTPRequest struct {
	Phone string `json:"phone" validate:"required,min=11,max=20"`
}

type VerifyOTPRequest struct {
	Phone string `json:"phone" validate:"required,min=11,max=20"`
	Code  string `json:"code" validate:"required,len=6"`
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

type ResetPasswordRequest struct {
	Phone       string `json:"phone" validate:"required"`
	Code        string `json:"code" validate:"required,len=6"`
	NewPassword string `json:"new_password" validate:"required,min=6,max=72"`
}

type GoogleLoginRequest struct {
	IDToken   string `json:"id_token" validate:"required"`
	Email     string `json:"email,omitempty" validate:"omitempty,email"`
	FullName  string `json:"full_name,omitempty"`
	AvatarURL string `json:"avatar_url,omitempty"`
}

type UpdateProfileRequest struct {
	FullName       string `json:"full_name,omitempty" validate:"omitempty,min=2,max=100"`
	Email          string `json:"email,omitempty" validate:"omitempty,email"`
	Phone          string `json:"phone,omitempty" validate:"omitempty,min=10,max=20"`
	CountryCode    string `json:"country_code,omitempty" validate:"omitempty,min=2,max=3"`
	AvatarURL      string `json:"avatar_url,omitempty"`
	NextOfKinName  string `json:"next_of_kin_name,omitempty" validate:"omitempty,max=255"`
	NextOfKinPhone string `json:"next_of_kin_phone,omitempty" validate:"omitempty,max=20"`
}

type CreateAddressRequest struct {
	Label         string  `json:"label" validate:"required"`
	FullAddress   string  `json:"full_address" validate:"required"`
	Street        string  `json:"street,omitempty"`
	Latitude      float64 `json:"latitude" validate:"required"`
	Longitude     float64 `json:"longitude" validate:"required"`
	Area          string  `json:"area,omitempty"`
	City          string  `json:"city,omitempty"`
	State         string  `json:"state_code,omitempty"`
	PostalCode    string  `json:"zip_code,omitempty"`
	FloorUnit     string  `json:"floor_unit,omitempty"`
	BuildingName  string  `json:"building_name,omitempty"`
	Landmark      string  `json:"landmark,omitempty"`
	SafePlaceNote string  `json:"safe_place_note,omitempty"`
	Country       string  `json:"country,omitempty"`
	IsDefault     bool    `json:"is_default"`
}

type UpdateAddressRequest struct {
	Label         *string  `json:"label,omitempty"`
	FullAddress   *string  `json:"full_address,omitempty"`
	Street        *string  `json:"street,omitempty"`
	Latitude      *float64 `json:"latitude,omitempty"`
	Longitude     *float64 `json:"longitude,omitempty"`
	Area          *string  `json:"area,omitempty"`
	City          *string  `json:"city,omitempty"`
	State         *string  `json:"state_code,omitempty"`
	PostalCode    *string  `json:"zip_code,omitempty"`
	FloorUnit     *string  `json:"floor_unit,omitempty"`
	BuildingName  *string  `json:"building_name,omitempty"`
	Landmark      *string  `json:"landmark,omitempty"`
	SafePlaceNote *string  `json:"safe_place_note,omitempty"`
	Country       *string  `json:"country,omitempty"`
	IsDefault     *bool    `json:"is_default,omitempty"`
}

type AuthResponse struct {
	User         UserPublicResponse `json:"user"`
	AccessToken  string             `json:"access_token"`
	RefreshToken string             `json:"refresh_token,omitempty"`
	ExpiresIn    int64              `json:"expires_in"`
}

type MerchantMembership struct {
	MerchantID   uuid.UUID `json:"merchant_id"`
	BusinessName string    `json:"business_name"`
	BusinessType string    `json:"business_type,omitempty"`
	Role         string    `json:"role"`
	IsOwner      bool      `json:"is_owner"`
	Status       string    `json:"status"`
	Permissions  []string  `json:"permissions"`
}

type UserPublicResponse struct {
	ID                  uuid.UUID            `json:"id"`
	FullName            string               `json:"full_name"`
	Phone               string               `json:"phone"`
	Email               string               `json:"email,omitempty"`
	Role                string               `json:"role"`
	CountryCode         string               `json:"country_code"`
	Currency            string               `json:"currency"`
	Timezone            string               `json:"timezone"`
	AvatarURL           string               `json:"avatar_url,omitempty"`
	Status              string               `json:"status"`
	PhoneVerified       bool                 `json:"phone_verified"`
	EmailVerified       bool                 `json:"email_verified"`
	Addresses           []models.UserAddress `json:"addresses,omitempty"`
	AvailableRoles      []string             `json:"available_roles,omitempty"`
	PendingRoles        []string             `json:"pending_roles,omitempty"`
	NextOfKinName       string               `json:"next_of_kin_name,omitempty"`
	NextOfKinPhone      string               `json:"next_of_kin_phone,omitempty"`
	AdminRoles          []string             `json:"admin_roles,omitempty"`
	Permissions         []string             `json:"permissions,omitempty"`
	DeniedPermissions   []string             `json:"denied_permissions,omitempty"`
	ScopedCountryIDs    []uuid.UUID          `json:"scoped_country_ids,omitempty"`
	IsGlobalScope       bool                 `json:"is_global_scope,omitempty"`
	AdminStatus         string               `json:"admin_status,omitempty"`
	MerchantMemberships []MerchantMembership `json:"merchant_memberships,omitempty"`
}
