package restaurant

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"gorm.io/gorm"
)

// Canonical Merchant Settings Module keys controlled per Country + Service in country_services.config.settings_modules.
const (
	SettingModuleCuisines           = "cuisines"
	SettingModuleMealSlots          = "meal_slots"
	SettingModuleAvgPrepTime        = "avg_prep_time"
	SettingModuleDineIn             = "dine_in"
	SettingModulePharmacyCompliance = "pharmacy_compliance"
	SettingModuleRetailPolicies     = "retail_policies"
)

var canonicalSettingModuleOrder = []string{
	SettingModuleCuisines,
	SettingModuleMealSlots,
	SettingModuleAvgPrepTime,
	SettingModuleDineIn,
	SettingModulePharmacyCompliance,
	SettingModuleRetailPolicies,
}

var validSettingModuleSet = map[string]bool{
	SettingModuleCuisines:           true,
	SettingModuleMealSlots:          true,
	SettingModuleAvgPrepTime:        true,
	SettingModuleDineIn:             true,
	SettingModulePharmacyCompliance: true,
	SettingModuleRetailPolicies:     true,
}

// DefaultSettingModulesForSlug returns backward-compatible default settings modules when a
// country_services.config row has not explicitly set `settings_modules`.
func DefaultSettingModulesForSlug(slug string) []string {
	switch strings.ToLower(strings.TrimSpace(slug)) {
	case "restaurant", "cafe", "fast_food", "coffee_shop", "coffee_tea", "home_kitchen":
		return []string{SettingModuleCuisines, SettingModuleMealSlots, SettingModuleAvgPrepTime, SettingModuleDineIn}
	case "cloud_kitchen", "bakery", "bakery_sweet":
		return []string{SettingModuleCuisines, SettingModuleAvgPrepTime}
	case "pharmacy", "pharma_distributor":
		return []string{SettingModulePharmacyCompliance, SettingModuleAvgPrepTime}
	case "fashion", "electronics", "super_store", "convenience_store", "corner_shop",
		"pound_store", "grocery", "supermarket", "meat_fish", "beauty", "baby_care",
		"pet_food", "flowers_gifts", "books_stationery", "hardware_tools", "wholesale_b2b", "quick_commerce":
		return []string{SettingModuleRetailPolicies}
	default:
		return []string{}
	}
}

type serviceSettingRow struct {
	Slug          string          `gorm:"column:slug"`
	CountryConfig json.RawMessage `gorm:"column:country_config"`
	ServiceConfig json.RawMessage `gorm:"column:service_config"`
}

func extractExplicitSettingModules(raw json.RawMessage) ([]string, bool) {
	if len(raw) == 0 {
		return nil, false
	}
	var cfg map[string]json.RawMessage
	if err := json.Unmarshal(raw, &cfg); err != nil || cfg == nil {
		return nil, false
	}
	modsRaw, ok := cfg["settings_modules"]
	if !ok || len(modsRaw) == 0 || string(modsRaw) == "null" {
		return nil, false
	}
	var list []string
	if err := json.Unmarshal(modsRaw, &list); err != nil {
		return nil, false
	}
	clean := make([]string, 0, len(list))
	for _, k := range list {
		k = strings.ToLower(strings.TrimSpace(k))
		if validSettingModuleSet[k] {
			clean = append(clean, k)
		}
	}
	return clean, true
}

func orderModuleSet(seen map[string]bool) []string {
	out := make([]string, 0, len(seen))
	for _, key := range canonicalSettingModuleOrder {
		if seen[key] {
			out = append(out, key)
		}
	}
	return out
}

// ComputeSettingModulesUnion computes the union of enabled setting modules from rows of (slug, country_config, service_config).
func ComputeSettingModulesUnion(rows []serviceSettingRow) []string {
	seen := make(map[string]bool)
	for _, row := range rows {
		if mods, explicit := extractExplicitSettingModules(row.CountryConfig); explicit {
			for _, m := range mods {
				seen[m] = true
			}
			continue
		}
		if mods, explicit := extractExplicitSettingModules(row.ServiceConfig); explicit {
			for _, m := range mods {
				seen[m] = true
			}
			continue
		}
		for _, m := range DefaultSettingModulesForSlug(row.Slug) {
			seen[m] = true
		}
	}
	return orderModuleSet(seen)
}

// ResolveMerchantSettingModules computes the union of enabled Merchant Settings modules across
// all services assigned to the merchant in `merchant_services` (falling back to `merchants.service_id`
// or `merchants.business_type` when `merchant_services` is empty).
func ResolveMerchantSettingModules(ctx context.Context, db *gorm.DB, merchant *models.Merchant) []string {
	if db == nil || merchant == nil {
		return []string{}
	}

	var countryID uuid.UUID
	if merchant.CountryID != nil {
		countryID = *merchant.CountryID
	}

	var rows []serviceSettingRow
	_ = db.WithContext(ctx).Raw(`
		SELECT
			s.slug,
			COALESCE(cs.config, '{}'::jsonb) AS country_config,
			COALESCE(s.config, '{}'::jsonb) AS service_config
		FROM merchant_services ms
		JOIN services s ON s.id = ms.service_id
		LEFT JOIN country_services cs
			ON cs.service_id = s.id
			AND (?::uuid IS NOT NULL AND cs.country_id = ?)
		WHERE ms.merchant_id = ?
	`, nullableUUID(countryID), nullableUUID(countryID), merchant.ID).Scan(&rows).Error

	// Fallback 1: merchants.service_id if merchant_services is empty
	if len(rows) == 0 && merchant.ServiceID != nil && *merchant.ServiceID != uuid.Nil {
		_ = db.WithContext(ctx).Raw(`
			SELECT
				s.slug,
				COALESCE(cs.config, '{}'::jsonb) AS country_config,
				COALESCE(s.config, '{}'::jsonb) AS service_config
			FROM services s
			LEFT JOIN country_services cs
				ON cs.service_id = s.id
				AND (?::uuid IS NOT NULL AND cs.country_id = ?)
			WHERE s.id = ?
		`, nullableUUID(countryID), nullableUUID(countryID), *merchant.ServiceID).Scan(&rows).Error
	}

	// Fallback 2: merchants.business_type slug
	if len(rows) == 0 && merchant.BusinessType != nil && strings.TrimSpace(*merchant.BusinessType) != "" {
		bt := strings.ToLower(strings.TrimSpace(*merchant.BusinessType))
		_ = db.WithContext(ctx).Raw(`
			SELECT
				s.slug,
				COALESCE(cs.config, '{}'::jsonb) AS country_config,
				COALESCE(s.config, '{}'::jsonb) AS service_config
			FROM services s
			LEFT JOIN country_services cs
				ON cs.service_id = s.id
				AND (?::uuid IS NOT NULL AND cs.country_id = ?)
			WHERE LOWER(s.slug) = ?
			LIMIT 1
		`, nullableUUID(countryID), nullableUUID(countryID), bt).Scan(&rows).Error
		if len(rows) == 0 {
			rows = append(rows, serviceSettingRow{Slug: bt})
		}
	}

	return ComputeSettingModulesUnion(rows)
}

// ResolveMerchantSettingModulesByID loads minimal merchant fields and resolves enabled_setting_modules.
func ResolveMerchantSettingModulesByID(ctx context.Context, db *gorm.DB, merchantID uuid.UUID) []string {
	if db == nil || merchantID == uuid.Nil {
		return []string{}
	}
	var m models.Merchant
	if err := db.WithContext(ctx).Select("id, country_id, service_id, business_type").Where("id = ?", merchantID).Take(&m).Error; err != nil {
		return []string{}
	}
	return ResolveMerchantSettingModules(ctx, db, &m)
}

// HasSettingModule reports whether key is present in modules.
func HasSettingModule(modules []string, key string) bool {
	target := strings.ToLower(strings.TrimSpace(key))
	for _, m := range modules {
		if m == target {
			return true
		}
	}
	return false
}
