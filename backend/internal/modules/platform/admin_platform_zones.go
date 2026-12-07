package platform

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

// ── Geo Zones ───────────────────────────────────────────────────────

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

func defaultCityCoords(cityName string) (float64, float64) {
	switch strings.ToLower(strings.TrimSpace(cityName)) {
	case "dhaka":
		return 23.7808, 90.4000
	case "nilphamari":
		return 25.9318, 88.8560
	case "rangpur":
		return 25.7439, 89.2752
	case "chattogram", "chittagong":
		return 22.3569, 91.7832
	case "sylhet":
		return 24.8949, 91.8687
	case "rajshahi":
		return 24.3745, 88.6042
	case "khulna":
		return 22.8456, 89.5403
	default:
		return 23.7808, 90.4000
	}
}

func (h *Handler) ListCities(w http.ResponseWriter, r *http.Request) {
	cities := make([]struct {
		ID       uuid.UUID `json:"id"`
		Name     string    `json:"name"`
		Slug     string    `json:"slug"`
		IsActive bool      `json:"is_active"`
	}, 0)
	if err := h.db.WithContext(r.Context()).Raw(
		`SELECT id, name, slug, is_active FROM cities ORDER BY name ASC`,
	).Scan(&cities).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Cities list", cities)
}

func (h *Handler) ListZones(w http.ResponseWriter, r *http.Request) {
	EnsureZoneManagementSchema(h.db)
	zones := make([]struct {
		ID               uuid.UUID `json:"id"`
		CityID           uuid.UUID `json:"city_id"`
		CityName         string    `json:"city_name"`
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
		BoundaryGeoJSON  string    `json:"boundary_geojson"`
		CreatedAt        time.Time `json:"created_at"`
	}, 0)
	err := h.db.WithContext(r.Context()).Raw(`
		SELECT z.id, z.city_id, COALESCE(c.name, 'Dhaka') AS city_name, z.name,
		       COALESCE(z.type, 'area') AS type, z.is_active, z.created_at,
		       (SELECT COUNT(*) FROM merchants m WHERE m.zone_id = z.id AND m.deleted_at IS NULL) AS store_count,
		       (SELECT COUNT(*) FROM drivers d WHERE d.zone_id = z.id AND d.deleted_at IS NULL) AS driver_count,
		       (SELECT COUNT(*) FROM return_points rp WHERE rp.zone_id = z.id AND rp.is_active = true) AS return_point_count,
		       (SELECT COUNT(*) FROM zone_postcode_rules zpr WHERE zpr.zone_id = z.id AND zpr.rule_type = 'exclude') AS excluded_count,
		       (SELECT COUNT(*) FROM zone_postcode_rules zpr WHERE zpr.zone_id = z.id AND zpr.rule_type = 'include') AS included_count,
		       CASE WHEN z.boundary IS NOT NULL THEN ST_Y(ST_Centroid(z.boundary::geometry)) ELSE 23.7808 END AS lat,
		       CASE WHEN z.boundary IS NOT NULL THEN ST_X(ST_Centroid(z.boundary::geometry)) ELSE 90.4000 END AS lng,
		       CASE WHEN z.boundary IS NOT NULL THEN ROUND((GREATEST(0.5, SQRT(ST_Area(z.boundary) / 3.14159265) / 1000.0))::numeric, 2)::float8 ELSE 2.0 END AS avg_radius_km,
		       CASE WHEN z.boundary IS NOT NULL THEN ST_AsGeoJSON(z.boundary::geometry) ELSE '' END AS boundary_geojson
		FROM zones z
		LEFT JOIN cities c ON c.id = z.city_id
		ORDER BY c.name ASC, z.name ASC`).Scan(&zones).Error
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Zones list", zones)
}

func (h *Handler) CreateZone(w http.ResponseWriter, r *http.Request) {
	var req struct {
		CityID       string      `json:"city_id"`
		Name         string      `json:"name"`
		Type         string      `json:"type"`
		IsActive     *bool       `json:"is_active"`
		Lat          *float64    `json:"lat"`
		Lng          *float64    `json:"lng"`
		BoundaryType string      `json:"boundary_type"` // "rectangle" (default), "polygon", "circle"
		Coordinates  [][]float64 `json:"coordinates"`   // for polygon: [[lng,lat], ...]
		RadiusKm     *float64    `json:"radius_km"`     // for circle
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Name) == "" {
		response.Error(w, http.StatusBadRequest, "Zone name is required")
		return
	}
	var cityRow struct {
		ID   uuid.UUID `gorm:"column:id"`
		Name string    `gorm:"column:name"`
	}
	if parsed, err := uuid.Parse(strings.TrimSpace(req.CityID)); err == nil {
		_ = h.db.WithContext(r.Context()).Raw(`SELECT id, name FROM cities WHERE id = ?`, parsed).Scan(&cityRow).Error
	}
	if cityRow.ID == uuid.Nil {
		_ = h.db.WithContext(r.Context()).Raw(`SELECT id, name FROM cities ORDER BY name ASC LIMIT 1`).Scan(&cityRow).Error
	}
	if cityRow.ID == uuid.Nil {
		response.Error(w, http.StatusBadRequest, "No valid city found")
		return
	}
	cityID := cityRow.ID
	cityName := cityRow.Name

	zType := strings.TrimSpace(req.Type)
	validTypes := map[string]bool{"district": true, "area": true, "micro_zone": true, "delivery_hex": true}
	if !validTypes[zType] {
		zType = "area"
	}
	active := true
	if req.IsActive != nil {
		active = *req.IsActive
	}
	lat, lng := defaultCityCoords(cityName)
	if req.Lat != nil && req.Lng != nil && isValidBangladeshCoord(*req.Lat, *req.Lng) {
		lat, lng = *req.Lat, *req.Lng
	}
	var wkt string
	switch strings.TrimSpace(req.BoundaryType) {
	case "polygon":
		if len(req.Coordinates) < 3 {
			response.Error(w, http.StatusBadRequest, "Polygon requires at least 3 coordinate pairs [[lng,lat], ...]")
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
		wkt = buildCirclePolygonWKT(lat, lng, radius)
	default:
		wkt = buildZonePolygonWKT(lat, lng)
	}
	name := strings.TrimSpace(req.Name)
	newID := uuid.New()
	if err := h.db.WithContext(r.Context()).Exec(
		`INSERT INTO zones (id, city_id, name, type, boundary, is_active, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ST_CollectionExtract(ST_MakeValid(ST_GeomFromText(?, 4326)), 3)::geography, ?, now(), now())`,
		newID, cityID, name, zType, wkt, active,
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	h.writeAudit(r, "admin.zone.create", "zone", newID.String(), map[string]interface{}{
		"id":        newID,
		"city_id":   cityID,
		"city_name": cityName,
		"name":      name,
		"type":      zType,
		"is_active": active,
		"lat":       lat,
		"lng":       lng,
	})
	response.Success(w, http.StatusCreated, "Zone created", map[string]interface{}{
		"id":        newID,
		"city_id":   cityID,
		"city_name": cityName,
		"name":      name,
		"type":      zType,
		"is_active": active,
		"lat":       lat,
		"lng":       lng,
	})
}

func (h *Handler) UpdateZone(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid zone ID")
		return
	}
	var req struct {
		Name         *string     `json:"name"`
		Type         *string     `json:"type"`
		CityID       *string     `json:"city_id"`
		IsActive     *bool       `json:"is_active"`
		Lat          *float64    `json:"lat"`
		Lng          *float64    `json:"lng"`
		BoundaryType *string     `json:"boundary_type"`
		Coordinates  [][]float64 `json:"coordinates"`
		RadiusKm     *float64    `json:"radius_km"`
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
		switch bt {
		case "polygon":
			if len(req.Coordinates) < 3 {
				response.Error(w, http.StatusBadRequest, "Polygon requires at least 3 coordinate pairs")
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
			if req.Lat == nil || req.Lng == nil {
				response.Error(w, http.StatusBadRequest, "Circle boundary requires lat and lng")
				return
			}
			radius := 2.0
			if req.RadiusKm != nil && *req.RadiusKm > 0 {
				radius = *req.RadiusKm
			}
			updates["boundary"] = gorm.Expr("ST_GeogFromText(?)", buildCirclePolygonWKT(*req.Lat, *req.Lng, radius))
			auditUpdates["boundary_type"] = "circle"
			auditUpdates["radius_km"] = radius
		default:
			if req.Lat != nil && req.Lng != nil && isValidBangladeshCoord(*req.Lat, *req.Lng) {
				updates["boundary"] = gorm.Expr("ST_GeogFromText(?)", buildZonePolygonWKT(*req.Lat, *req.Lng))
			}
		}
		if req.Lat != nil {
			auditUpdates["lat"] = *req.Lat
		}
		if req.Lng != nil {
			auditUpdates["lng"] = *req.Lng
		}
	} else if req.Lat != nil && req.Lng != nil && isValidBangladeshCoord(*req.Lat, *req.Lng) {
		updates["boundary"] = gorm.Expr("ST_GeogFromText(?)", buildZonePolygonWKT(*req.Lat, *req.Lng))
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
	h.writeAudit(r, "admin.zone.update", "zone", id.String(), auditUpdates)
	response.Success(w, http.StatusOK, "Zone updated", nil)
}

func (h *Handler) DeleteZone(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid zone ID")
		return
	}
	var stores, drivers int64
	_ = h.db.WithContext(r.Context()).Raw(`SELECT COUNT(*) FROM merchants WHERE zone_id = ? AND deleted_at IS NULL`, id).Scan(&stores)
	_ = h.db.WithContext(r.Context()).Raw(`SELECT COUNT(*) FROM drivers WHERE zone_id = ? AND deleted_at IS NULL`, id).Scan(&drivers)
	if stores > 0 || drivers > 0 {
		response.Error(w, http.StatusBadRequest, fmt.Sprintf("এই জোনে %dটি স্টোর ও %dটি রাইডার যুক্ত আছে — আগে তাদের জোন পরিবর্তন করুন", stores, drivers))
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
