package platform

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/modules/order"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Integration tests for stream B (dispatch status + booking). They need a real KAZI schema:
//
//	DISPATCH_TEST_DSN="host=localhost port=55434 user=postgres password=tmp dbname=kazi_test sslmode=disable" \
//	  go test ./internal/modules/platform/ -run TestDispatchB -v
type dbEnv struct {
	t       *testing.T
	db      *gorm.DB
	h       *Handler
	adminID uuid.UUID
	cleanup []func()
}

func newDispatchBEnv(t *testing.T) *dbEnv {
	t.Helper()
	dsn := os.Getenv("DISPATCH_TEST_DSN")
	if dsn == "" {
		t.Skip("DISPATCH_TEST_DSN not set")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	h := &Handler{db: db}
	h.SetOrderService(order.NewOrderService(order.NewOrderRepository(db), db, nil))
	t.Cleanup(func() { dispatchBookOrderSvc.Delete(h) })
	env := &dbEnv{t: t, db: db, h: h}
	var adminStr string
	if err := db.Raw(`SELECT id::text FROM users WHERE role IN ('admin','super_admin') AND deleted_at IS NULL LIMIT 1`).Scan(&adminStr).Error; err != nil || adminStr == "" {
		t.Fatalf("no admin user in test db: %v", err)
	}
	env.adminID = uuid.MustParse(adminStr)
	t.Cleanup(func() {
		for i := len(env.cleanup) - 1; i >= 0; i-- {
			env.cleanup[i]()
		}
	})
	return env
}

func (e *dbEnv) exec(sql string, args ...interface{}) {
	e.t.Helper()
	if err := e.db.Exec(sql, args...).Error; err != nil {
		e.t.Fatalf("exec %q: %v", sql, err)
	}
}

func (e *dbEnv) later(sql string, args ...interface{}) {
	e.cleanup = append(e.cleanup, func() { _ = e.db.Exec(sql, args...).Error })
}

type dbApiResp struct {
	Code    int
	Success bool                   `json:"success"`
	Message string                 `json:"message"`
	Data    map[string]interface{} `json:"data"`
	Error   map[string]interface{} `json:"error"`
}

func (e *dbEnv) call(fn func(http.ResponseWriter, *http.Request), method string, body interface{}) dbApiResp {
	e.t.Helper()
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(method, "/x", bytes.NewReader(b))
	req = req.WithContext(context.WithValue(req.Context(), middleware.UserIDKey, e.adminID))
	rec := httptest.NewRecorder()
	fn(rec, req)
	var out dbApiResp
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	out.Code = rec.Code
	return out
}

func (a dbApiResp) code() string {
	if a.Error == nil {
		return ""
	}
	s, _ := a.Error["code"].(string)
	return s
}

func (a dbApiResp) requireBilingual(t *testing.T) {
	t.Helper()
	if !strings.Contains(a.Message, " | ") {
		t.Errorf("message not bilingual: %q", a.Message)
	}
	low := strings.ToLower(a.Message)
	for _, leak := range []string{"sqlstate", "pq:", "pgx", "violates", "relation \"", "duplicate key", "syntax error"} {
		if strings.Contains(low, leak) {
			t.Errorf("message leaks internal details: %q", a.Message)
		}
	}
}

func dbRandPhone() string { return fmt.Sprintf("0197%07d", rand.Intn(10000000)) }

func (e *dbEnv) newDriver(status string) (driverID, userID uuid.UUID) {
	userID, driverID = uuid.New(), uuid.New()
	e.exec(`INSERT INTO users (id, phone, full_name, role, status, phone_verified) VALUES (?, ?, 'Test Rider', 'driver', 'active', true)`, userID, "01999"+fmt.Sprintf("%06d", rand.Intn(1000000)))
	e.exec(`INSERT INTO drivers (id, user_id, vehicle_type, vehicle_number, status, is_verified) VALUES (?, ?, 'motorcycle', 'TEST-1', ?, true)`, driverID, userID, status)
	e.later(`DELETE FROM notifications WHERE user_id = ?`, userID)
	e.later(`DELETE FROM driver_earnings WHERE driver_id = ?`, driverID)
	e.later(`DELETE FROM drivers WHERE id = ?`, driverID)
	e.later(`DELETE FROM users WHERE id = ?`, userID)
	return
}

func (e *dbEnv) newCustomer() uuid.UUID {
	id := uuid.New()
	e.exec(`INSERT INTO users (id, phone, full_name, role, status, phone_verified) VALUES (?, ?, 'Test Customer', 'customer', 'active', true)`, id, dbRandPhone())
	e.later(`DELETE FROM notifications WHERE user_id = ?`, id)
	e.later(`DELETE FROM users WHERE id = ?`, id)
	return id
}

func (e *dbEnv) cloneOrder(status string, driver *uuid.UUID) (orderID, customerID uuid.UUID) {
	e.t.Helper()
	var cols []string
	e.db.Raw(`SELECT column_name FROM information_schema.columns WHERE table_name = 'orders' AND table_schema = 'public' ORDER BY ordinal_position`).Scan(&cols)
	override := map[string]string{
		"id": "?", "order_number": "?", "status": "?", "driver_id": "?", "user_id": "?",
		"payment_method": "'cod'", "payment_status": "'pending'", "order_type": "'delivery'",
		"created_at": "now()", "updated_at": "now()",
		"confirmed_at": "NULL", "preparing_at": "NULL", "ready_at": "NULL", "picked_up_at": "NULL",
		"delivered_at": "NULL", "cancelled_at": "NULL", "cancel_reason": "NULL", "cancelled_by": "NULL", "coupon_id": "NULL",
	}
	var sel []string
	var args []interface{}
	orderID, customerID = uuid.New(), e.newCustomer()
	for _, c := range cols {
		if v, ok := override[c]; ok {
			sel = append(sel, v)
			switch c {
			case "id":
				args = append(args, orderID)
			case "order_number":
				args = append(args, "T"+orderID.String()[:12])
			case "status":
				args = append(args, status)
			case "driver_id":
				if driver != nil {
					args = append(args, *driver)
				} else {
					args = append(args, nil)
				}
			case "user_id":
				args = append(args, customerID)
			}
		} else {
			sel = append(sel, `"`+c+`"`)
		}
	}
	e.exec(fmt.Sprintf(`INSERT INTO orders (%s) SELECT %s FROM orders WHERE id = (SELECT id FROM orders ORDER BY created_at DESC LIMIT 1)`,
		`"`+strings.Join(cols, `","`)+`"`, strings.Join(sel, ",")), args...)
	e.later(`DELETE FROM order_status_history WHERE order_id = ?`, orderID)
	e.later(`DELETE FROM orders WHERE id = ?`, orderID)
	return
}

func (e *dbEnv) newRide(status string, driver *uuid.UUID, fare int64, pay string) (rideID, riderID uuid.UUID) {
	rideID, riderID = uuid.New(), e.newCustomer()
	e.exec(`INSERT INTO ride_trips (id, rider_id, driver_id, vehicle_type, pickup_location, dropoff_location, total_fare, base_fare, payment_method, status, accepted_at, metadata)
		VALUES (?, ?, ?, 'bike', ST_SetSRID(ST_MakePoint(90.40,23.78),4326)::geography, ST_SetSRID(ST_MakePoint(90.42,23.80),4326)::geography, ?, ?, ?, ?, now(), '{"start_pin":"1234"}')`,
		rideID, riderID, driver, fare, fare, pay, status)
	e.registerRideCleanup(rideID)
	return
}

func (e *dbEnv) registerRideCleanup(rideID uuid.UUID) {
	e.later(`DELETE FROM driver_earnings WHERE order_id = ?`, rideID)
	e.later(`DELETE FROM fin_journal_lines WHERE ride_id = ?`, rideID)
	e.later(`DELETE FROM fin_journal_entries WHERE ride_id = ?`, rideID)
	e.later(`DELETE FROM payment_gateway_logs WHERE order_id = ?`, rideID)
	e.later(`DELETE FROM ride_trips WHERE id = ?`, rideID)
}

func (e *dbEnv) newParcel(status string, driver *uuid.UUID) uuid.UUID {
	id, user := uuid.New(), e.newCustomer()
	e.exec(`INSERT INTO parcel_orders (id, tracking_code, user_id, driver_id, booked_by_role, sender_name, sender_phone, pickup_address, receiver_name, receiver_phone, dropoff_address, delivery_fee, status)
		VALUES (?, ?, ?, ?, 'admin', 'S', '01700000001', 'a', 'R', '01700000002', 'b', 6000, ?)`, id, dispatchBookTrackingCode(), user, driver, status)
	e.later(`DELETE FROM driver_earnings WHERE order_id = ?`, id)
	e.later(`DELETE FROM fin_journal_lines WHERE parcel_id = ?`, id)
	e.later(`DELETE FROM fin_journal_entries WHERE parcel_id = ?`, id)
	e.later(`DELETE FROM parcel_orders WHERE id = ?`, id)
	return id
}

func (e *dbEnv) putStatus(typ string, id uuid.UUID, status string, extra map[string]interface{}) dbApiResp {
	body := map[string]interface{}{"entity_type": typ, "entity_id": id.String(), "status": status}
	for k, v := range extra {
		body[k] = v
	}
	return e.call(e.h.AdminUpdateDispatchStatus, http.MethodPut, body)
}

func dbStr(db *gorm.DB, sql string, args ...interface{}) string {
	var s string
	db.Raw(sql, args...).Scan(&s)
	return s
}

func dbCount(db *gorm.DB, sql string, args ...interface{}) int {
	var n int
	db.Raw(sql, args...).Scan(&n)
	return n
}

func dbAllowed(a dbApiResp) []string {
	raw, _ := a.Error["allowed"].([]interface{})
	out := []string{}
	for _, v := range raw {
		out = append(out, v.(string))
	}
	return out
}

func TestDispatchBOrderStatusThroughLifecycle(t *testing.T) {
	e := newDispatchBEnv(t)
	drv, drvUser := e.newDriver("busy")
	oid, cust := e.cloneOrder("ready", &drv)

	// ready -> preparing is not part of the admin graph: 409 with the valid next steps.
	r := e.putStatus("order", oid, "preparing", nil)
	if r.Code != 409 || r.code() != "transition_not_allowed" {
		t.Fatalf("want 409 transition_not_allowed, got %d %+v", r.Code, r)
	}
	r.requireBilingual(t)
	if got := dbAllowed(r); !dbContains(got, "picked_up") || dbContains(got, "preparing") {
		t.Fatalf("unexpected allowed list %v", got)
	}

	before := dbCount(e.db, `SELECT COUNT(*) FROM order_status_history WHERE order_id = ?`, oid)
	if r = e.putStatus("order", oid, "picked_up", nil); r.Code != 200 {
		t.Fatalf("picked_up: %d %+v", r.Code, r)
	}
	if after := dbCount(e.db, `SELECT COUNT(*) FROM order_status_history WHERE order_id = ?`, oid); after != before+1 {
		t.Errorf("history rows: before %d after %d (lifecycle must write one)", before, after)
	}
	if r = e.putStatus("order", oid, "on_the_way", nil); r.Code != 200 {
		t.Fatalf("on_the_way: %d %+v", r.Code, r)
	}
	// Customer notification must use a human label, never the raw code.
	body := dbStr(e.db, `SELECT body FROM notifications WHERE user_id = ? ORDER BY created_at DESC LIMIT 1`, cust)
	if body == "" || strings.Contains(body, "on_the_way") || !strings.Contains(body, "On the way") || !strings.Contains(body, "পথে আছে") {
		t.Errorf("notification body not human readable/bilingual: %q", body)
	}

	if r = e.putStatus("order", oid, "delivered", nil); r.Code != 200 {
		t.Fatalf("delivered: %d %+v", r.Code, r)
	}
	deliveredAt := dbStr(e.db, `SELECT delivered_at::text FROM orders WHERE id = ?`, oid)
	if deliveredAt == "" {
		t.Fatal("delivered_at not set by lifecycle")
	}
	// Terminal protection: no reopening, delivered_at untouched.
	for _, to := range []string{"preparing", "confirmed", "cancelled", "delivered"} {
		r = e.putStatus("order", oid, to, nil)
		if r.Code != 409 || r.code() != "transition_not_allowed" || len(dbAllowed(r)) != 0 {
			t.Errorf("delivered -> %s: want 409 with allowed [], got %d %+v", to, r.Code, r)
		}
	}
	if got := dbStr(e.db, `SELECT delivered_at::text FROM orders WHERE id = ?`, oid); got != deliveredAt {
		t.Errorf("delivered_at overwritten: %s -> %s", deliveredAt, got)
	}
	_ = drvUser

	// Unknown order -> 404, bad status -> 400.
	if r = e.putStatus("order", uuid.New(), "confirmed", nil); r.Code != 404 || r.code() != "not_found" {
		t.Errorf("missing order: %d %+v", r.Code, r)
	}
	if r = e.putStatus("order", oid, "nonsense", nil); r.Code != 400 {
		t.Errorf("bad status: %d", r.Code)
	}
	if r = e.putStatus("order", oid, "pending", nil); r.Code != 400 {
		t.Errorf("pending is not settable: %d", r.Code)
	}
}

func TestDispatchBOrderNeedsRider(t *testing.T) {
	e := newDispatchBEnv(t)
	oid, _ := e.cloneOrder("ready", nil)
	r := e.putStatus("order", oid, "delivered", nil)
	if r.Code != 409 || r.code() != "transition_not_allowed" {
		t.Fatalf("delivering without a rider must be refused, got %d %+v", r.Code, r)
	}
	if dbContains(dbAllowed(r), "delivered") || !dbContains(dbAllowed(r), "cancelled") {
		t.Errorf("allowed %v", dbAllowed(r))
	}
}

func TestDispatchBCancelReasonBothKeys(t *testing.T) {
	e := newDispatchBEnv(t)
	drv, drvUser := e.newDriver("busy")

	// Legacy "reason" key on an order.
	oid, _ := e.cloneOrder("confirmed", &drv)
	if r := e.putStatus("order", oid, "cancelled", map[string]interface{}{"reason": "customer asked"}); r.Code != 200 {
		t.Fatalf("cancel order: %d %+v", r.Code, r)
	}
	if got := dbStr(e.db, `SELECT COALESCE(cancel_reason,'') FROM orders WHERE id = ?`, oid); got != "customer asked" {
		t.Errorf("order cancel_reason = %q", got)
	}

	// cancel_reason wins over reason on a ride; driver is notified; busy flag recomputed.
	rid, _ := e.newRide("accepted", &drv, 5000, "cash")
	r := e.putStatus("ride", rid, "cancelled", map[string]interface{}{"cancel_reason": "no show", "reason": "ignored"})
	if r.Code != 200 {
		t.Fatalf("cancel ride: %d %+v", r.Code, r)
	}
	if got := dbStr(e.db, `SELECT COALESCE(cancel_reason,'')||'|'||cancelled_by FROM ride_trips WHERE id = ?`, rid); got != "no show|system" {
		t.Errorf("ride cancel_reason/by = %q", got)
	}
	if got := dbStr(e.db, `SELECT metadata->>'cancelled_by_role' FROM ride_trips WHERE id = ?`, rid); got != "admin" {
		t.Errorf("admin cancel marker = %q", got)
	}
	if n := dbCount(e.db, `SELECT COUNT(*) FROM notifications WHERE user_id = ? AND type = 'ride_cancelled'`, drvUser); n != 1 {
		t.Errorf("assigned driver cancellation notifications = %d, want 1", n)
	}

	// Parcel legacy reason.
	pid := e.newParcel("placed", nil)
	if r = e.putStatus("parcel", pid, "cancelled", map[string]interface{}{"reason": "wrong address"}); r.Code != 200 {
		t.Fatalf("cancel parcel: %d %+v", r.Code, r)
	}
	if got := dbStr(e.db, `SELECT cancel_reason FROM parcel_orders WHERE id = ?`, pid); got != "wrong address" {
		t.Errorf("parcel cancel_reason = %q", got)
	}
}

func TestDispatchBRideSettlementAndReversal(t *testing.T) {
	e := newDispatchBEnv(t)
	drv, _ := e.newDriver("busy")
	rid, _ := e.newRide("in_progress", &drv, 10000, "cash")

	if r := e.putStatus("ride", rid, "completed", nil); r.Code != 200 {
		t.Fatalf("complete: %d %+v", r.Code, r)
	}
	if n := dbCount(e.db, `SELECT COUNT(*) FROM fin_journal_entries WHERE idempotency_key = ?`, "ride_settle:"+rid.String()); n != 1 {
		t.Fatalf("settlement entries = %d, want 1", n)
	}
	if n := dbCount(e.db, `SELECT COUNT(*) FROM driver_earnings WHERE order_id = ? AND driver_id = ?`, rid, drv); n != 1 {
		t.Errorf("driver earning rows = %d, want 1", n)
	}
	if n := dbCount(e.db, `SELECT total_deliveries FROM drivers WHERE id = ?`, drv); n != 1 {
		t.Errorf("total_deliveries = %d, want 1", n)
	}
	completedAt := dbStr(e.db, `SELECT completed_at::text FROM ride_trips WHERE id = ?`, rid)

	// Completed is terminal: cancelling or re-completing is refused and timestamps are untouched.
	for _, to := range []string{"cancelled", "completed", "in_progress"} {
		r := e.putStatus("ride", rid, to, nil)
		if r.Code != 409 || r.code() != "transition_not_allowed" || len(dbAllowed(r)) != 0 {
			t.Errorf("completed -> %s: %d %+v", to, r.Code, r)
		}
	}
	if got := dbStr(e.db, `SELECT completed_at::text FROM ride_trips WHERE id = ?`, rid); got != completedAt {
		t.Errorf("completed_at overwritten")
	}

	// Cancelling a ride whose settlement exists (simulated reopen) reverses the journal entry.
	e.exec(`UPDATE ride_trips SET status = 'in_progress', completed_at = NULL WHERE id = ?`, rid)
	if r := e.putStatus("ride", rid, "cancelled", map[string]interface{}{"cancel_reason": "refund"}); r.Code != 200 {
		t.Fatalf("cancel settled ride: %d %+v", r.Code, r)
	}
	if n := dbCount(e.db, `SELECT COUNT(*) FROM fin_journal_entries WHERE idempotency_key = ?`, "ride_reverse:"+rid.String()); n != 1 {
		t.Errorf("reversal entries = %d, want 1", n)
	}
}

func TestDispatchBRideTransitionsAndNoDriver(t *testing.T) {
	e := newDispatchBEnv(t)
	rid, _ := e.newRide("requested", nil, 5000, "cash")
	r := e.putStatus("ride", rid, "completed", nil)
	if r.Code != 409 || r.code() != "transition_not_allowed" || !dbContains(dbAllowed(r), "cancelled") || dbContains(dbAllowed(r), "completed") {
		t.Fatalf("completing a driverless ride: %d %+v", r.Code, r)
	}
	r.requireBilingual(t)

	drv, _ := e.newDriver("busy")
	rid2, _ := e.newRide("accepted", &drv, 5000, "cash")
	for _, to := range []string{"driver_arriving", "in_progress"} {
		if r = e.putStatus("ride", rid2, to, nil); r.Code != 200 {
			t.Fatalf("-> %s: %d %+v", to, r.Code, r)
		}
	}
	if dbStr(e.db, `SELECT picked_up_at::text FROM ride_trips WHERE id = ?`, rid2) == "" {
		t.Error("picked_up_at not set")
	}
	if r = e.putStatus("ride", rid2, "accepted", nil); r.Code != 409 {
		t.Errorf("backwards move allowed: %d", r.Code)
	}
}

func TestDispatchBParcelTransitions(t *testing.T) {
	e := newDispatchBEnv(t)
	drv, _ := e.newDriver("busy")
	pid := e.newParcel("rider_assigned", &drv)
	if r := e.putStatus("parcel", pid, "placed", nil); r.Code != 400 {
		t.Errorf("placed is not settable: %d", r.Code)
	}
	for _, to := range []string{"picked_up", "in_transit", "delivered"} {
		if r := e.putStatus("parcel", pid, to, nil); r.Code != 200 {
			t.Fatalf("-> %s: %d %+v", to, r.Code, r)
		}
	}
	if n := dbCount(e.db, `SELECT COUNT(*) FROM fin_journal_entries WHERE parcel_id = ?`, pid); n < 1 {
		t.Errorf("parcel delivery not settled")
	}
	if r := e.putStatus("parcel", pid, "cancelled", nil); r.Code != 409 || len(dbAllowed(r)) != 0 {
		t.Errorf("cancel delivered parcel: %d %+v", r.Code, r)
	}
	pid2 := e.newParcel("placed", nil)
	if r := e.putStatus("parcel", pid2, "delivered", nil); r.Code != 409 || r.code() != "transition_not_allowed" {
		t.Errorf("deliver unassigned parcel: %d %+v", r.Code, r)
	}
}

// ── Estimate + booking ──────────────────────────────────────────────

var bkPickup = [2]float64{23.7512, 90.3742}
var bkDrop = [2]float64{23.7937, 90.4066}

func (e *dbEnv) estimate(body map[string]interface{}) dbApiResp {
	return e.call(e.h.EstimateDispatchBooking, http.MethodPost, body)
}

func dbNum(m map[string]interface{}, k string) int64 {
	f, _ := m[k].(float64)
	return int64(math.Round(f))
}

func (e *dbEnv) cleanRidesByPhone(phone string) {
	_, variants, _ := dispatchBookNormalizePhone(phone)
	// Cleanups run last-registered-first: children before the users row.
	e.later(`DELETE FROM users WHERE phone IN ?`, variants)
	e.later(`DELETE FROM parcel_orders WHERE user_id IN (SELECT id FROM users WHERE phone IN ?)`, variants)
	e.later(`DELETE FROM ride_trips WHERE rider_id IN (SELECT id FROM users WHERE phone IN ?)`, variants)
	e.later(`DELETE FROM notifications WHERE user_id IN (SELECT id FROM users WHERE phone IN ?)`, variants)
}

func TestDispatchBEstimateEqualsBookedFare(t *testing.T) {
	e := newDispatchBEnv(t)
	for _, vt := range []string{"bike", "car", "premium", "shuttle"} {
		est := e.estimate(map[string]interface{}{"type": "ride", "vehicle_type": vt,
			"pickup_lat": bkPickup[0], "pickup_lng": bkPickup[1], "dropoff_lat": bkDrop[0], "dropoff_lng": bkDrop[1]})
		if est.Code != 200 {
			t.Fatalf("%s estimate: %d %+v", vt, est.Code, est)
		}
		phone := dbRandPhone()
		e.cleanRidesByPhone(phone)
		book := e.call(e.h.AdminManualBookRide, http.MethodPost, map[string]interface{}{
			"customer_phone": phone, "vehicle_type": vt, "pickup_address": "A", "dropoff_address": "B",
			"pickup_lat": bkPickup[0], "pickup_lng": bkPickup[1], "dropoff_lat": bkDrop[0], "dropoff_lng": bkDrop[1],
		})
		if book.Code != 201 {
			t.Fatalf("%s book: %d %+v", vt, book.Code, book)
		}
		if dbNum(est.Data, "fare_paisa") != dbNum(book.Data, "total_fare") {
			t.Errorf("%s: estimate %d != booked %d", vt, dbNum(est.Data, "fare_paisa"), dbNum(book.Data, "total_fare"))
		}
		// And it follows pricing_configs, not hard-coded numbers.
		var cfg struct{ BaseFare, PerKmRate, MinFare int64 }
		e.db.Raw(`SELECT base_fare, per_km_rate, min_fare FROM pricing_configs WHERE config_type = ? AND is_active ORDER BY created_at DESC LIMIT 1`, "ride_"+vt).Scan(&cfg)
		bd, _ := est.Data["breakdown"].(map[string]interface{})
		if cfg.BaseFare == 0 || dbNum(bd, "base_paisa") != cfg.BaseFare {
			t.Errorf("%s: breakdown base %d != pricing_configs %d", vt, dbNum(bd, "base_paisa"), cfg.BaseFare)
		}
		if bd["min_fare_applied"] == true && dbNum(est.Data, "fare_paisa") != cfg.MinFare {
			t.Errorf("%s: min fare not applied correctly", vt)
		}
		if est.Data["fare_bdt"].(float64)*100 != float64(dbNum(est.Data, "fare_paisa")) {
			t.Errorf("%s: fare_bdt inconsistent", vt)
		}
	}

	// Parcel: estimate == booked delivery fee.
	pest := e.estimate(map[string]interface{}{"type": "parcel", "weight_kg": 3.5, "is_fragile": true,
		"pickup_lat": bkPickup[0], "pickup_lng": bkPickup[1], "dropoff_lat": 23.90, "dropoff_lng": 90.45})
	if pest.Code != 200 {
		t.Fatalf("parcel estimate: %d %+v", pest.Code, pest)
	}
	sender := dbRandPhone()
	e.cleanRidesByPhone(sender)
	pb := e.call(e.h.AdminManualBookParcel, http.MethodPost, map[string]interface{}{
		"sender_phone": sender, "receiver_name": "Rcv", "receiver_phone": "+8801712345678",
		"pickup_address": "A", "dropoff_address": "B", "weight_kg": 3.5, "is_fragile": true,
		"pickup_lat": bkPickup[0], "pickup_lng": bkPickup[1], "dropoff_lat": 23.90, "dropoff_lng": 90.45,
	})
	if pb.Code != 201 {
		t.Fatalf("parcel book: %d %+v", pb.Code, pb)
	}
	if dbNum(pest.Data, "fare_paisa") != dbNum(pb.Data, "fare_paisa") {
		t.Errorf("parcel estimate %d != booked %d", dbNum(pest.Data, "fare_paisa"), dbNum(pb.Data, "fare_paisa"))
	}
	code, _ := pb.Data["tracking_code"].(string)
	if !strings.HasPrefix(code, "KZA-") || len(code) != 12 {
		t.Errorf("tracking code %q", code)
	}
	if got := dbStr(e.db, `SELECT delivery_fee::text FROM parcel_orders WHERE id = ?`, pb.Data["id"]); got != fmt.Sprint(dbNum(pest.Data, "fare_paisa")) {
		t.Errorf("stored fee %s", got)
	}
	if uid := dbStr(e.db, `SELECT user_id::text FROM parcel_orders WHERE id = ?`, pb.Data["id"]); uid == e.adminID.String() {
		t.Error("parcel attributed to the admin")
	}
}

func TestDispatchBWalkInBookingsAndDuplicate(t *testing.T) {
	e := newDispatchBEnv(t)
	p1, p2 := dbRandPhone(), dbRandPhone()
	for p2 == p1 {
		p2 = dbRandPhone()
	}
	e.cleanRidesByPhone(p1)
	e.cleanRidesByPhone(p2)
	body := func(p string) map[string]interface{} {
		return map[string]interface{}{"customer_phone": p, "vehicle_type": "bike", "pickup_address": "A", "dropoff_address": "B",
			"pickup_lat": bkPickup[0], "pickup_lng": bkPickup[1], "dropoff_lat": bkDrop[0], "dropoff_lng": bkDrop[1]}
	}
	r1 := e.call(e.h.AdminManualBookRide, http.MethodPost, body(p1))
	r2 := e.call(e.h.AdminManualBookRide, http.MethodPost, body(p2))
	if r1.Code != 201 || r2.Code != 201 {
		t.Fatalf("two walk-in bookings must both succeed: %d %+v / %d %+v", r1.Code, r1, r2.Code, r2)
	}
	cust, _ := r1.Data["customer"].(map[string]interface{})
	if cust["registered"] != false || cust["phone"] != p1 {
		t.Errorf("customer block %+v", cust)
	}
	for _, r := range []dbApiResp{r1, r2} {
		if rider := dbStr(e.db, `SELECT rider_id::text FROM ride_trips WHERE id = ?`, r.Data["id"]); rider == e.adminID.String() || rider == "" {
			t.Errorf("ride attributed to admin / empty: %q", rider)
		}
	}
	if dbStr(e.db, `SELECT role FROM users WHERE phone = ?`, p1) != "customer" {
		t.Error("guest is not a customer")
	}

	dup := e.call(e.h.AdminManualBookRide, http.MethodPost, body(p1))
	if dup.Code != 409 || dup.code() != "active_ride_exists" {
		t.Fatalf("duplicate active ride: %d %+v", dup.Code, dup)
	}
	dup.requireBilingual(t)

	// Cancel the first ride and the same passenger can book again.
	if r := e.putStatus("ride", uuid.MustParse(r1.Data["id"].(string)), "cancelled", nil); r.Code != 200 {
		t.Fatalf("cancel: %d %+v", r.Code, r)
	}
	if again := e.call(e.h.AdminManualBookRide, http.MethodPost, body(p1)); again.Code != 201 {
		t.Fatalf("re-book after cancel: %d %+v", again.Code, again)
	}
}

func TestDispatchBPhoneNormalisationSameCustomer(t *testing.T) {
	e := newDispatchBEnv(t)
	local := dbRandPhone()
	e.cleanRidesByPhone(local)
	forms := []string{local, "88" + local, "+88" + local, " " + local[:4] + "-" + local[4:] + " "}
	var riders []string
	for _, f := range forms {
		r := e.call(e.h.AdminManualBookRide, http.MethodPost, map[string]interface{}{"customer_phone": f, "vehicle_type": "bike",
			"pickup_address": "A", "dropoff_address": "B",
			"pickup_lat": bkPickup[0], "pickup_lng": bkPickup[1], "dropoff_lat": bkDrop[0], "dropoff_lng": bkDrop[1]})
		if len(riders) == 0 {
			if r.Code != 201 {
				t.Fatalf("first booking with %q: %d %+v", f, r.Code, r)
			}
			riders = append(riders, dbStr(e.db, `SELECT rider_id::text FROM ride_trips WHERE id = ?`, r.Data["id"]))
			continue
		}
		// Same customer => the active-ride guard fires, proving the variant resolved to the same user.
		if r.Code != 409 || r.code() != "active_ride_exists" {
			t.Errorf("variant %q should map to the same customer (409 active_ride_exists), got %d %+v", f, r.Code, r)
		}
	}
	if n := dbCount(e.db, `SELECT COUNT(*) FROM users WHERE phone IN ?`, []string{local, "88" + local, "+88" + local}); n != 1 {
		t.Errorf("users created for one number = %d, want 1", n)
	}

	// An existing user stored with the +880 form is matched by a local-form booking.
	other := dbRandPhone()
	uid := uuid.New()
	e.exec(`INSERT INTO users (id, phone, full_name, role, status, phone_verified) VALUES (?, ?, 'Existing Person', 'customer', 'active', true)`, uid, "+88"+other)
	e.cleanRidesByPhone(other)
	r := e.call(e.h.AdminManualBookRide, http.MethodPost, map[string]interface{}{"customer_phone": other, "vehicle_type": "bike",
		"pickup_address": "A", "dropoff_address": "B",
		"pickup_lat": bkPickup[0], "pickup_lng": bkPickup[1], "dropoff_lat": bkDrop[0], "dropoff_lng": bkDrop[1]})
	if r.Code != 201 {
		t.Fatalf("existing-user booking: %d %+v", r.Code, r)
	}
	if got := dbStr(e.db, `SELECT rider_id::text FROM ride_trips WHERE id = ?`, r.Data["id"]); got != uid.String() {
		t.Errorf("booking attributed to %s, want the existing +88 user %s", got, uid)
	}
	if cust, _ := r.Data["customer"].(map[string]interface{}); cust["registered"] != true || cust["name"] != "Existing Person" {
		t.Errorf("customer block %+v", cust)
	}
}

func TestDispatchBValidation(t *testing.T) {
	e := newDispatchBEnv(t)
	base := func() map[string]interface{} {
		return map[string]interface{}{"customer_phone": dbRandPhone(), "vehicle_type": "bike", "pickup_address": "A", "dropoff_address": "B",
			"pickup_lat": bkPickup[0], "pickup_lng": bkPickup[1], "dropoff_lat": bkDrop[0], "dropoff_lng": bkDrop[1]}
	}
	for name, mut := range map[string]func(m map[string]interface{}){
		"zero coords":    func(m map[string]interface{}) { m["pickup_lat"], m["pickup_lng"] = 0, 0 },
		"outside BD":     func(m map[string]interface{}) { m["dropoff_lat"], m["dropoff_lng"] = 51.5, -0.12 },
		"missing coords": func(m map[string]interface{}) { delete(m, "pickup_lat"); delete(m, "pickup_lng") },
	} {
		b := base()
		mut(b)
		r := e.call(e.h.AdminManualBookRide, http.MethodPost, b)
		if r.Code != 400 || r.code() != "invalid_coordinates" {
			t.Errorf("%s: %d %+v", name, r.Code, r)
		}
		r.requireBilingual(t)
		est := e.estimate(map[string]interface{}{"type": "ride", "vehicle_type": "bike", "pickup_lat": b["pickup_lat"], "pickup_lng": b["pickup_lng"], "dropoff_lat": b["dropoff_lat"], "dropoff_lng": b["dropoff_lng"]})
		if est.Code != 400 || est.code() != "invalid_coordinates" {
			t.Errorf("estimate %s: %d %+v", name, est.Code, est)
		}
	}
	for _, p := range []string{"", "12345", "01212345678", "abc", "+8801"} {
		b := base()
		b["customer_phone"] = p
		if r := e.call(e.h.AdminManualBookRide, http.MethodPost, b); r.Code != 400 || r.code() != "invalid_phone" {
			t.Errorf("phone %q: %d %+v", p, r.Code, r)
		}
	}
	b := base()
	b["vehicle_type"] = "spaceship"
	if r := e.call(e.h.AdminManualBookRide, http.MethodPost, b); r.Code != 400 || r.code() != "invalid_vehicle_type" {
		t.Errorf("vehicle: %d %+v", r.Code, r)
	}
	// Bad driver ids never leak DB errors.
	b = base()
	b["driver_id"] = "not-a-uuid"
	if r := e.call(e.h.AdminManualBookRide, http.MethodPost, b); r.Code != 400 || r.code() != "driver_unavailable" {
		t.Errorf("bad driver: %d %+v", r.Code, r)
	}
	b = base()
	b["driver_id"] = uuid.New().String()
	if r := e.call(e.h.AdminManualBookRide, http.MethodPost, b); r.Code != 400 || r.code() != "driver_unavailable" {
		t.Errorf("unknown driver: %d %+v", r.Code, r)
	}
}

func TestDispatchBOfflineDriver(t *testing.T) {
	e := newDispatchBEnv(t)
	drv, _ := e.newDriver("offline")
	phone := dbRandPhone()
	e.cleanRidesByPhone(phone)
	body := map[string]interface{}{"customer_phone": phone, "vehicle_type": "bike", "pickup_address": "A", "dropoff_address": "B",
		"pickup_lat": bkPickup[0], "pickup_lng": bkPickup[1], "dropoff_lat": bkDrop[0], "dropoff_lng": bkDrop[1], "driver_id": drv.String()}
	r := e.call(e.h.AdminManualBookRide, http.MethodPost, body)
	if r.Code != 409 || r.code() != "driver_offline" {
		t.Fatalf("offline driver: %d %+v", r.Code, r)
	}
	r.requireBilingual(t)
	if n := dbCount(e.db, `SELECT COUNT(*) FROM ride_trips rt JOIN users u ON u.id = rt.rider_id WHERE u.phone = ?`, phone); n != 0 {
		t.Errorf("a ride was created despite the 409 (%d)", n)
	}
	if n := dbCount(e.db, `SELECT COUNT(*) FROM users WHERE phone = ?`, phone); n != 0 {
		t.Errorf("guest customer leaked from the rolled-back booking (%d)", n)
	}

	body["force_offline"] = true
	r = e.call(e.h.AdminManualBookRide, http.MethodPost, body)
	if r.Code != 201 || r.Data["status"] != "accepted" || r.Data["driver_id"] != drv.String() {
		t.Fatalf("forced offline booking: %d %+v", r.Code, r)
	}
	if got := dbStr(e.db, `SELECT status FROM drivers WHERE id = ?`, drv); got != "offline" {
		t.Errorf("offline driver status flipped to %q", got)
	}

	// Parcel path, with an online driver: booking marks the rider busy.
	on, _ := e.newDriver("online")
	sender := dbRandPhone()
	e.cleanRidesByPhone(sender)
	pr := e.call(e.h.AdminManualBookParcel, http.MethodPost, map[string]interface{}{
		"sender_phone": sender, "receiver_name": "R", "receiver_phone": "01712345678",
		"pickup_address": "A", "dropoff_address": "B", "driver_id": on.String(),
		"pickup_lat": bkPickup[0], "pickup_lng": bkPickup[1], "dropoff_lat": bkDrop[0], "dropoff_lng": bkDrop[1]})
	if pr.Code != 201 || pr.Data["status"] != "rider_assigned" {
		t.Fatalf("parcel with driver: %d %+v", pr.Code, pr)
	}
	if got := dbStr(e.db, `SELECT status FROM drivers WHERE id = ?`, on); got != "busy" {
		t.Errorf("online driver status = %q, want busy", got)
	}
	// Offline driver on a parcel needs the same confirmation.
	pr = e.call(e.h.AdminManualBookParcel, http.MethodPost, map[string]interface{}{
		"sender_phone": sender, "receiver_name": "R", "receiver_phone": "01712345678",
		"pickup_address": "A", "dropoff_address": "B", "driver_id": drv.String(),
		"pickup_lat": bkPickup[0], "pickup_lng": bkPickup[1], "dropoff_lat": bkDrop[0], "dropoff_lng": bkDrop[1]})
	if pr.Code != 409 || pr.code() != "driver_offline" {
		t.Errorf("parcel offline driver: %d %+v", pr.Code, pr)
	}
}

func TestDispatchBTrackingCodesUnique(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 20000; i++ {
		c := dispatchBookTrackingCode()
		if len(c) != 12 || !strings.HasPrefix(c, "KZA-") || strings.ContainsAny(c[4:], "01OI") {
			t.Fatalf("bad code %q", c)
		}
		if seen[c] {
			t.Fatalf("collision after %d codes: %s", i, c)
		}
		seen[c] = true
	}
}

func TestDispatchBPhoneNormaliser(t *testing.T) {
	for in, want := range map[string]string{
		"01712345678": "01712345678", "8801712345678": "01712345678", "+8801712345678": "01712345678",
		" 017-1234 5678 ": "01712345678", "+880 1712-345678": "01712345678",
	} {
		got, variants, ok := dispatchBookNormalizePhone(in)
		if !ok || got != want || len(variants) != 3 {
			t.Errorf("%q -> %q %v %v", in, got, variants, ok)
		}
	}
	for _, in := range []string{"", "1712345678", "0171234567", "01212345678", "0171234567a", "+8801"} {
		if _, _, ok := dispatchBookNormalizePhone(in); ok {
			t.Errorf("%q should be invalid", in)
		}
	}
}

func dbContains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}
