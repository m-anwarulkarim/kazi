package admin

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

type BrandRow struct {
	ID        uuid.UUID `json:"id" gorm:"column:id"`
	Name      string    `json:"name" gorm:"column:name"`
	Slug      string    `json:"slug" gorm:"column:slug"`
	LogoURL   *string   `json:"logo_url,omitempty" gorm:"column:logo_url"`
	IsActive  bool      `json:"is_active" gorm:"column:is_active"`
	CreatedAt time.Time `json:"created_at" gorm:"column:created_at"`
}

var brandSlugNonAlnum = regexp.MustCompile(`[^a-z0-9]+`)

func slugifyBrand(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	s = brandSlugNonAlnum.ReplaceAllString(s, "-")
	return strings.Trim(s, "-")
}

// ListBrands handles GET /api/v1/admin/catalog/brands?q=...
func (h *AdminHandler) ListBrands(w http.ResponseWriter, r *http.Request) {
	db := h.service.GetDB()
	if db == nil {
		response.Success(w, http.StatusOK, "Brands", []BrandRow{})
		return
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	var rows []BrandRow
	tx := db.WithContext(r.Context()).Table("brands").Where("is_active = true")
	if q != "" {
		like := "%" + q + "%"
		tx = tx.Where("name ILIKE ? OR slug ILIKE ?", like, like)
	}
	if err := tx.Order("name ASC").Limit(200).Find(&rows).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load brands")
		return
	}
	if rows == nil {
		rows = []BrandRow{}
	}
	response.Success(w, http.StatusOK, "Brands", rows)
}

// CreateBrand handles POST /api/v1/admin/catalog/brands
func (h *AdminHandler) CreateBrand(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name    string  `json:"name"`
		LogoURL *string `json:"logo_url,omitempty"`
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

	db := h.service.GetDB()
	var existing BrandRow
	if err := db.WithContext(r.Context()).Table("brands").Where("slug = ?", slug).First(&existing).Error; err == nil && existing.ID != uuid.Nil {
		response.Success(w, http.StatusOK, "Brand already exists", existing)
		return
	}

	created := BrandRow{
		ID:        uuid.New(),
		Name:      name,
		Slug:      slug,
		LogoURL:   req.LogoURL,
		IsActive:  true,
		CreatedAt: time.Now().UTC(),
	}
	if err := db.WithContext(r.Context()).Exec(`
		INSERT INTO brands (id, name, slug, logo_url, is_active, created_at, updated_at)
		VALUES (?, ?, ?, ?, true, now(), now())
		ON CONFLICT (slug) DO UPDATE SET name = EXCLUDED.name, is_active = true, updated_at = now()
	`, created.ID, created.Name, created.Slug, created.LogoURL).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to create brand")
		return
	}
	_ = db.WithContext(r.Context()).Table("brands").Where("slug = ?", slug).First(&created).Error
	response.Success(w, http.StatusCreated, "Brand created", created)
}
