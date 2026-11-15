package logistics

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
)

type NearbyRider struct {
	Rider
	DistanceKm float64 `json:"distance_km"`
}

type LogisticsRepository interface {
	FindRiderByID(ctx context.Context, id uint) (*Rider, error)
	FindRiderByUserID(ctx context.Context, userID uint) (*Rider, error)
	UpdateRiderLocation(ctx context.Context, riderID uint, lat, lng float64) error
	UpdateRiderOnlineStatus(ctx context.Context, riderID uint, isOnline bool) error
	UpdateRiderBusyStatus(ctx context.Context, riderID uint, isBusy bool) error
	FindAvailableRidersNear(ctx context.Context, lat, lng float64, radiusKm float64, limit int) ([]NearbyRider, error)
	StartRiderShift(ctx context.Context, riderID uint) (*RiderShift, error)
	EndRiderShift(ctx context.Context, shiftID uint) error
	CreateParcelDelivery(ctx context.Context, parcel *ParcelDelivery) error
	GetParcelByOrderID(ctx context.Context, orderID uint) (*ParcelDelivery, error)
	CreateCourierConsignment(ctx context.Context, consignment *CourierConsignment) error
	GetCourierConsignmentByTracking(ctx context.Context, trackingCode string) (*CourierConsignment, error)
	UpdateCourierStatus(ctx context.Context, trackingCode string, status string, rawResponse string) error
}

type logisticsRepository struct {
	db *gorm.DB
}

func NewLogisticsRepository(db *gorm.DB) LogisticsRepository {
	return &logisticsRepository{db: db}
}

func (r *logisticsRepository) FindRiderByID(ctx context.Context, id uint) (*Rider, error) {
	var rider Rider
	err := r.db.WithContext(ctx).First(&rider, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &rider, err
}

func (r *logisticsRepository) FindRiderByUserID(ctx context.Context, userID uint) (*Rider, error) {
	var rider Rider
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).First(&rider).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &rider, err
}

func (r *logisticsRepository) UpdateRiderLocation(ctx context.Context, riderID uint, lat, lng float64) error {
	return r.db.WithContext(ctx).Model(&Rider{}).Where("id = ?", riderID).Updates(map[string]interface{}{
		"current_lat": lat,
		"current_lng": lng,
		"updated_at":  time.Now().UTC(),
	}).Error
}

func (r *logisticsRepository) UpdateRiderOnlineStatus(ctx context.Context, riderID uint, isOnline bool) error {
	return r.db.WithContext(ctx).Model(&Rider{}).Where("id = ?", riderID).Updates(map[string]interface{}{
		"is_online":  isOnline,
		"updated_at": time.Now().UTC(),
	}).Error
}

func (r *logisticsRepository) UpdateRiderBusyStatus(ctx context.Context, riderID uint, isBusy bool) error {
	return r.db.WithContext(ctx).Model(&Rider{}).Where("id = ?", riderID).Updates(map[string]interface{}{
		"is_busy":    isBusy,
		"updated_at": time.Now().UTC(),
	}).Error
}

// FindAvailableRidersNear performs an ultra-fast Haversine distance search in SQL
func (r *logisticsRepository) FindAvailableRidersNear(ctx context.Context, lat, lng float64, radiusKm float64, limit int) ([]NearbyRider, error) {
	if limit <= 0 {
		limit = 10
	}
	if radiusKm <= 0 {
		radiusKm = 10.0
	}

	haversineQuery := `
		SELECT * FROM (
			SELECT *, (
				6371 * acos(
					cos(radians(?)) * cos(radians(current_lat)) *
					cos(radians(current_lng) - radians(?)) +
					sin(radians(?)) * sin(radians(current_lat))
				)
			) AS distance_km
			FROM riders
			WHERE is_online = true AND is_busy = false AND is_approved = true
		) AS nearby_riders
		WHERE distance_km <= ?
		ORDER BY distance_km ASC
		LIMIT ?
	`

	var results []NearbyRider
	err := r.db.WithContext(ctx).Raw(haversineQuery, lat, lng, lat, radiusKm, limit).Scan(&results).Error
	return results, err
}

func (r *logisticsRepository) StartRiderShift(ctx context.Context, riderID uint) (*RiderShift, error) {
	shift := RiderShift{
		RiderID:   riderID,
		StartedAt: time.Now().UTC(),
	}
	err := r.db.WithContext(ctx).Create(&shift).Error
	if err != nil {
		return nil, err
	}
	_ = r.UpdateRiderOnlineStatus(ctx, riderID, true)
	return &shift, nil
}

func (r *logisticsRepository) EndRiderShift(ctx context.Context, shiftID uint) error {
	var shift RiderShift
	if err := r.db.WithContext(ctx).First(&shift, shiftID).Error; err != nil {
		return err
	}

	now := time.Now().UTC()
	durationHours := now.Sub(shift.StartedAt).Hours()
	if durationHours < 0 {
		durationHours = 0
	}

	err := r.db.WithContext(ctx).Model(&shift).Updates(map[string]interface{}{
		"ended_at":    now,
		"total_hours": durationHours,
	}).Error

	if err == nil {
		_ = r.UpdateRiderOnlineStatus(ctx, shift.RiderID, false)
	}
	return err
}

func (r *logisticsRepository) CreateParcelDelivery(ctx context.Context, parcel *ParcelDelivery) error {
	return r.db.WithContext(ctx).Create(parcel).Error
}

func (r *logisticsRepository) GetParcelByOrderID(ctx context.Context, orderID uint) (*ParcelDelivery, error) {
	var parcel ParcelDelivery
	err := r.db.WithContext(ctx).Where("order_id = ?", orderID).First(&parcel).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &parcel, err
}

func (r *logisticsRepository) CreateCourierConsignment(ctx context.Context, consignment *CourierConsignment) error {
	return r.db.WithContext(ctx).Create(consignment).Error
}

func (r *logisticsRepository) GetCourierConsignmentByTracking(ctx context.Context, trackingCode string) (*CourierConsignment, error) {
	var consignment CourierConsignment
	err := r.db.WithContext(ctx).Where("tracking_code = ?", trackingCode).First(&consignment).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &consignment, err
}

func (r *logisticsRepository) UpdateCourierStatus(ctx context.Context, trackingCode string, status string, rawResponse string) error {
	updates := map[string]interface{}{
		"courier_status": status,
		"updated_at":     time.Now().UTC(),
	}
	if rawResponse != "" {
		updates["raw_response"] = rawResponse
	}
	res := r.db.WithContext(ctx).Model(&CourierConsignment{}).Where("tracking_code = ?", trackingCode).Updates(updates)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("courier consignment with tracking %s not found", trackingCode)
	}
	return nil
}
