// Package countrycfg IP → country detection for first-visit currency auto-select.
// No external paid service; uses a lightweight public API with short in-memory cache
// so we do not hit it on every request.
package countrycfg

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Only these three markets are currently live; everything else falls back to BD.
var supportedCountries = map[string]bool{"BD": true, "GB": true, "US": true}

type cacheEntry struct {
	country string
	expires time.Time
}

type geoIPCache struct {
	mu  sync.RWMutex
	m   map[string]cacheEntry
	ttl time.Duration
}

var geoCache = &geoIPCache{m: make(map[string]cacheEntry), ttl: 6 * time.Hour}

func (c *geoIPCache) get(ip string) (string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	e, ok := c.m[ip]
	if !ok || time.Now().After(e.expires) {
		return "", false
	}
	return e.country, true
}

func (c *geoIPCache) set(ip, country string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.m[ip] = cacheEntry{country: country, expires: time.Now().Add(c.ttl)}
	// Trim if grows unbounded
	if len(c.m) > 10000 {
		for k, v := range c.m {
			if time.Now().After(v.expires) {
				delete(c.m, k)
			}
			if len(c.m) <= 5000 {
				break
			}
		}
	}
}

// isPrivateIP returns true for loopback / RFC1918 / link-local IPs where geolocation is meaningless.
func isPrivateIP(ipStr string) bool {
	ip := net.ParseIP(ipStr)
	if ip == nil {
		return true
	}
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() {
		return true
	}
	return false
}

// resolveCountryFromIP calls ip-api.com (free, ~45 req/min per IP, no key). Fail-closed: returns ""
// on any error so the caller falls back to timezone-based guess on the client.
func resolveCountryFromIP(ctx context.Context, ip string) string {
	if isPrivateIP(ip) {
		return ""
	}
	if hit, ok := geoCache.get(ip); ok {
		return hit
	}
	// ip-api.com free tier, countryCode only, 2s timeout so we never slow the main request down.
	cctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(cctx, http.MethodGet, "http://ip-api.com/json/"+ip+"?fields=status,countryCode", nil)
	if err != nil {
		return ""
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return ""
	}
	var body struct {
		Status      string `json:"status"`
		CountryCode string `json:"countryCode"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil || body.Status != "success" {
		return ""
	}
	cc := strings.ToUpper(strings.TrimSpace(body.CountryCode))
	geoCache.set(ip, cc)
	return cc
}

// ResolveCountry returns the best-known country for the given IP, mapped to one of our supported
// markets (BD/GB/US). Unknown / private / failing IPs return "" so the client applies its fallback.
func ResolveCountry(ctx context.Context, ip string) string {
	cc := resolveCountryFromIP(ctx, ip)
	if cc == "" {
		return ""
	}
	if supportedCountries[cc] {
		return cc
	}
	// Any other country — route to BD as the default market for now.
	return "BD"
}

var ErrNotDetected = errors.New("country could not be detected")
