package models

import (
	"time"

	"github.com/google/uuid"
)

type AdCampaign struct {
	ID           uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	MerchantID   *uuid.UUID `gorm:"type:uuid;index" json:"merchant_id,omitempty"`
	CountryID    *uuid.UUID `gorm:"type:uuid;index" json:"country_id,omitempty"`
	CurrencyCode string     `gorm:"size:8;default:'BDT'" json:"currency_code"`
	ServiceSlug  *string    `gorm:"size:64;index" json:"service_slug,omitempty"`
	Name         *string    `gorm:"size:200" json:"name,omitempty"`
	Type        *string    `gorm:"size:20;column:type" json:"type,omitempty"`
	Objective   string     `gorm:"size:30;default:'traffic'" json:"objective"`
	BuyingType  string     `gorm:"size:20;default:'auction'" json:"buying_type"`
	BudgetType  string     `gorm:"size:20;default:'adset'" json:"budget_type"`
	BudgetTotal *int64     `json:"budget_total,omitempty"`
	BudgetDaily *int64     `json:"budget_daily,omitempty"`
	SpentTotal  int64      `gorm:"default:0" json:"spent_total"`
	BidAmount   *int64     `json:"bid_amount,omitempty"`
	Targeting       JSON       `gorm:"type:jsonb" json:"targeting,omitempty"`
	Status          string     `gorm:"size:20;default:'draft'" json:"status"`
	ApprovalStatus  string     `gorm:"size:20;default:'approved';column:approval_status" json:"approval_status"`
	RejectionReason *string    `gorm:"type:text;column:rejection_reason" json:"rejection_reason,omitempty"`
	ReviewedBy      *uuid.UUID `gorm:"type:uuid;column:reviewed_by" json:"reviewed_by,omitempty"`
	ReviewedAt      *time.Time `gorm:"column:reviewed_at" json:"reviewed_at,omitempty"`
	LockedBudget    int64      `gorm:"default:0;column:locked_budget" json:"locked_budget"`
	RefundedBudget  int64      `gorm:"default:0;column:refunded_budget" json:"refunded_budget"`
	StartsAt        *time.Time `json:"starts_at,omitempty"`
	EndsAt      *time.Time `json:"ends_at,omitempty"`
	CreatedAt   time.Time  `gorm:"default:now()" json:"created_at"`
	UpdatedAt   time.Time  `gorm:"default:now()" json:"updated_at"`
}

func (AdCampaign) TableName() string { return "ad_campaigns" }

type AdSet struct {
	ID           uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	CampaignID   uuid.UUID  `gorm:"type:uuid;not null;index" json:"campaign_id"`
	MerchantID   *uuid.UUID `gorm:"type:uuid;index" json:"merchant_id,omitempty"`
	CountryID    *uuid.UUID `gorm:"type:uuid;index" json:"country_id,omitempty"`
	CurrencyCode string     `gorm:"size:8;default:'BDT'" json:"currency_code"`
	ServiceSlug  *string    `gorm:"size:64;index" json:"service_slug,omitempty"`
	Name         string     `gorm:"size:255;not null" json:"name"`
	Status       string     `gorm:"size:20;default:'active'" json:"status"`
	BidModel     string     `gorm:"size:10;default:'cpc'" json:"bid_model"`
	BidAmount    int64      `gorm:"not null;default:500" json:"bid_amount"`
	BudgetType   string     `gorm:"size:20;default:'daily'" json:"budget_type"`
	Budget          int64      `gorm:"not null;default:50000" json:"budget"`
	Spent           int64      `gorm:"default:0" json:"spent"`
	CPMAccumMilli   int64      `gorm:"default:0;column:cpm_accum_milli" json:"cpm_accum_milli,omitempty"`
	Placements      JSON       `gorm:"type:jsonb" json:"placements"`
	AudienceType string     `gorm:"size:20;default:'core'" json:"audience_type"`
	Targeting    JSON       `gorm:"type:jsonb" json:"targeting,omitempty"`
	StartsAt     *time.Time `json:"starts_at,omitempty"`
	EndsAt       *time.Time `json:"ends_at,omitempty"`
	CreatedAt    time.Time  `gorm:"default:now()" json:"created_at"`
	UpdatedAt    time.Time  `gorm:"default:now()" json:"updated_at"`
}

func (AdSet) TableName() string { return "ad_sets" }

type Ad struct {
	ID            uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	CampaignID    uuid.UUID  `gorm:"type:uuid;not null;index" json:"campaign_id"`
	AdSetID       uuid.UUID  `gorm:"type:uuid;not null;index" json:"ad_set_id"`
	MerchantID    *uuid.UUID `gorm:"type:uuid;index" json:"merchant_id,omitempty"`
	Name          string     `gorm:"size:255;not null" json:"name"`
	Status        string     `gorm:"size:20;default:'active'" json:"status"`
	Format        string     `gorm:"size:30;default:'single_image'" json:"format"`
	Headline      *string    `gorm:"size:255" json:"headline,omitempty"`
	Body          *string    `gorm:"type:text" json:"body,omitempty"`
	MediaURL      *string    `gorm:"type:text" json:"media_url,omitempty"`
	CarouselCards JSON       `gorm:"type:jsonb" json:"carousel_cards,omitempty"`
	CTAText       *string    `gorm:"size:50" json:"cta_text,omitempty"`
	CTALink       *string    `gorm:"type:text" json:"cta_link,omitempty"`
	StylePreset   *string    `gorm:"size:64" json:"style_preset,omitempty"`
	CreatedAt     time.Time  `gorm:"default:now()" json:"created_at"`
	UpdatedAt     time.Time  `gorm:"default:now()" json:"updated_at"`
}

func (Ad) TableName() string { return "ads" }

type AdImpression struct {
	ID         uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	CreatedAt  time.Time  `gorm:"primaryKey;default:now()" json:"created_at"`
	CampaignID uuid.UUID  `gorm:"type:uuid;not null;index" json:"campaign_id"`
	AdSetID    *uuid.UUID `gorm:"type:uuid;index" json:"ad_set_id,omitempty"`
	AdID       *uuid.UUID `gorm:"type:uuid;index" json:"ad_id,omitempty"`
	UserID     *uuid.UUID `gorm:"type:uuid" json:"user_id,omitempty"`
	Placement  *string    `gorm:"size:30" json:"placement,omitempty"`
	Clicked    bool       `gorm:"default:false" json:"clicked"`
	Converted  bool       `gorm:"default:false" json:"converted"`
	Cost       int64      `gorm:"default:0" json:"cost"`
}

func (AdImpression) TableName() string { return "ad_impressions" }

type AdConversion struct {
	ID                uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	CampaignID        uuid.UUID  `gorm:"type:uuid;not null;index" json:"campaign_id"`
	AdSetID           *uuid.UUID `gorm:"type:uuid;index" json:"ad_set_id,omitempty"`
	AdID              *uuid.UUID `gorm:"type:uuid;index" json:"ad_id,omitempty"`
	ImpressionID      *uuid.UUID `gorm:"type:uuid" json:"impression_id,omitempty"`
	OrderID           uuid.UUID  `gorm:"type:uuid;not null;uniqueIndex" json:"order_id"`
	MerchantID        *uuid.UUID `gorm:"type:uuid;index" json:"merchant_id,omitempty"`
	UserID            *uuid.UUID `gorm:"type:uuid" json:"user_id,omitempty"`
	AttributedRevenue int64      `gorm:"default:0" json:"attributed_revenue"`
	CurrencyCode      string     `gorm:"size:8;default:'BDT'" json:"currency_code"`
	CreatedAt         time.Time  `gorm:"default:now()" json:"created_at"`
}

func (AdConversion) TableName() string { return "ad_conversions" }
