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

	CountryCode string `gorm:"size:2;default:'BD'" json:"country_code"`
	Currency    string `gorm:"size:3;default:'BDT'" json:"currency"`

	// Canonical geo/catalog scoping, additive alongside CountryCode above.
	CountryID  *uuid.UUID `gorm:"type:uuid" json:"country_id,omitempty"`
	ZoneID     *uuid.UUID `gorm:"type:uuid" json:"zone_id,omitempty"`
	VerticalID *uuid.UUID `gorm:"type:uuid" json:"vertical_id,omitempty"`
	ServiceID  *uuid.UUID `gorm:"type:uuid" json:"service_id,omitempty"`

	Status        string  `gorm:"size:30;default:'pending'" json:"status"`
	OrderType     string  `gorm:"size:20;default:'delivery'" json:"order_type"`
	PaymentStatus string  `gorm:"size:20;default:'pending'" json:"payment_status"`
	PaymentMethod *string `gorm:"size:20" json:"payment_method,omitempty"`

	DeliveryLocation     *GeoPoint `gorm:"type:geography(Point,4326)" json:"delivery_location,omitempty"`
	DeliveryLat          *float64  `gorm:"column:delivery_lat" json:"delivery_lat,omitempty"`
	DeliveryLng          *float64  `gorm:"column:delivery_lng" json:"delivery_lng,omitempty"`
	DeliveryAddress      *string   `gorm:"type:text" json:"delivery_address,omitempty"`
	DeliveryNote         *string   `gorm:"type:text" json:"delivery_note,omitempty"`
	DeliveryPhotoURL     *string   `gorm:"size:500;column:delivery_photo_url" json:"delivery_photo_url,omitempty"`
	PrescriptionURL      *string   `gorm:"size:500;column:prescription_url" json:"prescription_url,omitempty"`
	IsSealedPrescription bool      `gorm:"-" json:"is_sealed_prescription,omitempty"`
	DropoffMode          string    `gorm:"size:20;default:'meet_at_door'" json:"dropoff_mode"`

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

	// InternalPrepTimeMins is the merchant's internal kitchen/rider-dispatch SLA reference (from
	// merchants.avg_prep_time_mins at order time) — json:"-" because it must never reach the
	// customer-facing order payload; EstimatedPrepTime above is what customers see.
	InternalPrepTimeMins *int       `gorm:"column:internal_prep_time_mins" json:"-"`
	DispatchedAt         *time.Time `gorm:"column:dispatched_at" json:"dispatched_at,omitempty"`

	ETAExtendedMinutes  *int       `gorm:"column:eta_extended_minutes;default:0" json:"eta_extended_minutes,omitempty"`
	ETAExtensionReason  *string    `gorm:"column:eta_extension_reason;type:text" json:"eta_extension_reason,omitempty"`
	AdminETAOverride    *time.Time `gorm:"column:admin_eta_override" json:"admin_eta_override,omitempty"`
	ArrivalAlertMinutes *int       `gorm:"column:arrival_alert_minutes;default:5" json:"arrival_alert_minutes,omitempty"`
	ArrivalAlertSentAt  *time.Time `gorm:"column:arrival_alert_sent_at" json:"arrival_alert_sent_at,omitempty"`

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

	TableNumber     *string    `gorm:"column:table_number;size:30" json:"table_number,omitempty"`
	CurbsideVehicle *string    `gorm:"column:curbside_vehicle;size:120" json:"curbside_vehicle,omitempty"`
	CheckoutGroupID *uuid.UUID `gorm:"column:checkout_group_id;type:uuid" json:"checkout_group_id,omitempty"`
	QuickEditedAt   *time.Time `gorm:"column:quick_edited_at" json:"quick_edited_at,omitempty"`

	// Order-only overrides an admin can set from the order detail page without
	// touching the shared customer account (users.full_name / users.phone).
	CustomerNameOverride  *string    `gorm:"column:customer_name_override;size:200" json:"customer_name_override,omitempty"`
	CustomerPhoneOverride *string    `gorm:"column:customer_phone_override;size:20" json:"customer_phone_override,omitempty"`
	TotalAmountAdjustedAt *time.Time `gorm:"column:total_amount_adjusted_at" json:"total_amount_adjusted_at,omitempty"`
	TotalAmountAdjustedBy *uuid.UUID `gorm:"column:total_amount_adjusted_by;type:uuid" json:"total_amount_adjusted_by,omitempty"`

	// Batch 4: Smart Dispatch Cascade, Cargo Weight, Cross-Zone & Pre-Assignment
	CargoWeightKg       float64    `gorm:"type:numeric(6,2);column:cargo_weight_kg;default:1.00" json:"cargo_weight_kg"`
	PickupZoneID        *uuid.UUID `gorm:"type:uuid;column:pickup_zone_id" json:"pickup_zone_id,omitempty"`
	DropoffZoneID       *uuid.UUID `gorm:"type:uuid;column:dropoff_zone_id" json:"dropoff_zone_id,omitempty"`
	DispatchCascadeTier string     `gorm:"size:24;column:dispatch_cascade_tier;default:'kazi_system'" json:"dispatch_cascade_tier"`
	PreAssignedDriverID *uuid.UUID `gorm:"type:uuid;column:pre_assigned_driver_id" json:"pre_assigned_driver_id,omitempty"`
	PreAssignedAt       *time.Time `gorm:"column:pre_assigned_at" json:"pre_assigned_at,omitempty"`
	RouteSequence       int        `gorm:"column:route_sequence;default:0" json:"route_sequence"`

	Metadata  JSON      `gorm:"type:jsonb" json:"metadata,omitempty"`
	UpdatedAt time.Time `gorm:"default:now()" json:"updated_at"`

	User          *User               `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Merchant      *Merchant           `gorm:"foreignKey:MerchantID" json:"merchant,omitempty"`
	Country       *Country            `gorm:"foreignKey:CountryID" json:"country,omitempty"`
	Zone          *Zone               `gorm:"foreignKey:ZoneID" json:"zone,omitempty"`
	Vertical      *Vertical           `gorm:"foreignKey:VerticalID" json:"vertical,omitempty"`
	Service       *Service            `gorm:"foreignKey:ServiceID" json:"service,omitempty"`
	Items         []OrderItem         `gorm:"foreignKey:OrderID" json:"items,omitempty"`
	Substitutions []OrderSubstitution `gorm:"foreignKey:OrderID" json:"substitutions,omitempty"`
}

func (Order) TableName() string { return "orders" }

type OrderItem struct {
	ID                  uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	OrderID             uuid.UUID  `gorm:"type:uuid;not null;index" json:"order_id"`
	ProductID           uuid.UUID  `gorm:"type:uuid;not null" json:"product_id"`
	VariantID           *uuid.UUID `gorm:"column:variant_id;type:uuid" json:"variant_id,omitempty"`
	VariantName         *string    `gorm:"column:variant_name;size:160" json:"variant_name,omitempty"`
	ProductName         string     `gorm:"size:200;not null" json:"product_name"`
	ShortName           *string   `gorm:"size:60" json:"short_name,omitempty"`
	Quantity            int       `gorm:"not null;default:1" json:"quantity"`
	UnitPrice           int64     `gorm:"not null" json:"unit_price"`
	TotalPrice          int64     `gorm:"not null" json:"total_price"`
	SpecialInstructions *string   `gorm:"type:text" json:"special_instructions,omitempty"`
	SelectedVariants    JSON      `gorm:"type:jsonb" json:"selected_variants,omitempty"`
	SelectedAddons      JSON      `gorm:"type:jsonb" json:"selected_addons,omitempty"`
	Status              string    `gorm:"size:20;default:'pending'" json:"status"`
	SubstitutionNote    *string   `gorm:"type:text" json:"substitution_note,omitempty"`
	// Immutable per-line tax snapshot: the VAT% actually applied and the resulting tax amount
	// (paisa/pence/cents), frozen at order-creation time for permanent compliance records.
	VATRate   float64   `gorm:"column:vat_rate;type:numeric(5,2);default:0" json:"vat_rate"`
	TaxAmount int64     `gorm:"column:tax_amount;default:0" json:"tax_amount"`
	CreatedAt time.Time `gorm:"default:now()" json:"created_at"`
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

type OrderSubstitution struct {
	ID                        uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	OrderID                   uuid.UUID  `gorm:"type:uuid;not null;index" json:"order_id"`
	OriginalItemID            uuid.UUID  `gorm:"type:uuid;not null" json:"original_item_id"`
	ProposedProductID         uuid.UUID  `gorm:"type:uuid;not null" json:"proposed_product_id"`
	ProposedProductName       string     `gorm:"size:200;not null" json:"proposed_product_name"`
	OriginalPrice             int64      `gorm:"not null" json:"original_price"`
	RegularSubstitutePrice    int64      `gorm:"not null" json:"regular_substitute_price"`
	OfferPrice                int64      `gorm:"not null" json:"offer_price"`
	DiscountAmount            int64      `gorm:"default:0" json:"discount_amount"`
	MerchantNote              *string    `gorm:"type:text" json:"merchant_note,omitempty"`
	Status                    string     `gorm:"size:30;default:'pending_customer'" json:"status"`
	CustomerSelectedProductID *uuid.UUID `gorm:"type:uuid" json:"customer_selected_product_id,omitempty"`
	CustomerNote              *string    `gorm:"type:text" json:"customer_note,omitempty"`
	ExpiresAt                 time.Time  `gorm:"not null" json:"expires_at"`
	CreatedAt                 time.Time  `gorm:"default:now()" json:"created_at"`
	UpdatedAt                 time.Time  `gorm:"default:now()" json:"updated_at"`

	OriginalItem            *OrderItem `gorm:"foreignKey:OriginalItemID" json:"original_item,omitempty"`
	ProposedProduct         *Product   `gorm:"foreignKey:ProposedProductID" json:"proposed_product,omitempty"`
	CustomerSelectedProduct *Product   `gorm:"foreignKey:CustomerSelectedProductID" json:"customer_selected_product,omitempty"`
}

func (OrderSubstitution) TableName() string { return "order_substitutions" }

type OrderTimeExtension struct {
	ID                 uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	OrderID            uuid.UUID  `gorm:"type:uuid;not null;index" json:"order_id"`
	DriverID           *uuid.UUID `gorm:"type:uuid;index" json:"driver_id,omitempty"`
	ExtraMinutes       int        `gorm:"not null" json:"extra_minutes"`
	Reason             string     `gorm:"type:text;not null" json:"reason"`
	Status             string     `gorm:"size:30;not null;default:'auto_applied'" json:"status"`
	PreviousETAMinutes *int       `json:"previous_eta_minutes,omitempty"`
	NewETAMinutes      *int       `json:"new_eta_minutes,omitempty"`
	AdminID            *uuid.UUID `gorm:"type:uuid" json:"admin_id,omitempty"`
	AdminNotes         *string    `gorm:"type:text" json:"admin_notes,omitempty"`
	CreatedAt          time.Time  `gorm:"default:now()" json:"created_at"`
	UpdatedAt          time.Time  `gorm:"default:now()" json:"updated_at"`
}

func (OrderTimeExtension) TableName() string { return "order_time_extensions" }
