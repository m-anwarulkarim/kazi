package admin

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

type BrandRow struct {
	ID           uuid.UUID `json:"id" gorm:"column:id"`
	Name         string    `json:"name" gorm:"column:name"`
	Slug         string    `json:"slug" gorm:"column:slug"`
	LogoURL      *string   `json:"logo_url,omitempty" gorm:"column:logo_url"`
	VerticalSlug string    `json:"vertical_slug" gorm:"column:vertical_slug"`
	IsActive     bool      `json:"is_active" gorm:"column:is_active"`
	ProductCount int64     `json:"product_count" gorm:"column:product_count"`
	CreatedAt    time.Time `json:"created_at" gorm:"column:created_at"`
}

var brandSlugNonAlnum = regexp.MustCompile(`[^a-z0-9]+`)

func slugifyBrand(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	s = brandSlugNonAlnum.ReplaceAllString(s, "-")
	return strings.Trim(s, "-")
}

func normalizeBrandVertical(raw string) string {
	v := strings.ToLower(strings.TrimSpace(raw))
	v = strings.ReplaceAll(v, "-", "_")
	switch v {
	case "", "all", "global":
		return v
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

// ListBrands handles GET /api/v1/admin/catalog/brands?q=...&vertical=...&include_inactive=1
func (h *AdminHandler) ListBrands(w http.ResponseWriter, r *http.Request) {
	db := h.service.GetDB()
	if db == nil {
		response.Success(w, http.StatusOK, "Brands", []BrandRow{})
		return
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	vertical := normalizeBrandVertical(r.URL.Query().Get("vertical"))
	includeInactive := r.URL.Query().Get("include_inactive") == "1" || strings.EqualFold(r.URL.Query().Get("include_inactive"), "true")

	var rows []BrandRow
	tx := db.WithContext(r.Context()).
		Table("brands b").
		Select(`b.id, b.name, b.slug, b.logo_url, b.vertical_slug, b.is_active, b.created_at,
			(SELECT COUNT(*)::bigint FROM products p WHERE p.brand_id = b.id AND p.deleted_at IS NULL AND p.archived_at IS NULL) AS product_count`)
	if !includeInactive {
		tx = tx.Where("b.is_active = true")
	}
	if vertical == "global" {
		tx = tx.Where("COALESCE(b.vertical_slug, '') = ''")
	} else if vertical == "retail" {
		tx = tx.Where(
			"COALESCE(b.vertical_slug, '') = '' OR LOWER(b.vertical_slug) IN ?",
			[]string{"retail", "fashion", "electronics", "beauty_cosmetics", "hardware_tools", "flowers_gifts", "pet_supplies", "books_stationery"},
		)
	} else if vertical != "" && vertical != "all" {
		tx = tx.Where("COALESCE(b.vertical_slug, '') = '' OR LOWER(b.vertical_slug) = ?", vertical)
	}
	if q != "" {
		like := "%" + q + "%"
		tx = tx.Where("b.name ILIKE ? OR b.slug ILIKE ?", like, like)
	}
	if err := tx.Order("b.name ASC").Limit(500).Find(&rows).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load brands")
		return
	}
	if rows == nil {
		rows = []BrandRow{}
	}
	response.Success(w, http.StatusOK, "Brands", rows)
}

// GetBrandByID handles GET /api/v1/admin/catalog/brands/{id}
func (h *AdminHandler) GetBrandByID(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid brand ID")
		return
	}
	db := h.service.GetDB()
	var row BrandRow
	if err := db.WithContext(r.Context()).
		Table("brands b").
		Select(`b.id, b.name, b.slug, b.logo_url, b.vertical_slug, b.is_active, b.created_at,
			(SELECT COUNT(*)::bigint FROM products p WHERE p.brand_id = b.id AND p.deleted_at IS NULL AND p.archived_at IS NULL) AS product_count`).
		Where("b.id = ?", id).
		First(&row).Error; err != nil {
		response.Error(w, http.StatusNotFound, "Brand not found")
		return
	}
	response.Success(w, http.StatusOK, "Brand retrieved", row)
}

// CreateBrand handles POST /api/v1/admin/catalog/brands
func (h *AdminHandler) CreateBrand(w http.ResponseWriter, r *http.Request) {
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
	slug := slugifyBrand(name)
	if slug == "" {
		response.Error(w, http.StatusBadRequest, "Invalid brand name")
		return
	}
	vSlug := normalizeBrandVertical(req.VerticalSlug)
	if vSlug == "all" || vSlug == "global" {
		vSlug = ""
	}

	db := h.service.GetDB()
	var existing BrandRow
	if err := db.WithContext(r.Context()).Table("brands").Where("slug = ?", slug).First(&existing).Error; err == nil && existing.ID != uuid.Nil {
		response.Success(w, http.StatusOK, "Brand already exists", existing)
		return
	}

	created := BrandRow{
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

// UpdateBrand handles PUT /api/v1/admin/catalog/brands/{id}
func (h *AdminHandler) UpdateBrand(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid brand ID")
		return
	}
	var req struct {
		Name         *string `json:"name,omitempty"`
		LogoURL      *string `json:"logo_url,omitempty"`
		VerticalSlug *string `json:"vertical_slug,omitempty"`
		IsActive     *bool   `json:"is_active,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	updates := map[string]interface{}{"updated_at": time.Now().UTC()}
	if req.Name != nil {
		trimmed := strings.TrimSpace(*req.Name)
		if len(trimmed) < 2 || len(trimmed) > 120 {
			response.Error(w, http.StatusBadRequest, "Brand name must be between 2 and 120 characters")
			return
		}
		updates["name"] = trimmed
	}
	if req.LogoURL != nil {
		trimmedLogo := strings.TrimSpace(*req.LogoURL)
		if trimmedLogo == "" {
			updates["logo_url"] = nil
		} else {
			updates["logo_url"] = trimmedLogo
		}
	}
	if req.VerticalSlug != nil {
		v := normalizeBrandVertical(*req.VerticalSlug)
		if v == "all" || v == "global" {
			v = ""
		}
		updates["vertical_slug"] = v
	}
	if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
	}
	db := h.service.GetDB()
	res := db.WithContext(r.Context()).Table("brands").Where("id = ?", id).Updates(updates)
	if res.Error != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to update brand")
		return
	}
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Brand not found")
		return
	}
	var updated BrandRow
	if err := db.WithContext(r.Context()).
		Table("brands b").
		Select(`b.id, b.name, b.slug, b.logo_url, b.vertical_slug, b.is_active, b.created_at,
			(SELECT COUNT(*)::bigint FROM products p WHERE p.brand_id = b.id AND p.deleted_at IS NULL AND p.archived_at IS NULL) AS product_count`).
		Where("b.id = ?", id).
		First(&updated).Error; err != nil {
		response.Error(w, http.StatusNotFound, "Brand not found")
		return
	}
	response.Success(w, http.StatusOK, "Brand updated", updated)
}

// DeleteBrand handles DELETE /api/v1/admin/catalog/brands/{id}
func (h *AdminHandler) DeleteBrand(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid brand ID")
		return
	}
	db := h.service.GetDB()
	res := db.WithContext(r.Context()).Table("brands").Where("id = ?", id).Delete(nil)
	if res.Error != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to delete brand")
		return
	}
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Brand not found")
		return
	}
	response.Success(w, http.StatusOK, "Brand deleted", map[string]string{"id": id.String()})
}
