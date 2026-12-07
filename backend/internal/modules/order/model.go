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
	StatusPending     = "pending"
	StatusNegotiating = "negotiating"
	StatusConfirmed   = "confirmed"
	StatusPreparing   = "preparing"
	StatusReady       = "ready"
	StatusPickedUp    = "picked_up"
	StatusOnTheWay    = "on_the_way"
	StatusDelivered   = "delivered"
	StatusCancelled   = "cancelled"
	StatusRefunded    = "refunded"

	SubstitutionPendingCustomer   = "pending_customer"
	SubstitutionAccepted          = "accepted"
	SubstitutionCustomerCountered = "customer_countered"
	SubstitutionRejected          = "rejected"
	SubstitutionExpired           = "expired"

	// Dropoff modes — how the customer wants to receive the order
	DropoffMeetAtDoor  = "meet_at_door"
	DropoffMeetOutside = "meet_outside"
	DropoffLeaveAtDoor = "leave_at_door"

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
)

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
	HandoverPIN           string `json:"handover_pin,omitempty"`
	DeliveryOTP           string `json:"delivery_otp,omitempty"`
	VisitorIP             string `json:"visitor_ip,omitempty"`
	UserAgent             string `json:"user_agent,omitempty"`
	StaffNotes            string `json:"staff_notes,omitempty"`
	CallStatus            string `json:"call_status,omitempty"`
	IsPriority            bool   `json:"is_priority,omitempty"`
	ArrivedAtRestaurantAt string `json:"arrived_at_restaurant_at,omitempty"`

	PrescriptionDigital string `json:"prescription_digital,omitempty"`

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

// deliveryOTPVisibleStatuses are the statuses at which the customer-facing
// delivery OTP/QR code may be revealed — once a rider has actually picked up
// the order and is heading to the customer. Exposing it earlier would let
// anyone with the order link read the handover code before a rider exists.
var deliveryOTPVisibleStatuses = map[string]bool{
	StatusPickedUp:  true,
	StatusOnTheWay:  true,
	StatusDelivered: true,
}

func ToOrderResponse(o *models.Order) *OrderResponse {
	var meta OrderMetadata
	if len(o.Metadata) > 0 {
		_ = json.Unmarshal([]byte(o.Metadata), &meta)
	}

	deliveryOTP := ""
	if deliveryOTPVisibleStatuses[o.Status] {
		deliveryOTP = meta.DeliveryOTP
	}

	resp := &OrderResponse{
		ID:                 o.ID.String(),
		OrderNumber:        o.OrderNumber,
		InvoiceNumber:      "INV-KZ-" + o.OrderNumber,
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
		DeliveryOTP:        deliveryOTP,
		HandoverPIN:        meta.HandoverPIN,
		DeliveryAddress:    DerefStr(o.DeliveryAddress),
		DeliveryNotes:      DerefStr(o.DeliveryNote),
		DeliveryPhotoURL:   DerefStr(o.DeliveryPhotoURL),
		CancelReason:       DerefStr(o.CancelReason),
		TableNumber:        DerefStr(o.TableNumber),
		CurbsideVehicle:    DerefStr(o.CurbsideVehicle),
		DropoffMode:        o.DropoffMode,
		IsPriorityDelivery: meta.IsPriority,
		HasPrescription:    o.PrescriptionURL != nil && *o.PrescriptionURL != "",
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
	if meta.ArrivedAtRestaurantAt != "" {
		s := meta.ArrivedAtRestaurantAt
		resp.ArrivedAtRestaurantAt = &s
	}
	if o.EstimatedDeliveryTime != nil && *o.EstimatedDeliveryTime > 0 {
		minEta := *o.EstimatedDeliveryTime - 2
		if minEta < 2 {
			minEta = 2
		}
		maxEta := *o.EstimatedDeliveryTime + 5
		resp.EstimatedDeliveryMin = &minEta
		resp.EstimatedDeliveryMax = &maxEta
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
		if item.ShortName != nil {
			ir.ShortName = *item.ShortName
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

	for _, sub := range o.Substitutions {
		sr := OrderSubstitutionResponse{
			ID:                     sub.ID.String(),
			OrderID:                sub.OrderID.String(),
			OriginalItemID:         sub.OriginalItemID.String(),
			ProposedProductID:      sub.ProposedProductID.String(),
			ProposedProductName:    sub.ProposedProductName,
			OriginalPrice:          FromPaisa(sub.OriginalPrice),
			RegularSubstitutePrice: FromPaisa(sub.RegularSubstitutePrice),
			OfferPrice:             FromPaisa(sub.OfferPrice),
			DiscountAmount:         FromPaisa(sub.DiscountAmount),
			Status:                 sub.Status,
			ExpiresAt:              sub.ExpiresAt.Format(time.RFC3339),
			CreatedAt:              sub.CreatedAt.Format(time.RFC3339),
		}
		if sub.MerchantNote != nil {
			sr.MerchantNote = *sub.MerchantNote
		}
		if sub.CustomerNote != nil {
			sr.CustomerNote = *sub.CustomerNote
		}
		if sub.CustomerSelectedProductID != nil {
			s := sub.CustomerSelectedProductID.String()
			sr.CustomerSelectedProductID = &s
			if sub.CustomerSelectedProduct != nil {
				sr.CustomerSelectedName = sub.CustomerSelectedProduct.Name
			}
		}
		resp.Substitutions = append(resp.Substitutions, sr)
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
