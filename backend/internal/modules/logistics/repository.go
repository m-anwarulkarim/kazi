package logistics

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"gorm.io/gorm"
)

type NearbyDriver struct {
	models.Driver
	DistanceKm float64 `json:"distance_km"`
	Lat        float64 `json:"lat,omitempty"`
	Lng        float64 `json:"lng,omitempty"`
}

type LogisticsRepository interface {
	// Core driver
	FindDriverByID(ctx context.Context, id uuid.UUID) (*models.Driver, error)
	FindDriverByUserID(ctx context.Context, userID uuid.UUID) (*models.Driver, error)
	UpdateDriverLocation(ctx context.Context, driverID uuid.UUID, lat, lng float64) error
	UpdateDriverOnlineStatus(ctx context.Context, driverID uuid.UUID, isOnline bool) error
	// AutoOfflineStaleDrivers flips every driver still marked "online" whose GPS hasn't
	// updated in staleAfter (or who never sent one) back to "offline", and returns their
	// IDs so the caller can also close their open shift / clear cached live locations.
	AutoOfflineStaleDrivers(ctx context.Context, staleAfter time.Duration) ([]uuid.UUID, error)
	UpdateDriverAvailability(ctx context.Context, driverID uuid.UUID, isAvailable bool) error
	FindAvailableDriversNear(ctx context.Context, lat, lng float64, radiusKm float64, limit int) ([]NearbyDriver, error)
	StartDriverShift(ctx context.Context, driverID uuid.UUID) (*models.DriverShift, error)
	EndDriverShift(ctx context.Context, shiftID uuid.UUID) error
	HasOpenDriverShift(ctx context.Context, driverID uuid.UUID) (bool, error)
	CloseOpenDriverShifts(ctx context.Context, driverID uuid.UUID) error
	GetRecentDriverShifts(ctx context.Context, driverID uuid.UUID, limit int) ([]models.DriverShift, error)

	// Shift Scheduling & Bookings
	EnsureUpcomingShiftSlots(ctx context.Context, dates []time.Time) error
	ListShiftSlotsForDriver(ctx context.Context, driverID uuid.UUID, todayDate, tomorrowDate time.Time) ([]ShiftSlotResponse, error)
	BookShiftSlot(ctx context.Context, driverID, slotID uuid.UUID) (*ShiftSlotResponse, error)
	RequestShiftCancellation(ctx context.Context, driverID, slotID uuid.UUID, reason string) error
	CancelShiftBooking(ctx context.Context, driverID, slotID uuid.UUID) error
	ListShiftCancellationsForAdmin(ctx context.Context, statusFilter string) ([]AdminShiftCancellationItem, error)
	ReviewShiftCancellation(ctx context.Context, bookingID, adminUserID uuid.UUID, approve bool, notes string) (*AdminShiftCancellationItem, error)
	GetAdminShiftsOverview(ctx context.Context) (*AdminShiftsOverviewResponse, error)

	// Onboarding
	CreateOnboardingApplication(ctx context.Context, app *models.DriverOnboardingApplication) error
	GetOnboardingByUserID(ctx context.Context, userID uuid.UUID) (*models.DriverOnboardingApplication, error)
	GetOnboardingByID(ctx context.Context, id uuid.UUID) (*models.DriverOnboardingApplication, error)
	UpdateOnboarding(ctx context.Context, id uuid.UUID, updates map[string]interface{}) error
	ListPendingOnboardings(ctx context.Context, limit, offset int) ([]models.DriverOnboardingApplication, int64, error)
	ListOnboardingApplications(ctx context.Context, statusFilter string, limit, offset int) ([]models.DriverOnboardingApplication, int64, error)
	ApproveOnboarding(ctx context.Context, appID, reviewerID uuid.UUID, force bool, reason string, nidVerified bool) error
	ListActiveCities(ctx context.Context, countryID *uuid.UUID) ([]models.City, error)

	// SOS
	CreateSOSEvent(ctx context.Context, sos *models.DriverSOSEvent) error
	GetSOSEventByID(ctx context.Context, sosID uuid.UUID) (*models.DriverSOSEvent, error)
	GetActiveSOSByDriver(ctx context.Context, driverID uuid.UUID) (*models.DriverSOSEvent, error)
	GetDriverSOSHistory(ctx context.Context, driverID uuid.UUID, limit int) ([]models.DriverSOSEvent, error)
	UpdateSOSStatus(ctx context.Context, sosID uuid.UUID, status string, acknowledgedBy *uuid.UUID) error
	ListActiveSOSEvents(ctx context.Context, limit int) ([]models.DriverSOSEvent, error)

	// Emergency Handover & Relay
	CreateEmergencyHandover(ctx context.Context, handover *models.EmergencyOrderHandover) error
	GetEmergencyHandoverByID(ctx context.Context, id uuid.UUID) (*models.EmergencyOrderHandover, error)
	GetActiveHandoverByOrderID(ctx context.Context, orderID uuid.UUID) (*models.EmergencyOrderHandover, error)
	GetActiveHandoverByPIN(ctx context.Context, pin string) (*models.EmergencyOrderHandover, error)
	ListAvailableEmergencyRescues(ctx context.Context, countryID *uuid.UUID, lat, lng float64, radiusKm float64, limit int) ([]EmergencyRescueDTO, error)
	ExecuteEmergencyHandover(ctx context.Context, handoverID, newDriverID uuid.UUID) (*models.Order, error)
	CancelEmergencyHandover(ctx context.Context, handoverID, driverID uuid.UUID) error

	// Incentives
	GetActiveIncentiveRules(ctx context.Context) ([]models.DriverIncentiveRule, error)
	GetDriverIncentiveProgress(ctx context.Context, driverID uuid.UUID, periodDate time.Time) ([]models.DriverIncentiveProgress, error)
	UpsertIncentiveProgress(ctx context.Context, driverID, ruleID uuid.UUID, periodDate time.Time, increment int, target int) error

	// Cashout & Earnings Ledger
	CreateCashoutRequest(ctx context.Context, req *models.DriverCashoutRequest) error
	GetCashoutSummary(ctx context.Context, driverID uuid.UUID) (*CashoutSummary, error)
	GetDriverCashoutHistory(ctx context.Context, driverID uuid.UUID, statusFilter string, limit int) ([]models.DriverCashoutRequest, error)
	GetDriverEarningsLedger(ctx context.Context, driverID uuid.UUID, earningType string, limit int) ([]models.DriverEarning, error)

	// Batch delivery
	CreateBatchGroup(ctx context.Context, batch *models.BatchDeliveryGroup) error
	GetActiveBatchByDriver(ctx context.Context, driverID uuid.UUID) (*models.BatchDeliveryGroup, error)
	UpdateBatchItemStatus(ctx context.Context, itemID uuid.UUID, status string) error
	CompleteBatch(ctx context.Context, batchID uuid.UUID) error

	// Heatmap
	GetLatestHeatmapData(ctx context.Context, cityID *uuid.UUID) ([]HeatmapPoint, error)
	GetLiveZoneHeatmap(ctx context.Context, cityID *uuid.UUID) ([]HeatmapPoint, error)
	GenerateHeatmapSnapshot(ctx context.Context) error

	// Smart dispatch
	FindSmartDispatchCandidates(ctx context.Context, lat, lng float64, radiusKm float64, limit int) ([]SmartDispatchCandidate, error)

	// Ride-hailing
	CreateRideTrip(ctx context.Context, ride *models.RideTrip) error
	GetRideTripByID(ctx context.Context, id uuid.UUID) (*models.RideTrip, error)
	UpdateRideTrip(ctx context.Context, id uuid.UUID, updates map[string]interface{}) error
	AcceptRideAtomic(ctx context.Context, rideID, driverID uuid.UUID) (bool, error)
	ListAvailableRides(ctx context.Context, limit int) ([]models.RideTrip, error)
	GetActiveRideByRider(ctx context.Context, riderID uuid.UUID) (*models.RideTrip, error)
	GetActiveRideByDriver(ctx context.Context, driverID uuid.UUID) (*models.RideTrip, error)
	GetRiderTrips(ctx context.Context, riderID uuid.UUID, limit, offset int) ([]models.RideTrip, error)
	GetDriverTrips(ctx context.Context, driverID uuid.UUID, limit, offset int) ([]models.RideTrip, error)
}

type logisticsRepository struct {
	db *gorm.DB
}

func NewLogisticsRepository(db *gorm.DB) LogisticsRepository {
	EnsureWorkingZoneSchema(db)
	return &logisticsRepository{db: db}
}

func (r *logisticsRepository) FindDriverByID(ctx context.Context, id uuid.UUID) (*models.Driver, error) {
	var driver models.Driver
	err := r.db.WithContext(ctx).Preload("User").Preload("City").Preload("Zone").
		First(&driver, "id = ? AND deleted_at IS NULL", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &driver, err
}

func (r *logisticsRepository) FindDriverByUserID(ctx context.Context, userID uuid.UUID) (*models.Driver, error) {
	var driver models.Driver
	// Driver.DeletedAt is a plain *time.Time, not gorm.DeletedAt, so GORM never auto-excludes
	// soft-deleted rows here — without this filter, an admin-deleted rider's account could keep
	// resolving to their old driver record and keep working normally.
	err := r.db.WithContext(ctx).Preload("User").Preload("City").Preload("Zone").
		Where("user_id = ? AND deleted_at IS NULL", userID).First(&driver).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &driver, err
}

// UpdateDriverLocation records a GPS ping and — since the rider app pings on
// its own heartbeat while it's open — implicitly brings an "offline" driver
// back "online" on the first ping of a session. A driver already "busy" or
// "suspended" is left untouched; AutoOfflineStaleDrivers is the inverse edge
// (no ping for staleAfter ⇒ back to "offline").
func (r *logisticsRepository) UpdateDriverLocation(ctx context.Context, driverID uuid.UUID, lat, lng float64) error {
	return r.db.WithContext(ctx).Exec(`
		UPDATE drivers
		SET current_location = ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography,
		    last_location_update = now(),
		    updated_at = now(),
		    status = CASE WHEN status = ? THEN ? ELSE status END
		WHERE id = ?`, lng, lat, models.DriverStatusOffline, models.DriverStatusOnline, driverID).Error
}

func (r *logisticsRepository) AutoOfflineStaleDrivers(ctx context.Context, staleAfter time.Duration) ([]uuid.UUID, error) {
	var ids []uuid.UUID
	cutoff := time.Now().UTC().Add(-staleAfter)
	err := r.db.WithContext(ctx).Model(&models.Driver{}).
		Where("status = ? AND (last_location_update IS NULL OR last_location_update < ?)", models.DriverStatusOnline, cutoff).
		Pluck("id", &ids).Error
	if err != nil || len(ids) == 0 {
		return ids, err
	}
	err = r.db.WithContext(ctx).Model(&models.Driver{}).
		Where("id IN ?", ids).
		Updates(map[string]interface{}{
			"status":     models.DriverStatusOffline,
			"updated_at": time.Now().UTC(),
		}).Error
	return ids, err
}

func (r *logisticsRepository) UpdateDriverOnlineStatus(ctx context.Context, driverID uuid.UUID, isOnline bool) error {
	status := models.DriverStatusOffline
	updates := map[string]interface{}{
		"status":     status,
		"updated_at": time.Now().UTC(),
	}
	if isOnline {
		status = models.DriverStatusOnline
		updates["status"] = status
		updates["last_location_update"] = time.Now().UTC()
	}
	return r.db.WithContext(ctx).Model(&models.Driver{}).
		Where("id = ? AND status != ?", driverID, models.DriverStatusSuspended).
		Updates(updates).Error
}

func (r *logisticsRepository) UpdateDriverAvailability(ctx context.Context, driverID uuid.UUID, isAvailable bool) error {
	status := models.DriverStatusBusy
	if isAvailable {
		status = models.DriverStatusOnline
	}
	return r.db.WithContext(ctx).Model(&models.Driver{}).
		Where("id = ? AND status != ?", driverID, models.DriverStatusSuspended).
		Updates(map[string]interface{}{
			"status":     status,
			"updated_at": time.Now().UTC(),
		}).Error
}

// FindAvailableDriversNear uses the PostGIS GIST index on current_location
// (ST_DWithin on geography is index-backed, unlike a Haversine scan).
func (r *logisticsRepository) FindAvailableDriversNear(ctx context.Context, lat, lng float64, radiusKm float64, limit int) ([]NearbyDriver, error) {
	if limit <= 0 {
		limit = 10
	}
	if radiusKm <= 0 {
		radiusKm = 10.0
	}

	query := `
		SELECT *,
		       ST_Distance(current_location, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography) / 1000.0 AS distance_km
		FROM drivers
		WHERE status = 'online'
		  AND is_verified = true
		  AND deleted_at IS NULL
		  AND current_location IS NOT NULL
		  AND ST_DWithin(current_location, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography, ?)
		ORDER BY distance_km ASC
		LIMIT ?`

	var results []NearbyDriver
	err := r.db.WithContext(ctx).
		Raw(query, lng, lat, lng, lat, radiusKm*1000, limit).
		Scan(&results).Error
	if err == nil {
		for i := range results {
			if results[i].CurrentLocation != nil {
				results[i].Lat = results[i].CurrentLocation.Lat
				results[i].Lng = results[i].CurrentLocation.Lng
			} else if results[i].BaseLat != nil && results[i].BaseLng != nil {
				results[i].Lat = *results[i].BaseLat
				results[i].Lng = *results[i].BaseLng
			}
		}
	}
	return results, err
}

func (r *logisticsRepository) StartDriverShift(ctx context.Context, driverID uuid.UUID) (*models.DriverShift, error) {
	shift := models.DriverShift{
		DriverID:  driverID,
		StartedAt: time.Now().UTC(),
	}
	err := r.db.WithContext(ctx).Create(&shift).Error
	if err != nil {
		return nil, err
	}
	_ = r.UpdateDriverOnlineStatus(ctx, driverID, true)
	return &shift, nil
}

func (r *logisticsRepository) EndDriverShift(ctx context.Context, shiftID uuid.UUID) error {
	var shift models.DriverShift
	if err := r.db.WithContext(ctx).First(&shift, "id = ?", shiftID).Error; err != nil {
		return err
	}

	now := time.Now().UTC()
	onlineMins := int(now.Sub(shift.StartedAt).Minutes())
	if onlineMins < 0 {
		onlineMins = 0
	}

	err := r.db.WithContext(ctx).Model(&shift).Updates(map[string]interface{}{
		"ended_at":          now,
		"total_online_mins": onlineMins,
	}).Error

	if err == nil {
		_ = r.UpdateDriverOnlineStatus(ctx, shift.DriverID, false)
	}
	return err
}

func (r *logisticsRepository) HasOpenDriverShift(ctx context.Context, driverID uuid.UUID) (bool, error) {
	var cnt int64
	err := r.db.WithContext(ctx).Model(&models.DriverShift{}).
		Where("driver_id = ? AND ended_at IS NULL", driverID).
		Count(&cnt).Error
	return cnt > 0, err
}

func (r *logisticsRepository) CloseOpenDriverShifts(ctx context.Context, driverID uuid.UUID) error {
	return r.db.WithContext(ctx).Exec(`
		UPDATE driver_shifts
		SET ended_at = now(),
		    total_online_mins = GREATEST(0, (EXTRACT(EPOCH FROM (now() - started_at)) / 60)::int)
		WHERE driver_id = ? AND ended_at IS NULL`, driverID).Error
}

func (r *logisticsRepository) GetRecentDriverShifts(ctx context.Context, driverID uuid.UUID, limit int) ([]models.DriverShift, error) {
	if limit <= 0 || limit > 30 {
		limit = 10
	}
	var shifts []models.DriverShift
	err := r.db.WithContext(ctx).
		Where("driver_id = ?", driverID).
		Order("started_at DESC").
		Limit(limit).
		Find(&shifts).Error
	return shifts, err
}
