package order

import "time"

type CreateOrderRequest struct {
	RestaurantID       *uint              `json:"restaurant_id,omitempty"`
	ZoneID             uint               `json:"zone_id" validate:"required"`
	OrderType          OrderType          `json:"order_type,omitempty"`
	PaymentMethod      PaymentMethod      `json:"payment_method,omitempty"`
	CouponCode         string             `json:"coupon_code,omitempty"`
	RiderTip           float64            `json:"rider_tip,omitempty"`
	DeliveryAddress    string             `json:"delivery_address" validate:"required"`
	DeliveryLat        float64            `json:"delivery_lat" validate:"required"`
	DeliveryLng        float64            `json:"delivery_lng" validate:"required"`
	DeliveryNotes      string             `json:"delivery_notes,omitempty"`
	ScheduledAt        *time.Time         `json:"scheduled_at,omitempty"`
	IsPriorityDelivery bool               `json:"is_priority_delivery,omitempty"`
	Items              []OrderItemRequest `json:"items" validate:"required,min=1"`
}

type OrderItemRequest struct {
	MenuItemID uint                    `json:"menu_item_id" validate:"required"`
	ItemName   string                  `json:"item_name" validate:"required"`
	Quantity   int                     `json:"quantity" validate:"required,min=1"`
	UnitPrice  float64                 `json:"unit_price" validate:"required,min=0"`
	Notes      string                  `json:"notes,omitempty"`
	Addons     []OrderItemAddonRequest `json:"addons,omitempty"`
}

type OrderItemAddonRequest struct {
	AddonOptionID uint    `json:"addon_option_id" validate:"required"`
	AddonName     string  `json:"addon_name" validate:"required"`
	Price         float64 `json:"price" validate:"min=0"`
}

type UpdateOrderStatusRequest struct {
	Status OrderStatus `json:"status" validate:"required"`
	Notes  string      `json:"notes,omitempty"`
}

type UpdateStaffNotesRequest struct {
	StaffNotes string `json:"staff_notes,omitempty"`
	CallStatus string `json:"call_status,omitempty"` // PENDING, CONFIRMED, NO_RESPONSE, CANCELLED
}

type CreateReviewRequest struct {
	OrderID     uint   `json:"order_id" validate:"required"`
	StoreRating int    `json:"store_rating" validate:"required,min=1,max=5"`
	RiderRating int    `json:"rider_rating" validate:"required,min=1,max=5"`
	Comment     string `json:"comment,omitempty"`
}

type ValidateCouponRequest struct {
	Code        string  `json:"code" validate:"required"`
	OrderAmount float64 `json:"order_amount" validate:"required,min=1"`
}

// ========================================================================
// Promo Banner DTOs
// ========================================================================

type CreatePromoBannerRequest struct {
	Title      string         `json:"title" validate:"required,min=2,max=150"`
	Subtitle   string         `json:"subtitle,omitempty"`
	ImageURL   string         `json:"image_url" validate:"required"`
	LinkURL    string         `json:"link_url,omitempty"`
	CouponCode string         `json:"coupon_code,omitempty"`
	Position   BannerPosition `json:"position,omitempty"`
	BgGradient string         `json:"bg_gradient,omitempty"`
	Priority   int            `json:"priority,omitempty"`
	IsActive   bool           `json:"is_active"`
	StartsAt   *time.Time     `json:"starts_at,omitempty"`
	EndsAt     *time.Time     `json:"ends_at,omitempty"`
}

type UpdatePromoBannerRequest struct {
	Title      string         `json:"title,omitempty"`
	Subtitle   string         `json:"subtitle,omitempty"`
	ImageURL   string         `json:"image_url,omitempty"`
	LinkURL    string         `json:"link_url,omitempty"`
	CouponCode string         `json:"coupon_code,omitempty"`
	Position   BannerPosition `json:"position,omitempty"`
	BgGradient string         `json:"bg_gradient,omitempty"`
	Priority   *int           `json:"priority,omitempty"`
	IsActive   *bool          `json:"is_active,omitempty"`
	StartsAt   *time.Time     `json:"starts_at,omitempty"`
	EndsAt     *time.Time     `json:"ends_at,omitempty"`
}

// ========================================================================
// Promo Campaign DTOs
// ========================================================================

type CreatePromoCampaignRequest struct {
	Name                 string       `json:"name" validate:"required,min=2,max=150"`
	Description          string       `json:"description,omitempty"`
	CampaignType         CampaignType `json:"campaign_type" validate:"required"`
	DiscountType         DiscountType `json:"discount_type,omitempty"`
	DiscountValue        float64      `json:"discount_value" validate:"required,min=0"`
	MaxDiscount          float64      `json:"max_discount,omitempty"`
	MinOrderAmount       float64      `json:"min_order_amount,omitempty"`
	ApplicableStoreTypes string       `json:"applicable_store_types,omitempty"`
	BannerURL            string       `json:"banner_url,omitempty"`
	IsActive             bool         `json:"is_active"`
	StartsAt             time.Time    `json:"starts_at" validate:"required"`
	EndsAt               time.Time    `json:"ends_at" validate:"required"`
	MaxRedemptions       int          `json:"max_redemptions,omitempty"`
}

// ========================================================================
// Support Ticket DTOs
// ========================================================================

type CreateSupportTicketRequest struct {
	OrderID     *uint          `json:"order_id,omitempty"`
	Category    TicketCategory `json:"category" validate:"required"`
	Subject     string         `json:"subject" validate:"required,min=5,max=200"`
	Description string         `json:"description" validate:"required,min=10"`
	PhotoURL1   string         `json:"photo_url_1,omitempty"`
	PhotoURL2   string         `json:"photo_url_2,omitempty"`
}

type UpdateSupportTicketRequest struct {
	Status       TicketStatus `json:"status,omitempty"`
	AssignedToID *uint        `json:"assigned_to_id,omitempty"`
	AdminNotes   string       `json:"admin_notes,omitempty"`
}

// ========================================================================
// Refund Claim DTOs
// ========================================================================

type CreateRefundClaimRequest struct {
	SupportTicketID uint    `json:"support_ticket_id" validate:"required"`
	OrderID         uint    `json:"order_id" validate:"required"`
	RequestedAmount float64 `json:"requested_amount" validate:"required,min=1"`
	Reason          string  `json:"reason,omitempty"`
}

type UpdateRefundClaimRequest struct {
	Status         RefundStatus `json:"status" validate:"required"`
	ApprovedAmount float64      `json:"approved_amount,omitempty"`
}
