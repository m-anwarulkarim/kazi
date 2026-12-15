package platform

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

type ZoneRoadRule struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	ZoneID      uuid.UUID `gorm:"type:uuid;not null;index" json:"zone_id"`
	RoadName    string    `gorm:"size:200;not null" json:"road_name"`
	RoadNameBn  string    `gorm:"size:200" json:"road_name_bn,omitempty"`
	HighwayType string    `gorm:"size:50" json:"highway_type,omitempty"`
	EntryType   string    `gorm:"size:24;default:'road'" json:"entry_type"`
	Postcode    string    `gorm:"size:32" json:"postcode,omitempty"`
	Lat         *float64  `gorm:"column:lat" json:"lat,omitempty"`
	Lng         *float64  `gorm:"column:lng" json:"lng,omitempty"`
	Source      string    `gorm:"size:30;default:'overpass'" json:"source"`
	IsActive    bool      `gorm:"default:true" json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
}

func (ZoneRoadRule) TableName() string { return "zone_road_rules" }

// RegisterZoneRoadsAndControlTowerRoutes mounts:
//   - /admin/zone-roads/{zoneId} (+ /grab) for deep road, area, building/house & postcode indexing
//   - /admin/fleet/zones-overlay for Control Tower polygon rendering
//   - /admin/fleet/live-riders-with-routes for live rider markers + Pickup->Rider->Dropoff polylines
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
		r.Get("/admin/fleet/live-riders-with-routes", h.AdminListLiveRidersWithRoutes)
		r.Get("/admin/fleet/unassigned-orders", h.AdminListUnassignedOrdersForMap)
		r.Put("/admin/fleet/drivers/{id}/zone", h.AdminReassignDriverZone)
		r.Put("/admin/fleet/drivers/{id}/position", h.AdminPinpointDriverPosition)
	})
}

func (h *Handler) AdminListZoneRoads(w http.ResponseWriter, r *http.Request) {
	zoneID, err := uuid.Parse(chi.URLParam(r, "zoneId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid zone ID")
		return
	}
	roads := make([]ZoneRoadRule, 0)
	if err := h.db.WithContext(r.Context()).
		Where("zone_id = ? AND is_active = true", zoneID).
		Order("entry_type ASC, road_name ASC").
		Limit(500).
		Find(&roads).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load zone roads and addresses")
		return
	}
	response.Success(w, http.StatusOK, "Zone roads and addresses retrieved", roads)
}

func (h *Handler) AdminAddZoneRoad(w http.ResponseWriter, r *http.Request) {
	zoneID, err := uuid.Parse(chi.URLParam(r, "zoneId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid zone ID")
		return
	}
	var req struct {
		RoadName    string   `json:"road_name"`
		RoadNameBn  string   `json:"road_name_bn"`
		HighwayType string   `json:"highway_type"`
		EntryType   string   `json:"entry_type"`
		Postcode    string   `json:"postcode"`
		Lat         *float64 `json:"lat"`
		Lng         *float64 `json:"lng"`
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
	entryType := strings.TrimSpace(strings.ToLower(req.EntryType))
	switch entryType {
	case "road", "area", "building", "postcode":
	default:
		entryType = "road"
	}
	item := ZoneRoadRule{
		ZoneID:      zoneID,
		RoadName:    req.RoadName,
		RoadNameBn:  strings.TrimSpace(req.RoadNameBn),
		HighwayType: strings.TrimSpace(req.HighwayType),
		EntryType:   entryType,
		Postcode:    strings.TrimSpace(req.Postcode),
		Lat:         req.Lat,
		Lng:         req.Lng,
		Source:      "manual",
		IsActive:    true,
	}
	if err := h.db.WithContext(r.Context()).
		Exec(`INSERT INTO zone_road_rules (zone_id, road_name, road_name_bn, highway_type, entry_type, postcode, lat, lng, source, is_active)
		      VALUES (?, ?, ?, ?, ?, ?, ?, ?, 'manual', true)
		      ON CONFLICT (zone_id, road_name) DO UPDATE SET
		        road_name_bn = EXCLUDED.road_name_bn,
		        entry_type = EXCLUDED.entry_type,
		        postcode = COALESCE(NULLIF(EXCLUDED.postcode, ''), zone_road_rules.postcode),
		        lat = COALESCE(EXCLUDED.lat, zone_road_rules.lat),
		        lng = COALESCE(EXCLUDED.lng, zone_road_rules.lng),
		        is_active = true`,
			item.ZoneID, item.RoadName, item.RoadNameBn, item.HighwayType, item.EntryType, item.Postcode, item.Lat, item.Lng).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to save address entry")
		return
	}
	response.Success(w, http.StatusCreated, "Address saved", item)
}

func (h *Handler) AdminDeleteZoneRoad(w http.ResponseWriter, r *http.Request) {
	roadID, err := uuid.Parse(chi.URLParam(r, "roadId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid road ID")
		return
	}
	if err := h.db.WithContext(r.Context()).Delete(&ZoneRoadRule{}, "id = ?", roadID).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to delete entry")
		return
	}
	response.Success(w, http.StatusOK, "Entry removed", nil)
}

type overpassResp struct {
	Elements []struct {
		Lat    *float64 `json:"lat"`
		Lon    *float64 `json:"lon"`
		Center *struct {
			Lat float64 `json:"lat"`
			Lon float64 `json:"lon"`
		} `json:"center"`
		Tags map[string]string `json:"tags"`
	} `json:"elements"`
}

func queryOverpassWithFallback(parentCtx context.Context, overpassQuery string) (*overpassResp, error) {
	endpoints := []string{
		"https://overpass-api.de/api/interpreter",
		"https://overpass.kumi.systems/api/interpreter",
	}
	var lastErr error
	for _, ep := range endpoints {
		ctx, cancel := context.WithTimeout(parentCtx, 12*time.Second)
		form := url.Values{}
		form.Set("data", overpassQuery)
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, ep, strings.NewReader(form.Encode()))
		if err != nil {
			cancel()
			lastErr = err
			continue
		}
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("User-Agent", "KAZI-SuperApp-ZoneStudio/2.0")

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			cancel()
			lastErr = err
			continue
		}
		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			cancel()
			lastErr = fmt.Errorf("overpass %s returned HTTP %d", ep, resp.StatusCode)
			continue
		}
		var parsed overpassResp
		decErr := json.NewDecoder(resp.Body).Decode(&parsed)
		resp.Body.Close()
		cancel()
		if decErr != nil {
			lastErr = decErr
			continue
		}
		return &parsed, nil
	}
	return nil, lastErr
}

// AdminGrabZoneRoads queries OpenStreetMap Overpass API safely (with bbox clamping,
// strict timeouts, and mirror fallback) for named roads, areas/bazaars, buildings/houses,
// and postcodes inside the zone boundary, storing exact lat/lng for zoom >= 16 rendering.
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
		response.Error(w, http.StatusNotFound, "Zone boundary not found — draw and save a zone boundary first")
		return
	}

	// Safety guard: clamp huge district-sized zones around centroid so Overpass never times out.
	clamped := false
	const maxSpan = 0.22 // ~24km max span
	const clampHalf = 0.06
	if (bbox.North - bbox.South) > maxSpan {
		midLat := (bbox.North + bbox.South) / 2.0
		bbox.South = midLat - clampHalf
		bbox.North = midLat + clampHalf
		clamped = true
	}
	if (bbox.East - bbox.West) > maxSpan {
		midLng := (bbox.East + bbox.West) / 2.0
		bbox.West = midLng - clampHalf
		bbox.East = midLng + clampHalf
		clamped = true
	}

	b := fmt.Sprintf("%.6f,%.6f,%.6f,%.6f", bbox.South, bbox.West, bbox.North, bbox.East)
	overpassQuery := fmt.Sprintf(
		`[out:json][timeout:10];(way["highway"]["name"](%s);node["place"]["name"](%s);nwr["addr:housenumber"](%s);way["building"]["name"](%s););out center tags 350;`,
		b, b, b, b,
	)

	parsed, err := queryOverpassWithFallback(r.Context(), overpassQuery)
	if err != nil {
		response.Error(w, http.StatusBadGateway, "OpenStreetMap Overpass timed out or unreachable; try a smaller zone or add entries manually")
		return
	}

	type deepEntry struct {
		Name      string
		NameBn    string
		Highway   string
		EntryType string
		Postcode  string
		Lat       *float64
		Lng       *float64
	}
	seen := make(map[string]deepEntry)
	for _, el := range parsed.Elements {
		tags := el.Tags
		var latPtr, lngPtr *float64
		if el.Lat != nil && el.Lon != nil && !math.IsNaN(*el.Lat) && !math.IsNaN(*el.Lon) {
			la, lo := *el.Lat, *el.Lon
			latPtr, lngPtr = &la, &lo
		} else if el.Center != nil && !math.IsNaN(el.Center.Lat) && !math.IsNaN(el.Center.Lon) {
			la, lo := el.Center.Lat, el.Center.Lon
			latPtr, lngPtr = &la, &lo
		}

		postcode := strings.TrimSpace(tags["addr:postcode"])
		name := ""
		entryType := "road"
		hw := strings.TrimSpace(tags["highway"])

		if houseNum := strings.TrimSpace(tags["addr:housenumber"]); houseNum != "" {
			street := strings.TrimSpace(tags["addr:street"])
			bName := strings.TrimSpace(tags["name"])
			if bName != "" && street != "" {
				name = fmt.Sprintf("%s (%s, %s)", bName, houseNum, street)
			} else if street != "" {
				name = fmt.Sprintf("%s, %s", houseNum, street)
			} else if bName != "" {
				name = fmt.Sprintf("%s #%s", bName, houseNum)
			} else {
				name = "House " + houseNum
			}
			entryType = "building"
			hw = "house"
		} else if place := strings.TrimSpace(tags["place"]); place != "" && strings.TrimSpace(tags["name"]) != "" {
			name = strings.TrimSpace(tags["name"])
			entryType = "area"
			hw = place
		} else if hw != "" && strings.TrimSpace(tags["name"]) != "" {
			name = strings.TrimSpace(tags["name"])
			entryType = "road"
		} else if strings.TrimSpace(tags["building"]) != "" && strings.TrimSpace(tags["name"]) != "" {
			name = strings.TrimSpace(tags["name"])
			entryType = "building"
			hw = strings.TrimSpace(tags["building"])
		} else if postcode != "" {
			name = postcode
			entryType = "postcode"
			hw = "postcode"
		}

		if name == "" {
			continue
		}
		if len(name) > 195 {
			name = name[:195]
		}
		key := strings.ToLower(name)
		if _, ok := seen[key]; !ok {
			seen[key] = deepEntry{
				Name:      name,
				NameBn:    strings.TrimSpace(tags["name:bn"]),
				Highway:   hw,
				EntryType: entryType,
				Postcode:  postcode,
				Lat:       latPtr,
				Lng:       lngPtr,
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
			INSERT INTO zone_road_rules (zone_id, road_name, road_name_bn, highway_type, entry_type, postcode, lat, lng, source, is_active)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, 'overpass', true)
			ON CONFLICT (zone_id, road_name) DO UPDATE SET
				lat = COALESCE(EXCLUDED.lat, zone_road_rules.lat),
				lng = COALESCE(EXCLUDED.lng, zone_road_rules.lng),
				entry_type = EXCLUDED.entry_type,
				postcode = COALESCE(NULLIF(EXCLUDED.postcode, ''), zone_road_rules.postcode)
		`, zoneID, entry.Name, entry.NameBn, entry.Highway, entry.EntryType, entry.Postcode, entry.Lat, entry.Lng)
		if res.Error == nil && res.RowsAffected > 0 {
			inserted++
		}
	}

	var allRoads []ZoneRoadRule
	_ = h.db.WithContext(r.Context()).Where("zone_id = ? AND is_active = true", zoneID).Order("entry_type ASC, road_name ASC").Limit(500).Find(&allRoads).Error

	msg := fmt.Sprintf("Indexed %d roads, areas & house addresses", inserted)
	if clamped {
		msg += " (sampled around zone center for speed)"
	}
	response.Success(w, http.StatusOK, msg, map[string]any{
		"inserted": inserted,
		"total":    len(allRoads),
		"clamped":  clamped,
		"roads":    allRoads,
	})
}

// ── Control Tower & Visual Zone Studio Live Map: Riders + Active Routes ─────

func (h *Handler) AdminListLiveRidersWithRoutes(w http.ResponseWriter, r *http.Request) {
	type liveRiderRow struct {
		ID               uuid.UUID  `gorm:"column:id" json:"id"`
		Name             string     `gorm:"column:name" json:"name"`
		Phone            string     `gorm:"column:phone" json:"phone"`
		VehicleType      string     `gorm:"column:vehicle_type" json:"vehicle_type"`
		IsOnline         bool       `gorm:"column:is_online" json:"is_online"`
		Status           string     `gorm:"column:status" json:"status"`
		ZoneID           *uuid.UUID `gorm:"column:zone_id" json:"zone_id,omitempty"`
		ZoneName         string     `gorm:"column:zone_name" json:"zone_name,omitempty"`
		Lat              *float64   `gorm:"column:lat" json:"lat,omitempty"`
		Lng              *float64   `gorm:"column:lng" json:"lng,omitempty"`
		AssignedLat      *float64   `gorm:"column:assigned_lat" json:"assigned_lat,omitempty"`
		AssignedLng      *float64   `gorm:"column:assigned_lng" json:"assigned_lng,omitempty"`
		AssignedLabel    string     `gorm:"column:assigned_label" json:"assigned_label,omitempty"`
		ActiveOrderCount int        `gorm:"column:active_order_count" json:"active_order_count"`
		MaxCapacity      int        `gorm:"column:max_capacity" json:"max_capacity"`
		OrderID          *uuid.UUID `gorm:"column:order_id" json:"order_id,omitempty"`
		OrderNumber      string     `gorm:"column:order_number" json:"order_number,omitempty"`
		OrderStatus      string     `gorm:"column:order_status" json:"order_status,omitempty"`
		RouteSequence    int        `gorm:"column:route_sequence" json:"route_sequence"`
		PickupName       string     `gorm:"column:pickup_name" json:"pickup_name,omitempty"`
		PickupLat        *float64   `gorm:"column:pickup_lat" json:"pickup_lat,omitempty"`
		PickupLng        *float64   `gorm:"column:pickup_lng" json:"pickup_lng,omitempty"`
		DropoffAddress   string     `gorm:"column:dropoff_address" json:"dropoff_address,omitempty"`
		DropoffLat       *float64   `gorm:"column:dropoff_lat" json:"dropoff_lat,omitempty"`
		DropoffLng       *float64   `gorm:"column:dropoff_lng" json:"dropoff_lng,omitempty"`
	}

	rows := make([]liveRiderRow, 0)
	if err := h.db.WithContext(r.Context()).Raw(`
		SELECT
			d.id,
			COALESCE(NULLIF(TRIM(u.full_name), ''), u.phone, 'Rider') AS name,
			COALESCE(u.phone, '') AS phone,
			COALESCE(d.vehicle_type, 'motorcycle') AS vehicle_type,
			(d.status IN ('online', 'busy')) AS is_online,
			COALESCE(d.status, 'offline') AS status,
			d.zone_id,
			COALESCE(z.name, '') AS zone_name,
			COALESCE(
				CASE
					WHEN d.current_location IS NOT NULL
					 AND d.status IN ('online', 'busy')
					 AND d.last_location_update IS NOT NULL
					 AND d.last_location_update > NOW() - INTERVAL '30 minutes'
					 AND (d.assigned_at IS NULL OR d.last_location_update > d.assigned_at)
					THEN ST_Y(d.current_location::geometry)
				END,
				d.assigned_lat,
				CASE WHEN z.boundary IS NOT NULL THEN ST_Y(ST_Centroid(z.boundary::geometry)) END,
				d.base_lat,
				CASE WHEN d.current_location IS NOT NULL AND d.zone_id IS NULL THEN ST_Y(d.current_location::geometry) END
			) AS lat,
			COALESCE(
				CASE
					WHEN d.current_location IS NOT NULL
					 AND d.status IN ('online', 'busy')
					 AND d.last_location_update IS NOT NULL
					 AND d.last_location_update > NOW() - INTERVAL '30 minutes'
					 AND (d.assigned_at IS NULL OR d.last_location_update > d.assigned_at)
					THEN ST_X(d.current_location::geometry)
				END,
				d.assigned_lng,
				CASE WHEN z.boundary IS NOT NULL THEN ST_X(ST_Centroid(z.boundary::geometry)) END,
				d.base_lng,
				CASE WHEN d.current_location IS NOT NULL AND d.zone_id IS NULL THEN ST_X(d.current_location::geometry) END
			) AS lng,
			d.assigned_lat,
			d.assigned_lng,
			COALESCE(d.assigned_label, '') AS assigned_label,
			COALESCE(cnt.active_cnt, 0) AS active_order_count,
			GREATEST(COALESCE(d.max_concurrent_orders, 3), 1) AS max_capacity,
			ao.id AS order_id,
			COALESCE(ao.order_number, '') AS order_number,
			COALESCE(ao.status, '') AS order_status,
			COALESCE(ao.route_sequence, 0) AS route_sequence,
			COALESCE(ao.pickup_name, '') AS pickup_name,
			ao.pickup_lat,
			ao.pickup_lng,
			COALESCE(ao.dropoff_address, '') AS dropoff_address,
			ao.dropoff_lat,
			ao.dropoff_lng
		FROM drivers d
		LEFT JOIN users u ON u.id = d.user_id
		LEFT JOIN zones z ON z.id = d.zone_id
		LEFT JOIN LATERAL (
			SELECT COUNT(*)::int AS active_cnt
			FROM orders o2
			WHERE o2.driver_id = d.id
			  AND o2.status NOT IN ('delivered', 'cancelled', 'refunded')
			  AND o2.archived_at IS NULL
		) cnt ON true
		LEFT JOIN LATERAL (
			SELECT
				o.id,
				o.order_number,
				o.status,
				COALESCE(o.route_sequence, 0) AS route_sequence,
				COALESCE(m.business_name, '') AS pickup_name,
				CASE WHEN m.location IS NOT NULL THEN ST_Y(m.location::geometry) END AS pickup_lat,
				CASE WHEN m.location IS NOT NULL THEN ST_X(m.location::geometry) END AS pickup_lng,
				COALESCE(o.delivery_address, '') AS dropoff_address,
				COALESCE(o.delivery_lat, CASE WHEN o.delivery_location IS NOT NULL THEN ST_Y(o.delivery_location::geometry) END) AS dropoff_lat,
				COALESCE(o.delivery_lng, CASE WHEN o.delivery_location IS NOT NULL THEN ST_X(o.delivery_location::geometry) END) AS dropoff_lng
			FROM orders o
			LEFT JOIN merchants m ON m.id = o.merchant_id
			WHERE o.driver_id = d.id
			  AND o.status NOT IN ('delivered', 'cancelled', 'refunded')
			  AND o.archived_at IS NULL
			ORDER BY o.route_sequence ASC, o.created_at ASC
			LIMIT 1
		) ao ON true
		WHERE d.deleted_at IS NULL
		ORDER BY (ao.id IS NOT NULL) DESC, (d.status IN ('online', 'busy')) DESC, d.updated_at DESC
		LIMIT 200
	`).Scan(&rows).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load live riders")
		return
	}

	response.Success(w, http.StatusOK, "Live riders retrieved", rows)
}

func (h *Handler) AdminListUnassignedOrdersForMap(w http.ResponseWriter, r *http.Request) {
	type unassignedOrderPin struct {
		ID              uuid.UUID `gorm:"column:id" json:"id"`
		Kind            string    `gorm:"column:kind" json:"kind"`
		OrderNumber     string    `gorm:"column:order_number" json:"order_number"`
		Status          string    `gorm:"column:status" json:"status"`
		MerchantName    string    `gorm:"column:merchant_name" json:"merchant_name"`
		CustomerName    string    `gorm:"column:customer_name" json:"customer_name"`
		DeliveryAddress string    `gorm:"column:delivery_address" json:"delivery_address"`
		PickupLat       *float64  `gorm:"column:pickup_lat" json:"pickup_lat,omitempty"`
		PickupLng       *float64  `gorm:"column:pickup_lng" json:"pickup_lng,omitempty"`
		DropoffLat      *float64  `gorm:"column:dropoff_lat" json:"dropoff_lat,omitempty"`
		DropoffLng      *float64  `gorm:"column:dropoff_lng" json:"dropoff_lng,omitempty"`
		TotalAmount     int64     `gorm:"column:total_amount" json:"total_amount"`
		Currency        string    `gorm:"column:currency" json:"currency"`
		ItemCount       int       `gorm:"column:item_count" json:"item_count"`
		CreatedAt       time.Time `gorm:"column:created_at" json:"created_at"`
	}
	rows := make([]unassignedOrderPin, 0)
	if err := h.db.WithContext(r.Context()).Raw(`
		SELECT * FROM (
			SELECT
				o.id,
				'order' AS kind,
				COALESCE(NULLIF(o.order_number, ''), 'ORD-' || UPPER(LEFT(o.id::text, 6))) AS order_number,
				o.status,
				COALESCE(NULLIF(m.business_name, ''), 'Store') AS merchant_name,
				COALESCE(NULLIF(o.customer_name_override, ''), NULLIF(u.full_name, ''), 'Customer') AS customer_name,
				COALESCE(o.delivery_address, '') AS delivery_address,
				CASE WHEN m.location IS NOT NULL THEN ST_Y(m.location::geometry) END AS pickup_lat,
				CASE WHEN m.location IS NOT NULL THEN ST_X(m.location::geometry) END AS pickup_lng,
				COALESCE(o.delivery_lat, CASE WHEN o.delivery_location IS NOT NULL THEN ST_Y(o.delivery_location::geometry) END) AS dropoff_lat,
				COALESCE(o.delivery_lng, CASE WHEN o.delivery_location IS NOT NULL THEN ST_X(o.delivery_location::geometry) END) AS dropoff_lng,
				COALESCE(o.total_amount, 0)::bigint AS total_amount,
				COALESCE(NULLIF(o.currency, ''), 'BDT') AS currency,
				COALESCE(ic.item_count, 0)::int AS item_count,
				o.created_at
			FROM orders o
			LEFT JOIN merchants m ON m.id = o.merchant_id
			LEFT JOIN users u ON u.id = o.user_id
			LEFT JOIN LATERAL (
				SELECT COALESCE(SUM(GREATEST(COALESCE(oi.quantity, 1), 1)), 0)::int AS item_count
				FROM order_items oi
				WHERE oi.order_id = o.id
			) ic ON true
			WHERE o.driver_id IS NULL
			  AND o.archived_at IS NULL
			  AND o.order_type IN ('delivery', 'scheduled')
			  AND o.status IN ('pending', 'confirmed', 'preparing', 'ready_for_pickup')

			UNION ALL

			SELECT
				rt.id,
				'ride' AS kind,
				'RID-' || UPPER(LEFT(rt.id::text, 6)) AS order_number,
				rt.status,
				COALESCE(NULLIF(rt.pickup_address, ''), 'Ride Pickup') AS merchant_name,
				COALESCE(NULLIF(ru.full_name, ''), NULLIF(ru.phone, ''), 'Passenger') AS customer_name,
				COALESCE(NULLIF(rt.dropoff_address, ''), '') AS delivery_address,
				CASE WHEN rt.pickup_location IS NOT NULL THEN ST_Y(rt.pickup_location::geometry) END AS pickup_lat,
				CASE WHEN rt.pickup_location IS NOT NULL THEN ST_X(rt.pickup_location::geometry) END AS pickup_lng,
				CASE WHEN rt.dropoff_location IS NOT NULL THEN ST_Y(rt.dropoff_location::geometry) END AS dropoff_lat,
				CASE WHEN rt.dropoff_location IS NOT NULL THEN ST_X(rt.dropoff_location::geometry) END AS dropoff_lng,
				COALESCE(rt.total_fare, 0)::bigint AS total_amount,
				COALESCE(NULLIF(rt.currency, ''), 'BDT') AS currency,
				0::int AS item_count,
				rt.created_at
			FROM ride_trips rt
			LEFT JOIN users ru ON ru.id = rt.rider_id
			WHERE rt.driver_id IS NULL
			  AND rt.status IN ('requested', 'searching', 'pending')
		) candidates
		ORDER BY created_at DESC
		LIMIT 100
	`).Scan(&rows).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load unassigned orders")
		return
	}
	response.Success(w, http.StatusOK, "Unassigned orders retrieved", rows)
}

func (h *Handler) AdminListZonesOverlay(w http.ResponseWriter, r *http.Request) {
	type zoneOverlay struct {
		ID      uuid.UUID       `gorm:"column:id" json:"id"`
		Name    string          `gorm:"column:name" json:"name"`
		Type    string          `gorm:"column:type" json:"type"`
		GeoJSON json.RawMessage `gorm:"column:geojson" json:"geojson"`
	}
	var rows []zoneOverlay
	gc := middleware.GetGeoContext(r)
	var err error
	if gc != nil && !gc.IsGlobal && gc.CountryID != uuid.Nil {
		err = h.db.WithContext(r.Context()).Raw(`
			SELECT id, name, COALESCE(type, 'area') AS type, ST_AsGeoJSON(boundary::geometry)::jsonb AS geojson
			FROM zones
			WHERE is_active = true AND boundary IS NOT NULL AND country_id = ?
			ORDER BY name ASC
		`, gc.CountryID).Scan(&rows).Error
	} else {
		err = h.db.WithContext(r.Context()).Raw(`
			SELECT id, name, COALESCE(type, 'area') AS type, ST_AsGeoJSON(boundary::geometry)::jsonb AS geojson
			FROM zones
			WHERE is_active = true AND boundary IS NOT NULL
			ORDER BY name ASC
		`).Scan(&rows).Error
	}
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load zone overlays")
		return
	}
	if rows == nil {
		rows = []zoneOverlay{}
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
		ZoneID *uuid.UUID `json:"zone_id"`
		Lat    *float64   `json:"lat"`
		Lng    *float64   `json:"lng"`
		Label  string     `json:"label"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if (req.ZoneID == nil || *req.ZoneID == uuid.Nil) && (req.Lat == nil || req.Lng == nil) {
		response.Error(w, http.StatusBadRequest, "Provide either zone_id or lat/lng coordinates")
		return
	}

	var zoneInfo struct {
		Name string   `gorm:"column:name"`
		Lat  *float64 `gorm:"column:lat"`
		Lng  *float64 `gorm:"column:lng"`
	}
	if req.ZoneID != nil && *req.ZoneID != uuid.Nil {
		if err := h.db.WithContext(r.Context()).Raw(`
			SELECT
				name,
				CASE WHEN boundary IS NOT NULL THEN ST_Y(ST_Centroid(boundary::geometry)) END AS lat,
				CASE WHEN boundary IS NOT NULL THEN ST_X(ST_Centroid(boundary::geometry)) END AS lng
			FROM zones WHERE id = ? LIMIT 1
		`, *req.ZoneID).Scan(&zoneInfo).Error; err != nil || zoneInfo.Name == "" {
			response.Error(w, http.StatusNotFound, "Target zone not found")
			return
		}
	}
	zoneName := zoneInfo.Name

	now := time.Now().UTC()
	updates := map[string]any{
		"zone_id":    req.ZoneID,
		"updated_at": now,
	}
	if req.Lat != nil && req.Lng != nil {
		updates["assigned_lat"] = *req.Lat
		updates["assigned_lng"] = *req.Lng
		updates["assigned_at"] = now
		lbl := strings.TrimSpace(req.Label)
		if lbl == "" {
			if zoneName != "" {
				lbl = fmt.Sprintf("Pinned in %s", zoneName)
			} else {
				lbl = fmt.Sprintf("Pinned (%.4f, %.4f)", *req.Lat, *req.Lng)
			}
		}
		updates["assigned_label"] = lbl
		updates["base_lat"] = *req.Lat
		updates["base_lng"] = *req.Lng
		updates["base_zone_name"] = lbl
		updates["base_zone_set_at"] = now
	} else {
		// Clear any old cross-city/out-of-zone custom pin so rider stations cleanly inside the newly assigned zone
		updates["assigned_lat"] = nil
		updates["assigned_lng"] = nil
		updates["assigned_label"] = ""
		updates["assigned_at"] = now
		if zoneInfo.Lat != nil && zoneInfo.Lng != nil {
			updates["base_lat"] = *zoneInfo.Lat
			updates["base_lng"] = *zoneInfo.Lng
			updates["base_zone_name"] = zoneName
			updates["base_zone_set_at"] = now
		}
	}

	res := h.db.WithContext(r.Context()).Table("drivers").
		Where("id = ? AND deleted_at IS NULL", driverID).
		Updates(updates)
	if res.Error != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to update driver zone")
		return
	}
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Rider not found")
		return
	}

	// Best-effort sync into driver_zones junction if present
	if req.ZoneID != nil && *req.ZoneID != uuid.Nil {
		_ = h.db.WithContext(r.Context()).Exec(`
			DELETE FROM driver_zones WHERE driver_id = ? AND is_primary = true AND zone_id <> ?
		`, driverID, *req.ZoneID)
		_ = h.db.WithContext(r.Context()).Exec(`
			INSERT INTO driver_zones (driver_id, zone_id, is_primary)
			VALUES (?, ?, true)
			ON CONFLICT (driver_id, zone_id) DO UPDATE SET is_primary = true
		`, driverID, *req.ZoneID)
	} else {
		_ = h.db.WithContext(r.Context()).Exec(`
			DELETE FROM driver_zones WHERE driver_id = ? AND is_primary = true
		`, driverID)
	}

	response.Success(w, http.StatusOK, "Rider reassigned to zone", map[string]any{
		"driver_id": driverID,
		"zone_id":   req.ZoneID,
		"zone_name": zoneName,
	})
}

// AdminPinpointDriverPosition pins a rider to ANY map coordinate (inside any zone or out-of-zone).
// Auto-detects enclosing PostGIS zone when zone_id is omitted; sets zone_id = NULL when outside all zones.
// Emits a live `driver_repositioned` notification so the rider sees an animated standby route.
func (h *Handler) AdminPinpointDriverPosition(w http.ResponseWriter, r *http.Request) {
	driverID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid driver ID")
		return
	}
	var req struct {
		Lat    float64    `json:"lat"`
		Lng    float64    `json:"lng"`
		ZoneID *uuid.UUID `json:"zone_id"`
		Label  string     `json:"label"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	if req.Lat < -90 || req.Lat > 90 || req.Lng < -180 || req.Lng > 180 || (req.Lat == 0 && req.Lng == 0) {
		response.Error(w, http.StatusBadRequest, "Valid lat and lng coordinates are required")
		return
	}

	var drvInfo struct {
		ID         uuid.UUID `gorm:"column:id"`
		UserID     uuid.UUID `gorm:"column:user_id"`
		HasLiveGPS bool      `gorm:"column:has_live_gps"`
	}
	if err := h.db.WithContext(r.Context()).Raw(`
		SELECT id, user_id, (current_location IS NOT NULL) AS has_live_gps
		FROM drivers WHERE id = ? AND deleted_at IS NULL LIMIT 1
	`, driverID).Scan(&drvInfo).Error; err != nil || drvInfo.ID == uuid.Nil {
		response.Error(w, http.StatusNotFound, "Rider not found")
		return
	}

	var resolvedZoneID *uuid.UUID
	var resolvedZoneName string
	if req.ZoneID != nil && *req.ZoneID != uuid.Nil {
		var zName string
		if err := h.db.WithContext(r.Context()).Raw("SELECT name FROM zones WHERE id = ? LIMIT 1", *req.ZoneID).Scan(&zName).Error; err == nil && zName != "" {
			resolvedZoneID = req.ZoneID
			resolvedZoneName = zName
		}
	} else {
		var enclosing struct {
			ID   uuid.UUID `gorm:"column:id"`
			Name string    `gorm:"column:name"`
		}
		if err := h.db.WithContext(r.Context()).Raw(`
			SELECT id, name
			FROM zones
			WHERE is_active = true
			  AND boundary IS NOT NULL
			  AND ST_Contains(boundary::geometry, ST_SetSRID(ST_MakePoint(?, ?), 4326))
			ORDER BY ST_Area(boundary::geometry) ASC
			LIMIT 1
		`, req.Lng, req.Lat).Scan(&enclosing).Error; err == nil && enclosing.ID != uuid.Nil {
			zid := enclosing.ID
			resolvedZoneID = &zid
			resolvedZoneName = enclosing.Name
		}
	}

	label := strings.TrimSpace(req.Label)
	if label == "" {
		if resolvedZoneName != "" {
			label = fmt.Sprintf("Pinned in %s", resolvedZoneName)
		} else {
			label = "Pinned Out-of-Zone"
		}
	}
	if len(label) > 155 {
		label = label[:155]
	}

	now := time.Now().UTC()
	updates := map[string]any{
		"zone_id":          resolvedZoneID,
		"assigned_lat":     req.Lat,
		"assigned_lng":     req.Lng,
		"assigned_label":   label,
		"assigned_at":      now,
		"base_lat":         req.Lat,
		"base_lng":         req.Lng,
		"base_zone_name":   label,
		"base_zone_set_at": now,
		"updated_at":       now,
	}
	if err := h.db.WithContext(r.Context()).Table("drivers").Where("id = ?", driverID).Updates(updates).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to update rider position")
		return
	}

	// Sync driver_zones primary entry cleanly
	if resolvedZoneID != nil {
		_ = h.db.WithContext(r.Context()).Exec(`
			DELETE FROM driver_zones WHERE driver_id = ? AND is_primary = true AND zone_id <> ?
		`, driverID, *resolvedZoneID)
		_ = h.db.WithContext(r.Context()).Exec(`
			INSERT INTO driver_zones (driver_id, zone_id, is_primary)
			VALUES (?, ?, true)
			ON CONFLICT (driver_id, zone_id) DO UPDATE SET is_primary = true
		`, driverID, *resolvedZoneID)
	} else {
		_ = h.db.WithContext(r.Context()).Exec(`
			DELETE FROM driver_zones WHERE driver_id = ? AND is_primary = true
		`, driverID)
	}

	// Emit real-time WS + push notification to the rider
	if drvInfo.UserID != uuid.Nil {
		body := fmt.Sprintf("Dispatch pinned your standby location to %s (%.4f, %.4f).", label, req.Lat, req.Lng)
		notifData := map[string]any{
			"driver_id":      driverID.String(),
			"assigned_lat":   req.Lat,
			"assigned_lng":   req.Lng,
			"assigned_label": label,
			"zone_name":      resolvedZoneName,
			"out_of_zone":    resolvedZoneID == nil,
		}
		if resolvedZoneID != nil {
			notifData["zone_id"] = resolvedZoneID.String()
		}
		h.sendDispatchNotification(r.Context(), drvInfo.UserID, "driver_repositioned",
			"New Standby Location Assigned",
			body,
			notifData,
		)
	}

	response.Success(w, http.StatusOK, "Rider position updated", map[string]any{
		"driver_id":      driverID,
		"zone_id":        resolvedZoneID,
		"zone_name":      resolvedZoneName,
		"out_of_zone":    resolvedZoneID == nil,
		"assigned_lat":   req.Lat,
		"assigned_lng":   req.Lng,
		"assigned_label": label,
		"assigned_at":    now,
	})
}
