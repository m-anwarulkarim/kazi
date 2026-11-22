package notification

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
)

var errBoom = errors.New("boom: preference lookup failed")

// fakePreferenceGetter is a test double for PreferenceGetter that returns a
// fixed preference row (or none, or an error) without touching a database.
type fakePreferenceGetter struct {
	pref *models.NotificationPreference
	err  error
}

func (f *fakePreferenceGetter) GetPreferences(ctx context.Context, userID uuid.UUID) (*models.NotificationPreference, error) {
	return f.pref, f.err
}

func quietHoursJSON(t *testing.T, startHour, endHour int) models.JSON {
	t.Helper()
	return models.JSON([]byte(`{"start_hour":` + itoa(startHour) + `,"end_hour":` + itoa(endHour) + `}`))
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf []byte
	for n > 0 {
		buf = append([]byte{byte('0' + n%10)}, buf...)
		n /= 10
	}
	if neg {
		buf = append([]byte{'-'}, buf...)
	}
	return string(buf)
}

func TestShouldDeliverPush_NoPreferenceRow_Delivers(t *testing.T) {
	prefs := &fakePreferenceGetter{pref: nil}

	deliver, err := ShouldDeliverPush(context.Background(), prefs, uuid.New(), "ORDER")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !deliver {
		t.Error("expected delivery when the user has no preference row (defaults are all-enabled)")
	}
}

func TestShouldDeliverPush_EverythingEnabled_Delivers(t *testing.T) {
	prefs := &fakePreferenceGetter{pref: &models.NotificationPreference{
		PushEnabled: true,
	}}

	deliver, err := ShouldDeliverPush(context.Background(), prefs, uuid.New(), "ORDER")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !deliver {
		t.Error("expected delivery when PushEnabled is true and nothing is disabled")
	}
}

func TestShouldDeliverPush_PushDisabled_Suppresses(t *testing.T) {
	prefs := &fakePreferenceGetter{pref: &models.NotificationPreference{
		PushEnabled: false,
	}}

	deliver, err := ShouldDeliverPush(context.Background(), prefs, uuid.New(), "ORDER")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if deliver {
		t.Error("expected delivery to be suppressed when PushEnabled is false")
	}
}

func TestShouldDeliverPush_TypeInDisabledTypes_Suppresses(t *testing.T) {
	prefs := &fakePreferenceGetter{pref: &models.NotificationPreference{
		PushEnabled:   true,
		DisabledTypes: models.StringArr{"PROMO", "ORDER"},
	}}

	deliver, err := ShouldDeliverPush(context.Background(), prefs, uuid.New(), "ORDER")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if deliver {
		t.Error("expected delivery to be suppressed when notifType is in DisabledTypes")
	}

	// A type not in the list still delivers.
	deliver, err = ShouldDeliverPush(context.Background(), prefs, uuid.New(), "PAYMENT")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !deliver {
		t.Error("expected delivery for a type that is not in DisabledTypes")
	}
}

func TestShouldDeliverPush_QuietHours_Suppresses(t *testing.T) {
	now := time.Now()
	hour := bangladeshHour(now)

	// Build a quiet-hours window that definitely contains the current hour:
	// [hour, hour+1) wrapping at 24.
	start := hour
	end := (hour + 1) % 24

	prefs := &fakePreferenceGetter{pref: &models.NotificationPreference{
		PushEnabled: true,
		QuietHours:  quietHoursJSON(t, start, end),
	}}

	deliver, err := ShouldDeliverPush(context.Background(), prefs, uuid.New(), "ORDER")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if deliver {
		t.Errorf("expected delivery to be suppressed during quiet hours (bd hour=%d, window=[%d,%d))", hour, start, end)
	}
}

func TestShouldDeliverPush_OutsideQuietHours_Delivers(t *testing.T) {
	now := time.Now()
	hour := bangladeshHour(now)

	// A single-hour window one hour in the future never contains "now".
	start := (hour + 2) % 24
	end := (hour + 3) % 24

	prefs := &fakePreferenceGetter{pref: &models.NotificationPreference{
		PushEnabled: true,
		QuietHours:  quietHoursJSON(t, start, end),
	}}

	deliver, err := ShouldDeliverPush(context.Background(), prefs, uuid.New(), "ORDER")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !deliver {
		t.Errorf("expected delivery outside quiet hours (bd hour=%d, window=[%d,%d))", hour, start, end)
	}
}

func TestShouldDeliverPush_SafetyCriticalType_BypassesEverything(t *testing.T) {
	now := time.Now()
	hour := bangladeshHour(now)
	start := hour
	end := (hour + 1) % 24

	prefs := &fakePreferenceGetter{pref: &models.NotificationPreference{
		PushEnabled:   false,
		DisabledTypes: models.StringArr{"SOS", "OTP"},
		QuietHours:    quietHoursJSON(t, start, end),
	}}

	for _, notifType := range []string{"SOS", "sos", "OTP", "otp", "VERIFICATION", "VERIFICATION_CODE", "EMERGENCY"} {
		deliver, err := ShouldDeliverPush(context.Background(), prefs, uuid.New(), notifType)
		if err != nil {
			t.Fatalf("unexpected error for type %q: %v", notifType, err)
		}
		if !deliver {
			t.Errorf("expected safety-critical type %q to bypass push-disabled, disabled-types and quiet hours", notifType)
		}
	}
}

func TestShouldDeliverPush_PreferenceLookupError_FailsOpen(t *testing.T) {
	prefs := &fakePreferenceGetter{err: errBoom}

	deliver, err := ShouldDeliverPush(context.Background(), prefs, uuid.New(), "ORDER")
	if err == nil {
		t.Error("expected the lookup error to be returned to the caller")
	}
	if !deliver {
		t.Error("expected delivery to fail open on a preference lookup error")
	}
}

func TestIsWithinQuietHours_UnsetOrNull_NeverSuppresses(t *testing.T) {
	cases := []models.JSON{nil, models.JSON(""), models.JSON("null"), models.JSON("  null  ")}
	for _, raw := range cases {
		if isWithinQuietHours(raw, time.Now()) {
			t.Errorf("expected %q to never be treated as quiet hours", string(raw))
		}
	}
}
