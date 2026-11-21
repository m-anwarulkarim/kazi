package platform

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
)

// Integration tests for the merchant <-> rider endpoints. Env-gated:
//   DISPATCH_TEST_DSN="host=localhost port=55434 user=postgres password=tmp dbname=kazi_test sslmode=disable"

// mfCall invokes a handler as `uid` with JWT role `role` and chi URL params.
func (f *dcFixture) mfCall(fn http.HandlerFunc, method, url string, body interface{}, uid uuid.UUID, role string, params map[string]string) dcResp {
	var rd bytes.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = *bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, url, &rd)
	req.RemoteAddr = "203.0.113.7:4455"
	ctx := context.WithValue(req.Context(), middleware.UserIDKey, uid)
	ctx = context.WithValue(ctx, middleware.UserRoleKey, role)
	rctx := chi.NewRouteContext()
	for k, v := range params {
		rctx.URLParams.Add(k, v)
	}
	ctx = context.WithValue(ctx, chi.RouteCtxKey, rctx)
	rec := httptest.NewRecorder()
	fn(rec, req.WithContext(ctx))
	out := dcResp{Code: rec.Code, Raw: rec.Body.String()}
	_ = json.Unmarshal(rec.Body.Bytes(), &out.Body)
	return out
}

// mfMerchant creates a merchant with a store location at the test point and returns (merchant, owner user).
func (f *dcFixture) mfMerchant() (uuid.UUID, uuid.UUID) {
	mid := f.merchantAt(tstLat, tstLng)
	var row struct{ UserID uuid.UUID }
	f.db.Raw(`SELECT user_id FROM merchants WHERE id = ?`, mid).Scan(&row)
	owner := row.UserID
	f.exec(`UPDATE merchants SET phone = '01711223344', full_address = 'Test Road, Cox''s Bazar' WHERE id = ?`, mid)
	return mid, owner
}

func (f *dcFixture) mfStaff(mid uuid.UUID, role string, active bool) uuid.UUID {
	uid := f.user("merchant")
	f.exec(`INSERT INTO merchant_staff (merchant_id, user_id, role, is_active) VALUES (?, ?, ?, ?)`, mid, uid, role, active)
	f.t.Cleanup(func() { f.db.Exec(`DELETE FROM merchant_staff WHERE user_id = ?`, uid) })
	return uid
}

func (f *dcFixture) mfOrder(mid uuid.UUID, status, orderType string) uuid.UUID {
	id := uuid.New()
	f.exec(`INSERT INTO orders (id, order_number, user_id, merchant_id, status, order_type, subtotal, total_amount)
	        VALUES (?, ?, ?, ?, ?, ?, 1000, 1000)`, id, "T"+uuid.NewString()[:10], f.user("customer"), mid, status, orderType)
	f.orderIDs = append(f.orderIDs, id)
	return id
}

func (f *dcFixture) orderState(id uuid.UUID) (status string, driver string) {
	var row struct {
		Status string
		Driver *string
	}
	f.db.Raw(`SELECT status, driver_id::text AS driver FROM orders WHERE id = ?`, id).Scan(&row)
	if row.Driver != nil {
		driver = *row.Driver
	}
	return row.Status, driver
}

func (f *dcFixture) driverPhone(id uuid.UUID) string {
	var p string
	f.db.Raw(`SELECT u.phone FROM drivers d JOIN users u ON u.id = d.user_id WHERE d.id = ?`, id).Scan(&p)
	return p
}

func (f *dcFixture) activeJobs(driver uuid.UUID) int {
	var n int
	f.db.Raw(`SELECT `+dispatchCoreActiveExpr+` FROM drivers d WHERE d.id = ?`, driver).Scan(&n)
	return n
}

func (f *dcFixture) dispatch(uid uuid.UUID, role string, order uuid.UUID) dcResp {
	return f.mfCall(f.h.MerchantDispatchOrderRider, "POST", "/my/orders/x/dispatch-rider",
		map[string]interface{}{"auto_assign": true}, uid, role, map[string]string{"id": order.String()})
}

func mfAssertBilingual(t *testing.T, r dcResp) {
	t.Helper()
	if !strings.Contains(r.Body.Message, " | ") {
		t.Fatalf("message is not bilingual: %q", r.Body.Message)
	}
	for _, leak := range []string{"SQLSTATE", "pq:", "pgx", "violates", "value too long", "gorm", "ERROR:"} {
		if strings.Contains(r.Raw, leak) {
			t.Fatalf("response leaks internal detail %q: %s", leak, r.Raw)
		}
	}
}

func TestMerchantNearbyRidersAnonymised(t *testing.T) {
	f := newDCFixture(t)
	mid, owner := f.mfMerchant()
	nearOnline := f.driver(dcDrv{status: "online", verified: true, dLat: 0.001, name: "Secret Rider One"})
	f.driver(dcDrv{status: "busy", verified: true, dLat: 0.0100, name: "Secret Rider Two"})
	f.driver(dcDrv{status: "online", verified: true, dLat: 0.002, ageMin: 30, name: "Stale Rider"}) // stale GPS
	f.driver(dcDrv{status: "online", verified: false, dLat: 0.002, name: "Unverified Rider"})       // unverified
	f.driver(dcDrv{status: "offline", verified: true, dLat: 0.002, name: "Offline Rider"})          // offline
	f.driver(dcDrv{status: "online", verified: true, dLat: 0.6, name: "Far Rider"})                 // ~66 km away
	phone := f.driverPhone(nearOnline)

	r := f.mfCall(f.h.MerchantNearbyRiders, "GET", "/my/nearby-riders", nil, owner, "merchant", nil)
	if r.Code != 200 {
		t.Fatalf("nearby: %d %s", r.Code, r.Raw)
	}
	for _, leak := range []string{"Secret Rider", "Stale", "Unverified", "Offline", "Far Rider", f.tag, phone, "T-1", `"lat"`, `"lng"`, "latitude", "longitude", `"id"`, `"phone"`, "full_name", "vehicle_number", "user_id"} {
		if strings.Contains(r.Raw, leak) {
			t.Fatalf("response leaks %q: %s", leak, r.Raw)
		}
	}
	d := r.Body.Data
	for _, k := range []string{"online_count", "busy_count", "total_active_count", "nearest_distance_km", "eta_minutes", "riders"} {
		if _, ok := d[k]; !ok {
			t.Fatalf("missing key %s: %s", k, r.Raw)
		}
	}
	if len(d) != 6 {
		t.Fatalf("unexpected extra top-level keys: %s", r.Raw)
	}
	if d["online_count"].(float64) != 1 || d["busy_count"].(float64) != 1 || d["total_active_count"].(float64) != 2 {
		t.Fatalf("counts wrong: %s", r.Raw)
	}
	riders := d["riders"].([]interface{})
	if len(riders) != 2 {
		t.Fatalf("want 2 riders, got %s", r.Raw)
	}
	for _, x := range riders {
		m := x.(map[string]interface{})
		if len(m) != 3 {
			t.Fatalf("rider entry has identifying/extra keys: %v", m)
		}
		dist := m["distance_km"].(float64)
		if math.Abs(dist*2-math.Round(dist*2)) > 1e-9 {
			t.Fatalf("distance not rounded to 0.5: %v", dist)
		}
		if m["vehicle_type"] == nil || m["status"] == nil {
			t.Fatalf("entry: %v", m)
		}
	}
	if d["eta_minutes"] == nil || d["nearest_distance_km"] == nil {
		t.Fatalf("eta/nearest missing: %s", r.Raw)
	}

	// staff of any role may look; strangers and unnamed admins may not
	kitchen := f.mfStaff(mid, "kitchen", true)
	if r := f.mfCall(f.h.MerchantNearbyRiders, "GET", "/x", nil, kitchen, "staff", nil); r.Code != 200 {
		t.Fatalf("kitchen nearby: %d %s", r.Code, r.Raw)
	}
	stranger := f.user("customer")
	if r := f.mfCall(f.h.MerchantNearbyRiders, "GET", "/x", nil, stranger, "customer", nil); r.Code != 403 || r.errCode() != "no_merchant" {
		t.Fatalf("stranger: %d %s", r.Code, r.Raw)
	}
	if r := f.mfCall(f.h.MerchantNearbyRiders, "GET", "/x", nil, f.adminID, "admin", nil); r.Code != 400 || r.errCode() != "merchant_required" {
		t.Fatalf("admin without merchant: %d %s", r.Code, r.Raw)
	}
	if r := f.mfCall(f.h.MerchantNearbyRiders, "GET", "/x?merchant_id="+mid.String(), nil, f.adminID, "admin", nil); r.Code != 200 {
		t.Fatalf("admin with merchant: %d %s", r.Code, r.Raw)
	}
	if r := f.mfCall(f.h.MerchantNearbyRiders, "GET", "/x?merchant_id="+uuid.NewString(), nil, f.adminID, "admin", nil); r.Code != 400 {
		t.Fatalf("admin with unknown merchant: %d %s", r.Code, r.Raw)
	}
}

func TestMerchantResolveMerchantID(t *testing.T) {
	f := newDCFixture(t)
	mid, owner := f.mfMerchant()
	other, _ := f.mfMerchant()
	manager := f.mfStaff(mid, "manager", true)
	cashier := f.mfStaff(mid, "cashier", true)
	inactive := f.mfStaff(mid, "manager", false)

	resolve := func(uid uuid.UUID, role, query string) uuid.UUID {
		req := httptest.NewRequest("GET", "/x"+query, nil)
		ctx := context.WithValue(req.Context(), middleware.UserIDKey, uid)
		ctx = context.WithValue(ctx, middleware.UserRoleKey, role)
		return f.h.resolveMerchantID(req.WithContext(ctx))
	}
	if resolve(owner, "merchant", "") != mid {
		t.Fatal("owner")
	}
	if resolve(manager, "staff", "") != mid {
		t.Fatal("manager staff")
	}
	if resolve(cashier, "staff", "") != uuid.Nil {
		t.Fatal("cashier has no catalog/ads rights")
	}
	if resolve(inactive, "staff", "") != uuid.Nil {
		t.Fatal("inactive staff")
	}
	if resolve(f.adminID, "admin", "") != uuid.Nil {
		t.Fatal("admin without merchant_id must resolve to Nil, never the oldest merchant")
	}
	if resolve(f.adminID, "super_admin", "?merchant_id="+other.String()) != other {
		t.Fatal("admin naming a merchant")
	}
	if resolve(f.adminID, "admin", "?merchant_id=not-a-uuid") != uuid.Nil {
		t.Fatal("admin invalid merchant id")
	}
	if resolve(owner, "merchant", "?merchant_id="+other.String()) != mid {
		t.Fatal("non-admin cannot choose another merchant")
	}
}

func TestMerchantDispatchStaffAndOwnership(t *testing.T) {
	f := newDCFixture(t)
	mid, owner := f.mfMerchant()
	other, otherOwner := f.mfMerchant()
	manager := f.mfStaff(mid, "manager", true)
	kitchen := f.mfStaff(mid, "kitchen", true)
	gone := f.mfStaff(mid, "kitchen", false)
	for i := 0; i < 4; i++ {
		f.okDriver(float64(i) * 0.001)
	}

	own := f.mfOrder(mid, "ready", "delivery")
	foreign := f.mfOrder(other, "ready", "delivery")

	if r := f.dispatch(kitchen, "staff", foreign); r.Code != 403 || r.errCode() != "not_your_order" {
		t.Fatalf("kitchen on another store: %d %s", r.Code, r.Raw)
	}
	if r := f.dispatch(owner, "merchant", foreign); r.Code != 403 {
		t.Fatalf("owner on another store: %d %s", r.Code, r.Raw)
	}
	if r := f.dispatch(gone, "staff", own); r.Code != 403 {
		t.Fatalf("inactive staff: %d %s", r.Code, r.Raw)
	}
	if st, drv := f.orderState(foreign); st != "ready" || drv != "" {
		t.Fatalf("foreign order was touched: %s %s", st, drv)
	}

	r := f.dispatch(kitchen, "staff", own)
	if r.Code != 200 || r.Body.Data["assigned"] != true {
		t.Fatalf("kitchen dispatch: %d %s", r.Code, r.Raw)
	}
	drv, _ := r.Body.Data["driver"].(map[string]interface{})
	if len(drv) != 3 || drv["full_name"] == nil || drv["vehicle_type"] == nil || drv["vehicle_number"] == nil {
		t.Fatalf("driver payload: %v", drv)
	}
	if st, d := f.orderState(own); st != "ready" || d == "" {
		t.Fatalf("order state after dispatch: %s %s", st, d)
	}
	if strings.Contains(r.Raw, f.driverPhone(uuid.MustParse(f.orderDriver(own)))) {
		t.Fatalf("rider phone leaked: %s", r.Raw)
	}
	// repeated dispatch is idempotent and phone-free
	again := f.dispatch(manager, "staff", own)
	if again.Code != 200 || again.Body.Data["assigned"] != true || strings.Contains(again.Raw, `"phone"`) {
		t.Fatalf("second dispatch: %d %s", again.Code, again.Raw)
	}
	// admin may dispatch for any order (the order names the merchant)
	adminOrder := f.mfOrder(other, "preparing", "delivery")
	if r := f.dispatch(f.adminID, "admin", adminOrder); r.Code != 200 {
		t.Fatalf("admin dispatch: %d %s", r.Code, r.Raw)
	}
	_ = otherOwner
	// audit row written
	var n int64
	f.db.Raw(`SELECT COUNT(*) FROM audit_logs WHERE user_id = ? AND action = 'merchant.dispatch.assign_rider'`, kitchen).Scan(&n)
	if n != 1 {
		t.Fatalf("audit rows: %d", n)
	}
}

func (f *dcFixture) orderDriver(id uuid.UUID) string {
	_, d := f.orderState(id)
	if d == "" {
		return uuid.Nil.String()
	}
	return d
}

func TestMerchantDispatchStateCases(t *testing.T) {
	f := newDCFixture(t)
	mid, owner := f.mfMerchant()

	for _, st := range []string{"delivered", "cancelled", "refunded"} {
		o := f.mfOrder(mid, st, "delivery")
		r := f.dispatch(owner, "merchant", o)
		if r.Code != 400 || r.errCode() != "entity_terminal" {
			t.Fatalf("%s: %d %s", st, r.Code, r.Raw)
		}
		mfAssertBilingual(t, r)
	}
	for _, ot := range []string{"pickup", "dine_in"} {
		o := f.mfOrder(mid, "ready", ot)
		r := f.dispatch(owner, "merchant", o)
		if r.Code != 400 || r.errCode() != "rider_not_needed" {
			t.Fatalf("%s: %d %s", ot, r.Code, r.Raw)
		}
		mfAssertBilingual(t, r)
	}
	pending := f.mfOrder(mid, "pending", "delivery")
	r := f.dispatch(owner, "merchant", pending)
	if r.Code != 409 || r.errCode() != "order_not_confirmed" {
		t.Fatalf("pending: %d %s", r.Code, r.Raw)
	}
	if st, _ := f.orderState(pending); st != "pending" {
		t.Fatalf("pending order status was flipped to %s", st)
	}
	var hist int64
	f.db.Raw(`SELECT COUNT(*) FROM order_status_history WHERE order_id = ?`, pending).Scan(&hist)
	if hist != 0 {
		t.Fatal("history row written for a refused dispatch")
	}

	// no rider anywhere (seeded riders are stale/offline; only a stale fixture rider exists)
	f.driver(dcDrv{status: "online", verified: true, ageMin: 45})
	ready := f.mfOrder(mid, "ready", "delivery")
	r = f.dispatch(owner, "merchant", ready)
	if r.Code != 409 || r.errCode() != "no_driver_available" {
		t.Fatalf("no driver: %d %s", r.Code, r.Raw)
	}
	mfAssertBilingual(t, r)
	if st, d := f.orderState(ready); st != "ready" || d != "" {
		t.Fatalf("order changed on failed dispatch: %s %s", st, d)
	}

	// scheduled orders need a rider like delivery orders
	f.okDriver(0.001)
	sched := f.mfOrder(mid, "confirmed", "scheduled")
	if r := f.dispatch(owner, "merchant", sched); r.Code != 200 {
		t.Fatalf("scheduled: %d %s", r.Code, r.Raw)
	}
	if st, _ := f.orderState(sched); st != "confirmed" {
		t.Fatalf("status changed to %s", st)
	}

	// bad / unknown ids
	if r := f.mfCall(f.h.MerchantDispatchOrderRider, "POST", "/x", nil, owner, "merchant", map[string]string{"id": "nope"}); r.Code != 400 {
		t.Fatalf("bad id: %d", r.Code)
	}
	mfAssertBilingual(t, f.mfCall(f.h.MerchantDispatchOrderRider, "POST", "/x", nil, owner, "merchant", map[string]string{"id": "nope"}))
	if r := f.dispatch(owner, "merchant", uuid.New()); r.Code != 404 {
		t.Fatalf("unknown order: %d %s", r.Code, r.Raw)
	}
}

func TestMerchantDispatchConcurrency(t *testing.T) {
	f := newDCFixture(t)
	mid, owner := f.mfMerchant()

	// One rider with exactly one free slot (capacity is 3): two concurrent dispatches for two
	// different orders must never both receive that rider.
	for round := 0; round < 5; round++ {
		drv := f.okDriver(0.001)
		f.exec(`UPDATE parcel_orders SET driver_id = ? WHERE id = ?`, drv, f.parcel("placed"))
		f.exec(`UPDATE parcel_orders SET driver_id = ? WHERE id = ?`, drv, f.parcel("rider_assigned"))
		o1, o2 := f.mfOrder(mid, "ready", "delivery"), f.mfOrder(mid, "ready", "delivery")
		res := make([]dcResp, 2)
		var wg sync.WaitGroup
		for i, o := range []uuid.UUID{o1, o2} {
			wg.Add(1)
			go func(i int, o uuid.UUID) { defer wg.Done(); res[i] = f.dispatch(owner, "merchant", o) }(i, o)
		}
		wg.Wait()
		wins := 0
		for _, r := range res {
			switch {
			case r.Code == 200:
				wins++
			case r.Code == 409 && r.errCode() == "no_driver_available":
			default:
				t.Fatalf("round %d unexpected: %d %s", round, r.Code, r.Raw)
			}
		}
		if wins != 1 {
			t.Fatalf("round %d: %d dispatches got the single free rider: %s | %s", round, wins, res[0].Raw, res[1].Raw)
		}
		if n := f.activeJobs(drv); n != 3 {
			t.Fatalf("round %d: rider carries %d jobs, want exactly 3", round, n)
		}
		// take this rider out of the pool for the next round
		f.exec(`UPDATE drivers SET status = 'offline' WHERE id = ?`, drv)
	}

	// Two riders with one free slot each: both orders are served, by different riders.
	a, b := f.okDriver(0.001), f.okDriver(0.002)
	for _, d := range []uuid.UUID{a, b} {
		f.exec(`UPDATE parcel_orders SET driver_id = ? WHERE id = ?`, d, f.parcel("placed"))
		f.exec(`UPDATE parcel_orders SET driver_id = ? WHERE id = ?`, d, f.parcel("rider_assigned"))
	}
	o1, o2 := f.mfOrder(mid, "ready", "delivery"), f.mfOrder(mid, "ready", "delivery")
	res := make([]dcResp, 2)
	var wg sync.WaitGroup
	for i, o := range []uuid.UUID{o1, o2} {
		wg.Add(1)
		go func(i int, o uuid.UUID) { defer wg.Done(); res[i] = f.dispatch(owner, "merchant", o) }(i, o)
	}
	wg.Wait()
	for _, r := range res {
		if r.Code != 200 {
			t.Fatalf("two riders, two orders: %d %s", r.Code, r.Raw)
		}
	}
	_, d1 := f.orderState(o1)
	_, d2 := f.orderState(o2)
	if d1 == "" || d2 == "" || d1 == d2 {
		t.Fatalf("orders must get different riders: %q %q", d1, d2)
	}
}

func (f *dcFixture) bookBody(over map[string]interface{}) map[string]interface{} {
	b := map[string]interface{}{
		"receiver_name": "Karim", "receiver_phone": "+8801712345678", "dropoff_address": "House 5, Road 2",
		"dropoff_lat": tstLat + 0.03, "dropoff_lng": tstLng + 0.02, "weight_kg": 2.5, "is_fragile": true,
		"cod_amount_bdt": 450.55,
	}
	for k, v := range over {
		b[k] = v
	}
	return b
}

func (f *dcFixture) book(uid uuid.UUID, role string, body map[string]interface{}) dcResp {
	r := f.mfCall(f.h.MerchantBookRider, "POST", "/my/book-rider", body, uid, role, nil)
	if id, err := uuid.Parse(fmt.Sprint(r.Body.Data["id"])); err == nil {
		f.parcels = append(f.parcels, id)
	}
	return r
}

func TestMerchantBookRider(t *testing.T) {
	f := newDCFixture(t)
	mid, owner := f.mfMerchant()
	cashier := f.mfStaff(mid, "cashier", true)
	kitchen := f.mfStaff(mid, "kitchen", true)
	codeRe := regexp.MustCompile(`^KZM-[ABCDEFGHJKLMNPQRSTUVWXYZ23456789]{8}$`)

	// 1. no rider online: booked, unassigned, fare == admin estimate
	body := f.bookBody(nil)
	est := f.mfCall(f.h.EstimateDispatchBooking, "POST", "/estimate", map[string]interface{}{
		"type": "parcel", "pickup_lat": tstLat, "pickup_lng": tstLng,
		"dropoff_lat": body["dropoff_lat"], "dropoff_lng": body["dropoff_lng"], "weight_kg": 2.5, "is_fragile": true,
	}, f.adminID, "admin", nil)
	if est.Code != 200 {
		t.Fatalf("estimate: %d %s", est.Code, est.Raw)
	}
	r := f.book(owner, "merchant", body)
	if r.Code != 201 {
		t.Fatalf("book: %d %s", r.Code, r.Raw)
	}
	d := r.Body.Data
	if d["delivery_fee"].(float64) != est.Body.Data["fare_paisa"].(float64) || d["delivery_fee_bdt"].(float64) != est.Body.Data["fare_bdt"].(float64) {
		t.Fatalf("booked fare %v/%v != admin estimate %v/%v", d["delivery_fee"], d["delivery_fee_bdt"], est.Body.Data["fare_paisa"], est.Body.Data["fare_bdt"])
	}
	if d["distance_km"].(float64) != est.Body.Data["distance_km"].(float64) {
		t.Fatalf("distance differs: %v vs %v", d["distance_km"], est.Body.Data["distance_km"])
	}
	if d["assigned"] != false || d["status"] != "placed" || d["driver"] != nil {
		t.Fatalf("expected unassigned: %s", r.Raw)
	}
	if !codeRe.MatchString(fmt.Sprint(d["tracking_code"])) {
		t.Fatalf("tracking code format: %v", d["tracking_code"])
	}
	if d["cod_amount"].(float64) != 45055 {
		t.Fatalf("cod paisa: %v", d["cod_amount"])
	}
	for _, k := range []string{"id", "pickup_pin", "delivery_otp"} {
		if d[k] == nil || d[k] == "" {
			t.Fatalf("missing %s", k)
		}
	}
	firstCode := fmt.Sprint(d["tracking_code"])

	// 2. a rider is online: assigned atomically, response has name+vehicle only, no phone
	drv := f.driver(dcDrv{status: "online", verified: true, dLat: 0.002, name: "Booked Rider"})
	phone := f.driverPhone(drv)
	r = f.book(cashier, "staff", f.bookBody(map[string]interface{}{"payment_method": "prepaid", "cod_amount_bdt": 0}))
	if r.Code != 201 || r.Body.Data["assigned"] != true || r.Body.Data["status"] != "rider_assigned" {
		t.Fatalf("assigned book: %d %s", r.Code, r.Raw)
	}
	dm, _ := r.Body.Data["driver"].(map[string]interface{})
	if len(dm) != 3 || dm["full_name"] != "Booked Rider" {
		t.Fatalf("driver payload: %v", dm)
	}
	if strings.Contains(r.Raw, phone) || strings.Contains(r.Raw, `"phone"`) {
		t.Fatalf("rider phone in response: %s", r.Raw)
	}
	if f.driverStatus(drv) != "busy" {
		t.Fatalf("driver should be busy, is %s", f.driverStatus(drv))
	}
	var notifLeak int64
	f.db.Raw(`SELECT COUNT(*) FROM notifications WHERE user_id = ? AND data::text LIKE ?`, cashier, "%"+phone+"%").Scan(&notifLeak)
	if notifLeak != 0 {
		t.Fatal("merchant notification carries the rider phone")
	}
	// rider-requests never exposes the rider phone either, and kitchen cannot read it
	lr := f.mfCall(f.h.ListMerchantRiderRequests, "GET", "/my/rider-requests", nil, owner, "merchant", nil)
	if lr.Code != 200 || strings.Contains(lr.Raw, phone) || strings.Contains(lr.Raw, "driver_phone") {
		t.Fatalf("rider-requests: %d phone leaked or failed: %s", lr.Code, lr.Raw)
	}
	if r := f.mfCall(f.h.ListMerchantRiderRequests, "GET", "/x", nil, kitchen, "staff", nil); r.Code != 403 || r.errCode() != "staff_forbidden" {
		t.Fatalf("kitchen rider-requests: %d %s", r.Code, r.Raw)
	}

	// 3. role rules
	if r := f.book(kitchen, "staff", f.bookBody(nil)); r.Code != 403 || r.errCode() != "staff_forbidden" {
		t.Fatalf("kitchen booking: %d %s", r.Code, r.Raw)
	}
	if r := f.book(f.adminID, "admin", f.bookBody(nil)); r.Code != 400 || r.errCode() != "merchant_required" {
		t.Fatalf("admin without merchant: %d %s", r.Code, r.Raw)
	}
	if r := f.book(f.adminID, "admin", f.bookBody(map[string]interface{}{"merchant_id": mid.String()})); r.Code != 201 {
		t.Fatalf("admin with merchant: %d %s", r.Code, r.Raw)
	}

	// 4. invalid coordinates / inputs: 400, no parcel row, bilingual, no silent defaults
	var before int64
	f.db.Raw(`SELECT COUNT(*) FROM parcel_orders WHERE merchant_id = ?`, mid).Scan(&before)
	bad := []map[string]interface{}{
		{"dropoff_lat": 0, "dropoff_lng": 0},
		{"dropoff_lat": nil, "dropoff_lng": nil},
		{"dropoff_lat": 51.5, "dropoff_lng": -0.12},
		{"dropoff_lat": 91.0, "dropoff_lng": 91.9},
		{"pickup_lat": 10.0, "pickup_lng": 50.0},
	}
	for i, o := range bad {
		r := f.book(owner, "merchant", f.bookBody(o))
		if r.Code != 400 || r.errCode() != "invalid_coordinates" {
			t.Fatalf("bad coords #%d: %d %s", i, r.Code, r.Raw)
		}
		mfAssertBilingual(t, r)
	}
	for i, o := range []map[string]interface{}{
		{"receiver_phone": "12345"}, {"receiver_name": ""}, {"dropoff_address": " "}, {"payment_method": "crypto"}, {"weight_kg": 500},
	} {
		if r := f.book(owner, "merchant", f.bookBody(o)); r.Code != 400 {
			t.Fatalf("bad input #%d: %d %s", i, r.Code, r.Raw)
		} else {
			mfAssertBilingual(t, r)
		}
	}
	var after int64
	f.db.Raw(`SELECT COUNT(*) FROM parcel_orders WHERE merchant_id = ?`, mid).Scan(&after)
	if after != before {
		t.Fatalf("rejected bookings created %d rows", after-before)
	}

	// 5. no raw DB text: an over-long sender name makes the INSERT fail inside the database
	r = f.book(owner, "merchant", f.bookBody(map[string]interface{}{"sender_name": strings.Repeat("x", 300)}))
	if r.Code != 500 || r.errCode() != "internal" {
		t.Fatalf("db failure: %d %s", r.Code, r.Raw)
	}
	mfAssertBilingual(t, r)

	// 6. tracking-code collision is retried with a fresh code
	calls := 0
	orig := merchantFixTrackingCode
	merchantFixTrackingCode = func() string {
		calls++
		if calls == 1 {
			return firstCode // already taken by booking #1
		}
		return orig()
	}
	defer func() { merchantFixTrackingCode = orig }()
	r = f.book(owner, "merchant", f.bookBody(nil))
	if r.Code != 201 || calls < 2 {
		t.Fatalf("retry: %d calls=%d %s", r.Code, calls, r.Raw)
	}
	code := fmt.Sprint(r.Body.Data["tracking_code"])
	if code == firstCode || !codeRe.MatchString(code) {
		t.Fatalf("collision not resolved: %s", code)
	}
	var dup int64
	f.db.Raw(`SELECT COUNT(*) FROM parcel_orders WHERE tracking_code = ?`, firstCode).Scan(&dup)
	if dup != 1 {
		t.Fatalf("first code now used %d times", dup)
	}
}

func TestMerchantEstimateRider(t *testing.T) {
	f := newDCFixture(t)
	mid, owner := f.mfMerchant()
	kitchen := f.mfStaff(mid, "kitchen", true)
	cashier := f.mfStaff(mid, "cashier", true)

	body := f.bookBody(nil)
	estBody := func(over map[string]interface{}) map[string]interface{} {
		b := map[string]interface{}{
			"dropoff_lat": body["dropoff_lat"], "dropoff_lng": body["dropoff_lng"],
			"weight_kg": body["weight_kg"], "is_fragile": body["is_fragile"],
		}
		for k, v := range over {
			b[k] = v
		}
		return b
	}
	estimate := func(uid uuid.UUID, role string, b map[string]interface{}) dcResp {
		return f.mfCall(f.h.MerchantEstimateRider, "POST", "/my/book-rider/estimate", b, uid, role, nil)
	}

	var before int64
	f.db.Raw(`SELECT COUNT(*) FROM parcel_orders WHERE merchant_id = ?`, mid).Scan(&before)

	// 1. the preview equals the fee that is booked afterwards
	est := estimate(owner, "merchant", estBody(nil))
	if est.Code != 200 {
		t.Fatalf("estimate: %d %s", est.Code, est.Raw)
	}
	booked := f.book(owner, "merchant", body)
	if booked.Code != 201 {
		t.Fatalf("book: %d %s", booked.Code, booked.Raw)
	}
	for _, k := range []string{"delivery_fee", "delivery_fee_bdt", "distance_km"} {
		if est.Body.Data[k].(float64) != booked.Body.Data[k].(float64) {
			t.Fatalf("%s: estimate %v != booked %v", k, est.Body.Data[k], booked.Body.Data[k])
		}
	}

	// 2. the estimate is read-only: only the one booking above created a parcel row
	var after int64
	f.db.Raw(`SELECT COUNT(*) FROM parcel_orders WHERE merchant_id = ?`, mid).Scan(&after)
	if after != before+1 {
		t.Fatalf("estimate must not create parcels: before=%d after=%d", before, after)
	}

	// 3. role rules: cashier may preview, kitchen may not (same as booking)
	if r := estimate(cashier, "staff", estBody(nil)); r.Code != 200 {
		t.Fatalf("cashier estimate: %d %s", r.Code, r.Raw)
	}
	if r := estimate(kitchen, "staff", estBody(nil)); r.Code != 403 || r.errCode() != "staff_forbidden" {
		t.Fatalf("kitchen estimate: %d %s", r.Code, r.Raw)
	}

	// 4. invalid drop-off: 400 invalid_coordinates, bilingual, no silent defaults
	for i, o := range []map[string]interface{}{
		{"dropoff_lat": 0, "dropoff_lng": 0},
		{"dropoff_lat": nil, "dropoff_lng": nil},
		{"dropoff_lat": 51.5, "dropoff_lng": -0.12},
	} {
		r := estimate(owner, "merchant", estBody(o))
		if r.Code != 400 || r.errCode() != "invalid_coordinates" {
			t.Fatalf("bad coords #%d: %d %s", i, r.Code, r.Raw)
		}
		mfAssertBilingual(t, r)
	}
}
