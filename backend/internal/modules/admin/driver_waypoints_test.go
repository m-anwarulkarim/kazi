package admin

import (
	"math"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestDriverWaypointCoordsValidation(t *testing.T) {
	valid := []struct {
		name string
		lat  float64
		lng  float64
	}{
		{"Dhaka", 23.8103, 90.4125},
		{"London", 51.5074, -0.1278},
		{"South Pole", -90.0, 0.0},
		{"North Pole", 90.0, 0.0},
		{"Date Line East", 0.0, 180.0},
		{"Date Line West", 0.0, -180.0},
	}
	for _, tc := range valid {
		t.Run("valid_"+tc.name, func(t *testing.T) {
			if err := validateWaypointCoords(tc.lat, tc.lng); err != nil {
				t.Fatalf("expected valid coords (%v, %v), got error: %v", tc.lat, tc.lng, err)
			}
		})
	}

	invalid := []struct {
		name string
		lat  float64
		lng  float64
	}{
		{"null island", 0, 0},
		{"lat too high", 90.001, 90.4},
		{"lat too low", -90.001, 90.4},
		{"lng too high", 23.8, 180.001},
		{"lng too low", 23.8, -180.001},
		{"lat NaN", math.NaN(), 90.4},
		{"lng Inf", 23.8, math.Inf(1)},
	}
	for _, tc := range invalid {
		t.Run("invalid_"+tc.name, func(t *testing.T) {
			if err := validateWaypointCoords(tc.lat, tc.lng); err == nil {
				t.Fatalf("expected error for invalid coords (%v, %v)", tc.lat, tc.lng)
			}
		})
	}
}

func TestDriverWaypointLabelNormalization(t *testing.T) {
	if got := normalizeWaypointLabel(""); got != "Standby Waypoint" {
		t.Fatalf("empty label = %q, want %q", got, "Standby Waypoint")
	}
	if got := normalizeWaypointLabel("   \t\n  "); got != "Standby Waypoint" {
		t.Fatalf("whitespace label = %q, want %q", got, "Standby Waypoint")
	}
	if got := normalizeWaypointLabel("  Gulshan Circle 2  "); got != "Gulshan Circle 2" {
		t.Fatalf("trimmed label = %q, want %q", got, "Gulshan Circle 2")
	}
	longLabel := strings.Repeat("a", 250)
	if got := normalizeWaypointLabel(longLabel); len(got) != 200 {
		t.Fatalf("long label len = %d, want 200", len(got))
	}
}

func TestDriverWaypointSequenceOrdering(t *testing.T) {
	w1 := uuid.New()
	w2 := uuid.New()
	w3 := uuid.New()

	t.Run("preserves order and deduplicates", func(t *testing.T) {
		ids, err := normalizeWaypointOrder([]string{
			w2.String(),
			"  " + w1.String() + " ",
			"",
			w2.String(),
			w3.String(),
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(ids) != 3 {
			t.Fatalf("expected 3 unique waypoint IDs, got %d", len(ids))
		}
		if ids[0] != w2 || ids[1] != w1 || ids[2] != w3 {
			t.Fatalf("unexpected sequence order: %v", ids)
		}
	})

	t.Run("empty input returns empty slice", func(t *testing.T) {
		ids, err := normalizeWaypointOrder([]string{"", "   "})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(ids) != 0 {
			t.Fatalf("expected 0 IDs, got %d", len(ids))
		}
	})

	t.Run("rejects malformed UUID", func(t *testing.T) {
		if _, err := normalizeWaypointOrder([]string{w1.String(), "not-a-uuid"}); err == nil {
			t.Fatalf("expected error for malformed waypoint UUID")
		}
	})
}
