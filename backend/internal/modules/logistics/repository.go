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
}

type LogisticsRepository interface {
	FindDriverByID(ctx context.Context, id uuid.UUID) (*models.Driver, error)
	FindDriverByUserID(ctx context.Context, userID uuid.UUID) (*models.Driver, error)
	UpdateDriverLocation(ctx context.Context, driverID uuid.UUID, lat, lng float64) error
	UpdateDriverOnlineStatus(ctx context.Context, driverID uuid.UUID, isOnline bool) error
	UpdateDriverAvailability(ctx context.Context, driverID uuid.UUID, isAvailable bool) error
	FindAvailableDriversNear(ctx context.Context, lat, lng float64, radiusKm float64, limit int) ([]NearbyDriver, error)
	StartDriverShift(ctx context.Context, driverID uuid.UUID) (*models.DriverShift, error)
	EndDriverShift(ctx context.Context, shiftID uuid.UUID) error
}

type logisticsRepository struct {
	db *gorm.DB
}

func NewLogisticsRepository(db *gorm.DB) LogisticsRepository {
	return &logisticsRepository{db: db}
}

func (r *logisticsRepository) FindDriverByID(ctx context.Context, id uuid.UUID) (*models.Driver, error) {
	var driver models.Driver
	err := r.db.WithContext(ctx).First(&driver, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &driver, err
}

func (r *logisticsRepository) FindDriverByUserID(ctx context.Context, userID uuid.UUID) (*models.Driver, error) {
	var driver models.Driver
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).First(&driver).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &driver, err
}

func (r *logisticsRepository) UpdateDriverLocation(ctx context.Context, driverID uuid.UUID, lat, lng float64) error {
	return r.db.WithContext(ctx).Exec(`
		UPDATE drivers
		SET current_location = ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography,
		    last_location_update = now(),
		    updated_at = now()
		WHERE id = ?`, lng, lat, driverID).Error
}

func (r *logisticsRepository) UpdateDriverOnlineStatus(ctx context.Context, driverID uuid.UUID, isOnline bool) error {
	status := models.DriverStatusOffline
	if isOnline {
		status = models.DriverStatusOnline
	}
	return r.db.WithContext(ctx).Model(&models.Driver{}).
		Where("id = ? AND status != ?", driverID, models.DriverStatusSuspended).
		Updates(map[string]interface{}{
			"status":     status,
			"updated_at": time.Now().UTC(),
		}).Error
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
