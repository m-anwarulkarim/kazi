package platform

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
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
		// Auto-migrate the table
		h.db.AutoMigrate(&models.ServiceItem{})
		seedDefaultServices(h.db)
	}

	// Public (no auth required) — homepage & navbar fetch these
	r.Get("/services/items", h.ListPublicServices)

	// Admin routes
	r.Group(func(p chi.Router) {
		p.Use(authMw)
		p.Get("/admin/services", h.AdminListServices)
		p.Post("/admin/services", h.AdminCreateService)
		p.Put("/admin/services/{id}", h.AdminUpdateService)
		p.Delete("/admin/services/{id}", h.AdminDeleteService)
		p.Put("/admin/services/reorder", h.AdminReorderServices)
		p.Patch("/admin/services/{id}/toggle", h.AdminToggleService)
	})
}

// ──── Public Endpoint ────────────────────────────────────────────────────────

func (h *Handler) ListPublicServices(w http.ResponseWriter, r *http.Request) {
	section := r.URL.Query().Get("section") // "local", "global", "both", or empty=all active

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

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    items,
	})
}

// ──── Admin Endpoints ────────────────────────────────────────────────────────

func (h *Handler) AdminListServices(w http.ResponseWriter, r *http.Request) {
	var items []models.ServiceItem
	if err := h.db.Order("sort_order ASC, created_at ASC").Find(&items).Error; err != nil {
		http.Error(w, `{"error":"failed to load services"}`, 500)
		return
	}

	w.Header().Set("Content-Type", "application/json")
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
	var count int64
	db.Model(&models.ServiceItem{}).Count(&count)
	if count > 0 {
		return
	}

	defaults := []models.ServiceItem{
		{
			Slug: "food", Title: "Food", TitleBn: "খাবার",
			Subtitle: "Top restaurants delivered hot in 30 mins", SubtitleBn: "৩০ মিনিটে গরম খাবার ডেলিভারি",
			Icon: "UtensilsCrossed", Href: "/food", HrefGlobal: "/food?mode=global",
			Badge: "Popular", BadgeBn: "জনপ্রিয়",
			Accent: "dark:from-emerald-500/20 dark:to-teal-500/5 dark:border-emerald-500/20 dark:hover:border-[#00EB79]/60",
			AccentGlobal: "from-blue-500/10 to-cyan-500/5 border-blue-500/20 hover:border-blue-500/50",
			SortOrder: 0, IsActive: true, IsGlobal: true, Section: "both",
			GlobalDesc: "Order specialty food from merchants worldwide", GlobalDescBn: "বিশ্বব্যাপী বিশেষ খাবার অর্ডার করুন",
		},
		{
			Slug: "rides", Title: "Rides", TitleBn: "রাইডস",
			Subtitle: "Bike & car comfort rides across the city", SubtitleBn: "শহর জুড়ে বাইক ও কার রাইড",
			Icon: "Car", Href: "/rides", HrefGlobal: "/rides?mode=global",
			Badge: "Live GPS", BadgeBn: "লাইভ GPS",
			Accent: "dark:from-cyan-500/20 dark:to-emerald-500/5 dark:border-cyan-500/20 dark:hover:border-[#00EB79]/60",
			AccentGlobal: "from-purple-500/10 to-indigo-500/5 border-purple-500/20 hover:border-purple-500/50",
			SortOrder: 1, IsActive: true, IsGlobal: true, Section: "both",
			GlobalDesc: "Book rides in 100+ cities worldwide", GlobalDescBn: "বিশ্বব্যাপী ১০০+ শহরে রাইড বুক করুন",
		},
		{
			Slug: "turbo-mart", Title: "Turbo Mart", TitleBn: "টার্বো মার্ট",
			Subtitle: "Daily groceries & essentials in 15 mins", SubtitleBn: "১৫ মিনিটে দৈনন্দিন মুদি ও নিত্যপ্রয়োজনীয়",
			Icon: "Zap", Href: "/turbo-mart", HrefGlobal: "/turbo-mart?mode=global",
			Badge: "15 min", BadgeBn: "১৫ মি.",
			Accent: "dark:from-lime-500/20 dark:to-emerald-500/5 dark:border-lime-500/20 dark:hover:border-[#00EB79]/60",
			AccentGlobal: "from-lime-500/10 to-green-500/5 border-lime-500/20 hover:border-lime-500/50",
			SortOrder: 2, IsActive: true, IsGlobal: true, Section: "both",
			GlobalDesc: "Shop groceries from international stores", GlobalDescBn: "আন্তর্জাতিক স্টোর থেকে গ্রোসারি শপিং",
		},
		{
			Slug: "parcel", Title: "Parcel", TitleBn: "পার্সেল",
			Subtitle: "Instant door-to-door city courier", SubtitleBn: "তাৎক্ষণিক ডোর-টু-ডোর কুরিয়ার",
			Icon: "Package", Href: "/parcel", HrefGlobal: "/parcel?mode=global",
			Badge: "", BadgeBn: "",
			Accent: "dark:from-teal-500/20 dark:to-emerald-500/5 dark:border-teal-500/20 dark:hover:border-[#00EB79]/60",
			AccentGlobal: "from-teal-500/10 to-emerald-500/5 border-teal-500/20 hover:border-teal-500/50",
			SortOrder: 3, IsActive: true, IsGlobal: true, Section: "both",
			GlobalDesc: "Send parcels internationally", GlobalDescBn: "আন্তর্জাতিকভাবে পার্সেল পাঠান",
		},
		{
			Slug: "pharmacy", Title: "Pharmacy", TitleBn: "ফার্মেসি",
			Subtitle: "24/7 authentic medicines & healthcare", SubtitleBn: "২৪/৭ আসল ওষুধ ও স্বাস্থ্যসেবা",
			Icon: "HeartPulse", Href: "/pharmacy",
			Badge: "24/7", BadgeBn: "২৪/৭",
			Accent: "dark:from-emerald-500/20 dark:to-green-500/5 dark:border-emerald-500/20 dark:hover:border-[#00EB79]/60",
			SortOrder: 4, IsActive: true, IsGlobal: false, Section: "local",
		},
		{
			Slug: "kazi-pay", Title: "KAZI Pay", TitleBn: "কাজি পে",
			Subtitle: "Instant wallet, bills, rewards & cashback", SubtitleBn: "তাৎক্ষণিক ওয়ালেট, বিল, রিওয়ার্ড ও ক্যাশব্যাক",
			Icon: "Wallet", Href: "/wallet",
			Badge: "", BadgeBn: "",
			Accent: "dark:from-emerald-500/20 dark:to-cyan-500/5 dark:border-emerald-500/20 dark:hover:border-[#00EB79]/60",
			SortOrder: 5, IsActive: true, IsGlobal: false, Section: "local",
		},
	}

	for i := range defaults {
		db.Create(&defaults[i])
	}

	// Log seed count so admin knows
	finalCount, _ := strconv.Atoi("6")
	_ = finalCount
}
