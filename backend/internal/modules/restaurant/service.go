package restaurant

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type RestaurantService interface {
	GetRestaurants(ctx context.Context, zoneID *uuid.UUID, businessType *string, limit, offset int) ([]models.Merchant, error)
	GetNearbyRestaurants(ctx context.Context, lat, lng float64, radiusKm float64, businessType *string, limit int) ([]NearbyMerchant, error)
	GetRestaurantByID(ctx context.Context, id uuid.UUID) (*models.Merchant, error)
	GetRestaurantBySlug(ctx context.Context, slug string) (*models.Merchant, error)
	GetRestaurantMenu(ctx context.Context, merchantID uuid.UUID) ([]models.ProductCategory, error)
	CreateRestaurant(ctx context.Context, ownerID uuid.UUID, req *CreateRestaurantRequest) (*models.Merchant, error)
	UpdateRestaurant(ctx context.Context, id uuid.UUID, req *UpdateRestaurantRequest) (*models.Merchant, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status string) error
	CreateProduct(ctx context.Context, req *CreateProductRequest) (*models.Product, error)
	UpdateItemAvailability(ctx context.Context, merchantID, productID uuid.UUID, isAvailable bool) error
	ToggleFavorite(ctx context.Context, userID, merchantID uuid.UUID, add bool) error
	GetFavorites(ctx context.Context, userID uuid.UUID) ([]models.Merchant, error)
	GetMerchantCategories(ctx context.Context) ([]models.MerchantCategory, error)
	GetMerchantsByCategory(ctx context.Context, categoryID uuid.UUID, limit, offset int) ([]models.Merchant, error)
}

type restaurantService struct {
	repo RestaurantRepository
	db   *gorm.DB
	rdb  *redis.Client
}

func NewRestaurantService(repo RestaurantRepository, db *gorm.DB, rdb *redis.Client) RestaurantService {
	return &restaurantService{repo: repo, db: db, rdb: rdb}
}

func (s *restaurantService) GetRestaurants(ctx context.Context, zoneID *uuid.UUID, businessType *string, limit, offset int) ([]models.Merchant, error) {
	return s.repo.FindAll(ctx, zoneID, businessType, limit, offset)
}

func (s *restaurantService) GetNearbyRestaurants(ctx context.Context, lat, lng float64, radiusKm float64, businessType *string, limit int) ([]NearbyMerchant, error) {
	return s.repo.FindNear(ctx, lat, lng, radiusKm, businessType, limit)
}

func (s *restaurantService) GetRestaurantByID(ctx context.Context, id uuid.UUID) (*models.Merchant, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *restaurantService) GetRestaurantBySlug(ctx context.Context, slug string) (*models.Merchant, error) {
	return s.repo.FindBySlug(ctx, slug)
}

func (s *restaurantService) GetRestaurantMenu(ctx context.Context, merchantID uuid.UUID) ([]models.ProductCategory, error) {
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
	if req.IsFeatured != nil {
		merchant.IsFeatured = *req.IsFeatured
	}

	if err := s.repo.Update(ctx, merchant); err != nil {
		return nil, fmt.Errorf("failed to update restaurant: %w", err)
	}

	s.invalidateMenuCache(ctx, id)
	return merchant, nil
}

func (s *restaurantService) UpdateStatus(ctx context.Context, id uuid.UUID, status string) error {
	merchant, err := s.repo.FindByID(ctx, id)
	if err != nil || merchant == nil {
		return errors.New("restaurant not found")
	}
	merchant.Status = status
	return s.repo.Update(ctx, merchant)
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
	if req.SKU != "" {
		product.SKU = &req.SKU
	}
	if req.StockQty > 0 {
		product.StockQuantity = &req.StockQty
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

	s.invalidateMenuCache(ctx, req.MerchantID)
	return product, nil
}

func (s *restaurantService) UpdateItemAvailability(ctx context.Context, merchantID, productID uuid.UUID, isAvailable bool) error {
	if err := s.repo.UpdateItemAvailability(ctx, productID, isAvailable); err != nil {
		return err
	}
	s.invalidateMenuCache(ctx, merchantID)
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
		_ = s.rdb.Del(ctx, fmt.Sprintf("rest:menu:%s", merchantID.String())).Err()
	}
}

func generateSlug(name string) string {
	slug := strings.ToLower(strings.TrimSpace(name))
	slug = strings.ReplaceAll(slug, " ", "-")
	slug = strings.ReplaceAll(slug, "&", "and")
	randomSuffix := rand.Intn(9000) + 1000
	return fmt.Sprintf("%s-%d", slug, randomSuffix)
}
