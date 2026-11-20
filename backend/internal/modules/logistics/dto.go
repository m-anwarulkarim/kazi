package logistics

import (
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
)

type AvailableOrderDTO struct {
	models.Order
	DistanceKm *float64 `json:"distance_km,omitempty"`
}

type UpdateLocationRequest struct {
	Latitude  float64 `json:"latitude" validate:"required"`
	Longitude float64 `json:"longitude" validate:"required"`
}

type ToggleDutyRequest struct {
	IsOnline bool `json:"is_online"`
}

type BookCourierRequest struct {
	OrderID     uuid.UUID `json:"order_id" validate:"required"`
	CourierName string    `json:"courier_name" validate:"required"`
	CODAmount   float64   `json:"cod_amount" validate:"min=0"`
}

type VerifyHandoverRequest struct {
	OrderID uuid.UUID `json:"order_id" validate:"required"`
	PIN     string    `json:"pin" validate:"required,len=4"`
}

type VerifyDeliveryRequest struct {
	OrderID uuid.UUID `json:"order_id" validate:"required"`
	OTP     string    `json:"otp" validate:"omitempty,len=4"`
}

type CourierWebhookPayload struct {
	ConsignmentID string  `json:"consignment_id"`
	TrackingCode  string  `json:"tracking_code"`
	Status        string  `json:"status"`
	CODAmount     float64 `json:"cod_amount"`
}

type EarningsSummary struct {
	TodayEarnings         int64  `json:"today_earnings"`
	TodayDeliveries       int    `json:"today_deliveries"`
	TodayTips             int64  `json:"today_tips"`
	TodayBonuses          int64  `json:"today_bonuses"`
	WeekEarnings          int64  `json:"week_earnings"`
	WeekDeliveries        int    `json:"week_deliveries"`
	WeekBonuses           int64  `json:"week_bonuses"`
	MonthEarnings         int64  `json:"month_earnings"`
	MonthDeliveries       int    `json:"month_deliveries"`
	MonthBonuses          int64  `json:"month_bonuses"`
	PendingPayout         int64  `json:"pending_payout"`
	PendingCashouts       int64  `json:"pending_cashouts"`
	TotalCashedOut        int64  `json:"total_cashed_out"`
	LifetimeEarnings      int64  `json:"lifetime_earnings"`
	CashHeld              int64  `json:"cash_held"`
	CashLimit             int64  `json:"cash_limit"`
	CashUsedPct           int    `json:"cash_used_pct"`
	CashLevel             string `json:"cash_level"`
	PayoutMethod          string `json:"payout_method,omitempty"`
	PayoutAccount         string `json:"payout_account,omitempty"`
	PayoutAccountName     string `json:"payout_account_name,omitempty"`
	FoodDeliveriesMonth   int    `json:"food_deliveries_month"`
	RideTripsMonth        int    `json:"ride_trips_month"`
	ParcelDeliveriesMonth int    `json:"parcel_deliveries_month"`
}

type EarningsLedgerItem struct {
	ID          uuid.UUID  `json:"id"`
	OrderID     *uuid.UUID `json:"order_id,omitempty"`
	Type        string     `json:"type"`
	Category    string     `json:"category"` // food | ride | parcel | tip | incentive
	Amount      int64      `json:"amount"`
	Description string     `json:"description"`
	Reference   string     `json:"reference,omitempty"`
	Address     string     `json:"address,omitempty"`
	PeriodDate  string     `json:"period_date"`
	CreatedAt   time.Time  `json:"created_at"`
}

type EarningsLedgerResponse struct {
	Items       []EarningsLedgerItem `json:"items"`
	Total       int64                `json:"total"`
	TotalAmount int64                `json:"total_amount"`
}

type UpdateDriverProfileRequest struct {
	FullName       *string `json:"full_name,omitempty"`
	VehicleType    *string `json:"vehicle_type,omitempty"`
	VehicleNumber  *string `json:"vehicle_number,omitempty"`
	LicenseNumber  *string `json:"license_number,omitempty"`
	LicenseExpiry  *string `json:"license_expiry,omitempty"` // YYYY-MM-DD
	NIDNumber      *string `json:"nid_number,omitempty"`
	EmergencyName  *string `json:"emergency_name,omitempty"`
	EmergencyPhone *string `json:"emergency_phone,omitempty"`
	AvatarURL      *string `json:"avatar_url,omitempty"`
}
