package restaurant

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

type merchantBrandRow struct {
	ID        uuid.UUID `json:"id" gorm:"column:id"`
	Name      string    `json:"name" gorm:"column:name"`
	Slug      string    `json:"slug" gorm:"column:slug"`
	LogoURL   *string   `json:"logo_url,omitempty" gorm:"column:logo_url"`
	IsActive  bool      `json:"is_active" gorm:"column:is_active"`
	CreatedAt time.Time `json:"created_at" gorm:"column:created_at"`
}

var merchantBrandSlugRe = regexp.MustCompile(`[^a-z0-9]+`)

func slugifyMerchantBrand(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	s = merchantBrandSlugRe.ReplaceAllString(s, "-")
	return strings.Trim(s, "-")
}

// ListMyBrands handles GET /api/v1/restaurants/my/brands?q=...
func (h *RestaurantHandler) ListMyBrands(w http.ResponseWriter, r *http.Request) {
	db := h.service.GetDB()
	if db == nil {
		response.Success(w, http.StatusOK, "Brands", []merchantBrandRow{})
		return
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	var rows []merchantBrandRow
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
		rows = []merchantBrandRow{}
	}
	response.Success(w, http.StatusOK, "Brands", rows)
}

// CreateMyBrand handles POST /api/v1/restaurants/my/brands
func (h *RestaurantHandler) CreateMyBrand(w http.ResponseWriter, r *http.Request) {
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
	slug := slugifyMerchantBrand(name)
	if slug == "" {
		response.Error(w, http.StatusBadRequest, "Invalid brand name")
		return
	}

	db := h.service.GetDB()
	var existing merchantBrandRow
	if err := db.WithContext(r.Context()).Table("brands").Where("slug = ?", slug).First(&existing).Error; err == nil && existing.ID != uuid.Nil {
		response.Success(w, http.StatusOK, "Brand already exists", existing)
		return
	}

	created := merchantBrandRow{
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
