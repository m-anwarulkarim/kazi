package logistics

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/events"
	"github.com/kazi/delivery-platform/internal/events/handlers"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/modules/finance"
	"github.com/kazi/delivery-platform/internal/modules/notification"
	"github.com/kazi/delivery-platform/internal/modules/order"
	"github.com/kazi/delivery-platform/internal/payment/bkash"
	"github.com/kazi/delivery-platform/internal/payment/sslcommerz"
	"github.com/kazi/delivery-platform/internal/push"
	"github.com/kazi/delivery-platform/internal/shared/phone"
	"github.com/nats-io/nats.go"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type LogisticsService interface {
	// Core driver
	GetDriverByUserID(ctx context.Context, userID uuid.UUID) (*models.Driver, error)
	// UpdateDriverLocation records a GPS ping and reports whether the driver is still inside
	// their currently assigned zone (driverZoneID, from the caller's already-loaded driver row -
	// nil if the driver has no primary zone). insideAssignedZone is true whenever no zone is
	// assigned at all (unrestricted, same semantics as CheckDriverZone's own "no_zone_assigned"),
	// and fails open (true) on any lookup error, so a DB hiccup never blocks a GPS heartbeat.
	UpdateDriverLocation(ctx context.Context, driverID uuid.UUID, driverZoneID *uuid.UUID, lat, lng float64) (insideAssignedZone bool, resolvedZoneID *uuid.UUID, err error)
	ToggleDuty(ctx context.Context, driverID uuid.UUID, isOnline bool) error
	// AutoOfflineStaleDrivers offlines every driver whose GPS has gone silent for staleAfter,
	// closing their open shift and clearing their cached live location, same as a manual
	// "go offline" would. Meant to be called on a periodic worker ticker.
	AutoOfflineStaleDrivers(ctx context.Context, staleAfter time.Duration) (int, error)
	FindNearbyDrivers(ctx context.Context, lat, lng float64, radiusKm float64, limit int) ([]NearbyDriver, error)
	VerifyHandover(ctx context.Context, callerUserID uuid.UUID, callerRole string, orderID uuid.UUID, pin string) error
	VerifyDelivery(ctx context.Context, callerUserID uuid.UUID, callerRole string, orderID uuid.UUID, otp string) error
	ArrivedAtRestaurant(ctx context.Context, callerUserID uuid.UUID, callerRole string, orderID uuid.UUID, lat, lng *float64) (*ArrivedAtRestaurantResponse, error)
	GetDriverOrders(ctx context.Context, driverID uuid.UUID) ([]DriverOrderDTO, error)
	GetAvailableOrders(ctx context.Context, countryID, zoneID *uuid.UUID, lat, lng float64, radiusKm float64) ([]AvailableOrderDTO, error)
	AcceptDeliveryJob(ctx context.Context, driverID uuid.UUID, orderID uuid.UUID) error
	GetDriverEarnings(ctx context.Context, driverID uuid.UUID) (*EarningsSummary, error)
	GetDriverEarningsLedger(ctx context.Context, driverID uuid.UUID, category, period string, limit, offset int) (*EarningsLedgerResponse, error)
	GetDriverDeliveryHistory(ctx context.Context, driverID uuid.UUID, limit, offset int) ([]models.Order, error)
	AutoAssignDriver(ctx context.Context, orderID uuid.UUID, lat, lng float64) error
	UpdateDriverProfile(ctx context.Context, driverID uuid.UUID, req *UpdateDriverProfileRequest) (*models.Driver, error)

	// Shift Scheduling & Bookings
	GetDriverShiftsOverview(ctx context.Context, driverID uuid.UUID) (*DriverShiftsOverview, error)
	BookDriverShift(ctx context.Context, driverID, slotID uuid.UUID) (*ShiftSlotResponse, error)
	RequestDriverShiftCancellation(ctx context.Context, driverID, slotID uuid.UUID, reason string) error
	CancelDriverShift(ctx context.Context, driverID, slotID uuid.UUID) error
	AdminListShiftCancellations(ctx context.Context, status string) ([]AdminShiftCancellationItem, error)
	AdminReviewShiftCancellation(ctx context.Context, bookingID, adminUserID uuid.UUID, approve bool, notes string) (*AdminShiftCancellationItem, error)
	AdminGetShiftsOverview(ctx context.Context) (*AdminShiftsOverviewResponse, error)

	// Onboarding
	SubmitOnboarding(ctx context.Context, userID uuid.UUID, req *SubmitOnboardingRequest) (*models.DriverOnboardingApplication, error)
	UpdateOnboarding(ctx context.Context, userID uuid.UUID, req *SubmitOnboardingRequest) (*models.DriverOnboardingApplication, error)
	UploadOnboardingDoc(ctx context.Context, userID uuid.UUID, req *UploadOnboardingDocRequest) (*models.DriverOnboardingApplication, error)
	SubmitOnboardingForReview(ctx context.Context, userID uuid.UUID) (*models.DriverOnboardingApplication, error)
	GetOnboardingStatus(ctx context.Context, userID uuid.UUID) (*models.DriverOnboardingApplication, error)
	GetOnboardingAuditLogs(ctx context.Context, userID uuid.UUID) ([]models.OnboardingAuditLog, error)
	ListOnboardingApplications(ctx context.Context, statusFilter string, limit, offset int) ([]models.DriverOnboardingApplication, int64, error)
	GetOnboardingApplicationByID(ctx context.Context, appID uuid.UUID) (*models.DriverOnboardingApplication, error)
	AdminUpdateOnboardingApplication(ctx context.Context, appID, adminID uuid.UUID, req *AdminUpdateRiderAppRequest) (*models.DriverOnboardingApplication, error)
	GetOnboardingAuditLogsByAppID(ctx context.Context, appID uuid.UUID) ([]models.OnboardingAuditLog, error)
	ReviewOnboarding(ctx context.Context, reviewerID uuid.UUID, req *ReviewOnboardingRequest) error
	ListActiveCities(ctx context.Context, countryID *uuid.UUID) ([]models.City, error)
	SetNotificationService(notifSvc notification.NotificationService)

	// SOS
	TriggerSOS(ctx context.Context, driverID uuid.UUID, req *TriggerSOSRequest) (*models.DriverSOSEvent, error)
	ResolveSOSEvent(ctx context.Context, callerUserID uuid.UUID, callerRole string, sosID uuid.UUID, status string) error
	GetActiveSOSEvents(ctx context.Context) ([]models.DriverSOSEvent, error)
	GetActiveSOSByDriver(ctx context.Context, driverID uuid.UUID) (*models.DriverSOSEvent, error)
	GetDriverSOSHistory(ctx context.Context, driverID uuid.UUID) ([]models.DriverSOSEvent, error)

	// Emergency Handover & Relay
	InitiateEmergencyHandover(ctx context.Context, driverID uuid.UUID, req *InitiateEmergencyHandoverRequest) (*models.EmergencyOrderHandover, error)
	GetActiveEmergencyHandover(ctx context.Context, driverID uuid.UUID, orderID uuid.UUID) (*models.EmergencyOrderHandover, error)
	AcceptEmergencyHandover(ctx context.Context, claimingDriverID uuid.UUID, req *AcceptEmergencyHandoverRequest) (*models.Order, error)
	ListAvailableEmergencyRescues(ctx context.Context, driverID uuid.UUID, countryID *uuid.UUID, lat, lng float64) ([]EmergencyRescueDTO, error)
	CancelEmergencyHandover(ctx context.Context, driverID uuid.UUID, handoverID uuid.UUID) error

	// Incentives
	GetDriverIncentives(ctx context.Context, driverID uuid.UUID) ([]IncentiveWithProgress, error)
	IncrementIncentiveProgress(ctx context.Context, driverID uuid.UUID, incentiveType string)
	RecordTripIncentives(ctx context.Context, driverID uuid.UUID, earnedPaisa int64)
	ClaimIncentiveBonus(ctx context.Context, driverID, ruleID uuid.UUID) (*ClaimIncentiveResponse, error)

	// Cashout & Payout Accounts
	RequestCashout(ctx context.Context, driverID uuid.UUID, req *RequestCashoutRequest) (*models.DriverCashoutRequest, error)
	CancelCashout(ctx context.Context, driverID, cashoutID uuid.UUID) error
	GetCashoutSummary(ctx context.Context, driverID uuid.UUID) (*CashoutSummary, error)
	GetCashoutHistory(ctx context.Context, driverID uuid.UUID, statusFilter string, limit int) ([]models.DriverCashoutRequest, error)
	GetRiderStatement(ctx context.Context, driverID uuid.UUID, from, to time.Time) (*finance.RiderStatement, error)
	GetPayoutAccounts(ctx context.Context, driverID uuid.UUID) (*DriverPayoutAccount, error)
	UpdatePayoutAccounts(ctx context.Context, driverID uuid.UUID, req *DriverPayoutAccount) (*DriverPayoutAccount, error)
	GetEarningsLedger(ctx context.Context, driverID uuid.UUID, earningType string, limit int) ([]models.DriverEarning, error)

	// Batch delivery
	CreateBatchDelivery(ctx context.Context, driverID uuid.UUID, req *CreateBatchRequest) (*models.BatchDeliveryGroup, error)
	GetActiveBatch(ctx context.Context, driverID uuid.UUID) (*models.BatchDeliveryGroup, error)
	UpdateBatchItem(ctx context.Context, driverID, itemID uuid.UUID, status string) error
	CompleteBatch(ctx context.Context, driverID, batchID uuid.UUID) error

	// Heatmap
	GetDemandHeatmap(ctx context.Context, cityID *uuid.UUID) ([]HeatmapPoint, error)
	RefreshHeatmap(ctx context.Context) error

	// Smart dispatch
	SmartDispatch(ctx context.Context, orderID uuid.UUID, lat, lng float64) error
	GetDispatchCandidates(ctx context.Context, lat, lng float64) ([]SmartDispatchCandidate, error)

	// Offer-based dispatch (Part 2)
	SmartDispatchWithOffer(ctx context.Context, orderID uuid.UUID, merchantLat, merchantLng float64) (*DispatchOffer, error)
	RespondToDispatchOffer(ctx context.Context, offerID uuid.UUID, driverID uuid.UUID, accept bool, reason string) error
	GetPendingDispatchOffer(ctx context.Context, driverID uuid.UUID) (*DispatchOffer, error)
	CalculateDispatchRingTime(ctx context.Context, orderConfirmedAt time.Time, prepMinutes int, merchantLat, merchantLng float64) (*DispatchTiming, error)
	CalculateCompositeETA(ctx context.Context, prepMinutes int, merchantLat, merchantLng, customerLat, customerLng float64, driverLat, driverLng *float64) (*CompositeETA, error)

	// ETA & Geocode
	CalculateETA(ctx context.Context, fromLat, fromLng, toLat, toLng float64) (*ETAResponse, error)
	GeocodeSearch(ctx context.Context, query string, lat, lng *float64, lang, countryCode string) ([]GeocodeLocation, error)
	ReverseGeocode(ctx context.Context, lat, lng float64, lang string) (*ReverseGeocodeResult, error)

	// Ride-hailing (Customer + Driver End-to-End)
	RequestRide(ctx context.Context, riderID uuid.UUID, req *RequestRideRequest) (*models.RideTrip, error)
	GetRideEstimate(ctx context.Context, req *RequestRideRequest) (*RideFareEstimate, error)
	GetRideByID(ctx context.Context, rideID, requesterUserID uuid.UUID) (*models.RideTrip, error)
	UpdateRideStatus(ctx context.Context, rideID uuid.UUID, req *RideStatusUpdate, updaterUserID uuid.UUID) (*models.RideTrip, error)
	GetActiveRide(ctx context.Context, riderID uuid.UUID) (*models.RideTrip, error)
	GetRiderTrips(ctx context.Context, riderID uuid.UUID, limit, offset int) ([]models.RideTrip, error)
	RateRide(ctx context.Context, rideID uuid.UUID, rating int16, comment string, raterUserID uuid.UUID) error
	GetDriverReviews(ctx context.Context, driverID uuid.UUID, limit, offset int) ([]DriverReviewItem, int64, error)

	// Driver Ride-hailing Console
	GetAvailableRides(ctx context.Context, driverID uuid.UUID) ([]models.RideTrip, error)
	GetDriverActiveRide(ctx context.Context, driverID uuid.UUID) (*models.RideTrip, error)
	AcceptRide(ctx context.Context, driverID, rideID uuid.UUID) (*models.RideTrip, error)
	GetDriverRideHistory(ctx context.Context, driverID uuid.UUID, limit, offset int) ([]models.RideTrip, error)

	// Push Notifications
	SetPusher(p push.Sender)
	SetStorageBaseURL(base string)
	SetNotifier(n *handlers.Notifier)
	SetReferralService(r ReferralQualifier)
	SetTrackingHub(h TrackingHub)

	// Rider zone restriction + surge-assist
	CheckDriverZone(ctx context.Context, driverID uuid.UUID, lat, lng float64) (*ZoneCheckResult, error)
	SweepDriverZoneViolations(ctx context.Context) (int, error)
	RunSurgeDetection(ctx context.Context) error
	RunReturnPointRebalance(ctx context.Context) error
	SetNATS(nc *nats.Conn)
	SetBKashClient(cli bkash.Client)
	SetSSLClient(cli sslcommerz.Client)

	// Delivery Time Extension & Customer Arrival Proximity Alert
	ExtendOrderTime(ctx context.Context, orderID, driverUserID uuid.UUID, req *ExtendOrderTimeRequest) (*models.Order, error)
	SetArrivalAlertMinutes(ctx context.Context, orderID, driverUserID uuid.UUID, minutes int) error
	TriggerArrivalAlert(ctx context.Context, orderID, driverUserID uuid.UUID) error
	AdminListTimeExtensions(ctx context.Context, limit, offset int) ([]OrderTimeExtensionItem, int64, error)
	AdminOverrideOrderETA(ctx context.Context, orderID, adminUserID uuid.UUID, req *AdminOverrideOrderETARequest) (*models.Order, error)

	// NID availability check (before submission, so the UI can warn the user early)
	CheckNIDTaken(ctx context.Context, userID uuid.UUID, nid string) (bool, error)

	// Ride Auto-Assign & Penalty
	IsAutoAssignEnabled(type_ string) bool
	AutoAssignRide(ctx context.Context, ride *models.RideTrip)
	AcceptRideOffer(ctx context.Context, driverID, rideID uuid.UUID) (*models.RideTrip, error)
	DeclineRideOffer(ctx context.Context, driverID, rideID uuid.UUID, reason string) error
	ProcessExpiredRideOffers(ctx context.Context)
	RecordPostAcceptCancelPenalty(ctx context.Context, driverID, rideID uuid.UUID, reason string)
	GetDriverPenalties(ctx context.Context, driverID uuid.UUID, limit int) ([]PenaltyRecord, error)

	// Kids SafeRide Platform
	CreateChildProfile(ctx context.Context, parentID uuid.UUID, req CreateChildProfileRequest) (*models.ChildProfile, error)
	ListChildProfiles(ctx context.Context, parentID uuid.UUID) ([]models.ChildProfile, error)
	GetChildProfile(ctx context.Context, parentID, childID uuid.UUID) (*models.ChildProfile, error)
	DeleteChildProfile(ctx context.Context, parentID, childID uuid.UUID) error
	AddAuthorizedGuardian(ctx context.Context, parentID, childID uuid.UUID, req AddAuthorizedGuardianRequest) (*models.AuthorizedGuardian, error)
	DeleteAuthorizedGuardian(ctx context.Context, parentID, guardianID uuid.UUID) error
	CreateRecurringKidsRide(ctx context.Context, parentID uuid.UUID, req CreateRecurringKidsRideRequest) (*models.RecurringKidsRide, error)
	ListRecurringKidsRides(ctx context.Context, parentID uuid.UUID) ([]models.RecurringKidsRide, error)
	ToggleRecurringKidsRide(ctx context.Context, parentID, scheduleID uuid.UUID, active bool) error
	RequestKidsRide(ctx context.Context, parentID uuid.UUID, req RequestKidsRideRequest) (*models.RideTrip, error)
	DriverVerifyCodeWord(ctx context.Context, driverID, rideID uuid.UUID, codeWord, startOTP string) error
	DriverUploadDropoffPhoto(ctx context.Context, driverID, rideID uuid.UUID, req DropoffPhotoRequest) (*models.RideTrip, error)
	AdminListKidsRidesLive(ctx context.Context) ([]KidsRideLiveMonitorItem, error)
	AdminCertifyDriver(ctx context.Context, adminID, driverID uuid.UUID, req DriverCareCertRequest) (*models.DriverCareCertification, error)
	IsChildProfilesEnabled(ctx context.Context) bool
	SetChildProfilesEnabled(ctx context.Context, enabled bool) error
}

type logisticsService struct {
	repo     LogisticsRepository
	db       *gorm.DB
	rdb      *redis.Client
	producer *events.Producer
	pusher   push.Sender
	notifSvc notification.NotificationService
	// nc is used to publish real-time rider location updates directly to the
	// tracking hub's NATS subscription (tracking.<orderID>) so WebSocket
	// clients receive LOCATION_UPDATE frames without going through Kafka.
	nc *nats.Conn
	// storageBase is STORAGE_PUBLIC_URL: onboarding documents must live under it.
	storageBase string
	// notifier sends admin alerts for zone-surge detection when automation is off.
	// Optional: nil in contexts that don't wire it (e.g. unit tests).
	notifier *handlers.Notifier
	// referral resolves pending referrals once a rider application is approved. Optional: nil in
	// contexts that don't wire it.
	referral ReferralQualifier
	// bkashClient/sslClient back instant rider cash-deposit payments (CreateCashDepositPaymentIntent).
	// Optional: nil in contexts that don't wire them (deposit-by-gateway is then unavailable, the
	// existing manual deposit-request flow is unaffected).
	bkashClient bkash.Client
	sslClient   sslcommerz.Client
	// trackingHub broadcasts WebSocket status updates to connected clients.
	// Optional: nil when not wired (status events still go through the event bus).
	trackingHub TrackingHub
}

// TrackingHub is the minimal surface logisticsService needs to push real-time WebSocket
// status updates to connected clients. Satisfied by *tracking.Hub.
type TrackingHub interface {
	BroadcastStatusChange(orderID uuid.UUID, newStatus, oldStatus string)
	BroadcastOrderEvent(orderID uuid.UUID, eventType, message string, data interface{})
}

// ReferralQualifier is the minimal surface logisticsService needs from the referral module
// (resolve a pending referral once a rider application is approved) — kept narrow so logistics
// doesn't depend on the full referral.ReferralService.
type ReferralQualifier interface {
	QualifyReferral(ctx context.Context, refereeUserID uuid.UUID, resolvedRole string) error
}

func NewLogisticsService(repo LogisticsRepository, db *gorm.DB, rdb *redis.Client, producer *events.Producer) LogisticsService {
	return &logisticsService{repo: repo, db: db, rdb: rdb, producer: producer}
}

func (s *logisticsService) SetTrackingHub(h TrackingHub) {
	s.trackingHub = h
}

func (s *logisticsService) SetReferralService(r ReferralQualifier) {
	s.referral = r
}

func (s *logisticsService) SetStorageBaseURL(base string) {
	s.storageBase = base
}

func (s *logisticsService) SetPusher(p push.Sender) {
	s.pusher = p
}

func (s *logisticsService) SetNotificationService(notifSvc notification.NotificationService) {
	s.notifSvc = notifSvc
}

func (s *logisticsService) SetNotifier(n *handlers.Notifier) {
	s.notifier = n
}

// SetNATS wires a NATS connection so driver location updates are forwarded
// directly to the tracking hub's real-time WebSocket room.
func (s *logisticsService) SetNATS(nc *nats.Conn) {
	s.nc = nc
}

// SetBKashClient/SetSSLClient wire the same gateway clients payment.paymentService uses, so a
// rider can pay their COD cash-in-hand debt directly (see rider_cash.go's InitiateCashDepositPayment).
func (s *logisticsService) SetBKashClient(cli bkash.Client) {
	s.bkashClient = cli
}

func (s *logisticsService) SetSSLClient(cli sslcommerz.Client) {
	s.sslClient = cli
}

func (s *logisticsService) GetDriverByUserID(ctx context.Context, userID uuid.UUID) (*models.Driver, error) {
	if managedDriverID, ok := middleware.GetManagedRiderID(ctx); ok {
		return s.repo.FindDriverByID(ctx, managedDriverID)
	}
	return s.repo.FindDriverByUserID(ctx, userID)
}

func (s *logisticsService) UpdateDriverLocation(ctx context.Context, driverID uuid.UUID, driverZoneID *uuid.UUID, lat, lng float64) (bool, *uuid.UUID, error) {
	if err := s.repo.UpdateDriverLocation(ctx, driverID, lat, lng); err != nil {
		return true, nil, err
	}
	insideAssignedZone, resolvedZoneID := s.zoneStatusForLocation(ctx, driverID, driverZoneID, lat, lng)

	if s.rdb != nil {
		_ = s.rdb.GeoAdd(ctx, "drivers:live_locations", &redis.GeoLocation{
			Name:      driverID.String(),
			Longitude: lng,
			Latitude:  lat,
		}).Err()
	}

	// Fetch the driver's current active order once so both Kafka and NATS
	// payloads can include the order ID.
	var activeOrderID string
	_ = s.db.WithContext(ctx).Raw(
		`SELECT id FROM orders
		 WHERE driver_id = ?
		   AND status NOT IN ('delivered','cancelled','refunded')
		 ORDER BY created_at DESC
		 LIMIT 1`,
		driverID,
	).Scan(&activeOrderID).Error

	if s.producer != nil {
		locPayload := events.DriverLocationPayload{
			DriverID: driverID.String(),
			OrderID:  activeOrderID,
			Lat:      lat,
			Lng:      lng,
		}
		_ = s.producer.Publish(ctx, events.TopicDriverLocationUpdated, driverID.String(), locPayload)
	}

	// Forward the location directly to the tracking hub's NATS room so
	// WebSocket clients watching the order receive a LOCATION_UPDATE frame
	// without waiting for the Kafka consumer round-trip.
	if s.nc != nil && activeOrderID != "" {
		type wsMsg struct {
			Type      string  `json:"type"`
			OrderID   string  `json:"order_id"`
			DriverLat float64 `json:"driver_lat"`
			DriverLng float64 `json:"driver_lng"`
			Timestamp int64   `json:"timestamp"`
		}
		data, err := json.Marshal(wsMsg{
			Type:      "LOCATION_UPDATE",
			OrderID:   activeOrderID,
			DriverLat: lat,
			DriverLng: lng,
			Timestamp: time.Now().UTC().Unix(),
		})
		if err == nil {
			_ = s.nc.Publish("tracking."+activeOrderID, data)
		}
	}

	// Automatic proximity arrival check
	if activeOrderID != "" {
		if aID, parseErr := uuid.Parse(activeOrderID); parseErr == nil {
			go s.checkAndSendArrivalAlertByProximity(context.Background(), aID, lat, lng)
		}
	}

	return insideAssignedZone, resolvedZoneID, nil
}

// zoneStatusForLocation is a hot-path-safe, read-only zone check for the live GPS heartbeat
// (UpdateDriverLocation above) - unlike CheckDriverZone (zone_check.go), it never logs
// violations, sends notifications, or checks overrides/surge; it's a single indexed ST_Contains
// query against the driver's primary zone (driverZoneID) plus any opt-in driver_zones rows, and
// deliberately fails open so it stays safe to run on every ping.
func (s *logisticsService) zoneStatusForLocation(ctx context.Context, driverID uuid.UUID, driverZoneID *uuid.UUID, lat, lng float64) (bool, *uuid.UUID) {
	if driverZoneID == nil {
		var assignedCount int64
		if err := s.db.WithContext(ctx).Table("driver_zones").Where("driver_id = ?", driverID).Count(&assignedCount).Error; err != nil {
			return true, nil
		}
		if assignedCount == 0 {
			return true, nil
		}
	}

	var row struct{ ZoneID *uuid.UUID }
	err := s.db.WithContext(ctx).Raw(`
		SELECT z.id AS zone_id FROM zones z
		WHERE z.is_active
		  AND (z.id = ? OR EXISTS (SELECT 1 FROM driver_zones dz WHERE dz.driver_id = ? AND dz.zone_id = z.id))
		  AND ST_Contains(z.boundary::geometry, ST_SetSRID(ST_MakePoint(?, ?), 4326))
		LIMIT 1`, driverZoneID, driverID, lng, lat).Scan(&row).Error
	if err != nil {
		return true, driverZoneID
	}
	if row.ZoneID != nil {
		return true, row.ZoneID
	}
	return false, driverZoneID
}

func (s *logisticsService) ToggleDuty(ctx context.Context, driverID uuid.UUID, isOnline bool) error {
	if err := s.repo.UpdateDriverOnlineStatus(ctx, driverID, isOnline); err != nil {
		return err
	}

	if isOnline {
		hasOpen, _ := s.repo.HasOpenDriverShift(ctx, driverID)
		if !hasOpen {
			_, _ = s.repo.StartDriverShift(ctx, driverID)
		}
	} else {
		_ = s.repo.CloseOpenDriverShifts(ctx, driverID)
		_, _ = ClearDriverPreAssignments(ctx, s.db, driverID)
		if s.rdb != nil {
			_ = s.rdb.ZRem(ctx, "drivers:live_locations", driverID.String()).Err()
		}
	}

	return nil
}

func (s *logisticsService) AutoOfflineStaleDrivers(ctx context.Context, staleAfter time.Duration) (int, error) {
	ids, err := s.repo.AutoOfflineStaleDrivers(ctx, staleAfter)
	if err != nil {
		return 0, err
	}
	for _, id := range ids {
		_ = s.repo.CloseOpenDriverShifts(ctx, id)
		_, _ = ClearDriverPreAssignments(ctx, s.db, id)
		if s.rdb != nil {
			_ = s.rdb.ZRem(ctx, "drivers:live_locations", id.String()).Err()
		}
	}
	return len(ids), nil
}

func (s *logisticsService) FindNearbyDrivers(ctx context.Context, lat, lng float64, radiusKm float64, limit int) ([]NearbyDriver, error) {
	return s.repo.FindAvailableDriversNear(ctx, lat, lng, radiusKm, limit)
}

func (s *logisticsService) verifyOrderDriverAccess(ctx context.Context, callerUserID uuid.UUID, callerRole string, o *models.Order) error {
	role := strings.ToLower(strings.TrimSpace(callerRole))
	if role == "admin" || role == "super_admin" {
		return nil
	}
	drv, err := s.repo.FindDriverByUserID(ctx, callerUserID)
	if err != nil || drv == nil {
		return errors.New("driver profile not found")
	}
	if o.DriverID == nil || *o.DriverID != drv.ID {
		return errors.New("you are not the assigned driver for this order")
	}
	return nil
}

func (s *logisticsService) VerifyHandover(ctx context.Context, callerUserID uuid.UUID, callerRole string, orderID uuid.UUID, pin string) error {
	var o models.Order
	if err := s.db.WithContext(ctx).First(&o, "id = ?", orderID).Error; err != nil {
		return errors.New("order not found")
	}
	if err := s.verifyOrderDriverAccess(ctx, callerUserID, callerRole, &o); err != nil {
		return err
	}
	switch o.Status {
	case order.StatusPickedUp, order.StatusOnTheWay:
		return errors.New("order has already been picked up")
	case order.StatusDelivered:
		return errors.New("order has already been delivered")
	case order.StatusCancelled, order.StatusRefunded:
		return errors.New("cannot pick up a cancelled order")
	}

	var meta order.OrderMetadata
	if len(o.Metadata) > 0 {
		_ = json.Unmarshal([]byte(o.Metadata), &meta)
	}
	expectedPin := strings.TrimSpace(meta.HandoverPIN)
	if expectedPin == "" {
		return errors.New("handover PIN is not configured for this order")
	}
	if expectedPin != strings.TrimSpace(pin) {
		return errors.New("invalid handover PIN")
	}

	now := time.Now().UTC()
	updates := map[string]interface{}{
		"status":       order.StatusPickedUp,
		"picked_up_at": now,
		"updated_at":   now,
	}

	// Recalculate live dropoff ETA now that food is actually handed over to the rider.
	recalcEta := s.recalcDropoffETAMinutes(ctx, o.ID, o.MerchantID, o.DriverID)
	if recalcEta > 0 {
		updates["estimated_delivery_time"] = recalcEta
	}

	if err := s.db.WithContext(ctx).Model(&models.Order{}).Where("id = ?", orderID).
		Updates(updates).Error; err != nil {
		return err
	}
	if o.DriverID != nil && *o.DriverID != uuid.Nil {
		etaForDriver := recalcEta
		if etaForDriver <= 0 && o.EstimatedDeliveryTime != nil && *o.EstimatedDeliveryTime > 0 {
			etaForDriver = *o.EstimatedDeliveryTime
		}
		_ = UpdateDriverActiveDropoffMeta(ctx, s.db, *o.DriverID, o.DropoffZoneID, etaForDriver)
	}

	actorRole := "driver"
	note := "Kitchen handover PIN verified by rider"
	_ = s.db.WithContext(ctx).Create(&models.OrderStatusHistory{
		OrderID:       orderID,
		Status:        order.StatusPickedUp,
		ChangedBy:     &callerUserID,
		ChangedByRole: &actorRole,
		Note:          &note,
		CreatedAt:     now,
	}).Error
	s.publishOrderStatus(ctx, &o, o.Status, order.StatusPickedUp)
	if s.trackingHub != nil {
		s.trackingHub.BroadcastStatusChange(orderID, order.StatusPickedUp, o.Status)
		if recalcEta > 0 {
			s.trackingHub.BroadcastOrderEvent(orderID, "ETA_UPDATED", "Dropoff ETA recalculated at pickup", map[string]interface{}{
				"estimated_delivery_time": recalcEta,
				"recalculated_at":         now.Format(time.RFC3339),
			})
		}
	}
	return nil
}

// recalcDropoffETAMinutes computes rider/merchant -> customer travel ETA in minutes.
func (s *logisticsService) recalcDropoffETAMinutes(ctx context.Context, orderID, merchantID uuid.UUID, driverID *uuid.UUID) int {
	if s.db == nil {
		return 0
	}
	var coords struct {
		CustLat float64 `gorm:"column:cust_lat"`
		CustLng float64 `gorm:"column:cust_lng"`
		MLat    float64 `gorm:"column:m_lat"`
		MLng    float64 `gorm:"column:m_lng"`
		DLat    float64 `gorm:"column:d_lat"`
		DLng    float64 `gorm:"column:d_lng"`
	}
	err := s.db.WithContext(ctx).Raw(`
		SELECT
			COALESCE(ST_Y(o.delivery_location::geometry), 0) AS cust_lat,
			COALESCE(ST_X(o.delivery_location::geometry), 0) AS cust_lng,
			COALESCE(ST_Y(m.location::geometry), 0) AS m_lat,
			COALESCE(ST_X(m.location::geometry), 0) AS m_lng,
			COALESCE(ST_Y(d.current_location::geometry), 0) AS d_lat,
			COALESCE(ST_X(d.current_location::geometry), 0) AS d_lng
		FROM orders o
		LEFT JOIN merchants m ON m.id = o.merchant_id
		LEFT JOIN drivers d ON d.id = ?
		WHERE o.id = ?`, driverID, orderID).Scan(&coords).Error
	if err != nil || (coords.CustLat == 0 && coords.CustLng == 0) {
		return 0
	}
	fromLat, fromLng := coords.DLat, coords.DLng
	if fromLat == 0 && fromLng == 0 {
		fromLat, fromLng = coords.MLat, coords.MLng
	}
	if fromLat == 0 && fromLng == 0 {
		return 0
	}
	if eta, err := s.CalculateETA(ctx, fromLat, fromLng, coords.CustLat, coords.CustLng); err == nil && eta != nil && eta.EstimatedMinutes > 0 {
		return eta.EstimatedMinutes
	}
	distKm := haversineDistance(fromLat, fromLng, coords.CustLat, coords.CustLng)
	mins := int(math.Ceil(distKm * 3.2))
	if mins < 3 {
		mins = 3
	}
	return mins
}

// maxRestaurantArrivalRadiusMeters is the maximum GPS distance allowed when a rider marks arrival at the restaurant.
const maxRestaurantArrivalRadiusMeters = 200.0

// ArrivedAtRestaurant verifies GPS proximity (<= 200m) to the restaurant and records the rider's arrival.
func (s *logisticsService) ArrivedAtRestaurant(ctx context.Context, callerUserID uuid.UUID, callerRole string, orderID uuid.UUID, lat, lng *float64) (*ArrivedAtRestaurantResponse, error) {
	var o models.Order
	if err := s.db.WithContext(ctx).First(&o, "id = ?", orderID).Error; err != nil {
		return nil, newRideError(http.StatusNotFound, "", "Order not found")
	}
	if err := s.verifyOrderDriverAccess(ctx, callerUserID, callerRole, &o); err != nil {
		return nil, newRideError(http.StatusForbidden, "", err.Error())
	}
	switch o.Status {
	case order.StatusConfirmed, order.StatusPreparing, order.StatusReady:
	case order.StatusPickedUp, order.StatusOnTheWay, order.StatusDelivered:
		return nil, newRideError(http.StatusConflict, "", "Order is already picked up or delivered")
	default:
		return nil, newRideError(http.StatusBadRequest, "", "Cannot mark arrived at restaurant in current status")
	}

	var locRow struct {
		MLat float64 `gorm:"column:m_lat"`
		MLng float64 `gorm:"column:m_lng"`
		DLat float64 `gorm:"column:d_lat"`
		DLng float64 `gorm:"column:d_lng"`
	}
	_ = s.db.WithContext(ctx).Raw(`
		SELECT
			COALESCE(ST_Y(m.location::geometry), 0) AS m_lat,
			COALESCE(ST_X(m.location::geometry), 0) AS m_lng,
			COALESCE(ST_Y(d.current_location::geometry), 0) AS d_lat,
			COALESCE(ST_X(d.current_location::geometry), 0) AS d_lng
		FROM orders o
		LEFT JOIN merchants m ON m.id = o.merchant_id
		LEFT JOIN drivers d ON d.id = o.driver_id
		WHERE o.id = ?`, orderID).Scan(&locRow).Error

	driverLat, driverLng := locRow.DLat, locRow.DLng
	if lat != nil && lng != nil && (*lat != 0 || *lng != 0) {
		driverLat = *lat
		driverLng = *lng
	}

	distMeters := 0
	if (locRow.MLat != 0 || locRow.MLng != 0) && (driverLat != 0 || driverLng != 0) {
		distKm := haversineDistance(driverLat, driverLng, locRow.MLat, locRow.MLng)
		distMeters = int(math.Round(distKm * 1000))
		if distKm*1000 > maxRestaurantArrivalRadiusMeters {
			return nil, newRideError(
				http.StatusUnprocessableEntity,
				"",
				fmt.Sprintf("You are %dm away from the restaurant; must be within 200m to confirm arrival", distMeters),
			)
		}
	}

	now := time.Now().UTC()
	nowStr := now.Format(time.RFC3339)

	metaMap := map[string]interface{}{}
	if len(o.Metadata) > 0 {
		_ = json.Unmarshal([]byte(o.Metadata), &metaMap)
	}
	metaMap["arrived_at_restaurant_at"] = nowStr
	metaMap["arrived_distance_m"] = distMeters
	metaBytes, _ := json.Marshal(metaMap)

	if err := s.db.WithContext(ctx).Exec(
		`UPDATE orders SET metadata = ?::jsonb, updated_at = ? WHERE id = ?`,
		string(metaBytes), now, orderID,
	).Error; err != nil {
		return nil, err
	}

	actorRole := "driver"
	note := fmt.Sprintf("Rider arrived at restaurant (%dm away)", distMeters)
	_ = s.db.WithContext(ctx).Create(&models.OrderStatusHistory{
		OrderID:       orderID,
		Status:        o.Status,
		ChangedBy:     &callerUserID,
		ChangedByRole: &actorRole,
		Note:          &note,
		CreatedAt:     now,
	}).Error

	prepMin := 25
	if o.EstimatedPrepTime != nil && *o.EstimatedPrepTime > 0 {
		prepMin = *o.EstimatedPrepTime
	}
	foodReady := o.Status == order.StatusReady

	if s.trackingHub != nil {
		s.trackingHub.BroadcastOrderEvent(orderID, "RIDER_ARRIVED_RESTAURANT", "Rider arrived at the restaurant", map[string]interface{}{
			"arrived_at":      nowStr,
			"distance_meters": distMeters,
			"food_ready":      foodReady,
		})
	}
	if s.notifSvc != nil {
		title := "Rider Arrived at Restaurant"
		body := "Your rider has arrived at the restaurant and is waiting for pickup."
		if foodReady {
			body = "Your rider has arrived at the restaurant and is about to pick up your order."
		}
		_, _ = s.notifSvc.SendNotification(ctx, &notification.CreateNotificationRequest{
			UserID: o.UserID,
			Type:   "rider_arrived_restaurant",
			Title:  title,
			Body:   body,
			Data:   models.JSON(fmt.Sprintf(`{"order_id":"%s","arrived_at":"%s"}`, orderID.String(), nowStr)),
		})
	}

	return &ArrivedAtRestaurantResponse{
		Arrived:         true,
		ArrivedAt:       nowStr,
		DistanceMeters:  distMeters,
		OrderStatus:     o.Status,
		PrepTimeMinutes: prepMin,
		FoodReady:       foodReady,
	}, nil
}

// publishOrderStatus emits order.status_changed so the customer, merchant and loyalty
// pipeline learn about rider-driven transitions (these bypass order.UpdateStatus).
func (s *logisticsService) publishOrderStatus(ctx context.Context, o *models.Order, oldStatus, newStatus string) {
	if s.producer == nil {
		return
	}
	payload := events.OrderStatusPayload{
		OrderID:    o.ID.String(),
		OldStatus:  oldStatus,
		NewStatus:  newStatus,
		MerchantID: o.MerchantID.String(),
	}
	if o.DriverID != nil {
		payload.DriverID = o.DriverID.String()
	}
	_ = s.producer.Publish(ctx, events.TopicOrderStatusChanged, o.ID.String(), payload)
}

// orderSettingBool reads a boolean admin setting from system_settings under the
// "order-settings" group (stored as an individually JSON-encoded value).
func (s *logisticsService) orderSettingBool(ctx context.Context, key string, fallback bool) bool {
	var raw string
	if err := s.db.WithContext(ctx).Raw(`SELECT value FROM system_settings WHERE key = ?`, "order-settings."+key).Scan(&raw).Error; err != nil || raw == "" {
		return fallback
	}
	var v bool
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return fallback
	}
	return v
}

func (s *logisticsService) VerifyDelivery(ctx context.Context, callerUserID uuid.UUID, callerRole string, orderID uuid.UUID, otp string) error {
	var o models.Order
	if err := s.db.WithContext(ctx).First(&o, "id = ?", orderID).Error; err != nil {
		return errors.New("order not found")
	}
	if err := s.verifyOrderDriverAccess(ctx, callerUserID, callerRole, &o); err != nil {
		return err
	}
	if o.Status == order.StatusDelivered {
		return errors.New("order has already been delivered")
	}
	if o.Status == order.StatusCancelled || o.Status == order.StatusRefunded {
		return errors.New("cannot deliver a cancelled order")
	}
	if o.Status != order.StatusPickedUp && o.Status != order.StatusOnTheWay {
		return errors.New("order must be picked up before delivery verification")
	}

	var meta order.OrderMetadata
	if len(o.Metadata) > 0 {
		_ = json.Unmarshal([]byte(o.Metadata), &meta)
	}
	// Leave-at-door: photo proof required, OTP skipped.
	// Meet-at-door / Meet-outside: OTP required.
	isLeaveAtDoor := o.DropoffMode == order.DropoffLeaveAtDoor

	if isLeaveAtDoor {
		// Leave-at-door always requires a photo proof instead of OTP
		if o.DeliveryPhotoURL == nil || strings.TrimSpace(*o.DeliveryPhotoURL) == "" {
			return errors.New("a drop-off proof photo must be uploaded for leave-at-door deliveries")
		}
	} else {
		// Admin order policy (order-settings): OTP requirements for meet-at-door / meet-outside.
		if s.orderSettingBool(ctx, "require_delivery_otp", true) {
			expectedOTP := strings.TrimSpace(meta.DeliveryOTP)
			if expectedOTP == "" {
				return errors.New("delivery OTP is not configured for this order")
			}
			if expectedOTP != strings.TrimSpace(otp) {
				return errors.New("invalid delivery OTP")
			}
		}
	}
	// Optional additional photo requirement (admin policy, applies to all modes)
	if !isLeaveAtDoor && s.orderSettingBool(ctx, "require_dropoff_photo", false) &&
		(o.DeliveryPhotoURL == nil || strings.TrimSpace(*o.DeliveryPhotoURL) == "") {
		return errors.New("a drop-off proof photo must be uploaded before completing this delivery")
	}

	now := time.Now().UTC()
	res := s.db.WithContext(ctx).Model(&models.Order{}).
		Where("id = ? AND status IN (?, ?)", orderID, order.StatusPickedUp, order.StatusOnTheWay).
		Updates(map[string]interface{}{
			"status":         order.StatusDelivered,
			"payment_status": "paid",
			"delivered_at":   now,
			"updated_at":     now,
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return errors.New("order was already completed or modified")
	}

	actorRole := "driver"
	note := "Customer delivery OTP verified by rider"
	if isLeaveAtDoor {
		note = "Leave-at-door delivery completed with photo proof"
	}
	_ = s.db.WithContext(ctx).Create(&models.OrderStatusHistory{
		OrderID:       orderID,
		Status:        order.StatusDelivered,
		ChangedBy:     &callerUserID,
		ChangedByRole: &actorRole,
		Note:          &note,
		CreatedAt:     now,
	}).Error
	s.publishOrderStatus(ctx, &o, o.Status, order.StatusDelivered)
	if s.trackingHub != nil {
		s.trackingHub.BroadcastStatusChange(orderID, order.StatusDelivered, o.Status)
	}

	// Single source of truth: settle the delivered order in the finance journal (commission on the
	// food subtotal, tax, rider pay + tip, COD cash liability) and mirror it into the legacy tables.
	settled, settleErr := finance.SettleDeliveredOrder(ctx, s.db, o.ID)
	if settleErr != nil {
		log.Printf("[logistics] finance settlement failed for order %s: %v", o.ID, settleErr)
	}

	// Free the driver and update delivery counters / shift / incentives (once per delivery).
	if o.DriverID != nil && *o.DriverID != uuid.Nil && settleErr == nil && settled != nil && settled.Created {
		driverID := *o.DriverID
		totalEarned := settled.RiderEarning

		var remainingActive int64
		_ = s.db.WithContext(ctx).Model(&models.Order{}).
			Where("driver_id = ? AND status NOT IN ('delivered','cancelled','refunded')", driverID).
			Count(&remainingActive).Error

		nextDriverStatus := models.DriverStatusOnline
		if remainingActive > 0 {
			nextDriverStatus = models.DriverStatusBusy
		}

		_ = s.db.WithContext(ctx).Model(&models.Driver{}).Where("id = ?", driverID).
			Updates(map[string]interface{}{
				"total_deliveries": gorm.Expr("total_deliveries + 1"),
				"status":           nextDriverStatus,
				"updated_at":       now,
			}).Error

		_ = s.db.WithContext(ctx).Exec(`
			UPDATE driver_shifts
			SET total_deliveries = total_deliveries + 1,
			    total_earned = total_earned + ?
			WHERE driver_id = ? AND ended_at IS NULL`, totalEarned, driverID).Error

		s.refreshDriverAvailability(ctx, driverID)
		_, _ = SyncDriverActiveOrders(ctx, s.db, driverID)
		if promotedOrderID, perr := PromotePreAssignedOrder(ctx, s.db, driverID); perr == nil && promotedOrderID != nil {
			if s.producer != nil {
				_ = s.producer.Publish(ctx, events.TopicDriverAssigned, promotedOrderID.String(), events.OrderStatusPayload{
					OrderID:  promotedOrderID.String(),
					DriverID: driverID.String(),
				})
			}
			if s.trackingHub != nil {
				s.trackingHub.BroadcastStatusChange(*promotedOrderID, "driver_assigned", "")
			}
		}
		s.RecordTripIncentives(ctx, driverID, totalEarned)
	}
	return nil
}

func maskOrderPrescriptionForDriver(o *models.Order) {
	if o == nil {
		return
	}
	if o.PrescriptionURL != nil && *o.PrescriptionURL != "" {
		empty := ""
		o.PrescriptionURL = &empty
		o.IsSealedPrescription = true
	}
}

func (s *logisticsService) resolveAddressLandmarks(ctx context.Context, orders []models.Order) map[uuid.UUID]string {
	out := make(map[uuid.UUID]string)
	if s.db == nil || len(orders) == 0 {
		return out
	}
	addrIDs := make([]uuid.UUID, 0, len(orders))
	seen := make(map[uuid.UUID]bool, len(orders))
	for _, o := range orders {
		if o.AddressID != nil && *o.AddressID != uuid.Nil && !seen[*o.AddressID] {
			seen[*o.AddressID] = true
			addrIDs = append(addrIDs, *o.AddressID)
		}
	}
	if len(addrIDs) == 0 {
		return out
	}
	type row struct {
		ID       uuid.UUID `gorm:"column:id"`
		Landmark string    `gorm:"column:landmark"`
	}
	var rows []row
	if err := s.db.WithContext(ctx).Raw(`
		SELECT id, COALESCE(landmark, '') AS landmark
		FROM user_addresses
		WHERE id IN ? AND landmark IS NOT NULL AND landmark <> ''
	`, addrIDs).Scan(&rows).Error; err == nil {
		for _, r := range rows {
			out[r.ID] = r.Landmark
		}
	}
	return out
}

func (s *logisticsService) GetDriverOrders(ctx context.Context, driverID uuid.UUID) ([]DriverOrderDTO, error) {
	var orders []models.Order
	err := s.db.WithContext(ctx).Preload("Items").Preload("Merchant").Preload("Vertical").
		Where("driver_id = ? AND status NOT IN ('delivered', 'cancelled', 'refunded') AND archived_at IS NULL", driverID).
		Order("route_sequence ASC, created_at ASC").
		Limit(20).
		Find(&orders).Error
	if err != nil {
		return nil, err
	}
	addrLandmarks := s.resolveAddressLandmarks(ctx, orders)
	out := make([]DriverOrderDTO, 0, len(orders))
	for i := range orders {
		maskOrderPrescriptionForDriver(&orders[i])
		dto := DriverOrderDTO{Order: orders[i]}
		if orders[i].Merchant != nil {
			if orders[i].Merchant.Landmark != nil && *orders[i].Merchant.Landmark != "" {
				lm := *orders[i].Merchant.Landmark
				dto.MerchantLandmark = &lm
			}
			if orders[i].Merchant.Lat != nil && orders[i].Merchant.Lng != nil && (*orders[i].Merchant.Lat != 0 || *orders[i].Merchant.Lng != 0) {
				dto.PickupLat = orders[i].Merchant.Lat
				dto.PickupLng = orders[i].Merchant.Lng
			} else if orders[i].Merchant.Location.Lat != 0 || orders[i].Merchant.Location.Lng != 0 {
				plat := orders[i].Merchant.Location.Lat
				plng := orders[i].Merchant.Location.Lng
				dto.PickupLat = &plat
				dto.PickupLng = &plng
			}
		}
		if orders[i].DeliveryLat != nil && orders[i].DeliveryLng != nil && (*orders[i].DeliveryLat != 0 || *orders[i].DeliveryLng != 0) {
			dto.DropoffLat = orders[i].DeliveryLat
			dto.DropoffLng = orders[i].DeliveryLng
		} else if orders[i].DeliveryLocation != nil && (orders[i].DeliveryLocation.Lat != 0 || orders[i].DeliveryLocation.Lng != 0) {
			dlat := orders[i].DeliveryLocation.Lat
			dlng := orders[i].DeliveryLocation.Lng
			dto.DropoffLat = &dlat
			dto.DropoffLng = &dlng
		}
		if orders[i].AddressID != nil {
			if lm, ok := addrLandmarks[*orders[i].AddressID]; ok && lm != "" {
				lmCopy := lm
				dto.DeliveryLandmark = &lmCopy
			}
		}
		out = append(out, dto)
	}
	return out, nil
}

func (s *logisticsService) AcceptDeliveryJob(ctx context.Context, driverID uuid.UUID, orderID uuid.UUID) error {
	drv, err := s.repo.FindDriverByID(ctx, driverID)
	if err != nil || drv == nil {
		return newRideError(http.StatusNotFound, "", "Driver profile not found")
	}
	if err := checkDriverEligibility(drv); err != nil {
		return err
	}
	if s.driverHasActiveRide(ctx, driverID) {
		return newRideError(http.StatusConflict, "", "You have an active ride — finish it before accepting a delivery")
	}

	var orderPayment *string
	_ = s.db.WithContext(ctx).Raw(`SELECT payment_method FROM orders WHERE id = ?`, orderID).Scan(&orderPayment).Error
	if isCashMethod(orderPayment) {
		if err := s.ensureCashCapacity(ctx, driverID); err != nil {
			return err
		}
	}

	now := time.Now().UTC()
	res := s.db.WithContext(ctx).Model(&models.Order{}).
		Where("id = ? AND driver_id IS NULL AND status IN (?, ?, ?)", orderID, order.StatusConfirmed, order.StatusPreparing, order.StatusReady).
		Updates(map[string]interface{}{
			"driver_id":  driverID,
			"updated_at": now,
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("order is no longer available for acceptance")
	}
	if s.producer != nil {
		_ = s.producer.Publish(ctx, events.TopicDriverAssigned, orderID.String(), events.OrderStatusPayload{
			OrderID:  orderID.String(),
			DriverID: driverID.String(),
		})
	}

	// Sync driver active orders + dropoff zone & ETA metadata for smart dispatch return/pre-assign scoring
	var oMeta struct {
		DropoffZoneID         *uuid.UUID `gorm:"column:dropoff_zone_id"`
		EstimatedDeliveryTime *int       `gorm:"column:estimated_delivery_time"`
	}
	if s.db != nil {
		_ = s.db.WithContext(ctx).Raw(`SELECT dropoff_zone_id, estimated_delivery_time FROM orders WHERE id = ?`, orderID).Scan(&oMeta).Error
		etaMins := 25
		if oMeta.EstimatedDeliveryTime != nil && *oMeta.EstimatedDeliveryTime > 0 {
			etaMins = *oMeta.EstimatedDeliveryTime
		}
		_ = UpdateDriverActiveDropoffMeta(ctx, s.db, driverID, oMeta.DropoffZoneID, etaMins)
		_, _ = SyncDriverActiveOrders(ctx, s.db, driverID)
	}

	// Multi-order capacity check: keep online if under vehicle capacity
	var activeCount int
	_ = s.db.WithContext(ctx).Raw(`
		SELECT (
			(SELECT COUNT(*) FROM orders WHERE driver_id = ? AND status NOT IN ('delivered','cancelled','refunded')) +
			(SELECT COUNT(*) FROM ride_trips WHERE driver_id = ? AND status NOT IN ('completed','cancelled')) +
			(SELECT COUNT(*) FROM parcel_orders WHERE driver_id = ? AND status NOT IN ('delivered','cancelled'))
		)::int
	`, driverID, driverID, driverID).Scan(&activeCount).Error

	vType := "bike"
	if drv.VehicleType != nil && *drv.VehicleType != "" {
		vType = *drv.VehicleType
	}
	maxCap := 3
	if vType == "bicycle" || vType == "cycle" {
		maxCap = 2
	} else if vType == "car" {
		maxCap = 1
	}

	isAvailable := activeCount < maxCap
	return s.repo.UpdateDriverAvailability(ctx, driverID, isAvailable)
}

func (s *logisticsService) GetAvailableOrders(ctx context.Context, countryID, zoneID *uuid.UUID, lat, lng float64, radiusKm float64) ([]AvailableOrderDTO, error) {
	if radiusKm <= 0 {
		radiusKm = 10.0
	}
	// Scope to the driver's own country, and prefer their own zone, so a dispatch list never
	// crosses country borders (an order placed in GB must never reach a BD-based rider) and a
	// rider with no zone assigned still sees every order in their country (opt-in zone
	// restriction, matching the "unrestricted when unassigned" rule used elsewhere for zones).
	q := s.db.WithContext(ctx).Preload("Items").Preload("Merchant").Preload("Vertical").
		Joins("LEFT JOIN merchants m ON m.id = orders.merchant_id").
		Where("orders.driver_id IS NULL AND orders.status IN (?, ?, ?) AND orders.archived_at IS NULL AND LOWER(COALESCE(orders.order_type, 'delivery')) NOT IN ('pickup', 'dine_in')", order.StatusConfirmed, order.StatusPreparing, order.StatusReady)
	if countryID != nil {
		q = q.Where("COALESCE(orders.country_id, m.country_id) = ?", *countryID)
	}
	if zoneID != nil {
		q = q.Where("COALESCE(orders.zone_id, m.zone_id) = ? OR COALESCE(orders.zone_id, m.zone_id) IS NULL", *zoneID)
	}
	var orders []models.Order
	err := q.
		Order("orders.created_at ASC").
		Limit(30).
		Find(&orders).Error
	if err != nil {
		return nil, err
	}

	addrLandmarks := s.resolveAddressLandmarks(ctx, orders)
	hasCoord := lat != 0 && lng != 0
	out := make([]AvailableOrderDTO, 0, len(orders))
	for _, o := range orders {
		maskOrderPrescriptionForDriver(&o)
		dto := AvailableOrderDTO{Order: o}
		if o.Merchant != nil && o.Merchant.Landmark != nil && *o.Merchant.Landmark != "" {
			lm := *o.Merchant.Landmark
			dto.MerchantLandmark = &lm
		}
		if o.AddressID != nil {
			if lm, ok := addrLandmarks[*o.AddressID]; ok && lm != "" {
				lmCopy := lm
				dto.DeliveryLandmark = &lmCopy
			}
		}
		if hasCoord {
			var targetLat, targetLng float64
			if o.Merchant != nil && (o.Merchant.Location.Lat != 0 || o.Merchant.Location.Lng != 0) {
				targetLat, targetLng = o.Merchant.Location.Lat, o.Merchant.Location.Lng
			} else if o.DeliveryLocation != nil && (o.DeliveryLocation.Lat != 0 || o.DeliveryLocation.Lng != 0) {
				targetLat, targetLng = o.DeliveryLocation.Lat, o.DeliveryLocation.Lng
			}
			if targetLat != 0 || targetLng != 0 {
				d := math.Round(haversineDistance(lat, lng, targetLat, targetLng)*100) / 100
				dto.DistanceKm = &d
			}
		}
		out = append(out, dto)
	}

	if hasCoord {
		sort.SliceStable(out, func(i, j int) bool {
			di := 999999.0
			if out[i].DistanceKm != nil {
				di = *out[i].DistanceKm
			}
			dj := 999999.0
			if out[j].DistanceKm != nil {
				dj = *out[j].DistanceKm
			}
			return di < dj
		})
	}
	return out, nil
}

func (s *logisticsService) GetDriverEarnings(ctx context.Context, driverID uuid.UUID) (*EarningsSummary, error) {
	// Use Bangladesh Standard Time (UTC+6) calendar boundaries for period_date
	todayStart := bstDateForPeriod("daily")
	weekStart := bstDateForPeriod("weekly")
	monthStart := bstDateForPeriod("monthly")

	summary := &EarningsSummary{}

	s.db.WithContext(ctx).Model(&models.DriverEarning{}).
		Where("driver_id = ? AND period_date >= ?", driverID, todayStart).
		Select(`COALESCE(SUM(amount), 0)::bigint,
		        COUNT(*) FILTER (WHERE type = 'delivery')::int,
		        COALESCE(SUM(amount) FILTER (WHERE type = 'tip'), 0)::bigint,
		        COALESCE(SUM(amount) FILTER (WHERE type IN ('incentive','peak_bonus','surge_bonus','referral')), 0)::bigint`).
		Row().Scan(&summary.TodayEarnings, &summary.TodayDeliveries, &summary.TodayTips, &summary.TodayBonuses)

	s.db.WithContext(ctx).Model(&models.DriverEarning{}).
		Where("driver_id = ? AND period_date >= ?", driverID, weekStart).
		Select(`COALESCE(SUM(amount), 0)::bigint,
		        COUNT(*) FILTER (WHERE type = 'delivery')::int,
		        COALESCE(SUM(amount) FILTER (WHERE type IN ('incentive','peak_bonus','surge_bonus','referral')), 0)::bigint`).
		Row().Scan(&summary.WeekEarnings, &summary.WeekDeliveries, &summary.WeekBonuses)

	s.db.WithContext(ctx).Model(&models.DriverEarning{}).
		Where("driver_id = ? AND period_date >= ?", driverID, monthStart).
		Select(`COALESCE(SUM(amount), 0)::bigint,
		        COUNT(*) FILTER (WHERE type = 'delivery')::int,
		        COALESCE(SUM(amount) FILTER (WHERE type IN ('incentive','peak_bonus','surge_bonus','referral')), 0)::bigint,
		        COUNT(*) FILTER (WHERE type = 'delivery' AND (LOWER(COALESCE(description, '')) LIKE '%ride trip%' OR LOWER(COALESCE(description, '')) LIKE '%kazi ride%'))::int,
		        COUNT(*) FILTER (WHERE type = 'delivery' AND LOWER(COALESCE(description, '')) LIKE '%parcel%')::int`).
		Row().Scan(
		&summary.MonthEarnings,
		&summary.MonthDeliveries,
		&summary.MonthBonuses,
		&summary.RideTripsMonth,
		&summary.ParcelDeliveriesMonth,
	)
	summary.FoodDeliveriesMonth = summary.MonthDeliveries - summary.RideTripsMonth - summary.ParcelDeliveriesMonth
	if summary.FoodDeliveriesMonth < 0 {
		summary.FoodDeliveriesMonth = 0
	}

	var drv models.Driver
	if err := s.db.WithContext(ctx).Select("total_earnings").First(&drv, "id = ?", driverID).Error; err == nil {
		summary.LifetimeEarnings = drv.TotalEarnings
	}

	if cashout, err := s.repo.GetCashoutSummary(ctx, driverID); err == nil && cashout != nil {
		summary.PendingPayout = cashout.AvailableBalance
		summary.PendingCashouts = cashout.PendingCashouts
		summary.TotalCashedOut = cashout.TotalCashedOut
		summary.CashHeld = cashout.CashHeld
		summary.CashLimit = cashout.CashLimit
		summary.CashUsedPct = cashout.CashUsedPct
		summary.CashLevel = cashout.CashLevel
	}

	// Populate real payout wallet from rider's latest cashout account (instead of hardcoded bKash text!)
	var lastCashout models.DriverCashoutRequest
	if err := s.db.WithContext(ctx).
		Where("driver_id = ?", driverID).
		Order("created_at DESC").
		First(&lastCashout).Error; err == nil {
		summary.PayoutMethod = lastCashout.Method
		summary.PayoutAccount = lastCashout.AccountNumber
		if lastCashout.AccountName != nil {
			summary.PayoutAccountName = *lastCashout.AccountName
		}
	}

	return summary, nil
}

func (s *logisticsService) GetDriverDeliveryHistory(ctx context.Context, driverID uuid.UUID, limit, offset int) ([]models.Order, error) {
	if limit <= 0 {
		limit = 20
	}
	var orders []models.Order
	err := s.db.WithContext(ctx).Preload("Items").Preload("Merchant").
		Where("driver_id = ? AND status = ? AND archived_at IS NULL", driverID, order.StatusDelivered).
		Order("delivered_at DESC NULLS LAST, updated_at DESC").
		Offset(offset).Limit(limit).
		Find(&orders).Error
	return orders, err
}

func (s *logisticsService) AutoAssignDriver(ctx context.Context, orderID uuid.UUID, lat, lng float64) error {
	nearby, err := s.repo.FindAvailableDriversNear(ctx, lat, lng, 5.0, 1)
	if err != nil {
		return fmt.Errorf("failed to find nearby drivers: %w", err)
	}
	if len(nearby) == 0 {
		return errors.New("no available drivers nearby")
	}

	return s.AcceptDeliveryJob(ctx, nearby[0].ID, orderID)
}

var validDriverVehicleTypes = map[string]bool{
	"bicycle":    true,
	"motorcycle": true,
	"car":        true,
	"van":        true,
	"truck":      true,
	"ev_bike":    true,
	"ev_car":     true,
}

var (
	ErrDuplicatePhone = errors.New("phone number is already in use by another account")
	ErrDuplicateEmail = errors.New("email address is already in use by another account")
)

func (s *logisticsService) UpdateDriverProfile(ctx context.Context, driverID uuid.UUID, req *UpdateDriverProfileRequest) (*models.Driver, error) {
	drv, err := s.repo.FindDriverByID(ctx, driverID)
	if err != nil || drv == nil {
		return nil, errors.New("driver profile not found")
	}

	now := time.Now().UTC()
	updates := map[string]interface{}{}
	if req.VehicleType != nil {
		vt := strings.ToLower(strings.TrimSpace(*req.VehicleType))
		if vt != "" {
			if !validDriverVehicleTypes[vt] {
				return nil, fmt.Errorf("invalid vehicle_type %q: must be one of bicycle, motorcycle, car, van, truck, ev_bike, ev_car", vt)
			}
			updates["vehicle_type"] = vt
		}
	}
	if req.VehicleNumber != nil {
		v := strings.TrimSpace(*req.VehicleNumber)
		if v == "" {
			updates["vehicle_number"] = nil
		} else {
			updates["vehicle_number"] = v
		}
	}
	if req.VehicleBrand != nil {
		v := strings.TrimSpace(*req.VehicleBrand)
		if v == "" {
			updates["vehicle_brand"] = nil
		} else {
			updates["vehicle_brand"] = v
		}
	}
	if req.VehicleModel != nil {
		v := strings.TrimSpace(*req.VehicleModel)
		if v == "" {
			updates["vehicle_model"] = nil
		} else {
			updates["vehicle_model"] = v
		}
	}
	if req.VehicleColor != nil {
		v := strings.TrimSpace(*req.VehicleColor)
		if v == "" {
			updates["vehicle_color"] = nil
		} else {
			updates["vehicle_color"] = v
		}
	}
	if req.Address != nil {
		v := strings.TrimSpace(*req.Address)
		if v == "" {
			updates["address"] = nil
		} else {
			updates["address"] = v
			if req.BaseZoneName == nil {
				updates["base_zone_name"] = v
			}
		}
	}
	if req.Postcode != nil {
		v := strings.TrimSpace(strings.ToUpper(*req.Postcode))
		if v == "" {
			updates["postcode"] = nil
		} else {
			updates["postcode"] = v
		}
	}
	if req.CityName != nil {
		v := strings.TrimSpace(*req.CityName)
		if v == "" {
			updates["city_name"] = nil
		} else {
			updates["city_name"] = v
		}
	}
	if req.Landmark != nil {
		v := strings.TrimSpace(*req.Landmark)
		if v == "" {
			updates["landmark"] = nil
		} else {
			updates["landmark"] = v
		}
	}
	if req.BaseZoneName != nil {
		v := strings.TrimSpace(*req.BaseZoneName)
		if v == "" {
			updates["base_zone_name"] = nil
		} else {
			updates["base_zone_name"] = v
		}
	}
	if req.BaseLat != nil && req.BaseLng != nil && !math.IsNaN(*req.BaseLat) && !math.IsNaN(*req.BaseLng) {
		updates["base_lat"] = *req.BaseLat
		updates["base_lng"] = *req.BaseLng
		updates["base_zone_set_at"] = now
		updates["current_location"] = gorm.Expr("ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography", *req.BaseLng, *req.BaseLat)
		updates["last_location_update"] = now
	}
	if req.BaseRadiusM != nil && *req.BaseRadiusM > 0 {
		updates["base_radius_m"] = *req.BaseRadiusM
	}
	if req.LicenseNumber != nil {
		v := strings.TrimSpace(*req.LicenseNumber)
		if v == "" {
			updates["license_number"] = nil
		} else {
			updates["license_number"] = v
		}
	}
	if req.LicenseExpiry != nil {
		v := strings.TrimSpace(*req.LicenseExpiry)
		if v == "" {
			updates["license_expiry"] = nil
		} else {
			parsed, err := time.Parse("2006-01-02", v)
			if err != nil {
				return nil, errors.New("invalid license_expiry format: use YYYY-MM-DD")
			}
			updates["license_expiry"] = parsed
		}
	}
	if req.NIDNumber != nil {
		v := strings.TrimSpace(*req.NIDNumber)
		if v == "" {
			updates["nid_number"] = nil
		} else {
			updates["nid_number"] = v
		}
	}
	if req.EmergencyName != nil {
		v := strings.TrimSpace(*req.EmergencyName)
		if v == "" {
			updates["sos_contact_name"] = nil
		} else {
			updates["sos_contact_name"] = v
		}
	}
	if req.EmergencyPhone != nil {
		v := strings.TrimSpace(*req.EmergencyPhone)
		if v == "" {
			updates["sos_contact_phone"] = nil
		} else {
			updates["sos_contact_phone"] = v
		}
	}

	userUpdates := map[string]interface{}{}
	if req.AvatarURL != nil && strings.TrimSpace(*req.AvatarURL) != "" {
		userUpdates["avatar_url"] = strings.TrimSpace(*req.AvatarURL)
	}
	if req.FullName != nil && strings.TrimSpace(*req.FullName) != "" {
		userUpdates["full_name"] = strings.TrimSpace(*req.FullName)
	}
	if req.Email != nil {
		em := strings.ToLower(strings.TrimSpace(*req.Email))
		if em != "" {
			var count int64
			if err := s.db.WithContext(ctx).Table("users").
				Where("LOWER(email) = ? AND id <> ? AND deleted_at IS NULL", em, drv.UserID).
				Count(&count).Error; err != nil {
				return nil, err
			}
			if count > 0 {
				return nil, ErrDuplicateEmail
			}
			userUpdates["email"] = em
		}
	}
	if req.Phone != nil && strings.TrimSpace(*req.Phone) != "" {
		targetCC := strings.TrimSpace(drv.CountryCode)
		if targetCC == "" {
			targetCC = phone.ResolveCountry("", *req.Phone)
		}
		normPhone, perr := phone.NormalizeE164(*req.Phone, targetCC)
		if perr != nil {
			return nil, fmt.Errorf("invalid phone number: %w", perr)
		}
		var count int64
		if err := s.db.WithContext(ctx).Table("users").
			Where("phone = ? AND id <> ? AND deleted_at IS NULL", normPhone, drv.UserID).
			Count(&count).Error; err != nil {
			return nil, err
		}
		if count > 0 {
			return nil, ErrDuplicatePhone
		}
		userUpdates["phone"] = normPhone
	}
	if len(userUpdates) > 0 {
		userUpdates["updated_at"] = now
		if err := s.db.WithContext(ctx).Model(&models.User{}).
			Where("id = ?", drv.UserID).
			Updates(userUpdates).Error; err != nil {
			return nil, err
		}
	}

	if len(updates) > 0 {
		updates["updated_at"] = time.Now().UTC()
		if err := s.db.WithContext(ctx).Model(&models.Driver{}).Where("id = ?", driverID).Updates(updates).Error; err != nil {
			return nil, err
		}
	}

	return s.repo.FindDriverByID(ctx, driverID)
}
