package platform

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

type ZoneRoadRule struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	ZoneID      uuid.UUID `gorm:"type:uuid;not null;index" json:"zone_id"`
	RoadName    string    `gorm:"size:200;not null" json:"road_name"`
	RoadNameBn  string    `gorm:"size:200" json:"road_name_bn,omitempty"`
	HighwayType string    `gorm:"size:50" json:"highway_type,omitempty"`
	Source      string    `gorm:"size:30;default:'overpass'" json:"source"`
	IsActive    bool      `gorm:"default:true" json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
}

func (ZoneRoadRule) TableName() string { return "zone_road_rules" }

// RegisterZoneRoadsAndControlTowerRoutes mounts:
//   - /admin/zone-roads/{zoneId} (+ /grab) for BD/global road name indexing inside a geo-zone
//   - /admin/fleet/zones-overlay for Control Tower polygon rendering
//   - /admin/fleet/drivers/{id}/zone for Drag-and-Drop rider-to-zone reassignment
func (h *Handler) RegisterZoneRoadsAndControlTowerRoutes(
	api chi.Router,
	authMiddleware func(http.Handler) http.Handler,
	adminMiddleware func(http.Handler) http.Handler,
) {
	api.Group(func(r chi.Router) {
		r.Use(authMiddleware)
		r.Use(adminMiddleware)

		r.Get("/admin/zone-roads/{zoneId}", h.AdminListZoneRoads)
		r.Post("/admin/zone-roads/{zoneId}", h.AdminAddZoneRoad)
		r.Post("/admin/zone-roads/{zoneId}/grab", h.AdminGrabZoneRoads)
		r.Delete("/admin/zone-roads/{zoneId}/{roadId}", h.AdminDeleteZoneRoad)

		r.Get("/admin/fleet/zones-overlay", h.AdminListZonesOverlay)
		r.Put("/admin/fleet/drivers/{id}/zone", h.AdminReassignDriverZone)
	})
}

func (h *Handler) AdminListZoneRoads(w http.ResponseWriter, r *http.Request) {
	zoneID, err := uuid.Parse(chi.URLParam(r, "zoneId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid zone ID")
		return
	}
	var roads []ZoneRoadRule
	if err := h.db.WithContext(r.Context()).
		Where("zone_id = ?", zoneID).
		Order("road_name ASC").
		Find(&roads).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load zone roads")
		return
	}
	response.Success(w, http.StatusOK, "Zone roads retrieved", roads)
}

func (h *Handler) AdminAddZoneRoad(w http.ResponseWriter, r *http.Request) {
	zoneID, err := uuid.Parse(chi.URLParam(r, "zoneId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid zone ID")
		return
	}
	var req struct {
		RoadName    string `json:"road_name"`
		RoadNameBn  string `json:"road_name_bn"`
		HighwayType string `json:"highway_type"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	req.RoadName = strings.TrimSpace(req.RoadName)
	if req.RoadName == "" {
		response.Error(w, http.StatusBadRequest, "road_name is required")
		return
	}
	item := ZoneRoadRule{
		ZoneID:      zoneID,
		RoadName:    req.RoadName,
		RoadNameBn:  strings.TrimSpace(req.RoadNameBn),
		HighwayType: strings.TrimSpace(req.HighwayType),
		Source:      "manual",
		IsActive:    true,
	}
	if err := h.db.WithContext(r.Context()).
		Exec(`INSERT INTO zone_road_rules (zone_id, road_name, road_name_bn, highway_type, source, is_active)
		      VALUES (?, ?, ?, ?, 'manual', true)
		      ON CONFLICT (zone_id, road_name) DO UPDATE SET road_name_bn = EXCLUDED.road_name_bn, is_active = true`,
			item.ZoneID, item.RoadName, item.RoadNameBn, item.HighwayType).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to save road")
		return
	}
	response.Success(w, http.StatusCreated, "Road saved", item)
}

func (h *Handler) AdminDeleteZoneRoad(w http.ResponseWriter, r *http.Request) {
	roadID, err := uuid.Parse(chi.URLParam(r, "roadId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid road ID")
		return
	}
	if err := h.db.WithContext(r.Context()).Delete(&ZoneRoadRule{}, "id = ?", roadID).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to delete road")
		return
	}
	response.Success(w, http.StatusOK, "Road removed", nil)
}

// AdminGrabZoneRoads queries OpenStreetMap Overpass API for named roads inside the zone's PostGIS bbox
// and stores deduplicated road names in zone_road_rules.
func (h *Handler) AdminGrabZoneRoads(w http.ResponseWriter, r *http.Request) {
	zoneID, err := uuid.Parse(chi.URLParam(r, "zoneId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid zone ID")
		return
	}

	var bbox struct {
		South float64 `gorm:"column:south"`
		West  float64 `gorm:"column:west"`
		North float64 `gorm:"column:north"`
		East  float64 `gorm:"column:east"`
	}
	if err := h.db.WithContext(r.Context()).Raw(`
		SELECT
			ST_YMin(boundary::geometry) AS south,
			ST_XMin(boundary::geometry) AS west,
			ST_YMax(boundary::geometry) AS north,
			ST_XMax(boundary::geometry) AS east
		FROM zones WHERE id = ? LIMIT 1
	`, zoneID).Scan(&bbox).Error; err != nil || (bbox.South == 0 && bbox.North == 0) {
		response.Error(w, http.StatusNotFound, "Zone boundary not found")
		return
	}

	overpassQuery := fmt.Sprintf(
		`[out:json][timeout:12];way["highway"]["name"](%.6f,%.6f,%.6f,%.6f);out tags 250;`,
		bbox.South, bbox.West, bbox.North, bbox.East,
	)

	ctx, cancel := context.WithTimeout(r.Context(), 14*time.Second)
	defer cancel()

	form := url.Values{}
	form.Set("data", overpassQuery)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://overpass-api.de/api/interpreter", strings.NewReader(form.Encode()))
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to build Overpass request")
		return
	}
	httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	httpReq.Header.Set("User-Agent", "KAZI-SuperApp-ZoneStudio/1.0")

	resp, err := http.DefaultClient.Do(httpReq)
	if err != nil {
		response.Error(w, http.StatusBadGateway, "OpenStreetMap Overpass API unreachable; you can still add road names manually")
		return
	}
	defer resp.Body.Close()

	var parsed struct {
		Elements []struct {
			Tags map[string]string `json:"tags"`
		} `json:"elements"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		response.Error(w, http.StatusBadGateway, "Invalid response from Overpass API")
		return
	}

	type roadEntry struct {
		Name    string
		NameBn  string
		Highway string
	}
	seen := make(map[string]roadEntry)
	for _, el := range parsed.Elements {
		name := strings.TrimSpace(el.Tags["name"])
		if name == "" {
			continue
		}
		key := strings.ToLower(name)
		if _, ok := seen[key]; !ok {
			seen[key] = roadEntry{
				Name:    name,
				NameBn:  strings.TrimSpace(el.Tags["name:bn"]),
				Highway: strings.TrimSpace(el.Tags["highway"]),
			}
		}
	}

	keys := make([]string, 0, len(seen))
	for k := range seen {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	inserted := 0
	for _, k := range keys {
		entry := seen[k]
		res := h.db.WithContext(r.Context()).Exec(`
			INSERT INTO zone_road_rules (zone_id, road_name, road_name_bn, highway_type, source, is_active)
			VALUES (?, ?, ?, ?, 'overpass', true)
			ON CONFLICT (zone_id, road_name) DO NOTHING
		`, zoneID, entry.Name, entry.NameBn, entry.Highway)
		if res.Error == nil && res.RowsAffected > 0 {
			inserted++
		}
	}

	var allRoads []ZoneRoadRule
	_ = h.db.WithContext(r.Context()).Where("zone_id = ?", zoneID).Order("road_name ASC").Find(&allRoads).Error

	response.Success(w, http.StatusOK, fmt.Sprintf("Grabbed %d road names", inserted), map[string]any{
		"inserted": inserted,
		"total":    len(allRoads),
		"roads":    allRoads,
	})
}

// ── Control Tower Live Map: Zone Overlays & Drag-and-Drop Rider Zone Assign ─

func (h *Handler) AdminListZonesOverlay(w http.ResponseWriter, r *http.Request) {
	type zoneOverlay struct {
		ID      uuid.UUID       `gorm:"column:id" json:"id"`
		Name    string          `gorm:"column:name" json:"name"`
		Type    string          `gorm:"column:type" json:"type"`
		GeoJSON json.RawMessage `gorm:"column:geojson" json:"geojson"`
	}
	var rows []zoneOverlay
	if err := h.db.WithContext(r.Context()).Raw(`
		SELECT id, name, COALESCE(type, 'area') AS type, ST_AsGeoJSON(boundary::geometry)::jsonb AS geojson
		FROM zones
		WHERE is_active = true AND boundary IS NOT NULL
		ORDER BY name ASC
	`).Scan(&rows).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load zone overlays")
		return
	}
	response.Success(w, http.StatusOK, "Zone overlays retrieved", rows)
}

func (h *Handler) AdminReassignDriverZone(w http.ResponseWriter, r *http.Request) {
	driverID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid driver ID")
		return
	}
	var req struct {
		ZoneID uuid.UUID `json:"zone_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ZoneID == uuid.Nil {
		response.Error(w, http.StatusBadRequest, "Valid zone_id is required")
		return
	}

	var zoneName string
	if err := h.db.WithContext(r.Context()).Raw("SELECT name FROM zones WHERE id = ? LIMIT 1", req.ZoneID).Scan(&zoneName).Error; err != nil || zoneName == "" {
		response.Error(w, http.StatusNotFound, "Target zone not found")
		return
	}

	if err := h.db.WithContext(r.Context()).Exec(
		"UPDATE drivers SET zone_id = ?, updated_at = NOW() WHERE id = ?",
		req.ZoneID, driverID,
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to update driver zone")
		return
	}

	// Best-effort sync into driver_zones junction if present: clear old primary zone before setting new one
	_ = h.db.WithContext(r.Context()).Exec(`
		DELETE FROM driver_zones WHERE driver_id = ? AND is_primary = true AND zone_id <> ?
	`, driverID, req.ZoneID)
	_ = h.db.WithContext(r.Context()).Exec(`
		INSERT INTO driver_zones (driver_id, zone_id, is_primary)
		VALUES (?, ?, true)
		ON CONFLICT (driver_id, zone_id) DO UPDATE SET is_primary = true
	`, driverID, req.ZoneID)

	response.Success(w, http.StatusOK, "Rider reassigned to zone", map[string]any{
		"driver_id": driverID,
		"zone_id":   req.ZoneID,
		"zone_name": zoneName,
	})
}
