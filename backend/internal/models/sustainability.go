package models

import (
	"time"

	"github.com/google/uuid"
)

type CarbonTracking struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	OrderID      uuid.UUID `gorm:"type:uuid;not null;index" json:"order_id"`
	DistanceKm   *float64  `gorm:"type:numeric(8,2)" json:"distance_km,omitempty"`
	VehicleType  *string   `gorm:"size:20" json:"vehicle_type,omitempty"`
	CarbonGrams  *int      `json:"carbon_grams,omitempty"`
	OffsetAmount *int64    `json:"offset_amount,omitempty"`
	CreatedAt    time.Time `gorm:"default:now()" json:"created_at"`
}

func (CarbonTracking) TableName() string { return "carbon_tracking" }

type SurplusFoodListing struct {
	ID              uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	MerchantID      uuid.UUID  `gorm:"type:uuid;not null;index" json:"merchant_id"`
	ProductID       *uuid.UUID `gorm:"type:uuid" json:"product_id,omitempty"`
	OriginalPrice   *int64     `json:"original_price,omitempty"`
	DiscountedPrice *int64     `json:"discounted_price,omitempty"`
	Quantity        *int       `json:"quantity,omitempty"`
	AvailableUntil  *time.Time `json:"available_until,omitempty"`
	Status          string     `gorm:"size:20;default:'available'" json:"status"`
	CreatedAt       time.Time  `gorm:"default:now()" json:"created_at"`
}

func (SurplusFoodListing) TableName() string { return "surplus_food_listings" }
