package order

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/google/uuid"
)

type CreateOrderRequest struct {
	MerchantID          uuid.UUID          `json:"-"`
	MerchantSlug        string             `json:"-"`
	OrderType           string             `json:"order_type,omitempty"`
	PaymentMethod       string             `json:"payment_method,omitempty"`
	CouponCode          string             `json:"coupon_code,omitempty"`
	Tip                 float64            `json:"tip,omitempty"`
	DeliveryAddress     string             `json:"delivery_address,omitempty"`
	DeliveryLat         float64            `json:"delivery_lat,omitempty"`
	DeliveryLng         float64            `json:"delivery_lng,omitempty"`
	SpecialInstructions string             `json:"special_instructions,omitempty"`
	TableNumber         string             `json:"table_number,omitempty"`
	CurbsideVehicle     string             `json:"curbside_vehicle,omitempty"`
	ScheduledAt         *time.Time         `json:"scheduled_at,omitempty"`
	IsPriority          bool               `json:"is_priority,omitempty"`
	DropoffMode         string             `json:"dropoff_mode,omitempty"`
	CustomerName        string             `json:"customer_name,omitempty"`
	CustomerPhone       string             `json:"customer_phone,omitempty"`
	CustomerEmail       string             `json:"customer_email,omitempty"`
	PrescriptionURL     string             `json:"prescription_url,omitempty" validate:"omitempty,max=500"`
	PrescriptionDigital string             `json:"prescription_digital,omitempty"`
	Items               []OrderItemRequest `json:"items"`
	AdClickID           string             `json:"ad_click_id,omitempty" validate:"omitempty,max=64"`
	IdempotencyKey      string             `json:"idempotency_key,omitempty" validate:"omitempty,max=128"`
}

func (r *CreateOrderRequest) UnmarshalJSON(data []byte) error {
	type Alias CreateOrderRequest
	var aux struct {
		RawMerchantID json.RawMessage `json:"merchant_id"`
		*Alias
	}
	aux.Alias = (*Alias)(r)
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	if len(aux.RawMerchantID) > 0 {
		var s string
		if err := json.Unmarshal(aux.RawMerchantID, &s); err == nil {
			s = strings.TrimSpace(s)
			if parsed, err := uuid.Parse(s); err == nil {
				r.MerchantID = parsed
			} else {
				r.MerchantSlug = s
			}
		}
	}
	return nil
}

func (r CreateOrderRequest) MarshalJSON() ([]byte, error) {
	type Alias CreateOrderRequest
	return json.Marshal(&struct {
		MerchantID string `json:"merchant_id"`
		Alias
	}{
		MerchantID: r.MerchantID.String(),
		Alias:      (Alias)(r),
	})
}

type OrderItemRequest struct {
	ProductID  uuid.UUID               `json:"-"`
	ProductRef string                  `json:"-"`
	VariantID  *uuid.UUID              `json:"variant_id,omitempty"`
	ItemName   string                  `json:"item_name" validate:"required"`
	Quantity   int                     `json:"quantity" validate:"required,min=1"`
	UnitPrice  float64                 `json:"unit_price,omitempty" validate:"omitempty,min=0"`
	Notes      string                  `json:"notes,omitempty"`
	Addons     []OrderItemAddonRequest `json:"addons,omitempty"` // legacy — still accepted, mapped onto the item's "Add-ons" modifier group server-side when present
	// Modifiers is the new generic cart line — one entry per product_modifier_groups
	// row the customer picked options from (size, color, spice level, add-ons...).
	// Server-side pricing in buildPricedItems re-validates every option against
	// the DB (mandatory/min/max, duplicates, availability) and prices from
	// ProductModifierOption.PriceDelta — client-sent prices are never trusted.
	Modifiers []SelectedModifierRequest `json:"modifiers,omitempty"`
}

// SelectedModifierRequest is one modifier group's selections for a cart line,
// e.g. {"group_id": "<Size group>", "option_ids": ["<Large>"]}.
type SelectedModifierRequest struct {
	GroupID   uuid.UUID   `json:"group_id"`
	OptionIDs []uuid.UUID `json:"option_ids"`
}

func (i *OrderItemRequest) UnmarshalJSON(data []byte) error {
	type Alias OrderItemRequest
	var aux struct {
		RawProductID json.RawMessage `json:"product_id"`
		*Alias
	}
	aux.Alias = (*Alias)(i)
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	if len(aux.RawProductID) > 0 {
		var s string
		if err := json.Unmarshal(aux.RawProductID, &s); err == nil {
			s = strings.TrimSpace(s)
			if parsed, err := uuid.Parse(s); err == nil {
				i.ProductID = parsed
			} else {
				i.ProductRef = s
			}
		}
	}
	return nil
}

func (i OrderItemRequest) MarshalJSON() ([]byte, error) {
	type Alias OrderItemRequest
	return json.Marshal(&struct {
		ProductID string `json:"product_id"`
		Alias
	}{
		ProductID: i.ProductID.String(),
		Alias:     (Alias)(i),
	})
}

type OrderItemAddonRequest struct {
	AddonID   uuid.UUID `json:"-"`
	AddonRef  string    `json:"-"`
	AddonName string    `json:"addon_name,omitempty"`
	Price     float64   `json:"price" validate:"min=0"`
}

func (a *OrderItemAddonRequest) UnmarshalJSON(data []byte) error {
	type Alias OrderItemAddonRequest
	var aux struct {
		RawAddonID json.RawMessage `json:"addon_id"`
		*Alias
	}
	aux.Alias = (*Alias)(a)
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	if len(aux.RawAddonID) > 0 {
		var s string
		if err := json.Unmarshal(aux.RawAddonID, &s); err == nil {
			s = strings.TrimSpace(s)
			if parsed, err := uuid.Parse(s); err == nil {
				a.AddonID = parsed
			} else {
				a.AddonRef = s
			}
		}
	}
	return nil
}

func (a OrderItemAddonRequest) MarshalJSON() ([]byte, error) {
	type Alias OrderItemAddonRequest
	return json.Marshal(&struct {
		AddonID string `json:"addon_id"`
		Alias
	}{
		AddonID: a.AddonID.String(),
		Alias:   (Alias)(a),
	})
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

type UpdateDropoffModeRequest struct {
	DropoffMode string `json:"dropoff_mode" validate:"required,oneof=meet_at_door meet_outside leave_at_door"`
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

// --- Delivery Time Control DTOs ---

type UpdateDeliveryTimeRequest struct {
	ExtraMinutes int    `json:"extra_minutes" validate:"required,min=5,max=120"`
	Reason       string `json:"reason" validate:"required,min=2"`
	AdminNotes   string `json:"admin_notes,omitempty"`
}

type DeliveryTimeLogResponse struct {
	ID                 string  `json:"id"`
	OrderID            string  `json:"order_id"`
	DriverID           *string `json:"driver_id,omitempty"`
	ExtraMinutes       int     `json:"extra_minutes"`
	Reason             string  `json:"reason"`
	Status             string  `json:"status"`
	PreviousETAMinutes *int    `json:"previous_eta_minutes,omitempty"`
	NewETAMinutes      *int    `json:"new_eta_minutes,omitempty"`
	AdminID            *string `json:"admin_id,omitempty"`
	AdminNotes         *string `json:"admin_notes,omitempty"`
	CreatedAt          string  `json:"created_at"`
}

type MerchantDeliveryTimeRequest struct {
	ManualDeliveryTimeMin *int `json:"manual_delivery_time_min" validate:"omitempty,min=5,max=180"`
	ManualDeliveryTimeMax *int `json:"manual_delivery_time_max" validate:"omitempty,min=10,max=240"`
}

type OrderResponse struct {
	ID            string  `json:"id"`
	OrderNumber   string  `json:"order_number"`
	InvoiceNumber string  `json:"invoice_number,omitempty"`
	CustomerID    string  `json:"customer_id"`
	RestaurantID  string  `json:"restaurant_id"`
	RiderID       *string `json:"rider_id,omitempty"`
	// Rider is who is delivering this order (filled for single-order views by EnrichOrderRider).
	Rider            *OrderRider `json:"rider,omitempty"`
	Status           string      `json:"status"`
	OrderType        string      `json:"order_type"`
	ItemsTotal       float64     `json:"items_total"`
	DeliveryFee      float64     `json:"delivery_fee"`
	PlatformFee      float64     `json:"platform_fee"`
	DiscountAmount   float64     `json:"discount_amount"`
	TipAmount        float64     `json:"tip_amount"`
	GrandTotal       float64     `json:"grand_total"`
	PaymentMethod    string      `json:"payment_method"`
	PaymentStatus    string      `json:"payment_status"`
	DeliveryOTP      string      `json:"delivery_otp"`
	HandoverPIN      string      `json:"handover_pin"`
	DeliveryAddress  string      `json:"delivery_address"`
	DeliveryLat      *float64    `json:"delivery_lat,omitempty"`
	DeliveryLng      *float64    `json:"delivery_lng,omitempty"`
	DeliveryNotes    string      `json:"delivery_notes"`
	DeliveryPhotoURL string      `json:"delivery_photo_url,omitempty"`
	DropoffMode      string      `json:"dropoff_mode"`
	CancelReason     string      `json:"cancel_reason,omitempty"`
	MerchantName     string      `json:"merchant_name,omitempty"`
	MerchantLat      *float64    `json:"merchant_lat,omitempty"`
	MerchantLng      *float64    `json:"merchant_lng,omitempty"`
	RiderLat         *float64    `json:"rider_lat,omitempty"`
	RiderLng         *float64    `json:"rider_lng,omitempty"`
	RiderLocationAt  *string     `json:"rider_location_updated_at,omitempty"`
	PrepTimeMinutes  int         `json:"prep_time_minutes"`
	// EtaExtraMinutes is 15 while the merchant is in busy (rush) mode and the order is still being
	// prepared; prep_time_minutes already includes it on customer-facing responses.
	EtaExtraMinutes int `json:"eta_extra_minutes"`
	// RequiresRider is false for pickup / dine_in orders (merchant completes them from "ready").
	RequiresRider bool `json:"requires_rider"`
	// AutoCancelAt is when a still-pending order will be auto-cancelled; null when disabled or not pending.
	AutoCancelAt           *string                     `json:"auto_cancel_at"`
	IsPriorityDelivery     bool                        `json:"is_priority_delivery"`
	EstimatedDeliveryMin   *int                        `json:"estimated_delivery_min,omitempty"`
	EstimatedDeliveryMax   *int                        `json:"estimated_delivery_max,omitempty"`
	ETAExtendedMinutes     int                         `json:"eta_extended_minutes"`
	ETAExtensionReason     string                      `json:"eta_extension_reason,omitempty"`
	AdminETAOverride       *string                     `json:"admin_eta_override,omitempty"`
	ArrivedAtRestaurantAt  *string                     `json:"arrived_at_restaurant_at,omitempty"`
	DeliveryTimeExtensions []DeliveryTimeLogResponse   `json:"delivery_time_extensions,omitempty"`
	CouponCode             string                      `json:"coupon_code,omitempty"`
	TableNumber            string                      `json:"table_number,omitempty"`
	CurbsideVehicle        string                      `json:"curbside_vehicle,omitempty"`
	TransactionID          string                      `json:"transaction_id,omitempty"`
	HasPrescription        bool                        `json:"has_prescription,omitempty"`
	CreatedAt              string                      `json:"created_at"`
	AccessToken            string                      `json:"access_token,omitempty"`
	RefreshToken           string                      `json:"refresh_token,omitempty"`
	User                   interface{}                 `json:"user,omitempty"`
	Items                  []OrderItemResponse         `json:"items"`
	Substitutions          []OrderSubstitutionResponse `json:"substitutions,omitempty"`
	StatusLogs             []StatusLogResponse         `json:"status_logs,omitempty"`
}

type OrderSubstitutionResponse struct {
	ID                        string  `json:"id"`
	OrderID                   string  `json:"order_id"`
	OriginalItemID            string  `json:"original_item_id"`
	ProposedProductID         string  `json:"proposed_product_id"`
	ProposedProductName       string  `json:"proposed_product_name"`
	OriginalPrice             float64 `json:"original_price"`
	RegularSubstitutePrice    float64 `json:"regular_substitute_price"`
	OfferPrice                float64 `json:"offer_price"`
	DiscountAmount            float64 `json:"discount_amount"`
	MerchantNote              string  `json:"merchant_note,omitempty"`
	Status                    string  `json:"status"`
	CustomerSelectedProductID *string `json:"customer_selected_product_id,omitempty"`
	CustomerSelectedName      string  `json:"customer_selected_name,omitempty"`
	CustomerNote              string  `json:"customer_note,omitempty"`
	ExpiresAt                 string  `json:"expires_at"`
	CreatedAt                 string  `json:"created_at"`
}

type ProposeSubstitutionRequest struct {
	OriginalItemID    uuid.UUID `json:"original_item_id" validate:"required"`
	ProposedProductID uuid.UUID `json:"proposed_product_id" validate:"required"`
	OfferPrice        float64   `json:"offer_price" validate:"required,min=0"`
	MerchantNote      string    `json:"merchant_note,omitempty"`
}

type CustomizeSubstitutionRequest struct {
	SubstitutionID            uuid.UUID `json:"substitution_id" validate:"required"`
	CustomerSelectedProductID uuid.UUID `json:"customer_selected_product_id" validate:"required"`
	CustomerNote              string    `json:"customer_note,omitempty"`
}

type RespondSubstitutionRequest struct {
	SubstitutionID uuid.UUID `json:"substitution_id" validate:"required"`
}

type OrderItemResponse struct {
	ID         string                   `json:"id"`
	ProductID  string                   `json:"product_id,omitempty"`
	ItemName   string                   `json:"item_name"`
	ShortName  string                   `json:"short_name,omitempty"`
	ImageURL   string                   `json:"image_url,omitempty"`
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

type ChangeAddressRequest struct {
	NewAddress   string  `json:"new_address" validate:"required"`
	NewLat       float64 `json:"new_lat" validate:"required"`
	NewLng       float64 `json:"new_lng" validate:"required"`
	PinConfirmed bool    `json:"pin_confirmed"`
}

type ChangeAddressResponse struct {
	OrderID              string  `json:"order_id"`
	NewAddress           string  `json:"new_address"`
	NewLat               float64 `json:"new_lat"`
	NewLng               float64 `json:"new_lng"`
	DistanceDeltaKm      float64 `json:"distance_delta_km"`
	ExtraCharge          float64 `json:"extra_charge"`
	ExtraMinutes         int     `json:"extra_minutes"`
	NewDeliveryFee       float64 `json:"new_delivery_fee"`
	NewTotalAmount       float64 `json:"new_total_amount"`
	NewEstimatedMinutes  int     `json:"new_estimated_minutes"`
	EstimatedDeliveryMin *int    `json:"estimated_delivery_min,omitempty"`
	EstimatedDeliveryMax *int    `json:"estimated_delivery_max,omitempty"`
}
