package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// geoContextCtxKey is the context key GeoContext is stored under.
type geoContextCtxKey string

const geoContextKey geoContextCtxKey = "geo_context"

// GeoContext is the resolved country/zone/location for one request, attached by
// GeoContextMiddleware. Every handler that lists stores, dispatches riders, or
// scopes promotions should read CountryID (and ZoneID when relevant) from this
// instead of assuming Bangladesh.
type GeoContext struct {
	CountryID   uuid.UUID
	CountryCode string
	Country     *models.Country // nil only when IsGlobal is true
	ZoneID      *uuid.UUID
	Lat         *float64
	Lng         *float64
	// IsGlobal is true only for a super_admin request carrying
	// "X-Country-ID: all" — callers that render a genuinely cross-country view
	// (not the default) should check this before applying any CountryID filter.
	IsGlobal bool
	// Source records how CountryID was resolved, for logging/debugging:
	// "header" | "jwt" | "host" | "fallback" | "global".
	Source string
}

// GetGeoContext returns the GeoContext attached by GeoContextMiddleware, or nil
// if the middleware was never mounted on this route (should not happen under
// /api/v1, but callers in shared code should still check).
func GetGeoContext(r *http.Request) *GeoContext {
	return GetGeoContextFromContext(r.Context())
}

// GetGeoContextFromContext returns the GeoContext attached to ctx, or nil.
func GetGeoContextFromContext(ctx context.Context) *GeoContext {
	gc, _ := ctx.Value(geoContextKey).(*GeoContext)
	return gc
}

// GetTimezoneFromContext returns the active country's IANA timezone name from
// GeoContext, falling back to "UTC" for global or unresolved contexts.
func GetTimezoneFromContext(ctx context.Context) string {
	gc := GetGeoContextFromContext(ctx)
	if gc != nil && !gc.IsGlobal && gc.Country != nil && gc.Country.Timezone != nil {
		if tz := strings.TrimSpace(*gc.Country.Timezone); tz != "" {
			if _, err := time.LoadLocation(tz); err == nil {
				return tz
			}
		}
	}
	return "UTC"
}

// GetLocationFromContext returns the active country's *time.Location from
// GeoContext, falling back to time.UTC.
func GetLocationFromContext(ctx context.Context) *time.Location {
	if loc, err := time.LoadLocation(GetTimezoneFromContext(ctx)); err == nil && loc != nil {
		return loc
	}
	return time.UTC
}

// GetCurrencyCodeFromContext returns the active country's ISO-4217 currency
// code from GeoContext, falling back to "USD" for global or unresolved contexts.
func GetCurrencyCodeFromContext(ctx context.Context) string {
	gc := GetGeoContextFromContext(ctx)
	if gc != nil && !gc.IsGlobal && gc.Country != nil {
		if cur := strings.ToUpper(strings.TrimSpace(gc.Country.CurrencyCode)); cur != "" {
			return cur
		}
		if cur := strings.ToUpper(strings.TrimSpace(gc.Country.Currency)); cur != "" {
			return cur
		}
	}
	return "USD"
}

// GetDefaultCoordsFromContext returns (lat, lng, ok) from the request GeoContext:
// explicit request Lat/Lng first, then the resolved country's DefaultLat/DefaultLng.
func GetDefaultCoordsFromContext(ctx context.Context) (float64, float64, bool) {
	gc, _ := ctx.Value(geoContextKey).(*GeoContext)
	if gc == nil {
		return 0, 0, false
	}
	if gc.Lat != nil && gc.Lng != nil && (*gc.Lat != 0 || *gc.Lng != 0) {
		return *gc.Lat, *gc.Lng, true
	}
	if gc.Country != nil && gc.Country.DefaultLat != nil && gc.Country.DefaultLng != nil {
		return *gc.Country.DefaultLat, *gc.Country.DefaultLng, true
	}
	return 0, 0, false
}

// GetCountryID returns the resolved country ID, or uuid.Nil when unresolved
// (including an IsGlobal admin request — check IsGlobal separately).
func GetCountryID(r *http.Request) uuid.UUID {
	if gc := GetGeoContext(r); gc != nil {
		return gc.CountryID
	}
	return uuid.Nil
}

// GetZoneID returns the resolved zone ID, or nil when unresolved.
func GetZoneID(r *http.Request) *uuid.UUID {
	if gc := GetGeoContext(r); gc != nil {
		return gc.ZoneID
	}
	return nil
}

// MustCountryID returns the resolved country ID and panics (recovered by
// chimiddleware.Recoverer into a 500) if GeoContextMiddleware never ran for
// this request — use only in code paths that are always reached through
// /api/v1, where that would indicate a real wiring bug.
func MustCountryID(r *http.Request) uuid.UUID {
	gc := GetGeoContext(r)
	if gc == nil {
		panic("middleware.MustCountryID: GeoContextMiddleware did not run for this request")
	}
	return gc.CountryID
}

// ── Country/zone directory cache ─────────────────────────────────────────────
// Every active country is cached for geoCacheTTL, in-process and (when Redis is
// available) in Redis too, so a cache miss on one API instance can still avoid
// a DB round trip. Resolving a request never blocks on a cold cache: on any
// cache/DB error we fail open to the zero country and let the caller apply its
// own fallback.

const geoCacheTTL = 5 * time.Minute
const geoRedisKey = "kazi:geo:countries:v1"

type countryDirectory struct {
	byID     map[uuid.UUID]*models.Country
	byCode   map[string]*models.Country
	byHost   map[string]*models.Country // from countries.config->>'domains'
	fallback *models.Country            // first active country ordered by code
	loadedAt time.Time
}

type geoCache struct {
	mu  sync.RWMutex
	dir *countryDirectory
}

var sharedGeoCache = &geoCache{}

func (c *geoCache) get() *countryDirectory {
	c.mu.RLock()
	dir := c.dir
	c.mu.RUnlock()
	if dir != nil && time.Since(dir.loadedAt) < geoCacheTTL {
		return dir
	}
	return nil
}

func (c *geoCache) set(dir *countryDirectory) {
	c.mu.Lock()
	c.dir = dir
	c.mu.Unlock()
}

// InvalidateGeoCache clears the in-process country/zone directory cache (and,
// when Redis is configured, the shared Redis copy) so the very next request
// reloads a fresh countries row set. Call this after any admin write to the
// countries table (create, update, or active-toggle) or to country_services —
// otherwise a change can take up to geoCacheTTL to become visible.
func InvalidateGeoCache(ctx context.Context, rdb *redis.Client) {
	sharedGeoCache.set(nil)
	if rdb != nil {
		_ = rdb.Del(ctx, geoRedisKey).Err()
	}
}

// loadCountryDirectory refreshes the in-process cache, consulting Redis first
// (shared across API instances) before falling back to Postgres.
func loadCountryDirectory(ctx context.Context, db *gorm.DB, rdb *redis.Client) *countryDirectory {
	if dir := sharedGeoCache.get(); dir != nil {
		return dir
	}

	var countries []models.Country
	fromRedis := false
	if rdb != nil {
		if raw, err := rdb.Get(ctx, geoRedisKey).Result(); err == nil {
			if jsonErr := json.Unmarshal([]byte(raw), &countries); jsonErr == nil {
				fromRedis = true
			}
		}
	}

	if !fromRedis {
		if db == nil {
			return nil
		}
		if err := db.WithContext(ctx).Where("is_active = true AND deleted_at IS NULL").Order("code").Find(&countries).Error; err != nil {
			return nil
		}
		if rdb != nil {
			if data, err := json.Marshal(countries); err == nil {
				_ = rdb.Set(ctx, geoRedisKey, data, geoCacheTTL).Err()
			}
		}
	}

	dir := &countryDirectory{
		byID:     make(map[uuid.UUID]*models.Country, len(countries)),
		byCode:   make(map[string]*models.Country, len(countries)),
		byHost:   make(map[string]*models.Country),
		loadedAt: time.Now(),
	}
	for i := range countries {
		c := &countries[i]
		dir.byID[c.ID] = c
		dir.byCode[strings.ToUpper(c.Code)] = c
		for _, host := range extractDomains(c.Config) {
			dir.byHost[strings.ToLower(host)] = c
		}
		if dir.fallback == nil {
			dir.fallback = c
		}
	}
	sharedGeoCache.set(dir)
	return dir
}

// extractDomains reads the optional `"domains": ["a.example.com", ...]` array
// out of a country's config JSONB, used for Host-header country detection.
func extractDomains(raw models.JSON) []string {
	if len(raw) == 0 {
		return nil
	}
	var cfg struct {
		Domains []string `json:"domains"`
	}
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return nil
	}
	return cfg.Domains
}

// ── Middleware ────────────────────────────────────────────────────────────────

// GeoContextMiddleware resolves a typed GeoContext for every request and
// attaches it to the request context. Mount it on the /api/v1 group, after
// OptionalAuth (or any middleware that reads the JWT and sets UserIDKey), so
// step 2 below can see an authenticated user's own country when no explicit
// header is sent. It never rejects a request — every failure path falls
// through to the next resolution step, ending in the DB's default active
// country, so a cold cache or a guest with no headers still gets a usable
// context.
func GeoContextMiddleware(db *gorm.DB, rdb *redis.Client) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			dir := loadCountryDirectory(ctx, db, rdb)

			gc := &GeoContext{}

			// super_admin global view: "X-Country-ID: all" skips country resolution
			// entirely. Only honored for super_admin; anyone else sending it is
			// resolved normally, as if the header were absent.
			if strings.EqualFold(strings.TrimSpace(r.Header.Get("X-Country-ID")), "all") && GetUserRole(r) == "super_admin" {
				gc.IsGlobal = true
				gc.Source = "global"
			} else if dir != nil {
				resolveCountry(r, dir, db, gc)
			}

			if !gc.IsGlobal {
				resolveZoneAndLatLng(r, db, gc)
			}

			ctx = context.WithValue(ctx, geoContextKey, gc)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// resolveCountry fills in gc.CountryID/CountryCode/Country/Source using the
// priority order: X-Country-ID / X-Country-Code header, then the
// authenticated user's own users.country_id, then the request Host, then the
// DB's default active country.
func resolveCountry(r *http.Request, dir *countryDirectory, db *gorm.DB, gc *GeoContext) {
	// 1. Explicit header.
	if idRaw := strings.TrimSpace(r.Header.Get("X-Country-ID")); idRaw != "" {
		if id, err := uuid.Parse(idRaw); err == nil {
			if c, ok := dir.byID[id]; ok {
				setCountry(gc, c, "header")
				return
			}
		}
	}
	if codeRaw := strings.TrimSpace(r.Header.Get("X-Country-Code")); codeRaw != "" {
		if c, ok := dir.byCode[strings.ToUpper(codeRaw)]; ok {
			setCountry(gc, c, "header")
			return
		}
	}

	// 2. Authenticated user's own country (requires OptionalAuth/RequireAuth to
	// have already run and populated UserIDKey).
	if uid := GetUserID(r); uid != uuid.Nil && db != nil {
		var row struct {
			CountryID *uuid.UUID
		}
		if err := db.WithContext(r.Context()).Table("users").
			Select("country_id").Where("id = ?", uid).Take(&row).Error; err == nil && row.CountryID != nil {
			if c, ok := dir.byID[*row.CountryID]; ok {
				setCountry(gc, c, "jwt")
				return
			}
		}
	}

	// 3. Host-domain mapping (countries.config->>'domains').
	host := strings.ToLower(strings.TrimSpace(r.Host))
	if h, _, found := strings.Cut(host, ":"); found {
		host = h // strip a port, e.g. "bd.kazi.app:8080"
	}
	if c, ok := dir.byHost[host]; ok {
		setCountry(gc, c, "host")
		return
	}

	// 4. Fallback: the primary active country. Never hardcode "BD" here.
	if dir.fallback != nil {
		setCountry(gc, dir.fallback, "fallback")
	}
}

func setCountry(gc *GeoContext, c *models.Country, source string) {
	gc.CountryID = c.ID
	gc.CountryCode = c.Code
	gc.Country = c
	gc.Source = source
}

// resolveZoneAndLatLng fills in gc.ZoneID/Lat/Lng from an explicit zone/lat/lng
// header or query param, or by a PostGIS point-in-polygon lookup when only
// lat/lng are given. Falls back to the country's own default_lat/default_lng
// when nothing is provided — never a hardcoded Dhaka coordinate.
func resolveZoneAndLatLng(r *http.Request, db *gorm.DB, gc *GeoContext) {
	q := r.URL.Query()

	zoneRaw := firstNonEmpty(r.Header.Get("X-Zone-ID"), q.Get("zone_id"))
	latRaw := firstNonEmpty(r.Header.Get("X-Lat"), q.Get("lat"))
	lngRaw := firstNonEmpty(r.Header.Get("X-Lng"), q.Get("lng"))

	if latRaw != "" && lngRaw != "" {
		if lat, err := strconv.ParseFloat(latRaw, 64); err == nil {
			if lng, err := strconv.ParseFloat(lngRaw, 64); err == nil {
				gc.Lat, gc.Lng = &lat, &lng
			}
		}
	}

	if zoneRaw != "" {
		if zid, err := uuid.Parse(zoneRaw); err == nil && db != nil {
			var zone models.Zone
			// A zone from another country is never honored, even if its UUID is valid.
			if err := db.WithContext(r.Context()).
				Where("id = ? AND country_id = ?", zid, gc.CountryID).
				Take(&zone).Error; err == nil {
				gc.ZoneID = &zone.ID
				return
			}
		}
	}

	if gc.ZoneID == nil && gc.Lat != nil && gc.Lng != nil && db != nil && gc.CountryID != uuid.Nil {
		var zone struct{ ID uuid.UUID }
		err := db.WithContext(r.Context()).Raw(`
			SELECT id FROM zones
			WHERE country_id = ? AND is_active = true
			  AND ST_Contains(boundary::geometry, ST_SetSRID(ST_MakePoint(?, ?), 4326))
			ORDER BY id LIMIT 1`, gc.CountryID, *gc.Lng, *gc.Lat).Scan(&zone).Error
		if err == nil && zone.ID != uuid.Nil {
			gc.ZoneID = &zone.ID
		}
	}

	// No lat/lng supplied at all: expose the country's own default map center
	// (never a hardcoded Dhaka coordinate) so clients can still center a map.
	if gc.Lat == nil && gc.Lng == nil && gc.Country != nil {
		gc.Lat, gc.Lng = gc.Country.DefaultLat, gc.Country.DefaultLng
	}
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
