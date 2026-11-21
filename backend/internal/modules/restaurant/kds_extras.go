package restaurant

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"gorm.io/gorm"
)

// restoFixDefaultAutoCancelMinutes mirrors the order module default for order-settings.auto_cancel_minutes.
const restoFixDefaultAutoCancelMinutes = 15

// restoFixRequiresRider: only delivery/scheduled orders need a rider; pickup and dine_in never do.
func restoFixRequiresRider(orderType string) bool {
	switch orderType {
	case "pickup", "dine_in":
		return false
	}
	return true
}

// restoFixAutoCancelMinutes reads the admin "order-settings.auto_cancel_minutes" value
// (stored in system_settings as individually JSON-marshaled values), default 15; <= 0 disables.
func restoFixAutoCancelMinutes(ctx context.Context, db *gorm.DB) int64 {
	var val string
	if err := db.WithContext(ctx).Raw(`SELECT value FROM system_settings WHERE key = ?`, "order-settings.auto_cancel_minutes").Scan(&val).Error; err != nil || val == "" {
		return restoFixDefaultAutoCancelMinutes
	}
	var f float64
	if err := json.Unmarshal([]byte(val), &f); err != nil {
		return restoFixDefaultAutoCancelMinutes
	}
	return int64(f)
}

// restoFixAutoCancelAt returns RFC3339(created_at, or the scheduled slot, + minutes) for pending
// orders, nil otherwise or when auto-cancel is disabled (same rule as the order module).
func restoFixAutoCancelAt(status string, createdAt time.Time, scheduledAt *time.Time, minutes int64) *string {
	if status != "pending" || minutes <= 0 {
		return nil
	}
	anchor := createdAt
	if scheduledAt != nil {
		anchor = *scheduledAt
	}
	s := anchor.UTC().Add(time.Duration(minutes) * time.Minute).Format(time.RFC3339)
	return &s
}

// restoFixIsUpcoming: true when scheduled_at is set, status is pending/confirmed,
// and now < scheduled_at - (prep_time_min + 10) minutes.
func restoFixIsUpcoming(status string, scheduledAt *time.Time, prepTimeMin int, now time.Time) bool {
	if scheduledAt == nil {
		return false
	}
	s := strings.ToLower(status)
	if s != "pending" && s != "confirmed" {
		return false
	}
	dueAt := scheduledAt.Add(-time.Duration(prepTimeMin+10) * time.Minute)
	return now.Before(dueAt)
}

// restoFixIsAwaitingPayment: true when payment_status <> 'paid' AND lower(payment_method) NOT IN (”, 'cod', 'cash')
// AND status IN ('pending','confirmed','preparing','ready').
func restoFixIsAwaitingPayment(paymentStatus, paymentMethod, status string) bool {
	ps := strings.ToLower(strings.TrimSpace(paymentStatus))
	if ps == "paid" {
		return false
	}
	pm := strings.ToLower(strings.TrimSpace(paymentMethod))
	if pm == "" || pm == "cod" || pm == "cash" {
		return false
	}
	st := strings.ToLower(strings.TrimSpace(status))
	switch st {
	case "pending", "confirmed", "preparing", "ready":
		return true
	default:
		return false
	}
}
