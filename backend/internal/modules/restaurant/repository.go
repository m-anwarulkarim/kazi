package restaurant

import (
	"sync"
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/models"
	"gorm.io/gorm"
)

type nearbyCountryCtxKey struct{}

// withNearbyCountryID attaches an explicit country ID override (e.g. from ?country=GB)
// to ctx so restaurant service/repo queries can scope by country without changing
// existing interface signatures.
func withNearbyCountryID(ctx context.Context, countryID *uuid.UUID) context.Context {
	if countryID == nil || *countryID == uuid.Nil {
		return ctx
	}
	id := *countryID
	return context.WithValue(ctx, nearbyCountryCtxKey{}, id)
}

// resolveCountryIDFromCtx returns the active country ID from an explicit context override
// or from middleware.GeoContext (skipping IsGlobal super_admin requests).
func resolveCountryIDFromCtx(ctx context.Context) *uuid.UUID {
	if id, ok := ctx.Value(nearbyCountryCtxKey{}).(uuid.UUID); ok && id != uuid.Nil {
		return &id
	}
	if gc := middleware.GetGeoContextFromContext(ctx); gc != nil && !gc.IsGlobal && gc.CountryID != uuid.Nil {
		id := gc.CountryID
		return &id
	}
	return nil
}

type NearbyMerchant struct {
	models.Merchant
	DistanceKm float64 `json:"distance_km"`
	// IsOpen indicates whether the merchant is currently open for orders (status == "active").
	IsOpen bool `gorm:"-" json:"is_open"`
	// EtaExtraMinutes is the busy-mode ETA bump (15 while is_busy); filled by the handler, not the DB.
	EtaExtraMinutes int `gorm:"-" json:"eta_extra_minutes"`
}

type RestaurantRepository interface {
	FindAll(ctx context.Context, zoneID *uuid.UUID, businessType *string, limit, offset int) ([]models.Merchant, error)
	FindNear(ctx context.Context, lat, lng float64, radiusKm float64, businessType *string, limit int) ([]NearbyMerchant, error)
	FindByID(ctx context.Context, id uuid.UUID) (*models.Merchant, error)
	FindByUserID(ctx context.Context, userID uuid.UUID) (*models.Merchant, error)
	FindBySlug(ctx context.Context, slug string) (*models.Merchant, error)
	GetMenuWithItems(ctx context.Context, merchantID uuid.UUID) ([]models.ProductCategory, error)
	GetMerchantMenuAll(ctx context.Context, merchantID uuid.UUID) ([]models.ProductCategory, error)
	GetItemWithAddons(ctx context.Context, productID uuid.UUID) (*models.Product, error)
	UpdateItemAvailability(ctx context.Context, productID uuid.UUID, isAvailable bool) error
	Create(ctx context.Context, merchant *models.Merchant) error
	Update(ctx context.Context, merchant *models.Merchant) error
	// UpdateColumns updates only the given columns of a non-deleted merchant; returns rows affected.
	UpdateColumns(ctx context.Context, id uuid.UUID, updates map[string]interface{}) (int64, error)
	AddFavorite(ctx context.Context, userID uuid.UUID, merchantID uuid.UUID) error
	RemoveFavorite(ctx context.Context, userID uuid.UUID, merchantID uuid.UUID) error
	GetFavorites(ctx context.Context, userID uuid.UUID) ([]models.Merchant, error)
	GetAllMerchantCategories(ctx context.Context) ([]models.MerchantCategory, error)
	FindMerchantsByCategory(ctx context.Context, categoryID uuid.UUID, limit, offset int) ([]models.Merchant, error)

	// Onboarding
	CreateMerchantOnboarding(ctx context.Context, app *models.MerchantOnboardingApplication) error
	GetMerchantOnboardingByUserID(ctx context.Context, userID uuid.UUID) (*models.MerchantOnboardingApplication, error)
	GetMerchantOnboardingByID(ctx context.Context, id uuid.UUID) (*models.MerchantOnboardingApplication, error)
	UpdateMerchantOnboarding(ctx context.Context, id uuid.UUID, updates map[string]interface{}) error
	ApproveMerchantOnboarding(ctx context.Context, appID, reviewerID uuid.UUID, force bool, reason string) error

	// Analytics
	GetAnalyticsSummary(ctx context.Context, merchantID uuid.UUID, days int) (*AnalyticsSummary, error)
	GetTopSellingItems(ctx context.Context, merchantID uuid.UUID, days, limit int) ([]TopSellingItem, error)
	GetRevenueChart(ctx context.Context, merchantID uuid.UUID, days int) ([]RevenueChartPoint, error)
	GetPeakHours(ctx context.Context, merchantID uuid.UUID, days int) ([]PeakHourData, error)

	// Payouts
	CreateMerchantPayout(ctx context.Context, p *models.MerchantPayout) error
	GetPayoutSummary(ctx context.Context, merchantID uuid.UUID) (*PayoutSummary, error)
	GetMerchantPayoutHistory(ctx context.Context, merchantID uuid.UUID, statusFilter string, limit int) ([]models.MerchantPayout, error)
	GetCommissionHistory(ctx context.Context, merchantID uuid.UUID, limit int) ([]MerchantCommissionEntry, error)

	// Inventory
	UpdateProductStockAtomic(ctx context.Context, merchantID uuid.UUID, req *UpdateStockRequest) (*UpdateStockResponse, error)
	GetStockAlerts(ctx context.Context, merchantID uuid.UUID) ([]StockAlert, error)
	GetStockLogs(ctx context.Context, merchantID, productID uuid.UUID, limit int) ([]models.MerchantStockLog, error)
	GetInventoryOverview(ctx context.Context, merchantID uuid.UUID) (*InventoryOverviewResponse, error)
	UpdateLowStockThreshold(ctx context.Context, merchantID uuid.UUID, threshold int) error

	// KDS
	GetKDSOrders(ctx context.Context, merchantID uuid.UUID) ([]KDSOrder, error)

	// Staff
	AddStaff(ctx context.Context, staff *models.MerchantStaff) error
	GetStaffByMerchant(ctx context.Context, merchantID uuid.UUID) ([]models.MerchantStaff, error)
	GetStaffByID(ctx context.Context, merchantID, staffID uuid.UUID) (*models.MerchantStaff, error)
	UpdateStaff(ctx context.Context, merchantID, staffID uuid.UUID, updates map[string]interface{}) (int64, error)
	RemoveStaff(ctx context.Context, merchantID, staffID uuid.UUID) (int64, error)

	// Promotions
	CreatePromotion(ctx context.Context, promo *models.MerchantPromotion) error
	GetPromotionsByMerchant(ctx context.Context, merchantID uuid.UUID) ([]models.MerchantPromotion, error)
	GetPromotionByID(ctx context.Context, merchantID, promoID uuid.UUID) (*models.MerchantPromotion, error)
	UpdatePromotion(ctx context.Context, promoID uuid.UUID, updates map[string]interface{}) error
	DeletePromotion(ctx context.Context, promoID uuid.UUID) error

	// Reviews
	GetMerchantReviews(ctx context.Context, merchantID uuid.UUID, limit, offset int) ([]ReviewWithResponse, error)
	CreateReviewResponse(ctx context.Context, resp *models.MerchantReviewResponse) error
	UpdateReviewResponse(ctx context.Context, reviewID uuid.UUID, text string) error

	// Categories
	CreateCategory(ctx context.Context, cat *models.ProductCategory) error
	UpdateCategory(ctx context.Context, merchantID, catID uuid.UUID, updates map[string]interface{}) error
	DeleteCategory(ctx context.Context, merchantID, catID uuid.UUID) error
	DeleteCategoryTree(ctx context.Context, merchantID, catID uuid.UUID) error
	ValidateCategoryOwnership(ctx context.Context, merchantID, catID uuid.UUID) error
	CheckCircularRef(ctx context.Context, catID, newParentID uuid.UUID) error
	EnsureUniqueCategorySlug(ctx context.Context, merchantID uuid.UUID, base string, excludeID *uuid.UUID) string
	GetCategoryTree(ctx context.Context, merchantID uuid.UUID) ([]models.ProductCategory, error)
}

type restaurantRepository struct {
	db *gorm.DB
}

func NewRestaurantRepository(db *gorm.DB) RestaurantRepository {
	EnsureMerchantSchema(db)
	EnsureProductSchema(db)
	return &restaurantRepository{db: db}
}

// EnsureProductSchema guarantees product discount columns exist even if
// the API boots before an external migration runner applies them.

var productSchemaOnce sync.Once

func EnsureProductSchema(db *gorm.DB) {
	if db == nil {
		return
	}
		productSchemaOnce.Do(func() {
stmts := []string{
		`ALTER TABLE products ADD COLUMN IF NOT EXISTS discount_reason VARCHAR(120)`,
	}
	for _, stmt := range stmts {
		_ = db.Exec(stmt).Error
	}

	})
}


// EnsureMerchantSchema guarantees pharmacy columns exist on merchants even if
// the API boots before an external migration runner applies them.

var merchantSchemaOnce sync.Once

func EnsureMerchantSchema(db *gorm.DB) {
	if db == nil {
		return
	}
		merchantSchemaOnce.Do(func() {
stmts := []string{
		`ALTER TABLE merchants ADD COLUMN IF NOT EXISTS pharmacy_code VARCHAR(20)`,
		`ALTER TABLE merchants ADD COLUMN IF NOT EXISTS drug_license_number VARCHAR(100)`,
		`ALTER TABLE merchants ADD COLUMN IF NOT EXISTS is_instant_pharmacy BOOLEAN NOT NULL DEFAULT false`,
	}
	for _, stmt := range stmts {
		_ = db.Exec(stmt).Error
	}

	})
}


func (r *restaurantRepository) FindAll(ctx context.Context, zoneID *uuid.UUID, businessType *string, limit, offset int) ([]models.Merchant, error) {
	var list []models.Merchant
	query := r.db.WithContext(ctx).Model(&models.Merchant{}).
		Where("status = ?", StoreStatusActive).
		Where("EXISTS (SELECT 1 FROM products p WHERE p.merchant_id = merchants.id AND p.deleted_at IS NULL AND p.is_available = true AND p.status = 'active')")

	if zoneID != nil {
		query = query.Where("(zone_id = ? OR EXISTS (SELECT 1 FROM merchant_service_zones msz WHERE msz.merchant_id = merchants.id AND msz.zone_id = ?))", *zoneID, *zoneID)
	}
	if businessType != nil {
		slugs := resolveBusinessTypeSlugs(ctx, r.db, *businessType)
		if len(slugs) > 0 {
			query = query.Where("business_type IN ?", slugs)
		}
	}

	if limit <= 0 {
		limit = 20
	}

	err := query.Preload("Country").Order("rating_avg DESC, rating_count DESC").Limit(limit).Offset(offset).Find(&list).Error
	return list, err
}

func (r *restaurantRepository) FindNear(ctx context.Context, lat, lng float64, radiusKm float64, businessType *string, limit int) ([]NearbyMerchant, error) {
	if r == nil || r.db == nil {
		return []NearbyMerchant{}, nil
	}
	if limit <= 0 {
		limit = 20
	}
	if radiusKm <= 0 {
		radiusKm = 10.0
	}

	countryID := resolveCountryIDFromCtx(ctx)

	query := `
		SELECT m.*,
			ST_Distance(m.location, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography) / 1000.0 AS distance_km
		FROM merchants m
		WHERE m.status IN ('active', 'closed') AND m.deleted_at IS NULL
			AND m.location IS NOT NULL
			AND (
				ST_DWithin(m.location, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography, ? * 1000)
				OR EXISTS (
					SELECT 1
					FROM merchant_service_zones msz
					JOIN zones z ON z.id = msz.zone_id AND z.is_active = true AND z.boundary IS NOT NULL
					WHERE msz.merchant_id = m.id
					  AND ST_Covers(z.boundary::geometry, ST_SetSRID(ST_MakePoint(?, ?), 4326))
				)
			)
			AND EXISTS (SELECT 1 FROM products p WHERE p.merchant_id = m.id AND p.deleted_at IS NULL AND p.is_available = true AND p.status = 'active')
	`
	args := []interface{}{lng, lat, lng, lat, radiusKm, lng, lat}

	if countryID != nil {
		query += " AND m.country_id = ?"
		args = append(args, *countryID)
	}

	var slugs []string
	if businessType != nil {
		slugs = resolveBusinessTypeSlugs(ctx, r.db, *businessType)
		if len(slugs) > 0 {
			query += " AND m.business_type IN ?"
			args = append(args, slugs)
		}
	}

	query += `
		ORDER BY (m.status = 'active') DESC, distance_km ASC
		LIMIT ?
	`
	args = append(args, limit)

	var results []NearbyMerchant
	err := r.db.WithContext(ctx).Raw(query, args...).Scan(&results).Error
	if err != nil {
		return nil, err
	}

	// Country-scoped fallback: if fewer than 4 merchants are within the strict radius
	// (e.g. Romford UK at 25.8km from Central London, or Domar BD), gracefully widen to
	// all active/closed stores in the matching country with no hard distance cutoff.
	if len(results) < 4 {
		fbCountryID := countryID
		if fbCountryID == nil && len(results) == 0 {
			var countryIDStr string
			_ = r.db.WithContext(ctx).Raw(`
				SELECT id::text FROM countries
				WHERE is_active = true AND default_lat IS NOT NULL AND default_lng IS NOT NULL
				ORDER BY ((default_lat - ?) * (default_lat - ?) + (default_lng - ?) * (default_lng - ?)) ASC
				LIMIT 1
			`, lat, lat, lng, lng).Scan(&countryIDStr).Error
			if parsed, pErr := uuid.Parse(strings.TrimSpace(countryIDStr)); pErr == nil && parsed != uuid.Nil {
				fbCountryID = &parsed
			}
		}

		if fbCountryID != nil {
			fbQuery := `
				SELECT m.*,
					CASE WHEN m.location IS NOT NULL THEN
						ST_Distance(m.location, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography) / 1000.0
					ELSE 0 END AS distance_km
				FROM merchants m
				WHERE m.status IN ('active', 'closed') AND m.deleted_at IS NULL
					AND m.country_id = ?
					AND EXISTS (SELECT 1 FROM products p WHERE p.merchant_id = m.id AND p.deleted_at IS NULL AND p.is_available = true AND p.status = 'active')
			`
			fbArgs := []interface{}{lng, lat, *fbCountryID}
			if len(slugs) > 0 {
				fbQuery += " AND m.business_type IN ?"
				fbArgs = append(fbArgs, slugs)
			}
			fbQuery += `
				ORDER BY (m.status = 'active') DESC, (m.location IS NULL) ASC, distance_km ASC, m.rating_avg DESC
				LIMIT ?
			`
			fbArgs = append(fbArgs, limit)
			var fbResults []NearbyMerchant
			if fbErr := r.db.WithContext(ctx).Raw(fbQuery, fbArgs...).Scan(&fbResults).Error; fbErr == nil && len(fbResults) > 0 {
				seen := make(map[uuid.UUID]bool, len(results))
				for _, item := range results {
					seen[item.ID] = true
				}
				for _, item := range fbResults {
					if len(results) >= limit {
						break
					}
					if !seen[item.ID] {
						seen[item.ID] = true
						results = append(results, item)
					}
				}
			}
		}
	}

	if results == nil {
		results = []NearbyMerchant{}
	}
	for i := range results {
		results[i].IsOpen = results[i].Status == "active"
	}
	return results, nil
}

func (r *restaurantRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.Merchant, error) {
	var merchant models.Merchant
	// Merchant.DeletedAt is a plain *time.Time, not gorm.DeletedAt, so GORM never auto-excludes
	// soft-deleted rows here. Without this filter, an admin-deleted merchant's owner could still
	// pass canManageMerchant() and keep toggling their store open/closed or editing its profile.
	err := r.db.WithContext(ctx).Preload("Country").Preload("Zone").Preload("Categories").
		First(&merchant, "id = ? AND deleted_at IS NULL", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &merchant, err
}

func (r *restaurantRepository) FindByUserID(ctx context.Context, userID uuid.UUID) (*models.Merchant, error) {
	var merchant models.Merchant
	err := r.db.WithContext(ctx).Preload("Country").Preload("Zone").Preload("Categories").Where("user_id = ?", userID).First(&merchant).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &merchant, err
}

func (r *restaurantRepository) FindBySlug(ctx context.Context, slug string) (*models.Merchant, error) {
	var merchant models.Merchant
	// deleted_at IS NULL on every branch: see the comment on FindByID — Merchant.DeletedAt isn't
	// GORM's special soft-delete type, so a deleted merchant's page would otherwise still resolve.
	// 1. Exact slug match
	err := r.db.WithContext(ctx).Preload("Country").Preload("Zone").Preload("Categories").
		Where("slug = ? AND deleted_at IS NULL", slug).First(&merchant).Error
	if err == nil {
		return &merchant, nil
	}
	// 2. Fuzzy match on slug or business_name
	err = r.db.WithContext(ctx).Preload("Country").Preload("Zone").Preload("Categories").
		Where("(slug ILIKE ? OR business_name ILIKE ?) AND deleted_at IS NULL", "%"+slug+"%", "%"+slug+"%").
		First(&merchant).Error
	if err == nil {
		return &merchant, nil
	}
	// 3. Match individual words in slug (e.g. "pizza" from "golden-pizza")
	for _, part := range strings.Split(slug, "-") {
		if len(part) >= 3 {
			err = r.db.WithContext(ctx).Preload("Country").Preload("Zone").Preload("Categories").
				Where("(slug ILIKE ? OR business_name ILIKE ?) AND deleted_at IS NULL", "%"+part+"%", "%"+part+"%").
				First(&merchant).Error
			if err == nil {
				return &merchant, nil
			}
		}
	}
	return nil, nil
}

func (r *restaurantRepository) GetMenuWithItems(ctx context.Context, merchantID uuid.UUID) ([]models.ProductCategory, error) {
	var categories []models.ProductCategory
	err := r.db.WithContext(ctx).Where("merchant_id = ? AND is_active = ?", merchantID, true).
		Order("sort_order ASC").
		Preload("Products", func(db *gorm.DB) *gorm.DB {
			return db.Where("status = 'active' AND archived_at IS NULL").Order("sort_order ASC")
		}).
		Preload("Products.Variants.Options").
		Preload("Products.SKUVariants", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order ASC, created_at ASC")
		}).
		Preload("Products.Addons").
		Preload("Products.ModifierGroups", func(db *gorm.DB) *gorm.DB {
			return db.Where("is_active = true").Order("sort_order ASC")
		}).
		Preload("Products.ModifierGroups.Options", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order ASC")
		}).
		Find(&categories).Error
	if err != nil {
		return nil, err
	}
	// Dishes added without a category must still reach customers: the merchant dashboard already
	// shows them (GetMerchantMenuAll), so the public menu has to list them as well.
	return r.withUncategorized(ctx, merchantID, categories)
}

// withUncategorized appends an "Uncategorized" group holding the merchant's active products that
// have no category, so a dish is never orphaned (no category yet, or its category was deleted).
func (r *restaurantRepository) withUncategorized(ctx context.Context, merchantID uuid.UUID, categories []models.ProductCategory) ([]models.ProductCategory, error) {
	var uncategorized []models.Product
	if err := r.db.WithContext(ctx).
		Where("merchant_id = ? AND category_id IS NULL AND status = 'active' AND deleted_at IS NULL AND archived_at IS NULL", merchantID).
		Order("sort_order ASC, created_at DESC").
		Preload("Variants.Options").
		Preload("SKUVariants", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order ASC, created_at ASC")
		}).
		Preload("Addons").
		Preload("ModifierGroups", func(db *gorm.DB) *gorm.DB {
			return db.Where("is_active = true").Order("sort_order ASC")
		}).
		Preload("ModifierGroups.Options", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order ASC")
		}).
		Find(&uncategorized).Error; err != nil {
		return nil, err
	}
	if len(uncategorized) == 0 {
		return categories, nil
	}
	nameBn := ""
	return append(categories, models.ProductCategory{
		ID:         uuid.Nil,
		MerchantID: merchantID,
		Name:       "Uncategorized",
		NameBn:     &nameBn,
		SortOrder:  999,
		IsActive:   true,
		Products:   uncategorized,
	}), nil
}

// GetMerchantMenuAll returns all active products including temporarily unavailable items
// so merchants can toggle items both OFF and back ON in the dashboard.
func (r *restaurantRepository) GetMerchantMenuAll(ctx context.Context, merchantID uuid.UUID) ([]models.ProductCategory, error) {
	var categories []models.ProductCategory
	err := r.db.WithContext(ctx).Where("merchant_id = ? AND is_active = ?", merchantID, true).
		Order("sort_order ASC").
		Preload("Products", func(db *gorm.DB) *gorm.DB {
			return db.Where("status = 'active' AND deleted_at IS NULL AND archived_at IS NULL").Order("sort_order ASC")
		}).
		Preload("Products.Variants.Options").
		Preload("Products.SKUVariants", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order ASC, created_at ASC")
		}).
		Preload("Products.Addons").
		Preload("Products.ModifierGroups", func(db *gorm.DB) *gorm.DB {
			return db.Where("is_active = true").Order("sort_order ASC")
		}).
		Preload("Products.ModifierGroups.Options", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order ASC")
		}).
		Find(&categories).Error
	if err != nil {
		return nil, err
	}

	// Include any active uncategorized products so dishes are never orphaned when a category is deleted
	return r.withUncategorized(ctx, merchantID, categories)
}

func (r *restaurantRepository) GetItemWithAddons(ctx context.Context, productID uuid.UUID) (*models.Product, error) {
	var product models.Product
	err := r.db.WithContext(ctx).
		Preload("Variants.Options").
		Preload("SKUVariants", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order ASC, created_at ASC")
		}).
		Preload("Addons").
		Preload("ModifierGroups", func(db *gorm.DB) *gorm.DB {
			return db.Where("is_active = true").Order("sort_order ASC")
		}).
		Preload("ModifierGroups.Options", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order ASC")
		}).
		First(&product, "id = ?", productID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &product, err
}

func (r *restaurantRepository) UpdateItemAvailability(ctx context.Context, productID uuid.UUID, isAvailable bool) error {
	return r.db.WithContext(ctx).Model(&models.Product{}).Where("id = ?", productID).Update("is_available", isAvailable).Error
}

func (r *restaurantRepository) Create(ctx context.Context, merchant *models.Merchant) error {
	return r.db.WithContext(ctx).Create(merchant).Error
}

func (r *restaurantRepository) Update(ctx context.Context, merchant *models.Merchant) error {
	return r.db.WithContext(ctx).Save(merchant).Error
}

func (r *restaurantRepository) UpdateColumns(ctx context.Context, id uuid.UUID, updates map[string]interface{}) (int64, error) {
	res := r.db.WithContext(ctx).Model(&models.Merchant{}).
		Where("id = ? AND deleted_at IS NULL", id).
		Updates(updates)
	return res.RowsAffected, res.Error
}

func (r *restaurantRepository) AddFavorite(ctx context.Context, userID uuid.UUID, merchantID uuid.UUID) error {
	fav := FavoriteMerchant{UserID: userID, MerchantID: merchantID}
	return r.db.WithContext(ctx).Where("user_id = ? AND merchant_id = ?", userID, merchantID).FirstOrCreate(&fav).Error
}

func (r *restaurantRepository) RemoveFavorite(ctx context.Context, userID uuid.UUID, merchantID uuid.UUID) error {
	return r.db.WithContext(ctx).Where("user_id = ? AND merchant_id = ?", userID, merchantID).Delete(&FavoriteMerchant{}).Error
}

func (r *restaurantRepository) GetFavorites(ctx context.Context, userID uuid.UUID) ([]models.Merchant, error) {
	var list []models.Merchant
	err := r.db.WithContext(ctx).
		Joins("JOIN favorite_merchants ON favorite_merchants.merchant_id = merchants.id").
		Where("favorite_merchants.user_id = ? AND merchants.deleted_at IS NULL", userID).
		Find(&list).Error
	return list, err
}

func (r *restaurantRepository) GetAllMerchantCategories(ctx context.Context) ([]models.MerchantCategory, error) {
	if r == nil || r.db == nil {
		return []models.MerchantCategory{}, nil
	}
	var tags []models.MerchantCategory
	err := r.db.WithContext(ctx).
		Where("is_active = ? AND COALESCE(taxonomy_type, 'category') = 'category'", true).
		Order("sort_order ASC").Find(&tags).Error
	if err != nil {
		return []models.MerchantCategory{}, nil
	}
	return tags, nil
}

func (r *restaurantRepository) FindMerchantsByCategory(ctx context.Context, categoryID uuid.UUID, limit, offset int) ([]models.Merchant, error) {
	if limit <= 0 {
		limit = 20
	}
	var list []models.Merchant
	err := r.db.WithContext(ctx).
		Joins("JOIN merchant_category_map mcm ON mcm.merchant_id = merchants.id").
		Where("mcm.category_id = ? AND merchants.status = ? AND merchants.deleted_at IS NULL AND EXISTS (SELECT 1 FROM products p WHERE p.merchant_id = merchants.id AND p.deleted_at IS NULL AND p.is_available = true AND p.status = 'active')",
			categoryID, StoreStatusActive).
		Order("merchants.rating_avg DESC").
		Limit(limit).Offset(offset).
		Find(&list).Error
	if err == nil && len(list) > 0 {
		return list, nil
	}
	// Legacy fallback if no merchant_category_map rows exist yet
	err = r.db.WithContext(ctx).
		Where("business_type = (SELECT slug FROM merchant_categories WHERE id = ?) AND status = ? AND deleted_at IS NULL AND EXISTS (SELECT 1 FROM products p WHERE p.merchant_id = merchants.id AND p.deleted_at IS NULL AND p.is_available = true AND p.status = 'active')",
			categoryID, StoreStatusActive).
		Order("rating_avg DESC").
		Limit(limit).Offset(offset).
		Find(&list).Error
	return list, err
}
