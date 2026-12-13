// service_search.go implements merchant and product search, query normalization, fallback terms, and discovery ranking.
package restaurant

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/search"
	"gorm.io/gorm"
)

// searchGeoCtxKey carries the request's resolved GeoContext into the search
// service layer without changing every search function's signature. Handlers
// should call withSearchGeo(ctx, r) once at the top; searchMerchantsTerm/
// searchProductsTerm/attachProductCurrency read it via searchGeoFromContext.
// Falls back to the zero value (no country scoping, 0,0 coords, no currency
// override) when a caller never wired it — e.g. internal fallback searches
// that already received ctx from a wired parent call, which is the normal
// case since context.Context carries the value through nested calls.
type searchGeoCtxKey struct{}

type searchGeo struct {
	CountryID uuid.UUID
	Lat, Lng  *float64
	Currency  string
}

// withSearchGeo attaches the request's resolved country/zone/coords to ctx so
// every search query below can scope by country and default to the viewer's
// own location/currency instead of a hardcoded Dhaka coordinate and BDT.
func withSearchGeo(ctx context.Context, r *http.Request) context.Context {
	gc := middleware.GetGeoContext(r)
	if gc == nil {
		return ctx
	}
	g := searchGeo{CountryID: gc.CountryID, Lat: gc.Lat, Lng: gc.Lng}
	if gc.Country != nil {
		if gc.Country.CurrencyCode != "" {
			g.Currency = gc.Country.CurrencyCode
		} else {
			g.Currency = gc.Country.Currency
		}
	}
	return context.WithValue(ctx, searchGeoCtxKey{}, g)
}

func searchGeoFromContext(ctx context.Context) searchGeo {
	if g, ok := ctx.Value(searchGeoCtxKey{}).(searchGeo); ok {
		return g
	}
	return searchGeo{}
}

// nullableUUID returns nil for uuid.Nil (so "col IS NULL OR col = ?"-style SQL
// skips the filter) and the UUID's string form otherwise — used wherever
// country scoping should apply only once GeoContextMiddleware has actually
// resolved a country, rather than silently matching nothing (or everything).
func nullableUUID(id uuid.UUID) interface{} {
	if id == uuid.Nil {
		return nil
	}
	return id.String()
}

func (s *restaurantService) searchMerchantsTerm(ctx context.Context, query string, limit, offset int, coords ...float64) (*search.SearchResult, error) {
	if limit <= 0 {
		limit = 10
	}
	geo := searchGeoFromContext(ctx)
	var lat, lng float64
	if geo.Lat != nil && geo.Lng != nil {
		lat, lng = *geo.Lat, *geo.Lng
	}
	if len(coords) >= 2 && (coords[0] != 0 || coords[1] != 0) {
		lat = coords[0]
		lng = coords[1]
	}

	// Read admin-configured delivery radius for location filtering
	var radiusKm float64 = 15.0
	{
		var raw string
		if err := s.db.WithContext(ctx).Raw(
			"SELECT value FROM system_settings WHERE key = 'delivery-charge.max_delivery_radius_km'",
		).Scan(&raw).Error; err == nil && raw != "" {
			if v, e := strconv.ParseFloat(strings.Trim(raw, "\""), 64); e == nil && v > 0 {
				radiusKm = v
			}
		}
	}

	hits := make([]NearbyMerchant, 0)
	cleanQ := strings.TrimSpace(query)
	q := "%" + cleanQ + "%"
	qNoApos := "%" + strings.ReplaceAll(cleanQ, "'", "") + "%"
	if err := s.db.WithContext(ctx).Raw(`
		SELECT *,
			CASE WHEN location IS NOT NULL THEN
				ROUND((ST_Distance(location::geography, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography) / 1000.0)::numeric, 1)
			ELSE 2.5 END AS distance_km
		FROM merchants m
		WHERE m.status = 'active' AND m.deleted_at IS NULL
			AND (?::uuid IS NULL OR m.country_id = ?)
			AND m.location IS NOT NULL
			AND ST_DWithin(m.location::geography, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography, ? * 1000)
			AND (
				m.business_name ILIKE ? OR REPLACE(m.business_name, '''', '') ILIKE ?
				OR m.description ILIKE ? OR m.full_address ILIKE ?
				OR EXISTS (
					SELECT 1 FROM products p
					WHERE p.merchant_id = m.id AND p.is_available = true AND p.deleted_at IS NULL AND p.archived_at IS NULL
						AND (p.name ILIKE ? OR p.name_bn ILIKE ? OR p.description ILIKE ?)
				)
			)
		ORDER BY distance_km ASC, rating_avg DESC
		LIMIT ? OFFSET ?
	`, lng, lat, nullableUUID(geo.CountryID), nullableUUID(geo.CountryID), lng, lat, radiusKm, q, qNoApos, q, q, q, q, q, limit, offset).Scan(&hits).Error; err != nil {
		log.Printf("SearchMerchants query failed for %q: %v", query, err)
	}

	return &search.SearchResult{
		Hits:      hits,
		TotalHits: int64(len(hits)),
		Query:     query,
	}, nil
}

type productSearchHit struct {
	ID              uuid.UUID `json:"id" gorm:"column:id"`
	MerchantID      uuid.UUID `json:"merchant_id" gorm:"column:merchant_id"`
	MerchantName    string    `json:"merchant_name" gorm:"column:merchant_name"`
	MerchantAddress string    `json:"merchant_address,omitempty" gorm:"column:merchant_address"`
	PrepTimeAvg     int       `json:"prep_time_avg" gorm:"column:prep_time_avg"`
	DistanceKm      float64   `json:"distance_km" gorm:"column:distance_km"`
	Name            string    `json:"name" gorm:"column:name"`
	NameBn          string    `json:"name_bn,omitempty" gorm:"column:name_bn"`
	Description     string    `json:"description,omitempty" gorm:"column:description"`
	ShortName       string    `json:"short_name,omitempty" gorm:"column:short_name"`
	SpiceLevel      string    `json:"spice_level,omitempty" gorm:"column:spice_level"`
	Price           int64     `json:"price" gorm:"column:price"`
	Currency        string    `json:"currency" gorm:"column:currency"`
	CompareAtPrice  int64     `json:"compare_at_price,omitempty" gorm:"column:compare_at_price"`
	ImageURL        string    `json:"image_url,omitempty" gorm:"column:image_url"`
	IsAvailable     bool      `json:"is_available" gorm:"column:is_available"`
	MatchQuality    string    `json:"match_quality" gorm:"-"`
	MatchScore      float64   `json:"match_score" gorm:"-"`
}

func (s *restaurantService) searchProductsTerm(ctx context.Context, query string, merchantID *uuid.UUID, limit, offset int, coords ...float64) (*search.SearchResult, error) {
	if limit <= 0 {
		limit = 20
	}
	geo := searchGeoFromContext(ctx)
	var lat, lng float64
	if geo.Lat != nil && geo.Lng != nil {
		lat, lng = *geo.Lat, *geo.Lng
	}
	if len(coords) >= 2 && (coords[0] != 0 || coords[1] != 0) {
		lat = coords[0]
		lng = coords[1]
	}
	fallbackCurrency := geo.Currency
	if fallbackCurrency == "" {
		fallbackCurrency = "BDT"
	}

	hits := make([]productSearchHit, 0)
	sqlQuery := `
		SELECT p.id, p.merchant_id, COALESCE(m.business_name, '') as merchant_name,
			COALESCE(m.full_address, '') as merchant_address,
			COALESCE(m.prep_time_avg, 25) as prep_time_avg,
			CASE WHEN m.location IS NOT NULL THEN
				ROUND((ST_Distance(m.location::geography, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography) / 1000.0)::numeric, 1)
			ELSE 2.5 END as distance_km,
			p.name, COALESCE(p.name_bn, '') as name_bn,
			COALESCE(NULLIF(p.ai_description, ''), p.description, '') as description,
			COALESCE(p.short_name, '') as short_name,
			COALESCE(p.spice_level, '') as spice_level,
			p.price,
			COALESCE(NULLIF(p.currency, ''), NULLIF(c.currency, ''), ?) as currency,
			COALESCE(p.compare_at_price, 0) as compare_at_price,
			COALESCE(p.image_urls[1], '') as image_url,
			p.is_available
		FROM products p
		LEFT JOIN merchants m ON m.id = p.merchant_id
		LEFT JOIN countries c ON c.id = m.country_id
		WHERE p.is_available = true AND p.deleted_at IS NULL AND p.archived_at IS NULL
			AND (?::uuid IS NULL OR m.country_id = ?)
	`
	// Read admin-configured delivery radius for location filtering
	var radiusKm float64 = 15.0
	{
		var raw string
		if err := s.db.WithContext(ctx).Raw(
			"SELECT value FROM system_settings WHERE key = 'delivery-charge.max_delivery_radius_km'",
		).Scan(&raw).Error; err == nil && raw != "" {
			if v, e := strconv.ParseFloat(strings.Trim(raw, "\""), 64); e == nil && v > 0 {
				radiusKm = v
			}
		}
	}
	sqlQuery += " AND m.location IS NOT NULL AND ST_DWithin(m.location::geography, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography, ? * 1000)"
	args := []interface{}{lng, lat, fallbackCurrency, nullableUUID(geo.CountryID), nullableUUID(geo.CountryID), lng, lat, radiusKm}
	if merchantID != nil {
		sqlQuery += " AND p.merchant_id = ?"
		args = append(args, *merchantID)
	}
	if strings.TrimSpace(query) != "" {
		cleanQ := strings.TrimSpace(query)
		prefixQ := cleanQ + "%"
		q := "%" + cleanQ + "%"
		qNoApos := "%" + strings.ReplaceAll(cleanQ, "'", "") + "%"
		if len([]rune(cleanQ)) <= 4 {
			// Short prefix queries (e.g. "ben") match product/store names strictly, not descriptions
			sqlQuery += " AND (p.name ILIKE ? OR REPLACE(p.name, '''', '') ILIKE ? OR p.name_bn ILIKE ? OR m.business_name ILIKE ? OR REPLACE(m.business_name, '''', '') ILIKE ?)"
			args = append(args, q, qNoApos, q, q, qNoApos)
		} else {
			sqlQuery += " AND (p.name ILIKE ? OR REPLACE(p.name, '''', '') ILIKE ? OR p.name_bn ILIKE ? OR p.description ILIKE ? OR m.business_name ILIKE ? OR REPLACE(m.business_name, '''', '') ILIKE ?)"
			args = append(args, q, qNoApos, q, q, q, qNoApos)
		}
		sqlQuery += " ORDER BY CASE WHEN p.name ILIKE ? OR m.business_name ILIKE ? THEN 0 WHEN p.name ILIKE ? OR m.business_name ILIKE ? THEN 1 ELSE 2 END, distance_km ASC, p.price ASC LIMIT ? OFFSET ?"
		args = append(args, prefixQ, prefixQ, q, q, limit, offset)
	} else {
		sqlQuery += " ORDER BY distance_km ASC, p.price ASC LIMIT ? OFFSET ?"
		args = append(args, limit, offset)
	}

	if err := s.db.WithContext(ctx).Raw(sqlQuery, args...).Scan(&hits).Error; err != nil {
		log.Printf("SearchProducts query failed for %q: %v", query, err)
	}

	return &search.SearchResult{
		Hits:      hits,
		TotalHits: int64(len(hits)),
		Query:     query,
	}, nil
}

// searchStopWords are filler words people say in voice search ("I want a burger",
// or equivalent Bengali phrases) that never match a product or store name.
var searchStopWords = map[string]bool{
	"i": true, "want": true, "a": true, "an": true, "the": true, "some": true, "me": true,
	"show": true, "find": true, "search": true, "for": true, "order": true, "please": true,
	"get": true, "give": true, "need": true, "to": true, "eat": true, "buy": true, "near": true,
	"\u0986\u09ae\u09bf": true, "\u0986\u09ae\u09be\u09b0": true, "\u099a\u09be\u0987": true, "\u0996\u09be\u09ac": true, "\u0996\u09be\u09ac\u09cb": true, "\u09a6\u09be\u0993": true, "\u09a6\u09c7\u0996\u09be\u0993": true,
	"\u0985\u09b0\u09cd\u09a1\u09be\u09b0": true, "\u0995\u09b0\u09cb": true, "\u0995\u09b0\u09c1\u09a8": true, "\u098f\u0995\u099f\u09be": true, "\u098f\u0995\u099f\u09bf": true, "\u0995\u09bf\u099b\u09c1": true, "\u09aa\u09cd\u09b2\u09bf\u099c": true,
}

// cleanSearchQuery trims the punctuation speech recognition adds (e.g. "Burger.").
func cleanSearchQuery(q string) string {
	q = strings.TrimSpace(q)
	q = strings.Trim(q, " .,!?;:।\"'`")
	return strings.Join(strings.Fields(q), " ")
}

// searchFallbackTerms returns the meaningful words of a multi-word query, longest first,
// so "I want kacchi biryani" can still find "Kacchi" when the whole phrase matches nothing.
func searchFallbackTerms(q string) []string {
	words := strings.Fields(q)
	if len(words) < 2 {
		return nil
	}
	var terms []string
	seen := map[string]bool{}
	for _, w := range words {
		w = strings.Trim(w, " .,!?;:।\"'`")
		lw := strings.ToLower(w)
		if len([]rune(w)) < 2 || searchStopWords[lw] || seen[lw] {
			continue
		}
		seen[lw] = true
		terms = append(terms, w)
	}
	sort.SliceStable(terms, func(i, j int) bool { return len([]rune(terms[i])) > len([]rune(terms[j])) })
	return terms
}

// dishSynonyms maps a normalized (lowercase, trimmed) Bangla/English dish-name alias to the
// other known spellings/scripts for the same dish. Bangla voice search transcribes dish names
// with spelling variants that Meilisearch's typo tolerance doesn't
// reliably catch. This is a small, hand-picked starting set for common Bangladeshi food-delivery
// dishes, not an exhaustive dictionary - extend it as real-world misses are reported.
var dishSynonyms = map[string][]string{
	"biryani": {"biriyani", "\u09ac\u09bf\u09b0\u09bf\u09af\u09bc\u09be\u09a8\u09bf", "\u09ac\u09bf\u09b0\u09be\u09a8\u09bf"}, "biriyani": {"biryani", "\u09ac\u09bf\u09b0\u09bf\u09af\u09bc\u09be\u09a8\u09bf", "\u09ac\u09bf\u09b0\u09be\u09a8\u09bf"},
	"\u09ac\u09bf\u09b0\u09bf\u09af\u09bc\u09be\u09a8\u09bf": {"biryani", "biriyani", "\u09ac\u09bf\u09b0\u09be\u09a8\u09bf"}, "\u09ac\u09bf\u09b0\u09be\u09a8\u09bf": {"biryani", "biriyani", "\u09ac\u09bf\u09b0\u09bf\u09af\u09bc\u09be\u09a8\u09bf"},
	"kacchi": {"\u0995\u09be\u099a\u09cd\u099a\u09bf", "\u0995\u09be\u099a\u09cd\u099b\u09bf"}, "\u0995\u09be\u099a\u09cd\u099a\u09bf": {"kacchi", "\u0995\u09be\u099a\u09cd\u099b\u09bf"}, "\u0995\u09be\u099a\u09cd\u099b\u09bf": {"kacchi", "\u0995\u09be\u099a\u09cd\u099a\u09bf"},
	"porota": {"parata", "\u09aa\u09b0\u09cb\u099f\u09be", "\u09aa\u09b0\u09be\u099f\u09be"}, "parata": {"porota", "\u09aa\u09b0\u09cb\u099f\u09be", "\u09aa\u09b0\u09be\u099f\u09be"},
	"\u09aa\u09b0\u09cb\u099f\u09be": {"porota", "parata", "\u09aa\u09b0\u09be\u099f\u09be"}, "\u09aa\u09b0\u09be\u099f\u09be": {"porota", "parata", "\u09aa\u09b0\u09cb\u099f\u09be"},
	"chicken": {"murgi", "\u09ae\u09c1\u09b0\u0997\u09bf"}, "murgi": {"chicken", "\u09ae\u09c1\u09b0\u0997\u09bf"}, "\u09ae\u09c1\u09b0\u0997\u09bf": {"chicken", "murgi"},
	"egg": {"dim", "\u09a1\u09bf\u09ae", "\u0986\u09a8\u09cd\u09a1\u09be"}, "dim": {"egg", "\u09a1\u09bf\u09ae", "\u0986\u09a8\u09cd\u09a1\u09be"},
	"\u09a1\u09bf\u09ae": {"egg", "dim", "\u0986\u09a8\u09cd\u09a1\u09be"}, "\u0986\u09a8\u09cd\u09a1\u09be": {"egg", "dim", "\u09a1\u09bf\u09ae"},
	"mutton": {"khasi", "\u0996\u09be\u09b8\u09bf"}, "khasi": {"mutton", "\u0996\u09be\u09b8\u09bf"}, "\u0996\u09be\u09b8\u09bf": {"mutton", "khasi"},
	"fish": {"mach", "\u09ae\u09be\u099b"}, "mach": {"fish", "\u09ae\u09be\u099b"}, "\u09ae\u09be\u099b": {"fish", "mach"},
	"rice": {"bhat", "\u09ad\u09be\u09a4"}, "bhat": {"rice", "\u09ad\u09be\u09a4"}, "\u09ad\u09be\u09a4": {"rice", "bhat"},
	"tea": {"cha", "\u099a\u09be"}, "cha": {"tea", "\u099a\u09be"}, "\u099a\u09be": {"tea", "cha"},
	"roll": {"\u09b0\u09cb\u09b2"}, "\u09b0\u09cb\u09b2": {"roll"},
	"burger": {"\u09ac\u09be\u09b0\u09cd\u0997\u09be\u09b0"}, "\u09ac\u09be\u09b0\u09cd\u0997\u09be\u09b0": {"burger"},
	"pizza": {"pija", "\u09aa\u09bf\u099c\u09be", "\u09aa\u09bf\u09ce\u099c\u09be"}, "\u09aa\u09bf\u099c\u09be": {"pizza", "\u09aa\u09bf\u09ce\u099c\u09be"}, "\u09aa\u09bf\u09ce\u099c\u09be": {"pizza", "\u09aa\u09bf\u099c\u09be"},
	"shawarma": {"\u09b6\u09b0\u09cd\u09ae\u09be"}, "\u09b6\u09b0\u09cd\u09ae\u09be": {"shawarma"},
	"juice": {"\u099c\u09c1\u09b8"}, "\u099c\u09c1\u09b8": {"juice"},
}

// synonymFallbackTerms checks every word of the cleaned query against dishSynonyms and returns
// the other known spellings/scripts for any dish it recognizes, deduplicated and excluding the
// original word itself. Used as an early search fallback before the generic word-splitting one.
func synonymFallbackTerms(q string) []string {
	var terms []string
	seen := map[string]bool{}
	for _, w := range strings.Fields(q) {
		w = strings.Trim(w, " .,!?;:।\"'`")
		lw := strings.ToLower(w)
		for _, syn := range dishSynonyms[lw] {
			lsyn := strings.ToLower(syn)
			if lsyn == lw || seen[lsyn] {
				continue
			}
			seen[lsyn] = true
			terms = append(terms, syn)
		}
	}
	return terms
}

// dedupTerms concatenates one or more term lists, preserving order and dropping
// case-insensitive duplicates, so the synonym and generic fallback candidates can be
// tried together as a single ordered list (synonyms first, since they are more likely
// to match a real dish name than a single generic word from the query).
func dedupTerms(lists ...[]string) []string {
	var out []string
	seen := map[string]bool{}
	for _, list := range lists {
		for _, t := range list {
			lt := strings.ToLower(t)
			if seen[lt] {
				continue
			}
			seen[lt] = true
			out = append(out, t)
		}
	}
	return out
}

// SearchMerchants searches active stores by the whole query, then by known dish-name
// synonyms (so Bangla voice-search spelling variants still match), then word by word.
func (s *restaurantService) SearchMerchants(ctx context.Context, query string, limit, offset int, coords ...float64) (*search.SearchResult, error) {
	clean := cleanSearchQuery(query)
	res, err := s.searchMerchantsTerm(ctx, clean, limit, offset, coords...)
	if err != nil || (res != nil && res.TotalHits > 0) || offset > 0 {
		return res, err
	}
	for _, term := range dedupTerms(synonymFallbackTerms(clean), searchFallbackTerms(clean)) {
		if r, e := s.searchMerchantsTerm(ctx, term, limit, offset, coords...); e == nil && r != nil && r.TotalHits > 0 {
			r.Query = query
			return r, nil
		}
	}
	return res, nil
}

// SearchProducts searches products by the whole query, then by known dish-name synonyms
// (so Bangla voice-search spelling variants still match), then word by word.
func (s *restaurantService) SearchProducts(ctx context.Context, query string, merchantID *uuid.UUID, limit, offset int, coords ...float64) (*search.SearchResult, error) {
	res, err := s.searchProductsWithFallback(ctx, query, merchantID, limit, offset, coords...)
	if err == nil {
		s.attachProductCurrency(ctx, res)
	}
	return res, err
}

// attachProductCurrency adds a "currency" field to every product hit: the store's own currency, so the app can show
// the price in the viewer's currency instead of assuming one. The search index itself stores no currency.
func (s *restaurantService) attachProductCurrency(ctx context.Context, res *search.SearchResult) {
	hits := res.HitMaps()
	if len(hits) == 0 {
		return
	}
	ids := make([]string, 0, len(hits))
	for _, h := range hits {
		var id string
		if json.Unmarshal(h["id"], &id) == nil && id != "" {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return
	}
	var rows []struct {
		ID       string `gorm:"column:id"`
		Currency string `gorm:"column:currency"`
	}
	fallbackCurrency := searchGeoFromContext(ctx).Currency
	if fallbackCurrency == "" {
		fallbackCurrency = "BDT"
	}
	if err := s.db.WithContext(ctx).Raw(`
		SELECT p.id::text AS id, COALESCE(NULLIF(mc.currency, ''), NULLIF(p.currency, ''), ?) AS currency
		FROM products p JOIN merchants m ON m.id = p.merchant_id LEFT JOIN countries mc ON mc.id = m.country_id
		WHERE p.id::text IN ?`, fallbackCurrency, ids).Scan(&rows).Error; err != nil {
		return // prices still render, in the default currency
	}
	byID := make(map[string]string, len(rows))
	for _, r := range rows {
		byID[r.ID] = r.Currency
	}
	for _, h := range hits {
		var id string
		if json.Unmarshal(h["id"], &id) != nil {
			continue
		}
		if cur, ok := byID[id]; ok {
			if raw, err := json.Marshal(cur); err == nil {
				h["currency"] = raw
			}
		}
	}
}

// extractQueryTokens extracts meaningful lowercase tokens from a search query,
// dropping stopwords while preserving model/strength tokens like "16", "xm5", "500mg".
func extractQueryTokens(q string) []string {
	clean := cleanSearchQuery(q)
	if clean == "" {
		return nil
	}
	replacer := strings.NewReplacer("/", " ", ",", " ", "(", " ", ")", " ")
	fields := strings.Fields(replacer.Replace(clean))
	out := make([]string, 0, len(fields))
	seen := make(map[string]bool, len(fields))
	for _, f := range fields {
		w := strings.ToLower(strings.Trim(f, " .,!?;:।\"'`"))
		if len([]rune(w)) < 2 || searchStopWords[w] || seen[w] {
			continue
		}
		seen[w] = true
		out = append(out, w)
	}
	return out
}

func tokenizeText(s string) []string {
	replacer := strings.NewReplacer("/", " ", ",", " ", "(", " ", ")", " ", "-", " ", ":", " ")
	fields := strings.Fields(strings.ToLower(replacer.Replace(s)))
	out := make([]string, 0, len(fields))
	for _, f := range fields {
		w := strings.Trim(f, " .,!?;:।\"'`")
		if w != "" {
			out = append(out, w)
		}
	}
	return out
}

func tokenMatchesName(nameTokens []string, nameLower, tok string) bool {
	if tok == "" {
		return false
	}
	// Exact token match (handles hyphens like "wh-1000xm5" via nameLower too)
	if strings.Contains(tok, "-") && strings.Contains(nameLower, tok) {
		return true
	}
	tokRunes := len([]rune(tok))
	for _, nt := range nameTokens {
		if nt == tok {
			return true
		}
		// Allow prefix match only for longer words (4+ chars) so "pro" doesn't match "protein"
		if tokRunes >= 4 && strings.HasPrefix(nt, tok) {
			return true
		}
	}
	return false
}

// classifyProductMatch scores how well a local product hit matches the customer's query intent.
// Returns (quality, score) where quality is "exact", "strong", or "partial".
func classifyProductMatch(query string, hit productSearchHit, viaWordFallback bool) (string, float64) {
	qClean := strings.ToLower(cleanSearchQuery(query))
	if qClean == "" {
		return "strong", 1.0
	}
	nameText := strings.ToLower(strings.TrimSpace(hit.Name + " " + hit.NameBn))
	nameTokens := tokenizeText(nameText)
	qTokens := extractQueryTokens(qClean)

	// Full phrase present in product name
	if strings.Contains(nameText, qClean) {
		// Guard against short generic single-word substring (e.g. "pro" inside "protein")
		if len(qTokens) == 1 && !tokenMatchesName(nameTokens, nameText, qTokens[0]) {
			return "partial", 0.35
		}
		return "exact", 1.0
	}

	if len(qTokens) == 0 {
		return "partial", 0.3
	}

	matched := 0
	for _, tok := range qTokens {
		if tokenMatchesName(nameTokens, nameText, tok) {
			matched++
			continue
		}
		// Check known dish synonyms (e.g. biriyani <-> biryani)
		for _, syn := range dishSynonyms[tok] {
			if tokenMatchesName(nameTokens, nameText, strings.ToLower(syn)) {
				matched++
				break
			}
		}
	}

	ratio := float64(matched) / float64(len(qTokens))
	score := float64(int(ratio*100+0.5)) / 100.0

	if matched == len(qTokens) {
		return "exact", 0.95
	}
	// Single-word fallback on a multi-word query is always partial unless >= 65% of tokens matched
	if viaWordFallback && len(qTokens) >= 2 && ratio < 0.65 {
		return "partial", score
	}
	if ratio >= 0.65 {
		return "strong", score
	}
	// Description-only or <65% token overlap
	return "partial", score
}

func matchQualityRank(q string) int {
	switch q {
	case "exact":
		return 0
	case "strong":
		return 1
	default:
		return 2
	}
}

func scoreAndSortProductResult(query string, res *search.SearchResult, viaWordFallback bool) {
	if res == nil || res.Hits == nil {
		return
	}
	hits, ok := res.Hits.([]productSearchHit)
	if !ok || len(hits) == 0 {
		return
	}
	for i := range hits {
		hits[i].MatchQuality, hits[i].MatchScore = classifyProductMatch(query, hits[i], viaWordFallback)
	}
	sort.SliceStable(hits, func(i, j int) bool {
		ri, rj := matchQualityRank(hits[i].MatchQuality), matchQualityRank(hits[j].MatchQuality)
		if ri != rj {
			return ri < rj
		}
		if hits[i].MatchScore != hits[j].MatchScore {
			return hits[i].MatchScore > hits[j].MatchScore
		}
		return false
	})
	res.Hits = hits
}

func (s *restaurantService) searchProductsWithFallback(ctx context.Context, query string, merchantID *uuid.UUID, limit, offset int, coords ...float64) (*search.SearchResult, error) {
	clean := cleanSearchQuery(query)
	res, err := s.searchProductsTerm(ctx, clean, merchantID, limit, offset, coords...)
	if err != nil || offset > 0 || clean == "" {
		scoreAndSortProductResult(clean, res, false)
		return res, err
	}
	if res != nil && res.TotalHits > 0 {
		scoreAndSortProductResult(clean, res, false)
		return res, nil
	}
	// 1. Try known dish-name synonyms first (counts as strong intent match)
	for _, term := range synonymFallbackTerms(clean) {
		if r, e := s.searchProductsTerm(ctx, term, merchantID, limit, offset, coords...); e == nil && r != nil && r.TotalHits > 0 {
			r.Query = query
			scoreAndSortProductResult(clean, r, false)
			return r, nil
		}
	}
	// 2. Generic single-word fallback (tagged partial when <65% of tokens match)
	for _, term := range searchFallbackTerms(clean) {
		if r, e := s.searchProductsTerm(ctx, term, merchantID, limit, offset, coords...); e == nil && r != nil && r.TotalHits > 0 {
			r.Query = query
			scoreAndSortProductResult(clean, r, true)
			return r, nil
		}
	}
	return res, nil
}

// TrendingDish is a product ranked by how many units were really ordered recently.
type TrendingDish struct {
	ProductID    uuid.UUID `json:"product_id" gorm:"column:product_id"`
	Name         string    `json:"name" gorm:"column:name"`
	NameBn       string    `json:"name_bn,omitempty" gorm:"column:name_bn"`
	MerchantID   uuid.UUID `json:"merchant_id" gorm:"column:merchant_id"`
	MerchantName string    `json:"merchant_name" gorm:"column:merchant_name"`
	MerchantSlug string    `json:"merchant_slug" gorm:"column:merchant_slug"`
	ImageURL     string    `json:"image_url,omitempty" gorm:"column:image_url"`
	Price        int64     `json:"price" gorm:"column:price"`
	Currency     string    `json:"currency" gorm:"column:currency"`
	OrderCount   int64     `json:"order_count" gorm:"column:order_count"`
}

// PopularMerchant is a nearby active merchant with its real recent order count.
type PopularMerchant struct {
	ID          uuid.UUID `json:"id" gorm:"column:id"`
	Name        string    `json:"business_name" gorm:"column:business_name"`
	Slug        string    `json:"slug" gorm:"column:slug"`
	LogoURL     string    `json:"logo_url,omitempty" gorm:"column:logo_url"`
	CoverURL    string    `json:"cover_image_url,omitempty" gorm:"column:cover_image_url"`
	RatingAvg   float64   `json:"rating_avg" gorm:"column:rating_avg"`
	RatingCount int       `json:"rating_count" gorm:"column:rating_count"`
	DistanceKm  float64   `json:"distance_km" gorm:"column:distance_km"`
	OrderCount  int64     `json:"order_count" gorm:"column:order_count"`
}

// TrendingResult is what the search screen shows before the customer types anything.
type TrendingResult struct {
	Dishes    []TrendingDish    `json:"dishes"`
	Merchants []PopularMerchant `json:"merchants"`
	Days      int               `json:"days"`
	RadiusKm  float64           `json:"radius_km"`
}

// Trending returns the most-ordered dishes of the last `days` days and the nearby merchants
// ranked by real order count, both limited to merchants within radiusKm of the customer.
// Nothing is invented: with no orders the dish list is empty.
func (s *restaurantService) Trending(ctx context.Context, lat, lng, radiusKm float64, days, limit int) (*TrendingResult, error) {
	if days <= 0 || days > 90 {
		days = 30
	}
	if limit <= 0 || limit > 20 {
		limit = 8
	}
	if radiusKm <= 0 || radiusKm > 50 {
		radiusKm = 15
	}
	res := &TrendingResult{Dishes: []TrendingDish{}, Merchants: []PopularMerchant{}, Days: days, RadiusKm: radiusKm}

	geo := searchGeoFromContext(ctx)
	fallbackCurrency := geo.Currency
	if fallbackCurrency == "" {
		fallbackCurrency = "BDT"
	}

	if err := s.db.WithContext(ctx).Raw(`
		SELECT p.id AS product_id, p.name, COALESCE(p.name_bn, '') AS name_bn,
			m.id AS merchant_id, m.business_name AS merchant_name, m.slug AS merchant_slug,
			COALESCE(p.image_urls[1], '') AS image_url, p.price,
			COALESCE(NULLIF(mc.currency, ''), NULLIF(p.currency, ''), ?) AS currency,
			SUM(oi.quantity)::bigint AS order_count
		FROM order_items oi
		JOIN orders o ON o.id = oi.order_id
		JOIN products p ON p.id = oi.product_id
		JOIN merchants m ON m.id = p.merchant_id
		LEFT JOIN countries mc ON mc.id = m.country_id
		WHERE o.created_at >= now() - (? * interval '1 day')
			AND o.status NOT IN ('cancelled', 'refunded')
			AND p.deleted_at IS NULL AND p.is_available = true
			AND m.status = 'active' AND m.deleted_at IS NULL
			AND (?::uuid IS NULL OR m.country_id = ?)
			AND ST_DWithin(m.location, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography, ? * 1000)
		GROUP BY p.id, p.name, p.name_bn, m.id, m.business_name, m.slug, p.image_urls, p.price, mc.currency, p.currency
		ORDER BY order_count DESC
		LIMIT ?
	`, fallbackCurrency, days, nullableUUID(geo.CountryID), nullableUUID(geo.CountryID), lng, lat, radiusKm, limit).Scan(&res.Dishes).Error; err != nil {
		return nil, fmt.Errorf("trending dishes: %w", err)
	}

	if err := s.db.WithContext(ctx).Raw(`
		SELECT m.id, m.business_name, m.slug,
			COALESCE(m.logo_url, '') AS logo_url, COALESCE(m.cover_image_url, '') AS cover_image_url,
			COALESCE(m.rating_avg, 0) AS rating_avg, COALESCE(m.rating_count, 0) AS rating_count,
			ROUND((ST_Distance(m.location, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography) / 1000.0)::numeric, 1) AS distance_km,
			COALESCE(oc.cnt, 0) AS order_count
		FROM merchants m
		LEFT JOIN (
			SELECT merchant_id, COUNT(*)::bigint AS cnt FROM orders
			WHERE created_at >= now() - (? * interval '1 day') AND status NOT IN ('cancelled', 'refunded')
			GROUP BY merchant_id
		) oc ON oc.merchant_id = m.id
		WHERE m.status = 'active' AND m.deleted_at IS NULL
			AND (?::uuid IS NULL OR m.country_id = ?)
			AND ST_DWithin(m.location, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography, ? * 1000)
		ORDER BY order_count DESC, m.rating_avg DESC NULLS LAST, distance_km ASC
		LIMIT ?
	`, lng, lat, days, nullableUUID(geo.CountryID), nullableUUID(geo.CountryID), lng, lat, radiusKm, limit).Scan(&res.Merchants).Error; err != nil {
		return nil, fmt.Errorf("popular merchants: %w", err)
	}
	return res, nil
}

func (s *restaurantService) indexMerchant(m *models.Merchant) {
	if s.searchClient == nil {
		return
	}
	desc := ""
	if m.Description != nil {
		desc = *m.Description
	}
	addr := ""
	if m.FullAddress != nil {
		addr = *m.FullAddress
	}
	storeType := ""
	if m.BusinessType != nil {
		storeType = *m.BusinessType
	}
	_ = s.searchClient.IndexMerchant(&search.MerchantDoc{
		ID:           m.ID.String(),
		BusinessName: m.BusinessName,
		Slug:         m.Slug,
		Description:  desc,
		FullAddress:  addr,
		StoreType:    storeType,
		Status:       m.Status,
		RatingAvg:    m.RatingAvg,
		Latitude:     m.Location.Lat,
		Longitude:    m.Location.Lng,
		IsActive:     m.Status == "active",
		CreatedAt:    m.CreatedAt.Format(time.RFC3339),
	})
}

func (s *restaurantService) indexProduct(p *models.Product) {
	if s.searchClient == nil {
		return
	}
	desc := ""
	if p.Description != nil {
		desc = *p.Description
	}
	sku := ""
	if p.SKU != nil {
		sku = *p.SKU
	}
	catID := ""
	if p.CategoryID != nil {
		catID = p.CategoryID.String()
	}
	_ = s.searchClient.IndexProduct(&search.ProductDoc{
		ID:          p.ID.String(),
		MerchantID:  p.MerchantID.String(),
		CategoryID:  catID,
		Name:        p.Name,
		Description: desc,
		SKU:         sku,
		Price:       p.Price,
		DietaryTags: p.DietaryTags,
		Status:      p.Status,
		IsAvailable: p.IsAvailable,
		SortOrder:   p.SortOrder,
		CreatedAt:   p.CreatedAt.Format(time.RFC3339),
	})
}

func generateSlug(name string) string {
	slug := strings.ToLower(strings.TrimSpace(name))
	slug = strings.ReplaceAll(slug, " ", "-")
	slug = strings.ReplaceAll(slug, "&", "and")
	randomSuffix := rand.Intn(9000) + 1000
	return fmt.Sprintf("%s-%d", slug, randomSuffix)
}

// SearchByImage calls Gemini to identify food in an image,
// then aggregates unique product & merchant matches across detected keywords.
func (s *restaurantService) SearchByImage(ctx context.Context, imageBase64, mimeType, geminiKey string, coords ...float64) (*ImageSearchResponse, error) {
	var detectedFoods []string
	var err error

	if geminiKey != "" {
		detectedFoods, err = identifyFoodWithGemini(ctx, geminiKey, imageBase64, mimeType)
	}

	isFallback := false
	switch {
	case geminiKey == "":
		log.Printf("SearchByImage: CONFIG_ERROR GEMINI_API_KEY is not set — image search will always return 'could not identify'")
	case err != nil:
		log.Printf("SearchByImage: GEMINI_API_ERROR food detection call failed: %v", err)
	case len(detectedFoods) == 0:
		log.Printf("SearchByImage: Gemini detected no food items in the uploaded image")
	}
	if err != nil || len(detectedFoods) == 0 {
		// Never invent foods: return an empty, flagged result so the app can say
		// "could not identify" instead of showing unrelated results.
		return &ImageSearchResponse{DetectedFoods: []string{}, IsFallback: true}, nil
	}

	bestQuery := ""
	var allProducts []productSearchHit
	var allMerchants []NearbyMerchant
	seenProd := make(map[uuid.UUID]bool)
	seenMerch := make(map[uuid.UUID]bool)

	// Search across all detected keywords and aggregate unique product/merchant matches
	for _, food := range detectedFoods {
		food = strings.TrimSpace(food)
		if food == "" {
			continue
		}
		if len(allProducts) < 20 {
			if prods, pErr := s.SearchProducts(ctx, food, nil, 10, 0, coords...); pErr == nil && prods != nil {
				if hits, ok := prods.Hits.([]productSearchHit); ok && len(hits) > 0 {
					if bestQuery == "" {
						bestQuery = food
					}
					for _, h := range hits {
						if !seenProd[h.ID] {
							seenProd[h.ID] = true
							allProducts = append(allProducts, h)
							if len(allProducts) >= 20 {
								break
							}
						}
					}
				}
			}
		}
		if len(allMerchants) < 10 {
			if merchs, mErr := s.SearchMerchants(ctx, food, 6, 0, coords...); mErr == nil && merchs != nil {
				if hits, ok := merchs.Hits.([]NearbyMerchant); ok && len(hits) > 0 {
					if bestQuery == "" {
						bestQuery = food
					}
					for _, m := range hits {
						if !seenMerch[m.ID] {
							seenMerch[m.ID] = true
							allMerchants = append(allMerchants, m)
							if len(allMerchants) >= 10 {
								break
							}
						}
					}
				}
			}
		}
	}

	// If whole AI phrases had zero direct hits, retry with individual fallback words
	if len(allProducts) == 0 {
		for _, food := range detectedFoods {
			for _, term := range searchFallbackTerms(food) {
				if prods, pErr := s.SearchProducts(ctx, term, nil, 10, 0, coords...); pErr == nil && prods != nil {
					if hits, ok := prods.Hits.([]productSearchHit); ok && len(hits) > 0 {
						if bestQuery == "" {
							bestQuery = term
						}
						for _, h := range hits {
							if !seenProd[h.ID] {
								seenProd[h.ID] = true
								allProducts = append(allProducts, h)
								if len(allProducts) >= 20 {
									break
								}
							}
						}
					}
				}
			}
			if len(allProducts) >= 20 {
				break
			}
		}
	}

	// Drop results that do not actually contain a specific detected dish name (generic words like
	// "food" or "comfort" otherwise pull in unrelated items), and prefer a specific search phrase.
	terms := imageSpecificTerms(detectedFoods)
	allProducts = rankProductsForImage(allProducts, terms)
	allMerchants = rankMerchantsForImage(allMerchants, terms)
	for _, food := range detectedFoods {
		if len(imageSpecificTerms([]string{food})) > 0 {
			bestQuery = strings.TrimSpace(food)
			break
		}
	}

	if bestQuery == "" && len(detectedFoods) > 0 {
		bestQuery = detectedFoods[0]
	}

	resp := &ImageSearchResponse{
		DetectedFoods: detectedFoods,
		QueryUsed:     bestQuery,
		IsFallback:    isFallback,
		Products: &search.SearchResult{
			Hits:      allProducts,
			TotalHits: int64(len(allProducts)),
			Query:     bestQuery,
		},
		Merchants: &search.SearchResult{
			Hits:      allMerchants,
			TotalHits: int64(len(allMerchants)),
			Query:     bestQuery,
		},
	}

	return resp, nil
}

// TranscribeVoice converts a spoken audio clip (Bangla or English) into clean search text via Gemini.
func (s *restaurantService) TranscribeVoice(ctx context.Context, audioBase64, mimeType, lang, geminiKey string) (string, error) {
	if geminiKey == "" {
		return "", fmt.Errorf("GEMINI_API_KEY is not configured")
	}
	if strings.TrimSpace(audioBase64) == "" {
		return "", fmt.Errorf("audio payload is empty")
	}
	if mimeType == "" {
		mimeType = "audio/webm"
	}

	langHint := "Bengali or English"
	if strings.HasPrefix(strings.ToLower(lang), "bn") {
		langHint = "Bengali (Bangla script preferred)"
	} else if strings.HasPrefix(strings.ToLower(lang), "en") {
		langHint = "English (or Bengali food names)"
	}

	prompt := fmt.Sprintf(
		"Transcribe the exact words spoken in this audio clip (likely a food, grocery, dish, or restaurant search in %s). "+
			"Return ONLY the clean spoken search words (e.g. chicken biryani or kacchi biryani) with no quotes, punctuation wrapper, markdown, or explanation. "+
			"If only silence or unintelligible background noise is heard, return exact token: NONE",
		langHint,
	)

	payload := geminiRequest{
		Contents: []geminiContent{
			{
				Parts: []geminiPart{
					{
						InlineData: &geminiInline{
							MimeType: mimeType,
							Data:     audioBase64,
						},
					},
					{
						Text: prompt,
					},
				},
			},
		},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	models := []string{"gemini-flash-lite-latest", "gemini-3.5-flash-lite", "gemini-3.5-transcribe", "gemini-flash-latest"}
	httpClient := &http.Client{Timeout: 15 * time.Second}
	var lastErr error

	for _, model := range models {
		url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s", model, geminiKey)
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
		if err != nil {
			return "", err
		}
		req.Header.Set("Content-Type", "application/json")

		res, err := httpClient.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		if res.StatusCode != http.StatusOK {
			rawBody, _ := io.ReadAll(res.Body)
			res.Body.Close()
			lastErr = fmt.Errorf("gemini API error (%s) %d: %s", model, res.StatusCode, string(rawBody))
			continue
		}

		var apiResp geminiResponse
		if err := json.NewDecoder(res.Body).Decode(&apiResp); err != nil {
			res.Body.Close()
			lastErr = err
			continue
		}
		res.Body.Close()

		var sb strings.Builder
		if len(apiResp.Candidates) > 0 {
			for _, p := range apiResp.Candidates[0].Content.Parts {
				sb.WriteString(p.Text)
			}
		}
		txt := cleanSearchQuery(sb.String())
		if strings.EqualFold(txt, "NONE") || strings.Contains(strings.ToLower(txt), "no intelligible") {
			txt = ""
		}
		return txt, nil
	}

	return "", lastErr
}

// geminiRequest mirrors the Gemini generateContent API request shape.
type geminiRequest struct {
	Contents []geminiContent `json:"contents"`
}

type geminiContent struct {
	Parts []geminiPart `json:"parts"`
}

type geminiPart struct {
	Text       string        `json:"text,omitempty"`
	InlineData *geminiInline `json:"inlineData,omitempty"`
}

type geminiInline struct {
	MimeType string `json:"mimeType"`
	Data     string `json:"data"`
}

type geminiResponse struct {
	Candidates []struct {
		Content struct {
			Parts []struct {
				Text string `json:"text"`
			} `json:"parts"`
		} `json:"content"`
	} `json:"candidates"`
}

func identifyFoodWithGemini(ctx context.Context, apiKey, imageBase64, mimeType string) ([]string, error) {
	payload := geminiRequest{
		Contents: []geminiContent{
			{
				Parts: []geminiPart{
					{
						InlineData: &geminiInline{
							MimeType: mimeType,
							Data:     imageBase64,
						},
					},
					{
						Text: `Identify the food dish(es), drinks, snacks, or grocery item(s) in this photo. Return a JSON array of up to 6 search keywords: the specific dish or product names actually visible in English (e.g., ["kacchi", "biryani", "mutton"]). Do NOT include generic words such as food, dish, meal, cuisine, comfort, snack or a nationality; if you cannot name a specific item return []. Return ONLY the JSON array, no markdown fences or explanation.`,
					},
				},
			},
		},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	// Use active fast Gemini aliases (gemini-2.5-flash is retired/404 for new keys).
	models := []string{"gemini-flash-lite-latest", "gemini-3.5-flash-lite", "gemini-flash-latest"}
	var lastErr error

	httpClient := &http.Client{
		Timeout: 15 * time.Second,
	}

	for _, model := range models {
		url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s", model, apiKey)
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", "application/json")

		res, err := httpClient.Do(req)
		if err != nil {
			lastErr = err
			continue
		}

		if res.StatusCode != http.StatusOK {
			rawBody, _ := io.ReadAll(res.Body)
			res.Body.Close()
			lastErr = fmt.Errorf("gemini API error (%s) %d: %s", model, res.StatusCode, string(rawBody))
			continue
		}

		var apiResp geminiResponse
		if err := json.NewDecoder(res.Body).Decode(&apiResp); err != nil {
			res.Body.Close()
			lastErr = err
			continue
		}
		res.Body.Close()

		if len(apiResp.Candidates) == 0 || len(apiResp.Candidates[0].Content.Parts) == 0 {
			return []string{}, nil
		}

		var sb strings.Builder
		for _, p := range apiResp.Candidates[0].Content.Parts {
			sb.WriteString(p.Text)
		}
		text := strings.TrimSpace(sb.String())
		// Extract JSON array from the response text (handling possible markdown or prose wrapper).
		start := strings.Index(text, "[")
		end := strings.LastIndex(text, "]")
		if start == -1 || end == -1 || end <= start {
			// Fallback: treat the whole text as a comma-separated list.
			parts := strings.Split(text, ",")
			var foods []string
			for _, p := range parts {
				p = strings.Trim(p, " \t\r\n\"'`[]")
				if p != "" {
					foods = append(foods, p)
				}
			}
			return foods, nil
		}

		var foods []string
		if err := json.Unmarshal([]byte(text[start:end+1]), &foods); err == nil && len(foods) > 0 {
			return foods, nil
		}
		return []string{}, nil
	}

	return nil, lastErr
}

// GetDB returns the raw DB handle.
func (s *restaurantService) GetDB() *gorm.DB {
	return s.db
}
