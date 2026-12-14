package restaurant

import (
	"sync"
	"context"
	"encoding/json"
	"net/http"
	"regexp"
	"strings"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

// CustomBusinessTypeSlug is the sentinel the signup form sends when the merchant
// picks "Other" and types their own business type for admin review.
const CustomBusinessTypeSlug = "other"

// fallbackBaseType is the behaviour preset a merchant gets while a custom type is pending.
const fallbackBaseType = "restaurant"

type BusinessTypeRow struct {
	ID               uuid.UUID   `json:"id" gorm:"column:id"`
	Slug             string      `json:"slug" gorm:"column:slug"`
	LabelEn          string      `json:"label_en" gorm:"column:label_en"`
	LabelBn          string      `json:"label_bn" gorm:"column:label_bn"`
	DescriptionEn    string      `json:"description_en" gorm:"column:description_en"`
	DescriptionBn    string      `json:"description_bn" gorm:"column:description_bn"`
	Icon             string      `json:"icon" gorm:"column:icon"`
	BaseType         string      `json:"base_type" gorm:"column:base_type"`
	SortOrder        int         `json:"sort_order" gorm:"column:sort_order"`
	ParentID         *uuid.UUID  `json:"parent_id,omitempty" gorm:"column:parent_id"`
	AllowedCountries models.JSON `json:"allowed_countries" gorm:"column:allowed_countries"`
	AllowedCities    models.JSON `json:"allowed_cities" gorm:"column:allowed_cities"`
	DefaultMenus     models.JSON `json:"default_menus" gorm:"column:default_menus"`
}

// EnsureBusinessTypesSchema mirrors migration 000119 so the feature works even when
// SQL migrations have not been run manually (same approach as EnsureFeatureFlagsSchema).

var businessTypesSchemaOnce sync.Once

func EnsureBusinessTypesSchema(db *gorm.DB) {
	if db == nil {
		return
	}
		businessTypesSchemaOnce.Do(func() {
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
		`ALTER TABLE business_types ADD COLUMN IF NOT EXISTS default_menus JSONB NOT NULL DEFAULT '[]'::jsonb`,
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
		`ALTER TABLE business_types ADD COLUMN IF NOT EXISTS parent_id UUID NULL REFERENCES business_types(id) ON DELETE SET NULL`,
		`ALTER TABLE business_types ADD COLUMN IF NOT EXISTS allowed_countries JSONB NOT NULL DEFAULT '[]'::jsonb`,
		`ALTER TABLE business_types ADD COLUMN IF NOT EXISTS allowed_cities JSONB NOT NULL DEFAULT '[]'::jsonb`,
		`CREATE INDEX IF NOT EXISTS idx_business_types_parent_id ON business_types(parent_id)`,
		`INSERT INTO business_types (slug, label_en, label_bn, description_en, description_bn, icon, base_type, sort_order, is_system) VALUES
			('restaurant', 'Restaurant & Cafe', '', 'Dine-in, takeaway & delivery', '', 'utensils', 'restaurant', 10, true),
			('pharmacy', 'Pharmacy', '', 'Medicine & Health', '', 'pill', 'pharmacy', 20, true),
			('grocery_mart', 'Grocery & Mart', '', 'Groceries & FMCG', '', 'shopping-bag', 'grocery_mart', 30, true),
			('retail', 'Retail', '', 'Super stores, pound stores & corner shops', '', 'store', 'grocery_mart', 35, true),
			('cloud_kitchen', 'Cloud Kitchen', '', 'Delivery-only food', '', 'cooking-pot', 'cloud_kitchen', 40, true)
		ON CONFLICT (slug) DO NOTHING`,
		`INSERT INTO business_types (slug, label_en, label_bn, description_en, description_bn, icon, base_type, sort_order, is_system, parent_id)
		SELECT v.slug, v.label_en, v.label_bn, v.description_en, v.description_bn, v.icon, 'grocery_mart', v.sort_order, false, p.id
		FROM (VALUES
			('super_store', 'Super Store', '', 'Large supermarkets & hypermarkets', '', 'shopping-bag', 36),
			('pound_store', 'Pound Store', '', 'Value & discount everyday stores', '', 'tag', 37),
			('corner_shop', 'Corner Shop', '', 'Local neighbourhood convenience shops', '', 'store', 38)
		) AS v(slug, label_en, label_bn, description_en, description_bn, icon, sort_order)
		CROSS JOIN (SELECT id FROM business_types WHERE slug = 'retail' LIMIT 1) AS p
		ON CONFLICT (slug) DO NOTHING`,
	}
	for _, s := range stmts {
		_ = db.Exec(s).Error
	}

	})
}


func parseJSONStringList(raw models.JSON) []string {
	if len(raw) == 0 {
		return nil
	}
	s := strings.TrimSpace(string(raw))
	if s == "" || s == "null" || s == "[]" {
		return nil
	}
	var out []string
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil
	}
	cleaned := make([]string, 0, len(out))
	for _, item := range out {
		if t := strings.TrimSpace(item); t != "" {
			cleaned = append(cleaned, t)
		}
	}
	return cleaned
}

func matchesRegionList(allowed []string, query string, allowSubstring bool) bool {
	if len(allowed) == 0 {
		return true
	}
	for _, item := range allowed {
		if strings.EqualFold(item, "ALL") || strings.EqualFold(item, "GLOBAL") {
			return true
		}
	}
	q := strings.TrimSpace(query)
	if q == "" {
		return false
	}
	qLow := strings.ToLower(q)
	for _, item := range allowed {
		iLow := strings.ToLower(strings.TrimSpace(item))
		if iLow == qLow {
			return true
		}
		if allowSubstring && len(iLow) >= 3 && (strings.Contains(qLow, iLow) || strings.Contains(iLow, qLow)) {
			return true
		}
	}
	return false
}

// listActiveBusinessTypes returns the types merchants may pick at signup, optionally filtered by country/city.
func listActiveBusinessTypes(ctx context.Context, db *gorm.DB, country, city string) ([]BusinessTypeRow, error) {
	var rows []BusinessTypeRow
	err := db.WithContext(ctx).Raw(`
		SELECT id, slug, label_en, label_bn, description_en, description_bn, icon, base_type, sort_order,
		       parent_id, COALESCE(allowed_countries, '[]'::jsonb) AS allowed_countries,
		       COALESCE(allowed_cities, '[]'::jsonb) AS allowed_cities,
		       COALESCE(default_menus, '[]'::jsonb) AS default_menus
		FROM business_types WHERE is_active = true ORDER BY sort_order, label_en`).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	qCountry := strings.ToUpper(strings.TrimSpace(country))
	qCity := strings.TrimSpace(city)
	if qCountry == "" && qCity == "" {
		return rows, nil
	}
	filtered := make([]BusinessTypeRow, 0, len(rows))
	for _, row := range rows {
		allowedCountries := parseJSONStringList(row.AllowedCountries)
		allowedCities := parseJSONStringList(row.AllowedCities)
		if qCountry != "" && len(allowedCountries) > 0 && !matchesRegionList(allowedCountries, qCountry, false) {
			continue
		}
		if qCity != "" && len(allowedCities) > 0 && !matchesRegionList(allowedCities, qCity, true) {
			continue
		}
		filtered = append(filtered, row)
	}
	return filtered, nil
}

// resolveBusinessTypeSlugs expands a vertical/business_type query into all matching merchant business_type slugs,
// including legacy aliases and any dynamic child types from business_types.parent_id.
func resolveBusinessTypeSlugs(ctx context.Context, db *gorm.DB, raw string) []string {
	bt := strings.ToLower(strings.TrimSpace(raw))
	if bt == "" || bt == "all" {
		return nil
	}

	// Support comma-separated business types (e.g. "grocery_mart,retail")
	parts := strings.Split(bt, ",")
	seen := make(map[string]bool, len(parts)*4+4)
	out := make([]string, 0, len(parts)*4+4)
	addSlug := func(s string) {
		s = strings.TrimSpace(s)
		if s != "" && !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}

	for _, part := range parts {
		p := strings.TrimSpace(part)
		if p == "" {
			continue
		}
		if p == "all" {
			return nil
		}
		switch p {
		case "food", "restaurant":
			for _, s := range []string{"restaurant", "cloud_kitchen"} {
				addSlug(s)
			}
		case "grocery_mart", "grocery", "mart", "dark_store", "turbo_mart":
			for _, s := range []string{"grocery", "grocery_mart", "dark_store", "mart"} {
				addSlug(s)
			}
		case "retail":
			for _, s := range []string{"retail", "super_store", "pound_store", "corner_shop"} {
				addSlug(s)
			}
		default:
			addSlug(p)
		}
	}
	if len(out) == 0 {
		return nil
	}

	if db != nil {
		var descendants []string
		_ = db.WithContext(ctx).Raw(`
			WITH RECURSIVE tree AS (
				SELECT id, slug FROM business_types WHERE slug IN ?
				UNION ALL
				SELECT bt.id, bt.slug FROM business_types bt INNER JOIN tree t ON bt.parent_id = t.id
			)
			SELECT DISTINCT slug FROM tree`, out).Scan(&descendants).Error
		for _, d := range descendants {
			dl := strings.ToLower(strings.TrimSpace(d))
			if dl != "" && !seen[dl] {
				seen[dl] = true
				out = append(out, dl)
			}
		}
	}
	return out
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
	country := strings.TrimSpace(r.URL.Query().Get("country"))
	city := strings.TrimSpace(r.URL.Query().Get("city"))
	rows, err := listActiveBusinessTypes(r.Context(), db, country, city)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Could not load business types")
		return
	}
	response.Success(w, http.StatusOK, "Business types", rows)
}
