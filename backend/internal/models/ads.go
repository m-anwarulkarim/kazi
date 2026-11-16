package models

import (
	"time"

	"github.com/google/uuid"
)

type AdCampaign struct {
	ID          uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	MerchantID  uuid.UUID  `gorm:"type:uuid;not null;index" json:"merchant_id"`
	Name        *string    `gorm:"size:200" json:"name,omitempty"`
	Type        *string    `gorm:"size:20;column:type" json:"type,omitempty"`
	BudgetTotal *int64     `json:"budget_total,omitempty"`
	BudgetDaily *int64     `json:"budget_daily,omitempty"`
	SpentTotal  int64      `gorm:"default:0" json:"spent_total"`
	BidAmount   *int64     `json:"bid_amount,omitempty"`
	Targeting   JSON       `gorm:"type:jsonb" json:"targeting,omitempty"`
	Status      string     `gorm:"size:20;default:'draft'" json:"status"`
	StartsAt    *time.Time `json:"starts_at,omitempty"`
	EndsAt      *time.Time `json:"ends_at,omitempty"`
	CreatedAt   time.Time  `gorm:"default:now()" json:"created_at"`
	UpdatedAt   time.Time  `gorm:"default:now()" json:"updated_at"`
}

func (AdCampaign) TableName() string { return "ad_campaigns" }

type AdImpression struct {
	ID         uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	CreatedAt  time.Time  `gorm:"primaryKey;default:now()" json:"created_at"`
	CampaignID uuid.UUID  `gorm:"type:uuid;not null;index" json:"campaign_id"`
	UserID     *uuid.UUID `gorm:"type:uuid" json:"user_id,omitempty"`
	Placement  *string    `gorm:"size:30" json:"placement,omitempty"`
	Clicked    bool       `gorm:"default:false" json:"clicked"`
	Converted  bool       `gorm:"default:false" json:"converted"`
	Cost       int64      `gorm:"default:0" json:"cost"`
}

func (AdImpression) TableName() string { return "ad_impressions" }
