package admin

import (
	"time"

	"github.com/google/uuid"
)

// BlockedIP is admin-local since it has no models/ equivalent yet.
type BlockedIP struct {
	ID          uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	IPAddress   string     `gorm:"size:50;uniqueIndex;not null" json:"ip_address"`
	PhoneNumber string     `gorm:"size:20" json:"phone_number"`
	BlockType   string     `gorm:"size:30;default:'Permanent'" json:"block_type"`
	Reason      string     `gorm:"type:text;not null" json:"reason"`
	BlockedByID *uuid.UUID `gorm:"type:uuid" json:"blocked_by_id,omitempty"`
	CreatedAt   time.Time  `gorm:"default:now()" json:"created_at"`
	UpdatedAt   time.Time  `gorm:"default:now()" json:"updated_at"`
}

func (BlockedIP) TableName() string { return "blocked_ips" }

// SystemSetting is admin-local key-value config.
type SystemSetting struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Key         string    `gorm:"size:100;uniqueIndex;not null" json:"key"`
	Value       string    `gorm:"type:text;not null" json:"value"`
	Description string    `gorm:"size:255" json:"description"`
	CreatedAt   time.Time `gorm:"default:now()" json:"created_at"`
	UpdatedAt   time.Time `gorm:"default:now()" json:"updated_at"`
}

func (SystemSetting) TableName() string { return "system_settings" }

// CourierConsignment is admin-local for 3PL courier tracking.
type CourierConsignment struct {
	ID            uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	OrderID       uuid.UUID  `gorm:"type:uuid;not null;index" json:"order_id"`
	CourierName   string     `gorm:"size:50;not null" json:"courier_name"`
	ConsignmentID string    `gorm:"size:100;uniqueIndex" json:"consignment_id"`
	TrackingCode  string     `gorm:"size:100" json:"tracking_code"`
	CourierStatus string     `gorm:"size:30;default:'placed'" json:"courier_status"`
	CODAmount     int64      `gorm:"default:0" json:"cod_amount"`
	CourierCharge int64      `gorm:"default:0" json:"courier_charge"`
	RawResponse   string     `gorm:"type:text" json:"raw_response"`
	CreatedAt     time.Time  `gorm:"default:now()" json:"created_at"`
	UpdatedAt     time.Time  `gorm:"default:now()" json:"updated_at"`
}

func (CourierConsignment) TableName() string { return "courier_consignments" }
