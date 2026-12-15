package platform

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/shared/localize"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

// CatalogFilter represents an admin-managed dynamic filter shown across storefronts (optionally scoped by vertical).
type CatalogFilter struct {
	ID           uuid.UUID   `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Slug         string      `gorm:"size:60;uniqueIndex;not null" json:"slug"`
	Label        string      `gorm:"size:100;not null" json:"label"`
	LabelBn      string      `gorm:"size:100" json:"label_bn"`
	FilterType   string      `gorm:"size:30;default:'dietary'" json:"filter_type"` // dietary | attribute | sort
	TagValue        string           `gorm:"size:80;not null" json:"tag_value"`
	IconName        string           `gorm:"size:50;default:'sparkles'" json:"icon_name"`
	ImageURL        string           `gorm:"size:500;column:image_url" json:"image_url,omitempty"`
	VerticalSlug    string           `gorm:"size:60;default:''" json:"vertical_slug"` // '' = Global (all verticals)
	Translations    models.JSON      `gorm:"type:jsonb;default:'{}'" json:"translations,omitempty"`
	MetaTitle       string           `gorm:"size:160;column:meta_title" json:"meta_title,omitempty"`
	MetaDescription string           `gorm:"type:text;column:meta_description" json:"meta_description,omitempty"`
	MetaKeywords    models.StringArr `gorm:"type:text[];column:meta_keywords;default:'{}'" json:"meta_keywords,omitempty"`
	SortOrder       int              `gorm:"default:0" json:"sort_order"`
	IsActive     bool        `gorm:"default:true" json:"is_active"`
	CreatedAt    time.Time   `json:"created_at"`
	UpdatedAt    time.Time   `json:"updated_at"`
}

func (CatalogFilter) TableName() string { return "catalog_filters" }

type ProductUnitGroup struct {
	ID           uuid.UUID     `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Slug         string        `gorm:"size:60;uniqueIndex;not null" json:"slug"`
	Name         string        `gorm:"size:100;not null" json:"name"`
	NameBn       string        `gorm:"size:100" json:"name_bn"`
	VerticalSlug string        `gorm:"size:60;default:''" json:"vertical_slug"` // '' = Global (all verticals)
	Translations models.JSON   `gorm:"type:jsonb;default:'{}'" json:"translations,omitempty"`
	SortOrder    int           `gorm:"default:0" json:"sort_order"`
	IsActive     bool          `gorm:"default:true" json:"is_active"`
	Units        []ProductUnit `gorm:"foreignKey:GroupID" json:"units"`
	CreatedAt    time.Time     `json:"created_at"`
	UpdatedAt    time.Time     `json:"updated_at"`
}

func (ProductUnitGroup) TableName() string { return "product_unit_groups" }

type ProductUnit struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	GroupID   uuid.UUID `gorm:"type:uuid;not null;index" json:"group_id"`
	Code      string    `gorm:"size:30;not null" json:"code"`
	Label     string    `gorm:"size:80;not null" json:"label"`
	LabelBn   string    `gorm:"size:80" json:"label_bn"`
	SortOrder int       `gorm:"default:0" json:"sort_order"`
	IsActive  bool      `gorm:"default:true" json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (ProductUnit) TableName() string { return "product_units" }

// RegisterCatalogFiltersAndUnitsRoutes mounts public + admin routes for dynamic filters,
// hierarchical product unit groups, and AI dish description refinement.
func (h *Handler) RegisterCatalogFiltersAndUnitsRoutes(
	api chi.Router,
	authMiddleware func(http.Handler) http.Handler,
	adminMiddleware func(http.Handler) http.Handler,
) {
	// Ensure vertical_slug & translations columns exist safely even before manual migration
	if h.db != nil {
		_ = h.db.Exec(`ALTER TABLE catalog_filters ADD COLUMN IF NOT EXISTS vertical_slug VARCHAR(60) NOT NULL DEFAULT ''`).Error
		_ = h.db.Exec(`ALTER TABLE catalog_filters ADD COLUMN IF NOT EXISTS translations JSONB NOT NULL DEFAULT '{}'::jsonb`).Error
		_ = h.db.Exec(`ALTER TABLE catalog_filters ADD COLUMN IF NOT EXISTS image_url VARCHAR(500)`).Error
		_ = h.db.Exec(`ALTER TABLE catalog_filters ADD COLUMN IF NOT EXISTS meta_title VARCHAR(160)`).Error
		_ = h.db.Exec(`ALTER TABLE catalog_filters ADD COLUMN IF NOT EXISTS meta_description TEXT`).Error
		_ = h.db.Exec(`ALTER TABLE catalog_filters ADD COLUMN IF NOT EXISTS meta_keywords TEXT[] NOT NULL DEFAULT '{}'`).Error
		_ = h.db.Exec(`ALTER TABLE product_unit_groups ADD COLUMN IF NOT EXISTS vertical_slug VARCHAR(60) NOT NULL DEFAULT ''`).Error
		_ = h.db.Exec(`ALTER TABLE product_unit_groups ADD COLUMN IF NOT EXISTS translations JSONB NOT NULL DEFAULT '{}'::jsonb`).Error
	}

	// Public read endpoints for storefront & editors
	api.Route("/catalog", func(r chi.Router) {
		r.Get("/filters", h.ListPublicCatalogFilters)
		r.Get("/unit-groups", h.ListPublicUnitGroups)
		r.With(authMiddleware).Post("/ai-refine-description", h.AIRefineDishDescription)
	})

	// Admin CRUD endpoints (Super Admin / Admin)
	api.Route("/admin/catalog-meta", func(r chi.Router) {
		r.Use(authMiddleware)
		r.Use(adminMiddleware)

		r.Get("/filters", h.AdminListCatalogFilters)
		r.Post("/filters", h.AdminCreateCatalogFilter)
		r.Put("/filters/{id}", h.AdminUpdateCatalogFilter)
		r.Delete("/filters/{id}", h.AdminDeleteCatalogFilter)

		r.Get("/unit-groups", h.AdminListUnitGroups)
		r.Post("/unit-groups", h.AdminCreateUnitGroup)
		r.Put("/unit-groups/{id}", h.AdminUpdateUnitGroup)
		r.Delete("/unit-groups/{id}", h.AdminDeleteUnitGroup)
		r.Post("/units", h.AdminCreateUnit)
		r.Put("/units/{id}", h.AdminUpdateUnit)
		r.Delete("/units/{id}", h.AdminDeleteUnit)
	})
}

func (h *Handler) ListPublicCatalogFilters(w http.ResponseWriter, r *http.Request) {
	vertical := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("vertical")))
	var items []CatalogFilter
	q := h.db.WithContext(r.Context()).Where("is_active = ?", true)
	if vertical != "" {
		q = q.Where("vertical_slug = '' OR LOWER(vertical_slug) = ?", vertical)
	}
	if err := q.Order("sort_order ASC, label ASC").Find(&items).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load catalog filters")
		return
	}
	response.Success(w, http.StatusOK, "Catalog filters retrieved", items)
}

func (h *Handler) AdminListCatalogFilters(w http.ResponseWriter, r *http.Request) {
	vertical := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("vertical")))
	var items []CatalogFilter
	q := h.db.WithContext(r.Context())
	if vertical != "" {
		if vertical == "global" {
			q = q.Where("vertical_slug = ''")
		} else {
			q = q.Where("LOWER(vertical_slug) = ?", vertical)
		}
	}
	if err := q.Order("sort_order ASC, label ASC").Find(&items).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load catalog filters")
		return
	}
	response.Success(w, http.StatusOK, "Admin catalog filters retrieved", items)
}

func (h *Handler) AdminCreateCatalogFilter(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Slug            string          `json:"slug"`
		Label           string          `json:"label"`
		LabelBn         string          `json:"label_bn"`
		FilterType      string          `json:"filter_type"`
		TagValue        string          `json:"tag_value"`
		IconName        string          `json:"icon_name"`
		ImageURL        string          `json:"image_url"`
		VerticalSlug    string          `json:"vertical_slug"`
		Translations    json.RawMessage `json:"translations"`
		MetaTitle       string          `json:"meta_title"`
		MetaDescription string          `json:"meta_description"`
		MetaKeywords    []string        `json:"meta_keywords"`
		SortOrder       int             `json:"sort_order"`
		IsActive        *bool           `json:"is_active"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	req.Label = strings.TrimSpace(req.Label)
	if req.Label == "" {
		response.Error(w, http.StatusBadRequest, "Label is required")
		return
	}
	if strings.TrimSpace(req.Slug) == "" {
		req.Slug = strings.ToLower(strings.ReplaceAll(req.Label, " ", "-"))
	}
	if strings.TrimSpace(req.TagValue) == "" {
		req.TagValue = strings.ReplaceAll(req.Slug, "-", "_")
	}
	if req.FilterType == "" {
		req.FilterType = "dietary"
	}
	if req.IconName == "" {
		req.IconName = "sparkles"
	}
	active := true
	if req.IsActive != nil {
		active = *req.IsActive
	}

	trBytes := localize.MergeTranslation(nil, map[string]string{"label": req.Label}, req.Translations)
	item := CatalogFilter{
		Slug:            strings.ToLower(strings.TrimSpace(req.Slug)),
		Label:           req.Label,
		LabelBn:         localize.ResolveBnField(req.Label, strings.TrimSpace(req.LabelBn), "", false),
		FilterType:      req.FilterType,
		TagValue:        strings.TrimSpace(req.TagValue),
		IconName:        strings.TrimSpace(req.IconName),
		ImageURL:        strings.TrimSpace(req.ImageURL),
		VerticalSlug:    strings.ToLower(strings.TrimSpace(req.VerticalSlug)),
		Translations:    models.JSON(trBytes),
		MetaTitle:       strings.TrimSpace(req.MetaTitle),
		MetaDescription: strings.TrimSpace(req.MetaDescription),
		MetaKeywords:    models.StringArr(req.MetaKeywords),
		SortOrder:       req.SortOrder,
		IsActive:        active,
	}
	if err := h.db.WithContext(r.Context()).Create(&item).Error; err != nil {
		response.Error(w, http.StatusBadRequest, fmt.Sprintf("Failed to create filter: %v", err))
		return
	}
	response.Success(w, http.StatusCreated, "Filter created", item)
}

func (h *Handler) AdminUpdateCatalogFilter(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid filter ID")
		return
	}
	var item CatalogFilter
	if err := h.db.WithContext(r.Context()).First(&item, "id = ?", id).Error; err != nil {
		response.Error(w, http.StatusNotFound, "Filter not found")
		return
	}
	var req struct {
		Slug            *string         `json:"slug"`
		Label           *string         `json:"label"`
		LabelBn         *string         `json:"label_bn"`
		FilterType      *string         `json:"filter_type"`
		TagValue        *string         `json:"tag_value"`
		IconName        *string         `json:"icon_name"`
		ImageURL        *string         `json:"image_url"`
		VerticalSlug    *string         `json:"vertical_slug"`
		Translations    json.RawMessage `json:"translations"`
		MetaTitle       *string         `json:"meta_title"`
		MetaDescription *string         `json:"meta_description"`
		MetaKeywords    *[]string       `json:"meta_keywords"`
		SortOrder       *int            `json:"sort_order"`
		IsActive        *bool           `json:"is_active"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if req.Label != nil && strings.TrimSpace(*req.Label) != "" {
		item.Label = strings.TrimSpace(*req.Label)
		explicitBn := ""
		if req.LabelBn != nil {
			explicitBn = strings.TrimSpace(*req.LabelBn)
		}
		item.LabelBn = localize.ResolveBnField(item.Label, explicitBn, item.LabelBn, true)
		item.Translations = models.JSON(localize.MergeTranslation(item.Translations, map[string]string{"label": item.Label}, req.Translations))
	} else if req.LabelBn != nil {
		item.LabelBn = strings.TrimSpace(*req.LabelBn)
	}
	if req.FilterType != nil && *req.FilterType != "" {
		item.FilterType = *req.FilterType
	}
	if req.TagValue != nil && *req.TagValue != "" {
		item.TagValue = strings.TrimSpace(*req.TagValue)
	}
	if req.Slug != nil && strings.TrimSpace(*req.Slug) != "" {
		item.Slug = strings.ToLower(strings.TrimSpace(*req.Slug))
	}
	if req.IconName != nil && *req.IconName != "" {
		item.IconName = strings.TrimSpace(*req.IconName)
	}
	if req.ImageURL != nil {
		item.ImageURL = strings.TrimSpace(*req.ImageURL)
	}
	if req.VerticalSlug != nil {
		item.VerticalSlug = strings.ToLower(strings.TrimSpace(*req.VerticalSlug))
	}
	if req.MetaTitle != nil {
		item.MetaTitle = strings.TrimSpace(*req.MetaTitle)
	}
	if req.MetaDescription != nil {
		item.MetaDescription = strings.TrimSpace(*req.MetaDescription)
	}
	if req.MetaKeywords != nil {
		item.MetaKeywords = models.StringArr(*req.MetaKeywords)
	}
	if req.SortOrder != nil {
		item.SortOrder = *req.SortOrder
	}
	if req.IsActive != nil {
		item.IsActive = *req.IsActive
	}
	item.UpdatedAt = time.Now()
	if err := h.db.WithContext(r.Context()).Save(&item).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to update filter")
		return
	}
	response.Success(w, http.StatusOK, "Filter updated", item)
}

func (h *Handler) AdminDeleteCatalogFilter(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid filter ID")
		return
	}
	if err := h.db.WithContext(r.Context()).Delete(&CatalogFilter{}, "id = ?", id).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to delete filter")
		return
	}
	response.Success(w, http.StatusOK, "Filter deleted", nil)
}

// ── Hierarchical Product Unit Groups & Units ────────────────────────────────

func normalizeCatalogVerticalSlug(raw string) string {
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

func (h *Handler) ListPublicUnitGroups(w http.ResponseWriter, r *http.Request) {
	vertical := normalizeCatalogVerticalSlug(r.URL.Query().Get("vertical"))
	var groups []ProductUnitGroup
	q := h.db.WithContext(r.Context()).Where("is_active = ?", true)
	if vertical != "" && vertical != "all" {
		if vertical == "global" {
			q = q.Where("COALESCE(vertical_slug, '') = ''")
		} else {
			q = q.Where("COALESCE(vertical_slug, '') = '' OR LOWER(vertical_slug) = ?", vertical)
		}
	}
	if err := q.
		Order("sort_order ASC, name ASC").
		Preload("Units", func(db *gorm.DB) *gorm.DB {
			return db.Where("is_active = ?", true).Order("sort_order ASC, label ASC")
		}).
		Find(&groups).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load unit groups")
		return
	}
	response.Success(w, http.StatusOK, "Unit groups retrieved", groups)
}

func (h *Handler) AdminListUnitGroups(w http.ResponseWriter, r *http.Request) {
	vertical := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("vertical")))
	var groups []ProductUnitGroup
	q := h.db.WithContext(r.Context())
	if vertical != "" {
		if vertical == "global" {
			q = q.Where("vertical_slug = ''")
		} else {
			q = q.Where("LOWER(vertical_slug) = ?", vertical)
		}
	}
	if err := q.
		Order("sort_order ASC, name ASC").
		Preload("Units", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order ASC, label ASC")
		}).
		Find(&groups).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load unit groups")
		return
	}
	response.Success(w, http.StatusOK, "Admin unit groups retrieved", groups)
}

func (h *Handler) AdminCreateUnitGroup(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Slug         string          `json:"slug"`
		Name         string          `json:"name"`
		NameBn       string          `json:"name_bn"`
		VerticalSlug string          `json:"vertical_slug"`
		Translations json.RawMessage `json:"translations"`
		SortOrder    int             `json:"sort_order"`
		IsActive     *bool           `json:"is_active"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		response.Error(w, http.StatusBadRequest, "Group name is required")
		return
	}
	if strings.TrimSpace(req.Slug) == "" {
		req.Slug = strings.ToLower(strings.ReplaceAll(req.Name, " ", "-"))
	}
	active := true
	if req.IsActive != nil {
		active = *req.IsActive
	}
	trBytes := localize.MergeTranslation(nil, map[string]string{"name": req.Name}, req.Translations)
	g := ProductUnitGroup{
		Slug:         req.Slug,
		Name:         req.Name,
		NameBn:       localize.ResolveBnField(req.Name, strings.TrimSpace(req.NameBn), "", false),
		VerticalSlug: strings.ToLower(strings.TrimSpace(req.VerticalSlug)),
		Translations: models.JSON(trBytes),
		SortOrder:    req.SortOrder,
		IsActive:     active,
	}
	if err := h.db.WithContext(r.Context()).Create(&g).Error; err != nil {
		response.Error(w, http.StatusBadRequest, fmt.Sprintf("Failed to create unit group: %v", err))
		return
	}
	response.Success(w, http.StatusCreated, "Unit group created", g)
}

func (h *Handler) AdminUpdateUnitGroup(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid group ID")
		return
	}
	var g ProductUnitGroup
	if err := h.db.WithContext(r.Context()).First(&g, "id = ?", id).Error; err != nil {
		response.Error(w, http.StatusNotFound, "Unit group not found")
		return
	}
	var req struct {
		Name         *string         `json:"name"`
		NameBn       *string         `json:"name_bn"`
		VerticalSlug *string         `json:"vertical_slug"`
		Translations json.RawMessage `json:"translations"`
		SortOrder    *int            `json:"sort_order"`
		IsActive     *bool           `json:"is_active"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if req.Name != nil && strings.TrimSpace(*req.Name) != "" {
		g.Name = strings.TrimSpace(*req.Name)
		explicitBn := ""
		if req.NameBn != nil {
			explicitBn = strings.TrimSpace(*req.NameBn)
		}
		g.NameBn = localize.ResolveBnField(g.Name, explicitBn, g.NameBn, true)
		g.Translations = models.JSON(localize.MergeTranslation(g.Translations, map[string]string{"name": g.Name}, req.Translations))
	} else if req.NameBn != nil {
		g.NameBn = strings.TrimSpace(*req.NameBn)
	}
	if req.VerticalSlug != nil {
		g.VerticalSlug = strings.ToLower(strings.TrimSpace(*req.VerticalSlug))
	}
	if req.SortOrder != nil {
		g.SortOrder = *req.SortOrder
	}
	if req.IsActive != nil {
		g.IsActive = *req.IsActive
	}
	g.UpdatedAt = time.Now()
	if err := h.db.WithContext(r.Context()).Save(&g).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to update unit group")
		return
	}
	response.Success(w, http.StatusOK, "Unit group updated", g)
}

func (h *Handler) AdminDeleteUnitGroup(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid group ID")
		return
	}
	if err := h.db.WithContext(r.Context()).Delete(&ProductUnitGroup{}, "id = ?", id).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to delete unit group")
		return
	}
	response.Success(w, http.StatusOK, "Unit group deleted", nil)
}

func (h *Handler) AdminCreateUnit(w http.ResponseWriter, r *http.Request) {
	var req struct {
		GroupID   uuid.UUID `json:"group_id"`
		Code      string    `json:"code"`
		Label     string    `json:"label"`
		LabelBn   string    `json:"label_bn"`
		SortOrder int       `json:"sort_order"`
		IsActive  *bool     `json:"is_active"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	req.Code = strings.TrimSpace(req.Code)
	req.Label = strings.TrimSpace(req.Label)
	if req.GroupID == uuid.Nil || req.Code == "" || req.Label == "" {
		response.Error(w, http.StatusBadRequest, "group_id, code, and label are required")
		return
	}
	active := true
	if req.IsActive != nil {
		active = *req.IsActive
	}
	u := ProductUnit{
		GroupID:   req.GroupID,
		Code:      req.Code,
		Label:     req.Label,
		LabelBn:   localize.ResolveBnField(req.Label, strings.TrimSpace(req.LabelBn), "", false),
		SortOrder: req.SortOrder,
		IsActive:  active,
	}
	if err := h.db.WithContext(r.Context()).Create(&u).Error; err != nil {
		response.Error(w, http.StatusBadRequest, fmt.Sprintf("Failed to create unit: %v", err))
		return
	}
	response.Success(w, http.StatusCreated, "Unit created", u)
}

func (h *Handler) AdminUpdateUnit(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid unit ID")
		return
	}
	var u ProductUnit
	if err := h.db.WithContext(r.Context()).First(&u, "id = ?", id).Error; err != nil {
		response.Error(w, http.StatusNotFound, "Unit not found")
		return
	}
	var req struct {
		GroupID   *uuid.UUID `json:"group_id"`
		Code      *string    `json:"code"`
		Label     *string    `json:"label"`
		LabelBn   *string    `json:"label_bn"`
		SortOrder *int       `json:"sort_order"`
		IsActive  *bool      `json:"is_active"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if req.GroupID != nil && *req.GroupID != uuid.Nil {
		u.GroupID = *req.GroupID
	}
	if req.Code != nil && strings.TrimSpace(*req.Code) != "" {
		u.Code = strings.TrimSpace(*req.Code)
	}
	if req.Label != nil && strings.TrimSpace(*req.Label) != "" {
		u.Label = strings.TrimSpace(*req.Label)
		explicitBn := ""
		if req.LabelBn != nil {
			explicitBn = strings.TrimSpace(*req.LabelBn)
		}
		u.LabelBn = localize.ResolveBnField(u.Label, explicitBn, u.LabelBn, true)
	} else if req.LabelBn != nil {
		u.LabelBn = strings.TrimSpace(*req.LabelBn)
	}
	if req.SortOrder != nil {
		u.SortOrder = *req.SortOrder
	}
	if req.IsActive != nil {
		u.IsActive = *req.IsActive
	}
	u.UpdatedAt = time.Now()
	if err := h.db.WithContext(r.Context()).Save(&u).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to update unit")
		return
	}
	response.Success(w, http.StatusOK, "Unit updated", u)
}

func (h *Handler) AdminDeleteUnit(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid unit ID")
		return
	}
	if err := h.db.WithContext(r.Context()).Delete(&ProductUnit{}, "id = ?", id).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to delete unit")
		return
	}
	response.Success(w, http.StatusOK, "Unit deleted", nil)
}

// ── AI Dish Description Refine / Auto-Generate (2-3 lines, NO calories) ─────

func (h *Handler) AIRefineDishDescription(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name           string   `json:"name"`
		RawDescription string   `json:"raw_description"`
		DietaryTags    []string `json:"dietary_tags"`
		Allergens      []string `json:"allergens"`
		SpiceLevel     string   `json:"spice_level"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		response.Error(w, http.StatusBadRequest, "Dish name is required")
		return
	}

	// Build deterministic high-quality fallback (2-3 lines: Ingredients, Heritage/Style, Dietary — ZERO calories)
	dietaryPart := ""
	if len(req.DietaryTags) > 0 {
		dietaryPart = fmt.Sprintf(" Suitable for %s preferences.", strings.Join(req.DietaryTags, ", "))
	}
	spicePart := ""
	if req.SpiceLevel != "" {
		spicePart = fmt.Sprintf(" Prepared at a %s spice level.", strings.ReplaceAll(req.SpiceLevel, "_", " "))
	}

	refined := ""
	if strings.TrimSpace(req.RawDescription) != "" {
		cleaned := strings.TrimSpace(req.RawDescription)
		// Strip any accidental calorie mentions
		lower := strings.ToLower(cleaned)
		if strings.Contains(lower, "kcal") || strings.Contains(lower, "calorie") {
			refined = fmt.Sprintf("%s — freshly prepared with authentic spices and quality ingredients.%s%s", name, spicePart, dietaryPart)
		} else if len(cleaned) > 220 {
			refined = cleaned[:217] + "..."
		} else {
			refined = cleaned
		}
	} else {
		refined = fmt.Sprintf("%s prepared fresh with aromatic house spices and hand-picked ingredients, honoring traditional culinary craft.%s%s", name, spicePart, dietaryPart)
	}

	// Auto-detect likely allergens from dish name & description when none supplied
	suggestedAllergens := req.Allergens
	if len(suggestedAllergens) == 0 {
		haystack := strings.ToLower(name + " " + req.RawDescription)
		checks := map[string][]string{
			"Nuts":      {"nut", "almond", "cashew", "pistachio", "peanut", "korma", "badam"},
			"Dairy":     {"cream", "butter", "paneer", "cheese", "ghee", "milk", "yogurt", "tikka masala", "makhani"},
			"Gluten":    {"naan", "roti", "paratha", "bread", "pasta", "noodle", "burger", "pizza", "samosa"},
			"Shellfish": {"prawn", "shrimp", "crab", "lobster", "chingri"},
			"Egg":       {"egg", "omelette", "mayo", "mayonnaise"},
			"Soy":       {"soy", "tofu", "teriyaki"},
		}
		for allergen, keywords := range checks {
			for _, kw := range keywords {
				if strings.Contains(haystack, kw) {
					suggestedAllergens = append(suggestedAllergens, allergen)
					break
				}
			}
		}
	}

	// Suggest compact KOT short_name (max 16 chars uppercase)
	words := strings.Fields(strings.ToUpper(name))
	var shortParts []string
	for _, wd := range words {
		if len(wd) <= 3 {
			shortParts = append(shortParts, wd)
		} else {
			shortParts = append(shortParts, wd[:3])
		}
	}
	shortName := strings.Join(shortParts, " ")
	if len(shortName) > 20 {
		shortName = shortName[:20]
	}

	response.Success(w, http.StatusOK, "Description refined", map[string]any{
		"ai_description":       refined,
		"suggested_allergens":  suggestedAllergens,
		"suggested_short_name": shortName,
	})
}
