package models

import (
	"time"

	"github.com/google/uuid"
)

type ReturnShipment struct {
	ID                uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	OrderID           uuid.UUID  `gorm:"type:uuid;not null;index" json:"order_id"`
	UserID            uuid.UUID  `gorm:"type:uuid;not null;index" json:"user_id"`
	MerchantID        uuid.UUID  `gorm:"type:uuid;not null;index" json:"merchant_id"`
	PickupAddressID   *uuid.UUID `gorm:"type:uuid" json:"pickup_address_id,omitempty"`
	Reason            *string    `gorm:"type:text" json:"reason,omitempty"`
	ReasonCategory    *string    `gorm:"size:50" json:"reason_category,omitempty"`
	Items             JSON       `gorm:"type:jsonb;default:'[]'" json:"items"`
	RefundAmount      int64      `gorm:"default:0" json:"refund_amount"`
	RefundMethod      *string    `gorm:"size:30" json:"refund_method,omitempty"`
	PickupScheduledAt *time.Time `json:"pickup_scheduled_at,omitempty"`
	PickedUpAt        *time.Time `json:"picked_up_at,omitempty"`
	ReceivedAt        *time.Time `json:"received_at,omitempty"`
	InspectedAt       *time.Time `json:"inspected_at,omitempty"`
	InspectionResult  *string    `gorm:"size:20" json:"inspection_result,omitempty"`
	InspectionNotes   *string    `gorm:"type:text" json:"inspection_notes,omitempty"`
	CourierID         *uuid.UUID `gorm:"type:uuid" json:"courier_id,omitempty"`
	TrackingCode      *string    `gorm:"size:50" json:"tracking_code,omitempty"`
	Status            string     `gorm:"size:20;default:'requested'" json:"status"`
	CreatedAt         time.Time  `gorm:"default:now()" json:"created_at"`
	UpdatedAt         time.Time  `gorm:"default:now()" json:"updated_at"`

	User     *User     `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Merchant *Merchant `gorm:"foreignKey:MerchantID" json:"merchant,omitempty"`
}

func (ReturnShipment) TableName() string { return "return_shipments" }

const (
	ReturnStatusRequested  = "requested"
	ReturnStatusScheduled  = "scheduled"
	ReturnStatusPickedUp   = "picked_up"
	ReturnStatusReceived   = "received"
	ReturnStatusInspecting = "inspecting"
	ReturnStatusApproved   = "approved"
	ReturnStatusRejected   = "rejected"
	ReturnStatusRefunded   = "refunded"
	ReturnStatusCompleted  = "completed"
)
