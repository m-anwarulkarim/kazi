package models

import (
	"time"

	"github.com/google/uuid"
)

type PricingRule struct {
	ID              uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	CityID          *uuid.UUID `gorm:"type:uuid;index" json:"city_id,omitempty"`
	ServiceType     *string    `gorm:"size:30" json:"service_type,omitempty"`
	BaseFee         *int64     `json:"base_fee,omitempty"`
	PerKmFee        *int64     `gorm:"column:per_km_fee" json:"per_km_fee,omitempty"`
	PerMinFee       *int64     `gorm:"column:per_min_fee" json:"per_min_fee,omitempty"`
	MinFee          *int64     `json:"min_fee,omitempty"`
	MaxFee          *int64     `json:"max_fee,omitempty"`
	SurgeMultiplier float64    `gorm:"type:numeric(3,1);default:1.0" json:"surge_multiplier"`
	RainSurge       float64    `gorm:"type:numeric(3,1);default:1.0" json:"rain_surge"`
	PeakSurge       float64    `gorm:"type:numeric(3,1);default:1.0" json:"peak_surge"`
	IsActive        bool       `gorm:"default:true" json:"is_active"`
	CreatedAt       time.Time  `gorm:"default:now()" json:"created_at"`
	UpdatedAt       time.Time  `gorm:"default:now()" json:"updated_at"`
}

func (PricingRule) TableName() string { return "pricing_rules" }

type SurgeZone struct {
	ID         uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	ZoneID     uuid.UUID  `gorm:"type:uuid;not null;index" json:"zone_id"`
	Multiplier float64    `gorm:"type:numeric(3,1);not null" json:"multiplier"`
	Reason     *string    `gorm:"size:30" json:"reason,omitempty"`
	StartsAt   time.Time  `gorm:"not null" json:"starts_at"`
	EndsAt     *time.Time `json:"ends_at,omitempty"`
	CreatedAt  time.Time  `gorm:"default:now()" json:"created_at"`
}

func (SurgeZone) TableName() string { return "surge_zones" }
