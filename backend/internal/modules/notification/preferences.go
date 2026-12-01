package notification

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
)

// alwaysDeliverTypes are notification types that bypass user preferences
// (PushEnabled, DisabledTypes, QuietHours) entirely. Safety-critical alerts
// and verification codes must always reach the user regardless of what they
// configured, so they are compared case-insensitively against notifType.
var alwaysDeliverTypes = map[string]bool{
	"SOS":                 true,
	"EMERGENCY":           true,
	"OTP":                 true,
	"VERIFICATION":        true,
	"VERIFICATION_CODE":   true,
	"ZONE_REASSIGNMENT":   true,
	"CUSTOMER_SOS":        true,
}

// IsAlwaysDeliverType reports whether notifType must always be delivered,
// bypassing PushEnabled, DisabledTypes and QuietHours.
func IsAlwaysDeliverType(notifType string) bool {
	return alwaysDeliverTypes[strings.ToUpper(strings.TrimSpace(notifType))]
}

// bangladeshHour mirrors the Bangladesh local-time convention already used
// elsewhere in the codebase for time-of-day checks (see the peak-surge
// pricing window in logistics/service_ride_request.go, which adds a fixed
// 6-hour UTC offset rather than doing an IANA timezone lookup).
func bangladeshHour(t time.Time) int {
	return t.UTC().Add(6 * time.Hour).Hour()
}

// quietHoursWindow is the expected shape of NotificationPreference.QuietHours
// (a jsonb column): {"start_hour": 22, "end_hour": 7}, both in [0,23],
// interpreted in Bangladesh local time. A window is "wrapping" (crosses
// midnight) when StartHour > EndHour.
type quietHoursWindow struct {
	StartHour int `json:"start_hour"`
	EndHour   int `json:"end_hour"`
}

// isWithinQuietHours reports whether `now` falls inside the quiet-hours
// window encoded in raw. Missing/null/unparseable/zero-length windows are
// treated as "no quiet hours configured" (never suppress).
func isWithinQuietHours(raw models.JSON, now time.Time) bool {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed == "null" {
		return false
	}

	var win quietHoursWindow
	if err := json.Unmarshal(raw, &win); err != nil {
		return false
	}
	if win.StartHour < 0 || win.StartHour > 23 || win.EndHour < 0 || win.EndHour > 23 {
		return false
	}
	if win.StartHour == win.EndHour {
		return false
	}

	hour := bangladeshHour(now)
	if win.StartHour > win.EndHour {
		return hour >= win.StartHour || hour < win.EndHour
	}
	return hour >= win.StartHour && hour < win.EndHour
}

// PreferenceGetter is the minimal dependency ShouldDeliverPush needs to look
// up a user's notification preferences. NotificationRepository already
// implements this (used by the HTTP-facing notificationService); the
// worker's events/handlers.Notifier builds one of its own over its
// *gorm.DB, since that is all it is constructed with.
type PreferenceGetter interface {
	GetPreferences(ctx context.Context, userID uuid.UUID) (*models.NotificationPreference, error)
}

// ShouldDeliverPush decides whether an outbound push/WS delivery for a given
// user + notification type should actually go out, based on that user's
// NotificationPreference row. It never decides whether the notifications DB
// row itself gets persisted — callers must always persist that row and only
// gate the FCM/WS send on this result.
//
// Rules, first match wins:
//   - a safety-critical type (IsAlwaysDeliverType) always delivers
//   - no preference row for the user -> deliver (unset means all-enabled)
//   - PushEnabled == false -> suppress
//   - notifType is present in DisabledTypes -> suppress
//   - current Bangladesh-local time falls inside QuietHours -> suppress
//   - otherwise -> deliver
//
// On a lookup error it fails open (returns true, plus the error) so a
// transient DB hiccup never silently swallows a notification; callers should
// log the returned error.
func ShouldDeliverPush(ctx context.Context, prefs PreferenceGetter, userID uuid.UUID, notifType string) (bool, error) {
	if IsAlwaysDeliverType(notifType) {
		return true, nil
	}

	pref, err := prefs.GetPreferences(ctx, userID)
	if err != nil {
		return true, err
	}
	if pref == nil {
		return true, nil
	}

	if !pref.PushEnabled {
		return false, nil
	}

	for _, disabled := range pref.DisabledTypes {
		if strings.EqualFold(disabled, notifType) {
			return false, nil
		}
	}

	if isWithinQuietHours(pref.QuietHours, time.Now()) {
		return false, nil
	}

	return true, nil
}
