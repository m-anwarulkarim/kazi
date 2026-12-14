package restaurant

import (
	"sync"
	"context"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

type featureFlagRow struct {
	FeatureKey string `gorm:"column:feature_key"`
	Enabled    bool   `gorm:"column:enabled"`
}

// EnsureFeatureFlagsSchema guarantees runtime tables & default flags from
// migration 000118 exist even if SQL migrations have not been run manually.

var featureFlagsSchemaOnce sync.Once

func EnsureFeatureFlagsSchema(db *gorm.DB) {
	if db == nil {
		return
	}
		featureFlagsSchemaOnce.Do(func() {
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

	})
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

// IsFeatureEnabled reports whether featureKey is allowed for the given merchant.
// Features default to enabled unless explicitly disabled by business_type_feature_flags,
// merchant_feature_overrides, or pharmacy-only defaults (prescription_vault).
func IsFeatureEnabled(db *gorm.DB, ctx context.Context, merchantID uuid.UUID, businessType *string, featureKey string) bool {
	if db == nil || merchantID == uuid.Nil || strings.TrimSpace(featureKey) == "" {
		return true
	}
	_, disabled := resolveFeatureFlags(db, ctx, merchantID, businessType)
	target := strings.TrimSpace(featureKey)
	for _, k := range disabled {
		if k == target {
			return false
		}
	}
	return true
}

// RequireMerchantFeature returns a chi middleware that blocks merchant requests
// with 403 Forbidden when featureKey is disabled for their store.
// Admin and super_admin callers bypass the check.
func RequireMerchantFeature(db *gorm.DB, featureKey string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if db == nil {
				next.ServeHTTP(w, r)
				return
			}
			role := middleware.GetUserRole(r)
			if role == "admin" || role == "super_admin" {
				next.ServeHTTP(w, r)
				return
			}
			uid := middleware.GetUserID(r)
			if uid == uuid.Nil {
				next.ServeHTTP(w, r)
				return
			}

			var row struct {
				ID           uuid.UUID `gorm:"column:id"`
				BusinessType *string   `gorm:"column:business_type"`
			}

			headerMID := strings.TrimSpace(r.Header.Get("X-Merchant-ID"))
			if headerMID != "" {
				if parsed, err := uuid.Parse(headerMID); err == nil {
					_ = db.WithContext(r.Context()).Raw(`
						SELECT m.id, m.business_type
						FROM merchants m
						WHERE m.id = ? AND m.deleted_at IS NULL AND (
							m.user_id = ? OR EXISTS (
								SELECT 1 FROM merchant_staff ms
								WHERE ms.merchant_id = m.id AND ms.user_id = ? AND ms.status = 'active'
							)
						)
						LIMIT 1
					`, parsed, uid, uid).Scan(&row).Error
				}
			}
			if row.ID == uuid.Nil {
				_ = db.WithContext(r.Context()).Raw(`
					SELECT m.id, m.business_type
					FROM merchants m
					WHERE m.deleted_at IS NULL AND (
						m.user_id = ? OR EXISTS (
							SELECT 1 FROM merchant_staff ms
							WHERE ms.merchant_id = m.id AND ms.user_id = ? AND ms.status = 'active'
						)
					)
					ORDER BY (m.user_id = ?) DESC, m.created_at ASC
					LIMIT 1
				`, uid, uid, uid).Scan(&row).Error
			}

			if row.ID != uuid.Nil && !IsFeatureEnabled(db, r.Context(), row.ID, row.BusinessType, featureKey) {
				response.Error(w, http.StatusForbidden, "This feature is disabled for your store")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
