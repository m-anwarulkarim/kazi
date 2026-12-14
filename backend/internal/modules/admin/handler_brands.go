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
	"github.com/lib/pq"
)

type BrandRow struct {
	ID              uuid.UUID      `json:"id" gorm:"column:id"`
	Name            string         `json:"name" gorm:"column:name"`
	Slug            string         `json:"slug" gorm:"column:slug"`
	LogoURL         *string        `json:"logo_url,omitempty" gorm:"column:logo_url"`
	VerticalSlug    string         `json:"vertical_slug" gorm:"column:vertical_slug"`
	VerticalSlugs   pq.StringArray `json:"vertical_slugs" gorm:"column:vertical_slugs;type:text[]"`
	Status          string         `json:"status" gorm:"column:status"`
	IsActive        bool           `json:"is_active" gorm:"column:is_active"`
	MetaTitle       *string        `json:"meta_title,omitempty" gorm:"column:meta_title"`
	MetaDescription *string        `json:"meta_description,omitempty" gorm:"column:meta_description"`
	MetaKeywords    pq.StringArray `json:"meta_keywords" gorm:"column:meta_keywords;type:text[]"`
	ProductCount    int64          `json:"product_count" gorm:"column:product_count"`
	CreatedAt       time.Time      `json:"created_at" gorm:"column:created_at"`
}

const brandSelectSQL = `b.id, b.name, b.slug, b.logo_url, b.vertical_slug, b.vertical_slugs, b.status, b.is_active,
	b.meta_title, b.meta_description, b.meta_keywords, b.created_at,
	(SELECT COUNT(*)::bigint FROM products p WHERE p.brand_id = b.id AND p.deleted_at IS NULL AND p.archived_at IS NULL) AS product_count`

func normalizeBrandRowSlices(row *BrandRow) {
	if row.VerticalSlugs == nil {
		row.VerticalSlugs = pq.StringArray{}
	}
	if row.MetaKeywords == nil {
		row.MetaKeywords = pq.StringArray{}
	}
	if row.Status == "" {
		if row.IsActive {
			row.Status = "active"
		} else {
			row.Status = "inactive"
		}
	}
}

func normalizeBrandStatus(raw string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "pending", "active", "inactive", "suspended":
		return strings.ToLower(strings.TrimSpace(raw)), true
	default:
		return "", false
	}
}

func normalizeBrandVerticalSlugs(slugs []string, legacySingle string) (pq.StringArray, string) {
	seen := map[string]bool{}
	out := pq.StringArray{}
	add := func(raw string) {
		n := normalizeBrandVertical(raw)
		if n == "" || n == "all" || n == "global" {
			seen["all"] = true
			return
		}
		if !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	for _, s := range slugs {
		add(s)
	}
	if len(slugs) == 0 && strings.TrimSpace(legacySingle) != "" {
		add(legacySingle)
	}
	if seen["all"] || len(out) == 0 {
		return pq.StringArray{"all"}, ""
	}
	return out, out[0]
}

func normalizeSEOKeywords(in []string) pq.StringArray {
	seen := map[string]bool{}
	out := pq.StringArray{}
	for _, raw := range in {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}
		key := strings.ToLower(trimmed)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, trimmed)
	}
	return out
}

func trimOptionalString(p *string) *string {
	if p == nil {
		return nil
	}
	t := strings.TrimSpace(*p)
	if t == "" {
		return nil
	}
	return &t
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

// ListBrands handles GET /api/v1/admin/catalog/brands?q=...&vertical=...&status=...&include_inactive=1
func (h *AdminHandler) ListBrands(w http.ResponseWriter, r *http.Request) {
	db := h.service.GetDB()
	if db == nil {
		response.Success(w, http.StatusOK, "Brands", []BrandRow{})
		return
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	vertical := normalizeBrandVertical(r.URL.Query().Get("vertical"))
	statusParam := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("status")))
	includeInactive := r.URL.Query().Get("include_inactive") == "1" || strings.EqualFold(r.URL.Query().Get("include_inactive"), "true")

	var rows []BrandRow
	tx := db.WithContext(r.Context()).
		Table("brands b").
		Select(brandSelectSQL)

	if statusParam != "" && statusParam != "all" {
		if validStatus, ok := normalizeBrandStatus(statusParam); ok {
			tx = tx.Where("b.status = ?", validStatus)
		}
	} else if statusParam == "" && !includeInactive {
		tx = tx.Where("b.is_active = true AND b.status = 'active'")
	}

	if vertical == "global" {
		tx = tx.Where("('all' = ANY(b.vertical_slugs) OR COALESCE(b.vertical_slug, '') = '')")
	} else if vertical == "retail" {
		retailSlugs := pq.Array([]string{"retail", "fashion", "electronics", "beauty_cosmetics", "hardware_tools", "flowers_gifts", "pet_supplies", "books_stationery"})
		tx = tx.Where("('all' = ANY(b.vertical_slugs) OR b.vertical_slugs && ? OR COALESCE(b.vertical_slug, '') = '')", retailSlugs)
	} else if vertical != "" && vertical != "all" {
		tx = tx.Where("('all' = ANY(b.vertical_slugs) OR ? = ANY(b.vertical_slugs) OR COALESCE(b.vertical_slug, '') = '')", vertical)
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
	for i := range rows {
		normalizeBrandRowSlices(&rows[i])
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
		Select(brandSelectSQL).
		Where("b.id = ?", id).
		First(&row).Error; err != nil {
		response.Error(w, http.StatusNotFound, "Brand not found")
		return
	}
	normalizeBrandRowSlices(&row)
	response.Success(w, http.StatusOK, "Brand retrieved", row)
}

// CreateBrand handles POST /api/v1/admin/catalog/brands
func (h *AdminHandler) CreateBrand(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name            string   `json:"name"`
		Slug            *string  `json:"slug,omitempty"`
		LogoURL         *string  `json:"logo_url,omitempty"`
		VerticalSlug    string   `json:"vertical_slug,omitempty"`
		VerticalSlugs   []string `json:"vertical_slugs,omitempty"`
		Status          string   `json:"status,omitempty"`
		IsActive        *bool    `json:"is_active,omitempty"`
		MetaTitle       *string  `json:"meta_title,omitempty"`
		MetaDescription *string  `json:"meta_description,omitempty"`
		MetaKeywords    []string `json:"meta_keywords,omitempty"`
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
	rawSlug := name
	if req.Slug != nil && strings.TrimSpace(*req.Slug) != "" {
		rawSlug = *req.Slug
	}
	slug := slugifyBrand(rawSlug)
	if slug == "" {
		response.Error(w, http.StatusBadRequest, "Invalid brand name")
		return
	}

	vSlugs, primaryVertical := normalizeBrandVerticalSlugs(req.VerticalSlugs, req.VerticalSlug)

	// Default status = "pending" (is_active = false) unless Admin explicitly sets status or is_active = true
	status := "pending"
	if req.Status != "" {
		st, ok := normalizeBrandStatus(req.Status)
		if !ok {
			response.Error(w, http.StatusBadRequest, "Invalid brand status (must be pending, active, inactive, or suspended)")
			return
		}
		status = st
	} else if req.IsActive != nil && *req.IsActive {
		status = "active"
	}
	isActive := status == "active"

	metaTitle := trimOptionalString(req.MetaTitle)
	metaDesc := trimOptionalString(req.MetaDescription)
	metaKeywords := normalizeSEOKeywords(req.MetaKeywords)
	logoURL := trimOptionalString(req.LogoURL)

	db := h.service.GetDB()
	var existing BrandRow
	if err := db.WithContext(r.Context()).Table("brands b").Select(brandSelectSQL).Where("b.slug = ?", slug).First(&existing).Error; err == nil && existing.ID != uuid.Nil {
		normalizeBrandRowSlices(&existing)
		response.Success(w, http.StatusOK, "Brand already exists", existing)
		return
	}

	newID := uuid.New()
	if err := db.WithContext(r.Context()).Exec(`
		INSERT INTO brands (
			id, name, slug, logo_url, vertical_slug, vertical_slugs,
			status, is_active, meta_title, meta_description, meta_keywords,
			created_at, updated_at
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, now(), now())
		ON CONFLICT (slug) DO UPDATE SET
			name = EXCLUDED.name,
			logo_url = COALESCE(EXCLUDED.logo_url, brands.logo_url),
			vertical_slug = EXCLUDED.vertical_slug,
			vertical_slugs = EXCLUDED.vertical_slugs,
			status = EXCLUDED.status,
			is_active = EXCLUDED.is_active,
			meta_title = COALESCE(EXCLUDED.meta_title, brands.meta_title),
			meta_description = COALESCE(EXCLUDED.meta_description, brands.meta_description),
			meta_keywords = EXCLUDED.meta_keywords,
			updated_at = now()
	`, newID, name, slug, logoURL, primaryVertical, pq.Array(vSlugs), status, isActive, metaTitle, metaDesc, pq.Array(metaKeywords)).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to create brand")
		return
	}
	var created BrandRow
	_ = db.WithContext(r.Context()).Table("brands b").Select(brandSelectSQL).Where("b.slug = ?", slug).First(&created).Error
	normalizeBrandRowSlices(&created)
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
		Name            *string   `json:"name,omitempty"`
		Slug            *string   `json:"slug,omitempty"`
		LogoURL         *string   `json:"logo_url,omitempty"`
		VerticalSlug    *string   `json:"vertical_slug,omitempty"`
		VerticalSlugs   *[]string `json:"vertical_slugs,omitempty"`
		Status          *string   `json:"status,omitempty"`
		IsActive        *bool     `json:"is_active,omitempty"`
		MetaTitle       *string   `json:"meta_title,omitempty"`
		MetaDescription *string   `json:"meta_description,omitempty"`
		MetaKeywords    *[]string `json:"meta_keywords,omitempty"`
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
	if req.Slug != nil {
		if s := slugifyBrand(*req.Slug); s != "" {
			updates["slug"] = s
		}
	}
	if req.LogoURL != nil {
		trimmedLogo := strings.TrimSpace(*req.LogoURL)
		if trimmedLogo == "" {
			updates["logo_url"] = nil
		} else {
			updates["logo_url"] = trimmedLogo
		}
	}
	if req.VerticalSlugs != nil {
		vSlugs, primaryVertical := normalizeBrandVerticalSlugs(*req.VerticalSlugs, "")
		updates["vertical_slugs"] = pq.Array(vSlugs)
		updates["vertical_slug"] = primaryVertical
	} else if req.VerticalSlug != nil {
		vSlugs, primaryVertical := normalizeBrandVerticalSlugs(nil, *req.VerticalSlug)
		updates["vertical_slugs"] = pq.Array(vSlugs)
		updates["vertical_slug"] = primaryVertical
	}
	if req.Status != nil {
		st, ok := normalizeBrandStatus(*req.Status)
		if !ok {
			response.Error(w, http.StatusBadRequest, "Invalid brand status (must be pending, active, inactive, or suspended)")
			return
		}
		updates["status"] = st
		updates["is_active"] = st == "active"
	} else if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
		if *req.IsActive {
			updates["status"] = "active"
		} else {
			updates["status"] = "inactive"
		}
	}
	if req.MetaTitle != nil {
		updates["meta_title"] = trimOptionalString(req.MetaTitle)
	}
	if req.MetaDescription != nil {
		updates["meta_description"] = trimOptionalString(req.MetaDescription)
	}
	if req.MetaKeywords != nil {
		updates["meta_keywords"] = pq.Array(normalizeSEOKeywords(*req.MetaKeywords))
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
		Select(brandSelectSQL).
		Where("b.id = ?", id).
		First(&updated).Error; err != nil {
		response.Error(w, http.StatusNotFound, "Brand not found")
		return
	}
	normalizeBrandRowSlices(&updated)
	response.Success(w, http.StatusOK, "Brand updated", updated)
}

// UpdateBrandStatus handles PATCH /api/v1/admin/catalog/brands/{id}/status
func (h *AdminHandler) UpdateBrandStatus(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid brand ID")
		return
	}
	var req struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	st, ok := normalizeBrandStatus(req.Status)
	if !ok {
		response.Error(w, http.StatusBadRequest, "Invalid brand status (must be pending, active, inactive, or suspended)")
		return
	}
	db := h.service.GetDB()
	res := db.WithContext(r.Context()).Table("brands").Where("id = ?", id).Updates(map[string]interface{}{
		"status":     st,
		"is_active":  st == "active",
		"updated_at": time.Now().UTC(),
	})
	if res.Error != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to update brand status")
		return
	}
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Brand not found")
		return
	}
	var updated BrandRow
	if err := db.WithContext(r.Context()).
		Table("brands b").
		Select(brandSelectSQL).
		Where("b.id = ?", id).
		First(&updated).Error; err != nil {
		response.Error(w, http.StatusNotFound, "Brand not found")
		return
	}
	normalizeBrandRowSlices(&updated)
	response.Success(w, http.StatusOK, "Brand status updated", updated)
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
