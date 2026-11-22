package platform

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Integration tests: need a disposable Postgres+PostGIS with the real schema.
//   DISPATCH_TEST_DSN="host=localhost port=55433 user=postgres password=tmp dbname=kazi_test sslmode=disable"

const (
	tstLat = 21.4500 // Cox's Bazar: far from every seeded rider, so only fixtures compete
	tstLng = 91.9700
)

type dcFixture struct {
	t        *testing.T
	db       *gorm.DB
	h        *Handler
	adminID  uuid.UUID
	userIDs  []uuid.UUID
	orderIDs []uuid.UUID
	rideIDs  []uuid.UUID
	parcels  []uuid.UUID
	merchant []uuid.UUID
	drivers  []uuid.UUID
	tag      string
}

func newDCFixture(t *testing.T) *dcFixture {
	dsn := os.Getenv("DISPATCH_TEST_DSN")
	if dsn == "" {
		t.Skip("DISPATCH_TEST_DSN not set")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatalf("db: %v", err)
	}
	f := &dcFixture{t: t, db: db, h: &Handler{db: db}, tag: fmt.Sprintf("ZZT%04d", rand.Intn(10000))}
	f.adminID = f.user("admin")
	t.Cleanup(f.cleanup)
	return f
}

func (f *dcFixture) exec(sql string, args ...interface{}) {
	f.t.Helper()
	if err := f.db.Exec(sql, args...).Error; err != nil {
		f.t.Fatalf("exec %.60s: %v", sql, err)
	}
}

func (f *dcFixture) cleanup() {
	d := f.db
	for _, id := range f.orderIDs {
		d.Exec(`DELETE FROM order_status_history WHERE order_id = ?`, id)
		d.Exec(`DELETE FROM orders WHERE id = ?`, id)
	}
	for _, id := range f.rideIDs {
		d.Exec(`DELETE FROM ride_trips WHERE id = ?`, id)
	}
	for _, id := range f.parcels {
		d.Exec(`DELETE FROM parcel_orders WHERE id = ?`, id)
	}
	for _, id := range f.merchant {
		d.Exec(`DELETE FROM merchants WHERE id = ?`, id)
	}
	for _, id := range f.drivers {
		d.Exec(`DELETE FROM drivers WHERE id = ?`, id)
	}
	for _, id := range f.userIDs {
		d.Exec(`DELETE FROM notifications WHERE user_id = ?`, id)
		d.Exec(`DELETE FROM audit_logs WHERE user_id = ?`, id)
		d.Exec(`DELETE FROM users WHERE id = ?`, id)
	}
}

func (f *dcFixture) user(role string) uuid.UUID {
	id := uuid.New()
	phone := fmt.Sprintf("9%09d%d", rand.Int63n(1e9), rand.Intn(10))
	f.exec(`INSERT INTO users (id, phone, full_name, role) VALUES (?, ?, ?, ?)`, id, phone, f.tag+" "+role, role)
	f.userIDs = append(f.userIDs, id)
	return id
}

type dcDrv struct {
	status       string
	vehicle      string
	verified     bool
	dLat         float64 // offset from the test point (degrees)
	ageMin       int     // minutes since last GPS ping
	name         string
	baseZoneDLat *float64 // offset for the saved working zone (base_lat); nil = no zone saved
	locationMode string   // "" defaults to live_gps (the column's own default)
}

func (f *dcFixture) driver(o dcDrv) uuid.UUID {
	uid := f.user("driver")
	if o.name != "" {
		f.exec(`UPDATE users SET full_name = ? WHERE id = ?`, o.name, uid)
	}
	if o.vehicle == "" {
		o.vehicle = "motorcycle"
	}
	id := uuid.New()
	f.exec(`INSERT INTO drivers (id, user_id, vehicle_type, vehicle_number, status, is_verified, rating_avg,
	          current_location, last_location_update)
	        VALUES (?, ?, ?, 'T-1', ?, ?, 4.5, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography, now() - (? * interval '1 minute'))`,
		id, uid, o.vehicle, o.status, o.verified, tstLng, tstLat+o.dLat, o.ageMin)
	f.drivers = append(f.drivers, id)
	if o.baseZoneDLat != nil {
		f.exec(`UPDATE drivers SET base_lat = ?, base_lng = ?, base_radius_m = 2000 WHERE id = ?`,
			tstLat+*o.baseZoneDLat, tstLng, id)
	}
	if o.locationMode != "" {
		f.exec(`UPDATE drivers SET location_mode = ? WHERE id = ?`, o.locationMode, id)
	}
	return id
}

func (f *dcFixture) okDriver(dLat float64) uuid.UUID {
	return f.driver(dcDrv{status: "online", verified: true, dLat: dLat})
}

func (f *dcFixture) merchantAt(lat, lng float64) uuid.UUID {
	uid := f.user("merchant")
	id := uuid.New()
	f.exec(`INSERT INTO merchants (id, user_id, business_name, slug, location)
	        VALUES (?, ?, ?, ?, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography)`, id, uid, f.tag+" Shop", f.tag+uuid.NewString()[:8], lng, lat)
	f.merchant = append(f.merchant, id)
	return id
}

func (f *dcFixture) order(status, orderType string) uuid.UUID {
	m := f.merchantAt(tstLat, tstLng)
	id := uuid.New()
	f.exec(`INSERT INTO orders (id, order_number, user_id, merchant_id, status, order_type, subtotal, total_amount, metadata)
	        VALUES (?, ?, ?, ?, ?, ?, 1000, 1000, '{"handover_pin":"482913","delivery_otp":"771204"}')`,
		id, "T"+uuid.NewString()[:10], f.user("customer"), m, status, orderType)
	f.orderIDs = append(f.orderIDs, id)
	return id
}

func (f *dcFixture) ride(status, vehicle string) uuid.UUID {
	id := uuid.New()
	f.exec(`INSERT INTO ride_trips (id, rider_id, vehicle_type, status, pickup_location, dropoff_location, metadata)
	        VALUES (?, ?, ?, ?, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography,
	                '{"start_pin":"135790"}')`,
		id, f.user("customer"), vehicle, status, tstLng, tstLat, tstLng+0.01, tstLat+0.01)
	f.rideIDs = append(f.rideIDs, id)
	return id
}

func (f *dcFixture) parcel(status string) uuid.UUID {
	id := uuid.New()
	f.exec(`INSERT INTO parcel_orders (id, tracking_code, user_id, sender_name, sender_phone, pickup_address,
	          pickup_lat, pickup_lng, receiver_name, receiver_phone, dropoff_address, status, pickup_pin, delivery_otp)
	        VALUES (?, ?, ?, 's', '1', 'p', ?, ?, 'r', '2', 'd', ?, '246802', '913579')`,
		id, "T"+strings.ToUpper(uuid.NewString()[:10]), f.user("customer"), tstLat, tstLng, status)
	f.parcels = append(f.parcels, id)
	return id
}

type dcResp struct {
	Code int
	Raw  string
	Body struct {
		Success bool                   `json:"success"`
		Message string                 `json:"message"`
		Data    map[string]interface{} `json:"data"`
		Error   map[string]interface{} `json:"error"`
	}
}

func (r dcResp) errCode() string {
	if r.Body.Error == nil {
		return ""
	}
	s, _ := r.Body.Error["code"].(string)
	return s
}

func (f *dcFixture) call(fn http.HandlerFunc, method, url string, body interface{}) dcResp {
	var rd bytes.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = *bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, url, &rd)
	req.RemoteAddr = "203.0.113.7:4455"
	req = req.WithContext(context.WithValue(req.Context(), middleware.UserIDKey, f.adminID))
	rec := httptest.NewRecorder()
	fn(rec, req)
	out := dcResp{Code: rec.Code, Raw: rec.Body.String()}
	_ = json.Unmarshal(rec.Body.Bytes(), &out.Body)
	return out
}

func (f *dcFixture) assign(eType string, entity, driver uuid.UUID, extra map[string]interface{}) dcResp {
	body := map[string]interface{}{"entity_type": eType, "entity_id": entity.String(), "driver_id": driver.String()}
	for k, v := range extra {
		body[k] = v
	}
	return f.call(f.h.AdminAssignRider, "POST", "/dispatch/assign", body)
}

func (f *dcFixture) unassign(eType string, entity uuid.UUID, extra map[string]interface{}) dcResp {
	body := map[string]interface{}{"entity_type": eType, "entity_id": entity.String()}
	for k, v := range extra {
		body[k] = v
	}
	return f.call(f.h.AdminUnassignRider, "POST", "/dispatch/unassign", body)
}

func (f *dcFixture) driverStatus(id uuid.UUID) string {
	var s string
	f.db.Raw(`SELECT status FROM drivers WHERE id = ?`, id).Scan(&s)
	return s
}

func (f *dcFixture) parcelDriver(id uuid.UUID) string {
	var s *string
	f.db.Raw(`SELECT driver_id::text FROM parcel_orders WHERE id = ?`, id).Scan(&s)
	if s == nil {
		return ""
	}
	return *s
}

func TestDispatchCoreConcurrentAssign(t *testing.T) {
	f := newDCFixture(t)
	a, b := f.okDriver(0), f.okDriver(0.001)

	// With expected_driver_id="" exactly one racer may win.
	p := f.parcel("placed")
	var wg sync.WaitGroup
	res := make([]dcResp, 2)
	for i, d := range []uuid.UUID{a, b} {
		wg.Add(1)
		go func(i int, d uuid.UUID) {
			defer wg.Done()
			res[i] = f.assign("parcel", p, d, map[string]interface{}{"expected_driver_id": ""})
		}(i, d)
	}
	wg.Wait()
	wins, conflicts := 0, 0
	for _, r := range res {
		switch {
		case r.Code == 200:
			wins++
		case r.Code == 409 && r.errCode() == "assignment_conflict":
			conflicts++
		default:
			t.Fatalf("unexpected response %d %s", r.Code, r.Raw)
		}
	}
	if wins != 1 || conflicts != 1 {
		t.Fatalf("wins=%d conflicts=%d", wins, conflicts)
	}
	final := f.parcelDriver(p)
	winner, loser := a, b
	if final == b.String() {
		winner, loser = b, a
	} else if final != a.String() {
		t.Fatalf("parcel driver = %q", final)
	}
	if f.driverStatus(winner) != "busy" || f.driverStatus(loser) != "online" {
		t.Fatalf("statuses winner=%s loser=%s", f.driverStatus(winner), f.driverStatus(loser))
	}

	// Without the guard both calls serialise (last write wins) but state stays consistent.
	p2 := f.parcel("placed")
	c, d := f.okDriver(0), f.okDriver(0.001)
	for i, drv := range []uuid.UUID{c, d} {
		wg.Add(1)
		go func(i int, drv uuid.UUID) {
			defer wg.Done()
			res[i] = f.assign("parcel", p2, drv, nil)
		}(i, drv)
	}
	wg.Wait()
	for _, r := range res {
		if r.Code != 200 {
			t.Fatalf("unguarded assign: %d %s", r.Code, r.Raw)
		}
	}
	final = f.parcelDriver(p2)
	if final != c.String() && final != d.String() {
		t.Fatalf("parcel driver = %q", final)
	}
	for _, drv := range []uuid.UUID{c, d} {
		want := "online"
		if drv.String() == final {
			want = "busy"
		}
		if got := f.driverStatus(drv); got != want {
			t.Fatalf("driver %s status %s want %s", drv, got, want)
		}
	}
}

func TestDispatchCoreExpectedDriverConflict(t *testing.T) {
	f := newDCFixture(t)
	a, b := f.okDriver(0), f.okDriver(0.001)
	p := f.parcel("placed")
	if r := f.assign("parcel", p, a, nil); r.Code != 200 {
		t.Fatalf("assign: %s", r.Raw)
	}
	r := f.assign("parcel", p, b, map[string]interface{}{"expected_driver_id": nil})
	if r.Code != 409 || r.errCode() != "assignment_conflict" {
		t.Fatalf("expected conflict, got %d %s", r.Code, r.Raw)
	}
	if r.Body.Error["current_driver_id"] != a.String() || r.Body.Error["current_driver_name"] == "" {
		t.Fatalf("conflict extras: %v", r.Body.Error)
	}
	if !strings.Contains(r.Body.Message, " | ") {
		t.Fatalf("message not bilingual: %q", r.Body.Message)
	}
	if r := f.assign("parcel", p, b, map[string]interface{}{"expected_driver_id": a.String()}); r.Code != 200 {
		t.Fatalf("matching expectation should pass: %s", r.Raw)
	}
	if f.parcelDriver(p) != b.String() {
		t.Fatal("driver not switched")
	}
	// previous driver is released and was notified
	if f.driverStatus(a) != "online" {
		t.Fatalf("previous driver status %s", f.driverStatus(a))
	}
	var n int
	f.db.Raw(`SELECT COUNT(*) FROM notifications n JOIN drivers d ON d.user_id = n.user_id
	          WHERE d.id = ? AND n.type = 'parcel_unassigned' AND n.title LIKE '% | %'`, a).Scan(&n)
	if n != 1 {
		t.Fatalf("previous driver notifications = %d", n)
	}
}

func TestDispatchCoreOfflineRule(t *testing.T) {
	f := newDCFixture(t)
	off := f.driver(dcDrv{status: "offline", verified: true})
	p := f.parcel("placed")

	r := f.assign("parcel", p, off, nil)
	if r.Code != 409 || r.errCode() != "driver_offline" {
		t.Fatalf("want driver_offline, got %d %s", r.Code, r.Raw)
	}
	if r := f.assign("parcel", p, off, map[string]interface{}{"force_offline": true}); r.Code != 200 {
		t.Fatalf("forced assign: %s", r.Raw)
	}
	if s := f.driverStatus(off); s != "offline" {
		t.Fatalf("status after assign = %s", s)
	}
	if r := f.unassign("parcel", p, nil); r.Code != 200 {
		t.Fatalf("unassign: %s", r.Raw)
	}
	if s := f.driverStatus(off); s != "offline" {
		t.Fatalf("status after unassign = %s", s)
	}

	susp := f.driver(dcDrv{status: "suspended", verified: true})
	unv := f.driver(dcDrv{status: "online", verified: false})
	for _, d := range []uuid.UUID{susp, unv} {
		if r := f.assign("parcel", p, d, map[string]interface{}{"force_offline": true}); r.Code != 400 || r.errCode() != "driver_unavailable" {
			t.Fatalf("want driver_unavailable, got %d %s", r.Code, r.Raw)
		}
	}
}

func TestDispatchCoreAssignGuards(t *testing.T) {
	f := newDCFixture(t)
	d := f.okDriver(0)
	pending := f.order("pending", "delivery")
	if r := f.assign("order", pending, d, nil); r.Code != 409 || r.errCode() != "order_not_confirmed" {
		t.Fatalf("pending order: %d %s", r.Code, r.Raw)
	}
	done := f.parcel("delivered")
	if r := f.assign("parcel", done, d, nil); r.Code != 400 || r.errCode() != "entity_terminal" {
		t.Fatalf("terminal: %d %s", r.Code, r.Raw)
	}
	if r := f.assign("parcel", uuid.New(), d, nil); r.Code != 404 || r.errCode() != "not_found" {
		t.Fatalf("missing: %d %s", r.Code, r.Raw)
	}
	confirmed := f.order("confirmed", "delivery")
	if r := f.assign("order", confirmed, d, nil); r.Code != 200 {
		t.Fatalf("confirmed order: %s", r.Raw)
	}
	var st string
	f.db.Raw(`SELECT status FROM orders WHERE id = ?`, confirmed).Scan(&st)
	if st != "confirmed" {
		t.Fatalf("assign must not change order status, got %s", st)
	}
}

func TestDispatchCoreUnassignGuards(t *testing.T) {
	f := newDCFixture(t)
	d := f.okDriver(0)

	ride := f.ride("in_progress", "bike")
	f.exec(`UPDATE ride_trips SET driver_id = ? WHERE id = ?`, d, ride)
	if r := f.unassign("ride", ride, map[string]interface{}{"force": true}); r.Code != 400 || r.errCode() != "ride_in_progress" {
		t.Fatalf("ride: %d %s", r.Code, r.Raw)
	}
	parcel := f.parcel("in_transit")
	f.exec(`UPDATE parcel_orders SET driver_id = ? WHERE id = ?`, d, parcel)
	if r := f.unassign("parcel", parcel, map[string]interface{}{"force": true}); r.Code != 400 || r.errCode() != "parcel_in_transit" {
		t.Fatalf("parcel: %d %s", r.Code, r.Raw)
	}
	order := f.order("on_the_way", "delivery")
	f.exec(`UPDATE orders SET driver_id = ? WHERE id = ?`, d, order)
	if r := f.unassign("order", order, nil); r.Code != 409 || r.errCode() != "entity_in_progress" {
		t.Fatalf("order: %d %s", r.Code, r.Raw)
	}
	if r := f.unassign("order", order, map[string]interface{}{"force": true, "reason": "rider crashed"}); r.Code != 200 {
		t.Fatalf("forced: %s", r.Raw)
	}
	var st string
	var hist int
	f.db.Raw(`SELECT status FROM orders WHERE id = ?`, order).Scan(&st)
	f.db.Raw(`SELECT COUNT(*) FROM order_status_history WHERE order_id = ? AND status = 'ready'`, order).Scan(&hist)
	if st != "ready" || hist != 1 {
		t.Fatalf("status=%s history=%d", st, hist)
	}
	// customer was told
	var n int
	f.db.Raw(`SELECT COUNT(*) FROM notifications n JOIN orders o ON o.user_id = n.user_id
	          WHERE o.id = ? AND n.type = 'order_update' AND n.body LIKE '% | %'`, order).Scan(&n)
	if n != 1 {
		t.Fatalf("customer notifications = %d", n)
	}

	// normal unassign of an accepted ride goes back to requested
	ride2 := f.ride("accepted", "bike")
	f.exec(`UPDATE ride_trips SET driver_id = ? WHERE id = ?`, d, ride2)
	if r := f.unassign("ride", ride2, nil); r.Code != 200 {
		t.Fatalf("ride2: %s", r.Raw)
	}
	f.db.Raw(`SELECT status FROM ride_trips WHERE id = ?`, ride2).Scan(&st)
	if st != "requested" {
		t.Fatalf("ride status %s", st)
	}
}

func TestDispatchCoreAutoAssign(t *testing.T) {
	f := newDCFixture(t)
	near := f.okDriver(0.001)
	mid := f.okDriver(0.01)
	far := f.okDriver(0.05)
	f.driver(dcDrv{status: "online", verified: true, dLat: 0.0001, ageMin: 30})     // stale GPS, closest
	f.driver(dcDrv{status: "offline", verified: true, dLat: 0.0001})                // offline
	f.driver(dcDrv{status: "online", verified: false, dLat: 0.0001})                // unverified
	f.driver(dcDrv{status: "online", verified: true, dLat: 0.0001, vehicle: "car"}) // wrong vehicle for a bike job

	auto := func(p uuid.UUID) dcResp {
		return f.call(f.h.AdminAutoAssignRider, "POST", "/dispatch/auto-assign",
			map[string]interface{}{"entity_type": "parcel", "entity_id": p.String()})
	}
	p1 := f.parcel("placed")
	r := auto(p1)
	if r.Code != 200 || f.parcelDriver(p1) != near.String() {
		t.Fatalf("nearest fresh driver expected: %d %s (got %s)", r.Code, r.Raw, f.parcelDriver(p1))
	}
	if d, ok := r.Body.Data["distance_km"].(float64); !ok || d <= 0 || d > 1 {
		t.Fatalf("distance_km = %v", r.Body.Data["distance_km"])
	}
	// fill `near` to capacity (3 active)
	f.exec(`UPDATE parcel_orders SET driver_id = ? WHERE id = ?`, near, f.parcel("placed"))
	f.exec(`UPDATE parcel_orders SET driver_id = ? WHERE id = ?`, near, f.parcel("rider_assigned"))
	p2 := f.parcel("placed")
	if r := auto(p2); r.Code != 200 || f.parcelDriver(p2) != mid.String() {
		t.Fatalf("full rider must be skipped: %d %s (got %s)", r.Code, r.Raw, f.parcelDriver(p2))
	}
	// concurrent auto-assigns never pick the same rider
	var wg sync.WaitGroup
	ps := []uuid.UUID{f.parcel("placed"), f.parcel("placed")}
	for _, p := range ps {
		wg.Add(1)
		go func(p uuid.UUID) { defer wg.Done(); auto(p) }(p)
	}
	wg.Wait()
	d0, d1 := f.parcelDriver(ps[0]), f.parcelDriver(ps[1])
	if d0 == "" || d1 == "" {
		t.Fatalf("both should be assigned: %q %q", d0, d1)
	}
	if d0 == near.String() || d1 == near.String() {
		t.Fatal("full rider was picked")
	}
	_ = far

	// car ride picks the car driver only
	ride := f.ride("requested", "car")
	f.driver(dcDrv{status: "online", verified: true, dLat: 0.02, vehicle: "car"})
	r = f.call(f.h.AdminAutoAssignRider, "POST", "/dispatch/auto-assign",
		map[string]interface{}{"entity_type": "ride", "entity_id": ride.String()})
	if r.Code != 200 {
		t.Fatalf("car ride: %d %s", r.Code, r.Raw)
	}
	var vt string
	f.db.Raw(`SELECT d.vehicle_type FROM ride_trips r JOIN drivers d ON d.id = r.driver_id WHERE r.id = ?`, ride).Scan(&vt)
	if vt != "car" {
		t.Fatalf("car ride was given a %q rider", vt)
	}
}

func TestDispatchCoreAutoAssignNoDriver(t *testing.T) {
	f := newDCFixture(t)
	// Only a stale-GPS rider exists near the job; seeded riders are all stale/offline too.
	f.driver(dcDrv{status: "online", verified: true, ageMin: 45})
	p := f.parcel("placed")
	r := f.call(f.h.AdminAutoAssignRider, "POST", "/dispatch/auto-assign",
		map[string]interface{}{"entity_type": "parcel", "entity_id": p.String()})
	if r.Code != 409 || r.errCode() != "no_driver_available" || !strings.Contains(r.Body.Message, " | ") {
		t.Fatalf("got %d %s", r.Code, r.Raw)
	}
}

// TestDispatchCoreAutoAssignLocationMode: a rider in working_zone mode is matched by their saved
// zone's distance even when their live GPS is far away; a rider left on the default live_gps mode
// keeps matching by live GPS exactly as before.
func TestDispatchCoreAutoAssignLocationMode(t *testing.T) {
	f := newDCFixture(t)
	near := 0.001
	far := 0.05

	// GPS far from the job, but opted into working_zone mode with a zone saved near the job: should win.
	zoneRider := f.driver(dcDrv{status: "online", verified: true, dLat: far,
		baseZoneDLat: &near, locationMode: "working_zone"})
	// GPS near the job, default live_gps mode: without the zone rider, this one would win on distance.
	gpsRider := f.driver(dcDrv{status: "online", verified: true, dLat: near})

	p := f.parcel("placed")
	r := f.call(f.h.AdminAutoAssignRider, "POST", "/dispatch/auto-assign",
		map[string]interface{}{"entity_type": "parcel", "entity_id": p.String()})
	if r.Code != 200 || f.parcelDriver(p) != zoneRider.String() {
		t.Fatalf("working_zone rider should win on zone distance: %d %s (got %s, want %s, gps rider %s)",
			r.Code, r.Raw, f.parcelDriver(p), zoneRider, gpsRider)
	}

	// Now prove live_gps (default) mode is unaffected by location_mode at all: the nearer-GPS rider wins
	// when neither rider has opted into working_zone mode.
	f.exec(`UPDATE drivers SET location_mode = 'live_gps' WHERE id = ?`, zoneRider)
	p2 := f.parcel("placed")
	r = f.call(f.h.AdminAutoAssignRider, "POST", "/dispatch/auto-assign",
		map[string]interface{}{"entity_type": "parcel", "entity_id": p2.String()})
	if r.Code != 200 || f.parcelDriver(p2) != gpsRider.String() {
		t.Fatalf("live_gps (default) rider should win on live GPS distance once zone rider reverts: %d %s (got %s)",
			r.Code, r.Raw, f.parcelDriver(p2))
	}
}

func TestDispatchCoreOverview(t *testing.T) {
	f := newDCFixture(t)
	var oldest uuid.UUID
	ids := map[string]bool{}
	for i := 0; i < 60; i++ {
		id := f.parcel("placed")
		f.exec(`UPDATE parcel_orders SET created_at = ? WHERE id = ?`, time.Now().AddDate(-1, 0, -i), id)
		ids[id.String()] = true
		oldest = id
	}
	_ = oldest
	f.order("confirmed", "delivery")
	f.ride("requested", "bike")

	r := f.call(f.h.GetAdminDispatchOverview, "GET", "/dispatch/overview", nil)
	if r.Code != 200 {
		t.Fatalf("overview: %d %s", r.Code, r.Raw)
	}
	for _, secret := range []string{"246802", "913579", "482913", "771204", "135790", "handover_pin", "delivery_otp", "start_pin", "pickup_pin"} {
		if strings.Contains(r.Raw, secret) {
			t.Fatalf("payload leaks %q", secret)
		}
	}
	parcels, _ := r.Body.Data["parcels"].([]interface{})
	found := 0
	for _, it := range parcels {
		row := it.(map[string]interface{})
		if ids[row["id"].(string)] {
			found++
			if row["has_codes"] != true || row["awaiting_rider"] != true || row["requires_rider"] != true {
				t.Fatalf("flags wrong: %v", row)
			}
		}
	}
	if found != 60 {
		t.Fatalf("old active parcels in overview = %d, want 60 (list size %d)", found, len(parcels))
	}
	meta := r.Body.Data["meta"].(map[string]interface{})
	if meta["generated_at"] == nil || meta["truncated"] == nil {
		t.Fatalf("meta: %v", meta)
	}
	stats := r.Body.Data["stats"].(map[string]interface{})
	if stats["unassigned_parcels"].(float64) < 60 {
		t.Fatalf("unassigned_parcels = %v", stats["unassigned_parcels"])
	}
	drivers := r.Body.Data["drivers"].([]interface{})
	if len(drivers) == 0 {
		t.Fatal("no drivers")
	}
	if _, ok := drivers[0].(map[string]interface{})["location_age_sec"]; !ok {
		t.Fatal("driver lacks location_age_sec")
	}

	// a DB failure must surface as 500, never an empty 200
	req := httptest.NewRequest("GET", "/dispatch/overview", nil)
	ctx, cancel := context.WithCancel(req.Context())
	cancel()
	rec := httptest.NewRecorder()
	f.h.GetAdminDispatchOverview(rec, req.WithContext(ctx))
	if rec.Code != 500 || strings.Contains(rec.Body.String(), "context canceled") {
		t.Fatalf("db failure: %d %s", rec.Code, rec.Body.String())
	}
}

func TestDispatchCoreRevealCodesAudit(t *testing.T) {
	f := newDCFixture(t)
	p := f.parcel("placed")
	r := f.call(f.h.RevealDispatchCodes, "POST", "/dispatch/reveal-codes",
		map[string]interface{}{"entity_type": "parcel", "entity_id": p.String()})
	if r.Code != 200 || r.Body.Data["pickup_pin"] != "246802" || r.Body.Data["delivery_otp"] != "913579" {
		t.Fatalf("reveal: %d %s", r.Code, r.Raw)
	}
	var row struct {
		ResourceID *string
		IP         *string
	}
	f.db.Raw(`SELECT resource_id::text AS resource_id, host(ip_address) AS ip FROM audit_logs
	          WHERE user_id = ? AND action = 'admin.dispatch.reveal_codes'`, f.adminID).Scan(&row)
	if row.ResourceID == nil || *row.ResourceID != p.String() || row.IP == nil || *row.IP != "203.0.113.7" {
		t.Fatalf("audit row: %+v", row)
	}
	o := f.order("confirmed", "delivery")
	r = f.call(f.h.RevealDispatchCodes, "POST", "/dispatch/reveal-codes",
		map[string]interface{}{"entity_type": "order", "entity_id": o.String()})
	if r.Body.Data["handover_pin"] != "482913" || r.Body.Data["delivery_otp"] != "771204" {
		t.Fatalf("order codes: %s", r.Raw)
	}
	r = f.call(f.h.RevealDispatchCodes, "POST", "/dispatch/reveal-codes",
		map[string]interface{}{"entity_type": "ride", "entity_id": uuid.NewString()})
	if r.Code != 404 || r.errCode() != "not_found" {
		t.Fatalf("missing: %d %s", r.Code, r.Raw)
	}
}

func TestDispatchCoreDriversSorting(t *testing.T) {
	f := newDCFixture(t)
	name := func(s string) string { return f.tag + "-" + s }
	close := f.driver(dcDrv{status: "online", verified: true, dLat: 0.001, name: name("close")})
	far := f.driver(dcDrv{status: "online", verified: true, dLat: 0.05, name: name("far")})
	busy := f.driver(dcDrv{status: "busy", verified: true, dLat: 0.0005, name: name("busy")})
	off := f.driver(dcDrv{status: "offline", verified: true, dLat: 0.0005, name: name("off")})
	susp := f.driver(dcDrv{status: "suspended", verified: true, dLat: 0.0005, name: name("susp")})
	ride := f.ride("requested", "bike")

	r := f.call(f.h.GetDispatchDrivers, "GET",
		fmt.Sprintf("/dispatch/drivers?entity_type=ride&entity_id=%s&q=%s", ride, f.tag), nil)
	if r.Code != 200 {
		t.Fatalf("drivers: %d %s", r.Code, r.Raw)
	}
	list := r.Body.Data["drivers"].([]interface{})
	var got []string
	for _, it := range list {
		got = append(got, it.(map[string]interface{})["id"].(string))
	}
	want := []string{close.String(), far.String(), busy.String(), off.String(), susp.String()}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("order\n got %v\nwant %v", got, want)
	}
	first := list[0].(map[string]interface{})
	if first["distance_km"] == nil || first["assignable"] != true || first["location_age_sec"] == nil {
		t.Fatalf("first: %v", first)
	}
	last := list[4].(map[string]interface{})
	if last["assignable"] != false || !strings.Contains(last["unassignable_reason"].(string), " | ") {
		t.Fatalf("suspended: %v", last)
	}
	// without an entity: no distance, status order
	r = f.call(f.h.GetDispatchDrivers, "GET", "/dispatch/drivers?q="+f.tag, nil)
	first = r.Body.Data["drivers"].([]interface{})[0].(map[string]interface{})
	if r.Code != 200 || first["distance_km"] != nil {
		t.Fatalf("no entity: %d %v", r.Code, first)
	}
	if r := f.call(f.h.GetDispatchDrivers, "GET", "/dispatch/drivers?entity_type=ride&entity_id=bad", nil); r.Code != 400 {
		t.Fatalf("bad id: %d", r.Code)
	}
}
