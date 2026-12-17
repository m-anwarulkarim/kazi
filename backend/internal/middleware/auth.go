package middleware

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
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
	UserID string `json:"user_id"`
	Phone  string `json:"phone"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

func RequireAuth(jwtSecret string, rdb *redis.Client) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
				response.Error(w, http.StatusUnauthorized, "Missing or invalid authorization header")
				return
			}

			tokenString := strings.TrimPrefix(authHeader, "Bearer ")

			claims := &JWTClaims{}
			token, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (interface{}, error) {
				if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, jwt.ErrTokenSignatureInvalid
				}
				return []byte(jwtSecret), nil
			}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))

			if err != nil || !token.Valid {
				response.Error(w, http.StatusUnauthorized, "Unauthorized: Invalid or expired token")
				return
			}

			userID, err := uuid.Parse(claims.UserID)
			if err != nil {
				response.Error(w, http.StatusUnauthorized, "Invalid user identity in token")
				return
			}

			if rdb != nil {
				cctx, cancel := context.WithTimeout(r.Context(), 1*time.Second)
				var iat int64
				if claims.IssuedAt != nil {
					iat = claims.IssuedAt.Unix()
				}
				revoked, blocked := tokenState(cctx, rdb, tokenString, userID.String(), iat)
				cancel()
				if revoked {
					response.Error(w, http.StatusUnauthorized, "Session token has been revoked")
					return
				}
				if blocked {
					response.Error(w, http.StatusForbidden, "Account is suspended or deactivated")
					return
				}
			}

			ctx := context.WithValue(r.Context(), UserIDKey, userID)
			ctx = context.WithValue(ctx, UserRoleKey, claims.Role)
			ctx = context.WithValue(ctx, UserPhoneKey, claims.Phone)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// OptionalAuth parses a Bearer JWT if present and attaches UserID/Role to the context,
// but lets unauthenticated guests proceed without returning 401.
func OptionalAuth(jwtSecret string, rdb *redis.Client) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader != "" && strings.HasPrefix(authHeader, "Bearer ") {
				tokenString := strings.TrimPrefix(authHeader, "Bearer ")
				claims := &JWTClaims{}
				token, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (interface{}, error) {
					if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
						return nil, jwt.ErrTokenSignatureInvalid
					}
					return []byte(jwtSecret), nil
				}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
				if err == nil && token.Valid {
					if userID, err := uuid.Parse(claims.UserID); err == nil {
						rejected := false
						if rdb != nil {
							cctx, cancel := context.WithTimeout(r.Context(), 500*time.Millisecond)
							var iat int64
							if claims.IssuedAt != nil {
								iat = claims.IssuedAt.Unix()
							}
							revoked, blocked := tokenState(cctx, rdb, tokenString, userID.String(), iat)
							cancel()
							rejected = revoked || blocked
						}
						if !rejected {
							ctx := context.WithValue(r.Context(), UserIDKey, userID)
							ctx = context.WithValue(ctx, UserRoleKey, claims.Role)
							ctx = context.WithValue(ctx, UserPhoneKey, claims.Phone)
							r = r.WithContext(ctx)
						}
					}
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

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

			// Only super_admin bypasses non-super_admin role checks.
			// RequireRole("super_admin") strictly requires super_admin.
			if userRole == "super_admin" {
				next.ServeHTTP(w, r)
				return
			}

			// Authorized admin operating inside Rider Panel via validated X-Manage-Rider-ID
			if userRole == "admin" {
				if _, ok := GetManagedRiderID(r.Context()); ok {
					for _, role := range allowedRoles {
						if role == "driver" || role == "rider" {
							next.ServeHTTP(w, r)
							return
						}
					}
				}
			}

			// Legacy compatibility: RequireRole() with no arguments permits admin & super_admin.
			if len(allowedRoles) == 0 && userRole == "admin" {
				next.ServeHTTP(w, r)
				return
			}

			for _, role := range allowedRoles {
				if userRole == role {
					next.ServeHTTP(w, r)
					return
				}
			}

			response.Error(w, http.StatusForbidden, "Forbidden: You do not have permission to access this resource")
		})
	}
}

func GetUserID(r *http.Request) uuid.UUID {
	val := r.Context().Value(UserIDKey)
	if val == nil {
		return uuid.Nil
	}
	if id, ok := val.(uuid.UUID); ok {
		return id
	}
	return uuid.Nil
}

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
