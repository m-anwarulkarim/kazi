package logistics

import (
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
)

type AvailableOrderDTO struct {
	models.Order
	DistanceKm       *float64 `json:"distance_km,omitempty"`
	MerchantLandmark *string  `json:"merchant_landmark,omitempty"`
	DeliveryLandmark *string  `json:"delivery_landmark,omitempty"`
}

type DriverOrderDTO struct {
	models.Order
	MerchantLandmark *string  `json:"merchant_landmark,omitempty"`
	DeliveryLandmark *string  `json:"delivery_landmark,omitempty"`
	PickupLat        *float64 `json:"pickup_lat,omitempty"`
	PickupLng        *float64 `json:"pickup_lng,omitempty"`
	DropoffLat       *float64 `json:"dropoff_lat,omitempty"`
	DropoffLng       *float64 `json:"dropoff_lng,omitempty"`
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
	PIN     string    `json:"pin" validate:"required,min=4,max=6"`
}

type ArrivedAtRestaurantRequest struct {
	Latitude  *float64 `json:"latitude,omitempty"`
	Longitude *float64 `json:"longitude,omitempty"`
}

type ArrivedAtRestaurantResponse struct {
	Arrived         bool   `json:"arrived"`
	ArrivedAt       string `json:"arrived_at"`
	DistanceMeters  int    `json:"distance_meters"`
	OrderStatus     string `json:"order_status"`
	PrepTimeMinutes int    `json:"prep_time_minutes"`
	FoodReady       bool   `json:"food_ready"`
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
	FullName       *string  `json:"full_name,omitempty"`
	Phone          *string  `json:"phone,omitempty"`
	Email          *string  `json:"email,omitempty"`
	Address        *string  `json:"address,omitempty"`
	Postcode       *string  `json:"postcode,omitempty"`
	CityName       *string  `json:"city_name,omitempty"`
	Landmark       *string  `json:"landmark,omitempty"`
	BaseLat        *float64 `json:"base_lat,omitempty"`
	BaseLng        *float64 `json:"base_lng,omitempty"`
	BaseRadiusM    *int     `json:"base_radius_m,omitempty"`
	BaseZoneName   *string  `json:"base_zone_name,omitempty"`
	VehicleType    *string  `json:"vehicle_type,omitempty"`
	VehicleNumber  *string  `json:"vehicle_number,omitempty"`
	VehicleBrand   *string  `json:"vehicle_brand,omitempty"`
	VehicleModel   *string  `json:"vehicle_model,omitempty"`
	VehicleColor   *string  `json:"vehicle_color,omitempty"`
	LicenseNumber  *string  `json:"license_number,omitempty"`
	LicenseExpiry  *string  `json:"license_expiry,omitempty"` // YYYY-MM-DD
	NIDNumber      *string  `json:"nid_number,omitempty"`
	EmergencyName  *string  `json:"emergency_name,omitempty"`
	EmergencyPhone *string  `json:"emergency_phone,omitempty"`
	AvatarURL      *string  `json:"avatar_url,omitempty"`
}

// ── Emergency Order Handover & Relay DTOs ────────────────────────────────────

type InitiateEmergencyHandoverRequest struct {
	OrderID      uuid.UUID `json:"order_id" validate:"required"`
	Reason       string    `json:"reason" validate:"required,oneof=accident sudden_illness vehicle_breakdown physical_injury other"`
	Notes        string    `json:"notes,omitempty"`
	HandoverType string    `json:"handover_type" validate:"required,oneof=spot broadcast"`
	Latitude     float64   `json:"latitude"`
	Longitude    float64   `json:"longitude"`
	GoOffline    bool      `json:"go_offline"`
}

type AcceptEmergencyHandoverRequest struct {
	TransferPIN string `json:"transfer_pin" validate:"required,len=4"`
	HandoverID  string `json:"handover_id,omitempty"`
}

type EmergencyRescueDTO struct {
	HandoverID       uuid.UUID `json:"handover_id"`
	OrderID          uuid.UUID `json:"order_id"`
	OrderNumber      string    `json:"order_number"`
	OrderStatus      string    `json:"order_status"`
	FromDriverName   string    `json:"from_driver_name"`
	FromDriverPhone  string    `json:"from_driver_phone"`
	Reason           string    `json:"reason"`
	Notes            string    `json:"notes,omitempty"`
	RescueBonusPaisa int64     `json:"rescue_bonus_paisa"`
	DeliveryFeePaisa int64     `json:"delivery_fee_paisa"`
	CustomerAddress  string    `json:"customer_address"`
	MerchantName     string    `json:"merchant_name"`
	MerchantAddress  string    `json:"merchant_address"`
	HandoverLat      float64   `json:"handover_lat"`
	HandoverLng      float64   `json:"handover_lng"`
	DistanceKm       float64   `json:"distance_km"`
	CreatedAt        time.Time `json:"created_at"`
	ExpiresAt        time.Time `json:"expires_at"`
}
