package restaurant

import (
	"sync"
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/shared/catalogcfg"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/kazi/delivery-platform/internal/shared/validator"
	"gorm.io/gorm"
)

// RequiresCuisines reports whether any of the given services belongs to the
// "food_delivery" vertical — the only vertical where cuisine_ids/cuisines/
// spice_level are meaningful. Callers (merchant signup, admin store creation)
// should require cuisine_ids when this is true, and reject or silently drop
// it otherwise, so a Grocery/Pharmacy/Retail store is never asked for or
// shown a cuisine picker.
func RequiresCuisines(ctx context.Context, db *gorm.DB, serviceIDs []uuid.UUID) bool {
	if db == nil || len(serviceIDs) == 0 {
		return false
	}
	var count int64
	_ = db.WithContext(ctx).Table("services s").
		Joins("JOIN verticals v ON v.id = s.vertical_id").
		Where("s.id IN ? AND v.slug = ?", serviceIDs, "food_delivery").
		Count(&count).Error
	return count > 0
}

// EnsureCatalogTreeAndCuisineSchema guarantees runtime columns and tables from
// migrations 000115 and 000116 exist even if SQL migrations have not been run manually.

var catalogCuisineSchemaOnce sync.Once

func EnsureCatalogTreeAndCuisineSchema(db *gorm.DB) {
	if db == nil {
		return
	}
		catalogCuisineSchemaOnce.Do(func() {
stmts := []string{
		`ALTER TABLE product_categories
			ADD COLUMN IF NOT EXISTS parent_id UUID REFERENCES product_categories(id),
			ADD COLUMN IF NOT EXISTS icon_url  VARCHAR(500),
			ADD COLUMN IF NOT EXISTS slug      VARCHAR(100),
			ADD COLUMN IF NOT EXISTS translations JSONB NOT NULL DEFAULT '{}'::jsonb`,
		`CREATE INDEX IF NOT EXISTS idx_product_categories_parent_id ON product_categories(parent_id) WHERE parent_id IS NOT NULL`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_product_categories_merchant_slug ON product_categories(merchant_id, slug) WHERE slug IS NOT NULL`,
		`UPDATE product_categories
			SET slug = LOWER(TRIM(BOTH '-' FROM REGEXP_REPLACE(REGEXP_REPLACE(LOWER(TRIM(name)), '[^a-z0-9]+', '-', 'g'), '-+', '-', 'g')))
			WHERE slug IS NULL`,
		`ALTER TABLE merchant_categories
			ADD COLUMN IF NOT EXISTS cover_url      VARCHAR(500),
			ADD COLUMN IF NOT EXISTS description    TEXT,
			ADD COLUMN IF NOT EXISTS description_bn TEXT,
			ADD COLUMN IF NOT EXISTS color_hex      VARCHAR(7),
			ADD COLUMN IF NOT EXISTS is_featured    BOOLEAN NOT NULL DEFAULT false,
			ADD COLUMN IF NOT EXISTS translations   JSONB NOT NULL DEFAULT '{}'::jsonb`,
		`CREATE INDEX IF NOT EXISTS idx_mc_featured ON merchant_categories (is_featured) WHERE is_featured = true`,
		`CREATE TABLE IF NOT EXISTS product_cuisines (
			product_id UUID NOT NULL REFERENCES products(id) ON DELETE CASCADE,
			cuisine_id UUID NOT NULL REFERENCES merchant_categories(id) ON DELETE CASCADE,
			PRIMARY KEY (product_id, cuisine_id)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_product_cuisines_cuisine ON product_cuisines (cuisine_id)`,
		`CREATE INDEX IF NOT EXISTS idx_product_cuisines_product ON product_cuisines (product_id)`,
		`CREATE TABLE IF NOT EXISTS product_category_links (
			product_id  UUID NOT NULL REFERENCES products(id) ON DELETE CASCADE,
			category_id UUID NOT NULL REFERENCES product_categories(id) ON DELETE CASCADE,
			is_primary  BOOLEAN NOT NULL DEFAULT false,
			PRIMARY KEY (product_id, category_id)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_pcl_category ON product_category_links (category_id)`,
		`CREATE INDEX IF NOT EXISTS idx_pcl_product  ON product_category_links (product_id)`,
		`INSERT INTO product_category_links (product_id, category_id, is_primary)
			SELECT id, category_id, true FROM products WHERE category_id IS NOT NULL ON CONFLICT DO NOTHING`,
		`CREATE TABLE IF NOT EXISTS cuisine_category_suggestions (
			cuisine_id       UUID NOT NULL REFERENCES merchant_categories(id) ON DELETE CASCADE,
			category_name    VARCHAR(100) NOT NULL,
			category_name_bn VARCHAR(100),
			sort_order       INT NOT NULL DEFAULT 0,
			PRIMARY KEY (cuisine_id, category_name)
		)`,
		`ALTER TABLE merchant_categories ADD COLUMN IF NOT EXISTS taxonomy_type VARCHAR(20) NOT NULL DEFAULT 'category'`,
		`INSERT INTO merchant_categories (name, name_bn, slug, color_hex, sort_order, is_active, is_featured, vertical, taxonomy_type) VALUES
			('Bangladeshi','','bangladeshi','#2E7D32',1,true,true,'food','cuisine'),
			('Mughlai','','mughlai','#6A1B9A',2,true,true,'food','cuisine'),
			('Chinese','','chinese','#E53935',3,true,true,'food','cuisine'),
			('Indian','','indian','#FF6F00',4,true,true,'food','cuisine'),
			('Fast Food','','fast-food','#FDD835',5,true,true,'food','cuisine'),
			('Thai','','thai','#00897B',6,true,true,'food','cuisine'),
			('Italian','','italian','#43A047',7,true,true,'food','cuisine'),
			('Japanese','','japanese','#EC407A',8,true,false,'food','cuisine'),
			('Korean','','korean','#5C6BC0',9,true,false,'food','cuisine'),
			('Turkish','','turkish','#8D6E63',10,true,false,'food','cuisine'),
			('Arabic','','arabic','#FFB300',11,true,false,'food','cuisine'),
			('Mexican','','mexican','#EF6C00',12,true,false,'food','cuisine'),
			('Indo-Chinese','','indo-chinese','#D84315',13,true,false,'food','cuisine'),
			('Continental','','continental','#1565C0',14,true,false,'food','cuisine'),
			('BBQ & Grill','','bbq-and-grill','#BF360C',15,true,true,'food','cuisine'),
			('Street Food','','street-food','#FF7043',16,true,false,'food','cuisine')
		ON CONFLICT (slug) DO UPDATE SET
			name_bn = COALESCE(NULLIF(merchant_categories.name_bn, ''), EXCLUDED.name_bn),
			color_hex = COALESCE(NULLIF(merchant_categories.color_hex, ''), EXCLUDED.color_hex),
			is_featured = merchant_categories.is_featured OR EXCLUDED.is_featured,
			taxonomy_type = 'cuisine'`,
		`INSERT INTO merchant_categories (name, name_bn, slug, color_hex, sort_order, is_active, is_featured, vertical, taxonomy_type) VALUES
			('Seafood','','seafood','#0097A7',16,true,false,'food','category'),
			('Dessert & Bakery','','dessert-bakery','#F48FB1',17,true,false,'food','category'),
			('Healthy & Diet','','healthy-diet','#66BB6A',18,true,false,'food','category'),
			('Beverages','','beverages','#42A5F5',19,true,false,'food','category')
		ON CONFLICT (slug) DO UPDATE SET
			name_bn = COALESCE(NULLIF(merchant_categories.name_bn, ''), EXCLUDED.name_bn),
			color_hex = COALESCE(NULLIF(merchant_categories.color_hex, ''), EXCLUDED.color_hex),
			taxonomy_type = 'category'`,
	}
	for _, s := range stmts {
		_ = db.Exec(s).Error
	}

	})
}


// ── DTOs ──────────────────────────────────────────────────────────────────────

type CuisineSuggestionDTO struct {
	CategoryName   string `json:"category_name"`
	CategoryNameBn string `json:"category_name_bn"`
	SortOrder      int    `json:"sort_order"`
}

type PublicCuisineDTO struct {
	ID                  uuid.UUID              `json:"id"`
	ParentID            *uuid.UUID             `json:"parent_id,omitempty"`
	Name                string                 `json:"name"`
	NameBn              string                 `json:"name_bn"`
	Slug                string                 `json:"slug"`
	IconURL             string                 `json:"icon_url"`
	CoverURL            string                 `json:"cover_url"`
	Description         string                 `json:"description"`
	DescriptionBn       string                 `json:"description_bn"`
	ColorHex            string                 `json:"color_hex"`
	SortOrder           int                    `json:"sort_order"`
	IsFeatured          bool                   `json:"is_featured"`
	MerchantCount       int64                  `json:"merchant_count"`
	Vertical            string                 `json:"vertical,omitempty"`
	ChildrenCount       int64                  `json:"children_count"`
	Translations        json.RawMessage        `json:"translations,omitempty"`
	MetaTitle           string                 `gorm:"column:meta_title" json:"meta_title,omitempty"`
	MetaDescription     string                 `gorm:"column:meta_description" json:"meta_description,omitempty"`
	MetaKeywords        models.StringArr       `gorm:"column:meta_keywords;type:text[]" json:"meta_keywords,omitempty"`
	SuggestedCategories []CuisineSuggestionDTO `gorm:"-" json:"suggested_categories,omitempty"`
	Children            []PublicCuisineDTO     `gorm:"-" json:"children,omitempty"`
}

type UpdateMyCuisinesRequest struct {
	CuisineIDs []uuid.UUID `json:"cuisine_ids" validate:"required,min=1,max=10"`
}

type UpdateProductCuisinesRequest struct {
	CuisineIDs []uuid.UUID `json:"cuisine_ids" validate:"max=5"`
}

type UpdateProductCategoriesRequest struct {
	CategoryIDs []uuid.UUID `json:"category_ids" validate:"required,min=1"`
	PrimaryID   *uuid.UUID  `json:"primary_id,omitempty"`
}

type CategoryFilterOptionDTO struct {
	ID        uuid.UUID  `json:"id"`
	ParentID  *uuid.UUID `json:"parent_id,omitempty"`
	Name      string     `json:"name"`
	NameBn    string     `json:"name_bn"`
	Slug         string          `json:"slug"`
	DishCount    int64           `json:"dish_count"`
	Translations json.RawMessage `json:"translations,omitempty"`
}

type CuisineBreadcrumbDTO struct {
	ID     uuid.UUID `json:"id"`
	Name   string    `json:"name"`
	NameBn string    `json:"name_bn"`
	Slug   string    `json:"slug"`
}

type CuisineDishPreviewDTO struct {
	ID              uuid.UUID `json:"id"`
	MerchantID      uuid.UUID `json:"merchant_id"`
	MerchantName    string    `json:"merchant_name"`
	MerchantSlug    string    `json:"merchant_slug"`
	Name            string    `json:"name"`
	NameBn          string    `json:"name_bn"`
	Description     string    `json:"description"`
	Price           int64     `json:"price"`
	CompareAtPrice  *int64    `json:"compare_at_price,omitempty"`
	Currency        string    `json:"currency"`
	CountryOfOrigin *string   `json:"country_of_origin,omitempty"`
	ImageURL        string    `json:"image_url"`
	RatingAvg       float64   `json:"rating_avg"`
	RatingCount     int       `json:"rating_count"`
	PrepTimeAvg     int             `json:"prep_time_avg"`
	DistanceKm      *float64        `json:"distance_km,omitempty"`
	Translations    json.RawMessage `json:"translations,omitempty"`
}

// ── Public Handlers ───────────────────────────────────────────────────────────

func (h *RestaurantHandler) GetCuisinesEnhanced(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	db := h.service.GetDB()
	nestedEnabled := catalogcfg.IsNestedCuisinesEnabled(ctx, db)

	// ?vertical=food|grocery_mart|... (default food)  ?parent=<slug> returns that node's children
	// ?tree=1 returns the whole vertical as a nested tree; default returns the top level only.
	q := r.URL.Query()
	vertical := strings.TrimSpace(q.Get("vertical"))
	if vertical == "" {
		vertical = "food"
	}
	parentSlug := strings.TrimSpace(q.Get("parent"))
	wantTree := q.Get("tree") == "1"

	if !nestedEnabled && parentSlug != "" {
		response.Success(w, http.StatusOK, "Cuisines retrieved", []PublicCuisineDTO{})
		return
	}

	// Scope by country: a global cuisine (country_id IS NULL, e.g. "Pizza")
	// is visible everywhere; a country-specific one only in its own market —
	// see merchant_categories.country_id, migration 000140.
	geoCountryID := uuid.Nil
	if gc := middleware.GetGeoContext(r); gc != nil {
		geoCountryID = gc.CountryID
	}
	if cidRaw := strings.TrimSpace(q.Get("country_id")); cidRaw != "" {
		if parsed, parseErr := uuid.Parse(cidRaw); parseErr == nil {
			geoCountryID = parsed
		}
	} else if strings.EqualFold(strings.TrimSpace(q.Get("scope")), "merchant") {
		if mid, mErr := h.getMerchantIDForUser(r); mErr == nil && mid != uuid.Nil {
			if mcid := getMerchantCountryID(ctx, db, mid); mcid != uuid.Nil {
				geoCountryID = mcid
			}
		}
	}
	where := "COALESCE(mc.is_active, true) = true AND COALESCE(mc.taxonomy_type, 'category') = 'cuisine' AND mc.vertical = ? AND (mc.country_id IS NULL OR ?::uuid IS NULL OR mc.country_id = ?)"
	args := []interface{}{vertical, nullableUUID(geoCountryID), nullableUUID(geoCountryID)}
	childrenCountSQL := `0::bigint AS children_count,`
	if nestedEnabled {
		childrenCountSQL = `(SELECT COUNT(*) FROM merchant_categories ch
			   WHERE ch.parent_id = mc.id AND COALESCE(ch.is_active, true) = true) AS children_count,`
		switch {
		case parentSlug != "":
			where += " AND mc.parent_id = (SELECT id FROM merchant_categories WHERE slug = ? LIMIT 1)"
			args = append(args, parentSlug)
		case !wantTree:
			where += " AND mc.parent_id IS NULL"
		}
	} else {
		where += " AND mc.parent_id IS NULL"
	}

	var items []PublicCuisineDTO
	err := db.WithContext(ctx).Raw(`
		SELECT
			mc.id,
			mc.parent_id,
			mc.name,
			COALESCE(mc.name_bn, '') AS name_bn,
			mc.slug,
			COALESCE(mc.icon_url, '') AS icon_url,
			COALESCE(mc.cover_url, '') AS cover_url,
			COALESCE(mc.description, '') AS description,
			COALESCE(mc.description_bn, '') AS description_bn,
			COALESCE(mc.color_hex, '') AS color_hex,
			COALESCE(mc.sort_order, 0) AS sort_order,
			COALESCE(mc.is_featured, false) AS is_featured,
			mc.vertical,
			COALESCE(mc.translations, '{}'::jsonb) AS translations,
			`+childrenCountSQL+`
			COALESCE(cnt.merchant_count, 0) AS merchant_count
		FROM merchant_categories mc
		LEFT JOIN (
			SELECT mcm.category_id, COUNT(DISTINCT m.id) AS merchant_count
			FROM merchant_category_map mcm
			JOIN merchants m ON m.id = mcm.merchant_id
				AND m.deleted_at IS NULL
				AND m.status = 'active'
			GROUP BY mcm.category_id
		) cnt ON cnt.category_id = mc.id
		WHERE `+where+`
		ORDER BY COALESCE(mc.is_featured, false) DESC, mc.sort_order ASC, mc.name ASC
	`, args...).Scan(&items).Error
	if err != nil {
		restoFixFail(w, "GetCuisinesEnhanced", err, http.StatusInternalServerError)
		return
	}
	if items == nil {
		items = []PublicCuisineDTO{}
	}

	type sugRow struct {
		CuisineID      uuid.UUID `gorm:"column:cuisine_id"`
		CategoryName   string    `gorm:"column:category_name"`
		CategoryNameBn string    `gorm:"column:category_name_bn"`
		SortOrder      int       `gorm:"column:sort_order"`
	}
	var sugs []sugRow
	if err := db.WithContext(ctx).Raw(`
		SELECT cuisine_id, category_name, COALESCE(category_name_bn, '') AS category_name_bn, sort_order
		FROM cuisine_category_suggestions
		ORDER BY sort_order ASC, category_name ASC
	`).Scan(&sugs).Error; err == nil && len(sugs) > 0 {
		sugMap := make(map[uuid.UUID][]CuisineSuggestionDTO)
		for _, s := range sugs {
			sugMap[s.CuisineID] = append(sugMap[s.CuisineID], CuisineSuggestionDTO{
				CategoryName:   s.CategoryName,
				CategoryNameBn: s.CategoryNameBn,
				SortOrder:      s.SortOrder,
			})
		}
		for i := range items {
			if list, ok := sugMap[items[i].ID]; ok {
				items[i].SuggestedCategories = list
			}
		}
	}

	if wantTree && nestedEnabled {
		items = nestCuisines(items)
	}
	response.Success(w, http.StatusOK, "Cuisines retrieved", items)
}

// nestCuisines turns the flat list into a tree (unlimited depth). Items whose parent is not in the
// list (e.g. inactive parent) are dropped, so an inactive node hides its whole subtree.
func nestCuisines(flat []PublicCuisineDTO) []PublicCuisineDTO {
	byParent := map[uuid.UUID][]PublicCuisineDTO{}
	var roots []PublicCuisineDTO
	ids := make(map[uuid.UUID]bool, len(flat))
	for _, it := range flat {
		ids[it.ID] = true
	}
	for _, it := range flat {
		if it.ParentID == nil {
			roots = append(roots, it)
		} else if ids[*it.ParentID] {
			byParent[*it.ParentID] = append(byParent[*it.ParentID], it)
		}
	}
	var attach func(n PublicCuisineDTO, depth int) PublicCuisineDTO
	attach = func(n PublicCuisineDTO, depth int) PublicCuisineDTO {
		if depth > 12 { // cycle / runaway guard
			return n
		}
		for _, c := range byParent[n.ID] {
			n.Children = append(n.Children, attach(c, depth+1))
		}
		return n
	}
	out := make([]PublicCuisineDTO, 0, len(roots))
	for _, r := range roots {
		out = append(out, attach(r, 0))
	}
	return out
}

func (h *RestaurantHandler) GetCuisineDetail(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimSpace(chi.URLParam(r, "slug"))
	if slug == "" {
		response.Error(w, http.StatusBadRequest, "Cuisine slug is required")
		return
	}
	ctx := r.Context()
	db := h.service.GetDB()

	var cuisine PublicCuisineDTO
	res := db.WithContext(ctx).Raw(`
		SELECT
			mc.id,
			mc.parent_id,
			mc.name,
			COALESCE(mc.name_bn, '') AS name_bn,
			mc.slug,
			COALESCE(mc.icon_url, '') AS icon_url,
			COALESCE(mc.cover_url, '') AS cover_url,
			COALESCE(mc.description, '') AS description,
			COALESCE(mc.description_bn, '') AS description_bn,
			COALESCE(mc.color_hex, '') AS color_hex,
			COALESCE(mc.sort_order, 0) AS sort_order,
			COALESCE(mc.is_featured, false) AS is_featured,
			COALESCE(mc.translations, '{}'::jsonb) AS translations,
			COALESCE(mc.meta_title, '') AS meta_title,
			COALESCE(mc.meta_description, '') AS meta_description,
			COALESCE(mc.meta_keywords, '{}'::text[]) AS meta_keywords,
			COALESCE(cnt.merchant_count, 0) AS merchant_count
		FROM merchant_categories mc
		LEFT JOIN (
			SELECT mcm.category_id, COUNT(DISTINCT m.id) AS merchant_count
			FROM merchant_category_map mcm
			JOIN merchants m ON m.id = mcm.merchant_id AND m.deleted_at IS NULL AND m.status = 'active'
			GROUP BY mcm.category_id
		) cnt ON cnt.category_id = mc.id
		WHERE mc.slug = ? AND COALESCE(mc.is_active, true) = true AND COALESCE(mc.taxonomy_type, 'category') = 'cuisine'
		LIMIT 1
	`, slug).Scan(&cuisine)
	if res.Error != nil || res.RowsAffected == 0 || cuisine.ID == uuid.Nil {
		response.Error(w, http.StatusNotFound, "Cuisine not found")
		return
	}

	nestedEnabled := catalogcfg.IsNestedCuisinesEnabled(ctx, db)
	if !nestedEnabled && cuisine.ParentID != nil {
		response.Error(w, http.StatusNotFound, "Cuisine not found")
		return
	}

	// 1. Recursive breadcrumb chain (root -> ... -> current cuisine, max depth 10)
	var ancestors []CuisineBreadcrumbDTO
	if nestedEnabled {
		_ = db.WithContext(ctx).Raw(`
			WITH RECURSIVE anc AS (
				SELECT id, parent_id, name, COALESCE(name_bn, '') AS name_bn, slug, 0 AS depth
				FROM merchant_categories
				WHERE id = ?
				UNION ALL
				SELECT p.id, p.parent_id, p.name, COALESCE(p.name_bn, '') AS name_bn, p.slug, anc.depth + 1
				FROM merchant_categories p
				JOIN anc ON p.id = anc.parent_id
				WHERE anc.depth < 10
			)
			SELECT id, name, name_bn, slug FROM anc ORDER BY depth DESC
		`, cuisine.ID).Scan(&ancestors).Error
	}
	if len(ancestors) == 0 {
		ancestors = []CuisineBreadcrumbDTO{{
			ID:     cuisine.ID,
			Name:   cuisine.Name,
			NameBn: cuisine.NameBn,
			Slug:   cuisine.Slug,
		}}
	}

	// 2. Direct child sub-cuisines for circular icon row
	children := []PublicCuisineDTO{}
	if nestedEnabled {
		_ = db.WithContext(ctx).Raw(`
			SELECT
				mc.id,
				mc.parent_id,
				mc.name,
				COALESCE(mc.name_bn, '') AS name_bn,
				mc.slug,
				COALESCE(mc.icon_url, '') AS icon_url,
				COALESCE(mc.cover_url, '') AS cover_url,
				COALESCE(mc.description, '') AS description,
				COALESCE(mc.description_bn, '') AS description_bn,
				COALESCE(mc.color_hex, '') AS color_hex,
				COALESCE(mc.sort_order, 0) AS sort_order,
				COALESCE(mc.is_featured, false) AS is_featured,
				COALESCE(mc.translations, '{}'::jsonb) AS translations,
				COALESCE(ch.children_count, 0) AS children_count
			FROM merchant_categories mc
			LEFT JOIN (
				SELECT parent_id, COUNT(*) AS children_count
				FROM merchant_categories
				WHERE COALESCE(is_active, true) = true AND parent_id IS NOT NULL
				GROUP BY parent_id
			) ch ON ch.parent_id = mc.id
			WHERE mc.parent_id = ? AND COALESCE(mc.is_active, true) = true
			ORDER BY mc.sort_order ASC, mc.name ASC
		`, cuisine.ID).Scan(&children).Error
		if children == nil {
			children = []PublicCuisineDTO{}
		}
	}

	restaurants, err := h.service.GetMerchantsByCategory(ctx, cuisine.ID, 30, 0)
	if err != nil {
		restaurants = []models.Merchant{}
	}

	lat, _ := strconv.ParseFloat(r.URL.Query().Get("lat"), 64)
	lng, _ := strconv.ParseFloat(r.URL.Query().Get("lng"), 64)
	hasCoords := lat != 0 && lng != 0

	// 3. Products belonging to this cuisine OR any descendant sub-cuisine
	var dishes []CuisineDishPreviewDTO
	distSelect := "NULL::double precision AS distance_km"
	dishArgs := []interface{}{cuisine.ID}
	if hasCoords {
		distSelect = "CASE WHEN m.location IS NOT NULL THEN ROUND((ST_Distance(m.location::geography, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography) / 1000.0)::numeric, 1)::double precision ELSE NULL END AS distance_km"
		dishArgs = append(dishArgs, lng, lat)
	}
	_ = db.WithContext(ctx).Raw(`
		WITH RECURSIVE sub AS (
			SELECT id FROM merchant_categories WHERE id = ?
			UNION ALL
			SELECT mc.id FROM merchant_categories mc JOIN sub ON mc.parent_id = sub.id
		)
		SELECT DISTINCT ON (p.id)
			p.id,
			p.merchant_id,
			m.business_name AS merchant_name,
			COALESCE(m.slug, '') AS merchant_slug,
			p.name,
			COALESCE(p.name_bn, '') AS name_bn,
			COALESCE(p.description, '') AS description,
			p.price,
			p.compare_at_price,
			COALESCE(NULLIF(co.currency, ''), NULLIF(p.currency, ''), 'BDT') AS currency,
			p.country_of_origin,
			COALESCE(p.image_urls[1], '') AS image_url,
			COALESCE(m.rating_avg, 0) AS rating_avg,
			COALESCE(m.rating_count, 0) AS rating_count,
			COALESCE(NULLIF(m.prep_time_avg, 0), 25) AS prep_time_avg,
			COALESCE(p.translations, '{}'::jsonb) AS translations,
			`+distSelect+`
		FROM products p
		JOIN merchants m ON m.id = p.merchant_id AND m.deleted_at IS NULL AND m.status = 'active'
		LEFT JOIN countries co ON co.id = m.country_id
		LEFT JOIN product_cuisines pc ON pc.product_id = p.id
		LEFT JOIN merchant_category_map mcm ON mcm.merchant_id = m.id
		WHERE p.deleted_at IS NULL AND p.is_available = true
			AND (pc.cuisine_id IN (SELECT id FROM sub) OR mcm.category_id IN (SELECT id FROM sub))
		ORDER BY p.id, p.is_featured DESC, p.sort_order ASC
		LIMIT 60
	`, dishArgs...).Scan(&dishes).Error
	if dishes == nil {
		dishes = []CuisineDishPreviewDTO{}
	}

	var categories []CategoryFilterOptionDTO
	_ = db.WithContext(ctx).Raw(`
		WITH RECURSIVE sub AS (
			SELECT id FROM merchant_categories WHERE id = ?
			UNION ALL
			SELECT mc.id FROM merchant_categories mc JOIN sub ON mc.parent_id = sub.id
		)
		SELECT
			cat.id,
			cat.parent_id,
			cat.name,
			COALESCE(cat.name_bn, '') AS name_bn,
			COALESCE(cat.slug, '') AS slug,
			COALESCE(cat.translations, '{}'::jsonb) AS translations,
			COUNT(DISTINCT p.id) AS dish_count
		FROM product_categories cat
		JOIN product_category_links pcl ON pcl.category_id = cat.id
		JOIN products p ON p.id = pcl.product_id AND p.deleted_at IS NULL AND p.is_available = true
		JOIN merchants m ON m.id = cat.merchant_id AND m.deleted_at IS NULL AND m.status = 'active'
		LEFT JOIN product_cuisines pc ON pc.product_id = p.id
		LEFT JOIN merchant_category_map mcm ON mcm.merchant_id = m.id
		WHERE COALESCE(cat.is_active, true) = true
			AND (pc.cuisine_id IN (SELECT id FROM sub) OR mcm.category_id IN (SELECT id FROM sub))
		GROUP BY cat.id, cat.parent_id, cat.name, cat.name_bn, cat.slug, cat.translations
		ORDER BY dish_count DESC, cat.name ASC
		LIMIT 30
	`, cuisine.ID).Scan(&categories).Error
	if categories == nil {
		categories = []CategoryFilterOptionDTO{}
	}

	w.Header().Set("Cache-Control", "no-cache")
	response.Success(w, http.StatusOK, "Cuisine details retrieved", map[string]interface{}{
		"cuisine":     cuisine,
		"ancestors":   ancestors,
		"children":    children,
		"restaurants": restoFixPublicList(restaurants),
		"dishes":      dishes,
		"categories":  categories,
	})
}

func (h *RestaurantHandler) FilterByCuisines(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	db := h.service.GetDB()

	rawCuisines := strings.TrimSpace(r.URL.Query().Get("cuisines"))
	rawCategories := strings.TrimSpace(r.URL.Query().Get("categories"))

	var cuisineIDs []uuid.UUID
	if rawCuisines != "" {
		for _, tok := range strings.Split(rawCuisines, ",") {
			tok = strings.TrimSpace(tok)
			if tok == "" {
				continue
			}
			if id, err := uuid.Parse(tok); err == nil {
				cuisineIDs = append(cuisineIDs, id)
			} else {
				var resolved uuid.UUID
				if err := db.WithContext(ctx).Raw("SELECT id FROM merchant_categories WHERE slug = ? AND COALESCE(taxonomy_type, 'category') = 'cuisine' LIMIT 1", tok).Scan(&resolved).Error; err == nil && resolved != uuid.Nil {
					cuisineIDs = append(cuisineIDs, resolved)
				}
			}
		}
	}

	cuisineIDs = expandCuisineDescendants(ctx, db, cuisineIDs)

	var categoryNames []string
	var categoryIDs []uuid.UUID
	if rawCategories != "" {
		for _, tok := range strings.Split(rawCategories, ",") {
			tok = strings.TrimSpace(tok)
			if tok == "" {
				continue
			}
			if id, err := uuid.Parse(tok); err == nil {
				categoryIDs = append(categoryIDs, id)
			} else {
				categoryNames = append(categoryNames, strings.ToLower(tok))
			}
		}
	}

	// Build matching restaurants.
	// Cuisine/dish filters are a food-ordering concept, so unless a caller explicitly
	// asks for another business_type, restrict matches to food merchants. Without this,
	// a pharmacy or grocery merchant that happens to share a category tag (e.g. "Fast Food")
	// would surface medicines/groceries as "matching dishes".
	bt := strings.TrimSpace(r.URL.Query().Get("business_type"))
	const foodBusinessTypesSQL = "(merchants.business_type IS NULL OR merchants.business_type IN ('restaurant', 'cloud_kitchen'))"
	q := db.WithContext(ctx).Model(&models.Merchant{}).Where("merchants.deleted_at IS NULL AND merchants.status = 'active'")
	if bt != "" {
		q = q.Where("merchants.business_type = ?", bt)
	} else {
		q = q.Where(foodBusinessTypesSQL)
	}
	if len(cuisineIDs) > 0 {
		q = q.Where(`
			EXISTS (
				SELECT 1 FROM merchant_category_map mcm
				WHERE mcm.merchant_id = merchants.id AND mcm.category_id IN ?
			) OR EXISTS (
				SELECT 1 FROM products p
				JOIN product_cuisines pc ON pc.product_id = p.id
				WHERE p.merchant_id = merchants.id AND p.deleted_at IS NULL AND pc.cuisine_id IN ?
			)
		`, cuisineIDs, cuisineIDs)
	}
	if len(categoryIDs) > 0 {
		q = q.Where(`
			EXISTS (
				SELECT 1 FROM products p
				JOIN product_category_links pcl ON pcl.product_id = p.id
				WHERE p.merchant_id = merchants.id AND p.deleted_at IS NULL AND pcl.category_id IN ?
			)
		`, categoryIDs)
	}
	if len(categoryNames) > 0 {
		q = q.Where(`
			EXISTS (
				SELECT 1 FROM products p
				JOIN product_category_links pcl ON pcl.product_id = p.id
				JOIN product_categories cat ON cat.id = pcl.category_id
				WHERE p.merchant_id = merchants.id AND p.deleted_at IS NULL
					AND (LOWER(cat.name) IN ? OR LOWER(COALESCE(cat.slug, '')) IN ?)
			)
		`, categoryNames, categoryNames)
	}

	var merchants []models.Merchant
	if err := q.Order("merchants.is_featured DESC, merchants.rating_avg DESC").Limit(50).Find(&merchants).Error; err != nil {
		restoFixFail(w, "FilterByCuisines", err, http.StatusInternalServerError)
		return
	}

	// Matching category options for selected cuisines
	var categories []CategoryFilterOptionDTO
	catSQL := `
		SELECT
			cat.id,
			cat.parent_id,
			cat.name,
			COALESCE(cat.name_bn, '') AS name_bn,
			COALESCE(cat.slug, '') AS slug,
			COALESCE(cat.translations, '{}'::jsonb) AS translations,
			COUNT(DISTINCT p.id) AS dish_count
		FROM product_categories cat
		JOIN product_category_links pcl ON pcl.category_id = cat.id
		JOIN products p ON p.id = pcl.product_id AND p.deleted_at IS NULL AND p.is_available = true
		JOIN merchants m ON m.id = cat.merchant_id AND m.deleted_at IS NULL AND m.status = 'active'
			AND (m.business_type IS NULL OR m.business_type IN ('restaurant', 'cloud_kitchen') OR m.business_type = NULLIF(?, ''))
		WHERE COALESCE(cat.is_active, true) = true
	`
	catArgs := []interface{}{bt}
	if len(cuisineIDs) > 0 {
		catSQL += `
			AND (
				EXISTS (SELECT 1 FROM product_cuisines pc WHERE pc.product_id = p.id AND pc.cuisine_id IN ?)
				OR EXISTS (SELECT 1 FROM merchant_category_map mcm WHERE mcm.merchant_id = m.id AND mcm.category_id IN ?)
			)
		`
		catArgs = append(catArgs, cuisineIDs, cuisineIDs)
	}
	catSQL += ` GROUP BY cat.id, cat.parent_id, cat.name, cat.name_bn, cat.slug, cat.translations ORDER BY dish_count DESC, cat.name ASC LIMIT 40`
	_ = db.WithContext(ctx).Raw(catSQL, catArgs...).Scan(&categories).Error
	if categories == nil {
		categories = []CategoryFilterOptionDTO{}
	}

	// Matching dish previews grouped per merchant
	var dishes []CuisineDishPreviewDTO
	if len(merchants) > 0 {
		mIDs := make([]uuid.UUID, len(merchants))
		for i, m := range merchants {
			mIDs[i] = m.ID
		}
		dishSQL := `
			SELECT
				p.id,
				p.merchant_id,
				m.business_name AS merchant_name,
				m.slug AS merchant_slug,
				p.name,
				COALESCE(p.name_bn, '') AS name_bn,
				p.price,
				p.compare_at_price,
				COALESCE(p.image_urls[1], '') AS image_url,
				COALESCE(p.translations, '{}'::jsonb) AS translations
			FROM products p
			JOIN merchants m ON m.id = p.merchant_id
			WHERE p.merchant_id IN ? AND p.deleted_at IS NULL AND p.is_available = true
		`
		dishArgs := []interface{}{mIDs}
		if len(cuisineIDs) > 0 {
			dishSQL += ` AND (EXISTS (SELECT 1 FROM product_cuisines pc WHERE pc.product_id = p.id AND pc.cuisine_id IN ?) OR EXISTS (SELECT 1 FROM merchant_category_map mcm WHERE mcm.merchant_id = m.id AND mcm.category_id IN ?))`
			dishArgs = append(dishArgs, cuisineIDs, cuisineIDs)
		}
		if len(categoryIDs) > 0 {
			dishSQL += ` AND EXISTS (SELECT 1 FROM product_category_links pcl WHERE pcl.product_id = p.id AND pcl.category_id IN ?)`
			dishArgs = append(dishArgs, categoryIDs)
		}
		if len(categoryNames) > 0 {
			dishSQL += ` AND EXISTS (SELECT 1 FROM product_category_links pcl JOIN product_categories cat ON cat.id = pcl.category_id WHERE pcl.product_id = p.id AND (LOWER(cat.name) IN ? OR LOWER(COALESCE(cat.slug, '')) IN ?))`
			dishArgs = append(dishArgs, categoryNames, categoryNames)
		}
		dishSQL += ` ORDER BY p.is_featured DESC, p.sort_order ASC LIMIT 120`
		_ = db.WithContext(ctx).Raw(dishSQL, dishArgs...).Scan(&dishes).Error
	}
	if dishes == nil {
		dishes = []CuisineDishPreviewDTO{}
	}

	response.Success(w, http.StatusOK, "Filtered results", map[string]interface{}{
		"restaurants": restoFixPublicList(merchants),
		"categories":  categories,
		"dishes":      dishes,
	})
}

// ── Merchant Protected Handlers ───────────────────────────────────────────────

func getMerchantCountryID(ctx context.Context, db *gorm.DB, merchantID uuid.UUID) uuid.UUID {
	var row struct {
		CountryID *uuid.UUID `gorm:"column:country_id"`
	}
	if err := db.WithContext(ctx).Table("merchants").Select("country_id").Where("id = ?", merchantID).Take(&row).Error; err != nil || row.CountryID == nil {
		return uuid.Nil
	}
	return *row.CountryID
}

func merchantRequiresCuisineApproval(ctx context.Context, db *gorm.DB, merchantID uuid.UUID) bool {
	var approvedAppCount int64
	if err := db.WithContext(ctx).
		Table("merchant_onboarding_applications").
		Where("merchant_id = ? AND status = ?", merchantID, "approved").
		Count(&approvedAppCount).Error; err == nil && approvedAppCount > 0 {
		return true
	}
	var activeMerchantCount int64
	if err := db.WithContext(ctx).
		Table("merchants").
		Where("id = ? AND status = ?", merchantID, "active").
		Count(&activeMerchantCount).Error; err == nil && activeMerchantCount > 0 {
		return true
	}
	return false
}

func (h *RestaurantHandler) GetMyCuisines(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, restoFixMsgMerchantNotFound)
		return
	}
	ctx := r.Context()
	db := h.service.GetDB()
	merchantCountryID := getMerchantCountryID(ctx, db, mid)
	requiresApproval := merchantRequiresCuisineApproval(ctx, db, mid)

	var cuisines []PublicCuisineDTO
	if err := db.WithContext(ctx).Raw(`
		SELECT
			mc.id, mc.parent_id, mc.name, COALESCE(mc.name_bn, '') AS name_bn,
			mc.slug, COALESCE(mc.icon_url, '') AS icon_url,
			COALESCE(mc.cover_url, '') AS cover_url,
			COALESCE(mc.color_hex, '') AS color_hex,
			COALESCE(mc.sort_order, 0) AS sort_order,
			COALESCE(mc.is_featured, false) AS is_featured,
			COALESCE(mc.translations, '{}'::jsonb) AS translations
		FROM merchant_categories mc
		JOIN merchant_category_map mcm ON mcm.category_id = mc.id
		WHERE mcm.merchant_id = ?
		ORDER BY mc.sort_order ASC, mc.name ASC
	`, mid).Scan(&cuisines).Error; err != nil {
		restoFixFail(w, "GetMyCuisines", err, http.StatusInternalServerError)
		return
	}
	if cuisines == nil {
		cuisines = []PublicCuisineDTO{}
	}

	var available []PublicCuisineDTO
	if err := db.WithContext(ctx).Raw(`
		SELECT
			mc.id, mc.parent_id, mc.name, COALESCE(mc.name_bn, '') AS name_bn,
			mc.slug, COALESCE(mc.icon_url, '') AS icon_url,
			COALESCE(mc.cover_url, '') AS cover_url,
			COALESCE(mc.color_hex, '') AS color_hex,
			COALESCE(mc.sort_order, 0) AS sort_order,
			COALESCE(mc.is_featured, false) AS is_featured,
			COALESCE(mc.translations, '{}'::jsonb) AS translations
		FROM merchant_categories mc
		WHERE COALESCE(mc.is_active, true) = true
		  AND COALESCE(mc.taxonomy_type, 'category') = 'cuisine'
		  AND mc.vertical = 'food'
		  AND mc.parent_id IS NULL
		  AND (mc.country_id IS NULL OR ?::uuid IS NULL OR mc.country_id = ?)
		ORDER BY mc.is_featured DESC, mc.sort_order ASC, mc.name ASC
	`, nullableUUID(merchantCountryID), nullableUUID(merchantCountryID)).Scan(&available).Error; err != nil {
		restoFixFail(w, "GetMyCuisines available", err, http.StatusInternalServerError)
		return
	}
	if available == nil {
		available = []PublicCuisineDTO{}
	}

	ids := make([]uuid.UUID, len(cuisines))
	for i, c := range cuisines {
		ids[i] = c.ID
	}
	response.Success(w, http.StatusOK, "Merchant cuisines retrieved", map[string]interface{}{
		"cuisines":           cuisines,
		"cuisine_ids":        ids,
		"available_cuisines": available,
		"requires_approval":  requiresApproval,
	})
}

func (h *RestaurantHandler) UpdateMyCuisines(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, restoFixMsgMerchantNotFound)
		return
	}
	db := h.service.GetDB()
	ctx := r.Context()
	settingModules := ResolveMerchantSettingModulesByID(ctx, db, mid)
	if !HasSettingModule(settingModules, SettingModuleCuisines) {
		response.Error(w, http.StatusForbidden, "Cuisines are not enabled for this store's services")
		return
	}

	if merchantRequiresCuisineApproval(ctx, db, mid) {
		response.Error(w, http.StatusConflict, "Verified stores must submit cuisine changes for admin approval")
		return
	}

	var req UpdateMyCuisinesRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	uniqueIDs := make([]uuid.UUID, 0, len(req.CuisineIDs))
	seen := make(map[uuid.UUID]bool)
	for _, cid := range req.CuisineIDs {
		if cid == uuid.Nil || seen[cid] {
			continue
		}
		seen[cid] = true
		uniqueIDs = append(uniqueIDs, cid)
	}

	if len(uniqueIDs) > 0 {
		merchantCountryID := getMerchantCountryID(ctx, db, mid)
		var validCount int64
		if err := db.WithContext(ctx).Raw(`
			SELECT COUNT(*)
			FROM merchant_categories
			WHERE id IN ?
			  AND COALESCE(taxonomy_type, 'category') = 'cuisine'
			  AND vertical = 'food'
			  AND COALESCE(is_active, true) = true
			  AND (country_id IS NULL OR ?::uuid IS NULL OR country_id = ?)
		`, uniqueIDs, nullableUUID(merchantCountryID), nullableUUID(merchantCountryID)).Scan(&validCount).Error; err != nil {
			restoFixFail(w, "UpdateMyCuisines validate", err, http.StatusInternalServerError)
			return
		}
		if int(validCount) != len(uniqueIDs) {
			response.Error(w, http.StatusBadRequest, "One or more selected cuisines are invalid or unavailable for your store's country")
			return
		}
	}

	if err := db.WithContext(ctx).Exec("DELETE FROM merchant_category_map WHERE merchant_id = ?", mid).Error; err != nil {
		restoFixFail(w, "UpdateMyCuisines clear", err, http.StatusInternalServerError)
		return
	}
	for _, cid := range uniqueIDs {
		_ = db.WithContext(ctx).Exec(
			"INSERT INTO merchant_category_map (merchant_id, category_id) VALUES (?, ?) ON CONFLICT DO NOTHING",
			mid, cid,
		).Error
	}
	h.GetMyCuisines(w, r)
}

func (h *RestaurantHandler) GetMyProductTags(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, restoFixMsgMerchantNotFound)
		return
	}
	pid, err := uuid.Parse(chi.URLParam(r, "productId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, restoFixMsgInvalidProductID)
		return
	}
	db := h.service.GetDB()
	var owner uuid.UUID
	if err := db.WithContext(r.Context()).Raw("SELECT merchant_id FROM products WHERE id = ? AND deleted_at IS NULL", pid).Scan(&owner).Error; err != nil || owner != mid {
		response.Error(w, http.StatusNotFound, "Product not found")
		return
	}

	var cuisineIDs []uuid.UUID
	_ = db.WithContext(r.Context()).Raw(`
		SELECT pc.cuisine_id
		FROM product_cuisines pc
		JOIN merchant_categories mc ON mc.id = pc.cuisine_id
		WHERE pc.product_id = ?
		  AND COALESCE(mc.taxonomy_type, 'category') = 'cuisine'`, pid).Scan(&cuisineIDs).Error
	if cuisineIDs == nil {
		cuisineIDs = []uuid.UUID{}
	}

	type catLink struct {
		CategoryID uuid.UUID `gorm:"column:category_id"`
		IsPrimary  bool      `gorm:"column:is_primary"`
	}
	var links []catLink
	_ = db.WithContext(r.Context()).Raw("SELECT category_id, is_primary FROM product_category_links WHERE product_id = ?", pid).Scan(&links).Error
	catIDs := make([]uuid.UUID, 0, len(links))
	var primaryID *uuid.UUID
	for _, l := range links {
		catIDs = append(catIDs, l.CategoryID)
		if l.IsPrimary {
			id := l.CategoryID
			primaryID = &id
		}
	}

	response.Success(w, http.StatusOK, "Product tags retrieved", map[string]interface{}{
		"cuisine_ids":         cuisineIDs,
		"category_ids":        catIDs,
		"primary_category_id": primaryID,
	})
}

func (h *RestaurantHandler) UpdateProductCuisines(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, restoFixMsgMerchantNotFound)
		return
	}
	pid, err := uuid.Parse(chi.URLParam(r, "productId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, restoFixMsgInvalidProductID)
		return
	}
	var req UpdateProductCuisinesRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, restoFixMsgInvalidBody)
		return
	}
	if len(req.CuisineIDs) > 5 {
		response.Error(w, http.StatusBadRequest, "Maximum 5 cuisines allowed per dish")
		return
	}

	db := h.service.GetDB()
	ctx := r.Context()
	var owner uuid.UUID
	if err := db.WithContext(ctx).Raw("SELECT merchant_id FROM products WHERE id = ? AND deleted_at IS NULL", pid).Scan(&owner).Error; err != nil || owner != mid {
		response.Error(w, http.StatusNotFound, "Product not found")
		return
	}
	var validIDs []uuid.UUID
	seen := make(map[uuid.UUID]bool)
	for _, cid := range req.CuisineIDs {
		if cid == uuid.Nil || seen[cid] {
			continue
		}
		seen[cid] = true
		validIDs = append(validIDs, cid)
	}
	if len(validIDs) > 0 {
		var cuisineCount int64
		if err := db.WithContext(ctx).Raw(
			`SELECT COUNT(*) FROM merchant_categories WHERE id IN ? AND COALESCE(taxonomy_type, 'category') = 'cuisine' AND COALESCE(is_active, true) = true`,
			validIDs,
		).Scan(&cuisineCount).Error; err != nil || int(cuisineCount) != len(validIDs) {
			response.Error(w, http.StatusBadRequest, "One or more selected IDs are not valid cuisines. Please choose only Food Cuisines.", map[string]interface{}{"field": "cuisines"})
			return
		}
	}
	_ = db.WithContext(ctx).Exec("DELETE FROM product_cuisines WHERE product_id = ?", pid).Error
	for _, cid := range validIDs {
		_ = db.WithContext(ctx).Exec(
			"INSERT INTO product_cuisines (product_id, cuisine_id) VALUES (?, ?) ON CONFLICT DO NOTHING",
			pid, cid,
		).Error
	}
	response.Success(w, http.StatusOK, "Product cuisines updated", map[string]interface{}{"cuisine_ids": validIDs})
}

func (h *RestaurantHandler) UpdateProductCategories(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, restoFixMsgMerchantNotFound)
		return
	}
	pid, err := uuid.Parse(chi.URLParam(r, "productId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, restoFixMsgInvalidProductID)
		return
	}
	var req UpdateProductCategoriesRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	db := h.service.GetDB()
	ctx := r.Context()
	var owner uuid.UUID
	if err := db.WithContext(ctx).Raw("SELECT merchant_id FROM products WHERE id = ? AND deleted_at IS NULL", pid).Scan(&owner).Error; err != nil || owner != mid {
		response.Error(w, http.StatusNotFound, "Product not found")
		return
	}

	primaryID := req.CategoryIDs[0]
	if req.PrimaryID != nil && *req.PrimaryID != uuid.Nil {
		for _, cid := range req.CategoryIDs {
			if cid == *req.PrimaryID {
				primaryID = *req.PrimaryID
				break
			}
		}
	}

	_ = db.WithContext(ctx).Exec("DELETE FROM product_category_links WHERE product_id = ?", pid).Error
	seen := make(map[uuid.UUID]bool)
	for _, cid := range req.CategoryIDs {
		if cid == uuid.Nil || seen[cid] {
			continue
		}
		seen[cid] = true
		_ = db.WithContext(ctx).Exec(
			"INSERT INTO product_category_links (product_id, category_id, is_primary) VALUES (?, ?, ?) ON CONFLICT DO NOTHING",
			pid, cid, cid == primaryID,
		).Error
	}
	_ = db.WithContext(ctx).Exec("UPDATE products SET category_id = ?, updated_at = NOW() WHERE id = ?", primaryID, pid).Error

	response.Success(w, http.StatusOK, "Product categories updated", map[string]interface{}{
		"category_ids": req.CategoryIDs,
		"primary_id":   primaryID,
	})
}

// Unused import guard for context if needed
var _ = context.Background
