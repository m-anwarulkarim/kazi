package restaurant

import (
	"encoding/json"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
)

// NullableFloat distinguishes "field omitted" (Set=false, leave untouched) from "field explicitly
// null" (Set=true, Value=nil, clear to NULL/inherit) from "field explicitly a number" (Set=true,
// Value=&n) — a plain *float64 cannot tell the first two apart, which matters for VAT% overrides
// where null means "inherit the country default" and 0 is a real, distinct value ("Exempt").
type NullableFloat struct {
	Value *float64
	Set   bool
}

func (n *NullableFloat) UnmarshalJSON(data []byte) error {
	n.Set = true
	if string(data) == "null" {
		n.Value = nil
		return nil
	}
	var f float64
	if err := json.Unmarshal(data, &f); err != nil {
		return err
	}
	n.Value = &f
	return nil
}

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
	Email            *string  `json:"email,omitempty"`
	OwnerName        *string  `json:"owner_name,omitempty"`
	TaxID            *string  `json:"tax_id,omitempty"`
	FullAddress      *string  `json:"full_address,omitempty"`
	Postcode         *string  `json:"postcode,omitempty"`
	CityName         *string  `json:"city_name,omitempty"`
	Latitude         *float64 `json:"latitude,omitempty"`
	Longitude        *float64 `json:"longitude,omitempty"`
	AvgPrepTime      *int     `json:"avg_prep_time,omitempty"`    // minutes; 0 clears
	MinOrderAmount   *float64 `json:"min_order_amount,omitempty"` // BDT; 0 clears
	AutoAcceptOrders *bool    `json:"auto_accept_orders,omitempty"`
	AutoPrintOrders  *bool    `json:"auto_print_orders,omitempty"`
	AutoPrintFormat  *string  `json:"auto_print_format,omitempty"`
	AutoPrintCopies  *int     `json:"auto_print_copies,omitempty"`
	IsFeatured       *bool    `json:"is_featured,omitempty"` // admin only

	// Internal-only rider dispatch timing (never shown to customers) and the customer-facing ETA
	// baseline. Minutes; 0 clears, following the same convention as AvgPrepTime above.
	AvgPrepTimeMins          *int `json:"avg_prep_time_mins,omitempty"`
	CustomerDeliveryTimeMins *int `json:"customer_delivery_time_mins,omitempty"`

	// Delivery radius & per-mile/km pricing (Part 3 Task 1). Amounts are minor currency units
	// (paisa/pence/cents); the frontend converts from the major-unit input before sending.
	FreeDeliveryRadius   *float64 `json:"free_delivery_radius,omitempty"`
	FreeDeliveryMinOrder *int64   `json:"free_delivery_min_order,omitempty"`
	ExtraPerMileCharge   *int64   `json:"extra_per_mile_charge,omitempty"`
	MaxDeliveryRadius    *float64 `json:"max_delivery_radius,omitempty"`

	// Store-level VAT% override (Part 3 Task 2): omitted = untouched, null = inherit the country
	// default, 0 = explicit Exempt. See NullableFloat.
	VATRateOverride NullableFloat `json:"vat_rate_override"`

	// Service-driven dynamic settings modules (guarded by enabled_setting_modules)
	DrugLicenseNumber *string `json:"drug_license_number,omitempty"`
	IsInstantPharmacy *bool   `json:"is_instant_pharmacy,omitempty"`
	DineInEnabled     *bool   `json:"dine_in_enabled,omitempty"`
	DeliveryEnabled   *bool   `json:"delivery_enabled,omitempty"`
	PickupEnabled     *bool   `json:"pickup_enabled,omitempty"`
	BrandID           *string `json:"brand_id,omitempty"`
	ReturnWindowDays  *int    `json:"return_window_days,omitempty"`
	WarrantyPolicy    *string `json:"warranty_policy,omitempty"`

	// Batch 2: Business models (B2B/B2C/C2C/D2C), Landmark, and COD settings
	BusinessModels *[]string `json:"business_models,omitempty"`
	Landmark       *string   `json:"landmark,omitempty"`
	CODEnabled     *bool     `json:"cod_enabled,omitempty"`
	CODStatus      *string   `json:"cod_status,omitempty"`

	// Universal Store SEO Metadata (000217)
	Slug            *string   `json:"slug,omitempty"`
	MetaTitle       *string   `json:"meta_title,omitempty"`
	MetaDescription *string   `json:"meta_description,omitempty"`
	MetaKeywords    *[]string `json:"meta_keywords,omitempty"`
}

type CODRequestInput struct {
	Enable bool   `json:"enable"`
	Reason string `json:"reason,omitempty"`
}

type CreateCategoryRequest struct {
	MerchantID      uuid.UUID       `json:"merchant_id,omitempty"`
	ParentID        *uuid.UUID      `json:"parent_id,omitempty"`
	Name            string          `json:"name" validate:"required,min=2"`
	NameBn          string          `json:"name_bn,omitempty"`
	Translations    json.RawMessage `json:"translations,omitempty"`
	Slug            string          `json:"slug,omitempty"`
	IconURL         string          `json:"icon_url,omitempty"`
	SortOrder       int             `json:"sort_order,omitempty"`
	MetaTitle       string          `json:"meta_title,omitempty"`
	MetaDescription string          `json:"meta_description,omitempty"`
	MetaKeywords    []string        `json:"meta_keywords,omitempty"`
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

type ProductSKUVariantInput struct {
	ID             *uuid.UUID             `json:"id,omitempty"`
	Name           string                 `json:"name"`
	Attributes     map[string]interface{} `json:"attributes,omitempty"`
	SKU            string                 `json:"sku,omitempty"`
	Barcode        string                 `json:"barcode,omitempty"`
	Price          float64                `json:"price"`
	CompareAtPrice float64                `json:"compare_at_price,omitempty"`
	CostPrice      float64                `json:"cost_price,omitempty"`
	StockQuantity  int                    `json:"stock_quantity"`
	IsAvailable    *bool                  `json:"is_available,omitempty"`
	ImageURL       string                 `json:"image_url,omitempty"`
	SortOrder      int                    `json:"sort_order,omitempty"`
}

type CreateProductRequest struct {
	MerchantID uuid.UUID  `json:"merchant_id,omitempty"`
	CategoryID *uuid.UUID `json:"category_id,omitempty"`
	// ServiceSlug: for a multi-service Superstore, which of its services (by slug, e.g.
	// "grocery"/"pharmacy" - the same slugs the frontend already works with everywhere else) this
	// product belongs to. Empty means "inherit the store's primary service" (resolved in the
	// service layer), so single-service stores never need to send this.
	ServiceSlug    string     `json:"service_slug,omitempty"`
	Name                string          `json:"name" validate:"required,min=1,max=200"`
	NameBn              string          `json:"name_bn,omitempty"`
	ShortName           string          `json:"short_name,omitempty" validate:"max=60"`
	MasterProductID     *uuid.UUID      `json:"master_product_id,omitempty"`
	CanonicalMasterName string          `json:"canonical_master_name,omitempty" validate:"max=200"`
	Description    string          `json:"description,omitempty"`
	DescriptionBn  string          `json:"description_bn,omitempty"`
	Translations   json.RawMessage `json:"translations,omitempty"`
	AIDescription  string          `json:"ai_description,omitempty"`
	SpiceLevel     string     `json:"spice_level,omitempty" validate:"max=20"`
	Unit           string     `json:"unit,omitempty" validate:"max=20"`
	UnitID         *uuid.UUID `json:"unit_id,omitempty"`
	UnitValue      *float64   `json:"unit_value,omitempty"`
	Allergens      []string   `json:"allergens,omitempty"`
	ImageURL       string     `json:"image_url,omitempty"`
	ImageURLs      []string   `json:"image_urls,omitempty"`
	VideoURL       *string    `json:"video_url,omitempty"`
	ReelID         *uuid.UUID `json:"reel_id,omitempty"`
	Price          float64    `json:"price" validate:"gte=0"`
	CompareAt        float64                      `json:"compare_at_price,omitempty"`
	DiscountReason   string                       `json:"discount_reason,omitempty" validate:"max=120"`
	DiscountMode     string                       `json:"discount_mode,omitempty"`
	DiscountTiers    []models.ProductDiscountTier `json:"discount_tiers,omitempty"`
	DiscountStartsAt *string                      `json:"discount_starts_at,omitempty"`
	DiscountEndsAt   *string                      `json:"discount_ends_at,omitempty"`
	CostPrice        float64                      `json:"cost_price,omitempty"`
	SKU            string     `json:"sku,omitempty"`
	Barcode        string     `json:"barcode,omitempty" validate:"omitempty,max=64"`
	Brand          string     `json:"brand,omitempty" validate:"omitempty,max=120"`
	BrandID        *uuid.UUID `json:"brand_id,omitempty"`
	StockQty       int        `json:"stock_quantity,omitempty"`
	PrepTimeMin    int        `json:"prep_time_min,omitempty"`
	TrackStock     bool       `json:"track_stock,omitempty"`
	DietaryTags    []string   `json:"dietary_tags,omitempty"`
	// optional ISO country code of origin, e.g. "BD"
	CountryOfOrigin *string                     `json:"country_of_origin,omitempty"`
	SortOrder       int                         `json:"sort_order,omitempty"`
	Variants        []ProductVariantInput       `json:"variants,omitempty"`
	SKUVariants     []ProductSKUVariantInput    `json:"sku_variants,omitempty"`
	Addons          []ProductAddonInput         `json:"addons,omitempty"`
	ModifierGroups  []ProductModifierGroupInput `json:"modifier_groups,omitempty"`
	Slug            string                      `json:"slug,omitempty"`
	MetaTitle       string                      `json:"meta_title,omitempty"`
	MetaDescription string                      `json:"meta_description,omitempty"`
	MetaKeywords    []string                    `json:"meta_keywords,omitempty"`
}

type UpdateItemAvailabilityRequest struct {
	IsAvailable bool `json:"is_available"`
}

type UpdateProductRequest struct {
	CategoryID     *uuid.UUID `json:"category_id,omitempty"`
	ServiceSlug    *string    `json:"service_slug,omitempty"`
	Name                *string    `json:"name,omitempty"`
	NameBn              *string    `json:"name_bn,omitempty"`
	ShortName           *string    `json:"short_name,omitempty"`
	MasterProductID     *uuid.UUID `json:"master_product_id,omitempty"`
	CanonicalMasterName *string    `json:"canonical_master_name,omitempty"`
	Description    *string         `json:"description,omitempty"`
	DescriptionBn  *string         `json:"description_bn,omitempty"`
	Translations   json.RawMessage `json:"translations,omitempty"`
	AIDescription  *string         `json:"ai_description,omitempty"`
	SpiceLevel     *string    `json:"spice_level,omitempty"`
	Unit           *string    `json:"unit,omitempty"`
	UnitID         *uuid.UUID `json:"unit_id,omitempty"`
	UnitValue      *float64   `json:"unit_value,omitempty"`
	Allergens      []string   `json:"allergens,omitempty"`
	ImageURL       *string    `json:"image_url,omitempty"`
	ImageURLs      *[]string  `json:"image_urls,omitempty"`
	VideoURL       *string    `json:"video_url,omitempty"`
	ReelID         *uuid.UUID `json:"reel_id,omitempty"`
	Price          *float64   `json:"price,omitempty"`
	CompareAt      *float64   `json:"compare_at_price,omitempty"`
	CostPrice      *float64   `json:"cost_price,omitempty"`
	SKU            *string    `json:"sku,omitempty" validate:"omitempty,max=100"`
	Barcode        *string    `json:"barcode,omitempty" validate:"omitempty,max=64"`
	Brand          *string    `json:"brand,omitempty" validate:"omitempty,max=120"`
	BrandID        *uuid.UUID `json:"brand_id,omitempty"`
	DiscountReason   *string                       `json:"discount_reason,omitempty" validate:"omitempty,max=120"`
	DiscountMode     *string                       `json:"discount_mode,omitempty"`
	DiscountTiers    *[]models.ProductDiscountTier `json:"discount_tiers,omitempty"`
	DiscountStartsAt *string                       `json:"discount_starts_at,omitempty"`
	DiscountEndsAt   *string                       `json:"discount_ends_at,omitempty"`
	PrepTimeMin    *int       `json:"prep_time_min,omitempty"`
	StockQty       *int       `json:"stock_quantity,omitempty"`
	DietaryTags    []string   `json:"dietary_tags,omitempty"`
	// optional ISO country code of origin; an empty string clears it
	CountryOfOrigin *string                      `json:"country_of_origin,omitempty"`
	IsAvailable     *bool                        `json:"is_available,omitempty"`
	Variants        *[]ProductVariantInput       `json:"variants,omitempty"`
	SKUVariants     *[]ProductSKUVariantInput    `json:"sku_variants,omitempty"`
	Addons          *[]ProductAddonInput         `json:"addons,omitempty"`
	ModifierGroups  *[]ProductModifierGroupInput `json:"modifier_groups,omitempty"`

	// Product-level VAT% override (Part 3 Task 2): omitted = untouched, null = inherit the store or
	// country default, 0 = explicit Exempt. See NullableFloat.
	VATRateOverride NullableFloat `json:"vat_rate_override"`
	Slug            *string       `json:"slug,omitempty"`
	MetaTitle       *string       `json:"meta_title,omitempty"`
	MetaDescription *string       `json:"meta_description,omitempty"`
	MetaKeywords    *[]string     `json:"meta_keywords,omitempty"`
}

type LinkCategoryRequest struct {
	CategoryID uuid.UUID `json:"category_id" validate:"required"`
}
