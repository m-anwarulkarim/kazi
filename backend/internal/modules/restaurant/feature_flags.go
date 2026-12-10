package restaurant

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type featureFlagRow struct {
	FeatureKey string `gorm:"column:feature_key"`
	Enabled    bool   `gorm:"column:enabled"`
}

// EnsureFeatureFlagsSchema guarantees runtime tables & default flags from
// migration 000118 exist even if SQL migrations have not been run manually.
func EnsureFeatureFlagsSchema(db *gorm.DB) {
	if db == nil {
		return
	}
	stmts := []string{
		`UPDATE merchants SET business_type = 'grocery_mart' WHERE business_type = 'grocery'`,
		`CREATE TABLE IF NOT EXISTS business_type_feature_flags (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			business_type VARCHAR(30) NOT NULL,
			feature_key VARCHAR(50) NOT NULL,
			enabled BOOLEAN NOT NULL DEFAULT true,
			created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			UNIQUE(business_type, feature_key)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_btff_business_type ON business_type_feature_flags(business_type)`,
		`CREATE TABLE IF NOT EXISTS merchant_feature_overrides (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			merchant_id UUID NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
			feature_key VARCHAR(50) NOT NULL,
			enabled BOOLEAN NOT NULL DEFAULT true,
			created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			UNIQUE(merchant_id, feature_key)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_mfo_merchant_id ON merchant_feature_overrides(merchant_id)`,
		`INSERT INTO business_type_feature_flags (business_type, feature_key, enabled) VALUES
			('pharmacy', 'dine_in', false),
			('pharmacy', 'floor_live', false),
			('pharmacy', 'floor_plan', false),
			('pharmacy', 'subscriptions', false),
			('pharmacy', 'prescription_vault', true),
			('grocery_mart', 'dine_in', false),
			('grocery_mart', 'floor_live', false),
			('grocery_mart', 'floor_plan', false),
			('grocery_mart', 'subscriptions', false),
			('grocery_mart', 'prescription_vault', false)
		ON CONFLICT DO NOTHING`,
	}
	for _, s := range stmts {
		_ = db.Exec(s).Error
	}
}

// pharmacyBusinessTypes are the only business types prescription_vault
// defaults to enabled for when no explicit business_type_feature_flags row
// exists. A merchant_feature_overrides row always wins over this default.
var pharmacyBusinessTypes = map[string]bool{
	"pharmacy": true,
}

func resolveFeatureFlags(db *gorm.DB, ctx context.Context, merchantID uuid.UUID, businessType *string) (enabled []string, disabled []string) {
	merged := make(map[string]bool)

	if businessType != nil && *businessType != "" {
		merged["prescription_vault"] = pharmacyBusinessTypes[*businessType]

		var typeFlags []featureFlagRow
		db.WithContext(ctx).
			Table("business_type_feature_flags").
			Select("feature_key, enabled").
			Where("business_type = ?", *businessType).
			Find(&typeFlags)
		for _, f := range typeFlags {
			merged[f.FeatureKey] = f.Enabled
		}
	}

	var overrides []featureFlagRow
	db.WithContext(ctx).
		Table("merchant_feature_overrides").
		Select("feature_key, enabled").
		Where("merchant_id = ?", merchantID).
		Find(&overrides)
	for _, f := range overrides {
		merged[f.FeatureKey] = f.Enabled
	}

	for key, on := range merged {
		if on {
			enabled = append(enabled, key)
		} else {
			disabled = append(disabled, key)
		}
	}
	return enabled, disabled
}
