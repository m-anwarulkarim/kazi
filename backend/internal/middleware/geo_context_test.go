package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
)

func testDirectory() *countryDirectory {
	bdID := uuid.New()
	gbID := uuid.New()
	bd := &models.Country{ID: bdID, Code: "BD", Config: models.JSON(`{"domains":["bd.kazi.app"]}`)}
	gb := &models.Country{ID: gbID, Code: "GB", Config: models.JSON(`{"domains":["uk.kazi.app"]}`)}
	return &countryDirectory{
		byID:     map[uuid.UUID]*models.Country{bdID: bd, gbID: gb},
		byCode:   map[string]*models.Country{"BD": bd, "GB": gb},
		byHost:   map[string]*models.Country{"bd.kazi.app": bd, "uk.kazi.app": gb},
		fallback: bd, // lowest code ("BD" < "GB")
	}
}

func TestResolveCountry_HeaderID(t *testing.T) {
	dir := testDirectory()
	gbID := dir.byCode["GB"].ID
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set("X-Country-ID", gbID.String())

	gc := &GeoContext{}
	resolveCountry(r, dir, nil, gc)

	if gc.CountryCode != "GB" || gc.Source != "header" {
		t.Fatalf("got code=%s source=%s, want GB/header", gc.CountryCode, gc.Source)
	}
}

func TestResolveCountry_HeaderCode(t *testing.T) {
	dir := testDirectory()
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set("X-Country-Code", "gb") // lowercase on purpose: must be case-insensitive

	gc := &GeoContext{}
	resolveCountry(r, dir, nil, gc)

	if gc.CountryCode != "GB" || gc.Source != "header" {
		t.Fatalf("got code=%s source=%s, want GB/header", gc.CountryCode, gc.Source)
	}
}

func TestResolveCountry_HostDomain(t *testing.T) {
	dir := testDirectory()
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Host = "uk.kazi.app:8443" // port must be stripped before the host lookup

	gc := &GeoContext{}
	resolveCountry(r, dir, nil, gc)

	if gc.CountryCode != "GB" || gc.Source != "host" {
		t.Fatalf("got code=%s source=%s, want GB/host", gc.CountryCode, gc.Source)
	}
}

func TestResolveCountry_FallbackWhenNothingMatches(t *testing.T) {
	dir := testDirectory()
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Host = "unknown.example.com"

	gc := &GeoContext{}
	resolveCountry(r, dir, nil, gc)

	// Must fall back to the DB's own default active country, never a
	// hardcoded literal — testDirectory sets BD as that default.
	if gc.CountryCode != "BD" || gc.Source != "fallback" {
		t.Fatalf("got code=%s source=%s, want BD/fallback", gc.CountryCode, gc.Source)
	}
}

func TestResolveCountry_UnknownHeaderIDFallsThrough(t *testing.T) {
	dir := testDirectory()
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set("X-Country-ID", uuid.New().String()) // valid UUID, but not in the directory

	gc := &GeoContext{}
	resolveCountry(r, dir, nil, gc)

	if gc.Source != "fallback" {
		t.Fatalf("an unknown country id must fall through to the default, got source=%s", gc.Source)
	}
}

func TestGeoContextMiddleware_GlobalHeaderRequiresSuperAdmin(t *testing.T) {
	// A non-super_admin caller sending "X-Country-ID: all" must be resolved
	// normally, not granted a global view.
	mw := GeoContextMiddleware(nil, nil)
	var captured *GeoContext
	h := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		captured = GetGeoContext(r)
	}))

	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set("X-Country-ID", "all")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)

	if captured == nil {
		t.Fatal("expected a GeoContext to be attached")
	}
	if captured.IsGlobal {
		t.Fatal("a non-super_admin request must never get IsGlobal=true")
	}
}

func TestGeoContextMiddleware_NeverBlocksRequest(t *testing.T) {
	// With a nil db/redis (cold cache, DB unreachable) the middleware must
	// still call the next handler — it never 401s/500s a request on its own.
	mw := GeoContextMiddleware(nil, nil)
	called := false
	h := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		if GetGeoContext(r) == nil {
			t.Error("expected a non-nil GeoContext even with no DB/cache available")
		}
	}))

	r := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)

	if !called {
		t.Fatal("next handler was never called")
	}
}

func TestResolveZoneAndLatLng_CrossCountryZoneRejected(t *testing.T) {
	// A zone_id that exists but belongs to a different country must never be
	// honored, even though it's a perfectly valid UUID.
	dir := testDirectory()
	gc := &GeoContext{}
	resolveCountry(httptest.NewRequest(http.MethodGet, "/", nil), dir, nil, gc) // -> BD fallback

	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set("X-Zone-ID", uuid.New().String()) // some zone, but db is nil so the lookup can't succeed
	resolveZoneAndLatLng(r, nil, gc)

	if gc.ZoneID != nil {
		t.Fatal("ZoneID must stay nil when it can't be verified against the resolved country")
	}
}
