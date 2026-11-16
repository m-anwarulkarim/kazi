package models

import (
	"time"

	"github.com/google/uuid"
)

type SubscriptionPlan struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Name         string    `gorm:"size:100;not null" json:"name"`
	NameBn       *string   `gorm:"size:100" json:"name_bn,omitempty"`
	PriceMonthly *int64    `json:"price_monthly,omitempty"`
	PriceYearly  *int64    `json:"price_yearly,omitempty"`
	Currency     string    `gorm:"size:3;default:'BDT'" json:"currency"`
	Benefits     JSON      `gorm:"type:jsonb" json:"benefits,omitempty"`
	IsActive     bool      `gorm:"default:true" json:"is_active"`
	SortOrder    *int      `json:"sort_order,omitempty"`
	CreatedAt    time.Time `gorm:"default:now()" json:"created_at"`
}

func (SubscriptionPlan) TableName() string { return "subscription_plans" }

type Subscription struct {
	ID                 uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID             uuid.UUID  `gorm:"type:uuid;not null;index" json:"user_id"`
	PlanID             uuid.UUID  `gorm:"type:uuid;not null" json:"plan_id"`
	Status             string     `gorm:"size:20;default:'active'" json:"status"`
	BillingCycle       *string    `gorm:"size:10" json:"billing_cycle,omitempty"`
	CurrentPeriodStart *time.Time `json:"current_period_start,omitempty"`
	CurrentPeriodEnd   *time.Time `json:"current_period_end,omitempty"`
	CancelledAt        *time.Time `json:"cancelled_at,omitempty"`
	CancelReason       *string    `gorm:"type:text" json:"cancel_reason,omitempty"`
	CreatedAt          time.Time  `gorm:"default:now()" json:"created_at"`
	UpdatedAt          time.Time  `gorm:"default:now()" json:"updated_at"`

	User *User             `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Plan *SubscriptionPlan `gorm:"foreignKey:PlanID" json:"plan,omitempty"`
}

func (Subscription) TableName() string { return "subscriptions" }
