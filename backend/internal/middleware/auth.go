package middleware

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/redis/go-redis/v9"
)

type contextKey string

const (
	UserIDKey    contextKey = "user_id"
	UserRoleKey  contextKey = "user_role"
	UserPhoneKey contextKey = "user_phone"
)

type JWTClaims struct {
	UserID uint   `json:"user_id"`
	Phone  string `json:"phone"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

// RequireAuth validates the JWT Bearer token and injects user identity into context
func RequireAuth(jwtSecret string, rdb *redis.Client) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
				response.Error(w, http.StatusUnauthorized, "Missing or invalid authorization header")
				return
			}

			tokenString := strings.TrimPrefix(authHeader, "Bearer ")

			// Check Redis token blacklist (revoked upon logout)
			if rdb != nil {
				ctx, cancel := context.WithTimeout(r.Context(), 1*time.Second)
				defer cancel()
				isBlacklisted, _ := rdb.Exists(ctx, "jwt:blacklist:"+tokenString).Result()
				if isBlacklisted > 0 {
					response.Error(w, http.StatusUnauthorized, "Session token has been revoked")
					return
				}
			}

			claims := &JWTClaims{}
			token, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (interface{}, error) {
				return []byte(jwtSecret), nil
			})

			if err != nil || !token.Valid {
				response.Error(w, http.StatusUnauthorized, "Unauthorized: Invalid or expired token")
				return
			}

			// Store user details in context
			ctx := context.WithValue(r.Context(), UserIDKey, claims.UserID)
			ctx = context.WithValue(ctx, UserRoleKey, claims.Role)
			ctx = context.WithValue(ctx, UserPhoneKey, claims.Phone)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequireRole enforces role-based access control (RBAC)
func RequireRole(allowedRoles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			roleVal := r.Context().Value(UserRoleKey)
			if roleVal == nil {
				response.Error(w, http.StatusUnauthorized, "Authentication required")
				return
			}

			userRole, ok := roleVal.(string)
			if !ok {
				response.Error(w, http.StatusForbidden, "Invalid user role")
				return
			}

			// Admin has universal superuser access
			if userRole == "ADMIN" {
				next.ServeHTTP(w, r)
				return
			}

			isAllowed := false
			for _, role := range allowedRoles {
				if userRole == role {
					isAllowed = true
					break
				}
			}

			if !isAllowed {
				response.Error(w, http.StatusForbidden, "Forbidden: You do not have permission to access this resource")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// GetUserID retrieves the authenticated UserID from the request context
func GetUserID(r *http.Request) uint {
	val := r.Context().Value(UserIDKey)
	if val == nil {
		return 0
	}
	if id, ok := val.(uint); ok {
		return id
	}
	return 0
}

// GetUserRole retrieves the authenticated UserRole from the request context
func GetUserRole(r *http.Request) string {
	val := r.Context().Value(UserRoleKey)
	if val == nil {
		return ""
	}
	if role, ok := val.(string); ok {
		return role
	}
	return ""
}

