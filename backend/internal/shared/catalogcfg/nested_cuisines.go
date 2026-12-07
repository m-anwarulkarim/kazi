package catalogcfg

import (
	"context"
	"strings"
	"sync"
	"time"

	"gorm.io/gorm"
)

// NestedCuisinesSettingKey is persisted in system_settings.
// Default is false (root cuisines only) until an admin explicitly turns nested sub-cuisines on.
const NestedCuisinesSettingKey = "catalog.nested_cuisines_enabled"

const cacheTTL = 15 * time.Second

var (
	cacheMu     sync.RWMutex
	cacheLoaded bool
	cacheVal    bool
	cacheExpiry time.Time
)

func parseBoolSetting(raw string) bool {
	v := strings.ToLower(strings.Trim(strings.TrimSpace(raw), `"`))
	return v == "true" || v == "1" || v == "yes" || v == "on"
}

// IsNestedCuisinesEnabled returns whether multi-level nested sub-cuisines are enabled globally.
// Defaults to false (root-only) when the key is absent or unreadable.
func IsNestedCuisinesEnabled(ctx context.Context, db *gorm.DB) bool {
	cacheMu.RLock()
	if cacheLoaded && time.Now().Before(cacheExpiry) {
		val := cacheVal
		cacheMu.RUnlock()
		return val
	}
	cacheMu.RUnlock()

	if db == nil {
		return false
	}

	var row struct {
		Value string `gorm:"column:value"`
	}
	enabled := false
	if err := db.WithContext(ctx).
		Raw(`SELECT value FROM system_settings WHERE key = ? LIMIT 1`, NestedCuisinesSettingKey).
		Scan(&row).Error; err == nil && strings.TrimSpace(row.Value) != "" {
		enabled = parseBoolSetting(row.Value)
	}

	cacheMu.Lock()
	cacheVal = enabled
	cacheLoaded = true
	cacheExpiry = time.Now().Add(cacheTTL)
	cacheMu.Unlock()
	return enabled
}

// SetNestedCuisinesEnabled persists the toggle to system_settings and updates the in-process cache immediately.
func SetNestedCuisinesEnabled(ctx context.Context, db *gorm.DB, enabled bool) error {
	val := "false"
	if enabled {
		val = "true"
	}
	if err := db.WithContext(ctx).Exec(`
		INSERT INTO system_settings (key, value, description, updated_at)
		VALUES (?, ?, 'Enable multi-level nested sub-cuisines in admin and public storefront', now())
		ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = now()
	`, NestedCuisinesSettingKey, val).Error; err != nil {
		return err
	}

	cacheMu.Lock()
	cacheVal = enabled
	cacheLoaded = true
	cacheExpiry = time.Now().Add(cacheTTL)
	cacheMu.Unlock()
	return nil
}

// InvalidateNestedCuisinesCache forces the next read to hit the database (useful in tests).
func InvalidateNestedCuisinesCache() {
	cacheMu.Lock()
	cacheLoaded = false
	cacheExpiry = time.Time{}
	cacheMu.Unlock()
}
