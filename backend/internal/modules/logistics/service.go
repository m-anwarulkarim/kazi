package logistics

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/events"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/modules/order"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type LogisticsService interface {
	// Core driver
	GetDriverByUserID(ctx context.Context, userID uuid.UUID) (*models.Driver, error)
	UpdateDriverLocation(ctx context.Context, driverID uuid.UUID, lat, lng float64) error
	ToggleDuty(ctx context.Context, driverID uuid.UUID, isOnline bool) error
	FindNearbyDrivers(ctx context.Context, lat, lng float64, radiusKm float64, limit int) ([]NearbyDriver, error)
	VerifyHandover(ctx context.Context, orderID uuid.UUID, pin string) error
	VerifyDelivery(ctx context.Context, orderID uuid.UUID, otp string) error
	GetDriverOrders(ctx context.Context, driverID uuid.UUID) ([]models.Order, error)
	GetAvailableOrders(ctx context.Context, lat, lng float64, radiusKm float64) ([]models.Order, error)
	AcceptDeliveryJob(ctx context.Context, driverID uuid.UUID, orderID uuid.UUID) error
	GetDriverEarnings(ctx context.Context, driverID uuid.UUID) (*EarningsSummary, error)
	GetDriverDeliveryHistory(ctx context.Context, driverID uuid.UUID, limit, offset int) ([]models.Order, error)
	AutoAssignDriver(ctx context.Context, orderID uuid.UUID, lat, lng float64) error
	UpdateDriverProfile(ctx context.Context, driverID uuid.UUID, req *UpdateDriverProfileRequest) (*models.Driver, error)

	// Onboarding
	SubmitOnboarding(ctx context.Context, userID uuid.UUID, req *SubmitOnboardingRequest) (*models.DriverOnboardingApplication, error)
	UploadOnboardingDoc(ctx context.Context, userID uuid.UUID, req *UploadOnboardingDocRequest) error
	GetOnboardingStatus(ctx context.Context, userID uuid.UUID) (*models.DriverOnboardingApplication, error)
	ReviewOnboarding(ctx context.Context, reviewerID uuid.UUID, req *ReviewOnboardingRequest) error

	// SOS
	TriggerSOS(ctx context.Context, driverID uuid.UUID, req *TriggerSOSRequest) (*models.DriverSOSEvent, error)
	ResolveSOSEvent(ctx context.Context, sosID uuid.UUID, status string, acknowledgedBy *uuid.UUID) error
	GetActiveSOSEvents(ctx context.Context) ([]models.DriverSOSEvent, error)

	// Incentives
	GetDriverIncentives(ctx context.Context, driverID uuid.UUID) ([]IncentiveWithProgress, error)
	IncrementIncentiveProgress(ctx context.Context, driverID uuid.UUID, incentiveType string)

	// Cashout
	RequestCashout(ctx context.Context, driverID uuid.UUID, req *RequestCashoutRequest) (*models.DriverCashoutRequest, error)
	GetCashoutSummary(ctx context.Context, driverID uuid.UUID) (*CashoutSummary, error)
	GetCashoutHistory(ctx context.Context, driverID uuid.UUID) ([]models.DriverCashoutRequest, error)

	// Batch delivery
	CreateBatchDelivery(ctx context.Context, driverID uuid.UUID, req *CreateBatchRequest) (*models.BatchDeliveryGroup, error)
	GetActiveBatch(ctx context.Context, driverID uuid.UUID) (*models.BatchDeliveryGroup, error)
	UpdateBatchItem(ctx context.Context, itemID uuid.UUID, status string) error
	CompleteBatch(ctx context.Context, batchID uuid.UUID) error

	// Heatmap
	GetDemandHeatmap(ctx context.Context, cityID *uuid.UUID) ([]HeatmapPoint, error)
	RefreshHeatmap(ctx context.Context) error

	// Smart dispatch
	SmartDispatch(ctx context.Context, orderID uuid.UUID, lat, lng float64) error
	GetDispatchCandidates(ctx context.Context, lat, lng float64) ([]SmartDispatchCandidate, error)

	// ETA
	CalculateETA(ctx context.Context, fromLat, fromLng, toLat, toLng float64) (*ETAResponse, error)

	// Ride-hailing (Customer + Driver End-to-End)
	RequestRide(ctx context.Context, riderID uuid.UUID, req *RequestRideRequest) (*models.RideTrip, error)
	GetRideEstimate(ctx context.Context, req *RequestRideRequest) (*RideFareEstimate, error)
	GetRideByID(ctx context.Context, rideID, requesterUserID uuid.UUID) (*models.RideTrip, error)
	UpdateRideStatus(ctx context.Context, rideID uuid.UUID, req *RideStatusUpdate, updaterUserID uuid.UUID) (*models.RideTrip, error)
	GetActiveRide(ctx context.Context, riderID uuid.UUID) (*models.RideTrip, error)
	GetRiderTrips(ctx context.Context, riderID uuid.UUID, limit, offset int) ([]models.RideTrip, error)
	RateRide(ctx context.Context, rideID uuid.UUID, rating int16, raterUserID uuid.UUID) error

	// Driver Ride-hailing Console
	GetAvailableRides(ctx context.Context, driverID uuid.UUID) ([]models.RideTrip, error)
	GetDriverActiveRide(ctx context.Context, driverID uuid.UUID) (*models.RideTrip, error)
	AcceptRide(ctx context.Context, driverID, rideID uuid.UUID) (*models.RideTrip, error)
	GetDriverRideHistory(ctx context.Context, driverID uuid.UUID, limit, offset int) ([]models.RideTrip, error)
}

type logisticsService struct {
	repo     LogisticsRepository
	db       *gorm.DB
	rdb      *redis.Client
	producer *events.Producer
}

func NewLogisticsService(repo LogisticsRepository, db *gorm.DB, rdb *redis.Client, producer *events.Producer) LogisticsService {
	return &logisticsService{repo: repo, db: db, rdb: rdb, producer: producer}
}

func (s *logisticsService) GetDriverByUserID(ctx context.Context, userID uuid.UUID) (*models.Driver, error) {
	return s.repo.FindDriverByUserID(ctx, userID)
}

func (s *logisticsService) UpdateDriverLocation(ctx context.Context, driverID uuid.UUID, lat, lng float64) error {
	if err := s.repo.UpdateDriverLocation(ctx, driverID, lat, lng); err != nil {
		return err
	}

	if s.rdb != nil {
		_ = s.rdb.GeoAdd(ctx, "drivers:live_locations", &redis.GeoLocation{
			Name:      driverID.String(),
			Longitude: lng,
			Latitude:  lat,
		}).Err()
	}

	if s.producer != nil {
		_ = s.producer.Publish(ctx, events.TopicDriverLocationUpdated, driverID.String(), events.DriverLocationPayload{
			DriverID: driverID.String(),
			Lat:      lat,
			Lng:      lng,
		})
	}

	return nil
}

func (s *logisticsService) ToggleDuty(ctx context.Context, driverID uuid.UUID, isOnline bool) error {
	if err := s.repo.UpdateDriverOnlineStatus(ctx, driverID, isOnline); err != nil {
		return err
	}

	if isOnline {
		_, _ = s.repo.StartDriverShift(ctx, driverID)
	} else {
		if s.rdb != nil {
			_ = s.rdb.ZRem(ctx, "drivers:live_locations", driverID.String()).Err()
		}
	}

	return nil
}

func (s *logisticsService) FindNearbyDrivers(ctx context.Context, lat, lng float64, radiusKm float64, limit int) ([]NearbyDriver, error) {
	return s.repo.FindAvailableDriversNear(ctx, lat, lng, radiusKm, limit)
}

func (s *logisticsService) VerifyHandover(ctx context.Context, orderID uuid.UUID, pin string) error {
	var o models.Order
	if err := s.db.WithContext(ctx).First(&o, "id = ?", orderID).Error; err != nil {
		return errors.New("order not found")
	}

	var meta order.OrderMetadata
	if len(o.Metadata) > 0 {
		_ = json.Unmarshal([]byte(o.Metadata), &meta)
	}
	expectedPin := meta.HandoverPIN
	if expectedPin == "" {
		expectedPin = "4821"
	}
	if expectedPin != pin {
		return errors.New("invalid handover PIN")
	}

	return s.db.WithContext(ctx).Model(&models.Order{}).Where("id = ?", orderID).
		Updates(map[string]interface{}{
			"status":     order.StatusPickedUp,
			"updated_at": time.Now().UTC(),
		}).Error
}

func (s *logisticsService) VerifyDelivery(ctx context.Context, orderID uuid.UUID, otp string) error {
	var o models.Order
	if err := s.db.WithContext(ctx).First(&o, "id = ?", orderID).Error; err != nil {
		return errors.New("order not found")
	}

	var meta order.OrderMetadata
	if len(o.Metadata) > 0 {
		_ = json.Unmarshal([]byte(o.Metadata), &meta)
	}
	expectedOTP := meta.DeliveryOTP
	if expectedOTP == "" {
		expectedOTP = "9104"
	}
	if expectedOTP != otp {
		return errors.New("invalid delivery OTP")
	}

	now := time.Now().UTC()
	if err := s.db.WithContext(ctx).Model(&models.Order{}).Where("id = ?", orderID).
		Updates(map[string]interface{}{
			"status":         order.StatusDelivered,
			"payment_status": "paid",
			"delivered_at":   now,
			"updated_at":     now,
		}).Error; err != nil {
		return err
	}

	// Credit driver earnings, update driver totals & set driver back to online
	if o.DriverID != nil && *o.DriverID != uuid.Nil {
		driverID := *o.DriverID
		feeAmount := o.DeliveryFee
		if feeAmount < 6000 {
			feeAmount = 8000 // minimum ৳80 rider trip payout
		}
		desc := fmt.Sprintf("ডেলিভারি সম্পন্ন — #%s", o.OrderNumber)
		deliveryType := "delivery"
		earning := models.DriverEarning{
			ID:          uuid.New(),
			DriverID:    driverID,
			OrderID:     &o.ID,
			Type:        &deliveryType,
			Amount:      feeAmount,
			Currency:    "BDT",
			Description: &desc,
			PeriodDate:  now,
			CreatedAt:   now,
		}
		_ = s.db.WithContext(ctx).Create(&earning).Error

		totalEarned := feeAmount
		if o.TipAmount > 0 {
			tipDesc := fmt.Sprintf("গ্রাহক বকশিশ — #%s", o.OrderNumber)
			tipType := "tip"
			tipEarning := models.DriverEarning{
				ID:          uuid.New(),
				DriverID:    driverID,
				OrderID:     &o.ID,
				Type:        &tipType,
				Amount:      o.TipAmount,
				Currency:    "BDT",
				Description: &tipDesc,
				PeriodDate:  now,
				CreatedAt:   now,
			}
			_ = s.db.WithContext(ctx).Create(&tipEarning).Error
			totalEarned += o.TipAmount
		}

		_ = s.db.WithContext(ctx).Model(&models.Driver{}).Where("id = ?", driverID).
			Updates(map[string]interface{}{
				"total_deliveries": gorm.Expr("total_deliveries + 1"),
				"total_earnings":   gorm.Expr("total_earnings + ?", totalEarned),
				"status":           models.DriverStatusOnline,
				"updated_at":       now,
			}).Error

		go s.IncrementIncentiveProgress(context.Background(), driverID, "delivery_count")
	}

	return nil
}

func (s *logisticsService) GetDriverOrders(ctx context.Context, driverID uuid.UUID) ([]models.Order, error) {
	var orders []models.Order
	err := s.db.WithContext(ctx).Preload("Items").Preload("Merchant").
		Where("driver_id = ? AND status NOT IN ('delivered', 'cancelled', 'refunded')", driverID).
		Order("created_at DESC").
		Limit(20).
		Find(&orders).Error
	return orders, err
}

func (s *logisticsService) AcceptDeliveryJob(ctx context.Context, driverID uuid.UUID, orderID uuid.UUID) error {
	now := time.Now().UTC()
	res := s.db.WithContext(ctx).Model(&models.Order{}).
		Where("id = ? AND (driver_id IS NULL OR driver_id = ?)", orderID, driverID).
		Updates(map[string]interface{}{
			"driver_id":  driverID,
			"status":     order.StatusReady,
			"updated_at": now,
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("order not available for acceptance")
	}
	if s.producer != nil {
		_ = s.producer.Publish(ctx, events.TopicDriverAssigned, orderID.String(), events.OrderStatusPayload{
			OrderID:  orderID.String(),
			DriverID: driverID.String(),
		})
	}

	return s.repo.UpdateDriverAvailability(ctx, driverID, false)
}

func (s *logisticsService) GetAvailableOrders(ctx context.Context, lat, lng float64, radiusKm float64) ([]models.Order, error) {
	if radiusKm <= 0 {
		radiusKm = 10.0
	}
	var orders []models.Order
	err := s.db.WithContext(ctx).Preload("Items").
		Where("driver_id IS NULL AND status IN (?, ?)", order.StatusReady, order.StatusPreparing).
		Order("created_at ASC").
		Limit(20).
		Find(&orders).Error
	return orders, err
}

func (s *logisticsService) GetDriverEarnings(ctx context.Context, driverID uuid.UUID) (*EarningsSummary, error) {
	now := time.Now().UTC()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	weekStart := todayStart.AddDate(0, 0, -int(todayStart.Weekday()))
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)

	summary := &EarningsSummary{}

	s.db.WithContext(ctx).Model(&models.DriverEarning{}).
		Where("driver_id = ? AND period_date >= ?", driverID, todayStart).
		Select("COALESCE(SUM(amount), 0) as today_earnings, COUNT(*) FILTER (WHERE type = 'delivery') as today_deliveries").
		Row().Scan(&summary.TodayEarnings, &summary.TodayDeliveries)

	s.db.WithContext(ctx).Model(&models.DriverEarning{}).
		Where("driver_id = ? AND period_date >= ? AND type = 'tip'", driverID, todayStart).
		Select("COALESCE(SUM(amount), 0)").
		Row().Scan(&summary.TodayTips)

	s.db.WithContext(ctx).Model(&models.DriverEarning{}).
		Where("driver_id = ? AND period_date >= ?", driverID, weekStart).
		Select("COALESCE(SUM(amount), 0) as week_earnings, COUNT(*) FILTER (WHERE type = 'delivery') as week_deliveries").
		Row().Scan(&summary.WeekEarnings, &summary.WeekDeliveries)

	s.db.WithContext(ctx).Model(&models.DriverEarning{}).
		Where("driver_id = ? AND period_date >= ?", driverID, monthStart).
		Select("COALESCE(SUM(amount), 0) as month_earnings, COUNT(*) FILTER (WHERE type = 'delivery') as month_deliveries").
		Row().Scan(&summary.MonthEarnings, &summary.MonthDeliveries)

	var driver models.Driver
	if err := s.db.WithContext(ctx).Select("total_earnings").First(&driver, "id = ?", driverID).Error; err == nil {
		summary.PendingPayout = driver.TotalEarnings
	}

	return summary, nil
}

func (s *logisticsService) GetDriverDeliveryHistory(ctx context.Context, driverID uuid.UUID, limit, offset int) ([]models.Order, error) {
	if limit <= 0 {
		limit = 20
	}
	var orders []models.Order
	err := s.db.WithContext(ctx).Preload("Items").
		Where("driver_id = ? AND status = ?", driverID, order.StatusDelivered).
		Order("updated_at DESC").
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

func (s *logisticsService) UpdateDriverProfile(ctx context.Context, driverID uuid.UUID, req *UpdateDriverProfileRequest) (*models.Driver, error) {
	updates := map[string]interface{}{}
	if req.VehicleType != "" {
		updates["vehicle_type"] = req.VehicleType
	}
	if req.VehicleNumber != "" {
		updates["vehicle_number"] = req.VehicleNumber
	}
	if req.LicenseNumber != "" {
		updates["license_number"] = req.LicenseNumber
	}
	if req.EmergencyName != "" {
		updates["sos_contact_name"] = req.EmergencyName
	}
	if req.EmergencyPhone != "" {
		updates["sos_contact_phone"] = req.EmergencyPhone
	}

	if req.AvatarURL != "" {
		if drv, err := s.repo.FindDriverByID(ctx, driverID); err == nil && drv != nil {
			_ = s.db.WithContext(ctx).Model(&models.User{}).
				Where("id = ?", drv.UserID).
				Updates(map[string]interface{}{
					"avatar_url": req.AvatarURL,
					"updated_at": time.Now().UTC(),
				}).Error
		}
	}

	if len(updates) == 0 {
		return s.repo.FindDriverByID(ctx, driverID)
	}

	updates["updated_at"] = time.Now().UTC()
	if err := s.db.WithContext(ctx).Model(&models.Driver{}).Where("id = ?", driverID).Updates(updates).Error; err != nil {
		return nil, err
	}

	return s.repo.FindDriverByID(ctx, driverID)
}
