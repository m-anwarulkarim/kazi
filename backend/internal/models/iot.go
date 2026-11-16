package models

import (
	"time"

	"github.com/google/uuid"
)

type IoTDeviceEvent struct {
	ID          uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID      uuid.UUID  `gorm:"type:uuid;not null;index" json:"user_id"`
	DeviceType  string     `gorm:"size:30;not null" json:"device_type"`
	DeviceID    string     `gorm:"size:100;not null;index" json:"device_id"`
	EventType   string     `gorm:"size:30;not null" json:"event_type"`
	Payload     JSON       `gorm:"type:jsonb;default:'{}'" json:"payload"`
	ActionTaken *string    `gorm:"size:30" json:"action_taken,omitempty"`
	OrderID     *uuid.UUID `gorm:"type:uuid" json:"order_id,omitempty"`
	CreatedAt   time.Time  `gorm:"default:now()" json:"created_at"`

	User *User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

func (IoTDeviceEvent) TableName() string { return "iot_device_events" }

const (
	IoTDeviceSmartFridge  = "smart_fridge"
	IoTDevicePantrySensor = "pantry_sensor"
	IoTDeviceSmartHome    = "smart_home"
	IoTDeviceVehicle      = "vehicle"
	IoTDeviceSmartLocker  = "smart_locker"

	IoTEventLowStock     = "low_stock"
	IoTEventItemRemoved  = "item_removed"
	IoTEventReorder      = "reorder"
	IoTEventVoiceCommand = "voice_command"
	IoTEventDoorOpen     = "door_open"
)
