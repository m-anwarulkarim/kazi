package platform

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

// ── Shared vocabulary for the admin dispatch core ───────────────────────────

const (
	dispatchCoreMaxBody       = 64 << 10
	dispatchCoreCapacity      = 3  // default max concurrent active jobs for auto-assign
	dispatchCoreFreshLocation = 10 // minutes; GPS older than this is "stale"
)

// dispatchCapacityConfig holds the maximum active order capacity per vehicle/service type.
// Configurable dynamically by the admin under the 'order-settings' group in system_settings.
type dispatchCapacityConfig struct {
	Bike    int
	Bicycle int
	Parcel  int
	Ride    int
}

// dispatchCoreLoadCapacities reads the dynamic capacity settings from system_settings, falling back to defaults.
func dispatchCoreLoadCapacities(db *gorm.DB) dispatchCapacityConfig {
	cfg := dispatchCapacityConfig{
		Bike:    3,
		Bicycle: 2,
		Parcel:  5,
		Ride:    1,
	}
	var rows []struct {
		Key   string `gorm:"column:key"`
		Value string `gorm:"column:value"`
	}
	_ = db.Raw(`SELECT key, value FROM system_settings WHERE key LIKE 'order-settings.max_capacity_%'`).Scan(&rows).Error
	for _, r := range rows {
		var n int
		valClean := strings.Trim(strings.TrimSpace(r.Value), `"`)
		if err := json.Unmarshal([]byte(r.Value), &n); err == nil && n > 0 {
			switch r.Key {
			case "order-settings.max_capacity_bike":
				cfg.Bike = n
			case "order-settings.max_capacity_bicycle":
				cfg.Bicycle = n
			case "order-settings.max_capacity_parcel":
				cfg.Parcel = n
			case "order-settings.max_capacity_ride":
				cfg.Ride = n
			}
		} else if _, err := fmt.Sscanf(valClean, "%d", &n); err == nil && n > 0 {
			switch r.Key {
			case "order-settings.max_capacity_bike":
				cfg.Bike = n
			case "order-settings.max_capacity_bicycle":
				cfg.Bicycle = n
			case "order-settings.max_capacity_parcel":
				cfg.Parcel = n
			case "order-settings.max_capacity_ride":
				cfg.Ride = n
			}
		}
	}
	return cfg
}

func (c dispatchCapacityConfig) limitFor(vType, eType string) int {
	if eType == "parcel" {
		if c.Parcel > 0 {
			return c.Parcel
		}
		return 5
	}
	if eType == "ride" || strings.EqualFold(vType, "car") {
		if c.Ride > 0 {
			return c.Ride
		}
		return 1
	}
	v := strings.ToLower(strings.TrimSpace(vType))
	if v == "bicycle" || v == "cycle" {
		if c.Bicycle > 0 {
			return c.Bicycle
		}
		return 2
	}
	if c.Bike > 0 {
		return c.Bike
	}
	return 3
}

// dispatchCoreTerminal lists the finished statuses per entity type.
var dispatchCoreTerminal = map[string][]string{
	"order":   {"delivered", "cancelled", "refunded"},
	"ride":    {"completed", "cancelled"},
	"parcel":  {"delivered", "cancelled"},
	"service": {"completed", "cancelled"},
}

// dispatchCoreTable maps an entity type to its table.
var dispatchCoreTable = map[string]string{
	"order":   "orders",
	"ride":    "ride_trips",
	"parcel":  "parcel_orders",
	"service": "service_bookings",
}

func dispatchCoreIsTerminal(eType, status string) bool {
	for _, s := range dispatchCoreTerminal[eType] {
		if s == status {
			return true
		}
	}
	return false
}

// dispatchCoreBi returns the English message for the API format.
func dispatchCoreBi(en, _ string) string { return en }

// dispatchCoreError is a typed, client-safe failure carrying HTTP status, machine code and bilingual text.
type dispatchCoreError struct {
	Status int
	Code   string
	Msg    string
	Extra  map[string]interface{}
}

func (e *dispatchCoreError) Error() string { return e.Code + ": " + e.Msg }

func dispatchCoreErr(status int, code, en, bn string) *dispatchCoreError {
	return &dispatchCoreError{Status: status, Code: code, Msg: dispatchCoreBi(en, bn)}
}

func (e *dispatchCoreError) with(k string, v interface{}) *dispatchCoreError {
	if e.Extra == nil {
		e.Extra = map[string]interface{}{}
	}
	e.Extra[k] = v
	return e
}

var errDispatchCoreInternal = dispatchCoreErr(http.StatusInternalServerError, "internal",
	"Something went wrong. Please try again.", "")

// dispatchCoreFail writes err to w. Unknown errors are logged and replaced by a generic bilingual 500.
func dispatchCoreFail(w http.ResponseWriter, op string, err error) {
	var ce *dispatchCoreError
	if !errors.As(err, &ce) {
		log.Printf("[dispatch] %s: %v", op, err)
		ce = errDispatchCoreInternal
	}
	detail := map[string]interface{}{"code": ce.Code}
	for k, v := range ce.Extra {
		detail[k] = v
	}
	response.Error(w, ce.Status, ce.Msg, detail)
}

// dispatchCoreDecode reads a size-limited JSON body.
func dispatchCoreDecode(w http.ResponseWriter, r *http.Request, dst interface{}) bool {
	r.Body = http.MaxBytesReader(w, r.Body, dispatchCoreMaxBody)
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		dispatchCoreFail(w, "decode", dispatchCoreErr(http.StatusBadRequest, "invalid_request",
			"Invalid request", ""))
		return false
	}
	return true
}

// dispatchCoreParseEntity validates entity_type + entity_id.
func dispatchCoreParseEntity(rawType, rawID string) (string, uuid.UUID, error) {
	eType := strings.ToLower(strings.TrimSpace(rawType))
	if _, ok := dispatchCoreTable[eType]; !ok {
		return "", uuid.Nil, dispatchCoreErr(http.StatusBadRequest, "invalid_entity_type",
			"entity_type must be order, ride, parcel or service", "")
	}
	id, err := uuid.Parse(strings.TrimSpace(rawID))
	if err != nil {
		return "", uuid.Nil, dispatchCoreErr(http.StatusBadRequest, "invalid_entity_id",
			"Invalid entity ID", "")
	}
	return eType, id, nil
}

// ── Locked entity row ───────────────────────────────────────────────────────

type dispatchCoreEntity struct {
	Kind       string     `gorm:"-"`
	ID         uuid.UUID  `gorm:"-"`
	Status     string     `gorm:"column:status"`
	DriverID   *uuid.UUID `gorm:"column:driver_id"`
	CustomerID uuid.UUID  `gorm:"column:customer_id"`
	Label      string     `gorm:"column:label"`
	OrderType  string     `gorm:"column:order_type"`
}

var dispatchCoreLockSQL = map[string]string{
	"order": `SELECT status, driver_id, user_id AS customer_id, '#' || order_number AS label,
	                 COALESCE(order_type, 'delivery') AS order_type
	          FROM orders WHERE id = ? FOR UPDATE`,
	"ride": `SELECT COALESCE(status, 'requested') AS status, driver_id, rider_id AS customer_id,
	                'RID-' || UPPER(LEFT(id::text, 8)) AS label, 'ride' AS order_type
	         FROM ride_trips WHERE id = ? FOR UPDATE`,
	"parcel": `SELECT status, driver_id, user_id AS customer_id, tracking_code AS label, 'parcel' AS order_type
	           FROM parcel_orders WHERE id = ? FOR UPDATE`,
	"service": `SELECT status, driver_id, user_id AS customer_id, booking_number AS label, COALESCE(vertical, 'home') AS order_type
	            FROM service_bookings WHERE id = ? FOR UPDATE`,
}

func dispatchCoreErrNotFound() *dispatchCoreError {
	return dispatchCoreErr(http.StatusNotFound, "not_found", "Booking not found", "")
}

// dispatchCoreLockEntity row-locks the entity inside tx and refuses finished ones.
func dispatchCoreLockEntity(tx *gorm.DB, eType string, id uuid.UUID) (*dispatchCoreEntity, error) {
	var e dispatchCoreEntity
	if err := tx.Raw(dispatchCoreLockSQL[eType], id).Scan(&e).Error; err != nil {
		return nil, err
	}
	if e.Status == "" {
		return nil, dispatchCoreErrNotFound()
	}
	e.Kind, e.ID = eType, id
	if dispatchCoreIsTerminal(eType, e.Status) {
		return nil, dispatchCoreErr(http.StatusBadRequest, "entity_terminal",
			"This booking is already finished (completed, cancelled or refunded) and cannot be changed",
			"")
	}
	return &e, nil
}

// requiresConfirmation reports a food order the merchant has not confirmed yet.
func (e *dispatchCoreEntity) requiresConfirmation() bool {
	return e.Kind == "order" && e.Status == "pending"
}

// noRiderNeeded is true for pickup / dine-in food orders and non-laundry service bookings.
func (e *dispatchCoreEntity) noRiderNeeded() bool {
	if e.Kind == "order" {
		return e.OrderType != "delivery" && e.OrderType != "scheduled"
	}
	if e.Kind == "service" {
		return e.OrderType != "laundry"
	}
	return false
}

func dispatchCoreErrRiderNotNeeded() *dispatchCoreError {
	return dispatchCoreErr(http.StatusBadRequest, "rider_not_needed",
		"This is a pickup / dine-in order, so no rider is needed",
		"")
}

func dispatchCoreErrNotConfirmed() *dispatchCoreError {
	return dispatchCoreErr(http.StatusConflict, "order_not_confirmed",
		"The order is not confirmed yet. Confirm it first, then assign a rider.",
		"")
}

// ── Driver row ──────────────────────────────────────────────────────────────

type dispatchCoreDriver struct {
	ID                  uuid.UUID `gorm:"column:id"`
	UserID              uuid.UUID `gorm:"column:user_id"`
	Status              string    `gorm:"column:status"`
	IsVerified          bool      `gorm:"column:is_verified"`
	FullName            string    `gorm:"column:full_name"`
	Phone               string    `gorm:"column:phone"`
	VehicleType         string    `gorm:"column:vehicle_type"`
	VehicleNumber       string    `gorm:"column:vehicle_number"`
	RatingAvg           float64   `gorm:"column:rating_avg"`
	MaxConcurrentOrders int       `gorm:"column:max_concurrent_orders"`
}

const dispatchCoreDriverCols = `d.id, d.user_id, d.status, COALESCE(d.is_verified, false) AS is_verified,
	COALESCE(u.full_name, 'KAZI Rider') AS full_name, COALESCE(u.phone, '') AS phone,
	COALESCE(d.vehicle_type, 'bike') AS vehicle_type, COALESCE(d.vehicle_number, '') AS vehicle_number,
	COALESCE(d.rating_avg, 5.0) AS rating_avg,
	GREATEST(COALESCE(d.max_concurrent_orders, 3), 1) AS max_concurrent_orders`

func dispatchCoreErrDriverUnavailable() *dispatchCoreError {
	return dispatchCoreErr(http.StatusBadRequest, "driver_unavailable",
		"This rider is not available (not found, suspended or not verified)",
		"")
}

// dispatchCoreLoadDriver locks and validates the driver inside tx.
func dispatchCoreLoadDriver(tx *gorm.DB, driverID uuid.UUID) (*dispatchCoreDriver, error) {
	var drv dispatchCoreDriver
	if err := tx.Raw(`SELECT `+dispatchCoreDriverCols+`
		FROM drivers d LEFT JOIN users u ON u.id = d.user_id
		WHERE d.id = ? AND d.deleted_at IS NULL FOR UPDATE OF d`, driverID).Scan(&drv).Error; err != nil {
		return nil, err
	}
	if drv.ID == uuid.Nil || drv.Status == "suspended" || !drv.IsVerified {
		return nil, dispatchCoreErrDriverUnavailable()
	}
	return &drv, nil
}

// ── Assign ──────────────────────────────────────────────────────────────────

type dispatchCoreAssignOpts struct {
	ForceOffline     bool
	ForceCapacity    bool
	ExpectedProvided bool    // expected_driver_id key was sent
	Expected         *string // nil / "" means "expect nobody"
	SkipChecks       bool    // auto-assign already vetted the driver
	RouteSequence    *int    // optional explicit stop order when chaining
}

type dispatchCoreAssignResult struct {
	Entity            *dispatchCoreEntity
	Driver            *dispatchCoreDriver
	PrevDriver        *uuid.UUID
	Unchanged         bool
	RouteSequence     int
	ActiveCountBefore int
	Chained           bool
}

// dispatchCoreCheckExpected enforces the optimistic expected_driver_id check.
func dispatchCoreCheckExpected(tx *gorm.DB, e *dispatchCoreEntity, o dispatchCoreAssignOpts) error {
	if !o.ExpectedProvided {
		return nil
	}
	exp := ""
	if o.Expected != nil {
		exp = strings.TrimSpace(*o.Expected)
	}
	cur := ""
	if e.DriverID != nil {
		cur = e.DriverID.String()
	}
	if strings.EqualFold(exp, cur) {
		return nil
	}
	ce := dispatchCoreErr(http.StatusConflict, "assignment_conflict",
		"Someone else changed this assignment. Refresh and try again.",
		"")
	ce.with("current_driver_id", cur)
	name := ""
	if e.DriverID != nil {
		_ = tx.Raw(`SELECT COALESCE(u.full_name, '') FROM drivers d LEFT JOIN users u ON u.id = d.user_id WHERE d.id = ?`, *e.DriverID).Scan(&name).Error
	}
	return ce.with("current_driver_name", name)
}

// dispatchCoreApplyAssign writes the new driver (and route_sequence for orders) on the locked entity row.
func dispatchCoreApplyAssign(tx *gorm.DB, eType string, id, driverID uuid.UUID, routeSeq int) error {
	switch eType {
	case "order":
		return tx.Exec(`UPDATE orders SET driver_id = ?, route_sequence = ?, updated_at = now() WHERE id = ?`, driverID, routeSeq, id).Error
	case "ride":
		return tx.Exec(`UPDATE ride_trips SET driver_id = ?,
		         status = CASE WHEN status = 'requested' THEN 'accepted' ELSE status END,
		         accepted_at = COALESCE(accepted_at, now()) WHERE id = ?`, driverID, id).Error
	case "service":
		return tx.Exec(`UPDATE service_bookings SET driver_id = ?,
		         status = CASE WHEN status = 'pending' THEN 'confirmed' ELSE status END,
		         updated_at = now() WHERE id = ?`, driverID, id).Error
	default:
		return tx.Exec(`UPDATE parcel_orders SET driver_id = ?,
		         status = CASE WHEN status = 'placed' THEN 'rider_assigned' ELSE status END,
		         accepted_at = COALESCE(accepted_at, now()), updated_at = now() WHERE id = ?`, driverID, id).Error
	}
}

// dispatchCoreAssignTx is the transactional core shared by manual assign. Lock order is always
// entity row first, then driver row, so concurrent calls cannot deadlock.
func dispatchCoreAssignTx(tx *gorm.DB, eType string, id, driverID uuid.UUID, o dispatchCoreAssignOpts) (*dispatchCoreAssignResult, error) {
	e, err := dispatchCoreLockEntity(tx, eType, id)
	if err != nil {
		return nil, err
	}
	if err := dispatchCoreCheckExpected(tx, e, o); err != nil {
		return nil, err
	}
	drv, err := dispatchCoreLoadDriver(tx, driverID)
	if err != nil {
		return nil, err
	}
	if !o.SkipChecks {
		if drv.Status == "offline" && !o.ForceOffline {
			return nil, dispatchCoreErr(http.StatusConflict, "driver_offline",
				"This rider is offline. Assign anyway?", "").
				with("driver_name", drv.FullName)
		}
		if e.noRiderNeeded() {
			return nil, dispatchCoreErrRiderNotNeeded()
		}
		if e.requiresConfirmation() {
			return nil, dispatchCoreErrNotConfirmed()
		}
	}
	res := &dispatchCoreAssignResult{Entity: e, Driver: drv, PrevDriver: e.DriverID}
	if e.DriverID != nil && *e.DriverID == drv.ID {
		res.Unchanged = true
		return res, nil
	}

	routeSeq := 1
	if eType == "order" {
		var loadStats struct {
			ActiveCnt int `gorm:"column:active_cnt"`
			MaxSeq    int `gorm:"column:max_seq"`
		}
		_ = tx.Raw(`
			SELECT COUNT(*)::int AS active_cnt, COALESCE(MAX(route_sequence), 0)::int AS max_seq
			FROM orders
			WHERE driver_id = ?
			  AND id <> ?
			  AND status NOT IN ('delivered', 'cancelled', 'refunded')
			  AND archived_at IS NULL
		`, drv.ID, id).Scan(&loadStats).Error
		res.ActiveCountBefore = loadStats.ActiveCnt
		res.Chained = loadStats.ActiveCnt > 0
		maxCap := drv.MaxConcurrentOrders
		if maxCap <= 0 {
			maxCap = dispatchCoreCapacity
		}
		if !o.SkipChecks && !o.ForceCapacity && loadStats.ActiveCnt >= maxCap {
			return nil, dispatchCoreErr(http.StatusConflict, "driver_at_capacity",
				fmt.Sprintf("This rider already has %d/%d active orders. Increase their capacity or force assign.", loadStats.ActiveCnt, maxCap), "").
				with("driver_name", drv.FullName).
				with("active_count", loadStats.ActiveCnt).
				with("max_concurrent_orders", maxCap)
		}
		if o.RouteSequence != nil && *o.RouteSequence > 0 {
			routeSeq = *o.RouteSequence
		} else if loadStats.MaxSeq > 0 {
			routeSeq = loadStats.MaxSeq + 1
		} else {
			routeSeq = loadStats.ActiveCnt + 1
		}
		res.RouteSequence = routeSeq
	}

	if err := dispatchCoreApplyAssign(tx, eType, id, drv.ID, routeSeq); err != nil {
		return nil, err
	}
	return res, nil
}

type dispatchCoreAssignReq struct {
	EntityType       string          `json:"entity_type"`
	EntityID         string          `json:"entity_id"`
	DriverID         string          `json:"driver_id"`
	ForceOffline     bool            `json:"force_offline"`
	ForceCapacity    bool            `json:"force_capacity"`
	RouteSequence    *int            `json:"route_sequence,omitempty"`
	ExpectedDriverID json.RawMessage `json:"expected_driver_id"`
}

// dispatchCoreExpected decodes the optional expected_driver_id (absent / null / "" / uuid).
func dispatchCoreExpected(raw json.RawMessage) (provided bool, val *string, err error) {
	if len(raw) == 0 {
		return false, nil, nil
	}
	if err := json.Unmarshal(raw, &val); err != nil {
		return false, nil, dispatchCoreErr(http.StatusBadRequest, "invalid_request",
			"Invalid expected_driver_id", "")
	}
	if val != nil && strings.TrimSpace(*val) != "" {
		if _, perr := uuid.Parse(strings.TrimSpace(*val)); perr != nil {
			return false, nil, dispatchCoreErr(http.StatusBadRequest, "invalid_request",
				"Invalid expected_driver_id", "")
		}
	}
	return true, val, nil
}

func dispatchCoreDriverPayload(d *dispatchCoreDriver) map[string]interface{} {
	return map[string]interface{}{
		"id": d.ID, "full_name": d.FullName, "phone": d.Phone,
		"vehicle_type": d.VehicleType, "vehicle_number": d.VehicleNumber, "status": d.Status,
	}
}

// ── Unassign ────────────────────────────────────────────────────────────────

type dispatchCoreUnassignResult struct {
	Entity     *dispatchCoreEntity
	PrevDriver *uuid.UUID
	ForcedBack bool // in-progress order sent back to 'ready'
}

func dispatchCoreUnassignTx(tx *gorm.DB, eType string, id uuid.UUID, force bool, adminID uuid.UUID, reason string) (*dispatchCoreUnassignResult, error) {
	e, err := dispatchCoreLockEntity(tx, eType, id)
	if err != nil {
		return nil, err
	}
	res := &dispatchCoreUnassignResult{Entity: e, PrevDriver: e.DriverID}
	if e.DriverID == nil {
		return res, nil // already unassigned: idempotent
	}
	switch eType {
	case "order":
		inProgress := e.Status == "picked_up" || e.Status == "on_the_way"
		if inProgress && !force {
			return nil, dispatchCoreErr(http.StatusConflict, "entity_in_progress",
				"The rider has already picked up this order. Remove the rider anyway? The order goes back to \"Ready\".",
				"")
		}
		newStatus := e.Status
		if inProgress {
			newStatus = "ready"
			res.ForcedBack = true
		}
		if err := tx.Exec(`UPDATE orders SET driver_id = NULL, status = ?, updated_at = now() WHERE id = ?`, newStatus, id).Error; err != nil {
			return nil, err
		}
		if inProgress {
			note := "Rider removed by admin dispatch"
			if reason != "" {
				note += ": " + reason
			}
			var by *uuid.UUID
			if adminID != uuid.Nil {
				by = &adminID
			}
			if err := tx.Exec(`INSERT INTO order_status_history (id, order_id, status, changed_by, changed_by_role, note, created_at)
				VALUES (gen_random_uuid(), ?, 'ready', ?, 'admin', ?, now())`, id, by, note).Error; err != nil {
				return nil, err
			}
		}
	case "ride":
		if e.Status == "in_progress" {
			return nil, dispatchCoreErr(http.StatusBadRequest, "ride_in_progress",
				"The trip is in progress. Complete or cancel it instead of removing the rider.",
				"")
		}
		if err := tx.Exec(`UPDATE ride_trips SET driver_id = NULL, status = 'requested', accepted_at = NULL WHERE id = ?`, id).Error; err != nil {
			return nil, err
		}
	case "service":
		if e.Status == "in_progress" && !force {
			return nil, dispatchCoreErr(http.StatusConflict, "entity_in_progress",
				"This service is already in progress. Remove the rider anyway?",
				"")
		}
		if err := tx.Exec(`UPDATE service_bookings SET driver_id = NULL, updated_at = now() WHERE id = ?`, id).Error; err != nil {
			return nil, err
		}
	default:
		if e.Status == "picked_up" || e.Status == "in_transit" {
			return nil, dispatchCoreErr(http.StatusBadRequest, "parcel_in_transit",
				"The parcel is already on its way. Complete or cancel it instead of removing the rider.",
				"")
		}
		if err := tx.Exec(`UPDATE parcel_orders SET driver_id = NULL, status = 'placed', accepted_at = NULL, updated_at = now() WHERE id = ?`, id).Error; err != nil {
			return nil, err
		}
	}
	return res, nil
}
