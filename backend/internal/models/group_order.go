package models

import (
	"time"

	"github.com/google/uuid"
)

type GroupOrder struct {
	ID               uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	MerchantID       uuid.UUID  `gorm:"type:uuid;not null;index" json:"merchant_id"`
	MasterUserID     uuid.UUID  `gorm:"type:uuid;not null;index" json:"master_user_id"`
	ShareCode        string     `gorm:"size:12;uniqueIndex;not null" json:"share_code"`
	InviteLink       *string    `gorm:"size:500" json:"invite_link,omitempty"`
	QRCodeURL        *string    `gorm:"size:500;column:qr_code_url" json:"qr_code_url,omitempty"`
	OrderType        string     `gorm:"size:20;default:'delivery'" json:"order_type"`
	Status           string     `gorm:"size:20;default:'open'" json:"status"`
	AddressID        *uuid.UUID `gorm:"type:uuid" json:"address_id,omitempty"`
	DeliveryLocation *GeoPoint  `gorm:"type:geography(Point,4326)" json:"delivery_location,omitempty"`
	DeliveryAddress  *string    `gorm:"type:text" json:"delivery_address,omitempty"`
	DeliveryNote     *string    `gorm:"type:text" json:"delivery_note,omitempty"`
	BillSplitMode    string     `gorm:"size:16;default:'single'" json:"bill_split_mode"`
	Subtotal         int64      `gorm:"default:0" json:"subtotal"`
	DeliveryFee      int64      `gorm:"default:0" json:"delivery_fee"`
	ServiceFee       int64      `gorm:"default:0" json:"service_fee"`
	TaxAmount        int64      `gorm:"default:0" json:"tax_amount"`
	DiscountAmount   int64      `gorm:"default:0" json:"discount_amount"`
	TotalAmount      int64      `gorm:"default:0" json:"total_amount"`
	Deadline         *time.Time `json:"deadline,omitempty"`
	MaxMembers       int        `gorm:"default:10" json:"max_members"`
	OrderID          *uuid.UUID `gorm:"type:uuid" json:"order_id,omitempty"`
	Metadata         JSON       `gorm:"type:jsonb;default:'{}'" json:"metadata,omitempty"`
	CreatedAt        time.Time  `gorm:"default:now()" json:"created_at"`
	UpdatedAt        time.Time  `gorm:"default:now()" json:"updated_at"`

	// Soft delete: a deleted group order is hidden from the normal admin list but kept
	// (who/why/when) so it can be restored from Trash. Plain field, not gorm.DeletedAt,
	// so existing queries that don't filter on it are unaffected and filtering stays explicit.
	DeletedAt    *time.Time `json:"deleted_at,omitempty"`
	DeletedBy    *uuid.UUID `gorm:"type:uuid" json:"deleted_by,omitempty"`
	DeleteReason *string    `json:"delete_reason,omitempty"`

	Members  []GroupOrderMember `gorm:"foreignKey:GroupOrderID" json:"members,omitempty"`
	Merchant *Merchant          `gorm:"foreignKey:MerchantID" json:"merchant,omitempty"`
	Master   *User              `gorm:"foreignKey:MasterUserID" json:"master,omitempty"`
}

func (GroupOrder) TableName() string { return "group_orders" }

type GroupOrderMember struct {
	ID                uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	GroupOrderID      uuid.UUID  `gorm:"type:uuid;not null;index" json:"group_order_id"`
	UserID            *uuid.UUID `gorm:"type:uuid;index" json:"user_id,omitempty"`
	GuestName         *string    `gorm:"size:100" json:"guest_name,omitempty"`
	GuestPhone        *string    `gorm:"size:20" json:"guest_phone,omitempty"`
	Role              string     `gorm:"size:16;default:'member'" json:"role"`
	Status            string     `gorm:"size:16;default:'browsing'" json:"status"`
	IsTrusted         bool       `gorm:"default:false" json:"is_trusted"`
	OrderCount        int        `gorm:"default:0" json:"order_count"`
	PaymentMethod     *string    `gorm:"size:20" json:"payment_method,omitempty"`
	Subtotal          int64      `gorm:"default:0" json:"subtotal"`
	ShareAmount       int64      `gorm:"default:0" json:"share_amount"`
	DeviceFingerprint *string    `gorm:"size:255" json:"device_fingerprint,omitempty"`
	DeviceInfo        JSON       `gorm:"type:jsonb;default:'{}'" json:"device_info,omitempty"`
	ReferralSource    *string    `gorm:"size:100" json:"referral_source,omitempty"`
	JoinedAt          time.Time  `gorm:"default:now()" json:"joined_at"`
	ReadyAt           *time.Time `json:"ready_at,omitempty"`
	PaidAt            *time.Time `json:"paid_at,omitempty"`

	Items []GroupOrderItem `gorm:"foreignKey:MemberID" json:"items,omitempty"`
	User  *User            `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

func (GroupOrderMember) TableName() string { return "group_order_members" }

type GroupOrderItem struct {
	ID                  uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	GroupOrderID        uuid.UUID  `gorm:"type:uuid;not null;index" json:"group_order_id"`
	MemberID            uuid.UUID  `gorm:"type:uuid;not null;index" json:"member_id"`
	ProductID           uuid.UUID  `gorm:"type:uuid;not null" json:"product_id"`
	VariantID           *uuid.UUID `gorm:"type:uuid" json:"variant_id,omitempty"`
	ProductName         string     `gorm:"size:255;not null" json:"product_name"`
	ProductNameBn       *string    `gorm:"size:255" json:"product_name_bn,omitempty"`
	ProductImageURL     *string    `gorm:"size:500" json:"product_image_url,omitempty"`
	Quantity            int        `gorm:"default:1" json:"quantity"`
	UnitPrice           int64      `gorm:"not null" json:"unit_price"`
	TotalPrice          int64      `gorm:"not null" json:"total_price"`
	SpecialInstructions *string    `gorm:"type:text" json:"special_instructions,omitempty"`
	Addons              JSON       `gorm:"type:jsonb;default:'[]'" json:"addons,omitempty"`
	CreatedAt           time.Time  `gorm:"default:now()" json:"created_at"`
	UpdatedAt           time.Time  `gorm:"default:now()" json:"updated_at"`
}

func (GroupOrderItem) TableName() string { return "group_order_items" }

type GroupOrderPayment struct {
	ID                  uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	GroupOrderID        uuid.UUID  `gorm:"type:uuid;not null;index" json:"group_order_id"`
	MemberID            uuid.UUID  `gorm:"type:uuid;not null;index" json:"member_id"`
	Amount              int64      `gorm:"not null" json:"amount"`
	PaymentMethod       string     `gorm:"size:20;not null" json:"payment_method"`
	PaymentStatus       string     `gorm:"size:20;default:'pending'" json:"payment_status"`
	PaymentLink         *string    `gorm:"size:500" json:"payment_link,omitempty"`
	PaymentLinkSent     bool       `gorm:"default:false" json:"payment_link_sent"`
	PaymentLinkSentAt   *time.Time `json:"payment_link_sent_at,omitempty"`
	PaymentLinkOpenedAt *time.Time `json:"payment_link_opened_at,omitempty"`
	TransactionID       *string    `gorm:"size:100" json:"transaction_id,omitempty"`
	GatewayResponse     JSON       `gorm:"type:jsonb;default:'{}'" json:"gateway_response,omitempty"`
	CreatedAt           time.Time  `gorm:"default:now()" json:"created_at"`
	PaidAt              *time.Time `json:"paid_at,omitempty"`
}

func (GroupOrderPayment) TableName() string { return "group_order_payments" }
