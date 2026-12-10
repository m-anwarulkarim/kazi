package routing

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestEstimateDrivingRoute_OSRMSuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":"Ok","routes":[{"distance":4705.5,"duration":500.9}]}`))
	}))
	defer srv.Close()

	t.Setenv("OSRM_URL", srv.URL)
	est := EstimateDrivingRoute(context.Background(), 23.8103, 90.4125, 23.7925, 90.3995)
	if est.Source != "vps-osrm" {
		t.Fatalf("expected vps-osrm source, got %s", est.Source)
	}
	if est.DistanceKm != 4.71 {
		t.Fatalf("expected 4.71 km, got %v", est.DistanceKm)
	}
	if est.DurationMin != 8 {
		t.Fatalf("expected 8 min, got %d", est.DurationMin)
	}
}

func TestEstimateDrivingRoute_FallbackWhenUnavailable(t *testing.T) {
	t.Setenv("OSRM_URL", "http://127.0.0.1:1")
	est := EstimateDrivingRoute(context.Background(), 23.8103, 90.4125, 23.7925, 90.3995)
	if est.Source != "haversine" {
		t.Fatalf("expected haversine fallback, got %s", est.Source)
	}
	if est.DistanceKm <= 0 || est.DurationMin < 1 {
		t.Fatalf("expected positive fallback estimate, got %+v", est)
	}
}
