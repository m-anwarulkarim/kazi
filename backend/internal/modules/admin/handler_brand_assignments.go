package admin

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

type brandAssignmentProductRow struct {
	ID           uuid.UUID  `json:"id" gorm:"column:id"`
	Name         string     `json:"name" gorm:"column:name"`
	SKU          *string    `json:"sku,omitempty" gorm:"column:sku"`
	ImageURL     *string    `json:"image_url,omitempty" gorm:"column:image_url"`
	MerchantID   uuid.UUID  `json:"merchant_id" gorm:"column:merchant_id"`
	MerchantName string     `json:"merchant_name" gorm:"column:merchant_name"`
	BrandID      *uuid.UUID `json:"brand_id,omitempty" gorm:"column:brand_id"`
	BrandName    *string    `json:"brand_name,omitempty" gorm:"column:brand_name"`
	Assigned     bool       `json:"assigned" gorm:"column:assigned"`
}

type brandAssignmentMasterRow struct {
	ID        uuid.UUID  `json:"id" gorm:"column:id"`
	Name      string     `json:"name" gorm:"column:name"`
	Vertical  string     `json:"vertical" gorm:"column:vertical"`
	SKU       *string    `json:"sku,omitempty" gorm:"column:sku"`
	ImageURL  *string    `json:"image_url,omitempty" gorm:"column:image_url"`
	BrandID   *uuid.UUID `json:"brand_id,omitempty" gorm:"column:brand_id"`
	BrandName *string    `json:"brand_name,omitempty" gorm:"column:brand_name"`
	Assigned  bool       `json:"assigned" gorm:"column:assigned"`
}

type brandAssignmentStoreRow struct {
	ID           uuid.UUID  `json:"id" gorm:"column:id"`
	BusinessName string     `json:"business_name" gorm:"column:business_name"`
	BusinessType *string    `json:"business_type,omitempty" gorm:"column:business_type"`
	LogoURL      *string    `json:"logo_url,omitempty" gorm:"column:logo_url"`
	CityName     *string    `json:"city_name,omitempty" gorm:"column:city_name"`
	BrandID      *uuid.UUID `json:"brand_id,omitempty" gorm:"column:brand_id"`
	BrandName    *string    `json:"brand_name,omitempty" gorm:"column:brand_name"`
	Assigned     bool       `json:"assigned" gorm:"column:assigned"`
}

// GetBrandAssignments handles GET /api/v1/admin/catalog/brands/{id}/assignments?q=...&merchant_id=...&filter=all|assigned|unassigned
func (h *AdminHandler) GetBrandAssignments(w http.ResponseWriter, r *http.Request) {
	brandID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid brand ID")
		return
	}
	db := h.service.GetDB()
	var brand BrandRow
	if err := db.WithContext(r.Context()).
		Table("brands b").
		Joins("LEFT JOIN countries c ON c.id = b.country_id").
		Select(brandSelectSQL).
		Where("b.id = ?", brandID).
		First(&brand).Error; err != nil {
		response.Error(w, http.StatusNotFound, "Brand not found")
		return
	}
	normalizeBrandRowSlices(&brand)

	q := strings.TrimSpace(r.URL.Query().Get("q"))
	filter := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("filter")))
	merchantIDParam := strings.TrimSpace(r.URL.Query().Get("merchant_id"))
	var filterMerchantID *uuid.UUID
	if merchantIDParam != "" {
		if mid, err := uuid.Parse(merchantIDParam); err == nil {
			filterMerchantID = &mid
		}
	}

	// 1. Store Products
	var products []brandAssignmentProductRow
	pq := db.WithContext(r.Context()).
		Table("products p").
		Joins("JOIN merchants m ON m.id = p.merchant_id").
		Joins("LEFT JOIN brands b ON b.id = p.brand_id").
		Select(`p.id, p.name, p.sku,
			COALESCE(p.image_urls[1], '') AS image_url,
			p.merchant_id, m.business_name AS merchant_name,
			p.brand_id, COALESCE(b.name, p.brand) AS brand_name,
			(p.brand_id = ?) AS assigned`, brandID).
		Where("p.deleted_at IS NULL AND p.archived_at IS NULL")
	if filterMerchantID != nil {
		pq = pq.Where("p.merchant_id = ?", *filterMerchantID)
	}
	if q != "" {
		like := "%" + q + "%"
		pq = pq.Where("p.name ILIKE ? OR COALESCE(p.sku, '') ILIKE ? OR m.business_name ILIKE ?", like, like, like)
	}
	if filter == "assigned" {
		pq = pq.Where("p.brand_id = ?", brandID)
	} else if filter == "unassigned" {
		pq = pq.Where("p.brand_id IS NULL OR p.brand_id <> ?", brandID)
	}
	_ = pq.Order("assigned DESC, p.name ASC").Limit(250).Scan(&products).Error
	if products == nil {
		products = []brandAssignmentProductRow{}
	}

	// 2. Master Products
	var masterProducts []brandAssignmentMasterRow
	mq := db.WithContext(r.Context()).
		Table("master_products mp").
		Joins("LEFT JOIN brands b ON b.id = mp.brand_id").
		Select(`mp.id, mp.name, mp.vertical, mp.sku,
			COALESCE(mp.images[1], '') AS image_url,
			mp.brand_id, COALESCE(b.name, mp.brand) AS brand_name,
			(mp.brand_id = ?) AS assigned`, brandID)
	if q != "" {
		like := "%" + q + "%"
		mq = mq.Where("mp.name ILIKE ? OR COALESCE(mp.sku, '') ILIKE ?", like, like)
	}
	if filter == "assigned" {
		mq = mq.Where("mp.brand_id = ?", brandID)
	} else if filter == "unassigned" {
		mq = mq.Where("mp.brand_id IS NULL OR mp.brand_id <> ?", brandID)
	}
	_ = mq.Order("assigned DESC, mp.name ASC").Limit(250).Scan(&masterProducts).Error
	if masterProducts == nil {
		masterProducts = []brandAssignmentMasterRow{}
	}

	// 3. Stores / Merchants
	var stores []brandAssignmentStoreRow
	sq := db.WithContext(r.Context()).
		Table("merchants m").
		Joins("LEFT JOIN brands b ON b.id = m.brand_id").
		Select(`m.id, m.business_name, m.business_type, m.logo_url, m.city_name,
			m.brand_id, b.name AS brand_name,
			(m.brand_id = ?) AS assigned`, brandID).
		Where("m.deleted_at IS NULL")
	if q != "" {
		like := "%" + q + "%"
		sq = sq.Where("m.business_name ILIKE ? OR COALESCE(m.city_name, '') ILIKE ?", like, like)
	}
	if filter == "assigned" {
		sq = sq.Where("m.brand_id = ?", brandID)
	} else if filter == "unassigned" {
		sq = sq.Where("m.brand_id IS NULL OR m.brand_id <> ?", brandID)
	}
	_ = sq.Order("assigned DESC, m.business_name ASC").Limit(250).Scan(&stores).Error
	if stores == nil {
		stores = []brandAssignmentStoreRow{}
	}

	response.Success(w, http.StatusOK, "Brand assignments", map[string]interface{}{
		"brand":           brand,
		"products":        products,
		"master_products": masterProducts,
		"stores":          stores,
	})
}

// BulkAssignBrand handles POST /api/v1/admin/catalog/brands/{id}/assign
func (h *AdminHandler) BulkAssignBrand(w http.ResponseWriter, r *http.Request) {
	brandID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid brand ID")
		return
	}
	var req struct {
		ProductIDs             []uuid.UUID `json:"product_ids"`
		UnlinkProductIDs       []uuid.UUID `json:"unlink_product_ids"`
		MasterProductIDs       []uuid.UUID `json:"master_product_ids"`
		UnlinkMasterProductIDs []uuid.UUID `json:"unlink_master_product_ids"`
		MerchantIDs            []uuid.UUID `json:"merchant_ids"`
		UnlinkMerchantIDs      []uuid.UUID `json:"unlink_merchant_ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	db := h.service.GetDB()
	var brandName string
	if err := db.WithContext(r.Context()).Table("brands").Select("name").Where("id = ?", brandID).Scan(&brandName).Error; err != nil || strings.TrimSpace(brandName) == "" {
		response.Error(w, http.StatusNotFound, "Brand not found")
		return
	}

	if err := db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		if len(req.ProductIDs) > 0 {
			if err := tx.Exec(`UPDATE products SET brand_id = ?, brand = ?, updated_at = now() WHERE id IN ? AND deleted_at IS NULL`,
				brandID, brandName, req.ProductIDs).Error; err != nil {
				return err
			}
		}
		if len(req.UnlinkProductIDs) > 0 {
			if err := tx.Exec(`UPDATE products SET brand_id = NULL, brand = NULL, updated_at = now() WHERE id IN ? AND brand_id = ?`,
				req.UnlinkProductIDs, brandID).Error; err != nil {
				return err
			}
		}
		if len(req.MasterProductIDs) > 0 {
			if err := tx.Exec(`UPDATE master_products SET brand_id = ?, brand = ?, updated_at = now() WHERE id IN ?`,
				brandID, brandName, req.MasterProductIDs).Error; err != nil {
				return err
			}
		}
		if len(req.UnlinkMasterProductIDs) > 0 {
			if err := tx.Exec(`UPDATE master_products SET brand_id = NULL, brand = NULL, updated_at = now() WHERE id IN ? AND brand_id = ?`,
				req.UnlinkMasterProductIDs, brandID).Error; err != nil {
				return err
			}
		}
		if len(req.MerchantIDs) > 0 {
			if err := tx.Exec(`UPDATE merchants SET brand_id = ?, updated_at = now() WHERE id IN ? AND deleted_at IS NULL`,
				brandID, req.MerchantIDs).Error; err != nil {
				return err
			}
		}
		if len(req.UnlinkMerchantIDs) > 0 {
			if err := tx.Exec(`UPDATE merchants SET brand_id = NULL, updated_at = now() WHERE id IN ? AND brand_id = ?`,
				req.UnlinkMerchantIDs, brandID).Error; err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to update brand assignments")
		return
	}

	var updated BrandRow
	_ = db.WithContext(r.Context()).
		Table("brands b").
		Joins("LEFT JOIN countries c ON c.id = b.country_id").
		Select(brandSelectSQL).
		Where("b.id = ?", brandID).
		First(&updated).Error
	normalizeBrandRowSlices(&updated)
	response.Success(w, http.StatusOK, "Brand assignments updated", updated)
}
