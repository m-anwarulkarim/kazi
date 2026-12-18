package platform

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

// Product rails for the Global and Collection parts of the homepage.
//
//	scope=local       products of stores inside the visitor's delivery radius
//	scope=global      products that ship worldwide, from stores that are NOT already in the visitor's local area
//	                  (those stores are already shown in the Local part, so they are never repeated here)
//	scope=collection  the whole catalogue, local and global mixed (nothing is removed as a duplicate)
//
// Modes mirror the store rails: recommended | trending | popular | category.

const (
	homeProductPerMerchant = 4 // no store may fill a whole rail
	homeProductPool        = 150
	homeProductPerStoreSQL = 6 // candidates considered per store before ranking
)

type homeProduct struct {
	ID           uuid.UUID        `json:"id" gorm:"column:id"`
	Name         string           `json:"name" gorm:"column:name"`
	NameBn       string           `json:"name_bn" gorm:"column:name_bn"`
	Price        int64            `json:"price" gorm:"column:price"`       // minor units, in `currency`
	Currency     string           `json:"currency" gorm:"column:currency"` // currency of `price` (the global price when scope=global)
	ImageURLs    models.StringArr `json:"image_urls" gorm:"column:image_urls;type:varchar(500)[]"`
	MerchantID   uuid.UUID        `json:"merchant_id" gorm:"column:merchant_id"`
	MerchantName string           `json:"merchant_name" gorm:"column:merchant_name"`
	MerchantSlug string           `json:"merchant_slug" gorm:"column:merchant_slug"`
	MerchantLogo *string          `json:"merchant_logo,omitempty" gorm:"column:merchant_logo"`
	BusinessTyp  string           `json:"business_type" gorm:"column:business_type"`
	RatingAvg    float64          `json:"rating_avg" gorm:"column:rating_avg"`
	RatingCount  int64            `json:"rating_count" gorm:"column:rating_count"`
	DistanceKm   *float64         `json:"distance_km" gorm:"column:distance_km"`
	IsGlobal     bool             `json:"is_global" gorm:"column:is_global"`
	IsLocal      bool             `json:"is_local" gorm:"column:is_local"`
	Origin       string           `json:"country_of_origin,omitempty" gorm:"column:country_of_origin"`
	BaseType     string           `json:"-" gorm:"column:base_type"`
	Primary      bool             `json:"-" gorm:"-"`
	IsFeatured   bool             `json:"-" gorm:"column:is_featured"`
	RecentSold   int64            `json:"-" gorm:"column:recent_sold"`
	TotalSold    int64            `json:"-" gorm:"column:total_sold"`
	UserOrders   int64            `json:"-" gorm:"column:user_orders"`
	Reason       string           `json:"reason,omitempty" gorm:"-"`
}

const homeGlobalCond = `(p.is_global_shippable = true AND m.global_shipping_enabled = true)`
const homeCollectionCond = `((m.business_type IS NULL OR m.business_type IN ('restaurant', 'cloud_kitchen')) OR ` + homeGlobalCond + `)`

func (h *Handler) homeProductCandidates(ctx context.Context, scope string, lat, lng float64, hasGeo bool, radiusKm float64, businessType string, rule *relevanceRule, countryID *uuid.UUID, userID *uuid.UUID) ([]homeProduct, error) {
	queryProducts := func(applyStrictRadius bool) ([]homeProduct, error) {
		args := []interface{}{}

		// distance and the "is this store in the local area" flag
		dist := `NULL::float8`
		localExpr := `false`
		if hasGeo {
			dist = `CASE WHEN m.location IS NOT NULL THEN ST_Distance(m.location, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography) / 1000.0 ELSE NULL::float8 END`
			args = append(args, lng, lat)
			localExpr = `COALESCE(ST_DWithin(m.location, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography, ?), false)`
			args = append(args, lng, lat, radiusKm*1000)
		}

		// the global scope shows the global price when the product has one
		// Prices are entered in the store's own currency: its country's currency is the base, never a global default.
		baseCur := `COALESCE(NULLIF(mc.currency, ''), NULLIF(p.currency, ''), 'BDT')`
		priceExpr, curExpr := `p.price`, baseCur
		if scope == "global" {
			// a global price of 0 means "not set", not "free": fall back to the normal price
			priceExpr = `CASE WHEN COALESCE(p.global_price, 0) > 0 THEN p.global_price ELSE p.price END`
			curExpr = `CASE WHEN COALESCE(p.global_price, 0) > 0 THEN COALESCE(NULLIF(p.global_currency, ''), ` + baseCur + `) ELSE ` + baseCur + ` END`
		}

		where := []string{
			`p.is_available = true`, `p.status = 'active'`, `p.deleted_at IS NULL`, `p.archived_at IS NULL`,
			`m.status = 'active'`, `m.deleted_at IS NULL`,
		}
		switch scope {
		case "local":
			if countryID != nil {
				where = append(where, `m.country_id = ?`)
				args = append(args, *countryID)
			}
			if hasGeo && applyStrictRadius {
				where = append(where, `m.location IS NOT NULL AND ST_DWithin(m.location, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography, ?)`)
				args = append(args, lng, lat, radiusKm*1000)
			} else if !hasGeo && countryID == nil {
				where = append(where, `false`) // "local" needs a position or country
			}
		case "global":
			where = append(where, homeGlobalCond)
			if hasGeo { // stores already shown in the Local part are not repeated
				where = append(where, `(m.location IS NULL OR NOT ST_DWithin(m.location, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography, ?))`)
				args = append(args, lng, lat, radiusKm*1000)
			}
		default: // collection
			switch {
			case businessType == "" && rule == nil:
				if countryID != nil {
					where = append(where, `((m.country_id = ? AND (m.business_type IS NULL OR m.business_type IN ('restaurant', 'cloud_kitchen'))) OR `+homeGlobalCond+`)`)
					args = append(args, *countryID)
				} else {
					where = append(where, homeCollectionCond)
				}
			case hasGeo && applyStrictRadius: // a service page: what is deliverable here, plus what ships worldwide
				if countryID != nil {
					where = append(where, `((m.country_id = ? AND m.location IS NOT NULL AND ST_DWithin(m.location, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography, ?)) OR `+homeGlobalCond+`)`)
					args = append(args, *countryID, lng, lat, radiusKm*1000)
				} else {
					where = append(where, `(m.location IS NOT NULL AND ST_DWithin(m.location, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography, ?) OR `+homeGlobalCond+`)`)
					args = append(args, lng, lat, radiusKm*1000)
				}
			case countryID != nil:
				where = append(where, `(m.country_id = ? OR `+homeGlobalCond+`)`)
				args = append(args, *countryID)
			default:
				where = append(where, homeGlobalCond)
			}
		}
		if rule != nil { // a service page: the stores that really serve it, which replaces the plain business-type filter
			cond, rargs := rule.cond()
			where = append(where, cond)
			args = append(args, rargs...)
		} else if businessType != "" {
			cond, bargs := homeBusinessTypeCond("m.business_type", businessType)
			where = append(where, cond)
			args = append(args, bargs...)
		} else {
			// General homepage product rails ("Recommended for you", "Picked for you", "Trending now")
			// show Non-Food Products (Grocery, Pharmacy, Retail, Electronics, etc.) so cooked restaurant
			// dishes live cleanly under the dedicated "Popular Restaurants" store rail.
			where = append(where, sqlNotFoodRestaurantMerchant)
		}

		userJoin := `LEFT JOIN LATERAL (SELECT 0::bigint AS cnt) uo ON true`
		if userID != nil {
			userJoin = `LEFT JOIN LATERAL (SELECT COUNT(*)::bigint AS cnt FROM orders ox WHERE ox.user_id = ? AND ox.merchant_id = c.merchant_id AND ox.status = 'delivered') uo ON true`
		}

		// Placeholder order in the SQL text: distance, local flag, then the WHERE clauses, then the user join.
		sql := fmt.Sprintf(`
		WITH base AS (
			SELECT p.id, p.name, COALESCE(p.name_bn, '') AS name_bn, %s AS price, %s AS currency, p.image_urls,
			       m.id AS merchant_id, m.business_name AS merchant_name, m.slug AS merchant_slug, m.logo_url AS merchant_logo,
			       COALESCE(m.business_type, '') AS business_type,
			       COALESCE(m.rating_avg, 0)::float8 AS rating_avg, COALESCE(m.rating_count, 0)::bigint AS rating_count,
			       %s AS distance_km, %s AS is_local, %s AS is_global, COALESCE(p.is_featured, false) AS is_featured, COALESCE(p.country_of_origin, '') AS country_of_origin, %s AS base_type,
			       row_number() OVER (PARTITION BY p.merchant_id ORDER BY p.is_featured DESC, p.created_at DESC) AS rn
			FROM products p JOIN merchants m ON m.id = p.merchant_id LEFT JOIN countries mc ON mc.id = m.country_id
			LEFT JOIN business_types bt ON bt.slug = m.business_type
			WHERE %s
		), cand AS (
			SELECT * FROM base WHERE rn <= %d ORDER BY distance_km ASC NULLS LAST, rating_avg DESC LIMIT %d
		)
		SELECT c.id, c.name, c.name_bn, c.price, c.currency, c.image_urls, c.merchant_id, c.merchant_name, c.merchant_slug,
		       c.merchant_logo, c.business_type, c.rating_avg, c.rating_count, c.distance_km, c.is_local, c.is_global, c.is_featured, c.country_of_origin, c.base_type,
		       COALESCE(s.recent, 0) AS recent_sold, COALESCE(s.total, 0) AS total_sold, COALESCE(uo.cnt, 0) AS user_orders
		FROM cand c
		LEFT JOIN LATERAL (
			SELECT COALESCE(SUM(oi.quantity) FILTER (WHERE oi.created_at > now() - interval '7 days'), 0)::bigint AS recent,
			       COALESCE(SUM(oi.quantity), 0)::bigint AS total
			FROM order_items oi
			WHERE oi.product_id = c.id AND oi.status NOT IN ('unavailable')
		) s ON true
		%s`, priceExpr, curExpr, dist, localExpr, homeGlobalCond, baseTypeExpr, strings.Join(where, " AND "), homeProductPerStoreSQL, homeProductPool, userJoin)

		if userID != nil {
			args = append(args, *userID)
		}
		var rows []homeProduct
		if err := h.db.WithContext(ctx).Raw(sql, args...).Scan(&rows).Error; err != nil {
			return nil, err
		}
		return rows, nil
	}

	rows, err := queryProducts(hasGeo)
	if err != nil {
		return nil, err
	}
	if hasGeo && countryID != nil && (scope == "local" || (scope == "collection" && (businessType != "" || rule != nil))) && len(rows) < 4 {
		if fbRows, fbErr := queryProducts(false); fbErr == nil && len(fbRows) > 0 {
			seen := make(map[uuid.UUID]bool, len(rows))
			for _, p := range rows {
				seen[p.ID] = true
			}
			for _, p := range fbRows {
				if len(rows) >= homeProductPool {
					break
				}
				if !seen[p.ID] {
					seen[p.ID] = true
					rows = append(rows, p)
				}
			}
		}
	}
	return rows, nil
}

func homeProductScore(p homeProduct, radiusKm float64) float64 {
	rating := math.Min(p.RatingAvg/5.0, 1)
	volume := math.Min(math.Log1p(float64(p.RatingCount))/math.Log1p(500), 1)
	sold := math.Min(math.Log1p(float64(p.TotalSold))/math.Log1p(200), 1)
	near := 0.3
	if p.DistanceKm != nil && radiusKm > 0 {
		near = math.Max(0, 1-*p.DistanceKm/(radiusKm*4)) // global rails reach farther than local ones
	}
	feat := 0.0
	if p.IsFeatured {
		feat = 1
	}
	repeat := math.Min(float64(p.UserOrders), 5) / 5.0
	primary := 0.0
	if p.Primary { // the stores that exist for this service come before the others that also carry it
		primary = 1
	}
	return rating*0.35 + volume*0.1 + sold*0.2 + near*0.1 + feat*0.1 + repeat*0.6 + primary*0.5
}

// homeLimitPerMerchant keeps the first `per` products of every store, preserving order.
func homeLimitPerMerchant(list []homeProduct, per, limit int) []homeProduct {
	count := map[uuid.UUID]int{}
	out := make([]homeProduct, 0, limit)
	for _, p := range list {
		if count[p.MerchantID] >= per {
			continue
		}
		count[p.MerchantID]++
		out = append(out, p)
		if len(out) >= limit {
			break
		}
	}
	return out
}

func (h *Handler) HomeProducts(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	scope := strings.ToLower(strings.TrimSpace(q.Get("scope")))
	if scope != "local" && scope != "global" && scope != "collection" {
		response.Error(w, http.StatusBadRequest, "scope must be local, global or collection")
		return
	}
	mode := strings.ToLower(strings.TrimSpace(q.Get("mode")))
	switch mode {
	case "recommended", "trending", "popular", "category", "reorder":
	default:
		response.Error(w, http.StatusBadRequest, "mode must be recommended, trending, popular, category or reorder")
		return
	}
	businessType := strings.ToLower(strings.TrimSpace(q.Get("business_type")))
	if mode == "category" && (businessType == "" || len(businessType) > 50) {
		response.Error(w, http.StatusBadRequest, "business_type is required for category rails")
		return
	}
	limit := homeStoresDefaultLimit
	if n, err := strconv.Atoi(q.Get("limit")); err == nil && n > 0 {
		limit = n
	}
	if limit > homeStoresMaxLimit {
		limit = homeStoresMaxLimit
	}
	lat, _ := strconv.ParseFloat(q.Get("lat"), 64)
	lng, _ := strconv.ParseFloat(q.Get("lng"), 64)
	hasGeo := validGeo(lat, lng)

	var userID *uuid.UUID
	if uid := middleware.GetUserID(r); uid != uuid.Nil && (mode == "recommended" || mode == "reorder") {
		u := uid
		userID = &u
	}

	ctx := r.Context()
	if mode == "reorder" {
		h.homeReorder(w, r, userID, limit)
		return
	}
	// service=food|pharmacy: only stores that really serve it (see home_relevance.go)
	service := strings.ToLower(strings.TrimSpace(q.Get("service")))
	var rule *relevanceRule
	if service != "" {
		rl, ok := h.relevanceFor(ctx, service)
		if !ok {
			response.Error(w, http.StatusBadRequest, "unknown service")
			return
		}
		rule = &rl
	}
	sectionID := strings.TrimSpace(q.Get("section_id"))
	countryID, countryKey := h.resolveHomeCountry(r)
	cacheKey := ""
	if h.rdb != nil && userID == nil {
		cacheKey = fmt.Sprintf("home:products:%s:%s:%s:%s:%s:%s:%.2f:%.2f:%t:%d", countryKey, scope, mode, businessType, service, sectionID, lat, lng, hasGeo, limit)
		if raw, err := h.rdb.Get(ctx, cacheKey).Bytes(); err == nil && len(raw) > 0 {
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("X-Cache", "HIT")
			_, _ = w.Write(raw)
			return
		}
	}

	radius := h.homeRadiusKm(ctx)
	cands, err := h.homeProductCandidates(ctx, scope, lat, lng, hasGeo, radius, businessType, rule, countryID, userID)
	if err != nil {
		log.Printf("[home] products %s/%s: %v", scope, mode, err)
		response.Error(w, http.StatusInternalServerError, "Failed to load products")
		return
	}

	if rule != nil {
		for i := range cands {
			cands[i].Primary = rule.isPrimary(cands[i].BaseType)
		}
	}

	switch mode {
	case "trending":
		sort.SliceStable(cands, func(i, j int) bool {
			if cands[i].RecentSold != cands[j].RecentSold {
				return cands[i].RecentSold > cands[j].RecentSold
			}
			return homeProductScore(cands[i], radius) > homeProductScore(cands[j], radius)
		})
		kept := cands[:0:0]
		for _, p := range cands {
			if p.RecentSold > 0 {
				kept = append(kept, p)
			}
		}
		cands = kept
	case "popular":
		sort.SliceStable(cands, func(i, j int) bool {
			if cands[i].TotalSold != cands[j].TotalSold {
				return cands[i].TotalSold > cands[j].TotalSold
			}
			return homeProductScore(cands[i], radius) > homeProductScore(cands[j], radius)
		})
		kept := cands[:0:0]
		for _, p := range cands {
			if p.TotalSold > 0 || p.RatingCount > 0 {
				kept = append(kept, p)
			}
		}
		cands = kept
	default: // recommended, category
		sort.SliceStable(cands, func(i, j int) bool { return homeProductScore(cands[i], radius) > homeProductScore(cands[j], radius) })
		if mode == "recommended" {
			pinnedIDs := h.loadSectionPinnedProductIDs(ctx, sectionID)
			featuredOrder := h.loadFeaturedProductOrder(ctx, cands)
			cands = ApplyPinnedAndFeaturedPriority(cands, pinnedIDs, featuredOrder)
		}
	}
	out := homeLimitPerMerchant(cands, homeProductPerMerchant, limit)
	if mode == "recommended" {
		for i := range out {
			if out[i].UserOrders > 0 {
				out[i].Reason = "reorder"
			} else {
				out[i].Reason = "top_pick"
			}
		}
	}

	body, _ := json.Marshal(map[string]interface{}{"success": true, "message": "Products", "data": out})
	if cacheKey != "" {
		_ = h.rdb.Set(ctx, cacheKey, body, homeStoresCacheTTL).Err()
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(body)
}

// homeBusinessTypeCond matches a service page's business type the way the admin models it: the type itself,
// its children, and every type whose base type is it (so "retail" also covers super_store, pound_store ...).
func homeBusinessTypeCond(column, businessType string) (string, []interface{}) {
	cond := `(` + column + ` = ? OR ` + column + ` IN (
		SELECT slug FROM business_types WHERE base_type = ? OR parent_id IN (SELECT id FROM business_types WHERE slug = ?)))`
	return cond, []interface{}{businessType, businessType, businessType}
}

// homeReorder answers "Order again": the products the signed-in customer already had delivered, most recent first.
// It is personal, so it is never cached or shared, and a visitor who is not signed in simply gets an empty list.
func (h *Handler) homeReorder(w http.ResponseWriter, r *http.Request, userID *uuid.UUID, limit int) {
	out := []homeProduct{}
	if userID != nil {
		ctx := r.Context()
		countryID, _ := h.resolveHomeCountry(r)
		rows, err := h.homeReorderProducts(ctx, *userID, countryID, limit)
		if err != nil {
			log.Printf("[home] products reorder: %v", err)
			response.Error(w, http.StatusInternalServerError, "Failed to load products")
			return
		}
		out = rows
	}
	body, _ := json.Marshal(map[string]interface{}{"success": true, "message": "Products", "data": out})
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "private, no-store")
	_, _ = w.Write(body)
}

// homeReorderHistoryPool is how many of the customer's most recently bought products are looked at before
// products that are no longer on sale are dropped.
const homeReorderHistoryPool = 60

func (h *Handler) homeReorderProducts(ctx context.Context, userID uuid.UUID, countryID *uuid.UUID, limit int) ([]homeProduct, error) {
	args := []interface{}{userID, homeReorderHistoryPool}
	where := []string{
		`p.is_available = true`, `p.status = 'active'`, `p.deleted_at IS NULL`, `p.archived_at IS NULL`,
		`m.status = 'active'`, `m.deleted_at IS NULL`,
	}
	if countryID != nil {
		where = append(where, `(m.country_id = ? OR `+homeGlobalCond+`)`)
		args = append(args, *countryID)
	}
	args = append(args, limit)
	sql := fmt.Sprintf(`
		SELECT p.id, p.name, COALESCE(p.name_bn, '') AS name_bn, p.price,
		       COALESCE(NULLIF(mc.currency, ''), NULLIF(p.currency, ''), 'BDT') AS currency, p.image_urls,
		       m.id AS merchant_id, m.business_name AS merchant_name, m.slug AS merchant_slug, m.logo_url AS merchant_logo,
		       COALESCE(m.business_type, '') AS business_type,
		       COALESCE(m.rating_avg, 0)::float8 AS rating_avg, COALESCE(m.rating_count, 0)::bigint AS rating_count,
		       %s AS is_global, COALESCE(p.country_of_origin, '') AS country_of_origin, h.times_bought AS user_orders
		FROM (
			SELECT oi.product_id, MAX(o.created_at) AS last_at, COUNT(DISTINCT o.id)::bigint AS times_bought
			FROM order_items oi JOIN orders o ON o.id = oi.order_id
			WHERE o.user_id = ? AND o.status = 'delivered' AND oi.product_id IS NOT NULL
			GROUP BY oi.product_id ORDER BY last_at DESC LIMIT ?
		) h
		JOIN products p ON p.id = h.product_id
		JOIN merchants m ON m.id = p.merchant_id
		LEFT JOIN countries mc ON mc.id = m.country_id
		WHERE %s
		ORDER BY h.last_at DESC LIMIT ?`, homeGlobalCond, strings.Join(where, " AND "))
	var rows []homeProduct
	if err := h.db.WithContext(ctx).Raw(sql, args...).Scan(&rows).Error; err != nil {
		return nil, err
	}
	for i := range rows {
		rows[i].Reason = "reorder"
	}
	if rows == nil {
		rows = []homeProduct{}
	}
	return rows, nil
}
