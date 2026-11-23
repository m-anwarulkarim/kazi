package smartnotif

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/modules/notification"
	"github.com/lib/pq"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type EngineConfig struct {
	Enabled          bool
	Timezone         string
	MaxPerDay        int
	CooldownHours    int
	QuietStartHour   int
	QuietEndHour     int
	CheckIntervalMin int
	DefaultLat       float64
	DefaultLng       float64
}

func LoadEngineConfig() EngineConfig {
	return EngineConfig{
		Enabled:          envBool("SMART_NOTIF_ENABLED", true),
		Timezone:         envStr("SMART_NOTIF_TIMEZONE", "Asia/Dhaka"),
		MaxPerDay:        envInt("SMART_NOTIF_MAX_PER_DAY", 3),
		CooldownHours:    envInt("SMART_NOTIF_COOLDOWN_HOURS", 4),
		QuietStartHour:   envInt("SMART_NOTIF_QUIET_START_HOUR", 23),
		QuietEndHour:     envInt("SMART_NOTIF_QUIET_END_HOUR", 7),
		CheckIntervalMin: envInt("SMART_NOTIF_CHECK_INTERVAL_MIN", 15),
		DefaultLat:       envFloat("SMART_NOTIF_DEFAULT_LAT", 23.8103),
		DefaultLng:       envFloat("SMART_NOTIF_DEFAULT_LNG", 90.4125),
	}
}

type MealContext struct {
	Slot        string   `json:"slot"`
	LabelBn     string   `json:"label_bn"`
	LabelEn     string   `json:"label_en"`
	Emoji       string   `json:"emoji"`
	ActiveMeal  bool     `json:"active_meal"`
	DefaultFood string   `json:"default_food"`
	FoodTags    []string `json:"food_tags"`
}

type DispatchResult struct {
	TriggerType    string           `json:"trigger_type"`
	Weather        *WeatherSnapshot `json:"weather"`
	Meal           MealContext      `json:"meal"`
	UsersEvaluated int              `json:"users_evaluated"`
	SentCount      int              `json:"sent_count"`
	SkippedReason  string           `json:"skipped_reason,omitempty"`
}

type SentPreview struct {
	NotificationID uuid.UUID        `json:"notification_id"`
	UserID         uuid.UUID        `json:"user_id"`
	TriggerType    string           `json:"trigger_type"`
	MatchedFood    string           `json:"matched_food"`
	Title          string           `json:"title"`
	Body           string           `json:"body"`
	LinkURL        string           `json:"link_url"`
	Weather        *WeatherSnapshot `json:"weather"`
}

type Engine struct {
	db          *gorm.DB
	rdb         *redis.Client
	notif       notification.NotificationService
	weather     *WeatherService
	cfg         EngineConfig
	log         *zap.Logger
	toneAdapter *ToneAdapter
}

// SetToneAdapter wires in optional LLM-based notification tone
// personalization. Safe to never call — e.toneAdapter stays nil and
// SendForUser simply skips tone adaptation.
func (e *Engine) SetToneAdapter(t *ToneAdapter) {
	e.toneAdapter = t
}

func NewEngine(db *gorm.DB, rdb *redis.Client, notifSvc notification.NotificationService, logger *zap.Logger) *Engine {
	if logger == nil {
		logger, _ = zap.NewProduction()
	}
	return &Engine{
		db:      db,
		rdb:     rdb,
		notif:   notifSvc,
		weather: NewWeatherService(rdb),
		cfg:     LoadEngineConfig(),
		log:     logger,
	}
}

func (e *Engine) Weather() *WeatherService {
	return e.weather
}

func (e *Engine) Config() EngineConfig {
	return e.cfg
}

func (e *Engine) location() *time.Location {
	loc, err := time.LoadLocation(e.cfg.Timezone)
	if err != nil {
		return time.FixedZone("BST", 6*3600)
	}
	return loc
}

func (e *Engine) CurrentMealContext(now time.Time) MealContext {
	local := now.In(e.location())
	h := local.Hour()
	m := local.Minute()
	mins := h*60 + m

	switch {
	case mins >= 7*60+30 && mins < 10*60+30:
		return MealContext{Slot: "breakfast", LabelBn: "সকালের নাস্তা", LabelEn: "Breakfast Time", Emoji: "🥐", ActiveMeal: true, DefaultFood: "পরোটা ও নাস্তা", FoodTags: []string{"breakfast", "coffee", "deshi"}}
	case mins >= 12*60 && mins < 14*60+30:
		return MealContext{Slot: "lunch", LabelBn: "দুপুরের লাঞ্চ", LabelEn: "Lunch Time", Emoji: "🍛", ActiveMeal: true, DefaultFood: "কাচ্চি ও বিরিয়ানি", FoodTags: []string{"biryani", "deshi", "chicken", "asian"}}
	case mins >= 16*60+30 && mins < 18*60+30:
		return MealContext{Slot: "snacks", LabelBn: "বিকেলের নাস্তা ও চা", LabelEn: "Afternoon Cravings", Emoji: "🍔", ActiveMeal: true, DefaultFood: "বার্গার ও কফি", FoodTags: []string{"burger", "coffee", "chicken", "sweets", "pizza"}}
	case mins >= 19*60+30 && mins < 22*60:
		return MealContext{Slot: "dinner", LabelBn: "রাতের ডিনার", LabelEn: "Dinner Time", Emoji: "🍽️", ActiveMeal: true, DefaultFood: "কাবাব ও বিরিয়ানি", FoodTags: []string{"biryani", "kebab", "pizza", "deshi", "asian"}}
	case mins >= 22*60 && mins < 23*60:
		return MealContext{Slot: "late_night", LabelBn: "লেট-নাইট ক্রেভিং", LabelEn: "Late-Night Bites", Emoji: "🌙", ActiveMeal: true, DefaultFood: "পিৎজা ও বার্গার", FoodTags: []string{"burger", "pizza", "kebab", "biryani"}}
	default:
		return MealContext{Slot: "between_meals", LabelBn: "যেকোনো সময়ের খাবার", LabelEn: "Anytime Cravings", Emoji: "✨", ActiveMeal: false, DefaultFood: "পছন্দের খাবার", FoodTags: []string{"biryani", "burger", "pizza"}}
	}
}

type EffectiveConfig struct {
	Enabled          bool    `json:"enabled"`
	Provider         string  `json:"provider"`
	Timezone         string  `json:"timezone"`
	MaxPerDay        int     `json:"max_per_day"`
	CooldownHours    int     `json:"cooldown_hours"`
	QuietStartHour   int     `json:"quiet_start_hour"`
	QuietEndHour     int     `json:"quiet_end_hour"`
	CheckIntervalMin int     `json:"check_interval_min"`
	HotTempC         float64 `json:"hot_temp_c"`
	ColdTempC        float64 `json:"cold_temp_c"`
	RainThresholdMM  float64 `json:"rain_threshold_mm"`
}

// GetEffectiveConfig merges .env defaults with live Admin overrides stored in system_settings.
func (e *Engine) GetEffectiveConfig(ctx context.Context) EffectiveConfig {
	wCfg := LoadWeatherConfig()
	eff := EffectiveConfig{
		Enabled:          e.cfg.Enabled,
		Provider:         wCfg.Provider,
		Timezone:         e.cfg.Timezone,
		MaxPerDay:        e.cfg.MaxPerDay,
		CooldownHours:    e.cfg.CooldownHours,
		QuietStartHour:   e.cfg.QuietStartHour,
		QuietEndHour:     e.cfg.QuietEndHour,
		CheckIntervalMin: e.cfg.CheckIntervalMin,
		HotTempC:         wCfg.HotTempC,
		ColdTempC:        wCfg.ColdTempC,
		RainThresholdMM:  wCfg.RainThreshold,
	}

	var rows []struct {
		Key   string `gorm:"column:key"`
		Value string `gorm:"column:value"`
	}
	_ = e.db.WithContext(ctx).Raw(`
		SELECT key, value FROM system_settings WHERE key LIKE 'smart_notif.%'
	`).Scan(&rows)

	for _, row := range rows {
		val := strings.TrimSpace(row.Value)
		if val == "" {
			continue
		}
		switch row.Key {
		case "smart_notif.enabled":
			eff.Enabled = strings.EqualFold(val, "true") || val == "1" || strings.EqualFold(val, "yes")
		case "smart_notif.max_per_day":
			if n, err := strconv.Atoi(val); err == nil && n >= 1 && n <= 20 {
				eff.MaxPerDay = n
			}
		case "smart_notif.cooldown_hours":
			if n, err := strconv.Atoi(val); err == nil && n >= 1 && n <= 24 {
				eff.CooldownHours = n
			}
		case "smart_notif.quiet_start_hour":
			if n, err := strconv.Atoi(val); err == nil && n >= 0 && n <= 23 {
				eff.QuietStartHour = n
			}
		case "smart_notif.quiet_end_hour":
			if n, err := strconv.Atoi(val); err == nil && n >= 0 && n <= 23 {
				eff.QuietEndHour = n
			}
		case "smart_notif.hot_temp_c":
			if f, err := strconv.ParseFloat(val, 64); err == nil && f >= 20 && f <= 50 {
				eff.HotTempC = f
			}
		case "smart_notif.cold_temp_c":
			if f, err := strconv.ParseFloat(val, 64); err == nil && f >= 0 && f <= 28 {
				eff.ColdTempC = f
			}
		case "smart_notif.rain_threshold_mm":
			if f, err := strconv.ParseFloat(val, 64); err == nil && f >= 0.1 && f <= 50 {
				eff.RainThresholdMM = f
			}
		}
	}
	return eff
}

func (e *Engine) IsQuietHours(now time.Time) bool {
	return e.isQuietHoursWithCfg(now, e.cfg.QuietStartHour, e.cfg.QuietEndHour)
}

func (e *Engine) isQuietHoursWithCfg(now time.Time, startHour, endHour int) bool {
	h := now.In(e.location()).Hour()
	if startHour > endHour {
		return h >= startHour || h < endHour
	}
	return h >= startHour && h < endHour
}

// IsEnabled checks env flag AND optional system_settings override (`smart_notif.enabled`).
func (e *Engine) IsEnabled(ctx context.Context) bool {
	return e.GetEffectiveConfig(ctx).Enabled
}

// GetLiveContext returns live weather + meal slot + smart craving hint for the UI.
func (e *Engine) GetLiveContext(ctx context.Context, lat, lng float64) map[string]interface{} {
	return e.GetLiveContextWithOptions(ctx, lat, lng, false)
}

func (e *Engine) GetLiveContextWithOptions(ctx context.Context, lat, lng float64, forceRefresh bool) map[string]interface{} {
	eff := e.GetEffectiveConfig(ctx)
	w, _ := e.weather.GetWeatherWithOptions(ctx, lat, lng, forceRefresh, eff.HotTempC, eff.ColdTempC, eff.RainThresholdMM)
	meal := e.CurrentMealContext(time.Now())
	headlineBn := fmt.Sprintf("%s %s — %s অর্ডার করবেন?", meal.Emoji, meal.LabelBn, meal.DefaultFood)
	enTarget := meal.LabelEn
	if !meal.ActiveMeal {
		enTarget = "something delicious"
	}
	headlineEn := fmt.Sprintf("%s %s — Craving %s?", meal.Emoji, meal.LabelEn, strings.ToLower(enTarget))
	trigger := meal.Slot

	if w != nil {
		switch w.Condition {
		case WeatherRain:
			trigger = "rain"
			headlineBn = fmt.Sprintf("🌧️ বাইরে বৃষ্টি (%.0f°C)! গরম খিচুড়ি, কাচ্চি বা চা অর্ডার করবেন?", w.TemperatureC)
			headlineEn = fmt.Sprintf("🌧️ Rainy outside (%.0f°C)! Perfect time for hot comfort food", w.TemperatureC)
		case WeatherHot:
			trigger = "hot"
			headlineBn = fmt.Sprintf("☀️ প্রচণ্ড গরম (%.0f°C)! ঠান্ডা লাচ্ছি, জুস বা আইসক্রিম নিন", w.TemperatureC)
			headlineEn = fmt.Sprintf("☀️ Hot outside (%.0f°C)! Cool down with chilled drinks & desserts", w.TemperatureC)
		case WeatherCold:
			trigger = "cold"
			headlineBn = fmt.Sprintf("❄️ শীতের আবহাওয়া (%.0f°C)! গরম স্যুপ, কফি ও কাবাব উপভোগ করুন", w.TemperatureC)
			headlineEn = fmt.Sprintf("❄️ Chilly weather (%.0f°C)! Warm up with soup, coffee & grill", w.TemperatureC)
		}
	}

	return map[string]interface{}{
		"enabled":     eff.Enabled,
		"quiet_hours": e.isQuietHoursWithCfg(time.Now(), eff.QuietStartHour, eff.QuietEndHour),
		"trigger":     trigger,
		"weather":     w,
		"meal":        meal,
		"headline_bn": headlineBn,
		"headline_en": headlineEn,
	}
}

// RunScheduledCycle executes one smart weather + meal-time notification sweep.
// Protected by a Redis distributed lock so worker + backend never double-send.
func (e *Engine) RunScheduledCycle(ctx context.Context, simulatedTrigger string) (*DispatchResult, error) {
	now := time.Now()
	meal := e.CurrentMealContext(now)
	res := &DispatchResult{Meal: meal}

	eff := e.GetEffectiveConfig(ctx)
	if simulatedTrigger == "" {
		if !eff.Enabled {
			res.SkippedReason = "smart_notif_disabled"
			return res, nil
		}
		if e.isQuietHoursWithCfg(now, eff.QuietStartHour, eff.QuietEndHour) {
			res.SkippedReason = "quiet_hours"
			return res, nil
		}
		// Acquire Redis lock so duplicate runs within 10 minutes are prevented
		if e.rdb != nil {
			ok, _ := e.rdb.SetNX(ctx, "smartnotif:cycle:lock", now.Unix(), 10*time.Minute).Result()
			if !ok {
				res.SkippedReason = "locked_by_recent_run"
				return res, nil
			}
		}
	}

	w, _ := e.weather.GetWeatherWithOptions(ctx, e.cfg.DefaultLat, e.cfg.DefaultLng, false, eff.HotTempC, eff.ColdTempC, eff.RainThresholdMM)
	res.Weather = w

	trigger := strings.ToLower(strings.TrimSpace(simulatedTrigger))
	if trigger == "" {
		if w != nil && (w.Condition == WeatherRain || w.Condition == WeatherHot || w.Condition == WeatherCold) {
			trigger = string(w.Condition)
		} else if meal.ActiveMeal {
			trigger = meal.Slot
		} else {
			res.SkippedReason = "outside_meal_window_and_normal_weather"
			return res, nil
		}
	}
	res.TriggerType = trigger

	// Fetch active opted-in users with taste profiles (or recent customers)
	var users []struct {
		UserID            uuid.UUID      `gorm:"column:user_id"`
		FullName          string         `gorm:"column:full_name"`
		PreferredCuisines pq.StringArray `gorm:"column:preferred_cuisines;type:text[]"`
		TopSearchTerms    pq.StringArray `gorm:"column:top_search_terms;type:text[]"`
		CuisineScores     []byte         `gorm:"column:cuisine_scores"`
		LastLat           *float64       `gorm:"column:last_lat"`
		LastLng           *float64       `gorm:"column:last_lng"`
		LastAreaName      string         `gorm:"column:last_area_name"`
	}

	_ = e.db.WithContext(ctx).Raw(`
		SELECT
			u.id AS user_id,
			COALESCE(u.full_name, 'প্রিয় গ্রাহক') AS full_name,
			COALESCE(tp.preferred_cuisines, '{}'::text[]) AS preferred_cuisines,
			COALESCE(tp.top_search_terms, '{}'::text[]) AS top_search_terms,
			COALESCE(tp.cuisine_scores, '{}'::jsonb) AS cuisine_scores,
			tp.last_lat,
			tp.last_lng,
			COALESCE(tp.last_area_name, 'ঢাকা') AS last_area_name
		FROM users u
		LEFT JOIN user_taste_profiles tp ON tp.user_id = u.id
		WHERE u.deleted_at IS NULL
		  AND u.role IN ('customer', 'super_admin', 'admin')
		  AND COALESCE(tp.smart_notif_opt_in, true) = true
		  AND (tp.user_id IS NOT NULL OR EXISTS (SELECT 1 FROM orders o WHERE o.user_id = u.id))
		ORDER BY tp.updated_at DESC NULLS LAST
		LIMIT 100
	`).Scan(&users)

	res.UsersEvaluated = len(users)
	for _, u := range users {
		if simulatedTrigger == "" && !e.canSendToUser(ctx, u.UserID) {
			continue
		}
		userWeather := w
		if u.LastLat != nil && u.LastLng != nil && *u.LastLat != 0 {
			if uw, err := e.weather.GetWeather(ctx, *u.LastLat, *u.LastLng); err == nil && uw != nil {
				userWeather = uw
			}
		}
		if _, err := e.SendForUser(ctx, u.UserID, u.FullName, []string(u.TopSearchTerms), []string(u.PreferredCuisines), u.CuisineScores, u.LastAreaName, trigger, userWeather, meal); err == nil {
			res.SentCount++
		}
	}

	if res.SentCount > 0 {
		e.log.Info("Smart contextual notifications dispatched",
			zap.String("trigger", trigger),
			zap.Int("sent", res.SentCount),
			zap.Int("evaluated", res.UsersEvaluated),
		)
	}
	return res, nil
}

// SendTestForSingleUser triggers an immediate personalized weather/time notification for ONE user
// (bypasses quiet hours & cooldown so users/admins can verify end-to-end live delivery anytime!).
func (e *Engine) SendTestForSingleUser(ctx context.Context, userID uuid.UUID, simulateTrigger string, lat, lng float64) (*SentPreview, error) {
	var u struct {
		FullName          string         `gorm:"column:full_name"`
		PreferredCuisines pq.StringArray `gorm:"column:preferred_cuisines;type:text[]"`
		TopSearchTerms    pq.StringArray `gorm:"column:top_search_terms;type:text[]"`
		CuisineScores     []byte         `gorm:"column:cuisine_scores"`
		LastLat           *float64       `gorm:"column:last_lat"`
		LastLng           *float64       `gorm:"column:last_lng"`
		LastAreaName      string         `gorm:"column:last_area_name"`
	}
	_ = e.db.WithContext(ctx).Raw(`
		SELECT
			COALESCE(u.full_name, 'প্রিয় গ্রাহক') AS full_name,
			COALESCE(tp.preferred_cuisines, '{}'::text[]) AS preferred_cuisines,
			COALESCE(tp.top_search_terms, '{}'::text[]) AS top_search_terms,
			COALESCE(tp.cuisine_scores, '{}'::jsonb) AS cuisine_scores,
			tp.last_lat, tp.last_lng,
			COALESCE(tp.last_area_name, 'ঢাকা') AS last_area_name
		FROM users u
		LEFT JOIN user_taste_profiles tp ON tp.user_id = u.id
		WHERE u.id = ? LIMIT 1
	`, userID).Scan(&u)

	if lat == 0 && u.LastLat != nil {
		lat = *u.LastLat
	}
	if lng == 0 && u.LastLng != nil {
		lng = *u.LastLng
	}
	w, _ := e.weather.GetWeather(ctx, lat, lng)
	meal := e.CurrentMealContext(time.Now())

	trigger := strings.ToLower(strings.TrimSpace(simulateTrigger))
	if trigger == "" {
		if w != nil && w.Condition != WeatherPleasant {
			trigger = string(w.Condition)
		} else {
			trigger = meal.Slot
		}
	}
	if u.FullName == "" {
		u.FullName = "প্রিয় গ্রাহক"
	}
	if u.LastAreaName == "" {
		u.LastAreaName = "ঢাকা"
	}

	return e.SendForUser(ctx, userID, u.FullName, []string(u.TopSearchTerms), []string(u.PreferredCuisines), u.CuisineScores, u.LastAreaName, trigger, w, meal)
}

func (e *Engine) canSendToUser(ctx context.Context, userID uuid.UUID) bool {
	eff := e.GetEffectiveConfig(ctx)
	var stats struct {
		TodayCount int64      `gorm:"column:today_count"`
		LastSentAt *time.Time `gorm:"column:last_sent_at"`
	}
	_ = e.db.WithContext(ctx).Raw(`
		SELECT
			COUNT(*) FILTER (WHERE created_at >= date_trunc('day', now() AT TIME ZONE 'Asia/Dhaka')) AS today_count,
			MAX(created_at) AS last_sent_at
		FROM smart_notification_logs
		WHERE user_id = ?
	`, userID).Scan(&stats)

	if int(stats.TodayCount) >= eff.MaxPerDay {
		return false
	}
	if stats.LastSentAt != nil && time.Since(*stats.LastSentAt) < time.Duration(eff.CooldownHours)*time.Hour {
		return false
	}
	return true
}

func (e *Engine) pickMatchedFood(topSearches, prefCuisines []string, scoresJSON []byte, trigger string, meal MealContext) (foodLabel string, searchQuery string) {
	// 1. User's own recent search term takes top priority!
	if len(topSearches) > 0 && strings.TrimSpace(topSearches[0]) != "" {
		term := strings.TrimSpace(topSearches[0])
		return term, term
	}
	// 2. Explicit preferred cuisine
	if len(prefCuisines) > 0 && strings.TrimSpace(prefCuisines[0]) != "" {
		k := prefCuisines[0]
		return cuisineBnLabel(k), k
	}
	// 3. Highest learned cuisine score
	if len(scoresJSON) > 0 {
		scores := map[string]float64{}
		if json.Unmarshal(scoresJSON, &scores) == nil {
			bestK := ""
			bestV := 0.0
			for k, v := range scores {
				if v > bestV {
					bestV = v
					bestK = k
				}
			}
			if bestK != "" {
				return cuisineBnLabel(bestK), bestK
			}
		}
	}
	// 4. Contextual food fallback matched strictly to the active/simulated trigger!
	switch trigger {
	case "rain":
		return "ভুনা খিচুড়ি ও কাচ্চি", "খিচুড়ি"
	case "hot":
		return "ঠান্ডা লাচ্ছি, জুস ও আইসক্রিম", "জুস"
	case "cold":
		return "স্যুপ, কফি ও কাবাব", "কাবাব"
	case "breakfast":
		return "পরোটা, নাস্তা ও চা", "নাস্তা"
	case "lunch":
		return "কাচ্চি ও বিরিয়ানি", "কাচ্চি"
	case "snacks":
		return "বার্গার, কফি ও স্ন্যাকস", "বার্গার"
	case "dinner":
		return "কাবাব, পিৎজা ও বিরিয়ানি", "কাবাব"
	case "late_night":
		return "পিৎজা ও বার্গার", "পিৎজা"
	default:
		return meal.DefaultFood, "কাচ্চি"
	}
}

func cuisineBnLabel(key string) string {
	labels := map[string]string{
		"biryani":   "কাচ্চি ও বিরিয়ানি",
		"burger":    "বার্গার ও ফ্রাই",
		"pizza":     "পিৎজা ও পাস্তা",
		"kebab":     "কাবাব ও গ্রিল",
		"chicken":   "ফ্রাইড চিকেন",
		"deshi":     "দেশি ও ভুনা খিচুড়ি",
		"asian":     "চাইনিজ ও নুডলস",
		"healthy":   "হেলদি সালাদ ও বোল",
		"sweets":    "মিষ্টি ও ডেজার্ট",
		"coffee":    "কফি, চা ও জুস",
		"spicy":     "ঝাল ও নাগা স্পেশাল",
		"breakfast": "সকালের নাস্তা",
	}
	if v, ok := labels[strings.ToLower(key)]; ok {
		return v
	}
	return key
}

func (e *Engine) SendForUser(
	ctx context.Context,
	userID uuid.UUID,
	fullName string,
	topSearches []string,
	prefCuisines []string,
	scoresJSON []byte,
	areaName string,
	trigger string,
	w *WeatherSnapshot,
	meal MealContext,
) (*SentPreview, error) {
	matchedFood, queryKey := e.pickMatchedFood(topSearches, prefCuisines, scoresJSON, trigger, meal)
	nameFields := strings.Fields(strings.TrimSpace(fullName))
	firstName := ""
	if len(nameFields) > 0 {
		firstName = nameFields[0]
	}
	if firstName == "" {
		firstName = "প্রিয় গ্রাহক"
	}
	tempStr := "২৭°C"
	weatherSummary := "Pleasant"
	if w != nil {
		tempStr = fmt.Sprintf("%.0f°C", w.TemperatureC)
		weatherSummary = w.SummaryBn
	}

	var title, body string
	switch trigger {
	case "rain":
		title = fmt.Sprintf("🌧️ বাইরে বৃষ্টি! গরম %s অর্ডার করবেন?", matchedFood)
		body = fmt.Sprintf("%s, %s এলাকায় এখন বৃষ্টি (%s)। ঘরে বসেই আপনার পছন্দের %s মাত্র ২৫-৩০ মিনিটে পেয়ে যান!", firstName, areaName, tempStr, matchedFood)
	case "hot":
		title = fmt.Sprintf("☀️ গরমে (%s) স্বস্তি পেতে %s নিন!", tempStr, matchedFood)
		body = fmt.Sprintf("%s, ভ্যাপসা গরমে বাইরে যাওয়ার দরকার নেই — আপনার পছন্দের %s ও ঠান্ডা পানীয় সরাসরি দরজায় পৌঁছে যাবে!", firstName, matchedFood)
	case "cold":
		title = fmt.Sprintf("❄️ শীতের আবহাওয়ায় গরম %s খাবেন?", matchedFood)
		body = fmt.Sprintf("%s, %s-এ এখন %s! গরম গরম %s অর্ডার করে আরামে উপভোগ করুন।", firstName, areaName, tempStr, matchedFood)
	case "breakfast":
		title = fmt.Sprintf("🥐 শুভ সকাল %s! সকালের নাস্তায় %s?", firstName, matchedFood)
		body = fmt.Sprintf("দিন শুরু করুন গরম ও টাটকা %s দিয়ে — আপনার আশেপাশের সেরা রেস্তোরাঁ এখন ওপেন!", matchedFood)
	case "lunch":
		title = fmt.Sprintf("🍛 দুপুরের লাঞ্চ টাইম! %s অর্ডার করবেন?", matchedFood)
		body = fmt.Sprintf("%s, আপনার পছন্দের %s এখন গরম গরম প্রস্তুত — দ্রুত ডেলিভারিতে অর্ডার করুন।", firstName, matchedFood)
	case "snacks":
		title = fmt.Sprintf("☕ বিকেলের নাস্তায় %s কেমন হয়?", matchedFood)
		body = fmt.Sprintf("%s, বিকেলের আড্ডা বা কাজের ফাঁকে আপনার পছন্দের %s অর্ডার করুন মাত্র এক ট্যাপে!", firstName, matchedFood)
	case "dinner":
		title = fmt.Sprintf("🍽️ রাতের ডিনারে আপনার পছন্দের %s!", matchedFood)
		body = fmt.Sprintf("%s, সারাদিনের ক্লান্তি শেষে রান্না ছাড়াই উপভোগ করুন গরম %s — এখনই অর্ডার করুন!", firstName, matchedFood)
	default:
		title = fmt.Sprintf("✨ %s, আপনার পছন্দের %s এখন অফারে!", firstName, matchedFood)
		body = fmt.Sprintf("আপনার সার্চ ও পছন্দ অনুযায়ী সেরা %s এখনই দ্রুত ডেলিভারিতে পাওয়া যাচ্ছে!", matchedFood)
	}

	if e.toneAdapter != nil {
		title, body = e.toneAdapter.Adapt(ctx, userID, title, body)
	}

	linkURL := "/food"
	if queryKey != "" {
		linkURL = "/food?q=" + queryKey
	}

	dataBytes, _ := json.Marshal(map[string]interface{}{
		"trigger_type": trigger,
		"matched_food": matchedFood,
		"link_url":     linkURL,
		"weather":      weatherSummary,
	})

	var notifID uuid.UUID
	if e.notif != nil {
		ch := "in_app"
		sent, err := e.notif.SendNotification(ctx, &notification.CreateNotificationRequest{
			UserID:  userID,
			Type:    "smart_craving",
			Title:   title,
			Body:    body,
			Data:    models.JSON(dataBytes),
			Channel: &ch,
		})
		if err != nil {
			return nil, err
		}
		notifID = sent.ID
	} else {
		notifID = uuid.New()
		now := time.Now()
		if err := e.db.WithContext(ctx).Exec(`
			INSERT INTO notifications (id, user_id, type, title, body, data, channel, is_read, sent_at, created_at)
			VALUES (?, ?, 'smart_craving', ?, ?, ?::jsonb, 'in_app', false, ?, ?)
		`, notifID, userID, title, body, string(dataBytes), now, now).Error; err != nil {
			return nil, err
		}
		if e.rdb != nil {
			_ = e.rdb.Del(ctx, fmt.Sprintf("notif:unread:%s", userID.String())).Err()
		}
	}

	_ = e.db.WithContext(ctx).Exec(`
		INSERT INTO smart_notification_logs (id, user_id, trigger_type, matched_food, weather_summary, title, body, notification_id, created_at)
		VALUES (gen_random_uuid(), ?, ?, ?, ?, ?, ?, ?, now())
	`, userID, trigger, matchedFood, weatherSummary, title, body, notifID)

	return &SentPreview{
		NotificationID: notifID,
		UserID:         userID,
		TriggerType:    trigger,
		MatchedFood:    matchedFood,
		Title:          title,
		Body:           body,
		LinkURL:        linkURL,
		Weather:        w,
	}, nil
}

// StartScheduler launches the periodic background weather + meal-time loop.
func (e *Engine) StartScheduler(ctx context.Context) {
	interval := time.Duration(e.cfg.CheckIntervalMin) * time.Minute
	if interval < 5*time.Minute {
		interval = 15 * time.Minute
	}
	go func() {
		// Warm up weather cache 10s after boot
		select {
		case <-ctx.Done():
			return
		case <-time.After(10 * time.Second):
			_, _ = e.weather.GetWeather(ctx, e.cfg.DefaultLat, e.cfg.DefaultLng)
		}

		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if _, err := e.RunScheduledCycle(ctx, ""); err != nil {
					e.log.Warn("Smart notification cycle error", zap.Error(err))
				}
			}
		}
	}()
}
