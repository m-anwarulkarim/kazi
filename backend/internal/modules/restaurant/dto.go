package restaurant

import "github.com/google/uuid"

type CreateRestaurantRequest struct {
	Name           string    `json:"name" validate:"required,min=2,max=150"`
	BusinessType   string    `json:"business_type,omitempty"`
	Description    string    `json:"description,omitempty"`
	CoverImageURL  string    `json:"cover_image_url,omitempty"`
	LogoURL        string    `json:"logo_url,omitempty"`
	FullAddress    string    `json:"full_address" validate:"required"`
	Latitude       float64   `json:"latitude" validate:"required"`
	Longitude      float64   `json:"longitude" validate:"required"`
	ZoneID         uuid.UUID `json:"zone_id" validate:"required"`
	CommissionRate float64   `json:"commission_rate,omitempty"`
	AvgPrepTime    int       `json:"avg_prep_time,omitempty"`
	MinOrderAmount float64   `json:"min_order_amount,omitempty"`
}

// UpdateRestaurantRequest uses pointer fields so a client can deliberately clear a value
// ("" / 0) as opposed to omitting it (nil = leave untouched).
type UpdateRestaurantRequest struct {
	Name             *string  `json:"name,omitempty"`
	Description      *string  `json:"description,omitempty"`
	CoverImageURL    *string  `json:"cover_image_url,omitempty"`
	BannerURL        *string  `json:"banner_url,omitempty"` // legacy alias of cover_image_url
	LogoURL          *string  `json:"logo_url,omitempty"`
	Phone            *string  `json:"phone,omitempty"`
	FullAddress      *string  `json:"full_address,omitempty"`
	Latitude         *float64 `json:"latitude,omitempty"`
	Longitude        *float64 `json:"longitude,omitempty"`
	AvgPrepTime      *int     `json:"avg_prep_time,omitempty"`    // minutes; 0 clears
	MinOrderAmount   *float64 `json:"min_order_amount,omitempty"` // BDT; 0 clears
	AutoAcceptOrders *bool    `json:"auto_accept_orders,omitempty"`
	AutoPrintOrders  *bool    `json:"auto_print_orders,omitempty"`
	AutoPrintFormat  *string  `json:"auto_print_format,omitempty"`
	AutoPrintCopies  *int     `json:"auto_print_copies,omitempty"`
	IsFeatured       *bool    `json:"is_featured,omitempty"` // admin only
}

type CreateCategoryRequest struct {
	MerchantID uuid.UUID  `json:"merchant_id,omitempty"`
	ParentID   *uuid.UUID `json:"parent_id,omitempty"`
	Name       string     `json:"name" validate:"required,min=2"`
	NameBn     string     `json:"name_bn,omitempty"`
	Slug       string     `json:"slug,omitempty"`
	IconURL    string     `json:"icon_url,omitempty"`
	SortOrder  int        `json:"sort_order,omitempty"`
}

type ProductVariantOptionInput struct {
	Name          string  `json:"name"`
	NameBn        string  `json:"name_bn,omitempty"`
	ImageURL      string  `json:"image_url,omitempty"`
	PriceModifier float64 `json:"price_modifier"`
	IsDefault     bool    `json:"is_default,omitempty"`
}

type ProductVariantInput struct {
	Name       string                      `json:"name"`
	NameBn     string                      `json:"name_bn,omitempty"`
	IsRequired bool                        `json:"is_required"`
	MinSelect  int                         `json:"min_select"`
	MaxSelect  int                         `json:"max_select"`
	Options    []ProductVariantOptionInput `json:"options"`
}

type ProductAddonInput struct {
	Name     string  `json:"name"`
	NameBn   string  `json:"name_bn,omitempty"`
	ImageURL string  `json:"image_url,omitempty"`
	Price    float64 `json:"price"`
}

type ProductModifierOptionInput struct {
	Name        string `json:"name"`
	NameBn      string `json:"name_bn,omitempty"`
	PriceDelta  int64  `json:"price_delta"` // minor currency units (e.g. paisa/pence/cents)
	IsDefault   bool   `json:"is_default,omitempty"`
	IsAvailable *bool  `json:"is_available,omitempty"`
}

type ProductModifierGroupInput struct {
	Name          string                       `json:"name"`
	NameBn        string                       `json:"name_bn,omitempty"`
	IsMandatory   bool                         `json:"is_mandatory"`
	SelectionType string                       `json:"selection_type"` // "single" | "multiple"
	MinSelect     int                          `json:"min_select"`
	MaxSelect     int                          `json:"max_select"`
	Options       []ProductModifierOptionInput `json:"options"`
}

type CreateProductRequest struct {
	MerchantID uuid.UUID  `json:"merchant_id,omitempty"`
	CategoryID *uuid.UUID `json:"category_id,omitempty"`
	// ServiceSlug: for a multi-service Superstore, which of its services (by slug, e.g.
	// "grocery"/"pharmacy" - the same slugs the frontend already works with everywhere else) this
	// product belongs to. Empty means "inherit the store's primary service" (resolved in the
	// service layer), so single-service stores never need to send this.
	ServiceSlug    string     `json:"service_slug,omitempty"`
	Name           string     `json:"name" validate:"required,min=2,max=200"`
	ShortName      string     `json:"short_name,omitempty" validate:"max=60"`
	Description    string     `json:"description,omitempty"`
	AIDescription  string     `json:"ai_description,omitempty"`
	SpiceLevel     string     `json:"spice_level,omitempty" validate:"max=20"`
	Unit           string     `json:"unit,omitempty" validate:"max=20"`
	UnitID         *uuid.UUID `json:"unit_id,omitempty"`
	Allergens      []string   `json:"allergens,omitempty"`
	ImageURL       string     `json:"image_url,omitempty"`
	Price          float64    `json:"price" validate:"required,min=0"`
	CompareAt      float64    `json:"compare_at_price,omitempty"`
	DiscountReason string     `json:"discount_reason,omitempty" validate:"max=120"`
	CostPrice      float64    `json:"cost_price,omitempty"`
	SKU            string     `json:"sku,omitempty"`
	StockQty       int        `json:"stock_quantity,omitempty"`
	PrepTimeMin    int        `json:"prep_time_min,omitempty"`
	TrackStock     bool       `json:"track_stock,omitempty"`
	DietaryTags    []string   `json:"dietary_tags,omitempty"`
	// optional ISO country code of origin, e.g. "BD"
	CountryOfOrigin *string               `json:"country_of_origin,omitempty"`
	SortOrder       int                         `json:"sort_order,omitempty"`
	Variants        []ProductVariantInput       `json:"variants,omitempty"`
	Addons          []ProductAddonInput         `json:"addons,omitempty"`
	ModifierGroups  []ProductModifierGroupInput `json:"modifier_groups,omitempty"`
}

type UpdateItemAvailabilityRequest struct {
	IsAvailable bool `json:"is_available"`
}

type UpdateProductRequest struct {
	CategoryID     *uuid.UUID `json:"category_id,omitempty"`
	ServiceSlug    *string    `json:"service_slug,omitempty"`
	Name           *string    `json:"name,omitempty"`
	NameBn         *string    `json:"name_bn,omitempty"`
	ShortName      *string    `json:"short_name,omitempty"`
	Description    *string    `json:"description,omitempty"`
	DescriptionBn  *string    `json:"description_bn,omitempty"`
	AIDescription  *string    `json:"ai_description,omitempty"`
	SpiceLevel     *string    `json:"spice_level,omitempty"`
	Unit           *string    `json:"unit,omitempty"`
	UnitID         *uuid.UUID `json:"unit_id,omitempty"`
	Allergens      []string   `json:"allergens,omitempty"`
	ImageURL       *string    `json:"image_url,omitempty"`
	Price          *float64   `json:"price,omitempty"`
	CompareAt      *float64   `json:"compare_at_price,omitempty"`
	DiscountReason *string    `json:"discount_reason,omitempty" validate:"omitempty,max=120"`
	PrepTimeMin    *int       `json:"prep_time_min,omitempty"`
	StockQty       *int       `json:"stock_quantity,omitempty"`
	DietaryTags    []string   `json:"dietary_tags,omitempty"`
	// optional ISO country code of origin; an empty string clears it
	CountryOfOrigin *string                `json:"country_of_origin,omitempty"`
	IsAvailable     *bool                        `json:"is_available,omitempty"`
	Variants        *[]ProductVariantInput       `json:"variants,omitempty"`
	Addons          *[]ProductAddonInput         `json:"addons,omitempty"`
	ModifierGroups  *[]ProductModifierGroupInput `json:"modifier_groups,omitempty"`
}

type LinkCategoryRequest struct {
	CategoryID uuid.UUID `json:"category_id" validate:"required"`
}
