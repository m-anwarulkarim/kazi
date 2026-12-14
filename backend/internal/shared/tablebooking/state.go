package tablebooking

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// DineInState is the canonical resolved Dine-In / Table Booking capability for a merchant.
type DineInState struct {
	Enabled        bool   `json:"enabled"`
	Source         string `json:"source"`
	DefaultEnabled bool   `json:"default_enabled"`
}

// DineInStateInput holds the persisted signals used to evaluate Dine-In eligibility.
type DineInStateInput struct {
	BusinessType            string
	ServiceSlugs            []string
	ConfigDineInEnabled     *bool
	BookingSettingsEnabled  *bool
	FeatureOverrideEnabled  *bool
	BusinessTypeFlagEnabled *bool
}

// DefaultDineInForBusinessType returns the smart vertical default for Dine-In / Table Booking:
//   - "restaurant" defaults to true (pure dine-in restaurant).
//   - "fast_food", "takeaway", "cafe", "bakery", "coffee_shop", "superstore", etc. default to false
//     (opt-in when the store has a dine-in facility).
//   - "pharmacy", "grocery_mart", "retail", "cloud_kitchen" strictly default to false.
func DefaultDineInForBusinessType(businessType string, _ []string) bool {
	bt := strings.ToLower(strings.TrimSpace(businessType))
	return bt == "restaurant"
}

// IsRestrictedDineInVertical returns true for non-dine-in verticals where Admin override
// is required to enable Dine-In (e.g., a hypermarket with a food court).
func IsRestrictedDineInVertical(businessType string) bool {
	switch strings.ToLower(strings.TrimSpace(businessType)) {
	case "pharmacy", "grocery_mart", "grocery", "retail", "cloud_kitchen":
		return true
	default:
		return false
	}
}

// EvaluateMerchantDineInState computes the single authoritative Dine-In state from all signals.
// Precedence:
//  1. Explicit Admin per-merchant feature override (`merchant_feature_overrides.feature_key = 'dine_in'`)
//  2. Explicit store toggle (`merchants.config->>'dine_in_enabled'`)
//  3. Explicit booking settings row (`merchant_booking_settings.enabled`)
//  4. Business-type feature flag disabling dine_in (`business_type_feature_flags`)
//  5. Smart vertical default (`DefaultDineInForBusinessType`)
func EvaluateMerchantDineInState(in DineInStateInput) DineInState {
	def := DefaultDineInForBusinessType(in.BusinessType, in.ServiceSlugs)
	if in.FeatureOverrideEnabled != nil {
		return DineInState{Enabled: *in.FeatureOverrideEnabled, Source: "feature_override", DefaultEnabled: def}
	}
	if in.ConfigDineInEnabled != nil {
		return DineInState{Enabled: *in.ConfigDineInEnabled, Source: "merchant_config", DefaultEnabled: def}
	}
	if in.BookingSettingsEnabled != nil {
		return DineInState{Enabled: *in.BookingSettingsEnabled, Source: "booking_settings", DefaultEnabled: def}
	}
	if in.BusinessTypeFlagEnabled != nil && !*in.BusinessTypeFlagEnabled {
		return DineInState{Enabled: false, Source: "business_type_flag", DefaultEnabled: def}
	}
	return DineInState{Enabled: def, Source: "vertical_default", DefaultEnabled: def}
}

// ResolveMerchantDineInState loads all Dine-In signals for a merchant in a single query
// and returns the authoritative DineInState.
func ResolveMerchantDineInState(ctx context.Context, db *gorm.DB, merchantID uuid.UUID) (DineInState, error) {
	if db == nil || merchantID == uuid.Nil {
		return DineInState{Enabled: false, Source: "invalid"}, nil
	}
	var row struct {
		BusinessType            string `gorm:"column:business_type"`
		ConfigDineInEnabled     *bool  `gorm:"column:config_dine_in"`
		BookingSettingsEnabled  *bool  `gorm:"column:booking_enabled"`
		FeatureOverrideEnabled  *bool  `gorm:"column:override_enabled"`
		BusinessTypeFlagEnabled *bool  `gorm:"column:bt_flag_enabled"`
	}
	err := db.WithContext(ctx).Raw(`
		SELECT
			COALESCE(m.business_type, '') AS business_type,
			CASE
				WHEN m.config ? 'dine_in_enabled' AND jsonb_typeof(m.config->'dine_in_enabled') = 'boolean'
				THEN (m.config->>'dine_in_enabled')::boolean
				ELSE NULL
			END AS config_dine_in,
			mbs.enabled AS booking_enabled,
			mfo.enabled AS override_enabled,
			btff.enabled AS bt_flag_enabled
		FROM merchants m
		LEFT JOIN merchant_booking_settings mbs ON mbs.merchant_id = m.id
		LEFT JOIN merchant_feature_overrides mfo ON mfo.merchant_id = m.id AND mfo.feature_key = 'dine_in'
		LEFT JOIN business_type_feature_flags btff ON btff.business_type = m.business_type AND btff.feature_key = 'dine_in'
		WHERE m.id = ?
		LIMIT 1`, merchantID).Scan(&row).Error
	if err != nil {
		return DineInState{Enabled: false, Source: "error"}, err
	}
	return EvaluateMerchantDineInState(DineInStateInput{
		BusinessType:            row.BusinessType,
		ConfigDineInEnabled:     row.ConfigDineInEnabled,
		BookingSettingsEnabled:  row.BookingSettingsEnabled,
		FeatureOverrideEnabled:  row.FeatureOverrideEnabled,
		BusinessTypeFlagEnabled: row.BusinessTypeFlagEnabled,
	}), nil
}

// SyncMerchantDineInEnabled bidirectionally syncs `merchants.config->>'dine_in_enabled'`
// and `merchant_booking_settings.enabled` (and, when isAdmin=true on a restricted vertical,
// syncs `merchant_feature_overrides` so Admin overrides work cleanly across all route guards).
func SyncMerchantDineInEnabled(ctx context.Context, db *gorm.DB, merchantID uuid.UUID, enabled bool, isAdmin bool) error {
	if db == nil || merchantID == uuid.Nil {
		return nil
	}

	// 1. Update merchants.config.dine_in_enabled
	if err := db.WithContext(ctx).Exec(`
		UPDATE merchants
		SET config = COALESCE(config, '{}'::jsonb) || jsonb_build_object('dine_in_enabled', ?::boolean),
		    updated_at = now()
		WHERE id = ?`, enabled, merchantID).Error; err != nil {
		return err
	}

	// 2. Resolve merchant's country timezone for new merchant_booking_settings rows
	tz := "UTC"
	var tzRow struct {
		Timezone     string `gorm:"column:timezone"`
		BusinessType string `gorm:"column:business_type"`
	}
	if err := db.WithContext(ctx).Raw(`
		SELECT COALESCE(NULLIF(c.timezone, ''), 'UTC') AS timezone, COALESCE(m.business_type, '') AS business_type
		FROM merchants m
		LEFT JOIN countries c ON c.id = m.country_id
		WHERE m.id = ? LIMIT 1`, merchantID).Scan(&tzRow).Error; err == nil {
		if candidate := strings.TrimSpace(tzRow.Timezone); candidate != "" {
			if _, tzErr := time.LoadLocation(candidate); tzErr == nil {
				tz = candidate
			}
		}
	}

	// 3. Upsert merchant_booking_settings.enabled
	if err := db.WithContext(ctx).Exec(`
		INSERT INTO merchant_booking_settings (merchant_id, enabled, timezone, updated_at)
		VALUES (?, ?, ?, now())
		ON CONFLICT (merchant_id) DO UPDATE SET
			enabled = EXCLUDED.enabled,
			updated_at = now()`, merchantID, enabled, tz).Error; err != nil {
		return err
	}

	// 4. When Admin explicitly toggles Dine-In on a restricted vertical (e.g., hypermarket food court),
	//    or clears an existing override, keep merchant_feature_overrides consistent for dine_in/floor_plan/floor_live.
	if isAdmin {
		if enabled && IsRestrictedDineInVertical(tzRow.BusinessType) {
			for _, fk := range []string{"dine_in", "floor_plan", "floor_live"} {
				_ = db.WithContext(ctx).Exec(`
					INSERT INTO merchant_feature_overrides (merchant_id, feature_key, enabled, updated_at)
					VALUES (?, ?, true, now())
					ON CONFLICT (merchant_id, feature_key) DO UPDATE SET enabled = true, updated_at = now()`,
					merchantID, fk).Error
			}
		} else if !enabled {
			// Ensure no stale true override keeps dine_in forced on when Admin explicitly turned it off
			_ = db.WithContext(ctx).Exec(`
				DELETE FROM merchant_feature_overrides
				WHERE merchant_id = ? AND feature_key IN ('dine_in', 'floor_plan', 'floor_live') AND enabled = true`,
				merchantID).Error
		}
	}

	return nil
}
