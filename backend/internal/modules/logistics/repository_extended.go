package logistics

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"gorm.io/gorm"
)

// ── Onboarding ──────────────────────────────────────────────────────

func (r *logisticsRepository) CreateOnboardingApplication(ctx context.Context, app *models.DriverOnboardingApplication) error {
	return r.db.WithContext(ctx).Create(app).Error
}

func (r *logisticsRepository) GetOnboardingByUserID(ctx context.Context, userID uuid.UUID) (*models.DriverOnboardingApplication, error) {
	var app models.DriverOnboardingApplication
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Order("created_at DESC").First(&app).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &app, err
}

func (r *logisticsRepository) GetOnboardingByID(ctx context.Context, id uuid.UUID) (*models.DriverOnboardingApplication, error) {
	var app models.DriverOnboardingApplication
	err := r.db.WithContext(ctx).Preload("User").First(&app, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &app, err
}

func (r *logisticsRepository) UpdateOnboarding(ctx context.Context, id uuid.UUID, updates map[string]interface{}) error {
	return r.db.WithContext(ctx).Model(&models.DriverOnboardingApplication{}).Where("id = ?", id).Updates(updates).Error
}

func (r *logisticsRepository) ListPendingOnboardings(ctx context.Context, limit, offset int) ([]models.DriverOnboardingApplication, int64, error) {
	if limit <= 0 {
		limit = 20
	}
	var total int64
	r.db.WithContext(ctx).Model(&models.DriverOnboardingApplication{}).
		Where("status IN ('pending','documents_uploaded','under_review')").
		Count(&total)

	var apps []models.DriverOnboardingApplication
	err := r.db.WithContext(ctx).Preload("User").
		Where("status IN ('pending','documents_uploaded','under_review')").
		Order("created_at ASC").Offset(offset).Limit(limit).Find(&apps).Error
	return apps, total, err
}

func (r *logisticsRepository) ApproveOnboarding(ctx context.Context, appID, reviewerID uuid.UUID) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var app models.DriverOnboardingApplication
		if err := tx.First(&app, "id = ?", appID).Error; err != nil {
			return err
		}

		now := time.Now().UTC()
		if err := tx.Model(&app).Updates(map[string]interface{}{
			"status":      models.OnboardingApproved,
			"reviewed_by": reviewerID,
			"reviewed_at": now,
			"updated_at":  now,
		}).Error; err != nil {
			return err
		}

		driver := models.Driver{
			UserID:        app.UserID,
			VehicleType:   app.VehicleType,
			VehicleNumber: app.VehicleNumber,
			LicenseNumber: app.LicenseNumber,
			LicenseExpiry: app.LicenseExpiry,
			NIDNumber:     app.NIDNumber,
			CityID:        app.CityID,
			Status:        models.DriverStatusOffline,
			IsVerified:    true,
		}
		return tx.Create(&driver).Error
	})
}

// ── SOS ─────────────────────────────────────────────────────────────

func (r *logisticsRepository) CreateSOSEvent(ctx context.Context, sos *models.DriverSOSEvent) error {
	return r.db.WithContext(ctx).Create(sos).Error
}

func (r *logisticsRepository) GetActiveSOSByDriver(ctx context.Context, driverID uuid.UUID) (*models.DriverSOSEvent, error) {
	var sos models.DriverSOSEvent
	err := r.db.WithContext(ctx).Where("driver_id = ? AND status = 'active'", driverID).First(&sos).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &sos, err
}

func (r *logisticsRepository) UpdateSOSStatus(ctx context.Context, sosID uuid.UUID, status string, acknowledgedBy *uuid.UUID) error {
	updates := map[string]interface{}{"status": status}
	now := time.Now().UTC()
	if status == models.SOSStatusAcknowledged {
		updates["acknowledged_at"] = now
		updates["acknowledged_by"] = acknowledgedBy
	}
	if status == models.SOSStatusResolved || status == models.SOSStatusFalseAlarm {
		updates["resolved_at"] = now
	}
	return r.db.WithContext(ctx).Model(&models.DriverSOSEvent{}).Where("id = ?", sosID).Updates(updates).Error
}

func (r *logisticsRepository) ListActiveSOSEvents(ctx context.Context, limit int) ([]models.DriverSOSEvent, error) {
	if limit <= 0 {
		limit = 50
	}
	var events []models.DriverSOSEvent
	err := r.db.WithContext(ctx).Preload("Driver").Preload("Driver.User").
		Where("status IN ('active','acknowledged')").
		Order("created_at DESC").Limit(limit).Find(&events).Error
	return events, err
}

// ── Incentives ──────────────────────────────────────────────────────

func (r *logisticsRepository) GetActiveIncentiveRules(ctx context.Context) ([]models.DriverIncentiveRule, error) {
	var rules []models.DriverIncentiveRule
	now := time.Now().UTC()
	err := r.db.WithContext(ctx).
		Where("is_active = true AND (starts_at IS NULL OR starts_at <= ?) AND (ends_at IS NULL OR ends_at >= ?)", now, now).
		Order("bonus_amount DESC").Find(&rules).Error
	return rules, err
}

func (r *logisticsRepository) GetDriverIncentiveProgress(ctx context.Context, driverID uuid.UUID, periodDate time.Time) ([]models.DriverIncentiveProgress, error) {
	var progress []models.DriverIncentiveProgress
	err := r.db.WithContext(ctx).Preload("Rule").
		Where("driver_id = ? AND period_date = ?", driverID, periodDate).
		Find(&progress).Error
	return progress, err
}

func (r *logisticsRepository) UpsertIncentiveProgress(ctx context.Context, driverID, ruleID uuid.UUID, periodDate time.Time, increment int, target int) error {
	sql := `
		INSERT INTO driver_incentive_progress (id, driver_id, rule_id, period_date, current_value, target_value, created_at)
		VALUES (gen_random_uuid(), ?, ?, ?, ?, ?, now())
		ON CONFLICT (driver_id, rule_id, period_date)
		DO UPDATE SET current_value = driver_incentive_progress.current_value + ?,
		              is_completed = (driver_incentive_progress.current_value + ?) >= driver_incentive_progress.target_value,
		              completed_at = CASE WHEN (driver_incentive_progress.current_value + ?) >= driver_incentive_progress.target_value
		                             THEN COALESCE(driver_incentive_progress.completed_at, now())
		                             ELSE driver_incentive_progress.completed_at END`
	return r.db.WithContext(ctx).Exec(sql, driverID, ruleID, periodDate, increment, target, increment, increment, increment).Error
}

// ── Cashout ─────────────────────────────────────────────────────────

func (r *logisticsRepository) CreateCashoutRequest(ctx context.Context, req *models.DriverCashoutRequest) error {
	return r.db.WithContext(ctx).Create(req).Error
}

func (r *logisticsRepository) GetCashoutSummary(ctx context.Context, driverID uuid.UUID) (*CashoutSummary, error) {
	var driver models.Driver
	if err := r.db.WithContext(ctx).Select("total_earnings").First(&driver, "id = ?", driverID).Error; err != nil {
		return nil, err
	}

	var pendingSum int64
	r.db.WithContext(ctx).Model(&models.DriverCashoutRequest{}).
		Where("driver_id = ? AND status IN ('pending','processing')", driverID).
		Select("COALESCE(SUM(amount), 0)").Row().Scan(&pendingSum)

	var completedSum int64
	r.db.WithContext(ctx).Model(&models.DriverCashoutRequest{}).
		Where("driver_id = ? AND status = 'completed'", driverID).
		Select("COALESCE(SUM(amount), 0)").Row().Scan(&completedSum)

	return &CashoutSummary{
		AvailableBalance: driver.TotalEarnings - pendingSum,
		PendingCashouts:  pendingSum,
		TotalCashedOut:   completedSum,
	}, nil
}

func (r *logisticsRepository) GetDriverCashoutHistory(ctx context.Context, driverID uuid.UUID, limit int) ([]models.DriverCashoutRequest, error) {
	if limit <= 0 {
		limit = 20
	}
	var reqs []models.DriverCashoutRequest
	err := r.db.WithContext(ctx).Where("driver_id = ?", driverID).
		Order("created_at DESC").Limit(limit).Find(&reqs).Error
	return reqs, err
}

// ── Batch Orders ────────────────────────────────────────────────────

func (r *logisticsRepository) CreateBatchGroup(ctx context.Context, batch *models.BatchDeliveryGroup) error {
	return r.db.WithContext(ctx).Create(batch).Error
}

func (r *logisticsRepository) GetActiveBatchByDriver(ctx context.Context, driverID uuid.UUID) (*models.BatchDeliveryGroup, error) {
	var batch models.BatchDeliveryGroup
	err := r.db.WithContext(ctx).Preload("Items").Preload("Items.Order").
		Where("driver_id = ? AND status = 'active'", driverID).
		First(&batch).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &batch, err
}

func (r *logisticsRepository) UpdateBatchItemStatus(ctx context.Context, itemID uuid.UUID, status string) error {
	updates := map[string]interface{}{"status": status}
	now := time.Now().UTC()
	if status == models.BatchItemPickedUp {
		updates["picked_up_at"] = now
	} else if status == models.BatchItemDelivered {
		updates["delivered_at"] = now
	}
	return r.db.WithContext(ctx).Model(&models.BatchDeliveryItem{}).Where("id = ?", itemID).Updates(updates).Error
}

func (r *logisticsRepository) CompleteBatch(ctx context.Context, batchID uuid.UUID) error {
	now := time.Now().UTC()
	return r.db.WithContext(ctx).Model(&models.BatchDeliveryGroup{}).Where("id = ?", batchID).
		Updates(map[string]interface{}{"status": models.BatchStatusCompleted, "completed_at": now}).Error
}

// ── Heatmap ─────────────────────────────────────────────────────────

func (r *logisticsRepository) GetLatestHeatmapData(ctx context.Context, cityID *uuid.UUID) ([]HeatmapPoint, error) {
	query := r.db.WithContext(ctx).Model(&models.DemandHeatmapSnapshot{}).
		Select("latitude as lat, longitude as lng, demand_score, active_orders, active_drivers, surge_multiplier").
		Where("recorded_at > ?", time.Now().UTC().Add(-30*time.Minute)).
		Order("demand_score DESC").Limit(100)

	if cityID != nil {
		query = query.Where("city_id = ?", *cityID)
	}

	var points []HeatmapPoint
	err := query.Scan(&points).Error
	return points, err
}

func (r *logisticsRepository) GenerateHeatmapSnapshot(ctx context.Context) error {
	sql := `
		INSERT INTO demand_heatmap_snapshots (id, latitude, longitude, demand_score, active_orders, active_drivers, surge_multiplier, recorded_at)
		SELECT
			gen_random_uuid(),
			ROUND(CAST(ST_Y(d.current_location::geometry) AS numeric), 3),
			ROUND(CAST(ST_X(d.current_location::geometry) AS numeric), 3),
			COALESCE(order_counts.cnt, 0) * 10.0 - COALESCE(driver_counts.cnt, 0) * 5.0,
			COALESCE(order_counts.cnt, 0),
			COALESCE(driver_counts.cnt, 0),
			CASE
				WHEN COALESCE(driver_counts.cnt, 0) = 0 THEN 2.0
				WHEN COALESCE(order_counts.cnt, 0)::float / GREATEST(driver_counts.cnt, 1) > 3 THEN 1.5
				WHEN COALESCE(order_counts.cnt, 0)::float / GREATEST(driver_counts.cnt, 1) > 2 THEN 1.3
				ELSE 1.0
			END,
			now()
		FROM drivers d
		LEFT JOIN LATERAL (
			SELECT COUNT(*) as cnt FROM orders o
			WHERE o.status IN ('pending','preparing','ready')
			AND o.delivery_lat IS NOT NULL
			AND ST_DWithin(
				ST_SetSRID(ST_MakePoint(o.delivery_lng, o.delivery_lat), 4326)::geography,
				d.current_location, 3000
			)
		) order_counts ON true
		LEFT JOIN LATERAL (
			SELECT COUNT(*) as cnt FROM drivers d2
			WHERE d2.status = 'online' AND d2.id != d.id
			AND d2.current_location IS NOT NULL
			AND ST_DWithin(d2.current_location, d.current_location, 3000)
		) driver_counts ON true
		WHERE d.status = 'online' AND d.current_location IS NOT NULL
		LIMIT 200`
	return r.db.WithContext(ctx).Exec(sql).Error
}

// ── Smart Dispatch ──────────────────────────────────────────────────

func (r *logisticsRepository) FindSmartDispatchCandidates(ctx context.Context, lat, lng float64, radiusKm float64, limit int) ([]SmartDispatchCandidate, error) {
	if limit <= 0 {
		limit = 5
	}
	if radiusKm <= 0 {
		radiusKm = 5.0
	}

	query := fmt.Sprintf(`
		SELECT
			d.id as driver_id,
			ST_Distance(d.current_location, ST_SetSRID(ST_MakePoint($1, $2), 4326)::geography) / 1000.0 AS distance_km,
			d.rating_avg,
			d.total_deliveries,
			(
				(1.0 - LEAST(ST_Distance(d.current_location, ST_SetSRID(ST_MakePoint($1, $2), 4326)::geography) / 1000.0 / %.1f, 1.0)) * 40 +
				d.rating_avg * 8 +
				LEAST(d.total_deliveries::float / 100.0, 1.0) * 12
			) AS score
		FROM drivers d
		WHERE d.status = 'online'
		  AND d.is_verified = true
		  AND d.deleted_at IS NULL
		  AND d.current_location IS NOT NULL
		  AND ST_DWithin(d.current_location, ST_SetSRID(ST_MakePoint($1, $2), 4326)::geography, $3)
		ORDER BY score DESC
		LIMIT $4`, radiusKm)

	var candidates []SmartDispatchCandidate
	err := r.db.WithContext(ctx).Raw(query, lng, lat, radiusKm*1000, limit).Scan(&candidates).Error
	return candidates, err
}

// ── Ride-hailing ────────────────────────────────────────────────────

func (r *logisticsRepository) CreateRideTrip(ctx context.Context, ride *models.RideTrip) error {
	return r.db.WithContext(ctx).Create(ride).Error
}

func (r *logisticsRepository) GetRideTripByID(ctx context.Context, id uuid.UUID) (*models.RideTrip, error) {
	var ride models.RideTrip
	err := r.db.WithContext(ctx).
		Preload("Rider").
		Preload("Driver").
		Preload("Driver.User").
		First(&ride, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &ride, err
}

func (r *logisticsRepository) UpdateRideTrip(ctx context.Context, id uuid.UUID, updates map[string]interface{}) error {
	return r.db.WithContext(ctx).Model(&models.RideTrip{}).Where("id = ?", id).Updates(updates).Error
}

// AcceptRideAtomic prevents double-accept race conditions when two drivers click Accept simultaneously.
func (r *logisticsRepository) AcceptRideAtomic(ctx context.Context, rideID, driverID uuid.UUID) (bool, error) {
	now := time.Now().UTC()
	res := r.db.WithContext(ctx).
		Model(&models.RideTrip{}).
		Where("id = ? AND status = ? AND driver_id IS NULL", rideID, models.RideStatusRequested).
		Updates(map[string]interface{}{
			"driver_id":   driverID,
			"status":      models.RideStatusAccepted,
			"accepted_at": now,
		})
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected == 1, nil
}

func (r *logisticsRepository) ListAvailableRides(ctx context.Context, limit int) ([]models.RideTrip, error) {
	if limit <= 0 || limit > 50 {
		limit = 25
	}
	var rides []models.RideTrip
	err := r.db.WithContext(ctx).
		Preload("Rider").
		Where("status = ? AND driver_id IS NULL", models.RideStatusRequested).
		Order("requested_at DESC").
		Limit(limit).
		Find(&rides).Error
	return rides, err
}

func (r *logisticsRepository) GetActiveRideByRider(ctx context.Context, riderID uuid.UUID) (*models.RideTrip, error) {
	var ride models.RideTrip
	err := r.db.WithContext(ctx).
		Preload("Rider").
		Preload("Driver").
		Preload("Driver.User").
		Where("rider_id = ? AND status NOT IN ('completed','cancelled')", riderID).
		Order("created_at DESC").First(&ride).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &ride, err
}

func (r *logisticsRepository) GetActiveRideByDriver(ctx context.Context, driverID uuid.UUID) (*models.RideTrip, error) {
	var ride models.RideTrip
	err := r.db.WithContext(ctx).
		Preload("Rider").
		Preload("Driver").
		Preload("Driver.User").
		Where("driver_id = ? AND status NOT IN ('completed','cancelled')", driverID).
		Order("created_at DESC").First(&ride).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &ride, err
}

func (r *logisticsRepository) GetRiderTrips(ctx context.Context, riderID uuid.UUID, limit, offset int) ([]models.RideTrip, error) {
	if limit <= 0 {
		limit = 20
	}
	var trips []models.RideTrip
	err := r.db.WithContext(ctx).
		Preload("Rider").
		Preload("Driver").
		Preload("Driver.User").
		Where("rider_id = ?", riderID).
		Order("created_at DESC").Offset(offset).Limit(limit).Find(&trips).Error
	return trips, err
}

func (r *logisticsRepository) GetDriverTrips(ctx context.Context, driverID uuid.UUID, limit, offset int) ([]models.RideTrip, error) {
	if limit <= 0 {
		limit = 20
	}
	var trips []models.RideTrip
	err := r.db.WithContext(ctx).
		Preload("Rider").
		Preload("Driver").
		Preload("Driver.User").
		Where("driver_id = ?", driverID).
		Order("created_at DESC").Offset(offset).Limit(limit).Find(&trips).Error
	return trips, err
}
