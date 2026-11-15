package restaurant

import (
	"time"

	"gorm.io/gorm"
)

type StoreType string

const (
	StoreTypeRestaurant StoreType = "RESTAURANT"
	StoreTypeGrocery    StoreType = "GROCERY_MART"
	StoreTypePharmacy   StoreType = "PHARMACY"
	StoreTypeExpress    StoreType = "EXPRESS"
	StoreTypeBakery     StoreType = "BAKERY"
	StoreTypeMart       StoreType = "MART"
)

type StoreStatus string

const (
	StoreStatusPending   StoreStatus = "PENDING_APPROVAL"
	StoreStatusApproved  StoreStatus = "APPROVED"
	StoreStatusSuspended StoreStatus = "SUSPENDED"
)

// Zone represents a geofenced delivery territory with pricing rules and polygon geometry
type Zone struct {
	ID              uint           `gorm:"primaryKey" json:"id"`
	Name            string         `gorm:"size:100;not null" json:"name"` // e.g., Dhanmondi, Gulshan
	City            string         `gorm:"size:100;default:'Dhaka';index" json:"city"`
	BaseDeliveryFee float64        `gorm:"type:decimal(10,2);default:30.00" json:"base_delivery_fee"`
	PerKmFee        float64        `gorm:"type:decimal(10,2);default:10.00" json:"per_km_fee"`
	SurgeMultiplier float64        `gorm:"type:decimal(4,2);default:1.00" json:"surge_multiplier"`
	PolygonGeoJSON  string         `gorm:"type:text" json:"polygon_geojson,omitempty"` // Map polygon boundary
	IsActive        bool           `gorm:"default:true;index" json:"is_active"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`
}

// Restaurant represents an onboarded merchant (Restaurant or Grocery Mart)
type Restaurant struct {
	ID             uint           `gorm:"primaryKey" json:"id"`
	OwnerID        uint           `gorm:"index;not null" json:"owner_id"`
	ZoneID         uint           `gorm:"index;not null" json:"zone_id"`
	Name           string         `gorm:"size:150;not null;index" json:"name"`
	Slug           string         `gorm:"size:150;uniqueIndex;not null" json:"slug"`
	StoreType      StoreType      `gorm:"type:varchar(30);default:'RESTAURANT';index" json:"store_type"`
	Description    string         `gorm:"type:text" json:"description,omitempty"`
	BannerURL      string         `gorm:"size:255" json:"banner_url,omitempty"`
	LogoURL        string         `gorm:"size:255" json:"logo_url,omitempty"`
	AddressLine    string         `gorm:"type:text;not null" json:"address_line"`
	Latitude       float64        `gorm:"type:decimal(10,8);not null;index" json:"latitude"`
	Longitude      float64        `gorm:"type:decimal(11,8);not null;index" json:"longitude"`
	CommissionRate float64        `gorm:"type:decimal(5,2);default:15.00" json:"commission_rate"`
	AvgPrepTime    int            `gorm:"default:25" json:"avg_prep_time"` // in minutes
	Rating         float64        `gorm:"type:decimal(2,1);default:5.0;index" json:"rating"`
	TotalReviews   int            `gorm:"default:0" json:"total_reviews"`
	IsBusy         bool           `gorm:"default:false" json:"is_busy"` // Rush-hour toggle (+15m)
	MinOrderAmount float64        `gorm:"type:decimal(10,2);default:0.00" json:"min_order_amount"`
	AutoAcceptOrders bool         `gorm:"default:false" json:"auto_accept_orders"`
	IsActive       bool           `gorm:"default:true;index" json:"is_active"`
	Status         StoreStatus    `gorm:"type:varchar(30);default:'PENDING_APPROVAL';index" json:"status"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`

	IsFeatured     bool           `gorm:"default:false;index" json:"is_featured"`
	IsNew          bool           `gorm:"default:false;index" json:"is_new"`
	HasFreeDelivery bool          `gorm:"default:false;index" json:"has_free_delivery"`
	DeliveryRadius float64        `gorm:"type:decimal(5,2);default:5.00" json:"delivery_radius"`
	Phone          string         `gorm:"size:20" json:"phone,omitempty"`
	TradeLicenseNo string         `gorm:"size:100" json:"trade_license_no,omitempty"`

	// Relationships with cascade
	Zone       *Zone               `gorm:"foreignKey:ZoneID" json:"zone,omitempty"`
	Categories []Category          `gorm:"foreignKey:RestaurantID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"categories,omitempty"`
	MenuItems  []MenuItem          `gorm:"foreignKey:RestaurantID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"menu_items,omitempty"`
	Schedules  []OperatingHour     `gorm:"foreignKey:RestaurantID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"schedules,omitempty"`
	Cuisines   []RestaurantCuisine `gorm:"foreignKey:RestaurantID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"cuisines,omitempty"`
}

// Category represents menu groupings (e.g. Appetizer, Biryani, Drinks)
type Category struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	RestaurantID uint           `gorm:"index;not null" json:"restaurant_id"`
	Name         string         `gorm:"size:100;not null" json:"name"`
	Slug         string         `gorm:"size:100;not null" json:"slug"`
	Priority     int            `gorm:"default:0" json:"priority"`
	IsActive     bool           `gorm:"default:true;index" json:"is_active"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`

	// Relationships
	Items []MenuItem `gorm:"foreignKey:CategoryID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"items,omitempty"`
}

type FoodType string

const (
	FoodTypeHalal  FoodType = "HALAL"
	FoodTypeVeg    FoodType = "VEG"
	FoodTypeNonVeg FoodType = "NON_VEG"
)

// MenuItem represents individual dishes or grocery items with stock availability
type MenuItem struct {
	ID            uint           `gorm:"primaryKey" json:"id"`
	RestaurantID  uint           `gorm:"index;not null" json:"restaurant_id"`
	CategoryID    uint           `gorm:"index;not null" json:"category_id"`
	Name          string         `gorm:"size:150;not null;index" json:"name"`
	Description   string         `gorm:"type:text" json:"description,omitempty"`
	ImageURL      string         `gorm:"size:255" json:"image_url,omitempty"`
	BasePrice     float64        `gorm:"type:decimal(10,2);not null" json:"base_price"`
	DiscountPrice float64        `gorm:"type:decimal(10,2);default:0.00" json:"discount_price"`
	CostPrice     float64        `gorm:"type:decimal(10,2);default:0.00" json:"cost_price"` // Asset valuation & profit calculation
	SKU           string         `gorm:"size:100;index" json:"sku,omitempty"` // Barcode / SKU for grocery items
	StockQuantity int            `gorm:"default:0" json:"stock_quantity"`
	TrackStock    bool           `gorm:"default:false" json:"track_stock"`
	IsAvailable   bool           `gorm:"default:true;index" json:"is_available"` // Instant Out of Stock switch
	FoodType      FoodType       `gorm:"type:varchar(20);default:'HALAL'" json:"food_type"`
	SpicyLevel    string         `gorm:"size:20;default:'MEDIUM'" json:"spicy_level"` // MILD, MEDIUM, HOT
	Priority      int            `gorm:"default:0" json:"priority"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`

	// Relationships
	AddonGroups []AddonGroup `gorm:"foreignKey:MenuItemID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"addon_groups,omitempty"`
}

// AddonGroup represents customization groups (e.g., Size, Choice of Drink, Extra Toppings)
type AddonGroup struct {
	ID           uint          `gorm:"primaryKey" json:"id"`
	MenuItemID   uint          `gorm:"index;not null" json:"menu_item_id"`
	Name         string        `gorm:"size:100;not null" json:"name"`
	MinSelection int           `gorm:"default:0" json:"min_selection"` // 1 = mandatory, 0 = optional
	MaxSelection int           `gorm:"default:1" json:"max_selection"`
	IsRequired   bool          `gorm:"default:false" json:"is_required"`
	CreatedAt    time.Time     `json:"created_at"`
	UpdatedAt    time.Time     `json:"updated_at"`

	// Relationships
	Options []AddonOption `gorm:"foreignKey:AddonGroupID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"options,omitempty"`
}

// AddonOption represents specific choices (e.g. Extra Cheese +৳40)
type AddonOption struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	AddonGroupID uint      `gorm:"index;not null" json:"addon_group_id"`
	Name         string    `gorm:"size:100;not null" json:"name"`
	Price        float64   `gorm:"type:decimal(10,2);default:0.00" json:"price"`
	IsAvailable  bool      `gorm:"default:true" json:"is_available"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// OperatingHour stores open and close schedules for restaurants
type OperatingHour struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	RestaurantID uint      `gorm:"index;not null" json:"restaurant_id"`
	DayOfWeek    int       `gorm:"not null" json:"day_of_week"` // 0 = Sunday, 1 = Monday ... 6 = Saturday
	OpenTime     string    `gorm:"size:10;not null" json:"open_time"` // e.g. "09:00"
	CloseTime    string    `gorm:"size:10;not null" json:"close_time"` // e.g. "23:00"
	IsClosed     bool      `gorm:"default:false" json:"is_closed"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// FavoriteRestaurant stores customer saved restaurants for 1-click reorder
type FavoriteRestaurant struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	CustomerID   uint      `gorm:"uniqueIndex:idx_cust_rest;not null" json:"customer_id"`
	RestaurantID uint      `gorm:"uniqueIndex:idx_cust_rest;not null" json:"restaurant_id"`
	CreatedAt    time.Time `json:"created_at"`
}

// CuisineTag represents browsable cuisine categories (Rappi-style: Biryani, Burger, Pizza, Sushi, etc.)
type CuisineTag struct {
	ID       uint           `gorm:"primaryKey" json:"id"`
	Name     string         `gorm:"size:100;uniqueIndex;not null" json:"name"`
	NameBn   string         `gorm:"size:100;not null" json:"name_bn"`
	Slug     string         `gorm:"size:100;uniqueIndex;not null" json:"slug"`
	IconURL  string         `gorm:"size:255" json:"icon_url,omitempty"`
	Priority int            `gorm:"default:0;index" json:"priority"`
	IsActive bool           `gorm:"default:true;index" json:"is_active"`
	CreatedAt time.Time     `json:"created_at"`
	UpdatedAt time.Time     `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// RestaurantCuisine is the many-to-many join between restaurants and cuisine tags
type RestaurantCuisine struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	RestaurantID uint      `gorm:"uniqueIndex:idx_rest_cuisine;not null" json:"restaurant_id"`
	CuisineTagID uint      `gorm:"uniqueIndex:idx_rest_cuisine;not null" json:"cuisine_tag_id"`
	CreatedAt    time.Time `json:"created_at"`

	CuisineTag *CuisineTag `gorm:"foreignKey:CuisineTagID" json:"cuisine_tag,omitempty"`
}
