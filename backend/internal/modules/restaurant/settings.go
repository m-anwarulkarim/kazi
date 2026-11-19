package restaurant

import (
	"context"
	"encoding/json"

	"gorm.io/gorm"
)

// productSettingBool reads a boolean from the admin "products" settings group,
// returning fallback if the setting was never saved or can't be parsed.
func productSettingBool(ctx context.Context, db *gorm.DB, key string, fallback bool) bool {
	var val string
	if err := db.WithContext(ctx).Raw(`SELECT value FROM system_settings WHERE key = ?`, "products."+key).Scan(&val).Error; err != nil || val == "" {
		return fallback
	}
	var b bool
	if err := json.Unmarshal([]byte(val), &b); err != nil {
		return fallback
	}
	return b
}

// productSettingInt reads a number from the admin "products" settings group,
// returning fallback if the setting was never saved, can't be parsed, or is < 1.
func productSettingInt(ctx context.Context, db *gorm.DB, key string, fallback int) int {
	var val string
	if err := db.WithContext(ctx).Raw(`SELECT value FROM system_settings WHERE key = ?`, "products."+key).Scan(&val).Error; err != nil || val == "" {
		return fallback
	}
	var f float64
	if err := json.Unmarshal([]byte(val), &f); err != nil || f < 1 {
		return fallback
	}
	return int(f)
}
