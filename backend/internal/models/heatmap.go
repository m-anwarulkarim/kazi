package models

import (
	"time"

	"github.com/google/uuid"
)

type DemandHeatmapSnapshot struct {
	ID              uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	CityID          *uuid.UUID `gorm:"type:uuid" json:"city_id,omitempty"`
	ZoneID          *uuid.UUID `gorm:"type:uuid" json:"zone_id,omitempty"`
	Latitude        float64    `gorm:"not null" json:"latitude"`
	Longitude       float64    `gorm:"not null" json:"longitude"`
	DemandScore     float64    `gorm:"type:numeric(5,2);not null" json:"demand_score"`
	ActiveOrders    int        `gorm:"default:0" json:"active_orders"`
	ActiveDrivers   int        `gorm:"default:0" json:"active_drivers"`
	SurgeMultiplier float64    `gorm:"type:numeric(3,1);default:1.0" json:"surge_multiplier"`
	RecordedAt      time.Time  `gorm:"default:now()" json:"recorded_at"`
}

func (DemandHeatmapSnapshot) TableName() string { return "demand_heatmap_snapshots" }
