package models

import (
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Merchant struct {
	ID                    uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID                uuid.UUID  `gorm:"type:uuid;not null;index" json:"user_id"`
	BusinessName          string     `gorm:"size:200;not null" json:"business_name"`
	Slug                  string     `gorm:"size:200;uniqueIndex;not null" json:"slug"`
	BusinessType          *string    `gorm:"size:30" json:"business_type,omitempty"`
	Description           *string    `gorm:"type:text" json:"description,omitempty"`
	LogoURL               *string    `gorm:"size:500" json:"logo_url,omitempty"`
	CoverImageURL         *string    `gorm:"size:500" json:"cover_image_url,omitempty"`
	Phone                 *string    `gorm:"size:20" json:"phone,omitempty"`
	Email                 *string    `gorm:"size:255" json:"email,omitempty"`
	Location              GeoPoint   `gorm:"type:geography(Point,4326);not null" json:"location"`
	FullAddress           *string    `gorm:"type:text" json:"full_address,omitempty"`
	Postcode              *string    `gorm:"size:32;column:postcode" json:"postcode,omitempty"`
	CityName              *string    `gorm:"size:100;column:city_name" json:"city_name,omitempty"`
	OwnerName             *string    `gorm:"size:120;column:owner_name" json:"owner_name,omitempty"`
	CityID                *uuid.UUID `gorm:"type:uuid" json:"city_id,omitempty"`
	ZoneID                *uuid.UUID `gorm:"type:uuid" json:"zone_id,omitempty"`
	CountryID             *uuid.UUID `gorm:"type:uuid" json:"country_id,omitempty"`
	Currency              string     `gorm:"column:currency;type:varchar(8);not null;default:'BDT'" json:"currency"`
	VerticalID            *uuid.UUID `gorm:"type:uuid" json:"vertical_id,omitempty"`
	ServiceID             *uuid.UUID `gorm:"type:uuid" json:"service_id,omitempty"`
	BrandID               *uuid.UUID `gorm:"type:uuid" json:"brand_id,omitempty"`
	Lat                   *float64   `json:"lat,omitempty"`
	Lng                   *float64   `json:"lng,omitempty"`
	TaxID                 *string    `gorm:"size:100" json:"tax_id,omitempty"`
	BankAccount           JSON       `gorm:"type:jsonb" json:"bank_account,omitempty"`
	CommissionRate        float64    `gorm:"type:numeric(5,2);default:20.00" json:"commission_rate"`
	IsVerified            bool       `gorm:"default:false" json:"is_verified"`
	IsFeatured            bool       `gorm:"default:false" json:"is_featured"`
	IsBusy                bool       `gorm:"default:false" json:"is_busy"`
	PausedUntil           *time.Time `gorm:"column:paused_until" json:"paused_until,omitempty"`
	Status                string     `gorm:"size:20;default:'pending'" json:"status"`
	RatingAvg             float64    `gorm:"type:numeric(3,2);default:0" json:"rating_avg"`
	RatingCount           int        `gorm:"default:0" json:"rating_count"`
	PrepTimeAvg           *int       `json:"prep_time_avg,omitempty"`
	ManualDeliveryTimeMin *int       `gorm:"column:manual_delivery_time_min" json:"manual_delivery_time_min,omitempty"`
	ManualDeliveryTimeMax *int       `gorm:"column:manual_delivery_time_max" json:"manual_delivery_time_max,omitempty"`

	// Internal-only rider dispatch timing & cold-food SLA reference. json:"-" because models.Merchant
	// is embedded directly into customer-facing payloads (restaurant.PublicMerchant) — this must never
	// round-trip through that embedding. The merchant's own dashboard (restaurant.MyRestaurant) re-adds
	// it as an explicit field instead.
	AvgPrepTimeMins *int `gorm:"column:avg_prep_time_mins" json:"-"`
	// Customer-facing ETA baseline shown at checkout.
	CustomerDeliveryTimeMins *int `gorm:"column:customer_delivery_time_mins" json:"customer_delivery_time_mins,omitempty"`

	// Delivery radius & per-mile/km pricing (unit is the merchant's country distance_unit: mi or km).
	FreeDeliveryRadius   float64  `gorm:"column:free_delivery_radius;type:numeric(6,2);default:0" json:"free_delivery_radius"`
	FreeDeliveryMinOrder int64    `gorm:"column:free_delivery_min_order;default:0" json:"free_delivery_min_order"`
	ExtraPerMileCharge   int64    `gorm:"column:extra_per_mile_charge;default:0" json:"extra_per_mile_charge"`
	MaxDeliveryRadius    *float64 `gorm:"column:max_delivery_radius;type:numeric(6,2)" json:"max_delivery_radius,omitempty"`

	// Store-level VAT% override (nil = inherit country default; 0 = explicit Exempt).
	VATRateOverride   *float64 `gorm:"column:vat_rate_override;type:numeric(5,2)" json:"vat_rate_override,omitempty"`
	AutoAcceptOrders  bool     `gorm:"default:false" json:"auto_accept_orders"`
	AutoPrintOrders   bool     `gorm:"default:false" json:"auto_print_orders"`
	AutoPrintFormat   string   `gorm:"size:20;default:'kot'" json:"auto_print_format"`
	AutoPrintCopies   int      `gorm:"default:1" json:"auto_print_copies"`
	KDSEnabled        bool     `gorm:"default:false" json:"kds_enabled"`
	LowStockThreshold int      `gorm:"default:5" json:"low_stock_threshold"`
	PayoutMethod      string   `gorm:"size:20;default:'bank'" json:"payout_method"`
	PayoutSchedule    string   `gorm:"size:20;default:'weekly'" json:"payout_schedule"`
	OperatingHours    JSON     `gorm:"type:jsonb" json:"operating_hours,omitempty"`
	Config            JSON     `gorm:"type:jsonb" json:"config,omitempty"`

	// Delivery vs Collection-Only (delivery is default; false => Collection Only badge)
	OffersDelivery bool `gorm:"default:true" json:"offers_delivery"`

	// Batch 2: Business models (B2B/B2C/C2C/D2C), Landmark, and COD Mutual Approval
	BusinessModels StringArr `gorm:"type:text[];column:business_models;default:'{B2C}'" json:"business_models,omitempty"`
	Landmark       *string   `gorm:"size:255;column:landmark" json:"landmark,omitempty"`
	CODEnabled     bool      `gorm:"column:cod_enabled;default:false" json:"cod_enabled"`
	CODStatus      string    `gorm:"size:24;column:cod_status;default:'disabled'" json:"cod_status"`

	// Global shipping — merchant-level opt-in
	GlobalShippingEnabled   bool      `gorm:"default:false" json:"global_shipping_enabled"`
	GlobalShippingCountries StringArr `gorm:"type:varchar(2)[];column:global_shipping_countries" json:"global_shipping_countries,omitempty"`
	ShippingPreparationDays *int      `gorm:"column:shipping_preparation_days;default:3" json:"shipping_preparation_days,omitempty"`
	ShippingPolicy          *string   `gorm:"type:text" json:"shipping_policy,omitempty"`

	// Pharmacy fields
	PharmacyCode      *string `gorm:"size:20;index" json:"pharmacy_code,omitempty"`
	DrugLicenseNumber *string `gorm:"size:100" json:"drug_license_number,omitempty"`
	IsInstantPharmacy bool    `gorm:"default:false" json:"is_instant_pharmacy"`

	// Universal SEO metadata (000217)
	MetaTitle       *string   `gorm:"size:160;column:meta_title" json:"meta_title,omitempty"`
	MetaDescription *string   `gorm:"type:text;column:meta_description" json:"meta_description,omitempty"`
	MetaKeywords    StringArr `gorm:"type:text[];not null;default:'{}';column:meta_keywords" json:"meta_keywords,omitempty"`

	CreatedAt time.Time  `gorm:"default:now()" json:"created_at"`
	UpdatedAt time.Time  `gorm:"default:now()" json:"updated_at"`
	DeletedAt *time.Time `gorm:"index" json:"-"`

	User       *User             `gorm:"foreignKey:UserID" json:"user,omitempty"`
	City       *City             `gorm:"foreignKey:CityID" json:"city,omitempty"`
	Zone       *Zone             `gorm:"foreignKey:ZoneID" json:"zone,omitempty"`
	Country    *Country          `gorm:"foreignKey:CountryID" json:"country,omitempty"`
	Vertical   *Vertical         `gorm:"foreignKey:VerticalID" json:"vertical,omitempty"`
	Service    *Service          `gorm:"foreignKey:ServiceID" json:"service,omitempty"`
	Products   []Product         `gorm:"foreignKey:MerchantID" json:"products,omitempty"`
	Categories []ProductCategory `gorm:"foreignKey:MerchantID" json:"categories,omitempty"`
	// Secondary services a multi-service store (e.g. a Superstore) also offers.
	// ServiceID above stays the single primary service.
	ExtraServices []MerchantService `gorm:"foreignKey:MerchantID" json:"extra_services,omitempty"`
}

func (Merchant) TableName() string { return "merchants" }

// ResolveCurrency returns the merchant's currency via its linked Country,
// falling back to "BDT" when CountryID is unset — preserving behavior for
// every pre-existing (Bangladesh) merchant created before multi-country support.
func (m *Merchant) ResolveCurrency(db *gorm.DB) string {
	if c := strings.ToUpper(strings.TrimSpace(m.Currency)); len(c) == 3 {
		return c
	}
	if m.CountryID == nil {
		return "BDT"
	}
	var cur string
	if err := db.Raw(`SELECT COALESCE(NULLIF(TRIM(currency_code), ''), 'BDT') FROM countries WHERE id = ? LIMIT 1`, *m.CountryID).Scan(&cur).Error; err != nil || strings.TrimSpace(cur) == "" {
		return "BDT"
	}
	return strings.ToUpper(strings.TrimSpace(cur))
}

type MerchantCategory struct {
	ID            uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Name          string     `gorm:"size:100;not null" json:"name"`
	NameBn        *string    `gorm:"size:100" json:"name_bn,omitempty"`
	Slug          string     `gorm:"size:100;uniqueIndex;not null" json:"slug"`
	ParentID      *uuid.UUID `gorm:"type:uuid" json:"parent_id,omitempty"`
	IconURL       *string    `gorm:"size:500" json:"icon_url,omitempty"`
	CoverURL      *string    `gorm:"size:500" json:"cover_url,omitempty"`
	Description   *string    `gorm:"type:text" json:"description,omitempty"`
	DescriptionBn *string    `gorm:"type:text" json:"description_bn,omitempty"`
	ColorHex      *string    `gorm:"size:7" json:"color_hex,omitempty"`
	SortOrder     int        `gorm:"default:0" json:"sort_order"`
	IsActive      bool       `gorm:"default:true" json:"is_active"`
	IsFeatured    bool       `gorm:"default:false" json:"is_featured"`
	Vertical      string     `gorm:"size:30;not null;default:'food'" json:"vertical"`
	TaxonomyType  string     `gorm:"size:20;not null;default:'category';column:taxonomy_type" json:"taxonomy_type"`

	// Discovery-taxonomy scoping (also covers cuisines: migration 000116 made this
	// table double as the master Cuisine catalog, referenced from product_cuisines).
	// NULL country_id = global across all countries.
	VerticalID                 *uuid.UUID `gorm:"type:uuid" json:"vertical_id,omitempty"`
	ServiceID                  *uuid.UUID `gorm:"type:uuid" json:"service_id,omitempty"`
	CountryID                  *uuid.UUID `gorm:"type:uuid" json:"country_id,omitempty"`
	AllowMerchantSubcategories bool       `gorm:"not null;default:true;column:allow_merchant_subcategories" json:"allow_merchant_subcategories"`
	IsLockedByAdmin            bool       `gorm:"not null;default:true;column:is_locked_by_admin" json:"is_locked_by_admin"`
	MetaTitle                  *string    `gorm:"size:160;column:meta_title" json:"meta_title,omitempty"`
	MetaDescription            *string    `gorm:"type:text;column:meta_description" json:"meta_description,omitempty"`
	MetaKeywords               StringArr  `gorm:"type:text[];not null;default:'{}';column:meta_keywords" json:"meta_keywords,omitempty"`
	FilterAttributes           JSON       `gorm:"type:jsonb;default:'[]';column:filter_attributes" json:"filter_attributes,omitempty"`
	Translations               JSON       `gorm:"type:jsonb;default:'{}'" json:"translations,omitempty"`

	VerticalRef *Vertical `gorm:"foreignKey:VerticalID" json:"vertical_ref,omitempty"`
	ServiceRef  *Service  `gorm:"foreignKey:ServiceID" json:"service_ref,omitempty"`
	CountryRef  *Country  `gorm:"foreignKey:CountryID" json:"country_ref,omitempty"`
}

func (MerchantCategory) TableName() string { return "merchant_categories" }

type ProductCategory struct {
	ID                         uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	MerchantID                 uuid.UUID  `gorm:"type:uuid;not null;index" json:"merchant_id"`
	ParentID                   *uuid.UUID `gorm:"type:uuid" json:"parent_id,omitempty"`
	Name                       string     `gorm:"size:100;not null" json:"name"`
	NameBn                     *string    `gorm:"size:100" json:"name_bn,omitempty"`
	Slug                       *string    `gorm:"size:100" json:"slug,omitempty"`
	IconURL                    *string    `gorm:"size:500" json:"icon_url,omitempty"`
	SortOrder                  int        `gorm:"default:0" json:"sort_order"`
	IsActive                   bool       `gorm:"default:true" json:"is_active"`
	CreatedByRole              string     `gorm:"size:20;default:'merchant';column:created_by_role" json:"created_by_role"`
	IsLockedByAdmin            bool       `gorm:"default:false;column:is_locked_by_admin" json:"is_locked_by_admin"`
	MasterCategoryID           *uuid.UUID `gorm:"type:uuid;column:master_category_id" json:"master_category_id,omitempty"`
	AllowMerchantSubcategories bool       `gorm:"not null;default:true;column:allow_merchant_subcategories" json:"allow_merchant_subcategories"`
	Schedule                   JSON       `gorm:"type:jsonb" json:"schedule,omitempty"`
	Translations               JSON       `gorm:"type:jsonb;default:'{}'" json:"translations,omitempty"`
	MetaTitle                  *string    `gorm:"size:160;column:meta_title" json:"meta_title,omitempty"`
	MetaDescription            *string    `gorm:"type:text;column:meta_description" json:"meta_description,omitempty"`
	MetaKeywords               StringArr  `gorm:"type:text[];not null;default:'{}';column:meta_keywords" json:"meta_keywords,omitempty"`

	Children []ProductCategory `gorm:"foreignKey:ParentID" json:"children,omitempty"`
	Products []Product         `gorm:"foreignKey:CategoryID" json:"products,omitempty"`
	Merchant *Merchant         `gorm:"foreignKey:MerchantID" json:"merchant,omitempty"`
}

func (ProductCategory) TableName() string { return "product_categories" }

func (pc *ProductCategory) BeforeCreate(_ *gorm.DB) error {
	if pc.MetaKeywords == nil {
		pc.MetaKeywords = StringArr{}
	}
	return nil
}

type Product struct {
	ID         uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	MerchantID      uuid.UUID  `gorm:"type:uuid;not null;index" json:"merchant_id"`
	CategoryID      *uuid.UUID `gorm:"type:uuid" json:"category_id,omitempty"`
	MasterProductID *uuid.UUID `gorm:"type:uuid;index;column:master_product_id" json:"master_product_id,omitempty"`
	// ServiceID: which of the merchant's services (merchant_services) this product belongs to,
	// for a multi-service Superstore (e.g. Grocery + Pharmacy). Nil/omitted means "inherit the
	// store's primary service", so single-service stores need never set this.
	ServiceID       *uuid.UUID `gorm:"type:uuid" json:"service_id,omitempty"`
	Name            string     `gorm:"size:200;not null" json:"name"`
	NameBn          *string    `gorm:"size:200" json:"name_bn,omitempty"`
	ShortName       *string    `gorm:"size:60" json:"short_name,omitempty"`
	Description     *string    `gorm:"type:text" json:"description,omitempty"`
	DescriptionBn   *string    `gorm:"type:text" json:"description_bn,omitempty"`
	AIDescription   *string    `gorm:"type:text;column:ai_description" json:"ai_description,omitempty"`
	AIDescriptionBn *string    `gorm:"type:text;column:ai_description_bn" json:"ai_description_bn,omitempty"`
	SpiceLevel      *string    `gorm:"size:20" json:"spice_level,omitempty"`
	UnitID          *uuid.UUID `gorm:"type:uuid" json:"unit_id,omitempty"`
	SKU             *string    `gorm:"size:100" json:"sku,omitempty"`
	Barcode         *string    `gorm:"size:64;column:barcode" json:"barcode,omitempty"`
	Brand           *string    `gorm:"size:120;column:brand" json:"brand,omitempty"`
	BrandID         *uuid.UUID `gorm:"type:uuid;column:brand_id" json:"brand_id,omitempty"`
	Price            int64      `gorm:"not null" json:"price"`
	CompareAtPrice   *int64     `json:"compare_at_price,omitempty"`
	DiscountReason   *string    `gorm:"size:120" json:"discount_reason,omitempty"`
	DiscountMode     string     `gorm:"size:24;not null;default:'none';column:discount_mode" json:"discount_mode"`
	DiscountTiers    JSON       `gorm:"type:jsonb;not null;default:'[]';column:discount_tiers" json:"discount_tiers,omitempty"`
	DiscountStartsAt *time.Time `gorm:"column:discount_starts_at" json:"discount_starts_at,omitempty"`
	DiscountEndsAt   *time.Time `gorm:"column:discount_ends_at" json:"discount_ends_at,omitempty"`
	CostPrice        *int64     `json:"cost_price,omitempty"`
	Currency        string     `gorm:"size:3;default:'BDT'" json:"currency"`
	ImageURLs       StringArr  `gorm:"type:varchar(500)[];column:image_urls" json:"image_urls,omitempty"`
	VideoURL        string     `gorm:"type:text;not null;default:'';column:video_url" json:"video_url,omitempty"`
	ReelID          *uuid.UUID `gorm:"type:uuid;column:reel_id" json:"reel_id,omitempty"`
	Unit            *string    `gorm:"size:20" json:"unit,omitempty"`
	UnitValue       *float64   `gorm:"type:numeric(10,3)" json:"unit_value,omitempty"`
	WeightKg        float64    `gorm:"type:numeric(6,2);column:weight_kg;default:0.50" json:"weight_kg"`
	StockQuantity   *int       `json:"stock_quantity,omitempty"`
	TrackStock      bool       `gorm:"default:false" json:"track_stock"`
	IsAvailable     bool       `gorm:"default:true" json:"is_available"`
	IsFeatured      bool       `gorm:"default:false" json:"is_featured"`
	DietaryTags     StringArr  `gorm:"type:varchar[]" json:"dietary_tags,omitempty"`
	NutritionalInfo JSON       `gorm:"type:jsonb" json:"nutritional_info,omitempty"`
	Allergens       StringArr  `gorm:"type:varchar[]" json:"allergens,omitempty"`
	PrepTimeMin     *int       `json:"prep_time_min,omitempty"`
	SortOrder       int        `gorm:"default:0" json:"sort_order"`
	Status          string     `gorm:"size:20;default:'active'" json:"status"`

	// Product-level VAT% override (nil = inherit store/country default; 0 = explicit Exempt).
	VATRateOverride *float64 `gorm:"column:vat_rate_override;type:numeric(5,2)" json:"vat_rate_override,omitempty"`

	// Global shipping — product-level settings
	IsGlobalShippable  bool    `gorm:"default:false" json:"is_global_shippable"`
	ShippingWeightGram *int    `json:"shipping_weight_gram,omitempty"`
	ShippingCategory   *string `gorm:"size:30" json:"shipping_category,omitempty"` // frozen, dry, ambient, fragile
	ShelfLifeDays        *int    `json:"shelf_life_days,omitempty"`
	RequiresPrescription bool    `gorm:"column:requires_prescription;not null;default:false" json:"requires_prescription"`
	GenericName          *string `gorm:"size:200;column:generic_name" json:"generic_name,omitempty"`
	DosageStrength       *string `gorm:"size:80;column:dosage_strength" json:"dosage_strength,omitempty"`
	StorageType          *string `gorm:"size:24;column:storage_type" json:"storage_type,omitempty"`
	WarrantyText         *string `gorm:"size:160;column:warranty_text" json:"warranty_text,omitempty"`
	// Optional: where the product was made or grown, as an ISO 3166-1 alpha-2 code (BD, GB, US ...).
	CountryOfOrigin *string        `gorm:"size:2;column:country_of_origin" json:"country_of_origin,omitempty"`
	GlobalPrice     *int64         `json:"global_price,omitempty"`
	GlobalCurrency  *string        `gorm:"size:3" json:"global_currency,omitempty"`
	ArchivedAt      *time.Time     `json:"archived_at,omitempty"`
	ArchivedBy      *uuid.UUID     `gorm:"type:uuid" json:"archived_by,omitempty"`
	ArchiveReason   *string        `json:"archive_reason,omitempty"`
	Translations    JSON           `gorm:"type:jsonb;default:'{}'" json:"translations,omitempty"`
	Slug            *string        `gorm:"size:220;column:slug" json:"slug,omitempty"`
	MetaTitle       *string        `gorm:"size:160;column:meta_title" json:"meta_title,omitempty"`
	MetaDescription *string        `gorm:"type:text;column:meta_description" json:"meta_description,omitempty"`
	MetaKeywords    StringArr      `gorm:"type:text[];not null;default:'{}';column:meta_keywords" json:"meta_keywords,omitempty"`
	CreatedAt       time.Time      `gorm:"default:now()" json:"created_at"`
	UpdatedAt       time.Time      `gorm:"default:now()" json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`

	Merchant       *Merchant              `gorm:"foreignKey:MerchantID" json:"merchant,omitempty"`
	Category       *ProductCategory       `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
	Variants       []ProductVariant       `gorm:"foreignKey:ProductID" json:"variants,omitempty"`
	SKUVariants    []ProductSKUVariant    `gorm:"foreignKey:ProductID" json:"sku_variants,omitempty"`
	Addons         []ProductAddon         `gorm:"foreignKey:ProductID" json:"addons,omitempty"`
	ModifierGroups []ProductModifierGroup `gorm:"foreignKey:ProductID" json:"modifier_groups,omitempty"`
	CuisineIDs          []uuid.UUID            `gorm:"-" json:"cuisine_ids,omitempty"`
	CategoryIDs         []uuid.UUID            `gorm:"-" json:"category_ids,omitempty"`
	CategoryNames       []string               `gorm:"-" json:"category_names,omitempty"`
	AssignedStoreCount  int                    `gorm:"-" json:"assigned_store_count,omitempty"`
	AssignedMerchantIDs []uuid.UUID            `gorm:"-" json:"assigned_merchant_ids,omitempty"`
	AssignedStoreNames  []string               `gorm:"-" json:"assigned_store_names,omitempty"`
}

func (Product) TableName() string { return "products" }

func (p *Product) BeforeCreate(_ *gorm.DB) error {
	if p.MetaKeywords == nil {
		p.MetaKeywords = StringArr{}
	}
	return nil
}

type ProductCuisine struct {
	ProductID uuid.UUID `gorm:"type:uuid;primaryKey" json:"product_id"`
	CuisineID uuid.UUID `gorm:"type:uuid;primaryKey" json:"cuisine_id"`
}

func (ProductCuisine) TableName() string { return "product_cuisines" }

type MasterProduct struct {
	ID               uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	MasterCategoryID *uuid.UUID `gorm:"type:uuid;column:master_category_id" json:"master_category_id,omitempty"`
	Vertical         string     `gorm:"size:40;not null;default:'grocery_mart'" json:"vertical"`
	ServiceSlug      *string    `gorm:"size:64;column:service_slug" json:"service_slug,omitempty"`
	Name             string     `gorm:"size:200;not null" json:"name"`
	NameBn           *string    `gorm:"size:200;column:name_bn" json:"name_bn,omitempty"`
	ShortName        *string    `gorm:"size:60;column:short_name" json:"short_name,omitempty"`
	BrandID          *uuid.UUID `gorm:"type:uuid;column:brand_id" json:"brand_id,omitempty"`
	Brand            *string    `gorm:"size:120" json:"brand,omitempty"`
	SKU              *string    `gorm:"size:100;column:sku" json:"sku,omitempty"`
	Barcode          *string    `gorm:"size:64" json:"barcode,omitempty"`
	Description          *string    `gorm:"type:text" json:"description,omitempty"`
	AIDescription        *string    `gorm:"type:text;column:ai_description" json:"ai_description,omitempty"`
	SpiceLevel           *string    `gorm:"size:20;column:spice_level" json:"spice_level,omitempty"`
	ShelfLifeDays        *int       `gorm:"column:shelf_life_days" json:"shelf_life_days,omitempty"`
	RequiresPrescription bool       `gorm:"column:requires_prescription;not null;default:false" json:"requires_prescription"`
	GenericName          *string    `gorm:"size:200;column:generic_name" json:"generic_name,omitempty"`
	DosageStrength       *string    `gorm:"size:80;column:dosage_strength" json:"dosage_strength,omitempty"`
	StorageType          *string    `gorm:"size:24;column:storage_type" json:"storage_type,omitempty"`
	WarrantyText         *string    `gorm:"size:160;column:warranty_text" json:"warranty_text,omitempty"`
	Images               StringArr  `gorm:"type:varchar(500)[]" json:"images,omitempty"`
	DefaultPrice     int64      `gorm:"not null;default:0;column:default_price" json:"default_price"`
	DiscountMode     string     `gorm:"size:24;not null;default:'none';column:discount_mode" json:"discount_mode"`
	DiscountTiers    JSON       `gorm:"type:jsonb;not null;default:'[]';column:discount_tiers" json:"discount_tiers,omitempty"`
	DiscountStartsAt *time.Time `gorm:"column:discount_starts_at" json:"discount_starts_at,omitempty"`
	DiscountEndsAt   *time.Time `gorm:"column:discount_ends_at" json:"discount_ends_at,omitempty"`
	Currency         string     `gorm:"size:8;not null;default:'BDT'" json:"currency"`
	Unit             *string    `gorm:"size:32" json:"unit,omitempty"`
	UnitValue        *float64   `gorm:"type:numeric(10,3);column:unit_value" json:"unit_value,omitempty"`
	DietaryTags           StringArr  `gorm:"type:varchar(64)[];column:dietary_tags" json:"dietary_tags,omitempty"`
	Allergens             StringArr  `gorm:"type:varchar(64)[]" json:"allergens,omitempty"`
	DefaultModifierGroups JSON       `gorm:"type:jsonb;column:default_modifier_groups;not null;default:'[]'" json:"default_modifier_groups,omitempty"`
	DefaultAddons         JSON       `gorm:"type:jsonb;column:default_addons;not null;default:'[]'" json:"default_addons,omitempty"`
	DefaultSKUVariants    JSON       `gorm:"type:jsonb;column:default_sku_variants;not null;default:'[]'" json:"default_sku_variants,omitempty"`
	Slug                  *string    `gorm:"size:220;column:slug" json:"slug,omitempty"`
	MetaTitle             *string    `gorm:"size:160;column:meta_title" json:"meta_title,omitempty"`
	MetaDescription       *string    `gorm:"type:text;column:meta_description" json:"meta_description,omitempty"`
	MetaKeywords          StringArr  `gorm:"type:text[];not null;default:'{}';column:meta_keywords" json:"meta_keywords,omitempty"`
	IsActive              bool       `gorm:"not null;default:true;column:is_active" json:"is_active"`
	CreatedBy        *uuid.UUID `gorm:"type:uuid;column:created_by" json:"created_by,omitempty"`
	CreatedAt        time.Time  `gorm:"default:now()" json:"created_at"`
	UpdatedAt        time.Time  `gorm:"default:now()" json:"updated_at"`
}

func (MasterProduct) TableName() string { return "master_products" }

type ProductSKUVariant struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	ProductID      uuid.UUID `gorm:"type:uuid;not null;index" json:"product_id"`
	Name           string    `gorm:"size:160;not null" json:"name"`
	Attributes     JSON      `gorm:"type:jsonb;default:'{}'" json:"attributes,omitempty"`
	SKU            *string   `gorm:"size:100;column:sku" json:"sku,omitempty"`
	Barcode        *string   `gorm:"size:64" json:"barcode,omitempty"`
	Price          int64     `gorm:"not null;default:0" json:"price"`
	CompareAtPrice *int64    `gorm:"column:compare_at_price" json:"compare_at_price,omitempty"`
	CostPrice      *int64    `gorm:"column:cost_price" json:"cost_price,omitempty"`
	StockQuantity  int       `gorm:"not null;default:0;column:stock_quantity" json:"stock_quantity"`
	IsAvailable    bool      `gorm:"not null;default:true;column:is_available" json:"is_available"`
	ImageURL       *string   `gorm:"size:500;column:image_url" json:"image_url,omitempty"`
	SortOrder      int       `gorm:"not null;default:0;column:sort_order" json:"sort_order"`
	CreatedAt      time.Time `gorm:"default:now()" json:"created_at"`
	UpdatedAt      time.Time `gorm:"default:now()" json:"updated_at"`
}

func (ProductSKUVariant) TableName() string { return "product_sku_variants" }

type ProductCategoryLink struct {
	ProductID  uuid.UUID `gorm:"type:uuid;primaryKey" json:"product_id"`
	CategoryID uuid.UUID `gorm:"type:uuid;primaryKey" json:"category_id"`
	IsPrimary  bool      `gorm:"default:false" json:"is_primary"`
}

func (ProductCategoryLink) TableName() string { return "product_category_links" }

type CuisineCategorySuggestion struct {
	CuisineID      uuid.UUID `gorm:"type:uuid;primaryKey" json:"cuisine_id"`
	CategoryName   string    `gorm:"size:100;primaryKey" json:"category_name"`
	CategoryNameBn *string   `gorm:"size:100" json:"category_name_bn,omitempty"`
	SortOrder      int       `gorm:"default:0" json:"sort_order"`
}

func (CuisineCategorySuggestion) TableName() string { return "cuisine_category_suggestions" }

type ProductVariant struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	ProductID  uuid.UUID `gorm:"type:uuid;not null;index" json:"product_id"`
	Name       string    `gorm:"size:100;not null" json:"name"`
	NameBn     *string   `gorm:"size:100" json:"name_bn,omitempty"`
	IsRequired bool      `gorm:"default:false" json:"is_required"`
	MinSelect  int       `gorm:"default:0" json:"min_select"`
	MaxSelect  int       `gorm:"default:1" json:"max_select"`
	SortOrder  int       `gorm:"default:0" json:"sort_order"`

	Options []ProductVariantOption `gorm:"foreignKey:VariantID" json:"options,omitempty"`
}

func (ProductVariant) TableName() string { return "product_variants" }

type ProductVariantOption struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	VariantID     uuid.UUID `gorm:"type:uuid;not null;index" json:"variant_id"`
	Name          string    `gorm:"size:100;not null" json:"name"`
	NameBn        *string   `gorm:"size:100" json:"name_bn,omitempty"`
	ImageURL      *string   `gorm:"type:text" json:"image_url,omitempty"`
	PriceModifier int64     `gorm:"default:0" json:"price_modifier"`
	IsDefault     bool      `gorm:"default:false" json:"is_default"`
	IsAvailable   bool      `gorm:"default:true" json:"is_available"`
	SortOrder     int       `gorm:"default:0" json:"sort_order"`
}

func (ProductVariantOption) TableName() string { return "product_variant_options" }

type ProductAddon struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	ProductID   uuid.UUID `gorm:"type:uuid;not null;index" json:"product_id"`
	Name        string    `gorm:"size:100;not null" json:"name"`
	NameBn      *string   `gorm:"size:100" json:"name_bn,omitempty"`
	ImageURL    *string   `gorm:"type:text" json:"image_url,omitempty"`
	Price       int64     `gorm:"not null" json:"price"`
	IsAvailable bool      `gorm:"default:true" json:"is_available"`
	SortOrder   int       `gorm:"default:0" json:"sort_order"`
}

func (ProductAddon) TableName() string { return "product_addons" }

// ─── Unified item-level modifier / option groups (migration 000140) ──────────
// Replaces the food-only product_variants/product_addons split with one model
// that also fits retail (size/color) and other verticals. product_variants and
// product_addons are kept and backfilled into this table for backward
// compatibility; new code should prefer ProductModifierGroup/Option.

type ProductModifierGroup struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	ProductID     uuid.UUID `gorm:"type:uuid;not null;index" json:"product_id"`
	Name          string    `gorm:"size:120;not null" json:"name"`
	NameBn        *string   `gorm:"size:120" json:"name_bn,omitempty"`
	IsMandatory   bool      `gorm:"default:false" json:"is_mandatory"`
	SelectionType string    `gorm:"size:16;not null;default:'single'" json:"selection_type"`
	MinSelect     int       `gorm:"default:0" json:"min_select"`
	MaxSelect     int       `gorm:"default:1" json:"max_select"`
	SortOrder     int       `gorm:"default:0" json:"sort_order"`
	IsActive      bool      `gorm:"default:true" json:"is_active"`
	CreatedAt     time.Time `gorm:"default:now()" json:"created_at"`
	UpdatedAt     time.Time `gorm:"default:now()" json:"updated_at"`

	Product *Product                `gorm:"foreignKey:ProductID" json:"product,omitempty"`
	Options []ProductModifierOption `gorm:"foreignKey:GroupID" json:"options,omitempty"`
}

func (ProductModifierGroup) TableName() string { return "product_modifier_groups" }

// Modifier-group selection types (product_modifier_groups.selection_type CHECK constraint).
const (
	ModifierSelectionSingle   = "single"
	ModifierSelectionMultiple = "multiple"
)

type ProductModifierOption struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	GroupID     uuid.UUID `gorm:"type:uuid;not null;index" json:"group_id"`
	Name        string    `gorm:"size:120;not null" json:"name"`
	NameBn      *string   `gorm:"size:120" json:"name_bn,omitempty"`
	PriceDelta  int64     `gorm:"not null;default:0" json:"price_delta"`
	IsDefault   bool      `gorm:"default:false" json:"is_default"`
	IsAvailable bool      `gorm:"default:true" json:"is_available"`
	SortOrder   int       `gorm:"default:0" json:"sort_order"`
	// e.g. a hex swatch for retail colors, or calories/allergens for food.
	Metadata  JSON      `gorm:"type:jsonb;not null;default:'{}'" json:"metadata,omitempty"`
	CreatedAt time.Time `gorm:"default:now()" json:"created_at"`
	UpdatedAt time.Time `gorm:"default:now()" json:"updated_at"`

	Group *ProductModifierGroup `gorm:"foreignKey:GroupID" json:"group,omitempty"`
}

func (ProductModifierOption) TableName() string { return "product_modifier_options" }

func (o *ProductModifierOption) BeforeCreate(_ *gorm.DB) error {
	if len(o.Metadata) == 0 {
		o.Metadata = JSON("{}")
	}
	return nil
}

// ─── Global Shipping Zone (admin-managed shipping rates between countries) ───

type ShippingZone struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	FromCountryID uuid.UUID `gorm:"type:uuid;not null;index:idx_shipping_zone_route,unique" json:"from_country_id"`
	ToCountryID   uuid.UUID `gorm:"type:uuid;not null;index:idx_shipping_zone_route,unique" json:"to_country_id"`
	BaseRate      int64     `gorm:"not null" json:"base_rate"`    // flat rate in smallest currency unit
	PerKgRate     int64     `gorm:"default:0" json:"per_kg_rate"` // additional cost per kg
	Currency      string    `gorm:"size:3;default:'USD'" json:"currency"`
	EstimatedDays *int      `json:"estimated_days,omitempty"`
	CarrierName   *string   `gorm:"size:100" json:"carrier_name,omitempty"`
	IsActive      bool      `gorm:"default:true" json:"is_active"`
	CreatedAt     time.Time `gorm:"default:now()" json:"created_at"`
	UpdatedAt     time.Time `gorm:"default:now()" json:"updated_at"`

	FromCountry *Country `gorm:"foreignKey:FromCountryID" json:"from_country,omitempty"`
	ToCountry   *Country `gorm:"foreignKey:ToCountryID" json:"to_country,omitempty"`
}

func (ShippingZone) TableName() string { return "shipping_zones" }
