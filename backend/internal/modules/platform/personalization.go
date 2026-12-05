package platform

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/lib/pq"
)

type TasteOption struct {
	Key     string `json:"key"`
	LabelBn string `json:"label_bn"`
	LabelEn string `json:"label_en"`
	Emoji   string `json:"emoji"`
}

var TasteCatalog = []TasteOption{
	{Key: "biryani", LabelBn: "কাচ্চি ও বিরিয়ানি", LabelEn: "Biryani & Kacchi", Emoji: "🍛"},
	{Key: "burger", LabelBn: "বার্গার ও ফ্রাই", LabelEn: "Burgers & Fries", Emoji: "🍔"},
	{Key: "pizza", LabelBn: "পিৎজা ও পাস্তা", LabelEn: "Pizza & Pasta", Emoji: "🍕"},
	{Key: "kebab", LabelBn: "কাবাব ও গ্রিল", LabelEn: "Kebab & Grill", Emoji: "🍢"},
	{Key: "chicken", LabelBn: "ফ্রাইড চিকেন", LabelEn: "Fried Chicken", Emoji: "🍗"},
	{Key: "deshi", LabelBn: "দেশি ও খিচুড়ি", LabelEn: "Deshi & Khichuri", Emoji: "🍲"},
	{Key: "asian", LabelBn: "চাইনিজ ও থাই", LabelEn: "Asian & Noodles", Emoji: "🍜"},
	{Key: "healthy", LabelBn: "হেলদি ও সালাদ", LabelEn: "Healthy & Salads", Emoji: "🥗"},
	{Key: "sweets", LabelBn: "মিষ্টি ও ডেজার্ট", LabelEn: "Sweets & Desserts", Emoji: "🍰"},
	{Key: "coffee", LabelBn: "কফি, চা ও জুস", LabelEn: "Coffee & Drinks", Emoji: "☕"},
	{Key: "spicy", LabelBn: "ঝাল ও নাগা", LabelEn: "Extra Spicy", Emoji: "🌶️"},
	{Key: "breakfast", LabelBn: "নাস্তা ও পরোটা", LabelEn: "Breakfast", Emoji: "🥐"},
}

var cuisineKeywords = map[string][]string{
	"biryani":   {"biryani", "biriyani", "kacchi", "kachi", "tehari", "polao", "morog", "moghul", "mughlai", "কাচ্চি", "বিরিয়ানি", "বিরিয়ানি", "তেহারি", "পোলাও", "মোরগ", "মোগলাই"},
	"burger":    {"burger", "smash", "fries", "patty", "cheeseburger", "sandwich", "sub", "বার্গার", "ফ্রাই", "স্যান্ডউইচ"},
	"pizza":     {"pizza", "pasta", "margherita", "pepperoni", "italian", "lasagna", "পিৎজা", "পিজ্জা", "পাস্তা"},
	"kebab":     {"kebab", "kabab", "grill", "shawarma", "tikka", "tandoori", "bbq", "reshmi", "sheek", "কাবাব", "গ্রিল", "শাওয়ারমা", "শাওয়ারমা", "টিকা", "তন্দুরি"},
	"chicken":   {"chicken", "wings", "fried chicken", "broast", "crispy", "nuggets", "চিকেন", "ফ্রাইড", "উইংস"},
	"deshi":     {"deshi", "desi", "bhorta", "khichuri", "bhuna", "ilish", "dal", "bengali", "bangla", "curry", "rice", "দেশি", "ভর্তা", "খিচুড়ি", "খিচুড়ি", "ভুনা", "ইলিশ", "ভাত", "বাংলা"},
	"asian":     {"chinese", "thai", "noodles", "chowmein", "ramen", "momo", "dumpling", "sushi", "wonton", "soup", "চাইনিজ", "থাই", "নুডলস", "মোমো", "রামেন", "স্যুপ"},
	"healthy":   {"healthy", "salad", "diet", "bowl", "keto", "low oil", "protein", "acai", "fit", "হেলদি", "সালাদ", "ডায়েট", "ডায়েট"},
	"sweets":    {"sweet", "dessert", "cake", "ice cream", "doi", "mishti", "pastry", "brownie", "waffle", "মিষ্টি", "দই", "কেক", "আইসক্রিম", "ডেজার্ট"},
	"coffee":    {"coffee", "tea", "cha", "juice", "lassi", "shake", "smoothie", "drink", "boba", "কফি", "চা", "জুস", "লাচ্ছি", "শেক"},
	"spicy":     {"spicy", "jhal", "naga", "hot", "chili", "chilli", "ঝাল", "নাগা", "স্পাইসি"},
	"breakfast": {"breakfast", "paratha", "nihari", "roti", "egg", "omelette", "halua", "নাস্তা", "পরোটা", "নিহারি", "রুটি", "ডিম"},
}

var eventWeights = map[string]float64{
	"search":          3.5,
	"cuisine_click":   2.5,
	"view_restaurant": 2.0,
	"view_item":       3.0,
	"add_to_cart":     5.5,
	"order":           8.0,
}

// deliveryRadiusKm reads the admin-configured max delivery radius from
// system_settings (key: delivery-charge.max_delivery_radius_km).  Falls back
// to 15 km when not set.
func (h *Handler) deliveryRadiusKm(ctx context.Context) float64 {
	var raw string
	if err := h.db.WithContext(ctx).Raw(
		"SELECT value FROM system_settings WHERE key = 'delivery-charge.max_delivery_radius_km'",
	).Scan(&raw).Error; err != nil || raw == "" {
		return 15.0
	}
	var v float64
	if err := json.Unmarshal([]byte(raw), &v); err != nil || v <= 0 {
		return 15.0
	}
	return v
}

func inferCuisineTags(texts ...string) []string {
	joined := strings.ToLower(strings.Join(texts, " "))
	if strings.TrimSpace(joined) == "" {
		return nil
	}
	found := make([]string, 0, 3)
	for tag, kws := range cuisineKeywords {
		for _, kw := range kws {
			if strings.Contains(joined, kw) {
				found = append(found, tag)
				break
			}
		}
	}
	return found
}

func tasteLabelBn(key string) string {
	for _, opt := range TasteCatalog {
		if opt.Key == key {
			return opt.LabelBn
		}
	}
	return key
}

func tasteLabelEn(key string) string {
	for _, opt := range TasteCatalog {
		if opt.Key == key {
			return opt.LabelEn
		}
	}
	return key
}

func currentDhakaMealContext() (slot, labelBn, labelEn string, preferredTags []string) {
	loc, err := time.LoadLocation("Asia/Dhaka")
	if err != nil {
		loc = time.FixedZone("BST", 6*3600)
	}
	hour := time.Now().In(loc).Hour()
	switch {
	case hour >= 6 && hour < 11:
		return "breakfast", "Breakfast", "Morning Breakfast", []string{"breakfast", "coffee", "deshi", "healthy"}
	case hour >= 11 && hour < 16:
		return "lunch", "Lunch", "Lunch Time", []string{"biryani", "deshi", "chicken", "asian"}
	case hour >= 16 && hour < 19:
		return "snacks", "Afternoon snacks & tea", "Afternoon Cravings", []string{"burger", "coffee", "chicken", "sweets", "pizza"}
	case hour >= 19 && hour < 23:
		return "dinner", "Dinner", "Dinner Favorites", []string{"biryani", "kebab", "pizza", "deshi", "asian"}
	default:
		return "late_night", "Late-night bites", "Late-Night Bites", []string{"burger", "pizza", "biryani", "kebab"}
	}
}

func (h *Handler) RegisterPersonalizationRoutes(
	r chi.Router,
	authMw func(http.Handler) http.Handler,
	optionalAuthMw func(http.Handler) http.Handler,
) {
	r.Group(func(p chi.Router) {
		if optionalAuthMw != nil {
			p.Use(optionalAuthMw)
		}
		p.Get("/catalog", h.GetTasteCatalog)
		p.Get("/context", h.GetLiveWeatherAndMealContext)
		p.Get("/featured-dishes", h.GetFeaturedDishesBatch)
		p.Post("/track", h.TrackBehaviorEvent)
		p.Get("/feed", h.GetPersonalizedFeed)
	})

	r.Group(func(p chi.Router) {
		p.Use(authMw)
		p.Get("/preferences", h.GetUserTastePreferences)
		p.Put("/preferences", h.UpdateUserTastePreferences)
		p.Post("/test-notification", h.SendMyTestSmartNotification)
		p.Get("/smart-notifications/history", h.GetMySmartNotificationHistory)
	})
}

func (h *Handler) GetLiveWeatherAndMealContext(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "public, max-age=30, stale-while-revalidate=60")
	if h.smartNotif == nil {
		slot, labelBn, labelEn, _ := currentDhakaMealContext()
		response.Success(w, http.StatusOK, "Context", map[string]interface{}{
			"enabled": false,
			"meal":    map[string]string{"slot": slot, "label_bn": labelBn, "label_en": labelEn},
		})
		return
	}
	lat, _ := strconv.ParseFloat(r.URL.Query().Get("lat"), 64)
	lng, _ := strconv.ParseFloat(r.URL.Query().Get("lng"), 64)
	data := h.smartNotif.GetLiveContext(r.Context(), lat, lng)
	response.Success(w, http.StatusOK, "Live weather & meal context", data)
}

// GetFeaturedDishesBatch replaces 8 separate N+1 /restaurants/{id}/menu calls on /food with 1 Redis-cached query!
func (h *Handler) GetFeaturedDishesBatch(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "public, max-age=30, stale-while-revalidate=60")
	lat, _ := strconv.ParseFloat(r.URL.Query().Get("lat"), 64)
	lng, _ := strconv.ParseFloat(r.URL.Query().Get("lng"), 64)
	if lat == 0 {
		lat = 23.7465
	}
	if lng == 0 {
		lng = 90.3742
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 48 {
		limit = 24
	}
	radiusKm := h.deliveryRadiusKm(r.Context())
	cacheKey := fmt.Sprintf("food:featured_dishes:%.2f:%.2f:%d:%.0f", lat, lng, limit, radiusKm)
	if h.rdb != nil {
		if raw, err := h.rdb.Get(r.Context(), cacheKey).Bytes(); err == nil && len(raw) > 0 {
			var cached []map[string]interface{}
			if json.Unmarshal(raw, &cached) == nil {
				response.Success(w, http.StatusOK, "Featured dishes", cached)
				return
			}
		}
	}

	var rows []struct {
		ID             uuid.UUID      `gorm:"column:id"`
		MerchantID     uuid.UUID      `gorm:"column:merchant_id"`
		RestaurantName string         `gorm:"column:restaurant_name"`
		FullAddress    string         `gorm:"column:full_address"`
		Name           string         `gorm:"column:name"`
		NameBn         string         `gorm:"column:name_bn"`
		Description    string         `gorm:"column:description"`
		Price          int64          `gorm:"column:price"`
		CompareAtPrice *int64         `gorm:"column:compare_at_price"`
		ImageURLs      pq.StringArray `gorm:"column:image_urls;type:text[]"`
		PrepTimeAvg    int            `gorm:"column:prep_time_avg"`
		DistanceKm     float64        `gorm:"column:distance_km"`
		MerchantLat    *float64       `gorm:"column:merchant_lat"`
		MerchantLng    *float64       `gorm:"column:merchant_lng"`
		Currency       string         `gorm:"column:currency"`
	}

	// Food page: restaurants and takeaways first, plus other stores only for products that are really prepared meals.
	foodRule, _ := h.relevanceFor(r.Context(), "food")
	foodCond, foodRuleArgs := foodRule.cond()
	featuredArgs := append([]interface{}{lng, lat}, foodRuleArgs...)
	featuredArgs = append(featuredArgs, lng, lat, radiusKm, limit)

	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT
			p.id, p.merchant_id, m.business_name AS restaurant_name,
			COALESCE(NULLIF(mc.currency, ''), NULLIF(p.currency, ''), 'BDT') AS currency,
			COALESCE(m.full_address, '') AS full_address,
			p.name, COALESCE(p.name_bn, '') AS name_bn,
			COALESCE(p.description, '') AS description,
			p.price, p.compare_at_price, p.image_urls,
			COALESCE(m.prep_time_avg, 25) AS prep_time_avg,
			CASE WHEN m.location IS NOT NULL THEN
				ROUND((ST_Distance(m.location::geography, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography) / 1000.0)::numeric, 1)
			ELSE 2.0 END AS distance_km,
			CASE WHEN m.location IS NOT NULL THEN ST_Y(m.location::geometry) ELSE NULL END AS merchant_lat,
			CASE WHEN m.location IS NOT NULL THEN ST_X(m.location::geometry) ELSE NULL END AS merchant_lng
		FROM products p
		JOIN merchants m ON m.id = p.merchant_id
		LEFT JOIN countries mc ON mc.id = m.country_id
		LEFT JOIN business_types bt ON bt.slug = m.business_type
		WHERE p.is_available = true AND p.deleted_at IS NULL AND m.status = 'active' AND m.deleted_at IS NULL
			AND `+foodCond+`
			AND (m.location IS NULL OR ST_Distance(m.location::geography, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography) / 1000.0 <= ?)
		ORDER BY m.rating_avg DESC NULLS LAST, distance_km ASC
		LIMIT ?
	`, featuredArgs...).Scan(&rows)

	out := make([]map[string]interface{}, 0, len(rows))
	for _, d := range rows {
		img := ""
		if len(d.ImageURLs) > 0 {
			img = d.ImageURLs[0]
		}
		name := d.Name
		if d.NameBn != "" && !strings.Contains(d.NameBn, "???") && strings.EqualFold(r.URL.Query().Get("lang"), "bn") {
			name = d.NameBn
		}
		// Major units with decimals kept (12.99 stays 12.99), in the store's own currency.
		disc := float64(0)
		if d.CompareAtPrice != nil {
			disc = float64(*d.CompareAtPrice) / 100
		}
		out = append(out, map[string]interface{}{
			"id":              d.ID,
			"restaurantId":    d.MerchantID,
			"restaurantName":  d.RestaurantName,
			"name":            name,
			"description":     d.Description,
			"basePrice":       float64(d.Price) / 100,
			"currency":        d.Currency,
			"discountPrice":   disc,
			"imageUrl":        img,
			"distanceKm":      d.DistanceKm,
			"prepTime":        d.PrepTimeAvg,
			"merchantLat":     d.MerchantLat,
			"merchantLng":     d.MerchantLng,
			"merchantAddress": d.FullAddress,
		})
	}

	if h.rdb != nil && len(out) > 0 {
		if raw, mErr := json.Marshal(out); mErr == nil {
			_ = h.rdb.Set(r.Context(), cacheKey, raw, 60*time.Second).Err()
		}
	}
	response.Success(w, http.StatusOK, "Featured dishes", out)
}

func (h *Handler) SendMyTestSmartNotification(w http.ResponseWriter, r *http.Request) {
	if h.smartNotif == nil {
		response.Error(w, http.StatusServiceUnavailable, "Smart notification engine not initialized")
		return
	}
	userID := middleware.GetUserID(r)
	var req struct {
		SimulateTrigger string  `json:"simulate_trigger"` // optional: rain | hot | cold | breakfast | lunch | snacks | dinner
		Lat             float64 `json:"lat"`
		Lng             float64 `json:"lng"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)

	preview, err := h.smartNotif.SendTestForSingleUser(r.Context(), userID, req.SimulateTrigger, req.Lat, req.Lng)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusCreated, "স্মার্ট নোটিফিকেশন পাঠানো হয়েছে!", preview)
}

func (h *Handler) GetMySmartNotificationHistory(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	var rows []map[string]interface{}
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT id, trigger_type, matched_food, weather_summary, title, body, notification_id, created_at
		FROM smart_notification_logs
		WHERE user_id = ?
		ORDER BY created_at DESC
		LIMIT 20
	`, userID).Scan(&rows)
	if rows == nil {
		rows = []map[string]interface{}{}
	}
	response.Success(w, http.StatusOK, "Smart notification history", rows)
}

func (h *Handler) GetTasteCatalog(w http.ResponseWriter, r *http.Request) {
	slot, labelBn, labelEn, _ := currentDhakaMealContext()
	response.Success(w, http.StatusOK, "Taste catalog", map[string]interface{}{
		"options": TasteCatalog,
		"meal_context": map[string]string{
			"slot":     slot,
			"label_bn": labelBn,
			"label_en": labelEn,
		},
	})
}

// TrackBehaviorEvent logs a search, click, view, add_to_cart, or order signal
// and immediately updates the user's dynamic taste profile.
func (h *Handler) TrackBehaviorEvent(w http.ResponseWriter, r *http.Request) {
	var req struct {
		SessionKey string  `json:"session_key"`
		EventType  string  `json:"event_type"` // search | cuisine_click | view_restaurant | view_item | add_to_cart | order
		QueryText  string  `json:"query_text"`
		CuisineTag string  `json:"cuisine_tag"`
		MerchantID string  `json:"merchant_id"`
		ProductID  string  `json:"product_id"`
		Lat        float64 `json:"lat"`
		Lng        float64 `json:"lng"`
		AreaName   string  `json:"area_name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid tracking payload")
		return
	}

	eType := strings.ToLower(strings.TrimSpace(req.EventType))
	weight, ok := eventWeights[eType]
	if !ok {
		response.Error(w, http.StatusBadRequest, "unsupported event_type")
		return
	}

	userID := middleware.GetUserID(r)
	var userPtr *uuid.UUID
	if userID != uuid.Nil {
		userPtr = &userID
	}
	sess := strings.TrimSpace(req.SessionKey)
	if len(sess) > 120 {
		sess = sess[:120]
	}
	queryText := strings.TrimSpace(req.QueryText)
	if len(queryText) > 200 {
		queryText = queryText[:200]
	}

	// Infer cuisine tags from queryText and explicit cuisineTag
	explicitTag := strings.ToLower(strings.TrimSpace(req.CuisineTag))
	inferred := inferCuisineTags(queryText, explicitTag)
	primaryTag := explicitTag
	if primaryTag == "" && len(inferred) > 0 {
		primaryTag = inferred[0]
	}

	var merchPtr, prodPtr *uuid.UUID
	if mID, err := uuid.Parse(req.MerchantID); err == nil {
		merchPtr = &mID
	}
	if pID, err := uuid.Parse(req.ProductID); err == nil {
		prodPtr = &pID
	}

	ctx := r.Context()
	if err := h.db.WithContext(ctx).Exec(`
		INSERT INTO user_behavior_events (
			id, user_id, session_key, event_type, query_text, cuisine_tag, merchant_id, product_id, created_at
		) VALUES (gen_random_uuid(), ?, ?, ?, NULLIF(?, ''), NULLIF(?, ''), ?, ?, now())
	`, userPtr, sess, eType, queryText, primaryTag, merchPtr, prodPtr).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to store behavior event")
		return
	}

	// Update user_taste_profiles in real time if logged in
	if userID != uuid.Nil {
		h.updateTasteProfileFromSignal(ctx, userID, queryText, inferred, primaryTag, weight, req.Lat, req.Lng, req.AreaName)
	}

	response.Success(w, http.StatusCreated, "signal tracked", map[string]interface{}{
		"event_type":    eType,
		"inferred_tags": inferred,
		"primary_tag":   primaryTag,
	})
}

func (h *Handler) updateTasteProfileFromSignal(
	ctx context.Context,
	userID uuid.UUID,
	queryText string,
	inferred []string,
	primaryTag string,
	weight float64,
	lat, lng float64,
	areaName string,
) {
	var existing struct {
		CuisineScores  []byte         `gorm:"column:cuisine_scores"`
		TopSearchTerms pq.StringArray `gorm:"column:top_search_terms;type:text[]"`
	}
	_ = h.db.WithContext(ctx).Raw(`
		SELECT cuisine_scores, top_search_terms FROM user_taste_profiles WHERE user_id = ?
	`, userID).Scan(&existing)

	scores := map[string]float64{}
	if len(existing.CuisineScores) > 0 {
		_ = json.Unmarshal(existing.CuisineScores, &scores)
	}

	tagsToBoost := make([]string, 0, len(inferred)+1)
	seen := map[string]bool{}
	for _, t := range inferred {
		if t != "" && !seen[t] {
			seen[t] = true
			tagsToBoost = append(tagsToBoost, t)
		}
	}
	if primaryTag != "" && !seen[primaryTag] {
		tagsToBoost = append(tagsToBoost, primaryTag)
	}

	for _, tag := range tagsToBoost {
		scores[tag] = math.Round((scores[tag]+weight)*10) / 10
	}

	terms := make([]string, 0, 10)
	if len(queryText) >= 2 {
		terms = append(terms, queryText)
	}
	for _, old := range existing.TopSearchTerms {
		if len(terms) >= 10 {
			break
		}
		if !strings.EqualFold(old, queryText) && strings.TrimSpace(old) != "" {
			terms = append(terms, old)
		}
	}

	scoreBytes, _ := json.Marshal(scores)
	var latPtr, lngPtr *float64
	if lat != 0 && lng != 0 {
		latPtr = &lat
		lngPtr = &lng
	}
	areaTrim := strings.TrimSpace(areaName)

	_ = h.db.WithContext(ctx).Exec(`
		INSERT INTO user_taste_profiles (user_id, cuisine_scores, top_search_terms, last_lat, last_lng, last_area_name, updated_at)
		VALUES (?, ?::jsonb, ?, ?, ?, NULLIF(?, ''), now())
		ON CONFLICT (user_id) DO UPDATE SET
			cuisine_scores = EXCLUDED.cuisine_scores,
			top_search_terms = EXCLUDED.top_search_terms,
			last_lat = COALESCE(EXCLUDED.last_lat, user_taste_profiles.last_lat),
			last_lng = COALESCE(EXCLUDED.last_lng, user_taste_profiles.last_lng),
			last_area_name = COALESCE(EXCLUDED.last_area_name, user_taste_profiles.last_area_name),
			updated_at = now()
	`, userID, string(scoreBytes), pq.Array(terms), latPtr, lngPtr, areaTrim)
}

func (h *Handler) GetUserTastePreferences(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	var row struct {
		PreferredCuisines pq.StringArray `gorm:"column:preferred_cuisines;type:text[]"`
		CuisineScores     []byte         `gorm:"column:cuisine_scores"`
		TopSearchTerms    pq.StringArray `gorm:"column:top_search_terms;type:text[]"`
		SmartNotifOptIn   *bool          `gorm:"column:smart_notif_opt_in"`
		LastAreaName      string         `gorm:"column:last_area_name"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT preferred_cuisines, cuisine_scores, top_search_terms, smart_notif_opt_in, COALESCE(last_area_name, '') AS last_area_name
		FROM user_taste_profiles WHERE user_id = ?
	`, userID).Scan(&row)

	scores := map[string]float64{}
	if len(row.CuisineScores) > 0 {
		_ = json.Unmarshal(row.CuisineScores, &scores)
	}
	optIn := true
	if row.SmartNotifOptIn != nil {
		optIn = *row.SmartNotifOptIn
	}
	prefs := []string(row.PreferredCuisines)
	if prefs == nil {
		prefs = []string{}
	}
	terms := []string(row.TopSearchTerms)
	if terms == nil {
		terms = []string{}
	}

	response.Success(w, http.StatusOK, "User taste preferences", map[string]interface{}{
		"preferred_cuisines": prefs,
		"cuisine_scores":     scores,
		"top_search_terms":   terms,
		"smart_notif_opt_in": optIn,
		"last_area_name":     row.LastAreaName,
		"catalog":            TasteCatalog,
	})
}

func (h *Handler) UpdateUserTastePreferences(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	var req struct {
		PreferredCuisines []string `json:"preferred_cuisines"`
		SmartNotifOptIn   *bool    `json:"smart_notif_opt_in"`
		Lat               float64  `json:"lat"`
		Lng               float64  `json:"lng"`
		AreaName          string   `json:"area_name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid preferences payload")
		return
	}

	clean := make([]string, 0, len(req.PreferredCuisines))
	seen := map[string]bool{}
	for _, c := range req.PreferredCuisines {
		k := strings.ToLower(strings.TrimSpace(c))
		if k != "" && !seen[k] {
			seen[k] = true
			clean = append(clean, k)
		}
	}

	optIn := true
	if req.SmartNotifOptIn != nil {
		optIn = *req.SmartNotifOptIn
	}
	var latPtr, lngPtr *float64
	if req.Lat != 0 && req.Lng != 0 {
		latPtr = &req.Lat
		lngPtr = &req.Lng
	}
	areaTrim := strings.TrimSpace(req.AreaName)

	ctx := r.Context()
	if err := h.db.WithContext(ctx).Exec(`
		INSERT INTO user_taste_profiles (user_id, preferred_cuisines, smart_notif_opt_in, last_lat, last_lng, last_area_name, updated_at)
		VALUES (?, ?, ?, ?, ?, NULLIF(?, ''), now())
		ON CONFLICT (user_id) DO UPDATE SET
			preferred_cuisines = EXCLUDED.preferred_cuisines,
			smart_notif_opt_in = EXCLUDED.smart_notif_opt_in,
			last_lat = COALESCE(EXCLUDED.last_lat, user_taste_profiles.last_lat),
			last_lng = COALESCE(EXCLUDED.last_lng, user_taste_profiles.last_lng),
			last_area_name = COALESCE(EXCLUDED.last_area_name, user_taste_profiles.last_area_name),
			updated_at = now()
	`, userID, pq.Array(clean), optIn, latPtr, lngPtr, areaTrim).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to save preferences")
		return
	}

	response.Success(w, http.StatusOK, "আপনার খাবারের পছন্দ সংরক্ষিত হয়েছে!", map[string]interface{}{
		"preferred_cuisines": clean,
		"smart_notif_opt_in": optIn,
	})
}

// GetPersonalizedFeed returns personalized dishes & restaurants ranked strictly by:
// 1) User's own recent search terms, 2) Selected food taste chips, 3) Learned click/cart/order history,
// 4) Current Bangladesh meal-time context, and 5) Distance + Rating.
func (h *Handler) GetPersonalizedFeed(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID := middleware.GetUserID(r)
	sessionKey := strings.TrimSpace(r.URL.Query().Get("session_key"))
	lat, _ := strconv.ParseFloat(r.URL.Query().Get("lat"), 64)
	lng, _ := strconv.ParseFloat(r.URL.Query().Get("lng"), 64)
	if lat == 0 {
		lat = 23.7465
	}
	if lng == 0 {
		lng = 90.3742
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 24 {
		limit = 10
	}
	isBn := strings.EqualFold(strings.TrimSpace(r.URL.Query().Get("lang")), "bn")

	slot, labelBn, labelEn, mealTags := currentDhakaMealContext()

	preferredCuisines := []string{}
	cuisineScores := map[string]float64{}
	topSearchTerms := []string{}
	orderedMerchantCounts := map[uuid.UUID]int{}

	if userID != uuid.Nil {
		var prof struct {
			PreferredCuisines pq.StringArray `gorm:"column:preferred_cuisines;type:text[]"`
			CuisineScores     []byte         `gorm:"column:cuisine_scores"`
			TopSearchTerms    pq.StringArray `gorm:"column:top_search_terms;type:text[]"`
		}
		_ = h.db.WithContext(ctx).Raw(`
			SELECT preferred_cuisines, cuisine_scores, top_search_terms
			FROM user_taste_profiles WHERE user_id = ?
		`, userID).Scan(&prof)

		if prof.PreferredCuisines != nil {
			preferredCuisines = []string(prof.PreferredCuisines)
		}
		if len(prof.CuisineScores) > 0 {
			_ = json.Unmarshal(prof.CuisineScores, &cuisineScores)
		}
		if prof.TopSearchTerms != nil {
			topSearchTerms = []string(prof.TopSearchTerms)
		}

		// Also enrich with user's past real ordered dishes & merchants!
		var pastOrders []struct {
			MerchantID  uuid.UUID `gorm:"column:merchant_id"`
			ProductName string    `gorm:"column:product_name"`
			Cnt         int       `gorm:"column:cnt"`
		}
		_ = h.db.WithContext(ctx).Raw(`
			SELECT o.merchant_id, oi.product_name, COUNT(*) AS cnt
			FROM order_items oi
			JOIN orders o ON o.id = oi.order_id
			WHERE o.user_id = ? AND o.status NOT IN ('cancelled')
			GROUP BY o.merchant_id, oi.product_name
			ORDER BY cnt DESC
			LIMIT 25
		`, userID).Scan(&pastOrders)
		for _, po := range pastOrders {
			orderedMerchantCounts[po.MerchantID] += po.Cnt
			for _, tag := range inferCuisineTags(po.ProductName) {
				cuisineScores[tag] += float64(po.Cnt) * 4.0
			}
		}
	} else if sessionKey != "" {
		// Guest session personalization from recent searches & clicks!
		var guestEvs []struct {
			EventType  string `gorm:"column:event_type"`
			QueryText  string `gorm:"column:query_text"`
			CuisineTag string `gorm:"column:cuisine_tag"`
		}
		_ = h.db.WithContext(ctx).Raw(`
			SELECT event_type, COALESCE(query_text, '') AS query_text, COALESCE(cuisine_tag, '') AS cuisine_tag
			FROM user_behavior_events
			WHERE session_key = ? AND created_at > now() - interval '14 days'
			ORDER BY created_at DESC
			LIMIT 30
		`, sessionKey).Scan(&guestEvs)

		seenTerm := map[string]bool{}
		for _, ev := range guestEvs {
			wgt := eventWeights[ev.EventType]
			if wgt == 0 {
				wgt = 2.0
			}
			if ev.QueryText != "" && !seenTerm[strings.ToLower(ev.QueryText)] && len(topSearchTerms) < 8 {
				seenTerm[strings.ToLower(ev.QueryText)] = true
				topSearchTerms = append(topSearchTerms, ev.QueryText)
			}
			for _, tag := range inferCuisineTags(ev.QueryText, ev.CuisineTag) {
				cuisineScores[tag] += wgt
			}
			if ev.CuisineTag != "" {
				cuisineScores[ev.CuisineTag] += wgt
			}
		}
	}

	// Build preferred set & top learned cuisines
	prefSet := map[string]bool{}
	for _, p := range preferredCuisines {
		prefSet[p] = true
		cuisineScores[p] += 10.0
	}
	mealSet := map[string]bool{}
	for _, mt := range mealTags {
		mealSet[mt] = true
	}

	type kv struct {
		K string
		V float64
	}
	rankedTags := make([]kv, 0, len(cuisineScores))
	for k, v := range cuisineScores {
		if v > 0 {
			rankedTags = append(rankedTags, kv{k, v})
		}
	}
	sort.Slice(rankedTags, func(i, j int) bool { return rankedTags[i].V > rankedTags[j].V })
	topCuisines := make([]string, 0, 5)
	for i := 0; i < len(rankedTags) && i < 5; i++ {
		topCuisines = append(topCuisines, rankedTags[i].K)
	}

	isPersonalized := len(preferredCuisines) > 0 || len(topSearchTerms) > 0 || len(topCuisines) > 0

	// 1. Score Available Dishes
	var rawDishes []struct {
		ID             uuid.UUID      `gorm:"column:id"`
		MerchantID     uuid.UUID      `gorm:"column:merchant_id"`
		Name           string         `gorm:"column:name"`
		NameBn         string         `gorm:"column:name_bn"`
		Description    string         `gorm:"column:description"`
		Price          int64          `gorm:"column:price"`
		CompareAtPrice *int64         `gorm:"column:compare_at_price"`
		ImageURLs      pq.StringArray `gorm:"column:image_urls;type:text[]"`
		DietaryTags    pq.StringArray `gorm:"column:dietary_tags;type:text[]"`
		RestaurantName string         `gorm:"column:restaurant_name"`
		RestaurantSlug string         `gorm:"column:restaurant_slug"`
		RatingAvg      float64        `gorm:"column:rating_avg"`
		PrepTimeAvg    int            `gorm:"column:prep_time_avg"`
		DistanceKm     float64        `gorm:"column:distance_km"`
		Currency       string         `gorm:"column:currency"`
	}

	radiusKm := h.deliveryRadiusKm(ctx)

	feedRule, _ := h.relevanceFor(ctx, "food")
	feedCond, feedRuleArgs := feedRule.cond()
	feedArgs := append([]interface{}{lng, lat}, feedRuleArgs...)
	feedArgs = append(feedArgs, lng, lat, radiusKm)

	_ = h.db.WithContext(ctx).Raw(`
		SELECT
			p.id, p.merchant_id, p.name, COALESCE(p.name_bn, '') AS name_bn,
			COALESCE(p.description, '') AS description,
			p.price, p.compare_at_price, p.image_urls, p.dietary_tags,
			COALESCE(NULLIF(mc.currency, ''), NULLIF(p.currency, ''), 'BDT') AS currency,
			m.business_name AS restaurant_name, COALESCE(m.slug, '') AS restaurant_slug,
			COALESCE(m.rating_avg, 4.6) AS rating_avg,
			COALESCE(m.prep_time_avg, 25) AS prep_time_avg,
			CASE WHEN m.location IS NOT NULL THEN
				ROUND((ST_Distance(m.location::geography, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography) / 1000.0)::numeric, 1)
			ELSE 2.5 END AS distance_km
		FROM products p
		JOIN merchants m ON m.id = p.merchant_id
		LEFT JOIN countries mc ON mc.id = m.country_id
		LEFT JOIN business_types bt ON bt.slug = m.business_type
		WHERE p.is_available = true AND p.deleted_at IS NULL AND m.status = 'active' AND m.deleted_at IS NULL
			AND `+feedCond+`
			AND m.location IS NOT NULL
			AND ST_DWithin(m.location::geography, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography, ? * 1000)
		LIMIT 160
	`, feedArgs...).Scan(&rawDishes)

	type scoredDish struct {
		Item  map[string]interface{}
		Score float64
	}
	scoredDishes := make([]scoredDish, 0, len(rawDishes))

	for _, d := range rawDishes {
		haystack := strings.ToLower(d.Name + " " + d.NameBn + " " + d.Description + " " + d.RestaurantName + " " + strings.Join(d.DietaryTags, " "))
		dishTags := inferCuisineTags(haystack)
		score := d.RatingAvg*2.0 + math.Max(0, 6.0-d.DistanceKm)
		reasonBn := fmt.Sprintf("%s-এর সেরা পছন্দ", labelBn)
		reasonEn := fmt.Sprintf("Top pick for %s", labelEn)
		badgeBn := labelBn
		badgeEn := labelEn

		// Priority 1: Direct search term match (both raw substring AND bilingual inferred cuisine match!)
		matchedSearch := ""
		dishTagSet := map[string]bool{}
		for _, dt := range dishTags {
			dishTagSet[dt] = true
		}
		for idx, term := range topSearchTerms {
			tLower := strings.ToLower(strings.TrimSpace(term))
			directHit := len(tLower) >= 2 && strings.Contains(haystack, tLower)
			tagHit := false
			if !directHit && len(tLower) >= 2 {
				for _, st := range inferCuisineTags(tLower) {
					if dishTagSet[st] {
						tagHit = true
						break
					}
				}
			}
			if directHit || tagHit {
				boost := 30.0 - float64(idx)*2.0
				if !directHit {
					boost -= 4.0
				}
				if boost < 12.0 {
					boost = 12.0
				}
				score += boost
				if matchedSearch == "" {
					matchedSearch = term
				}
			}
		}

		// Priority 2: Explicit preferred cuisines + learned taste scores
		matchedPref := ""
		bestLearnedTag := ""
		bestLearnedVal := 0.0
		for _, tag := range dishTags {
			if prefSet[tag] {
				score += 18.0
				if matchedPref == "" {
					matchedPref = tag
				}
			}
			if val := cuisineScores[tag]; val > 0 {
				score += math.Min(val*1.5, 22.0)
				if val > bestLearnedVal {
					bestLearnedVal = val
					bestLearnedTag = tag
				}
			}
			if mealSet[tag] {
				score += 5.0
			}
		}

		// Priority 3: User previously ordered from this merchant
		if cnt := orderedMerchantCounts[d.MerchantID]; cnt > 0 {
			score += math.Min(float64(cnt)*4.0, 14.0)
		}

		if matchedSearch != "" {
			reasonBn = fmt.Sprintf("আপনি \"%s\" খুঁজেছিলেন", matchedSearch)
			reasonEn = fmt.Sprintf("Matched your \"%s\" search", matchedSearch)
			badgeBn = "আপনার সার্চ ম্যাচ"
			badgeEn = "Search Match"
		} else if matchedPref != "" {
			reasonBn = fmt.Sprintf("আপনার পছন্দের %s", tasteLabelBn(matchedPref))
			reasonEn = fmt.Sprintf("Matches your %s taste", tasteLabelEn(matchedPref))
			badgeBn = "আপনার পছন্দ"
			badgeEn = "Your Taste"
		} else if bestLearnedTag != "" {
			reasonBn = fmt.Sprintf("আপনার আগ্রহ অনুযায়ী (%s)", tasteLabelBn(bestLearnedTag))
			reasonEn = fmt.Sprintf("Picked for you (%s)", tasteLabelEn(bestLearnedTag))
			badgeBn = "আপনার জন্য"
			badgeEn = "For You"
		} else if orderedMerchantCounts[d.MerchantID] > 0 {
			reasonBn = "আগেও এখান থেকে অর্ডার করেছেন"
			reasonEn = "Ordered here before"
			badgeBn = "রি-অর্ডার ফেভারিট"
			badgeEn = "Order Again"
		}
		reason := reasonEn
		badge := badgeEn
		if isBn {
			reason = reasonBn
			badge = badgeBn
		}

		img := ""
		if len(d.ImageURLs) > 0 {
			img = d.ImageURLs[0]
		}
		// products.price/compare_at_price are stored in paisa (smallest unit); convert to
		// taka here like GetFeaturedDishesBatch does, or the UI shows a 100x-inflated price.
		// Major units with decimals kept, in the store's own currency (the app converts it for the viewer).
		var compareAtTaka *float64
		if d.CompareAtPrice != nil {
			v := float64(*d.CompareAtPrice) / 100
			compareAtTaka = &v
		}
		scoredDishes = append(scoredDishes, scoredDish{
			Score: math.Round(score*10) / 10,
			Item: map[string]interface{}{
				"id":               d.ID,
				"merchant_id":      d.MerchantID,
				"name":             d.Name,
				"name_bn":          d.NameBn,
				"description":      d.Description,
				"price":            float64(d.Price) / 100,
				"currency":         d.Currency,
				"compare_at_price": compareAtTaka,
				"image_url":        img,
				"restaurant_name":  d.RestaurantName,
				"restaurant_slug":  d.RestaurantSlug,
				"rating_avg":       d.RatingAvg,
				"prep_time_avg":    d.PrepTimeAvg,
				"distance_km":      d.DistanceKm,
				"match_score":      math.Round(score*10) / 10,
				"match_reason":     reason,
				"match_reason_en":  reasonEn,
				"match_reason_bn":  reasonBn,
				"match_badge":      badge,
				"match_badge_en":   badgeEn,
				"match_badge_bn":   badgeBn,
				"tags":             dishTags,
			},
		})
	}

	sort.Slice(scoredDishes, func(i, j int) bool { return scoredDishes[i].Score > scoredDishes[j].Score })
	recDishes := make([]map[string]interface{}, 0, limit)
	for i := 0; i < len(scoredDishes) && i < limit; i++ {
		recDishes = append(recDishes, scoredDishes[i].Item)
	}

	// 2. Score Active Restaurants
	var rawRests []struct {
		ID           uuid.UUID `gorm:"column:id"`
		BusinessName string    `gorm:"column:business_name"`
		Slug         string    `gorm:"column:slug"`
		Description  string    `gorm:"column:description"`
		BannerURL    string    `gorm:"column:banner_url"`
		RatingAvg    float64   `gorm:"column:rating_avg"`
		RatingCount  int       `gorm:"column:rating_count"`
		PrepTimeAvg  int       `gorm:"column:prep_time_avg"`
		DistanceKm   float64   `gorm:"column:distance_km"`
	}
	_ = h.db.WithContext(ctx).Raw(`
		SELECT
			m.id, m.business_name, COALESCE(m.slug, '') AS slug,
			COALESCE(m.description, '') AS description,
			COALESCE(m.cover_image_url, m.logo_url, '') AS banner_url,
			COALESCE(m.rating_avg, 4.6) AS rating_avg,
			COALESCE(m.rating_count, 50) AS rating_count,
			COALESCE(m.prep_time_avg, 25) AS prep_time_avg,
			CASE WHEN m.location IS NOT NULL THEN
				ROUND((ST_Distance(m.location::geography, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography) / 1000.0)::numeric, 1)
			ELSE 2.5 END AS distance_km
		FROM merchants m
		WHERE m.status = 'active' AND m.deleted_at IS NULL
			AND (m.business_type IS NULL OR m.business_type NOT IN ('grocery', 'grocery_mart', 'mart', 'pharmacy', 'convenience', 'retail', 'super_store', 'pound_store', 'corner_shop'))
			AND m.location IS NOT NULL
			AND ST_DWithin(m.location::geography, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography, ? * 1000)
		LIMIT 60
	`, lng, lat, lng, lat, radiusKm).Scan(&rawRests)

	// Aggregate best dish match per restaurant so a merchant serving searched dishes ranks high!
	merchantDishBoost := map[uuid.UUID]float64{}
	merchantDishReason := map[uuid.UUID]string{}
	for _, sd := range scoredDishes {
		if mid, ok := sd.Item["merchant_id"].(uuid.UUID); ok {
			if sd.Score > merchantDishBoost[mid] {
				merchantDishBoost[mid] = sd.Score
				if rsn, ok2 := sd.Item["match_reason"].(string); ok2 {
					merchantDishReason[mid] = rsn
				}
			}
		}
	}

	type scoredRest struct {
		Item  map[string]interface{}
		Score float64
	}
	scoredRests := make([]scoredRest, 0, len(rawRests))
	for _, m := range rawRests {
		haystack := strings.ToLower(m.BusinessName + " " + m.Description)
		score := m.RatingAvg*2.0 + math.Max(0, 6.0-m.DistanceKm) + merchantDishBoost[m.ID]*0.55
		reason := merchantDishReason[m.ID]
		if reason == "" {
			if isBn {
				reason = fmt.Sprintf("%s-এ জনপ্রিয়", labelBn)
			} else {
				reason = fmt.Sprintf("Popular for %s", labelEn)
			}
		}
		for _, term := range topSearchTerms {
			tLower := strings.ToLower(strings.TrimSpace(term))
			if len(tLower) >= 2 && strings.Contains(haystack, tLower) {
				score += 22.0
				if isBn {
					reason = fmt.Sprintf("আপনার সার্চ \"%s\"-এর সেরা রেস্তোরাঁ", term)
				} else {
					reason = fmt.Sprintf("Top match for \"%s\"", term)
				}
				break
			}
		}
		if cnt := orderedMerchantCounts[m.ID]; cnt > 0 {
			score += math.Min(float64(cnt)*5.0, 15.0)
			if merchantDishReason[m.ID] == "" {
				if isBn {
					reason = "আপনার নিয়মিত পছন্দের রেস্তোরাঁ"
				} else {
					reason = "One of your favorites"
				}
			}
		}
		scoredRests = append(scoredRests, scoredRest{
			Score: math.Round(score*10) / 10,
			Item: map[string]interface{}{
				"id":            m.ID,
				"business_name": m.BusinessName,
				"slug":          m.Slug,
				"description":   m.Description,
				"banner_url":    m.BannerURL,
				"rating_avg":    m.RatingAvg,
				"rating_count":  m.RatingCount,
				"prep_time_avg": m.PrepTimeAvg,
				"distance_km":   m.DistanceKm,
				"match_score":   math.Round(score*10) / 10,
				"match_reason":  reason,
			},
		})
	}
	sort.Slice(scoredRests, func(i, j int) bool { return scoredRests[i].Score > scoredRests[j].Score })
	recRests := make([]map[string]interface{}, 0, 8)
	for i := 0; i < len(scoredRests) && i < 8; i++ {
		recRests = append(recRests, scoredRests[i].Item)
	}

	response.Success(w, http.StatusOK, "Personalized food feed", map[string]interface{}{
		"personalized": isPersonalized,
		"meal_context": map[string]string{
			"slot":     slot,
			"label_bn": labelBn,
			"label_en": labelEn,
		},
		"active_signals": map[string]interface{}{
			"preferred_cuisines": preferredCuisines,
			"top_search_terms":   topSearchTerms,
			"top_cuisines":       topCuisines,
		},
		"recommended_dishes":      recDishes,
		"recommended_restaurants": recRests,
	})
}
