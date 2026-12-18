package platform

import (
	"context"
	"encoding/json"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/lib/pq"
)

// RegisterPublicProductRoutes mounts GET /api/v1/products/{id}.
func (h *Handler) RegisterPublicProductRoutes(r chi.Router, optionalAuthMw func(http.Handler) http.Handler) {
	r.Group(func(p chi.Router) {
		if optionalAuthMw != nil {
			p.Use(optionalAuthMw)
		}
		p.Get("/{id}", h.PublicGetProductDetail)
	})
}

func (h *Handler) loadSectionPinnedProductIDs(ctx context.Context, sectionIDRaw string) []uuid.UUID {
	sid, err := uuid.Parse(strings.TrimSpace(sectionIDRaw))
	if err != nil || sid == uuid.Nil || h.db == nil {
		return nil
	}
	var rawCfg string
	if err := h.db.WithContext(ctx).Raw(`SELECT COALESCE(config::text, '{}') FROM home_sections WHERE id = ? LIMIT 1`, sid).Scan(&rawCfg).Error; err != nil {
		return nil
	}
	var cfg struct {
		PinnedProductIDs []string `json:"pinned_product_ids"`
	}
	if json.Unmarshal([]byte(rawCfg), &cfg) != nil || len(cfg.PinnedProductIDs) == 0 {
		return nil
	}
	out := make([]uuid.UUID, 0, len(cfg.PinnedProductIDs))
	for _, s := range cfg.PinnedProductIDs {
		if id, pErr := uuid.Parse(strings.TrimSpace(s)); pErr == nil && id != uuid.Nil {
			out = append(out, id)
		}
	}
	return out
}

func (h *Handler) loadFeaturedProductOrder(ctx context.Context, cands []homeProduct) map[uuid.UUID]int {
	if h.db == nil || len(cands) == 0 {
		return nil
	}
	ids := make([]uuid.UUID, 0, len(cands))
	for _, c := range cands {
		ids = append(ids, c.ID)
	}
	var rows []struct {
		ID        uuid.UUID `gorm:"column:id"`
		SortOrder int       `gorm:"column:sort_order"`
	}
	_ = h.db.WithContext(ctx).Raw(`
		SELECT id, COALESCE(sort_order, 9999) AS sort_order
		FROM products
		WHERE id = ANY(?) AND is_featured = true AND deleted_at IS NULL
	`, pq.Array(ids)).Scan(&rows).Error
	res := make(map[uuid.UUID]int, len(rows))
	for _, r := range rows {
		res[r.ID] = r.SortOrder
	}
	return res
}

// PublicGetProductDetail serves GET /api/v1/products/{id} with full product, merchant,
// variants, modifier groups, addons, and related store/similar product rails.
func (h *Handler) PublicGetProductDetail(w http.ResponseWriter, r *http.Request) {
	pid, err := uuid.Parse(strings.TrimSpace(chi.URLParam(r, "id")))
	if err != nil || pid == uuid.Nil {
		response.Error(w, http.StatusBadRequest, "Invalid product ID")
		return
	}

	var row struct {
		ID                   uuid.UUID      `gorm:"column:id"`
		Name                 string         `gorm:"column:name"`
		NameBn               string         `gorm:"column:name_bn"`
		ShortName            string         `gorm:"column:short_name"`
		SKU                  string         `gorm:"column:sku"`
		CategoryID           *uuid.UUID     `gorm:"column:category_id"`
		CategoryName         string         `gorm:"column:category_name"`
		BrandName            string         `gorm:"column:brand_name"`
		Description          string         `gorm:"column:description"`
		DescriptionBn        string         `gorm:"column:description_bn"`
		AIDescription        string         `gorm:"column:ai_description"`
		Price                int64          `gorm:"column:price"`
		CompareAtPrice       int64          `gorm:"column:compare_at_price"`
		Currency             string         `gorm:"column:currency"`
		Unit                 string         `gorm:"column:unit"`
		UnitValue            float64        `gorm:"column:unit_value"`
		ImageURLs            pq.StringArray `gorm:"column:image_urls;type:text[]"`
		VideoURL             string         `gorm:"column:video_url"`
		ReelID               *uuid.UUID     `gorm:"column:reel_id"`
		IsAvailable          bool           `gorm:"column:is_available"`
		IsFeatured           bool           `gorm:"column:is_featured"`
		TrackStock           bool           `gorm:"column:track_stock"`
		StockQuantity        int            `gorm:"column:stock_quantity"`
		DietaryTags          pq.StringArray `gorm:"column:dietary_tags;type:text[]"`
		Allergens            pq.StringArray `gorm:"column:allergens;type:text[]"`
		RequiresPrescription bool           `gorm:"column:requires_prescription"`
		GenericName          string         `gorm:"column:generic_name"`
		DosageStrength       string         `gorm:"column:dosage_strength"`
		DiscountMode         string         `gorm:"column:discount_mode"`
		DiscountTiers        string         `gorm:"column:discount_tiers"`
		DiscountStartsAt     *time.Time     `gorm:"column:discount_starts_at"`
		DiscountEndsAt       *time.Time     `gorm:"column:discount_ends_at"`
		MerchantID           uuid.UUID      `gorm:"column:merchant_id"`
		MerchantName         string         `gorm:"column:merchant_name"`
		MerchantSlug         string         `gorm:"column:merchant_slug"`
		MerchantLogo         string         `gorm:"column:merchant_logo"`
		MerchantBanner       string         `gorm:"column:merchant_banner"`
		MerchantVertical     string         `gorm:"column:merchant_vertical"`
		MerchantRating       float64        `gorm:"column:merchant_rating"`
		MerchantReviews      int64          `gorm:"column:merchant_reviews"`
		MerchantAddress      string         `gorm:"column:merchant_address"`
		MerchantCity         string         `gorm:"column:merchant_city"`
		MerchantLat          float64        `gorm:"column:merchant_lat"`
		MerchantLng          float64        `gorm:"column:merchant_lng"`
		MerchantIsOpen       bool           `gorm:"column:merchant_is_open"`
		MerchantCurrency     string         `gorm:"column:merchant_currency"`
		CountryID            *uuid.UUID     `gorm:"column:country_id"`
		CountryCode          string         `gorm:"column:country_code"`
		ZoneID               *uuid.UUID     `gorm:"column:zone_id"`
	}

	ctx := r.Context()
	err = h.db.WithContext(ctx).Raw(`
		SELECT
			p.id, p.name, COALESCE(p.name_bn, '') AS name_bn, COALESCE(p.short_name, '') AS short_name,
			COALESCE(p.sku, '') AS sku, p.category_id, COALESCE(cat.name, '') AS category_name,
			COALESCE(NULLIF(br.name, ''), NULLIF(p.brand, ''), '') AS brand_name,
			COALESCE(p.description, '') AS description,
			COALESCE(p.description_bn, '') AS description_bn, COALESCE(p.ai_description, '') AS ai_description,
			COALESCE(p.price, 0) AS price, COALESCE(p.compare_at_price, 0) AS compare_at_price,
			COALESCE(NULLIF(UPPER(p.currency), ''), NULLIF(UPPER(c.currency_code), ''), 'GBP') AS currency,
			COALESCE(p.unit, '') AS unit, COALESCE(p.unit_value, 0) AS unit_value,
			COALESCE(p.image_urls, '{}') AS image_urls, COALESCE(p.video_url, '') AS video_url, p.reel_id,
			COALESCE(p.is_available, true) AS is_available, COALESCE(p.is_featured, false) AS is_featured,
			COALESCE(p.track_stock, false) AS track_stock, COALESCE(p.stock_quantity, 0) AS stock_quantity,
			COALESCE(p.dietary_tags, '{}') AS dietary_tags, COALESCE(p.allergens, '{}') AS allergens,
			COALESCE(p.requires_prescription, false) AS requires_prescription,
			COALESCE(p.generic_name, '') AS generic_name, COALESCE(p.dosage_strength, '') AS dosage_strength,
			COALESCE(p.discount_mode, 'none') AS discount_mode, COALESCE(p.discount_tiers::text, '[]') AS discount_tiers,
			p.discount_starts_at, p.discount_ends_at,
			m.id AS merchant_id, COALESCE(m.business_name, 'Store') AS merchant_name,
			COALESCE(m.slug, m.id::text) AS merchant_slug, COALESCE(m.logo_url, '') AS merchant_logo,
			COALESCE(m.cover_image_url, '') AS merchant_banner, COALESCE(m.business_type, 'restaurant') AS merchant_vertical,
			COALESCE(m.rating_avg, 4.7) AS merchant_rating, COALESCE(m.rating_count, 0) AS merchant_reviews,
			COALESCE(m.full_address, '') AS merchant_address, COALESCE(m.city_name, '') AS merchant_city,
			COALESCE(m.lat, 0) AS merchant_lat, COALESCE(m.lng, 0) AS merchant_lng,
			(NOT COALESCE(m.is_busy, false) AND (m.paused_until IS NULL OR m.paused_until < NOW())) AS merchant_is_open,
			COALESCE(NULLIF(UPPER(m.currency), ''), NULLIF(UPPER(c.currency_code), ''), 'GBP') AS merchant_currency,
			m.country_id, COALESCE(UPPER(c.code), '') AS country_code, m.zone_id
		FROM products p
		JOIN merchants m ON m.id = p.merchant_id AND m.deleted_at IS NULL AND m.status = 'active'
		LEFT JOIN countries c ON c.id = m.country_id
		LEFT JOIN product_categories cat ON cat.id = p.category_id
		LEFT JOIN brands br ON br.id = p.brand_id
		WHERE p.id = ? AND p.deleted_at IS NULL AND p.status = 'active'
		LIMIT 1
	`, pid).Scan(&row).Error
	if err != nil || row.ID == uuid.Nil {
		response.Error(w, http.StatusNotFound, "Product not found")
		return
	}

	var distKm *float64
	etaLabel := "25–35 min"
	lat, _ := strconv.ParseFloat(r.URL.Query().Get("lat"), 64)
	lng, _ := strconv.ParseFloat(r.URL.Query().Get("lng"), 64)
	if validGeo(lat, lng) && validGeo(row.MerchantLat, row.MerchantLng) {
		d := math.Round(haversineKm(lat, lng, row.MerchantLat, row.MerchantLng)*10) / 10
		distKm = &d
		mins := int(math.Max(15, math.Min(65, 15+d*3.5)))
		etaLabel = strconv.Itoa(mins) + "–" + strconv.Itoa(mins+10) + " min"
	}

	// Load modifier groups + options
	var rawGroups []struct {
		ID            uuid.UUID `gorm:"column:id"`
		Name          string    `gorm:"column:name"`
		NameBn        string    `gorm:"column:name_bn"`
		IsMandatory   bool      `gorm:"column:is_mandatory"`
		SelectionType string    `gorm:"column:selection_type"`
		MinSelect     int       `gorm:"column:min_select"`
		MaxSelect     int       `gorm:"column:max_select"`
	}
	_ = h.db.WithContext(ctx).Raw(`
		SELECT id, name, COALESCE(name_bn,'') AS name_bn, is_mandatory,
		       COALESCE(selection_type,'single') AS selection_type, min_select, max_select
		FROM product_modifier_groups
		WHERE product_id = ? AND is_active = true
		ORDER BY sort_order ASC, created_at ASC
	`, pid).Scan(&rawGroups).Error

	modGroups := make([]PublicModifierGroupDTO, 0, len(rawGroups))
	for _, g := range rawGroups {
		var rawOpts []struct {
			ID          uuid.UUID `gorm:"column:id"`
			Name        string    `gorm:"column:name"`
			NameBn      string    `gorm:"column:name_bn"`
			PriceDelta  int64     `gorm:"column:price_delta"`
			IsDefault   bool      `gorm:"column:is_default"`
			IsAvailable bool      `gorm:"column:is_available"`
		}
		_ = h.db.WithContext(ctx).Raw(`
			SELECT id, name, COALESCE(name_bn,'') AS name_bn, COALESCE(price_delta,0) AS price_delta,
			       COALESCE(is_default,false) AS is_default, COALESCE(is_available,true) AS is_available
			FROM product_modifier_options
			WHERE group_id = ? AND is_available = true
			ORDER BY sort_order ASC, created_at ASC
		`, g.ID).Scan(&rawOpts).Error
		opts := make([]PublicModifierOptionDTO, 0, len(rawOpts))
		for _, o := range rawOpts {
			opts = append(opts, PublicModifierOptionDTO{
				ID: o.ID, Name: o.Name, NameBn: o.NameBn,
				PriceDeltaMinor: o.PriceDelta, PriceDeltaMajor: MinorToMajor(o.PriceDelta),
				IsDefault: o.IsDefault, IsAvailable: o.IsAvailable,
			})
		}
		modGroups = append(modGroups, PublicModifierGroupDTO{
			ID: g.ID, Name: g.Name, NameBn: g.NameBn, IsRequired: g.IsMandatory,
			SelectionType: g.SelectionType, MinSelect: g.MinSelect, MaxSelect: g.MaxSelect, Options: opts,
		})
	}

	// Load addons
	var rawAddons []struct {
		ID       uuid.UUID `gorm:"column:id"`
		Name     string    `gorm:"column:name"`
		NameBn   string    `gorm:"column:name_bn"`
		Price    int64     `gorm:"column:price"`
		ImageURL string    `gorm:"column:image_url"`
	}
	_ = h.db.WithContext(ctx).Raw(`
		SELECT id, name, COALESCE(name_bn,'') AS name_bn, COALESCE(price,0) AS price, COALESCE(image_url,'') AS image_url
		FROM product_addons WHERE product_id = ? AND is_available = true ORDER BY sort_order ASC
	`, pid).Scan(&rawAddons).Error
	addons := make([]PublicAddonDTO, 0, len(rawAddons))
	for _, a := range rawAddons {
		addons = append(addons, PublicAddonDTO{
			ID: a.ID, Name: a.Name, NameBn: a.NameBn,
			PriceMinor: a.Price, PriceMajor: MinorToMajor(a.Price), ImageURL: a.ImageURL,
		})
	}

	// Load SKU variants
	var rawVars []struct {
		ID             uuid.UUID `gorm:"column:id"`
		Name           string    `gorm:"column:name"`
		SKU            string    `gorm:"column:sku"`
		Attributes     string    `gorm:"column:attributes"`
		Price          int64     `gorm:"column:price"`
		CompareAtPrice int64     `gorm:"column:compare_at_price"`
		StockQuantity  int       `gorm:"column:stock_quantity"`
		IsAvailable    bool      `gorm:"column:is_available"`
		ImageURL       string    `gorm:"column:image_url"`
	}
	_ = h.db.WithContext(ctx).Raw(`
		SELECT id, name, COALESCE(sku,'') AS sku, COALESCE(attributes::text,'{}') AS attributes,
		       COALESCE(price,0) AS price, COALESCE(compare_at_price,0) AS compare_at_price,
		       COALESCE(stock_quantity,0) AS stock_quantity, COALESCE(is_available,true) AS is_available,
		       COALESCE(image_url,'') AS image_url
		FROM product_sku_variants WHERE product_id = ? AND is_available = true ORDER BY sort_order ASC
	`, pid).Scan(&rawVars).Error
	variants := make([]PublicVariantDTO, 0, len(rawVars))
	for _, v := range rawVars {
		variants = append(variants, PublicVariantDTO{
			ID: v.ID, Name: v.Name, SKU: v.SKU, Attributes: json.RawMessage(v.Attributes),
			PriceMinor: v.Price, PriceMajor: MinorToMajor(v.Price),
			CompareAtPriceMinor: v.CompareAtPrice, StockQuantity: v.StockQuantity,
			IsAvailable: v.IsAvailable, ImageURL: v.ImageURL,
		})
	}

	isFoodItem := IsFoodRestaurantVertical(row.MerchantVertical, "")
	moreLimit, similarLimit := RelatedRailsLimits(isFoodItem)
	moreFromStore := h.queryRelatedHomeProducts(ctx, `p.merchant_id = ? AND p.id <> ?`, []any{row.MerchantID, pid}, moreLimit)
	similar := []homeProduct{}
	if !isFoodItem && similarLimit > 0 {
		similar = h.queryRelatedHomeProducts(
			ctx,
			`p.merchant_id <> ? AND (?::uuid IS NULL OR m.country_id = ?) AND `+sqlNotFoodRestaurantMerchant,
			[]any{row.MerchantID, row.CountryID, row.CountryID},
			similarLimit,
		)
	}

	response.Success(w, http.StatusOK, "Product detail loaded", map[string]any{
		"is_food_item": isFoodItem,
		"product": PublicProductDTO{
			ID: row.ID, Name: row.Name, NameBn: row.NameBn, ShortName: row.ShortName, SKU: row.SKU,
			CategoryID: row.CategoryID, CategoryName: row.CategoryName, BrandName: row.BrandName,
			Description: row.Description, DescriptionBn: row.DescriptionBn, AIDescription: row.AIDescription,
			PriceMinor: row.Price, PriceMajor: MinorToMajor(row.Price), CompareAtPriceMinor: row.CompareAtPrice,
			DiscountPct: ComputeDiscountPct(row.Price, row.CompareAtPrice),
			Currency: row.Currency, Unit: row.Unit, UnitValue: row.UnitValue,
			ImageURLs: []string(row.ImageURLs), VideoURL: row.VideoURL, ReelID: row.ReelID,
			IsAvailable: row.IsAvailable, IsFeatured: row.IsFeatured,
			TrackStock: row.TrackStock, StockQuantity: row.StockQuantity,
			DietaryTags: []string(row.DietaryTags), Allergens: []string(row.Allergens),
			RequiresPrescription: row.RequiresPrescription, GenericName: row.GenericName, DosageStrength: row.DosageStrength,
			DiscountMode: row.DiscountMode, DiscountTiers: json.RawMessage(row.DiscountTiers),
			DiscountStartsAt: row.DiscountStartsAt, DiscountEndsAt: row.DiscountEndsAt,
		},
		"merchant": PublicProductMerchantDTO{
			ID: row.MerchantID, Name: row.MerchantName, Slug: row.MerchantSlug,
			LogoURL: row.MerchantLogo, BannerURL: row.MerchantBanner, Vertical: row.MerchantVertical,
			Rating: row.MerchantRating, ReviewCount: row.MerchantReviews,
			Address: row.MerchantAddress, City: row.MerchantCity,
			Lat: row.MerchantLat, Lng: row.MerchantLng, DistanceKm: distKm,
			ETALabel: etaLabel, IsOpen: row.MerchantIsOpen, Currency: row.MerchantCurrency,
			CountryID: row.CountryID, CountryCode: row.CountryCode, ZoneID: row.ZoneID,
		},
		"modifier_groups":  modGroups,
		"variants":         variants,
		"addons":           addons,
		"more_from_store":  moreFromStore,
		"similar_products": similar,
	})
}

func (h *Handler) queryRelatedHomeProducts(ctx context.Context, whereSQL string, args []any, limit int) []homeProduct {
	var rows []homeProduct
	sql := `
		SELECT p.id, p.name, COALESCE(p.name_bn,'') AS name_bn, COALESCE(p.price,0) AS price,
		       COALESCE(NULLIF(UPPER(p.currency),''), NULLIF(UPPER(c.currency_code),''), 'GBP') AS currency,
		       COALESCE(p.image_urls, '{}') AS image_urls,
		       m.id AS merchant_id, COALESCE(m.business_name,'Store') AS merchant_name,
		       COALESCE(m.slug, m.id::text) AS merchant_slug, COALESCE(m.business_type,'restaurant') AS business_type,
		       COALESCE(m.rating_avg, 4.7) AS rating_avg, COALESCE(m.rating_count, 0) AS rating_count,
		       COALESCE(p.is_global_shippable, false) AS is_global, true AS is_local,
		       COALESCE(p.country_of_origin, '') AS country_of_origin
		FROM products p
		JOIN merchants m ON m.id = p.merchant_id AND m.deleted_at IS NULL AND m.status = 'active'
		LEFT JOIN countries c ON c.id = m.country_id
		WHERE p.deleted_at IS NULL AND p.status = 'active' AND p.is_available = true AND ` + whereSQL + `
		ORDER BY p.is_featured DESC, p.sort_order ASC, m.rating_avg DESC, p.created_at DESC
		LIMIT ?
	`
	args = append(args, limit)
	_ = h.db.WithContext(ctx).Raw(sql, args...).Scan(&rows).Error
	if rows == nil {
		return []homeProduct{}
	}
	return rows
}
