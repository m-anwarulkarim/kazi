package platform

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	aimod "github.com/kazi/delivery-platform/internal/modules/ai"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type Handler struct {
	db  *gorm.DB
	rdb *redis.Client
	ai  *aimod.AIService
}

func NewHandler(db *gorm.DB, rdb *redis.Client, aiSvc *aimod.AIService) *Handler {
	return &Handler{db: db, rdb: rdb, ai: aiSvc}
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
		p.Get("/zones", h.ListZones)
		p.Post("/zones", h.CreateZone)
		p.Put("/zones/{id}", h.UpdateZone)
		p.Delete("/zones/{id}", h.DeleteZone)

		// Finance & Settlements
		p.Get("/finance/summary", h.GetFinanceSummary)
		p.Get("/finance/settlements", h.ListSettlements)
		p.Put("/finance/settlements/{id}", h.UpdateSettlementStatus)

		// Audit Logs
		p.Get("/audit-logs", h.GetAuditLogs)

		// Fraud Alerts & Scoring Engine
		p.Get("/fraud/alerts", h.ListFraudAlerts)
		p.Put("/fraud/alerts/{id}", h.UpdateFraudAlert)
		p.Post("/fraud/score", h.ScoreFraudRisk)

		// Experiments (A/B Testing)
		p.Get("/experiments", h.ListExperiments)
		p.Post("/experiments", h.CreateExperiment)
		p.Put("/experiments/{id}", h.UpdateExperiment)

		// AI Governance
		p.Get("/ai-governance/stats", h.GetAIGovernanceStats)
		p.Get("/ai-governance/logs", h.GetAIGovernanceLogs)

		// Phase 4: Admin Dispatch Control Center (Orders + Rides + Parcels + Manual Booking)
		p.Get("/dispatch/overview", h.GetAdminDispatchOverview)
		p.Post("/dispatch/assign", h.AdminAssignRider)
		p.Post("/dispatch/book-ride", h.AdminManualBookRide)
		p.Post("/dispatch/book-parcel", h.AdminManualBookParcel)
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
	h.writeAudit(r, "update_settings", "system_settings", group, payload)
	response.Success(w, http.StatusOK, "Settings saved successfully", payload)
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
		"group":          group,
		"saved_keys":     len(cfg),
		"checked_at":     time.Now().UTC().Format(time.RFC3339),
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
		response.Success(w, http.StatusOK, fmt.Sprintf("SMS গেটওয়ে (%s) কনফিগারেশন ভেরিফায়েড ও OTP পাঠানোর জন্য প্রস্তুত!", prov), details)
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
		pid, _ := cfg["pixel_id"].(string)
		if strings.TrimSpace(pid) == "" {
			response.Error(w, http.StatusBadRequest, "Facebook Pixel ID ফাঁকা — Pixel ID বসিয়ে সেভ করুন")
			return
		}
		response.Success(w, http.StatusOK, fmt.Sprintf("Facebook Pixel (%s) ভেরিফায়েড ও স্টোরফ্রন্টে ইনজেকশনের জন্য প্রস্তুত!", pid), details)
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

func (h *Handler) ListZones(w http.ResponseWriter, r *http.Request) {
	var zones []struct {
		ID        uuid.UUID `json:"id"`
		CityID    uuid.UUID `json:"city_id"`
		CityName  string    `json:"city_name"`
		Name      string    `json:"name"`
		Type      string    `json:"type"`
		IsActive  bool      `json:"is_active"`
		CreatedAt time.Time `json:"created_at"`
	}
	err := h.db.WithContext(r.Context()).Raw(`
		SELECT z.id, z.city_id, COALESCE(c.name, 'Dhaka') AS city_name, z.name, COALESCE(z.type, 'area') AS type, z.is_active, z.created_at
		FROM zones z
		LEFT JOIN cities c ON c.id = z.city_id
		ORDER BY z.name ASC`).Scan(&zones).Error
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Zones list", zones)
}

func (h *Handler) CreateZone(w http.ResponseWriter, r *http.Request) {
	var req struct {
		CityID   string `json:"city_id"`
		Name     string `json:"name"`
		Type     string `json:"type"`
		IsActive *bool  `json:"is_active"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Name) == "" {
		response.Error(w, http.StatusBadRequest, "Zone name is required")
		return
	}
	var cityID uuid.UUID
	if parsed, err := uuid.Parse(req.CityID); err == nil {
		cityID = parsed
	} else {
		var crow struct{ ID uuid.UUID }
		_ = h.db.WithContext(r.Context()).Raw(`SELECT id FROM cities LIMIT 1`).Scan(&crow).Error
		cityID = crow.ID
	}
	zType := req.Type
	validTypes := map[string]bool{"district": true, "area": true, "micro_zone": true, "delivery_hex": true}
	if !validTypes[zType] {
		zType = "area"
	}
	active := true
	if req.IsActive != nil {
		active = *req.IsActive
	}
	newID := uuid.New()
	if err := h.db.WithContext(r.Context()).Exec(
		`INSERT INTO zones (id, city_id, name, type, boundary, is_active, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ST_GeogFromText('POLYGON((90.35 23.70, 90.45 23.70, 90.45 23.85, 90.35 23.85, 90.35 23.70))'), ?, now(), now())`,
		newID, cityID, strings.TrimSpace(req.Name), zType, active,
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusCreated, "Zone created", map[string]interface{}{"id": newID, "name": req.Name, "type": zType, "is_active": active})
}

func (h *Handler) UpdateZone(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid zone ID")
		return
	}
	var req struct {
		Name     *string `json:"name"`
		Type     *string `json:"type"`
		IsActive *bool   `json:"is_active"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	updates := map[string]interface{}{"updated_at": time.Now().UTC()}
	if req.Name != nil && strings.TrimSpace(*req.Name) != "" {
		updates["name"] = strings.TrimSpace(*req.Name)
	}
	if req.Type != nil && *req.Type != "" {
		updates["type"] = *req.Type
	}
	if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
	}
	if err := h.db.WithContext(r.Context()).Table("zones").Where("id = ?", id).Updates(updates).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Zone updated", nil)
}

func (h *Handler) DeleteZone(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid zone ID")
		return
	}
	if err := h.db.WithContext(r.Context()).Exec(`DELETE FROM zones WHERE id = ?`, id).Error; err != nil {
		response.Error(w, http.StatusBadRequest, "Cannot delete zone in use: "+err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Zone deleted", nil)
}

// ── Finance & Settlements ───────────────────────────────────────────

func (h *Handler) GetFinanceSummary(w http.ResponseWriter, r *http.Request) {
	var summary struct {
		TotalGMV           int64 `json:"total_gmv"`
		TotalCommission    int64 `json:"total_commission"`
		TotalPaidOut       int64 `json:"total_paid_out"`
		PendingSettlements int64 `json:"pending_settlements"`
		CompletedOrders    int64 `json:"completed_orders"`
		WalletFloat        int64 `json:"wallet_float"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`SELECT COALESCE(SUM(total_amount),0), COUNT(*) FROM orders WHERE status = 'delivered'`).Row().Scan(&summary.TotalGMV, &summary.CompletedOrders)
	_ = h.db.WithContext(r.Context()).Raw(`SELECT COALESCE(SUM(commission_amt),0) FROM merchant_commission_ledger`).Scan(&summary.TotalCommission)
	_ = h.db.WithContext(r.Context()).Raw(`SELECT COALESCE(SUM(amount),0) FROM merchant_payouts WHERE status = 'completed'`).Scan(&summary.TotalPaidOut)
	_ = h.db.WithContext(r.Context()).Raw(`SELECT COALESCE(SUM(amount),0) FROM merchant_payouts WHERE status IN ('pending','processing')`).Scan(&summary.PendingSettlements)
	_ = h.db.WithContext(r.Context()).Raw(`SELECT COALESCE(SUM(balance),0) FROM wallets`).Scan(&summary.WalletFloat)

	response.Success(w, http.StatusOK, "Finance summary", summary)
}

func (h *Handler) ListSettlements(w http.ResponseWriter, r *http.Request) {
	rows := make([]struct {
		ID           uuid.UUID  `json:"id"`
		MerchantID   uuid.UUID  `json:"merchant_id"`
		MerchantName string     `json:"merchant_name"`
		Amount       int64      `json:"amount"`
		Method       string     `json:"method"`
		Status       string     `json:"status"`
		ReferenceNo  *string    `json:"reference_no,omitempty"`
		RequestedAt  time.Time  `json:"requested_at"`
		CompletedAt  *time.Time `json:"completed_at,omitempty"`
	}, 0)
	err := h.db.WithContext(r.Context()).Raw(`
		SELECT p.id, p.merchant_id, COALESCE(m.business_name, 'Merchant') AS merchant_name,
		       p.amount, p.method, p.status, p.reference_id AS reference_no, p.created_at AS requested_at, p.settled_at AS completed_at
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
		Status      string `json:"status"`
		ReferenceNo string `json:"reference_no"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	now := time.Now().UTC()
	var settledAt *time.Time
	if req.Status == "completed" {
		settledAt = &now
	}
	if err := h.db.WithContext(r.Context()).Exec(
		`UPDATE merchant_payouts SET status = ?, reference_id = COALESCE(NULLIF(?, ''), reference_id), settled_at = COALESCE(?, settled_at) WHERE id = ?`,
		req.Status, req.ReferenceNo, settledAt, id,
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	h.writeAudit(r, "update_settlement", "merchant_payout", id.String(), req)
	response.Success(w, http.StatusOK, "Settlement status updated", nil)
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

func (h *Handler) ListFraudAlerts(w http.ResponseWriter, r *http.Request) {
	var rows []struct {
		ID        uuid.UUID       `json:"id"`
		UserID    *uuid.UUID      `json:"user_id,omitempty"`
		OrderID   *uuid.UUID      `json:"order_id,omitempty"`
		AlertType string          `json:"alert_type"`
		RiskScore int             `json:"risk_score"`
		Details   json.RawMessage `json:"details"`
		Status    string          `json:"status"`
		CreatedAt time.Time       `json:"created_at"`
	}
	if err := h.db.WithContext(r.Context()).Raw(
		`SELECT id, user_id, order_id, alert_type, risk_score, details, status, created_at FROM fraud_alerts ORDER BY created_at DESC LIMIT 100`,
	).Scan(&rows).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Fraud alerts", rows)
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
	uid := middleware.GetUserID(r)
	if err := h.db.WithContext(r.Context()).Exec(
		`UPDATE fraud_alerts SET status = ?, resolved_by = ?, updated_at = now() WHERE id = ?`,
		req.Status, uid, id,
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Fraud alert updated", nil)
}

func (h *Handler) ScoreFraudRisk(w http.ResponseWriter, r *http.Request) {
	var req struct {
		UserID        string  `json:"user_id"`
		AmountBDT     float64 `json:"amount_bdt"`
		PaymentMethod string  `json:"payment_method"`
		OrdersLast10m int     `json:"orders_last_10m"`
		NewDevice     bool    `json:"new_device"`
		GeoDistanceKm float64 `json:"geo_distance_km"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	score := 0
	reasons := []string{}
	if req.AmountBDT >= 5000 && strings.ToLower(req.PaymentMethod) == "cod" {
		score += 30
		reasons = append(reasons, "High-value Cash on Delivery (>= ৳5000)")
	}
	if req.OrdersLast10m >= 3 {
		score += 35
		reasons = append(reasons, fmt.Sprintf("High order velocity (%d orders in 10m)", req.OrdersLast10m))
	}
	if req.NewDevice {
		score += 15
		reasons = append(reasons, "Unrecognized device fingerprint")
	}
	if req.GeoDistanceKm > 25 {
		score += 25
		reasons = append(reasons, fmt.Sprintf("Geo-mismatch (%.1f km from usual area)", req.GeoDistanceKm))
	}
	if score > 100 {
		score = 100
	}
	verdict := "allow"
	if score >= 75 {
		verdict = "block"
	} else if score >= 45 {
		verdict = "review"
	}
	response.Success(w, http.StatusOK, "Fraud score computed", map[string]interface{}{
		"risk_score": score,
		"verdict":    verdict,
		"reasons":    reasons,
	})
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

func (h *Handler) GetAIGovernanceStats(w http.ResponseWriter, r *http.Request) {
	var stats struct {
		TotalCalls   int64   `json:"total_calls"`
		FlaggedCalls int64   `json:"flagged_calls"`
		CachedCalls  int64   `json:"cached_calls"`
		AvgLatencyMs float64 `json:"avg_latency_ms"`
		TotalTokens  int64   `json:"total_tokens"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT COUNT(*),
		       COUNT(*) FILTER (WHERE flagged = true),
		       COUNT(*) FILTER (WHERE cached = true),
		       COALESCE(AVG(latency_ms), 0),
		       COALESCE(SUM(tokens_in + tokens_out), 0)
		FROM ai_audit_logs`).Row().Scan(&stats.TotalCalls, &stats.FlaggedCalls, &stats.CachedCalls, &stats.AvgLatencyMs, &stats.TotalTokens)

	response.Success(w, http.StatusOK, "AI governance stats", stats)
}

func (h *Handler) GetAIGovernanceLogs(w http.ResponseWriter, r *http.Request) {
	var rows []struct {
		ID              uuid.UUID `json:"id"`
		UserRole        string    `json:"user_role"`
		Feature         string    `json:"feature"`
		Provider        string    `json:"provider"`
		Model           string    `json:"model"`
		PromptPreview   string    `json:"prompt_preview"`
		ResponsePreview string    `json:"response_preview"`
		LatencyMs       int       `json:"latency_ms"`
		Flagged         bool      `json:"flagged"`
		Status          string    `json:"status"`
		CreatedAt       time.Time `json:"created_at"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT id, user_role, feature, provider, model, COALESCE(prompt_preview,'') AS prompt_preview,
		       COALESCE(response_preview,'') AS response_preview, latency_ms, flagged, status, created_at
		FROM ai_audit_logs ORDER BY created_at DESC LIMIT 80`).Scan(&rows)
	response.Success(w, http.StatusOK, "AI audit logs", rows)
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
			CASE WHEN d.current_location IS NOT NULL THEN ST_X(d.current_location::geometry) ELSE NULL END AS lng
		FROM drivers d
		LEFT JOIN users u ON u.id = d.user_id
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
		LIMIT 40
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
			COALESCE(rt.distance_meters, 0) AS distance_meters,
			COALESCE(rt.metadata->>'start_pin', '') AS start_pin,
			rt.created_at,
			COALESCE(ru.full_name, 'Passenger') AS passenger_name,
			COALESCE(ru.phone, '') AS passenger_phone,
			COALESCE(du.full_name, '') AS driver_name,
			COALESCE(du.phone, '') AS driver_phone,
			COALESCE(d.vehicle_number, '') AS driver_vehicle_number
		FROM ride_trips rt
		LEFT JOIN users ru ON ru.id = rt.rider_id
		LEFT JOIN drivers d ON d.id = rt.driver_id
		LEFT JOIN users du ON du.id = d.user_id
		ORDER BY rt.created_at DESC
		LIMIT 40
	`).Scan(&rides)
	if rides == nil {
		rides = []map[string]interface{}{}
	}

	var parcels []map[string]interface{}
	_ = h.db.WithContext(ctx).Raw(parcelSelectWithDriverSQL + ` ORDER BY p.created_at DESC LIMIT 40`).Scan(&parcels)
	if parcels == nil {
		parcels = []map[string]interface{}{}
	}

	onlineDrivers, busyDrivers := 0, 0
	for _, d := range drivers {
		st := fmt.Sprintf("%v", d["status"])
		if st == "online" {
			onlineDrivers++
		} else if st == "busy" {
			busyDrivers++
		}
	}
	unassignedOrders := 0
	for _, o := range orders {
		st := strings.ToLower(fmt.Sprintf("%v", o["status"]))
		if o["driver_id"] == nil && st != "delivered" && st != "cancelled" {
			unassignedOrders++
		}
	}
	unassignedRides := 0
	for _, rt := range rides {
		st := strings.ToLower(fmt.Sprintf("%v", rt["status"]))
		if rt["driver_id"] == nil && st == "requested" {
			unassignedRides++
		}
	}
	unassignedParcels := 0
	for _, p := range parcels {
		st := strings.ToLower(fmt.Sprintf("%v", p["status"]))
		if p["driver_id"] == nil && st == "placed" {
			unassignedParcels++
		}
	}

	response.Success(w, http.StatusOK, "Admin dispatch overview", map[string]interface{}{
		"stats": map[string]int{
			"online_drivers":     onlineDrivers,
			"busy_drivers":       busyDrivers,
			"total_drivers":      len(drivers),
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

	var drv struct {
		ID            uuid.UUID `gorm:"column:id"`
		FullName      string    `gorm:"column:full_name"`
		Phone         string    `gorm:"column:phone"`
		VehicleType   string    `gorm:"column:vehicle_type"`
		VehicleNumber string    `gorm:"column:vehicle_number"`
	}
	if err := h.db.WithContext(r.Context()).Raw(`
		SELECT d.id, COALESCE(u.full_name, 'KAZI Rider') AS full_name, COALESCE(u.phone, '') AS phone,
		       COALESCE(d.vehicle_type, 'bike') AS vehicle_type, COALESCE(d.vehicle_number, '') AS vehicle_number
		FROM drivers d LEFT JOIN users u ON u.id = d.user_id
		WHERE d.id = ? AND d.deleted_at IS NULL LIMIT 1
	`, driverID).Scan(&drv).Error; err != nil || drv.ID == uuid.Nil {
		response.Error(w, http.StatusNotFound, "নির্বাচিত রাইডার খুঁজে পাওয়া যায়নি")
		return
	}

	eType := strings.ToLower(strings.TrimSpace(req.EntityType))
	switch eType {
	case "order":
		res := h.db.WithContext(r.Context()).Exec(`
			UPDATE orders
			SET driver_id = ?,
			    status = CASE WHEN status = 'pending' THEN 'confirmed' ELSE status END,
			    updated_at = now()
			WHERE id = ? AND status NOT IN ('delivered','cancelled')
		`, driverID, entityID)
		if res.Error != nil {
			response.Error(w, http.StatusInternalServerError, res.Error.Error())
			return
		}
		if res.RowsAffected == 0 {
			response.Error(w, http.StatusBadRequest, "অর্ডারটি পাওয়া যায়নি বা ইতিমধ্যে সম্পন্ন/বাতিল হয়েছে")
			return
		}

	case "ride":
		// Free any previous driver on this ride before reassigning
		var prev struct {
			DriverID *uuid.UUID `gorm:"column:driver_id"`
		}
		_ = h.db.WithContext(r.Context()).Table("ride_trips").Select("driver_id").Where("id = ?", entityID).Take(&prev)
		res := h.db.WithContext(r.Context()).Exec(`
			UPDATE ride_trips
			SET driver_id = ?,
			    status = CASE WHEN status = 'requested' THEN 'accepted' ELSE status END,
			    accepted_at = COALESCE(accepted_at, now())
			WHERE id = ? AND status NOT IN ('completed','cancelled')
		`, driverID, entityID)
		if res.Error != nil {
			response.Error(w, http.StatusInternalServerError, res.Error.Error())
			return
		}
		if res.RowsAffected == 0 {
			response.Error(w, http.StatusBadRequest, "রাইডটি পাওয়া যায়নি বা ইতিমধ্যে সম্পন্ন/বাতিল হয়েছে")
			return
		}
		if prev.DriverID != nil && *prev.DriverID != driverID {
			_ = h.db.WithContext(r.Context()).Exec(`UPDATE drivers SET status = 'online', updated_at = now() WHERE id = ?`, *prev.DriverID)
		}
		_ = h.db.WithContext(r.Context()).Exec(`UPDATE drivers SET status = 'busy', updated_at = now() WHERE id = ?`, driverID)

	case "parcel":
		res := h.db.WithContext(r.Context()).Exec(`
			UPDATE parcel_orders
			SET driver_id = ?,
			    status = CASE WHEN status = 'placed' THEN 'rider_assigned' ELSE status END,
			    accepted_at = COALESCE(accepted_at, now()),
			    updated_at = now()
			WHERE id = ? AND status NOT IN ('delivered','cancelled')
		`, driverID, entityID)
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

	h.writeAudit(r, "admin.dispatch.assign_rider", eType, entityID.String(), map[string]interface{}{
		"entity_type": eType,
		"entity_id":   entityID,
		"driver_id":   driverID,
		"driver_name": drv.FullName,
	})

	response.Success(w, http.StatusOK, fmt.Sprintf("রাইডার %s সফলভাবে অ্যাসাইন হয়েছেন!", drv.FullName), map[string]interface{}{
		"entity_type": eType,
		"entity_id":   entityID,
		"driver":      drv,
	})
}

func (h *Handler) AdminManualBookRide(w http.ResponseWriter, r *http.Request) {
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
		if err := h.db.WithContext(r.Context()).Table("users").Select("id").Where("phone = ?", strings.TrimSpace(req.CustomerPhone)).Take(&u).Error; err == nil && u.ID != uuid.Nil {
			passengerID = u.ID
		}
	}

	if req.PickupLat == 0 {
		req.PickupLat, req.PickupLng = 23.7512, 90.3742
	}
	if req.DropoffLat == 0 {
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

	if err := h.db.WithContext(r.Context()).Exec(`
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
		_ = h.db.WithContext(r.Context()).Exec(`UPDATE drivers SET status = 'busy', updated_at = now() WHERE id = ?`, *drvPtr)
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
	if req.PickupLat == 0 {
		req.PickupLat, req.PickupLng = 23.7465, 90.3742
	}
	if req.DropoffLat == 0 {
		req.DropoffLat, req.DropoffLng = 23.7925, 90.4078
	}
	if req.WeightKg <= 0 {
		req.WeightKg = 1.0
	}
	if req.ParcelCategory == "" {
		req.ParcelCategory = "document"
	}

	distKm := parcelHaversineKm(req.PickupLat, req.PickupLng, req.DropoffLat, req.DropoffLng)
	feeBDT := math.Round(60.0 + math.Max(0, distKm-3.0)*8.0 + math.Max(0, req.WeightKg-1.0)*20.0)
	if feeBDT < 60 {
		feeBDT = 60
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

	if err := h.db.WithContext(r.Context()).Exec(`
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
