// handler_geo_resolve.go implements the Customer Panel's Location-First resolution
// endpoint (GET /geo/resolve) and the public Vertical/Service tree (GET /services/tree)
// used by the Home screen. Both are public, geo-header-aware (via GeoContextMiddleware)
// routes: no auth required, but every result is scoped to the caller's own
// country/coordinates so a customer never sees another market's stores or verticals.
package countrycfg

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

// ── GET /geo/resolve?lat=...&lng=... ────────────────────────────────────────

type geoResolveZoneOut struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	CityID   string  `json:"city_id"`
	RadiusKm float64 `json:"radius_km"`
}

type geoResolveOut struct {
	Serviceable      bool                      `json:"serviceable"`
	Country          *countryOut               `json:"country,omitempty"`
	Zone             *geoResolveZoneOut        `json:"zone,omitempty"`
	EnabledVerticals []verticalWithServicesOut `json:"enabled_verticals,omitempty"`
}

// GetGeoResolve looks up the active zone containing (lat, lng) -- or, failing that,
// the nearest active zone whose own radius_km still reaches the point -- and reports
// whether the coordinate is serviceable at all. A customer location that matches no
// zone gets `serviceable: false` and nothing else: callers must never fall back to
// showing another country's stores just because *a* country row exists somewhere.
func (h *Handler) GetGeoResolve(w http.ResponseWriter, r *http.Request) {
	lat, errLat := strconv.ParseFloat(r.URL.Query().Get("lat"), 64)
	lng, errLng := strconv.ParseFloat(r.URL.Query().Get("lng"), 64)
	if errLat != nil || errLng != nil || (lat == 0 && lng == 0) {
		response.Error(w, http.StatusBadRequest, "lat and lng query params are required")
		return
	}

	type zoneRow struct {
		ID        string   `gorm:"column:id"`
		Name      string   `gorm:"column:name"`
		CityID    string   `gorm:"column:city_id"`
		RadiusKm  *float64 `gorm:"column:radius_km"`
		CountryID *string  `gorm:"column:country_id"`
	}
	var zone zoneRow

	// 1. Exact match: the point falls inside the zone's own drawn boundary.
	err := h.db.WithContext(r.Context()).Raw(`
		SELECT z.id, z.name, z.city_id, z.radius_km, z.country_id
		FROM zones z
		WHERE z.is_active = true
		  AND ST_Contains(z.boundary::geometry, ST_SetSRID(ST_MakePoint(?, ?), 4326))
		LIMIT 1`, lng, lat).Scan(&zone).Error
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "could not resolve location")
		return
	}

	// 2. Fallback: nearest active zone whose own service radius still reaches the point
	// (covers zones defined by a center + radius rather than a full drawn polygon).
	if zone.ID == "" {
		err = h.db.WithContext(r.Context()).Raw(`
			SELECT z.id, z.name, z.city_id, z.radius_km, z.country_id
			FROM zones z
			WHERE z.is_active = true
			  AND z.radius_km IS NOT NULL
			  AND z.center_lat IS NOT NULL AND z.center_lng IS NOT NULL
			  AND ST_DWithin(
			        ST_SetSRID(ST_MakePoint(z.center_lng, z.center_lat), 4326)::geography,
			        ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography,
			        z.radius_km * 1000
			      )
			ORDER BY ST_Distance(
			        ST_SetSRID(ST_MakePoint(z.center_lng, z.center_lat), 4326)::geography,
			        ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography
			      ) ASC
			LIMIT 1`, lng, lat, lng, lat).Scan(&zone).Error
		if err != nil {
			response.Error(w, http.StatusInternalServerError, "could not resolve location")
			return
		}
	}

	if zone.ID == "" || zone.CountryID == nil || *zone.CountryID == "" {
		response.Success(w, http.StatusOK, "Not serviceable", geoResolveOut{Serviceable: false})
		return
	}

	country, err := loadCountryByID(r.Context(), h.db, *zone.CountryID)
	if err != nil || country == nil {
		response.Success(w, http.StatusOK, "Not serviceable", geoResolveOut{Serviceable: false})
		return
	}

	countryUUID, err := uuid.Parse(*zone.CountryID)
	if err != nil {
		response.Success(w, http.StatusOK, "Not serviceable", geoResolveOut{Serviceable: false})
		return
	}
	zoneUUID, err := uuid.Parse(zone.ID)
	var zoneIDPtr *uuid.UUID
	if err == nil {
		zoneIDPtr = &zoneUUID
	}
	verticals, _ := loadEnabledVerticalsForCountry(r.Context(), h.db, &countryUUID, zoneIDPtr)

	radiusKm := 0.0
	if zone.RadiusKm != nil {
		radiusKm = *zone.RadiusKm
	}
	response.Success(w, http.StatusOK, "Resolved", geoResolveOut{
		Serviceable: true,
		Country:     country,
		Zone: &geoResolveZoneOut{
			ID: zone.ID, Name: zone.Name, CityID: zone.CityID, RadiusKm: radiusKm,
		},
		EnabledVerticals: verticals,
	})
}

// loadCountryByID is a single-row variant of ListCountries' query, used so geo/resolve
// doesn't have to re-fetch the whole active country list just to find one row.
func loadCountryByID(ctx context.Context, db *gorm.DB, countryID string) (*countryOut, error) {
	var c struct {
		ID             string   `gorm:"column:id"`
		Code           string   `gorm:"column:code"`
		Name           string   `gorm:"column:name"`
		Currency       string   `gorm:"column:currency"`
		CurrencyCode     string   `gorm:"column:currency_code"`
		CurrencySymbol   string   `gorm:"column:currency_symbol"`
		CurrencyDecimals int      `gorm:"column:currency_decimals"`
		PhoneCode        string   `gorm:"column:phone_code"`
		DistanceUnit   string   `gorm:"column:distance_unit"`
		TaxRules       string   `gorm:"column:tax_rules"`
		DefaultLat     *float64 `gorm:"column:default_lat"`
		DefaultLng     *float64 `gorm:"column:default_lng"`
		DefaultLocale  string   `gorm:"column:default_locale"`
		Timezone       string   `gorm:"column:timezone"`
		Config         string   `gorm:"column:config"`
	}
	err := db.WithContext(ctx).Raw(`
		SELECT id, code, name, currency,
		       COALESCE(currency_code, currency) AS currency_code,
		       COALESCE(currency_symbol, '') AS currency_symbol,
		       COALESCE(currency_decimals, 2) AS currency_decimals,
		       COALESCE(phone_code, '') AS phone_code,
		       COALESCE(distance_unit, 'km') AS distance_unit,
		       COALESCE(tax_rules, '{}'::jsonb)::text AS tax_rules,
		       default_lat, default_lng,
		       COALESCE(default_locale,'en') AS default_locale,
		       COALESCE(timezone,'UTC') AS timezone, COALESCE(config,'{}'::jsonb)::text AS config
		FROM countries WHERE id = ? AND is_active = true AND deleted_at IS NULL LIMIT 1`, countryID).Scan(&c).Error
	if err != nil {
		return nil, err
	}
	if c.ID == "" {
		return nil, nil
	}
	return &countryOut{
		ID: c.ID, Code: c.Code, Name: c.Name, Currency: c.Currency,
		CurrencyCode: c.CurrencyCode, CurrencySymbol: c.CurrencySymbol, CurrencyDecimals: c.CurrencyDecimals,
		PhoneCode: c.PhoneCode, DistanceUnit: c.DistanceUnit,
		TaxRules: json.RawMessage(c.TaxRules), DefaultLat: c.DefaultLat, DefaultLng: c.DefaultLng,
		DefaultLocale: c.DefaultLocale, Timezone: c.Timezone, Config: json.RawMessage(c.Config),
	}, nil
}

// ── GET /services/tree ──────────────────────────────────────────────────────

type serviceLeafOut struct {
	ID        string          `json:"id"`
	Slug      string          `json:"slug"`
	Name      string          `json:"name"`
	NameBn    *string         `json:"name_bn,omitempty"`
	Icon      *string         `json:"icon,omitempty"`
	SortOrder int             `json:"sort_order"`
	Config    json.RawMessage `json:"config,omitempty"`
}

type verticalWithServicesOut struct {
	ID        string           `json:"id"`
	Slug      string           `json:"slug"`
	Name      string           `json:"name"`
	NameBn    *string          `json:"name_bn,omitempty"`
	Icon      *string          `json:"icon,omitempty"`
	SortOrder int              `json:"sort_order"`
	Services  []serviceLeafOut `json:"services"`
}

// loadEnabledVerticalsForCountry is the public, customer-facing counterpart to the
// admin Verticals-Tree query: unlike the admin version (which lists every service,
// enabled or not, so staff can toggle them), this ONLY returns verticals/services
// that are actually active and enabled for the given country -- never a disabled or
// not-yet-launched service -- and omits any vertical left with zero enabled services.
// Falls back to every globally-active vertical/service when countryID is nil (first
// paint before geo headers exist), matching the same bootstrap fallback used
// elsewhere (e.g. admin's GetVerticalsTree).
func loadEnabledVerticalsForCountry(ctx context.Context, db *gorm.DB, countryID *uuid.UUID, zoneID *uuid.UUID) ([]verticalWithServicesOut, error) {
	var verticals []struct {
		ID        string  `gorm:"column:id"`
		Slug      string  `gorm:"column:slug"`
		Name      string  `gorm:"column:name"`
		NameBn    *string `gorm:"column:name_bn"`
		Icon      *string `gorm:"column:icon"`
		SortOrder int     `gorm:"column:sort_order"`
	}
	if err := db.WithContext(ctx).Raw(`
		SELECT id, slug, name, name_bn, icon, sort_order
		FROM verticals WHERE is_active = true AND deleted_at IS NULL AND status = 'active' ORDER BY sort_order, name`).Scan(&verticals).Error; err != nil {
		return nil, err
	}

	var services []struct {
		ID         string          `gorm:"column:id"`
		VerticalID string          `gorm:"column:vertical_id"`
		Slug       string          `gorm:"column:slug"`
		Name       string          `gorm:"column:name"`
		NameBn     *string         `gorm:"column:name_bn"`
		Icon       *string         `gorm:"column:icon"`
		SortOrder  int             `gorm:"column:sort_order"`
		Config     json.RawMessage `gorm:"column:config"`
	}
	if countryID != nil {
		if zoneID != nil {
			if err := db.WithContext(ctx).Raw(`
				SELECT s.id, s.vertical_id, s.slug, s.name, s.name_bn, s.icon,
				       COALESCE(cs.sort_order, s.sort_order) AS sort_order,
				       COALESCE(cs.config, '{}'::jsonb) AS config
				FROM services s
				JOIN country_services cs ON cs.service_id = s.id AND cs.country_id = ? AND cs.deleted_at IS NULL AND cs.status = 'active'
				LEFT JOIN zone_services zs ON zs.service_id = s.id AND zs.zone_id = ? AND zs.deleted_at IS NULL
				WHERE s.is_active = true AND s.deleted_at IS NULL AND s.status = 'active' AND cs.is_active = true
				  AND COALESCE(zs.status, 'active') = 'active' AND COALESCE(zs.is_active, true) = true
				ORDER BY COALESCE(cs.sort_order, s.sort_order), s.name`, *countryID, *zoneID).Scan(&services).Error; err != nil {
				return nil, err
			}
		} else {
			if err := db.WithContext(ctx).Raw(`
				SELECT s.id, s.vertical_id, s.slug, s.name, s.name_bn, s.icon,
				       COALESCE(cs.sort_order, s.sort_order) AS sort_order,
				       COALESCE(cs.config, '{}'::jsonb) AS config
				FROM services s
				JOIN country_services cs ON cs.service_id = s.id AND cs.country_id = ? AND cs.deleted_at IS NULL AND cs.status = 'active'
				WHERE s.is_active = true AND s.deleted_at IS NULL AND s.status = 'active' AND cs.is_active = true
				ORDER BY COALESCE(cs.sort_order, s.sort_order), s.name`, *countryID).Scan(&services).Error; err != nil {
				return nil, err
			}
		}
	} else {
		if err := db.WithContext(ctx).Raw(`
			SELECT id, vertical_id, slug, name, name_bn, icon, sort_order, COALESCE(config,'{}'::jsonb) AS config
			FROM services WHERE is_active = true AND deleted_at IS NULL AND status = 'active' ORDER BY sort_order, name`).Scan(&services).Error; err != nil {
			return nil, err
		}
	}

	byVertical := make(map[string][]serviceLeafOut, len(verticals))
	for _, s := range services {
		byVertical[s.VerticalID] = append(byVertical[s.VerticalID], serviceLeafOut{
			ID: s.ID, Slug: s.Slug, Name: s.Name, NameBn: s.NameBn, Icon: s.Icon,
			SortOrder: s.SortOrder, Config: s.Config,
		})
	}

	out := make([]verticalWithServicesOut, 0, len(verticals))
	for _, v := range verticals {
		svcs := byVertical[v.ID]
		if len(svcs) == 0 {
			// No enabled services in this country (or no services at all) -- omit the
			// vertical entirely rather than showing an empty category to the customer.
			continue
		}
		out = append(out, verticalWithServicesOut{
			ID: v.ID, Slug: v.Slug, Name: v.Name, NameBn: v.NameBn, Icon: v.Icon,
			SortOrder: v.SortOrder, Services: svcs,
		})
	}
	return out, nil
}

// GetServicesTree is the public route handler for GET /services/tree.
func (h *Handler) GetServicesTree(w http.ResponseWriter, r *http.Request) {
	gc := middleware.GetGeoContext(r)
	var countryID *uuid.UUID
	var zoneID *uuid.UUID
	if gc != nil && !gc.IsGlobal && gc.CountryID != uuid.Nil {
		countryID = &gc.CountryID
	}
	if gc != nil {
		zoneID = gc.ZoneID
	}

	out, err := loadEnabledVerticalsForCountry(r.Context(), h.db, countryID, zoneID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "could not load services")
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=60")
	response.Success(w, http.StatusOK, "Services tree", out)
}
