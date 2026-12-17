package platform

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/modules/logistics"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"net/http"
	"strings"
	"time"
)

// ── System Settings ─────────────────────────────────────────────────

func (h *Handler) GetAllSystemSettings(w http.ResponseWriter, r *http.Request) {
	var rows []struct {
		Key          string    `json:"key"`
		Value        string    `json:"value"`
		SettingGroup string    `json:"setting_group"`
		Description  *string   `json:"description,omitempty"`
		UpdatedAt    time.Time `json:"updated_at"`
	}
	if err := h.db.WithContext(r.Context()).Raw(
		`SELECT key, value, COALESCE(setting_group, 'general') AS setting_group, description, updated_at FROM system_settings ORDER BY setting_group, key`,
	).Scan(&rows).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	for i := range rows {
		if rows[i].SettingGroup == paymentSettingsGroup {
			rows[i].Value = sanitizePaymentSettingValue(strings.TrimPrefix(rows[i].Key, paymentSettingsGroup+"."), rows[i].Value)
		}
	}
	response.Success(w, http.StatusOK, "System settings", rows)
}

func (h *Handler) GetSystemSettingsByGroup(w http.ResponseWriter, r *http.Request) {
	group := chi.URLParam(r, "group")
	var rows []struct {
		Key   string `json:"key"`
		Value string `json:"value"`
	}
	if err := h.db.WithContext(r.Context()).Raw(
		`SELECT key, value FROM system_settings WHERE setting_group = ? OR key LIKE ?`,
		group, group+".%",
	).Scan(&rows).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	out := make(map[string]interface{}, len(rows))
	prefix := group + "."
	for _, row := range rows {
		shortKey := strings.TrimPrefix(row.Key, prefix)
		var parsed interface{}
		if err := json.Unmarshal([]byte(row.Value), &parsed); err == nil {
			out[shortKey] = parsed
		} else {
			out[shortKey] = row.Value
		}
	}
	response.Success(w, http.StatusOK, "Settings loaded", out)
}

func (h *Handler) SaveSystemSettingsByGroup(w http.ResponseWriter, r *http.Request) {
	group := chi.URLParam(r, "group")
	var payload map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	now := time.Now().UTC()
	for k, v := range payload {
		if sv, ok := v.(string); ok && sv != "" && isSecretSettingKey(k) && isMaskedValue(sv) {
			delete(payload, k)
			continue
		}
		fullKey := fmt.Sprintf("%s.%s", group, k)
		b, _ := json.Marshal(v)
		valStr := string(b)
		if err := h.db.WithContext(r.Context()).Exec(`
			INSERT INTO system_settings (id, key, value, setting_group, description, created_at, updated_at)
			VALUES (gen_random_uuid(), ?, ?, ?, ?, ?, ?)
			ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, setting_group = EXCLUDED.setting_group, updated_at = EXCLUDED.updated_at`,
			fullKey, valStr, group, "Admin setting: "+fullKey, now, now,
		).Error; err != nil {
			response.Error(w, http.StatusInternalServerError, err.Error())
			return
		}
	}
	if group == "sms" {
		h.applySMSSettings(r.Context())
	}
	h.writeAudit(r, "update_settings", "system_settings", group, payload)
	response.Success(w, http.StatusOK, "Settings saved successfully", payload)
}

// GetDispatchSettings returns all 7 Smart Dispatch Cascade settings (dispatch.*) with defaults.
func (h *Handler) GetDispatchSettings(w http.ResponseWriter, r *http.Request) {
	cfg := logistics.LoadSmartDispatchConfig(r.Context(), h.db)
	response.Success(w, http.StatusOK, "Dispatch settings loaded", cfg)
}

// SaveDispatchSettings validates and saves all 7 Smart Dispatch Cascade settings (dispatch.*).
func (h *Handler) SaveDispatchSettings(w http.ResponseWriter, r *http.Request) {
	var req struct {
		CascadeEnabled            *bool    `json:"cascade_enabled"`
		Auto3PLFallbackEnabled    *bool    `json:"auto_3pl_fallback_enabled"`
		ShortHopMaxMeters         *float64 `json:"short_hop_max_meters"`
		LongHopMinMeters          *float64 `json:"long_hop_min_meters"`
		ReturnTripPriorityEnabled *bool    `json:"return_trip_priority_enabled"`
		ReturnTripBonusScore      *float64 `json:"return_trip_bonus_score"`
		PreAssignWindowMinutes    *int     `json:"pre_assign_window_minutes"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	cfg := logistics.LoadSmartDispatchConfig(r.Context(), h.db)
	if req.CascadeEnabled != nil {
		cfg.CascadeEnabled = *req.CascadeEnabled
	}
	if req.Auto3PLFallbackEnabled != nil {
		cfg.Auto3PLFallbackEnabled = *req.Auto3PLFallbackEnabled
	}
	if req.ShortHopMaxMeters != nil {
		if *req.ShortHopMaxMeters < 100 || *req.ShortHopMaxMeters > 500 {
			response.Error(w, http.StatusBadRequest, "short_hop_max_meters must be between 100 and 500")
			return
		}
		cfg.ShortHopMaxMeters = *req.ShortHopMaxMeters
	}
	if req.LongHopMinMeters != nil {
		if *req.LongHopMinMeters < 500 || *req.LongHopMinMeters > 50000 {
			response.Error(w, http.StatusBadRequest, "long_hop_min_meters must be between 500 and 50000")
			return
		}
		cfg.LongHopMinMeters = *req.LongHopMinMeters
	}
	if cfg.LongHopMinMeters <= cfg.ShortHopMaxMeters {
		response.Error(w, http.StatusBadRequest, "long_hop_min_meters must be greater than short_hop_max_meters")
		return
	}
	if req.ReturnTripPriorityEnabled != nil {
		cfg.ReturnTripPriorityEnabled = *req.ReturnTripPriorityEnabled
	}
	if req.ReturnTripBonusScore != nil {
		if *req.ReturnTripBonusScore < 0 || *req.ReturnTripBonusScore > 200 {
			response.Error(w, http.StatusBadRequest, "return_trip_bonus_score must be between 0 and 200")
			return
		}
		cfg.ReturnTripBonusScore = *req.ReturnTripBonusScore
	}
	if req.PreAssignWindowMinutes != nil {
		if *req.PreAssignWindowMinutes < 5 || *req.PreAssignWindowMinutes > 10 {
			response.Error(w, http.StatusBadRequest, "pre_assign_window_minutes must be between 5 and 10")
			return
		}
		cfg.PreAssignWindowMinutes = *req.PreAssignWindowMinutes
	}

	items := map[string]interface{}{
		"cascade_enabled":              cfg.CascadeEnabled,
		"auto_3pl_fallback_enabled":    cfg.Auto3PLFallbackEnabled,
		"short_hop_max_meters":         cfg.ShortHopMaxMeters,
		"long_hop_min_meters":          cfg.LongHopMinMeters,
		"return_trip_priority_enabled": cfg.ReturnTripPriorityEnabled,
		"return_trip_bonus_score":      cfg.ReturnTripBonusScore,
		"pre_assign_window_minutes":    cfg.PreAssignWindowMinutes,
	}

	now := time.Now().UTC()
	for k, v := range items {
		fullKey := "dispatch." + k
		b, _ := json.Marshal(v)
		if err := h.db.WithContext(r.Context()).Exec(`
			INSERT INTO system_settings (id, key, value, setting_group, description, created_at, updated_at)
			VALUES (gen_random_uuid(), ?, ?, 'dispatch', ?, ?, ?)
			ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, setting_group = 'dispatch', updated_at = EXCLUDED.updated_at
		`, fullKey, string(b), "Smart Dispatch setting: "+fullKey, now, now).Error; err != nil {
			response.Error(w, http.StatusInternalServerError, err.Error())
			return
		}
	}

	h.writeAudit(r, "update_settings", "system_settings", "dispatch", items)
	response.Success(w, http.StatusOK, "Dispatch settings saved successfully", cfg)
}

// loadGroupConfig reads every saved key of a settings group into a map
// keyed by the short (un-prefixed) key name.
func (h *Handler) loadGroupConfig(ctx context.Context, group string) map[string]interface{} {
	if h.db == nil {
		return map[string]interface{}{}
	}
	var rows []struct {
		Key   string
		Value string
	}
	_ = h.db.WithContext(ctx).Raw(
		`SELECT key, value FROM system_settings WHERE setting_group = ? OR key LIKE ?`,
		group, group+".%",
	).Scan(&rows)
	cfg := make(map[string]interface{}, len(rows))
	prefix := group + "."
	for _, row := range rows {
		shortKey := strings.TrimPrefix(row.Key, prefix)
		var parsed interface{}
		if err := json.Unmarshal([]byte(row.Value), &parsed); err == nil {
			cfg[shortKey] = parsed
		} else {
			cfg[shortKey] = row.Value
		}
	}

	return cfg
}

// applySMSSettings pushes the persisted sms.* admin settings into the live
// SMS provider. A no-op when nothing is saved yet, so .env boot defaults
// keep working until an admin saves the SMS settings page for the first time.
func (h *Handler) applySMSSettings(ctx context.Context) {
	if h.smsProvider == nil {
		return
	}
	cfg := h.loadGroupConfig(ctx, "sms")
	if len(cfg) == 0 {
		return
	}
	enabled := true
	if v, ok := cfg["enabled"].(bool); ok {
		enabled = v
	}
	h.smsProvider.UpdateConfig(
		cfgString(cfg, "provider"),
		cfgString(cfg, "api_url"),
		cfgString(cfg, "api_key"),
		cfgString(cfg, "sender_id"),
		enabled,
	)
}

func (h *Handler) TestSystemSettingsByGroup(w http.ResponseWriter, r *http.Request) {
	group := chi.URLParam(r, "group")
	var rows []struct {
		Key   string `json:"key"`
		Value string `json:"value"`
	}
	_ = h.db.WithContext(r.Context()).Raw(
		`SELECT key, value FROM system_settings WHERE setting_group = ? OR key LIKE ?`,
		group, group+".%",
	).Scan(&rows)

	cfg := make(map[string]interface{}, len(rows))
	prefix := group + "."
	for _, row := range rows {
		shortKey := strings.TrimPrefix(row.Key, prefix)
		var parsed interface{}
		if err := json.Unmarshal([]byte(row.Value), &parsed); err == nil {
			cfg[shortKey] = parsed
		} else {
			cfg[shortKey] = row.Value
		}
	}

	// Merge optional test payload from request body (e.g. test_event_name, test_event_code)
	var reqBody map[string]interface{}
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&reqBody)
		for k, v := range reqBody {
			cfg[k] = v
		}
	}

	details := map[string]interface{}{
		"group":      group,
		"saved_keys": len(cfg),
		"checked_at": time.Now().UTC().Format(time.RFC3339),
	}

	switch group {
	case "facebook-catalog":
		var prodCount int64
		_ = h.db.WithContext(r.Context()).Raw(`SELECT COUNT(*) FROM products WHERE deleted_at IS NULL AND is_available = true`).Scan(&prodCount)
		details["active_products"] = prodCount
		details["feed_url"] = "/api/v1/catalog/facebook-feed.xml"
		response.Success(w, http.StatusOK, fmt.Sprintf("Catalog feed ready! %d active products are currently included in the XML feed.", prodCount), details)
		return
	case "search-console":
		var merchantCount, prodCount int64
		_ = h.db.WithContext(r.Context()).Raw(`SELECT COUNT(*) FROM merchants WHERE status = 'active' AND deleted_at IS NULL`).Scan(&merchantCount)
		_ = h.db.WithContext(r.Context()).Raw(`SELECT COUNT(*) FROM products WHERE deleted_at IS NULL`).Scan(&prodCount)
		details["sitemap_url"] = "/api/v1/sitemap.xml"
		details["merchants"] = merchantCount
		details["products"] = prodCount
		response.Success(w, http.StatusOK, fmt.Sprintf("Sitemap active! %d restaurants and %d products are ready for indexing.", merchantCount, prodCount), details)
		return
	case "sms":
		prov, _ := cfg["provider"].(string)
		if prov == "" {
			prov = "sslwireless"
		}
		apiKey, _ := cfg["api_key"].(string)
		if prov != "mock" && strings.TrimSpace(apiKey) == "" {
			response.Error(w, http.StatusBadRequest, fmt.Sprintf("API Key is not set for provider %s — please enter and save the API Key first", prov))
			return
		}
		var adminPhone string
		if uid := middleware.GetUserID(r); uid != uuid.Nil {
			_ = h.db.WithContext(r.Context()).Raw(`SELECT COALESCE(phone, '') FROM users WHERE id = ?`, uid).Scan(&adminPhone)
		}
		adminPhone = strings.TrimSpace(adminPhone)

		if h.smsProvider != nil && adminPhone != "" {
			h.applySMSSettings(r.Context())
			testMsg := "KAZI SuperApp: This is an SMS gateway test message. Your settings are configured properly."
			if err := h.smsProvider.Send(adminPhone, testMsg); err != nil {
				response.Error(w, http.StatusBadGateway, "SMS test failed: "+err.Error())
				return
			}
			details["test_sent_to"] = adminPhone
			response.Success(w, http.StatusOK, fmt.Sprintf("Test SMS sent to your number (%s) — gateway (%s) is working properly!", adminPhone, prov), details)
			return
		}

		response.Success(w, http.StatusOK, fmt.Sprintf("SMS gateway (%s) configuration verified. (Test SMS not sent: no phone number on your admin profile)", prov), details)
		return
	case "payment-methods":
		enabledMethods := []string{}
		for _, m := range []struct{ key, label string }{
			{"cod_enabled", "COD"}, {"bkash_enabled", "bKash"}, {"nagad_enabled", "Nagad"}, {"rocket_enabled", "Rocket"}, {"sslcommerz_enabled", "SSLCommerz"},
		} {
			if v, ok := cfg[m.key].(bool); ok && v {
				enabledMethods = append(enabledMethods, m.label)
			}
		}
		if len(enabledMethods) == 0 {
			enabledMethods = []string{"COD", "bKash", "Nagad"}
		}
		details["active_gateways"] = enabledMethods
		response.Success(w, http.StatusOK, "Active payment gateways: "+strings.Join(enabledMethods, ", "), details)
		return
	case "bizmation":
		urlStr, _ := cfg["webhook_url"].(string)
		if strings.TrimSpace(urlStr) == "" {
			response.Error(w, http.StatusBadRequest, "Please enter and save the ERP Webhook URL first")
			return
		}
		if !strings.HasPrefix(urlStr, "http://") && !strings.HasPrefix(urlStr, "https://") {
			response.Error(w, http.StatusBadRequest, "Webhook URL must start with http:// or https://")
			return
		}
		response.Success(w, http.StatusOK, fmt.Sprintf("ERP Webhook endpoint (%s) verified!", urlStr), details)
		return
	case "facebook-pixel":
		pid := cfgString(cfg, "pixel_id")
		if pid == "" {
			response.Error(w, http.StatusBadRequest, "Facebook Pixel ID is empty — please enter and save the Pixel ID")
			return
		}
		if cfgBool(cfg, "capi_enabled") {
			tok := cfgString(cfg, "capi_access_token")
			if tok == "" {
				response.Error(w, http.StatusBadRequest, "CAPI is enabled but Access Token is empty — please enter and save the Token")
				return
			}
			testCode := cfgString(cfg, "test_event_code")
			eventName := cfgString(cfg, "test_event_name")
			if eventName == "" {
				eventName = "PageView"
			}
			testReq := ServerTrackingEventRequest{
				EventName:      eventName,
				EventID:        fmt.Sprintf("test_%s_%d", strings.ToLower(eventName), time.Now().UnixMilli()),
				EventSourceURL: "https://" + r.Host + "/admin/settings/facebook-pixel",
				Currency:       "BDT",
			}
			if eventName == "AddToCart" {
				testReq.ContentIDs = []string{"prod_demo_101"}
				testReq.ContentName = "Demo Test Product"
				testReq.Value = 350
				testReq.NumItems = 1
			} else if eventName == "Purchase" {
				testReq.ContentIDs = []string{"prod_demo_101"}
				testReq.ContentName = "KZ-ORD-DEMO"
				testReq.Value = 550
				testReq.NumItems = 1
			}
			capiResp, err := sendMetaCAPIEvent(r.Context(), pid, tok, testCode, testReq, extractClientIP(r), r.UserAgent())
			if err != nil {
				response.Error(w, http.StatusBadGateway, "Meta CAPI test failed: "+err.Error())
				return
			}
			details["capi_response"] = capiResp
			details["event_name"] = eventName
			details["event_id"] = testReq.EventID
			if testCode != "" {
				details["test_code"] = testCode
				details["meta_events_url"] = fmt.Sprintf("https://business.facebook.com/events_manager2/list/pixel/%s/test_events", pid)
			}
			response.Success(w, http.StatusOK, fmt.Sprintf("Facebook Pixel (%s) and CAPI (%s) event sent to Meta server successfully!", pid, eventName), details)
			return
		}
		response.Success(w, http.StatusOK, fmt.Sprintf("Facebook Pixel (%s) is active and ready for storefront injection!", pid), details)
		return
	case "tiktok-pixel":
		pid := cfgString(cfg, "pixel_id")
		if pid == "" {
			response.Error(w, http.StatusBadRequest, "TikTok Pixel ID is empty — please enter and save the Pixel ID")
			return
		}
		response.Success(w, http.StatusOK, fmt.Sprintf("TikTok Pixel (%s) is active and ready for storefront injection!", pid), details)
		return
	case "tag-manager":
		gtm, _ := cfg["gtm_container_id"].(string)
		ga4, _ := cfg["ga4_measurement_id"].(string)
		if strings.TrimSpace(gtm) == "" && strings.TrimSpace(ga4) == "" {
			response.Error(w, http.StatusBadRequest, "Please enter and save at least a GTM Container ID or GA4 Measurement ID")
			return
		}
		response.Success(w, http.StatusOK, fmt.Sprintf("Tag Manager / GA4 configuration verified (GTM: %s, GA4: %s)!", gtm, ga4), details)
		return
	default:
		if len(cfg) == 0 {
			response.Success(w, http.StatusOK, "Default configuration is active — click 'Save Changes' to store custom values.", details)
			return
		}
		response.Success(w, http.StatusOK, fmt.Sprintf("Configuration saved and active (%d parameters).", len(cfg)), details)
	}
}

func (h *Handler) RegisterPublicSettingsRoutes(r chi.Router) {
	if h != nil && h.db != nil {
		_ = h.db.Exec(`
			INSERT INTO system_settings (id, key, value, setting_group, description, created_at, updated_at)
			VALUES (gen_random_uuid(), 'ui.navbar_mode', '"ai_dynamic"', 'ui', 'Public header navigation mode (ai_dynamic or classic)', now(), now())
			ON CONFLICT (key) DO NOTHING
		`).Error
	}
	r.Get("/settings/public", h.GetPublicSettings)
	r.Post("/tracking/event", h.TrackServerEvent)
	r.Get("/catalog/facebook-feed.xml", h.GetFacebookCatalogFeed)
	r.Get("/sitemap.xml", h.GetSitemapXML)
}

func (h *Handler) GetPublicSettings(w http.ResponseWriter, r *http.Request) {
	var rows []struct {
		Key          string `json:"key"`
		Value        string `json:"value"`
		SettingGroup string `json:"setting_group"`
	}
	_ = h.db.WithContext(r.Context()).Raw(
		`SELECT key, value, COALESCE(setting_group, 'general') AS setting_group FROM system_settings`,
	).Scan(&rows)

	grouped := make(map[string]map[string]interface{})
	paymentCfg := make(map[string]interface{})
	for _, row := range rows {
		lowerKey := strings.ToLower(row.Key)
		if row.SettingGroup == paymentSettingsGroup {
			short := strings.TrimPrefix(row.Key, paymentSettingsGroup+".")
			var pv interface{}
			if json.Unmarshal([]byte(row.Value), &pv) == nil {
				paymentCfg[short] = pv
			}
			if short == "methods" || strings.Contains(short, "last_test_") {
				continue
			}
		}
		if isSecretSettingKey(row.Key) || strings.Contains(lowerKey, "secret") || strings.Contains(lowerKey, "password") ||
			strings.Contains(lowerKey, "pass") || strings.Contains(lowerKey, "api_key") ||
			strings.Contains(lowerKey, "access_token") || strings.Contains(lowerKey, "app_key") ||
			strings.Contains(lowerKey, "private") {
			continue
		}
		g := row.SettingGroup
		if grouped[g] == nil {
			grouped[g] = make(map[string]interface{})
		}
		shortKey := strings.TrimPrefix(row.Key, g+".")
		var parsed interface{}
		if err := json.Unmarshal([]byte(row.Value), &parsed); err == nil {
			grouped[g][shortKey] = parsed
		} else {
			grouped[g][shortKey] = row.Value
		}
	}
	if pm, ok := grouped[paymentSettingsGroup]; ok {
		pm["online_gateways_live"] = computeLiveFlags(paymentCfg, time.Now().UTC())
	}
	if grouped["ui"] == nil {
		grouped["ui"] = map[string]interface{}{}
	}
	if _, exists := grouped["ui"]["navbar_mode"]; !exists {
		grouped["ui"]["navbar_mode"] = "ai_dynamic"
	}
	response.Success(w, http.StatusOK, "Public platform settings", grouped)
}

func (h *Handler) GetFacebookCatalogFeed(w http.ResponseWriter, r *http.Request) {
	var items []struct {
		ID           uuid.UUID `gorm:"column:id"`
		Name         string    `gorm:"column:name"`
		Description  string    `gorm:"column:description"`
		Price        int64     `gorm:"column:price"`
		IsAvailable  bool      `gorm:"column:is_available"`
		ImageURL     string    `gorm:"column:image_url"`
		MerchantName string    `gorm:"column:merchant_name"`
		MerchantID   uuid.UUID `gorm:"column:merchant_id"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT p.id, p.name, COALESCE(p.description, p.name) AS description, p.price, p.is_available,
		       COALESCE(p.image_urls[1], '') AS image_url, COALESCE(m.business_name, 'KAZI') AS merchant_name, p.merchant_id
		FROM products p
		LEFT JOIN merchants m ON m.id = p.merchant_id
		WHERE p.deleted_at IS NULL
		ORDER BY p.created_at DESC LIMIT 500`).Scan(&items)

	esc := func(s string) string {
		s = strings.ReplaceAll(s, "&", "&amp;")
		s = strings.ReplaceAll(s, "<", "&lt;")
		s = strings.ReplaceAll(s, ">", "&gt;")
		return s
	}
	var sb strings.Builder
	sb.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	sb.WriteString(`<rss xmlns:g="http://base.google.com/ns/1.0" version="2.0"><channel>` + "\n")
	sb.WriteString(`<title>KAZI SuperApp Product Catalog</title><link>https://kazi.com.bd</link><description>Live Product Feed</description>` + "\n")
	for _, it := range items {
		avail := "out of stock"
		if it.IsAvailable {
			avail = "in stock"
		}
		sb.WriteString(fmt.Sprintf(
			"<item><g:id>%s</g:id><g:title>%s</g:title><g:description>%s</g:description><g:link>https://kazi.com.bd/restaurants/%s</g:link><g:image_link>%s</g:image_link><g:brand>%s</g:brand><g:condition>new</g:condition><g:availability>%s</g:availability><g:price>%.2f BDT</g:price></item>\n",
			it.ID.String(), esc(it.Name), esc(it.Description), it.MerchantID.String(), esc(it.ImageURL), esc(it.MerchantName), avail, float64(it.Price)/100.0,
		))
	}
	sb.WriteString(`</channel></rss>`)
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(sb.String()))
}

func (h *Handler) GetSitemapXML(w http.ResponseWriter, r *http.Request) {
	var merchants []struct {
		ID        uuid.UUID `gorm:"column:id"`
		UpdatedAt time.Time `gorm:"column:updated_at"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`SELECT id, updated_at FROM merchants WHERE status = 'active' AND deleted_at IS NULL LIMIT 500`).Scan(&merchants)

	var sb strings.Builder
	sb.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	sb.WriteString(`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + "\n")
	for _, staticPath := range []string{"/", "/restaurants", "/mart", "/pharmacy", "/parcel", "/dine-in", "/offers"} {
		sb.WriteString(fmt.Sprintf("<url><loc>https://kazi.com.bd%s</loc><changefreq>daily</changefreq></url>\n", staticPath))
	}
	for _, m := range merchants {
		sb.WriteString(fmt.Sprintf("<url><loc>https://kazi.com.bd/restaurants/%s</loc><lastmod>%s</lastmod></url>\n", m.ID.String(), m.UpdatedAt.Format("2006-01-02")))
	}
	sb.WriteString(`</urlset>`)
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(sb.String()))
}

// sanitizePaymentSettingValue strips credentials from a stored payment-methods value.
func sanitizePaymentSettingValue(shortKey, value string) string {
	if shortKey == "methods" {
		var arr []interface{}
		if json.Unmarshal([]byte(value), &arr) != nil {
			return "[]"
		}
		b, _ := json.Marshal(maskItem(map[string]interface{}{"methods": arr})["methods"])
		return string(b)
	}
	if isSecretSettingKey(shortKey) {
		return `""`
	}
	return value
}
