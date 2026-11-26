package models

import (
	"time"

	"github.com/google/uuid"
)

type EmergencyOrderHandover struct {
	ID                uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	OrderID           uuid.UUID  `gorm:"type:uuid;not null;index" json:"order_id"`
	FromDriverID      uuid.UUID  `gorm:"type:uuid;not null;index" json:"from_driver_id"`
	ToDriverID        *uuid.UUID `gorm:"type:uuid;index" json:"to_driver_id,omitempty"`
	TransferPIN       string     `gorm:"size:10;not null;index" json:"transfer_pin"`
	Reason            string     `gorm:"size:50;not null" json:"reason"`
	Notes             *string    `gorm:"type:text" json:"notes,omitempty"`
	Status            string     `gorm:"size:20;default:'pending'" json:"status"`
	HandoverType      string     `gorm:"size:20;default:'spot'" json:"handover_type"`
	Latitude          float64    `gorm:"type:numeric(10,7);not null" json:"latitude"`
	Longitude         float64    `gorm:"type:numeric(10,7);not null" json:"longitude"`
	RescueBonusAmount int64      `gorm:"default:2000" json:"rescue_bonus_amount"`
	ExpiresAt         time.Time  `gorm:"not null" json:"expires_at"`
	ClaimedAt         *time.Time `json:"claimed_at,omitempty"`
	CompletedAt       *time.Time `json:"completed_at,omitempty"`
	CreatedAt         time.Time  `gorm:"default:now()" json:"created_at"`
	UpdatedAt         time.Time  `gorm:"default:now()" json:"updated_at"`

	Order      *Order  `gorm:"foreignKey:OrderID" json:"order,omitempty"`
	FromDriver *Driver `gorm:"foreignKey:FromDriverID" json:"from_driver,omitempty"`
	ToDriver   *Driver `gorm:"foreignKey:ToDriverID" json:"to_driver,omitempty"`
}

func (EmergencyOrderHandover) TableName() string { return "emergency_order_handovers" }

const (
	HandoverStatusPending   = "pending"
	HandoverStatusClaimed   = "claimed"
	HandoverStatusCompleted = "completed"
	HandoverStatusCancelled = "cancelled"
	HandoverStatusExpired   = "expired"

	HandoverTypeSpot      = "spot"
	HandoverTypeBroadcast = "broadcast"
)
