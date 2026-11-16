package models

import (
	"time"

	"github.com/google/uuid"
)

type Order struct {
	ID          uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	CreatedAt   time.Time  `gorm:"primaryKey;default:now()" json:"created_at"`
	OrderNumber string     `gorm:"size:20;uniqueIndex;not null" json:"order_number"`
	UserID      uuid.UUID  `gorm:"type:uuid;not null;index" json:"user_id"`
	MerchantID  uuid.UUID  `gorm:"type:uuid;not null;index" json:"merchant_id"`
	DriverID    *uuid.UUID `gorm:"type:uuid;index" json:"driver_id,omitempty"`
	AddressID   *uuid.UUID `gorm:"type:uuid" json:"address_id,omitempty"`

	Status        string  `gorm:"size:30;default:'pending'" json:"status"`
	OrderType     string  `gorm:"size:20;default:'delivery'" json:"order_type"`
	PaymentStatus string  `gorm:"size:20;default:'pending'" json:"payment_status"`
	PaymentMethod *string `gorm:"size:20" json:"payment_method,omitempty"`

	DeliveryLocation *GeoPoint `gorm:"type:geography(Point,4326)" json:"delivery_location,omitempty"`
	DeliveryAddress  *string   `gorm:"type:text" json:"delivery_address,omitempty"`
	DeliveryNote     *string   `gorm:"type:text" json:"delivery_note,omitempty"`
	DeliveryPhotoURL *string   `gorm:"size:500;column:delivery_photo_url" json:"delivery_photo_url,omitempty"`

	Subtotal       int64 `gorm:"not null" json:"subtotal"`
	DeliveryFee    int64 `gorm:"default:0" json:"delivery_fee"`
	ServiceFee     int64 `gorm:"default:0" json:"service_fee"`
	TaxAmount      int64 `gorm:"default:0" json:"tax_amount"`
	DiscountAmount int64 `gorm:"default:0" json:"discount_amount"`
	TipAmount      int64 `gorm:"default:0" json:"tip_amount"`
	TotalAmount    int64 `gorm:"not null" json:"total_amount"`

	CouponID  *uuid.UUID `gorm:"type:uuid" json:"coupon_id,omitempty"`
	PromoCode *string    `gorm:"size:50" json:"promo_code,omitempty"`

	EstimatedPrepTime     *int `json:"estimated_prep_time,omitempty"`
	EstimatedDeliveryTime *int `json:"estimated_delivery_time,omitempty"`
	ActualDeliveryTime    *int `json:"actual_delivery_time,omitempty"`

	ScheduledAt  *time.Time `json:"scheduled_at,omitempty"`
	ConfirmedAt  *time.Time `json:"confirmed_at,omitempty"`
	PreparingAt  *time.Time `json:"preparing_at,omitempty"`
	ReadyAt      *time.Time `json:"ready_at,omitempty"`
	PickedUpAt   *time.Time `json:"picked_up_at,omitempty"`
	DeliveredAt  *time.Time `json:"delivered_at,omitempty"`
	CancelledAt  *time.Time `json:"cancelled_at,omitempty"`
	CancelReason *string    `gorm:"type:text" json:"cancel_reason,omitempty"`
	CancelledBy  *string    `gorm:"size:20" json:"cancelled_by,omitempty"`

	RatingCustomer *float64 `gorm:"type:numeric(2,1)" json:"rating_customer,omitempty"`
	RatingDriver   *float64 `gorm:"type:numeric(2,1)" json:"rating_driver,omitempty"`
	RatingMerchant *float64 `gorm:"type:numeric(2,1)" json:"rating_merchant,omitempty"`

	Metadata  JSON      `gorm:"type:jsonb" json:"metadata,omitempty"`
	UpdatedAt time.Time `gorm:"default:now()" json:"updated_at"`

	User     *User       `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Merchant *Merchant   `gorm:"foreignKey:MerchantID" json:"merchant,omitempty"`
	Items    []OrderItem `gorm:"foreignKey:OrderID" json:"items,omitempty"`
}

func (Order) TableName() string { return "orders" }

type OrderItem struct {
	ID                  uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	OrderID             uuid.UUID `gorm:"type:uuid;not null;index" json:"order_id"`
	ProductID           uuid.UUID `gorm:"type:uuid;not null" json:"product_id"`
	ProductName         string    `gorm:"size:200;not null" json:"product_name"`
	Quantity            int       `gorm:"not null;default:1" json:"quantity"`
	UnitPrice           int64     `gorm:"not null" json:"unit_price"`
	TotalPrice          int64     `gorm:"not null" json:"total_price"`
	SpecialInstructions *string   `gorm:"type:text" json:"special_instructions,omitempty"`
	SelectedVariants    JSON      `gorm:"type:jsonb" json:"selected_variants,omitempty"`
	SelectedAddons      JSON      `gorm:"type:jsonb" json:"selected_addons,omitempty"`
	Status              string    `gorm:"size:20;default:'pending'" json:"status"`
	SubstitutionNote    *string   `gorm:"type:text" json:"substitution_note,omitempty"`
	CreatedAt           time.Time `gorm:"default:now()" json:"created_at"`
}

func (OrderItem) TableName() string { return "order_items" }

type OrderStatusHistory struct {
	ID            uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	OrderID       uuid.UUID  `gorm:"type:uuid;not null;index" json:"order_id"`
	Status        string     `gorm:"size:30;not null" json:"status"`
	ChangedBy     *uuid.UUID `gorm:"type:uuid" json:"changed_by,omitempty"`
	ChangedByRole *string    `gorm:"size:20" json:"changed_by_role,omitempty"`
	Note          *string    `gorm:"type:text" json:"note,omitempty"`
	CreatedAt     time.Time  `gorm:"default:now()" json:"created_at"`
}

func (OrderStatusHistory) TableName() string { return "order_status_history" }

type OrderTracking struct {
	ID         uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	RecordedAt time.Time  `gorm:"primaryKey;default:now()" json:"recorded_at"`
	OrderID    uuid.UUID  `gorm:"type:uuid;not null;index" json:"order_id"`
	DriverID   *uuid.UUID `gorm:"type:uuid" json:"driver_id,omitempty"`
	Location   GeoPoint   `gorm:"type:geography(Point,4326);not null" json:"location"`
	SpeedKmh   *float64   `gorm:"type:numeric(5,1)" json:"speed_kmh,omitempty"`
	Heading    *float64   `gorm:"type:numeric(5,1)" json:"heading,omitempty"`
}

func (OrderTracking) TableName() string { return "order_tracking" }
