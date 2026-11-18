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

type CancelOrderRequest struct {
	Reason string `json:"reason,omitempty"`
}

type AddTipRequest struct {
	Tip float64 `json:"tip" validate:"required,min=1,max=5000"`
}

type DeliveryPhotoRequest struct {
	PhotoURL string `json:"photo_url" validate:"required"`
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

type OrderResponse struct {
	ID                 string              `json:"id"`
	OrderNumber        string              `json:"order_number"`
	CustomerID         string              `json:"customer_id"`
	RestaurantID       string              `json:"restaurant_id"`
	RiderID            *string             `json:"rider_id,omitempty"`
	Status             string              `json:"status"`
	OrderType          string              `json:"order_type"`
	ItemsTotal         float64             `json:"items_total"`
	DeliveryFee        float64             `json:"delivery_fee"`
	PlatformFee        float64             `json:"platform_fee"`
	DiscountAmount     float64             `json:"discount_amount"`
	TipAmount          float64             `json:"tip_amount"`
	GrandTotal         float64             `json:"grand_total"`
	PaymentMethod      string              `json:"payment_method"`
	PaymentStatus      string              `json:"payment_status"`
	DeliveryOTP        string              `json:"delivery_otp"`
	HandoverPIN        string              `json:"handover_pin"`
	DeliveryAddress    string              `json:"delivery_address"`
	DeliveryLat        *float64            `json:"delivery_lat,omitempty"`
	DeliveryLng        *float64            `json:"delivery_lng,omitempty"`
	DeliveryNotes      string              `json:"delivery_notes"`
	DeliveryPhotoURL   string              `json:"delivery_photo_url,omitempty"`
	CancelReason       string              `json:"cancel_reason,omitempty"`
	MerchantName       string              `json:"merchant_name,omitempty"`
	MerchantLat        *float64            `json:"merchant_lat,omitempty"`
	MerchantLng        *float64            `json:"merchant_lng,omitempty"`
	PrepTimeMinutes    int                 `json:"prep_time_minutes"`
	IsPriorityDelivery bool                `json:"is_priority_delivery"`
	CouponCode         string              `json:"coupon_code,omitempty"`
	TransactionID      string              `json:"transaction_id,omitempty"`
	CreatedAt          string              `json:"created_at"`
	Items              []OrderItemResponse `json:"items"`
	StatusLogs         []StatusLogResponse `json:"status_logs,omitempty"`
}

type OrderItemResponse struct {
	ID         string                   `json:"id"`
	ProductID  string                   `json:"product_id,omitempty"`
	ItemName   string                   `json:"item_name"`
	Quantity   int                      `json:"quantity"`
	UnitPrice  float64                  `json:"unit_price"`
	TotalPrice float64                  `json:"total_price"`
	Notes      string                   `json:"notes,omitempty"`
	Addons     []OrderItemAddonResponse `json:"addons,omitempty"`
}

type OrderItemAddonResponse struct {
	ID        string  `json:"id"`
	AddonName string  `json:"addon_name"`
	Price     float64 `json:"price"`
}

type StatusLogResponse struct {
	ID        string `json:"id"`
	NewStatus string `json:"new_status"`
	Notes     string `json:"notes"`
	CreatedAt string `json:"created_at"`
}
