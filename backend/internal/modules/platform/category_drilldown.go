package platform

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

type categoryNodeDTO struct {
	ID            uuid.UUID  `gorm:"column:id" json:"id"`
	ParentID      *uuid.UUID `gorm:"column:parent_id" json:"parent_id,omitempty"`
	Name          string     `gorm:"column:name" json:"name"`
	NameBn        string     `gorm:"column:name_bn" json:"name_bn,omitempty"`
	Slug          string     `gorm:"column:slug" json:"slug"`
	IconURL       string     `gorm:"column:icon_url" json:"icon_url,omitempty"`
	ChildrenCount int        `gorm:"column:children_count" json:"children_count"`
}

type categoryProductDTO struct {
	ID              uuid.UUID `gorm:"column:id" json:"id"`
	MerchantID      uuid.UUID `gorm:"column:merchant_id" json:"merchant_id"`
	MerchantName    string    `gorm:"column:merchant_name" json:"merchant_name"`
	MerchantSlug    string    `gorm:"column:merchant_slug" json:"merchant_slug"`
	Name            string    `gorm:"column:name" json:"name"`
	NameBn          string    `gorm:"column:name_bn" json:"name_bn,omitempty"`
	Description     string    `gorm:"column:description" json:"description,omitempty"`
	SpiceLevel      string    `gorm:"column:spice_level" json:"spice_level,omitempty"`
	AllergensJSON   string    `gorm:"column:allergens_json" json:"-"`
	Allergens       []string  `gorm:"-" json:"allergens,omitempty"`
	Unit            string    `gorm:"column:unit" json:"unit,omitempty"`
	Price           int64     `gorm:"column:price" json:"price"`
	CompareAtPrice  *int64    `gorm:"column:compare_at_price" json:"compare_at_price,omitempty"`
	Currency        string    `gorm:"column:currency" json:"currency"`
	ImageURL        string    `gorm:"column:image_url" json:"image_url,omitempty"`
	RatingAvg       float64   `gorm:"column:rating_avg" json:"rating_avg"`
	PrepTimeAvg     int       `gorm:"column:prep_time_avg" json:"prep_time_avg"`
	DistanceKm      float64   `gorm:"column:distance_km" json:"distance_km"`
	OffersDelivery  bool      `gorm:"column:offers_delivery" json:"offers_delivery"`
}

// RegisterCategoryDrilldownRoutes mounts the unified multi-level category drill-down endpoint.
func (h *Handler) RegisterCategoryDrilldownRoutes(api chi.Router) {
	api.Get("/catalog/category/{slug}", h.GetCategoryDrilldown)
}

func (h *Handler) GetCategoryDrilldown(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimSpace(chi.URLParam(r, "slug"))
	if slug == "" {
		response.Error(w, http.StatusBadRequest, "Category slug is required")
		return
	}

	lat, _ := strconv.ParseFloat(r.URL.Query().Get("lat"), 64)
	lng, _ := strconv.ParseFloat(r.URL.Query().Get("lng"), 64)
	if lat == 0 && lng == 0 {
		lat, lng = 23.7771, 90.3994
	}

	ctx := r.Context()

	// 1. Find the target category in product_categories (by slug or UUID)
	var current categoryNodeDTO
	err := h.db.WithContext(ctx).Raw(`
		SELECT id, parent_id, name, COALESCE(name_bn, '') AS name_bn, slug, COALESCE(icon_url, '') AS icon_url,
		       (SELECT COUNT(*) FROM product_categories c2 WHERE c2.parent_id = product_categories.id AND c2.is_active = true) AS children_count
		FROM product_categories
		WHERE (LOWER(slug) = LOWER(?) OR id::text = ?) AND is_active = true
		ORDER BY sort_order ASC
		LIMIT 1
	`, slug, slug).Scan(&current).Error

	if err != nil || current.ID == uuid.Nil {
		// Graceful fallback: check merchant_categories (cuisines) so legacy /category/chinese links still work
		var mc categoryNodeDTO
		mcErr := h.db.WithContext(ctx).Raw(`
			SELECT id, parent_id, name, COALESCE(name_bn, '') AS name_bn, slug, COALESCE(icon_url, '') AS icon_url,
			       (SELECT COUNT(*) FROM merchant_categories c2 WHERE c2.parent_id = merchant_categories.id AND c2.is_active = true) AS children_count
			FROM merchant_categories
			WHERE (LOWER(slug) = LOWER(?) OR id::text = ?) AND is_active = true
			LIMIT 1
		`, slug, slug).Scan(&mc).Error
		if mcErr != nil || mc.ID == uuid.Nil {
			response.Error(w, http.StatusNotFound, "Category not found")
			return
		}
		h.serveCuisineFallback(w, r, mc, lat, lng)
		return
	}

	// 2. Build full ancestor breadcrumb path (root -> ... -> current)
	var breadcrumb []categoryNodeDTO
	h.db.WithContext(ctx).Raw(`
		WITH RECURSIVE anc AS (
			SELECT id, parent_id, name, COALESCE(name_bn, '') AS name_bn, slug, COALESCE(icon_url, '') AS icon_url, 0 AS depth
			FROM product_categories WHERE id = ?
			UNION ALL
			SELECT p.id, p.parent_id, p.name, COALESCE(p.name_bn, '') AS name_bn, p.slug, COALESCE(p.icon_url, '') AS icon_url, anc.depth + 1
			FROM product_categories p
			JOIN anc ON anc.parent_id = p.id
			WHERE anc.depth < 8
		)
		SELECT id, parent_id, name, name_bn, slug, icon_url, 0 AS children_count
		FROM anc
		ORDER BY depth DESC
	`, current.ID).Scan(&breadcrumb)

	// 3. Direct child subcategories (for the circular image row)
	var subcategories []categoryNodeDTO
	h.db.WithContext(ctx).Raw(`
		SELECT c.id, c.parent_id, c.name, COALESCE(c.name_bn, '') AS name_bn, c.slug,
		       COALESCE(NULLIF(c.icon_url, ''), (
		           SELECT p.image_urls[1] FROM products p
		           WHERE p.category_id = c.id AND p.is_available = true AND p.deleted_at IS NULL AND array_length(p.image_urls, 1) > 0
		           LIMIT 1
		       ), '') AS icon_url,
		       (SELECT COUNT(*) FROM product_categories c2 WHERE c2.parent_id = c.id AND c2.is_active = true) AS children_count
		FROM product_categories c
		WHERE c.parent_id = ? AND c.is_active = true
		ORDER BY c.sort_order ASC, c.name ASC
	`, current.ID).Scan(&subcategories)

	// 4. Products belonging to this category OR any descendant category (also matching same slug across stores)
	var products []categoryProductDTO
	h.db.WithContext(ctx).Raw(`
		WITH RECURSIVE sub AS (
			SELECT id FROM product_categories WHERE LOWER(slug) = LOWER(?) AND is_active = true
			UNION ALL
			SELECT c.id FROM product_categories c JOIN sub ON c.parent_id = sub.id WHERE c.is_active = true
		)
		SELECT p.id, p.merchant_id, COALESCE(m.business_name, '') AS merchant_name,
		       COALESCE(NULLIF(m.slug, ''), m.id::text) AS merchant_slug,
		       p.name, COALESCE(p.name_bn, '') AS name_bn,
		       COALESCE(NULLIF(p.ai_description, ''), p.description, '') AS description,
		       COALESCE(p.spice_level, '') AS spice_level,
		       COALESCE(array_to_json(p.allergens)::text, '[]') AS allergens_json,
		       COALESCE(p.unit, '') AS unit,
		       p.price, p.compare_at_price,
		       COALESCE(NULLIF(p.currency, ''), NULLIF(ct.currency, ''), 'BDT') AS currency,
		       COALESCE(p.image_urls[1], '') AS image_url,
		       COALESCE(m.rating_avg, 4.5) AS rating_avg,
		       COALESCE(m.prep_time_avg, 25) AS prep_time_avg,
		       CASE WHEN m.location IS NOT NULL THEN
		           ROUND((ST_Distance(m.location::geography, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography) / 1000.0)::numeric, 1)
		       ELSE 1.5 END AS distance_km,
		       COALESCE(m.offers_delivery, true) AS offers_delivery
		FROM products p
		JOIN merchants m ON m.id = p.merchant_id AND m.status = 'active' AND m.deleted_at IS NULL
		LEFT JOIN countries ct ON ct.id = m.country_id
		WHERE p.is_available = true AND p.deleted_at IS NULL AND p.archived_at IS NULL
		  AND p.category_id IN (SELECT id FROM sub)
		ORDER BY p.is_featured DESC, distance_km ASC, p.sort_order ASC
		LIMIT 60
	`, current.Slug, lng, lat).Scan(&products)

	parseAllergens(products)

	// 5. Other products outside this category so browsing seamlessly continues below
	excludeIDs := make([]uuid.UUID, 0, len(products))
	for _, p := range products {
		excludeIDs = append(excludeIDs, p.ID)
	}
	var otherProducts []categoryProductDTO
	otherQuery := `
		SELECT p.id, p.merchant_id, COALESCE(m.business_name, '') AS merchant_name,
		       COALESCE(NULLIF(m.slug, ''), m.id::text) AS merchant_slug,
		       p.name, COALESCE(p.name_bn, '') AS name_bn,
		       COALESCE(NULLIF(p.ai_description, ''), p.description, '') AS description,
		       COALESCE(p.spice_level, '') AS spice_level,
		       COALESCE(array_to_json(p.allergens)::text, '[]') AS allergens_json,
		       COALESCE(p.unit, '') AS unit,
		       p.price, p.compare_at_price,
		       COALESCE(NULLIF(p.currency, ''), NULLIF(ct.currency, ''), 'BDT') AS currency,
		       COALESCE(p.image_urls[1], '') AS image_url,
		       COALESCE(m.rating_avg, 4.5) AS rating_avg,
		       COALESCE(m.prep_time_avg, 25) AS prep_time_avg,
		       CASE WHEN m.location IS NOT NULL THEN
		           ROUND((ST_Distance(m.location::geography, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography) / 1000.0)::numeric, 1)
		       ELSE 1.5 END AS distance_km,
		       COALESCE(m.offers_delivery, true) AS offers_delivery
		FROM products p
		JOIN merchants m ON m.id = p.merchant_id AND m.status = 'active' AND m.deleted_at IS NULL
		LEFT JOIN countries ct ON ct.id = m.country_id
		WHERE p.is_available = true AND p.deleted_at IS NULL AND p.archived_at IS NULL
	`
	if len(excludeIDs) > 0 {
		h.db.WithContext(ctx).Raw(otherQuery+` AND p.id NOT IN ? ORDER BY p.is_featured DESC, distance_km ASC LIMIT 16`, lng, lat, excludeIDs).Scan(&otherProducts)
	} else {
		h.db.WithContext(ctx).Raw(otherQuery+` ORDER BY p.is_featured DESC, distance_km ASC LIMIT 16`, lng, lat).Scan(&otherProducts)
	}
	parseAllergens(otherProducts)

	response.Success(w, http.StatusOK, "Category drill-down retrieved", map[string]any{
		"category":       current,
		"breadcrumb":     breadcrumb,
		"subcategories":  subcategories,
		"products":       products,
		"other_products": otherProducts,
	})
}

func (h *Handler) serveCuisineFallback(w http.ResponseWriter, r *http.Request, mc categoryNodeDTO, lat, lng float64) {
	ctx := r.Context()

	// Build full multi-level ancestor breadcrumb for merchant_categories (Level 1 -> Level 2 -> Level 3)
	var breadcrumb []categoryNodeDTO
	h.db.WithContext(ctx).Raw(`
		WITH RECURSIVE anc AS (
			SELECT id, parent_id, name, COALESCE(name_bn, '') AS name_bn, slug, COALESCE(icon_url, '') AS icon_url, 0 AS depth
			FROM merchant_categories WHERE id = ?
			UNION ALL
			SELECT p.id, p.parent_id, p.name, COALESCE(p.name_bn, '') AS name_bn, p.slug, COALESCE(p.icon_url, '') AS icon_url, anc.depth + 1
			FROM merchant_categories p
			JOIN anc ON anc.parent_id = p.id
			WHERE anc.depth < 8
		)
		SELECT id, parent_id, name, name_bn, slug, icon_url, 0 AS children_count
		FROM anc
		ORDER BY depth DESC
	`, mc.ID).Scan(&breadcrumb)
	if len(breadcrumb) == 0 {
		breadcrumb = []categoryNodeDTO{mc}
	}

	var subcategories []categoryNodeDTO
	h.db.WithContext(ctx).Raw(`
		SELECT id, parent_id, name, COALESCE(name_bn, '') AS name_bn, slug, COALESCE(icon_url, '') AS icon_url,
		       (SELECT COUNT(*) FROM merchant_categories c2 WHERE c2.parent_id = merchant_categories.id AND c2.is_active = true) AS children_count
		FROM merchant_categories
		WHERE parent_id = ? AND is_active = true
		ORDER BY sort_order ASC, name ASC
	`, mc.ID).Scan(&subcategories)

	var products []categoryProductDTO
	h.db.WithContext(ctx).Raw(`
		WITH RECURSIVE sub AS (
			SELECT id, slug, name FROM merchant_categories WHERE id = ? AND is_active = true
			UNION ALL
			SELECT c.id, c.slug, c.name FROM merchant_categories c JOIN sub ON c.parent_id = sub.id WHERE c.is_active = true
		)
		SELECT DISTINCT ON (p.id)
		       p.id, p.merchant_id, COALESCE(m.business_name, '') AS merchant_name,
		       COALESCE(NULLIF(m.slug, ''), m.id::text) AS merchant_slug,
		       p.name, COALESCE(p.name_bn, '') AS name_bn,
		       COALESCE(NULLIF(p.ai_description, ''), p.description, '') AS description,
		       COALESCE(p.spice_level, '') AS spice_level,
		       COALESCE(array_to_json(p.allergens)::text, '[]') AS allergens_json,
		       COALESCE(p.unit, '') AS unit,
		       p.price, p.compare_at_price,
		       COALESCE(NULLIF(p.currency, ''), NULLIF(ct.currency, ''), 'BDT') AS currency,
		       COALESCE(p.image_urls[1], '') AS image_url,
		       COALESCE(m.rating_avg, 4.5) AS rating_avg,
		       COALESCE(m.prep_time_avg, 25) AS prep_time_avg,
		       CASE WHEN m.location IS NOT NULL THEN
		           ROUND((ST_Distance(m.location::geography, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography) / 1000.0)::numeric, 1)
		       ELSE 1.5 END AS distance_km,
		       COALESCE(m.offers_delivery, true) AS offers_delivery
		FROM products p
		JOIN merchants m ON m.id = p.merchant_id AND m.status = 'active' AND m.deleted_at IS NULL
		LEFT JOIN countries ct ON ct.id = m.country_id
		WHERE p.is_available = true AND p.deleted_at IS NULL AND p.archived_at IS NULL
		  AND (
		      EXISTS (SELECT 1 FROM product_cuisines pc WHERE pc.product_id = p.id AND pc.cuisine_id IN (SELECT id FROM sub))
		      OR EXISTS (SELECT 1 FROM merchant_category_map mcm WHERE mcm.merchant_id = m.id AND mcm.category_id IN (SELECT id FROM sub))
		  )
		ORDER BY p.id, distance_km ASC
		LIMIT 60
	`, mc.ID, lng, lat).Scan(&products)
	parseAllergens(products)

	excludeIDs := make([]uuid.UUID, 0, len(products))
	for _, p := range products {
		excludeIDs = append(excludeIDs, p.ID)
	}

	var otherProducts []categoryProductDTO
	otherQuery := `
		SELECT p.id, p.merchant_id, COALESCE(m.business_name, '') AS merchant_name,
		       COALESCE(NULLIF(m.slug, ''), m.id::text) AS merchant_slug,
		       p.name, COALESCE(p.name_bn, '') AS name_bn,
		       COALESCE(NULLIF(p.ai_description, ''), p.description, '') AS description,
		       COALESCE(p.spice_level, '') AS spice_level,
		       COALESCE(array_to_json(p.allergens)::text, '[]') AS allergens_json,
		       COALESCE(p.unit, '') AS unit,
		       p.price, p.compare_at_price,
		       COALESCE(NULLIF(p.currency, ''), NULLIF(ct.currency, ''), 'BDT') AS currency,
		       COALESCE(p.image_urls[1], '') AS image_url,
		       COALESCE(m.rating_avg, 4.5) AS rating_avg,
		       COALESCE(m.prep_time_avg, 25) AS prep_time_avg,
		       CASE WHEN m.location IS NOT NULL THEN
		           ROUND((ST_Distance(m.location::geography, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography) / 1000.0)::numeric, 1)
		       ELSE 1.5 END AS distance_km,
		       COALESCE(m.offers_delivery, true) AS offers_delivery
		FROM products p
		JOIN merchants m ON m.id = p.merchant_id AND m.status = 'active' AND m.deleted_at IS NULL
		LEFT JOIN countries ct ON ct.id = m.country_id
		WHERE p.is_available = true AND p.deleted_at IS NULL AND p.archived_at IS NULL
	`
	if len(excludeIDs) > 0 {
		h.db.WithContext(ctx).Raw(otherQuery+` AND p.id NOT IN ? ORDER BY p.is_featured DESC, distance_km ASC LIMIT 16`, lng, lat, excludeIDs).Scan(&otherProducts)
	} else {
		h.db.WithContext(ctx).Raw(otherQuery+` ORDER BY p.is_featured DESC, distance_km ASC LIMIT 16`, lng, lat).Scan(&otherProducts)
	}
	parseAllergens(otherProducts)

	response.Success(w, http.StatusOK, "Category drill-down retrieved", map[string]any{
		"category":       mc,
		"breadcrumb":     breadcrumb,
		"subcategories":  subcategories,
		"products":       products,
		"other_products": otherProducts,
	})
}

func parseAllergens(items []categoryProductDTO) {
	for i := range items {
		raw := strings.TrimSpace(items[i].AllergensJSON)
		if raw == "" || raw == "[]" || raw == "null" {
			continue
		}
		raw = strings.Trim(raw, "[]")
		for _, part := range strings.Split(raw, ",") {
			clean := strings.Trim(strings.TrimSpace(part), `"`)
			if clean != "" {
				items[i].Allergens = append(items[i].Allergens, clean)
			}
		}
	}
}
