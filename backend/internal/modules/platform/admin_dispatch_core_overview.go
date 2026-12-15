package platform

import (
	"fmt"
	"math"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/modules/logistics"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

const (
	dispatchCoreActiveCap     = 300 // max active items per list
	dispatchCoreRecentDone    = 30  // finished items of the last 24 h per list
	dispatchCoreDriverListCap = 200
)

// ── Drivers ─────────────────────────────────────────────────────────────────

type dispatchCoreDriverRow struct {
	ID                   uuid.UUID  `gorm:"column:id" json:"id"`
	UserID               uuid.UUID  `gorm:"column:user_id" json:"user_id"`
	Status               string     `gorm:"column:status" json:"status"`
	IsVerified           bool       `gorm:"column:is_verified" json:"is_verified"`
	FullName             string     `gorm:"column:full_name" json:"full_name"`
	Phone                string     `gorm:"column:phone" json:"phone"`
	VehicleType          string     `gorm:"column:vehicle_type" json:"vehicle_type"`
	VehicleNumber        string     `gorm:"column:vehicle_number" json:"vehicle_number"`
	RatingAvg            float64    `gorm:"column:rating_avg" json:"rating_avg"`
	TotalDeliveries      int        `gorm:"column:total_deliveries" json:"total_deliveries"`
	Lat                  *float64   `gorm:"column:lat" json:"lat"`
	Lng                  *float64   `gorm:"column:lng" json:"lng"`
	LastLocationUpdate   *time.Time `gorm:"column:last_location_update" json:"last_location_update"`
	LocationAgeSec       *int       `gorm:"column:location_age_sec" json:"location_age_sec"`
	ActiveOrders         int        `gorm:"column:active_orders" json:"active_orders"`
	ActiveRides          int        `gorm:"column:active_rides" json:"active_rides"`
	ActiveParcels        int        `gorm:"column:active_parcels" json:"active_parcels"`
	ActiveTotal          int        `gorm:"column:active_total" json:"active_total"`
	DistanceKm           *float64   `gorm:"column:distance_km" json:"distance_km"`
	LocationSource       string     `gorm:"column:location_source" json:"location_source"`
	LocationMode         string     `gorm:"column:location_mode" json:"location_mode"`
	FleetType            string     `gorm:"column:fleet_type" json:"fleet_type"`
	MerchantID           *uuid.UUID `gorm:"column:merchant_id" json:"merchant_id,omitempty"`
	MaxWeightKg          float64    `gorm:"column:max_weight_kg" json:"max_weight_kg"`
	MaxConcurrentOrders  int        `gorm:"column:max_concurrent_orders" json:"max_concurrent_orders"`
	HomeZoneID           *uuid.UUID `gorm:"column:home_zone_id" json:"home_zone_id,omitempty"`
	CurrentDropoffZoneID *uuid.UUID `gorm:"column:current_dropoff_zone_id" json:"current_dropoff_zone_id,omitempty"`
	ETAFreeAt            *time.Time `gorm:"column:eta_free_at" json:"eta_free_at,omitempty"`
	IsReturningHome      bool       `gorm:"column:is_returning_home" json:"is_returning_home"`
	LiveStatus           string     `gorm:"-" json:"live_status"`
	MaxCapacity          int        `gorm:"-" json:"max_capacity"`
	AvailableCapacity    int        `gorm:"-" json:"available_capacity"`
	Assignable           bool       `gorm:"-" json:"assignable"`
	UnassignableReason   *string    `gorm:"-" json:"unassignable_reason"`
}

// dispatchCoreDriversSQL selects every live driver with workload counters; %s is the distance expression.
const dispatchCoreDriversSQL = `
	SELECT t.* FROM (
		SELECT d.id, d.user_id, d.status, COALESCE(d.is_verified, false) AS is_verified,
			COALESCE(d.vehicle_type, 'bike') AS vehicle_type,
			COALESCE(d.vehicle_number, '') AS vehicle_number,
			COALESCE(d.rating_avg, 5.0)::float8 AS rating_avg,
			COALESCE(d.total_deliveries, 0) AS total_deliveries,
			COALESCE(u.full_name, 'KAZI Rider') AS full_name,
			COALESCE(u.phone, '') AS phone,
			CASE WHEN d.current_location IS NOT NULL THEN ST_Y(d.current_location::geometry) END AS lat,
			CASE WHEN d.current_location IS NOT NULL THEN ST_X(d.current_location::geometry) END AS lng,
			d.last_location_update,
			CASE WHEN d.last_location_update IS NOT NULL
			     THEN GREATEST(0, EXTRACT(EPOCH FROM (now() - d.last_location_update)))::int END AS location_age_sec,
			CASE
			  WHEN d.last_location_update > now() - interval '5 minutes' THEN 'gps_live'
			  WHEN d.last_location_update > now() - interval '30 minutes' THEN 'gps_stale'
			  WHEN d.base_lat IS NOT NULL THEN 'base_zone'
			  ELSE 'unknown'
			END AS location_source,
			COALESCE(d.location_mode, 'live_gps') AS location_mode,
			COALESCE(d.fleet_type, 'kazi_system') AS fleet_type,
			d.merchant_id,
			COALESCE(d.max_weight_kg, 10.0)::float8 AS max_weight_kg,
			GREATEST(COALESCE(d.max_concurrent_orders, 3), 1) AS max_concurrent_orders,
			COALESCE(d.home_zone_id, d.zone_id) AS home_zone_id,
			d.current_dropoff_zone_id,
			d.eta_free_at,
			(
				EXISTS (
					SELECT 1 FROM driver_return_assignments dra
					WHERE dra.driver_id = d.id AND dra.status IN ('assigned','en_route')
				)
				OR (COALESCE(d.home_zone_id, d.zone_id) IS NOT NULL
				    AND d.current_dropoff_zone_id IS NOT NULL
				    AND COALESCE(d.home_zone_id, d.zone_id) <> d.current_dropoff_zone_id)
			) AS is_returning_home,
			COALESCE(ao.cnt, 0) AS active_orders,
			COALESCE(ar.cnt, 0) AS active_rides,
			COALESCE(ap.cnt, 0) AS active_parcels,
			(COALESCE(ao.cnt, 0) + COALESCE(ar.cnt, 0) + COALESCE(ap.cnt, 0)) AS active_total,
			%s AS distance_km
		FROM drivers d
		LEFT JOIN users u ON u.id = d.user_id
		LEFT JOIN (SELECT driver_id, COUNT(*)::int AS cnt FROM orders
		           WHERE driver_id IS NOT NULL AND status NOT IN ('delivered','cancelled','refunded')
		           GROUP BY driver_id) ao ON ao.driver_id = d.id
		LEFT JOIN (SELECT driver_id, COUNT(*)::int AS cnt FROM ride_trips
		           WHERE driver_id IS NOT NULL AND status NOT IN ('completed','cancelled')
		           GROUP BY driver_id) ar ON ar.driver_id = d.id
		LEFT JOIN (SELECT driver_id, COUNT(*)::int AS cnt FROM parcel_orders
		           WHERE driver_id IS NOT NULL AND status NOT IN ('delivered','cancelled')
		           GROUP BY driver_id) ap ON ap.driver_id = d.id
		WHERE d.deleted_at IS NULL %s
	) t `

const dispatchCoreStatusRank = `CASE t.status WHEN 'online' THEN 1 WHEN 'busy' THEN 2 WHEN 'offline' THEN 3 ELSE 4 END`

// dispatchCoreDecorate fills capacity, live_status, assignable / unassignable_reason and rounds the distance.
func dispatchCoreDecorate(rows []dispatchCoreDriverRow, cfg dispatchCapacityConfig, entityType string) {
	for i := range rows {
		d := &rows[i]
		d.Assignable = true
		d.LiveStatus = logistics.ComputeLiveStatus(d.Status, d.ActiveTotal)
		if d.FleetType == "" {
			d.FleetType = logistics.FleetTypeKaziSystem
		}
		if d.MaxWeightKg <= 0 {
			d.MaxWeightKg = logistics.DefaultMaxWeightKgForVehicle(d.VehicleType)
		}
		limit := cfg.limitFor(d.VehicleType, entityType)
		if entityType != "ride" && d.MaxConcurrentOrders > 0 {
			limit = d.MaxConcurrentOrders
		}
		d.MaxCapacity = limit
		avail := limit - d.ActiveTotal
		if avail < 0 {
			avail = 0
		}
		d.AvailableCapacity = avail

		switch {
		case d.Status == "suspended":
			s := dispatchCoreBi("Rider is suspended", "")
			d.Assignable, d.UnassignableReason = false, &s
		case !d.IsVerified:
			s := dispatchCoreBi("Rider is not verified", "")
			d.Assignable, d.UnassignableReason = false, &s
		case d.ActiveTotal >= limit:
			s := dispatchCoreBi(
				fmt.Sprintf("Rider is at full capacity (%d/%d jobs)", d.ActiveTotal, limit),
				"",
			)
			d.Assignable, d.UnassignableReason = false, &s
		}
		if d.DistanceKm != nil {
			v := math.Round(*d.DistanceKm*100) / 100
			d.DistanceKm = &v
		}
	}
}

// ── Feeds (orders / rides / parcels) ────────────────────────────────────────

const dispatchCoreOrdersBase = `
	SELECT o.id, o.order_number, o.status, o.driver_id, o.total_amount, o.payment_method,
		COALESCE(NULLIF(o.currency, ''), 'BDT') AS currency,
		o.confirmed_at, o.preparing_at, o.ready_at, o.picked_up_at, o.delivered_at, o.cancelled_at,
		COALESCE(o.order_type, 'delivery') AS order_type,
		COALESCE(o.delivery_address, '') AS delivery_address,
		CASE WHEN o.delivery_location IS NOT NULL THEN ST_Y(o.delivery_location::geometry) END AS delivery_lat,
		CASE WHEN o.delivery_location IS NOT NULL THEN ST_X(o.delivery_location::geometry) END AS delivery_lng,
		CASE WHEN m.location IS NOT NULL THEN ST_Y(m.location::geometry) END AS merchant_lat,
		CASE WHEN m.location IS NOT NULL THEN ST_X(m.location::geometry) END AS merchant_lng,
		CASE WHEN o.driver_id IS NOT NULL AND d.current_location IS NOT NULL THEN ST_Y(d.current_location::geometry) END AS rider_lat,
		CASE WHEN o.driver_id IS NOT NULL AND d.current_location IS NOT NULL THEN ST_X(d.current_location::geometry) END AS rider_lng,
		CASE WHEN o.driver_id IS NOT NULL AND d.current_location IS NOT NULL THEN d.last_location_update END AS rider_location_updated_at,
		(COALESCE(o.metadata->>'handover_pin', '') <> '' OR COALESCE(o.metadata->>'delivery_otp', '') <> '') AS has_codes,
		(COALESCE(o.order_type, 'delivery') IN ('delivery', 'scheduled')) AS requires_rider,
		(COALESCE(o.order_type, 'delivery') IN ('delivery', 'scheduled') AND o.driver_id IS NULL
		 AND o.status NOT IN ('pending', 'delivered', 'cancelled', 'refunded')) AS awaiting_rider,
		o.created_at,
		COALESCE(cu.full_name, 'Customer') AS customer_name,
		COALESCE(cu.phone, '') AS customer_phone,
		COALESCE(m.business_name, 'Store') AS merchant_name,
		COALESCE(du.full_name, '') AS driver_name,
		COALESCE(du.phone, '') AS driver_phone
	FROM orders o
	LEFT JOIN users cu ON cu.id = o.user_id
	LEFT JOIN merchants m ON m.id = o.merchant_id
	LEFT JOIN drivers d ON d.id = o.driver_id
	LEFT JOIN users du ON du.id = d.user_id`

const dispatchCoreRidesBase = `
	SELECT rt.id, rt.rider_id, rt.driver_id, rt.vehicle_type, rt.status,
		rt.total_fare, rt.payment_method,
		COALESCE(rt.pickup_address, '') AS pickup_address,
		COALESCE(rt.dropoff_address, '') AS dropoff_address,
		ST_Y(rt.pickup_location::geometry) AS pickup_lat,
		ST_X(rt.pickup_location::geometry) AS pickup_lng,
		ST_Y(rt.dropoff_location::geometry) AS dropoff_lat,
		ST_X(rt.dropoff_location::geometry) AS dropoff_lng,
		COALESCE(rt.distance_meters, 0) AS distance_meters,
		(COALESCE(rt.metadata->>'start_pin', '') <> '') AS has_codes,
		TRUE AS requires_rider,
		(rt.driver_id IS NULL AND rt.status NOT IN ('completed', 'cancelled')) AS awaiting_rider,
		rt.created_at,
		CASE
			WHEN rt.metadata->>'booked_by_admin' = 'true'
			 AND NULLIF(rt.metadata->>'customer_phone', '') IS NOT NULL
			 AND COALESCE(ru.phone, '') <> rt.metadata->>'customer_phone'
			THEN 'Phone Booking (' || (rt.metadata->>'customer_phone') || ')'
			ELSE COALESCE(ru.full_name, 'Passenger')
		END AS passenger_name,
		COALESCE(NULLIF(rt.metadata->>'customer_phone', ''), ru.phone, '') AS passenger_phone,
		COALESCE(du.full_name, '') AS driver_name,
		COALESCE(du.phone, '') AS driver_phone,
		COALESCE(d.vehicle_number, '') AS driver_vehicle_number
	FROM ride_trips rt
	LEFT JOIN users ru ON ru.id = rt.rider_id
	LEFT JOIN drivers d ON d.id = rt.driver_id
	LEFT JOIN users du ON du.id = d.user_id`

// parcels reuse the shared select (which carries the PINs); the wrapper adds flags, Go strips the secrets.
const dispatchCoreParcelExtras = `,
	(COALESCE(q.pickup_pin, '') <> '' OR COALESCE(q.delivery_otp, '') <> '') AS has_codes,
	TRUE AS requires_rider,
	(q.driver_id IS NULL AND q.status NOT IN ('delivered', 'cancelled')) AS awaiting_rider`

type dispatchCoreFeed struct {
	kind      string
	base      string
	alias     string // table alias used in base
	doneAt    string // finished-time expression (alias-qualified)
	extras    string
	stripKeys []string
	search    []string // columns the board search looks in (the same fields the screen shows)
}

var dispatchCoreFeeds = []dispatchCoreFeed{
	{kind: "orders", base: dispatchCoreOrdersBase, alias: "o", doneAt: "o.updated_at", stripKeys: nil,
		search: []string{"o.id::text", "o.order_number", "cu.full_name", "cu.phone", "m.business_name", "o.delivery_address", "du.full_name", "du.phone"}},
	{kind: "rides", base: dispatchCoreRidesBase, alias: "rt", doneAt: "COALESCE(rt.completed_at, rt.cancelled_at, rt.created_at)",
		search: []string{"rt.id::text", "ru.full_name", "ru.phone", "rt.pickup_address", "rt.dropoff_address", "du.full_name", "du.phone"}},
	{kind: "parcels", base: parcelSelectWithDriverSQL, alias: "p", doneAt: "p.updated_at",
		extras: dispatchCoreParcelExtras, stripKeys: []string{"pickup_pin", "delivery_otp"},
		search: []string{"p.id::text", "p.tracking_code", "p.sender_name", "p.sender_phone", "p.receiver_name", "p.receiver_phone", "p.pickup_address", "p.dropoff_address", "du.full_name", "du.phone"}},
}

var dispatchCoreSearchPrefix = regexp.MustCompile(`(?i)^(ord-?|rid-?|prc-?|#)`)

// dispatchCoreSearchTerm cleans what the dispatcher typed ("ORD-12", "#12") the way the screen does.
func dispatchCoreSearchTerm(raw string) string {
	term := strings.TrimSpace(dispatchCoreSearchPrefix.ReplaceAllString(strings.TrimSpace(raw), ""))
	if r := []rune(term); len(r) > 80 {
		term = string(r[:80])
	}
	return term
}

func (f dispatchCoreFeed) entityType() string {
	return strings.TrimSuffix(f.kind, "s")
}

// sql builds: all active rows (cap+1 to detect truncation) UNION the latest finished rows of 24 h.
// query builds the feed's SQL with the arguments in the order its placeholders appear.
func (f dispatchCoreFeed) query(search string, area dispatchArea) (string, []interface{}) {
	points := map[string]string{"orders": dispatchOrderPickupPoint, "rides": dispatchRidePickupPoint, "parcels": dispatchParcelPickupPoint}
	areaSQL, areaArgs := area.condition(points[f.kind])
	var args []interface{}
	part := append([]interface{}{}, areaArgs...)
	if search != "" {
		like := "%" + strings.NewReplacer(`\`, `\`, `%`, `\%`, `_`, `\_`).Replace(search) + "%"
		for range f.search {
			part = append(part, like)
		}
	}
	args = append(append(args, part...), part...) // active part, then finished part
	return f.sql(search != "", areaSQL), args
}

func (f dispatchCoreFeed) sql(searching bool, areaSQL string) string {
	term := quoteList(dispatchCoreTerminal[f.entityType()])
	piece := func(where, order string, limit int) string {
		where += areaSQL
		if searching {
			// searched in the database, so a job outside the display cap can still be found
			where += " AND (" + strings.Join(f.search, " ILIKE ? OR ") + " ILIKE ?)"
		}
		inner := fmt.Sprintf("%s WHERE %s ORDER BY %s LIMIT %d", f.base, where, order, limit)
		if f.extras == "" {
			return "(" + inner + ")"
		}
		return "(SELECT q.*" + f.extras + " FROM (" + inner + ") q)"
	}
	// over the cap, keep the jobs that need a dispatcher: no rider first, longest waiting first
	urgent := fmt.Sprintf("(%s.driver_id IS NULL) DESC, %s.created_at ASC", f.alias, f.alias)
	active := piece(fmt.Sprintf("%s.status NOT IN (%s)", f.alias, term), urgent, dispatchCoreActiveCap+1)
	done := piece(fmt.Sprintf("%s.status IN (%s) AND %s >= now() - interval '24 hours' AND %s.archived_at IS NULL", f.alias, term, f.doneAt, f.alias), f.alias+".created_at DESC", dispatchCoreRecentDone)
	// not re-sorted here: load() cuts the least urgent row first, then sorts newest first
	return active + " UNION ALL " + done
}

func sortNewestFirst(rows []map[string]interface{}) {
	sort.SliceStable(rows, func(i, j int) bool {
		a, _ := rows[i]["created_at"].(time.Time)
		b, _ := rows[j]["created_at"].(time.Time)
		return a.After(b)
	})
}

// load runs the feed, strips secrets and applies the active cap. truncated is true when active items were cut.
func (f dispatchCoreFeed) load(db *gorm.DB, search string, area dispatchArea) (rows []map[string]interface{}, truncated bool, err error) {
	var raw []map[string]interface{}
	query, args := f.query(search, area)
	if err = db.Raw(query, args...).Scan(&raw).Error; err != nil {
		return nil, false, err
	}
	eType := f.entityType()
	rows = make([]map[string]interface{}, 0, len(raw))
	active := 0
	for _, row := range raw {
		st, _ := row["status"].(string)
		if !dispatchCoreIsTerminal(eType, st) {
			if active >= dispatchCoreActiveCap {
				truncated = true
				continue
			}
			active++
		}
		for _, k := range f.stripKeys {
			delete(row, k)
		}
		rows = append(rows, row)
	}
	sortNewestFirst(rows)
	return rows, truncated, nil
}

// ── Stats ───────────────────────────────────────────────────────────────────

type dispatchCoreStats struct {
	OnlineDrivers     int `gorm:"column:online_drivers" json:"online_drivers"`
	BusyDrivers       int `gorm:"column:busy_drivers" json:"busy_drivers"`
	OfflineDrivers    int `gorm:"column:offline_drivers" json:"offline_drivers"`
	TotalDrivers      int `gorm:"column:total_drivers" json:"total_drivers"`
	UnassignedOrders  int `gorm:"column:unassigned_orders" json:"unassigned_orders"`
	UnassignedRides   int `gorm:"column:unassigned_rides" json:"unassigned_rides"`
	UnassignedParcels int `gorm:"column:unassigned_parcels" json:"unassigned_parcels"`
}

// Unassigned counts use the unified "awaiting rider" definition shared with the bookings page.
const dispatchCoreStatsTemplate = `
	SELECT
		(SELECT COUNT(*) FILTER (WHERE status = 'online') FROM drivers WHERE deleted_at IS NULL)::int AS online_drivers,
		(SELECT COUNT(*) FILTER (WHERE status = 'busy') FROM drivers WHERE deleted_at IS NULL)::int AS busy_drivers,
		(SELECT COUNT(*) FILTER (WHERE status = 'offline') FROM drivers WHERE deleted_at IS NULL)::int AS offline_drivers,
		(SELECT COUNT(*) FROM drivers WHERE deleted_at IS NULL)::int AS total_drivers,
		(SELECT COUNT(*) FROM orders o LEFT JOIN merchants m ON m.id = o.merchant_id
		   WHERE o.driver_id IS NULL AND COALESCE(o.order_type, 'delivery') IN ('delivery', 'scheduled')
		   AND o.status NOT IN ('pending', 'delivered', 'cancelled', 'refunded')%s)::int AS unassigned_orders,
		(SELECT COUNT(*) FROM ride_trips rt WHERE rt.driver_id IS NULL AND rt.status NOT IN ('completed', 'cancelled')%s)::int AS unassigned_rides,
		(SELECT COUNT(*) FROM parcel_orders p WHERE p.driver_id IS NULL AND p.status NOT IN ('delivered', 'cancelled')%s)::int AS unassigned_parcels`

// dispatchCoreStatsQuery counts waiting jobs inside the area; rider counts stay platform-wide.
func dispatchCoreStatsQuery(area dispatchArea) (string, []interface{}) {
	orders, args := area.condition(dispatchOrderPickupPoint)
	rides, rideArgs := area.condition(dispatchRidePickupPoint)
	parcels, parcelArgs := area.condition(dispatchParcelPickupPoint)
	args = append(append(args, rideArgs...), parcelArgs...)
	return fmt.Sprintf(dispatchCoreStatsTemplate, orders, rides, parcels), args
}

// ── Handlers ────────────────────────────────────────────────────────────────

func (h *Handler) GetAdminDispatchOverview(w http.ResponseWriter, r *http.Request) {
	db := h.db.WithContext(r.Context())

	access := dispatchAccessFrom(r.Context())
	ownRiders, ownArgs := access.driverFilter()
	var drivers []dispatchCoreDriverRow
	if err := db.Raw(fmt.Sprintf(dispatchCoreDriversSQL, "NULL::float8", ownRiders)+
		fmt.Sprintf("ORDER BY %s, t.rating_avg DESC LIMIT %d", dispatchCoreStatusRank, dispatchCoreDriverListCap), ownArgs...).Scan(&drivers).Error; err != nil {
		dispatchCoreFail(w, "overview drivers", err)
		return
	}
	overviewCaps := dispatchCoreLoadCapacities(db)
	dispatchCoreDecorate(drivers, overviewCaps, "")
	if drivers == nil {
		drivers = []dispatchCoreDriverRow{}
	}

	lists := map[string][]map[string]interface{}{}
	truncated := map[string]bool{}
	search := dispatchCoreSearchTerm(r.URL.Query().Get("q"))
	area, err := parseDispatchArea(r.URL.Query())
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	area = access.restrict(area)
	for _, f := range dispatchCoreFeeds {
		rows, trunc, err := f.load(db, search, area)
		if err != nil {
			dispatchCoreFail(w, "overview "+f.kind, err)
			return
		}
		lists[f.kind], truncated[f.kind] = rows, trunc
	}

	var stats dispatchCoreStats
	statsSQL, statsArgs := dispatchCoreStatsQuery(area)
	if err := db.Raw(statsSQL, statsArgs...).Scan(&stats).Error; err != nil {
		dispatchCoreFail(w, "overview stats", err)
		return
	}

	if !access.Admin { // rider totals describe only the riders a dispatcher may see
		stats.OnlineDrivers, stats.BusyDrivers, stats.OfflineDrivers, stats.TotalDrivers = 0, 0, 0, len(drivers)
		for _, d := range drivers {
			switch d.Status {
			case "online":
				stats.OnlineDrivers++
			case "busy":
				stats.BusyDrivers++
			case "offline":
				stats.OfflineDrivers++
			}
		}
	}

	response.Success(w, http.StatusOK, "Admin dispatch overview", map[string]interface{}{
		"stats":   stats,
		"drivers": drivers,
		"orders":  lists["orders"],
		"rides":   lists["rides"],
		"parcels": lists["parcels"],
		"meta": map[string]interface{}{
			"generated_at": time.Now().UTC().Format(time.RFC3339),
			"truncated":    truncated,
		},
	})
}

// GetDispatchDrivers is the light-weight rider picker feed, sorted by suitability for an optional entity.
func (h *Handler) GetDispatchDrivers(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	var pt dispatchCorePoint
	hasEntity := q.Get("entity_type") != "" || q.Get("entity_id") != ""
	if hasEntity {
		eType, id, err := dispatchCoreParseEntity(q.Get("entity_type"), q.Get("entity_id"))
		if err != nil {
			dispatchCoreFail(w, "drivers", err)
			return
		}
		pt = dispatchCorePickupPoint(h.db.WithContext(r.Context()), eType, id)
	}

	args := []interface{}{}
	dist := "NULL::float8"
	if pt.known() {
		dist = "ST_Distance(d.current_location, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography) / 1000.0"
		args = append(args, *pt.Lng, *pt.Lat)
	}
	filter := ""
	if text := strings.TrimSpace(q.Get("q")); text != "" {
		filter = "AND (u.full_name ILIKE ? OR u.phone ILIKE ? OR d.vehicle_number ILIKE ?)"
		like := "%" + strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(text) + "%"
		args = append(args, like, like, like)
	}
	ownRiders, ownArgs := dispatchAccessFrom(r.Context()).driverFilter()
	filter += " " + ownRiders
	args = append(args, ownArgs...)
	order := fmt.Sprintf("%s, t.rating_avg DESC", dispatchCoreStatusRank)
	if hasEntity {
		order = fmt.Sprintf(`(t.status <> 'suspended' AND t.is_verified) DESC, %s, t.distance_km ASC NULLS LAST,
			t.active_total ASC, t.rating_avg DESC`, dispatchCoreStatusRank)
	}
	var drivers []dispatchCoreDriverRow
	sql := fmt.Sprintf(dispatchCoreDriversSQL, dist, filter) + fmt.Sprintf("ORDER BY %s LIMIT %d", order, dispatchCoreDriverListCap)
	if err := h.db.WithContext(r.Context()).Raw(sql, args...).Scan(&drivers).Error; err != nil {
		dispatchCoreFail(w, "drivers", err)
		return
	}
	pickerCaps := dispatchCoreLoadCapacities(h.db.WithContext(r.Context()))
	dispatchCoreDecorate(drivers, pickerCaps, q.Get("entity_type"))
	if drivers == nil {
		drivers = []dispatchCoreDriverRow{}
	}
	response.Success(w, http.StatusOK, "Dispatch drivers", map[string]interface{}{
		"drivers":      drivers,
		"generated_at": time.Now().UTC().Format(time.RFC3339),
	})
}

// RevealDispatchCodes returns the PIN/OTP secrets of one booking and writes an audit row first.
func (h *Handler) RevealDispatchCodes(w http.ResponseWriter, r *http.Request) {
	var req struct {
		EntityType string `json:"entity_type"`
		EntityID   string `json:"entity_id"`
	}
	if !dispatchCoreDecode(w, r, &req) {
		return
	}
	eType, id, err := dispatchCoreParseEntity(req.EntityType, req.EntityID)
	if err != nil {
		dispatchCoreFail(w, "reveal", err)
		return
	}
	var sql string
	switch eType {
	case "order":
		sql = `SELECT COALESCE(metadata->>'handover_pin', '') AS handover_pin, COALESCE(metadata->>'delivery_otp', '') AS delivery_otp FROM orders WHERE id = ?`
	case "ride":
		sql = `SELECT COALESCE(metadata->>'start_pin', '') AS start_pin FROM ride_trips WHERE id = ?`
	default:
		sql = `SELECT COALESCE(pickup_pin, '') AS pickup_pin, COALESCE(delivery_otp, '') AS delivery_otp FROM parcel_orders WHERE id = ?`
	}
	var rows []map[string]interface{}
	if err := h.db.WithContext(r.Context()).Raw(sql, id).Scan(&rows).Error; err != nil {
		dispatchCoreFail(w, "reveal", err)
		return
	}
	if len(rows) == 0 {
		dispatchCoreFail(w, "reveal", dispatchCoreErrNotFound())
		return
	}
	codes := map[string]interface{}{}
	for k, v := range rows[0] {
		if s, ok := v.(string); ok && s != "" {
			codes[k] = s
		}
	}
	// No audit row, no secrets.
	if err := h.writeAuditErr(r, "admin.dispatch.reveal_codes", eType, id.String(), map[string]interface{}{
		"entity_type": eType, "entity_id": id, "revealed": len(codes),
	}); err != nil {
		dispatchCoreFail(w, "reveal audit", err)
		return
	}
	response.Success(w, http.StatusOK, "Codes", codes)
}
