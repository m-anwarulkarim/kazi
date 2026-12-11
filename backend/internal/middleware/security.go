package middleware

import (
	"context"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type ipCacheEntry struct {
	blocked   bool
	expiresAt int64
}

var ipBlockLocalCache sync.Map

// ExtractClientIP resolves the true client IP from proxy headers or RemoteAddr.
func ExtractClientIP(r *http.Request) string {
	ip := ""
	if cf := strings.TrimSpace(r.Header.Get("CF-Connecting-IP")); cf != "" {
		ip = cf
	} else if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
		parts := strings.Split(xff, ",")
		if len(parts) > 0 && strings.TrimSpace(parts[0]) != "" {
			ip = strings.TrimSpace(parts[0])
		}
	} else if xri := strings.TrimSpace(r.Header.Get("X-Real-IP")); xri != "" {
		ip = xri
	} else {
		ip = r.RemoteAddr
	}
	// Strip port if present (handle IPv4:port and [IPv6]:port)
	if strings.HasPrefix(ip, "[") {
		if idx := strings.LastIndex(ip, "]:"); idx != -1 {
			ip = ip[1:idx]
		} else {
			ip = strings.Trim(ip, "[]")
		}
	} else if strings.Count(ip, ":") == 1 {
		if colonIdx := strings.LastIndex(ip, ":"); colonIdx != -1 {
			ip = ip[:colonIdx]
		}
	}
	return strings.TrimSpace(ip)
}

// InvalidateIPBlockCache evicts an IP immediately from the in-memory WAF cache.
func InvalidateIPBlockCache(ip string) {
	if ip != "" {
		ipBlockLocalCache.Delete(strings.TrimSpace(ip))
	}
}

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

// RateLimitMiddleware enforces a Redis-backed fixed-window rate limit per client IP.
// If Redis is unavailable, it fails open so a cache outage does not block legitimate traffic.
func RateLimitMiddleware(rdb *redis.Client, bucket string, limit int, window time.Duration) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if rdb != nil && limit > 0 {
				ip := ExtractClientIP(r)
				if ip == "" {
					ip = "unknown"
				}
				key := "rl:" + bucket + ":" + ip
				cctx, cancel := context.WithTimeout(r.Context(), 500*time.Millisecond)
				count, err := rdb.Incr(cctx, key).Result()
				if err == nil && count == 1 {
					_ = rdb.Expire(cctx, key, window).Err()
				}
				cancel()
				if err == nil && count > int64(limit) {
					w.Header().Set("Retry-After", "60")
					response.Error(w, http.StatusTooManyRequests, "Too many requests. Please try again shortly.")
					return
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

// IPBlockMiddleware enforces real-time blacklisting from seedbd.shop admin panel
func IPBlockMiddleware(db *gorm.DB, rdb *redis.Client) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip := ExtractClientIP(r)

			// Ignore localhost
			if ip == "127.0.0.1" || ip == "::1" || ip == "localhost" {
				next.ServeHTTP(w, r)
				return
			}

			nowUnix := time.Now().Unix()
			// 0. Ultra-fast in-memory TTL cache (30s) -> avoids hitting Postgres on every request!
			if cached, ok := ipBlockLocalCache.Load(ip); ok {
				if entry, ok2 := cached.(ipCacheEntry); ok2 && entry.expiresAt > nowUnix {
					if entry.blocked {
						response.Error(w, http.StatusForbidden, "Access Denied: Your IP address has been blacklisted for security violations")
						return
					}
					next.ServeHTTP(w, r)
					return
				}
			}

			// 1. Check in Redis cache (both positive "1" and negative "0" cached)
			if rdb != nil {
				ctx, cancel := context.WithTimeout(r.Context(), 500*time.Millisecond)
				val, err := rdb.Get(ctx, "blocked_ip:"+ip).Result()
				cancel()
				if err == nil {
					blocked := val == "1"
					ipBlockLocalCache.Store(ip, ipCacheEntry{blocked: blocked, expiresAt: nowUnix + 30})
					if blocked {
						response.Error(w, http.StatusForbidden, "Access Denied: Your IP address has been blacklisted for security violations")
						return
					}
					next.ServeHTTP(w, r)
					return
				}
			}

			// 2. Fallback check in PostgreSQL (only once per 60s per IP!)
			if db != nil {
				var count int64
				_ = db.WithContext(r.Context()).Table("blocked_ips").Where("ip_address = ?", ip).Count(&count).Error
				blocked := count > 0
				ipBlockLocalCache.Store(ip, ipCacheEntry{blocked: blocked, expiresAt: nowUnix + 30})
				if rdb != nil {
					ctx, cancel := context.WithTimeout(r.Context(), 500*time.Millisecond)
					if blocked {
						_ = rdb.Set(ctx, "blocked_ip:"+ip, "1", 15*time.Minute).Err()
					} else {
						_ = rdb.Set(ctx, "blocked_ip:"+ip, "0", 60*time.Second).Err()
					}
					cancel()
				}
				if blocked {
					response.Error(w, http.StatusForbidden, "Access Denied: Your IP address has been blacklisted for security violations")
					return
				}
			}

			next.ServeHTTP(w, r)
		})
	}
}
