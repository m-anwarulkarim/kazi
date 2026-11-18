package promotion

import (
	"context"
	"encoding/json"
)

// getSettingRaw reads a single value saved by the admin "offers" settings
// group (frontend/src/lib/config/settings-schemas.ts, group "offers"),
// stored in system_settings under key "offers.<key>" as a JSON-encoded
// string (see admin_platform.go's SaveSystemSettingsByGroup). Returns ok=false
// if the row doesn't exist or the value can't be decoded, so callers always
// have a safe fallback path.
func (s *promotionService) getSettingRaw(ctx context.Context, key string, out interface{}) bool {
	var val string
	if err := s.db.WithContext(ctx).Raw(
		`SELECT value FROM system_settings WHERE key = ?`, "offers."+key,
	).Scan(&val).Error; err != nil || val == "" {
		return false
	}
	if err := json.Unmarshal([]byte(val), out); err != nil {
		return false
	}
	return true
}

func (s *promotionService) getSettingBool(ctx context.Context, key string, fallback bool) bool {
	var v bool
	if s.getSettingRaw(ctx, key, &v) {
		return v
	}
	return fallback
}

func (s *promotionService) getSettingFloat64(ctx context.Context, key string, fallback float64) float64 {
	var v float64
	if s.getSettingRaw(ctx, key, &v) {
		return v
	}
	return fallback
}
