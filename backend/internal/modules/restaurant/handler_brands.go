package restaurant

import (
	"context"
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

type merchantBrandRow struct {
	ID           uuid.UUID `json:"id" gorm:"column:id"`
	Name         string    `json:"name" gorm:"column:name"`
	Slug         string    `json:"slug" gorm:"column:slug"`
	LogoURL      *string   `json:"logo_url,omitempty" gorm:"column:logo_url"`
	VerticalSlug string    `json:"vertical_slug" gorm:"column:vertical_slug"`
	IsActive     bool      `json:"is_active" gorm:"column:is_active"`
	CreatedAt    time.Time `json:"created_at" gorm:"column:created_at"`
}

var merchantBrandSlugRe = regexp.MustCompile(`[^a-z0-9]+`)

func slugifyMerchantBrand(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	s = merchantBrandSlugRe.ReplaceAllString(s, "-")
	return strings.Trim(s, "-")
}

func normalizeMerchantBrandVertical(raw string) string {
	v := strings.ToLower(strings.TrimSpace(raw))
	v = strings.ReplaceAll(v, "-", "_")
	switch v {
	case "", "all", "global":
		return ""
	case "restaurant", "cloud_kitchen", "bakery", "cafe", "cafe_tea", "fast_food", "sweet_shop", "dining", "dine_in", "catering":
		return "food"
	case "grocery", "supermarket", "super_store", "superstore", "mart", "convenience_store", "corner_shop", "pound_store", "fresh_market", "meat_fish":
		return "grocery_mart"
	case "medicine", "healthcare":
		return "pharmacy"
	default:
		return v
	}
}

func (h *RestaurantHandler) resolveMerchantVerticalSlugs(ctx context.Context, r *http.Request) []string {
	seen := map[string]bool{}
	add := func(raw string) {
		n := normalizeMerchantBrandVertical(raw)
		if n != "" && !seen[n] {
			seen[n] = true
		}
	}

	if qv := strings.TrimSpace(r.URL.Query().Get("vertical")); qv != "" {
		add(qv)
	}

	userID := middleware.GetUserID(r)
	db := h.service.GetDB()
	if userID != uuid.Nil && db != nil {
		if access, err := h.service.ResolveMerchantAccess(ctx, userID); err == nil && access != nil && access.MerchantID != uuid.Nil {
			var btype string
			_ = db.WithContext(ctx).Table("merchants").Select("COALESCE(business_type, '')").Where("id = ?", access.MerchantID).Scan(&btype).Error
			if btype != "" {
				add(btype)
			}
			var svcSlugs []string
			_ = db.WithContext(ctx).Raw(`
				SELECT DISTINCT COALESCE(v.slug, s.slug, '')
				FROM merchant_services ms
				JOIN services s ON s.id = ms.service_id
				LEFT JOIN verticals v ON v.id = s.vertical_id
				WHERE ms.merchant_id = ?
			`, access.MerchantID).Scan(&svcSlugs).Error
			for _, s := range svcSlugs {
				add(s)
			}
		}
	}

	out := make([]string, 0, len(seen))
	for k := range seen {
		out = append(out, k)
	}
	return out
}

// ListMyBrands handles GET /api/v1/restaurants/my/brands?q=...&vertical=...
func (h *RestaurantHandler) ListMyBrands(w http.ResponseWriter, r *http.Request) {
	db := h.service.GetDB()
	if db == nil {
		response.Success(w, http.StatusOK, "Brands", []merchantBrandRow{})
		return
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	verticals := h.resolveMerchantVerticalSlugs(r.Context(), r)

	var rows []merchantBrandRow
	tx := db.WithContext(r.Context()).Table("brands").Where("is_active = true")
	if len(verticals) > 0 {
		tx = tx.Where("COALESCE(vertical_slug, '') = '' OR LOWER(vertical_slug) IN ?", verticals)
	}
	if q != "" {
		like := "%" + q + "%"
		tx = tx.Where("name ILIKE ? OR slug ILIKE ?", like, like)
	}
	if err := tx.Order("name ASC").Limit(200).Find(&rows).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load brands")
		return
	}
	if rows == nil {
		rows = []merchantBrandRow{}
	}
	response.Success(w, http.StatusOK, "Brands", rows)
}

// CreateMyBrand handles POST /api/v1/restaurants/my/brands
func (h *RestaurantHandler) CreateMyBrand(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name         string  `json:"name"`
		LogoURL      *string `json:"logo_url,omitempty"`
		VerticalSlug string  `json:"vertical_slug,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	name := strings.TrimSpace(req.Name)
	if len(name) < 2 || len(name) > 120 {
		response.Error(w, http.StatusBadRequest, "Brand name must be between 2 and 120 characters")
		return
	}
	slug := slugifyMerchantBrand(name)
	if slug == "" {
		response.Error(w, http.StatusBadRequest, "Invalid brand name")
		return
	}

	vSlug := normalizeMerchantBrandVertical(req.VerticalSlug)
	if vSlug == "" {
		if resolved := h.resolveMerchantVerticalSlugs(r.Context(), r); len(resolved) > 0 {
			vSlug = resolved[0]
		}
	}

	db := h.service.GetDB()
	var existing merchantBrandRow
	if err := db.WithContext(r.Context()).Table("brands").Where("slug = ?", slug).First(&existing).Error; err == nil && existing.ID != uuid.Nil {
		response.Success(w, http.StatusOK, "Brand already exists", existing)
		return
	}

	created := merchantBrandRow{
		ID:           uuid.New(),
		Name:         name,
		Slug:         slug,
		LogoURL:      req.LogoURL,
		VerticalSlug: vSlug,
		IsActive:     true,
		CreatedAt:    time.Now().UTC(),
	}
	if err := db.WithContext(r.Context()).Exec(`
		INSERT INTO brands (id, name, slug, logo_url, vertical_slug, is_active, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, true, now(), now())
		ON CONFLICT (slug) DO UPDATE SET
			name = EXCLUDED.name,
			vertical_slug = CASE WHEN brands.vertical_slug = '' THEN EXCLUDED.vertical_slug ELSE brands.vertical_slug END,
			is_active = true,
			updated_at = now()
	`, created.ID, created.Name, created.Slug, created.LogoURL, created.VerticalSlug).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to create brand")
		return
	}
	_ = db.WithContext(r.Context()).Table("brands").Where("slug = ?", slug).First(&created).Error
	response.Success(w, http.StatusCreated, "Brand created", created)
}
