package restaurant

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

// CollectionProduct is one product in the unified "Collection" catalogue: local dishes and
// globally shippable products in a single list, so a customer can collect from wherever suits them.
type CollectionProduct struct {
	ID             string           `json:"id" gorm:"column:id"`
	Name           string           `json:"name" gorm:"column:name"`
	NameBn         string           `json:"name_bn" gorm:"column:name_bn"`
	Description    string           `json:"description" gorm:"column:description"`
	Price          int64            `json:"price" gorm:"column:price"`
	GlobalPrice    *int64           `json:"global_price,omitempty" gorm:"column:global_price"`
	Currency       string           `json:"currency" gorm:"column:currency"`
	GlobalCurrency *string          `json:"global_currency,omitempty" gorm:"column:global_currency"`
	ImageURLs      models.StringArr `json:"image_urls" gorm:"column:image_urls;type:varchar(500)[]"`
	MerchantID     string           `json:"merchant_id" gorm:"column:merchant_id"`
	MerchantName   string           `json:"merchant_name" gorm:"column:merchant_name"`
	MerchantSlug   string           `json:"merchant_slug" gorm:"column:merchant_slug"`
	MerchantLogo   *string          `json:"merchant_logo,omitempty" gorm:"column:merchant_logo"`
	RatingAvg      float64          `json:"rating_avg" gorm:"column:rating_avg"`
	RatingCount    int              `json:"rating_count" gorm:"column:rating_count"`
	DistanceKm     *float64         `json:"distance_km,omitempty" gorm:"column:distance_km"`
	IsGlobal       bool             `json:"is_global" gorm:"column:is_global"`
	IsLocal        bool             `json:"is_local" gorm:"column:is_local"`
	ShippingType   *string          `json:"shipping_category,omitempty" gorm:"column:shipping_category"`
	Origin         string           `json:"country_of_origin,omitempty" gorm:"column:country_of_origin"`
}

// GET /restaurants/collection/products
//
//	?lat&lng            customer position (enables distance + nearest-first)
//	?source=all|local|global   all (default) = every product, local = within delivery radius, global = ships abroad
//	?q=                 text search     ?sort=nearest|price_asc|price_desc|rating
//	?limit=&offset=     pagination (limit max 60)
func (h *RestaurantHandler) CollectionProducts(w http.ResponseWriter, r *http.Request) {
	db := h.service.GetDB()
	if db == nil {
		response.Error(w, http.StatusServiceUnavailable, "Database unavailable")
		return
	}
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	if limit <= 0 || limit > 60 {
		limit = 24
	}
	offset, _ := strconv.Atoi(q.Get("offset"))
	if offset < 0 {
		offset = 0
	}
	lat, errLat := strconv.ParseFloat(q.Get("lat"), 64)
	lng, errLng := strconv.ParseFloat(q.Get("lng"), 64)
	hasPos := errLat == nil && errLng == nil && (lat != 0 || lng != 0)

	// Radius that counts as "local" delivery (admin configurable, default 15 km).
	radiusKm := 15.0
	var rawRadius string
	if err := db.WithContext(r.Context()).Raw(`SELECT value FROM system_settings WHERE key = 'delivery-charge.max_delivery_radius_km'`).Scan(&rawRadius).Error; err == nil && rawRadius != "" {
		if v, err := strconv.ParseFloat(strings.Trim(rawRadius, `" `), 64); err == nil && v > 0 {
			radiusKm = v
		}
	}

	distExpr := "NULL::float8"
	args := []interface{}{}
	if hasPos {
		distExpr = "ST_Distance(m.location, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography) / 1000.0"
		args = append(args, lng, lat)
	}

	base := `
		FROM products p
		JOIN merchants m ON m.id = p.merchant_id
		LEFT JOIN countries mc ON mc.id = m.country_id
		WHERE p.is_available = true AND p.status = 'active' AND p.deleted_at IS NULL AND p.archived_at IS NULL
		  AND m.status = 'active' AND m.deleted_at IS NULL
		  AND (
		        (m.business_type IS NULL OR m.business_type IN ('restaurant', 'cloud_kitchen'))
		        OR (p.is_global_shippable = true AND m.global_shipping_enabled = true)
		      )`
	where := ""
	whereArgs := []interface{}{}
	if s := strings.TrimSpace(q.Get("q")); s != "" {
		like := "%" + s + "%"
		where += " AND (p.name ILIKE ? OR p.name_bn ILIKE ? OR p.description ILIKE ? OR m.business_name ILIKE ?)"
		whereArgs = append(whereArgs, like, like, like, like)
	}
	source := q.Get("source")
	globalCond := "(p.is_global_shippable = true AND m.global_shipping_enabled = true)"
	switch source {
	case "global":
		where += " AND " + globalCond
	case "local":
		if hasPos {
			where += " AND (m.business_type IS NULL OR m.business_type IN ('restaurant','cloud_kitchen')) AND ST_DWithin(m.location, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography, ?)"
			whereArgs = append(whereArgs, lng, lat, radiusKm*1000)
		} else {
			where += " AND (m.business_type IS NULL OR m.business_type IN ('restaurant','cloud_kitchen'))"
		}
	}

	order := "p.is_featured DESC, m.rating_avg DESC, p.created_at DESC"
	switch q.Get("sort") {
	case "price_asc":
		order = "p.price ASC"
	case "price_desc":
		order = "p.price DESC"
	case "rating":
		order = "m.rating_avg DESC, p.created_at DESC"
	case "nearest":
		if hasPos {
			order = "distance_km ASC NULLS LAST, p.created_at DESC"
		}
	default:
		if hasPos {
			order = "distance_km ASC NULLS LAST, p.is_featured DESC"
		}
	}

	localExpr := "false"
	if hasPos {
		localExpr = "(ST_DWithin(m.location, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography, ?) AND (m.business_type IS NULL OR m.business_type IN ('restaurant','cloud_kitchen')))"
	}

	selectSQL := `SELECT p.id::text AS id, p.name, COALESCE(p.name_bn, '') AS name_bn, COALESCE(p.description, '') AS description,
		p.price, p.global_price, COALESCE(NULLIF(mc.currency, ''), NULLIF(p.currency, ''), 'BDT') AS currency, p.global_currency, p.image_urls,
		m.id::text AS merchant_id, m.business_name AS merchant_name, m.slug AS merchant_slug, m.logo_url AS merchant_logo,
		COALESCE(m.rating_avg, 0) AS rating_avg, COALESCE(m.rating_count, 0) AS rating_count,
		` + distExpr + ` AS distance_km,
		` + globalCond + ` AS is_global,
		` + localExpr + ` AS is_local,
		p.shipping_category, COALESCE(p.country_of_origin, '') AS country_of_origin ` + base + where + ` ORDER BY ` + order + ` LIMIT ? OFFSET ?`

	full := append([]interface{}{}, args...)
	if hasPos {
		full = append(full, lng, lat, radiusKm*1000) // is_local expression
	}
	full = append(full, whereArgs...)
	full = append(full, limit, offset)

	var items []CollectionProduct
	if err := db.WithContext(r.Context()).Raw(selectSQL, full...).Scan(&items).Error; err != nil {
		restoFixFail(w, "CollectionProducts", err, http.StatusInternalServerError)
		return
	}
	var total int64
	_ = db.WithContext(r.Context()).Raw(`SELECT COUNT(*) `+base+where, whereArgs...).Scan(&total).Error

	if items == nil {
		items = []CollectionProduct{}
	}
	response.Success(w, http.StatusOK, "Collection products", map[string]interface{}{
		"items":  items,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}
