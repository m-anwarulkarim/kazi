package logistics

import (
	"testing"

	"github.com/kazi/delivery-platform/internal/models"
)

// TestDriverMatchCoord covers driverMatchCoord, the coordinate-resolution helper used by
// GetAvailableRides to decide which location a driver is matched against: a rider in
// working_zone mode is matched by their saved zone even when live GPS is far away; a rider on
// the default live_gps mode (including empty/unset location_mode on pre-migration rows) keeps
// matching by live GPS exactly as before.
func TestDriverMatchCoord(t *testing.T) {
	zoneLat, zoneLng := 23.80, 90.40 // saved working zone
	gpsLat, gpsLng := 24.90, 91.87   // live GPS, far from the zone

	cases := []struct {
		name    string
		driver  *models.Driver
		wantLat float64
		wantLng float64
		wantHas bool
	}{
		{
			name: "working_zone mode with saved zone wins over far live GPS",
			driver: &models.Driver{
				LocationMode:    models.DriverLocationModeWorkingZone,
				CurrentLocation: &models.GeoPoint{Lat: gpsLat, Lng: gpsLng},
				BaseLat:         &zoneLat, BaseLng: &zoneLng,
			},
			wantLat: zoneLat, wantLng: zoneLng, wantHas: true,
		},
		{
			name: "live_gps mode (default) uses live GPS even if a zone is saved",
			driver: &models.Driver{
				LocationMode:    models.DriverLocationModeLiveGPS,
				CurrentLocation: &models.GeoPoint{Lat: gpsLat, Lng: gpsLng},
				BaseLat:         &zoneLat, BaseLng: &zoneLng,
			},
			wantLat: gpsLat, wantLng: gpsLng, wantHas: true,
		},
		{
			name: "empty location_mode (pre-migration row) behaves exactly like live_gps",
			driver: &models.Driver{
				LocationMode:    "",
				CurrentLocation: &models.GeoPoint{Lat: gpsLat, Lng: gpsLng},
				BaseLat:         &zoneLat, BaseLng: &zoneLng,
			},
			wantLat: gpsLat, wantLng: gpsLng, wantHas: true,
		},
		{
			name: "working_zone mode but no zone saved falls back to live GPS",
			driver: &models.Driver{
				LocationMode:    models.DriverLocationModeWorkingZone,
				CurrentLocation: &models.GeoPoint{Lat: gpsLat, Lng: gpsLng},
			},
			wantLat: gpsLat, wantLng: gpsLng, wantHas: true,
		},
		{
			name: "no GPS and no zone: no coordinate",
			driver: &models.Driver{
				LocationMode: models.DriverLocationModeLiveGPS,
			},
			wantHas: false,
		},
		{
			name:    "nil driver: no coordinate",
			driver:  nil,
			wantHas: false,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			lat, lng, has := driverMatchCoord(c.driver)
			if has != c.wantHas {
				t.Fatalf("hasCoord = %v, want %v", has, c.wantHas)
			}
			if has && (lat != c.wantLat || lng != c.wantLng) {
				t.Fatalf("coord = (%v,%v), want (%v,%v)", lat, lng, c.wantLat, c.wantLng)
			}
		})
	}
}
