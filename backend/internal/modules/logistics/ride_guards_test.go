package logistics

import (
	"errors"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kazi/delivery-platform/internal/models"
)

func TestCheckDriverEligibility(t *testing.T) {
	cases := []struct {
		name   string
		drv    *models.Driver
		status int
	}{
		{"nil driver", nil, http.StatusNotFound},
		{"suspended", &models.Driver{Status: models.DriverStatusSuspended, IsVerified: true}, http.StatusForbidden},
		{"unverified", &models.Driver{Status: models.DriverStatusOnline, IsVerified: false}, http.StatusForbidden},
		{"offline", &models.Driver{Status: models.DriverStatusOffline, IsVerified: true}, http.StatusForbidden},
		{"online ok", &models.Driver{Status: models.DriverStatusOnline, IsVerified: true}, 0},
		{"busy ok (active-trip check is separate)", &models.Driver{Status: models.DriverStatusBusy, IsVerified: true}, 0},
	}
	for _, c := range cases {
		err := checkDriverEligibility(c.drv)
		if c.status == 0 {
			if err != nil {
				t.Fatalf("%s: unexpected error %v", c.name, err)
			}
			continue
		}
		if err == nil {
			t.Fatalf("%s: expected error", c.name)
		}
		if got := statusFromError(err, 500); got != c.status {
			t.Fatalf("%s: status = %d, want %d", c.name, got, c.status)
		}
		if !strings.Contains(err.Error(), " | ") {
			t.Fatalf("%s: message not bilingual: %q", c.name, err.Error())
		}
	}
}

func TestStatusFromError(t *testing.T) {
	if got := statusFromError(errors.New("plain"), http.StatusConflict); got != http.StatusConflict {
		t.Fatalf("default not used: %d", got)
	}
	wrapped := errors.Join(errors.New("ctx"), newRideError(http.StatusTeapot, "ক", "a"))
	if got := statusFromError(wrapped, 500); got != http.StatusTeapot {
		t.Fatalf("wrapped status = %d", got)
	}
}

func TestIsUniqueViolation(t *testing.T) {
	if !isUniqueViolation(errors.New(`ERROR: duplicate key value violates unique constraint "idx_ride_trips_one_active_per_rider" (SQLSTATE 23505)`)) {
		t.Fatal("expected unique violation")
	}
	if isUniqueViolation(errors.New("connection refused")) || isUniqueViolation(nil) {
		t.Fatal("false positive")
	}
}

func TestTTLCache(t *testing.T) {
	c := newTTLCache(50 * time.Millisecond)
	var loads int32
	load := func() (interface{}, bool) { atomic.AddInt32(&loads, 1); return 7, true }

	for i := 0; i < 5; i++ {
		if v := c.get("k", load).(int); v != 7 {
			t.Fatalf("value = %d", v)
		}
	}
	if loads != 1 {
		t.Fatalf("loads = %d, want 1 (cached)", loads)
	}
	time.Sleep(70 * time.Millisecond)
	c.get("k", load)
	if loads != 2 {
		t.Fatalf("loads = %d, want 2 after expiry", loads)
	}

	// failed loads are never cached
	var fails int32
	bad := func() (interface{}, bool) { atomic.AddInt32(&fails, 1); return 1, false }
	c.get("bad", bad)
	c.get("bad", bad)
	if fails != 2 {
		t.Fatalf("fails = %d, want 2 (not cached)", fails)
	}
}
