package restaurant

import "github.com/google/uuid"

type CreateRestaurantRequest struct {
	Name             string    `json:"name" validate:"required,min=2,max=150"`
	BusinessType     string    `json:"business_type,omitempty"`
	Description      string    `json:"description,omitempty"`
	CoverImageURL    string    `json:"cover_image_url,omitempty"`
	LogoURL          string    `json:"logo_url,omitempty"`
	FullAddress      string    `json:"full_address" validate:"required"`
	Latitude         float64   `json:"latitude" validate:"required"`
	Longitude        float64   `json:"longitude" validate:"required"`
	ZoneID           uuid.UUID `json:"zone_id" validate:"required"`
	CommissionRate   float64   `json:"commission_rate,omitempty"`
	AvgPrepTime      int       `json:"avg_prep_time,omitempty"`
	MinOrderAmount   float64   `json:"min_order_amount,omitempty"`
}

type UpdateRestaurantRequest struct {
	Name           string   `json:"name,omitempty"`
	Description    string   `json:"description,omitempty"`
	CoverImageURL  string   `json:"cover_image_url,omitempty"`
	LogoURL        string   `json:"logo_url,omitempty"`
	FullAddress    string   `json:"full_address,omitempty"`
	AvgPrepTime    int      `json:"avg_prep_time,omitempty"`
	MinOrderAmount float64  `json:"min_order_amount,omitempty"`
	IsFeatured     *bool    `json:"is_featured,omitempty"`
}

type CreateCategoryRequest struct {
	MerchantID uuid.UUID `json:"merchant_id" validate:"required"`
	Name       string    `json:"name" validate:"required"`
	SortOrder  int       `json:"sort_order,omitempty"`
}

type CreateProductRequest struct {
	MerchantID  uuid.UUID  `json:"merchant_id" validate:"required"`
	CategoryID  *uuid.UUID `json:"category_id,omitempty"`
	Name        string     `json:"name" validate:"required,min=2,max=200"`
	Description string     `json:"description,omitempty"`
	Price       float64    `json:"price" validate:"required,min=0"`
	CompareAt   float64    `json:"compare_at_price,omitempty"`
	CostPrice   float64    `json:"cost_price,omitempty"`
	SKU         string     `json:"sku,omitempty"`
	StockQty    int        `json:"stock_quantity,omitempty"`
	TrackStock  bool       `json:"track_stock,omitempty"`
	DietaryTags []string   `json:"dietary_tags,omitempty"`
	SortOrder   int        `json:"sort_order,omitempty"`
}

type UpdateItemAvailabilityRequest struct {
	IsAvailable bool `json:"is_available"`
}

type LinkCategoryRequest struct {
	CategoryID uuid.UUID `json:"category_id" validate:"required"`
}
