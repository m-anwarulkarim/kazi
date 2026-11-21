package restaurant

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/modules/order"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// ── pure unit tests (no database) ───────────────────────────────────

func TestRestoFixToPaisa(t *testing.T) {
	cases := []struct {
		bdt  float64
		want int64
	}{
		{19.99, 1999}, // int64(19.99*100) == 1998
		{4.35, 435},
		{0.29, 29},
		{1.15, 115},
		{100.10, 10010},
		{0, 0},
		{150, 15000},
		{0.005, 1},
	}
	for _, c := range cases {
		if got := restoFixToPaisa(c.bdt); got != c.want {
			t.Errorf("restoFixToPaisa(%v) = %d, want %d", c.bdt, got, c.want)
		}
	}
}

func TestRestoFixValidBDT(t *testing.T) {
	for _, v := range []float64{0, 1, 19.99, 99999999} {
		if !restoFixValidBDT(v) {
			t.Errorf("%v should be valid", v)
		}
	}
	for _, v := range []float64{-1, math.NaN(), math.Inf(1), math.Inf(-1), 1e12} {
		if restoFixValidBDT(v) {
			t.Errorf("%v should be invalid", v)
		}
	}
}

func TestRestoFixDhakaDayBoundary(t *testing.T) {
	cases := []struct {
		now        string
		date       string
		start, end string
	}{
		// 23:30 UTC on the 9th is 05:30 on the 10th in Dhaka.
		{"2026-03-09T23:30:00Z", "2026-03-10", "2026-03-09T18:00:00Z", "2026-03-10T18:00:00Z"},
		{"2026-03-09T17:59:59Z", "2026-03-09", "2026-03-08T18:00:00Z", "2026-03-09T18:00:00Z"},
		{"2026-03-09T18:00:00Z", "2026-03-10", "2026-03-09T18:00:00Z", "2026-03-10T18:00:00Z"},
		{"2026-12-31T20:00:00Z", "2027-01-01", "2026-12-31T18:00:00Z", "2027-01-01T18:00:00Z"},
	}
	for _, c := range cases {
		now, _ := time.Parse(time.RFC3339, c.now)
		date, s, e := restoFixDhakaDay(now)
		if date != c.date || s.Format(time.RFC3339) != c.start || e.Format(time.RFC3339) != c.end {
			t.Errorf("now=%s got (%s, %s, %s) want (%s, %s, %s)", c.now, date, s.Format(time.RFC3339), e.Format(time.RFC3339), c.date, c.start, c.end)
		}
	}
}

func TestRestoFixBuildUpdates(t *testing.T) {
	str := func(s string) *string { return &s }
	num := func(f float64) *float64 { return &f }
	n := func(i int) *int { return &i }

	u, err := restoFixBuildUpdates(&UpdateRestaurantRequest{}, false)
	if err != nil || len(u) != 0 {
		t.Fatalf("empty request must produce no updates, got %v %v", u, err)
	}

	u, err = restoFixBuildUpdates(&UpdateRestaurantRequest{Description: str(""), FullAddress: str("  "), AvgPrepTime: n(0)}, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"description", "full_address", "prep_time_avg"} {
		if v, ok := u[k]; !ok || v != nil {
			t.Errorf("%s must be cleared to NULL, got %v (present=%v)", k, v, ok)
		}
	}
	if _, ok := u["status"]; ok {
		t.Error("status must never be part of a profile update")
	}

	if _, err = restoFixBuildUpdates(&UpdateRestaurantRequest{Name: str("x")}, false); err == nil {
		t.Error("1-char name must be rejected")
	}
	if _, err = restoFixBuildUpdates(&UpdateRestaurantRequest{MinOrderAmount: num(-5)}, false); err == nil {
		t.Error("negative min order must be rejected")
	}
	if _, err = restoFixBuildUpdates(&UpdateRestaurantRequest{AvgPrepTime: n(9999)}, false); err == nil {
		t.Error("absurd prep time must be rejected")
	}
	yes := true
	u, _ = restoFixBuildUpdates(&UpdateRestaurantRequest{IsFeatured: &yes}, false)
	if _, ok := u["is_featured"]; ok {
		t.Error("is_featured must be ignored for non-admin builds")
	}
	u, _ = restoFixBuildUpdates(&UpdateRestaurantRequest{IsFeatured: &yes}, true)
	if u["is_featured"] != true {
		t.Error("is_featured must be honoured for admin builds")
	}
}

func TestPublicMerchantJSON(t *testing.T) {
	for _, busy := range []bool{true, false} {
		b, err := json.Marshal(restoFixPublic(models.Merchant{BusinessName: "X", IsBusy: busy}))
		if err != nil {
			t.Fatal(err)
		}
		var m map[string]interface{}
		_ = json.Unmarshal(b, &m)
		want := 0.0
		if busy {
			want = 15
		}
		if m["is_busy"] != busy || m["eta_extra_minutes"] != want || m["business_name"] != "X" {
			t.Errorf("busy=%v payload=%s", busy, b)
		}
	}
}

// ── integration tests (DISPATCH_TEST_DSN) ───────────────────────────

type restoFixEnv struct {
	t      *testing.T
	db     *gorm.DB
	svc    RestaurantService
	router http.Handler
}

func restoFixTestEnv(t *testing.T) *restoFixEnv {
	t.Helper()
	dsn := os.Getenv("DISPATCH_TEST_DSN")
	if dsn == "" {
		t.Skip("DISPATCH_TEST_DSN not set")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	svc := NewRestaurantService(NewRestaurantRepository(db), db, nil, nil)
	h := NewRestaurantHandler(svc)

	// Test auth: identity comes from X-Test-User / X-Test-Role headers.
	auth := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if id, perr := uuid.Parse(r.Header.Get("X-Test-User")); perr == nil {
				ctx := context.WithValue(r.Context(), middleware.UserIDKey, id)
				ctx = context.WithValue(ctx, middleware.UserRoleKey, r.Header.Get("X-Test-Role"))
				r = r.WithContext(ctx)
			}
			next.ServeHTTP(w, r)
		})
	}
	root := chi.NewRouter()
	root.Route("/restaurants", func(r chi.Router) {
		h.RegisterExtendedRoutes(r, auth)
		h.RegisterRoutes(r, auth)
	})
	return &restoFixEnv{t: t, db: db, svc: svc, router: root}
}

type restoFixResp struct {
	Status int
	Body   map[string]interface{}
}

func (r restoFixResp) code() string {
	if e, ok := r.Body["error"].(map[string]interface{}); ok {
		s, _ := e["code"].(string)
		return s
	}
	return ""
}

func (r restoFixResp) data() map[string]interface{} {
	d, _ := r.Body["data"].(map[string]interface{})
	return d
}

func (e *restoFixEnv) call(method, path string, user uuid.UUID, role string, body interface{}) restoFixResp {
	e.t.Helper()
	var rd *bytes.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	} else {
		rd = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, rd)
	req.Header.Set("Content-Type", "application/json")
	if user != uuid.Nil {
		req.Header.Set("X-Test-User", user.String())
		req.Header.Set("X-Test-Role", role)
	}
	rec := httptest.NewRecorder()
	e.router.ServeHTTP(rec, req)
	out := restoFixResp{Status: rec.Code, Body: map[string]interface{}{}}
	_ = json.Unmarshal(rec.Body.Bytes(), &out.Body)
	return out
}

func (e *restoFixEnv) mustExec(q string, args ...interface{}) {
	e.t.Helper()
	if err := e.db.Exec(q, args...).Error; err != nil {
		e.t.Fatalf("exec %q: %v", q, err)
	}
}

func (e *restoFixEnv) newUser(role string) uuid.UUID {
	id := uuid.New()
	e.mustExec(`INSERT INTO users (id, phone, full_name, role, status) VALUES (?, ?, ?, ?, 'active')`,
		id, "+8801"+fmt.Sprintf("%09d", id.ID()%1000000000), "T-"+id.String()[:8], role)
	e.t.Cleanup(func() {
		e.db.Exec(`DELETE FROM merchant_staff WHERE user_id = ?`, id)
		e.db.Exec(`DELETE FROM users WHERE id = ?`, id)
	})
	return id
}

func (e *restoFixEnv) newMerchant(owner uuid.UUID, status string, ratePct float64) uuid.UUID {
	id := uuid.New()
	e.mustExec(`INSERT INTO merchants (id, user_id, business_name, slug, location, status, commission_rate)
		VALUES (?, ?, ?, ?, ST_SetSRID(ST_MakePoint(90.4125, 23.8103), 4326)::geography, ?, ?)`,
		id, owner, "Test Store "+id.String()[:6], "t-"+id.String(), status, ratePct)
	e.t.Cleanup(func() {
		e.db.Exec(`DELETE FROM orders WHERE merchant_id = ?`, id)
		e.db.Exec(`DELETE FROM merchant_commission_ledger WHERE merchant_id = ?`, id)
		e.db.Exec(`DELETE FROM merchant_staff WHERE merchant_id = ?`, id)
		e.db.Exec(`DELETE FROM products WHERE merchant_id = ?`, id)
		e.db.Exec(`DELETE FROM merchants WHERE id = ?`, id)
	})
	return id
}

func (e *restoFixEnv) addStaff(mid, uid uuid.UUID, role string, active bool) {
	e.mustExec(`INSERT INTO merchant_staff (merchant_id, user_id, role, is_active) VALUES (?, ?, ?, ?)`, mid, uid, role, active)
}

func (e *restoFixEnv) merchantRow(mid uuid.UUID) (status string, featured bool, desc *string, prep *int, cfg string, name string) {
	e.t.Helper()
	var row struct {
		Status       string
		IsFeatured   bool
		Description  *string
		PrepTimeAvg  *int
		Config       *string
		BusinessName string
	}
	if err := e.db.Raw(`SELECT status, is_featured, description, prep_time_avg, config::text AS config, business_name FROM merchants WHERE id = ?`, mid).Scan(&row).Error; err != nil {
		e.t.Fatal(err)
	}
	c := ""
	if row.Config != nil {
		c = *row.Config
	}
	return row.Status, row.IsFeatured, row.Description, row.PrepTimeAvg, c, row.BusinessName
}

func TestIntegration_StatusGuard(t *testing.T) {
	e := restoFixTestEnv(t)
	owner := e.newUser("merchant")
	admin := e.newUser("admin")
	staff := e.newUser("merchant")
	stranger := e.newUser("merchant")
	mid := e.newMerchant(owner, "pending", 15)
	e.newMerchant(stranger, "active", 15)
	e.addStaff(mid, staff, "kitchen", true)
	path := "/restaurants/" + mid.String() + "/status"

	// Pending merchant cannot self-activate, nor close, and the DB is untouched.
	for _, target := range []string{"active", "closed"} {
		r := e.call("PUT", path, owner, "merchant", map[string]string{"status": target})
		if r.Status != 403 || r.code() != "status_locked" {
			t.Fatalf("pending->%s: got %d %v", target, r.Status, r.Body)
		}
	}
	if st, _, _, _, _, _ := e.merchantRow(mid); st != "pending" {
		t.Fatalf("status leaked to %q", st)
	}

	// Invalid status: 400 invalid_status for owner (even while locked) and for admin; no DB text.
	for _, who := range []struct {
		id   uuid.UUID
		role string
	}{{owner, "merchant"}, {admin, "admin"}} {
		r := e.call("PUT", path, who.id, who.role, map[string]string{"status": "banana"})
		if r.Status != 400 || r.code() != "invalid_status" {
			t.Fatalf("%s invalid status: got %d %v", who.role, r.Status, r.Body)
		}
	}
	// Merchants cannot self-suspend / re-pend either (400, not applied).
	for _, target := range []string{"suspended", "pending", ""} {
		if r := e.call("PUT", path, owner, "merchant", map[string]string{"status": target}); r.Status != 400 || r.code() != "invalid_status" {
			t.Fatalf("owner->%q: got %d %v", target, r.Status, r.Body)
		}
	}

	// Stranger (another store's owner) is rejected.
	if r := e.call("PUT", path, stranger, "merchant", map[string]string{"status": "active"}); r.Status != 403 {
		t.Fatalf("stranger: got %d", r.Status)
	}
	// Unauthenticated user is not let through (no identity -> forbidden).
	if r := e.call("PUT", path, uuid.Nil, "", map[string]string{"status": "active"}); r.Status != 403 {
		t.Fatalf("anonymous: got %d", r.Status)
	}

	// Admin approves; then owner and store staff may toggle active <-> closed.
	if r := e.call("PUT", path, admin, "admin", map[string]string{"status": "active"}); r.Status != 200 {
		t.Fatalf("admin activate: %d %v", r.Status, r.Body)
	}
	steps := []struct {
		who    uuid.UUID
		target string
	}{{owner, "closed"}, {owner, "active"}, {staff, "closed"}, {staff, " ACTIVE "}}
	for _, s := range steps {
		r := e.call("PUT", path, s.who, "merchant", map[string]string{"status": s.target})
		if r.Status != 200 {
			t.Fatalf("toggle ->%q: %d %v", s.target, r.Status, r.Body)
		}
	}
	if st, _, _, _, _, _ := e.merchantRow(mid); st != "active" {
		t.Fatalf("expected active, got %s", st)
	}
	// An inactive staff member loses the toggle.
	e.mustExec(`UPDATE merchant_staff SET is_active = false WHERE merchant_id = ? AND user_id = ?`, mid, staff)
	if r := e.call("PUT", path, staff, "merchant", map[string]string{"status": "closed"}); r.Status != 403 {
		t.Fatalf("inactive staff: %d", r.Status)
	}

	// Suspended stays suspended: owner cannot reactivate or close.
	if r := e.call("PUT", path, admin, "admin", map[string]string{"status": "suspended"}); r.Status != 200 {
		t.Fatalf("admin suspend: %d", r.Status)
	}
	for _, target := range []string{"active", "closed"} {
		r := e.call("PUT", path, owner, "merchant", map[string]string{"status": target})
		if r.Status != 403 || r.code() != "status_locked" {
			t.Fatalf("suspended->%s: %d %v", target, r.Status, r.Body)
		}
	}
	if st, _, _, _, _, _ := e.merchantRow(mid); st != "suspended" {
		t.Fatalf("suspend was overwritten: %s", st)
	}

	// The guarded write itself is atomic: it refuses to touch a suspended store.
	changed, err := e.svc.UpdateStatusIf(context.Background(), mid, "active", []string{"active", "closed"})
	if err != nil || changed {
		t.Fatalf("UpdateStatusIf on suspended store: changed=%v err=%v", changed, err)
	}
}

func TestIntegration_FeaturedAdminOnly(t *testing.T) {
	e := restoFixTestEnv(t)
	owner := e.newUser("merchant")
	admin := e.newUser("admin")
	mid := e.newMerchant(owner, "active", 15)
	path := "/restaurants/" + mid.String()

	r := e.call("PUT", path, owner, "merchant", map[string]interface{}{"is_featured": true, "description": "x1"})
	if r.Status != 403 || r.code() != "admin_only_field" {
		t.Fatalf("merchant featured: %d %v", r.Status, r.Body)
	}
	if _, f, d, _, _, _ := e.merchantRow(mid); f || d != nil {
		t.Fatalf("rejected request must change nothing (featured=%v desc=%v)", f, d)
	}
	// Merchants can still edit everything else.
	if r = e.call("PUT", path, owner, "merchant", map[string]interface{}{"description": "hello"}); r.Status != 200 {
		t.Fatalf("merchant edit: %d %v", r.Status, r.Body)
	}
	if r = e.call("PUT", path, admin, "admin", map[string]interface{}{"is_featured": true}); r.Status != 200 {
		t.Fatalf("admin featured: %d %v", r.Status, r.Body)
	}
	if _, f, _, _, _, _ := e.merchantRow(mid); !f {
		t.Fatal("admin could not feature the store")
	}
	if r = e.call("PUT", path, admin, "admin", map[string]interface{}{"is_featured": false}); r.Status != 200 {
		t.Fatalf("admin unfeature: %d", r.Status)
	}
	if _, f, _, _, _, _ := e.merchantRow(mid); f {
		t.Fatal("admin could not unfeature the store")
	}
}

func TestIntegration_UpdateRestaurant_ClearPreserveAndNoLostSuspend(t *testing.T) {
	e := restoFixTestEnv(t)
	owner := e.newUser("merchant")
	admin := e.newUser("admin")
	mid := e.newMerchant(owner, "active", 15)
	path := "/restaurants/" + mid.String()

	r := e.call("PUT", path, owner, "merchant", map[string]interface{}{
		"description": "Best biryani", "avg_prep_time": 25, "min_order_amount": 150.55, "auto_accept_orders": true,
	})
	if r.Status != 200 {
		t.Fatalf("set: %d %v", r.Status, r.Body)
	}
	_, _, d, prep, cfg, name := e.merchantRow(mid)
	if d == nil || *d != "Best biryani" || prep == nil || *prep != 25 {
		t.Fatalf("set values wrong: %v %v", d, prep)
	}
	var cj map[string]float64
	_ = json.Unmarshal([]byte(cfg), &cj)
	if cj["min_order_paisa"] != 15055 || cj["min_order_amount"] != 150.55 {
		t.Fatalf("min order config wrong (float truncation?): %s", cfg)
	}

	// Omitted fields are untouched; only the sent one changes.
	if r = e.call("PUT", path, owner, "merchant", map[string]interface{}{"description": "Updated"}); r.Status != 200 {
		t.Fatalf("partial: %d", r.Status)
	}
	_, _, d, prep, cfg2, name2 := e.merchantRow(mid)
	if *d != "Updated" || *prep != 25 || cfg2 != cfg || name2 != name {
		t.Fatalf("untouched fields changed: d=%v prep=%v cfg=%s name=%s", *d, *prep, cfg2, name2)
	}
	var auto bool
	e.db.Raw(`SELECT auto_accept_orders FROM merchants WHERE id = ?`, mid).Scan(&auto)
	if !auto {
		t.Fatal("auto_accept_orders lost")
	}

	// Values are clearable: "", 0 and min order 0 reset to empty/NULL.
	if r = e.call("PUT", path, owner, "merchant", map[string]interface{}{"description": "", "avg_prep_time": 0, "min_order_amount": 0, "auto_accept_orders": false}); r.Status != 200 {
		t.Fatalf("clear: %d %v", r.Status, r.Body)
	}
	_, _, d, prep, cfg3, name3 := e.merchantRow(mid)
	if d != nil || prep != nil || name3 != name {
		t.Fatalf("not cleared / name lost: d=%v prep=%v name=%s", d, prep, name3)
	}
	var c3 map[string]interface{}
	_ = json.Unmarshal([]byte(cfg3), &c3)
	if _, ok := c3["min_order_paisa"]; ok {
		t.Fatalf("min order not reset: %s", cfg3)
	}
	e.db.Raw(`SELECT auto_accept_orders FROM merchants WHERE id = ?`, mid).Scan(&auto)
	if auto {
		t.Fatal("auto_accept_orders false not persisted")
	}

	// Validation: bad values are 400 with a bilingual message, never DB text.
	for _, body := range []map[string]interface{}{{"name": "x"}, {"min_order_amount": -3}, {"avg_prep_time": 100000}} {
		r = e.call("PUT", path, owner, "merchant", body)
		if r.Status != 400 {
			t.Fatalf("%v: expected 400 got %d", body, r.Status)
		}
	}

	// An admin suspend racing many merchant edits is never overwritten.
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 0; i < 25; i++ {
			e.call("PUT", path, owner, "merchant", map[string]interface{}{"description": fmt.Sprintf("edit %d", i)})
		}
	}()
	go func() {
		defer wg.Done()
		time.Sleep(15 * time.Millisecond)
		e.call("PUT", path+"/status", admin, "admin", map[string]string{"status": "suspended"})
	}()
	wg.Wait()
	if st, _, _, _, _, _ := e.merchantRow(mid); st != "suspended" {
		t.Fatalf("admin suspend overwritten by profile update: %s", st)
	}
}

func TestIntegration_ProductPaisaRounding(t *testing.T) {
	e := restoFixTestEnv(t)
	owner := e.newUser("merchant")
	mid := e.newMerchant(owner, "active", 15)
	ctx := context.Background()

	p, err := e.svc.CreateProduct(ctx, &CreateProductRequest{MerchantID: mid, Name: "Rounding Dish", Price: 19.99, CompareAt: 100.10, CostPrice: 0.29})
	if err != nil {
		t.Fatal(err)
	}
	if p.Price != 1999 || p.CompareAtPrice == nil || *p.CompareAtPrice != 10010 || p.CostPrice == nil || *p.CostPrice != 29 {
		t.Fatalf("create: price=%d compare=%v cost=%v", p.Price, p.CompareAtPrice, p.CostPrice)
	}

	price, compare := 4.35, 1.15
	up, err := e.svc.UpdateProduct(ctx, mid, p.ID, &UpdateProductRequest{Price: &price, CompareAt: &compare})
	if err != nil {
		t.Fatal(err)
	}
	if up.Price != 435 || up.CompareAtPrice == nil || *up.CompareAtPrice != 115 {
		t.Fatalf("update: price=%d compare=%v", up.Price, up.CompareAtPrice)
	}

	// Through the "my product" HTTP endpoint too.
	r := e.call("PUT", "/restaurants/my/products/"+p.ID.String(), owner, "merchant", map[string]interface{}{"price": 19.99})
	if r.Status != 200 {
		t.Fatalf("my product update: %d %v", r.Status, r.Body)
	}
	var stored int64
	e.db.Raw(`SELECT price FROM products WHERE id = ?`, p.ID).Scan(&stored)
	if stored != 1999 {
		t.Fatalf("stored price %d, want 1999", stored)
	}
	// Invalid prices are refused with a clean 400.
	r = e.call("PUT", "/restaurants/my/products/"+p.ID.String(), owner, "merchant", map[string]interface{}{"price": 19.99, "name": "ok"})
	if r.Status != 200 {
		t.Fatalf("sanity: %d", r.Status)
	}
	if _, err = e.svc.CreateProduct(ctx, &CreateProductRequest{MerchantID: mid, Name: "Bad", Price: math.NaN()}); err == nil {
		t.Fatal("NaN price accepted")
	}
}

func (e *restoFixEnv) insertOrder(mid, customer uuid.UUID, status string, subtotal int64, deliveredAt, cancelledAt *time.Time, ledger *[2]int64) uuid.UUID {
	id := uuid.New()
	e.mustExec(`INSERT INTO orders (id, created_at, order_number, user_id, merchant_id, status, payment_status, payment_method,
			subtotal, total_amount, delivered_at, cancelled_at)
		VALUES (?, now(), ?, ?, ?, ?, 'paid', 'cod', ?, ?, ?, ?)`,
		id, "TS"+id.String()[:10], customer, mid, status, subtotal, subtotal+3000, deliveredAt, cancelledAt)
	if ledger != nil {
		e.mustExec(`INSERT INTO merchant_commission_ledger (merchant_id, order_id, order_total, commission_rate, commission_amt, net_to_merchant)
			VALUES (?, ?, ?, 10, ?, ?)`, mid, id, subtotal, ledger[0], ledger[1])
	}
	return id
}

func TestIntegration_TodaySummary(t *testing.T) {
	e := restoFixTestEnv(t)
	owner := e.newUser("merchant")
	mid := e.newMerchant(owner, "active", 10)
	ts := func(s string) *time.Time { v, _ := time.Parse(time.RFC3339, s); return &v }

	// Dhaka day 2026-03-10 = [2026-03-09T18:00Z, 2026-03-10T18:00Z).
	e.insertOrder(mid, owner, "delivered", 100000, ts("2026-03-10T05:00:00Z"), nil, &[2]int64{10000, 90000}) // in, ledger
	e.insertOrder(mid, owner, "delivered", 12345, ts("2026-03-09T23:30:00Z"), nil, nil)                      // in (23:30 UTC = next Dhaka day), fallback 10% => 1234.5 -> 1235
	e.insertOrder(mid, owner, "delivered", 99999, ts("2026-03-09T17:30:00Z"), nil, &[2]int64{9999, 90000})   // yesterday in Dhaka
	e.insertOrder(mid, owner, "delivered", 77777, ts("2026-03-10T18:30:00Z"), nil, nil)                      // tomorrow in Dhaka
	e.insertOrder(mid, owner, "refunded", 55555, ts("2026-03-10T06:00:00Z"), nil, nil)                       // refunded is not a delivered sale
	e.insertOrder(mid, owner, "cancelled", 40000, nil, ts("2026-03-10T02:00:00Z"), nil)                      // cancelled today
	e.insertOrder(mid, owner, "cancelled", 40000, nil, ts("2026-03-09T10:00:00Z"), nil)                      // cancelled yesterday
	e.insertOrder(mid, owner, "preparing", 30000, nil, nil, nil)                                             // active
	e.insertOrder(mid, owner, "on_the_way", 30000, nil, nil, nil)                                            // active

	ctx := context.Background()
	now, _ := time.Parse(time.RFC3339, "2026-03-10T10:00:00Z")
	got, err := restoFixTodaySummary(ctx, e.db, mid, now)
	if err != nil {
		t.Fatal(err)
	}
	want := TodaySummary{Date: "2026-03-10", DeliveredOrders: 2, CancelledOrders: 1, ActiveOrders: 2,
		GrossSalesBDT: 1123.45, CommissionBDT: 112.35, NetEarningsBDT: 1011.10}
	if !restoFixSummaryEqual(*got, want) {
		t.Fatalf("2026-03-10 summary\n got  %+v\n want %+v", *got, want)
	}

	// The same instant seen from the previous Dhaka day (17:00Z = 23:00 Dhaka on the 9th).
	prev, _ := time.Parse(time.RFC3339, "2026-03-09T12:00:00Z")
	got, err = restoFixTodaySummary(ctx, e.db, mid, prev)
	if err != nil {
		t.Fatal(err)
	}
	want = TodaySummary{Date: "2026-03-09", DeliveredOrders: 1, CancelledOrders: 1, ActiveOrders: 2,
		GrossSalesBDT: 999.99, CommissionBDT: 99.99, NetEarningsBDT: 900.00}
	if !restoFixSummaryEqual(*got, want) {
		t.Fatalf("2026-03-09 summary\n got  %+v\n want %+v", *got, want)
	}

	// An empty store yields zeros, never an error.
	other := e.newMerchant(e.newUser("merchant"), "active", 10)
	got, err = restoFixTodaySummary(ctx, e.db, other, now)
	if err != nil || got.DeliveredOrders != 0 || got.GrossSalesBDT != 0 || got.NetEarningsBDT != 0 {
		t.Fatalf("empty store: %+v %v", got, err)
	}
}

func restoFixSummaryEqual(a, b TodaySummary) bool {
	near := func(x, y float64) bool { return math.Abs(x-y) < 0.0001 }
	return a.Date == b.Date && a.DeliveredOrders == b.DeliveredOrders && a.CancelledOrders == b.CancelledOrders &&
		a.ActiveOrders == b.ActiveOrders && near(a.GrossSalesBDT, b.GrossSalesBDT) &&
		near(a.CommissionBDT, b.CommissionBDT) && near(a.NetEarningsBDT, b.NetEarningsBDT)
}

func TestIntegration_TodaySummaryAndMyAccessByRole(t *testing.T) {
	e := restoFixTestEnv(t)
	owner := e.newUser("merchant")
	manager := e.newUser("merchant")
	cashier := e.newUser("merchant")
	kitchen := e.newUser("merchant")
	retired := e.newUser("merchant")
	customer := e.newUser("customer")
	mid := e.newMerchant(owner, "active", 10)
	e.addStaff(mid, manager, "manager", true)
	e.addStaff(mid, cashier, "cashier", true)
	e.addStaff(mid, kitchen, "kitchen", true)
	e.addStaff(mid, retired, "manager", false)

	e.mustExec(`UPDATE merchants SET bank_account = '{"account":"123"}'::jsonb, tax_id = 'TIN-9' WHERE id = ?`, mid)
	nowUTC := time.Now().UTC()
	e.insertOrder(mid, owner, "delivered", 20000, &nowUTC, nil, &[2]int64{2000, 18000})

	for _, c := range []struct {
		name string
		id   uuid.UUID
		want int
	}{{"owner", owner, 200}, {"manager", manager, 200}, {"cashier", cashier, 200}, {"kitchen", kitchen, 403}, {"inactive manager", retired, 403}, {"customer", customer, 403}} {
		r := e.call("GET", "/restaurants/my/today-summary", c.id, "merchant", nil)
		if r.Status != c.want {
			t.Fatalf("%s: got %d %v want %d", c.name, r.Status, r.Body, c.want)
		}
		if c.want == 200 {
			d := r.data()
			// The order was just delivered, so it is in today's Dhaka day (barring a midnight race).
			if d["gross_sales_bdt"] != 200.0 || d["net_earnings_bdt"] != 180.0 || d["commission_bdt"] != 20.0 || d["delivered_orders"] != 1.0 {
				if time.Now().In(restoFixDhaka).Day() == nowUTC.In(restoFixDhaka).Day() {
					t.Fatalf("%s: wrong numbers %v", c.name, d)
				}
			}
		}
	}
	if r := e.call("GET", "/restaurants/my/today-summary", kitchen, "merchant", nil); r.code() != "role_forbidden" {
		t.Fatalf("kitchen code: %v", r.Body)
	}
	if r := e.call("GET", "/restaurants/my/today-summary", uuid.Nil, "", nil); r.Status != 401 {
		t.Fatalf("anonymous: %d", r.Status)
	}

	// GET /restaurants/my works for staff but hides the owner's private data; owner still sees it.
	r := e.call("GET", "/restaurants/my", manager, "merchant", nil)
	if r.Status != 200 || r.data()["access_role"] != "manager" || r.data()["id"] != mid.String() {
		t.Fatalf("staff /my: %d %v", r.Status, r.Body)
	}
	if _, leaked := r.data()["bank_account"]; leaked {
		t.Fatal("staff must not receive bank_account")
	}
	if _, leaked := r.data()["tax_id"]; leaked {
		t.Fatal("staff must not receive tax_id")
	}
	r = e.call("GET", "/restaurants/my", owner, "merchant", nil)
	d := r.data()
	if r.Status != 200 || d["access_role"] != "owner" || d["bank_account"] == nil {
		t.Fatalf("owner /my: %d %v", r.Status, r.Body)
	}
	for _, k := range []string{"is_featured", "is_busy", "auto_accept_orders", "status", "commission_rate"} {
		if _, ok := d[k]; !ok {
			t.Errorf("/my missing %q", k)
		}
	}
}

func TestIntegration_PublicBusyFields(t *testing.T) {
	e := restoFixTestEnv(t)
	owner := e.newUser("merchant")
	mid := e.newMerchant(owner, "active", 10)

	for _, busy := range []bool{true, false} {
		e.mustExec(`UPDATE merchants SET is_busy = ? WHERE id = ?`, busy, mid)
		r := e.call("GET", "/restaurants/"+mid.String(), uuid.Nil, "", nil)
		want := 0.0
		if busy {
			want = 15
		}
		if r.Status != 200 || r.data()["is_busy"] != busy || r.data()["eta_extra_minutes"] != want {
			t.Fatalf("busy=%v detail: %d %v", busy, r.Status, r.Body)
		}
	}

	// Busy toggle is allowed for owner and active staff only.
	staff := e.newUser("merchant")
	e.addStaff(mid, staff, "kitchen", true)
	for _, who := range []uuid.UUID{owner, staff} {
		if r := e.call("PUT", "/restaurants/"+mid.String()+"/busy", who, "merchant", map[string]bool{"is_busy": true}); r.Status != 200 {
			t.Fatalf("busy toggle: %d %v", r.Status, r.Body)
		}
	}
	if r := e.call("PUT", "/restaurants/"+mid.String()+"/busy", e.newUser("merchant"), "merchant", map[string]bool{"is_busy": true}); r.Status != 403 {
		t.Fatalf("stranger busy toggle: %d", r.Status)
	}
}

func TestIntegration_NoDBTextInErrors(t *testing.T) {
	e := restoFixTestEnv(t)
	owner := e.newUser("merchant")
	e.newMerchant(owner, "active", 10)
	// A product update for an unknown product must not leak SQL/driver text.
	r := e.call("PUT", "/restaurants/my/products/"+uuid.New().String(), owner, "merchant", map[string]interface{}{"price": 5})
	msg, _ := r.Body["message"].(string)
	if r.Status != 400 || msg == "" || !bytes.Contains([]byte(msg), []byte(" | ")) {
		t.Fatalf("want bilingual 400, got %d %q", r.Status, msg)
	}
	// Forcing a DB error (invalid enum-ish value in a text-typed column is not possible, so use a
	// cancelled context) must yield the generic message only.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := e.svc.GetTodaySummary(ctx, uuid.New())
	if err == nil {
		t.Skip("driver did not fail on cancelled context")
	}
	rec := httptest.NewRecorder()
	restoFixFail(rec, "test", err, http.StatusBadRequest)
	if rec.Code != 500 || bytes.Contains(rec.Body.Bytes(), []byte("context")) || !bytes.Contains(rec.Body.Bytes(), []byte(restoFixMsgInternal)) {
		t.Fatalf("db error leaked or wrong status: %d %s", rec.Code, rec.Body.String())
	}
}

func TestRestoFixAutoCancelAt(t *testing.T) {
	created := time.Date(2026, 3, 10, 10, 0, 0, 0, time.UTC)
	sched := created.Add(2 * time.Hour)
	if got := restoFixAutoCancelAt("pending", created, nil, 15); got == nil || *got != "2026-03-10T10:15:00Z" {
		t.Fatalf("pending: %v", got)
	}
	if got := restoFixAutoCancelAt("pending", created, &sched, 15); got == nil || *got != "2026-03-10T12:15:00Z" {
		t.Fatalf("scheduled anchor: %v", got)
	}
	if restoFixAutoCancelAt("confirmed", created, nil, 15) != nil || restoFixAutoCancelAt("pending", created, nil, 0) != nil {
		t.Fatal("non-pending or disabled must be nil")
	}
	if restoFixRequiresRider("pickup") || restoFixRequiresRider("dine_in") || !restoFixRequiresRider("delivery") || !restoFixRequiresRider("scheduled") {
		t.Fatal("requires_rider rule wrong")
	}
}

func TestIntegration_KDSOrdersAndPrepTime(t *testing.T) {
	e := restoFixTestEnv(t)
	owner := e.newUser("merchant")
	kitchen := e.newUser("merchant")
	cashier := e.newUser("merchant")
	stranger := e.newUser("merchant")
	mid := e.newMerchant(owner, "active", 10)
	e.newMerchant(stranger, "active", 10)
	e.addStaff(mid, kitchen, "kitchen", true)
	e.addStaff(mid, cashier, "cashier", true)

	// Pin the auto-cancel setting (restored on cleanup).
	var prev []string
	e.db.Raw(`SELECT value FROM system_settings WHERE key = 'order-settings.auto_cancel_minutes'`).Scan(&prev)
	e.mustExec(`DELETE FROM system_settings WHERE key = 'order-settings.auto_cancel_minutes'`)
	e.mustExec(`INSERT INTO system_settings (key, value) VALUES ('order-settings.auto_cancel_minutes', '20')`)
	t.Cleanup(func() {
		e.db.Exec(`DELETE FROM system_settings WHERE key = 'order-settings.auto_cancel_minutes'`)
		if len(prev) > 0 {
			e.db.Exec(`INSERT INTO system_settings (key, value) VALUES ('order-settings.auto_cancel_minutes', ?)`, prev[0])
		}
	})

	pending := e.insertOrder(mid, owner, "pending", 10000, nil, nil, nil)
	pickup := e.insertOrder(mid, owner, "ready", 10000, nil, nil, nil)
	e.mustExec(`UPDATE orders SET order_type = 'pickup' WHERE id = ?`, pickup)
	onWay := e.insertOrder(mid, owner, "on_the_way", 10000, nil, nil, nil)
	old := e.insertOrder(mid, owner, "delivered", 10000, nil, nil, nil)
	e.mustExec(`UPDATE orders SET created_at = now() - interval '30 hours' WHERE id = ?`, old)

	r := e.call("GET", "/restaurants/my/kds/orders", kitchen, "merchant", nil)
	if r.Status != 200 {
		t.Fatalf("kds: %d %v", r.Status, r.Body)
	}
	list, _ := r.Body["data"].([]interface{})
	byID := map[string]map[string]interface{}{}
	var ids []string
	for _, it := range list {
		m := it.(map[string]interface{})
		id := m["order_id"].(string)
		byID[id] = m
		ids = append(ids, id)
	}
	if len(list) != 3 {
		t.Fatalf("want pending+pickup+on_the_way (not the 30h-old delivered one), got %d: %v", len(list), ids)
	}
	if _, ok := byID[onWay.String()]; !ok {
		t.Fatal("on_the_way order missing")
	}
	if _, ok := byID[old.String()]; ok {
		t.Fatal("finished order outside 24h window must be excluded")
	}
	pk := byID[pickup.String()]
	if pk["order_type"] != "pickup" || pk["requires_rider"] != false || pk["auto_cancel_at"] != nil {
		t.Fatalf("pickup fields: %v", pk)
	}
	pd := byID[pending.String()]
	var created time.Time
	e.db.Raw(`SELECT created_at FROM orders WHERE id = ?`, pending).Scan(&created)
	if pd["order_type"] != "delivery" || pd["requires_rider"] != true ||
		pd["auto_cancel_at"] != created.UTC().Add(20*time.Minute).Format(time.RFC3339) {
		t.Fatalf("pending fields: %v (created %s)", pd, created)
	}
	if byID[onWay.String()]["auto_cancel_at"] != nil {
		t.Fatal("non-pending order must have null auto_cancel_at")
	}
	// Existing fields still present.
	for _, k := range []string{"order_number", "status", "items", "prep_time_min", "elapsed_sec", "grand_total", "created_at"} {
		if _, ok := pd[k]; !ok {
			t.Errorf("missing legacy field %s", k)
		}
	}

	// Auto-cancel disabled => null.
	e.mustExec(`UPDATE system_settings SET value = '0' WHERE key = 'order-settings.auto_cancel_minutes'`)
	r = e.call("GET", "/restaurants/my/kds/orders", owner, "merchant", nil)
	for _, it := range r.Body["data"].([]interface{}) {
		if it.(map[string]interface{})["auto_cancel_at"] != nil {
			t.Fatal("auto_cancel_at must be null when disabled")
		}
	}

	// Prep time: owner and kitchen OK; cashier, stranger, out-of-range and finished orders refused.
	pp := "/restaurants/my/kds/orders/" + pending.String() + "/prep-time"
	for _, who := range []uuid.UUID{owner, kitchen} {
		if r = e.call("PUT", pp, who, "merchant", map[string]int{"prep_time_min": 35}); r.Status != 200 {
			t.Fatalf("prep ok: %d %v", r.Status, r.Body)
		}
	}
	var est int
	e.db.Raw(`SELECT estimated_prep_time FROM orders WHERE id = ?`, pending).Scan(&est)
	if est != 35 {
		t.Fatalf("estimated_prep_time = %d", est)
	}
	if r = e.call("PUT", pp, cashier, "merchant", map[string]int{"prep_time_min": 40}); r.Status != 403 {
		t.Fatalf("cashier: %d", r.Status)
	}
	if r = e.call("PUT", pp, stranger, "merchant", map[string]int{"prep_time_min": 40}); r.Status != 403 {
		t.Fatalf("stranger must not edit another store's order: %d %v", r.Status, r.Body)
	}
	for _, v := range []int{0, 241, -5} {
		if r = e.call("PUT", pp, owner, "merchant", map[string]int{"prep_time_min": v}); r.Status != 400 {
			t.Fatalf("prep %d: %d", v, r.Status)
		}
	}
	if r = e.call("PUT", pp, owner, "merchant", map[string]int{"prep_time_min": 240}); r.Status != 200 {
		t.Fatalf("prep 240: %d %v", r.Status, r.Body)
	}
	e.db.Raw(`SELECT estimated_prep_time FROM orders WHERE id = ?`, pending).Scan(&est)
	if est != 240 {
		t.Fatalf("est=%d", est)
	}
	if r = e.call("PUT", "/restaurants/my/kds/orders/"+old.String()+"/prep-time", owner, "merchant", map[string]int{"prep_time_min": 20}); r.Status != 403 && r.Status != 400 {
		t.Fatalf("finished order: %d", r.Status)
	}
}

func TestRestoFixKDS_Part1Complete(t *testing.T) {
	e := restoFixTestEnv(t)
	owner := e.newUser("merchant")
	mid := e.newMerchant(owner, "active", 15)
	customer := e.newUser("customer")
	ctx := context.Background()

	// Create a product for order items.
	p, err := e.svc.CreateProduct(ctx, &CreateProductRequest{MerchantID: mid, Name: "Kacchi Feast", Price: 350})
	if err != nil {
		t.Fatalf("create product: %v", err)
	}

	// Create a driver with coordinates.
	driverUser := e.newUser("driver")
	driverID := uuid.New()
	e.mustExec(`INSERT INTO drivers (id, user_id, vehicle_type, vehicle_number, status, is_verified, current_location, last_location_update)
		VALUES (?, ?, 'motorcycle', 'DHAKA-123', 'online', true, ST_SetSRID(ST_MakePoint(90.3800, 23.7500), 4326), now())`, driverID, driverUser)
	var o1, o2, o3, o4 uuid.UUID
	t.Cleanup(func() {
		e.db.Exec(`DELETE FROM order_items WHERE order_id IN (?, ?, ?, ?)`, o1, o2, o3, o4)
		e.db.Exec(`DELETE FROM orders WHERE id IN (?, ?, ?, ?)`, o1, o2, o3, o4)
		e.db.Exec(`DELETE FROM drivers WHERE id = ?`, driverID)
		e.db.Exec(`DELETE FROM products WHERE id = ?`, p.ID)
		e.db.Exec(`DELETE FROM users WHERE id IN (?, ?, ?)`, driverUser, customer, owner)
	})

	// Order 1: pending, unpaid online (card), with items + JSON addons.
	o1 = e.insertOrder(mid, customer, "pending", 35000, nil, nil, nil)
	e.mustExec(`UPDATE orders SET payment_method = 'card', payment_status = 'pending', order_type = 'delivery', delivery_note = 'Call before arrival' WHERE id = ?`, o1)
	addonsJSON := `[{"addon_id":"a1","addon_name":"Extra Rice","price":50},{"addon_id":"a2","addon_name":"Boiled Egg","price":20}]`
	e.mustExec(`INSERT INTO order_items (id, order_id, product_id, product_name, quantity, unit_price, total_price, special_instructions, selected_addons)
		VALUES (?, ?, ?, 'Kacchi Feast', 2, 35000, 70000, 'Extra spicy please', ?::jsonb)`, uuid.New(), o1, p.ID, addonsJSON)

	// Order 2: confirmed & preparing timestamps, COD (not awaiting payment), driver assigned.
	o2 = e.insertOrder(mid, customer, "preparing", 35000, nil, nil, nil)
	tConf := time.Now().UTC().Add(-10 * time.Minute)
	tPrep := time.Now().UTC().Add(-5 * time.Minute)
	e.mustExec(`UPDATE orders SET payment_method = 'cod', payment_status = 'pending', order_type = 'delivery', driver_id = ?, confirmed_at = ?, preparing_at = ? WHERE id = ?`,
		driverID, tConf, tPrep, o2)

	// Order 3: picked_up, driver assigned -> coordinates should be suppressed.
	o3 = e.insertOrder(mid, customer, "picked_up", 35000, nil, nil, nil)
	e.mustExec(`UPDATE orders SET payment_method = 'cod', payment_status = 'paid', order_type = 'delivery', driver_id = ? WHERE id = ?`, driverID, o3)

	// Order 4: scheduled order 2 hours in the future -> is_upcoming must be true.
	o4 = e.insertOrder(mid, customer, "pending", 35000, nil, nil, nil)
	tSched := time.Now().UTC().Add(2 * time.Hour)
	e.mustExec(`UPDATE orders SET payment_method = 'cod', payment_status = 'paid', order_type = 'scheduled', scheduled_at = ? WHERE id = ?`, tSched, o4)

	// Call GET /restaurants/my/kds/orders
	r := e.call("GET", "/restaurants/my/kds/orders", owner, "merchant", nil)
	if r.Status != 200 {
		t.Fatalf("kds get: %d %v", r.Status, r.Body)
	}
	list, _ := r.Body["data"].([]interface{})
	byID := map[string]map[string]interface{}{}
	for _, it := range list {
		m := it.(map[string]interface{})
		byID[m["order_id"].(string)] = m
	}

	// (a) Batch item query + JSON addons
	t1, ok := byID[o1.String()]
	if !ok {
		t.Fatalf("order 1 missing from kds: %v", byID)
	}
	items, _ := t1["items"].([]interface{})
	if len(items) != 1 {
		t.Fatalf("order 1 items want 1, got %d", len(items))
	}
	it1 := items[0].(map[string]interface{})
	if it1["name"] != "Kacchi Feast" {
		t.Errorf("item name = %v", it1["name"])
	}
	if it1["notes"] != "Extra spicy please" {
		t.Errorf("item notes = %v", it1["notes"])
	}
	if it1["addons"] != "Extra Rice, Boiled Egg" {
		t.Errorf("addons_text = %v, want 'Extra Rice, Boiled Egg'", it1["addons"])
	}
	if t1["delivery_notes"] != "Call before arrival" {
		t.Errorf("delivery_notes = %v", t1["delivery_notes"])
	}

	// (d) awaiting_payment check: unpaid card is true, COD is false
	if t1["awaiting_payment"] != true {
		t.Errorf("order 1 awaiting_payment want true, got %v", t1["awaiting_payment"])
	}
	t2 := byID[o2.String()]
	if t2["awaiting_payment"] != false {
		t.Errorf("order 2 awaiting_payment want false, got %v", t2["awaiting_payment"])
	}

	// (b) Rider position visible before picked_up, nil after
	if t2["rider_lat"] == nil || t2["rider_lng"] == nil {
		t.Errorf("order 2 rider position should be visible, got lat=%v lng=%v", t2["rider_lat"], t2["rider_lng"])
	}
	t3 := byID[o3.String()]
	if t3["rider_lat"] != nil || t3["rider_lng"] != nil {
		t.Errorf("order 3 picked_up should suppress rider position, got lat=%v lng=%v", t3["rider_lat"], t3["rider_lng"])
	}

	// (c) Upcoming scheduled order
	t4 := byID[o4.String()]
	if t4["is_upcoming"] != true {
		t.Errorf("order 4 is_upcoming want true, got %v", t4["is_upcoming"])
	}
	if t4["scheduled_at"] == nil {
		t.Errorf("order 4 scheduled_at want non-nil, got nil")
	}

	// (e) Timestamps: confirmed_at, preparing_at, prep_started_at
	if t2["confirmed_at"] == nil || t2["preparing_at"] == nil || t2["prep_started_at"] == nil {
		t.Errorf("order 2 timestamps missing: conf=%v prep=%v start=%v", t2["confirmed_at"], t2["preparing_at"], t2["prep_started_at"])
	}

	// (f) transition to confirmed on unpaid order is rejected with 409 awaiting_payment
	orderRepo := order.NewOrderRepository(e.db)
	orderSvc := order.NewOrderService(orderRepo, e.db, nil)
	for _, toStatus := range []string{"confirmed", "preparing", "ready"} {
		err := orderSvc.CanUpdateOrderStatus(ctx, owner, "merchant", o1, toStatus)
		if !errors.Is(err, order.ErrAwaitingPayment) {
			t.Fatalf("expected ErrAwaitingPayment for status %s, got %v", toStatus, err)
		}
	}
}
