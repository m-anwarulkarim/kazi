package models

import (
	"time"

	"github.com/google/uuid"
)

type Coupon struct {
	ID             uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Code           string     `gorm:"size:50;uniqueIndex;not null" json:"code"`
	Title          string     `gorm:"size:200;not null" json:"title"`
	TitleBn        *string    `gorm:"size:200" json:"title_bn,omitempty"`
	Description    *string    `gorm:"type:text" json:"description,omitempty"`
	Type           *string    `gorm:"size:20;column:type" json:"type,omitempty"`
	Value          int64      `gorm:"not null" json:"value"`
	MaxDiscount    *int64     `json:"max_discount,omitempty"`
	MinOrderAmount *int64     `json:"min_order_amount,omitempty"`
	MaxUsesTotal   *int       `json:"max_uses_total,omitempty"`
	MaxUsesPerUser int        `gorm:"default:1" json:"max_uses_per_user"`
	UsedCount      int        `gorm:"default:0" json:"used_count"`
	ApplicableTo   *string    `gorm:"size:20" json:"applicable_to,omitempty"`
	MerchantIDs    UUIDArr    `gorm:"type:uuid[];column:merchant_ids" json:"merchant_ids,omitempty"`
	CityIDs        UUIDArr    `gorm:"type:uuid[];column:city_ids" json:"city_ids,omitempty"`
	ZoneIDs        UUIDArr    `gorm:"type:uuid[];column:zone_ids" json:"zone_ids,omitempty"`
	UserSegment    *string    `gorm:"size:30" json:"user_segment,omitempty"`
	StartsAt       time.Time  `gorm:"not null" json:"starts_at"`
	ExpiresAt      time.Time  `gorm:"not null" json:"expires_at"`
	IsActive       bool       `gorm:"default:true" json:"is_active"`
	CreatedBy      *uuid.UUID `gorm:"type:uuid" json:"created_by,omitempty"`
	CreatedAt      time.Time  `gorm:"default:now()" json:"created_at"`
	UpdatedAt      time.Time  `gorm:"default:now()" json:"updated_at"`

	// Geo/catalog scoping (migration 000141), distinct from the CityIDs/ZoneIDs
	// arrays above which target multiple zones: these are the coupon's single
	// primary country/zone/vertical/service, used for indexed filtering.
	CountryID  *uuid.UUID `gorm:"type:uuid" json:"country_id,omitempty"`
	ZoneID     *uuid.UUID `gorm:"type:uuid" json:"zone_id,omitempty"`
	VerticalID *uuid.UUID `gorm:"type:uuid" json:"vertical_id,omitempty"`
	ServiceID  *uuid.UUID `gorm:"type:uuid" json:"service_id,omitempty"`

	Country  *Country  `gorm:"foreignKey:CountryID" json:"country,omitempty"`
	Zone     *Zone     `gorm:"foreignKey:ZoneID" json:"zone,omitempty"`
	Vertical *Vertical `gorm:"foreignKey:VerticalID" json:"vertical,omitempty"`
	Service  *Service  `gorm:"foreignKey:ServiceID" json:"service,omitempty"`
}

func (Coupon) TableName() string { return "coupons" }

// Coupon types (coupons.type CHECK constraint)
const (
	CouponTypePercentage   = "percentage"
	CouponTypeFixed        = "fixed"
	CouponTypeFreeDelivery = "free_delivery"
	CouponTypeBogo         = "bogo"
	CouponTypeCashback     = "cashback"
)

type CouponUsage struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	CouponID       uuid.UUID `gorm:"type:uuid;not null;index" json:"coupon_id"`
	UserID         uuid.UUID `gorm:"type:uuid;not null;index" json:"user_id"`
	OrderID        uuid.UUID `gorm:"type:uuid;not null" json:"order_id"`
	DiscountAmount int64     `gorm:"not null" json:"discount_amount"`
	CreatedAt      time.Time `gorm:"default:now()" json:"created_at"`
}

func (CouponUsage) TableName() string { return "coupon_usages" }

type FlashSale struct {
	ID            uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Title         string     `gorm:"size:200;not null" json:"title"`
	TitleBn       *string    `gorm:"size:200" json:"title_bn,omitempty"`
	MerchantID    *uuid.UUID `gorm:"type:uuid" json:"merchant_id,omitempty"`
	ProductIDs    UUIDArr    `gorm:"type:uuid[];column:product_ids" json:"product_ids,omitempty"`
	DiscountType  *string    `gorm:"size:20" json:"discount_type,omitempty"`
	DiscountValue *int64     `json:"discount_value,omitempty"`
	StartsAt      time.Time  `gorm:"not null" json:"starts_at"`
	EndsAt        time.Time  `gorm:"not null" json:"ends_at"`
	MaxOrders     *int       `json:"max_orders,omitempty"`
	UsedCount     int        `gorm:"default:0" json:"used_count"`
	IsActive      bool       `gorm:"default:true" json:"is_active"`
	CreatedAt     time.Time  `gorm:"default:now()" json:"created_at"`

	// Geo/catalog scoping (migration 000141).
	CountryID  *uuid.UUID `gorm:"type:uuid" json:"country_id,omitempty"`
	ZoneID     *uuid.UUID `gorm:"type:uuid" json:"zone_id,omitempty"`
	VerticalID *uuid.UUID `gorm:"type:uuid" json:"vertical_id,omitempty"`

	Country  *Country  `gorm:"foreignKey:CountryID" json:"country,omitempty"`
	Zone     *Zone     `gorm:"foreignKey:ZoneID" json:"zone,omitempty"`
	Vertical *Vertical `gorm:"foreignKey:VerticalID" json:"vertical,omitempty"`
}

func (FlashSale) TableName() string { return "flash_sales" }

// Offer types for claimable_offers.offer_type
const (
	OfferTypeCoupon       = "coupon"
	OfferTypeMysteryBox   = "mystery_box"
	OfferTypeFreeDelivery = "free_delivery"
	OfferTypeCashback     = "cashback"
	OfferTypeBundle       = "bundle"
)

// ClaimableOffer is the "Claimable Offer / Mystery Box" banner shown in
// <PromoClaimStrip />: a country/zone/vertical-scoped offer a logged-in
// customer can claim once (per max_claims_per_user), which issues or attaches
// a coupon code on claim.
type ClaimableOffer struct {
	ID               uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Title            string     `gorm:"size:200;not null" json:"title"`
	Subtitle         *string    `gorm:"size:300" json:"subtitle,omitempty"`
	BadgeText        *string    `gorm:"size:60;column:badge_text" json:"badge_text,omitempty"`
	CTALabel         string     `gorm:"size:40;not null;default:CLAIM NOW;column:cta_label" json:"cta_label"`
	OfferType        string     `gorm:"size:30;not null;default:mystery_box;column:offer_type" json:"offer_type"`
	RewardCouponID   *uuid.UUID `gorm:"type:uuid;column:reward_coupon_id" json:"reward_coupon_id,omitempty"`
	RewardConfig     JSON       `gorm:"type:jsonb;column:reward_config;default:'{}'" json:"reward_config,omitempty"`
	BannerTheme      string     `gorm:"size:30;not null;default:emerald;column:banner_theme" json:"banner_theme"`
	CountryID        *uuid.UUID `gorm:"type:uuid;column:country_id" json:"country_id,omitempty"`
	ZoneID           *uuid.UUID `gorm:"type:uuid;column:zone_id" json:"zone_id,omitempty"`
	VerticalID       *uuid.UUID `gorm:"type:uuid;column:vertical_id" json:"vertical_id,omitempty"`
	MaxClaimsTotal   *int       `gorm:"column:max_claims_total" json:"max_claims_total,omitempty"`
	MaxClaimsPerUser int        `gorm:"not null;default:1;column:max_claims_per_user" json:"max_claims_per_user"`
	ClaimedCount     int        `gorm:"not null;default:0;column:claimed_count" json:"claimed_count"`
	StartsAt         time.Time  `gorm:"not null;default:now();column:starts_at" json:"starts_at"`
	EndsAt           time.Time  `gorm:"not null;column:ends_at" json:"ends_at"`
	IsActive         bool       `gorm:"not null;default:true;column:is_active" json:"is_active"`
	SortOrder        int        `gorm:"not null;default:0;column:sort_order" json:"sort_order"`
	Translations     JSON       `gorm:"type:jsonb;default:'{}'" json:"translations,omitempty"`
	CreatedBy        *uuid.UUID `gorm:"type:uuid;column:created_by" json:"created_by,omitempty"`
	CreatedAt        time.Time  `gorm:"default:now();column:created_at" json:"created_at"`
	UpdatedAt        time.Time  `gorm:"default:now();column:updated_at" json:"updated_at"`

	Country  *Country  `gorm:"foreignKey:CountryID" json:"country,omitempty"`
	Zone     *Zone     `gorm:"foreignKey:ZoneID" json:"zone,omitempty"`
	Vertical *Vertical `gorm:"foreignKey:VerticalID" json:"vertical,omitempty"`
}

func (ClaimableOffer) TableName() string { return "claimable_offers" }

// OfferClaim records one user's claim of one ClaimableOffer (UNIQUE(offer_id, user_id) at the
// DB level, so a duplicate claim is always rejected even under concurrent requests).
type OfferClaim struct {
	ID               uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	OfferID          uuid.UUID  `gorm:"type:uuid;not null;column:offer_id" json:"offer_id"`
	UserID           uuid.UUID  `gorm:"type:uuid;not null;column:user_id" json:"user_id"`
	CountryID        *uuid.UUID `gorm:"type:uuid;column:country_id" json:"country_id,omitempty"`
	IssuedCouponCode *string    `gorm:"size:50;column:issued_coupon_code" json:"issued_coupon_code,omitempty"`
	RewardSummary    *string    `gorm:"size:200;column:reward_summary" json:"reward_summary,omitempty"`
	Status           string     `gorm:"size:20;not null;default:claimed" json:"status"`
	ClaimedAt        time.Time  `gorm:"not null;default:now();column:claimed_at" json:"claimed_at"`
	RedeemedAt       *time.Time `gorm:"column:redeemed_at" json:"redeemed_at,omitempty"`
}

func (OfferClaim) TableName() string { return "offer_claims" }
