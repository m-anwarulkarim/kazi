package restaurant

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

// ─── Global Shipping Endpoints ───────────────────────────────────────────────
// These endpoints power the Local ↔ Global toggle on the customer food page,
// merchant dashboard global-shipping settings, and admin shipping-zone mgmt.

// ───────────────────────────────────────────────────────────────────────────────
// Customer-facing: list globally-shippable products
// ───────────────────────────────────────────────────────────────────────────────

type GlobalProductItem struct {
	ID               uuid.UUID        `json:"id" gorm:"column:id"`
	Name             string           `json:"name" gorm:"column:name"`
	NameBn           *string          `json:"name_bn,omitempty" gorm:"column:name_bn"`
	Description      *string          `json:"description,omitempty" gorm:"column:description"`
	Price            int64            `json:"price" gorm:"column:price"`
	GlobalPrice      *int64           `json:"global_price,omitempty" gorm:"column:global_price"`
	GlobalCurrency   *string          `json:"global_currency,omitempty" gorm:"column:global_currency"`
	Currency         string           `json:"currency" gorm:"column:currency"`
	ImageURLs        models.StringArr `json:"image_urls,omitempty" gorm:"column:image_urls;type:varchar(500)[]"`
	ShippingCategory *string          `json:"shipping_category,omitempty" gorm:"column:shipping_category"`
	ShelfLifeDays    *int             `json:"shelf_life_days,omitempty" gorm:"column:shelf_life_days"`
	ShippingWeight   *int             `json:"shipping_weight_gram,omitempty" gorm:"column:shipping_weight_gram"`
	MerchantID       uuid.UUID        `json:"merchant_id" gorm:"column:merchant_id"`
	MerchantName     string           `json:"merchant_name" gorm:"column:merchant_name"`
	MerchantSlug     string           `json:"merchant_slug" gorm:"column:merchant_slug"`
	MerchantLogo     *string          `json:"merchant_logo,omitempty" gorm:"column:merchant_logo"`
	RatingAvg        float64          `json:"rating_avg" gorm:"column:rating_avg"`
	RatingCount      int              `json:"rating_count" gorm:"column:rating_count"`
	CountryCode      string           `json:"country_code,omitempty" gorm:"column:country_code"`
	EstimatedDays    *int             `json:"estimated_days,omitempty" gorm:"-"`
}

// GetGlobalProducts returns globally-shippable products from merchants
// who have enabled global shipping. Optionally filtered by country, category,
// search query, and shipping category.
//
// GET /restaurants/global-products?country=BD&category_id=xxx&q=biryani&shipping_type=frozen&limit=20&offset=0
func (h *RestaurantHandler) GetGlobalProducts(w http.ResponseWriter, r *http.Request) {
	db := h.service.GetDB()
	ctx := r.Context()

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if offset < 0 {
		offset = 0
	}

	query := db.WithContext(ctx).
		Table("products p").
		Select(`
			p.id, p.name, p.name_bn, p.description, p.price,
			p.global_price, p.global_currency, p.currency,
			p.image_urls, p.shipping_category, p.shelf_life_days,
			p.shipping_weight_gram,
			m.id AS merchant_id, m.business_name AS merchant_name,
			m.slug AS merchant_slug, m.logo_url AS merchant_logo,
			m.rating_avg, m.rating_count,
			c.code AS country_code
		`).
		Joins("JOIN merchants m ON m.id = p.merchant_id").
		Joins("LEFT JOIN countries c ON c.id = m.country_id").
		Where("p.is_global_shippable = true").
		Where("p.is_available = true").
		Where("p.status = 'active'").
		Where("p.deleted_at IS NULL").
		Where("p.archived_at IS NULL").
		Where("m.global_shipping_enabled = true").
		Where("m.status = 'active'").
		Where("m.deleted_at IS NULL")

	// Filter by destination country — show products from merchants
	// who ship to this country
	if destCountry := r.URL.Query().Get("country"); destCountry != "" {
		query = query.Where("? = ANY(m.global_shipping_countries) OR array_length(m.global_shipping_countries, 1) IS NULL", destCountry)
	}

	// Filter by product category
	if catID := r.URL.Query().Get("category_id"); catID != "" {
		if uid, err := uuid.Parse(catID); err == nil {
			query = query.Where("p.category_id = ?", uid)
		}
	}

	// Filter by shipping type (frozen/dry/ambient/fragile)
	if st := r.URL.Query().Get("shipping_type"); st != "" {
		query = query.Where("p.shipping_category = ?", st)
	}

	// Free-text search
	if q := r.URL.Query().Get("q"); q != "" {
		like := "%" + q + "%"
		query = query.Where("(p.name ILIKE ? OR p.name_bn ILIKE ? OR p.description ILIKE ?)", like, like, like)
	}

	// Sort: featured first, then by merchant rating
	query = query.Order("p.is_featured DESC, m.rating_avg DESC, p.created_at DESC")

	var items []GlobalProductItem
	if err := query.Limit(limit).Offset(offset).Find(&items).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to fetch global products")
		return
	}

	// If a customer country is provided, attach estimated delivery days
	if destCountry := r.URL.Query().Get("customer_country"); destCountry != "" {
		enrichWithEstimatedDays(db, ctx, items, destCountry)
	}

	response.Success(w, http.StatusOK, "Global products retrieved", items)
}

// enrichWithEstimatedDays looks up shipping zones and fills estimated_days
func enrichWithEstimatedDays(db *gorm.DB, _ interface{}, items []GlobalProductItem, destCountryCode string) {
	// Get destination country ID
	var destCountryID uuid.UUID
	if err := db.Table("countries").
		Select("id").
		Where("code = ? AND deleted_at IS NULL", destCountryCode).
		Scan(&destCountryID).Error; err != nil || destCountryID == uuid.Nil {
		return
	}

	// Collect unique source country codes
	srcCodes := make(map[string]bool)
	for _, item := range items {
		if item.CountryCode != "" {
			srcCodes[item.CountryCode] = true
		}
	}

	// Load zones
	type zoneInfo struct {
		FromCode      string `gorm:"column:from_code"`
		EstimatedDays *int   `gorm:"column:estimated_days"`
	}
	var zones []zoneInfo
	db.Table("shipping_zones sz").
		Select("c.code AS from_code, sz.estimated_days").
		Joins("JOIN countries c ON c.id = sz.from_country_id").
		Where("sz.to_country_id = ?", destCountryID).
		Where("sz.is_active = true").
		Find(&zones)

	zoneMap := make(map[string]*int)
	for _, z := range zones {
		zoneMap[z.FromCode] = z.EstimatedDays
	}

	for i := range items {
		if days, ok := zoneMap[items[i].CountryCode]; ok {
			items[i].EstimatedDays = days
		}
	}
}

// ───────────────────────────────────────────────────────────────────────────────
// Merchant-facing: manage global shipping settings
// ───────────────────────────────────────────────────────────────────────────────

type UpdateGlobalShippingRequest struct {
	GlobalShippingEnabled   *bool    `json:"global_shipping_enabled"`
	GlobalShippingCountries []string `json:"global_shipping_countries,omitempty"`
	ShippingPreparationDays *int     `json:"shipping_preparation_days,omitempty"`
	ShippingPolicy          *string  `json:"shipping_policy,omitempty"`
}

// GetMyGlobalShipping returns merchant's own global shipping settings.
// GET /restaurants/my/global-shipping
func (h *RestaurantHandler) GetMyGlobalShipping(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	merchant, err := h.service.GetMyRestaurant(r.Context(), userID)
	if err != nil {
		response.Error(w, http.StatusNotFound, "Restaurant not found")
		return
	}

	type globalShippingResponse struct {
		GlobalShippingEnabled   bool     `json:"global_shipping_enabled"`
		GlobalShippingCountries []string `json:"global_shipping_countries"`
		ShippingPreparationDays *int     `json:"shipping_preparation_days,omitempty"`
		ShippingPolicy          *string  `json:"shipping_policy,omitempty"`
	}

	resp := globalShippingResponse{
		GlobalShippingEnabled:   merchant.GlobalShippingEnabled,
		GlobalShippingCountries: merchant.GlobalShippingCountries,
		ShippingPreparationDays: merchant.ShippingPreparationDays,
		ShippingPolicy:          merchant.ShippingPolicy,
	}

	response.Success(w, http.StatusOK, "Global shipping settings", resp)
}

// UpdateMyGlobalShipping updates merchant's global shipping config.
// PUT /restaurants/my/global-shipping
func (h *RestaurantHandler) UpdateMyGlobalShipping(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	merchant, err := h.service.GetMyRestaurant(r.Context(), userID)
	if err != nil {
		response.Error(w, http.StatusNotFound, "Restaurant not found")
		return
	}

	var req UpdateGlobalShippingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	updates := make(map[string]interface{})
	if req.GlobalShippingEnabled != nil {
		updates["global_shipping_enabled"] = *req.GlobalShippingEnabled
	}
	if req.GlobalShippingCountries != nil {
		cleanCountries := make([]string, 0, len(req.GlobalShippingCountries))
		for _, c := range req.GlobalShippingCountries {
			c = strings.ToUpper(strings.TrimSpace(c))
			if len(c) == 2 {
				cleanCountries = append(cleanCountries, c)
			}
		}
		updates["global_shipping_countries"] = models.StringArr(cleanCountries)
	}
	if req.ShippingPreparationDays != nil {
		updates["shipping_preparation_days"] = *req.ShippingPreparationDays
	}
	if req.ShippingPolicy != nil {
		updates["shipping_policy"] = *req.ShippingPolicy
	}

	if len(updates) == 0 {
		response.Error(w, http.StatusBadRequest, "No fields to update")
		return
	}

	db := h.service.GetDB()
	if err := db.WithContext(r.Context()).
		Model(&models.Merchant{}).
		Where("id = ?", merchant.ID).
		Updates(updates).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to update global shipping settings")
		return
	}

	response.Success(w, http.StatusOK, "Global shipping settings updated", nil)
}

// UpdateProductGlobalShipping updates a product's global shipping fields.
// PUT /restaurants/my/products/{productId}/global-shipping
func (h *RestaurantHandler) UpdateProductGlobalShipping(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	merchant, err := h.service.GetMyRestaurant(r.Context(), userID)
	if err != nil {
		response.Error(w, http.StatusNotFound, "Restaurant not found")
		return
	}

	productID, err := uuid.Parse(chi.URLParam(r, "productId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid product ID")
		return
	}

	// Verify product belongs to this merchant
	db := h.service.GetDB()
	var product models.Product
	if err := db.WithContext(r.Context()).
		Where("id = ? AND merchant_id = ?", productID, merchant.ID).
		First(&product).Error; err != nil {
		response.Error(w, http.StatusNotFound, "Product not found")
		return
	}

	var req struct {
		IsGlobalShippable  *bool   `json:"is_global_shippable"`
		ShippingWeightGram *int    `json:"shipping_weight_gram"`
		ShippingCategory   *string `json:"shipping_category"` // frozen, dry, ambient, fragile
		ShelfLifeDays      *int    `json:"shelf_life_days"`
		GlobalPrice        *int64  `json:"global_price"`
		GlobalCurrency     *string `json:"global_currency"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	updates := make(map[string]interface{})
	if req.IsGlobalShippable != nil {
		updates["is_global_shippable"] = *req.IsGlobalShippable
	}
	if req.ShippingWeightGram != nil {
		updates["shipping_weight_gram"] = *req.ShippingWeightGram
	}
	if req.ShippingCategory != nil {
		// Validate category
		valid := map[string]bool{"frozen": true, "dry": true, "ambient": true, "fragile": true}
		if !valid[*req.ShippingCategory] {
			response.Error(w, http.StatusBadRequest, "Invalid shipping_category. Must be: frozen, dry, ambient, or fragile")
			return
		}
		updates["shipping_category"] = *req.ShippingCategory
	}
	if req.ShelfLifeDays != nil {
		updates["shelf_life_days"] = *req.ShelfLifeDays
	}
	if req.GlobalPrice != nil {
		updates["global_price"] = *req.GlobalPrice
	}
	if req.GlobalCurrency != nil {
		updates["global_currency"] = *req.GlobalCurrency
	}

	if len(updates) == 0 {
		response.Error(w, http.StatusBadRequest, "No fields to update")
		return
	}

	if err := db.WithContext(r.Context()).
		Model(&models.Product{}).
		Where("id = ?", productID).
		Updates(updates).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to update product global shipping")
		return
	}

	response.Success(w, http.StatusOK, "Product global shipping updated", nil)
}

// GetMyGlobalProducts returns merchant's products that are marked as globally shippable.
// GET /restaurants/my/global-products
func (h *RestaurantHandler) GetMyGlobalProducts(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	merchant, err := h.service.GetMyRestaurant(r.Context(), userID)
	if err != nil {
		response.Error(w, http.StatusNotFound, "Restaurant not found")
		return
	}

	db := h.service.GetDB()
	var products []models.Product
	if err := db.WithContext(r.Context()).
		Where("merchant_id = ? AND deleted_at IS NULL", merchant.ID).
		Order("is_global_shippable DESC, name ASC").
		Find(&products).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to fetch products")
		return
	}

	response.Success(w, http.StatusOK, "Merchant products with global shipping status", products)
}

// ───────────────────────────────────────────────────────────────────────────────
// Admin: Shipping Zones CRUD
// ───────────────────────────────────────────────────────────────────────────────

// GetShippingZones returns all shipping zones. Admin only.
// GET /admin/shipping-zones
func GetShippingZones(db *gorm.DB) http.HandlerFunc {
	// Auto-migrate on first call
	_ = db.AutoMigrate(&models.ShippingZone{})

	return func(w http.ResponseWriter, r *http.Request) {
		var zones []models.ShippingZone
		if err := db.WithContext(r.Context()).
			Preload("FromCountry").
			Preload("ToCountry").
			Order("created_at DESC").
			Find(&zones).Error; err != nil {
			response.Error(w, http.StatusInternalServerError, "Failed to fetch shipping zones")
			return
		}
		response.Success(w, http.StatusOK, "Shipping zones retrieved", zones)
	}
}

// CreateShippingZone creates a new shipping zone. Admin only.
// POST /admin/shipping-zones
func CreateShippingZone(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			FromCountryID string  `json:"from_country_id"`
			ToCountryID   string  `json:"to_country_id"`
			BaseRate      int64   `json:"base_rate"`
			PerKgRate     int64   `json:"per_kg_rate"`
			Currency      string  `json:"currency"`
			EstimatedDays *int    `json:"estimated_days"`
			CarrierName   *string `json:"carrier_name"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.Error(w, http.StatusBadRequest, "Invalid request body")
			return
		}

		fromID, err := uuid.Parse(req.FromCountryID)
		if err != nil {
			response.Error(w, http.StatusBadRequest, "Invalid from_country_id")
			return
		}
		toID, err := uuid.Parse(req.ToCountryID)
		if err != nil {
			response.Error(w, http.StatusBadRequest, "Invalid to_country_id")
			return
		}

		if req.BaseRate <= 0 {
			response.Error(w, http.StatusBadRequest, "base_rate must be positive")
			return
		}
		if req.Currency == "" {
			req.Currency = "USD"
		}

		zone := models.ShippingZone{
			FromCountryID: fromID,
			ToCountryID:   toID,
			BaseRate:      req.BaseRate,
			PerKgRate:     req.PerKgRate,
			Currency:      req.Currency,
			EstimatedDays: req.EstimatedDays,
			CarrierName:   req.CarrierName,
			IsActive:      true,
		}

		if err := db.WithContext(r.Context()).Create(&zone).Error; err != nil {
			response.Error(w, http.StatusInternalServerError, "Failed to create shipping zone")
			return
		}

		// Reload with relations
		db.WithContext(r.Context()).Preload("FromCountry").Preload("ToCountry").First(&zone, "id = ?", zone.ID)

		response.Success(w, http.StatusCreated, "Shipping zone created", zone)
	}
}

// UpdateShippingZone updates a shipping zone. Admin only.
// PUT /admin/shipping-zones/{id}
func UpdateShippingZone(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		zoneID, err := uuid.Parse(chi.URLParam(r, "id"))
		if err != nil {
			response.Error(w, http.StatusBadRequest, "Invalid zone ID")
			return
		}

		var zone models.ShippingZone
		if err := db.WithContext(r.Context()).First(&zone, "id = ?", zoneID).Error; err != nil {
			response.Error(w, http.StatusNotFound, "Shipping zone not found")
			return
		}

		var req struct {
			BaseRate      *int64  `json:"base_rate"`
			PerKgRate     *int64  `json:"per_kg_rate"`
			Currency      *string `json:"currency"`
			EstimatedDays *int    `json:"estimated_days"`
			CarrierName   *string `json:"carrier_name"`
			IsActive      *bool   `json:"is_active"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.Error(w, http.StatusBadRequest, "Invalid request body")
			return
		}

		updates := make(map[string]interface{})
		if req.BaseRate != nil {
			updates["base_rate"] = *req.BaseRate
		}
		if req.PerKgRate != nil {
			updates["per_kg_rate"] = *req.PerKgRate
		}
		if req.Currency != nil {
			updates["currency"] = *req.Currency
		}
		if req.EstimatedDays != nil {
			updates["estimated_days"] = *req.EstimatedDays
		}
		if req.CarrierName != nil {
			updates["carrier_name"] = *req.CarrierName
		}
		if req.IsActive != nil {
			updates["is_active"] = *req.IsActive
		}

		if err := db.WithContext(r.Context()).
			Model(&models.ShippingZone{}).
			Where("id = ?", zoneID).
			Updates(updates).Error; err != nil {
			response.Error(w, http.StatusInternalServerError, "Failed to update shipping zone")
			return
		}

		db.WithContext(r.Context()).Preload("FromCountry").Preload("ToCountry").First(&zone, "id = ?", zoneID)
		response.Success(w, http.StatusOK, "Shipping zone updated", zone)
	}
}

// DeleteShippingZone deletes a shipping zone. Admin only.
// DELETE /admin/shipping-zones/{id}
func DeleteShippingZone(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		zoneID, err := uuid.Parse(chi.URLParam(r, "id"))
		if err != nil {
			response.Error(w, http.StatusBadRequest, "Invalid zone ID")
			return
		}

		result := db.WithContext(r.Context()).Delete(&models.ShippingZone{}, "id = ?", zoneID)
		if result.Error != nil {
			response.Error(w, http.StatusInternalServerError, "Failed to delete shipping zone")
			return
		}
		if result.RowsAffected == 0 {
			response.Error(w, http.StatusNotFound, "Shipping zone not found")
			return
		}

		response.Success(w, http.StatusOK, "Shipping zone deleted", nil)
	}
}

// GetGlobalShippingStats returns admin overview stats. Admin only.
// GET /admin/global-shipping/stats
func GetGlobalShippingStats(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		type Stats struct {
			TotalGlobalMerchants int64 `json:"total_global_merchants"`
			TotalGlobalProducts  int64 `json:"total_global_products"`
			TotalShippingZones   int64 `json:"total_shipping_zones"`
			ActiveShippingZones  int64 `json:"active_shipping_zones"`
		}

		var stats Stats

		db.WithContext(ctx).Model(&models.Merchant{}).
			Where("global_shipping_enabled = true AND status = 'active' AND deleted_at IS NULL").
			Count(&stats.TotalGlobalMerchants)

		db.WithContext(ctx).Model(&models.Product{}).
			Where("is_global_shippable = true AND is_available = true AND status = 'active' AND deleted_at IS NULL").
			Count(&stats.TotalGlobalProducts)

		db.WithContext(ctx).Model(&models.ShippingZone{}).
			Count(&stats.TotalShippingZones)

		db.WithContext(ctx).Model(&models.ShippingZone{}).
			Where("is_active = true").
			Count(&stats.ActiveShippingZones)

		response.Success(w, http.StatusOK, "Global shipping stats", stats)
	}
}
