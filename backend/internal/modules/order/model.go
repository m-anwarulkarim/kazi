package order

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
)

const (
	// Order types — must match orders.order_type CHECK constraint
	OrderTypeDelivery  = "delivery"
	OrderTypeFood      = "delivery"
	OrderTypePickup    = "pickup"
	OrderTypeDineIn    = "dine_in"
	OrderTypeScheduled = "scheduled"

	// Order statuses — must match orders.status CHECK constraint
	StatusPending   = "pending"
	StatusConfirmed = "confirmed"
	StatusPreparing = "preparing"
	StatusReady     = "ready"
	StatusPickedUp  = "picked_up"
	StatusOnTheWay  = "on_the_way"
	StatusDelivered = "delivered"
	StatusCancelled = "cancelled"
	StatusRefunded  = "refunded"

	PaymentMethodCOD    = "cod"
	PaymentMethodBKash  = "bkash"
	PaymentMethodNagad  = "nagad"
	PaymentMethodCard   = "card"
	PaymentMethodWallet = "wallet"

	PaymentStatusPending  = "pending"
	PaymentStatusPaid     = "paid"
	PaymentStatusRefunded = "refunded"

	DiscountPercentage = "percentage"
	DiscountFixed      = "fixed"

	TicketStatusOpen       = "open"
	TicketStatusInProgress = "in_progress"
	TicketStatusResolved   = "resolved"
	TicketStatusClosed     = "closed"

	RefundStatusPending  = "pending"
	RefundStatusApproved = "approved"
	RefundStatusRejected = "rejected"

	BannerPositionHero     = "HERO_CAROUSEL"
	BannerPositionMidPage  = "MID_PAGE"
	BannerPositionCategory = "CATEGORY_TOP"
	BannerPositionCheckout = "CHECKOUT"
)

type PromoBanner struct {
	ID         uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Title      string     `gorm:"size:150;not null" json:"title"`
	Subtitle   *string    `gorm:"size:255" json:"subtitle,omitempty"`
	ImageURL   string     `gorm:"size:500;not null" json:"image_url"`
	LinkURL    *string    `gorm:"size:500" json:"link_url,omitempty"`
	CouponCode *string    `gorm:"size:50" json:"coupon_code,omitempty"`
	Position   string     `gorm:"size:30;default:'HERO_CAROUSEL'" json:"position"`
	BgGradient *string    `gorm:"size:255" json:"bg_gradient,omitempty"`
	Priority   int        `gorm:"default:0" json:"priority"`
	IsActive   bool       `gorm:"default:true" json:"is_active"`
	StartsAt   *time.Time `json:"starts_at,omitempty"`
	EndsAt     *time.Time `json:"ends_at,omitempty"`
	ClickCount int64      `gorm:"default:0" json:"click_count"`
	ViewCount  int64      `gorm:"default:0" json:"view_count"`
	CreatedAt  time.Time  `gorm:"default:now()" json:"created_at"`
	UpdatedAt  time.Time  `gorm:"default:now()" json:"updated_at"`
	DeletedAt  *time.Time `gorm:"index" json:"-"`
}

func (PromoBanner) TableName() string { return "promo_banners" }

func ToPaisa(amount float64) int64 {
	return int64(amount * 100)
}

func FromPaisa(paisa int64) float64 {
	return float64(paisa) / 100.0
}

func PaisaPtr(amount float64) *int64 {
	if amount <= 0 {
		return nil
	}
	p := ToPaisa(amount)
	return &p
}

func StrPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func UUIDPtr(id uuid.UUID) *uuid.UUID {
	if id == uuid.Nil {
		return nil
	}
	return &id
}

func DerefStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// SelectedOption stored as JSONB in OrderItem.SelectedOpts
type SelectedOption struct {
	AddonID   uuid.UUID `json:"addon_id"`
	AddonName string    `json:"addon_name"`
	Price     int64     `json:"price"`
}

// Metadata keys for order extras stored in Order.Metadata
type OrderMetadata struct {
	HandoverPIN string `json:"handover_pin,omitempty"`
	DeliveryOTP string `json:"delivery_otp,omitempty"`
	VisitorIP   string `json:"visitor_ip,omitempty"`
	UserAgent   string `json:"user_agent,omitempty"`
	StaffNotes  string `json:"staff_notes,omitempty"`
	CallStatus  string `json:"call_status,omitempty"`
	IsPriority  bool   `json:"is_priority,omitempty"`

	IdempotencyKey string `json:"idempotency_key,omitempty"`
	Fingerprint    string `json:"fingerprint,omitempty"`
}

// RefundClaim is kept as local type for the old refund claim workflow
type RefundClaim struct {
	ID              uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	SupportTicketID uuid.UUID  `gorm:"type:uuid;not null" json:"support_ticket_id"`
	UserID          uuid.UUID  `gorm:"type:uuid;not null;index" json:"user_id"`
	OrderID         uuid.UUID  `gorm:"type:uuid;not null" json:"order_id"`
	RequestedAmount int64      `gorm:"not null" json:"requested_amount"`
	ApprovedAmount  int64      `gorm:"default:0" json:"approved_amount"`
	Status          string     `gorm:"size:30;default:'pending'" json:"status"`
	Reason          *string    `gorm:"type:text" json:"reason,omitempty"`
	ApprovedByID    *uuid.UUID `gorm:"type:uuid" json:"approved_by_id,omitempty"`
	CreditedAt      *time.Time `json:"credited_at,omitempty"`
	CreatedAt       time.Time  `gorm:"default:now()" json:"created_at"`
	UpdatedAt       time.Time  `gorm:"default:now()" json:"updated_at"`
}

func (RefundClaim) TableName() string { return "refund_claims" }

// Wrapper to avoid direct import of models in tests
type CouponInfo struct {
	ID             uuid.UUID
	Code           string
	DiscountType   string
	DiscountValue  int64
	MinOrderAmount *int64
	MaxDiscount    *int64
	MaxUsesTotal   *int
	UsedCount      int
	MaxUsesPerUser int
	StartsAt       time.Time
	ExpiresAt      time.Time
	IsActive       bool
}

func ToOrderResponse(o *models.Order) *OrderResponse {
	var meta OrderMetadata
	if len(o.Metadata) > 0 {
		_ = json.Unmarshal([]byte(o.Metadata), &meta)
	}

	resp := &OrderResponse{
		ID:                 o.ID.String(),
		OrderNumber:        o.OrderNumber,
		CustomerID:         o.UserID.String(),
		RestaurantID:       o.MerchantID.String(),
		Status:             o.Status,
		OrderType:          o.OrderType,
		RequiresRider:      orderFixRequiresRider(o.OrderType),
		ItemsTotal:         FromPaisa(o.Subtotal),
		DeliveryFee:        FromPaisa(o.DeliveryFee),
		PlatformFee:        FromPaisa(o.ServiceFee),
		DiscountAmount:     FromPaisa(o.DiscountAmount),
		TipAmount:          FromPaisa(o.TipAmount),
		GrandTotal:         FromPaisa(o.TotalAmount),
		PaymentMethod:      DerefStr(o.PaymentMethod),
		PaymentStatus:      o.PaymentStatus,
		DeliveryOTP:        meta.DeliveryOTP,
		HandoverPIN:        meta.HandoverPIN,
		DeliveryAddress:    DerefStr(o.DeliveryAddress),
		DeliveryNotes:      DerefStr(o.DeliveryNote),
		DeliveryPhotoURL:   DerefStr(o.DeliveryPhotoURL),
		CancelReason:       DerefStr(o.CancelReason),
		IsPriorityDelivery: meta.IsPriority,
		CreatedAt:          o.CreatedAt.Format(time.RFC3339),
	}

	if o.DeliveryLocation != nil && (o.DeliveryLocation.Lat != 0 || o.DeliveryLocation.Lng != 0) {
		lat := o.DeliveryLocation.Lat
		lng := o.DeliveryLocation.Lng
		resp.DeliveryLat = &lat
		resp.DeliveryLng = &lng
	}
	if o.Merchant != nil {
		resp.MerchantName = o.Merchant.BusinessName
		if o.Merchant.Location.Lat != 0 || o.Merchant.Location.Lng != 0 {
			mlat := o.Merchant.Location.Lat
			mlng := o.Merchant.Location.Lng
			resp.MerchantLat = &mlat
			resp.MerchantLng = &mlng
		}
	}

	if o.DriverID != nil {
		s := o.DriverID.String()
		resp.RiderID = &s
	}
	if o.PromoCode != nil {
		resp.CouponCode = *o.PromoCode
	}
	if o.EstimatedPrepTime != nil {
		resp.PrepTimeMinutes = *o.EstimatedPrepTime
	} else {
		resp.PrepTimeMinutes = 25
	}

	for _, item := range o.Items {
		ir := OrderItemResponse{
			ID:         item.ID.String(),
			ProductID:  item.ProductID.String(),
			ItemName:   item.ProductName,
			Quantity:   item.Quantity,
			UnitPrice:  FromPaisa(item.UnitPrice),
			TotalPrice: FromPaisa(item.TotalPrice),
		}
		if item.SpecialInstructions != nil {
			ir.Notes = *item.SpecialInstructions
		}
		if len(item.SelectedAddons) > 0 {
			var addons []SelectedOption
			if err := json.Unmarshal([]byte(item.SelectedAddons), &addons); err == nil {
				for _, a := range addons {
					ir.Addons = append(ir.Addons, OrderItemAddonResponse{
						ID:        a.AddonID.String(),
						AddonName: a.AddonName,
						Price:     FromPaisa(a.Price),
					})
				}
			}
		}
		resp.Items = append(resp.Items, ir)
	}

	return resp
}

func ToOrderResponseList(orders []models.Order) []OrderResponse {
	result := make([]OrderResponse, 0, len(orders))
	for i := range orders {
		result = append(result, *ToOrderResponse(&orders[i]))
	}
	return result
}

func CouponInfoFromModel(c *models.Coupon) *CouponInfo {
	discountType := ""
	if c.Type != nil {
		discountType = *c.Type
	}
	return &CouponInfo{
		ID:             c.ID,
		Code:           c.Code,
		DiscountType:   discountType,
		DiscountValue:  c.Value,
		MinOrderAmount: c.MinOrderAmount,
		MaxDiscount:    c.MaxDiscount,
		MaxUsesTotal:   c.MaxUsesTotal,
		UsedCount:      c.UsedCount,
		MaxUsesPerUser: c.MaxUsesPerUser,
		StartsAt:       c.StartsAt,
		ExpiresAt:      c.ExpiresAt,
		IsActive:       c.IsActive,
	}
}
