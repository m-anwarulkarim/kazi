package restaurant

import (
	"context"
	"errors"

	"gorm.io/gorm"
)

type NearbyRestaurant struct {
	Restaurant
	DistanceKm float64 `json:"distance_km"`
}

type RestaurantRepository interface {
	FindAll(ctx context.Context, zoneID *uint, storeType *StoreType, limit, offset int) ([]Restaurant, error)
	FindNear(ctx context.Context, lat, lng float64, radiusKm float64, storeType *StoreType, limit int) ([]NearbyRestaurant, error)
	FindByID(ctx context.Context, id uint) (*Restaurant, error)
	FindBySlug(ctx context.Context, slug string) (*Restaurant, error)
	GetMenuWithItems(ctx context.Context, restaurantID uint) ([]Category, error)
	GetItemWithAddons(ctx context.Context, itemID uint) (*MenuItem, error)
	UpdateItemAvailability(ctx context.Context, itemID uint, isAvailable bool) error
	Create(ctx context.Context, restaurant *Restaurant) error
	Update(ctx context.Context, restaurant *Restaurant) error
	AddFavorite(ctx context.Context, customerID uint, restaurantID uint) error
	RemoveFavorite(ctx context.Context, customerID uint, restaurantID uint) error
	GetFavorites(ctx context.Context, customerID uint) ([]Restaurant, error)
	GetAllCuisineTags(ctx context.Context) ([]CuisineTag, error)
	FindRestaurantsByCuisine(ctx context.Context, cuisineTagID uint, limit, offset int) ([]Restaurant, error)
	AddCuisineToRestaurant(ctx context.Context, restaurantID, cuisineTagID uint) error
	RemoveCuisineFromRestaurant(ctx context.Context, restaurantID, cuisineTagID uint) error
}

type restaurantRepository struct {
	db *gorm.DB
}

func NewRestaurantRepository(db *gorm.DB) RestaurantRepository {
	return &restaurantRepository{db: db}
}

func (r *restaurantRepository) FindAll(ctx context.Context, zoneID *uint, storeType *StoreType, limit, offset int) ([]Restaurant, error) {
	var list []Restaurant
	query := r.db.WithContext(ctx).Model(&Restaurant{}).Where("is_active = ? AND status = ?", true, StoreStatusApproved)

	if zoneID != nil {
		query = query.Where("zone_id = ?", *zoneID)
	}
	if storeType != nil {
		query = query.Where("store_type = ?", *storeType)
	}

	if limit <= 0 {
		limit = 20
	}

	err := query.Order("rating DESC, total_reviews DESC").Limit(limit).Offset(offset).Find(&list).Error
	return list, err
}

// FindNear performs an ultra-fast Haversine spatial query for stores within radius km
func (r *restaurantRepository) FindNear(ctx context.Context, lat, lng float64, radiusKm float64, storeType *StoreType, limit int) ([]NearbyRestaurant, error) {
	if limit <= 0 {
		limit = 20
	}
	if radiusKm <= 0 {
		radiusKm = 10.0
	}

	query := `
		SELECT * FROM (
			SELECT *, (
				6371 * acos(
					cos(radians(?)) * cos(radians(latitude)) *
					cos(radians(longitude) - radians(?)) +
					sin(radians(?)) * sin(radians(latitude))
				)
			) AS distance_km
			FROM restaurants
			WHERE is_active = true AND status = 'APPROVED'
	`
	args := []interface{}{lat, lng, lat}

	if storeType != nil {
		query += " AND store_type = ?"
		args = append(args, *storeType)
	}

	query += `
		) AS nearby_sub
		WHERE distance_km <= ?
		ORDER BY distance_km ASC
		LIMIT ?
	`
	args = append(args, radiusKm, limit)

	var results []NearbyRestaurant
	err := r.db.WithContext(ctx).Raw(query, args...).Scan(&results).Error
	return results, err
}

func (r *restaurantRepository) FindByID(ctx context.Context, id uint) (*Restaurant, error) {
	var rest Restaurant
	err := r.db.WithContext(ctx).Preload("Zone").Preload("Schedules").Preload("Cuisines.CuisineTag").First(&rest, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &rest, err
}

func (r *restaurantRepository) FindBySlug(ctx context.Context, slug string) (*Restaurant, error) {
	var rest Restaurant
	err := r.db.WithContext(ctx).Preload("Zone").Preload("Schedules").Preload("Cuisines.CuisineTag").Where("slug = ?", slug).First(&rest).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &rest, err
}

func (r *restaurantRepository) GetMenuWithItems(ctx context.Context, restaurantID uint) ([]Category, error) {
	var categories []Category
	err := r.db.WithContext(ctx).Where("restaurant_id = ? AND is_active = ?", restaurantID, true).
		Order("priority ASC").
		Preload("Items", func(db *gorm.DB) *gorm.DB {
			return db.Order("priority ASC")
		}).
		Preload("Items.AddonGroups.Options").
		Find(&categories).Error
	return categories, err
}

func (r *restaurantRepository) GetItemWithAddons(ctx context.Context, itemID uint) (*MenuItem, error) {
	var item MenuItem
	err := r.db.WithContext(ctx).Preload("AddonGroups.Options").First(&item, itemID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &item, err
}

func (r *restaurantRepository) UpdateItemAvailability(ctx context.Context, itemID uint, isAvailable bool) error {
	return r.db.WithContext(ctx).Model(&MenuItem{}).Where("id = ?", itemID).Update("is_available", isAvailable).Error
}

func (r *restaurantRepository) Create(ctx context.Context, restaurant *Restaurant) error {
	return r.db.WithContext(ctx).Create(restaurant).Error
}

func (r *restaurantRepository) Update(ctx context.Context, restaurant *Restaurant) error {
	return r.db.WithContext(ctx).Save(restaurant).Error
}

func (r *restaurantRepository) AddFavorite(ctx context.Context, customerID uint, restaurantID uint) error {
	fav := FavoriteRestaurant{
		CustomerID:   customerID,
		RestaurantID: restaurantID,
	}
	return r.db.WithContext(ctx).Where("customer_id = ? AND restaurant_id = ?", customerID, restaurantID).FirstOrCreate(&fav).Error
}

func (r *restaurantRepository) RemoveFavorite(ctx context.Context, customerID uint, restaurantID uint) error {
	return r.db.WithContext(ctx).Where("customer_id = ? AND restaurant_id = ?", customerID, restaurantID).Delete(&FavoriteRestaurant{}).Error
}

func (r *restaurantRepository) GetFavorites(ctx context.Context, customerID uint) ([]Restaurant, error) {
	var list []Restaurant
	err := r.db.WithContext(ctx).
		Joins("JOIN favorite_restaurants ON favorite_restaurants.restaurant_id = restaurants.id").
		Where("favorite_restaurants.customer_id = ? AND restaurants.is_active = ?", customerID, true).
		Find(&list).Error
	return list, err
}

func (r *restaurantRepository) GetAllCuisineTags(ctx context.Context) ([]CuisineTag, error) {
	var tags []CuisineTag
	err := r.db.WithContext(ctx).Where("is_active = ?", true).Order("priority DESC").Find(&tags).Error
	return tags, err
}

func (r *restaurantRepository) FindRestaurantsByCuisine(ctx context.Context, cuisineTagID uint, limit, offset int) ([]Restaurant, error) {
	if limit <= 0 {
		limit = 20
	}
	var list []Restaurant
	err := r.db.WithContext(ctx).
		Joins("JOIN restaurant_cuisines ON restaurant_cuisines.restaurant_id = restaurants.id").
		Where("restaurant_cuisines.cuisine_tag_id = ? AND restaurants.is_active = ? AND restaurants.status = ?", cuisineTagID, true, StoreStatusApproved).
		Order("restaurants.rating DESC").
		Limit(limit).Offset(offset).
		Find(&list).Error
	return list, err
}

func (r *restaurantRepository) AddCuisineToRestaurant(ctx context.Context, restaurantID, cuisineTagID uint) error {
	link := RestaurantCuisine{
		RestaurantID: restaurantID,
		CuisineTagID: cuisineTagID,
	}
	return r.db.WithContext(ctx).Where("restaurant_id = ? AND cuisine_tag_id = ?", restaurantID, cuisineTagID).FirstOrCreate(&link).Error
}

func (r *restaurantRepository) RemoveCuisineFromRestaurant(ctx context.Context, restaurantID, cuisineTagID uint) error {
	return r.db.WithContext(ctx).Where("restaurant_id = ? AND cuisine_tag_id = ?", restaurantID, cuisineTagID).Delete(&RestaurantCuisine{}).Error
}
