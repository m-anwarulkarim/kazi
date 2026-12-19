package platform

import (
	"sync"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/shared/localize"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

// Homepage composition. The home page is an ordered list of sections stored in `home_sections`;
// admins reorder / hide / add them without a deploy. Public clients read GET /home/sections and
// the store rails (recommended / trending / popular / category) from GET /home/stores.

const (
	homeStoresDefaultLimit = 12
	homeStoresMaxLimit     = 24
	homeCandidatePool      = 150
	homeStoresCacheTTL     = 2 * time.Minute
	homeDefaultRadiusKm    = 15.0
)

// homeSectionTypes is the closed set of section kinds the frontend knows how to render.
var homeSectionTypes = map[string]bool{
	"recommended":       true,
	"services":          true,
	"global_services":   true,
	"ad_slot":           true,
	"collection_teaser": true,
	"category_stores":   true,
	"trending":          true,
	"popular":           true,
	"reorder":           true,
	"trust":             true,
	"deals_rewards":     true,
}

var homeSectionKeyRe = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{1,59}$`)

type homeSection struct {
	ID               uuid.UUID   `json:"id" gorm:"column:id"`
	Key              string      `json:"key" gorm:"column:key"`
	Type             string      `json:"type" gorm:"column:type"`
	TitleEn          string      `json:"title_en" gorm:"column:title_en"`
	TitleBn          string      `json:"title_bn" gorm:"column:title_bn"`
	SubtitleEn       string      `json:"subtitle_en" gorm:"column:subtitle_en"`
	SubtitleBn       string      `json:"subtitle_bn" gorm:"column:subtitle_bn"`
	SortOrder        int         `json:"sort_order" gorm:"column:sort_order"`
	IsActive         bool        `json:"is_active" gorm:"column:is_active"`
	IsSystem         bool        `json:"is_system" gorm:"column:is_system"`
	Config           models.JSON `json:"config" gorm:"column:config"`
	AllowedCountries models.JSON `json:"allowed_countries" gorm:"column:allowed_countries"`
	AllowedCities    models.JSON `json:"allowed_cities" gorm:"column:allowed_cities"`
	Translations     models.JSON `json:"translations,omitempty" gorm:"column:translations"`
	StartsAt         *time.Time  `json:"starts_at,omitempty" gorm:"column:starts_at"`
	EndsAt           *time.Time  `json:"ends_at,omitempty" gorm:"column:ends_at"`
}

const homeSectionCols = `id, key, type, title_en, title_bn, subtitle_en, subtitle_bn, sort_order, is_active, is_system, config, allowed_countries, allowed_cities, translations, starts_at, ends_at`

// EnsureHomeSectionsSchema mirrors migration 000125 and seeds the default layout once (only when empty).

var homeSectionsSchemaOnce sync.Once

func EnsureHomeSectionsSchema(db *gorm.DB) {
	if db == nil {
		return
	}
		homeSectionsSchemaOnce.Do(func() {
stmts := []string{
		`CREATE TABLE IF NOT EXISTS home_sections (
			id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			key               VARCHAR(60) NOT NULL UNIQUE,
			type              VARCHAR(30) NOT NULL,
			title_en          VARCHAR(120) NOT NULL DEFAULT '',
			title_bn          VARCHAR(120) NOT NULL DEFAULT '',
			subtitle_en       VARCHAR(200) NOT NULL DEFAULT '',
			subtitle_bn       VARCHAR(200) NOT NULL DEFAULT '',
			sort_order        INT NOT NULL DEFAULT 100,
			is_active         BOOLEAN NOT NULL DEFAULT true,
			is_system         BOOLEAN NOT NULL DEFAULT false,
			config            JSONB NOT NULL DEFAULT '{}'::jsonb,
			allowed_countries JSONB NOT NULL DEFAULT '[]'::jsonb,
			allowed_cities    JSONB NOT NULL DEFAULT '[]'::jsonb,
			translations      JSONB NOT NULL DEFAULT '{}'::jsonb,
			created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at        TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`ALTER TABLE home_sections ADD COLUMN IF NOT EXISTS translations JSONB NOT NULL DEFAULT '{}'::jsonb`,
		`ALTER TABLE home_sections ADD COLUMN IF NOT EXISTS starts_at TIMESTAMPTZ NULL`,
		`ALTER TABLE home_sections ADD COLUMN IF NOT EXISTS ends_at TIMESTAMPTZ NULL`,
		`CREATE INDEX IF NOT EXISTS idx_home_sections_order ON home_sections (is_active, sort_order)`,
	}
	for _, s := range stmts {
		if err := db.Exec(s).Error; err != nil {
			log.Printf("[home] ensure schema: %v", err)
			return
		}
	}
	// The food page reads ?mode=collection; an earlier seed used ?view=. Repair rows still carrying it.
	if err := db.Exec(`UPDATE home_sections SET config = jsonb_set(config, '{href}', '"/food?mode=collection"'), updated_at = now()
		WHERE config->>'href' = '/food?view=collection'`).Error; err != nil {
		log.Printf("[home] repair collection link: %v", err)
	}
	// Deals & Rewards strip (coupons + mystery-gift banner): admin-togglable, off until an admin turns it on.
	if err := db.Exec(`
		INSERT INTO home_sections (key, type, title_en, title_bn, sort_order, is_active, is_system, config)
		VALUES ('deals-rewards', 'deals_rewards', 'Deals & Rewards', '', 15, false, true, '{}'::jsonb)
		ON CONFLICT (key) DO NOTHING
	`).Error; err != nil {
		log.Printf("[home] seed deals-rewards: %v", err)
	}
	seedHomeLayout(db)

	})
}


type homeSeedRow struct {
	key, typ, en, bn, subEn, subBn, cfg string
	order                               int
}

// homeDefaultLayout is the standard homepage: the Local part (stores near the visitor), then the Global
// part (worldwide products, never repeating a store already shown locally), then the Collection part
// (everything mixed). Each part repeats the same rails.
var homeDefaultLayout = []homeSeedRow{
	{"recommended", "recommended", "Recommended for you", "", "Stores picked from what you like and what is near you", "", `{"limit":12}`, 10},
	{"services", "services", "Everything you need, in one tap", "", "", "", `{}`, 20},
	{"ad-home-1", "ad_slot", "", "", "", "", `{"placement":"banner","limit":3}`, 30},
	{"food-near-you", "category_stores", "Food near you", "", "", "", `{"business_type":"restaurant","limit":12,"href":"/food"}`, 40},
	{"trending", "trending", "Trending this week", "", "", "", `{"limit":12}`, 50},
	{"popular", "popular", "All-time popular", "", "", "", `{"limit":12}`, 60},

	{"global-services", "global_services", "Available Worldwide", "", "", "", `{}`, 70},
	{"global-recommended", "recommended", "Recommended worldwide", "", "Products that ship to you from beyond your area", "", `{"scope":"global","limit":12}`, 80},
	{"global-food", "category_stores", "Food from around the world", "", "", "", `{"scope":"global","business_type":"restaurant","limit":12,"href":"/food?mode=global"}`, 90},
	{"global-trending", "trending", "Trending worldwide", "", "", "", `{"scope":"global","limit":12}`, 100},
	{"global-popular", "popular", "Worldwide favourites", "", "", "", `{"scope":"global","limit":12}`, 110},

	{"collection", "collection_teaser", "Collection — every product in one place", "", "Local stores and worldwide shipping together", "", `{"href":"/food?mode=collection"}`, 120},
	{"collection-recommended", "recommended", "Picked for you", "", "", "", `{"scope":"collection","limit":12}`, 130},
	{"collection-food", "category_stores", "Food, everywhere", "", "", "", `{"scope":"collection","business_type":"restaurant","limit":12,"href":"/food?mode=collection"}`, 140},
	{"collection-trending", "trending", "Trending in the collection", "", "", "", `{"scope":"collection","limit":12}`, 150},
	{"collection-popular", "popular", "Collection favourites", "", "", "", `{"scope":"collection","limit":12}`, 160},

	{"ad-home-2", "ad_slot", "", "", "", "", `{"placement":"featured","limit":3}`, 170},
	{"trust", "trust", "", "", "", "", `{}`, 180},
}

// seedHomeLayout installs the default layout. It runs once: while the marker row (global-popular) is absent it
// adds the missing rows and puts the built-in rows in the standard order. After that, the admin owns the order.
func seedHomeLayout(db *gorm.DB) {
	var marker int64
	if err := db.Raw(`SELECT COUNT(*) FROM home_sections WHERE key = 'global-popular'`).Scan(&marker).Error; err != nil || marker > 0 {
		return
	}
	for _, s := range homeDefaultLayout {
		if err := db.Exec(`INSERT INTO home_sections (key, type, title_en, title_bn, subtitle_en, subtitle_bn, sort_order, config, is_system)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?::jsonb, true)
			ON CONFLICT (key) DO UPDATE SET sort_order = EXCLUDED.sort_order, updated_at = now() WHERE home_sections.is_system = true`,
			s.key, s.typ, s.en, s.bn, s.subEn, s.subBn, s.order, s.cfg).Error; err != nil {
			log.Printf("[home] seed %s: %v", s.key, err)
		}
	}
}

// RegisterHomeRoutes mounts /home: public reads and admin-only management.
func (h *Handler) RegisterHomeRoutes(r chi.Router, authMw, optionalAuthMw func(http.Handler) http.Handler) {
	r.Group(func(p chi.Router) {
		if optionalAuthMw != nil {
			p.Use(optionalAuthMw)
		}
		p.Get("/sections", h.HomePublicSections)
		p.Get("/stores", h.HomeStores)
		p.Get("/products", h.HomeProducts)
	})

	r.Route("/admin/sections", func(a chi.Router) {
		a.Use(authMw, middleware.RequireRole("admin", "super_admin"))
		a.Get("/", h.HomeAdminList)
		a.Post("/", h.HomeAdminCreate)
		a.Put("/reorder", h.HomeAdminReorder)
		a.Put("/{id}", h.HomeAdminUpdate)
		a.Patch("/{id}/toggle", h.HomeAdminToggle)
		a.Delete("/{id}", h.HomeAdminRemove)
	})
}

// ── public: section list ────────────────────────────────────────────

func (h *Handler) HomePublicSections(w http.ResponseWriter, r *http.Request) {
	country := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("country")))
	city := strings.TrimSpace(r.URL.Query().Get("city"))

	var rows []homeSection
	if err := h.db.WithContext(r.Context()).Raw(
		`SELECT ` + homeSectionCols + ` FROM home_sections WHERE is_active = true AND (starts_at IS NULL OR starts_at <= NOW()) AND (ends_at IS NULL OR ends_at >= NOW()) ORDER BY sort_order ASC, created_at ASC`).Scan(&rows).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load home sections")
		return
	}
	out := make([]homeSection, 0, len(rows))
	for _, s := range rows {
		countries := parseServiceRegionList(s.AllowedCountries)
		cities := parseServiceRegionList(s.AllowedCities)
		if len(countries) > 0 && !matchesServiceRegion(countries, country, false) {
			continue
		}
		if len(cities) > 0 && !matchesServiceRegion(cities, city, true) {
			continue
		}
		out = append(out, s)
	}
	w.Header().Set("Cache-Control", "public, max-age=60, stale-while-revalidate=120")
	response.Success(w, http.StatusOK, "Home sections", out)
}

// ── public: store rails ─────────────────────────────────────────────

type homeStore struct {
	ID          uuid.UUID `json:"id" gorm:"column:id"`
	Name        string    `json:"name" gorm:"column:name"`
	Slug        string    `json:"slug" gorm:"column:slug"`
	LogoURL     string    `json:"logo_url" gorm:"column:logo_url"`
	CoverURL    string    `json:"cover_url" gorm:"column:cover_url"`
	RatingAvg   float64   `json:"rating_avg" gorm:"column:rating_avg"`
	RatingCount int64     `json:"rating_count" gorm:"column:rating_count"`
	BusinessTyp string    `json:"business_type" gorm:"column:business_type"`
	TypeLabelEn string    `json:"type_label_en" gorm:"column:type_label_en"`
	TypeLabelBn string    `json:"type_label_bn" gorm:"column:type_label_bn"`
	DistanceKm  *float64  `json:"distance_km" gorm:"column:distance_km"`
	RecentOrder int64     `json:"-" gorm:"column:recent_orders"`
	TotalOrders int64     `json:"-" gorm:"column:total_orders"`
	UserOrders  int64     `json:"-" gorm:"column:user_orders"`
	Reason      string    `json:"reason,omitempty" gorm:"-"`
}

func validGeo(lat, lng float64) bool {
	return !(lat == 0 && lng == 0) && lat >= -90 && lat <= 90 && lng >= -180 && lng <= 180
}

// homeRadiusKm reads the same admin setting the ad server uses.
func (h *Handler) homeRadiusKm(ctx context.Context) float64 {
	raw := h.deliverySetting(ctx, "delivery-charge.max_delivery_radius_km")
	if v, err := strconv.ParseFloat(strings.Trim(raw, `" `), 64); err == nil && v > 0 {
		return v
	}
	return homeDefaultRadiusKm
}

// resolveHomeCountry returns the active country ID and cache key segment from an explicit
// ?country= query param or middleware.GeoContext (skipping IsGlobal super_admin requests).
func (h *Handler) resolveHomeCountry(r *http.Request) (*uuid.UUID, string) {
	if cc := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("country"))); cc != "" && cc != "ALL" && cc != "GLOBAL" {
		var id uuid.UUID
		if err := h.db.WithContext(r.Context()).Raw(
			`SELECT id FROM countries WHERE UPPER(code) = ? AND deleted_at IS NULL LIMIT 1`, cc,
		).Scan(&id).Error; err == nil && id != uuid.Nil {
			return &id, cc
		}
	}
	if gc := middleware.GetGeoContext(r); gc != nil && !gc.IsGlobal && gc.CountryID != uuid.Nil {
		id := gc.CountryID
		key := strings.ToUpper(strings.TrimSpace(gc.CountryCode))
		if key == "" {
			key = id.String()
		}
		return &id, key
	}
	return nil, "any"
}

// homeCandidates returns active stores near the point (or top-rated when there is no location),
// each with the user's own delivered-order count and 7-day / lifetime order counts.
// When countryID is set, results are strictly scoped to m.country_id and gracefully fall back
// to country-wide active stores if fewer than 4 match within the strict delivery radius.
func (h *Handler) homeCandidates(ctx context.Context, lat, lng float64, hasGeo bool, radius float64, businessType string, countryID *uuid.UUID, userID *uuid.UUID) ([]homeStore, error) {
	queryStores := func(applyRadius bool) ([]homeStore, error) {
		args := []interface{}{}
		dist := `NULL::float8`
		if hasGeo {
			dist = `CASE WHEN m.location IS NOT NULL THEN ST_Distance(m.location, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography) / 1000.0 ELSE NULL::float8 END`
			args = append(args, lng, lat)
		}
		where := []string{`m.status = 'active'`, `m.deleted_at IS NULL`}
		if countryID != nil {
			where = append(where, `m.country_id = ?`)
			args = append(args, *countryID)
		}
		if businessType != "" {
			cond, bargs := homeBusinessTypeCond("m.business_type", businessType)
			where = append(where, cond)
			args = append(args, bargs...)
		}
		if hasGeo && applyRadius {
			where = append(where, `m.location IS NOT NULL AND ST_DWithin(m.location, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography, ?)`)
			args = append(args, lng, lat, radius*1000)
		}
		userJoin := `LEFT JOIN LATERAL (SELECT 0::bigint AS cnt) uo ON true`
		if userID != nil {
			userJoin = `LEFT JOIN LATERAL (SELECT COUNT(*)::bigint AS cnt FROM orders ox WHERE ox.user_id = ? AND ox.merchant_id = c.id AND ox.status = 'delivered') uo ON true`
		}

		sql := fmt.Sprintf(`
		WITH cand AS (
			SELECT m.id, m.business_name AS name, m.slug,
			       COALESCE(m.logo_url, '') AS logo_url, COALESCE(m.cover_image_url, '') AS cover_url,
			       COALESCE(m.rating_avg, 0)::float8 AS rating_avg, COALESCE(m.rating_count, 0)::bigint AS rating_count,
			       COALESCE(m.business_type, '') AS business_type,
			       COALESCE(bt.label_en, m.business_type, '') AS type_label_en,
			       COALESCE(NULLIF(bt.label_bn, ''), bt.label_en, m.business_type, '') AS type_label_bn,
			       %s AS distance_km
			FROM merchants m
			LEFT JOIN business_types bt ON bt.slug = m.business_type
			WHERE %s
			ORDER BY distance_km ASC NULLS LAST, m.rating_avg DESC
			LIMIT %d
		)
		SELECT c.*, COALESCE(r.recent, 0) AS recent_orders, COALESCE(r.total, 0) AS total_orders, COALESCE(uo.cnt, 0) AS user_orders
		FROM cand c
		LEFT JOIN LATERAL (
			SELECT COUNT(*) FILTER (WHERE o.created_at > now() - interval '7 days')::bigint AS recent, COUNT(*)::bigint AS total
			FROM orders o WHERE o.merchant_id = c.id AND o.status = 'delivered'
		) r ON true
		%s`, dist, strings.Join(where, " AND "), homeCandidatePool, userJoin)
		if userID != nil {
			args = append(args, *userID)
		}
		var rows []homeStore
		if err := h.db.WithContext(ctx).Raw(sql, args...).Scan(&rows).Error; err != nil {
			return nil, err
		}
		return rows, nil
	}

	rows, err := queryStores(hasGeo)
	if err != nil {
		return nil, err
	}
	if hasGeo && countryID != nil && len(rows) < 4 {
		if fbRows, fbErr := queryStores(false); fbErr == nil && len(fbRows) > 0 {
			seen := make(map[uuid.UUID]bool, len(rows))
			for _, s := range rows {
				seen[s.ID] = true
			}
			for _, s := range fbRows {
				if len(rows) >= homeCandidatePool {
					break
				}
				if !seen[s.ID] {
					seen[s.ID] = true
					rows = append(rows, s)
				}
			}
		}
	}
	return rows, nil
}

func homeScore(s homeStore, radius float64) float64 {
	rating := math.Min(s.RatingAvg/5.0, 1)
	volume := math.Min(math.Log1p(float64(s.RatingCount))/math.Log1p(500), 1)
	near := 0.5
	if s.DistanceKm != nil && radius > 0 {
		near = math.Max(0, 1-*s.DistanceKm/radius)
	}
	repeat := math.Min(float64(s.UserOrders), 5) / 5.0
	return rating*0.45 + volume*0.15 + near*0.25 + repeat*0.6
}

// homeRecommend picks stores for the "Recommended for you" rail.
// Known customers: stores of the types they order most come first, their own repeat stores first within a type.
// New customers (no history): the best few stores of every type nearby, so they see what exists.
func homeRecommend(cands []homeStore, radius float64, limit int) []homeStore {
	byType := map[string][]homeStore{}
	typeAffinity := map[string]int64{}
	for _, s := range cands {
		byType[s.BusinessTyp] = append(byType[s.BusinessTyp], s)
		typeAffinity[s.BusinessTyp] += s.UserOrders
	}
	types := make([]string, 0, len(byType))
	for t := range byType {
		types = append(types, t)
	}
	known := false
	for _, a := range typeAffinity {
		if a > 0 {
			known = true
			break
		}
	}
	sort.SliceStable(types, func(i, j int) bool {
		a, b := types[i], types[j]
		if known && typeAffinity[a] != typeAffinity[b] {
			return typeAffinity[a] > typeAffinity[b]
		}
		if len(byType[a]) != len(byType[b]) {
			return len(byType[a]) > len(byType[b])
		}
		return a < b
	})
	for t := range byType {
		list := byType[t]
		sort.SliceStable(list, func(i, j int) bool { return homeScore(list[i], radius) > homeScore(list[j], radius) })
	}

	quota := func(rank int) int {
		if !known {
			return 2
		}
		switch rank {
		case 0:
			return 4
		case 1:
			return 3
		case 2:
			return 2
		}
		return 1
	}
	out := make([]homeStore, 0, limit)
	for rank, t := range types {
		q := quota(rank)
		for i := 0; i < q && i < len(byType[t]) && len(out) < limit; i++ {
			s := byType[t][i]
			switch {
			case s.UserOrders > 0:
				s.Reason = "reorder"
			case known && typeAffinity[t] > 0:
				s.Reason = "your_type"
			default:
				s.Reason = "top_nearby"
			}
			out = append(out, s)
		}
	}
	return out
}

func (h *Handler) HomeStores(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	mode := strings.ToLower(strings.TrimSpace(q.Get("mode")))
	switch mode {
	case "recommended", "trending", "popular", "category":
	default:
		response.Error(w, http.StatusBadRequest, "mode must be recommended, trending, popular or category")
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
	if uid := middleware.GetUserID(r); uid != uuid.Nil && mode == "recommended" {
		u := uid
		userID = &u
	}

	ctx := r.Context()
	countryID, countryKey := h.resolveHomeCountry(r)
	// Shared rails are identical for everyone in the same ~1 km cell: cache them briefly.
	cacheKey := ""
	if h.rdb != nil && userID == nil {
		cacheKey = fmt.Sprintf("home:stores:%s:%s:%s:%.2f:%.2f:%t:%d", countryKey, mode, businessType, lat, lng, hasGeo, limit)
		if raw, err := h.rdb.Get(ctx, cacheKey).Bytes(); err == nil && len(raw) > 0 {
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("X-Cache", "HIT")
			_, _ = w.Write(raw)
			return
		}
	}

	radius := h.homeRadiusKm(ctx)
	cands, err := h.homeCandidates(ctx, lat, lng, hasGeo, radius, businessType, countryID, userID)
	if err != nil {
		log.Printf("[home] stores %s: %v", mode, err)
		response.Error(w, http.StatusInternalServerError, "Failed to load stores")
		return
	}

	var out []homeStore
	switch mode {
	case "recommended":
		out = homeRecommend(cands, radius, limit)
	case "trending":
		sort.SliceStable(cands, func(i, j int) bool {
			if cands[i].RecentOrder != cands[j].RecentOrder {
				return cands[i].RecentOrder > cands[j].RecentOrder
			}
			return cands[i].RatingAvg > cands[j].RatingAvg
		})
		out = homeTake(cands, limit, func(s homeStore) bool { return s.RecentOrder > 0 })
	case "popular":
		sort.SliceStable(cands, func(i, j int) bool {
			if cands[i].TotalOrders != cands[j].TotalOrders {
				return cands[i].TotalOrders > cands[j].TotalOrders
			}
			return cands[i].RatingAvg*float64(cands[i].RatingCount) > cands[j].RatingAvg*float64(cands[j].RatingCount)
		})
		out = homeTake(cands, limit, func(s homeStore) bool { return s.TotalOrders > 0 || s.RatingCount > 0 })
	default: // category
		sort.SliceStable(cands, func(i, j int) bool { return homeScore(cands[i], radius) > homeScore(cands[j], radius) })
		out = homeTake(cands, limit, nil)
	}
	if out == nil {
		out = []homeStore{}
	}

	body, _ := json.Marshal(map[string]interface{}{"success": true, "message": "Stores", "data": out})
	if cacheKey != "" {
		_ = h.rdb.Set(ctx, cacheKey, body, homeStoresCacheTTL).Err()
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(body)
}

func homeTake(list []homeStore, limit int, keep func(homeStore) bool) []homeStore {
	out := make([]homeStore, 0, limit)
	for _, s := range list {
		if keep != nil && !keep(s) {
			continue
		}
		out = append(out, s)
		if len(out) >= limit {
			break
		}
	}
	return out
}

// ── admin management ────────────────────────────────────────────────

type homeSectionInput struct {
	Key              *string          `json:"key"`
	Type             *string          `json:"type"`
	Title            *string          `json:"title"`
	TitleEn          *string          `json:"title_en"`
	TitleBn          *string          `json:"title_bn"`
	Subtitle         *string          `json:"subtitle"`
	SubtitleEn       *string          `json:"subtitle_en"`
	SubtitleBn       *string          `json:"subtitle_bn"`
	Translations     json.RawMessage  `json:"translations,omitempty"`
	SortOrder        *int             `json:"sort_order"`
	IsActive         *bool            `json:"is_active"`
	Config           *json.RawMessage `json:"config"`
	AllowedCountries *[]string        `json:"allowed_countries"`
	AllowedCities    *[]string        `json:"allowed_cities"`
	StartsAt         *string          `json:"starts_at"`
	EndsAt           *string          `json:"ends_at"`
}

func parseOptionalScheduleTime(raw *string) (*time.Time, bool, error) {
	if raw == nil {
		return nil, false, nil
	}
	s := strings.TrimSpace(*raw)
	if s == "" {
		return nil, true, nil
	}
	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04:05", "2006-01-02T15:04"} {
		if t, err := time.Parse(layout, s); err == nil {
			u := t.UTC()
			return &u, true, nil
		}
	}
	return nil, true, fmt.Errorf("invalid timestamp format: %s", s)
}

// validateHomeConfig checks a section's config against its type and returns a normalized copy.
func validateHomeConfig(typ string, raw json.RawMessage) (json.RawMessage, string) {
	if len(raw) == 0 {
		raw = json.RawMessage(`{}`)
	}
	if len(raw) > 4096 {
		return nil, "config is too large"
	}
	var cfg map[string]interface{}
	if err := json.Unmarshal(raw, &cfg); err != nil || cfg == nil {
		return nil, "config must be a JSON object"
	}
	intIn := func(key string, lo, hi int) (string, bool) {
		v, ok := cfg[key]
		if !ok {
			return "", true
		}
		f, isNum := v.(float64)
		if !isNum || f != math.Trunc(f) || int(f) < lo || int(f) > hi {
			return fmt.Sprintf("%s must be a whole number between %d and %d", key, lo, hi), false
		}
		return "", true
	}
	switch typ {
	case "recommended", "trending", "popular", "category_stores":
		if msg, ok := intIn("limit", 4, homeStoresMaxLimit); !ok {
			return nil, msg
		}
		if v, present := cfg["scope"]; present {
			sc, _ := v.(string)
			if sc != "local" && sc != "global" && sc != "collection" {
				return nil, "scope must be local, global or collection"
			}
		}
	}
	switch typ {
	case "recommended", "trending", "popular", "category_stores":
		// the admin chooses whether the rail lists stores, products, or both tabs
		if v, present := cfg["cards"]; present {
			cd, _ := v.(string)
			if cd != "stores" && cd != "products" && cd != "products_and_stores" {
				return nil, "cards must be stores, products, or products_and_stores"
			}
		}
	case "reorder":
		// "Order again" lists what the signed-in customer bought before, so it has no scope, category or card type
		if msg, ok := intIn("limit", 4, homeStoresMaxLimit); !ok {
			return nil, msg
		}
	}
	switch typ {
	case "category_stores":
		bt, _ := cfg["business_type"].(string)
		if strings.TrimSpace(bt) == "" || len(bt) > 50 {
			return nil, "category sections need a business_type"
		}
	case "ad_slot":
		pl, _ := cfg["placement"].(string)
		if pl != "banner" && pl != "featured" {
			return nil, "ad slots need placement banner or featured"
		}
		if msg, ok := intIn("limit", 1, 5); !ok {
			return nil, msg
		}
	}
	if href, ok := cfg["href"].(string); ok && href != "" && (!strings.HasPrefix(href, "/") || strings.HasPrefix(href, "//")) {
		return nil, "href must be a site-relative path starting with /"
	}
	out, _ := json.Marshal(cfg)
	return out, ""
}

func regionJSON(list *[]string) models.JSON {
	if list == nil {
		return nil
	}
	clean := make([]string, 0, len(*list))
	for _, v := range *list {
		if t := strings.TrimSpace(v); t != "" && len(t) <= 80 {
			clean = append(clean, t)
		}
	}
	b, _ := json.Marshal(clean)
	return models.JSON(b)
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func (h *Handler) HomeAdminList(w http.ResponseWriter, r *http.Request) {
	var rows []homeSection
	if err := h.db.WithContext(r.Context()).Raw(
		`SELECT ` + homeSectionCols + ` FROM home_sections ORDER BY sort_order ASC, created_at ASC`).Scan(&rows).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load home sections")
		return
	}
	if rows == nil {
		rows = []homeSection{}
	}
	response.Success(w, http.StatusOK, "Home sections", rows)
}

func (h *Handler) HomeAdminCreate(w http.ResponseWriter, r *http.Request) {
	var in homeSectionInput
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&in); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request")
		return
	}
	if in.Key == nil || !homeSectionKeyRe.MatchString(strings.TrimSpace(*in.Key)) {
		response.Error(w, http.StatusBadRequest, "key must be 2-60 characters: lowercase letters, digits, - or _")
		return
	}
	if in.Type == nil || !homeSectionTypes[*in.Type] {
		response.Error(w, http.StatusBadRequest, "Unknown section type")
		return
	}
	var cfgRaw json.RawMessage
	if in.Config != nil {
		cfgRaw = *in.Config
	}
	cfg, msg := validateHomeConfig(*in.Type, cfgRaw)
	if msg != "" {
		response.Error(w, http.StatusBadRequest, msg)
		return
	}
	order := 100
	if in.SortOrder != nil {
		order = *in.SortOrder
	}
	active := true
	if in.IsActive != nil {
		active = *in.IsActive
	}
	countries, cities := regionJSON(in.AllowedCountries), regionJSON(in.AllowedCities)
	if countries == nil {
		countries = models.JSON(`[]`)
	}
	if cities == nil {
		cities = models.JSON(`[]`)
	}
	primaryTitle := strings.TrimSpace(deref(in.Title))
	if primaryTitle == "" {
		primaryTitle = strings.TrimSpace(deref(in.TitleEn))
	}
	primarySubtitle := strings.TrimSpace(deref(in.Subtitle))
	if primarySubtitle == "" {
		primarySubtitle = strings.TrimSpace(deref(in.SubtitleEn))
	}
	titleBn := localize.ResolveBnField(primaryTitle, deref(in.TitleBn), "", false)
	subtitleBn := localize.ResolveBnField(primarySubtitle, deref(in.SubtitleBn), "", false)
	translations := localize.MergeTranslation(nil, map[string]string{
		"title":    primaryTitle,
		"subtitle": primarySubtitle,
	}, in.Translations)

	startsAt, _, err := parseOptionalScheduleTime(in.StartsAt)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid starts_at timestamp")
		return
	}
	endsAt, _, err := parseOptionalScheduleTime(in.EndsAt)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid ends_at timestamp")
		return
	}
	if startsAt != nil && endsAt != nil && endsAt.Before(*startsAt) {
		response.Error(w, http.StatusBadRequest, "ends_at must be after starts_at")
		return
	}

	var created homeSection
	err = h.db.WithContext(r.Context()).Raw(`
		INSERT INTO home_sections (key, type, title_en, title_bn, subtitle_en, subtitle_bn, sort_order, is_active, config, allowed_countries, allowed_cities, translations, starts_at, ends_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?::jsonb, ?::jsonb, ?::jsonb, ?::jsonb, ?, ?)
		RETURNING `+homeSectionCols,
		strings.TrimSpace(*in.Key), *in.Type,
		truncateRunes(primaryTitle, 120), truncateRunes(titleBn, 120),
		truncateRunes(primarySubtitle, 200), truncateRunes(subtitleBn, 200),
		order, active, string(cfg), string(countries), string(cities), string(translations), startsAt, endsAt).Scan(&created).Error
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") {
			response.Error(w, http.StatusConflict, "A section with this key already exists")
			return
		}
		log.Printf("[home] create: %v", err)
		response.Error(w, http.StatusInternalServerError, "Failed to create section")
		return
	}
	h.writeAudit(r, "home_section.create", "home_section", created.ID.String(), map[string]interface{}{"key": created.Key, "type": created.Type})
	response.Success(w, http.StatusCreated, "Section created", created)
}

func (h *Handler) HomeAdminUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid id")
		return
	}
	var in homeSectionInput
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&in); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request")
		return
	}
	var cur homeSection
	if err := h.db.WithContext(r.Context()).Raw(`SELECT `+homeSectionCols+` FROM home_sections WHERE id = ?`, id).Scan(&cur).Error; err != nil || cur.ID == uuid.Nil {
		response.Error(w, http.StatusNotFound, "Section not found")
		return
	}
	// key and type are fixed after creation (the frontend and saved links depend on them)
	set := map[string]interface{}{"updated_at": time.Now()}
	if in.Config != nil {
		cfg, msg := validateHomeConfig(cur.Type, *in.Config)
		if msg != "" {
			response.Error(w, http.StatusBadRequest, msg)
			return
		}
		set["config"] = gorm.Expr("?::jsonb", string(cfg))
	}
	transFields := map[string]string{}
	hasTitle := in.Title != nil || in.TitleEn != nil
	primaryTitle := ""
	if in.Title != nil {
		primaryTitle = strings.TrimSpace(*in.Title)
	} else if in.TitleEn != nil {
		primaryTitle = strings.TrimSpace(*in.TitleEn)
	}
	if hasTitle {
		set["title_en"] = truncateRunes(primaryTitle, 120)
		transFields["title"] = primaryTitle
	}
	if hasTitle || in.TitleBn != nil {
		resolvedTitleBn := localize.ResolveBnField(primaryTitle, deref(in.TitleBn), cur.TitleBn, true)
		set["title_bn"] = truncateRunes(resolvedTitleBn, 120)
	}

	hasSubtitle := in.Subtitle != nil || in.SubtitleEn != nil
	primarySubtitle := ""
	if in.Subtitle != nil {
		primarySubtitle = strings.TrimSpace(*in.Subtitle)
	} else if in.SubtitleEn != nil {
		primarySubtitle = strings.TrimSpace(*in.SubtitleEn)
	}
	if hasSubtitle {
		set["subtitle_en"] = truncateRunes(primarySubtitle, 200)
		transFields["subtitle"] = primarySubtitle
	}
	if hasSubtitle || in.SubtitleBn != nil {
		resolvedSubtitleBn := localize.ResolveBnField(primarySubtitle, deref(in.SubtitleBn), cur.SubtitleBn, true)
		set["subtitle_bn"] = truncateRunes(resolvedSubtitleBn, 200)
	}

	if len(transFields) > 0 || len(in.Translations) > 0 {
		merged := localize.MergeTranslation([]byte(cur.Translations), transFields, in.Translations)
		set["translations"] = gorm.Expr("?::jsonb", string(merged))
	}
	if in.SortOrder != nil {
		set["sort_order"] = *in.SortOrder
	}
	if in.IsActive != nil {
		set["is_active"] = *in.IsActive
	}
	if c := regionJSON(in.AllowedCountries); c != nil {
		set["allowed_countries"] = gorm.Expr("?::jsonb", string(c))
	}
	if c := regionJSON(in.AllowedCities); c != nil {
		set["allowed_cities"] = gorm.Expr("?::jsonb", string(c))
	}
	if ts, provided, perr := parseOptionalScheduleTime(in.StartsAt); perr != nil {
		response.Error(w, http.StatusBadRequest, "Invalid starts_at timestamp")
		return
	} else if provided {
		set["starts_at"] = ts
	}
	if ts, provided, perr := parseOptionalScheduleTime(in.EndsAt); perr != nil {
		response.Error(w, http.StatusBadRequest, "Invalid ends_at timestamp")
		return
	} else if provided {
		set["ends_at"] = ts
	}
	if err := h.db.WithContext(r.Context()).Table("home_sections").Where("id = ?", id).Updates(set).Error; err != nil {
		log.Printf("[home] update: %v", err)
		response.Error(w, http.StatusInternalServerError, "Failed to update section")
		return
	}
	h.writeAudit(r, "home_section.update", "home_section", id.String(), map[string]interface{}{"key": cur.Key})
	var updated homeSection
	_ = h.db.WithContext(r.Context()).Raw(`SELECT `+homeSectionCols+` FROM home_sections WHERE id = ?`, id).Scan(&updated).Error
	response.Success(w, http.StatusOK, "Section updated", updated)
}

func (h *Handler) HomeAdminToggle(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid id")
		return
	}
	var active bool
	res := h.db.WithContext(r.Context()).Raw(
		`UPDATE home_sections SET is_active = NOT is_active, updated_at = now() WHERE id = ? RETURNING is_active`, id).Scan(&active)
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Section not found")
		return
	}
	h.writeAudit(r, "home_section.toggle", "home_section", id.String(), map[string]interface{}{"is_active": active})
	response.Success(w, http.StatusOK, "Section toggled", map[string]interface{}{"id": id, "is_active": active})
}

func (h *Handler) HomeAdminReorder(w http.ResponseWriter, r *http.Request) {
	var in struct {
		IDs []uuid.UUID `json:"ids"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&in); err != nil || len(in.IDs) == 0 || len(in.IDs) > 200 {
		response.Error(w, http.StatusBadRequest, "ids must be a non-empty list of section ids")
		return
	}
	err := h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		for i, id := range in.IDs {
			if err := tx.Exec(`UPDATE home_sections SET sort_order = ?, updated_at = now() WHERE id = ?`, (i+1)*10, id).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		log.Printf("[home] reorder: %v", err)
		response.Error(w, http.StatusInternalServerError, "Failed to reorder sections")
		return
	}
	h.writeAudit(r, "home_section.reorder", "home_section", "", map[string]interface{}{"count": len(in.IDs)})
	response.Success(w, http.StatusOK, "Sections reordered", map[string]interface{}{"count": len(in.IDs)})
}

func (h *Handler) HomeAdminRemove(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid id")
		return
	}
	var cur homeSection
	if err := h.db.WithContext(r.Context()).Raw(`SELECT `+homeSectionCols+` FROM home_sections WHERE id = ?`, id).Scan(&cur).Error; err != nil || cur.ID == uuid.Nil {
		response.Error(w, http.StatusNotFound, "Section not found")
		return
	}
	if cur.IsSystem {
		response.Error(w, http.StatusConflict, "Built-in sections cannot be removed; hide them instead")
		return
	}
	if err := h.db.WithContext(r.Context()).Exec(`DELETE FROM home_sections WHERE id = ? AND is_system = false`, id).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to remove section")
		return
	}
	h.writeAudit(r, "home_section.remove", "home_section", id.String(), map[string]interface{}{"key": cur.Key})
	response.Success(w, http.StatusOK, "Section removed", map[string]interface{}{"id": id})
}
