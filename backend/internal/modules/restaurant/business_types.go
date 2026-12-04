package restaurant

import (
	"context"
	"net/http"
	"regexp"
	"strings"

	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

// CustomBusinessTypeSlug is the sentinel the signup form sends when the merchant
// picks "Other" and types their own business type for admin review.
const CustomBusinessTypeSlug = "other"

// fallbackBaseType is the behaviour preset a merchant gets while a custom type is pending.
const fallbackBaseType = "restaurant"

type BusinessTypeRow struct {
	Slug          string `json:"slug" gorm:"column:slug"`
	LabelEn       string `json:"label_en" gorm:"column:label_en"`
	LabelBn       string `json:"label_bn" gorm:"column:label_bn"`
	DescriptionEn string `json:"description_en" gorm:"column:description_en"`
	DescriptionBn string `json:"description_bn" gorm:"column:description_bn"`
	Icon          string `json:"icon" gorm:"column:icon"`
	BaseType      string `json:"base_type" gorm:"column:base_type"`
	SortOrder     int    `json:"sort_order" gorm:"column:sort_order"`
}

// EnsureBusinessTypesSchema mirrors migration 000119 so the feature works even when
// SQL migrations have not been run manually (same approach as EnsureFeatureFlagsSchema).
func EnsureBusinessTypesSchema(db *gorm.DB) {
	if db == nil {
		return
	}
	stmts := []string{
		`ALTER TABLE merchants DROP CONSTRAINT IF EXISTS merchants_business_type_check`,
		`CREATE TABLE IF NOT EXISTS business_types (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			slug VARCHAR(30) NOT NULL UNIQUE,
			label_en VARCHAR(80) NOT NULL,
			label_bn VARCHAR(80) NOT NULL DEFAULT '',
			description_en VARCHAR(160) NOT NULL DEFAULT '',
			description_bn VARCHAR(160) NOT NULL DEFAULT '',
			icon VARCHAR(30) NOT NULL DEFAULT 'store',
			base_type VARCHAR(30) NOT NULL DEFAULT 'restaurant',
			sort_order INT NOT NULL DEFAULT 100,
			is_active BOOLEAN NOT NULL DEFAULT true,
			is_system BOOLEAN NOT NULL DEFAULT false,
			created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE INDEX IF NOT EXISTS idx_business_types_active ON business_types(is_active, sort_order)`,
		`CREATE TABLE IF NOT EXISTS business_type_requests (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			user_id UUID NOT NULL,
			merchant_id UUID,
			application_id UUID,
			requested_name VARCHAR(80) NOT NULL,
			details TEXT NOT NULL DEFAULT '',
			status VARCHAR(20) NOT NULL DEFAULT 'pending',
			business_type_id UUID REFERENCES business_types(id) ON DELETE SET NULL,
			reviewer_id UUID,
			rejection_reason TEXT,
			reviewed_at TIMESTAMPTZ,
			created_at TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE INDEX IF NOT EXISTS idx_btr_status ON business_type_requests(status, created_at DESC)`,
		`INSERT INTO business_types (slug, label_en, label_bn, description_en, description_bn, icon, base_type, sort_order, is_system) VALUES
			('restaurant', 'Restaurant & Cafe', 'রেস্তোরাঁ ও ক্যাফে', 'Dine-in, takeaway & delivery', 'খাবার ও ফাস্টফুড', 'utensils', 'restaurant', 10, true),
			('pharmacy', 'Pharmacy', 'ফার্মেসি', 'Medicine & Health', 'ওষুধ ও হেলথকেয়ার', 'pill', 'pharmacy', 20, true),
			('grocery_mart', 'Grocery & Mart', 'গ্রোসারি ও মার্ট', 'Groceries & FMCG', 'মুদি ও নিত্যপ্রয়োজনীয়', 'shopping-bag', 'grocery_mart', 30, true),
			('cloud_kitchen', 'Cloud Kitchen', 'ক্লাউড কিচেন', 'Delivery-only food', 'হোমমেড ও ডেলিভারি অনলি', 'cooking-pot', 'cloud_kitchen', 40, true)
		ON CONFLICT (slug) DO NOTHING`,
	}
	for _, s := range stmts {
		_ = db.Exec(s).Error
	}
}

// listActiveBusinessTypes returns the types merchants may pick at signup.
func listActiveBusinessTypes(ctx context.Context, db *gorm.DB) ([]BusinessTypeRow, error) {
	var rows []BusinessTypeRow
	err := db.WithContext(ctx).Raw(`
		SELECT slug, label_en, label_bn, description_en, description_bn, icon, base_type, sort_order
		FROM business_types WHERE is_active = true ORDER BY sort_order, label_en`).Scan(&rows).Error
	return rows, err
}

// resolveBusinessTypeSlug maps a legacy/raw value to an active slug. Returns "" when unknown.
func resolveBusinessTypeSlug(ctx context.Context, db *gorm.DB, raw string) string {
	slug := strings.ToLower(strings.TrimSpace(raw))
	switch slug {
	case "food":
		slug = "restaurant"
	case "grocery", "turbo_mart":
		slug = "grocery_mart"
	}
	if slug == "" {
		return ""
	}
	if db == nil {
		return slug // DB offline (dev): trust the slug, signup completion will fail later anyway
	}
	var found string
	_ = db.WithContext(ctx).Raw(`SELECT slug FROM business_types WHERE slug = ? AND is_active = true`, slug).Scan(&found).Error
	return found
}

var nonSlugChars = regexp.MustCompile(`[^a-z0-9]+`)

// SlugifyBusinessType builds a url-safe slug (max 30 chars) from a display name.
func SlugifyBusinessType(name string) string {
	s := strings.Trim(nonSlugChars.ReplaceAllString(strings.ToLower(strings.TrimSpace(name)), "_"), "_")
	if len(s) > 30 {
		s = strings.Trim(s[:30], "_")
	}
	return s
}

// SignupListBusinessTypes is the public endpoint feeding the registration dropdown.
func (h *RestaurantHandler) SignupListBusinessTypes(w http.ResponseWriter, r *http.Request) {
	db := h.service.GetDB()
	if db == nil {
		response.Error(w, http.StatusServiceUnavailable, "Database unavailable")
		return
	}
	rows, err := listActiveBusinessTypes(r.Context(), db)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Could not load business types")
		return
	}
	response.Success(w, http.StatusOK, "Business types", rows)
}
