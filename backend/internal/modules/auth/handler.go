package auth

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/kazi/delivery-platform/internal/shared/validator"
	"github.com/redis/go-redis/v9"
)

type AuthHandler struct {
	service AuthService
	appEnv  string
	rdb     *redis.Client
}

func NewAuthHandler(service AuthService, appEnv string) *AuthHandler {
	return &AuthHandler{service: service, appEnv: appEnv}
}

func (h *AuthHandler) SetRedis(rdb *redis.Client) {
	h.rdb = rdb
}

func (h *AuthHandler) RegisterRoutes(r chi.Router, authMiddleware func(http.Handler) http.Handler) {
	r.Get("/config", h.GetAuthConfig)
	r.With(middleware.RateLimitMiddleware(h.rdb, "auth_register", 10, 15*time.Minute)).Post("/register", h.Register)
	r.With(middleware.RateLimitMiddleware(h.rdb, "auth_login", 20, 15*time.Minute)).Post("/login", h.Login)
	r.With(middleware.RateLimitMiddleware(h.rdb, "auth_google", 20, 15*time.Minute)).Post("/google", h.LoginWithGoogle)
	r.With(middleware.RateLimitMiddleware(h.rdb, "auth_otp_send", 10, 15*time.Minute)).Post("/otp/send", h.SendOTP)
	r.With(middleware.RateLimitMiddleware(h.rdb, "auth_otp_verify", 15, 15*time.Minute)).Post("/otp/verify", h.VerifyOTP)
	r.With(middleware.RateLimitMiddleware(h.rdb, "auth_reset_pw", 10, 15*time.Minute)).Post("/reset-password", h.ResetPassword)
	r.With(middleware.RateLimitMiddleware(h.rdb, "auth_refresh", 60, 15*time.Minute)).Post("/refresh", h.RefreshToken)

	r.Group(func(protected chi.Router) {
		protected.Use(authMiddleware)
		protected.Post("/logout", h.Logout)
		protected.Get("/me", h.GetProfile)
		protected.Put("/me", h.UpdateProfile)
		protected.Get("/addresses", h.GetAddresses)
		protected.Post("/addresses", h.AddAddress)
		protected.Put("/addresses/{id}", h.UpdateAddress)
		protected.Patch("/addresses/{id}/default", h.SetDefaultAddress)
		protected.Delete("/addresses/{id}", h.DeleteAddress)
	})
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error(), map[string]interface{}{"code": "validation_error"})
		return
	}

	authRes, err := h.service.Register(r.Context(), &req)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidPhone):
			response.Error(w, http.StatusBadRequest, "Please enter a valid mobile number for your selected country", map[string]interface{}{"code": "invalid_phone"})
		case errors.Is(err, ErrPhoneTaken) || strings.Contains(err.Error(), "phone_taken") || strings.Contains(err.Error(), "phone number already exists"):
			response.Error(w, http.StatusConflict, "Phone number is already registered", map[string]interface{}{"code": "phone_taken"})
		case errors.Is(err, ErrEmailTaken) || strings.Contains(err.Error(), "email_taken") || strings.Contains(err.Error(), "email address already exists"):
			response.Error(w, http.StatusConflict, "Email is already registered", map[string]interface{}{"code": "email_taken"})
		default:
			log.Printf("Registration error: %v", err)
			response.Error(w, http.StatusInternalServerError, "Failed to create account", map[string]interface{}{"code": "registration_failed"})
		}
		return
	}

	response.Success(w, http.StatusCreated, "Registration successful", authRes)
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		writeSignInValidation(w)
		return
	}

	authRes, err := h.service.Login(r.Context(), &req, r.UserAgent(), r.RemoteAddr)
	if err != nil {
		writeAuthError(w, "Login", err)
		return
	}

	response.Success(w, http.StatusOK, "Login successful", authRes)
}

func (h *AuthHandler) LoginWithGoogle(w http.ResponseWriter, r *http.Request) {
	var req GoogleLoginRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	authRes, err := h.service.LoginWithGoogle(r.Context(), &req, r.UserAgent(), r.RemoteAddr)
	if err != nil {
		if errors.Is(err, ErrAccountDisabled) {
			writeAuthError(w, "LoginWithGoogle", err)
			return
		}
		log.Printf("[auth] LoginWithGoogle: %v", err)
		response.Error(w, http.StatusUnauthorized, "Google sign-in could not be completed. Please try again", map[string]interface{}{"code": "google_auth_failed"})
		return
	}

	response.Success(w, http.StatusOK, "Google login successful", authRes)
}

func (h *AuthHandler) SendOTP(w http.ResponseWriter, r *http.Request) {
	var req SendOTPRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	code, err := h.service.SendOTP(r.Context(), req.Phone)
	if err != nil {
		writeAuthError(w, "SendOTP", err)
		return
	}

	result := map[string]interface{}{
		"phone":   req.Phone,
		"expires": 120,
	}
	if h.appEnv == "development" {
		result["dev_code"] = code
	}

	response.Success(w, http.StatusOK, "OTP sent successfully", result)
}

func (h *AuthHandler) VerifyOTP(w http.ResponseWriter, r *http.Request) {
	var req VerifyOTPRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	authRes, err := h.service.VerifyOTP(r.Context(), &req, r.UserAgent(), r.RemoteAddr)
	if err != nil {
		writeAuthError(w, "VerifyOTP", err)
		return
	}

	response.Success(w, http.StatusOK, "OTP verified successfully", authRes)
}

func (h *AuthHandler) RefreshToken(w http.ResponseWriter, r *http.Request) {
	var req RefreshTokenRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	authRes, err := h.service.RefreshToken(r.Context(), req.RefreshToken)
	if err != nil {
		response.Error(w, http.StatusUnauthorized, "Your session has expired. Please sign in again", map[string]interface{}{"code": "session_expired"})
		return
	}

	response.Success(w, http.StatusOK, "Token refreshed successfully", authRes)
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	authHeader := r.Header.Get("Authorization")
	accessToken := strings.TrimPrefix(authHeader, "Bearer ")

	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)

	_ = h.service.Logout(r.Context(), accessToken, req.RefreshToken)
	// Ask the browser to drop its HTTP cache for this site. Deliberately NOT "cookies"/"storage":
	// sessions are tab-scoped, so wiping shared storage would sign out the user's other tabs.
	w.Header().Set("Clear-Site-Data", `"cache"`)
	response.Success(w, http.StatusOK, "Logged out successfully", nil)
}

func (h *AuthHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	user, err := h.service.GetProfile(r.Context(), userID)
	if err != nil {
		response.Error(w, http.StatusNotFound, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Profile retrieved", user)
}

func (h *AuthHandler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized", map[string]interface{}{"code": "unauthorized"})
		return
	}

	var req UpdateProfileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body", map[string]interface{}{"code": "invalid_request"})
		return
	}

	user, err := h.service.UpdateProfile(r.Context(), userID, &req)
	if err != nil {
		errStr := err.Error()
		switch {
		case errors.Is(err, ErrInvalidPhone):
			response.Error(w, http.StatusBadRequest, "Please enter a valid mobile number for your selected country", map[string]interface{}{"code": "invalid_phone"})
			return
		case errors.Is(err, ErrPhoneTaken) || strings.Contains(errStr, "users_phone_key") || (strings.Contains(errStr, "duplicate key") && strings.Contains(errStr, "phone")):
			response.Error(w, http.StatusConflict, "Phone number is already registered", map[string]interface{}{"code": "phone_taken"})
			return
		case strings.Contains(errStr, "users_email_key") || (strings.Contains(errStr, "duplicate key") && strings.Contains(errStr, "email")):
			response.Error(w, http.StatusConflict, "Email is already in use", map[string]interface{}{"code": "email_taken"})
			return
		}
		log.Printf("UpdateProfile error: %v", err)
		response.Error(w, http.StatusBadRequest, "Failed to update profile", map[string]interface{}{"code": "update_failed"})
		return
	}

	response.Success(w, http.StatusOK, "Profile updated", user)
}

func (h *AuthHandler) GetAddresses(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	addresses, err := h.service.GetAddresses(r.Context(), userID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Addresses retrieved", addresses)
}

func (h *AuthHandler) AddAddress(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req CreateAddressRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	address, err := h.service.AddAddress(r.Context(), userID, &req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusCreated, "Address added successfully", address)
}

func (h *AuthHandler) UpdateAddress(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	addressID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid address ID")
		return
	}
	var req UpdateAddressRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	updated, err := h.service.UpdateAddress(r.Context(), addressID, userID, &req)
	if err != nil {
		if strings.Contains(err.Error(), "record not found") {
			response.Error(w, http.StatusNotFound, "Address not found")
			return
		}
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Address updated successfully", updated)
}

func (h *AuthHandler) SetDefaultAddress(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	addressID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid address ID")
		return
	}
	updated, err := h.service.SetDefaultAddress(r.Context(), addressID, userID)
	if err != nil {
		if strings.Contains(err.Error(), "record not found") {
			response.Error(w, http.StatusNotFound, "Address not found")
			return
		}
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Default address updated", updated)
}

func (h *AuthHandler) DeleteAddress(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	idStr := chi.URLParam(r, "id")
	addressID, err := uuid.Parse(idStr)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid address ID")
		return
	}

	if err := h.service.DeleteAddress(r.Context(), addressID, userID); err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Address deleted successfully", nil)
}

func (h *AuthHandler) GetAuthConfig(w http.ResponseWriter, r *http.Request) {
	response.Success(w, http.StatusOK, "Auth configuration", map[string]interface{}{
		"google_client_id": h.service.GetGoogleClientID(),
	})
}

func (h *AuthHandler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	var req ResetPasswordRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.service.ResetPassword(r.Context(), &req); err != nil {
		writeAuthError(w, "ResetPassword", err)
		return
	}

	response.Success(w, http.StatusOK, "Password reset successfully", nil)
}

// writeAuthError answers a sign-in/OTP failure with a friendly bilingual message and a machine
// code. Unknown errors are logged and replaced by a generic message: raw service, driver or
// database text must never reach the client.
func writeAuthError(w http.ResponseWriter, op string, err error) {
	if f, ok := lookupAuthFailure(err); ok {
		response.Error(w, f.Status, f.Message, map[string]interface{}{"code": f.Code})
		return
	}
	log.Printf("[auth] %s: %v", op, err)
	response.Error(w, http.StatusInternalServerError,
		"Something went wrong on our side. Please try again in a moment",
		map[string]interface{}{"code": "auth_unavailable"})
}

// writeSignInValidation replaces the raw validator text with one clear instruction.
func writeSignInValidation(w http.ResponseWriter) {
	response.Error(w, http.StatusBadRequest,
		"Please enter your phone number or email and your password",
		map[string]interface{}{"code": "validation_error"})
}
