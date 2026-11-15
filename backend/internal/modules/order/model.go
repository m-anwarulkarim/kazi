package order

import (
	"time"

	"gorm.io/gorm"
)

type OrderType string

const (
	OrderTypeFood      OrderType = "FOOD"
	OrderTypeGrocery   OrderType = "GROCERY"
	OrderTypeParcelP2P OrderType = "PARCEL_P2P"
	OrderTypeCourier   OrderType = "COURIER_3PL"
)

type OrderStatus string

const (
	StatusPlaced         OrderStatus = "PLACED"
	StatusAcceptedByRest OrderStatus = "ACCEPTED_BY_RESTAURANT"
	StatusPreparing      OrderStatus = "PREPARING"
	StatusReadyForPickup OrderStatus = "READY_FOR_PICKUP"
	StatusRiderAssigned  OrderStatus = "RIDER_ASSIGNED"
	StatusPickedUp       OrderStatus = "PICKED_UP"
	StatusDelivered      OrderStatus = "DELIVERED"
	StatusCancelled      OrderStatus = "CANCELLED"
	StatusRefunded       OrderStatus = "REFUNDED"
)

type PaymentMethod string

const (
	PaymentMethodCOD    PaymentMethod = "CASH_ON_DELIVERY"
	PaymentMethodBKash  PaymentMethod = "BKASH"
	PaymentMethodNagad  PaymentMethod = "NAGAD"
	PaymentMethodCard   PaymentMethod = "CARD"
	PaymentMethodWallet PaymentMethod = "WALLET"
)

type PaymentStatus string

const (
	PaymentStatusUnpaid   PaymentStatus = "UNPAID"
	PaymentStatusPaid     PaymentStatus = "PAID"
	PaymentStatusRefunded PaymentStatus = "REFUNDED"
)

type DiscountType string

const (
	DiscountPercentage DiscountType = "PERCENTAGE"
	DiscountFixed      DiscountType = "FIXED"
)

// Coupon represents promotional codes like KAZI50, WELCOME, FREESHIP
type Coupon struct {
	ID                uint           `gorm:"primaryKey" json:"id"`
	Code              string         `gorm:"size:50;uniqueIndex;not null" json:"code"`
	Title             string         `gorm:"size:100;not null" json:"title"`
	DiscountType      DiscountType   `gorm:"type:varchar(20);default:'FIXED'" json:"discount_type"`
	DiscountValue     float64        `gorm:"type:decimal(10,2);not null" json:"discount_value"`
	MinOrderAmount    float64        `gorm:"type:decimal(10,2);default:0.00" json:"min_order_amount"`
	MaxDiscountAmount float64        `gorm:"type:decimal(10,2);default:0.00" json:"max_discount_amount"`
	UsageLimit        int            `gorm:"default:1000" json:"usage_limit"`
	PerUserLimit      int            `gorm:"default:1" json:"per_user_limit"`
	UsedCount         int            `gorm:"default:0" json:"used_count"`
	ValidFrom         time.Time      `json:"valid_from"`
	ValidUntil        time.Time      `gorm:"index" json:"valid_until"`
	IsActive          bool           `gorm:"default:true;index" json:"is_active"`
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
	DeletedAt         gorm.DeletedAt `gorm:"index" json:"-"`
}

// Order represents the central order record for food, grocery, or parcel delivery
type Order struct {
	ID                 uint          `gorm:"primaryKey" json:"id"`
	OrderNumber        string        `gorm:"size:50;uniqueIndex;not null" json:"order_number"` // e.g. ORD-202611-1024
	CustomerID         uint          `gorm:"index;not null" json:"customer_id"`
	RestaurantID       *uint         `gorm:"index" json:"restaurant_id,omitempty"` // Nullable for P2P parcels
	RiderID            *uint         `gorm:"index" json:"rider_id,omitempty"`
	ZoneID             uint          `gorm:"index;not null" json:"zone_id"`
	OrderType          OrderType     `gorm:"type:varchar(20);default:'FOOD';index" json:"order_type"`
	Status             OrderStatus   `gorm:"type:varchar(30);default:'PLACED';index;not null" json:"status"`

	// Pricing Breakdown
	ItemsTotal         float64       `gorm:"type:decimal(10,2);not null" json:"items_total"`
	DeliveryFee        float64       `gorm:"type:decimal(10,2);default:0.00" json:"delivery_fee"`
	PlatformFee        float64       `gorm:"type:decimal(10,2);default:5.00" json:"platform_fee"`
	CouponCode         string        `gorm:"size:50;index" json:"coupon_code,omitempty"`
	DiscountAmount     float64       `gorm:"type:decimal(10,2);default:0.00" json:"discount_amount"`
	RiderTip           float64       `gorm:"type:decimal(10,2);default:0.00" json:"rider_tip"`
	GrandTotal         float64       `gorm:"type:decimal(10,2);not null" json:"grand_total"`

	// Payment Details
	PaymentMethod      PaymentMethod `gorm:"type:varchar(20);default:'CASH_ON_DELIVERY';index" json:"payment_method"`
	PaymentStatus      PaymentStatus `gorm:"type:varchar(20);default:'UNPAID';index" json:"payment_status"`
	TransactionID      string        `gorm:"size:100;index" json:"transaction_id,omitempty"`

	// Security Verification Codes
	HandoverPIN        string        `gorm:"size:4;not null" json:"handover_pin"` // Kitchen to rider handover verification
	DeliveryOTP        string        `gorm:"size:4;not null" json:"delivery_otp"` // Rider to customer handover verification

	// Delivery Instructions & Timing
	DeliveryAddress    string        `gorm:"type:text;not null" json:"delivery_address"`
	DeliveryLat        float64       `gorm:"type:decimal(10,8);not null" json:"delivery_lat"`
	DeliveryLng        float64       `gorm:"type:decimal(11,8);not null" json:"delivery_lng"`
	DeliveryNotes      string        `gorm:"size:255" json:"delivery_notes,omitempty"`
	StaffNotes         string        `gorm:"type:text" json:"staff_notes,omitempty"` // Internal call center & staff verification notes
	CallStatus         string        `gorm:"size:30;default:'PENDING';index" json:"call_status"` // PENDING, CONFIRMED, NO_RESPONSE, CANCELLED
	VisitorIP          string        `gorm:"size:45" json:"visitor_ip,omitempty"` // Anti-fraud telemetry
	UserAgent          string        `gorm:"size:255" json:"user_agent,omitempty"`
	ScheduledAt        *time.Time    `gorm:"index" json:"scheduled_at,omitempty"`
	EstimatedDeliveryAt *time.Time   `json:"estimated_delivery_at,omitempty"`
	PrepTimeMinutes    int           `gorm:"default:25" json:"prep_time_minutes"`
	IsPriorityDelivery bool          `gorm:"default:false" json:"is_priority_delivery"`

	CreatedAt          time.Time      `gorm:"index" json:"created_at"`
	UpdatedAt          time.Time      `json:"updated_at"`
	DeletedAt          gorm.DeletedAt `gorm:"index" json:"-"`

	// Relationships with cascade
	Items      []OrderItem      `gorm:"foreignKey:OrderID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"items,omitempty"`
	StatusLogs []OrderStatusLog `gorm:"foreignKey:OrderID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"status_logs,omitempty"`
	Review     *Review          `gorm:"foreignKey:OrderID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"review,omitempty"`
}

// OrderItem represents individual food or grocery items inside an order
type OrderItem struct {
	ID         uint             `gorm:"primaryKey" json:"id"`
	OrderID    uint             `gorm:"index;not null" json:"order_id"`
	MenuItemID uint             `gorm:"index;not null" json:"menu_item_id"`
	ItemName   string           `gorm:"size:150;not null" json:"item_name"`
	Quantity   int              `gorm:"not null" json:"quantity"`
	UnitPrice  float64          `gorm:"type:decimal(10,2);not null" json:"unit_price"`
	TotalPrice float64          `gorm:"type:decimal(10,2);not null" json:"total_price"`
	Notes      string           `gorm:"size:255" json:"notes,omitempty"` // e.g. "Less spicy"
	CreatedAt  time.Time        `json:"created_at"`

	// Relationships with cascade
	Addons []OrderItemAddon `gorm:"foreignKey:OrderItemID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"addons,omitempty"`
}

// OrderItemAddon stores selected modifiers for that item
type OrderItemAddon struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	OrderItemID   uint      `gorm:"index;not null" json:"order_item_id"`
	AddonOptionID uint      `gorm:"not null" json:"addon_option_id"`
	AddonName     string    `gorm:"size:100;not null" json:"addon_name"`
	Price         float64   `gorm:"type:decimal(10,2);not null" json:"price"`
	CreatedAt     time.Time `json:"created_at"`
}

// OrderStatusLog maintains an immutable timeline audit of order state transitions
type OrderStatusLog struct {
	ID             uint        `gorm:"primaryKey" json:"id"`
	OrderID        uint        `gorm:"index;not null" json:"order_id"`
	PreviousStatus OrderStatus `gorm:"size:30" json:"previous_status"`
	NewStatus      OrderStatus `gorm:"size:30;not null" json:"new_status"`
	ChangedByID    *uint       `json:"changed_by_id,omitempty"`
	Notes          string      `gorm:"size:255" json:"notes,omitempty"`
	CreatedAt      time.Time   `gorm:"index" json:"created_at"`
}

// Review represents customer ratings and feedback for both merchant and rider
type Review struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	OrderID      uint      `gorm:"uniqueIndex;not null" json:"order_id"`
	CustomerID   uint      `gorm:"index;not null" json:"customer_id"`
	RestaurantID *uint     `gorm:"index" json:"restaurant_id,omitempty"`
	RiderID      *uint     `gorm:"index" json:"rider_id,omitempty"`
	StoreRating  int       `gorm:"default:5" json:"store_rating"` // 1 to 5
	RiderRating  int       `gorm:"default:5" json:"rider_rating"` // 1 to 5
	Comment      string    `gorm:"type:text" json:"comment,omitempty"`
	PhotoURL     string    `gorm:"size:255" json:"photo_url,omitempty"`
	IsPublic     bool      `gorm:"default:true" json:"is_public"`
	AdminReply   string    `gorm:"type:text" json:"admin_reply,omitempty"`
	CreatedAt    time.Time `gorm:"index" json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// ========================================================================
// Promotion Engine (Rappi-style banner campaigns, flash sales, featured)
// ========================================================================

type BannerPosition string

const (
	BannerPositionHero     BannerPosition = "HERO_CAROUSEL"
	BannerPositionMidPage  BannerPosition = "MID_PAGE"
	BannerPositionCategory BannerPosition = "CATEGORY_TOP"
	BannerPositionCheckout BannerPosition = "CHECKOUT"
)

// PromoBanner stores admin-managed promotional banners for homepage carousel & other slots
type PromoBanner struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	Title        string         `gorm:"size:150;not null" json:"title"`
	Subtitle     string         `gorm:"size:255" json:"subtitle,omitempty"`
	ImageURL     string         `gorm:"size:500;not null" json:"image_url"`
	LinkURL      string         `gorm:"size:500" json:"link_url,omitempty"`
	CouponCode   string         `gorm:"size:50" json:"coupon_code,omitempty"`
	Position     BannerPosition `gorm:"type:varchar(30);default:'HERO_CAROUSEL';index" json:"position"`
	BgGradient   string         `gorm:"size:255" json:"bg_gradient,omitempty"`
	Priority     int            `gorm:"default:0;index" json:"priority"`
	IsActive     bool           `gorm:"default:true;index" json:"is_active"`
	StartsAt     *time.Time     `gorm:"index" json:"starts_at,omitempty"`
	EndsAt       *time.Time     `gorm:"index" json:"ends_at,omitempty"`
	ClickCount   int64          `gorm:"default:0" json:"click_count"`
	ViewCount    int64          `gorm:"default:0" json:"view_count"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

type CampaignType string

const (
	CampaignFlashSale    CampaignType = "FLASH_SALE"
	CampaignFreeDelivery CampaignType = "FREE_DELIVERY"
	CampaignBOGO         CampaignType = "BUY_ONE_GET_ONE"
	CampaignCashback     CampaignType = "CASHBACK"
	CampaignBundle       CampaignType = "BUNDLE_DEAL"
)

// PromoCampaign represents time-bound promotional campaigns (flash sales, BOGO, cashback)
type PromoCampaign struct {
	ID               uint           `gorm:"primaryKey" json:"id"`
	Name             string         `gorm:"size:150;not null" json:"name"`
	Description      string         `gorm:"type:text" json:"description,omitempty"`
	CampaignType     CampaignType   `gorm:"type:varchar(30);not null;index" json:"campaign_type"`
	DiscountType     DiscountType   `gorm:"type:varchar(20);default:'PERCENTAGE'" json:"discount_type"`
	DiscountValue    float64        `gorm:"type:decimal(10,2);not null" json:"discount_value"`
	MaxDiscount      float64        `gorm:"type:decimal(10,2);default:0.00" json:"max_discount"`
	MinOrderAmount   float64        `gorm:"type:decimal(10,2);default:0.00" json:"min_order_amount"`
	ApplicableStoreTypes string     `gorm:"size:255;default:'ALL'" json:"applicable_store_types"`
	BannerURL        string         `gorm:"size:500" json:"banner_url,omitempty"`
	IsActive         bool           `gorm:"default:true;index" json:"is_active"`
	StartsAt         time.Time      `gorm:"index;not null" json:"starts_at"`
	EndsAt           time.Time      `gorm:"index;not null" json:"ends_at"`
	MaxRedemptions   int            `gorm:"default:0" json:"max_redemptions"`
	CurrentRedemptions int          `gorm:"default:0" json:"current_redemptions"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
	DeletedAt        gorm.DeletedAt `gorm:"index" json:"-"`
}

// CouponUsage tracks which customer used which coupon on which order (prevents reuse beyond per_user_limit)
type CouponUsage struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	CouponID   uint      `gorm:"uniqueIndex:idx_coupon_user_order;not null" json:"coupon_id"`
	CustomerID uint      `gorm:"uniqueIndex:idx_coupon_user_order;index;not null" json:"customer_id"`
	OrderID    uint      `gorm:"uniqueIndex:idx_coupon_user_order;not null" json:"order_id"`
	DiscountApplied float64 `gorm:"type:decimal(10,2);not null" json:"discount_applied"`
	CreatedAt  time.Time `gorm:"index" json:"created_at"`
}

// ========================================================================
// Support Tickets & Refund Claims
// ========================================================================

type TicketStatus string

const (
	TicketStatusOpen       TicketStatus = "OPEN"
	TicketStatusInProgress TicketStatus = "IN_PROGRESS"
	TicketStatusResolved   TicketStatus = "RESOLVED"
	TicketStatusClosed     TicketStatus = "CLOSED"
)

type TicketCategory string

const (
	TicketCategoryMissingItem   TicketCategory = "MISSING_ITEM"
	TicketCategoryColdFood      TicketCategory = "COLD_FOOD"
	TicketCategoryWrongOrder    TicketCategory = "WRONG_ORDER"
	TicketCategoryLateDelivery  TicketCategory = "LATE_DELIVERY"
	TicketCategoryRiderBehavior TicketCategory = "RIDER_BEHAVIOR"
	TicketCategoryPaymentIssue  TicketCategory = "PAYMENT_ISSUE"
	TicketCategoryOther         TicketCategory = "OTHER"
)

// SupportTicket stores customer support requests with photo evidence
type SupportTicket struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	TicketNumber string         `gorm:"size:50;uniqueIndex;not null" json:"ticket_number"`
	CustomerID   uint           `gorm:"index;not null" json:"customer_id"`
	OrderID      *uint          `gorm:"index" json:"order_id,omitempty"`
	Category     TicketCategory `gorm:"type:varchar(30);not null;index" json:"category"`
	Subject      string         `gorm:"size:200;not null" json:"subject"`
	Description  string         `gorm:"type:text;not null" json:"description"`
	PhotoURL1    string         `gorm:"size:500" json:"photo_url_1,omitempty"`
	PhotoURL2    string         `gorm:"size:500" json:"photo_url_2,omitempty"`
	Status       TicketStatus   `gorm:"type:varchar(20);default:'OPEN';index" json:"status"`
	AssignedToID *uint          `gorm:"index" json:"assigned_to_id,omitempty"`
	AdminNotes   string         `gorm:"type:text" json:"admin_notes,omitempty"`
	ResolvedAt   *time.Time     `json:"resolved_at,omitempty"`
	CreatedAt    time.Time      `gorm:"index" json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

type RefundStatus string

const (
	RefundStatusPending  RefundStatus = "PENDING"
	RefundStatusApproved RefundStatus = "APPROVED"
	RefundStatusRejected RefundStatus = "REJECTED"
	RefundStatusCredited RefundStatus = "CREDITED_TO_WALLET"
)

// RefundClaim tracks refund requests linked to support tickets
type RefundClaim struct {
	ID              uint         `gorm:"primaryKey" json:"id"`
	SupportTicketID uint         `gorm:"uniqueIndex;not null" json:"support_ticket_id"`
	CustomerID      uint         `gorm:"index;not null" json:"customer_id"`
	OrderID         uint         `gorm:"index;not null" json:"order_id"`
	RequestedAmount float64      `gorm:"type:decimal(10,2);not null" json:"requested_amount"`
	ApprovedAmount  float64      `gorm:"type:decimal(10,2);default:0.00" json:"approved_amount"`
	Status          RefundStatus `gorm:"type:varchar(30);default:'PENDING';index" json:"status"`
	Reason          string       `gorm:"type:text" json:"reason,omitempty"`
	ApprovedByID    *uint        `gorm:"index" json:"approved_by_id,omitempty"`
	CreditedAt      *time.Time   `json:"credited_at,omitempty"`
	CreatedAt       time.Time    `gorm:"index" json:"created_at"`
	UpdatedAt       time.Time    `json:"updated_at"`
}
