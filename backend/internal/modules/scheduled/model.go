package scheduled

import (
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
)

type ScheduledOrder struct {
	ID              uuid.UUID   `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID          uuid.UUID   `gorm:"type:uuid;not null;index" json:"user_id"`
	MerchantID      uuid.UUID   `gorm:"type:uuid;not null" json:"merchant_id"`
	Items           models.JSON `gorm:"type:jsonb" json:"items"`
	DeliveryAddress string      `gorm:"type:text;not null" json:"delivery_address"`
	DeliveryLat     float64     `gorm:"type:numeric(10,7)" json:"delivery_lat"`
	DeliveryLng     float64     `gorm:"type:numeric(10,7)" json:"delivery_lng"`
	ScheduleTime    string      `gorm:"size:5;not null" json:"schedule_time"`
	Recurrence      string      `gorm:"size:20;default:'once'" json:"recurrence"`
	DaysOfWeek      *string     `gorm:"size:20" json:"days_of_week,omitempty"`
	Status          string      `gorm:"size:20;default:'active'" json:"status"`
	NextRunAt       *time.Time  `json:"next_run_at,omitempty"`
	LastRunAt       *time.Time  `json:"last_run_at,omitempty"`
	PaymentMethod   string      `gorm:"size:20;default:'cod'" json:"payment_method"`
	CreatedAt       time.Time   `gorm:"default:now()" json:"created_at"`
	UpdatedAt       time.Time   `gorm:"default:now()" json:"updated_at"`
}

func (ScheduledOrder) TableName() string { return "scheduled_orders" }
