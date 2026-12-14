package restaurant

import (
	"sync"
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

// EnsureDiscoverySchema guarantees runtime tables & default settings from
// migration 000117 exist even if SQL migrations have not been run manually.

var discoverySchemaOnce sync.Once

func EnsureDiscoverySchema(db *gorm.DB) {
	if db == nil {
		return
	}
		discoverySchemaOnce.Do(func() {
stmts := []string{
		`CREATE TABLE IF NOT EXISTS discovery_section_pins (
			id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			section_key VARCHAR(64) NOT NULL,
			item_type   VARCHAR(20) NOT NULL,
			item_id     UUID NOT NULL,
			position    INT NOT NULL DEFAULT 1,
			is_active   BOOLEAN NOT NULL DEFAULT true,
			created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			UNIQUE (section_key, item_type, item_id)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_dsp_section_pos ON discovery_section_pins (section_key, is_active, position)`,
		`CREATE TABLE IF NOT EXISTS discovery_settings (
			key        VARCHAR(64) PRIMARY KEY,
			value      TEXT NOT NULL,
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`INSERT INTO discovery_settings (key, value) VALUES
			('show_sold_badge',         'true'),
			('show_views_badge',        'true'),
			('enable_recommended',      'true'),
			('enable_premium_picks',    'true'),
			('enable_top_trending',     'true'),
			('enable_popular',          'true'),
			('enable_favourite_brands', 'true'),
			('trending_window_hours',   '48')
		ON CONFLICT (key) DO NOTHING`,
		`CREATE TABLE IF NOT EXISTS discovery_view_events (
			id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			target_type VARCHAR(20) NOT NULL,
			target_id   UUID NOT NULL,
			user_id     UUID,
			session_key VARCHAR(120),
			created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE INDEX IF NOT EXISTS idx_dve_target_time ON discovery_view_events (target_type, target_id, created_at DESC)`,
	}
	for _, s := range stmts {
		_ = db.Exec(s).Error
	}

	})
}


type DiscoverySettingsDTO struct {
	ShowSoldBadge         bool `json:"show_sold_badge"`
	ShowViewsBadge        bool `json:"show_views_badge"`
	EnableRecommended     bool `json:"enable_recommended"`
	EnablePremiumPicks    bool `json:"enable_premium_picks"`
	EnableTopTrending     bool `json:"enable_top_trending"`
	EnablePopular         bool `json:"enable_popular"`
	EnableFavouriteBrands bool `json:"enable_favourite_brands"`
	TrendingWindowHours   int  `json:"trending_window_hours"`
}

type DiscoveryPinItemDTO struct {
	ID             uuid.UUID `json:"id"`
	SectionKey     string    `json:"section_key"`
	ItemType       string    `json:"item_type"` // product | merchant
	ItemID         uuid.UUID `json:"item_id"`
	Position       int       `json:"position"`
	Title          string    `json:"title"`
	TitleBn        string    `json:"title_bn"`
	Subtitle       string    `json:"subtitle"`
	Slug           string    `json:"slug"`
	MerchantID     uuid.UUID `json:"merchant_id"`
	MerchantSlug   string    `json:"merchant_slug"`
	ImageURL       string    `json:"image_url"`
	Price          int64     `json:"price,omitempty"`
	CompareAtPrice *int64    `json:"compare_at_price,omitempty"`
	RatingAvg      float64   `json:"rating_avg"`
	RatingCount    int       `json:"rating_count"`
	PrepTimeAvg    int       `json:"prep_time_avg"`
	SoldRecent     int64     `json:"sold_recent"`
	SoldTotal      int64     `json:"sold_total"`
	ViewsRecent    int64     `json:"views_recent"`
	ViewsTotal     int64     `json:"views_total"`
	LikesCount     int64     `json:"likes_count"`
	IsPinned       bool      `json:"is_pinned"`
}

func loadDiscoverySettings(db *gorm.DB) DiscoverySettingsDTO {
	cfg := DiscoverySettingsDTO{
		ShowSoldBadge:         true,
		ShowViewsBadge:        true,
		EnableRecommended:     true,
		EnablePremiumPicks:    true,
		EnableTopTrending:     true,
		EnablePopular:         true,
		EnableFavouriteBrands: true,
		TrendingWindowHours:   48,
	}
	type kv struct {
		Key   string `gorm:"column:key"`
		Value string `gorm:"column:value"`
	}
	var rows []kv
	if err := db.Raw("SELECT key, value FROM discovery_settings").Scan(&rows).Error; err != nil {
		return cfg
	}
	for _, r := range rows {
		v := strings.TrimSpace(strings.ToLower(r.Value))
		switch r.Key {
		case "show_sold_badge":
			cfg.ShowSoldBadge = v != "false"
		case "show_views_badge":
			cfg.ShowViewsBadge = v != "false"
		case "enable_recommended":
			cfg.EnableRecommended = v != "false"
		case "enable_premium_picks":
			cfg.EnablePremiumPicks = v != "false"
		case "enable_top_trending":
			cfg.EnableTopTrending = v != "false"
		case "enable_popular":
			cfg.EnablePopular = v != "false"
		case "enable_favourite_brands":
			cfg.EnableFavouriteBrands = v != "false"
		case "trending_window_hours":
			if hrs, err := strconv.Atoi(v); err == nil && hrs >= 1 && hrs <= 720 {
				cfg.TrendingWindowHours = hrs
			}
		}
	}
	return cfg
}

func buildDiscoveryGeoAndTypeFilter(ctx context.Context, db *gorm.DB, lat, lng, radiusKm float64, hasCoords bool, businessType string) (string, []interface{}) {
	var clauses []string
	var args []interface{}

	if countryID := resolveCountryIDFromCtx(ctx); countryID != nil {
		clauses = append(clauses, "m.country_id = ?")
		args = append(args, *countryID)
	}

	bt := strings.ToLower(strings.TrimSpace(businessType))
	if bt == "" {
		bt = "food"
	}
	if bt != "all" {
		slugs := resolveBusinessTypeSlugs(ctx, db, bt)
		if len(slugs) > 0 {
			clauses = append(clauses, "m.business_type IN ?")
			args = append(args, slugs)
		}
	}

	if hasCoords {
		clauses = append(clauses, "m.location IS NOT NULL AND ST_DWithin(m.location, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography, ? * 1000)")
		args = append(args, lng, lat, radiusKm)
	}

	if len(clauses) == 0 {
		return "", nil
	}
	return " AND " + strings.Join(clauses, " AND "), args
}

func fetchPinnedSectionItems(db *gorm.DB, sectionKey string, windowSince time.Time, extraWhere string, extraArgs []interface{}) []DiscoveryPinItemDTO {
	type pinRow struct {
		PinID    uuid.UUID `gorm:"column:id"`
		ItemType string    `gorm:"column:item_type"`
		ItemID   uuid.UUID `gorm:"column:item_id"`
		Position int       `gorm:"column:position"`
	}
	var pins []pinRow
	if err := db.Raw(`
		SELECT id, item_type, item_id, position
		FROM discovery_section_pins
		WHERE section_key = ? AND is_active = true
		ORDER BY position ASC, created_at ASC
	`, sectionKey).Scan(&pins).Error; err != nil || len(pins) == 0 {
		return []DiscoveryPinItemDTO{}
	}

	out := make([]DiscoveryPinItemDTO, 0, len(pins))
	for _, p := range pins {
		if p.ItemType == "product" {
			var item DiscoveryPinItemDTO
			q := `
				SELECT
					p.id,
					'product' AS item_type,
					p.id AS item_id,
					p.name AS title,
					COALESCE(p.name_bn, '') AS title_bn,
					m.business_name AS subtitle,
					m.slug AS slug,
					m.id AS merchant_id,
					m.slug AS merchant_slug,
					COALESCE(p.image_urls[1], m.cover_image_url, m.logo_url, '') AS image_url,
					p.price,
					p.compare_at_price,
					COALESCE(m.rating_avg, 0) AS rating_avg,
					COALESCE(m.rating_count, 0) AS rating_count,
					COALESCE(p.prep_time_min, m.prep_time_avg, 25) AS prep_time_avg,
					COALESCE((
						SELECT SUM(oi.quantity) FROM order_items oi
						JOIN orders o ON o.id = oi.order_id
						WHERE oi.product_id = p.id AND o.status NOT IN ('cancelled','rejected') AND o.created_at >= ?
					), 0) AS sold_recent,
					COALESCE((
						SELECT SUM(oi.quantity) FROM order_items oi
						JOIN orders o ON o.id = oi.order_id
						WHERE oi.product_id = p.id AND o.status NOT IN ('cancelled','rejected')
					), 0) AS sold_total,
					COALESCE((SELECT COUNT(*) FROM discovery_view_events WHERE target_type='product' AND target_id=p.id AND created_at >= ?), 0) AS views_recent,
					COALESCE((SELECT COUNT(*) FROM discovery_view_events WHERE target_type='product' AND target_id=p.id), 0) AS views_total
				FROM products p
				JOIN merchants m ON m.id = p.merchant_id AND m.deleted_at IS NULL AND m.status = 'active'
				WHERE p.id = ? AND p.deleted_at IS NULL AND p.is_available = true` + extraWhere + `
				LIMIT 1
			`
			qArgs := append([]interface{}{windowSince, windowSince, p.ItemID}, extraArgs...)
			res := db.Raw(q, qArgs...).Scan(&item)
			if res.Error == nil && res.RowsAffected > 0 && item.ID != uuid.Nil {
				item.SectionKey = sectionKey
				item.Position = p.Position
				item.IsPinned = true
				out = append(out, item)
			}
		} else if p.ItemType == "merchant" {
			var item DiscoveryPinItemDTO
			q := `
				SELECT
					m.id,
					'merchant' AS item_type,
					m.id AS item_id,
					m.business_name AS title,
					'' AS title_bn,
					COALESCE(m.description, '') AS subtitle,
					m.slug AS slug,
					m.id AS merchant_id,
					m.slug AS merchant_slug,
					COALESCE(m.cover_image_url, m.logo_url, '') AS image_url,
					COALESCE(m.rating_avg, 0) AS rating_avg,
					COALESCE(m.rating_count, 0) AS rating_count,
					COALESCE(m.prep_time_avg, 25) AS prep_time_avg,
					COALESCE((
						SELECT COUNT(*) FROM orders o
						WHERE o.merchant_id = m.id AND o.status NOT IN ('cancelled','rejected') AND o.created_at >= ?
					), 0) AS sold_recent,
					COALESCE((
						SELECT COUNT(*) FROM orders o
						WHERE o.merchant_id = m.id AND o.status NOT IN ('cancelled','rejected')
					), 0) AS sold_total,
					COALESCE((SELECT COUNT(*) FROM discovery_view_events WHERE target_type='merchant' AND target_id=m.id AND created_at >= ?), 0) AS views_recent,
					COALESCE((SELECT COUNT(*) FROM discovery_view_events WHERE target_type='merchant' AND target_id=m.id), 0) AS views_total,
					COALESCE((SELECT COUNT(*) FROM user_favorites uf WHERE uf.merchant_id = m.id), 0) AS likes_count
				FROM merchants m
				WHERE m.id = ? AND m.deleted_at IS NULL AND m.status = 'active'` + extraWhere + `
				LIMIT 1
			`
			qArgs := append([]interface{}{windowSince, windowSince, p.ItemID}, extraArgs...)
			res := db.Raw(q, qArgs...).Scan(&item)
			if res.Error == nil && res.RowsAffected > 0 && item.ID != uuid.Nil {
				item.SectionKey = sectionKey
				item.Position = p.Position
				item.IsPinned = true
				out = append(out, item)
			}
		}
	}
	return out
}

func mergePinnedFirst(pinned []DiscoveryPinItemDTO, auto []DiscoveryPinItemDTO, limit int) []DiscoveryPinItemDTO {
	seen := make(map[string]bool, len(pinned)+len(auto))
	out := make([]DiscoveryPinItemDTO, 0, limit)
	for _, p := range pinned {
		key := p.ItemType + ":" + p.ItemID.String()
		if !seen[key] {
			seen[key] = true
			out = append(out, p)
		}
	}
	for _, a := range auto {
		if len(out) >= limit {
			break
		}
		key := a.ItemType + ":" + a.ItemID.String()
		if !seen[key] {
			seen[key] = true
			out = append(out, a)
		}
	}
	return out
}

// GetDiscoveryFeed serves the public /restaurants/discovery/feed endpoint combining:
// - Admin settings (badges + section toggles)
// - Admin-only Premium Picks
// - Top Trending (recent 24-48h sold + views, with admin pins first)
// - Popular Restaurants (all-time sold + views + rating, with admin pins first)
// - Global Favourite Brands (top 10 by likes + orders, with admin pins first)
// - Recommended pins (to prepend #1 admin pins on Recommended for You)
func (h *RestaurantHandler) GetDiscoveryFeed(w http.ResponseWriter, r *http.Request) {
	ctx := h.withRequestCountryContext(r)
	db := h.service.GetDB()
	cfg := loadDiscoverySettings(db)

	lat, err1 := strconv.ParseFloat(r.URL.Query().Get("lat"), 64)
	lng, err2 := strconv.ParseFloat(r.URL.Query().Get("lng"), 64)
	hasCoords := err1 == nil && err2 == nil && (lat != 0 || lng != 0) && lat >= -90 && lat <= 90 && lng >= -180 && lng <= 180
	radiusKm, _ := strconv.ParseFloat(r.URL.Query().Get("radius_km"), 64)
	if radiusKm <= 0 {
		radiusKm = 15.0
		var raw string
		if err := db.WithContext(ctx).Raw(
			`SELECT value FROM platform_settings WHERE category = 'delivery-charge' AND key = 'delivery_radius_km' LIMIT 1`,
		).Scan(&raw).Error; err == nil && raw != "" {
			if parsed, err := strconv.ParseFloat(strings.Trim(raw, `"`), 64); err == nil && parsed > 0 {
				radiusKm = parsed
			}
		}
	}
	businessType := r.URL.Query().Get("business_type")
	extraWhere, extraArgs := buildDiscoveryGeoAndTypeFilter(ctx, db, lat, lng, radiusKm, hasCoords, businessType)

	// Country-scoped geo-fallback: when strict radiusKm yields fewer than 4 active merchants
	// in the resolved country, gracefully widen to all active merchants in m.country_id so
	// Premium Picks, Top Trending, Popular, and Top 10 Brands never render empty or 1-card stubs.
	if hasCoords && resolveCountryIDFromCtx(ctx) != nil {
		var localCount int64
		_ = db.WithContext(ctx).Raw(
			`SELECT COUNT(*) FROM merchants m WHERE m.deleted_at IS NULL AND m.status = 'active'`+extraWhere,
			extraArgs...,
		).Scan(&localCount).Error
		if localCount < 4 {
			extraWhere, extraArgs = buildDiscoveryGeoAndTypeFilter(ctx, db, lat, lng, radiusKm, false, businessType)
		}
	}

	distOrderExpr := ""
	var distOrderArgs []interface{}
	if hasCoords {
		distOrderExpr = `, CASE WHEN m.location IS NOT NULL THEN ST_Distance(m.location, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography) ELSE 1e12 END ASC`
		distOrderArgs = []interface{}{lng, lat}
	}

	windowSince := time.Now().Add(-time.Duration(cfg.TrendingWindowHours) * time.Hour)

	// 1. Admin-Only Premium Picks
	var premiumPicks []DiscoveryPinItemDTO
	if cfg.EnablePremiumPicks {
		premiumPicks = fetchPinnedSectionItems(db, "premium_picks", windowSince, extraWhere, extraArgs)
	} else {
		premiumPicks = []DiscoveryPinItemDTO{}
	}

	// 2. Top Trending (Recent 24-48h sales & views) + Admin pins first
	var topTrending []DiscoveryPinItemDTO
	if cfg.EnableTopTrending {
		pinned := fetchPinnedSectionItems(db, "top_trending", windowSince, extraWhere, extraArgs)
		var auto []DiscoveryPinItemDTO
		topQ := `
			SELECT
				m.id,
				'merchant' AS item_type,
				m.id AS item_id,
				m.business_name AS title,
				'' AS title_bn,
				COALESCE(m.description, '') AS subtitle,
				m.slug AS slug,
				m.id AS merchant_id,
				m.slug AS merchant_slug,
				COALESCE(m.cover_image_url, m.logo_url, '') AS image_url,
				COALESCE(m.rating_avg, 0) AS rating_avg,
				COALESCE(m.rating_count, 0) AS rating_count,
				COALESCE(m.prep_time_avg, 25) AS prep_time_avg,
				COALESCE(rec_ord.cnt, 0) AS sold_recent,
				COALESCE(tot_ord.cnt, 0) AS sold_total,
				COALESCE(rec_vw.cnt, 0) AS views_recent,
				COALESCE(tot_vw.cnt, 0) AS views_total
			FROM merchants m
			LEFT JOIN (
				SELECT merchant_id, COUNT(*) AS cnt FROM orders
				WHERE status NOT IN ('cancelled','rejected') AND created_at >= ?
				GROUP BY merchant_id
			) rec_ord ON rec_ord.merchant_id = m.id
			LEFT JOIN (
				SELECT merchant_id, COUNT(*) AS cnt FROM orders
				WHERE status NOT IN ('cancelled','rejected')
				GROUP BY merchant_id
			) tot_ord ON tot_ord.merchant_id = m.id
			LEFT JOIN (
				SELECT target_id, COUNT(*) AS cnt FROM discovery_view_events
				WHERE target_type = 'merchant' AND created_at >= ?
				GROUP BY target_id
			) rec_vw ON rec_vw.target_id = m.id
			LEFT JOIN (
				SELECT target_id, COUNT(*) AS cnt FROM discovery_view_events
				WHERE target_type = 'merchant'
				GROUP BY target_id
			) tot_vw ON tot_vw.target_id = m.id
			WHERE m.deleted_at IS NULL AND m.status = 'active'` + extraWhere + `
			ORDER BY (COALESCE(rec_ord.cnt, 0) * 5 + COALESCE(rec_vw.cnt, 0)) DESC, m.rating_count DESC` + distOrderExpr + `
			LIMIT 12
		`
		topArgs := append([]interface{}{windowSince, windowSince}, extraArgs...)
		topArgs = append(topArgs, distOrderArgs...)
		_ = db.WithContext(ctx).Raw(topQ, topArgs...).Scan(&auto).Error
		topTrending = mergePinnedFirst(pinned, auto, 12)
	} else {
		topTrending = []DiscoveryPinItemDTO{}
	}

	// 3. Popular Restaurants (All-time / monthly sales + views + rating) + Admin pins first
	var popular []DiscoveryPinItemDTO
	if cfg.EnablePopular {
		pinned := fetchPinnedSectionItems(db, "popular_restaurants", windowSince, extraWhere, extraArgs)
		var auto []DiscoveryPinItemDTO
		popQ := `
			SELECT
				m.id,
				'merchant' AS item_type,
				m.id AS item_id,
				m.business_name AS title,
				'' AS title_bn,
				COALESCE(m.description, '') AS subtitle,
				m.slug AS slug,
				m.id AS merchant_id,
				m.slug AS merchant_slug,
				COALESCE(m.cover_image_url, m.logo_url, '') AS image_url,
				COALESCE(m.rating_avg, 0) AS rating_avg,
				COALESCE(m.rating_count, 0) AS rating_count,
				COALESCE(m.prep_time_avg, 25) AS prep_time_avg,
				COALESCE(tot_ord.cnt, 0) AS sold_total,
				COALESCE(tot_vw.cnt, 0) AS views_total
			FROM merchants m
			LEFT JOIN (
				SELECT merchant_id, COUNT(*) AS cnt FROM orders
				WHERE status NOT IN ('cancelled','rejected')
				GROUP BY merchant_id
			) tot_ord ON tot_ord.merchant_id = m.id
			LEFT JOIN (
				SELECT target_id, COUNT(*) AS cnt FROM discovery_view_events
				WHERE target_type = 'merchant'
				GROUP BY target_id
			) tot_vw ON tot_vw.target_id = m.id
			WHERE m.deleted_at IS NULL AND m.status = 'active'` + extraWhere + `
			ORDER BY (COALESCE(tot_ord.cnt, 0) * 3 + COALESCE(tot_vw.cnt, 0) + COALESCE(m.rating_count, 0) * 2) DESC, m.rating_avg DESC` + distOrderExpr + `
			LIMIT 12
		`
		popArgs := append([]interface{}{}, extraArgs...)
		popArgs = append(popArgs, distOrderArgs...)
		_ = db.WithContext(ctx).Raw(popQ, popArgs...).Scan(&auto).Error
		popular = mergePinnedFirst(pinned, auto, 12)
	} else {
		popular = []DiscoveryPinItemDTO{}
	}

	// 4. Global Top 10 Favourite Brands (Likes + Orders) + Admin pins first
	var favouriteBrands []DiscoveryPinItemDTO
	if cfg.EnableFavouriteBrands {
		pinned := fetchPinnedSectionItems(db, "favourite_brands", windowSince, extraWhere, extraArgs)
		var auto []DiscoveryPinItemDTO
		favQ := `
			SELECT
				m.id,
				'merchant' AS item_type,
				m.id AS item_id,
				m.business_name AS title,
				'' AS title_bn,
				COALESCE(m.description, '') AS subtitle,
				m.slug AS slug,
				m.id AS merchant_id,
				m.slug AS merchant_slug,
				COALESCE(m.logo_url, m.cover_image_url, '') AS image_url,
				COALESCE(m.rating_avg, 0) AS rating_avg,
				COALESCE(m.rating_count, 0) AS rating_count,
				COALESCE(m.prep_time_avg, 25) AS prep_time_avg,
				COALESCE(fav.cnt, 0) AS likes_count,
				COALESCE(tot_ord.cnt, 0) AS sold_total,
				COALESCE(tot_vw.cnt, 0) AS views_total
			FROM merchants m
			LEFT JOIN (
				SELECT merchant_id, COUNT(*) AS cnt FROM user_favorites GROUP BY merchant_id
			) fav ON fav.merchant_id = m.id
			LEFT JOIN (
				SELECT merchant_id, COUNT(*) AS cnt FROM orders
				WHERE status NOT IN ('cancelled','rejected')
				GROUP BY merchant_id
			) tot_ord ON tot_ord.merchant_id = m.id
			LEFT JOIN (
				SELECT target_id, COUNT(*) AS cnt FROM discovery_view_events
				WHERE target_type = 'merchant'
				GROUP BY target_id
			) tot_vw ON tot_vw.target_id = m.id
			WHERE m.deleted_at IS NULL AND m.status = 'active'` + extraWhere + `
			ORDER BY (COALESCE(fav.cnt, 0) * 4 + COALESCE(tot_ord.cnt, 0) * 2 + COALESCE(m.rating_avg, 0) * 5) DESC` + distOrderExpr + `
			LIMIT 10
		`
		favArgs := append([]interface{}{}, extraArgs...)
		favArgs = append(favArgs, distOrderArgs...)
		_ = db.WithContext(ctx).Raw(favQ, favArgs...).Scan(&auto).Error
		favouriteBrands = mergePinnedFirst(pinned, auto, 10)
	} else {
		favouriteBrands = []DiscoveryPinItemDTO{}
	}

	// 5. Recommended For You Admin Pins
	recommendedPins := fetchPinnedSectionItems(db, "recommended_for_you", windowSince, extraWhere, extraArgs)

	response.Success(w, http.StatusOK, "Discovery feed retrieved", map[string]interface{}{
		"settings":            cfg,
		"premium_picks":       premiumPicks,
		"top_trending":        topTrending,
		"popular_restaurants": popular,
		"favourite_brands":    favouriteBrands,
		"recommended_pins":    recommendedPins,
	})
}

// RecordDiscoveryView logs a product or merchant view for Trending (48h) & Popular (All-time) counts.
func (h *RestaurantHandler) RecordDiscoveryView(w http.ResponseWriter, r *http.Request) {
	var body struct {
		TargetType string `json:"target_type"` // product | merchant
		TargetID   string `json:"target_id"`
		SessionKey string `json:"session_key"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid body")
		return
	}
	tt := strings.TrimSpace(strings.ToLower(body.TargetType))
	if tt != "product" && tt != "merchant" {
		response.Error(w, http.StatusBadRequest, "target_type must be product or merchant")
		return
	}
	tid, err := uuid.Parse(strings.TrimSpace(body.TargetID))
	if err != nil || tid == uuid.Nil {
		response.Error(w, http.StatusBadRequest, "Invalid target_id")
		return
	}
	var uidPtr *uuid.UUID
	if uid := middleware.GetUserID(r); uid != uuid.Nil {
		uidPtr = &uid
	}
	_ = h.service.GetDB().WithContext(r.Context()).Exec(`
		INSERT INTO discovery_view_events (target_type, target_id, user_id, session_key)
		VALUES (?, ?, ?, ?)
	`, tt, tid, uidPtr, strings.TrimSpace(body.SessionKey)).Error

	response.Success(w, http.StatusOK, "View recorded", nil)
}
