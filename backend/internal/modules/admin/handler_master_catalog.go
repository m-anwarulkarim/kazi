package admin

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

type MasterProductInput struct {
	MasterCategoryID *uuid.UUID `json:"master_category_id"`
	Vertical         string     `json:"vertical"`
	ServiceSlug      string     `json:"service_slug"`
	Name             string     `json:"name"`
	NameBn           string     `json:"name_bn"`
	BrandID          *uuid.UUID `json:"brand_id,omitempty"`
	Brand            string     `json:"brand"`
	SKU              string     `json:"sku"`
	Barcode          string     `json:"barcode"`
	Description          string     `json:"description"`
	AIDescription        string     `json:"ai_description"`
	SpiceLevel           string     `json:"spice_level"`
	ShelfLifeDays        *int       `json:"shelf_life_days"`
	RequiresPrescription *bool      `json:"requires_prescription"`
	GenericName          string     `json:"generic_name"`
	DosageStrength       string     `json:"dosage_strength"`
	StorageType          string     `json:"storage_type"`
	WarrantyText         string     `json:"warranty_text"`
	Images               []string   `json:"images"`
	ImageURL         string     `json:"image_url"`
	DefaultPrice     float64    `json:"default_price"` // major currency units
	Currency         string     `json:"currency"`
	Unit             string     `json:"unit"`
	UnitValue        *float64   `json:"unit_value"`
	DietaryTags          []string                   `json:"dietary_tags"`
	Allergens            []string                   `json:"allergens"`
	ModifierGroups       *[]AdminModifierGroupInput `json:"modifier_groups,omitempty"`
	Addons               *[]AdminAddonInput         `json:"addons,omitempty"`
	SKUVariants          *[]AdminSKUVariantInput    `json:"sku_variants,omitempty"`
	Slug                 string                     `json:"slug,omitempty"`
	MetaTitle            string                     `json:"meta_title,omitempty"`
	MetaDescription      string                     `json:"meta_description,omitempty"`
	MetaKeywords         []string                   `json:"meta_keywords,omitempty"`
	IsActive             *bool                      `json:"is_active"`
}

type MasterProductView struct {
	models.MasterProduct
	CategoryName        string           `json:"category_name,omitempty"`
	AssignedStoreCount  int64            `json:"assigned_store_count"`
	AssignedMerchantIDs models.StringArr `gorm:"column:assigned_merchant_ids;type:text[]" json:"assigned_merchant_ids"`
	AssignedStoreNames  models.StringArr `gorm:"column:assigned_store_names;type:text[]" json:"assigned_store_names"`
}

func friendlyMasterCatalogErr(op string, err error, fallback string) string {
	if err == nil {
		return fallback
	}
	log.Printf("[admin/master-catalog] %s failed: %v", op, err)
	raw := err.Error()
	lower := strings.ToLower(raw)
	if strings.Contains(raw, "23505") || strings.Contains(lower, "duplicate key") || strings.Contains(lower, "unique constraint") {
		if strings.Contains(lower, "sku") || strings.Contains(lower, "barcode") {
			return "A product with this SKU or barcode already exists."
		}
		return "A product with these details already exists."
	}
	if strings.Contains(raw, "23503") || strings.Contains(lower, "foreign key") {
		if strings.Contains(lower, "category") {
			return "Selected category is no longer valid. Please choose another category."
		}
		if strings.Contains(lower, "merchant") {
			return "Selected store is no longer available."
		}
		return "One of the linked references is no longer valid."
	}
	return fallback
}

func (h *AdminHandler) ListMasterProducts(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("search"))
	vertical := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("vertical")))
	db := h.service.GetDB().WithContext(r.Context())

	tx := db.Table("master_products mp").
		Select(`mp.*,
			COALESCE(mc.name, '') AS category_name,
			COALESCE((SELECT COUNT(DISTINCT p.merchant_id) FROM products p WHERE p.master_product_id = mp.id AND p.deleted_at IS NULL AND p.archived_at IS NULL), 0) AS assigned_store_count,
			COALESCE((SELECT ARRAY_AGG(sub.mid ORDER BY sub.bname, sub.mid) FROM (SELECT DISTINCT p.merchant_id::text AS mid, COALESCE(m.business_name, 'Store') AS bname FROM products p JOIN merchants m ON m.id = p.merchant_id WHERE p.master_product_id = mp.id AND p.deleted_at IS NULL AND p.archived_at IS NULL) sub), '{}'::text[]) AS assigned_merchant_ids,
			COALESCE((SELECT ARRAY_AGG(sub.bname ORDER BY sub.bname, sub.mid) FROM (SELECT DISTINCT p.merchant_id::text AS mid, COALESCE(m.business_name, 'Store') AS bname FROM products p JOIN merchants m ON m.id = p.merchant_id WHERE p.master_product_id = mp.id AND p.deleted_at IS NULL AND p.archived_at IS NULL) sub), '{}'::text[]) AS assigned_store_names`).
		Joins("LEFT JOIN merchant_categories mc ON mc.id = mp.master_category_id")

	if vertical != "" && vertical != "all" {
		tx = tx.Where("LOWER(mp.vertical) = ? OR LOWER(COALESCE(mp.service_slug, '')) = ?", vertical, vertical)
	}
	if q != "" {
		like := "%" + q + "%"
		tx = tx.Where("(mp.name ILIKE ? OR mp.brand ILIKE ? OR mp.sku ILIKE ? OR mp.barcode ILIKE ?)", like, like, like, like)
	}

	var items []MasterProductView
	if err := tx.Order("mp.created_at DESC").Limit(200).Scan(&items).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, friendlyMasterCatalogErr("list", err, "Could not load Master Catalog right now. Please try again."))
		return
	}
	if items == nil {
		items = []MasterProductView{}
	}
	response.Success(w, http.StatusOK, "Master products retrieved", items)
}

func (h *AdminHandler) GetMasterProduct(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid master product ID")
		return
	}
	db := h.service.GetDB().WithContext(r.Context())
	var item MasterProductView
	if err := db.Table("master_products mp").
		Select(`mp.*,
			COALESCE(mc.name, '') AS category_name,
			COALESCE((SELECT COUNT(*) FROM products p WHERE p.master_product_id = mp.id AND p.deleted_at IS NULL AND p.archived_at IS NULL), 0) AS assigned_store_count`).
		Joins("LEFT JOIN merchant_categories mc ON mc.id = mp.master_category_id").
		Where("mp.id = ?", id).
		First(&item).Error; err != nil {
		response.Error(w, http.StatusNotFound, "Master product not found")
		return
	}
	response.Success(w, http.StatusOK, "Master product retrieved", item)
}

func (h *AdminHandler) CreateMasterProduct(w http.ResponseWriter, r *http.Request) {
	var req MasterProductInput
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	name := strings.TrimSpace(req.Name)
	if len([]rune(name)) < 1 {
		response.Error(w, http.StatusBadRequest, "Product name is required")
		return
	}
	vertical := strings.ToLower(strings.TrimSpace(req.Vertical))
	if vertical == "" {
		vertical = "grocery_mart"
	}
	currency := strings.ToUpper(strings.TrimSpace(req.Currency))
	if currency == "" {
		currency = "BDT"
	}
	imgs := normalizeMasterImages(req.Images, req.ImageURL)
	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}
	actorID := middleware.GetUserID(r)
	var createdBy *uuid.UUID
	if actorID != uuid.Nil {
		createdBy = &actorID
	}

	mp := models.MasterProduct{
		ID:               uuid.New(),
		MasterCategoryID: req.MasterCategoryID,
		Vertical:         vertical,
		ServiceSlug:      trimStrPtrVal(req.ServiceSlug),
		Name:             name,
		NameBn:           trimStrPtrVal(req.NameBn),
		BrandID:          req.BrandID,
		Brand:            trimStrPtrVal(req.Brand),
		SKU:              trimStrPtrVal(req.SKU),
		Barcode:          trimStrPtrVal(req.Barcode),
		Description:          trimStrPtrVal(req.Description),
		AIDescription:        trimStrPtrVal(req.AIDescription),
		SpiceLevel:           trimStrPtrVal(req.SpiceLevel),
		ShelfLifeDays:        req.ShelfLifeDays,
		RequiresPrescription: req.RequiresPrescription != nil && *req.RequiresPrescription,
		GenericName:          trimStrPtrVal(req.GenericName),
		DosageStrength:       trimStrPtrVal(req.DosageStrength),
		StorageType:          trimStrPtrVal(strings.ToLower(req.StorageType)),
		WarrantyText:         trimStrPtrVal(req.WarrantyText),
		Images:               models.StringArr(imgs),
		DefaultPrice:     ToPaisa(req.DefaultPrice),
		Currency:         currency,
		Unit:             trimStrPtrVal(req.Unit),
		UnitValue:        req.UnitValue,
		DietaryTags:           models.StringArr(req.DietaryTags),
		Allergens:             models.StringArr(req.Allergens),
		DefaultModifierGroups: marshalMasterJSONSlice(req.ModifierGroups),
		DefaultAddons:         marshalMasterJSONSlice(req.Addons),
		DefaultSKUVariants:    marshalMasterJSONSlice(req.SKUVariants),
		Slug: func() *string {
			if sl := slugifyBrand(strings.TrimSpace(req.Slug)); sl != "" {
				return &sl
			}
			return nil
		}(),
		MetaTitle:             trimStrPtrVal(req.MetaTitle),
		MetaDescription:       trimStrPtrVal(req.MetaDescription),
		MetaKeywords:          models.StringArr(normalizeSEOKeywords(req.MetaKeywords)),
		IsActive:              isActive,
		CreatedBy:        createdBy,
		CreatedAt:        time.Now().UTC(),
		UpdatedAt:        time.Now().UTC(),
	}

	if err := h.service.GetDB().WithContext(r.Context()).Create(&mp).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, friendlyMasterCatalogErr("create", err, "Could not save Master Product. Please check the fields and try again."))
		return
	}
	response.Success(w, http.StatusCreated, "Master product created", mp)
}

func (h *AdminHandler) UpdateMasterProduct(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid master product ID")
		return
	}
	var req MasterProductInput
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	db := h.service.GetDB().WithContext(r.Context())
	var mp models.MasterProduct
	if err := db.First(&mp, "id = ?", id).Error; err != nil {
		response.Error(w, http.StatusNotFound, "Master product not found")
		return
	}

	if name := strings.TrimSpace(req.Name); len([]rune(name)) >= 1 {
		mp.Name = name
	}
	if req.Vertical != "" {
		mp.Vertical = strings.ToLower(strings.TrimSpace(req.Vertical))
	}
	mp.MasterCategoryID = req.MasterCategoryID
	mp.ServiceSlug = trimStrPtrVal(req.ServiceSlug)
	mp.NameBn = trimStrPtrVal(req.NameBn)
	mp.BrandID = req.BrandID
	mp.Brand = trimStrPtrVal(req.Brand)
	mp.SKU = trimStrPtrVal(req.SKU)
	mp.Barcode = trimStrPtrVal(req.Barcode)
	mp.Description = trimStrPtrVal(req.Description)
	mp.AIDescription = trimStrPtrVal(req.AIDescription)
	mp.SpiceLevel = trimStrPtrVal(req.SpiceLevel)
	mp.ShelfLifeDays = req.ShelfLifeDays
	if req.RequiresPrescription != nil {
		mp.RequiresPrescription = *req.RequiresPrescription
	}
	mp.GenericName = trimStrPtrVal(req.GenericName)
	mp.DosageStrength = trimStrPtrVal(req.DosageStrength)
	mp.StorageType = trimStrPtrVal(strings.ToLower(req.StorageType))
	mp.WarrantyText = trimStrPtrVal(req.WarrantyText)
	mp.DefaultPrice = ToPaisa(req.DefaultPrice)
	if cc := strings.ToUpper(strings.TrimSpace(req.Currency)); cc != "" {
		mp.Currency = cc
	}
	mp.Unit = trimStrPtrVal(req.Unit)
	mp.UnitValue = req.UnitValue
	if req.Images != nil || strings.TrimSpace(req.ImageURL) != "" {
		mp.Images = models.StringArr(normalizeMasterImages(req.Images, req.ImageURL))
	}
	if req.DietaryTags != nil {
		mp.DietaryTags = models.StringArr(req.DietaryTags)
	}
	if req.Allergens != nil {
		mp.Allergens = models.StringArr(req.Allergens)
	}
	if req.ModifierGroups != nil {
		mp.DefaultModifierGroups = marshalMasterJSONSlice(req.ModifierGroups)
	}
	if req.Addons != nil {
		mp.DefaultAddons = marshalMasterJSONSlice(req.Addons)
	}
	if sl := slugifyBrand(strings.TrimSpace(req.Slug)); sl != "" {
		mp.Slug = &sl
	} else {
		mp.Slug = nil
	}
	mp.MetaTitle = trimStrPtrVal(req.MetaTitle)
	mp.MetaDescription = trimStrPtrVal(req.MetaDescription)
	if req.MetaKeywords != nil {
		mp.MetaKeywords = models.StringArr(normalizeSEOKeywords(req.MetaKeywords))
	}
	if req.SKUVariants != nil {
		mp.DefaultSKUVariants = marshalMasterJSONSlice(req.SKUVariants)
	}
	if req.IsActive != nil {
		mp.IsActive = *req.IsActive
	}
	mp.UpdatedAt = time.Now().UTC()

	if err := db.Save(&mp).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, friendlyMasterCatalogErr("update", err, "Could not update Master Product. Please try again."))
		return
	}
	response.Success(w, http.StatusOK, "Master product updated", mp)
}

func (h *AdminHandler) DeleteMasterProduct(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid master product ID")
		return
	}
	res := h.service.GetDB().WithContext(r.Context()).Delete(&models.MasterProduct{}, "id = ?", id)
	if res.Error != nil {
		response.Error(w, http.StatusInternalServerError, friendlyMasterCatalogErr("delete", res.Error, "Could not delete Master Product. Please try again."))
		return
	}
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Master product not found")
		return
	}
	response.Success(w, http.StatusOK, "Master product deleted", map[string]interface{}{"id": id})
}

func assignMasterProductTx(
	tx *gorm.DB,
	mp *models.MasterProduct,
	merchantIDs []uuid.UUID,
	overridePrice *float64,
	initialStock int,
) (assigned int, skipped int, err error) {
	pricePaisa := mp.DefaultPrice
	if overridePrice != nil && *overridePrice > 0 {
		pricePaisa = ToPaisa(*overridePrice)
	}
	now := time.Now().UTC()

	for _, mid := range merchantIDs {
		if mid == uuid.Nil {
			continue
		}
		var existingCount int64
		if qErr := tx.Table("products").
			Where("merchant_id = ? AND master_product_id = ? AND deleted_at IS NULL AND archived_at IS NULL", mid, mp.ID).
			Count(&existingCount).Error; qErr != nil {
			return assigned, skipped, qErr
		}
		if existingCount > 0 {
			skipped++
			continue
		}

		// Resolve or auto-create matching store product_category from master_category_id
		var storeCatID *uuid.UUID
		if mp.MasterCategoryID != nil && *mp.MasterCategoryID != uuid.Nil {
			var cid uuid.UUID
			if qErr := tx.Table("product_categories").
				Select("id").
				Where("merchant_id = ? AND master_category_id = ?", mid, *mp.MasterCategoryID).
				Limit(1).Scan(&cid).Error; qErr != nil {
				return assigned, skipped, qErr
			}
			if cid != uuid.Nil {
				storeCatID = &cid
			} else {
				var mc models.MerchantCategory
				if qErr := tx.Limit(1).Find(&mc, "id = ?", *mp.MasterCategoryID).Error; qErr != nil {
					return assigned, skipped, qErr
				}
				if mc.ID != uuid.Nil {
					var existingByName uuid.UUID
					if nErr := tx.Table("product_categories").
						Select("id").
						Where("merchant_id = ? AND LOWER(name) = LOWER(?)", mid, mc.Name).
						Limit(1).Scan(&existingByName).Error; nErr != nil {
						return assigned, skipped, nErr
					}
					if existingByName != uuid.Nil {
						storeCatID = &existingByName
					} else {
						slugVal := mc.Slug + "-" + mid.String()[:6]
						newCat := models.ProductCategory{
							ID:               uuid.New(),
							MerchantID:       mid,
							MasterCategoryID: &mc.ID,
							Name:             mc.Name,
							NameBn:           mc.NameBn,
							Slug:             &slugVal,
							IsActive:         true,
							Translations:     models.JSON("{}"),
						}
						if cErr := tx.Create(&newCat).Error; cErr != nil {
							return assigned, skipped, cErr
						}
						storeCatID = &newCat.ID
					}
				}
			}
		}

		var targetMerchant models.Merchant
		targetCurrency := mp.Currency
		if qErr := tx.Select("id", "country_id").Limit(1).Find(&targetMerchant, "id = ?", mid).Error; qErr != nil {
			return assigned, skipped, qErr
		}
		if targetMerchant.ID != uuid.Nil {
			if c := strings.TrimSpace(targetMerchant.ResolveCurrency(tx)); c != "" {
				targetCurrency = strings.ToUpper(c)
			}
		}

		stockCopy := initialStock
		prod := models.Product{
			ID:                   uuid.New(),
			MerchantID:           mid,
			CategoryID:           storeCatID,
			MasterProductID:      &mp.ID,
			Name:                 mp.Name,
			NameBn:               mp.NameBn,
			BrandID:              mp.BrandID,
			Brand:                mp.Brand,
			SKU:                  mp.SKU,
			Barcode:              mp.Barcode,
			Description:          mp.Description,
			AIDescription:        mp.AIDescription,
			SpiceLevel:           mp.SpiceLevel,
			ShelfLifeDays:        mp.ShelfLifeDays,
			RequiresPrescription: mp.RequiresPrescription,
			GenericName:          mp.GenericName,
			DosageStrength:       mp.DosageStrength,
			StorageType:          mp.StorageType,
			WarrantyText:         mp.WarrantyText,
			ImageURLs:            mp.Images,
			Price:                pricePaisa,
			Currency:             targetCurrency,
			Unit:                 mp.Unit,
			UnitValue:            mp.UnitValue,
			StockQuantity:        &stockCopy,
			TrackStock:           true,
			IsAvailable:          true,
			DietaryTags:          mp.DietaryTags,
			Allergens:            mp.Allergens,
			Status:               "active",
			CreatedAt:            now,
			UpdatedAt:            now,
		}
		if cErr := tx.Create(&prod).Error; cErr != nil {
			return assigned, skipped, cErr
		}
		if storeCatID != nil {
			if lErr := tx.Exec(`
				INSERT INTO product_category_links (product_id, category_id, is_primary)
				VALUES (?, ?, true) ON CONFLICT DO NOTHING`, prod.ID, *storeCatID).Error; lErr != nil {
				return assigned, skipped, lErr
			}
		}
		if mErr := materializeMasterCustomizationsTx(tx, prod.ID, mp); mErr != nil {
			return assigned, skipped, mErr
		}
		assigned++
	}
	return assigned, skipped, nil
}

func (h *AdminHandler) AssignMasterProductToStores(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid master product ID")
		return
	}
	var req struct {
		MerchantIDs   []uuid.UUID `json:"merchant_ids"`
		OverridePrice *float64    `json:"override_price"`
		InitialStock  *int        `json:"initial_stock"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	if len(req.MerchantIDs) == 0 {
		response.Error(w, http.StatusBadRequest, "merchant_ids is required")
		return
	}

	db := h.service.GetDB().WithContext(r.Context())
	var mp models.MasterProduct
	if err := db.First(&mp, "id = ?", id).Error; err != nil {
		response.Error(w, http.StatusNotFound, "Master product not found")
		return
	}

	initialStock := 50
	if req.InitialStock != nil && *req.InitialStock >= 0 {
		initialStock = *req.InitialStock
	}

	var assigned, skipped int
	err = db.Transaction(func(tx *gorm.DB) error {
		var txErr error
		assigned, skipped, txErr = assignMasterProductTx(tx, &mp, req.MerchantIDs, req.OverridePrice, initialStock)
		return txErr
	})
	if err != nil {
		response.Error(w, http.StatusInternalServerError, friendlyMasterCatalogErr("assign", err, "Could not assign Master Product to the selected stores. Please try again."))
		return
	}
	h.invalidateStoreMenuCaches(r.Context(), req.MerchantIDs)

	response.Success(w, http.StatusOK, "Master product assigned to stores", map[string]interface{}{
		"master_product_id": mp.ID,
		"assigned_count":    assigned,
		"skipped_count":     skipped,
	})
}

// AssignProductToStores clones an existing store product to additional stores via its backing MasterProduct.
func (h *AdminHandler) AssignProductToStores(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid product ID")
		return
	}
	var req struct {
		MerchantIDs   []uuid.UUID `json:"merchant_ids"`
		OverridePrice *float64    `json:"override_price"`
		InitialStock  *int        `json:"initial_stock"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	if len(req.MerchantIDs) == 0 {
		response.Error(w, http.StatusBadRequest, "Select at least one store")
		return
	}

	db := h.service.GetDB().WithContext(r.Context())
	var prod models.Product
	if err := db.Where("id = ? AND deleted_at IS NULL AND archived_at IS NULL", id).First(&prod).Error; err != nil {
		response.Error(w, http.StatusNotFound, "Product not found")
		return
	}
	if prod.MasterProductID == nil || *prod.MasterProductID == uuid.Nil {
		h.service.EnsureMasterProductForProduct(r.Context(), &prod)
	}
	if prod.MasterProductID == nil || *prod.MasterProductID == uuid.Nil {
		response.Error(w, http.StatusInternalServerError, "Could not prepare backing master product")
		return
	}

	var mp models.MasterProduct
	if err := db.First(&mp, "id = ?", *prod.MasterProductID).Error; err != nil {
		response.Error(w, http.StatusNotFound, "Backing master product not found")
		return
	}

	initialStock := 50
	if req.InitialStock != nil && *req.InitialStock >= 0 {
		initialStock = *req.InitialStock
	}
	var assigned, skipped int
	txErr := db.Transaction(func(tx *gorm.DB) error {
		var aErr error
		assigned, skipped, aErr = assignMasterProductTx(tx, &mp, req.MerchantIDs, req.OverridePrice, initialStock)
		return aErr
	})
	if txErr != nil {
		response.Error(w, http.StatusInternalServerError, friendlyMasterCatalogErr("assign", txErr, "Failed to assign product to stores"))
		return
	}
	h.invalidateStoreMenuCaches(r.Context(), req.MerchantIDs)

	response.Success(w, http.StatusOK, "Product assigned to selected stores", map[string]interface{}{
		"master_product_id": mp.ID,
		"assigned":          assigned,
		"skipped":           skipped,
	})
}

func (h *AdminHandler) invalidateStoreMenuCaches(ctx interface{ Value(any) any }, merchantIDs []uuid.UUID) {
	rdb := h.service.GetRDB()
	if rdb == nil {
		return
	}
	c, ok := ctx.(interface {
		Deadline() (time.Time, bool)
		Done() <-chan struct{}
		Err() error
		Value(any) any
	})
	if !ok {
		return
	}
	for _, mid := range merchantIDs {
		if mid == uuid.Nil {
			continue
		}
		_ = rdb.Del(c,
			"rest:menu:"+mid.String(),
			"restaurant:menu:"+mid.String(),
		).Err()
	}
}

func (h *AdminHandler) UnassignMasterProductFromStore(w http.ResponseWriter, r *http.Request) {
	mpID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid master product ID")
		return
	}
	merchantID, err := uuid.Parse(chi.URLParam(r, "merchantId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid store ID")
		return
	}
	now := time.Now().UTC()
	res := h.service.GetDB().WithContext(r.Context()).
		Table("products").
		Where("merchant_id = ? AND master_product_id = ? AND deleted_at IS NULL AND archived_at IS NULL", merchantID, mpID).
		Updates(map[string]any{
			"master_product_id": nil,
			"is_available":      false,
			"status":            "archived",
			"archived_at":       now,
			"updated_at":        now,
		})
	if res.Error != nil {
		response.Error(w, http.StatusInternalServerError, friendlyMasterCatalogErr("unassign", res.Error, "Could not unassign product from store."))
		return
	}
	h.invalidateStoreMenuCaches(r.Context(), []uuid.UUID{merchantID})
	response.Success(w, http.StatusOK, "Store unassigned from master product", map[string]any{
		"master_product_id": mpID,
		"merchant_id":       merchantID,
		"affected":          res.RowsAffected,
	})
}

// UnassignProductFromStore removes/archives a store's copy of a product from the Admin Products page.
// Works for both master-linked products (via master_product_id) and standalone store products.
func (h *AdminHandler) UnassignProductFromStore(w http.ResponseWriter, r *http.Request) {
	productID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid product ID")
		return
	}
	merchantID, err := uuid.Parse(chi.URLParam(r, "merchantId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid store ID")
		return
	}

	db := h.service.GetDB().WithContext(r.Context())
	var src struct {
		ID              uuid.UUID  `gorm:"column:id"`
		MerchantID      uuid.UUID  `gorm:"column:merchant_id"`
		MasterProductID *uuid.UUID `gorm:"column:master_product_id"`
	}
	if err := db.Table("products").
		Select("id, merchant_id, master_product_id").
		Where("id = ? AND deleted_at IS NULL", productID).
		First(&src).Error; err != nil {
		response.Error(w, http.StatusNotFound, "Product not found")
		return
	}

	now := time.Now().UTC()
	updates := map[string]any{
		"master_product_id": nil,
		"is_available":      false,
		"status":            "archived",
		"archived_at":       now,
		"updated_at":        now,
	}

	var res *gorm.DB
	if src.MasterProductID != nil && *src.MasterProductID != uuid.Nil {
		res = db.Table("products").
			Where("merchant_id = ? AND master_product_id = ? AND deleted_at IS NULL AND archived_at IS NULL", merchantID, *src.MasterProductID).
			Updates(updates)
	} else {
		res = db.Table("products").
			Where("id = ? AND merchant_id = ? AND deleted_at IS NULL AND archived_at IS NULL", productID, merchantID).
			Updates(updates)
	}
	if res.Error != nil {
		response.Error(w, http.StatusInternalServerError, friendlyMasterCatalogErr("unassign", res.Error, "Could not unassign product from store."))
		return
	}

	h.invalidateStoreMenuCaches(r.Context(), []uuid.UUID{merchantID})
	response.Success(w, http.StatusOK, "Product unassigned from store", map[string]any{
		"product_id":  productID,
		"merchant_id": merchantID,
		"affected":    res.RowsAffected,
	})
}

func (h *AdminHandler) BulkAssignMasterProductsToStores(w http.ResponseWriter, r *http.Request) {
	var req struct {
		MasterProductIDs []uuid.UUID `json:"master_product_ids"`
		MerchantIDs      []uuid.UUID `json:"merchant_ids"`
		InitialStock     *int        `json:"initial_stock"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	if len(req.MasterProductIDs) == 0 {
		response.Error(w, http.StatusBadRequest, "Select at least one Master Product.")
		return
	}
	if len(req.MerchantIDs) == 0 {
		response.Error(w, http.StatusBadRequest, "Select at least one Store.")
		return
	}

	initialStock := 20
	if req.InitialStock != nil && *req.InitialStock >= 0 {
		initialStock = *req.InitialStock
	}

	db := h.service.GetDB().WithContext(r.Context())
	var masterProducts []models.MasterProduct
	if err := db.Where("id IN ?", req.MasterProductIDs).Find(&masterProducts).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, friendlyMasterCatalogErr("bulk-assign-load", err, "Could not load selected Master Products."))
		return
	}
	if len(masterProducts) == 0 {
		response.Error(w, http.StatusNotFound, "No matching Master Products found.")
		return
	}

	totalAssigned := 0
	totalSkipped := 0
	type perProductSummary struct {
		MasterProductID uuid.UUID `json:"master_product_id"`
		Name            string    `json:"name"`
		Assigned        int       `json:"assigned"`
		Skipped         int       `json:"skipped"`
	}
	perProduct := make([]perProductSummary, 0, len(masterProducts))

	err := db.Transaction(func(tx *gorm.DB) error {
		for i := range masterProducts {
			mp := &masterProducts[i]
			a, s, txErr := assignMasterProductTx(tx, mp, req.MerchantIDs, nil, initialStock)
			if txErr != nil {
				return txErr
			}
			totalAssigned += a
			totalSkipped += s
			perProduct = append(perProduct, perProductSummary{
				MasterProductID: mp.ID,
				Name:            mp.Name,
				Assigned:        a,
				Skipped:         s,
			})
		}
		return nil
	})
	if err != nil {
		response.Error(w, http.StatusInternalServerError, friendlyMasterCatalogErr("bulk-assign", err, "Could not bulk-assign Master Products to the selected stores."))
		return
	}
	h.invalidateStoreMenuCaches(r.Context(), req.MerchantIDs)

	response.Success(w, http.StatusOK, "Master products bulk-assigned to stores", map[string]interface{}{
		"assigned_count": totalAssigned,
		"skipped_count":  totalSkipped,
		"product_count":  len(masterProducts),
		"store_count":    len(req.MerchantIDs),
		"per_product":    perProduct,
	})
}

func inferMasterVerticalFromMerchant(businessType string) string {
	s := strings.ToLower(strings.TrimSpace(businessType))
	switch s {
	case "restaurant", "cafe", "cafe_tea", "bakery", "cloud_kitchen", "food", "dessert", "sweet_shop", "fast_food", "coffee":
		return "food"
	case "pharmacy", "medical", "healthcare", "medicine":
		return "pharmacy"
	case "grocery", "supermarket", "super_store", "superstore", "mart", "grocery_mart", "fresh_market", "meat_fish", "dark_store":
		return "grocery_mart"
	case "convenience", "convenience_store", "corner_shop", "retail", "retail_shop", "lifestyle", "pet_shop", "flowers_gifts":
		return "retail"
	case "fashion", "apparel", "clothing":
		return "fashion"
	case "electronics", "gadgets", "tech":
		return "electronics"
	default:
		if s != "" {
			return s
		}
		return "food"
	}
}

func (h *AdminHandler) MoveProductToMasterCatalog(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid product ID")
		return
	}
	var req MasterProductInput
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	db := h.service.GetDB().WithContext(r.Context())
	actorID := middleware.GetUserID(r)
	var createdBy *uuid.UUID
	if actorID != uuid.Nil {
		createdBy = &actorID
	}

	var resultMP models.MasterProduct
	var hadOrders bool

	txErr := db.Transaction(func(tx *gorm.DB) error {
		var prod models.Product
		if err := tx.Raw(`SELECT * FROM products WHERE id = ? AND deleted_at IS NULL FOR UPDATE`, id).Scan(&prod).Error; err != nil || prod.ID == uuid.Nil {
			return gorm.ErrRecordNotFound
		}

		// Resolve vertical (prefer request, fallback to merchant business_type)
		vertical := strings.ToLower(strings.TrimSpace(req.Vertical))
		if vertical == "" {
			var btype string
			if err := tx.Table("merchants").Select("COALESCE(business_type, '')").Where("id = ?", prod.MerchantID).Scan(&btype).Error; err != nil {
				return err
			}
			vertical = inferMasterVerticalFromMerchant(btype)
		}

		// Resolve master_category_id (prefer request, fallback to store category's master_category_id)
		masterCatID := req.MasterCategoryID
		if masterCatID == nil && prod.CategoryID != nil && *prod.CategoryID != uuid.Nil {
			var mcID uuid.UUID
			if err := tx.Table("product_categories").Select("master_category_id").Where("id = ? AND master_category_id IS NOT NULL", *prod.CategoryID).Scan(&mcID).Error; err != nil {
				return err
			}
			if mcID != uuid.Nil {
				masterCatID = &mcID
			}
		}

		name := strings.TrimSpace(req.Name)
		if name == "" {
			name = prod.Name
		}
		if len([]rune(name)) < 1 {
			return gorm.ErrInvalidData
		}

		currency := strings.ToUpper(strings.TrimSpace(req.Currency))
		if currency == "" {
			currency = strings.ToUpper(strings.TrimSpace(prod.Currency))
		}
		if currency == "" {
			currency = "BDT"
		}

		imgs := normalizeMasterImages(req.Images, req.ImageURL)
		if len(imgs) == 0 && len(prod.ImageURLs) > 0 && req.Images == nil {
			imgs = []string(prod.ImageURLs)
		}

		isActive := true
		if req.IsActive != nil {
			isActive = *req.IsActive
		}

		now := time.Now().UTC()

		// Update existing linked master product if present, otherwise insert a new one
		var existingMP models.MasterProduct
		if prod.MasterProductID != nil && *prod.MasterProductID != uuid.Nil {
			if err := tx.First(&existingMP, "id = ?", *prod.MasterProductID).Error; err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
				return err
			}
		}

		if existingMP.ID != uuid.Nil {
			existingMP.MasterCategoryID = masterCatID
			existingMP.Vertical = vertical
			existingMP.ServiceSlug = trimStrPtrVal(req.ServiceSlug)
			existingMP.Name = name
			existingMP.NameBn = trimStrPtrVal(req.NameBn)
			existingMP.Brand = trimStrPtrVal(req.Brand)
			existingMP.SKU = trimStrPtrVal(req.SKU)
			existingMP.Barcode = trimStrPtrVal(req.Barcode)
			existingMP.Description = trimStrPtrVal(req.Description)
			existingMP.AIDescription = trimStrPtrVal(req.AIDescription)
			existingMP.SpiceLevel = trimStrPtrVal(req.SpiceLevel)
			existingMP.ShelfLifeDays = req.ShelfLifeDays
			if req.RequiresPrescription != nil {
				existingMP.RequiresPrescription = *req.RequiresPrescription
			} else {
				existingMP.RequiresPrescription = prod.RequiresPrescription
			}
			existingMP.GenericName = trimStrPtrVal(req.GenericName)
			existingMP.DosageStrength = trimStrPtrVal(req.DosageStrength)
			existingMP.StorageType = trimStrPtrVal(strings.ToLower(req.StorageType))
			existingMP.WarrantyText = trimStrPtrVal(req.WarrantyText)
			existingMP.Images = models.StringArr(imgs)
			existingMP.DefaultPrice = ToPaisa(req.DefaultPrice)
			existingMP.Currency = currency
			existingMP.Unit = trimStrPtrVal(req.Unit)
			existingMP.UnitValue = req.UnitValue
			if req.DietaryTags != nil {
				existingMP.DietaryTags = models.StringArr(req.DietaryTags)
			}
			if req.Allergens != nil {
				existingMP.Allergens = models.StringArr(req.Allergens)
			}
			if req.ModifierGroups != nil {
				existingMP.DefaultModifierGroups = marshalMasterJSONSlice(req.ModifierGroups)
			}
			if req.Addons != nil {
				existingMP.DefaultAddons = marshalMasterJSONSlice(req.Addons)
			}
			if req.SKUVariants != nil {
				existingMP.DefaultSKUVariants = marshalMasterJSONSlice(req.SKUVariants)
			}
			existingMP.IsActive = isActive
			existingMP.UpdatedAt = now
			if err := tx.Save(&existingMP).Error; err != nil {
				return err
			}
			resultMP = existingMP
		} else {
			mp := models.MasterProduct{
				ID:               uuid.New(),
				MasterCategoryID: masterCatID,
				Vertical:         vertical,
				ServiceSlug:      trimStrPtrVal(req.ServiceSlug),
				Name:             name,
				NameBn:           trimStrPtrVal(req.NameBn),
				BrandID:          req.BrandID,
				Brand:            trimStrPtrVal(req.Brand),
				SKU:              trimStrPtrVal(req.SKU),
				Barcode:          trimStrPtrVal(req.Barcode),
				Description:          trimStrPtrVal(req.Description),
				AIDescription:        trimStrPtrVal(req.AIDescription),
				SpiceLevel:           trimStrPtrVal(req.SpiceLevel),
				ShelfLifeDays:        req.ShelfLifeDays,
				RequiresPrescription: (req.RequiresPrescription != nil && *req.RequiresPrescription) || prod.RequiresPrescription,
				GenericName:          trimStrPtrVal(req.GenericName),
				DosageStrength:       trimStrPtrVal(req.DosageStrength),
				StorageType:          trimStrPtrVal(strings.ToLower(req.StorageType)),
				WarrantyText:         trimStrPtrVal(req.WarrantyText),
				Images:               models.StringArr(imgs),
				DefaultPrice:     ToPaisa(req.DefaultPrice),
				Currency:         currency,
				Unit:             trimStrPtrVal(req.Unit),
				UnitValue:        req.UnitValue,
				DietaryTags:           models.StringArr(req.DietaryTags),
				Allergens:             models.StringArr(req.Allergens),
				DefaultModifierGroups: marshalMasterJSONSlice(req.ModifierGroups),
				DefaultAddons:         marshalMasterJSONSlice(req.Addons),
				DefaultSKUVariants:    marshalMasterJSONSlice(req.SKUVariants),
				IsActive:              isActive,
				CreatedBy:        createdBy,
				CreatedAt:        now,
				UpdatedAt:        now,
			}
			if err := tx.Create(&mp).Error; err != nil {
				return err
			}
			resultMP = mp
		}

		// Check historical order references so we never violate FKs or lose order history
		var orderRefCount int64
		if err := tx.Table("order_items").Where("product_id = ?", prod.ID).Count(&orderRefCount).Error; err != nil {
			return err
		}
		hadOrders = orderRefCount > 0

		detachUpdates := map[string]interface{}{
			"is_available":      false,
			"deleted_at":        now,
			"master_product_id": resultMP.ID,
			"updated_at":        now,
		}
		if hadOrders {
			detachUpdates["status"] = "archived"
			detachUpdates["archived_at"] = now
		}
		if err := tx.Table("products").Where("id = ?", prod.ID).Updates(detachUpdates).Error; err != nil {
			return err
		}
		return nil
	})

	if txErr != nil {
		if errors.Is(txErr, gorm.ErrRecordNotFound) {
			response.Error(w, http.StatusNotFound, "Product not found or already moved.")
			return
		}
		if errors.Is(txErr, gorm.ErrInvalidData) {
			response.Error(w, http.StatusBadRequest, "Product name is required.")
			return
		}
		response.Error(w, http.StatusInternalServerError, friendlyMasterCatalogErr("move-to-master", txErr, "Could not move product to Master Catalog. Please try again."))
		return
	}

	response.Success(w, http.StatusOK, "Product moved to Master Catalog", map[string]interface{}{
		"master_product":      resultMP,
		"detached_product_id": id,
		"had_orders":          hadOrders,
	})
}

func normalizeMasterImages(list []string, single string) []string {
	out := make([]string, 0, len(list)+1)
	seen := map[string]bool{}
	for _, u := range list {
		v := strings.TrimSpace(u)
		if v != "" && !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	if v := strings.TrimSpace(single); v != "" && !seen[v] {
		out = append(out, v)
	}
	return out
}

func marshalMasterJSONSlice(v interface{}) models.JSON {
	if v == nil {
		return models.JSON("[]")
	}
	b, err := json.Marshal(v)
	if err != nil || len(b) == 0 || string(b) == "null" {
		return models.JSON("[]")
	}
	return models.JSON(b)
}

func materializeMasterCustomizationsTx(tx *gorm.DB, productID uuid.UUID, mp *models.MasterProduct) error {
	now := time.Now().UTC()

	// 1. Modifier Groups & Options
	if len(mp.DefaultModifierGroups) > 2 {
		var groups []AdminModifierGroupInput
		if err := json.Unmarshal(mp.DefaultModifierGroups, &groups); err == nil {
			for gi, g := range groups {
				name := strings.TrimSpace(g.Name)
				if name == "" {
					continue
				}
				selType := strings.ToLower(strings.TrimSpace(g.SelectionType))
				if selType != "multiple" {
					selType = "single"
				}
				minSel := g.MinSelect
				maxSel := g.MaxSelect
				if selType == "single" {
					maxSel = 1
					if g.IsMandatory && minSel < 1 {
						minSel = 1
					}
				} else if maxSel < 1 {
					maxSel = len(g.Options)
					if maxSel < 1 {
						maxSel = 1
					}
				}
				mg := models.ProductModifierGroup{
					ID:            uuid.New(),
					ProductID:     productID,
					Name:          name,
					IsMandatory:   g.IsMandatory,
					SelectionType: selType,
					MinSelect:     minSel,
					MaxSelect:     maxSel,
					SortOrder:     gi,
					CreatedAt:     now,
					UpdatedAt:     now,
				}
				if err := tx.Create(&mg).Error; err != nil {
					return err
				}
				for oi, opt := range g.Options {
					oname := strings.TrimSpace(opt.Name)
					if oname == "" {
						continue
					}
					optAvail := true
					if opt.IsAvailable != nil {
						optAvail = *opt.IsAvailable
					}
					mo := models.ProductModifierOption{
						ID:          uuid.New(),
						GroupID:     mg.ID,
						Name:        oname,
						PriceDelta:  opt.PriceDelta,
						IsDefault:   opt.IsDefault,
						IsAvailable: optAvail,
						SortOrder:   oi,
						Metadata:    models.JSON("{}"),
						CreatedAt:   now,
						UpdatedAt:   now,
					}
					if err := tx.Create(&mo).Error; err != nil {
						return err
					}
				}
			}
		}
	}

	// 2. Add-ons / Extras
	if len(mp.DefaultAddons) > 2 {
		var addons []AdminAddonInput
		if err := json.Unmarshal(mp.DefaultAddons, &addons); err == nil {
			for ai, a := range addons {
				name := strings.TrimSpace(a.Name)
				if name == "" {
					continue
				}
				row := models.ProductAddon{
					ID:          uuid.New(),
					ProductID:   productID,
					Name:        name,
					NameBn:      trimStrPtrVal(a.NameBn),
					Price:       ToPaisa(a.Price),
					IsAvailable: a.IsAvailable,
					SortOrder:   ai,
				}
				if err := tx.Create(&row).Error; err != nil {
					return err
				}
			}
		}
	}

	// 3. Retail SKU Variants
	if len(mp.DefaultSKUVariants) > 2 {
		var skus []AdminSKUVariantInput
		if err := json.Unmarshal(mp.DefaultSKUVariants, &skus); err == nil {
			for si, sv := range skus {
				name := strings.TrimSpace(sv.Name)
				if name == "" {
					continue
				}
				isAvail := true
				if sv.IsAvailable != nil {
					isAvail = *sv.IsAvailable
				}
				attrsJSON := models.JSON("{}")
				if len(sv.Attributes) > 0 {
					if raw, err := json.Marshal(sv.Attributes); err == nil {
						attrsJSON = models.JSON(raw)
					}
				}
				row := models.ProductSKUVariant{
					ID:            uuid.New(),
					ProductID:     productID,
					Name:          name,
					Attributes:    attrsJSON,
					SKU:           trimStrPtrVal(sv.SKU),
					Barcode:       trimStrPtrVal(sv.Barcode),
					Price:         ToPaisa(sv.Price),
					StockQuantity: sv.StockQuantity,
					IsAvailable:   isAvail,
					ImageURL:      trimStrPtrVal(sv.ImageURL),
					SortOrder:     si,
				}
				if err := tx.Create(&row).Error; err != nil {
					return err
				}
			}
		}
	}

	return nil
}
