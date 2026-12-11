package logistics

import (
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
)

// ── Onboarding ──────────────────────────────────────────────────────

type SubmitOnboardingRequest struct {
	VehicleType   string `json:"vehicle_type" validate:"required"`
	VehicleNumber string `json:"vehicle_number,omitempty"`
	LicenseNumber string `json:"license_number,omitempty"`
	LicenseExpiry string `json:"license_expiry,omitempty"` // YYYY-MM-DD
	NIDNumber     string `json:"nid_number,omitempty"`
	CityID        string `json:"city_id,omitempty"`
}

type UploadOnboardingDocRequest struct {
	DocType string `json:"doc_type" validate:"required"`
	FileURL string `json:"file_url" validate:"required"`
}

type ReviewOnboardingRequest struct {
	ApplicationID string `json:"application_id" validate:"required,uuid"`
	Action        string `json:"action" validate:"required,oneof=approve reject under_review request_changes"`
	Reason        string `json:"reason,omitempty"`
	Force         bool   `json:"force,omitempty"`
	NIDVerified   bool   `json:"nid_verified,omitempty"`
}

type AdminUpdateRiderAppRequest struct {
	FullName        *string                `json:"full_name,omitempty"`
	Phone           *string                `json:"phone,omitempty"`
	Email           *string                `json:"email,omitempty"`
	CountryID       *string                `json:"country_id,omitempty"`
	CountryCode     *string                `json:"country_code,omitempty"`
	VehicleType     *string                `json:"vehicle_type,omitempty"`
	VehicleNumber   *string                `json:"vehicle_number,omitempty"`
	VehicleBrand    *string                `json:"vehicle_brand,omitempty"`
	VehicleModel    *string                `json:"vehicle_model,omitempty"`
	VehicleColor    *string                `json:"vehicle_color,omitempty"`
	LicenseNumber   *string                `json:"license_number,omitempty"`
	LicenseExpiry   *string                `json:"license_expiry,omitempty"`
	NIDNumber       *string                `json:"nid_number,omitempty"`
	NIDVerified     *bool                  `json:"nid_verified,omitempty"`
	CityID          *string                `json:"city_id,omitempty"`
	CityName        *string                `json:"city_name,omitempty"`
	HomeZoneID      *string                `json:"home_zone_id,omitempty"`
	FleetType       *string                `json:"fleet_type,omitempty"`
	MerchantID      *string                `json:"merchant_id,omitempty"`
	MaxWeightKg     *float64               `json:"max_weight_kg,omitempty"`
	Address         *string                `json:"address,omitempty"`
	Landmark        *string                `json:"landmark,omitempty"`
	Postcode        *string                `json:"postcode,omitempty"`
	BaseLat         *float64               `json:"base_lat,omitempty"`
	BaseLng         *float64               `json:"base_lng,omitempty"`
	BaseRadiusM     *int                   `json:"base_radius_m,omitempty"`
	SOSContactName  *string                `json:"sos_contact_name,omitempty"`
	SOSContactPhone *string                `json:"sos_contact_phone,omitempty"`
	BankAccount     map[string]interface{} `json:"bank_account,omitempty"`
	AvatarURL       *string                `json:"avatar_url,omitempty"`
	NIDFrontURL     *string                `json:"nid_front_url,omitempty"`
	NIDBackURL      *string                `json:"nid_back_url,omitempty"`
	LicenseURL      *string                `json:"license_url,omitempty"`
	LicenseBackURL  *string                `json:"license_back_url,omitempty"`
	VehiclePhotoURL *string                `json:"vehicle_photo_url,omitempty"`
	SelfieURL       *string                `json:"selfie_url,omitempty"`
	EditReason      *string                `json:"edit_reason,omitempty"`
}

type DriverOnboardingStatusResponse struct {
	models.DriverOnboardingApplication
	MissingDocuments []string `json:"missing"`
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
	PeakStartHour *int16     `json:"peak_start_hour,omitempty"`
	PeakEndHour   *int16     `json:"peak_end_hour,omitempty"`
	EndsAt        *time.Time `json:"ends_at,omitempty"`
}

type ClaimIncentiveResponse struct {
	RuleID      uuid.UUID `json:"rule_id"`
	BonusAmount int64     `json:"bonus_amount"`
	NewBalance  int64     `json:"new_balance"`
	Message     string    `json:"message"`
}

// ── Cashout ─────────────────────────────────────────────────────────

type DriverPayoutAccount struct {
	DefaultMethod     string `json:"default_method,omitempty"`
	BkashNumber       string `json:"bkash_number,omitempty"`
	NagadNumber       string `json:"nagad_number,omitempty"`
	RocketNumber      string `json:"rocket_number,omitempty"`
	BankName          string `json:"bank_name,omitempty"`
	BankBranch        string `json:"bank_branch,omitempty"`
	BankAccountNumber string `json:"bank_account_number,omitempty"`
	BankAccountName   string `json:"bank_account_name,omitempty"`
	RoutingNumber     string `json:"routing_number,omitempty"`
}

type RequestCashoutRequest struct {
	Amount        int64  `json:"amount" validate:"required,min=5000"`
	Method        string `json:"method" validate:"required,oneof=bkash nagad rocket bank wallet"`
	AccountNumber string `json:"account_number"`
	AccountName   string `json:"account_name,omitempty"`
	BankName      string `json:"bank_name,omitempty"`
	SaveAccount   bool   `json:"save_account,omitempty"`

	IdempotencyKey string `json:"-"`
}

type CashoutSummary struct {
	AvailableBalance   int64                `json:"available_balance"`
	PendingCashouts    int64                `json:"pending_cashouts"`
	PendingCount       int64                `json:"pending_count"`
	TotalCashedOut     int64                `json:"total_cashed_out"`
	TotalEarnings      int64                `json:"total_earnings"`
	WalletBalance      int64                `json:"wallet_balance"`
	MinCashout         int64                `json:"min_cashout"`
	MaxDailyCashout    int64                `json:"max_daily_cashout"`
	TodayCashedOut     int64                `json:"today_cashed_out"`
	CashHeld           int64                `json:"cash_held"`
	CashNetted         int64                `json:"cash_netted"`
	DepositRequired    int64                `json:"deposit_required"`
	CashLimit          int64                `json:"cash_limit"`
	CashRemaining      int64                `json:"cash_remaining"`
	CashUsedPct        int                  `json:"cash_used_pct"`
	CashLevel          string               `json:"cash_level"`
	SavedPayoutAccount *DriverPayoutAccount `json:"saved_payout_account,omitempty"`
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
	Sequence     int    `json:"sequence"`
	OrderID      string `json:"order_id"`
	OrderNumber  string `json:"order_number"`
	DeliveryAddr string `json:"delivery_address"`
	Status       string `json:"status"`
}

type UpdateBatchItemRequest struct {
	Status string `json:"status" validate:"required,oneof=picked_up delivered skipped"`
}

// ── Heatmap ─────────────────────────────────────────────────────────

type HeatmapPoint struct {
	ZoneID              string  `json:"zone_id,omitempty"`
	Latitude            float64 `json:"lat"`
	Longitude           float64 `json:"lng"`
	ZoneName            string  `json:"zone_name,omitempty"`
	DemandScore         float64 `json:"demand_score"`
	DemandLevel         string  `json:"demand_level,omitempty"` // high, medium, low
	ActiveOrders        int     `json:"active_orders"`
	ActiveDrivers       int     `json:"active_drivers"`
	SurgeMultiplier     float64 `json:"surge_multiplier"`
	IsSurgeActive       bool    `json:"is_surge_active"`
	DistanceKm          float64 `json:"distance_km,omitempty"`
	EstimatedWaitMin    int     `json:"estimated_wait_min,omitempty"`
	RecommendedAction   string  `json:"recommended_action,omitempty"`
	RecommendedActionBn string  `json:"recommended_action_bn,omitempty"`
}

// ── Shift Booking ───────────────────────────────────────────────────

type ShiftSlotResponse struct {
	ID                 uuid.UUID  `json:"id"`
	ZoneID             *uuid.UUID `json:"zone_id,omitempty"`
	ZoneName           string     `json:"zone_name"`
	ShiftDate          string     `json:"shift_date"` // YYYY-MM-DD (BST)
	DayKey             string     `json:"day_key"`    // today | tomorrow
	Title              string     `json:"title"`
	TitleBn            string     `json:"title_bn"`
	StartTime          string     `json:"start_time"` // HH:MM
	EndTime            string     `json:"end_time"`   // HH:MM
	BonusAmount        int64      `json:"bonus_amount"`
	SurgeMultiplier    float64    `json:"surge_multiplier"`
	IsPeak             bool       `json:"is_peak"`
	MaxCapacity        int        `json:"max_capacity"`
	BookedCount        int        `json:"booked_count"`
	SpotsLeft          int        `json:"spots_left"`
	IsBooked           bool       `json:"is_booked"`
	BookingID          *uuid.UUID `json:"booking_id,omitempty"`
	BookingStatus      string     `json:"booking_status,omitempty"` // booked, cancellation_requested, cancellation_rejected
	CancellationReason *string    `json:"cancellation_reason,omitempty"`
}

type DriverShiftsOverview struct {
	Slots          []ShiftSlotResponse  `json:"slots"`
	BookedCount    int                  `json:"booked_count"`
	RecentSessions []models.DriverShift `json:"recent_sessions"`
}

type RequestShiftCancellationRequest struct {
	Reason string `json:"reason" validate:"required,min=3,max=500"`
}

type AdminShiftCancellationItem struct {
	BookingID               uuid.UUID  `json:"booking_id"`
	SlotID                  uuid.UUID  `json:"slot_id"`
	DriverID                uuid.UUID  `json:"driver_id"`
	DriverName              string     `json:"driver_name"`
	DriverPhone             string     `json:"driver_phone"`
	DriverAvatar            string     `json:"driver_avatar,omitempty"`
	VehicleType             string     `json:"vehicle_type,omitempty"`
	ShiftTitle              string     `json:"shift_title"`
	ShiftTitleBn            string     `json:"shift_title_bn"`
	ShiftDate               string     `json:"shift_date"`
	StartTime               string     `json:"start_time"`
	EndTime                 string     `json:"end_time"`
	ZoneName                string     `json:"zone_name"`
	BonusAmount             int64      `json:"bonus_amount"`
	Status                  string     `json:"status"` // cancellation_requested, cancelled, cancellation_rejected
	CancellationReason      string     `json:"cancellation_reason"`
	CancellationRequestedAt *time.Time `json:"cancellation_requested_at"`
	CancellationReviewedAt  *time.Time `json:"cancellation_reviewed_at,omitempty"`
	CancellationAdminNotes  string     `json:"cancellation_admin_notes,omitempty"`
}

type AdminReviewShiftCancellationRequest struct {
	Action string `json:"action" validate:"required,oneof=approve reject"`
	Notes  string `json:"notes,omitempty"`
}

type AdminShiftsOverviewResponse struct {
	TotalSlots           int                          `json:"total_slots"`
	ActiveBookings       int                          `json:"active_bookings"`
	PendingCancellations int                          `json:"pending_cancellations"`
	Slots                []ShiftSlotResponse          `json:"slots"`
	PendingRequests      []AdminShiftCancellationItem `json:"pending_requests"`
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
	EstimatedMinutes   int     `json:"estimated_minutes"`
	DistanceKm         float64 `json:"distance_km"`
	RoadDistanceKm     float64 `json:"road_distance_km"`
	SurgeMultiplier    float64 `json:"surge_multiplier"`
	TrafficFactor      float64 `json:"traffic_factor"`
	TrafficLevel       string  `json:"traffic_level"`         // low, moderate, heavy
	TrafficLabel       string  `json:"traffic_label"`         // Smooth Traffic, Moderate Traffic, Heavy Traffic
	TrafficLabelBn     string  `json:"traffic_label_bn"`      // Localized traffic label
	ArrivalTime        string  `json:"arrival_time"`          // e.g. "09:42 PM"
	OptimalRouteHint   string  `json:"optimal_route_hint"`    // English hint
	OptimalRouteHintBn string  `json:"optimal_route_hint_bn"` // Bengali hint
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
	ExpectedFare   *int64  `json:"expected_fare,omitempty"`
	CustomerName   string  `json:"customer_name,omitempty"`
	CustomerPhone  string  `json:"customer_phone,omitempty"`
}

type RideFareEstimate struct {
	BaseFare         int64   `json:"base_fare"`
	DistanceFare     int64   `json:"distance_fare"`
	SurgeMultiplier  float64 `json:"surge_multiplier"`
	TotalFare        int64   `json:"total_fare"`
	EstimatedMinutes int     `json:"estimated_minutes"`
	DistanceKm       float64 `json:"distance_km"`
}

type RideStatusUpdate struct {
	Status     string `json:"status" validate:"required,oneof=accepted driver_arriving in_progress completed cancelled"`
	PIN        string `json:"pin,omitempty"`
	Reason     string `json:"reason,omitempty"`
	CancelTrip bool   `json:"cancel_trip,omitempty"`
}

type CancelRideRequest struct {
	Reason     string `json:"reason,omitempty"`
	CancelTrip bool   `json:"cancel_trip,omitempty"`
}

type RateRideRequest struct {
	Rating  int16  `json:"rating" validate:"required,min=1,max=5"`
	Comment string `json:"comment,omitempty"`
}

type GeocodeLocation struct {
	DisplayName string  `json:"display_name"`
	HouseNumber string  `json:"house_number,omitempty"`
	Road        string  `json:"road,omitempty"`
	Suburb      string  `json:"suburb,omitempty"`
	City        string  `json:"city,omitempty"`
	Postcode    string  `json:"postcode,omitempty"`
	CountryCode string  `json:"country_code,omitempty"`
	Lat         float64 `json:"lat"`
	Lng         float64 `json:"lng"`
}

type ReverseGeocodeResult struct {
	Address     string  `json:"address"`
	HouseNumber string  `json:"house_number,omitempty"`
	Road        string  `json:"road,omitempty"`
	Suburb      string  `json:"suburb,omitempty"`
	City        string  `json:"city,omitempty"`
	Postcode    string  `json:"postcode,omitempty"`
	CountryCode string  `json:"country_code,omitempty"`
	CountryName string  `json:"country_name,omitempty"`
	Lat         float64 `json:"lat"`
	Lng         float64 `json:"lng"`
}
