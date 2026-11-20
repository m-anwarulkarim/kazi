package models

import (
	"time"

	"github.com/google/uuid"
)

type SubscriptionBox struct {
	ID               uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID           uuid.UUID  `gorm:"type:uuid;not null;index" json:"user_id"`
	MerchantID       *uuid.UUID `gorm:"type:uuid" json:"merchant_id,omitempty"`
	Name             string     `gorm:"size:200;not null" json:"name"`
	BoxType          string     `gorm:"size:30;default:'daily'" json:"box_type"`
	Frequency        string     `gorm:"size:20;default:'daily'" json:"frequency"`
	DeliveryTime     *string    `gorm:"type:time" json:"delivery_time,omitempty"`
	DeliveryAddrID   *uuid.UUID `gorm:"type:uuid;column:delivery_address_id" json:"delivery_address_id,omitempty"`
	PricePerDelivery int64      `gorm:"not null" json:"price_per_delivery"`
	PaymentMethod    *string    `gorm:"size:30" json:"payment_method,omitempty"`
	IsActive         bool       `gorm:"default:true" json:"is_active"`
	NextDeliveryAt   *time.Time `json:"next_delivery_at,omitempty"`
	SkipUntil        *time.Time `json:"skip_until,omitempty"`
	TotalDeliveries  int        `gorm:"default:0" json:"total_deliveries"`
	CreatedAt        time.Time  `gorm:"default:now()" json:"created_at"`
	UpdatedAt        time.Time  `gorm:"default:now()" json:"updated_at"`

	Items []SubscriptionBoxItem `gorm:"foreignKey:SubscriptionBoxID" json:"items,omitempty"`
	User  *User                 `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

func (SubscriptionBox) TableName() string { return "subscription_boxes" }

type SubscriptionBoxItem struct {
	ID                uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	SubscriptionBoxID uuid.UUID  `gorm:"type:uuid;not null;index" json:"subscription_box_id"`
	ProductID         *uuid.UUID `gorm:"type:uuid" json:"product_id,omitempty"`
	ProductName       string     `gorm:"size:200;not null" json:"product_name"`
	Quantity          int        `gorm:"default:1" json:"quantity"`
	UnitPrice         int64      `gorm:"default:0" json:"unit_price"`
	IsSwappable       bool       `gorm:"default:true" json:"is_swappable"`
	CreatedAt         time.Time  `gorm:"default:now()" json:"created_at"`
}

func (SubscriptionBoxItem) TableName() string { return "subscription_box_items" }

const (
	BoxTypeDaily   = "daily"
	BoxTypeWeekly  = "weekly"
	BoxTypeMystery = "mystery"
	BoxTypeCustom  = "custom"

	FreqDaily    = "daily"
	FreqWeekly   = "weekly"
	FreqBiweekly = "biweekly"
	FreqMonthly  = "monthly"
)
