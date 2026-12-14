package platform

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/shared/localize"
	"gorm.io/gorm"
)

// ─── Service Items Management (Admin + Public) ──────────────────────────────
// Admin: full CRUD + reorder + toggle
// Public: list active services for homepage / navbar

func init() {
	// AutoMigrate + seed will be called from RegisterServiceRoutes
}

// RegisterServiceRoutes adds public + admin service-item endpoints.
func (h *Handler) RegisterServiceRoutes(r chi.Router, authMw func(http.Handler) http.Handler) {
	if h.db != nil {
		// Auto-migrate the table and ensure hierarchy/region columns exist
		h.db.AutoMigrate(&models.ServiceItem{})
		_ = h.db.Exec(`ALTER TABLE service_items ADD COLUMN IF NOT EXISTS parent_id UUID NULL`).Error
		_ = h.db.Exec(`ALTER TABLE service_items ADD COLUMN IF NOT EXISTS allowed_countries JSONB NOT NULL DEFAULT '[]'::jsonb`).Error
		_ = h.db.Exec(`ALTER TABLE service_items ADD COLUMN IF NOT EXISTS allowed_cities JSONB NOT NULL DEFAULT '[]'::jsonb`).Error
		_ = h.db.Exec(`ALTER TABLE service_items ADD COLUMN IF NOT EXISTS translations JSONB NOT NULL DEFAULT '{}'::jsonb`).Error
		_ = h.db.Exec(`ALTER TABLE service_items ALTER COLUMN image_url TYPE TEXT`).Error
		seedDefaultServices(h.db)
	}

	// Public (no auth required) — homepage & navbar fetch these
	r.Get("/services/items", h.ListPublicServices)

	// Admin routes
	r.Group(func(p chi.Router) {
		// Managing the platform's services is an admin job: being logged in is not enough.
		p.Use(authMw, middleware.RequireRole("admin", "super_admin"))
		p.Get("/admin/services", h.AdminListServices)
		p.Post("/admin/services", h.AdminCreateService)
		p.Put("/admin/services/{id}", h.AdminUpdateService)
		p.Delete("/admin/services/{id}", h.AdminDeleteService)
		p.Put("/admin/services/reorder", h.AdminReorderServices)
		p.Patch("/admin/services/{id}/toggle", h.AdminToggleService)
	})
}

// ──── Public Endpoint ────────────────────────────────────────────────────────

func parseServiceRegionList(raw models.JSON) []string {
	if len(raw) == 0 {
		return nil
	}
	s := strings.TrimSpace(string(raw))
	if s == "" || s == "null" || s == "[]" {
		return nil
	}
	var list []string
	if err := json.Unmarshal(raw, &list); err != nil {
		return nil
	}
	out := make([]string, 0, len(list))
	for _, v := range list {
		if t := strings.TrimSpace(v); t != "" {
			out = append(out, t)
		}
	}
	return out
}

func matchesServiceRegion(allowed []string, query string, allowSubstring bool) bool {
	if len(allowed) == 0 {
		return true
	}
	for _, item := range allowed {
		if strings.EqualFold(item, "ALL") || strings.EqualFold(item, "GLOBAL") {
			return true
		}
	}
	q := strings.TrimSpace(query)
	if q == "" {
		return false
	}
	qLow := strings.ToLower(q)
	for _, item := range allowed {
		iLow := strings.ToLower(strings.TrimSpace(item))
		if iLow == qLow {
			return true
		}
		if allowSubstring && len(iLow) >= 3 && (strings.Contains(qLow, iLow) || strings.Contains(iLow, qLow)) {
			return true
		}
	}
	return false
}

type publicServiceItemOut struct {
	models.ServiceItem
	AvailabilityMode string `json:"availability_mode,omitempty"`
}

func (h *Handler) ListPublicServices(w http.ResponseWriter, r *http.Request) {
	section := r.URL.Query().Get("section") // "local", "global", "both", or empty=all active
	qCountry := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("country")))
	qCity := strings.TrimSpace(r.URL.Query().Get("city"))

	var items []models.ServiceItem
	q := h.db.Where("is_active = true").Order("sort_order ASC, created_at ASC")

	switch section {
	case "local":
		q = q.Where("section IN ('local','both')")
	case "global":
		q = q.Where("section IN ('global','both') AND is_global = true")
	}

	if err := q.Find(&items).Error; err != nil {
		http.Error(w, `{"error":"failed to load services"}`, 500)
		return
	}

	// Cross-check country_services so disabling a service in /admin/verticals-tree
	// hides it (or marks it coming_soon / maintenance) on the homepage marquee.
	type countrySvcState struct {
		Slug     string `gorm:"column:slug"`
		IsActive bool   `gorm:"column:is_active"`
		Status   string `gorm:"column:status"`
		Config   string `gorm:"column:config"`
	}
	csBySlug := map[string]countrySvcState{}
	if qCountry != "" {
		var csRows []countrySvcState
		_ = h.db.WithContext(r.Context()).Raw(`
			SELECT LOWER(s.slug) AS slug, cs.is_active, COALESCE(cs.status, 'active') AS status,
			       COALESCE(cs.config, '{}'::jsonb)::text AS config
			FROM country_services cs
			JOIN services s ON s.id = cs.service_id AND s.deleted_at IS NULL
			JOIN countries c ON c.id = cs.country_id AND c.deleted_at IS NULL
			WHERE UPPER(c.code) = ?
		`, qCountry).Scan(&csRows).Error
		for _, row := range csRows {
			csBySlug[row.Slug] = row
		}
	}

	out := make([]publicServiceItemOut, 0, len(items))
	for _, item := range items {
		if qCountry != "" || qCity != "" {
			countries := parseServiceRegionList(item.AllowedCountries)
			cities := parseServiceRegionList(item.AllowedCities)
			if qCountry != "" && len(countries) > 0 && !matchesServiceRegion(countries, qCountry, false) {
				continue
			}
			if qCity != "" && len(cities) > 0 && !matchesServiceRegion(cities, qCity, true) {
				continue
			}
		}

		availMode := "live"
		if qCountry != "" && len(csBySlug) > 0 {
			slugKey := strings.ToLower(strings.TrimSpace(item.Slug))
			altKey := strings.ReplaceAll(slugKey, "-", "_")
			cs, found := csBySlug[slugKey]
			if !found {
				cs, found = csBySlug[altKey]
			}
			if found {
				var cfg struct {
					AvailabilityMode string `json:"availability_mode"`
					PromoBadge       string `json:"promo_badge"`
				}
				_ = json.Unmarshal([]byte(cs.Config), &cfg)
				mode := strings.ToLower(strings.TrimSpace(cfg.AvailabilityMode))
				if mode == "coming_soon" || mode == "maintenance" {
					availMode = mode
				}
				disabledInCountry := !cs.IsActive || cs.Status == "inactive" || cs.Status == "suspended"
				if disabledInCountry && availMode == "live" {
					continue
				}
				if availMode == "coming_soon" {
					item.Badge = "Coming Soon"
				} else if availMode == "maintenance" {
					item.Badge = "Maintenance"
				} else if strings.TrimSpace(cfg.PromoBadge) != "" {
					item.Badge = strings.TrimSpace(cfg.PromoBadge)
				}
			}
		}

		out = append(out, publicServiceItemOut{
			ServiceItem:      item,
			AvailabilityMode: availMode,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "public, max-age=60, stale-while-revalidate=120")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    out,
	})
}

func sanitizeServiceImageURL(raw string) (string, bool) {
	cleaned := strings.TrimSpace(raw)
	if cleaned == "" {
		return "", true
	}
	lower := strings.ToLower(cleaned)
	if strings.HasPrefix(lower, "https://") || strings.HasPrefix(lower, "http://") {
		return cleaned, true
	}
	if strings.HasPrefix(cleaned, "/") && !strings.HasPrefix(cleaned, "//") {
		return cleaned, true
	}
	return "", false
}

// ──── Admin Endpoints ────────────────────────────────────────────────────────

func (h *Handler) AdminListServices(w http.ResponseWriter, r *http.Request) {
	var items []models.ServiceItem
	if err := h.db.Order("sort_order ASC, created_at ASC").Find(&items).Error; err != nil {
		http.Error(w, `{"error":"failed to load services"}`, 500)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-cache")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    items,
	})
}

func (h *Handler) AdminCreateService(w http.ResponseWriter, r *http.Request) {
	var item models.ServiceItem
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		http.Error(w, `{"error":"invalid JSON"}`, 400)
		return
	}

	if item.Slug == "" || item.Title == "" {
		http.Error(w, `{"error":"slug and title are required"}`, 400)
		return
	}

	if cleanedImg, ok := sanitizeServiceImageURL(item.ImageURL); ok {
		item.ImageURL = cleanedImg
	} else {
		http.Error(w, `{"error":"invalid image_url: must be a relative path or http(s) URL"}`, 400)
		return
	}

	// Set default JSON arrays if omitted
	if len(item.AllowedCountries) == 0 {
		item.AllowedCountries = models.JSON("[]")
	}
	if len(item.AllowedCities) == 0 {
		item.AllowedCities = models.JSON("[]")
	}

	item.Title = strings.TrimSpace(item.Title)
	item.Subtitle = strings.TrimSpace(item.Subtitle)
	item.Badge = strings.TrimSpace(item.Badge)
	item.GlobalDesc = strings.TrimSpace(item.GlobalDesc)
	item.TitleBn = localize.ResolveBnField(item.Title, item.TitleBn, "", false)
	item.SubtitleBn = localize.ResolveBnField(item.Subtitle, item.SubtitleBn, "", false)
	item.BadgeBn = localize.ResolveBnField(item.Badge, item.BadgeBn, "", false)
	item.GlobalDescBn = localize.ResolveBnField(item.GlobalDesc, item.GlobalDescBn, "", false)
	item.Translations = models.JSON(localize.MergeTranslation(nil, map[string]string{
		"title":       item.Title,
		"subtitle":    item.Subtitle,
		"badge":       item.Badge,
		"global_desc": item.GlobalDesc,
	}, json.RawMessage(item.Translations)))

	// Set sort_order to max+1
	var maxSort int
	h.db.Model(&models.ServiceItem{}).Select("COALESCE(MAX(sort_order),0)").Scan(&maxSort)
	item.SortOrder = maxSort + 1

	if err := h.db.Create(&item).Error; err != nil {
		http.Error(w, `{"error":"failed to create service: `+err.Error()+`"}`, 500)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(201)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    item,
	})
}

func (h *Handler) AdminUpdateService(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, `{"error":"invalid id"}`, 400)
		return
	}

	var existing models.ServiceItem
	if err := h.db.First(&existing, "id = ?", id).Error; err != nil {
		http.Error(w, `{"error":"service not found"}`, 404)
		return
	}

	var updates map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
		http.Error(w, `{"error":"invalid JSON"}`, 400)
		return
	}

	// Prevent changing ID
	delete(updates, "id")
	delete(updates, "created_at")

	if rawImg, hasImg := updates["image_url"]; hasImg {
		if rawImg == nil {
			updates["image_url"] = ""
		} else if s, ok := rawImg.(string); ok {
			if cleanedImg, valid := sanitizeServiceImageURL(s); valid {
				updates["image_url"] = cleanedImg
			} else {
				http.Error(w, `{"error":"invalid image_url: must be a relative path or http(s) URL"}`, 400)
				return
			}
		}
	}

	// Normalize nullable parent_id and JSONB region arrays
	if v, ok := updates["parent_id"]; ok {
		if v == nil || v == "" {
			updates["parent_id"] = nil
		}
	}
	for _, key := range []string{"allowed_countries", "allowed_cities"} {
		if v, ok := updates[key]; ok {
			if b, mErr := json.Marshal(v); mErr == nil {
				updates[key] = models.JSON(b)
			}
		}
	}

	// Unified localization: resolve *_bn fields and merge translations JSONB
	strField := func(k string) (string, bool) {
		v, ok := updates[k]
		if !ok || v == nil {
			return "", ok
		}
		if s, okStr := v.(string); okStr {
			return strings.TrimSpace(s), true
		}
		return "", false
	}
	transFields := map[string]string{}
	if t, hasT := strField("title"); hasT {
		updates["title"] = t
		transFields["title"] = t
		bn, _ := strField("title_bn")
		updates["title_bn"] = localize.ResolveBnField(t, bn, existing.TitleBn, true)
	} else if bn, hasBn := strField("title_bn"); hasBn {
		updates["title_bn"] = bn
	}
	if sub, hasSub := strField("subtitle"); hasSub {
		updates["subtitle"] = sub
		transFields["subtitle"] = sub
		bn, _ := strField("subtitle_bn")
		updates["subtitle_bn"] = localize.ResolveBnField(sub, bn, existing.SubtitleBn, true)
	} else if bn, hasBn := strField("subtitle_bn"); hasBn {
		updates["subtitle_bn"] = bn
	}
	if bg, hasBg := strField("badge"); hasBg {
		updates["badge"] = bg
		transFields["badge"] = bg
		bn, _ := strField("badge_bn")
		updates["badge_bn"] = localize.ResolveBnField(bg, bn, existing.BadgeBn, true)
	} else if bn, hasBn := strField("badge_bn"); hasBn {
		updates["badge_bn"] = bn
	}
	if gd, hasGd := strField("global_desc"); hasGd {
		updates["global_desc"] = gd
		transFields["global_desc"] = gd
		bn, _ := strField("global_desc_bn")
		updates["global_desc_bn"] = localize.ResolveBnField(gd, bn, existing.GlobalDescBn, true)
	} else if bn, hasBn := strField("global_desc_bn"); hasBn {
		updates["global_desc_bn"] = bn
	}
	var incomingTrans json.RawMessage
	if rawTrans, hasTrans := updates["translations"]; hasTrans {
		if b, mErr := json.Marshal(rawTrans); mErr == nil {
			incomingTrans = json.RawMessage(b)
		}
	}
	if len(transFields) > 0 || len(incomingTrans) > 0 {
		merged := localize.MergeTranslation([]byte(existing.Translations), transFields, incomingTrans)
		updates["translations"] = models.JSON(merged)
	}

	if err := h.db.Model(&existing).Updates(updates).Error; err != nil {
		http.Error(w, `{"error":"failed to update: `+err.Error()+`"}`, 500)
		return
	}

	h.db.First(&existing, "id = ?", id)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    existing,
	})
}

func (h *Handler) AdminDeleteService(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, `{"error":"invalid id"}`, 400)
		return
	}

	if err := h.db.Delete(&models.ServiceItem{}, "id = ?", id).Error; err != nil {
		http.Error(w, `{"error":"failed to delete"}`, 500)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"success": true})
}

// AdminReorderServices expects {"order": ["uuid1","uuid2","uuid3",...]}
func (h *Handler) AdminReorderServices(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Order []string `json:"order"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, `{"error":"invalid JSON"}`, 400)
		return
	}

	tx := h.db.Begin()
	for i, idStr := range body.Order {
		id, err := uuid.Parse(idStr)
		if err != nil {
			continue
		}
		tx.Model(&models.ServiceItem{}).Where("id = ?", id).Update("sort_order", i)
	}
	tx.Commit()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"success": true})
}

// AdminToggleService toggles is_active or is_global
// PATCH /admin/services/{id}/toggle?field=is_active  or  ?field=is_global
func (h *Handler) AdminToggleService(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, `{"error":"invalid id"}`, 400)
		return
	}

	field := r.URL.Query().Get("field")
	if field != "is_active" && field != "is_global" {
		http.Error(w, `{"error":"field must be is_active or is_global"}`, 400)
		return
	}

	var item models.ServiceItem
	if err := h.db.First(&item, "id = ?", id).Error; err != nil {
		http.Error(w, `{"error":"not found"}`, 404)
		return
	}

	var newVal bool
	switch field {
	case "is_active":
		newVal = !item.IsActive
		h.db.Model(&item).Update("is_active", newVal)
	case "is_global":
		newVal = !item.IsGlobal
		h.db.Model(&item).Update("is_global", newVal)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"field":   field,
		"value":   newVal,
	})
}

// ──── Helper: seed default services on first run ─────────────────────────────

func seedDefaultServices(db *gorm.DB) {
	retailService := models.ServiceItem{
		Slug: "retail", Title: "Retail", TitleBn: "",
		Subtitle: "Super stores, pound stores & corner shops", SubtitleBn: "",
		Icon: "Store", Href: "/retail", HrefGlobal: "/retail?mode=global",
		Badge: "Trolley", BadgeBn: "",
		Accent:       "dark:from-emerald-500/20 dark:to-teal-500/5 dark:border-emerald-500/20 dark:hover:border-[#00EB79]/60",
		AccentGlobal: "from-emerald-500/10 to-teal-500/5 border-emerald-500/20 hover:border-emerald-500/50",
		SortOrder:    6, IsActive: true, IsGlobal: false, Section: "local",
		AllowedCountries: models.JSON("[]"), AllowedCities: models.JSON("[]"),
	}

	var count int64
	db.Model(&models.ServiceItem{}).Count(&count)
	if count > 0 {
		// The table is admin-managed: never re-create a service an admin removed or renamed.
		// (Retail is part of the first-run defaults below.)
		return
	}

	defaults := []models.ServiceItem{
		{
			Slug: "food", Title: "Food", TitleBn: "",
			Subtitle: "Top restaurants delivered hot in 30 mins", SubtitleBn: "",
			Icon: "UtensilsCrossed", Href: "/food", HrefGlobal: "/food?mode=global",
			Badge: "Popular", BadgeBn: "",
			Accent:       "dark:from-emerald-500/20 dark:to-teal-500/5 dark:border-emerald-500/20 dark:hover:border-[#00EB79]/60",
			AccentGlobal: "from-blue-500/10 to-cyan-500/5 border-blue-500/20 hover:border-blue-500/50",
			SortOrder:    0, IsActive: true, IsGlobal: true, Section: "both",
			GlobalDesc: "Order specialty food from merchants worldwide", GlobalDescBn: "",
			AllowedCountries: models.JSON("[]"), AllowedCities: models.JSON("[]"),
		},
		{
			Slug: "rides", Title: "Rides", TitleBn: "",
			Subtitle: "Bike & car comfort rides across the city", SubtitleBn: "",
			Icon: "Car", Href: "/rides", HrefGlobal: "/rides?mode=global",
			Badge: "Live GPS", BadgeBn: "",
			Accent:       "dark:from-cyan-500/20 dark:to-emerald-500/5 dark:border-cyan-500/20 dark:hover:border-[#00EB79]/60",
			AccentGlobal: "from-purple-500/10 to-indigo-500/5 border-purple-500/20 hover:border-purple-500/50",
			SortOrder:    1, IsActive: true, IsGlobal: true, Section: "both",
			GlobalDesc: "Book rides in 100+ cities worldwide", GlobalDescBn: "",
			AllowedCountries: models.JSON("[]"), AllowedCities: models.JSON("[]"),
		},
		{
			Slug: "turbo-mart", Title: "Turbo Mart", TitleBn: "",
			Subtitle: "Daily groceries & essentials in 15 mins", SubtitleBn: "",
			Icon: "Zap", Href: "/turbo-mart", HrefGlobal: "/turbo-mart?mode=global",
			Badge: "15 min", BadgeBn: "",
			Accent:       "dark:from-lime-500/20 dark:to-emerald-500/5 dark:border-lime-500/20 dark:hover:border-[#00EB79]/60",
			AccentGlobal: "from-lime-500/10 to-green-500/5 border-lime-500/20 hover:border-lime-500/50",
			SortOrder:    2, IsActive: true, IsGlobal: true, Section: "both",
			GlobalDesc: "Shop groceries from international stores", GlobalDescBn: "",
			AllowedCountries: models.JSON("[]"), AllowedCities: models.JSON("[]"),
		},
		{
			Slug: "parcel", Title: "Parcel", TitleBn: "",
			Subtitle: "Instant door-to-door city courier", SubtitleBn: "",
			Icon: "Package", Href: "/parcel", HrefGlobal: "/parcel?mode=global",
			Badge: "", BadgeBn: "",
			Accent:       "dark:from-teal-500/20 dark:to-emerald-500/5 dark:border-teal-500/20 dark:hover:border-[#00EB79]/60",
			AccentGlobal: "from-teal-500/10 to-emerald-500/5 border-teal-500/20 hover:border-teal-500/50",
			SortOrder:    3, IsActive: true, IsGlobal: true, Section: "both",
			GlobalDesc: "Send parcels internationally", GlobalDescBn: "",
			AllowedCountries: models.JSON("[]"), AllowedCities: models.JSON("[]"),
		},
		{
			Slug: "pharmacy", Title: "Pharmacy", TitleBn: "",
			Subtitle: "24/7 authentic medicines & healthcare", SubtitleBn: "",
			Icon: "HeartPulse", Href: "/pharmacy",
			Badge: "24/7", BadgeBn: "",
			Accent:    "dark:from-emerald-500/20 dark:to-green-500/5 dark:border-emerald-500/20 dark:hover:border-[#00EB79]/60",
			SortOrder: 4, IsActive: true, IsGlobal: false, Section: "local",
			AllowedCountries: models.JSON("[]"), AllowedCities: models.JSON("[]"),
		},
		{
			Slug: "kazi-pay", Title: "KAZI Pay", TitleBn: "",
			Subtitle: "Instant wallet, bills, rewards & cashback", SubtitleBn: "",
			Icon: "Wallet", Href: "/wallet",
			Badge: "", BadgeBn: "",
			Accent:    "dark:from-emerald-500/20 dark:to-cyan-500/5 dark:border-emerald-500/20 dark:hover:border-[#00EB79]/60",
			SortOrder: 5, IsActive: true, IsGlobal: false, Section: "local",
			AllowedCountries: models.JSON("[]"), AllowedCities: models.JSON("[]"),
		},
		retailService,
	}

	for i := range defaults {
		db.Create(&defaults[i])
	}

	// Log seed count so admin knows
	finalCount, _ := strconv.Atoi("7")
	_ = finalCount
}
