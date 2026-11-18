package models

import (
	"time"

	"github.com/google/uuid"
)

type BatchDeliveryGroup struct {
	ID             uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	DriverID       uuid.UUID  `gorm:"type:uuid;not null;index" json:"driver_id"`
	Status         string     `gorm:"size:20;default:'active'" json:"status"`
	TotalOrders    int        `gorm:"default:0" json:"total_orders"`
	TotalDistance  int        `gorm:"default:0" json:"total_distance"`
	OptimizedRoute JSON       `gorm:"type:jsonb" json:"optimized_route,omitempty"`
	CreatedAt      time.Time  `gorm:"default:now()" json:"created_at"`
	CompletedAt    *time.Time `json:"completed_at,omitempty"`

	Items []BatchDeliveryItem `gorm:"foreignKey:BatchID" json:"items,omitempty"`
}

func (BatchDeliveryGroup) TableName() string { return "batch_delivery_groups" }

type BatchDeliveryItem struct {
	ID             uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	BatchID        uuid.UUID  `gorm:"type:uuid;not null;index" json:"batch_id"`
	OrderID        uuid.UUID  `gorm:"type:uuid;not null;index" json:"order_id"`
	SequenceNumber int        `gorm:"not null" json:"sequence_number"`
	PickupLat      *float64   `json:"pickup_lat,omitempty"`
	PickupLng      *float64   `json:"pickup_lng,omitempty"`
	DropoffLat     *float64   `json:"dropoff_lat,omitempty"`
	DropoffLng     *float64   `json:"dropoff_lng,omitempty"`
	Status         string     `gorm:"size:20;default:'pending'" json:"status"`
	PickedUpAt     *time.Time `json:"picked_up_at,omitempty"`
	DeliveredAt    *time.Time `json:"delivered_at,omitempty"`

	Order *Order `gorm:"foreignKey:OrderID" json:"order,omitempty"`
}

func (BatchDeliveryItem) TableName() string { return "batch_delivery_items" }

const (
	BatchStatusActive    = "active"
	BatchStatusCompleted = "completed"
	BatchStatusCancelled = "cancelled"

	BatchItemPending   = "pending"
	BatchItemPickedUp  = "picked_up"
	BatchItemDelivered = "delivered"
	BatchItemSkipped   = "skipped"
)
