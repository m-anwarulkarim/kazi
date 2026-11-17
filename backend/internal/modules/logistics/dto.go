package logistics

import "github.com/google/uuid"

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
	OTP     string    `json:"otp" validate:"required,len=4"`
}

type CourierWebhookPayload struct {
	ConsignmentID string  `json:"consignment_id"`
	TrackingCode  string  `json:"tracking_code"`
	Status        string  `json:"status"`
	CODAmount     float64 `json:"cod_amount"`
}

type EarningsSummary struct {
	TodayEarnings    int64 `json:"today_earnings"`
	TodayDeliveries  int   `json:"today_deliveries"`
	TodayTips        int64 `json:"today_tips"`
	WeekEarnings     int64 `json:"week_earnings"`
	WeekDeliveries   int   `json:"week_deliveries"`
	MonthEarnings    int64 `json:"month_earnings"`
	MonthDeliveries  int   `json:"month_deliveries"`
	PendingPayout    int64 `json:"pending_payout"`
}

type UpdateDriverProfileRequest struct {
	VehicleType     string `json:"vehicle_type,omitempty"`
	VehicleNumber   string `json:"vehicle_number,omitempty"`
	LicenseNumber   string `json:"license_number,omitempty"`
	EmergencyName   string `json:"emergency_name,omitempty"`
	EmergencyPhone  string `json:"emergency_phone,omitempty"`
	AvatarURL       string `json:"avatar_url,omitempty"`
}
