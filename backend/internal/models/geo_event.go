package models

import (
	"time"

	"github.com/google/uuid"
)

type GeoMarketingEvent struct {
	ID             uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Title          string     `gorm:"size:200;not null" json:"title"`
	Body           string     `gorm:"type:text;not null" json:"body"`
	ImageURL       *string    `gorm:"type:text" json:"image_url,omitempty"`
	Latitude       float64    `gorm:"not null" json:"latitude"`
	Longitude      float64    `gorm:"not null" json:"longitude"`
	RadiusMeters   float64    `gorm:"not null;default:2000" json:"radius_meters"`
	TargetAudience string     `gorm:"size:50;default:'all'" json:"target_audience"`
	CouponCode     *string    `gorm:"size:50" json:"coupon_code,omitempty"`
	Source         string     `gorm:"size:30;default:'manual_admin'" json:"source"` // manual_admin, crowd_spike_auto
	Status         string     `gorm:"size:30;default:'draft'" json:"status"`        // draft, active, completed, cancelled
	TargetCount    int        `gorm:"default:0" json:"target_count"`
	SentCount      int        `gorm:"default:0" json:"sent_count"`
	StartsAt       *time.Time `json:"starts_at,omitempty"`
	EndsAt         *time.Time `json:"ends_at,omitempty"`
	DispatchedAt   *time.Time `json:"dispatched_at,omitempty"`
	CreatedBy      *uuid.UUID `gorm:"type:uuid" json:"created_by,omitempty"`
	CreatedAt      time.Time  `gorm:"default:now()" json:"created_at"`
	UpdatedAt      time.Time  `gorm:"default:now()" json:"updated_at"`
}

func (GeoMarketingEvent) TableName() string { return "geo_marketing_events" }
