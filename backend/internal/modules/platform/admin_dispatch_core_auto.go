package platform

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/modules/logistics"
	"gorm.io/gorm"
)

// dispatchCoreActiveExpr counts a driver's unfinished jobs (alias d must be the drivers row).
const dispatchCoreActiveExpr = `(
	(SELECT COUNT(*) FROM orders WHERE driver_id = d.id AND status NOT IN ('delivered','cancelled','refunded')) +
	(SELECT COUNT(*) FROM ride_trips WHERE driver_id = d.id AND status NOT IN ('completed','cancelled')) +
	(SELECT COUNT(*) FROM parcel_orders WHERE driver_id = d.id AND status NOT IN ('delivered','cancelled'))
)::int`

var (
	dispatchCoreBikeTypes = []string{"bicycle", "motorcycle", "ev_bike", "bike"}
	dispatchCoreCarTypes  = []string{"car", "ev_car", "premium"}
)

type dispatchCorePoint struct {
	Lat *float64 `gorm:"column:lat"`
	Lng *float64 `gorm:"column:lng"`
}

func (p dispatchCorePoint) known() bool { return p.Lat != nil && p.Lng != nil }

// dispatchCorePickupPoint resolves the pickup coordinates of an entity: merchant location for orders,
// pickup_location for rides, pickup_lat/pickup_lng for parcels.
func dispatchCorePickupPoint(db *gorm.DB, eType string, id uuid.UUID) dispatchCorePoint {
	var sql string
	switch eType {
	case "order":
		sql = `SELECT ST_Y(m.location::geometry) AS lat, ST_X(m.location::geometry) AS lng
		       FROM orders o JOIN merchants m ON m.id = o.merchant_id WHERE o.id = ? AND m.location IS NOT NULL LIMIT 1`
	case "ride":
		sql = `SELECT ST_Y(pickup_location::geometry) AS lat, ST_X(pickup_location::geometry) AS lng
		       FROM ride_trips WHERE id = ? AND pickup_location IS NOT NULL`
	case "service":
		// service_bookings does not store pickup coordinates; fall back cleanly to rating/capacity ranking.
		return dispatchCorePoint{}
	default:
		sql = `SELECT pickup_lat AS lat, pickup_lng AS lng FROM parcel_orders WHERE id = ? AND pickup_lat IS NOT NULL AND pickup_lng IS NOT NULL`
	}
	var p dispatchCorePoint
	if err := db.Raw(sql, id).Scan(&p).Error; err != nil || !p.known() || !isValidBangladeshCoord(*p.Lat, *p.Lng) {
		return dispatchCorePoint{}
	}
	return p
}

// dispatchCoreVehicleTypes returns the rider vehicle types that may serve the job.
func dispatchCoreVehicleTypes(eType string, rideVehicle string) []string {
	if eType == "ride" || eType == "parcel" {
		vt := strings.ToLower(strings.TrimSpace(rideVehicle))
		if vt == "car" || vt == "premium" {
			return dispatchCoreCarTypes
		}
	}
	return dispatchCoreBikeTypes
}

type dispatchCoreCandidate struct {
	ID            uuid.UUID `gorm:"column:id"`
	UserID        uuid.UUID `gorm:"column:user_id"`
	Status        string    `gorm:"column:status"`
	IsVerified    bool      `gorm:"column:is_verified"`
	FullName      string    `gorm:"column:full_name"`
	Phone         string    `gorm:"column:phone"`
	VehicleType   string    `gorm:"column:vehicle_type"`
	VehicleNumber string    `gorm:"column:vehicle_number"`
	RatingAvg     float64   `gorm:"column:rating_avg"`
	DistanceKm    *float64  `gorm:"column:distance_km"`
	ActiveTotal   int       `gorm:"column:active_total"`
}

func (c dispatchCoreCandidate) driver() dispatchCoreDriver {
	return dispatchCoreDriver{ID: c.ID, UserID: c.UserID, Status: c.Status, IsVerified: c.IsVerified,
		FullName: c.FullName, Phone: c.Phone, VehicleType: c.VehicleType, VehicleNumber: c.VehicleNumber, RatingAvg: c.RatingAvg}
}

// dispatchCorePickCandidate selects the best free rider and row-locks it (SKIP LOCKED), so two
// concurrent auto-assigns can never take the same rider. Returns nil when nobody qualifies.
// When a rider's GPS is stale but they have a saved working zone, their base location is used
// for distance ranking (location_source = 'base_zone').
func dispatchCorePickCandidate(tx *gorm.DB, pt dispatchCorePoint, vehicles []string, exclude []string, maxCap int) (*dispatchCoreCandidate, error) {
	if maxCap <= 0 {
		maxCap = dispatchCoreCapacity
	}
	args := []interface{}{}

	// effective_location: the rider's saved working zone when they explicitly chose it (location_mode),
	// otherwise live GPS when fresh, otherwise base zone as a fallback when GPS is stale.
	// Pre-substituted here (rather than left as a %d for the outer fmt.Sprintf below) so embedding
	// this string via string concatenation can never shift that Sprintf's positional args — the bug
	// that caused this exact pattern to desync args/verbs before (see dispatchCoreFreshLocation uses).
	effectiveLoc := fmt.Sprintf(`CASE
		WHEN d.location_mode = 'working_zone' AND d.base_lat IS NOT NULL THEN ST_SetSRID(ST_MakePoint(d.base_lng, d.base_lat), 4326)::geography
		WHEN d.last_location_update > now() - interval '%d minutes' THEN d.current_location
		WHEN d.base_lat IS NOT NULL THEN ST_SetSRID(ST_MakePoint(d.base_lng, d.base_lat), 4326)::geography
		ELSE d.current_location
	END`, dispatchCoreFreshLocation)

	dist := `NULL::float8`
	if pt.known() {
		dist = `ST_Distance(` + effectiveLoc + `, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography) / 1000.0`
		args = append(args, *pt.Lng, *pt.Lat)
	}
	args = append(args, vehicles, strings.Join(exclude, ","), maxCap)

	// Accept riders with fresh GPS OR a saved working zone (GPS stale but zone known).
	locationFilter := fmt.Sprintf(`(
		(d.current_location IS NOT NULL AND d.last_location_update > now() - interval '%d minutes')
		OR d.base_lat IS NOT NULL
	)`, dispatchCoreFreshLocation)

	sql := fmt.Sprintf(`
		SELECT %s, `+dist+` AS distance_km, %s AS active_total
		FROM drivers d LEFT JOIN users u ON u.id = d.user_id
		WHERE d.deleted_at IS NULL AND d.is_verified = true AND d.status IN ('online','busy')
		  AND `+locationFilter+`
		  AND LOWER(COALESCE(d.vehicle_type, '')) IN ?
		  AND d.id::text <> ALL(string_to_array(?, ','))
		  AND %s < ?
		ORDER BY distance_km ASC NULLS LAST, active_total ASC, rating_avg DESC
		LIMIT 1
		FOR UPDATE OF d SKIP LOCKED`,
		dispatchCoreDriverCols, dispatchCoreActiveExpr, dispatchCoreActiveExpr)
	var cand dispatchCoreCandidate
	if err := tx.Raw(sql, args...).Scan(&cand).Error; err != nil {
		return nil, err
	}
	if cand.ID == uuid.Nil {
		return nil, nil
	}
	return &cand, nil
}

// dispatchCoreNoDriverError explains why nobody qualified (none online / stale GPS / full / wrong vehicle).
func dispatchCoreNoDriverError(tx *gorm.DB, vehicles []string) error {
	var c struct {
		Active int `gorm:"column:active"`
		Fresh  int `gorm:"column:fresh"`
		Fit    int `gorm:"column:fit"`
	}
	err := tx.Raw(fmt.Sprintf(`
		SELECT COUNT(*)::int AS active,
		       COUNT(*) FILTER (WHERE d.current_location IS NOT NULL AND d.last_location_update > now() - interval '%d minutes')::int AS fresh,
		       COUNT(*) FILTER (WHERE d.current_location IS NOT NULL AND d.last_location_update > now() - interval '%d minutes'
		                        AND LOWER(COALESCE(d.vehicle_type, '')) IN ?)::int AS fit
		FROM drivers d
		WHERE d.deleted_at IS NULL AND d.is_verified = true AND d.status IN ('online','busy')`,
		dispatchCoreFreshLocation, dispatchCoreFreshLocation), vehicles).Scan(&c).Error
	if err != nil {
		return err
	}
	en := "All suitable riders are at full capacity or busy with another assignment"
	switch {
	case c.Active == 0:
		en = "No rider is online right now"
	case c.Fresh == 0:
		en = fmt.Sprintf("No online rider has a recent location (updated within %d minutes)", dispatchCoreFreshLocation)
	case c.Fit == 0:
		en = "No online rider has a suitable vehicle for this job"
	}
	return dispatchCoreErr(http.StatusConflict, "no_driver_available", en, "")
}

type dispatchCoreAutoResult struct {
	dispatchCoreAssignResult
	DistanceKm      *float64
	CascadeTier     string
	IsPreAssignment bool
	FallbackToAdmin bool
	FallbackReason  string
}

// dispatchCoreSmartOrderAutoAssignTx runs the 4-tier Smart Dispatch Cascade for orders.
// If Tier 1-3 yield no eligible rider, it commits Tier 4 (admin_fallback) + anomaly_alerts
// without failing the transaction.
func dispatchCoreSmartOrderAutoAssignTx(tx *gorm.DB, e *dispatchCoreEntity, id uuid.UUID, pt dispatchCorePoint, caps dispatchCapacityConfig) (*dispatchCoreAutoResult, error) {
	ctx := tx.Statement.Context
	if ctx == nil {
		ctx = context.Background()
	}

	var oRow struct {
		MerchantID            uuid.UUID  `gorm:"column:merchant_id"`
		CountryID             *uuid.UUID `gorm:"column:country_id"`
		CargoWeightKg         float64    `gorm:"column:cargo_weight_kg"`
		PickupZoneID          *uuid.UUID `gorm:"column:pickup_zone_id"`
		DropoffZoneID         *uuid.UUID `gorm:"column:dropoff_zone_id"`
		DropoffLat            float64    `gorm:"column:dropoff_lat"`
		DropoffLng            float64    `gorm:"column:dropoff_lng"`
		EstimatedDeliveryTime *int       `gorm:"column:estimated_delivery_time"`
	}
	_ = tx.Raw(`
		SELECT
			o.merchant_id,
			o.country_id,
			COALESCE(o.cargo_weight_kg, 1.0)::float8 AS cargo_weight_kg,
			o.pickup_zone_id,
			o.dropoff_zone_id,
			COALESCE(ST_Y(o.delivery_location::geometry), o.delivery_lat, 0)::float8 AS dropoff_lat,
			COALESCE(ST_X(o.delivery_location::geometry), o.delivery_lng, 0)::float8 AS dropoff_lng,
			o.estimated_delivery_time
		FROM orders o
		WHERE o.id = ?
	`, id).Scan(&oRow).Error

	orderCtx := logistics.DispatchOrderContext{
		OrderID:       id,
		MerchantID:    oRow.MerchantID,
		CargoWeightKg: oRow.CargoWeightKg,
		PickupZoneID:  oRow.PickupZoneID,
		DropoffZoneID: oRow.DropoffZoneID,
		DropoffLat:    oRow.DropoffLat,
		DropoffLng:    oRow.DropoffLng,
		CountryID:     oRow.CountryID,
	}
	if pt.known() {
		orderCtx.PickupLat = *pt.Lat
		orderCtx.PickupLng = *pt.Lng
	}
	if orderCtx.CargoWeightKg <= 0 {
		orderCtx.CargoWeightKg = 1.0
	}

	effectiveLoc := fmt.Sprintf(`CASE
		WHEN d.location_mode = 'working_zone' AND d.base_lat IS NOT NULL THEN ST_SetSRID(ST_MakePoint(d.base_lng, d.base_lat), 4326)::geography
		WHEN d.last_location_update > now() - interval '%d minutes' THEN d.current_location
		WHEN d.base_lat IS NOT NULL THEN ST_SetSRID(ST_MakePoint(d.base_lng, d.base_lat), 4326)::geography
		ELSE d.current_location
	END`, dispatchCoreFreshLocation)

	args := []interface{}{}
	distExpr := `5.0::float8`
	if pt.known() {
		distExpr = `COALESCE(ST_Distance(` + effectiveLoc + `, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography) / 1000.0, 5.0)::float8`
		args = append(args, *pt.Lng, *pt.Lat)
	}
	locationFilter := fmt.Sprintf(`(
		(d.current_location IS NOT NULL AND d.last_location_update > now() - interval '%d minutes')
		OR d.base_lat IS NOT NULL
	)`, dispatchCoreFreshLocation)

	var countryClause string
	if oRow.CountryID != nil && *oRow.CountryID != uuid.Nil {
		countryClause = " AND (d.country_id IS NULL OR d.country_id = ?)"
		args = append(args, *oRow.CountryID)
	}

	var rawRows []struct {
		ID                   uuid.UUID  `gorm:"column:id"`
		UserID               uuid.UUID  `gorm:"column:user_id"`
		Status               string     `gorm:"column:status"`
		IsVerified           bool       `gorm:"column:is_verified"`
		FullName             string     `gorm:"column:full_name"`
		Phone                string     `gorm:"column:phone"`
		VehicleType          string     `gorm:"column:vehicle_type"`
		VehicleNumber        string     `gorm:"column:vehicle_number"`
		RatingAvg            float64    `gorm:"column:rating_avg"`
		TotalDeliveries      int        `gorm:"column:total_deliveries"`
		FleetType            string     `gorm:"column:fleet_type"`
		MerchantID           *uuid.UUID `gorm:"column:merchant_id"`
		MaxWeightKg          float64    `gorm:"column:max_weight_kg"`
		MaxConcurrentOrders  int        `gorm:"column:max_concurrent_orders"`
		HomeZoneID           *uuid.UUID `gorm:"column:home_zone_id"`
		ZoneID               *uuid.UUID `gorm:"column:zone_id"`
		CurrentDropoffZoneID *uuid.UUID `gorm:"column:current_dropoff_zone_id"`
		ETAFreeAt            *time.Time `gorm:"column:eta_free_at"`
		HasPreAssignedOrder  bool       `gorm:"column:has_pre_assigned_order"`
		DistanceKm           float64    `gorm:"column:distance_km"`
		ActiveTotal          int        `gorm:"column:active_total"`
	}

	poolSQL := fmt.Sprintf(`
		SELECT %s,
			COALESCE(d.total_deliveries, 0) AS total_deliveries,
			COALESCE(d.fleet_type, 'kazi_system') AS fleet_type,
			d.merchant_id,
			COALESCE(d.max_weight_kg, 10.0)::float8 AS max_weight_kg,
			GREATEST(COALESCE(d.max_concurrent_orders, 3), 1) AS max_concurrent_orders,
			COALESCE(d.home_zone_id, d.zone_id) AS home_zone_id,
			d.zone_id,
			d.current_dropoff_zone_id,
			d.eta_free_at,
			EXISTS (
				SELECT 1 FROM orders po
				WHERE po.pre_assigned_driver_id = d.id
				  AND po.driver_id IS NULL
				  AND po.status NOT IN ('delivered','cancelled','refunded')
			) AS has_pre_assigned_order,
			`+distExpr+` AS distance_km,
			%s AS active_total
		FROM drivers d
		LEFT JOIN users u ON u.id = d.user_id
		WHERE d.deleted_at IS NULL
		  AND d.is_verified = true
		  AND d.status IN ('online','busy')
		  AND `+locationFilter+countryClause+`
		LIMIT 150
	`, dispatchCoreDriverCols, dispatchCoreActiveExpr)

	if err := tx.Raw(poolSQL, args...).Scan(&rawRows).Error; err != nil {
		return nil, err
	}

	driverMap := make(map[uuid.UUID]dispatchCoreDriver, len(rawRows))
	pool := make([]logistics.DispatchCandidate, 0, len(rawRows))
	for _, r := range rawRows {
		driverMap[r.ID] = dispatchCoreDriver{
			ID:            r.ID,
			UserID:        r.UserID,
			Status:        r.Status,
			IsVerified:    r.IsVerified,
			FullName:      r.FullName,
			Phone:         r.Phone,
			VehicleType:   r.VehicleType,
			VehicleNumber: r.VehicleNumber,
			RatingAvg:     r.RatingAvg,
		}
		capLimit := caps.limitFor(r.VehicleType, "order")
		if r.MaxConcurrentOrders > capLimit {
			capLimit = r.MaxConcurrentOrders
		}
		pool = append(pool, logistics.DispatchCandidate{
			DriverID:             r.ID,
			UserID:               r.UserID,
			Status:               r.Status,
			IsVerified:           r.IsVerified,
			FleetType:            r.FleetType,
			MerchantID:           r.MerchantID,
			VehicleType:          r.VehicleType,
			MaxWeightKg:          r.MaxWeightKg,
			ActiveOrders:         r.ActiveTotal,
			MaxCapacity:          capLimit,
			DistanceKm:           r.DistanceKm,
			RatingAvg:            r.RatingAvg,
			TotalDeliveries:      r.TotalDeliveries,
			AcceptanceRate:       0.85,
			HomeZoneID:           r.HomeZoneID,
			CurrentZoneID:        r.ZoneID,
			CurrentDropoffZoneID: r.CurrentDropoffZoneID,
			ETAFreeAt:            r.ETAFreeAt,
			HasPreAssignedOrder:  r.HasPreAssignedOrder,
		})
	}

	cfg := logistics.LoadSmartDispatchConfig(ctx, tx)
	decision := logistics.EvaluateCascade(pool, orderCtx, cfg, time.Now().UTC())

	if !decision.FallbackToAdmin && len(decision.Candidates) > 0 {
		for _, cand := range decision.Candidates {
			// Lock chosen driver row (SKIP LOCKED) to prevent concurrent races.
			var lockedID uuid.UUID
			if err := tx.Raw(`SELECT id FROM drivers WHERE id = ? AND deleted_at IS NULL FOR UPDATE SKIP LOCKED`, cand.Candidate.DriverID).Scan(&lockedID).Error; err != nil {
				return nil, err
			}
			if lockedID == uuid.Nil {
				continue
			}
			now := time.Now().UTC()
			if cand.IsPreAssignment {
				if err := tx.Exec(`
					UPDATE orders
					SET dispatch_cascade_tier = ?, pre_assigned_driver_id = ?, pre_assigned_at = ?, updated_at = ?
					WHERE id = ? AND driver_id IS NULL
				`, decision.Tier, cand.Candidate.DriverID, now, now, id).Error; err != nil {
					return nil, err
				}
			} else {
				var live int
				if err := tx.Raw(`SELECT `+dispatchCoreActiveExpr+` FROM drivers d WHERE d.id = ?`, cand.Candidate.DriverID).Scan(&live).Error; err != nil {
					return nil, err
				}
				if live >= cand.Candidate.MaxCapacity {
					continue
				}
				if err := dispatchCoreApplyAssign(tx, "order", id, cand.Candidate.DriverID, live+1); err != nil {
					return nil, err
				}
				if err := tx.Exec(`UPDATE orders SET dispatch_cascade_tier = ?, updated_at = ? WHERE id = ?`, decision.Tier, now, id).Error; err != nil {
					return nil, err
				}
				etaMins := 25
				if oRow.EstimatedDeliveryTime != nil && *oRow.EstimatedDeliveryTime > 0 {
					etaMins = *oRow.EstimatedDeliveryTime
				}
				_ = logistics.UpdateDriverActiveDropoffMeta(ctx, tx, cand.Candidate.DriverID, oRow.DropoffZoneID, etaMins)
				_, _ = logistics.SyncDriverActiveOrders(ctx, tx, cand.Candidate.DriverID)
			}

			drv := driverMap[cand.Candidate.DriverID]
			dist := cand.Candidate.DistanceKm
			return &dispatchCoreAutoResult{
				dispatchCoreAssignResult: dispatchCoreAssignResult{Entity: e, Driver: &drv},
				DistanceKm:               &dist,
				CascadeTier:              decision.Tier,
				IsPreAssignment:          cand.IsPreAssignment,
			}, nil
		}
	}

	// Tier 4: Admin Manual Fallback — never fails dispatch; records tier + anomaly_alerts row.
	reason := decision.FallbackReason
	if reason == "" {
		reason = "No eligible merchant, KAZI, or 3PL riders available; escalated to Dispatch Center"
	}
	if err := logistics.TriggerAdminFallback(ctx, tx, id, reason); err != nil {
		return nil, err
	}
	return &dispatchCoreAutoResult{
		dispatchCoreAssignResult: dispatchCoreAssignResult{Entity: e, Driver: nil},
		CascadeTier:              logistics.CascadeTierAdminFallback,
		FallbackToAdmin:          true,
		FallbackReason:           reason,
	}, nil
}

// dispatchCoreAutoAssignTx picks and assigns the nearest eligible rider atomically.
func dispatchCoreAutoAssignTx(tx *gorm.DB, eType string, id uuid.UUID) (*dispatchCoreAutoResult, error) {
	e, err := dispatchCoreLockEntity(tx, eType, id)
	if err != nil {
		return nil, err
	}
	if e.DriverID != nil {
		return nil, dispatchCoreErr(http.StatusConflict, "assignment_conflict",
			"A rider is already assigned. Remove them first or choose a rider manually.",
			"").
			with("current_driver_id", e.DriverID.String())
	}
	if e.noRiderNeeded() {
		return nil, dispatchCoreErrRiderNotNeeded()
	}
	if e.requiresConfirmation() {
		return nil, dispatchCoreErrNotConfirmed()
	}
	pt := dispatchCorePickupPoint(tx, eType, id)
	caps := dispatchCoreLoadCapacities(tx)

	if eType == "order" {
		return dispatchCoreSmartOrderAutoAssignTx(tx, e, id, pt, caps)
	}

	rideVehicle := ""
	if eType == "ride" {
		_ = tx.Raw(`SELECT vehicle_type FROM ride_trips WHERE id = ?`, id).Scan(&rideVehicle).Error
	} else if eType == "parcel" {
		_ = tx.Raw(`SELECT COALESCE(vehicle_type, '') FROM parcel_orders WHERE id = ?`, id).Scan(&rideVehicle).Error
	}
	vehicles := dispatchCoreVehicleTypes(eType, rideVehicle)
	capLimit := caps.limitFor("", eType)

	var exclude []string
	for attempt := 0; attempt < 5; attempt++ {
		cand, err := dispatchCorePickCandidate(tx, pt, vehicles, exclude, capLimit)
		if err != nil {
			return nil, err
		}
		if cand == nil {
			return nil, dispatchCoreNoDriverError(tx, vehicles)
		}
		// The capacity filter ran on the statement snapshot; re-count now that the row is locked.
		var live int
		if err := tx.Raw(`SELECT `+dispatchCoreActiveExpr+` FROM drivers d WHERE d.id = ?`, cand.ID).Scan(&live).Error; err != nil {
			return nil, err
		}
		candLimit := caps.limitFor(cand.VehicleType, eType)
		if live >= candLimit {
			exclude = append(exclude, cand.ID.String())
			continue
		}
		if err := dispatchCoreApplyAssign(tx, eType, id, cand.ID, live+1); err != nil {
			return nil, err
		}
		drv := cand.driver()
		return &dispatchCoreAutoResult{
			dispatchCoreAssignResult: dispatchCoreAssignResult{Entity: e, Driver: &drv},
			DistanceKm:               cand.DistanceKm,
		}, nil
	}
	return nil, dispatchCoreNoDriverError(tx, vehicles)
}
