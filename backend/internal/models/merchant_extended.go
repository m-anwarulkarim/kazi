package models

import (
	"time"

	"github.com/google/uuid"
)

type MerchantStockLog struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	ProductID   uuid.UUID `gorm:"type:uuid;not null;index" json:"product_id"`
	MerchantID  uuid.UUID `gorm:"type:uuid;not null;index" json:"merchant_id"`
	ChangeQty   int       `gorm:"not null" json:"change_qty"`
	Reason      string    `gorm:"size:30;not null;default:'manual'" json:"reason"`
	ReferenceID *string   `gorm:"size:100" json:"reference_id,omitempty"`
	Notes       *string   `gorm:"type:text" json:"notes,omitempty"`
	CreatedAt   time.Time `gorm:"default:now()" json:"created_at"`
}

func (MerchantStockLog) TableName() string { return "merchant_stock_logs" }

type MerchantStaff struct {
	ID              uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	MerchantID      uuid.UUID  `gorm:"type:uuid;not null;index" json:"merchant_id"`
	UserID          *uuid.UUID `gorm:"type:uuid" json:"user_id,omitempty"`
	Role            string     `gorm:"size:30;not null;default:'staff'" json:"role"`
	Permissions     JSON       `gorm:"type:jsonb;default:'[]'" json:"permissions"`
	IsActive        bool       `gorm:"default:true" json:"is_active"`
	Status          string     `gorm:"size:20;not null;default:'active'" json:"status"`
	InvitedBy       *uuid.UUID `gorm:"type:uuid" json:"invited_by,omitempty"`
	InvitedEmail    *string    `gorm:"size:255" json:"invited_email,omitempty"`
	InvitedPhone    *string    `gorm:"size:20" json:"invited_phone,omitempty"`
	InviteToken     *string    `gorm:"size:128" json:"-"`
	InviteExpiresAt *time.Time `json:"invite_expires_at,omitempty"`
	AcceptedAt      *time.Time `json:"accepted_at,omitempty"`
	LastActiveAt    *time.Time `json:"last_active_at,omitempty"`
	CreatedAt       time.Time  `gorm:"default:now()" json:"created_at"`
	UpdatedAt       time.Time  `gorm:"default:now()" json:"updated_at"`

	User *User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

func (MerchantStaff) TableName() string { return "merchant_staff" }

type MerchantPromotion struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	MerchantID    uuid.UUID `gorm:"type:uuid;not null;index" json:"merchant_id"`
	Title         string    `gorm:"size:200;not null" json:"title"`
	PromoType     string    `gorm:"size:30;not null;default:'percentage'" json:"promo_type"`
	DiscountValue int       `gorm:"not null" json:"discount_value"`
	MinOrder      int64     `gorm:"default:0" json:"min_order"`
	MaxDiscount   *int64    `json:"max_discount,omitempty"`
	UsageLimit    *int      `json:"usage_limit,omitempty"`
	UsedCount     int       `gorm:"default:0" json:"used_count"`
	AppliesTo     string    `gorm:"size:20;not null;default:'all'" json:"applies_to"`
	ProductIDs    StringArr `gorm:"type:uuid[]" json:"product_ids,omitempty"`
	CategoryIDs   StringArr `gorm:"type:uuid[]" json:"category_ids,omitempty"`
	StartsAt      time.Time `gorm:"not null" json:"starts_at"`
	EndsAt        time.Time `gorm:"not null" json:"ends_at"`
	IsActive      bool      `gorm:"default:true" json:"is_active"`
	CreatedAt     time.Time `gorm:"default:now()" json:"created_at"`

	// Geo/catalog scoping (migration 000141), backfilled from the owning merchant.
	CountryID  *uuid.UUID `gorm:"type:uuid" json:"country_id,omitempty"`
	ZoneID     *uuid.UUID `gorm:"type:uuid" json:"zone_id,omitempty"`
	VerticalID *uuid.UUID `gorm:"type:uuid" json:"vertical_id,omitempty"`

	Merchant *Merchant `gorm:"foreignKey:MerchantID" json:"merchant,omitempty"`
	Country  *Country  `gorm:"foreignKey:CountryID" json:"country,omitempty"`
	Zone     *Zone     `gorm:"foreignKey:ZoneID" json:"zone,omitempty"`
	Vertical *Vertical `gorm:"foreignKey:VerticalID" json:"vertical,omitempty"`
}

func (MerchantPromotion) TableName() string { return "merchant_promotions" }

type MerchantReviewResponse struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	ReviewID     uuid.UUID `gorm:"type:uuid;not null;uniqueIndex" json:"review_id"`
	MerchantID   uuid.UUID `gorm:"type:uuid;not null" json:"merchant_id"`
	ResponseText string    `gorm:"type:text;not null" json:"response_text"`
	CreatedAt    time.Time `gorm:"default:now()" json:"created_at"`
	UpdatedAt    time.Time `gorm:"default:now()" json:"updated_at"`
}

func (MerchantReviewResponse) TableName() string { return "merchant_review_responses" }

type MerchantAnalyticsDaily struct {
	ID              uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	MerchantID      uuid.UUID `gorm:"type:uuid;not null" json:"merchant_id"`
	SnapshotDate    time.Time `gorm:"type:date;not null" json:"snapshot_date"`
	TotalOrders     int       `gorm:"default:0" json:"total_orders"`
	CompletedOrders int       `gorm:"default:0" json:"completed_orders"`
	CancelledOrders int       `gorm:"default:0" json:"cancelled_orders"`
	GrossRevenue    int64     `gorm:"default:0" json:"gross_revenue"`
	NetRevenue      int64     `gorm:"default:0" json:"net_revenue"`
	CommissionPaid  int64     `gorm:"default:0" json:"commission_paid"`
	AvgOrderValue   int64     `gorm:"default:0" json:"avg_order_value"`
	AvgPrepTime     int       `gorm:"default:0" json:"avg_prep_time"`
	NewCustomers    int       `gorm:"default:0" json:"new_customers"`
	RepeatCustomers int       `gorm:"default:0" json:"repeat_customers"`
	TopItems        JSON      `gorm:"type:jsonb;default:'[]'" json:"top_items"`
	PeakHours       JSON      `gorm:"type:jsonb;default:'[]'" json:"peak_hours"`
	CreatedAt       time.Time `gorm:"default:now()" json:"created_at"`
}

func (MerchantAnalyticsDaily) TableName() string { return "merchant_analytics_daily" }

const (
	StaffRoleOwner   = "owner"
	StaffRoleManager = "manager"
	StaffRoleCashier = "cashier"
	StaffRoleStaff   = "staff"
	StaffRoleKitchen = "kitchen"

	PromoTypePercentage   = "percentage"
	PromoTypeFlat         = "flat"
	PromoTypeBOGO         = "bogo"
	PromoTypeFreeDelivery = "free_delivery"

	StockReasonManual  = "manual"
	StockReasonOrder   = "order"
	StockReasonReturn  = "return"
	StockReasonExpiry  = "expiry"
	StockReasonRestock = "restock"
)
