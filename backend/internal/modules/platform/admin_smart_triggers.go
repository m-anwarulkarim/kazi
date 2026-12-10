package platform

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/modules/smartnotif"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

func (h *Handler) GetAdminSmartTriggersOverview(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	lat, _ := strconv.ParseFloat(r.URL.Query().Get("lat"), 64)
	lng, _ := strconv.ParseFloat(r.URL.Query().Get("lng"), 64)
	forceRefresh := strings.EqualFold(r.URL.Query().Get("force_refresh"), "true") || r.URL.Query().Get("force_refresh") == "1"

	var liveCtx map[string]interface{}
	var effCfg smartnotif.EffectiveConfig
	if h.smartNotif != nil {
		effCfg = h.smartNotif.GetEffectiveConfig(ctx)
		if lat == 0 && lng == 0 {
			defCfg := h.smartNotif.Config()
			lat, lng = defCfg.DefaultLat, defCfg.DefaultLng
		}
		liveCtx = h.smartNotif.GetLiveContextWithOptions(ctx, lat, lng, forceRefresh)
	} else {
		base := smartnotif.LoadEngineConfig()
		wCfg := smartnotif.LoadWeatherConfig()
		effCfg = smartnotif.EffectiveConfig{
			Enabled:          base.Enabled,
			Provider:         wCfg.Provider,
			Timezone:         base.Timezone,
			MaxPerDay:        base.MaxPerDay,
			CooldownHours:    base.CooldownHours,
			QuietStartHour:   base.QuietStartHour,
			QuietEndHour:     base.QuietEndHour,
			CheckIntervalMin: base.CheckIntervalMin,
			HotTempC:         wCfg.HotTempC,
			ColdTempC:        wCfg.ColdTempC,
			RainThresholdMM:  wCfg.RainThreshold,
		}
		liveCtx = map[string]interface{}{"enabled": false}
	}

	var stats struct {
		ProfilesCount      int64   `gorm:"column:profiles_count" json:"profiles_count"`
		OptedInCount       int64   `gorm:"column:opted_in_count" json:"opted_in_count"`
		EligibleUsersCount int64   `gorm:"column:eligible_users_count" json:"eligible_users_count"`
		Searches7d         int64   `gorm:"column:searches_7d" json:"searches_7d"`
		Events7d           int64   `gorm:"column:events_7d" json:"events_7d"`
		SmartNotifsToday   int64   `gorm:"column:smart_notifs_today" json:"smart_notifs_today"`
		SmartNotifsTotal   int64   `gorm:"column:smart_notifs_total" json:"smart_notifs_total"`
		ReadCount          int64   `gorm:"column:read_count" json:"read_count"`
		ReadRatePct        float64 `gorm:"-" json:"read_rate_pct"`
	}
	nowLocal := time.Now().In(middleware.GetLocationFromContext(ctx))
	todayStart := time.Date(nowLocal.Year(), nowLocal.Month(), nowLocal.Day(), 0, 0, 0, 0, nowLocal.Location())

	_ = h.db.WithContext(ctx).Raw(`
		SELECT
			(SELECT COUNT(*) FROM user_taste_profiles) AS profiles_count,
			(SELECT COUNT(*) FROM user_taste_profiles WHERE smart_notif_opt_in = true) AS opted_in_count,
			(SELECT COUNT(*) FROM users u
				LEFT JOIN user_taste_profiles tp ON tp.user_id = u.id
				WHERE u.deleted_at IS NULL
				  AND u.role IN ('customer', 'super_admin', 'admin')
				  AND COALESCE(tp.smart_notif_opt_in, true) = true
				  AND (tp.user_id IS NOT NULL OR EXISTS (SELECT 1 FROM orders o WHERE o.user_id = u.id))
			) AS eligible_users_count,
			(SELECT COUNT(*) FROM user_behavior_events WHERE event_type = 'search' AND created_at > now() - interval '7 days') AS searches_7d,
			(SELECT COUNT(*) FROM user_behavior_events WHERE created_at > now() - interval '7 days') AS events_7d,
			(SELECT COUNT(*) FROM smart_notification_logs WHERE created_at >= ?) AS smart_notifs_today,
			(SELECT COUNT(*) FROM smart_notification_logs) AS smart_notifs_total,
			(SELECT COUNT(*) FROM smart_notification_logs l
				JOIN notifications n ON n.id = l.notification_id
				WHERE n.is_read = true
			) AS read_count
	`, todayStart).Scan(&stats)

	if stats.SmartNotifsTotal > 0 {
		stats.ReadRatePct = math.Round((float64(stats.ReadCount)*100.0/float64(stats.SmartNotifsTotal))*10) / 10
	}

	var topSearches []map[string]interface{}
	_ = h.db.WithContext(ctx).Raw(`
		SELECT
			LOWER(TRIM(query_text)) AS query_text,
			COALESCE(MAX(cuisine_tag), '') AS cuisine_tag,
			COUNT(*) AS search_count,
			MAX(created_at) AS last_searched_at
		FROM user_behavior_events
		WHERE event_type = 'search'
		  AND query_text IS NOT NULL
		  AND TRIM(query_text) <> ''
		  AND created_at > now() - interval '30 days'
		GROUP BY LOWER(TRIM(query_text))
		ORDER BY search_count DESC, last_searched_at DESC
		LIMIT 12
	`).Scan(&topSearches)
	if topSearches == nil {
		topSearches = []map[string]interface{}{}
	}

	var topCuisines []map[string]interface{}
	_ = h.db.WithContext(ctx).Raw(`
		SELECT
			cuisine,
			COUNT(*) AS user_count
		FROM user_taste_profiles, unnest(preferred_cuisines) AS cuisine
		GROUP BY cuisine
		ORDER BY user_count DESC
		LIMIT 12
	`).Scan(&topCuisines)
	if topCuisines == nil {
		topCuisines = []map[string]interface{}{}
	}

	var recentLogs []map[string]interface{}
	_ = h.db.WithContext(ctx).Raw(`
		SELECT
			l.id, l.user_id, l.trigger_type, l.matched_food, l.weather_summary,
			l.title, l.body, l.notification_id, l.created_at,
			COALESCE(u.full_name, 'Customer') AS user_name,
			COALESCE(u.phone, '') AS user_phone,
			COALESCE(n.is_read, false) AS is_read
		FROM smart_notification_logs l
		LEFT JOIN users u ON u.id = l.user_id
		LEFT JOIN notifications n ON n.id = l.notification_id
		ORDER BY l.created_at DESC
		LIMIT 50
	`).Scan(&recentLogs)
	if recentLogs == nil {
		recentLogs = []map[string]interface{}{}
	}

	response.Success(w, http.StatusOK, "Admin smart triggers overview", map[string]interface{}{
		"live_context": liveCtx,
		"config":       effCfg,
		"stats":        stats,
		"top_searches": topSearches,
		"top_cuisines": topCuisines,
		"recent_logs":  recentLogs,
	})
}

func (h *Handler) ToggleAdminSmartTriggers(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Enabled bool `json:"enabled"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid payload")
		return
	}

	val := "false"
	msg := "Smart weather and time notifications disabled"
	if req.Enabled {
		val = "true"
		msg = "Smart weather and time notifications enabled!"
	}

	if err := h.db.WithContext(r.Context()).Exec(`
		INSERT INTO system_settings (key, value, setting_group, description, updated_at)
		VALUES ('smart_notif.enabled', ?, 'smart_triggers', 'Master toggle for automated weather & time-of-day smart notifications', now())
		ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = now()
	`, val).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.writeAudit(r, "admin.smart_triggers.toggle", "system_setting", "smart_notif.enabled", map[string]interface{}{
		"enabled": req.Enabled,
	})

	response.Success(w, http.StatusOK, msg, map[string]interface{}{
		"enabled": req.Enabled,
	})
}

func (h *Handler) SaveAdminSmartTriggersConfig(w http.ResponseWriter, r *http.Request) {
	var req struct {
		MaxPerDay       *int     `json:"max_per_day"`
		CooldownHours   *int     `json:"cooldown_hours"`
		QuietStartHour  *int     `json:"quiet_start_hour"`
		QuietEndHour    *int     `json:"quiet_end_hour"`
		HotTempC        *float64 `json:"hot_temp_c"`
		ColdTempC       *float64 `json:"cold_temp_c"`
		RainThresholdMM *float64 `json:"rain_threshold_mm"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid configuration data")
		return
	}

	type kv struct {
		Key  string
		Val  string
		Desc string
	}
	updates := []kv{}
	if req.MaxPerDay != nil {
		if *req.MaxPerDay < 1 || *req.MaxPerDay > 20 {
			response.Error(w, http.StatusBadRequest, "Max notifications per day must be between 1 and 20")
			return
		}
		updates = append(updates, kv{"smart_notif.max_per_day", strconv.Itoa(*req.MaxPerDay), "Max smart notifications per user per day"})
	}
	if req.CooldownHours != nil {
		if *req.CooldownHours < 1 || *req.CooldownHours > 24 {
			response.Error(w, http.StatusBadRequest, "Cooldown must be between 1 and 24 hours")
			return
		}
		updates = append(updates, kv{"smart_notif.cooldown_hours", strconv.Itoa(*req.CooldownHours), "Minimum cooldown hours between smart notifications"})
	}
	if req.QuietStartHour != nil {
		if *req.QuietStartHour < 0 || *req.QuietStartHour > 23 {
			response.Error(w, http.StatusBadRequest, "Quiet Start hour must be between 0 and 23")
			return
		}
		updates = append(updates, kv{"smart_notif.quiet_start_hour", strconv.Itoa(*req.QuietStartHour), "Quiet hours start (0-23 BST)"})
	}
	if req.QuietEndHour != nil {
		if *req.QuietEndHour < 0 || *req.QuietEndHour > 23 {
			response.Error(w, http.StatusBadRequest, "Quiet End hour must be between 0 and 23")
			return
		}
		updates = append(updates, kv{"smart_notif.quiet_end_hour", strconv.Itoa(*req.QuietEndHour), "Quiet hours end (0-23 BST)"})
	}
	if req.HotTempC != nil {
		if *req.HotTempC < 20 || *req.HotTempC > 50 {
			response.Error(w, http.StatusBadRequest, "Hot temperature must be between 20°C and 50°C")
			return
		}
		updates = append(updates, kv{"smart_notif.hot_temp_c", fmt.Sprintf("%.1f", *req.HotTempC), "Hot weather trigger threshold in Celsius"})
	}
	if req.ColdTempC != nil {
		if *req.ColdTempC < 0 || *req.ColdTempC > 28 {
			response.Error(w, http.StatusBadRequest, "Cold temperature must be between 0°C and 28°C")
			return
		}
		updates = append(updates, kv{"smart_notif.cold_temp_c", fmt.Sprintf("%.1f", *req.ColdTempC), "Cold weather trigger threshold in Celsius"})
	}
	if req.RainThresholdMM != nil {
		if *req.RainThresholdMM < 0.1 || *req.RainThresholdMM > 50 {
			response.Error(w, http.StatusBadRequest, "Rain threshold must be between 0.1 and 50 mm")
			return
		}
		updates = append(updates, kv{"smart_notif.rain_threshold_mm", fmt.Sprintf("%.1f", *req.RainThresholdMM), "Rain trigger threshold in mm"})
	}

	if len(updates) == 0 {
		response.Error(w, http.StatusBadRequest, "No changes detected")
		return
	}

	ctx := r.Context()
	for _, u := range updates {
		if err := h.db.WithContext(ctx).Exec(`
			INSERT INTO system_settings (key, value, setting_group, description, updated_at)
			VALUES (?, ?, 'smart_triggers', ?, now())
			ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = now()
		`, u.Key, u.Val, u.Desc).Error; err != nil {
			response.Error(w, http.StatusInternalServerError, err.Error())
			return
		}
	}

	var eff smartnotif.EffectiveConfig
	if h.smartNotif != nil {
		eff = h.smartNotif.GetEffectiveConfig(ctx)
	}
	h.writeAudit(r, "admin.smart_triggers.update_config", "system_setting", "smart_triggers", eff)
	response.Success(w, http.StatusOK, "Smart trigger configuration saved successfully!", eff)
}

func (h *Handler) SimulateAdminSmartTrigger(w http.ResponseWriter, r *http.Request) {
	if h.smartNotif == nil {
		response.Error(w, http.StatusServiceUnavailable, "Smart notification engine is unavailable")
		return
	}
	var req struct {
		Trigger string `json:"trigger"` // rain | hot | cold | breakfast | lunch | snacks | dinner
		Scope   string `json:"scope"`   // self | all
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid simulation payload")
		return
	}

	trigger := strings.ToLower(strings.TrimSpace(req.Trigger))
	if trigger == "" {
		trigger = "rain"
	}
	scope := strings.ToLower(strings.TrimSpace(req.Scope))
	if scope != "all" {
		scope = "self"
	}

	if scope == "all" {
		res, err := h.smartNotif.RunScheduledCycle(r.Context(), trigger)
		if err != nil {
			response.Error(w, http.StatusInternalServerError, err.Error())
			return
		}
		h.writeAudit(r, "admin.smart_triggers.simulate_all", "smart_trigger", trigger, map[string]interface{}{
			"trigger":         trigger,
			"users_evaluated": res.UsersEvaluated,
			"sent_count":      res.SentCount,
		})
		response.Success(w, http.StatusOK, "Smart notifications sent to all reachable opt-in users!", res)
		return
	}

	adminUID := middleware.GetUserID(r)
	preview, err := h.smartNotif.SendTestForSingleUser(r.Context(), adminUID, trigger, 0, 0)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	h.writeAudit(r, "admin.smart_triggers.simulate_self", "smart_trigger", trigger, map[string]interface{}{
		"trigger":      trigger,
		"matched_food": preview.MatchedFood,
	})
	response.Success(w, http.StatusCreated, "Live test smart notification sent to your account!", preview)
}
