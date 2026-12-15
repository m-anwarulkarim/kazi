package platform

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

// ── Geo Zones ───────────────────────────────────────────────────────

func isValidGlobalCoord(lat, lng float64) bool {
	return !math.IsNaN(lat) && !math.IsNaN(lng) &&
		!math.IsInf(lat, 0) && !math.IsInf(lng, 0) &&
		lat >= -90 && lat <= 90 && lng >= -180 && lng <= 180 &&
		!(lat == 0 && lng == 0)
}

func maxRadiusForZoneType(zType string) float64 {
	switch zType {
	case "micro_zone", "delivery_hex":
		return 25.0
	case "area":
		return 60.0
	case "district":
		return 150.0
	default:
		return 60.0
	}
}

func buildZonePolygonWKT(lat, lng float64) string {
	return fmt.Sprintf(
		"POLYGON((%.6f %.6f, %.6f %.6f, %.6f %.6f, %.6f %.6f, %.6f %.6f))",
		lng-0.025, lat-0.02,
		lng+0.025, lat-0.02,
		lng+0.025, lat+0.02,
		lng-0.025, lat+0.02,
		lng-0.025, lat-0.02,
	)
}

func buildCustomPolygonWKT(coords [][]float64) (string, error) {
	if len(coords) < 3 {
		return "", fmt.Errorf("polygon requires at least 3 coordinate pairs, got %d", len(coords))
	}
	var parts []string
	for _, c := range coords {
		if len(c) != 2 {
			return "", fmt.Errorf("each coordinate must be [lng, lat], got %d values", len(c))
		}
		parts = append(parts, fmt.Sprintf("%.6f %.6f", c[0], c[1]))
	}
	if coords[0][0] != coords[len(coords)-1][0] || coords[0][1] != coords[len(coords)-1][1] {
		parts = append(parts, fmt.Sprintf("%.6f %.6f", coords[0][0], coords[0][1]))
	}
	return fmt.Sprintf("POLYGON((%s))", strings.Join(parts, ", ")), nil
}

func buildCirclePolygonWKT(centerLat, centerLng, radiusKm float64) string {
	const segments = 32
	degPerKmLat := 1.0 / 111.32
	degPerKmLng := 1.0 / (111.32 * math.Cos(centerLat*math.Pi/180.0))
	var parts []string
	for i := 0; i <= segments; i++ {
		angle := float64(i) * 2.0 * math.Pi / float64(segments)
		lat := centerLat + radiusKm*degPerKmLat*math.Sin(angle)
		lng := centerLng + radiusKm*degPerKmLng*math.Cos(angle)
		parts = append(parts, fmt.Sprintf("%.6f %.6f", lng, lat))
	}
	return fmt.Sprintf("POLYGON((%s))", strings.Join(parts, ", "))
}

// defaultCountryCoords returns a country's own default_lat/default_lng (its
// map-center point, set on the /admin/countries record) — never a hardcoded
// city table. Falls back to (0, 0) only when the country row has no default
// coordinates configured yet, so a brand-new country with no zones still
// produces a valid (if unhelpful) polygon rather than failing the request.
func (h *Handler) defaultCountryCoords(ctx context.Context, countryID uuid.UUID) (float64, float64) {
	if countryID == uuid.Nil {
		return 0, 0
	}
	var row struct {
		Lat *float64 `gorm:"column:default_lat"`
		Lng *float64 `gorm:"column:default_lng"`
	}
	if err := h.db.WithContext(ctx).Raw(
		`SELECT default_lat, default_lng FROM countries WHERE id = ? AND deleted_at IS NULL`, countryID,
	).Scan(&row).Error; err != nil || row.Lat == nil || row.Lng == nil {
		return 0, 0
	}
	return *row.Lat, *row.Lng
}

// ListCities returns cities in the GeoContext-resolved active country, or
// every city (with its country_id) when the request is a super_admin
// "X-Country-ID: all" view.
func (h *Handler) ListCities(w http.ResponseWriter, r *http.Request) {
	gc := middleware.GetGeoContext(r)
	cities := make([]struct {
		ID        uuid.UUID `json:"id"`
		CountryID uuid.UUID `json:"country_id"`
		Name      string    `json:"name"`
		Slug      string    `json:"slug"`
		IsActive  bool      `json:"is_active"`
		CenterLat *float64  `json:"center_lat,omitempty"`
		CenterLng *float64  `json:"center_lng,omitempty"`
	}, 0)
	q := h.db.WithContext(r.Context()).Table("cities").
		Select("id, country_id, name, slug, is_active, center_lat, center_lng")
	if rawCid := strings.TrimSpace(r.URL.Query().Get("country_id")); rawCid != "" && !strings.EqualFold(rawCid, "all") {
		if cid, err := uuid.Parse(rawCid); err == nil && cid != uuid.Nil {
			q = q.Where("country_id = ?", cid)
		}
	} else if gc != nil && !gc.IsGlobal && gc.CountryID != uuid.Nil {
		q = q.Where("country_id = ?", gc.CountryID)
	}
	if err := q.Order("name ASC").Scan(&cities).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Cities list", cities)
}

func (h *Handler) CreateCity(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name      string   `json:"name"`
		CountryID string   `json:"country_id"`
		CenterLat *float64 `json:"center_lat"`
		CenterLng *float64 `json:"center_lng"`
		Timezone  string   `json:"timezone"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	name := strings.TrimSpace(req.Name)
	if len([]rune(name)) < 2 {
		response.Error(w, http.StatusBadRequest, "City name must be at least 2 characters")
		return
	}
	gc := middleware.GetGeoContext(r)
	var cid uuid.UUID
	if parsed, err := uuid.Parse(strings.TrimSpace(req.CountryID)); err == nil && parsed != uuid.Nil {
		cid = parsed
	} else if gc != nil && gc.CountryID != uuid.Nil {
		cid = gc.CountryID
	}
	if cid == uuid.Nil {
		response.Error(w, http.StatusBadRequest, "Select a country before adding a city")
		return
	}
	slug := strings.ToLower(strings.TrimSpace(name))
	slug = strings.ReplaceAll(slug, "'", "")
	var b strings.Builder
	prevDash := false
	for _, ch := range slug {
		if (ch >= 'a' && ch <= 'z') || (ch >= '0' && ch <= '9') {
			b.WriteRune(ch)
			prevDash = false
		} else if !prevDash && b.Len() > 0 {
			b.WriteByte('-')
			prevDash = true
		}
	}
	cleanSlug := strings.Trim(b.String(), "-")
	if cleanSlug == "" {
		cleanSlug = "city-" + uuid.NewString()[:8]
	}
	tz := strings.TrimSpace(req.Timezone)
	if tz == "" {
		tz = "UTC"
	}
	var out struct {
		ID        uuid.UUID `json:"id"`
		CountryID uuid.UUID `json:"country_id"`
		Name      string    `json:"name"`
		Slug      string    `json:"slug"`
		IsActive  bool      `json:"is_active"`
		CenterLat *float64  `json:"center_lat,omitempty"`
		CenterLng *float64  `json:"center_lng,omitempty"`
	}
	err := h.db.WithContext(r.Context()).Raw(`
		INSERT INTO cities (country_id, name, slug, timezone, is_active, center_lat, center_lng)
		VALUES (?, ?, ?, ?, true, ?, ?)
		ON CONFLICT (slug) DO UPDATE SET
			name = EXCLUDED.name,
			is_active = true,
			center_lat = COALESCE(EXCLUDED.center_lat, cities.center_lat),
			center_lng = COALESCE(EXCLUDED.center_lng, cities.center_lng)
		RETURNING id, country_id, name, slug, is_active, center_lat, center_lng
	`, cid, name, cleanSlug, tz, req.CenterLat, req.CenterLng).Scan(&out).Error
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to save city: "+err.Error())
		return
	}
	response.Success(w, http.StatusCreated, "City saved", out)
}

// ListZones returns zones scoped to the GeoContext-resolved active country
// (via each zone's own country_id, falling back to its city's country_id for
// zones created before country_id was backfilled), or every zone for a
// super_admin "X-Country-ID: all" view.
func (h *Handler) ListZones(w http.ResponseWriter, r *http.Request) {
	EnsureZoneManagementSchema(h.db)
	gc := middleware.GetGeoContext(r)
	zones := make([]struct {
		ID               uuid.UUID `json:"id"`
		CityID           uuid.UUID `json:"city_id"`
		CityName         string    `json:"city_name"`
		CountryID        uuid.UUID `json:"country_id"`
		CountryCode      string    `json:"country_code"`
		Name             string    `json:"name"`
		Type             string    `json:"type"`
		IsActive         bool      `json:"is_active"`
		StoreCount       int64     `json:"store_count"`
		DriverCount      int64     `json:"driver_count"`
		ReturnPointCount int64     `json:"return_point_count"`
		ExcludedCount    int64     `json:"excluded_count"`
		IncludedCount    int64     `json:"included_count"`
		Lat              float64   `json:"lat"`
		Lng              float64   `json:"lng"`
		AvgRadiusKm      float64   `json:"avg_radius_km"`
		BoundaryGeoJSON  string    `gorm:"column:boundary_geojson" json:"boundary_geojson"`
		CreatedAt        time.Time `json:"created_at"`
	}, 0)
	query := h.db.WithContext(r.Context()).Raw(`
		SELECT z.id, z.city_id, COALESCE(c.name, '') AS city_name,
		       COALESCE(z.country_id, c.country_id) AS country_id,
		       COALESCE(co.code, '') AS country_code,
		       z.name,
		       COALESCE(z.type, 'area') AS type, z.is_active, z.created_at,
		       (SELECT COUNT(*) FROM merchants m WHERE m.zone_id = z.id AND m.deleted_at IS NULL) AS store_count,
		       (SELECT COUNT(*) FROM drivers d WHERE (d.zone_id = z.id OR EXISTS (SELECT 1 FROM driver_zones dz WHERE dz.driver_id = d.id AND dz.zone_id = z.id)) AND d.deleted_at IS NULL) AS driver_count,
		       (SELECT COUNT(*) FROM return_points rp WHERE rp.zone_id = z.id AND rp.is_active = true) AS return_point_count,
		       (SELECT COUNT(*) FROM zone_postcode_rules zpr WHERE zpr.zone_id = z.id AND zpr.rule_type = 'exclude') AS excluded_count,
		       (SELECT COUNT(*) FROM zone_postcode_rules zpr WHERE zpr.zone_id = z.id AND zpr.rule_type = 'include') AS included_count,
		       CASE WHEN z.boundary IS NOT NULL THEN ST_Y(ST_Centroid(z.boundary::geometry)) ELSE COALESCE(co.default_lat, 0) END AS lat,
		       CASE WHEN z.boundary IS NOT NULL THEN ST_X(ST_Centroid(z.boundary::geometry)) ELSE COALESCE(co.default_lng, 0) END AS lng,
		       CASE WHEN z.boundary IS NOT NULL THEN ROUND((GREATEST(0.5, SQRT(ST_Area(z.boundary) / 3.14159265) / 1000.0))::numeric, 2)::float8 ELSE 2.0 END AS avg_radius_km,
		       CASE WHEN z.boundary IS NOT NULL THEN ST_AsGeoJSON(z.boundary::geometry) ELSE '' END AS boundary_geojson
		FROM zones z
		LEFT JOIN cities c ON c.id = z.city_id
		LEFT JOIN countries co ON co.id = COALESCE(z.country_id, c.country_id)
		WHERE (? OR COALESCE(z.country_id, c.country_id) = ?)
		ORDER BY c.name ASC, z.name ASC`,
		gc == nil || gc.IsGlobal || gc.CountryID == uuid.Nil, countryIDOrNil(gc))
	if err := query.Scan(&zones).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Zones list", zones)
}

// countryIDOrNil returns the GeoContext's resolved country ID, or uuid.Nil
// when gc is nil/global — paired with the "? OR" bypass above so a
// super_admin "all countries" view still produces a valid, typed bind param.
func countryIDOrNil(gc *middleware.GeoContext) uuid.UUID {
	if gc == nil || gc.IsGlobal {
		return uuid.Nil
	}
	return gc.CountryID
}

func (h *Handler) CreateZone(w http.ResponseWriter, r *http.Request) {
	var req struct {
		CityID       string      `json:"city_id"`
		Name         string      `json:"name"`
		Type         string      `json:"type"`
		IsActive     *bool       `json:"is_active"`
		Lat          *float64    `json:"lat"`
		Lng          *float64    `json:"lng"`
		BoundaryType     string      `json:"boundary_type"` // "rectangle" (default), "polygon", "circle"
		Coordinates      [][]float64 `json:"coordinates"`   // for polygon: [[lng,lat], ...]
		RadiusKm         *float64    `json:"radius_km"`     // for circle
		AutoAssignStores bool        `json:"auto_assign_stores"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Name) == "" {
		response.Error(w, http.StatusBadRequest, "Zone name is required")
		return
	}

	gc := middleware.GetGeoContext(r)
	activeCountryID := countryIDOrNil(gc)
	if activeCountryID == uuid.Nil && (gc == nil || !gc.IsGlobal) {
		response.Error(w, http.StatusBadRequest, "No active country resolved for this request")
		return
	}

	var cityRow struct {
		ID        uuid.UUID `gorm:"column:id"`
		Name      string    `gorm:"column:name"`
		CountryID uuid.UUID `gorm:"column:country_id"`
	}
	if parsed, err := uuid.Parse(strings.TrimSpace(req.CityID)); err == nil {
		q := h.db.WithContext(r.Context()).Raw(`SELECT id, name, country_id FROM cities WHERE id = ?`, parsed)
		_ = q.Scan(&cityRow).Error
	}
	// A city from another country is never honored, even with a valid UUID —
	// same rule GeoContextMiddleware applies to zone_id on the public side.
	if cityRow.ID != uuid.Nil && activeCountryID != uuid.Nil && cityRow.CountryID != activeCountryID {
		cityRow = struct {
			ID        uuid.UUID `gorm:"column:id"`
			Name      string    `gorm:"column:name"`
			CountryID uuid.UUID `gorm:"column:country_id"`
		}{}
	}
	if cityRow.ID == uuid.Nil {
		if activeCountryID != uuid.Nil {
			_ = h.db.WithContext(r.Context()).Raw(
				`SELECT id, name, country_id FROM cities WHERE country_id = ? ORDER BY name ASC LIMIT 1`, activeCountryID,
			).Scan(&cityRow).Error
		} else {
			_ = h.db.WithContext(r.Context()).Raw(`SELECT id, name, country_id FROM cities ORDER BY name ASC LIMIT 1`).Scan(&cityRow).Error
		}
	}
	if cityRow.ID == uuid.Nil {
		response.Error(w, http.StatusBadRequest, "No valid city found for the active country — create a city first")
		return
	}
	cityID := cityRow.ID
	cityName := cityRow.Name
	zoneCountryID := cityRow.CountryID
	if zoneCountryID == uuid.Nil {
		zoneCountryID = activeCountryID
	}

	zType := strings.TrimSpace(req.Type)
	validTypes := map[string]bool{"district": true, "area": true, "micro_zone": true, "delivery_hex": true}
	if !validTypes[zType] {
		zType = "area"
	}
	active := true
	if req.IsActive != nil {
		active = *req.IsActive
	}
	lat, lng := h.defaultCountryCoords(r.Context(), zoneCountryID)
	if req.Lat != nil && req.Lng != nil && isValidGlobalCoord(*req.Lat, *req.Lng) {
		lat, lng = *req.Lat, *req.Lng
	}
	maxRadius := maxRadiusForZoneType(zType)
	var wkt string
	switch strings.TrimSpace(req.BoundaryType) {
	case "polygon":
		if len(req.Coordinates) < 3 {
			response.Error(w, http.StatusBadRequest, "Polygon requires at least 3 coordinate pairs [[lng,lat], ...]")
			return
		}
		if req.RadiusKm != nil && *req.RadiusKm > maxRadius {
			response.Error(w, http.StatusBadRequest, fmt.Sprintf("Zone is too large (%.1f km radius). Max allowed for %s is %.0f km — zoom in and draw a smaller area.", *req.RadiusKm, zType, maxRadius))
			return
		}
		var err error
		wkt, err = buildCustomPolygonWKT(req.Coordinates)
		if err != nil {
			response.Error(w, http.StatusBadRequest, err.Error())
			return
		}
	case "circle":
		radius := 2.0
		if req.RadiusKm != nil && *req.RadiusKm > 0 {
			radius = *req.RadiusKm
		}
		if radius > maxRadius {
			response.Error(w, http.StatusBadRequest, fmt.Sprintf("Circle radius %.1f km exceeds maximum %.0f km for %s — zoom in and draw a smaller circle.", radius, maxRadius, zType))
			return
		}
		wkt = buildCirclePolygonWKT(lat, lng, radius)
	default:
		wkt = buildZonePolygonWKT(lat, lng)
	}
	name := strings.TrimSpace(req.Name)
	newID := uuid.New()
	if err := h.db.WithContext(r.Context()).Exec(
		`INSERT INTO zones (id, city_id, country_id, name, type, boundary, is_active, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ST_CollectionExtract(ST_MakeValid(ST_GeomFromText(?, 4326)), 3)::geography, ?, now(), now())`,
		newID, cityID, nullableUUID(zoneCountryID), name, zType, wkt, active,
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	var assignedStoreCount int64
	if req.AutoAssignStores {
		assignedStoreCount = h.autoAssignStoresToZone(r.Context(), newID)
	}
	h.writeAudit(r, "admin.zone.create", "zone", newID.String(), map[string]interface{}{
		"id":                   newID,
		"city_id":              cityID,
		"city_name":            cityName,
		"country_id":           zoneCountryID,
		"name":                 name,
		"type":                 zType,
		"is_active":            active,
		"lat":                  lat,
		"lng":                  lng,
		"assigned_store_count": assignedStoreCount,
	})
	response.Success(w, http.StatusCreated, "Zone created", map[string]interface{}{
		"id":                   newID,
		"city_id":              cityID,
		"city_name":            cityName,
		"country_id":           zoneCountryID,
		"name":                 name,
		"type":                 zType,
		"is_active":            active,
		"lat":                  lat,
		"lng":                  lng,
		"assigned_store_count": assignedStoreCount,
	})
}

func (h *Handler) autoAssignStoresToZone(ctx context.Context, zoneID uuid.UUID) int64 {
	res := h.db.WithContext(ctx).Exec(`
		UPDATE merchants m
		SET zone_id = z.id,
		    city_id = COALESCE(z.city_id, m.city_id),
		    updated_at = now()
		FROM zones z
		WHERE z.id = ?
		  AND z.is_active = true
		  AND z.boundary IS NOT NULL
		  AND m.deleted_at IS NULL
		  AND m.location IS NOT NULL
		  AND (z.country_id IS NULL OR m.country_id IS NULL OR m.country_id = z.country_id)
		  AND ST_Covers(z.boundary::geometry, m.location::geometry)
	`, zoneID)
	if res.Error != nil {
		return 0
	}
	return res.RowsAffected
}

// nullableUUID turns uuid.Nil into a real SQL NULL instead of writing the
// all-zero UUID into a nullable column.
func nullableUUID(id uuid.UUID) *uuid.UUID {
	if id == uuid.Nil {
		return nil
	}
	return &id
}

func (h *Handler) UpdateZone(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid zone ID")
		return
	}
	if !h.zoneBelongsToActiveCountry(r, id) {
		response.Error(w, http.StatusNotFound, "Zone not found")
		return
	}
	var req struct {
		Name         *string     `json:"name"`
		Type         *string     `json:"type"`
		CityID       *string     `json:"city_id"`
		IsActive     *bool       `json:"is_active"`
		Lat          *float64    `json:"lat"`
		Lng          *float64    `json:"lng"`
		BoundaryType     *string     `json:"boundary_type"`
		Coordinates      [][]float64 `json:"coordinates"`
		RadiusKm         *float64    `json:"radius_km"`
		AutoAssignStores bool        `json:"auto_assign_stores"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	updates := map[string]interface{}{"updated_at": time.Now().UTC()}
	auditUpdates := map[string]interface{}{}
	if req.Name != nil && strings.TrimSpace(*req.Name) != "" {
		name := strings.TrimSpace(*req.Name)
		updates["name"] = name
		auditUpdates["name"] = name
	}
	if req.Type != nil && strings.TrimSpace(*req.Type) != "" {
		zType := strings.TrimSpace(*req.Type)
		validTypes := map[string]bool{"district": true, "area": true, "micro_zone": true, "delivery_hex": true}
		if !validTypes[zType] {
			response.Error(w, http.StatusBadRequest, "Invalid zone type; must be one of district, area, micro_zone, delivery_hex")
			return
		}
		updates["type"] = zType
		auditUpdates["type"] = zType
	}
	if req.CityID != nil && strings.TrimSpace(*req.CityID) != "" {
		if parsedCityID, err := uuid.Parse(strings.TrimSpace(*req.CityID)); err == nil {
			updates["city_id"] = parsedCityID
			auditUpdates["city_id"] = parsedCityID
		}
	}
	if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
		auditUpdates["is_active"] = *req.IsActive
	}
	if req.BoundaryType != nil || len(req.Coordinates) > 0 || req.RadiusKm != nil {
		bt := ""
		if req.BoundaryType != nil {
			bt = strings.TrimSpace(*req.BoundaryType)
		}
		effType := "area"
		if req.Type != nil && strings.TrimSpace(*req.Type) != "" {
			effType = strings.TrimSpace(*req.Type)
		} else {
			_ = h.db.WithContext(r.Context()).Table("zones").Select("COALESCE(type, 'area')").Where("id = ?", id).Scan(&effType).Error
		}
		maxRadius := maxRadiusForZoneType(effType)
		switch bt {
		case "polygon":
			if len(req.Coordinates) < 3 {
				response.Error(w, http.StatusBadRequest, "Polygon requires at least 3 coordinate pairs")
				return
			}
			if req.RadiusKm != nil && *req.RadiusKm > maxRadius {
				response.Error(w, http.StatusBadRequest, fmt.Sprintf("Zone is too large (%.1f km radius). Max allowed for %s is %.0f km.", *req.RadiusKm, effType, maxRadius))
				return
			}
			wkt, wktErr := buildCustomPolygonWKT(req.Coordinates)
			if wktErr != nil {
				response.Error(w, http.StatusBadRequest, wktErr.Error())
				return
			}
			updates["boundary"] = gorm.Expr("ST_CollectionExtract(ST_MakeValid(ST_GeomFromText(?, 4326)), 3)::geography", wkt)
			auditUpdates["boundary_type"] = "polygon"
		case "circle":
			if req.Lat == nil || req.Lng == nil || !isValidGlobalCoord(*req.Lat, *req.Lng) {
				response.Error(w, http.StatusBadRequest, "Circle boundary requires valid lat and lng")
				return
			}
			radius := 2.0
			if req.RadiusKm != nil && *req.RadiusKm > 0 {
				radius = *req.RadiusKm
			}
			if radius > maxRadius {
				response.Error(w, http.StatusBadRequest, fmt.Sprintf("Circle radius %.1f km exceeds maximum %.0f km for %s.", radius, maxRadius, effType))
				return
			}
			updates["boundary"] = gorm.Expr("ST_CollectionExtract(ST_MakeValid(ST_GeomFromText(?, 4326)), 3)::geography", buildCirclePolygonWKT(*req.Lat, *req.Lng, radius))
			auditUpdates["boundary_type"] = "circle"
			auditUpdates["radius_km"] = radius
		default:
			if req.Lat != nil && req.Lng != nil && isValidGlobalCoord(*req.Lat, *req.Lng) {
				updates["boundary"] = gorm.Expr("ST_CollectionExtract(ST_MakeValid(ST_GeomFromText(?, 4326)), 3)::geography", buildZonePolygonWKT(*req.Lat, *req.Lng))
			}
		}
		if req.Lat != nil {
			auditUpdates["lat"] = *req.Lat
		}
		if req.Lng != nil {
			auditUpdates["lng"] = *req.Lng
		}
	} else if req.Lat != nil && req.Lng != nil && isValidGlobalCoord(*req.Lat, *req.Lng) {
		updates["boundary"] = gorm.Expr("ST_CollectionExtract(ST_MakeValid(ST_GeomFromText(?, 4326)), 3)::geography", buildZonePolygonWKT(*req.Lat, *req.Lng))
		auditUpdates["lat"] = *req.Lat
		auditUpdates["lng"] = *req.Lng
	}
	res := h.db.WithContext(r.Context()).Table("zones").Where("id = ?", id).Updates(updates)
	if res.Error != nil {
		response.Error(w, http.StatusInternalServerError, res.Error.Error())
		return
	}
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Zone not found")
		return
	}
	var assignedStoreCount int64
	if req.AutoAssignStores {
		assignedStoreCount = h.autoAssignStoresToZone(r.Context(), id)
		auditUpdates["assigned_store_count"] = assignedStoreCount
	}
	h.writeAudit(r, "admin.zone.update", "zone", id.String(), auditUpdates)
	response.Success(w, http.StatusOK, "Zone updated", map[string]interface{}{
		"id":                   id,
		"assigned_store_count": assignedStoreCount,
	})
}

func (h *Handler) DeleteZone(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid zone ID")
		return
	}
	if !h.zoneBelongsToActiveCountry(r, id) {
		response.Error(w, http.StatusNotFound, "Zone not found")
		return
	}
	var stores, drivers int64
	_ = h.db.WithContext(r.Context()).Raw(`SELECT COUNT(*) FROM merchants WHERE zone_id = ? AND deleted_at IS NULL`, id).Scan(&stores)
	_ = h.db.WithContext(r.Context()).Raw(`SELECT COUNT(*) FROM drivers WHERE zone_id = ? AND deleted_at IS NULL`, id).Scan(&drivers)
	if stores > 0 || drivers > 0 {
		response.Error(w, http.StatusBadRequest, fmt.Sprintf("This zone has %d stores and %d riders assigned — reassign them first", stores, drivers))
		return
	}
	res := h.db.WithContext(r.Context()).Exec(`DELETE FROM zones WHERE id = ?`, id)
	if res.Error != nil {
		response.Error(w, http.StatusBadRequest, "Cannot delete zone in use: "+res.Error.Error())
		return
	}
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Zone not found")
		return
	}
	h.writeAudit(r, "admin.zone.delete", "zone", id.String(), nil)
	response.Success(w, http.StatusOK, "Zone deleted", nil)
}

// zoneBelongsToActiveCountry guards zone mutation (update/delete) the same
// way resolveZoneAndLatLng guards zone_id on the public side: a zone from
// another country is never touched, even with a valid UUID. Always true for
// a super_admin "X-Country-ID: all" request.
func (h *Handler) zoneBelongsToActiveCountry(r *http.Request, zoneID uuid.UUID) bool {
	gc := middleware.GetGeoContext(r)
	if gc == nil || gc.IsGlobal || gc.CountryID == uuid.Nil {
		return true
	}
	var count int64
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT COUNT(*) FROM zones z
		LEFT JOIN cities c ON c.id = z.city_id
		WHERE z.id = ? AND COALESCE(z.country_id, c.country_id) = ?`,
		zoneID, gc.CountryID).Scan(&count).Error
	return count > 0
}
