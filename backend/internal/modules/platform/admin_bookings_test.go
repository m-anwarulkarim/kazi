package platform

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestUnifiedBookingStatus(t *testing.T) {
	cases := []struct {
		raw       string
		hasDriver bool
		want      string
	}{
		{"pending", false, bkPlaced},   // food: new order
		{"requested", false, bkPlaced}, // ride
		{"placed", false, bkPlaced},    // parcel
		{"confirmed", false, bkConfirmed},
		{"confirmed", true, bkAssigned},
		{"driver_arriving", true, bkAssigned},
		{"accepted", true, bkAssigned},
		{"rider_assigned", true, bkAssigned},
		{"preparing", false, bkPrepare},
		{"ready", false, bkReady},
		{"picked_up", true, bkPickedUp},
		{"on_the_way", true, bkTransit},
		{"in_progress", true, bkTransit},
		{"in_transit", true, bkTransit},
		{"out_for_delivery", true, bkTransit},
		{"completed", true, bkDelivered},
		{"delivered", true, bkDelivered},
		{"canceled", false, bkCancelled},
		{"refunded", false, bkRefunded},
		{"  PENDING ", false, bkPlaced},
		{"open", false, "open"},
		{"quoted", false, "quoted"},
	}
	for _, c := range cases {
		if got := unifiedBookingStatus(c.raw, c.hasDriver); got != c.want {
			t.Errorf("unifiedBookingStatus(%q,%v)=%q want %q", c.raw, c.hasDriver, got, c.want)
		}
	}
}

func TestEveryUnifiedValueIsFilterable(t *testing.T) {
	for _, g := range bookingStatusGroups {
		if !validUnifiedStatuses[g.unified] {
			t.Errorf("unified status %q is produced but not accepted by the ?status= filter", g.unified)
		}
	}
	for alias, target := range bookingStatusAliases {
		if !validUnifiedStatuses[target] {
			t.Errorf("alias %q points at unknown status %q", alias, target)
		}
	}
}

func TestUnifiedStatusCaseSQLCoversAllRawStatuses(t *testing.T) {
	sql := bookingUnifiedStatusCase()
	for _, g := range bookingStatusGroups {
		for _, raw := range g.raw {
			if !strings.Contains(sql, "'"+raw+"'") {
				t.Errorf("generated CASE is missing raw status %q", raw)
			}
		}
	}
}

func TestBookingsFeedSQLPrunesTables(t *testing.T) {
	if s := bookingsFeedSQL("ride"); strings.Contains(s, "FROM orders") || strings.Contains(s, "FROM group_orders") || strings.Contains(s, "FROM external_sourcing_orders") || strings.Contains(s, "FROM parcel_orders") || strings.Contains(s, "FROM service_bookings") {
		t.Error("ride feed must not touch orders/group_orders/external_sourcing_orders/parcel_orders/service_bookings")
	}
	if s := bookingsFeedSQL("parcel"); strings.Contains(s, "FROM orders") || strings.Contains(s, "FROM group_orders") || strings.Contains(s, "FROM external_sourcing_orders") || strings.Contains(s, "FROM ride_trips") || strings.Contains(s, "FROM service_bookings") {
		t.Error("parcel feed must not touch other tables")
	}
	if s := bookingsFeedSQL("service"); strings.Contains(s, "FROM orders") || strings.Contains(s, "FROM group_orders") || strings.Contains(s, "FROM external_sourcing_orders") || strings.Contains(s, "FROM ride_trips") || strings.Contains(s, "FROM parcel_orders") {
		t.Error("service feed must not touch other tables")
	}
	if s := bookingsFeedSQL("group"); !strings.Contains(s, "FROM group_orders") || strings.Contains(s, "FROM orders") {
		t.Error("group feed must only touch group_orders")
	}
	if s := bookingsFeedSQL("sourcing"); !strings.Contains(s, "FROM external_sourcing_orders") || strings.Contains(s, "FROM orders") {
		t.Error("sourcing feed must only touch external_sourcing_orders")
	}
	for _, vk := range []string{"food", "grocery_mart", "pharmacy", "retail"} {
		s := bookingsFeedSQL(vk)
		if !strings.Contains(s, "FROM orders") || strings.Contains(s, "FROM ride_trips") || strings.Contains(s, "FROM group_orders") {
			t.Errorf("store vertical feed %q must only touch orders", vk)
		}
	}
	all := bookingsFeedSQL("all")
	for _, tbl := range []string{
		"FROM orders",
		"FROM group_orders",
		"FROM external_sourcing_orders",
		"FROM ride_trips",
		"FROM parcel_orders",
		"FROM service_bookings",
	} {
		if !strings.Contains(all, tbl) {
			t.Errorf("all feed is missing %s", tbl)
		}
	}
}

func TestEscapeLike(t *testing.T) {
	if got := escapeLike(`a%b_c\d`); got != `a\%b\_c\\d` {
		t.Errorf("escapeLike = %q", got)
	}
}

func TestParseBookingFilterParams(t *testing.T) {
	driverID := uuid.New().String()
	merchantID := uuid.New().String()
	zoneID := uuid.New().String()

	req := httptest.NewRequest(http.MethodGet,
		"/admin/bookings?type=grocery_mart&status=pending&payment_status=paid&payment_method=bkash"+
			"&assigned=no&driver_id="+driverID+"&merchant_id="+merchantID+"&zone_id="+zoneID+
			"&country_code=gb&city=London&date_from=2026-01-01&date_to=2026-01-31"+
			"&min_amount=12.50&max_amount=250&has_promo=true&archived=1&search=INV-KZ-9001&sort_by=sla_wait_desc&page=3&limit=25",
		nil)

	p, err := parseBookingFilterParams(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.Kind != "grocery_mart" {
		t.Errorf("Kind=%q want grocery_mart", p.Kind)
	}
	if p.Status != bkPlaced {
		t.Errorf("Status=%q want %q", p.Status, bkPlaced)
	}
	if p.PaymentStatus != "paid" {
		t.Errorf("PaymentStatus=%q want paid", p.PaymentStatus)
	}
	if p.PaymentMethod != "bkash" {
		t.Errorf("PaymentMethod=%q want bkash", p.PaymentMethod)
	}
	if p.DispatchState != "unassigned" {
		t.Errorf("DispatchState=%q want unassigned", p.DispatchState)
	}
	if p.DriverID != driverID || p.MerchantID != merchantID || p.ZoneID != zoneID {
		t.Errorf("UUID filters mismatch: driver=%s merchant=%s zone=%s", p.DriverID, p.MerchantID, p.ZoneID)
	}
	if p.CountryCode != "GB" {
		t.Errorf("CountryCode=%q want GB", p.CountryCode)
	}
	if p.City != "London" {
		t.Errorf("City=%q want London", p.City)
	}
	if p.DateFrom == nil || p.DateTo == nil {
		t.Fatalf("expected DateFrom and DateTo to be parsed")
	}
	if p.MinAmount == nil || *p.MinAmount != 1250 {
		t.Errorf("MinAmount=%v want 1250", p.MinAmount)
	}
	if p.MaxAmount == nil || *p.MaxAmount != 25000 {
		t.Errorf("MaxAmount=%v want 25000", p.MaxAmount)
	}
	if p.HasPromo == nil || !*p.HasPromo {
		t.Errorf("HasPromo=%v want true", p.HasPromo)
	}
	if !p.Archived {
		t.Errorf("Archived=false want true")
	}
	if p.Search != "INV-KZ-9001" {
		t.Errorf("Search=%q want INV-KZ-9001", p.Search)
	}
	if p.Sort != "sla_wait_desc" {
		t.Errorf("Sort=%q want sla_wait_desc", p.Sort)
	}
	if p.Page != 3 || p.Limit != 25 || p.Offset != 50 {
		t.Errorf("pagination=(page=%d limit=%d offset=%d) want (3,25,50)", p.Page, p.Limit, p.Offset)
	}
}

func TestParseBookingFilterParams_ValidationErrors(t *testing.T) {
	badURLs := []string{
		"/admin/bookings?driver_id=not-a-uuid",
		"/admin/bookings?merchant_id=not-a-uuid",
		"/admin/bookings?zone_id=not-a-uuid",
		"/admin/bookings?date_from=2026-99-99",
		"/admin/bookings?date_from=2026-02-10&date_to=2026-02-01",
		"/admin/bookings?min_amount=-5",
		"/admin/bookings?max_amount=abc",
		"/admin/bookings?payment_method=bitcoin",
		"/admin/bookings?payment_status=bogus",
		"/admin/bookings?dispatch_state=teleporting",
		"/admin/bookings?kind=service&vertical=invalid_vert",
	}
	for _, u := range badURLs {
		req := httptest.NewRequest(http.MethodGet, u, nil)
		if _, err := parseBookingFilterParams(req); err == nil {
			t.Errorf("expected error for %s, got nil", u)
		}
	}
}

func TestBuildBookingWhereClause_All16FiltersAndPlaceholderParity(t *testing.T) {
	driverID := uuid.New().String()
	merchantID := uuid.New().String()
	zoneID := uuid.New().String()

	req := httptest.NewRequest(http.MethodGet,
		"/admin/bookings?kind=food&status=quoted&payment_status=partially_refunded&payment_method=cod_advance_pending"+
			"&dispatch_state=overdue&driver_id="+driverID+"&merchant_id="+merchantID+"&zone_id="+zoneID+
			"&country_code=BD&city=Dhaka&date_from=2026-03-01&date_to=2026-03-15"+
			"&min_amount=100&max_amount=5000.50&has_promo=0&archived=0&q=INV-KZ-4242",
		nil)

	p, err := parseBookingFilterParams(req)
	if err != nil {
		t.Fatalf("parseBookingFilterParams failed: %v", err)
	}

	whereSQL, args := buildBookingWhereClause(p)
	placeholders := strings.Count(whereSQL, "?")
	if placeholders != len(args) {
		t.Fatalf("placeholder count (%d) != len(args) (%d)\nSQL: %s", placeholders, len(args), whereSQL)
	}

	// Ensure zero raw user values are interpolated directly into SQL
	for _, forbidden := range []string{driverID, merchantID, zoneID, "Dhaka", "INV-KZ-4242", "4242", "cod_advance_pending", "partially_refunded"} {
		if strings.Contains(whereSQL, forbidden) {
			t.Errorf("raw user value %q leaked into SQL WHERE clause: %s", forbidden, whereSQL)
		}
	}

	// Verify key clauses are present
	for _, mustHave := range []string{
		"b.archived = ?",
		"b.kind = ? AND b.vertical = ?",
		"LOWER(b.payment_status) = ?",
		"LOWER(b.payment_method) = ?",
		"interval '10 minutes'",
		"b.deadline_at < now()",
		"b.driver_id = ?",
		"b.merchant_id = ?",
		"b.country_code = ?",
		"b.city ILIKE ?",
		"b.zone_id = ?",
		"b.created_at >= ?",
		"b.created_at < ?",
		"b.amount >= ?",
		"b.amount <= ?",
		"b.has_promo = ?",
		"b.share_code ILIKE ?",
	} {
		if !strings.Contains(whereSQL, mustHave) {
			t.Errorf("WHERE clause missing %q\nSQL: %s", mustHave, whereSQL)
		}
	}
}

func TestBuildBookingWhereClause_StoreVerticalMapping(t *testing.T) {
	for _, kind := range []string{"food", "grocery_mart", "pharmacy", "retail"} {
		p := bookingFilterParams{Kind: kind}
		whereSQL, args := buildBookingWhereClause(p)
		if strings.Count(whereSQL, "?") != len(args) {
			t.Fatalf("kind=%s: placeholder mismatch", kind)
		}
		if !strings.Contains(whereSQL, "b.kind = ? AND b.vertical = ?") {
			t.Errorf("kind=%s: expected b.kind = ? AND b.vertical = ?, got %s", kind, whereSQL)
		}
		// args[0] is archived=false, args[1] is "food", args[2] is kind
		if len(args) < 3 || args[1] != "food" || args[2] != kind {
			t.Errorf("kind=%s: unexpected args %#v", kind, args)
		}
	}

	// Verify normalizeStoreVertical aliases
	normCases := map[string]string{
		"restaurant":    "food",
		"cloud_kitchen": "food",
		"cafe":          "food",
		"bakery":        "food",
		"grocery":       "grocery_mart",
		"supermarket":   "grocery_mart",
		"pharmacy":      "pharmacy",
		"convenience":   "retail",
		"fashion":       "retail",
		"electronics":   "retail",
	}
	for raw, want := range normCases {
		if got := normalizeStoreVertical(raw); got != want {
			t.Errorf("normalizeStoreVertical(%q) = %q, want %q", raw, got, want)
		}
	}
}

func TestBuildBookingWhereClause_DispatchStates(t *testing.T) {
	cases := []struct {
		state    string
		contains string
	}{
		{"unassigned", "b.awaiting_rider = true AND b.driver_id IS NULL"},
		{"assigned", "b.driver_id IS NOT NULL"},
		{"overdue", "b.awaiting_rider = true AND b.created_at < now() - interval '10 minutes'"},
		{"scheduled", "b.is_scheduled = true"},
		{"instant", "b.is_scheduled = false"},
	}
	for _, c := range cases {
		whereSQL, args := buildBookingWhereClause(bookingFilterParams{Kind: "all", DispatchState: c.state})
		if strings.Count(whereSQL, "?") != len(args) {
			t.Errorf("dispatch_state=%s: placeholder mismatch", c.state)
		}
		if !strings.Contains(whereSQL, c.contains) {
			t.Errorf("dispatch_state=%s: WHERE %q missing %q", c.state, whereSQL, c.contains)
		}
	}
}

func TestBuildBookingWhereClause_SearchPrefixStripping(t *testing.T) {
	cases := []struct {
		input string
		clean string
	}{
		{"INV-KZ-10293", "10293"},
		{"inv-8821", "8821"},
		{"GRP-AB12CD", "AB12CD"},
		{"SRC-998877", "998877"},
		{"RID-AABBCC", "AABBCC"},
		{"plain query", "plain query"},
	}
	for _, c := range cases {
		if got := stripBookingSearchPrefix(c.input); got != c.clean {
			t.Errorf("stripBookingSearchPrefix(%q) = %q, want %q", c.input, got, c.clean)
		}
		whereSQL, args := buildBookingWhereClause(bookingFilterParams{Kind: "all", Search: c.input})
		if strings.Count(whereSQL, "?") != len(args) {
			t.Fatalf("search=%q: placeholder mismatch", c.input)
		}
		wantCleanLike := "%" + escapeLike(c.clean) + "%"
		found := false
		for _, a := range args {
			if s, ok := a.(string); ok && s == wantCleanLike {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("search=%q: expected cleaned LIKE arg %q in %#v", c.input, wantCleanLike, args)
		}
	}
}

func TestBuildBookingOrderBy(t *testing.T) {
	cases := []struct {
		sort string
		want string
	}{
		{"newest", "b.created_at DESC, b.id DESC"},
		{"oldest", "b.created_at ASC, b.id ASC"},
		{"amount_desc", "b.amount DESC, b.created_at DESC, b.id DESC"},
		{"amount_asc", "b.amount ASC, b.created_at DESC, b.id DESC"},
		{"sla_wait_desc", "b.awaiting_rider DESC, b.created_at ASC, b.id ASC"},
		{"", "b.created_at DESC, b.id DESC"},
		{"DROP TABLE orders;--", "b.created_at DESC, b.id DESC"},
	}
	for _, c := range cases {
		if got := buildBookingOrderBy(c.sort); got != c.want {
			t.Errorf("buildBookingOrderBy(%q) = %q, want %q", c.sort, got, c.want)
		}
	}
}

func TestBookingHeadlineCacheKey(t *testing.T) {
	cases := []struct {
		cc   string
		want string
	}{
		{"BD", "admin:bookings:headline:v2:BD"},
		{"gb", "admin:bookings:headline:v2:GB"},
		{"  us ", "admin:bookings:headline:v2:US"},
		{"", "admin:bookings:headline:v2:ALL"},
		{"ALL", "admin:bookings:headline:v2:ALL"},
		{"invalid", "admin:bookings:headline:v2:ALL"},
	}
	for _, c := range cases {
		if got := bookingHeadlineCacheKey(c.cc); got != c.want {
			t.Errorf("bookingHeadlineCacheKey(%q) = %q, want %q", c.cc, got, c.want)
		}
	}
}
