package restaurant

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type RestaurantService interface {
	GetRestaurants(ctx context.Context, zoneID *uint, storeType *StoreType, limit, offset int) ([]Restaurant, error)
	GetNearbyRestaurants(ctx context.Context, lat, lng float64, radiusKm float64, storeType *StoreType, limit int) ([]NearbyRestaurant, error)
	GetRestaurantByID(ctx context.Context, id uint) (*Restaurant, error)
	GetRestaurantBySlug(ctx context.Context, slug string) (*Restaurant, error)
	GetRestaurantMenu(ctx context.Context, restaurantID uint) ([]Category, error)
	CreateRestaurant(ctx context.Context, ownerID uint, req *CreateRestaurantRequest) (*Restaurant, error)
	UpdateRestaurant(ctx context.Context, id uint, req *UpdateRestaurantRequest) (*Restaurant, error)
	ToggleBusy(ctx context.Context, id uint, isBusy bool) error
	UpdateStatus(ctx context.Context, id uint, status StoreStatus) error
	CreateMenuItem(ctx context.Context, req *CreateMenuItemRequest) (*MenuItem, error)
	UpdateItemAvailability(ctx context.Context, restaurantID, itemID uint, isAvailable bool) error
	ToggleFavorite(ctx context.Context, customerID, restaurantID uint, add bool) error
	GetFavorites(ctx context.Context, customerID uint) ([]Restaurant, error)
	GetCuisineTags(ctx context.Context) ([]CuisineTag, error)
	GetRestaurantsByCuisine(ctx context.Context, cuisineTagID uint, limit, offset int) ([]Restaurant, error)
	LinkCuisine(ctx context.Context, restaurantID, cuisineTagID uint) error
	UnlinkCuisine(ctx context.Context, restaurantID, cuisineTagID uint) error
}

type restaurantService struct {
	repo RestaurantRepository
	db   *gorm.DB
	rdb  *redis.Client
}

func NewRestaurantService(repo RestaurantRepository, db *gorm.DB, rdb *redis.Client) RestaurantService {
	return &restaurantService{repo: repo, db: db, rdb: rdb}
}

func (s *restaurantService) GetRestaurants(ctx context.Context, zoneID *uint, storeType *StoreType, limit, offset int) ([]Restaurant, error) {
	return s.repo.FindAll(ctx, zoneID, storeType, limit, offset)
}

func (s *restaurantService) GetNearbyRestaurants(ctx context.Context, lat, lng float64, radiusKm float64, storeType *StoreType, limit int) ([]NearbyRestaurant, error) {
	return s.repo.FindNear(ctx, lat, lng, radiusKm, storeType, limit)
}

func (s *restaurantService) GetRestaurantByID(ctx context.Context, id uint) (*Restaurant, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *restaurantService) GetRestaurantBySlug(ctx context.Context, slug string) (*Restaurant, error) {
	return s.repo.FindBySlug(ctx, slug)
}

// GetRestaurantMenu uses Cache-Aside pattern (Redis Key: rest:menu:<id>, TTL: 1 hr)
func (s *restaurantService) GetRestaurantMenu(ctx context.Context, restaurantID uint) ([]Category, error) {
	cacheKey := fmt.Sprintf("rest:menu:%d", restaurantID)

	// 1. Try reading from Redis cache
	if s.rdb != nil {
		cachedData, err := s.rdb.Get(ctx, cacheKey).Result()
		if err == nil && cachedData != "" {
			var categories []Category
			if json.Unmarshal([]byte(cachedData), &categories) == nil {
				return categories, nil
			}
		}
	}

	// 2. Fallback to PostgreSQL
	categories, err := s.repo.GetMenuWithItems(ctx, restaurantID)
	if err != nil {
		return nil, err
	}

	// 3. Cache the menu in Redis with 1 hour TTL
	if s.rdb != nil && len(categories) > 0 {
		jsonData, err := json.Marshal(categories)
		if err == nil {
			_ = s.rdb.Set(ctx, cacheKey, string(jsonData), 1*time.Hour).Err()
		}
	}

	return categories, nil
}

func (s *restaurantService) CreateRestaurant(ctx context.Context, ownerID uint, req *CreateRestaurantRequest) (*Restaurant, error) {
	slug := generateSlug(req.Name)

	storeType := req.StoreType
	if storeType == "" {
		storeType = StoreTypeRestaurant
	}

	commission := req.CommissionRate
	if commission <= 0 {
		commission = 15.00 // Default 15% platform commission
	}

	avgPrep := req.AvgPrepTime
	if avgPrep <= 0 {
		avgPrep = 25 // Default 25 minutes
	}

	rest := &Restaurant{
		OwnerID:          ownerID,
		ZoneID:           req.ZoneID,
		Name:             req.Name,
		Slug:             slug,
		StoreType:        storeType,
		Description:      req.Description,
		BannerURL:        req.BannerURL,
		LogoURL:          req.LogoURL,
		AddressLine:      req.AddressLine,
		Latitude:         req.Latitude,
		Longitude:        req.Longitude,
		CommissionRate:   commission,
		AvgPrepTime:      avgPrep,
		MinOrderAmount:   req.MinOrderAmount,
		AutoAcceptOrders: req.AutoAcceptOrders,
		IsActive:         true,
		Status:           StoreStatusPending,
		Rating:           5.0,
		TotalReviews:     0,
	}

	if err := s.repo.Create(ctx, rest); err != nil {
		return nil, fmt.Errorf("failed to create restaurant: %w", err)
	}

	return rest, nil
}

func (s *restaurantService) UpdateRestaurant(ctx context.Context, id uint, req *UpdateRestaurantRequest) (*Restaurant, error) {
	rest, err := s.repo.FindByID(ctx, id)
	if err != nil || rest == nil {
		return nil, errors.New("restaurant not found")
	}

	if req.Name != "" {
		rest.Name = req.Name
	}
	if req.Description != "" {
		rest.Description = req.Description
	}
	if req.BannerURL != "" {
		rest.BannerURL = req.BannerURL
	}
	if req.LogoURL != "" {
		rest.LogoURL = req.LogoURL
	}
	if req.AddressLine != "" {
		rest.AddressLine = req.AddressLine
	}
	if req.AvgPrepTime > 0 {
		rest.AvgPrepTime = req.AvgPrepTime
	}
	if req.MinOrderAmount >= 0 {
		rest.MinOrderAmount = req.MinOrderAmount
	}
	if req.AutoAcceptOrders != nil {
		rest.AutoAcceptOrders = *req.AutoAcceptOrders
	}
	if req.IsBusy != nil {
		rest.IsBusy = *req.IsBusy
	}
	if req.IsActive != nil {
		rest.IsActive = *req.IsActive
	}

	if err := s.repo.Update(ctx, rest); err != nil {
		return nil, fmt.Errorf("failed to update restaurant: %w", err)
	}

	s.invalidateMenuCache(ctx, id)
	return rest, nil
}

func (s *restaurantService) ToggleBusy(ctx context.Context, id uint, isBusy bool) error {
	rest, err := s.repo.FindByID(ctx, id)
	if err != nil || rest == nil {
		return errors.New("restaurant not found")
	}
	rest.IsBusy = isBusy
	return s.repo.Update(ctx, rest)
}

func (s *restaurantService) UpdateStatus(ctx context.Context, id uint, status StoreStatus) error {
	rest, err := s.repo.FindByID(ctx, id)
	if err != nil || rest == nil {
		return errors.New("restaurant not found")
	}
	rest.Status = status
	return s.repo.Update(ctx, rest)
}

func (s *restaurantService) CreateMenuItem(ctx context.Context, req *CreateMenuItemRequest) (*MenuItem, error) {
	foodType := req.FoodType
	if foodType == "" {
		foodType = FoodTypeHalal
	}

	spicy := req.SpicyLevel
	if spicy == "" {
		spicy = "MEDIUM"
	}

	item := &MenuItem{
		RestaurantID:  req.RestaurantID,
		CategoryID:    req.CategoryID,
		Name:          req.Name,
		Description:   req.Description,
		ImageURL:      req.ImageURL,
		BasePrice:     req.BasePrice,
		DiscountPrice: req.DiscountPrice,
		CostPrice:     req.CostPrice,
		SKU:           req.SKU,
		StockQuantity: req.StockQuantity,
		TrackStock:    req.TrackStock,
		FoodType:      foodType,
		SpicyLevel:    spicy,
		Priority:      req.Priority,
		IsAvailable:   true,
	}

	if err := s.db.WithContext(ctx).Create(item).Error; err != nil {
		return nil, fmt.Errorf("failed to create menu item: %w", err)
	}

	s.invalidateMenuCache(ctx, req.RestaurantID)
	return item, nil
}

func (s *restaurantService) UpdateItemAvailability(ctx context.Context, restaurantID, itemID uint, isAvailable bool) error {
	if err := s.repo.UpdateItemAvailability(ctx, itemID, isAvailable); err != nil {
		return err
	}
	s.invalidateMenuCache(ctx, restaurantID)
	return nil
}

func (s *restaurantService) ToggleFavorite(ctx context.Context, customerID, restaurantID uint, add bool) error {
	if add {
		return s.repo.AddFavorite(ctx, customerID, restaurantID)
	}
	return s.repo.RemoveFavorite(ctx, customerID, restaurantID)
}

func (s *restaurantService) GetFavorites(ctx context.Context, customerID uint) ([]Restaurant, error) {
	return s.repo.GetFavorites(ctx, customerID)
}

func (s *restaurantService) GetCuisineTags(ctx context.Context) ([]CuisineTag, error) {
	return s.repo.GetAllCuisineTags(ctx)
}

func (s *restaurantService) GetRestaurantsByCuisine(ctx context.Context, cuisineTagID uint, limit, offset int) ([]Restaurant, error) {
	return s.repo.FindRestaurantsByCuisine(ctx, cuisineTagID, limit, offset)
}

func (s *restaurantService) LinkCuisine(ctx context.Context, restaurantID, cuisineTagID uint) error {
	return s.repo.AddCuisineToRestaurant(ctx, restaurantID, cuisineTagID)
}

func (s *restaurantService) UnlinkCuisine(ctx context.Context, restaurantID, cuisineTagID uint) error {
	return s.repo.RemoveCuisineFromRestaurant(ctx, restaurantID, cuisineTagID)
}

func (s *restaurantService) invalidateMenuCache(ctx context.Context, restaurantID uint) {
	if s.rdb != nil {
		_ = s.rdb.Del(ctx, fmt.Sprintf("rest:menu:%d", restaurantID)).Err()
	}
}

func generateSlug(name string) string {
	slug := strings.ToLower(strings.TrimSpace(name))
	slug = strings.ReplaceAll(slug, " ", "-")
	slug = strings.ReplaceAll(slug, "&", "and")
	randomSuffix := rand.Intn(9000) + 1000
	return fmt.Sprintf("%s-%d", slug, randomSuffix)
}
