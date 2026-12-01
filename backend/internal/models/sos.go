package models

import (
	"time"

	"github.com/google/uuid"
)

type DriverSOSEvent struct {
	ID             uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	DriverID       uuid.UUID  `gorm:"type:uuid;not null;index" json:"driver_id"`
	OrderID        *uuid.UUID `gorm:"type:uuid" json:"order_id,omitempty"`
	Latitude       float64    `gorm:"not null" json:"latitude"`
	Longitude      float64    `gorm:"not null" json:"longitude"`
	Location       *GeoPoint  `gorm:"type:geography(Point,4326)" json:"-"`
	SOSType        string     `gorm:"size:30;default:'emergency';column:sos_type" json:"sos_type"`
	Description    *string    `gorm:"type:text" json:"description,omitempty"`
	Status         string     `gorm:"size:20;default:'active'" json:"status"`
	AcknowledgedBy *uuid.UUID `gorm:"type:uuid" json:"acknowledged_by,omitempty"`
	AcknowledgedAt *time.Time `json:"acknowledged_at,omitempty"`
	ResolvedAt     *time.Time `json:"resolved_at,omitempty"`
	CreatedAt      time.Time  `gorm:"default:now()" json:"created_at"`

	Driver *Driver `gorm:"foreignKey:DriverID" json:"driver,omitempty"`
}

func (DriverSOSEvent) TableName() string { return "driver_sos_events" }

const (
	SOSTypeEmergency        = "emergency"
	SOSTypeAccident         = "accident"
	SOSTypeHarassment       = "harassment"
	SOSTypeVehicleBreakdown = "vehicle_breakdown"
	SOSTypeOther            = "other"

	SOSStatusActive       = "active"
	SOSStatusAcknowledged = "acknowledged"
	SOSStatusResolved     = "resolved"
	SOSStatusFalseAlarm   = "false_alarm"
)

// ── Customer SOS ────────────────────────────────────────────────────

const (
	CustomerSOSTypeEmergency     = "emergency"
	CustomerSOSTypeHarassment    = "harassment"
	CustomerSOSTypeSafetyConcern = "safety_concern"
	CustomerSOSTypeOther         = "other"
)

type CustomerSOSEvent struct {
	ID             uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID         uuid.UUID  `gorm:"type:uuid;not null;index" json:"user_id"`
	OrderID        *uuid.UUID `gorm:"type:uuid" json:"order_id,omitempty"`
	Latitude       *float64   `gorm:"" json:"latitude,omitempty"`
	Longitude      *float64   `gorm:"" json:"longitude,omitempty"`
	Location       *GeoPoint  `gorm:"type:geography(Point,4326)" json:"-"`
	SOSType        string     `gorm:"size:50;default:'emergency';column:sos_type" json:"sos_type"`
	Description    string     `gorm:"type:text" json:"description,omitempty"`
	Status         string     `gorm:"size:20;default:'active'" json:"status"`
	AcknowledgedBy *uuid.UUID `gorm:"type:uuid" json:"acknowledged_by,omitempty"`
	AcknowledgedAt *time.Time `json:"acknowledged_at,omitempty"`
	ResolvedAt     *time.Time `json:"resolved_at,omitempty"`
	CreatedAt      time.Time  `gorm:"default:now()" json:"created_at"`
	UpdatedAt      time.Time  `gorm:"default:now()" json:"updated_at"`

	User *User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

func (CustomerSOSEvent) TableName() string { return "customer_sos_events" }
