package order

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/kazi/delivery-platform/internal/settingscrypt"
)

// paymentMethodSettingKey maps a checkout payment method id to its
// payment-methods.<key> admin on/off flag. Returns "" for methods that have no
// admin toggle, which are left allowed.
func paymentMethodSettingKey(method string) string {
	switch strings.ToLower(strings.TrimSpace(method)) {
	case "cod":
		return "cod_enabled"
	case "wallet":
		return "wallet_enabled"
	case "bkash":
		return "bkash_enabled"
	case "nagad":
		return "nagad_enabled"
	case "rocket":
		return "rocket_enabled"
	case "card", "sslcommerz":
		return "sslcommerz_enabled"
	case "stripe":
		return "stripe_enabled"
	case "paypal":
		return "paypal_enabled"
	case "apple_pay":
		return "apple_pay_enabled"
	case "google_pay":
		return "google_pay_enabled"
	}
	return ""
}

// getSettingRaw reads one admin-configured value from system_settings, stored
// under key "<group>.<field>" as an individually JSON-marshaled value (see
// platform.Handler.SaveSystemSettingsByGroup). Returns "" if missing/unset.
func (s *orderService) getSettingRaw(ctx context.Context, group, key string) string {
	if s.db == nil {
		return ""
	}
	var val string
	fullKey := group + "." + key
	if err := s.db.WithContext(ctx).Raw(`SELECT value FROM system_settings WHERE key = ?`, fullKey).Scan(&val).Error; err != nil {
		return ""
	}
	return val
}

func (s *orderService) getSettingBool(ctx context.Context, group, key string, fallback bool) bool {
	raw := s.getSettingRaw(ctx, group, key)
	if raw == "" {
		return fallback
	}
	var v bool
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return fallback
	}
	return v
}

func (s *orderService) getSettingInt64(ctx context.Context, group, key string, fallback int64) int64 {
	raw := s.getSettingRaw(ctx, group, key)
	if raw == "" {
		return fallback
	}
	var v float64 // numbers may be saved as float64-compatible JSON
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return fallback
	}
	return int64(v)
}

func (s *orderService) getSettingFloat64(ctx context.Context, group, key string, fallback float64) float64 {
	raw := s.getSettingRaw(ctx, group, key)
	if raw == "" {
		return fallback
	}
	var v float64
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return fallback
	}
	return v
}

func (s *orderService) getSettingString(ctx context.Context, group, key, fallback string) string {
	raw := s.getSettingRaw(ctx, group, key)
	if raw == "" {
		return fallback
	}
	var v string
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return fallback
	}
	return settingscrypt.MustDecrypt(v)
}
