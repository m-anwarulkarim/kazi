package platform

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

var zoneMgmtSchemaOnce sync.Once

// EnsureZoneManagementSchema guarantees zone_postcode_rules exists even if migrations haven't been run manually.
func EnsureZoneManagementSchema(db *gorm.DB) {
	if db == nil {
		return
	}
	zoneMgmtSchemaOnce.Do(func() {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS zone_postcode_rules (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			zone_id UUID NOT NULL REFERENCES zones(id) ON DELETE CASCADE,
			postcode VARCHAR(64) NOT NULL,
			address_label VARCHAR(255) NOT NULL DEFAULT '',
			rule_type VARCHAR(16) NOT NULL DEFAULT 'auto',
			reason VARCHAR(255) NOT NULL DEFAULT '',
			lat DOUBLE PRECISION,
			lng DOUBLE PRECISION,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			UNIQUE (zone_id, postcode)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_zone_postcode_rules_zone ON zone_postcode_rules(zone_id, rule_type)`,
	}
	for _, s := range stmts {
		_ = db.Exec(s).Error
	}
	})
}

type ZonePostcodeRuleDTO struct {
	ID           uuid.UUID `json:"id"`
	ZoneID       uuid.UUID `json:"zone_id"`
	Postcode     string    `json:"postcode"`
	AddressLabel string    `json:"address_label"`
	RuleType     string    `json:"rule_type"` // auto | include | exclude
	Reason       string    `json:"reason"`
	Lat          *float64  `json:"lat,omitempty"`
	Lng          *float64  `json:"lng,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
}

type ZoneReturnPointDriverDTO struct {
	DriverID    uuid.UUID `json:"driver_id"`
	Name        string    `json:"name"`
	Phone       string    `json:"phone"`
	VehicleType string    `json:"vehicle_type"`
	IsOnline    bool      `json:"is_online"`
	Status      string    `json:"status"`
}

type ZoneReturnPointDTO struct {
	ID              uuid.UUID                  `json:"id"`
	ZoneID          uuid.UUID                  `json:"zone_id"`
	Name            string                     `json:"name"`
	NameBn          string                     `json:"name_bn"`
	Lat             float64                    `json:"lat"`
	Lng             float64                    `json:"lng"`
	Capacity        int                        `json:"capacity"`
	IsActive        bool                       `json:"is_active"`
	AssignedDrivers []ZoneReturnPointDriverDTO `gorm:"-" json:"assigned_drivers"`
	CreatedAt       time.Time                  `json:"created_at"`
}

// ── Postcode / Address Rules ──────────────────────────────────────────────

func (h *Handler) ListZonePostcodeRules(w http.ResponseWriter, r *http.Request) {
	EnsureZoneManagementSchema(h.db)
	zoneID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid zone ID")
		return
	}
	rules := make([]ZonePostcodeRuleDTO, 0)
	if err := h.db.WithContext(r.Context()).Raw(`
		SELECT id, zone_id, postcode, address_label, rule_type, reason, lat, lng, created_at
		FROM zone_postcode_rules
		WHERE zone_id = ?
		ORDER BY
			CASE rule_type WHEN 'exclude' THEN 1 WHEN 'include' THEN 2 ELSE 3 END,
			postcode ASC
	`, zoneID).Scan(&rules).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Zone postcode rules", rules)
}

func (h *Handler) UpsertZonePostcodeRule(w http.ResponseWriter, r *http.Request) {
	EnsureZoneManagementSchema(h.db)
	zoneID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid zone ID")
		return
	}
	var req struct {
		Postcode     string   `json:"postcode"`
		AddressLabel string   `json:"address_label"`
		RuleType     string   `json:"rule_type"` // auto | include | exclude
		Reason       string   `json:"reason"`
		Lat          *float64 `json:"lat"`
		Lng          *float64 `json:"lng"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	pc := strings.ToUpper(strings.TrimSpace(req.Postcode))
	if pc == "" {
		response.Error(w, http.StatusBadRequest, "Postcode or area code is required")
		return
	}
	rt := strings.ToLower(strings.TrimSpace(req.RuleType))
	if rt != "include" && rt != "exclude" && rt != "auto" {
		rt = "include"
	}

	var rule ZonePostcodeRuleDTO
	err = h.db.WithContext(r.Context()).Raw(`
		INSERT INTO zone_postcode_rules (zone_id, postcode, address_label, rule_type, reason, lat, lng)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (zone_id, postcode) DO UPDATE SET
			address_label = COALESCE(NULLIF(EXCLUDED.address_label, ''), zone_postcode_rules.address_label),
			rule_type = EXCLUDED.rule_type,
			reason = EXCLUDED.reason,
			lat = COALESCE(EXCLUDED.lat, zone_postcode_rules.lat),
			lng = COALESCE(EXCLUDED.lng, zone_postcode_rules.lng),
			updated_at = NOW()
		RETURNING id, zone_id, postcode, address_label, rule_type, reason, lat, lng, created_at
	`, zoneID, pc, strings.TrimSpace(req.AddressLabel), rt, strings.TrimSpace(req.Reason), req.Lat, req.Lng).Scan(&rule).Error
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Postcode rule saved", rule)
}

func (h *Handler) DeleteZonePostcodeRule(w http.ResponseWriter, r *http.Request) {
	EnsureZoneManagementSchema(h.db)
	zoneID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid zone ID")
		return
	}
	ruleID, err := uuid.Parse(chi.URLParam(r, "ruleId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid rule ID")
		return
	}
	if err := h.db.WithContext(r.Context()).Exec(
		`DELETE FROM zone_postcode_rules WHERE id = ? AND zone_id = ?`, ruleID, zoneID,
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Postcode rule removed", nil)
}

// GrabZonePostcodes auto-discovers postcodes/areas inside the zone boundary using:
// 1. Existing merchants/addresses inside the PostGIS boundary
// 2. UK postcodes.io (for UK coordinates)
// 3. OpenStreetMap Nominatim nearby reverse geocode fallback
func (h *Handler) GrabZonePostcodes(w http.ResponseWriter, r *http.Request) {
	EnsureZoneManagementSchema(h.db)
	zoneID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid zone ID")
		return
	}
	ctx := r.Context()

	var zoneInfo struct {
		Name        string  `gorm:"column:name"`
		Lat         float64 `gorm:"column:lat"`
		Lng         float64 `gorm:"column:lng"`
		AvgRadiusKm float64 `gorm:"column:avg_radius_km"`
	}
	if err := h.db.WithContext(ctx).Raw(`
		SELECT
			z.name,
			CASE WHEN z.boundary IS NOT NULL THEN ST_Y(ST_Centroid(z.boundary::geometry)) ELSE 23.7808 END AS lat,
			CASE WHEN z.boundary IS NOT NULL THEN ST_X(ST_Centroid(z.boundary::geometry)) ELSE 90.4000 END AS lng,
			CASE WHEN z.boundary IS NOT NULL THEN GREATEST(0.5, SQRT(ST_Area(z.boundary) / 3.14159265) / 1000.0) ELSE 2.0 END AS avg_radius_km
		FROM zones z WHERE z.id = ?
	`, zoneID).Scan(&zoneInfo).Error; err != nil || zoneInfo.Name == "" {
		response.Error(w, http.StatusNotFound, "Zone not found")
		return
	}

	type candidate struct {
		postcode string
		label    string
		lat      float64
		lng      float64
	}
	found := make(map[string]candidate)

	// 1. Collect from existing merchants inside this zone
	var merchantAreas []struct {
		Area string  `gorm:"column:area"`
		Addr string  `gorm:"column:addr"`
		Lat  float64 `gorm:"column:lat"`
		Lng  float64 `gorm:"column:lng"`
	}
	_ = h.db.WithContext(ctx).Raw(`
		SELECT
			COALESCE(NULLIF(TRIM(m.postal_code), ''), NULLIF(TRIM(m.city), ''), m.business_name) AS area,
			COALESCE(m.address_line1, '') AS addr,
			COALESCE(m.latitude, 0) AS lat,
			COALESCE(m.longitude, 0) AS lng
		FROM merchants m
		WHERE m.deleted_at IS NULL AND (
			m.zone_id = ?
			OR (m.latitude IS NOT NULL AND m.longitude IS NOT NULL AND EXISTS (
				SELECT 1 FROM zones z WHERE z.id = ? AND z.boundary IS NOT NULL
				AND ST_Covers(z.boundary, ST_SetSRID(ST_MakePoint(m.longitude, m.latitude), 4326)::geography)
			))
		)
		LIMIT 40
	`, zoneID, zoneID).Scan(&merchantAreas).Error
	for _, m := range merchantAreas {
		pc := strings.ToUpper(strings.TrimSpace(m.Area))
		if pc != "" {
			found[pc] = candidate{postcode: pc, label: m.Addr, lat: m.Lat, lng: m.Lng}
		}
	}

	httpClient := &http.Client{Timeout: 6 * time.Second}

	// 2. UK Postcodes.io lookup if coordinates are in the UK bounding box
	if zoneInfo.Lat >= 49.5 && zoneInfo.Lat <= 61.0 && zoneInfo.Lng >= -8.5 && zoneInfo.Lng <= 2.0 {
		radiusM := int(math.Min(2000, math.Max(500, zoneInfo.AvgRadiusKm*1000)))
		url := fmt.Sprintf("https://api.postcodes.io/postcodes?lon=%.6f&lat=%.6f&radius=%d&limit=30", zoneInfo.Lng, zoneInfo.Lat, radiusM)
		reqHTTP, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if resp, err := httpClient.Do(reqHTTP); err == nil {
			defer resp.Body.Close()
			var ukResp struct {
				Result []struct {
					Postcode  string  `json:"postcode"`
					AdminWard string  `json:"admin_ward"`
					AdminDist string  `json:"admin_district"`
					Latitude  float64 `json:"latitude"`
					Longitude float64 `json:"longitude"`
				} `json:"result"`
			}
			if json.NewDecoder(resp.Body).Decode(&ukResp) == nil {
				for _, item := range ukResp.Result {
					pc := strings.ToUpper(strings.TrimSpace(item.Postcode))
					if pc != "" {
						lbl := strings.TrimSpace(strings.Trim(item.AdminWard+", "+item.AdminDist, ", "))
						found[pc] = candidate{postcode: pc, label: lbl, lat: item.Latitude, lng: item.Longitude}
					}
				}
			}
		}
	}

	// 3. OpenStreetMap Nominatim sample points (center + 4 mid-radius cardinal points) for global/Bangladesh postcodes & areas
	if len(found) < 8 {
		degLat := 1.0 / 111.32
		degLng := 1.0 / (111.32 * math.Cos(zoneInfo.Lat*math.Pi/180.0))
		r := zoneInfo.AvgRadiusKm * 0.45
		samples := [][2]float64{
			{zoneInfo.Lat, zoneInfo.Lng},
			{zoneInfo.Lat + r*degLat, zoneInfo.Lng},
			{zoneInfo.Lat - r*degLat, zoneInfo.Lng},
			{zoneInfo.Lat, zoneInfo.Lng + r*degLng},
			{zoneInfo.Lat, zoneInfo.Lng - r*degLng},
		}
		for _, pt := range samples {
			url := fmt.Sprintf("https://nominatim.openstreetmap.org/reverse?format=json&lat=%.6f&lon=%.6f&zoom=16&addressdetails=1", pt[0], pt[1])
			reqHTTP, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
			reqHTTP.Header.Set("User-Agent", "KaziSuperApp/1.0 (zones@kaziai.tech)")
			if resp, err := httpClient.Do(reqHTTP); err == nil {
				var nom struct {
					DisplayName string `json:"display_name"`
					Address     struct {
						Postcode      string `json:"postcode"`
						Suburb        string `json:"suburb"`
						Neighbourhood string `json:"neighbourhood"`
						Road          string `json:"road"`
						CityDistrict  string `json:"city_district"`
					} `json:"address"`
				}
				if json.NewDecoder(resp.Body).Decode(&nom) == nil {
					pc := strings.ToUpper(strings.TrimSpace(nom.Address.Postcode))
					areaName := strings.TrimSpace(nom.Address.Suburb)
					if areaName == "" {
						areaName = strings.TrimSpace(nom.Address.Neighbourhood)
					}
					if areaName == "" {
						areaName = strings.TrimSpace(nom.Address.Road)
					}
					if areaName == "" {
						areaName = strings.TrimSpace(nom.Address.CityDistrict)
					}
					key := pc
					if key == "" {
						key = strings.ToUpper(areaName)
					} else if areaName != "" {
						key = pc + " (" + areaName + ")"
					}
					if key != "" && len(key) <= 64 {
						lbl := nom.DisplayName
						if len(lbl) > 200 {
							lbl = lbl[:200]
						}
						found[key] = candidate{postcode: key, label: lbl, lat: pt[0], lng: pt[1]}
					}
				}
				resp.Body.Close()
			}
		}
	}

	inserted := 0
	for _, c := range found {
		res := h.db.WithContext(ctx).Exec(`
			INSERT INTO zone_postcode_rules (zone_id, postcode, address_label, rule_type, lat, lng)
			VALUES (?, ?, ?, 'auto', ?, ?)
			ON CONFLICT (zone_id, postcode) DO NOTHING
		`, zoneID, c.postcode, c.label, c.lat, c.lng)
		if res.Error == nil && res.RowsAffected > 0 {
			inserted++
		}
	}

	rules := make([]ZonePostcodeRuleDTO, 0)
	_ = h.db.WithContext(ctx).Raw(`
		SELECT id, zone_id, postcode, address_label, rule_type, reason, lat, lng, created_at
		FROM zone_postcode_rules
		WHERE zone_id = ?
		ORDER BY CASE rule_type WHEN 'exclude' THEN 1 WHEN 'include' THEN 2 ELSE 3 END, postcode ASC
	`, zoneID).Scan(&rules).Error

	response.Success(w, http.StatusOK, fmt.Sprintf("Grabbed %d new postcodes/areas", inserted), map[string]any{
		"inserted": inserted,
		"total":    len(rules),
		"rules":    rules,
	})
}

// ── 360° Mid-Radius Auto Return Points & Driver Assignment ────────────────

func (h *Handler) ListZoneReturnPoints(w http.ResponseWriter, r *http.Request) {
	zoneID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid zone ID")
		return
	}
	points := h.fetchZoneReturnPoints(r.Context(), zoneID)
	response.Success(w, http.StatusOK, "Zone return points", points)
}

func (h *Handler) fetchZoneReturnPoints(ctx context.Context, zoneID uuid.UUID) []ZoneReturnPointDTO {
	points := make([]ZoneReturnPointDTO, 0)
	_ = h.db.WithContext(ctx).Raw(`
		SELECT id, zone_id, name, COALESCE(name_bn, '') AS name_bn, lat, lng, capacity, is_active, created_at
		FROM return_points
		WHERE zone_id = ?
		ORDER BY created_at ASC, name ASC
	`, zoneID).Scan(&points).Error

	for i := range points {
		drivers := make([]ZoneReturnPointDriverDTO, 0)
		_ = h.db.WithContext(ctx).Raw(`
			SELECT
				dra.driver_id,
				COALESCE(NULLIF(TRIM(u.full_name), ''), u.phone, 'Rider') AS name,
				COALESCE(u.phone, '') AS phone,
				COALESCE(d.vehicle_type, 'motorcycle') AS vehicle_type,
				COALESCE(d.is_online, false) AS is_online,
				dra.status
			FROM driver_return_assignments dra
			JOIN drivers d ON d.id = dra.driver_id
			LEFT JOIN users u ON u.id = d.user_id
			WHERE dra.return_point_id = ? AND dra.status IN ('assigned', 'en_route', 'arrived')
			ORDER BY dra.assigned_at DESC
		`, points[i].ID).Scan(&drivers).Error
		points[i].AssignedDrivers = drivers
	}
	return points
}

// GenerateZoneReturnPoints creates N evenly spaced 360° return points at 50% of the zone radius
// (e.g., 1.5 miles for a 3-mile circle; 90° spacing for 4 points, 72° for 5 points).
func (h *Handler) GenerateZoneReturnPoints(w http.ResponseWriter, r *http.Request) {
	zoneID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid zone ID")
		return
	}
	var req struct {
		Count           int     `json:"count"`            // 2..12, default 4
		RadiusRatio     float64 `json:"radius_ratio"`     // default 0.5 (mid-radius)
		Capacity        int     `json:"capacity"`         // default 6
		ReplaceExisting bool    `json:"replace_existing"` // default true
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	if req.Count < 2 {
		req.Count = 4
	}
	if req.Count > 12 {
		req.Count = 12
	}
	if req.RadiusRatio <= 0.1 || req.RadiusRatio > 0.95 {
		req.RadiusRatio = 0.5
	}
	if req.Capacity <= 0 {
		req.Capacity = 6
	}

	ctx := r.Context()
	var z struct {
		Name        string  `gorm:"column:name"`
		Lat         float64 `gorm:"column:lat"`
		Lng         float64 `gorm:"column:lng"`
		AvgRadiusKm float64 `gorm:"column:avg_radius_km"`
	}
	if err := h.db.WithContext(ctx).Raw(`
		SELECT
			z.name,
			CASE WHEN z.boundary IS NOT NULL THEN ST_Y(ST_Centroid(z.boundary::geometry)) ELSE 23.7808 END AS lat,
			CASE WHEN z.boundary IS NOT NULL THEN ST_X(ST_Centroid(z.boundary::geometry)) ELSE 90.4000 END AS lng,
			CASE WHEN z.boundary IS NOT NULL THEN GREATEST(0.6, SQRT(ST_Area(z.boundary) / 3.14159265) / 1000.0) ELSE 2.0 END AS avg_radius_km
		FROM zones z WHERE z.id = ?
	`, zoneID).Scan(&z).Error; err != nil || z.Name == "" {
		response.Error(w, http.StatusNotFound, "Zone not found")
		return
	}

	if req.ReplaceExisting {
		_ = h.db.WithContext(ctx).Exec(`DELETE FROM driver_return_assignments WHERE return_point_id IN (SELECT id FROM return_points WHERE zone_id = ?)`, zoneID).Error
		_ = h.db.WithContext(ctx).Exec(`DELETE FROM return_points WHERE zone_id = ?`, zoneID).Error
	}

	targetRadiusKm := z.AvgRadiusKm * req.RadiusRatio
	degLat := 1.0 / 111.32
	degLng := 1.0 / (111.32 * math.Cos(z.Lat*math.Pi/180.0))

	cardinalsEn := []string{"North", "NE", "East", "SE", "South", "SW", "West", "NW"}
	cardinalsBn := []string{"North", "NE", "East", "SE", "South", "SW", "West", "NW"}

	for i := 0; i < req.Count; i++ {
		deg := float64(i) * (360.0 / float64(req.Count))
		rad := deg * math.Pi / 180.0
		// Bearing: 0° = North (+lat), 90° = East (+lng)
		ptLat := z.Lat + targetRadiusKm*degLat*math.Cos(rad)
		ptLng := z.Lng + targetRadiusKm*degLng*math.Sin(rad)

		// Snap inside polygon if concave polygon leaves the point outside
		var snapped struct {
			Lat float64 `gorm:"column:lat"`
			Lng float64 `gorm:"column:lng"`
		}
		if err := h.db.WithContext(ctx).Raw(`
			SELECT
				ST_Y(ST_ClosestPoint(z.boundary::geometry, ST_SetSRID(ST_MakePoint(?, ?), 4326))) AS lat,
				ST_X(ST_ClosestPoint(z.boundary::geometry, ST_SetSRID(ST_MakePoint(?, ?), 4326))) AS lng
			FROM zones z WHERE z.id = ? AND z.boundary IS NOT NULL
		`, ptLng, ptLat, ptLng, ptLat, zoneID).Scan(&snapped).Error; err == nil && snapped.Lat != 0 && snapped.Lng != 0 {
			ptLat = snapped.Lat
			ptLng = snapped.Lng
		}

		dirIdx := int(math.Round(deg/45.0)) % 8
		nameEn := fmt.Sprintf("%s %s (%.0f°)", z.Name, cardinalsEn[dirIdx], deg)
		nameBn := fmt.Sprintf("%s %s (%.0f°)", z.Name, cardinalsBn[dirIdx], deg)

		_ = h.db.WithContext(ctx).Exec(`
			INSERT INTO return_points (zone_id, name, name_bn, lat, lng, location, capacity, is_active)
			VALUES (?, ?, ?, ?, ?, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography, ?, true)
		`, zoneID, nameEn, nameBn, ptLat, ptLng, ptLng, ptLat, req.Capacity).Error
	}

	points := h.fetchZoneReturnPoints(ctx, zoneID)
	response.Success(w, http.StatusOK, fmt.Sprintf("Generated %d return points at %.2f km mid-radius", req.Count, targetRadiusKm), map[string]any{
		"avg_radius_km":    math.Round(z.AvgRadiusKm*100) / 100,
		"target_radius_km": math.Round(targetRadiusKm*100) / 100,
		"return_points":    points,
	})
}

func (h *Handler) UpdateReturnPoint(w http.ResponseWriter, r *http.Request) {
	pointID, err := uuid.Parse(chi.URLParam(r, "pointId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid return point ID")
		return
	}
	var req struct {
		Name     *string  `json:"name"`
		NameBn   *string  `json:"name_bn"`
		Lat      *float64 `json:"lat"`
		Lng      *float64 `json:"lng"`
		Capacity *int     `json:"capacity"`
		IsActive *bool    `json:"is_active"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	updates := map[string]any{"updated_at": time.Now()}
	if req.Name != nil && strings.TrimSpace(*req.Name) != "" {
		updates["name"] = strings.TrimSpace(*req.Name)
	}
	if req.NameBn != nil {
		updates["name_bn"] = strings.TrimSpace(*req.NameBn)
	}
	if req.Capacity != nil && *req.Capacity > 0 {
		updates["capacity"] = *req.Capacity
	}
	if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
	}
	if req.Lat != nil && req.Lng != nil {
		updates["lat"] = *req.Lat
		updates["lng"] = *req.Lng
		updates["location"] = gorm.Expr("ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography", *req.Lng, *req.Lat)
	}

	if err := h.db.WithContext(r.Context()).Table("return_points").Where("id = ?", pointID).Updates(updates).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	var updated ZoneReturnPointDTO
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT id, zone_id, name, COALESCE(name_bn, '') AS name_bn, lat, lng, capacity, is_active, created_at
		FROM return_points WHERE id = ?
	`, pointID).Scan(&updated).Error
	response.Success(w, http.StatusOK, "Return point updated", updated)
}

func (h *Handler) DeleteReturnPoint(w http.ResponseWriter, r *http.Request) {
	pointID, err := uuid.Parse(chi.URLParam(r, "pointId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid return point ID")
		return
	}
	ctx := r.Context()
	_ = h.db.WithContext(ctx).Exec(`DELETE FROM driver_return_assignments WHERE return_point_id = ?`, pointID).Error
	if err := h.db.WithContext(ctx).Exec(`DELETE FROM return_points WHERE id = ?`, pointID).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Return point deleted", nil)
}

func (h *Handler) ListZoneDrivers(w http.ResponseWriter, r *http.Request) {
	zoneID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid zone ID")
		return
	}
	drivers := make([]struct {
		ID              uuid.UUID  `json:"id"`
		Name            string     `json:"name"`
		Phone           string     `json:"phone"`
		VehicleType     string     `json:"vehicle_type"`
		IsOnline        bool       `json:"is_online"`
		InThisZone      bool       `json:"in_this_zone"`
		ReturnPointID   *uuid.UUID `json:"return_point_id,omitempty"`
		ReturnPointName string     `json:"return_point_name,omitempty"`
	}, 0)

	if err := h.db.WithContext(r.Context()).Raw(`
		SELECT
			d.id,
			COALESCE(NULLIF(TRIM(u.full_name), ''), u.phone, 'Rider') AS name,
			COALESCE(u.phone, '') AS phone,
			COALESCE(d.vehicle_type, 'motorcycle') AS vehicle_type,
			COALESCE(d.is_online, false) AS is_online,
			(d.zone_id = ? OR EXISTS (SELECT 1 FROM driver_zones dz WHERE dz.driver_id = d.id AND dz.zone_id = ?)) AS in_this_zone,
			dra.return_point_id,
			COALESCE(rp.name, '') AS return_point_name
		FROM drivers d
		LEFT JOIN users u ON u.id = d.user_id
		LEFT JOIN LATERAL (
			SELECT return_point_id
			FROM driver_return_assignments
			WHERE driver_id = d.id AND status IN ('assigned', 'en_route', 'arrived')
			ORDER BY assigned_at DESC LIMIT 1
		) dra ON true
		LEFT JOIN return_points rp ON rp.id = dra.return_point_id
		WHERE d.deleted_at IS NULL
		ORDER BY (d.zone_id = ? OR EXISTS (SELECT 1 FROM driver_zones dz WHERE dz.driver_id = d.id AND dz.zone_id = ?)) DESC, d.is_online DESC, name ASC
		LIMIT 100
	`, zoneID, zoneID, zoneID, zoneID).Scan(&drivers).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Zone drivers", drivers)
}

func (h *Handler) AssignDriversToReturnPoint(w http.ResponseWriter, r *http.Request) {
	pointID, err := uuid.Parse(chi.URLParam(r, "pointId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid return point ID")
		return
	}
	var req struct {
		DriverIDs []string `json:"driver_ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	ctx := r.Context()

	var rp struct {
		ID     uuid.UUID `gorm:"column:id"`
		ZoneID uuid.UUID `gorm:"column:zone_id"`
		Name   string    `gorm:"column:name"`
	}
	if err := h.db.WithContext(ctx).Raw(`SELECT id, zone_id, name FROM return_points WHERE id = ?`, pointID).Scan(&rp).Error; err != nil || rp.ID == uuid.Nil {
		response.Error(w, http.StatusNotFound, "Return point not found")
		return
	}

	// Clear existing assignments on this return point
	_ = h.db.WithContext(ctx).Exec(`DELETE FROM driver_return_assignments WHERE return_point_id = ?`, pointID).Error

	assignedCount := 0
	for _, rawID := range req.DriverIDs {
		dID, err := uuid.Parse(strings.TrimSpace(rawID))
		if err != nil {
			continue
		}
		// Ensure driver isn't double-assigned to another return point
		_ = h.db.WithContext(ctx).Exec(`DELETE FROM driver_return_assignments WHERE driver_id = ?`, dID).Error
		if err := h.db.WithContext(ctx).Exec(`
			INSERT INTO driver_return_assignments (driver_id, return_point_id, status, assigned_at)
			VALUES (?, ?, 'assigned', NOW())
		`, dID, pointID).Error; err == nil {
			assignedCount++
			// Sync driver's primary zone_id and driver_zones membership
			_ = h.db.WithContext(ctx).Exec(`UPDATE drivers SET zone_id = ? WHERE id = ?`, rp.ZoneID, dID).Error
			_ = h.db.WithContext(ctx).Exec(`
				INSERT INTO driver_zones (driver_id, zone_id) VALUES (?, ?)
				ON CONFLICT DO NOTHING
			`, dID, rp.ZoneID).Error
		}
	}

	points := h.fetchZoneReturnPoints(ctx, rp.ZoneID)
	response.Success(w, http.StatusOK, fmt.Sprintf("Assigned %d drivers to %s", assignedCount, rp.Name), points)
}
