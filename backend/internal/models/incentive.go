package models

import (
	"time"

	"github.com/google/uuid"
)

type DriverIncentiveRule struct {
	ID            uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Name          string     `gorm:"size:100;not null" json:"name"`
	Description   *string    `gorm:"type:text" json:"description,omitempty"`
	CityID        *uuid.UUID `gorm:"type:uuid" json:"city_id,omitempty"`
	IncentiveType string     `gorm:"size:30;not null" json:"incentive_type"`
	TargetValue   int        `gorm:"not null" json:"target_value"`
	BonusAmount   int64      `gorm:"not null" json:"bonus_amount"`
	Currency      string     `gorm:"size:3;default:'BDT'" json:"currency"`
	Period        string     `gorm:"size:20;default:'daily'" json:"period"`
	PeakStartHour *int16     `json:"peak_start_hour,omitempty"`
	PeakEndHour   *int16     `json:"peak_end_hour,omitempty"`
	MinRating     *float64   `gorm:"type:numeric(3,2)" json:"min_rating,omitempty"`
	ZoneID        *uuid.UUID `gorm:"type:uuid" json:"zone_id,omitempty"`
	IsActive      bool       `gorm:"default:true" json:"is_active"`
	StartsAt      *time.Time `json:"starts_at,omitempty"`
	EndsAt        *time.Time `json:"ends_at,omitempty"`
	CreatedAt     time.Time  `gorm:"default:now()" json:"created_at"`
	UpdatedAt     time.Time  `gorm:"default:now()" json:"updated_at"`
}

func (DriverIncentiveRule) TableName() string { return "driver_incentive_rules" }

type DriverIncentiveProgress struct {
	ID           uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	DriverID     uuid.UUID  `gorm:"type:uuid;not null;index" json:"driver_id"`
	RuleID       uuid.UUID  `gorm:"type:uuid;not null" json:"rule_id"`
	PeriodDate   time.Time  `gorm:"type:date;not null" json:"period_date"`
	CurrentValue int        `gorm:"default:0" json:"current_value"`
	TargetValue  int        `gorm:"not null" json:"target_value"`
	IsCompleted  bool       `gorm:"default:false" json:"is_completed"`
	BonusPaid    bool       `gorm:"default:false" json:"bonus_paid"`
	CompletedAt  *time.Time `json:"completed_at,omitempty"`
	CreatedAt    time.Time  `gorm:"default:now()" json:"created_at"`

	Rule *DriverIncentiveRule `gorm:"foreignKey:RuleID" json:"rule,omitempty"`
}

func (DriverIncentiveProgress) TableName() string { return "driver_incentive_progress" }

const (
	IncentiveDeliveryCount  = "delivery_count"
	IncentiveEarningsTarget = "earnings_target"
	IncentiveStreak         = "streak"
	IncentivePeakHour       = "peak_hour"
	IncentiveReferral       = "referral"
	IncentiveRatingBonus    = "rating_bonus"
	IncentiveZoneBonus      = "zone_bonus"

	PeriodDaily   = "daily"
	PeriodWeekly  = "weekly"
	PeriodMonthly = "monthly"
)
