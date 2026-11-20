package restaurant

import (
	"context"
	"encoding/json"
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
