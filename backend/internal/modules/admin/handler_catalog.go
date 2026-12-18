package admin

import (
	"encoding/json"
	"errors"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/shared/catalogcfg"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/kazi/delivery-platform/internal/shared/validator"
	"gorm.io/gorm"
	"net/http"
)

func (h *AdminHandler) GetProducts(w http.ResponseWriter, r *http.Request) {
	merchantID := uuid.Nil
	if s := r.URL.Query().Get("merchant_id"); s != "" {
		if parsed, err := uuid.Parse(s); err == nil {
			merchantID = parsed
		}
	}
	items, err := h.service.GetProducts(r.Context(), merchantID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to fetch products", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Products retrieved", items)
}

func (h *AdminHandler) GetProductByID(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid product ID")
		return
	}
	item, err := h.service.GetProductByID(r.Context(), id)
	if err != nil {
		response.Error(w, http.StatusNotFound, "Product not found", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Product details retrieved", item)
}

func (h *AdminHandler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	var req ProductFormInput
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	item, err := h.service.CreateProduct(r.Context(), &req)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to create product", err.Error())
		return
	}
	response.Success(w, http.StatusCreated, "Product created successfully", item)
}

func (h *AdminHandler) UpdateProduct(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid product ID")
		return
	}
	var req ProductFormInput
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	item, err := h.service.UpdateProduct(r.Context(), id, &req)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to update product", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Product updated successfully", item)
}

func (h *AdminHandler) ToggleProductAvailability(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid product ID")
		return
	}
	item, err := h.service.ToggleProductAvailability(r.Context(), id)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to toggle product availability", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Product availability updated", item)
}

func (h *AdminHandler) ToggleProductFeatured(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid product ID")
		return
	}
	item, err := h.service.ToggleProductFeatured(r.Context(), id)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to toggle product featured status", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Product featured status updated", item)
}

func (h *AdminHandler) DeleteProduct(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid product ID")
		return
	}
	if err := h.service.DeleteProduct(r.Context(), id); err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to delete product", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Product deleted successfully", nil)
}

func (h *AdminHandler) GetCategories(w http.ResponseWriter, r *http.Request) {
	merchantID := uuid.Nil
	if s := r.URL.Query().Get("merchant_id"); s != "" {
		if parsed, err := uuid.Parse(s); err == nil {
			merchantID = parsed
		}
	}
	cats, err := h.service.GetCategories(r.Context(), merchantID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to fetch categories", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Categories retrieved", cats)
}

func (h *AdminHandler) GetCategoriesTree(w http.ResponseWriter, r *http.Request) {
	merchantID := uuid.Nil
	if s := strings.TrimSpace(r.URL.Query().Get("merchant_id")); s != "" {
		if parsed, err := uuid.Parse(s); err == nil {
			merchantID = parsed
		}
	}
	vertical := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("vertical")))
	if vertical == "" {
		vertical = strings.ToLower(strings.TrimSpace(r.URL.Query().Get("service_slug")))
	}

	cats, err := h.service.GetCategories(r.Context(), merchantID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to fetch category tree", err.Error())
		return
	}

	// Optional vertical filter via master_category_id -> merchant_categories.vertical
	if vertical != "" && vertical != "all" {
		verticalMap := map[uuid.UUID]string{}
		var rows []struct {
			ID       uuid.UUID `gorm:"column:id"`
			Vertical string    `gorm:"column:vertical"`
		}
		_ = h.service.GetDB().WithContext(r.Context()).
			Table("merchant_categories").
			Select("id, COALESCE(vertical, 'food') AS vertical").
			Find(&rows).Error
		for _, row := range rows {
			verticalMap[row.ID] = strings.ToLower(strings.TrimSpace(row.Vertical))
		}
		filtered := make([]models.ProductCategory, 0, len(cats))
		for _, c := range cats {
			if c.MasterCategoryID == nil {
				filtered = append(filtered, c)
				continue
			}
			mv := verticalMap[*c.MasterCategoryID]
			if mv == "" || mv == vertical || (vertical == "grocery" && mv == "grocery_mart") || (vertical == "mart" && mv == "grocery_mart") {
				filtered = append(filtered, c)
			}
		}
		cats = filtered
	}

	// Assemble multi-level Parent -> Child -> Sub-Child tree with cycle guard
	byID := make(map[uuid.UUID]*models.ProductCategory, len(cats))
	for i := range cats {
		c := cats[i]
		c.Children = []models.ProductCategory{}
		byID[c.ID] = &c
	}
	var build func(id uuid.UUID, seen map[uuid.UUID]bool) models.ProductCategory
	build = func(id uuid.UUID, seen map[uuid.UUID]bool) models.ProductCategory {
		node := *byID[id]
		node.Children = []models.ProductCategory{}
		seen[id] = true
		for _, c := range cats {
			if c.ParentID != nil && *c.ParentID == id && !seen[c.ID] {
				node.Children = append(node.Children, build(c.ID, seen))
			}
		}
		return node
	}
	roots := make([]models.ProductCategory, 0)
	for _, c := range cats {
		if c.ParentID == nil || byID[*c.ParentID] == nil {
			roots = append(roots, build(c.ID, map[uuid.UUID]bool{}))
		}
	}
	response.Success(w, http.StatusOK, "Category tree retrieved", roots)
}

func (h *AdminHandler) CreateCategory(w http.ResponseWriter, r *http.Request) {
	var req CategoryFormInput
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	cat, err := h.service.CreateCategory(r.Context(), &req)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to create category", err.Error())
		return
	}
	response.Success(w, http.StatusCreated, "Category created successfully", cat)
}

func (h *AdminHandler) GetCategoryByID(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid category ID")
		return
	}
	cat, err := h.service.GetCategoryByID(r.Context(), id)
	if err != nil {
		response.Error(w, http.StatusNotFound, "Category not found", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Category fetched successfully", cat)
}

func (h *AdminHandler) UpdateCategory(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid category ID")
		return
	}
	var req CategoryFormInput
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	cat, err := h.service.UpdateCategory(r.Context(), id, &req)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to update category", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Category updated successfully", cat)
}

func (h *AdminHandler) ToggleCategoryStatus(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid category ID")
		return
	}
	cat, err := h.service.ToggleCategoryStatus(r.Context(), id)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to toggle category status", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Category status updated", cat)
}

func (h *AdminHandler) DeleteCategory(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid category ID")
		return
	}
	if err := h.service.DeleteCategory(r.Context(), id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Error(w, http.StatusNotFound, "Category not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Failed to delete category", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Category deleted successfully", nil)
}

func (h *AdminHandler) GetGlobalCategories(w http.ResponseWriter, r *http.Request) {
	filter := GlobalCategoryFilter{
		TaxonomyType: "category",
		Vertical:     r.URL.Query().Get("vertical"),
		ServiceSlug:  r.URL.Query().Get("service_slug"),
	}
	items, err := h.service.GetGlobalCategoriesFiltered(r.Context(), filter)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to fetch global categories", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Global categories retrieved", items)
}

func (h *AdminHandler) GetCuisines(w http.ResponseWriter, r *http.Request) {
	filter := GlobalCategoryFilter{
		TaxonomyType: "cuisine",
		Vertical:     "food",
	}
	items, err := h.service.GetGlobalCategoriesFiltered(r.Context(), filter)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to fetch cuisines", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Cuisines retrieved", items)
}

func (h *AdminHandler) GetCuisineSettings(w http.ResponseWriter, r *http.Request) {
	db := h.db()
	ctx := r.Context()
	enabled := catalogcfg.IsNestedCuisinesEnabled(ctx, db)
	var hiddenSubCount int64
	if db != nil {
		_ = db.WithContext(ctx).
			Raw(`SELECT COUNT(*) FROM merchant_categories WHERE parent_id IS NOT NULL AND COALESCE(taxonomy_type, 'category') = 'cuisine'`).
			Scan(&hiddenSubCount).Error
	}
	response.Success(w, http.StatusOK, "Cuisine settings retrieved", map[string]interface{}{
		"nested_cuisines_enabled": enabled,
		"sub_cuisines_count":      hiddenSubCount,
	})
}

func (h *AdminHandler) UpdateCuisineSettings(w http.ResponseWriter, r *http.Request) {
	db := h.db()
	if db == nil {
		response.Error(w, http.StatusInternalServerError, "Database unavailable")
		return
	}
	var body struct {
		NestedCuisinesEnabled *bool `json:"nested_cuisines_enabled"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.NestedCuisinesEnabled == nil {
		response.Error(w, http.StatusBadRequest, "nested_cuisines_enabled (boolean) is required")
		return
	}
	ctx := r.Context()
	if err := catalogcfg.SetNestedCuisinesEnabled(ctx, db, *body.NestedCuisinesEnabled); err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to save cuisine settings", err.Error())
		return
	}
	var subCount int64
	_ = db.WithContext(ctx).
		Raw(`SELECT COUNT(*) FROM merchant_categories WHERE parent_id IS NOT NULL AND COALESCE(taxonomy_type, 'category') = 'cuisine'`).
		Scan(&subCount).Error
	response.Success(w, http.StatusOK, "Cuisine settings updated", map[string]interface{}{
		"nested_cuisines_enabled": *body.NestedCuisinesEnabled,
		"sub_cuisines_count":      subCount,
	})
}

func (h *AdminHandler) CreateGlobalCategory(w http.ResponseWriter, r *http.Request) {
	var req GlobalCategoryFormInput
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if strings.TrimSpace(req.Scope) == "country" && req.CountryID == nil {
		response.Error(w, http.StatusBadRequest, "country_id is required when scope is \"country\" (pick a concrete country, or choose Global)")
		return
	}
	req.TaxonomyType = "category"
	item, err := h.service.CreateGlobalCategory(r.Context(), &req)
	if err != nil {
		adminFail(w, "CreateGlobalCategory", err, http.StatusInternalServerError)
		return
	}
	response.Success(w, http.StatusCreated, "Global category created successfully", item)
}

func (h *AdminHandler) CreateCuisine(w http.ResponseWriter, r *http.Request) {
	var req GlobalCategoryFormInput
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if strings.TrimSpace(req.Scope) == "country" && req.CountryID == nil {
		response.Error(w, http.StatusBadRequest, "country_id is required when scope is \"country\" (pick a concrete country, or choose Global)")
		return
	}
	req.TaxonomyType = "cuisine"
	req.Vertical = "food"
	item, err := h.service.CreateGlobalCategory(r.Context(), &req)
	if err != nil {
		adminFail(w, "CreateCuisine", err, http.StatusInternalServerError)
		return
	}
	response.Success(w, http.StatusCreated, "Cuisine created successfully", item)
}

func (h *AdminHandler) UpdateGlobalCategory(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid global category ID")
		return
	}
	var req GlobalCategoryFormInput
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if strings.TrimSpace(req.Scope) == "country" && req.CountryID == nil {
		response.Error(w, http.StatusBadRequest, "country_id is required when scope is \"country\" (pick a concrete country, or choose Global)")
		return
	}
	req.TaxonomyType = "category"
	item, err := h.service.UpdateGlobalCategory(r.Context(), id, &req)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Error(w, http.StatusNotFound, "Global category not found")
			return
		}
		adminFail(w, "UpdateGlobalCategory", err, http.StatusInternalServerError)
		return
	}
	response.Success(w, http.StatusOK, "Global category updated successfully", item)
}

func (h *AdminHandler) UpdateCuisine(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid cuisine ID")
		return
	}
	var req GlobalCategoryFormInput
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if strings.TrimSpace(req.Scope) == "country" && req.CountryID == nil {
		response.Error(w, http.StatusBadRequest, "country_id is required when scope is \"country\" (pick a concrete country, or choose Global)")
		return
	}
	req.TaxonomyType = "cuisine"
	req.Vertical = "food"
	item, err := h.service.UpdateGlobalCategory(r.Context(), id, &req)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Error(w, http.StatusNotFound, "Cuisine not found")
			return
		}
		adminFail(w, "UpdateCuisine", err, http.StatusInternalServerError)
		return
	}
	response.Success(w, http.StatusOK, "Cuisine updated successfully", item)
}

func (h *AdminHandler) ToggleGlobalCategoryStatus(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid global category ID")
		return
	}
	item, err := h.service.ToggleGlobalCategoryStatus(r.Context(), id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Error(w, http.StatusNotFound, "Global category not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Failed to toggle global category status", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Global category status updated", item)
}

func (h *AdminHandler) DeleteGlobalCategory(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid global category ID")
		return
	}
	if err := h.service.DeleteGlobalCategory(r.Context(), id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Error(w, http.StatusNotFound, "Global category not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Failed to delete global category", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Global category deleted successfully", nil)
}

func (h *AdminHandler) ToggleGlobalCategoryFeatured(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid cuisine ID")
		return
	}
	item, err := h.service.ToggleGlobalCategoryFeatured(r.Context(), id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Error(w, http.StatusNotFound, "Cuisine not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Failed to toggle cuisine featured status", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Cuisine featured status updated", item)
}

func (h *AdminHandler) ReorderGlobalCategories(w http.ResponseWriter, r *http.Request) {
	var req AdminCuisineReorderInput
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.service.ReorderGlobalCategories(r.Context(), req.Items); err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to reorder cuisines", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Cuisines reordered successfully", nil)
}
