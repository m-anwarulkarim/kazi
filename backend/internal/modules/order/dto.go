package order

import (
	"time"

	"github.com/google/uuid"
)

type CreateOrderRequest struct {
	MerchantID         uuid.UUID          `json:"merchant_id" validate:"required"`
	OrderType          string             `json:"order_type,omitempty"`
	PaymentMethod      string             `json:"payment_method,omitempty"`
	CouponCode         string             `json:"coupon_code,omitempty"`
	Tip                float64            `json:"tip,omitempty"`
	DeliveryAddress    string             `json:"delivery_address" validate:"required"`
	DeliveryLat        float64            `json:"delivery_lat" validate:"required"`
	DeliveryLng        float64            `json:"delivery_lng" validate:"required"`
	SpecialInstructions string            `json:"special_instructions,omitempty"`
	ScheduledAt        *time.Time         `json:"scheduled_at,omitempty"`
	IsPriority         bool               `json:"is_priority,omitempty"`
	Items              []OrderItemRequest `json:"items" validate:"required,min=1"`
}

type OrderItemRequest struct {
	ProductID  uuid.UUID              `json:"product_id" validate:"required"`
	ItemName   string                 `json:"item_name" validate:"required"`
	Quantity   int                    `json:"quantity" validate:"required,min=1"`
	UnitPrice  float64                `json:"unit_price" validate:"required,min=0"`
	Notes      string                 `json:"notes,omitempty"`
	Addons     []OrderItemAddonRequest `json:"addons,omitempty"`
}

type OrderItemAddonRequest struct {
	AddonID   uuid.UUID `json:"addon_id" validate:"required"`
	AddonName string    `json:"addon_name" validate:"required"`
	Price     float64   `json:"price" validate:"min=0"`
}

type UpdateOrderStatusRequest struct {
	Status string `json:"status" validate:"required"`
	Notes  string `json:"notes,omitempty"`
}

type UpdateStaffNotesRequest struct {
	StaffNotes string `json:"staff_notes,omitempty"`
	CallStatus string `json:"call_status,omitempty"`
}

type CreateReviewRequest struct {
	OrderID     uuid.UUID `json:"order_id" validate:"required"`
	MerchantID  uuid.UUID `json:"merchant_id,omitempty"`
	DriverID    uuid.UUID `json:"driver_id,omitempty"`
	StoreRating int       `json:"store_rating" validate:"required,min=1,max=5"`
	RiderRating int       `json:"rider_rating,omitempty" validate:"omitempty,min=1,max=5"`
	Comment     string    `json:"comment,omitempty"`
}

type ValidateCouponRequest struct {
	Code        string  `json:"code" validate:"required"`
	OrderAmount float64 `json:"order_amount" validate:"required,min=1"`
}

type CreatePromoBannerRequest struct {
	Title      string     `json:"title" validate:"required,min=2,max=150"`
	Subtitle   string     `json:"subtitle,omitempty"`
	ImageURL   string     `json:"image_url" validate:"required"`
	LinkURL    string     `json:"link_url,omitempty"`
	CouponCode string     `json:"coupon_code,omitempty"`
	Position   string     `json:"position,omitempty"`
	BgGradient string     `json:"bg_gradient,omitempty"`
	Priority   int        `json:"priority,omitempty"`
	IsActive   bool       `json:"is_active"`
	StartsAt   *time.Time `json:"starts_at,omitempty"`
	EndsAt     *time.Time `json:"ends_at,omitempty"`
}

type UpdatePromoBannerRequest struct {
	Title      string     `json:"title,omitempty"`
	Subtitle   string     `json:"subtitle,omitempty"`
	ImageURL   string     `json:"image_url,omitempty"`
	LinkURL    string     `json:"link_url,omitempty"`
	CouponCode string     `json:"coupon_code,omitempty"`
	Position   string     `json:"position,omitempty"`
	BgGradient string     `json:"bg_gradient,omitempty"`
	Priority   *int       `json:"priority,omitempty"`
	IsActive   *bool      `json:"is_active,omitempty"`
	StartsAt   *time.Time `json:"starts_at,omitempty"`
	EndsAt     *time.Time `json:"ends_at,omitempty"`
}

type CreateSupportTicketRequest struct {
	OrderID     *uuid.UUID `json:"order_id,omitempty"`
	Category    string     `json:"category" validate:"required"`
	Subject     string     `json:"subject" validate:"required,min=5,max=200"`
	Description string     `json:"description" validate:"required,min=10"`
	PhotoURLs   []string   `json:"photo_urls,omitempty"`
}

type UpdateSupportTicketRequest struct {
	Status     string     `json:"status,omitempty"`
	AssignedTo *uuid.UUID `json:"assigned_to,omitempty"`
	Priority   string     `json:"priority,omitempty"`
}

type CreateRefundClaimRequest struct {
	SupportTicketID uuid.UUID `json:"support_ticket_id" validate:"required"`
	OrderID         uuid.UUID `json:"order_id" validate:"required"`
	RequestedAmount float64   `json:"requested_amount" validate:"required,min=1"`
	Reason          string    `json:"reason,omitempty"`
}

type UpdateRefundClaimRequest struct {
	Status         string  `json:"status" validate:"required"`
	ApprovedAmount float64 `json:"approved_amount,omitempty"`
}
