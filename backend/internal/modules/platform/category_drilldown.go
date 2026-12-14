package platform

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

type categoryNodeDTO struct {
	ID              uuid.UUID        `gorm:"column:id" json:"id"`
	ParentID        *uuid.UUID       `gorm:"column:parent_id" json:"parent_id,omitempty"`
	Name            string           `gorm:"column:name" json:"name"`
	NameBn          string           `gorm:"column:name_bn" json:"name_bn,omitempty"`
	Slug            string           `gorm:"column:slug" json:"slug"`
	IconURL         string           `gorm:"column:icon_url" json:"icon_url,omitempty"`
	CoverURL        string           `gorm:"column:cover_url" json:"cover_url,omitempty"`
	Description     string           `gorm:"column:description" json:"description,omitempty"`
	MetaTitle       string           `gorm:"column:meta_title" json:"meta_title,omitempty"`
	MetaDescription string           `gorm:"column:meta_description" json:"meta_description,omitempty"`
	MetaKeywords    models.StringArr `gorm:"column:meta_keywords;type:text[]" json:"meta_keywords,omitempty"`
	ChildrenCount   int              `gorm:"column:children_count" json:"children_count"`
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

// RegisterCategoryDrilldownRoutes mounts the unified multi-level category drill-down and public SEO endpoints.
func (h *Handler) RegisterCategoryDrilldownRoutes(api chi.Router) {
	api.Get("/catalog/category/{slug}", h.GetCategoryDrilldown)
	api.Get("/catalog/seo/{entity}/{slug}", h.GetPublicEntitySEO)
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
		SELECT pc.id, pc.parent_id, pc.name, COALESCE(pc.name_bn, '') AS name_bn, pc.slug,
		       COALESCE(NULLIF(pc.icon_url, ''), mc.icon_url, '') AS icon_url,
		       COALESCE(mc.cover_url, '') AS cover_url,
		       COALESCE(mc.description, '') AS description,
		       COALESCE(NULLIF(pc.meta_title, ''), mc.meta_title, '') AS meta_title,
		       COALESCE(NULLIF(pc.meta_description, ''), mc.meta_description, '') AS meta_description,
		       CASE
		           WHEN cardinality(COALESCE(pc.meta_keywords, '{}'::text[])) > 0 THEN pc.meta_keywords
		           ELSE COALESCE(mc.meta_keywords, '{}'::text[])
		       END AS meta_keywords,
		       (SELECT COUNT(*) FROM product_categories c2 WHERE c2.parent_id = pc.id AND c2.is_active = true) AS children_count
		FROM product_categories pc
		LEFT JOIN merchant_categories mc ON (mc.id = pc.master_category_id OR LOWER(mc.slug) = LOWER(pc.slug))
		WHERE (LOWER(pc.slug) = LOWER(?) OR pc.id::text = ?) AND pc.is_active = true
		ORDER BY pc.sort_order ASC
		LIMIT 1
	`, slug, slug).Scan(&current).Error

	if err != nil || current.ID == uuid.Nil {
		// Check merchant_categories (cuisines & vertical categories)
		var mc categoryNodeDTO
		mcErr := h.db.WithContext(ctx).Raw(`
			SELECT id, parent_id, name, COALESCE(name_bn, '') AS name_bn, slug,
			       COALESCE(icon_url, '') AS icon_url,
			       COALESCE(cover_url, '') AS cover_url,
			       COALESCE(description, '') AS description,
			       COALESCE(meta_title, '') AS meta_title,
			       COALESCE(meta_description, '') AS meta_description,
			       COALESCE(meta_keywords, '{}'::text[]) AS meta_keywords,
			       (SELECT COUNT(*) FROM merchant_categories c2 WHERE c2.parent_id = merchant_categories.id AND c2.is_active = true) AS children_count
			FROM merchant_categories
			WHERE (LOWER(slug) = LOWER(?) OR id::text = ?) AND is_active = true
			LIMIT 1
		`, slug, slug).Scan(&mc).Error
		if mcErr == nil && mc.ID != uuid.Nil {
			h.serveCuisineFallback(w, r, mc, lat, lng)
			return
		}

		// Graceful dynamic fallback: even if slug has no matching category row yet,
		// return 200 with empty category products + all other available products so page is NEVER blank.
		prettyName := humanizeSlug(slug)
		synthetic := categoryNodeDTO{
			ID:   uuid.New(),
			Name: prettyName,
			Slug: slug,
		}
		otherProducts := h.fetchOtherProducts(ctx, lat, lng, nil, 24)
		response.Success(w, http.StatusOK, "Category drill-down retrieved", map[string]any{
			"category":       synthetic,
			"breadcrumb":     []categoryNodeDTO{synthetic},
			"subcategories":  []categoryNodeDTO{},
			"products":       []categoryProductDTO{},
			"other_products": otherProducts,
		})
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

	// 4. Products belonging to this category OR any descendant category (direct or via product_category_links)
	products := []categoryProductDTO{}
	h.db.WithContext(ctx).Raw(`
		WITH RECURSIVE sub AS (
			SELECT id FROM product_categories WHERE LOWER(slug) = LOWER(?) AND is_active = true
			UNION ALL
			SELECT c.id FROM product_categories c JOIN sub ON c.parent_id = sub.id WHERE c.is_active = true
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
		      p.category_id IN (SELECT id FROM sub)
		      OR EXISTS (SELECT 1 FROM product_category_links pcl WHERE pcl.product_id = p.id AND pcl.category_id IN (SELECT id FROM sub))
		  )
		ORDER BY p.id, p.is_featured DESC, distance_km ASC, p.sort_order ASC
		LIMIT 60
	`, current.Slug, lng, lat).Scan(&products)

	parseAllergens(products)

	// 5. Other products outside this category so browsing seamlessly continues below (even when category is empty)
	excludeIDs := make([]uuid.UUID, 0, len(products))
	for _, p := range products {
		excludeIDs = append(excludeIDs, p.ID)
	}
	otherProducts := h.fetchOtherProducts(ctx, lat, lng, excludeIDs, 24)

	if breadcrumb == nil {
		breadcrumb = []categoryNodeDTO{current}
	}
	if subcategories == nil {
		subcategories = []categoryNodeDTO{}
	}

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

	subcategories := []categoryNodeDTO{}
	h.db.WithContext(ctx).Raw(`
		SELECT id, parent_id, name, COALESCE(name_bn, '') AS name_bn, slug, COALESCE(icon_url, '') AS icon_url,
		       (SELECT COUNT(*) FROM merchant_categories c2 WHERE c2.parent_id = merchant_categories.id AND c2.is_active = true) AS children_count
		FROM merchant_categories
		WHERE parent_id = ? AND is_active = true
		ORDER BY sort_order ASC, name ASC
	`, mc.ID).Scan(&subcategories)

	products := []categoryProductDTO{}
	h.db.WithContext(ctx).Raw(`
		WITH RECURSIVE sub AS (
			SELECT id FROM merchant_categories WHERE id = ? AND is_active = true
			UNION ALL
			SELECT c.id FROM merchant_categories c JOIN sub ON c.parent_id = sub.id WHERE c.is_active = true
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
	otherProducts := h.fetchOtherProducts(ctx, lat, lng, excludeIDs, 24)

	response.Success(w, http.StatusOK, "Category drill-down retrieved", map[string]any{
		"category":       mc,
		"breadcrumb":     breadcrumb,
		"subcategories":  subcategories,
		"products":       products,
		"other_products": otherProducts,
	})
}

func (h *Handler) fetchOtherProducts(ctx context.Context, lat, lng float64, excludeIDs []uuid.UUID, limit int) []categoryProductDTO {
	if limit <= 0 {
		limit = 24
	}
	out := []categoryProductDTO{}
	baseSQL := `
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
		h.db.WithContext(ctx).Raw(baseSQL+` AND p.id NOT IN ? ORDER BY p.is_featured DESC, distance_km ASC LIMIT ?`, lng, lat, excludeIDs, limit).Scan(&out)
	} else {
		h.db.WithContext(ctx).Raw(baseSQL+` ORDER BY p.is_featured DESC, distance_km ASC LIMIT ?`, lng, lat, limit).Scan(&out)
	}
	parseAllergens(out)
	return out
}

func humanizeSlug(slug string) string {
	parts := strings.FieldsFunc(slug, func(r rune) bool { return r == '-' || r == '_' })
	for i, p := range parts {
		if len(p) > 0 {
			parts[i] = strings.ToUpper(p[:1]) + p[1:]
		}
	}
	if len(parts) == 0 {
		return slug
	}
	return strings.Join(parts, " ")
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

type publicEntitySEODTO struct {
	Slug            string           `gorm:"column:slug" json:"slug"`
	Name            string           `gorm:"column:name" json:"name,omitempty"`
	Description     string           `gorm:"column:description" json:"description,omitempty"`
	ImageURL        string           `gorm:"column:image_url" json:"image_url,omitempty"`
	MetaTitle       string           `gorm:"column:meta_title" json:"meta_title,omitempty"`
	MetaDescription string           `gorm:"column:meta_description" json:"meta_description,omitempty"`
	MetaKeywords    models.StringArr `gorm:"column:meta_keywords;type:text[]" json:"meta_keywords"`
}

func expandVerticalSlugCandidates(slug string) []string {
	s := strings.ToLower(strings.TrimSpace(slug))
	norm := strings.ReplaceAll(s, "-", "_")
	switch norm {
	case "food", "food_delivery", "restaurant", "restaurants":
		return []string{s, "food", "food_delivery", "restaurant"}
	case "grocery", "grocery_mart", "turbo_mart", "mart":
		return []string{s, "grocery", "grocery_mart", "turbo_mart", "turbo-mart", "convenience"}
	case "pharmacy", "pharmacy_health", "medicine":
		return []string{s, "pharmacy", "pharmacy_health", "medicine"}
	case "retail", "retail_shopping", "shopping":
		return []string{s, "retail", "retail_shopping", "shopping"}
	default:
		if norm != s {
			return []string{s, norm}
		}
		return []string{s}
	}
}

func (h *Handler) GetPublicEntitySEO(w http.ResponseWriter, r *http.Request) {
	entity := strings.ToLower(strings.TrimSpace(chi.URLParam(r, "entity")))
	slug := strings.TrimSpace(chi.URLParam(r, "slug"))
	if entity == "" || slug == "" {
		response.Error(w, http.StatusBadRequest, "entity and slug are required")
		return
	}

	ctx := r.Context()
	var out publicEntitySEODTO

	switch entity {
	case "vertical", "service":
		candidates := expandVerticalSlugCandidates(slug)
		// Prefer exact/configured verticals or services row that has SEO metadata, falling back to any active match.
		_ = h.db.WithContext(ctx).Raw(`
			SELECT slug, name, '' AS description, '' AS image_url,
			       COALESCE(meta_title, '') AS meta_title,
			       COALESCE(meta_description, '') AS meta_description,
			       COALESCE(meta_keywords, '{}'::text[]) AS meta_keywords
			FROM (
				SELECT slug, name, meta_title, meta_description, meta_keywords,
				       CASE WHEN COALESCE(meta_title, '') <> '' OR COALESCE(meta_description, '') <> '' OR cardinality(COALESCE(meta_keywords, '{}'::text[])) > 0 THEN 0 ELSE 1 END AS seo_rank,
				       0 AS src_rank
				FROM verticals
				WHERE LOWER(slug) IN ? AND is_active = true AND deleted_at IS NULL
				UNION ALL
				SELECT slug, name, meta_title, meta_description, meta_keywords,
				       CASE WHEN COALESCE(meta_title, '') <> '' OR COALESCE(meta_description, '') <> '' OR cardinality(COALESCE(meta_keywords, '{}'::text[])) > 0 THEN 0 ELSE 1 END AS seo_rank,
				       1 AS src_rank
				FROM services
				WHERE LOWER(slug) IN ? AND is_active = true AND deleted_at IS NULL
			) combined
			ORDER BY seo_rank ASC, src_rank ASC
			LIMIT 1
		`, candidates, candidates).Scan(&out).Error

		var svcCard struct {
			Subtitle string `gorm:"column:subtitle"`
			ImageURL string `gorm:"column:image_url"`
		}
		_ = h.db.WithContext(ctx).Raw(`
			SELECT COALESCE(subtitle, '') AS subtitle, COALESCE(image_url, '') AS image_url
			FROM service_items
			WHERE LOWER(slug) IN ? AND is_active = true
			LIMIT 1
		`, candidates).Scan(&svcCard).Error
		if out.ImageURL == "" && svcCard.ImageURL != "" {
			out.ImageURL = svcCard.ImageURL
		}
		if out.Description == "" && svcCard.Subtitle != "" {
			out.Description = svcCard.Subtitle
		}

	case "brand":
		_ = h.db.WithContext(ctx).Raw(`
			SELECT slug, name, '' AS description,
			       COALESCE(logo_url, '') AS image_url,
			       COALESCE(meta_title, '') AS meta_title,
			       COALESCE(meta_description, '') AS meta_description,
			       COALESCE(meta_keywords, '{}'::text[]) AS meta_keywords
			FROM brands
			WHERE LOWER(slug) = LOWER(?) AND is_active = true AND COALESCE(status, 'active') = 'active'
			LIMIT 1
		`, slug).Scan(&out).Error

	case "category", "cuisine":
		_ = h.db.WithContext(ctx).Raw(`
			SELECT slug, name,
			       COALESCE(description, '') AS description,
			       COALESCE(NULLIF(cover_url, ''), icon_url, '') AS image_url,
			       COALESCE(meta_title, '') AS meta_title,
			       COALESCE(meta_description, '') AS meta_description,
			       COALESCE(meta_keywords, '{}'::text[]) AS meta_keywords
			FROM merchant_categories
			WHERE (LOWER(slug) = LOWER(?) OR id::text = ?) AND COALESCE(is_active, true) = true
			LIMIT 1
		`, slug, slug).Scan(&out).Error
		if out.Slug == "" {
			_ = h.db.WithContext(ctx).Raw(`
				SELECT COALESCE(slug, '') AS slug, name, '' AS description,
				       COALESCE(icon_url, '') AS image_url,
				       COALESCE(meta_title, '') AS meta_title,
				       COALESCE(meta_description, '') AS meta_description,
				       COALESCE(meta_keywords, '{}'::text[]) AS meta_keywords
				FROM product_categories
				WHERE (LOWER(slug) = LOWER(?) OR id::text = ?) AND is_active = true
				LIMIT 1
			`, slug, slug).Scan(&out).Error
		}
	default:
		response.Error(w, http.StatusBadRequest, "Unsupported SEO entity")
		return
	}

	if out.MetaKeywords == nil {
		out.MetaKeywords = models.StringArr{}
	}
	if out.Slug == "" {
		out.Slug = slug
	}
	response.Success(w, http.StatusOK, "SEO metadata retrieved", out)
}
