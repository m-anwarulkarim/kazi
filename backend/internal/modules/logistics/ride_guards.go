package logistics

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
)

// rideError is a user-facing bilingual error that carries its HTTP status.
type rideError struct {
	status int
	msg    string
}

func (e *rideError) Error() string { return e.msg }

func newRideError(status int, bn, en string) *rideError {
	return &rideError{status: status, msg: bn + " | " + en}
}

// statusFromError returns the HTTP status carried by a rideError, or def.
func statusFromError(err error, def int) int {
	var re *rideError
	if errors.As(err, &re) {
		return re.status
	}
	return def
}

// isUniqueViolation reports a Postgres unique_violation (SQLSTATE 23505).
func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	m := err.Error()
	return strings.Contains(m, "SQLSTATE 23505") || strings.Contains(m, "duplicate key value")
}

// checkDriverEligibility rejects drivers who may not take jobs right now.
func checkDriverEligibility(drv *models.Driver) error {
	switch {
	case drv == nil:
		return newRideError(http.StatusNotFound, "ড্রাইভার প্রোফাইল পাওয়া যায়নি", "Driver profile not found")
	case drv.Status == models.DriverStatusSuspended:
		return newRideError(http.StatusForbidden, "আপনার অ্যাকাউন্ট সাসপেন্ড করা হয়েছে", "Your account is suspended")
	case !drv.IsVerified:
		return newRideError(http.StatusForbidden, "আপনার অ্যাকাউন্ট এখনও অনুমোদিত হয়নি", "Your driver account is not approved yet")
	case drv.Status == models.DriverStatusOffline:
		return newRideError(http.StatusForbidden, "কাজ নিতে আগে অনলাইনে আসুন", "Go online first to accept jobs")
	}
	return nil
}

func (s *logisticsService) driverHasActiveRide(ctx context.Context, driverID uuid.UUID) bool {
	if s.db == nil {
		return false
	}
	var exists bool
	if err := s.db.WithContext(ctx).Raw(
		`SELECT EXISTS(SELECT 1 FROM ride_trips WHERE driver_id = ? AND status NOT IN ('completed','cancelled'))`,
		driverID).Scan(&exists).Error; err != nil {
		return false
	}
	return exists
}

// driverIsCarryingDelivery is true only while a delivery is physically in progress
// (picked up / on the way), so stale unfinished orders never lock a driver out.
func (s *logisticsService) driverIsCarryingDelivery(ctx context.Context, driverID uuid.UUID) bool {
	if s.db == nil {
		return false
	}
	var exists bool
	if err := s.db.WithContext(ctx).Raw(
		`SELECT EXISTS(SELECT 1 FROM orders WHERE driver_id = ? AND status IN ('picked_up','on_the_way') AND updated_at > now() - interval '12 hours')`,
		driverID).Scan(&exists).Error; err != nil {
		return false
	}
	return exists
}

// ── Short-TTL cache for global pricing/surge lookups (not location- or user-specific) ──

type ttlEntry struct {
	val     interface{}
	expires time.Time
}

type ttlCache struct {
	mu  sync.Mutex
	ttl time.Duration
	m   map[string]ttlEntry
}

func newTTLCache(ttl time.Duration) *ttlCache {
	return &ttlCache{ttl: ttl, m: make(map[string]ttlEntry)}
}

// get returns the cached value for key or computes it once (concurrent callers wait
// on the lock instead of stampeding the database).
func (c *ttlCache) get(key string, load func() (interface{}, bool)) interface{} {
	c.mu.Lock()
	defer c.mu.Unlock()
	if e, ok := c.m[key]; ok && time.Now().Before(e.expires) {
		return e.val
	}
	v, cacheable := load()
	if cacheable {
		c.m[key] = ttlEntry{val: v, expires: time.Now().Add(c.ttl)}
	}
	return v
}

var rideConfigCache = newTTLCache(15 * time.Second)

type ridePricingCfg struct {
	BaseFare  int64
	PerKmRate int64
	MinFare   int64
}

func (s *logisticsService) ridePricing(vehicleType string) (ridePricingCfg, bool) {
	if s.db == nil {
		return ridePricingCfg{}, false
	}
	type result struct {
		cfg ridePricingCfg
		ok  bool
	}
	r := rideConfigCache.get("pricing:"+vehicleType, func() (interface{}, bool) {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		var cfg ridePricingCfg
		cfgType := "ride_" + vehicleType
		err := s.db.WithContext(ctx).Raw(`
			SELECT base_fare, per_km_rate, min_fare
			FROM pricing_configs
			WHERE (config_type = ? OR config_type = ?) AND is_active = true
			ORDER BY CASE WHEN config_type = ? THEN 0 ELSE 1 END, created_at DESC
			LIMIT 1
		`, cfgType, "ride", cfgType).Scan(&cfg).Error
		return result{cfg: cfg, ok: err == nil && cfg.BaseFare > 0}, err == nil
	}).(result)
	return r.cfg, r.ok
}

// liveSurgeMultiplier returns the highest active surge (1.0 when none).
func (s *logisticsService) liveSurgeMultiplier() float64 {
	if s.db == nil {
		return 1.0
	}
	return rideConfigCache.get("surge", func() (interface{}, bool) {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		var v float64
		err := s.db.WithContext(ctx).Raw(`
			SELECT COALESCE(MAX(COALESCE(surge_multiplier, multiplier)::float8), 1.0)
			FROM surge_zones
			WHERE is_active = true
			  AND (starts_at IS NULL OR starts_at <= now())
			  AND (ends_at IS NULL OR ends_at >= now())`).Scan(&v).Error
		if err != nil || v < 1.0 {
			v = 1.0
		}
		return v, err == nil
	}).(float64)
}

func (s *logisticsService) peakMultiplier() float64 {
	if s.db == nil {
		return 1.0
	}
	return rideConfigCache.get("peak", func() (interface{}, bool) {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		var v float64
		err := s.db.WithContext(ctx).Raw(`
			SELECT COALESCE(MAX(peak_multiplier::float8), 1.0)
			FROM pricing_configs
			WHERE config_type LIKE 'ride%' AND is_active = true`).Scan(&v).Error
		if err != nil || v < 1.0 {
			v = 1.0
		}
		return v, err == nil
	}).(float64)
}
