package logistics

import (
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

type RiderAssignedZoneDTO struct {
	ID              uuid.UUID `json:"id"`
	Name            string    `json:"name"`
	CityName        string    `json:"city_name"`
	Lat             float64   `json:"lat"`
	Lng             float64   `json:"lng"`
	AvgRadiusKm     float64   `json:"avg_radius_km"`
	BoundaryGeoJSON string    `json:"boundary_geojson" gorm:"column:boundary_geojson"`
}

type RiderReturnPointDTO struct {
	ID         uuid.UUID  `json:"id"`
	ZoneID     uuid.UUID  `json:"zone_id"`
	Name       string     `json:"name"`
	NameBn     string     `json:"name_bn"`
	Lat        float64    `json:"lat"`
	Lng        float64    `json:"lng"`
	Capacity   int        `json:"capacity"`
	IsAssigned bool       `json:"is_assigned"`
	AssignedAt *time.Time `json:"assigned_at,omitempty"`
}

type RiderExcludedAreaDTO struct {
	ID           uuid.UUID `json:"id"`
	Postcode     string    `json:"postcode"`
	AddressLabel string    `json:"address_label"`
	Reason       string    `json:"reason"`
	Lat          *float64  `json:"lat,omitempty"`
	Lng          *float64  `json:"lng,omitempty"`
}

type RiderZoneRoadDTO struct {
	ID          uuid.UUID `json:"id"`
	RoadName    string    `json:"road_name"`
	RoadNameBn  string    `json:"road_name_bn,omitempty"`
	HighwayType string    `json:"highway_type,omitempty"`
}

type RiderZoneStatsDTO struct {
	StoresCount       int64 `json:"stores_count"`
	OnlineRidersCount int64 `json:"online_riders_count"`
	ReturnPointsCount int64 `json:"return_points_count"`
}

// GetRiderZoneOverview returns the logged-in rider's admin-assigned zone, their assigned return point,
// all active return points in that zone, and any excluded/restricted postcodes in that zone.
func (h *LogisticsHandler) GetRiderZoneOverview(w http.ResponseWriter, r *http.Request) {
	driverID, ok := h.riderForRequest(w, r)
	if !ok {
		return
	}
	svc, ok := h.service.(*logisticsService)
	if !ok || svc.db == nil {
		response.Error(w, http.StatusInternalServerError, "Database unavailable")
		return
	}
	ctx := r.Context()

	// 1. Find assigned return point (if any)
	var assignedRP RiderReturnPointDTO
	hasAssignedRP := false
	resRP := svc.db.WithContext(ctx).Raw(`
		SELECT
			rp.id, rp.zone_id, rp.name, COALESCE(rp.name_bn, '') AS name_bn,
			rp.lat, rp.lng, rp.capacity, true AS is_assigned, dra.assigned_at
		FROM driver_return_assignments dra
		JOIN return_points rp ON rp.id = dra.return_point_id AND rp.is_active = true
		WHERE dra.driver_id = ? AND dra.status IN ('assigned', 'en_route', 'arrived')
		ORDER BY dra.assigned_at DESC
		LIMIT 1
	`, driverID).Scan(&assignedRP)
	if resRP.Error == nil && resRP.RowsAffected > 0 && assignedRP.ID != uuid.Nil {
		hasAssignedRP = true
	}

	// 2. Find driver's assigned zone (from return point, drivers.zone_id, or driver_zones)
	var zoneID uuid.UUID
	if hasAssignedRP {
		zoneID = assignedRP.ZoneID
	} else {
		_ = svc.db.WithContext(ctx).Raw(`
			SELECT COALESCE(
				(SELECT zone_id FROM drivers WHERE id = ? AND zone_id IS NOT NULL LIMIT 1),
				(SELECT zone_id FROM driver_zones WHERE driver_id = ? ORDER BY created_at DESC LIMIT 1)
			)
		`, driverID, driverID).Scan(&zoneID).Error
	}

	var assignedZone *RiderAssignedZoneDTO
	zoneReturnPoints := make([]RiderReturnPointDTO, 0)
	excludedAreas := make([]RiderExcludedAreaDTO, 0)
	zoneRoads := make([]RiderZoneRoadDTO, 0)
	var zoneStats RiderZoneStatsDTO

	if zoneID != uuid.Nil {
		var z RiderAssignedZoneDTO
		resZ := svc.db.WithContext(ctx).Raw(`
			SELECT
				z.id, z.name, COALESCE(c.name, 'Dhaka') AS city_name,
				CASE WHEN z.boundary IS NOT NULL THEN ST_Y(ST_Centroid(z.boundary::geometry)) ELSE 23.7808 END AS lat,
				CASE WHEN z.boundary IS NOT NULL THEN ST_X(ST_Centroid(z.boundary::geometry)) ELSE 90.4000 END AS lng,
				CASE WHEN z.boundary IS NOT NULL THEN ROUND((GREATEST(0.5, SQRT(ST_Area(z.boundary) / 3.14159265) / 1000.0))::numeric, 2)::float8 ELSE 2.0 END AS avg_radius_km,
				CASE WHEN z.boundary IS NOT NULL THEN ST_AsGeoJSON(z.boundary::geometry) ELSE '' END AS boundary_geojson
			FROM zones z
			LEFT JOIN cities c ON c.id = z.city_id
			WHERE z.id = ?
			LIMIT 1
		`, zoneID).Scan(&z)
		if resZ.Error == nil && resZ.RowsAffected > 0 && z.ID != uuid.Nil {
			assignedZone = &z
		}

		// All active return points in the rider's zone
		_ = svc.db.WithContext(ctx).Raw(`
			SELECT
				rp.id, rp.zone_id, rp.name, COALESCE(rp.name_bn, '') AS name_bn,
				rp.lat, rp.lng, rp.capacity,
				(rp.id = ?) AS is_assigned
			FROM return_points rp
			WHERE rp.zone_id = ? AND rp.is_active = true
			ORDER BY (rp.id = ?) DESC, rp.name ASC
		`, assignedRP.ID, zoneID, assignedRP.ID).Scan(&zoneReturnPoints).Error

		// Excluded / restricted postcodes in this zone (non-fatal if table doesn't exist yet)
		_ = svc.db.WithContext(ctx).Raw(`
			SELECT id, postcode, address_label, reason, lat, lng
			FROM zone_postcode_rules
			WHERE zone_id = ? AND rule_type = 'exclude'
			ORDER BY postcode ASC
		`, zoneID).Scan(&excludedAreas).Error

		// Active BD/global road names indexed in this zone (non-fatal if table doesn't exist yet)
		_ = svc.db.WithContext(ctx).Raw(`
			SELECT id, road_name, COALESCE(road_name_bn, '') AS road_name_bn, COALESCE(highway_type, '') AS highway_type
			FROM zone_road_rules
			WHERE zone_id = ? AND is_active = true
			ORDER BY road_name ASC
			LIMIT 30
		`, zoneID).Scan(&zoneRoads).Error

		// Live zone summary counts
		_ = svc.db.WithContext(ctx).Raw(`
			SELECT
				(SELECT COUNT(*) FROM merchants m WHERE m.zone_id = ? AND m.status = 'active' AND m.deleted_at IS NULL) AS stores_count,
				(SELECT COUNT(*) FROM drivers d WHERE (d.zone_id = ? OR EXISTS (SELECT 1 FROM driver_zones dz WHERE dz.driver_id = d.id AND dz.zone_id = ?)) AND d.is_online = true AND d.deleted_at IS NULL) AS online_riders_count,
				(SELECT COUNT(*) FROM return_points rp WHERE rp.zone_id = ? AND rp.is_active = true) AS return_points_count
		`, zoneID, zoneID, zoneID, zoneID).Scan(&zoneStats).Error
	}

	var assignedRPPtr *RiderReturnPointDTO
	if hasAssignedRP {
		assignedRPPtr = &assignedRP
	}

	response.Success(w, http.StatusOK, "Rider zone overview", map[string]any{
		"assigned_zone":         assignedZone,
		"assigned_return_point": assignedRPPtr,
		"zone_return_points":    zoneReturnPoints,
		"excluded_areas":        excludedAreas,
		"zone_roads":            zoneRoads,
		"zone_stats":            zoneStats,
	})
}
