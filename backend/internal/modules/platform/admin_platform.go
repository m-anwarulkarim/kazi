package platform

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/kazi/delivery-platform/internal/events/handlers"
	"math"
	"math/rand"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	aicore "github.com/kazi/delivery-platform/internal/ai"
	"github.com/kazi/delivery-platform/internal/middleware"
	aimod "github.com/kazi/delivery-platform/internal/modules/ai"
	"github.com/kazi/delivery-platform/internal/modules/notification"
	"github.com/kazi/delivery-platform/internal/modules/smartnotif"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/kazi/delivery-platform/internal/sms"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type Handler struct {
	db          *gorm.DB
	rdb         *redis.Client
	ai          *aimod.AIService
	smartNotif  *smartnotif.Engine
	smsProvider *sms.DynamicProvider
	notifHub    *notification.NotificationHub
	notifier    *handlers.Notifier
}

func NewHandler(db *gorm.DB, rdb *redis.Client, aiSvc *aimod.AIService) *Handler {
	return &Handler{db: db, rdb: rdb, ai: aiSvc}
}

func (h *Handler) SetNotifHub(hub *notification.NotificationHub) {
	h.notifHub = hub
}

func (h *Handler) SetSmartNotifEngine(engine *smartnotif.Engine) {
	h.smartNotif = engine
}

// SetSmsProvider wires a live-updatable SMS provider so admin-saved
// /admin/system-settings/sms changes take effect immediately.
func (h *Handler) SetSmsProvider(p *sms.DynamicProvider) {
	h.smsProvider = p
	// Persisted admin settings override .env boot defaults across restarts.
	h.applySMSSettings(context.Background())
}

func (h *Handler) RegisterAdminRoutes(r chi.Router, authMw func(http.Handler) http.Handler) {
	r.Group(func(p chi.Router) {
		p.Use(authMw)
		p.Use(middleware.RequireRole("admin", "super_admin"))

		// System settings (all 24 /admin/settings/* pages)
		p.Get("/system-settings", h.GetAllSystemSettings)
		p.Get("/system-settings/{group}", h.GetSystemSettingsByGroup)
		p.Put("/system-settings/{group}", h.SaveSystemSettingsByGroup)
		p.Post("/system-settings/{group}/test", h.TestSystemSettingsByGroup)

		// Geo Zones
		p.Get("/cities", h.ListCities)
		p.Get("/zones", h.ListZones)
		p.Post("/zones", h.CreateZone)
		p.Put("/zones/{id}", h.UpdateZone)
		p.Delete("/zones/{id}", h.DeleteZone)

		// Finance & Settlements
		p.Get("/finance/summary", h.GetFinanceSummary)
		p.Get("/finance/settlements", h.ListSettlements)
		p.Put("/finance/settlements/{id}", h.UpdateSettlementStatus)
		p.Get("/finance/driver-cashouts", h.ListDriverCashouts)
		p.Put("/finance/driver-cashouts/{id}", h.UpdateDriverCashoutStatus)
		p.Get("/finance/ledger", h.ListCommissionLedger)

		// Audit Logs
		p.Get("/audit-logs", h.GetAuditLogs)

		// Fraud Alerts & Scoring Engine
		p.Get("/fraud/alerts", h.ListFraudAlerts)
		p.Post("/fraud/alerts", h.CreateFraudAlert)
		p.Put("/fraud/alerts/{id}", h.UpdateFraudAlert)
		p.Post("/fraud/score", h.ScoreFraudRisk)

		// Experiments (A/B Testing)
		p.Get("/experiments", h.ListExperiments)
		p.Post("/experiments", h.CreateExperiment)
		p.Put("/experiments/{id}", h.UpdateExperiment)

		// AI Governance
		p.Get("/ai-governance/stats", h.GetAIGovernanceStats)
		p.Get("/ai-governance/logs", h.GetAIGovernanceLogs)
		p.Put("/ai-governance/logs/{id}/flag", h.FlagAIGovernanceLog)
		p.Get("/ai-governance/policy", h.GetAIGovernancePolicy)
		p.Put("/ai-governance/policy", h.UpdateAIGovernancePolicy)

		// Phase 4: Admin Dispatch Control Center (Orders + Rides + Parcels + Manual Booking)
		p.Get("/bookings", h.GetAdminBookings)
		p.Get("/dispatch/overview", h.GetAdminDispatchOverview)
		p.Post("/dispatch/assign", h.AdminAssignRider)
		p.Post("/dispatch/auto-assign", h.AdminAutoAssignRider)
		p.Post("/dispatch/unassign", h.AdminUnassignRider)
		p.Put("/dispatch/status", h.AdminUpdateDispatchStatus)
		p.Post("/dispatch/book-ride", h.AdminManualBookRide)
		p.Post("/dispatch/book-parcel", h.AdminManualBookParcel)

		// Phase 3: Admin Smart Personalization & Weather/Time Trigger Control Panel
		p.Get("/smart-triggers/overview", h.GetAdminSmartTriggersOverview)
		p.Put("/smart-triggers/toggle", h.ToggleAdminSmartTriggers)
		p.Put("/smart-triggers/config", h.SaveAdminSmartTriggersConfig)
		p.Post("/smart-triggers/simulate", h.SimulateAdminSmartTrigger)
	})
}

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

// loadGroupConfig reads every saved key of a settings group into a map
// keyed by the short (un-prefixed) key name.
func (h *Handler) loadGroupConfig(ctx context.Context, group string) map[string]interface{} {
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
		response.Success(w, http.StatusOK, fmt.Sprintf("ক্যাটালগ ফিড প্রস্তুত! বর্তমানে %dটি অ্যাক্টিভ প্রোডাক্ট XML ফিডে যুক্ত আছে।", prodCount), details)
		return
	case "search-console":
		var merchantCount, prodCount int64
		_ = h.db.WithContext(r.Context()).Raw(`SELECT COUNT(*) FROM merchants WHERE status = 'active' AND deleted_at IS NULL`).Scan(&merchantCount)
		_ = h.db.WithContext(r.Context()).Raw(`SELECT COUNT(*) FROM products WHERE deleted_at IS NULL`).Scan(&prodCount)
		details["sitemap_url"] = "/api/v1/sitemap.xml"
		details["merchants"] = merchantCount
		details["products"] = prodCount
		response.Success(w, http.StatusOK, fmt.Sprintf("সাইটম্যাপ সক্রিয়! %dটি রেস্তোরাঁ ও %dটি প্রোডাক্ট ইনডেক্সের জন্য প্রস্তুত।", merchantCount, prodCount), details)
		return
	case "sms":
		prov, _ := cfg["provider"].(string)
		if prov == "" {
			prov = "sslwireless"
		}
		apiKey, _ := cfg["api_key"].(string)
		if prov != "mock" && strings.TrimSpace(apiKey) == "" {
			response.Error(w, http.StatusBadRequest, fmt.Sprintf("%s প্রোভাইডারের জন্য API Key সেট করা নেই — আগে API Key দিয়ে সেভ করুন", prov))
			return
		}
		var adminPhone string
		if uid := middleware.GetUserID(r); uid != uuid.Nil {
			_ = h.db.WithContext(r.Context()).Raw(`SELECT COALESCE(phone, '') FROM users WHERE id = ?`, uid).Scan(&adminPhone)
		}
		adminPhone = strings.TrimSpace(adminPhone)

		if h.smsProvider != nil && adminPhone != "" {
			h.applySMSSettings(r.Context())
			testMsg := "KAZI SuperApp: এটি একটি SMS গেটওয়ে টেস্ট মেসেজ। আপনার সেটিংস সঠিকভাবে কনফিগার করা হয়েছে।"
			if err := h.smsProvider.Send(adminPhone, testMsg); err != nil {
				response.Error(w, http.StatusBadGateway, "SMS টেস্ট ব্যর্থ: "+err.Error())
				return
			}
			details["test_sent_to"] = adminPhone
			response.Success(w, http.StatusOK, fmt.Sprintf("টেস্ট SMS আপনার নম্বরে (%s) পাঠানো হয়েছে — গেটওয়ে (%s) সঠিকভাবে কাজ করছে!", adminPhone, prov), details)
			return
		}

		response.Success(w, http.StatusOK, fmt.Sprintf("SMS গেটওয়ে (%s) কনফিগারেশন যাচাই হয়েছে। (টেস্ট SMS পাঠানো যায়নি: আপনার অ্যাডমিন প্রোফাইলে ফোন নম্বর নেই)", prov), details)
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
		response.Success(w, http.StatusOK, "সক্রিয় পেমেন্ট গেটওয়ে: "+strings.Join(enabledMethods, ", "), details)
		return
	case "bizmation":
		urlStr, _ := cfg["webhook_url"].(string)
		if strings.TrimSpace(urlStr) == "" {
			response.Error(w, http.StatusBadRequest, "আগে ERP Webhook URL দিয়ে সেভ করুন")
			return
		}
		if !strings.HasPrefix(urlStr, "http://") && !strings.HasPrefix(urlStr, "https://") {
			response.Error(w, http.StatusBadRequest, "Webhook URL অবশ্যই http:// বা https:// দিয়ে শুরু হতে হবে")
			return
		}
		response.Success(w, http.StatusOK, fmt.Sprintf("ERP Webhook এন্ডপয়েন্ট (%s) যাচাই সম্পন্ন!", urlStr), details)
		return
	case "facebook-pixel":
		pid := cfgString(cfg, "pixel_id")
		if pid == "" {
			response.Error(w, http.StatusBadRequest, "Facebook Pixel ID ফাঁকা — Pixel ID বসিয়ে সেভ করুন")
			return
		}
		if cfgBool(cfg, "capi_enabled") {
			tok := cfgString(cfg, "capi_access_token")
			if tok == "" {
				response.Error(w, http.StatusBadRequest, "CAPI চালু আছে কিন্তু Access Token ফাঁকা — Token বসিয়ে সেভ করুন")
				return
			}
			testCode := cfgString(cfg, "test_event_code")
			capiResp, err := sendMetaCAPIEvent(r.Context(), pid, tok, testCode, ServerTrackingEventRequest{
				EventName:      "PageView",
				EventID:        fmt.Sprintf("test_%d", time.Now().UnixMilli()),
				EventSourceURL: "https://" + r.Host + "/",
				Currency:       "BDT",
			}, extractClientIP(r), r.UserAgent())
			if err != nil {
				response.Error(w, http.StatusBadGateway, "Meta CAPI টেস্ট ব্যর্থ: "+err.Error())
				return
			}
			details["capi_response"] = capiResp
			response.Success(w, http.StatusOK, fmt.Sprintf("Facebook Pixel (%s) এবং Server-Side CAPI লাইভ ভেরিফায়েড!", pid), details)
			return
		}
		response.Success(w, http.StatusOK, fmt.Sprintf("Facebook Pixel (%s) সক্রিয় ও স্টোরফ্রন্টে ইনজেকশনের জন্য প্রস্তুত!", pid), details)
		return
	case "tiktok-pixel":
		pid := cfgString(cfg, "pixel_id")
		if pid == "" {
			response.Error(w, http.StatusBadRequest, "TikTok Pixel ID ফাঁকা — Pixel ID বসিয়ে সেভ করুন")
			return
		}
		response.Success(w, http.StatusOK, fmt.Sprintf("TikTok Pixel (%s) সক্রিয় ও স্টোরফ্রন্টে ইনজেকশনের জন্য প্রস্তুত!", pid), details)
		return
	case "tag-manager":
		gtm, _ := cfg["gtm_container_id"].(string)
		ga4, _ := cfg["ga4_measurement_id"].(string)
		if strings.TrimSpace(gtm) == "" && strings.TrimSpace(ga4) == "" {
			response.Error(w, http.StatusBadRequest, "কমপক্ষে GTM Container ID অথবা GA4 Measurement ID দিয়ে সেভ করুন")
			return
		}
		response.Success(w, http.StatusOK, fmt.Sprintf("Tag Manager / GA4 কনফিগারেশন ভেরিফায়েড (GTM: %s, GA4: %s)!", gtm, ga4), details)
		return
	default:
		if len(cfg) == 0 {
			response.Success(w, http.StatusOK, "ডিফল্ট কনফিগারেশন সক্রিয় আছে — কাস্টম মান সংরক্ষণ করতে 'পরিবর্তন সংরক্ষণ করুন' বাটনে ক্লিক করুন।", details)
			return
		}
		response.Success(w, http.StatusOK, fmt.Sprintf("কনফিগারেশন সঠিকভাবে সংরক্ষিত ও সক্রিয় আছে (%dটি প্যারামিটার)।", len(cfg)), details)
	}
}

func (h *Handler) RegisterPublicSettingsRoutes(r chi.Router) {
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
	for _, row := range rows {
		lowerKey := strings.ToLower(row.Key)
		if strings.Contains(lowerKey, "secret") || strings.Contains(lowerKey, "password") ||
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

// ── Geo Zones ───────────────────────────────────────────────────────

func buildZonePolygonWKT(lat, lng float64) string {
	return fmt.Sprintf(
		"POLYGON((%.6f %.6f, %.6f %.6f, %.6f %.6f, %.6f %.6f, %.6f %.6f))",
		lng-0.025, lat-0.02,
		lng+0.025, lat-0.02,
		lng+0.025, lat+0.02,
		lng-0.025, lat+0.02,
		lng-0.025, lat-0.02,
	)
}

func defaultCityCoords(cityName string) (float64, float64) {
	switch strings.ToLower(strings.TrimSpace(cityName)) {
	case "dhaka":
		return 23.7808, 90.4000
	case "nilphamari":
		return 25.9318, 88.8560
	case "rangpur":
		return 25.7439, 89.2752
	case "chattogram", "chittagong":
		return 22.3569, 91.7832
	case "sylhet":
		return 24.8949, 91.8687
	case "rajshahi":
		return 24.3745, 88.6042
	case "khulna":
		return 22.8456, 89.5403
	default:
		return 23.7808, 90.4000
	}
}

func (h *Handler) ListCities(w http.ResponseWriter, r *http.Request) {
	cities := make([]struct {
		ID       uuid.UUID `json:"id"`
		Name     string    `json:"name"`
		Slug     string    `json:"slug"`
		IsActive bool      `json:"is_active"`
	}, 0)
	if err := h.db.WithContext(r.Context()).Raw(
		`SELECT id, name, slug, is_active FROM cities ORDER BY name ASC`,
	).Scan(&cities).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Cities list", cities)
}

func (h *Handler) ListZones(w http.ResponseWriter, r *http.Request) {
	zones := make([]struct {
		ID          uuid.UUID `json:"id"`
		CityID      uuid.UUID `json:"city_id"`
		CityName    string    `json:"city_name"`
		Name        string    `json:"name"`
		Type        string    `json:"type"`
		IsActive    bool      `json:"is_active"`
		StoreCount  int64     `json:"store_count"`
		DriverCount int64     `json:"driver_count"`
		Lat         float64   `json:"lat"`
		Lng         float64   `json:"lng"`
		CreatedAt   time.Time `json:"created_at"`
	}, 0)
	err := h.db.WithContext(r.Context()).Raw(`
		SELECT z.id, z.city_id, COALESCE(c.name, 'Dhaka') AS city_name, z.name,
		       COALESCE(z.type, 'area') AS type, z.is_active, z.created_at,
		       (SELECT COUNT(*) FROM merchants m WHERE m.zone_id = z.id AND m.deleted_at IS NULL) AS store_count,
		       (SELECT COUNT(*) FROM drivers d WHERE d.zone_id = z.id AND d.deleted_at IS NULL) AS driver_count,
		       CASE WHEN z.boundary IS NOT NULL THEN ST_Y(ST_Centroid(z.boundary::geometry)) ELSE 23.7808 END AS lat,
		       CASE WHEN z.boundary IS NOT NULL THEN ST_X(ST_Centroid(z.boundary::geometry)) ELSE 90.4000 END AS lng
		FROM zones z
		LEFT JOIN cities c ON c.id = z.city_id
		ORDER BY c.name ASC, z.name ASC`).Scan(&zones).Error
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Zones list", zones)
}

func (h *Handler) CreateZone(w http.ResponseWriter, r *http.Request) {
	var req struct {
		CityID   string   `json:"city_id"`
		Name     string   `json:"name"`
		Type     string   `json:"type"`
		IsActive *bool    `json:"is_active"`
		Lat      *float64 `json:"lat"`
		Lng      *float64 `json:"lng"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Name) == "" {
		response.Error(w, http.StatusBadRequest, "Zone name is required")
		return
	}
	var cityRow struct {
		ID   uuid.UUID `gorm:"column:id"`
		Name string    `gorm:"column:name"`
	}
	if parsed, err := uuid.Parse(strings.TrimSpace(req.CityID)); err == nil {
		_ = h.db.WithContext(r.Context()).Raw(`SELECT id, name FROM cities WHERE id = ?`, parsed).Scan(&cityRow).Error
	}
	if cityRow.ID == uuid.Nil {
		_ = h.db.WithContext(r.Context()).Raw(`SELECT id, name FROM cities ORDER BY name ASC LIMIT 1`).Scan(&cityRow).Error
	}
	if cityRow.ID == uuid.Nil {
		response.Error(w, http.StatusBadRequest, "No valid city found")
		return
	}
	cityID := cityRow.ID
	cityName := cityRow.Name

	zType := strings.TrimSpace(req.Type)
	validTypes := map[string]bool{"district": true, "area": true, "micro_zone": true, "delivery_hex": true}
	if !validTypes[zType] {
		zType = "area"
	}
	active := true
	if req.IsActive != nil {
		active = *req.IsActive
	}
	lat, lng := defaultCityCoords(cityName)
	if req.Lat != nil && req.Lng != nil && isValidBangladeshCoord(*req.Lat, *req.Lng) {
		lat, lng = *req.Lat, *req.Lng
	}
	wkt := buildZonePolygonWKT(lat, lng)
	name := strings.TrimSpace(req.Name)
	newID := uuid.New()
	if err := h.db.WithContext(r.Context()).Exec(
		`INSERT INTO zones (id, city_id, name, type, boundary, is_active, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ST_GeogFromText(?), ?, now(), now())`,
		newID, cityID, name, zType, wkt, active,
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	h.writeAudit(r, "admin.zone.create", "zone", newID.String(), map[string]interface{}{
		"id":        newID,
		"city_id":   cityID,
		"city_name": cityName,
		"name":      name,
		"type":      zType,
		"is_active": active,
		"lat":       lat,
		"lng":       lng,
	})
	response.Success(w, http.StatusCreated, "Zone created", map[string]interface{}{
		"id":        newID,
		"city_id":   cityID,
		"city_name": cityName,
		"name":      name,
		"type":      zType,
		"is_active": active,
		"lat":       lat,
		"lng":       lng,
	})
}

func (h *Handler) UpdateZone(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid zone ID")
		return
	}
	var req struct {
		Name     *string  `json:"name"`
		Type     *string  `json:"type"`
		CityID   *string  `json:"city_id"`
		IsActive *bool    `json:"is_active"`
		Lat      *float64 `json:"lat"`
		Lng      *float64 `json:"lng"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	updates := map[string]interface{}{"updated_at": time.Now().UTC()}
	auditUpdates := map[string]interface{}{}
	if req.Name != nil && strings.TrimSpace(*req.Name) != "" {
		name := strings.TrimSpace(*req.Name)
		updates["name"] = name
		auditUpdates["name"] = name
	}
	if req.Type != nil && strings.TrimSpace(*req.Type) != "" {
		zType := strings.TrimSpace(*req.Type)
		validTypes := map[string]bool{"district": true, "area": true, "micro_zone": true, "delivery_hex": true}
		if !validTypes[zType] {
			response.Error(w, http.StatusBadRequest, "Invalid zone type; must be one of district, area, micro_zone, delivery_hex")
			return
		}
		updates["type"] = zType
		auditUpdates["type"] = zType
	}
	if req.CityID != nil && strings.TrimSpace(*req.CityID) != "" {
		if parsedCityID, err := uuid.Parse(strings.TrimSpace(*req.CityID)); err == nil {
			updates["city_id"] = parsedCityID
			auditUpdates["city_id"] = parsedCityID
		}
	}
	if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
		auditUpdates["is_active"] = *req.IsActive
	}
	if req.Lat != nil && req.Lng != nil && isValidBangladeshCoord(*req.Lat, *req.Lng) {
		updates["boundary"] = gorm.Expr("ST_GeogFromText(?)", buildZonePolygonWKT(*req.Lat, *req.Lng))
		auditUpdates["lat"] = *req.Lat
		auditUpdates["lng"] = *req.Lng
	}
	res := h.db.WithContext(r.Context()).Table("zones").Where("id = ?", id).Updates(updates)
	if res.Error != nil {
		response.Error(w, http.StatusInternalServerError, res.Error.Error())
		return
	}
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Zone not found")
		return
	}
	h.writeAudit(r, "admin.zone.update", "zone", id.String(), auditUpdates)
	response.Success(w, http.StatusOK, "Zone updated", nil)
}

func (h *Handler) DeleteZone(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid zone ID")
		return
	}
	var stores, drivers int64
	_ = h.db.WithContext(r.Context()).Raw(`SELECT COUNT(*) FROM merchants WHERE zone_id = ? AND deleted_at IS NULL`, id).Scan(&stores)
	_ = h.db.WithContext(r.Context()).Raw(`SELECT COUNT(*) FROM drivers WHERE zone_id = ? AND deleted_at IS NULL`, id).Scan(&drivers)
	if stores > 0 || drivers > 0 {
		response.Error(w, http.StatusBadRequest, fmt.Sprintf("এই জোনে %dটি স্টোর ও %dটি রাইডার যুক্ত আছে — আগে তাদের জোন পরিবর্তন করুন", stores, drivers))
		return
	}
	res := h.db.WithContext(r.Context()).Exec(`DELETE FROM zones WHERE id = ?`, id)
	if res.Error != nil {
		response.Error(w, http.StatusBadRequest, "Cannot delete zone in use: "+res.Error.Error())
		return
	}
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Zone not found")
		return
	}
	h.writeAudit(r, "admin.zone.delete", "zone", id.String(), nil)
	response.Success(w, http.StatusOK, "Zone deleted", nil)
}

// ── Finance & Settlements ───────────────────────────────────────────

func (h *Handler) GetFinanceSummary(w http.ResponseWriter, r *http.Request) {
	var summary struct {
		TotalGMV               int64 `json:"total_gmv"`
		TotalCommission        int64 `json:"total_commission"`
		TotalPaidOut           int64 `json:"total_paid_out"`
		PendingSettlements     int64 `json:"pending_settlements"`
		PendingSettlementCount int64 `json:"pending_settlement_count"`
		PendingDriverCashouts  int64 `json:"pending_driver_cashouts"`
		PendingCashoutCount    int64 `json:"pending_cashout_count"`
		TotalDriverPaidOut     int64 `json:"total_driver_paid_out"`
		CompletedOrders        int64 `json:"completed_orders"`
		WalletFloat            int64 `json:"wallet_float"`
	}
	ctx := r.Context()
	_ = h.db.WithContext(ctx).Raw(`SELECT COALESCE(SUM(total_amount),0), COUNT(*) FROM orders WHERE status = 'delivered'`).Row().Scan(&summary.TotalGMV, &summary.CompletedOrders)
	_ = h.db.WithContext(ctx).Raw(`SELECT COALESCE(SUM(commission_amt),0) FROM merchant_commission_ledger`).Scan(&summary.TotalCommission)
	_ = h.db.WithContext(ctx).Raw(`SELECT COALESCE(SUM(amount),0) FROM merchant_payouts WHERE status = 'completed'`).Scan(&summary.TotalPaidOut)
	_ = h.db.WithContext(ctx).Raw(`SELECT COALESCE(SUM(amount),0), COUNT(*) FROM merchant_payouts WHERE status IN ('pending','processing')`).Row().Scan(&summary.PendingSettlements, &summary.PendingSettlementCount)
	_ = h.db.WithContext(ctx).Raw(`SELECT COALESCE(SUM(amount),0), COUNT(*) FROM driver_cashout_requests WHERE status IN ('pending','processing')`).Row().Scan(&summary.PendingDriverCashouts, &summary.PendingCashoutCount)
	_ = h.db.WithContext(ctx).Raw(`SELECT COALESCE(SUM(amount),0) FROM driver_cashout_requests WHERE status = 'completed'`).Scan(&summary.TotalDriverPaidOut)
	_ = h.db.WithContext(ctx).Raw(`SELECT COALESCE(SUM(balance),0) FROM wallets`).Scan(&summary.WalletFloat)

	response.Success(w, http.StatusOK, "Finance summary", summary)
}

func (h *Handler) ListSettlements(w http.ResponseWriter, r *http.Request) {
	rows := make([]struct {
		ID            uuid.UUID  `json:"id"`
		MerchantID    uuid.UUID  `json:"merchant_id"`
		MerchantName  string     `json:"merchant_name"`
		Amount        int64      `json:"amount"`
		Fee           int64      `json:"fee"`
		NetAmount     int64      `json:"net_amount"`
		Method        string     `json:"method"`
		AccountNumber string     `json:"account_number"`
		AccountName   string     `json:"account_name"`
		Status        string     `json:"status"`
		ReferenceNo   *string    `json:"reference_no,omitempty"`
		FailureReason *string    `json:"failure_reason,omitempty"`
		RequestedAt   time.Time  `json:"requested_at"`
		CompletedAt   *time.Time `json:"completed_at,omitempty"`
	}, 0)
	err := h.db.WithContext(r.Context()).Raw(`
		SELECT p.id, p.merchant_id, COALESCE(m.business_name, 'Merchant') AS merchant_name,
		       p.amount, p.fee, p.net_amount, p.method,
		       COALESCE(p.account_number, '') AS account_number,
		       COALESCE(p.account_name, '') AS account_name,
		       p.status, p.reference_id AS reference_no, p.failure_reason, p.created_at AS requested_at, p.settled_at AS completed_at
		FROM merchant_payouts p
		LEFT JOIN merchants m ON m.id = p.merchant_id
		ORDER BY p.created_at DESC LIMIT 100`).Scan(&rows).Error
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Settlements list", rows)
}

func (h *Handler) UpdateSettlementStatus(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid settlement ID")
		return
	}
	var req struct {
		Status        string `json:"status"`
		ReferenceNo   string `json:"reference_no"`
		ReferenceID   string `json:"reference_id"`
		FailureReason string `json:"failure_reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	status := strings.ToLower(strings.TrimSpace(req.Status))
	validStatuses := map[string]bool{
		"pending":    true,
		"processing": true,
		"completed":  true,
		"failed":     true,
		"rejected":   true,
	}
	if !validStatuses[status] {
		response.Error(w, http.StatusBadRequest, "Invalid status; must be one of pending, processing, completed, failed, rejected")
		return
	}
	refNo := strings.TrimSpace(req.ReferenceNo)
	if refNo == "" {
		refNo = strings.TrimSpace(req.ReferenceID)
	}
	failReason := strings.TrimSpace(req.FailureReason)

	var info struct {
		ID         uuid.UUID `gorm:"column:id"`
		MerchantID uuid.UUID `gorm:"column:merchant_id"`
		Amount     int64     `gorm:"column:amount"`
		NetAmount  int64     `gorm:"column:net_amount"`
		Method     string    `gorm:"column:method"`
		Status     string    `gorm:"column:status"`
		UserID     uuid.UUID `gorm:"column:user_id"`
	}
	var httpStatus int
	var errMsg string

	txErr := h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		if err := tx.Raw(`
			SELECT p.id, p.merchant_id, p.amount, p.net_amount, p.method, p.status,
			       COALESCE(m.user_id, '00000000-0000-0000-0000-000000000000'::uuid) AS user_id
			FROM merchant_payouts p
			LEFT JOIN merchants m ON m.id = p.merchant_id
			WHERE p.id = ?
			FOR UPDATE OF p`, id).Scan(&info).Error; err != nil {
			httpStatus = http.StatusInternalServerError
			errMsg = err.Error()
			return err
		}
		if info.ID == uuid.Nil {
			httpStatus = http.StatusNotFound
			errMsg = "Settlement not found"
			return fmt.Errorf("not found")
		}
		if info.Status == "completed" || info.Status == "failed" || info.Status == "rejected" || info.Status == "cancelled" {
			httpStatus = http.StatusBadRequest
			errMsg = "এই সেটেলমেন্টটি ইতিমধ্যে চূড়ান্ত হয়েছে — আর পরিবর্তন করা যাবে না"
			return fmt.Errorf("terminal status")
		}

		now := time.Now().UTC()
		var settledAt *time.Time
		if status == "completed" || status == "failed" || status == "rejected" {
			settledAt = &now
		}
		if status == "completed" && info.Method == "wallet" && refNo == "" {
			refNo = "KZW-" + strings.ToUpper(id.String()[:8])
		}

		if err := tx.Exec(`
			UPDATE merchant_payouts
			SET status = ?,
			    reference_id = COALESCE(NULLIF(?, ''), reference_id),
			    failure_reason = COALESCE(NULLIF(?, ''), failure_reason),
			    settled_at = COALESCE(?, settled_at)
			WHERE id = ?`,
			status, refNo, failReason, settledAt, id,
		).Error; err != nil {
			httpStatus = http.StatusInternalServerError
			errMsg = err.Error()
			return err
		}

		// Atomically credit KAZI Wallet when completing a wallet settlement
		if info.Method == "wallet" && status == "completed" && info.UserID != uuid.Nil {
			var wal struct {
				ID      uuid.UUID `gorm:"column:id"`
				Balance int64     `gorm:"column:balance"`
			}
			if err := tx.Raw(`SELECT id, balance FROM wallets WHERE user_id = ? FOR UPDATE`, info.UserID).Scan(&wal).Error; err != nil {
				httpStatus = http.StatusInternalServerError
				errMsg = err.Error()
				return err
			}
			if wal.ID == uuid.Nil {
				if err := tx.Exec(`
					INSERT INTO wallets (id, user_id, balance, currency, is_active, daily_limit, created_at, updated_at)
					VALUES (?, ?, 0, 'BDT', true, 50000000, ?, ?)
					ON CONFLICT (user_id) DO NOTHING`,
					uuid.New(), info.UserID, now, now,
				).Error; err != nil {
					httpStatus = http.StatusInternalServerError
					errMsg = err.Error()
					return err
				}
				if err := tx.Raw(`SELECT id, balance FROM wallets WHERE user_id = ? FOR UPDATE`, info.UserID).Scan(&wal).Error; err != nil {
					httpStatus = http.StatusInternalServerError
					errMsg = err.Error()
					return err
				}
			}

			creditAmt := info.NetAmount
			if creditAmt <= 0 {
				creditAmt = info.Amount
			}
			newBal := wal.Balance + creditAmt
			if err := tx.Exec(`UPDATE wallets SET balance = ?, updated_at = ? WHERE id = ?`, newBal, now, wal.ID).Error; err != nil {
				httpStatus = http.StatusInternalServerError
				errMsg = err.Error()
				return err
			}
			if err := tx.Exec(`
				INSERT INTO wallet_transactions (id, wallet_id, type, amount, balance_after, reference_type, reference_id, description, created_at)
				VALUES (?, ?, 'payout', ?, ?, 'merchant_payout', ?, ?, ?)`,
				uuid.New(), wal.ID, creditAmt, newBal, id, "মার্চেন্ট সেটেলমেন্ট থেকে কাজী ওয়ালেটে পেআউট", now,
			).Error; err != nil {
				httpStatus = http.StatusInternalServerError
				errMsg = err.Error()
				return err
			}
		}

		return nil
	})
	if txErr != nil {
		if httpStatus == 0 {
			httpStatus = http.StatusInternalServerError
			errMsg = txErr.Error()
		}
		response.Error(w, httpStatus, errMsg)
		return
	}

	if info.UserID != uuid.Nil {
		body := fmt.Sprintf("আপনার ৳%.2f পেআউট রিকোয়েস্টের স্ট্যাটাস '%s' হয়েছে।", float64(info.Amount)/100.0, status)
		if refNo != "" {
			body += fmt.Sprintf(" রেফারেন্স: %s", refNo)
		}
		if (status == "failed" || status == "rejected") && failReason != "" {
			body += fmt.Sprintf(" কারণ: %s", failReason)
		}
		h.sendDispatchNotification(r.Context(), info.UserID, "payout_update",
			"সেটেলমেন্ট স্ট্যাটাস আপডেট",
			body,
			map[string]interface{}{
				"payout_id":      id.String(),
				"merchant_id":    info.MerchantID.String(),
				"amount":         info.Amount,
				"status":         status,
				"reference_no":   refNo,
				"failure_reason": failReason,
			},
		)
	}

	h.writeAudit(r, "update_settlement", "merchant_payout", id.String(), map[string]interface{}{
		"status":         status,
		"reference_no":   refNo,
		"failure_reason": failReason,
		"merchant_id":    info.MerchantID,
		"amount":         info.Amount,
	})
	response.Success(w, http.StatusOK, "Settlement status updated", nil)
}

func (h *Handler) ListDriverCashouts(w http.ResponseWriter, r *http.Request) {
	rows := make([]struct {
		ID            uuid.UUID  `json:"id"`
		DriverID      uuid.UUID  `json:"driver_id"`
		DriverName    string     `json:"driver_name"`
		DriverPhone   string     `json:"driver_phone"`
		Amount        int64      `json:"amount"`
		Method        string     `json:"method"`
		AccountNumber string     `json:"account_number"`
		AccountName   string     `json:"account_name"`
		Status        string     `json:"status"`
		ReferenceID   *string    `json:"reference_id,omitempty"`
		FailureReason *string    `json:"failure_reason,omitempty"`
		ProcessedAt   *time.Time `json:"processed_at,omitempty"`
		CreatedAt     time.Time  `json:"created_at"`
	}, 0)
	err := h.db.WithContext(r.Context()).Raw(`
		SELECT r.id, r.driver_id,
		       COALESCE(u.full_name, 'KAZI Rider') AS driver_name,
		       COALESCE(u.phone, '') AS driver_phone,
		       r.amount, r.method,
		       COALESCE(r.account_number, '') AS account_number,
		       COALESCE(r.account_name, '') AS account_name,
		       r.status, r.reference_id, r.failure_reason, r.processed_at, r.created_at
		FROM driver_cashout_requests r
		LEFT JOIN drivers d ON d.id = r.driver_id
		LEFT JOIN users u ON u.id = d.user_id
		ORDER BY r.created_at DESC LIMIT 100`).Scan(&rows).Error
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Driver cashouts list", rows)
}

func (h *Handler) UpdateDriverCashoutStatus(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid cashout ID")
		return
	}
	var req struct {
		Status        string `json:"status"`
		ReferenceID   string `json:"reference_id"`
		ReferenceNo   string `json:"reference_no"`
		FailureReason string `json:"failure_reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	status := strings.ToLower(strings.TrimSpace(req.Status))
	validStatuses := map[string]bool{
		"pending":    true,
		"processing": true,
		"completed":  true,
		"failed":     true,
		"cancelled":  true,
	}
	if !validStatuses[status] {
		response.Error(w, http.StatusBadRequest, "Invalid status; must be one of pending, processing, completed, failed, cancelled")
		return
	}
	refID := strings.TrimSpace(req.ReferenceID)
	if refID == "" {
		refID = strings.TrimSpace(req.ReferenceNo)
	}
	failReason := strings.TrimSpace(req.FailureReason)

	var info struct {
		ID       uuid.UUID `gorm:"column:id"`
		DriverID uuid.UUID `gorm:"column:driver_id"`
		Amount   int64     `gorm:"column:amount"`
		Method   string    `gorm:"column:method"`
		Status   string    `gorm:"column:status"`
		UserID   uuid.UUID `gorm:"column:user_id"`
	}
	var httpStatus int
	var errMsg string

	txErr := h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		if err := tx.Raw(`
			SELECT r.id, r.driver_id, r.amount, r.method, r.status,
			       COALESCE(d.user_id, '00000000-0000-0000-0000-000000000000'::uuid) AS user_id
			FROM driver_cashout_requests r
			LEFT JOIN drivers d ON d.id = r.driver_id
			WHERE r.id = ?
			FOR UPDATE OF r`, id).Scan(&info).Error; err != nil {
			httpStatus = http.StatusInternalServerError
			errMsg = err.Error()
			return err
		}
		if info.ID == uuid.Nil {
			httpStatus = http.StatusNotFound
			errMsg = "Driver cashout request not found"
			return fmt.Errorf("not found")
		}
		if info.Status == "completed" || info.Status == "failed" || info.Status == "cancelled" {
			httpStatus = http.StatusBadRequest
			errMsg = "এই ক্যাশআউট রিকোয়েস্টটি ইতিমধ্যে চূড়ান্ত হয়েছে — আর পরিবর্তন করা যাবে না"
			return fmt.Errorf("terminal status")
		}

		now := time.Now().UTC()
		var processedAt *time.Time
		if status == "completed" || status == "failed" || status == "cancelled" {
			processedAt = &now
		}
		if status == "completed" && info.Method == "wallet" && refID == "" {
			refID = "KZW-" + strings.ToUpper(id.String()[:8])
		}

		if err := tx.Exec(`
			UPDATE driver_cashout_requests
			SET status = ?,
			    reference_id = COALESCE(NULLIF(?, ''), reference_id),
			    failure_reason = COALESCE(NULLIF(?, ''), failure_reason),
			    processed_at = COALESCE(?, processed_at)
			WHERE id = ?`,
			status, refID, failReason, processedAt, id,
		).Error; err != nil {
			httpStatus = http.StatusInternalServerError
			errMsg = err.Error()
			return err
		}

		// Atomically credit KAZI Wallet when completing a wallet cashout request
		if info.Method == "wallet" && status == "completed" && info.UserID != uuid.Nil {
			var w struct {
				ID      uuid.UUID `gorm:"column:id"`
				Balance int64     `gorm:"column:balance"`
			}
			if err := tx.Raw(`SELECT id, balance FROM wallets WHERE user_id = ? FOR UPDATE`, info.UserID).Scan(&w).Error; err != nil {
				httpStatus = http.StatusInternalServerError
				errMsg = err.Error()
				return err
			}
			if w.ID == uuid.Nil {
				if err := tx.Exec(`
					INSERT INTO wallets (id, user_id, balance, currency, is_active, daily_limit, created_at, updated_at)
					VALUES (?, ?, 0, 'BDT', true, 50000000, ?, ?)
					ON CONFLICT (user_id) DO NOTHING`,
					uuid.New(), info.UserID, now, now,
				).Error; err != nil {
					httpStatus = http.StatusInternalServerError
					errMsg = err.Error()
					return err
				}
				if err := tx.Raw(`SELECT id, balance FROM wallets WHERE user_id = ? FOR UPDATE`, info.UserID).Scan(&w).Error; err != nil {
					httpStatus = http.StatusInternalServerError
					errMsg = err.Error()
					return err
				}
			}

			newBal := w.Balance + info.Amount
			if err := tx.Exec(`UPDATE wallets SET balance = ?, updated_at = ? WHERE id = ?`, newBal, now, w.ID).Error; err != nil {
				httpStatus = http.StatusInternalServerError
				errMsg = err.Error()
				return err
			}
			if err := tx.Exec(`
				INSERT INTO wallet_transactions (id, wallet_id, type, amount, balance_after, reference_type, reference_id, description, created_at)
				VALUES (?, ?, 'payout', ?, ?, 'driver_cashout', ?, ?, ?)`,
				uuid.New(), w.ID, info.Amount, newBal, id, "রাইডার আয় থেকে কাজী ওয়ালেটে পেআউট", now,
			).Error; err != nil {
				httpStatus = http.StatusInternalServerError
				errMsg = err.Error()
				return err
			}
		}

		return nil
	})
	if txErr != nil {
		if httpStatus == 0 {
			httpStatus = http.StatusInternalServerError
			errMsg = txErr.Error()
		}
		response.Error(w, httpStatus, errMsg)
		return
	}

	if info.UserID != uuid.Nil {
		body := fmt.Sprintf("আপনার ৳%.2f ক্যাশআউট রিকোয়েস্টের স্ট্যাটাস '%s' হয়েছে।", float64(info.Amount)/100.0, status)
		if refID != "" {
			body += fmt.Sprintf(" রেফারেন্স: %s", refID)
		}
		if status == "failed" && failReason != "" {
			body += fmt.Sprintf(" কারণ: %s", failReason)
		}
		h.sendDispatchNotification(r.Context(), info.UserID, "cashout_update",
			"ক্যাশআউট স্ট্যাটাস আপডেট",
			body,
			map[string]interface{}{
				"cashout_id":     id.String(),
				"driver_id":      info.DriverID.String(),
				"amount":         info.Amount,
				"status":         status,
				"reference_id":   refID,
				"failure_reason": failReason,
			},
		)
	}

	h.writeAudit(r, "update_driver_cashout", "driver_cashout", id.String(), map[string]interface{}{
		"status":         status,
		"reference_id":   refID,
		"failure_reason": failReason,
		"driver_id":      info.DriverID,
		"amount":         info.Amount,
	})
	response.Success(w, http.StatusOK, "Driver cashout status updated", nil)
}

func (h *Handler) ListCommissionLedger(w http.ResponseWriter, r *http.Request) {
	rows := make([]struct {
		ID              uuid.UUID `json:"id"`
		MerchantID      uuid.UUID `json:"merchant_id"`
		MerchantName    string    `json:"merchant_name"`
		OrderID         uuid.UUID `json:"order_id"`
		OrderNumber     string    `json:"order_number"`
		OrderTotal      int64     `json:"order_total"`
		CommissionRate  float64   `json:"commission_rate"`
		CommissionAmt   int64     `json:"commission_amt"`
		TaxOnCommission int64     `json:"tax_on_commission"`
		NetToMerchant   int64     `json:"net_to_merchant"`
		CreatedAt       time.Time `json:"created_at"`
	}, 0)
	err := h.db.WithContext(r.Context()).Raw(`
		SELECT l.id, l.merchant_id, COALESCE(m.business_name, 'Merchant') AS merchant_name,
		       l.order_id, COALESCE(o.order_number, '') AS order_number,
		       l.order_total, l.commission_rate, l.commission_amt,
		       l.tax_on_commission, l.net_to_merchant, l.created_at
		FROM merchant_commission_ledger l
		LEFT JOIN merchants m ON m.id = l.merchant_id
		LEFT JOIN orders o ON o.id = l.order_id
		ORDER BY l.created_at DESC LIMIT 100`).Scan(&rows).Error
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Commission ledger", rows)
}

// ── Audit Logs ──────────────────────────────────────────────────────

func (h *Handler) GetAuditLogs(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	var rows []struct {
		ID           uuid.UUID  `json:"id"`
		UserID       *uuid.UUID `json:"user_id,omitempty"`
		UserName     string     `json:"user_name"`
		Action       string     `json:"action"`
		ResourceType string     `json:"resource_type"`
		ResourceID   string     `json:"resource_id"`
		IPAddress    string     `json:"ip_address"`
		CreatedAt    time.Time  `json:"created_at"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT a.id, a.user_id, COALESCE(u.full_name, 'System') AS user_name,
		       COALESCE(a.action, '') AS action, COALESCE(a.resource_type, '') AS resource_type,
		       COALESCE(a.resource_id::text, '') AS resource_id, COALESCE(a.ip_address::text, '') AS ip_address,
		       a.created_at
		FROM audit_logs a
		LEFT JOIN users u ON u.id = a.user_id
		ORDER BY a.created_at DESC LIMIT ?`, limit).Scan(&rows)
	response.Success(w, http.StatusOK, "Audit logs", rows)
}

// ── Fraud Alerts & 5-Rule Risk Scoring Engine ───────────────────────

func cfgIntSetting(cfg map[string]interface{}, key string, def int) int {
	raw, ok := cfg[key]
	if !ok || raw == nil {
		return def
	}
	switch v := raw.(type) {
	case float64:
		return int(v)
	case int:
		return v
	case int64:
		return int(v)
	case string:
		if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
			return n
		}
	}
	return def
}

func (h *Handler) ListFraudAlerts(w http.ResponseWriter, r *http.Request) {
	rows := make([]struct {
		ID             uuid.UUID       `json:"id"`
		UserID         *uuid.UUID      `json:"user_id,omitempty"`
		UserName       string          `json:"user_name"`
		UserPhone      string          `json:"user_phone"`
		OrderID        *uuid.UUID      `json:"order_id,omitempty"`
		OrderNumber    string          `json:"order_number"`
		AlertType      string          `json:"alert_type"`
		RiskScore      int             `json:"risk_score"`
		Details        json.RawMessage `json:"details"`
		Status         string          `json:"status"`
		ResolvedBy     *uuid.UUID      `json:"resolved_by,omitempty"`
		ResolvedByName string          `json:"resolved_by_name"`
		CreatedAt      time.Time       `json:"created_at"`
		UpdatedAt      time.Time       `json:"updated_at"`
	}, 0)
	if err := h.db.WithContext(r.Context()).Raw(`
		SELECT f.id, f.user_id,
		       COALESCE(cu.full_name, '') AS user_name,
		       COALESCE(cu.phone, '') AS user_phone,
		       f.order_id,
		       COALESCE(o.order_number, '') AS order_number,
		       f.alert_type, f.risk_score,
		       COALESCE(f.details, '{}'::jsonb) AS details,
		       f.status, f.resolved_by,
		       COALESCE(ru.full_name, '') AS resolved_by_name,
		       f.created_at, f.updated_at
		FROM fraud_alerts f
		LEFT JOIN users cu ON cu.id = f.user_id
		LEFT JOIN users ru ON ru.id = f.resolved_by
		LEFT JOIN orders o ON o.id = f.order_id
		ORDER BY f.created_at DESC LIMIT 100`,
	).Scan(&rows).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Fraud alerts", rows)
}

func (h *Handler) CreateFraudAlert(w http.ResponseWriter, r *http.Request) {
	var req struct {
		AlertType string                 `json:"alert_type"`
		RiskScore int                    `json:"risk_score"`
		Details   map[string]interface{} `json:"details"`
		UserID    string                 `json:"user_id"`
		OrderID   string                 `json:"order_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	alertType := strings.TrimSpace(req.AlertType)
	if alertType == "" {
		alertType = "manual_flag"
	}
	riskScore := req.RiskScore
	if riskScore < 0 {
		riskScore = 0
	} else if riskScore > 100 {
		riskScore = 100
	}

	var userPtr *uuid.UUID
	if parsed, err := uuid.Parse(strings.TrimSpace(req.UserID)); err == nil {
		var urow struct {
			ID uuid.UUID `gorm:"column:id"`
		}
		if err := h.db.WithContext(r.Context()).Raw(`SELECT id FROM users WHERE id = ?`, parsed).Scan(&urow).Error; err == nil && urow.ID != uuid.Nil {
			userPtr = &urow.ID
		}
	}
	var orderPtr *uuid.UUID
	if parsed, err := uuid.Parse(strings.TrimSpace(req.OrderID)); err == nil {
		orderPtr = &parsed
	}

	detailsMap := req.Details
	if detailsMap == nil {
		detailsMap = map[string]interface{}{}
	}
	detailsBytes, _ := json.Marshal(detailsMap)
	if len(detailsBytes) == 0 || string(detailsBytes) == "null" {
		detailsBytes = []byte("{}")
	}

	newID := uuid.New()
	if err := h.db.WithContext(r.Context()).Exec(`
		INSERT INTO fraud_alerts (id, user_id, order_id, alert_type, risk_score, details, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?::jsonb, 'open', now(), now())`,
		newID, userPtr, orderPtr, alertType, riskScore, string(detailsBytes),
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.writeAudit(r, "admin.fraud.create_alert", "fraud_alert", newID.String(), map[string]interface{}{
		"alert_type": alertType,
		"risk_score": riskScore,
		"user_id":    userPtr,
		"order_id":   orderPtr,
	})
	response.Success(w, http.StatusCreated, "Fraud alert created", map[string]interface{}{
		"id":         newID,
		"alert_type": alertType,
		"risk_score": riskScore,
		"status":     "open",
	})
}

func (h *Handler) UpdateFraudAlert(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid alert ID")
		return
	}
	var req struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	status := strings.ToLower(strings.TrimSpace(req.Status))
	validStatuses := map[string]bool{
		"open":          true,
		"investigating": true,
		"resolved":      true,
		"dismissed":     true,
	}
	if !validStatuses[status] {
		response.Error(w, http.StatusBadRequest, "Invalid status; must be one of open, investigating, resolved, dismissed")
		return
	}
	req.Status = status
	uid := middleware.GetUserID(r)
	var resolvedBy *uuid.UUID
	if uid != uuid.Nil {
		resolvedBy = &uid
	}
	res := h.db.WithContext(r.Context()).Exec(
		`UPDATE fraud_alerts SET status = ?, resolved_by = ?, updated_at = now() WHERE id = ?`,
		status, resolvedBy, id,
	)
	if res.Error != nil {
		response.Error(w, http.StatusInternalServerError, res.Error.Error())
		return
	}
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Fraud alert not found")
		return
	}
	h.writeAudit(r, "admin.fraud.update_alert", "fraud_alert", id.String(), req)
	response.Success(w, http.StatusOK, "Fraud alert updated", nil)
}

func (h *Handler) ScoreFraudRisk(w http.ResponseWriter, r *http.Request) {
	var req struct {
		UserID            string  `json:"user_id"`
		AmountBDT         float64 `json:"amount_bdt"`
		PaymentMethod     string  `json:"payment_method"`
		OrdersLast10m     int     `json:"orders_last_10m"`
		NewDevice         bool    `json:"new_device"`
		GeoDistanceKm     float64 `json:"geo_distance_km"`
		CouponAttempts24h int     `json:"coupon_attempts_24h"`
		SaveAlert         bool    `json:"save_alert"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON")
		return
	}

	cfg := h.loadSettingGroupMap(r.Context(), "fraud-check")
	blockThreshold := cfgIntSetting(cfg, "auto_block_score", 75)
	if blockThreshold < 50 {
		blockThreshold = 50
	} else if blockThreshold > 95 {
		blockThreshold = 95
	}
	maxVelocity := cfgIntSetting(cfg, "max_cod_orders_per_hour", 3)
	if maxVelocity < 1 {
		maxVelocity = 3
	}

	type fraudRule struct {
		Rule      string
		Label     string
		Points    int
		Triggered bool
		Reason    string
	}
	rules := []fraudRule{
		{
			Rule:      "high_value_cod",
			Label:     "High-value Cash on Delivery (>= ৳5,000)",
			Points:    30,
			Triggered: req.AmountBDT >= 5000 && strings.ToLower(strings.TrimSpace(req.PaymentMethod)) == "cod",
			Reason:    fmt.Sprintf("High-value Cash on Delivery (৳%.0f >= ৳5,000)", req.AmountBDT),
		},
		{
			Rule:      "velocity",
			Label:     fmt.Sprintf("High order velocity (>= %d orders in 10m)", maxVelocity),
			Points:    35,
			Triggered: req.OrdersLast10m >= maxVelocity,
			Reason:    fmt.Sprintf("High order velocity (%d orders in 10m, limit %d)", req.OrdersLast10m, maxVelocity),
		},
		{
			Rule:      "new_device",
			Label:     "Unrecognized device fingerprint",
			Points:    15,
			Triggered: req.NewDevice,
			Reason:    "Unrecognized device fingerprint",
		},
		{
			Rule:      "geo_mismatch",
			Label:     "Geo-mismatch (> 25 km from usual area)",
			Points:    25,
			Triggered: req.GeoDistanceKm > 25,
			Reason:    fmt.Sprintf("Geo-mismatch (%.1f km from usual area)", req.GeoDistanceKm),
		},
		{
			Rule:      "coupon_abuse",
			Label:     "Coupon / promo abuse (>= 3 attempts in 24h)",
			Points:    25,
			Triggered: req.CouponAttempts24h >= 3,
			Reason:    fmt.Sprintf("Coupon / promo abuse (%d attempts in 24h)", req.CouponAttempts24h),
		},
	}

	score := 0
	reasons := make([]string, 0)
	ruleBreakdown := make([]map[string]interface{}, 0, len(rules))
	topRule := ""
	topPoints := 0

	for _, rl := range rules {
		if rl.Triggered {
			score += rl.Points
			reasons = append(reasons, rl.Reason)
			if rl.Points > topPoints {
				topPoints = rl.Points
				topRule = rl.Rule
			}
		}
		ruleBreakdown = append(ruleBreakdown, map[string]interface{}{
			"rule":      rl.Rule,
			"label":     rl.Label,
			"points":    rl.Points,
			"triggered": rl.Triggered,
		})
	}

	if score > 100 {
		score = 100
	}
	reviewThreshold := blockThreshold - 30
	if reviewThreshold < 40 {
		reviewThreshold = 40
	}
	verdict := "allow"
	if score >= blockThreshold {
		verdict = "block"
	} else if score >= reviewThreshold {
		verdict = "review"
	}

	respData := map[string]interface{}{
		"risk_score":       score,
		"verdict":          verdict,
		"reasons":          reasons,
		"rule_breakdown":   ruleBreakdown,
		"block_threshold":  blockThreshold,
		"review_threshold": reviewThreshold,
		"max_velocity":     maxVelocity,
	}

	if req.SaveAlert {
		alertType := topRule
		if alertType == "" {
			alertType = "risk_simulation"
		}
		var userPtr *uuid.UUID
		if parsed, err := uuid.Parse(strings.TrimSpace(req.UserID)); err == nil {
			var urow struct {
				ID uuid.UUID `gorm:"column:id"`
			}
			if err := h.db.WithContext(r.Context()).Raw(`SELECT id FROM users WHERE id = ?`, parsed).Scan(&urow).Error; err == nil && urow.ID != uuid.Nil {
				userPtr = &urow.ID
			}
		}
		detailsBytes, _ := json.Marshal(map[string]interface{}{
			"source":              "risk_scorer",
			"input_user_id":       strings.TrimSpace(req.UserID),
			"amount_bdt":          req.AmountBDT,
			"payment_method":      req.PaymentMethod,
			"orders_last_10m":     req.OrdersLast10m,
			"new_device":          req.NewDevice,
			"geo_distance_km":     req.GeoDistanceKm,
			"coupon_attempts_24h": req.CouponAttempts24h,
			"verdict":             verdict,
			"reasons":             reasons,
			"rule_breakdown":      ruleBreakdown,
			"block_threshold":     blockThreshold,
		})
		alertID := uuid.New()
		if err := h.db.WithContext(r.Context()).Exec(`
			INSERT INTO fraud_alerts (id, user_id, order_id, alert_type, risk_score, details, status, created_at, updated_at)
			VALUES (?, ?, NULL, ?, ?, ?::jsonb, 'open', now(), now())`,
			alertID, userPtr, alertType, score, string(detailsBytes),
		).Error; err != nil {
			response.Error(w, http.StatusInternalServerError, "Score computed but failed to save alert: "+err.Error())
			return
		}
		respData["alert_id"] = alertID
		h.writeAudit(r, "admin.fraud.score_save_alert", "fraud_alert", alertID.String(), map[string]interface{}{
			"alert_type": alertType,
			"risk_score": score,
			"verdict":    verdict,
		})
	}

	response.Success(w, http.StatusOK, "Fraud score computed", respData)
}

// ── Experiments (A/B Testing) ───────────────────────────────────────

func (h *Handler) ListExperiments(w http.ResponseWriter, r *http.Request) {
	var rows []struct {
		ID          uuid.UUID       `json:"id"`
		Name        string          `json:"name"`
		Description *string         `json:"description,omitempty"`
		Type        string          `json:"type"`
		Variants    json.RawMessage `json:"variants"`
		Status      string          `json:"status"`
		CreatedAt   time.Time       `json:"created_at"`
	}
	if err := h.db.WithContext(r.Context()).Raw(
		`SELECT id, name, description, COALESCE(type, 'ab_test') AS type, COALESCE(variants, '[]'::jsonb) AS variants, status, created_at FROM experiments ORDER BY created_at DESC`,
	).Scan(&rows).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Experiments list", rows)
}

func (h *Handler) CreateExperiment(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name        string      `json:"name"`
		Description string      `json:"description"`
		Type        string      `json:"type"`
		Variants    interface{} `json:"variants"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Name) == "" {
		response.Error(w, http.StatusBadRequest, "Experiment name required")
		return
	}
	if req.Type == "" {
		req.Type = "ab_test"
	}
	vBytes, _ := json.Marshal(req.Variants)
	if len(vBytes) == 0 || string(vBytes) == "null" {
		vBytes = []byte(`[{"name":"control","weight":50},{"name":"variant_a","weight":50}]`)
	}
	id := uuid.New()
	uid := middleware.GetUserID(r)
	if err := h.db.WithContext(r.Context()).Exec(
		`INSERT INTO experiments (id, name, description, type, variants, status, created_by, created_at) VALUES (?, ?, ?, ?, ?::jsonb, 'running', ?, now())`,
		id, req.Name, req.Description, req.Type, string(vBytes), uid,
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusCreated, "Experiment created", map[string]interface{}{"id": id, "name": req.Name, "status": "running"})
}

func (h *Handler) UpdateExperiment(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid experiment ID")
		return
	}
	var req struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	if err := h.db.WithContext(r.Context()).Exec(`UPDATE experiments SET status = ? WHERE id = ?`, req.Status, id).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Experiment updated", nil)
}

// ── AI Governance ───────────────────────────────────────────────────

func (h *Handler) loadAIGovernancePolicy(ctx context.Context) *aimod.GovernancePolicy {
	if h.ai != nil {
		if policy, err := h.ai.LoadGovernancePolicy(ctx); err == nil && policy != nil {
			return policy
		}
	}

	policy := &aimod.GovernancePolicy{
		DailyBudget:        1500,
		ContentFilterMode:  "balanced",
		HumanOverrideAlert: true,
		FeatureFlags:       aicore.DefaultFeatureFlags(),
		UpdatedAt:          time.Now().UTC(),
	}
	if h.db == nil {
		return policy
	}

	var row struct {
		DailyBudget        int        `gorm:"column:daily_budget"`
		ContentFilterMode  string     `gorm:"column:content_filter_mode"`
		HumanOverrideAlert bool       `gorm:"column:human_override_alert"`
		FeatureFlagsRaw    []byte     `gorm:"column:feature_flags"`
		UpdatedBy          *uuid.UUID `gorm:"column:updated_by"`
		UpdatedAt          time.Time  `gorm:"column:updated_at"`
	}
	res := h.db.WithContext(ctx).Raw(`
		SELECT daily_budget, content_filter_mode, human_override_alert,
		       COALESCE(feature_flags, '{}'::jsonb) AS feature_flags,
		       updated_by, updated_at
		FROM ai_governance_policies
		WHERE id = 1
		LIMIT 1`,
	).Scan(&row)
	if res.Error == nil && res.RowsAffected > 0 {
		if row.DailyBudget >= 10 && row.DailyBudget <= 1000000 {
			policy.DailyBudget = row.DailyBudget
		}
		if row.ContentFilterMode == "strict" || row.ContentFilterMode == "balanced" || row.ContentFilterMode == "relaxed" {
			policy.ContentFilterMode = row.ContentFilterMode
		}
		policy.HumanOverrideAlert = row.HumanOverrideAlert
		if len(row.FeatureFlagsRaw) > 0 {
			var dbFlags map[string]bool
			if err := json.Unmarshal(row.FeatureFlagsRaw, &dbFlags); err == nil {
				for k, v := range dbFlags {
					policy.FeatureFlags[k] = v
				}
			}
		}
		policy.UpdatedBy = row.UpdatedBy
		if !row.UpdatedAt.IsZero() {
			policy.UpdatedAt = row.UpdatedAt
		}
	}
	return policy
}

func (h *Handler) GetAIGovernanceStats(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var agg struct {
		TotalCalls     int64   `gorm:"column:total_calls"`
		CallsToday     int64   `gorm:"column:calls_today"`
		FlaggedCalls   int64   `gorm:"column:flagged_calls"`
		ErrorCalls     int64   `gorm:"column:error_calls"`
		CachedCalls    int64   `gorm:"column:cached_calls"`
		AvgLatencyMs   float64 `gorm:"column:avg_latency_ms"`
		TotalTokensIn  int64   `gorm:"column:total_tokens_in"`
		TotalTokensOut int64   `gorm:"column:total_tokens_out"`
	}
	if err := h.db.WithContext(ctx).Raw(`
		SELECT COUNT(*) AS total_calls,
		       COUNT(*) FILTER (WHERE created_at >= (date_trunc('day', NOW() AT TIME ZONE 'UTC') AT TIME ZONE 'UTC')) AS calls_today,
		       COUNT(*) FILTER (WHERE flagged = true) AS flagged_calls,
		       COUNT(*) FILTER (WHERE status IN ('error', 'blocked', 'rate_limited')) AS error_calls,
		       COUNT(*) FILTER (WHERE cached = true) AS cached_calls,
		       COALESCE(AVG(latency_ms), 0) AS avg_latency_ms,
		       COALESCE(SUM(tokens_in), 0) AS total_tokens_in,
		       COALESCE(SUM(tokens_out), 0) AS total_tokens_out
		FROM ai_audit_logs`).Scan(&agg).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load AI governance stats: "+err.Error())
		return
	}

	policy := h.loadAIGovernancePolicy(ctx)

	type featureBreakdownRow struct {
		Feature      string  `gorm:"column:feature" json:"feature"`
		Calls        int64   `gorm:"column:calls" json:"calls"`
		AvgLatencyMs float64 `gorm:"column:avg_latency_ms" json:"avg_latency_ms"`
		Tokens       int64   `gorm:"column:tokens" json:"tokens"`
		Flagged      int64   `gorm:"column:flagged" json:"flagged"`
		Cached       int64   `gorm:"column:cached" json:"cached"`
		Enabled      bool    `gorm:"-" json:"enabled"`
	}
	breakdown := make([]featureBreakdownRow, 0)
	_ = h.db.WithContext(ctx).Raw(`
		SELECT feature,
		       COUNT(*) AS calls,
		       COALESCE(AVG(latency_ms), 0) AS avg_latency_ms,
		       COALESCE(SUM(tokens_in + tokens_out), 0) AS tokens,
		       COUNT(*) FILTER (WHERE flagged = true) AS flagged,
		       COUNT(*) FILTER (WHERE cached = true) AS cached
		FROM ai_audit_logs
		GROUP BY feature
		ORDER BY calls DESC, feature ASC`).Scan(&breakdown)
	if breakdown == nil {
		breakdown = make([]featureBreakdownRow, 0)
	}
	for i := range breakdown {
		breakdown[i].AvgLatencyMs = math.Round(breakdown[i].AvgLatencyMs*10) / 10
		enabled := true
		if policy != nil && policy.FeatureFlags != nil {
			if val, ok := policy.FeatureFlags[breakdown[i].Feature]; ok {
				enabled = val
			}
		}
		breakdown[i].Enabled = enabled
	}

	cacheHitRatePct := 0.0
	if agg.TotalCalls > 0 {
		cacheHitRatePct = math.Round((float64(agg.CachedCalls)/float64(agg.TotalCalls)*100.0)*10) / 10
	}
	totalTokens := agg.TotalTokensIn + agg.TotalTokensOut
	estimatedCostUSD := (float64(agg.TotalTokensIn)*0.075 + float64(agg.TotalTokensOut)*0.30) / 1_000_000.0
	estimatedCostUSD = math.Round(estimatedCostUSD*1_000_000) / 1_000_000

	providerName := "mock"
	modelName := "mock"
	providerReady := false
	if h.ai != nil && h.ai.Provider() != nil {
		providerName = aicore.ResolveProviderName(h.ai.Provider())
		modelName = h.ai.Provider().ModelName()
		providerReady = h.ai.Provider().IsAvailable()
	}

	response.Success(w, http.StatusOK, "AI governance stats", map[string]interface{}{
		"total_calls":        agg.TotalCalls,
		"calls_today":        agg.CallsToday,
		"flagged_calls":      agg.FlaggedCalls,
		"error_calls":        agg.ErrorCalls,
		"cached_calls":       agg.CachedCalls,
		"cache_hit_rate_pct": cacheHitRatePct,
		"avg_latency_ms":     math.Round(agg.AvgLatencyMs*10) / 10,
		"total_tokens_in":    agg.TotalTokensIn,
		"total_tokens_out":   agg.TotalTokensOut,
		"total_tokens":       totalTokens,
		"estimated_cost_usd": estimatedCostUSD,
		"feature_breakdown":  breakdown,
		"provider_name":      providerName,
		"model_name":         modelName,
		"provider_ready":     providerReady,
		"policy": map[string]interface{}{
			"daily_budget":         policy.DailyBudget,
			"content_filter_mode":  policy.ContentFilterMode,
			"human_override_alert": policy.HumanOverrideAlert,
			"feature_flags":        policy.FeatureFlags,
			"updated_at":           policy.UpdatedAt,
		},
	})
}

func (h *Handler) GetAIGovernanceLogs(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	q := r.URL.Query()

	page, _ := strconv.Atoi(q.Get("page"))
	if page < 1 {
		page = 1
	}
	limit, _ := strconv.Atoi(q.Get("limit"))
	if limit <= 0 {
		limit = 25
	}
	if limit > 100 {
		limit = 100
	}
	offset := (page - 1) * limit

	conditions := []string{"1=1"}
	args := make([]interface{}, 0, 8)

	if feature := strings.TrimSpace(q.Get("feature")); feature != "" {
		conditions = append(conditions, "l.feature = ?")
		args = append(args, feature)
	}
	if userRole := strings.TrimSpace(q.Get("user_role")); userRole != "" {
		conditions = append(conditions, "l.user_role = ?")
		args = append(args, userRole)
	}
	if status := strings.TrimSpace(q.Get("status")); status != "" {
		conditions = append(conditions, "l.status = ?")
		args = append(args, status)
	}
	if flaggedStr := strings.ToLower(strings.TrimSpace(q.Get("flagged"))); flaggedStr == "true" || flaggedStr == "false" {
		conditions = append(conditions, "l.flagged = ?")
		args = append(args, flaggedStr == "true")
	}
	if cachedStr := strings.ToLower(strings.TrimSpace(q.Get("cached"))); cachedStr == "true" || cachedStr == "false" {
		conditions = append(conditions, "l.cached = ?")
		args = append(args, cachedStr == "true")
	}
	if search := strings.TrimSpace(q.Get("search")); search != "" {
		like := "%" + search + "%"
		conditions = append(conditions, "(COALESCE(l.prompt_preview, '') ILIKE ? OR COALESCE(l.response_preview, '') ILIKE ? OR l.feature ILIKE ? OR l.model ILIKE ?)")
		args = append(args, like, like, like, like)
	}

	whereClause := strings.Join(conditions, " AND ")

	var total int64
	countSQL := fmt.Sprintf("SELECT COUNT(*) FROM ai_audit_logs l WHERE %s", whereClause)
	if err := h.db.WithContext(ctx).Raw(countSQL, args...).Scan(&total).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to count AI audit logs: "+err.Error())
		return
	}

	type aiAuditLogRow struct {
		ID              uuid.UUID  `gorm:"column:id" json:"id"`
		UserID          *uuid.UUID `gorm:"column:user_id" json:"user_id"`
		UserName        *string    `gorm:"column:user_name" json:"user_name"`
		UserPhone       *string    `gorm:"column:user_phone" json:"user_phone"`
		UserRole        string     `gorm:"column:user_role" json:"user_role"`
		Feature         string     `gorm:"column:feature" json:"feature"`
		Provider        string     `gorm:"column:provider" json:"provider"`
		Model           string     `gorm:"column:model" json:"model"`
		PromptPreview   string     `gorm:"column:prompt_preview" json:"prompt_preview"`
		ResponsePreview string     `gorm:"column:response_preview" json:"response_preview"`
		TokensIn        int        `gorm:"column:tokens_in" json:"tokens_in"`
		TokensOut       int        `gorm:"column:tokens_out" json:"tokens_out"`
		LatencyMs       int        `gorm:"column:latency_ms" json:"latency_ms"`
		Cached          bool       `gorm:"column:cached" json:"cached"`
		Flagged         bool       `gorm:"column:flagged" json:"flagged"`
		FlagReason      string     `gorm:"column:flag_reason" json:"flag_reason"`
		Status          string     `gorm:"column:status" json:"status"`
		CreatedAt       time.Time  `gorm:"column:created_at" json:"created_at"`
	}

	logs := make([]aiAuditLogRow, 0)
	queryArgs := append(append([]interface{}{}, args...), limit, offset)
	querySQL := fmt.Sprintf(`
		SELECT l.id, l.user_id, u.full_name AS user_name, u.phone AS user_phone,
		       l.user_role, l.feature, l.provider, l.model,
		       COALESCE(l.prompt_preview, '') AS prompt_preview,
		       COALESCE(l.response_preview, '') AS response_preview,
		       l.tokens_in, l.tokens_out, l.latency_ms, l.cached, l.flagged,
		       COALESCE(l.flag_reason, '') AS flag_reason,
		       l.status, l.created_at
		FROM ai_audit_logs l
		LEFT JOIN users u ON u.id = l.user_id
		WHERE %s
		ORDER BY l.created_at DESC
		LIMIT ? OFFSET ?`, whereClause)
	if err := h.db.WithContext(ctx).Raw(querySQL, queryArgs...).Scan(&logs).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load AI audit logs: "+err.Error())
		return
	}
	if logs == nil {
		logs = make([]aiAuditLogRow, 0)
	}

	totalPages := 0
	if total > 0 {
		totalPages = int((total + int64(limit) - 1) / int64(limit))
	}

	response.Success(w, http.StatusOK, "AI audit logs", map[string]interface{}{
		"logs":        logs,
		"total":       total,
		"page":        page,
		"limit":       limit,
		"total_pages": totalPages,
	})
}

func (h *Handler) FlagAIGovernanceLog(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid AI audit log ID")
		return
	}

	var req struct {
		Flagged    bool   `json:"flagged"`
		FlagReason string `json:"flag_reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	reason := aicore.TruncateRunes(strings.TrimSpace(req.FlagReason), 500)
	res := h.db.WithContext(r.Context()).Exec(
		`UPDATE ai_audit_logs SET flagged = ?, flag_reason = NULLIF(?, '') WHERE id = ?`,
		req.Flagged, reason, id,
	)
	if res.Error != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to update AI audit log flag: "+res.Error.Error())
		return
	}
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "AI audit log not found")
		return
	}

	h.writeAudit(r, "admin.ai_governance.flag_log", "ai_audit_log", id.String(), req)
	response.Success(w, http.StatusOK, "AI audit log flag updated", map[string]interface{}{
		"id":          id,
		"flagged":     req.Flagged,
		"flag_reason": reason,
	})
}

func (h *Handler) GetAIGovernancePolicy(w http.ResponseWriter, r *http.Request) {
	policy := h.loadAIGovernancePolicy(r.Context())
	response.Success(w, http.StatusOK, "AI governance policy", policy)
}

func (h *Handler) UpdateAIGovernancePolicy(w http.ResponseWriter, r *http.Request) {
	var req struct {
		DailyBudget        *int            `json:"daily_budget"`
		ContentFilterMode  *string         `json:"content_filter_mode"`
		HumanOverrideAlert *bool           `json:"human_override_alert"`
		FeatureFlags       map[string]bool `json:"feature_flags"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	current := h.loadAIGovernancePolicy(r.Context())
	cfg := aicore.GovernanceConfig{
		DailyBudget:        current.DailyBudget,
		ContentFilterMode:  current.ContentFilterMode,
		HumanOverrideAlert: current.HumanOverrideAlert,
		FeatureFlags:       make(map[string]bool, len(current.FeatureFlags)),
	}
	for k, v := range current.FeatureFlags {
		cfg.FeatureFlags[k] = v
	}

	if req.DailyBudget != nil {
		if *req.DailyBudget < 10 || *req.DailyBudget > 1000000 {
			response.Error(w, http.StatusBadRequest, "daily_budget must be between 10 and 1000000")
			return
		}
		cfg.DailyBudget = *req.DailyBudget
	}
	if req.ContentFilterMode != nil {
		mode := strings.ToLower(strings.TrimSpace(*req.ContentFilterMode))
		if mode != "strict" && mode != "balanced" && mode != "relaxed" {
			response.Error(w, http.StatusBadRequest, "content_filter_mode must be one of: strict, balanced, relaxed")
			return
		}
		cfg.ContentFilterMode = mode
	}
	if req.HumanOverrideAlert != nil {
		cfg.HumanOverrideAlert = *req.HumanOverrideAlert
	}
	if req.FeatureFlags != nil {
		for k, v := range req.FeatureFlags {
			key := strings.TrimSpace(k)
			if key != "" {
				cfg.FeatureFlags[key] = v
			}
		}
	}

	uid := middleware.GetUserID(r)
	var saved *aimod.GovernancePolicy
	if h.ai != nil {
		var err error
		saved, err = h.ai.SaveGovernancePolicy(r.Context(), cfg, uid)
		if err != nil {
			response.Error(w, http.StatusInternalServerError, "Failed to persist AI governance policy: "+err.Error())
			return
		}
	} else {
		now := time.Now().UTC()
		flagsJSON, _ := json.Marshal(cfg.FeatureFlags)
		var updatedByPtr *uuid.UUID
		if uid != uuid.Nil {
			u := uid
			updatedByPtr = &u
		}
		if err := h.db.WithContext(r.Context()).Exec(`
			INSERT INTO ai_governance_policies (
				id, daily_budget, content_filter_mode, human_override_alert,
				feature_flags, updated_by, updated_at
			) VALUES (1, ?, ?, ?, ?::jsonb, ?, ?)
			ON CONFLICT (id) DO UPDATE SET
				daily_budget = EXCLUDED.daily_budget,
				content_filter_mode = EXCLUDED.content_filter_mode,
				human_override_alert = EXCLUDED.human_override_alert,
				feature_flags = EXCLUDED.feature_flags,
				updated_by = EXCLUDED.updated_by,
				updated_at = EXCLUDED.updated_at`,
			cfg.DailyBudget, cfg.ContentFilterMode, cfg.HumanOverrideAlert, string(flagsJSON), updatedByPtr, now,
		).Error; err != nil {
			response.Error(w, http.StatusInternalServerError, "Failed to persist AI governance policy: "+err.Error())
			return
		}
		saved = &aimod.GovernancePolicy{
			DailyBudget:        cfg.DailyBudget,
			ContentFilterMode:  cfg.ContentFilterMode,
			HumanOverrideAlert: cfg.HumanOverrideAlert,
			FeatureFlags:       cfg.FeatureFlags,
			UpdatedBy:          updatedByPtr,
			UpdatedAt:          now,
		}
	}

	h.writeAudit(r, "admin.ai_governance.update_policy", "ai_governance_policy", "1", saved)
	response.Success(w, http.StatusOK, "AI governance policy updated", saved)
}

func (h *Handler) writeAudit(r *http.Request, action, resourceType, resourceID string, payload interface{}) {
	uid := middleware.GetUserID(r)
	var userPtr *uuid.UUID
	if uid != uuid.Nil {
		userPtr = &uid
	}
	b, _ := json.Marshal(payload)
	_ = h.db.WithContext(r.Context()).Exec(
		`INSERT INTO audit_logs (id, user_id, action, resource_type, resource_id, new_value, ip_address, user_agent, created_at)
		 VALUES (gen_random_uuid(), ?, ?, ?, NULL, ?::jsonb, NULL, ?, now())`,
		userPtr, action, resourceType, string(b), r.UserAgent(),
	)
}

// ── Phase 4: Admin Dispatch Control Center ──────────────────────────

func isValidBangladeshCoord(lat, lng float64) bool {
	return lat >= 20.5 && lat <= 26.7 && lng >= 88.0 && lng <= 92.8
}

func (h *Handler) syncDriverBusyStatus(ctx context.Context, driverID uuid.UUID) {
	if driverID == uuid.Nil {
		return
	}
	var activeCount int
	_ = h.db.WithContext(ctx).Raw(`
		SELECT (
			(SELECT COUNT(*) FROM orders WHERE driver_id = ? AND status NOT IN ('delivered','cancelled','refunded')) +
			(SELECT COUNT(*) FROM ride_trips WHERE driver_id = ? AND status NOT IN ('completed','cancelled')) +
			(SELECT COUNT(*) FROM parcel_orders WHERE driver_id = ? AND status NOT IN ('delivered','cancelled'))
		)::int
	`, driverID, driverID, driverID).Scan(&activeCount)

	targetStatus := "online"
	if activeCount > 0 {
		targetStatus = "busy"
	}
	_ = h.db.WithContext(ctx).Exec(
		`UPDATE drivers SET status = ?, updated_at = now() WHERE id = ? AND status IN ('online','busy')`,
		targetStatus, driverID,
	)
}

func (h *Handler) sendDispatchNotification(ctx context.Context, userID uuid.UUID, notifType, title, body string, data map[string]interface{}) {
	if userID == uuid.Nil {
		return
	}
	dataJSON := "{}"
	if data != nil {
		if b, err := json.Marshal(data); err == nil {
			dataJSON = string(b)
		}
	}
	notifID := uuid.New()
	_ = h.db.WithContext(ctx).Exec(`
		INSERT INTO notifications (id, user_id, type, title, body, data, channel, is_read, sent_at, created_at)
		VALUES (?, ?, ?, ?, ?, ?::jsonb, 'in_app', false, now(), now())
	`, notifID, userID, notifType, title, body, dataJSON)

	if h.rdb != nil {
		_ = h.rdb.Del(ctx, fmt.Sprintf("notif:unread:%s", userID.String()))
	}

	if h.notifHub != nil {
		h.notifHub.SendNotifMessage(userID, notification.NotifWSMessage{
			Type:      "notification",
			ID:        notifID.String(),
			NotifType: notifType,
			Title:     title,
			Body:      body,
			Data:      json.RawMessage(dataJSON),
			Timestamp: time.Now().UTC().Unix(),
		})
	}
}

type dispatchDriverInfo struct {
	ID            uuid.UUID `gorm:"column:id" json:"id"`
	UserID        uuid.UUID `gorm:"column:user_id" json:"user_id"`
	Status        string    `gorm:"column:status" json:"status"`
	FullName      string    `gorm:"column:full_name" json:"full_name"`
	Phone         string    `gorm:"column:phone" json:"phone"`
	VehicleType   string    `gorm:"column:vehicle_type" json:"vehicle_type"`
	VehicleNumber string    `gorm:"column:vehicle_number" json:"vehicle_number"`
	RatingAvg     float64   `gorm:"column:rating_avg" json:"rating_avg"`
}

func (h *Handler) performDispatchAssign(r *http.Request, eType string, entityID uuid.UUID, drv dispatchDriverInfo, auditAction string) (int, string, bool) {
	ctx := r.Context()
	wasOffline := drv.Status == "offline"

	var prevDriverID *uuid.UUID
	var customerUserID uuid.UUID
	var entityLabel string

	switch eType {
	case "order":
		var prev struct {
			DriverID    *uuid.UUID `gorm:"column:driver_id"`
			UserID      uuid.UUID  `gorm:"column:user_id"`
			OrderNumber string     `gorm:"column:order_number"`
		}
		_ = h.db.WithContext(ctx).Table("orders").Select("driver_id, user_id, order_number").Where("id = ?", entityID).Take(&prev)
		prevDriverID = prev.DriverID
		customerUserID = prev.UserID
		entityLabel = prev.OrderNumber

		res := h.db.WithContext(ctx).Exec(`
			UPDATE orders
			SET driver_id = ?,
			    status = CASE WHEN status = 'pending' THEN 'confirmed' ELSE status END,
			    updated_at = now()
			WHERE id = ? AND status NOT IN ('delivered','cancelled','refunded')
		`, drv.ID, entityID)
		if res.Error != nil {
			return http.StatusInternalServerError, res.Error.Error(), wasOffline
		}
		if res.RowsAffected == 0 {
			return http.StatusBadRequest, "অর্ডারটি পাওয়া যায়নি বা ইতিমধ্যে সম্পন্ন/বাতিল/রিফান্ড হয়েছে", wasOffline
		}

		if prevDriverID != nil && *prevDriverID != drv.ID {
			h.syncDriverBusyStatus(ctx, *prevDriverID)
		}
		if wasOffline {
			_ = h.db.WithContext(ctx).Exec(`UPDATE drivers SET status = 'busy', updated_at = now() WHERE id = ?`, drv.ID)
		} else {
			h.syncDriverBusyStatus(ctx, drv.ID)
		}

		refLabel := entityLabel
		if refLabel == "" {
			refLabel = entityID.String()[:8]
		}
		h.sendDispatchNotification(ctx, drv.UserID, "order_assigned",
			"নতুন ডেলিভারি অ্যাসাইন হয়েছে",
			fmt.Sprintf("অ্যাডমিন ডিসপ্যাচ আপনাকে অর্ডার #%s অ্যাসাইন করেছে।", refLabel),
			map[string]interface{}{"entity_type": "order", "entity_id": entityID.String(), "order_number": entityLabel},
		)
		h.sendDispatchNotification(ctx, customerUserID, "order_update",
			"রাইডার অ্যাসাইন হয়েছে",
			fmt.Sprintf("আপনার অর্ডার #%s-এর জন্য রাইডার %s অ্যাসাইন হয়েছেন।", refLabel, drv.FullName),
			map[string]interface{}{"entity_type": "order", "entity_id": entityID.String(), "driver_name": drv.FullName, "driver_phone": drv.Phone},
		)

	case "ride":
		var prev struct {
			DriverID      *uuid.UUID `gorm:"column:driver_id"`
			RiderID       uuid.UUID  `gorm:"column:rider_id"`
			PickupAddress string     `gorm:"column:pickup_address"`
		}
		_ = h.db.WithContext(ctx).Table("ride_trips").Select("driver_id, rider_id, COALESCE(pickup_address, '') AS pickup_address").Where("id = ?", entityID).Take(&prev)
		prevDriverID = prev.DriverID
		customerUserID = prev.RiderID
		entityLabel = prev.PickupAddress

		res := h.db.WithContext(ctx).Exec(`
			UPDATE ride_trips
			SET driver_id = ?,
			    status = CASE WHEN status = 'requested' THEN 'accepted' ELSE status END,
			    accepted_at = COALESCE(accepted_at, now())
			WHERE id = ? AND status NOT IN ('completed','cancelled')
		`, drv.ID, entityID)
		if res.Error != nil {
			return http.StatusInternalServerError, res.Error.Error(), wasOffline
		}
		if res.RowsAffected == 0 {
			return http.StatusBadRequest, "রাইডটি পাওয়া যায়নি বা ইতিমধ্যে সম্পন্ন/বাতিল হয়েছে", wasOffline
		}

		if prevDriverID != nil && *prevDriverID != drv.ID {
			h.syncDriverBusyStatus(ctx, *prevDriverID)
		}
		if wasOffline {
			_ = h.db.WithContext(ctx).Exec(`UPDATE drivers SET status = 'busy', updated_at = now() WHERE id = ?`, drv.ID)
		} else {
			h.syncDriverBusyStatus(ctx, drv.ID)
		}

		h.sendDispatchNotification(ctx, drv.UserID, "ride_assigned",
			"নতুন রাইড অ্যাসাইন হয়েছে",
			fmt.Sprintf("অ্যাডমিন ডিসপ্যাচ আপনাকে একটি রাইড অ্যাসাইন করেছে (%s)।", entityLabel),
			map[string]interface{}{"entity_type": "ride", "entity_id": entityID.String(), "pickup_address": entityLabel},
		)
		h.sendDispatchNotification(ctx, customerUserID, "ride_update",
			"রাইডার নিশ্চিত হয়েছে",
			fmt.Sprintf("আপনার রাইডের জন্য %s অ্যাসাইন হয়েছেন।", drv.FullName),
			map[string]interface{}{"entity_type": "ride", "entity_id": entityID.String(), "driver_name": drv.FullName, "driver_phone": drv.Phone},
		)

	case "parcel":
		var prev struct {
			DriverID     *uuid.UUID `gorm:"column:driver_id"`
			UserID       uuid.UUID  `gorm:"column:user_id"`
			TrackingCode string     `gorm:"column:tracking_code"`
		}
		_ = h.db.WithContext(ctx).Table("parcel_orders").Select("driver_id, user_id, tracking_code").Where("id = ?", entityID).Take(&prev)
		prevDriverID = prev.DriverID
		customerUserID = prev.UserID
		entityLabel = prev.TrackingCode

		res := h.db.WithContext(ctx).Exec(`
			UPDATE parcel_orders
			SET driver_id = ?,
			    status = CASE WHEN status = 'placed' THEN 'rider_assigned' ELSE status END,
			    accepted_at = COALESCE(accepted_at, now()),
			    updated_at = now()
			WHERE id = ? AND status NOT IN ('delivered','cancelled')
		`, drv.ID, entityID)
		if res.Error != nil {
			return http.StatusInternalServerError, res.Error.Error(), wasOffline
		}
		if res.RowsAffected == 0 {
			return http.StatusBadRequest, "পার্সেলটি পাওয়া যায়নি বা ইতিমধ্যে সম্পন্ন/বাতিল হয়েছে", wasOffline
		}

		if prevDriverID != nil && *prevDriverID != drv.ID {
			h.syncDriverBusyStatus(ctx, *prevDriverID)
		}
		if wasOffline {
			_ = h.db.WithContext(ctx).Exec(`UPDATE drivers SET status = 'busy', updated_at = now() WHERE id = ?`, drv.ID)
		} else {
			h.syncDriverBusyStatus(ctx, drv.ID)
		}

		refLabel := entityLabel
		if refLabel == "" {
			refLabel = entityID.String()[:8]
		}
		h.sendDispatchNotification(ctx, drv.UserID, "parcel_assigned",
			"নতুন পার্সেল অ্যাসাইন হয়েছে",
			fmt.Sprintf("অ্যাডমিন ডিসপ্যাচ আপনাকে পার্সেল %s অ্যাসাইন করেছে।", refLabel),
			map[string]interface{}{"entity_type": "parcel", "entity_id": entityID.String(), "tracking_code": entityLabel},
		)
		h.sendDispatchNotification(ctx, customerUserID, "parcel_update",
			"পার্সেল রাইডার অ্যাসাইন হয়েছে",
			fmt.Sprintf("আপনার পার্সেল %s-এর জন্য রাইডার %s অ্যাসাইন হয়েছেন।", refLabel, drv.FullName),
			map[string]interface{}{"entity_type": "parcel", "entity_id": entityID.String(), "driver_name": drv.FullName, "driver_phone": drv.Phone},
		)

	default:
		return http.StatusBadRequest, "entity_type must be order, ride, or parcel", wasOffline
	}

	h.writeAudit(r, auditAction, eType, entityID.String(), map[string]interface{}{
		"entity_type":        eType,
		"entity_id":          entityID,
		"driver_id":          drv.ID,
		"driver_name":        drv.FullName,
		"previous_driver_id": prevDriverID,
		"brought_online":     wasOffline,
	})

	return http.StatusOK, "", wasOffline
}

func (h *Handler) GetAdminDispatchOverview(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var drivers []map[string]interface{}
	_ = h.db.WithContext(ctx).Raw(`
		SELECT
			d.id, d.user_id, d.status, d.is_verified,
			COALESCE(d.vehicle_type, 'bike') AS vehicle_type,
			COALESCE(d.vehicle_number, '') AS vehicle_number,
			COALESCE(d.rating_avg, 5.0) AS rating_avg,
			COALESCE(d.total_deliveries, 0) AS total_deliveries,
			COALESCE(u.full_name, 'KAZI Rider') AS full_name,
			COALESCE(u.phone, '') AS phone,
			CASE WHEN d.current_location IS NOT NULL THEN ST_Y(d.current_location::geometry) ELSE NULL END AS lat,
			CASE WHEN d.current_location IS NOT NULL THEN ST_X(d.current_location::geometry) ELSE NULL END AS lng,
			COALESCE(ao.cnt, 0) AS active_orders,
			COALESCE(ar.cnt, 0) AS active_rides,
			COALESCE(ap.cnt, 0) AS active_parcels,
			(COALESCE(ao.cnt, 0) + COALESCE(ar.cnt, 0) + COALESCE(ap.cnt, 0)) AS active_total
		FROM drivers d
		LEFT JOIN users u ON u.id = d.user_id
		LEFT JOIN (
			SELECT driver_id, COUNT(*)::int AS cnt
			FROM orders
			WHERE driver_id IS NOT NULL AND status NOT IN ('delivered','cancelled','refunded')
			GROUP BY driver_id
		) ao ON ao.driver_id = d.id
		LEFT JOIN (
			SELECT driver_id, COUNT(*)::int AS cnt
			FROM ride_trips
			WHERE driver_id IS NOT NULL AND status NOT IN ('completed','cancelled')
			GROUP BY driver_id
		) ar ON ar.driver_id = d.id
		LEFT JOIN (
			SELECT driver_id, COUNT(*)::int AS cnt
			FROM parcel_orders
			WHERE driver_id IS NOT NULL AND status NOT IN ('delivered','cancelled')
			GROUP BY driver_id
		) ap ON ap.driver_id = d.id
		WHERE d.deleted_at IS NULL
		ORDER BY CASE d.status WHEN 'online' THEN 1 WHEN 'busy' THEN 2 ELSE 3 END, d.rating_avg DESC
		LIMIT 100
	`).Scan(&drivers)
	if drivers == nil {
		drivers = []map[string]interface{}{}
	}

	var orders []map[string]interface{}
	_ = h.db.WithContext(ctx).Raw(`
		SELECT
			o.id, o.order_number, o.status, o.driver_id, o.total_amount, o.payment_method,
			COALESCE(o.delivery_address, '') AS delivery_address,
			CASE WHEN o.delivery_location IS NOT NULL THEN ST_Y(o.delivery_location::geometry) ELSE NULL END AS delivery_lat,
			CASE WHEN o.delivery_location IS NOT NULL THEN ST_X(o.delivery_location::geometry) ELSE NULL END AS delivery_lng,
			CASE WHEN m.location IS NOT NULL THEN ST_Y(m.location::geometry) ELSE NULL END AS merchant_lat,
			CASE WHEN m.location IS NOT NULL THEN ST_X(m.location::geometry) ELSE NULL END AS merchant_lng,
			COALESCE(o.metadata->>'handover_pin', '') AS handover_pin,
			COALESCE(o.metadata->>'delivery_otp', '') AS delivery_otp,
			o.created_at,
			COALESCE(cu.full_name, 'Customer') AS customer_name,
			COALESCE(cu.phone, '') AS customer_phone,
			COALESCE(m.business_name, 'Store') AS merchant_name,
			COALESCE(du.full_name, '') AS driver_name,
			COALESCE(du.phone, '') AS driver_phone
		FROM orders o
		LEFT JOIN users cu ON cu.id = o.user_id
		LEFT JOIN merchants m ON m.id = o.merchant_id
		LEFT JOIN drivers d ON d.id = o.driver_id
		LEFT JOIN users du ON du.id = d.user_id
		ORDER BY o.created_at DESC
		LIMIT 50
	`).Scan(&orders)
	if orders == nil {
		orders = []map[string]interface{}{}
	}

	var rides []map[string]interface{}
	_ = h.db.WithContext(ctx).Raw(`
		SELECT
			rt.id, rt.rider_id, rt.driver_id, rt.vehicle_type, rt.status,
			rt.total_fare, rt.payment_method,
			COALESCE(rt.pickup_address, '') AS pickup_address,
			COALESCE(rt.dropoff_address, '') AS dropoff_address,
			ST_Y(rt.pickup_location::geometry) AS pickup_lat,
			ST_X(rt.pickup_location::geometry) AS pickup_lng,
			ST_Y(rt.dropoff_location::geometry) AS dropoff_lat,
			ST_X(rt.dropoff_location::geometry) AS dropoff_lng,
			COALESCE(rt.distance_meters, 0) AS distance_meters,
			COALESCE(rt.metadata->>'start_pin', '') AS start_pin,
			rt.created_at,
			CASE
				WHEN rt.metadata->>'booked_by_admin' = 'true'
				 AND NULLIF(rt.metadata->>'customer_phone', '') IS NOT NULL
				 AND COALESCE(ru.phone, '') <> rt.metadata->>'customer_phone'
				THEN 'ফোন বুকিং (' || (rt.metadata->>'customer_phone') || ')'
				ELSE COALESCE(ru.full_name, 'Passenger')
			END AS passenger_name,
			COALESCE(NULLIF(rt.metadata->>'customer_phone', ''), ru.phone, '') AS passenger_phone,
			COALESCE(du.full_name, '') AS driver_name,
			COALESCE(du.phone, '') AS driver_phone,
			COALESCE(d.vehicle_number, '') AS driver_vehicle_number
		FROM ride_trips rt
		LEFT JOIN users ru ON ru.id = rt.rider_id
		LEFT JOIN drivers d ON d.id = rt.driver_id
		LEFT JOIN users du ON du.id = d.user_id
		ORDER BY rt.created_at DESC
		LIMIT 50
	`).Scan(&rides)
	if rides == nil {
		rides = []map[string]interface{}{}
	}

	var parcels []map[string]interface{}
	_ = h.db.WithContext(ctx).Raw(parcelSelectWithDriverSQL + ` ORDER BY p.created_at DESC LIMIT 50`).Scan(&parcels)
	if parcels == nil {
		parcels = []map[string]interface{}{}
	}

	var driverStats struct {
		OnlineDrivers  int `gorm:"column:online_drivers"`
		BusyDrivers    int `gorm:"column:busy_drivers"`
		OfflineDrivers int `gorm:"column:offline_drivers"`
		TotalDrivers   int `gorm:"column:total_drivers"`
	}
	_ = h.db.WithContext(ctx).Raw(`
		SELECT
			COUNT(*) FILTER (WHERE status = 'online')::int AS online_drivers,
			COUNT(*) FILTER (WHERE status = 'busy')::int AS busy_drivers,
			COUNT(*) FILTER (WHERE status = 'offline')::int AS offline_drivers,
			COUNT(*)::int AS total_drivers
		FROM drivers
		WHERE deleted_at IS NULL
	`).Scan(&driverStats)

	var unassignedOrders, unassignedRides, unassignedParcels int
	_ = h.db.WithContext(ctx).Raw(`SELECT COUNT(*)::int FROM orders WHERE driver_id IS NULL AND status NOT IN ('delivered','cancelled','refunded')`).Scan(&unassignedOrders)
	_ = h.db.WithContext(ctx).Raw(`SELECT COUNT(*)::int FROM ride_trips WHERE driver_id IS NULL AND status = 'requested'`).Scan(&unassignedRides)
	_ = h.db.WithContext(ctx).Raw(`SELECT COUNT(*)::int FROM parcel_orders WHERE driver_id IS NULL AND status = 'placed'`).Scan(&unassignedParcels)

	response.Success(w, http.StatusOK, "Admin dispatch overview", map[string]interface{}{
		"stats": map[string]int{
			"online_drivers":     driverStats.OnlineDrivers,
			"busy_drivers":       driverStats.BusyDrivers,
			"offline_drivers":    driverStats.OfflineDrivers,
			"total_drivers":      driverStats.TotalDrivers,
			"unassigned_orders":  unassignedOrders,
			"unassigned_rides":   unassignedRides,
			"unassigned_parcels": unassignedParcels,
		},
		"drivers": drivers,
		"orders":  orders,
		"rides":   rides,
		"parcels": parcels,
	})
}

func (h *Handler) AdminAssignRider(w http.ResponseWriter, r *http.Request) {
	var req struct {
		EntityType string `json:"entity_type"` // order | ride | parcel
		EntityID   string `json:"entity_id"`
		DriverID   string `json:"driver_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "অবৈধ রিকোয়েস্ট")
		return
	}
	entityID, err1 := uuid.Parse(req.EntityID)
	driverID, err2 := uuid.Parse(req.DriverID)
	if err1 != nil || err2 != nil {
		response.Error(w, http.StatusBadRequest, "সঠিক Entity ID এবং Driver ID নির্বাচন করুন")
		return
	}

	var drv dispatchDriverInfo
	if err := h.db.WithContext(r.Context()).Raw(`
		SELECT d.id, d.user_id, d.status,
		       COALESCE(u.full_name, 'KAZI Rider') AS full_name,
		       COALESCE(u.phone, '') AS phone,
		       COALESCE(d.vehicle_type, 'bike') AS vehicle_type,
		       COALESCE(d.vehicle_number, '') AS vehicle_number,
		       COALESCE(d.rating_avg, 5.0) AS rating_avg
		FROM drivers d LEFT JOIN users u ON u.id = d.user_id
		WHERE d.id = ? AND d.deleted_at IS NULL LIMIT 1
	`, driverID).Scan(&drv).Error; err != nil || drv.ID == uuid.Nil {
		response.Error(w, http.StatusNotFound, "নির্বাচিত রাইডার খুঁজে পাওয়া যায়নি")
		return
	}
	if drv.Status == "suspended" {
		response.Error(w, http.StatusBadRequest, "এই রাইডার সাসপেন্ড করা আছে")
		return
	}

	eType := strings.ToLower(strings.TrimSpace(req.EntityType))
	code, errMsg, wasOffline := h.performDispatchAssign(r, eType, entityID, drv, "admin.dispatch.assign_rider")
	if code != http.StatusOK {
		response.Error(w, code, errMsg)
		return
	}

	drv.Status = "busy"
	msg := fmt.Sprintf("রাইডার %s সফলভাবে অ্যাসাইন হয়েছেন!", drv.FullName)
	if wasOffline {
		msg = fmt.Sprintf("রাইডার %s সফলভাবে অ্যাসাইন হয়েছেন! (অফলাইন থেকে অ্যাক্টিভ করা হয়েছে)", drv.FullName)
	}

	response.Success(w, http.StatusOK, msg, map[string]interface{}{
		"entity_type":    eType,
		"entity_id":      entityID,
		"driver":         drv,
		"brought_online": wasOffline,
	})
}

func (h *Handler) AdminAutoAssignRider(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req struct {
		EntityType string `json:"entity_type"` // order | ride | parcel
		EntityID   string `json:"entity_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "অবৈধ রিকোয়েস্ট")
		return
	}
	entityID, err := uuid.Parse(req.EntityID)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "সঠিক Entity ID দিন")
		return
	}

	eType := strings.ToLower(strings.TrimSpace(req.EntityType))
	if eType != "order" && eType != "ride" && eType != "parcel" {
		response.Error(w, http.StatusBadRequest, "entity_type must be order, ride, or parcel")
		return
	}

	preferCar := false
	if eType == "ride" {
		var rideInfo struct {
			VehicleType string `gorm:"column:vehicle_type"`
			Status      string `gorm:"column:status"`
		}
		if err := h.db.WithContext(ctx).Table("ride_trips").Select("vehicle_type, status").Where("id = ?", entityID).Take(&rideInfo).Error; err != nil {
			response.Error(w, http.StatusNotFound, "রাইডটি খুঁজে পাওয়া যায়নি")
			return
		}
		vt := strings.ToLower(strings.TrimSpace(rideInfo.VehicleType))
		if vt == "car" || vt == "premium" {
			preferCar = true
		}
	}

	vehicleRankSQL := `CASE WHEN LOWER(COALESCE(d.vehicle_type, '')) IN ('motorcycle','ev_bike','bicycle','bike') THEN 0 ELSE 1 END`
	if preferCar {
		vehicleRankSQL = `CASE WHEN LOWER(COALESCE(d.vehicle_type, '')) IN ('car','ev_car') THEN 0 ELSE 1 END`
	}

	var drv dispatchDriverInfo
	query := fmt.Sprintf(`
		SELECT d.id, d.user_id, d.status,
		       COALESCE(u.full_name, 'KAZI Rider') AS full_name,
		       COALESCE(u.phone, '') AS phone,
		       COALESCE(d.vehicle_type, 'bike') AS vehicle_type,
		       COALESCE(d.vehicle_number, '') AS vehicle_number,
		       COALESCE(d.rating_avg, 5.0) AS rating_avg
		FROM drivers d
		LEFT JOIN users u ON u.id = d.user_id
		LEFT JOIN (
			SELECT driver_id, COUNT(*)::int AS cnt FROM orders
			WHERE driver_id IS NOT NULL AND status NOT IN ('delivered','cancelled','refunded')
			GROUP BY driver_id
		) ao ON ao.driver_id = d.id
		LEFT JOIN (
			SELECT driver_id, COUNT(*)::int AS cnt FROM ride_trips
			WHERE driver_id IS NOT NULL AND status NOT IN ('completed','cancelled')
			GROUP BY driver_id
		) ar ON ar.driver_id = d.id
		LEFT JOIN (
			SELECT driver_id, COUNT(*)::int AS cnt FROM parcel_orders
			WHERE driver_id IS NOT NULL AND status NOT IN ('delivered','cancelled')
			GROUP BY driver_id
		) ap ON ap.driver_id = d.id
		WHERE d.deleted_at IS NULL
		  AND d.is_verified = true
		  AND d.status IN ('online','busy')
		ORDER BY
			CASE d.status WHEN 'online' THEN 1 ELSE 2 END ASC,
			%s ASC,
			(COALESCE(ao.cnt, 0) + COALESCE(ar.cnt, 0) + COALESCE(ap.cnt, 0)) ASC,
			COALESCE(d.rating_avg, 0) DESC
		LIMIT 1
	`, vehicleRankSQL)

	if err := h.db.WithContext(ctx).Raw(query).Scan(&drv).Error; err != nil || drv.ID == uuid.Nil {
		response.Error(w, http.StatusBadRequest, "কোনো অনলাইন/ফ্রি রাইডার পাওয়া যায়নি")
		return
	}

	code, errMsg, _ := h.performDispatchAssign(r, eType, entityID, drv, "admin.dispatch.auto_assign")
	if code != http.StatusOK {
		response.Error(w, code, errMsg)
		return
	}

	drv.Status = "busy"
	response.Success(w, http.StatusOK, fmt.Sprintf("রাইডার %s অটো-অ্যাসাইন হয়েছেন!", drv.FullName), map[string]interface{}{
		"entity_type": eType,
		"entity_id":   entityID,
		"driver":      drv,
	})
}

func (h *Handler) AdminUnassignRider(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req struct {
		EntityType string `json:"entity_type"` // order | ride | parcel
		EntityID   string `json:"entity_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "অবৈধ রিকোয়েস্ট")
		return
	}
	entityID, err := uuid.Parse(req.EntityID)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "সঠিক Entity ID দিন")
		return
	}

	eType := strings.ToLower(strings.TrimSpace(req.EntityType))
	var prevDriverID *uuid.UUID

	switch eType {
	case "order":
		var prev struct {
			DriverID *uuid.UUID `gorm:"column:driver_id"`
		}
		_ = h.db.WithContext(ctx).Table("orders").Select("driver_id").Where("id = ?", entityID).Take(&prev)
		prevDriverID = prev.DriverID

		res := h.db.WithContext(ctx).Exec(`
			UPDATE orders
			SET driver_id = NULL,
			    status = CASE WHEN status IN ('picked_up','on_the_way') THEN 'ready' ELSE status END,
			    updated_at = now()
			WHERE id = ? AND status NOT IN ('delivered','cancelled','refunded')
		`, entityID)
		if res.Error != nil {
			response.Error(w, http.StatusInternalServerError, res.Error.Error())
			return
		}
		if res.RowsAffected == 0 {
			response.Error(w, http.StatusBadRequest, "অর্ডারটি পাওয়া যায়নি বা ইতিমধ্যে সম্পন্ন/বাতিল/রিফান্ড হয়েছে")
			return
		}

	case "ride":
		var prev struct {
			DriverID *uuid.UUID `gorm:"column:driver_id"`
		}
		_ = h.db.WithContext(ctx).Table("ride_trips").Select("driver_id").Where("id = ?", entityID).Take(&prev)
		prevDriverID = prev.DriverID

		res := h.db.WithContext(ctx).Exec(`
			UPDATE ride_trips
			SET driver_id = NULL,
			    status = 'requested',
			    accepted_at = NULL
			WHERE id = ? AND status NOT IN ('completed','cancelled')
		`, entityID)
		if res.Error != nil {
			response.Error(w, http.StatusInternalServerError, res.Error.Error())
			return
		}
		if res.RowsAffected == 0 {
			response.Error(w, http.StatusBadRequest, "রাইডটি পাওয়া যায়নি বা ইতিমধ্যে সম্পন্ন/বাতিল হয়েছে")
			return
		}

	case "parcel":
		var prev struct {
			DriverID *uuid.UUID `gorm:"column:driver_id"`
		}
		_ = h.db.WithContext(ctx).Table("parcel_orders").Select("driver_id").Where("id = ?", entityID).Take(&prev)
		prevDriverID = prev.DriverID

		res := h.db.WithContext(ctx).Exec(`
			UPDATE parcel_orders
			SET driver_id = NULL,
			    status = 'placed',
			    accepted_at = NULL,
			    updated_at = now()
			WHERE id = ? AND status NOT IN ('delivered','cancelled')
		`, entityID)
		if res.Error != nil {
			response.Error(w, http.StatusInternalServerError, res.Error.Error())
			return
		}
		if res.RowsAffected == 0 {
			response.Error(w, http.StatusBadRequest, "পার্সেলটি পাওয়া যায়নি বা ইতিমধ্যে সম্পন্ন/বাতিল হয়েছে")
			return
		}

	default:
		response.Error(w, http.StatusBadRequest, "entity_type must be order, ride, or parcel")
		return
	}

	if prevDriverID != nil {
		h.syncDriverBusyStatus(ctx, *prevDriverID)
	}

	h.writeAudit(r, "admin.dispatch.unassign_rider", eType, entityID.String(), map[string]interface{}{
		"entity_type":        eType,
		"entity_id":          entityID,
		"previous_driver_id": prevDriverID,
	})

	response.Success(w, http.StatusOK, "রাইডার আন-অ্যাসাইন করা হয়েছে", map[string]interface{}{
		"entity_type":        eType,
		"entity_id":          entityID,
		"previous_driver_id": prevDriverID,
	})
}

func (h *Handler) AdminUpdateDispatchStatus(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req struct {
		EntityType   string `json:"entity_type"` // order | ride | parcel
		EntityID     string `json:"entity_id"`
		Status       string `json:"status"`
		CancelReason string `json:"cancel_reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "অবৈধ রিকোয়েস্ট")
		return
	}
	entityID, err := uuid.Parse(req.EntityID)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "সঠিক Entity ID দিন")
		return
	}

	eType := strings.ToLower(strings.TrimSpace(req.EntityType))
	targetStatus := strings.ToLower(strings.TrimSpace(req.Status))
	cancelReason := strings.TrimSpace(req.CancelReason)

	var assignedDriverID *uuid.UUID
	var customerUserID uuid.UUID
	var notifType, notifTitle, notifBody string

	switch eType {
	case "order":
		allowed := map[string]bool{
			"confirmed": true, "preparing": true, "ready": true,
			"picked_up": true, "on_the_way": true, "delivered": true, "cancelled": true,
		}
		if !allowed[targetStatus] {
			response.Error(w, http.StatusBadRequest, "অর্ডারের জন্য অবৈধ স্ট্যাটাস")
			return
		}
		var cur struct {
			DriverID    *uuid.UUID `gorm:"column:driver_id"`
			UserID      uuid.UUID  `gorm:"column:user_id"`
			OrderNumber string     `gorm:"column:order_number"`
		}
		_ = h.db.WithContext(ctx).Table("orders").Select("driver_id, user_id, order_number").Where("id = ?", entityID).Take(&cur)
		assignedDriverID = cur.DriverID
		customerUserID = cur.UserID

		var res *gorm.DB
		switch targetStatus {
		case "confirmed":
			res = h.db.WithContext(ctx).Exec(`UPDATE orders SET status = 'confirmed', confirmed_at = COALESCE(confirmed_at, now()), updated_at = now() WHERE id = ?`, entityID)
		case "preparing":
			res = h.db.WithContext(ctx).Exec(`UPDATE orders SET status = 'preparing', preparing_at = COALESCE(preparing_at, now()), updated_at = now() WHERE id = ?`, entityID)
		case "ready":
			res = h.db.WithContext(ctx).Exec(`UPDATE orders SET status = 'ready', ready_at = COALESCE(ready_at, now()), updated_at = now() WHERE id = ?`, entityID)
		case "picked_up":
			res = h.db.WithContext(ctx).Exec(`UPDATE orders SET status = 'picked_up', picked_up_at = COALESCE(picked_up_at, now()), updated_at = now() WHERE id = ?`, entityID)
		case "on_the_way":
			res = h.db.WithContext(ctx).Exec(`UPDATE orders SET status = 'on_the_way', picked_up_at = COALESCE(picked_up_at, now()), updated_at = now() WHERE id = ?`, entityID)
		case "delivered":
			res = h.db.WithContext(ctx).Exec(`UPDATE orders SET status = 'delivered', delivered_at = now(), updated_at = now() WHERE id = ?`, entityID)
		case "cancelled":
			res = h.db.WithContext(ctx).Exec(`UPDATE orders SET status = 'cancelled', cancelled_at = now(), cancel_reason = NULLIF(?, ''), cancelled_by = 'admin', updated_at = now() WHERE id = ?`, cancelReason, entityID)
		}
		if res.Error != nil {
			response.Error(w, http.StatusInternalServerError, res.Error.Error())
			return
		}
		if res.RowsAffected == 0 {
			response.Error(w, http.StatusNotFound, "অর্ডারটি খুঁজে পাওয়া যায়নি")
			return
		}
		if targetStatus == "delivered" {
			_ = h.db.WithContext(ctx).Exec(`
				INSERT INTO merchant_commission_ledger (id, merchant_id, order_id, order_total, commission_rate, commission_amt, tax_on_commission, net_to_merchant, created_at)
				SELECT gen_random_uuid(), o.merchant_id, o.id, o.total_amount,
				       COALESCE(m.commission_rate, 15.00),
				       ROUND(o.total_amount * COALESCE(m.commission_rate, 15.00) / 100.0)::bigint,
				       0,
				       o.total_amount - ROUND(o.total_amount * COALESCE(m.commission_rate, 15.00) / 100.0)::bigint,
				       now()
				FROM orders o JOIN merchants m ON m.id = o.merchant_id
				WHERE o.id = ?
				ON CONFLICT (order_id) DO NOTHING`, entityID).Error
		}
		ref := cur.OrderNumber
		if ref == "" {
			ref = entityID.String()[:8]
		}
		notifType = "order_update"
		notifTitle = "অর্ডার স্ট্যাটাস আপডেট"
		notifBody = fmt.Sprintf("আপনার অর্ডার #%s-এর স্ট্যাটাস '%s' হয়েছে।", ref, targetStatus)

	case "ride":
		allowed := map[string]bool{
			"accepted": true, "driver_arriving": true, "in_progress": true,
			"completed": true, "cancelled": true,
		}
		if !allowed[targetStatus] {
			response.Error(w, http.StatusBadRequest, "রাইডের জন্য অবৈধ স্ট্যাটাস")
			return
		}
		var cur struct {
			DriverID *uuid.UUID `gorm:"column:driver_id"`
			RiderID  uuid.UUID  `gorm:"column:rider_id"`
		}
		_ = h.db.WithContext(ctx).Table("ride_trips").Select("driver_id, rider_id").Where("id = ?", entityID).Take(&cur)
		assignedDriverID = cur.DriverID
		customerUserID = cur.RiderID

		var res *gorm.DB
		switch targetStatus {
		case "accepted":
			res = h.db.WithContext(ctx).Exec(`UPDATE ride_trips SET status = 'accepted', accepted_at = COALESCE(accepted_at, now()) WHERE id = ?`, entityID)
		case "driver_arriving":
			res = h.db.WithContext(ctx).Exec(`UPDATE ride_trips SET status = 'driver_arriving', accepted_at = COALESCE(accepted_at, now()) WHERE id = ?`, entityID)
		case "in_progress":
			res = h.db.WithContext(ctx).Exec(`UPDATE ride_trips SET status = 'in_progress', picked_up_at = COALESCE(picked_up_at, now()) WHERE id = ?`, entityID)
		case "completed":
			res = h.db.WithContext(ctx).Exec(`UPDATE ride_trips SET status = 'completed', completed_at = now() WHERE id = ?`, entityID)
		case "cancelled":
			res = h.db.WithContext(ctx).Exec(`UPDATE ride_trips SET status = 'cancelled', cancelled_at = now(), cancel_reason = NULLIF(?, ''), cancelled_by = 'system' WHERE id = ?`, cancelReason, entityID)
		}
		if res.Error != nil {
			response.Error(w, http.StatusInternalServerError, res.Error.Error())
			return
		}
		if res.RowsAffected == 0 {
			response.Error(w, http.StatusNotFound, "রাইডটি খুঁজে পাওয়া যায়নি")
			return
		}
		notifType = "ride_update"
		notifTitle = "রাইড স্ট্যাটাস আপডেট"
		notifBody = fmt.Sprintf("আপনার রাইডের স্ট্যাটাস '%s' হয়েছে।", targetStatus)

	case "parcel":
		allowed := map[string]bool{
			"rider_assigned": true, "picked_up": true, "in_transit": true,
			"delivered": true, "cancelled": true,
		}
		if !allowed[targetStatus] {
			response.Error(w, http.StatusBadRequest, "পার্সেলের জন্য অবৈধ স্ট্যাটাস")
			return
		}
		var cur struct {
			DriverID     *uuid.UUID `gorm:"column:driver_id"`
			UserID       uuid.UUID  `gorm:"column:user_id"`
			TrackingCode string     `gorm:"column:tracking_code"`
		}
		_ = h.db.WithContext(ctx).Table("parcel_orders").Select("driver_id, user_id, tracking_code").Where("id = ?", entityID).Take(&cur)
		assignedDriverID = cur.DriverID
		customerUserID = cur.UserID

		var res *gorm.DB
		switch targetStatus {
		case "rider_assigned":
			res = h.db.WithContext(ctx).Exec(`UPDATE parcel_orders SET status = 'rider_assigned', accepted_at = COALESCE(accepted_at, now()), updated_at = now() WHERE id = ?`, entityID)
		case "picked_up":
			res = h.db.WithContext(ctx).Exec(`UPDATE parcel_orders SET status = 'picked_up', picked_up_at = COALESCE(picked_up_at, now()), updated_at = now() WHERE id = ?`, entityID)
		case "in_transit":
			res = h.db.WithContext(ctx).Exec(`UPDATE parcel_orders SET status = 'in_transit', picked_up_at = COALESCE(picked_up_at, now()), updated_at = now() WHERE id = ?`, entityID)
		case "delivered":
			res = h.db.WithContext(ctx).Exec(`UPDATE parcel_orders SET status = 'delivered', delivered_at = now(), updated_at = now() WHERE id = ?`, entityID)
		case "cancelled":
			res = h.db.WithContext(ctx).Exec(`UPDATE parcel_orders SET status = 'cancelled', cancelled_at = now(), cancel_reason = NULLIF(?, ''), updated_at = now() WHERE id = ?`, cancelReason, entityID)
		}
		if res.Error != nil {
			response.Error(w, http.StatusInternalServerError, res.Error.Error())
			return
		}
		if res.RowsAffected == 0 {
			response.Error(w, http.StatusNotFound, "পার্সেলটি খুঁজে পাওয়া যায়নি")
			return
		}
		ref := cur.TrackingCode
		if ref == "" {
			ref = entityID.String()[:8]
		}
		notifType = "parcel_update"
		notifTitle = "পার্সেল স্ট্যাটাস আপডেট"
		notifBody = fmt.Sprintf("আপনার পার্সেল %s-এর স্ট্যাটাস '%s' হয়েছে।", ref, targetStatus)

	default:
		response.Error(w, http.StatusBadRequest, "entity_type must be order, ride, or parcel")
		return
	}

	if assignedDriverID != nil {
		h.syncDriverBusyStatus(ctx, *assignedDriverID)
	}
	h.sendDispatchNotification(ctx, customerUserID, notifType, notifTitle, notifBody, map[string]interface{}{
		"entity_type":   eType,
		"entity_id":     entityID.String(),
		"status":        targetStatus,
		"cancel_reason": cancelReason,
	})

	h.writeAudit(r, "admin.dispatch.update_status", eType, entityID.String(), map[string]interface{}{
		"entity_type":   eType,
		"entity_id":     entityID,
		"status":        targetStatus,
		"cancel_reason": cancelReason,
	})

	response.Success(w, http.StatusOK, "স্ট্যাটাস সফলভাবে আপডেট হয়েছে", map[string]interface{}{
		"entity_type": eType,
		"entity_id":   entityID,
		"status":      targetStatus,
	})
}

func (h *Handler) AdminManualBookRide(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	adminUID := middleware.GetUserID(r)
	var req struct {
		CustomerPhone  string  `json:"customer_phone"`
		VehicleType    string  `json:"vehicle_type"`
		PickupAddress  string  `json:"pickup_address"`
		PickupLat      float64 `json:"pickup_lat"`
		PickupLng      float64 `json:"pickup_lng"`
		DropoffAddress string  `json:"dropoff_address"`
		DropoffLat     float64 `json:"dropoff_lat"`
		DropoffLng     float64 `json:"dropoff_lng"`
		PaymentMethod  string  `json:"payment_method"`
		DriverID       string  `json:"driver_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.PickupAddress) == "" || strings.TrimSpace(req.DropoffAddress) == "" {
		response.Error(w, http.StatusBadRequest, "পিকআপ ও গন্তব্যের ঠিকানা আবশ্যক")
		return
	}

	// Resolve passenger by phone if provided, otherwise attribute to admin operator
	passengerID := adminUID
	if strings.TrimSpace(req.CustomerPhone) != "" {
		var u struct {
			ID uuid.UUID `gorm:"column:id"`
		}
		if err := h.db.WithContext(ctx).Table("users").Select("id").Where("phone = ?", strings.TrimSpace(req.CustomerPhone)).Take(&u).Error; err == nil && u.ID != uuid.Nil {
			passengerID = u.ID
		}
	}

	if !isValidBangladeshCoord(req.PickupLat, req.PickupLng) {
		req.PickupLat, req.PickupLng = 23.7512, 90.3742
	}
	if !isValidBangladeshCoord(req.DropoffLat, req.DropoffLng) {
		req.DropoffLat, req.DropoffLng = 23.7937, 90.4066
	}
	vType := strings.ToLower(strings.TrimSpace(req.VehicleType))
	if vType != "bike" && vType != "car" && vType != "premium" && vType != "shuttle" {
		vType = "bike"
	}
	pay := strings.TrimSpace(req.PaymentMethod)
	if pay == "" {
		pay = "cash"
	}

	distKm := parcelHaversineKm(req.PickupLat, req.PickupLng, req.DropoffLat, req.DropoffLng)
	if distKm < 0.5 {
		distKm = 1.5
	}
	var baseFare, perKm int64
	switch vType {
	case "car":
		baseFare, perKm = 6000, 2000
	case "premium":
		baseFare, perKm = 10000, 3500
	case "shuttle":
		baseFare, perKm = 1500, 800
	default:
		baseFare, perKm = 2500, 1200
	}
	totalFare := baseFare + int64(distKm*float64(perKm))
	distMeters := int(distKm * 1000)
	durSec := int(math.Max(5, math.Round(distKm*3.5))) * 60
	startPin := generateParcel4DigitCode()

	metaBytes, _ := json.Marshal(map[string]interface{}{
		"start_pin":       startPin,
		"booked_by_admin": true,
		"customer_phone":  req.CustomerPhone,
	})

	id := uuid.New()
	status := "requested"
	var drvPtr *uuid.UUID
	if req.DriverID != "" {
		if parsed, err := uuid.Parse(req.DriverID); err == nil {
			drvPtr = &parsed
			status = "accepted"
		}
	}

	if err := h.db.WithContext(ctx).Exec(`
		INSERT INTO ride_trips (
			id, rider_id, driver_id, vehicle_type,
			pickup_location, pickup_address, dropoff_location, dropoff_address,
			distance_meters, duration_seconds, base_fare, surge_multiplier, total_fare,
			payment_method, status, accepted_at, metadata, created_at
		) VALUES (
			?, ?, ?, ?,
			ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography, ?,
			ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography, ?,
			?, ?, ?, 1.00, ?,
			?, ?, CASE WHEN ? = 'accepted' THEN now() ELSE NULL END, ?::jsonb, now()
		)`,
		id, passengerID, drvPtr, vType,
		req.PickupLng, req.PickupLat, req.PickupAddress,
		req.DropoffLng, req.DropoffLat, req.DropoffAddress,
		distMeters, durSec, baseFare, totalFare,
		pay, status, status, string(metaBytes),
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	if drvPtr != nil {
		_ = h.db.WithContext(ctx).Exec(`UPDATE drivers SET status = 'busy', updated_at = now() WHERE id = ? AND status <> 'suspended'`, *drvPtr)
		var drvUser struct {
			UserID uuid.UUID `gorm:"column:user_id"`
		}
		if err := h.db.WithContext(ctx).Table("drivers").Select("user_id").Where("id = ?", *drvPtr).Take(&drvUser).Error; err == nil && drvUser.UserID != uuid.Nil {
			h.sendDispatchNotification(ctx, drvUser.UserID, "ride_assigned",
				"নতুন রাইড বুকিং অ্যাসাইন হয়েছে",
				fmt.Sprintf("পিকআপ: %s → গন্তব্য: %s", req.PickupAddress, req.DropoffAddress),
				map[string]interface{}{"entity_type": "ride", "entity_id": id.String(), "pickup_address": req.PickupAddress, "dropoff_address": req.DropoffAddress},
			)
		}
	}

	h.writeAudit(r, "admin.dispatch.book_ride", "ride", id.String(), map[string]interface{}{
		"ride_id":      id,
		"vehicle_type": vType,
		"driver_id":    drvPtr,
		"total_fare":   totalFare,
	})

	response.Success(w, http.StatusCreated, "অ্যাডমিন রাইড বুকিং সফল হয়েছে!", map[string]interface{}{
		"id":         id,
		"status":     status,
		"start_pin":  startPin,
		"total_fare": totalFare,
		"driver_id":  drvPtr,
	})
}

func (h *Handler) AdminManualBookParcel(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	adminUID := middleware.GetUserID(r)
	var req struct {
		SenderName     string  `json:"sender_name"`
		SenderPhone    string  `json:"sender_phone"`
		PickupAddress  string  `json:"pickup_address"`
		PickupLat      float64 `json:"pickup_lat"`
		PickupLng      float64 `json:"pickup_lng"`
		ReceiverName   string  `json:"receiver_name"`
		ReceiverPhone  string  `json:"receiver_phone"`
		DropoffAddress string  `json:"dropoff_address"`
		DropoffLat     float64 `json:"dropoff_lat"`
		DropoffLng     float64 `json:"dropoff_lng"`
		ParcelCategory string  `json:"parcel_category"`
		WeightKg       float64 `json:"weight_kg"`
		CODAmountBDT   float64 `json:"cod_amount_bdt"`
		IsFragile      bool    `json:"is_fragile"`
		DriverID       string  `json:"driver_id"`
		Notes          string  `json:"notes"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.PickupAddress) == "" || strings.TrimSpace(req.DropoffAddress) == "" {
		response.Error(w, http.StatusBadRequest, "পিকআপ ও ড্রপ-অফ ঠিকানা আবশ্যক")
		return
	}
	if strings.TrimSpace(req.SenderName) == "" {
		req.SenderName = "KAZI Admin Dispatch"
	}
	if strings.TrimSpace(req.ReceiverName) == "" || strings.TrimSpace(req.ReceiverPhone) == "" {
		response.Error(w, http.StatusBadRequest, "প্রাপকের নাম ও ফোন নম্বর আবশ্যক")
		return
	}
	if !isValidBangladeshCoord(req.PickupLat, req.PickupLng) {
		req.PickupLat, req.PickupLng = 23.7465, 90.3742
	}
	if !isValidBangladeshCoord(req.DropoffLat, req.DropoffLng) {
		req.DropoffLat, req.DropoffLng = 23.7925, 90.4078
	}
	if req.WeightKg <= 0 {
		req.WeightKg = 1.0
	}
	if req.ParcelCategory == "" {
		req.ParcelCategory = "document"
	}

	baseFareBDT, perKmRateBDT, minFareBDT := h.getParcelPricing(ctx)
	distKm := parcelHaversineKm(req.PickupLat, req.PickupLng, req.DropoffLat, req.DropoffLng)
	feeBDT := math.Round(baseFareBDT + math.Max(0, distKm-3.0)*perKmRateBDT + math.Max(0, req.WeightKg-1.0)*20.0)
	if feeBDT < minFareBDT {
		feeBDT = minFareBDT
	}
	if req.IsFragile {
		feeBDT += 30
	}
	feePaisa := int64(feeBDT * 100)
	codPaisa := int64(math.Max(0, req.CODAmountBDT) * 100)

	id := uuid.New()
	code := fmt.Sprintf("KZA-%d%03d", time.Now().Unix()%10000, rand.Intn(1000))
	pickupPin := generateParcel4DigitCode()
	deliveryOTP := generateParcel4DigitCode()

	status := "placed"
	var drvPtr *uuid.UUID
	if req.DriverID != "" {
		if parsed, err := uuid.Parse(req.DriverID); err == nil {
			drvPtr = &parsed
			status = "rider_assigned"
		}
	}

	if err := h.db.WithContext(ctx).Exec(`
		INSERT INTO parcel_orders (
			id, tracking_code, user_id, driver_id, booked_by_role,
			sender_name, sender_phone, pickup_address, pickup_lat, pickup_lng,
			receiver_name, receiver_phone, dropoff_address, dropoff_lat, dropoff_lng,
			parcel_category, weight_kg, is_fragile, delivery_fee, cod_amount,
			payment_method, status, accepted_at, notes, pickup_pin, delivery_otp, created_at, updated_at
		) VALUES (
			?, ?, ?, ?, 'admin',
			?, ?, ?, ?, ?,
			?, ?, ?, ?, ?,
			?, ?, ?, ?, ?,
			'cod', ?, CASE WHEN ? = 'rider_assigned' THEN now() ELSE NULL END, ?, ?, ?, now(), now()
		)`,
		id, code, adminUID, drvPtr,
		req.SenderName, req.SenderPhone, req.PickupAddress, req.PickupLat, req.PickupLng,
		req.ReceiverName, req.ReceiverPhone, req.DropoffAddress, req.DropoffLat, req.DropoffLng,
		req.ParcelCategory, req.WeightKg, req.IsFragile, feePaisa, codPaisa,
		status, status, req.Notes, pickupPin, deliveryOTP,
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	if drvPtr != nil {
		var drvInfo struct {
			UserID uuid.UUID `gorm:"column:user_id"`
			Status string    `gorm:"column:status"`
		}
		if err := h.db.WithContext(ctx).Table("drivers").Select("user_id, status").Where("id = ?", *drvPtr).Take(&drvInfo).Error; err == nil {
			if drvInfo.Status == "offline" {
				_ = h.db.WithContext(ctx).Exec(`UPDATE drivers SET status = 'busy', updated_at = now() WHERE id = ?`, *drvPtr)
			} else {
				h.syncDriverBusyStatus(ctx, *drvPtr)
			}
			h.sendDispatchNotification(ctx, drvInfo.UserID, "parcel_assigned",
				"নতুন পার্সেল বুকিং অ্যাসাইন হয়েছে",
				fmt.Sprintf("পার্সেল %s: %s → %s", code, req.PickupAddress, req.DropoffAddress),
				map[string]interface{}{"entity_type": "parcel", "entity_id": id.String(), "tracking_code": code},
			)
		}
	}

	h.writeAudit(r, "admin.dispatch.book_parcel", "parcel", id.String(), map[string]interface{}{
		"parcel_id":     id,
		"tracking_code": code,
		"driver_id":     drvPtr,
		"delivery_fee":  feeBDT,
	})

	response.Success(w, http.StatusCreated, "অ্যাডমিন পার্সেল রাইডার বুকিং সফল হয়েছে!", map[string]interface{}{
		"id":            id,
		"tracking_code": code,
		"status":        status,
		"delivery_fee":  feeBDT,
		"pickup_pin":    pickupPin,
		"delivery_otp":  deliveryOTP,
		"driver_id":     drvPtr,
	})
}
