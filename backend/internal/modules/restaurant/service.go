package restaurant

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/search"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// ImageSearchResponse is returned by the AI image search endpoint.
type ImageSearchResponse struct {
	DetectedFoods []string             `json:"detected_foods"`
	QueryUsed     string               `json:"query_used"`
	Products      *search.SearchResult `json:"products"`
	Merchants     *search.SearchResult `json:"merchants"`
	IsFallback    bool                 `json:"is_fallback"`
}

type RestaurantService interface {
	GetRestaurants(ctx context.Context, zoneID *uuid.UUID, businessType *string, limit, offset int) ([]models.Merchant, error)
	GetNearbyRestaurants(ctx context.Context, lat, lng float64, radiusKm float64, businessType *string, limit int) ([]NearbyMerchant, error)
	GetRestaurantByID(ctx context.Context, id uuid.UUID) (*models.Merchant, error)
	GetRestaurantBySlug(ctx context.Context, slug string) (*models.Merchant, error)
	GetRestaurantMenu(ctx context.Context, merchantID uuid.UUID) ([]models.ProductCategory, error)
	GetMerchantMenuAll(ctx context.Context, merchantID uuid.UUID) ([]models.ProductCategory, error)
	CreateRestaurant(ctx context.Context, ownerID uuid.UUID, req *CreateRestaurantRequest) (*models.Merchant, error)
	UpdateRestaurant(ctx context.Context, id uuid.UUID, req *UpdateRestaurantRequest) (*models.Merchant, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status string) error
	UpdateBusy(ctx context.Context, id uuid.UUID, isBusy bool) error
	CreateProduct(ctx context.Context, req *CreateProductRequest) (*models.Product, error)
	UpdateProduct(ctx context.Context, merchantID, productID uuid.UUID, req *UpdateProductRequest) (*models.Product, error)
	DeleteProduct(ctx context.Context, merchantID, productID uuid.UUID) error
	UpdateItemAvailability(ctx context.Context, merchantID, productID uuid.UUID, isAvailable bool) error
	ToggleFavorite(ctx context.Context, userID, merchantID uuid.UUID, add bool) error
	GetFavorites(ctx context.Context, userID uuid.UUID) ([]models.Merchant, error)
	GetMerchantCategories(ctx context.Context) ([]models.MerchantCategory, error)
	GetMerchantsByCategory(ctx context.Context, categoryID uuid.UUID, limit, offset int) ([]models.Merchant, error)
	SearchMerchants(ctx context.Context, query string, limit, offset int, coords ...float64) (*search.SearchResult, error)
	SearchProducts(ctx context.Context, query string, merchantID *uuid.UUID, limit, offset int, coords ...float64) (*search.SearchResult, error)
	SearchByImage(ctx context.Context, imageBase64, mimeType, geminiKey string) (*ImageSearchResponse, error)
	GetMyRestaurant(ctx context.Context, userID uuid.UUID) (*models.Merchant, error)

	// Onboarding
	SubmitMerchantOnboarding(ctx context.Context, userID uuid.UUID, req *SubmitMerchantOnboardingRequest) (*models.MerchantOnboardingApplication, error)
	UploadMerchantDoc(ctx context.Context, userID uuid.UUID, req *UploadMerchantDocRequest) error
	GetMyOnboardingStatus(ctx context.Context, userID uuid.UUID) (*models.MerchantOnboardingApplication, error)
	ReviewMerchantOnboarding(ctx context.Context, reviewerID uuid.UUID, req *ReviewMerchantOnboardingRequest) error

	// Analytics
	GetMerchantAnalytics(ctx context.Context, merchantID uuid.UUID, days int) (*AnalyticsSummary, error)
	GetMerchantTopItems(ctx context.Context, merchantID uuid.UUID, days, limit int) ([]TopSellingItem, error)
	GetMerchantRevenueChart(ctx context.Context, merchantID uuid.UUID, days int) ([]RevenueChartPoint, error)
	GetMerchantPeakHours(ctx context.Context, merchantID uuid.UUID, days int) ([]PeakHourData, error)

	// Payouts
	RequestPayout(ctx context.Context, merchantID uuid.UUID, req *RequestPayoutRequest) (*models.MerchantPayout, error)
	CancelPayout(ctx context.Context, merchantID, payoutID uuid.UUID) error
	GetMerchantPayoutSummary(ctx context.Context, merchantID uuid.UUID) (*PayoutSummary, error)
	GetMerchantPayoutHistory(ctx context.Context, merchantID uuid.UUID, statusFilter string, limit int) ([]models.MerchantPayout, error)
	GetMerchantCommissionHistory(ctx context.Context, merchantID uuid.UUID, limit int) ([]MerchantCommissionEntry, error)
	GetPayoutAccounts(ctx context.Context, merchantID uuid.UUID) (*MerchantPayoutAccount, error)
	UpdatePayoutAccounts(ctx context.Context, merchantID uuid.UUID, req *MerchantPayoutAccount) (*MerchantPayoutAccount, error)

	// Inventory
	UpdateStock(ctx context.Context, merchantID uuid.UUID, req *UpdateStockRequest) (*UpdateStockResponse, error)
	GetStockAlerts(ctx context.Context, merchantID uuid.UUID) ([]StockAlert, error)
	GetStockLogs(ctx context.Context, merchantID, productID uuid.UUID, limit int) ([]models.MerchantStockLog, error)
	GetInventoryItems(ctx context.Context, merchantID uuid.UUID) (*InventoryOverviewResponse, error)
	UpdateLowStockThreshold(ctx context.Context, merchantID uuid.UUID, threshold int) error

	// KDS
	GetKDSOrders(ctx context.Context, merchantID uuid.UUID) ([]KDSOrder, error)
	UpdateOrderPrepTime(ctx context.Context, merchantID, orderID uuid.UUID, prepMin int) error

	// Staff
	AddStaff(ctx context.Context, merchantID uuid.UUID, req *AddStaffRequest) (*models.MerchantStaff, error)
	GetStaff(ctx context.Context, merchantID uuid.UUID) ([]models.MerchantStaff, error)
	UpdateStaffMember(ctx context.Context, staffID uuid.UUID, req *UpdateStaffRequest) error
	RemoveStaff(ctx context.Context, staffID uuid.UUID) error

	// Promotions
	CreatePromotion(ctx context.Context, merchantID uuid.UUID, req *CreatePromotionRequest) (*models.MerchantPromotion, error)
	GetPromotions(ctx context.Context, merchantID uuid.UUID) ([]models.MerchantPromotion, error)
	TogglePromotion(ctx context.Context, promoID uuid.UUID, active bool) error
	DeletePromotion(ctx context.Context, promoID uuid.UUID) error

	// Reviews
	GetMerchantReviews(ctx context.Context, merchantID uuid.UUID, limit, offset int) ([]ReviewWithResponse, error)
	RespondToReview(ctx context.Context, merchantID, reviewID uuid.UUID, text string) error

	// Categories
	CreateMerchantCategory(ctx context.Context, merchantID uuid.UUID, req *CreateCategoryRequest) (*models.ProductCategory, error)
	UpdateMerchantCategory(ctx context.Context, merchantID, catID uuid.UUID, req *UpdateCategoryRequest) error
	DeleteMerchantCategory(ctx context.Context, merchantID, catID uuid.UUID) error

	// Store hours & settings
	UpdateStoreHours(ctx context.Context, merchantID uuid.UUID, req *UpdateStoreHoursRequest) error
	UpdateMerchantSettings(ctx context.Context, merchantID uuid.UUID, settings map[string]interface{}) error
}

type restaurantService struct {
	repo         RestaurantRepository
	db           *gorm.DB
	rdb          *redis.Client
	searchClient *search.SearchClient
}

func NewRestaurantService(repo RestaurantRepository, db *gorm.DB, rdb *redis.Client, searchClient *search.SearchClient) RestaurantService {
	return &restaurantService{repo: repo, db: db, rdb: rdb, searchClient: searchClient}
}

func (s *restaurantService) GetRestaurants(ctx context.Context, zoneID *uuid.UUID, businessType *string, limit, offset int) ([]models.Merchant, error) {
	return s.repo.FindAll(ctx, zoneID, businessType, limit, offset)
}

func (s *restaurantService) GetNearbyRestaurants(ctx context.Context, lat, lng float64, radiusKm float64, businessType *string, limit int) ([]NearbyMerchant, error) {
	bt := "all"
	if businessType != nil && *businessType != "" {
		bt = *businessType
	}
	cacheKey := fmt.Sprintf("rest:nearby:%.2f:%.2f:%.0f:%s:%d", lat, lng, radiusKm, bt, limit)
	if s.rdb != nil {
		if raw, err := s.rdb.Get(ctx, cacheKey).Bytes(); err == nil && len(raw) > 0 {
			var cached []NearbyMerchant
			if json.Unmarshal(raw, &cached) == nil {
				return cached, nil
			}
		}
	}

	res, err := s.repo.FindNear(ctx, lat, lng, radiusKm, businessType, limit)
	if err != nil {
		return nil, err
	}
	if s.rdb != nil && len(res) > 0 {
		if raw, mErr := json.Marshal(res); mErr == nil {
			_ = s.rdb.Set(ctx, cacheKey, raw, 60*time.Second).Err()
		}
	}
	return res, nil
}

func (s *restaurantService) GetRestaurantByID(ctx context.Context, id uuid.UUID) (*models.Merchant, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *restaurantService) GetRestaurantBySlug(ctx context.Context, slug string) (*models.Merchant, error) {
	return s.repo.FindBySlug(ctx, slug)
}

func (s *restaurantService) GetMyRestaurant(ctx context.Context, userID uuid.UUID) (*models.Merchant, error) {
	return s.repo.FindByUserID(ctx, userID)
}

func (s *restaurantService) GetRestaurantMenu(ctx context.Context, merchantID uuid.UUID) ([]models.ProductCategory, error) {
	categories, err := s.loadMenuCached(ctx, merchantID)
	if err != nil {
		return nil, err
	}
	if !productSettingBool(ctx, s.db, "show_out_of_stock", false) {
		for i := range categories {
			available := make([]models.Product, 0, len(categories[i].Products))
			for _, p := range categories[i].Products {
				if p.IsAvailable {
					available = append(available, p)
				}
			}
			categories[i].Products = available
		}
	}
	return categories, nil
}

// loadMenuCached returns the full active menu (including temporarily unavailable
// items); availability filtering happens per-request so the admin
// "show_out_of_stock" setting takes effect immediately despite the cache.
func (s *restaurantService) loadMenuCached(ctx context.Context, merchantID uuid.UUID) ([]models.ProductCategory, error) {
	cacheKey := fmt.Sprintf("rest:menu:%s", merchantID.String())

	if s.rdb != nil {
		cachedData, err := s.rdb.Get(ctx, cacheKey).Result()
		if err == nil && cachedData != "" {
			var categories []models.ProductCategory
			if json.Unmarshal([]byte(cachedData), &categories) == nil {
				return categories, nil
			}
		}
	}

	categories, err := s.repo.GetMenuWithItems(ctx, merchantID)
	if err != nil {
		return nil, err
	}

	if s.rdb != nil && len(categories) > 0 {
		jsonData, err := json.Marshal(categories)
		if err == nil {
			_ = s.rdb.Set(ctx, cacheKey, string(jsonData), 1*time.Hour).Err()
		}
	}

	return categories, nil
}

func (s *restaurantService) GetMerchantMenuAll(ctx context.Context, merchantID uuid.UUID) ([]models.ProductCategory, error) {
	return s.repo.GetMerchantMenuAll(ctx, merchantID)
}

func (s *restaurantService) CreateRestaurant(ctx context.Context, ownerID uuid.UUID, req *CreateRestaurantRequest) (*models.Merchant, error) {
	slug := generateSlug(req.Name)

	businessType := req.BusinessType
	if businessType == "" {
		businessType = StoreTypeRestaurant
	}

	commission := req.CommissionRate
	if commission <= 0 {
		commission = 20.00
	}

	merchant := &models.Merchant{
		UserID:         ownerID,
		BusinessName:   req.Name,
		Slug:           slug,
		CommissionRate: commission,
		Location:       models.GeoPoint{Lat: req.Latitude, Lng: req.Longitude},
		Status:         StoreStatusPending,
		RatingAvg:      5.0,
		RatingCount:    0,
	}
	if req.BusinessType != "" {
		merchant.BusinessType = &req.BusinessType
	}
	if req.Description != "" {
		merchant.Description = &req.Description
	}
	if req.CoverImageURL != "" {
		merchant.CoverImageURL = &req.CoverImageURL
	}
	if req.LogoURL != "" {
		merchant.LogoURL = &req.LogoURL
	}
	if req.FullAddress != "" {
		merchant.FullAddress = &req.FullAddress
	}
	if req.ZoneID != uuid.Nil {
		merchant.ZoneID = &req.ZoneID
	}
	if req.AvgPrepTime > 0 {
		merchant.PrepTimeAvg = &req.AvgPrepTime
	}
	if req.MinOrderAmount > 0 {
		minPaisa := int64(req.MinOrderAmount * 100)
		cfg := fmt.Sprintf(`{"min_order_amount":%d}`, minPaisa)
		merchant.Config = models.JSON(cfg)
	}

	if err := s.repo.Create(ctx, merchant); err != nil {
		return nil, fmt.Errorf("failed to create restaurant: %w", err)
	}

	s.indexMerchant(merchant)
	return merchant, nil
}

func (s *restaurantService) UpdateRestaurant(ctx context.Context, id uuid.UUID, req *UpdateRestaurantRequest) (*models.Merchant, error) {
	merchant, err := s.repo.FindByID(ctx, id)
	if err != nil || merchant == nil {
		return nil, errors.New("restaurant not found")
	}

	if req.Name != "" {
		merchant.BusinessName = req.Name
	}
	if req.Description != "" {
		merchant.Description = &req.Description
	}
	if req.CoverImageURL != "" {
		merchant.CoverImageURL = &req.CoverImageURL
	} else if req.BannerURL != "" {
		merchant.CoverImageURL = &req.BannerURL
	}
	if req.LogoURL != "" {
		merchant.LogoURL = &req.LogoURL
	}
	if req.FullAddress != "" {
		merchant.FullAddress = &req.FullAddress
	}
	if req.AvgPrepTime > 0 {
		merchant.PrepTimeAvg = &req.AvgPrepTime
	}
	if req.AutoAcceptOrders != nil {
		merchant.AutoAcceptOrders = *req.AutoAcceptOrders
	}
	if req.MinOrderAmount > 0 {
		cfg := make(map[string]interface{})
		if len(merchant.Config) > 0 {
			_ = json.Unmarshal(merchant.Config, &cfg)
		}
		cfg["min_order_amount"] = req.MinOrderAmount
		if b, err := json.Marshal(cfg); err == nil {
			merchant.Config = models.JSON(b)
		}
	}
	if req.IsFeatured != nil {
		merchant.IsFeatured = *req.IsFeatured
	}

	if err := s.repo.Update(ctx, merchant); err != nil {
		return nil, fmt.Errorf("failed to update restaurant: %w", err)
	}

	s.invalidateMenuCache(ctx, id)
	s.indexMerchant(merchant)
	return merchant, nil
}

func (s *restaurantService) UpdateStatus(ctx context.Context, id uuid.UUID, status string) error {
	merchant, err := s.repo.FindByID(ctx, id)
	if err != nil || merchant == nil {
		return errors.New("restaurant not found")
	}
	merchant.Status = status
	if err := s.repo.Update(ctx, merchant); err != nil {
		return err
	}
	s.invalidateMenuCache(ctx, id)
	go s.indexMerchant(merchant)
	return nil
}

func (s *restaurantService) UpdateBusy(ctx context.Context, id uuid.UUID, isBusy bool) error {
	return s.db.WithContext(ctx).Model(&models.Merchant{}).Where("id = ?", id).Update("is_busy", isBusy).Error
}

func (s *restaurantService) CreateProduct(ctx context.Context, req *CreateProductRequest) (*models.Product, error) {
	pricePaisa := int64(req.Price * 100)

	product := &models.Product{
		MerchantID:  req.MerchantID,
		CategoryID:  req.CategoryID,
		Name:        req.Name,
		Price:       pricePaisa,
		TrackStock:  req.TrackStock,
		IsAvailable: true,
		Status:      "active",
		SortOrder:   req.SortOrder,
	}
	if req.Description != "" {
		product.Description = &req.Description
	}
	if req.ImageURL != "" {
		product.ImageURLs = models.StringArr{req.ImageURL}
	}
	if req.SKU != "" {
		product.SKU = &req.SKU
	}
	if req.StockQty > 0 {
		product.StockQuantity = &req.StockQty
	}
	if req.PrepTimeMin > 0 {
		product.PrepTimeMin = &req.PrepTimeMin
	}
	if req.CompareAt > 0 {
		cp := int64(req.CompareAt * 100)
		product.CompareAtPrice = &cp
	}
	if req.CostPrice > 0 {
		cp := int64(req.CostPrice * 100)
		product.CostPrice = &cp
	}
	if len(req.DietaryTags) > 0 {
		product.DietaryTags = models.StringArr(req.DietaryTags)
	}

	if err := s.db.WithContext(ctx).Create(product).Error; err != nil {
		return nil, fmt.Errorf("failed to create product: %w", err)
	}

	s.indexProduct(product)
	s.invalidateMenuCache(ctx, req.MerchantID)
	return product, nil
}

func (s *restaurantService) UpdateProduct(ctx context.Context, merchantID, productID uuid.UUID, req *UpdateProductRequest) (*models.Product, error) {
	var product models.Product
	if err := s.db.WithContext(ctx).First(&product, "id = ? AND merchant_id = ?", productID, merchantID).Error; err != nil {
		return nil, errors.New("product not found for this restaurant")
	}

	if req.CategoryID != nil {
		product.CategoryID = req.CategoryID
	}
	if req.Name != nil && *req.Name != "" {
		product.Name = *req.Name
	}
	if req.NameBn != nil {
		product.NameBn = req.NameBn
	}
	if req.Description != nil {
		product.Description = req.Description
	}
	if req.DescriptionBn != nil {
		product.DescriptionBn = req.DescriptionBn
	}
	if req.ImageURL != nil && *req.ImageURL != "" {
		product.ImageURLs = models.StringArr{*req.ImageURL}
	}
	if req.Price != nil && *req.Price >= 0 {
		product.Price = int64(*req.Price*100 + 0.5)
	}
	if req.CompareAt != nil {
		if *req.CompareAt > 0 {
			ca := int64(*req.CompareAt*100 + 0.5)
			product.CompareAtPrice = &ca
		} else {
			product.CompareAtPrice = nil
		}
	}
	if req.DietaryTags != nil {
		product.DietaryTags = models.StringArr(req.DietaryTags)
	}
	if req.PrepTimeMin != nil && *req.PrepTimeMin > 0 {
		product.PrepTimeMin = req.PrepTimeMin
	}
	if req.StockQty != nil && *req.StockQty >= 0 {
		product.StockQuantity = req.StockQty
	}
	if req.IsAvailable != nil {
		product.IsAvailable = *req.IsAvailable
	}

	if err := s.db.WithContext(ctx).Save(&product).Error; err != nil {
		return nil, fmt.Errorf("failed to update product: %w", err)
	}

	s.invalidateMenuCache(ctx, merchantID)
	go s.indexProduct(&product)
	return &product, nil
}

func (s *restaurantService) DeleteProduct(ctx context.Context, merchantID, productID uuid.UUID) error {
	now := time.Now().UTC()
	res := s.db.WithContext(ctx).Model(&models.Product{}).
		Where("id = ? AND merchant_id = ? AND deleted_at IS NULL", productID, merchantID).
		Updates(map[string]interface{}{
			"deleted_at":   &now,
			"is_available": false,
			"status":       "archived",
			"updated_at":   now,
		})
	if res.Error != nil {
		return fmt.Errorf("failed to delete product: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return errors.New("product not found for this restaurant")
	}
	s.invalidateMenuCache(ctx, merchantID)
	return nil
}

func (s *restaurantService) UpdateItemAvailability(ctx context.Context, merchantID, productID uuid.UUID, isAvailable bool) error {
	res := s.db.WithContext(ctx).Model(&models.Product{}).
		Where("id = ? AND merchant_id = ? AND deleted_at IS NULL", productID, merchantID).
		Updates(map[string]interface{}{
			"is_available": isAvailable,
			"updated_at":   time.Now().UTC(),
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return errors.New("product not found for this restaurant")
	}
	s.invalidateMenuCache(ctx, merchantID)
	go func() {
		if s.searchClient == nil {
			return
		}
		var p models.Product
		if err := s.db.WithContext(ctx).First(&p, "id = ?", productID).Error; err == nil {
			s.indexProduct(&p)
		}
	}()
	return nil
}

func (s *restaurantService) ToggleFavorite(ctx context.Context, userID, merchantID uuid.UUID, add bool) error {
	if add {
		return s.repo.AddFavorite(ctx, userID, merchantID)
	}
	return s.repo.RemoveFavorite(ctx, userID, merchantID)
}

func (s *restaurantService) GetFavorites(ctx context.Context, userID uuid.UUID) ([]models.Merchant, error) {
	return s.repo.GetFavorites(ctx, userID)
}

func (s *restaurantService) GetMerchantCategories(ctx context.Context) ([]models.MerchantCategory, error) {
	return s.repo.GetAllMerchantCategories(ctx)
}

func (s *restaurantService) GetMerchantsByCategory(ctx context.Context, categoryID uuid.UUID, limit, offset int) ([]models.Merchant, error) {
	return s.repo.FindMerchantsByCategory(ctx, categoryID, limit, offset)
}

func (s *restaurantService) invalidateMenuCache(ctx context.Context, merchantID uuid.UUID) {
	if s.rdb != nil {
		_ = s.rdb.Del(ctx,
			fmt.Sprintf("rest:menu:%s", merchantID.String()),
			fmt.Sprintf("restaurant:menu:%s", merchantID.String()),
		).Err()
	}
}

func (s *restaurantService) SearchMerchants(ctx context.Context, query string, limit, offset int, coords ...float64) (*search.SearchResult, error) {
	if limit <= 0 {
		limit = 10
	}
	lat, lng := 23.7461, 90.3742
	if len(coords) >= 2 && (coords[0] != 0 || coords[1] != 0) {
		lat = coords[0]
		lng = coords[1]
	}

	var hits []NearbyMerchant
	q := "%" + strings.TrimSpace(query) + "%"
	_ = s.db.WithContext(ctx).Raw(`
		SELECT *,
			CASE WHEN location IS NOT NULL THEN
				ROUND((ST_Distance(location::geography, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography) / 1000.0)::numeric, 1)
			ELSE 2.5 END AS distance_km
		FROM merchants
		WHERE status = 'active' AND deleted_at IS NULL
			AND (business_name ILIKE ? OR description ILIKE ? OR full_address ILIKE ?)
		ORDER BY distance_km ASC, rating_avg DESC
		LIMIT ? OFFSET ?
	`, lng, lat, q, q, q, limit, offset).Scan(&hits).Error

	return &search.SearchResult{
		Hits:      hits,
		TotalHits: int64(len(hits)),
		Query:     query,
	}, nil
}

func (s *restaurantService) SearchProducts(ctx context.Context, query string, merchantID *uuid.UUID, limit, offset int, coords ...float64) (*search.SearchResult, error) {
	if limit <= 0 {
		limit = 20
	}
	lat, lng := 23.7461, 90.3742
	if len(coords) >= 2 && (coords[0] != 0 || coords[1] != 0) {
		lat = coords[0]
		lng = coords[1]
	}

	type productSearchHit struct {
		ID              uuid.UUID `json:"id" gorm:"column:id"`
		MerchantID      uuid.UUID `json:"merchant_id" gorm:"column:merchant_id"`
		MerchantName    string    `json:"merchant_name" gorm:"column:merchant_name"`
		MerchantAddress string    `json:"merchant_address,omitempty" gorm:"column:merchant_address"`
		PrepTimeAvg     int       `json:"prep_time_avg" gorm:"column:prep_time_avg"`
		DistanceKm      float64   `json:"distance_km" gorm:"column:distance_km"`
		Name            string    `json:"name" gorm:"column:name"`
		NameBn          string    `json:"name_bn,omitempty" gorm:"column:name_bn"`
		Description     string    `json:"description,omitempty" gorm:"column:description"`
		Price           int64     `json:"price" gorm:"column:price"`
		CompareAtPrice  int64     `json:"compare_at_price,omitempty" gorm:"column:compare_at_price"`
		ImageURL        string    `json:"image_url,omitempty" gorm:"column:image_url"`
		IsAvailable     bool      `json:"is_available" gorm:"column:is_available"`
	}

	var hits []productSearchHit
	sqlQuery := `
		SELECT p.id, p.merchant_id, COALESCE(m.business_name, '') as merchant_name,
			COALESCE(m.full_address, '') as merchant_address,
			COALESCE(m.prep_time_avg, 25) as prep_time_avg,
			CASE WHEN m.location IS NOT NULL THEN
				ROUND((ST_Distance(m.location::geography, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography) / 1000.0)::numeric, 1)
			ELSE 2.5 END as distance_km,
			p.name, COALESCE(p.name_bn, '') as name_bn,
			COALESCE(p.description, '') as description,
			p.price, COALESCE(p.compare_at_price, 0) as compare_at_price,
			COALESCE(p.image_urls[1], '') as image_url,
			p.is_available
		FROM products p
		LEFT JOIN merchants m ON m.id = p.merchant_id
		WHERE p.is_available = true AND p.deleted_at IS NULL
	`
	args := []interface{}{lng, lat}
	if merchantID != nil {
		sqlQuery += " AND p.merchant_id = ?"
		args = append(args, *merchantID)
	}
	if strings.TrimSpace(query) != "" {
		q := "%" + strings.TrimSpace(query) + "%"
		sqlQuery += " AND (p.name ILIKE ? OR p.name_bn ILIKE ? OR p.description ILIKE ?)"
		args = append(args, q, q, q)
	}
	sqlQuery += " ORDER BY distance_km ASC, p.price ASC LIMIT ? OFFSET ?"
	args = append(args, limit, offset)

	_ = s.db.WithContext(ctx).Raw(sqlQuery, args...).Scan(&hits).Error

	return &search.SearchResult{
		Hits:      hits,
		TotalHits: int64(len(hits)),
		Query:     query,
	}, nil
}

func (s *restaurantService) indexMerchant(m *models.Merchant) {
	if s.searchClient == nil {
		return
	}
	desc := ""
	if m.Description != nil {
		desc = *m.Description
	}
	addr := ""
	if m.FullAddress != nil {
		addr = *m.FullAddress
	}
	storeType := ""
	if m.BusinessType != nil {
		storeType = *m.BusinessType
	}
	_ = s.searchClient.IndexMerchant(&search.MerchantDoc{
		ID:           m.ID.String(),
		BusinessName: m.BusinessName,
		Slug:         m.Slug,
		Description:  desc,
		FullAddress:  addr,
		StoreType:    storeType,
		Status:       m.Status,
		RatingAvg:    m.RatingAvg,
		Latitude:     m.Location.Lat,
		Longitude:    m.Location.Lng,
		IsActive:     m.Status == "active",
		CreatedAt:    m.CreatedAt.Format(time.RFC3339),
	})
}

func (s *restaurantService) indexProduct(p *models.Product) {
	if s.searchClient == nil {
		return
	}
	desc := ""
	if p.Description != nil {
		desc = *p.Description
	}
	sku := ""
	if p.SKU != nil {
		sku = *p.SKU
	}
	catID := ""
	if p.CategoryID != nil {
		catID = p.CategoryID.String()
	}
	_ = s.searchClient.IndexProduct(&search.ProductDoc{
		ID:          p.ID.String(),
		MerchantID:  p.MerchantID.String(),
		CategoryID:  catID,
		Name:        p.Name,
		Description: desc,
		SKU:         sku,
		Price:       p.Price,
		DietaryTags: p.DietaryTags,
		Status:      p.Status,
		IsAvailable: p.IsAvailable,
		SortOrder:   p.SortOrder,
		CreatedAt:   p.CreatedAt.Format(time.RFC3339),
	})
}

func generateSlug(name string) string {
	slug := strings.ToLower(strings.TrimSpace(name))
	slug = strings.ReplaceAll(slug, " ", "-")
	slug = strings.ReplaceAll(slug, "&", "and")
	randomSuffix := rand.Intn(9000) + 1000
	return fmt.Sprintf("%s-%d", slug, randomSuffix)
}

// SearchByImage calls Gemini to identify food in an image,
// then searches products and merchants with database fallback.
func (s *restaurantService) SearchByImage(ctx context.Context, imageBase64, mimeType, geminiKey string) (*ImageSearchResponse, error) {
	var detectedFoods []string
	var err error

	if geminiKey != "" {
		detectedFoods, err = identifyFoodWithGemini(ctx, geminiKey, imageBase64, mimeType)
	}

	isFallback := false
	if err != nil || len(detectedFoods) == 0 {
		isFallback = true
		detectedFoods = []string{"কাচ্চি", "বিরিয়ানি", "বার্গার", "পিজ্জা"}
	}

	bestQuery := ""
	var bestProducts *search.SearchResult
	var bestMerchants *search.SearchResult

	// Iterate over detected food keywords to find the most accurate matches in database & Meilisearch
	for _, food := range detectedFoods {
		food = strings.TrimSpace(food)
		if food == "" {
			continue
		}
		if bestProducts == nil || bestProducts.TotalHits == 0 {
			if prods, pErr := s.SearchProducts(ctx, food, nil, 20, 0); pErr == nil && prods != nil && prods.TotalHits > 0 {
				bestProducts = prods
				if bestQuery == "" {
					bestQuery = food
				}
			}
		}
		if bestMerchants == nil || bestMerchants.TotalHits == 0 {
			if merchs, mErr := s.SearchMerchants(ctx, food, 10, 0); mErr == nil && merchs != nil && merchs.TotalHits > 0 {
				bestMerchants = merchs
				if bestQuery == "" {
					bestQuery = food
				}
			}
		}
	}

	if bestQuery == "" && len(detectedFoods) > 0 {
		bestQuery = detectedFoods[0]
	}
	if bestProducts == nil && bestQuery != "" {
		bestProducts, _ = s.SearchProducts(ctx, bestQuery, nil, 20, 0)
	}
	if bestMerchants == nil && bestQuery != "" {
		bestMerchants, _ = s.SearchMerchants(ctx, bestQuery, 10, 0)
	}

	resp := &ImageSearchResponse{
		DetectedFoods: detectedFoods,
		QueryUsed:     bestQuery,
		IsFallback:    isFallback,
		Products:      bestProducts,
		Merchants:     bestMerchants,
	}

	return resp, nil
}

// geminiRequest mirrors the Gemini generateContent API request shape.
type geminiRequest struct {
	Contents []geminiContent `json:"contents"`
}

type geminiContent struct {
	Parts []geminiPart `json:"parts"`
}

type geminiPart struct {
	Text       string        `json:"text,omitempty"`
	InlineData *geminiInline `json:"inlineData,omitempty"`
}

type geminiInline struct {
	MimeType string `json:"mimeType"`
	Data     string `json:"data"`
}

type geminiResponse struct {
	Candidates []struct {
		Content struct {
			Parts []struct {
				Text string `json:"text"`
			} `json:"parts"`
		} `json:"content"`
	} `json:"candidates"`
}

func identifyFoodWithGemini(ctx context.Context, apiKey, imageBase64, mimeType string) ([]string, error) {
	payload := geminiRequest{
		Contents: []geminiContent{
			{
				Parts: []geminiPart{
					{
						InlineData: &geminiInline{
							MimeType: mimeType,
							Data:     imageBase64,
						},
					},
					{
						Text: `Identify all food items in this food photo. Return a JSON array of search keywords containing both Bengali and English food names (e.g., ["কাচ্চি", "kacchi", "biryani", "mutton"]). Maximum 5 keywords. Return ONLY the JSON array, no markdown fences or explanation.`,
					},
				},
			},
		},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	models := []string{"gemini-2.0-flash", "gemini-2.0-flash-lite", "gemini-1.5-flash"}
	var lastErr error

	httpClient := &http.Client{
		Timeout: 6 * time.Second,
	}

	for _, model := range models {
		url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s", model, apiKey)
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", "application/json")

		res, err := httpClient.Do(req)
		if err != nil {
			lastErr = err
			continue
		}

		if res.StatusCode != http.StatusOK {
			rawBody, _ := io.ReadAll(res.Body)
			res.Body.Close()
			lastErr = fmt.Errorf("gemini API error (%s) %d: %s", model, res.StatusCode, string(rawBody))
			continue
		}

		var apiResp geminiResponse
		if err := json.NewDecoder(res.Body).Decode(&apiResp); err != nil {
			res.Body.Close()
			lastErr = err
			continue
		}
		res.Body.Close()

		if len(apiResp.Candidates) == 0 || len(apiResp.Candidates[0].Content.Parts) == 0 {
			return []string{}, nil
		}

		text := strings.TrimSpace(apiResp.Candidates[0].Content.Parts[0].Text)
		// Extract JSON array from the response text (handling possible markdown or prose wrapper).
		start := strings.Index(text, "[")
		end := strings.LastIndex(text, "]")
		if start == -1 || end == -1 || end <= start {
			// Fallback: treat the whole text as a comma-separated list.
			parts := strings.Split(text, ",")
			var foods []string
			for _, p := range parts {
				p = strings.Trim(p, " \t\r\n\"'`[]")
				if p != "" {
					foods = append(foods, p)
				}
			}
			return foods, nil
		}

		var foods []string
		if err := json.Unmarshal([]byte(text[start:end+1]), &foods); err == nil && len(foods) > 0 {
			return foods, nil
		}
		return []string{}, nil
	}

	return nil, lastErr
}
