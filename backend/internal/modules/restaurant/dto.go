package restaurant

type CreateRestaurantRequest struct {
	Name             string    `json:"name" validate:"required,min=2,max=150"`
	StoreType        StoreType `json:"store_type,omitempty"`
	Description      string    `json:"description,omitempty"`
	BannerURL        string    `json:"banner_url,omitempty"`
	LogoURL          string    `json:"logo_url,omitempty"`
	AddressLine      string    `json:"address_line" validate:"required"`
	Latitude         float64   `json:"latitude" validate:"required"`
	Longitude        float64   `json:"longitude" validate:"required"`
	ZoneID           uint      `json:"zone_id" validate:"required"`
	CommissionRate   float64   `json:"commission_rate,omitempty"`
	AvgPrepTime      int       `json:"avg_prep_time,omitempty"`
	MinOrderAmount   float64   `json:"min_order_amount,omitempty"`
	AutoAcceptOrders bool      `json:"auto_accept_orders,omitempty"`
}

type UpdateRestaurantRequest struct {
	Name             string   `json:"name,omitempty"`
	Description      string   `json:"description,omitempty"`
	BannerURL        string   `json:"banner_url,omitempty"`
	LogoURL          string   `json:"logo_url,omitempty"`
	AddressLine      string   `json:"address_line,omitempty"`
	AvgPrepTime      int      `json:"avg_prep_time,omitempty"`
	MinOrderAmount   float64  `json:"min_order_amount,omitempty"`
	AutoAcceptOrders *bool    `json:"auto_accept_orders,omitempty"`
	IsBusy           *bool    `json:"is_busy,omitempty"`
	IsActive         *bool    `json:"is_active,omitempty"`
}

type CreateCategoryRequest struct {
	RestaurantID uint   `json:"restaurant_id" validate:"required"`
	Name         string `json:"name" validate:"required"`
	Slug         string `json:"slug,omitempty"`
	Priority     int    `json:"priority,omitempty"`
}

type CreateMenuItemRequest struct {
	RestaurantID  uint      `json:"restaurant_id" validate:"required"`
	CategoryID    uint      `json:"category_id" validate:"required"`
	Name          string    `json:"name" validate:"required,min=2,max=150"`
	Description   string    `json:"description,omitempty"`
	ImageURL      string    `json:"image_url,omitempty"`
	BasePrice     float64   `json:"base_price" validate:"required,min=0"`
	DiscountPrice float64   `json:"discount_price,omitempty"`
	CostPrice     float64   `json:"cost_price,omitempty"`
	SKU           string    `json:"sku,omitempty"`
	StockQuantity int       `json:"stock_quantity,omitempty"`
	TrackStock    bool      `json:"track_stock,omitempty"`
	FoodType      FoodType  `json:"food_type,omitempty"`
	SpicyLevel    string    `json:"spicy_level,omitempty"`
	Priority      int       `json:"priority,omitempty"`
}

type UpdateItemAvailabilityRequest struct {
	IsAvailable bool `json:"is_available"`
}

type LinkCuisineRequest struct {
	CuisineTagID uint `json:"cuisine_tag_id" validate:"required"`
}
