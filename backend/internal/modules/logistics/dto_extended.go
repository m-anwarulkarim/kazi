package logistics

import (
	"time"

	"github.com/google/uuid"
)

// ── Onboarding ──────────────────────────────────────────────────────

type SubmitOnboardingRequest struct {
	VehicleType   string `json:"vehicle_type" validate:"required,oneof=bicycle motorcycle car van truck ev_bike ev_car"`
	VehicleNumber string `json:"vehicle_number,omitempty"`
	LicenseNumber string `json:"license_number,omitempty"`
	NIDNumber     string `json:"nid_number,omitempty"`
	CityID        string `json:"city_id,omitempty"`
}

type UploadOnboardingDocRequest struct {
	DocType string `json:"doc_type" validate:"required,oneof=nid_front nid_back license vehicle_photo selfie"`
	FileURL string `json:"file_url" validate:"required"`
}

type ReviewOnboardingRequest struct {
	ApplicationID string `json:"application_id" validate:"required,uuid"`
	Action        string `json:"action" validate:"required,oneof=approve reject"`
	Reason        string `json:"reason,omitempty"`
}

// ── SOS ─────────────────────────────────────────────────────────────

type TriggerSOSRequest struct {
	Latitude    float64 `json:"latitude" validate:"required"`
	Longitude   float64 `json:"longitude" validate:"required"`
	SOSType     string  `json:"sos_type" validate:"required,oneof=emergency accident harassment vehicle_breakdown other"`
	Description string  `json:"description,omitempty"`
	OrderID     string  `json:"order_id,omitempty"`
}

type ResolveSOSRequest struct {
	SOSID  string `json:"sos_id" validate:"required,uuid"`
	Status string `json:"status" validate:"required,oneof=resolved false_alarm"`
}

// ── Incentives ──────────────────────────────────────────────────────

type IncentiveWithProgress struct {
	ID            uuid.UUID  `json:"id"`
	Name          string     `json:"name"`
	Description   *string    `json:"description,omitempty"`
	IncentiveType string     `json:"incentive_type"`
	TargetValue   int        `json:"target_value"`
	BonusAmount   int64      `json:"bonus_amount"`
	Period        string     `json:"period"`
	CurrentValue  int        `json:"current_value"`
	IsCompleted   bool       `json:"is_completed"`
	BonusPaid     bool       `json:"bonus_paid"`
	EndsAt        *time.Time `json:"ends_at,omitempty"`
}

// ── Cashout ─────────────────────────────────────────────────────────

type RequestCashoutRequest struct {
	Amount        int64  `json:"amount" validate:"required,min=5000"`
	Method        string `json:"method" validate:"required,oneof=bkash nagad bank wallet"`
	AccountNumber string `json:"account_number" validate:"required,min=5"`
	AccountName   string `json:"account_name,omitempty"`
}

type CashoutSummary struct {
	AvailableBalance int64 `json:"available_balance"`
	PendingCashouts  int64 `json:"pending_cashouts"`
	TotalCashedOut   int64 `json:"total_cashed_out"`
}

// ── Batch Orders ────────────────────────────────────────────────────

type CreateBatchRequest struct {
	OrderIDs []string `json:"order_ids" validate:"required,min=2,max=5"`
}

type BatchOrderResponse struct {
	BatchID     uuid.UUID         `json:"batch_id"`
	Status      string            `json:"status"`
	TotalOrders int               `json:"total_orders"`
	Items       []BatchItemDetail `json:"items"`
}

type BatchItemDetail struct {
	Sequence       int    `json:"sequence"`
	OrderID        string `json:"order_id"`
	OrderNumber    string `json:"order_number"`
	DeliveryAddr   string `json:"delivery_address"`
	Status         string `json:"status"`
}

type UpdateBatchItemRequest struct {
	Status string `json:"status" validate:"required,oneof=picked_up delivered skipped"`
}

// ── Heatmap ─────────────────────────────────────────────────────────

type HeatmapPoint struct {
	Latitude          float64 `json:"lat"`
	Longitude         float64 `json:"lng"`
	ZoneName          string  `json:"zone_name,omitempty"`
	DemandScore       float64 `json:"demand_score"`
	DemandLevel       string  `json:"demand_level,omitempty"` // high, medium, low
	ActiveOrders      int     `json:"active_orders"`
	ActiveDrivers     int     `json:"active_drivers"`
	SurgeMultiplier   float64 `json:"surge_multiplier"`
	DistanceKm        float64 `json:"distance_km,omitempty"`
	EstimatedWaitMin  int     `json:"estimated_wait_min,omitempty"`
	RecommendedAction string  `json:"recommended_action,omitempty"`
}

// ── Smart Dispatch ──────────────────────────────────────────────────

type SmartDispatchCandidate struct {
	DriverID        uuid.UUID `json:"driver_id"`
	DistanceKm      float64   `json:"distance_km"`
	RatingAvg       float64   `json:"rating_avg"`
	TotalDeliveries int       `json:"total_deliveries"`
	Score           float64   `json:"score"`
}

// ── Dynamic ETA ─────────────────────────────────────────────────────

type ETAResponse struct {
	EstimatedMinutes int     `json:"estimated_minutes"`
	DistanceKm       float64 `json:"distance_km"`
	RoadDistanceKm   float64 `json:"road_distance_km"`
	SurgeMultiplier  float64 `json:"surge_multiplier"`
	TrafficFactor    float64 `json:"traffic_factor"`
	TrafficLevel     string  `json:"traffic_level"`    // low, moderate, heavy
	TrafficLabelBn   string  `json:"traffic_label_bn"` // স্বাভাবিক ট্রাফিক, মাঝারি যানজট, তীব্র যানজট
	ArrivalTime      string  `json:"arrival_time"`     // e.g. "09:42 PM"
	OptimalRouteHint string  `json:"optimal_route_hint"`
}

// ── Ride-hailing ────────────────────────────────────────────────────

type RequestRideRequest struct {
	VehicleType    string  `json:"vehicle_type" validate:"required,oneof=bike car shuttle premium"`
	PickupLat      float64 `json:"pickup_lat" validate:"required"`
	PickupLng      float64 `json:"pickup_lng" validate:"required"`
	PickupAddress  string  `json:"pickup_address,omitempty"`
	DropoffLat     float64 `json:"dropoff_lat" validate:"required"`
	DropoffLng     float64 `json:"dropoff_lng" validate:"required"`
	DropoffAddress string  `json:"dropoff_address,omitempty"`
	PaymentMethod  string  `json:"payment_method,omitempty"`
}

type RideFareEstimate struct {
	BaseFare        int64   `json:"base_fare"`
	DistanceFare    int64   `json:"distance_fare"`
	SurgeMultiplier float64 `json:"surge_multiplier"`
	TotalFare       int64   `json:"total_fare"`
	EstimatedMinutes int    `json:"estimated_minutes"`
	DistanceKm      float64 `json:"distance_km"`
}

type RideStatusUpdate struct {
	Status string `json:"status" validate:"required,oneof=accepted driver_arriving in_progress completed cancelled"`
	PIN    string `json:"pin,omitempty"`
	Reason string `json:"reason,omitempty"`
}

type CancelRideRequest struct {
	Reason string `json:"reason,omitempty"`
}

type RateRideRequest struct {
	Rating int16  `json:"rating" validate:"required,min=1,max=5"`
}
