package auth

type RegisterRequest struct {
	FullName string `json:"full_name" validate:"required,min=2,max=100"`
	Phone    string `json:"phone" validate:"required,min=11,max=20"`
	Email    string `json:"email,omitempty" validate:"omitempty,email"`
	Password string `json:"password" validate:"required,min=6"`
	Role     Role   `json:"role,omitempty"`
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

type GoogleLoginRequest struct {
	IDToken   string `json:"id_token,omitempty"`
	Email     string `json:"email" validate:"required,email"`
	FullName  string `json:"full_name,omitempty"`
	AvatarURL string `json:"avatar_url,omitempty"`
}

type UpdateProfileRequest struct {
	FullName  string `json:"full_name,omitempty" validate:"omitempty,min=2,max=100"`
	Email     string `json:"email,omitempty" validate:"omitempty,email"`
	AvatarURL string `json:"avatar_url,omitempty"`
}

type CreateAddressRequest struct {
	Label                string  `json:"label" validate:"required"` // Home, Work, Other
	AddressLine          string  `json:"address_line" validate:"required"`
	Latitude             float64 `json:"latitude" validate:"required"`
	Longitude            float64 `json:"longitude" validate:"required"`
	DeliveryInstructions string  `json:"delivery_instructions,omitempty"`
	IsDefault            bool    `json:"is_default"`
}

type AuthResponse struct {
	User         UserPublicResponse `json:"user"`
	AccessToken  string             `json:"access_token"`
	RefreshToken string             `json:"refresh_token,omitempty"`
	ExpiresIn    int64              `json:"expires_in"` // seconds
}

type UserPublicResponse struct {
	ID         uint      `json:"id"`
	FullName   string    `json:"full_name"`
	Phone      string    `json:"phone"`
	Email      string    `json:"email,omitempty"`
	Role       Role      `json:"role"`
	AvatarURL  string    `json:"avatar_url,omitempty"`
	IsActive   bool      `json:"is_active"`
	IsVerified bool      `json:"is_verified"`
	IsVIP      bool      `json:"is_vip"`
	Addresses  []Address `json:"addresses,omitempty"`
}
