package middleware

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// SecurityHeadersMiddleware injects standard OWASP production headers
func SecurityHeadersMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("X-XSS-Protection", "1; mode=block")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'")
		next.ServeHTTP(w, r)
	})
}

// IPBlockMiddleware enforces real-time blacklisting from seedbd.shop admin panel
func IPBlockMiddleware(db *gorm.DB, rdb *redis.Client) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip := r.RemoteAddr
			// Strip port if present
			if colonIdx := strings.LastIndex(ip, ":"); colonIdx != -1 {
				ip = ip[:colonIdx]
			}
			ip = strings.Trim(ip, "[]")

			// Ignore localhost
			if ip == "127.0.0.1" || ip == "::1" || ip == "localhost" {
				next.ServeHTTP(w, r)
				return
			}

			// 1. Check in Redis cache (sub-millisecond lookup)
			if rdb != nil {
				ctx, cancel := context.WithTimeout(r.Context(), 1*time.Second)
				defer cancel()
				isBlocked, _ := rdb.Exists(ctx, "blocked_ip:"+ip).Result()
				if isBlocked > 0 {
					response.Error(w, http.StatusForbidden, "Access Denied: Your IP address has been blacklisted for security violations")
					return
				}
			}

			// 2. Fallback check in PostgreSQL
			if db != nil {
				var count int64
				_ = db.WithContext(r.Context()).Table("blocked_ips").Where("ip_address = ?", ip).Count(&count).Error
				if count > 0 {
					// Cache in Redis for 15 minutes
					if rdb != nil {
						ctx, cancel := context.WithTimeout(r.Context(), 1*time.Second)
						defer cancel()
						_ = rdb.Set(ctx, "blocked_ip:"+ip, "1", 15*time.Minute).Err()
					}
					response.Error(w, http.StatusForbidden, "Access Denied: Your IP address has been blacklisted for security violations")
					return
				}
			}

			next.ServeHTTP(w, r)
		})
	}
}
