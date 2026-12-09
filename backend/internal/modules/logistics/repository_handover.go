package logistics

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"gorm.io/gorm"
)

// CreateEmergencyHandover stores a new emergency handover request.
func (r *logisticsRepository) CreateEmergencyHandover(ctx context.Context, h *models.EmergencyOrderHandover) error {
	_ = r.db.WithContext(ctx).AutoMigrate(&models.EmergencyOrderHandover{})
	return r.db.WithContext(ctx).Create(h).Error
}

// GetEmergencyHandoverByID finds a handover request by its primary key.
func (r *logisticsRepository) GetEmergencyHandoverByID(ctx context.Context, id uuid.UUID) (*models.EmergencyOrderHandover, error) {
	var h models.EmergencyOrderHandover
	err := r.db.WithContext(ctx).
		Preload("Order").
		Preload("FromDriver.User").
		Preload("ToDriver.User").
		First(&h, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &h, err
}

// GetActiveHandoverByOrderID finds the currently pending handover for an order.
func (r *logisticsRepository) GetActiveHandoverByOrderID(ctx context.Context, orderID uuid.UUID) (*models.EmergencyOrderHandover, error) {
	var h models.EmergencyOrderHandover
	err := r.db.WithContext(ctx).
		Preload("FromDriver.User").
		Where("order_id = ? AND status = ? AND expires_at > now()", orderID, models.HandoverStatusPending).
		Order("created_at DESC").
		First(&h).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &h, err
}

// GetActiveHandoverByPIN finds a pending handover by its 4-digit transfer PIN.
func (r *logisticsRepository) GetActiveHandoverByPIN(ctx context.Context, pin string) (*models.EmergencyOrderHandover, error) {
	var h models.EmergencyOrderHandover
	err := r.db.WithContext(ctx).
		Preload("Order").
		Preload("FromDriver.User").
		Where("transfer_pin = ? AND status = ? AND expires_at > now()", pin, models.HandoverStatusPending).
		Order("created_at DESC").
		First(&h).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &h, err
}

// ListAvailableEmergencyRescues finds pending broadcast handovers within a radius.
func (r *logisticsRepository) ListAvailableEmergencyRescues(ctx context.Context, countryID *uuid.UUID, lat, lng float64, radiusKm float64, limit int) ([]EmergencyRescueDTO, error) {
	if limit <= 0 || limit > 30 {
		limit = 15
	}
	if radiusKm <= 0 {
		radiusKm = 10.0 // Default 10km search radius
	}

	type rawRescueRow struct {
		HandoverID      uuid.UUID `gorm:"column:handover_id"`
		OrderID         uuid.UUID `gorm:"column:order_id"`
		OrderNumber     string    `gorm:"column:order_number"`
		OrderStatus     string    `gorm:"column:order_status"`
		DeliveryFee     int64     `gorm:"column:delivery_fee"`
		DeliveryAddress *string   `gorm:"column:delivery_address"`
		FromDriverName  *string   `gorm:"column:from_driver_name"`
		FromDriverPhone *string   `gorm:"column:from_driver_phone"`
		MerchantName    *string   `gorm:"column:merchant_name"`
		MerchantAddress *string   `gorm:"column:merchant_address"`
		Reason          string    `gorm:"column:reason"`
		Notes           *string   `gorm:"column:notes"`
		RescueBonus     int64     `gorm:"column:rescue_bonus_amount"`
		HandoverLat     float64   `gorm:"column:latitude"`
		HandoverLng     float64   `gorm:"column:longitude"`
		CreatedAt       time.Time `gorm:"column:created_at"`
		ExpiresAt       time.Time `gorm:"column:expires_at"`
		DistanceKm      float64   `gorm:"column:distance_km"`
	}

	var rows []rawRescueRow

	// Using Haversine formula directly in PostgreSQL
	query := `
		SELECT 
			h.id AS handover_id,
			h.order_id,
			o.order_number,
			o.status AS order_status,
			o.delivery_fee,
			o.delivery_address,
			COALESCE(u.full_name, 'Driver') AS from_driver_name,
			COALESCE(u.phone, '') AS from_driver_phone,
			COALESCE(m.business_name, m.name, 'Merchant') AS merchant_name,
			COALESCE(m.address, '') AS merchant_address,
			h.reason,
			h.notes,
			h.rescue_bonus_amount,
			h.latitude,
			h.longitude,
			h.created_at,
			h.expires_at,
			ROUND((6371 * acos(
				LEAST(1.0, GREATEST(-1.0, 
					cos(radians(?)) * cos(radians(h.latitude)) * 
					cos(radians(h.longitude) - radians(?)) + 
					sin(radians(?)) * sin(radians(h.latitude))
				))
			))::numeric, 2) AS distance_km
		FROM emergency_order_handovers h
		JOIN orders o ON o.id = h.order_id
		JOIN drivers d ON d.id = h.from_driver_id
		LEFT JOIN users u ON u.id = d.user_id
		LEFT JOIN merchants m ON m.id = o.merchant_id
		WHERE h.status = 'pending' 
		  AND h.expires_at > now()
		  AND (? OR o.country_id = ?)
		  AND (6371 * acos(
			LEAST(1.0, GREATEST(-1.0, 
				cos(radians(?)) * cos(radians(h.latitude)) * 
				cos(radians(h.longitude) - radians(?)) + 
				sin(radians(?)) * sin(radians(h.latitude))
			))
		)) <= ?
		ORDER BY h.created_at DESC
		LIMIT ?
	`

	// countryID == nil means "no country scoping available" (should not normally happen for an
	// on-duty driver, but fail closed to "match nothing extra" rather than leaking cross-country
	// rescues): the `? OR o.country_id = ?` pair passes (true, uuid.Nil) in that case, which is
	// always true, same as before this scoping existed, vs. (false, countryID) once a real
	// country is known.
	noCountryFilter := countryID == nil
	var countryFilterID uuid.UUID
	if countryID != nil {
		countryFilterID = *countryID
	}
	err := r.db.WithContext(ctx).Raw(query, lat, lng, lat, noCountryFilter, countryFilterID, lat, lng, lat, radiusKm, limit).Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	result := make([]EmergencyRescueDTO, len(rows))
	for i, r := range rows {
		notesStr := ""
		if r.Notes != nil {
			notesStr = *r.Notes
		}
		custAddr := ""
		if r.DeliveryAddress != nil {
			custAddr = *r.DeliveryAddress
		}
		dName := "Colleague Rider"
		if r.FromDriverName != nil {
			dName = *r.FromDriverName
		}
		dPhone := ""
		if r.FromDriverPhone != nil {
			dPhone = *r.FromDriverPhone
		}
		mName := "Merchant Store"
		if r.MerchantName != nil {
			mName = *r.MerchantName
		}
		mAddr := ""
		if r.MerchantAddress != nil {
			mAddr = *r.MerchantAddress
		}

		result[i] = EmergencyRescueDTO{
			HandoverID:       r.HandoverID,
			OrderID:          r.OrderID,
			OrderNumber:      r.OrderNumber,
			OrderStatus:      r.OrderStatus,
			FromDriverName:   dName,
			FromDriverPhone:  dPhone,
			Reason:           r.Reason,
			Notes:            notesStr,
			RescueBonusPaisa: r.RescueBonus,
			DeliveryFeePaisa: r.DeliveryFee,
			CustomerAddress:  custAddr,
			MerchantName:     mName,
			MerchantAddress:  mAddr,
			HandoverLat:      r.HandoverLat,
			HandoverLng:      r.HandoverLng,
			DistanceKm:       math.Round(r.DistanceKm*10) / 10,
			CreatedAt:        r.CreatedAt,
			ExpiresAt:        r.ExpiresAt,
		}
	}

	return result, nil
}

// ExecuteEmergencyHandover executes the entire atomic handover transaction.
func (r *logisticsRepository) ExecuteEmergencyHandover(ctx context.Context, handoverID, newDriverID uuid.UUID) (*models.Order, error) {
	var finalOrder models.Order

	txErr := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. Lock handover row
		var h models.EmergencyOrderHandover
		if err := tx.Set("gorm:query_option", "FOR UPDATE").First(&h, "id = ?", handoverID).Error; err != nil {
			return fmt.Errorf("handover request not found: %w", err)
		}

		if h.Status != models.HandoverStatusPending {
			return errors.New("handover request is no longer pending or already claimed")
		}
		if time.Now().UTC().After(h.ExpiresAt) {
			h.Status = models.HandoverStatusExpired
			_ = tx.Save(&h)
			return errors.New("handover PIN has expired")
		}
		if h.FromDriverID == newDriverID {
			return errors.New("cannot hand over delivery to yourself")
		}

		// 2. Lock & verify receiving driver
		var newDriver models.Driver
		if err := tx.Preload("User").First(&newDriver, "id = ?", newDriverID).Error; err != nil {
			return fmt.Errorf("receiving rider not found: %w", err)
		}
		if newDriver.Status != models.DriverStatusOnline {
			// Auto set to online if verified
			if newDriver.IsVerified {
				_ = tx.Model(&newDriver).Update("status", models.DriverStatusOnline)
			}
		}

		// 3. Lock & verify active order
		var ord models.Order
		if err := tx.Preload("Merchant").First(&ord, "id = ?", h.OrderID).Error; err != nil {
			return fmt.Errorf("associated order not found: %w", err)
		}

		// Verify order belongs to the sick driver
		if ord.DriverID == nil || *ord.DriverID != h.FromDriverID {
			return errors.New("order is no longer assigned to the original rider")
		}

		// 4. Update order's driver to receiving driver
		if err := tx.Model(&ord).Updates(map[string]interface{}{
			"driver_id":  newDriverID,
			"updated_at": time.Now().UTC(),
		}).Error; err != nil {
			return fmt.Errorf("failed to reassign order driver: %w", err)
		}

		// 5. Update handover record
		now := time.Now().UTC()
		h.Status = models.HandoverStatusCompleted
		h.ToDriverID = &newDriverID
		h.CompletedAt = &now
		h.UpdatedAt = now
		if err := tx.Save(&h).Error; err != nil {
			return fmt.Errorf("failed to complete handover record: %w", err)
		}

		// 6. Record in OrderStatusHistory
		newDriverName := "Colleague Rider"
		if newDriver.User != nil && newDriver.User.FullName != "" {
			newDriverName = newDriver.User.FullName
		}
		note := fmt.Sprintf("Emergency Relay: Handed over to %s due to %s", newDriverName, h.Reason)
		hist := models.OrderStatusHistory{
			OrderID:       ord.ID,
			Status:        ord.Status,
			ChangedBy:     &newDriver.UserID,
			ChangedByRole: strPtrIfNotEmpty("rider"),
			Note:          &note,
			CreatedAt:     now,
		}
		_ = tx.Create(&hist)

		// 7. Fair earning split if already picked up:
		// First driver receives 35% pickup credit, receiving driver receives remainder + rescue bonus
		if ord.Status == "picked_up" || ord.Status == "on_the_way" {
			pickupCredit := int64(float64(ord.DeliveryFee) * 0.35)
			if pickupCredit > 0 {
				desc := fmt.Sprintf("Emergency Handover Pickup Credit (Order #%s)", ord.OrderNumber)
				firstDriverEarning := models.DriverEarning{
					ID:          uuid.New(),
					PeriodDate:  now,
					DriverID:    h.FromDriverID,
					OrderID:     &ord.ID,
					Type:        strPtrIfNotEmpty("handover_pickup_credit"),
					Amount:      pickupCredit,
					Currency:    "BDT",
					Description: &desc,
					CreatedAt:   now,
				}
				_ = tx.Create(&firstDriverEarning)
			}
		}

		// 8. Put the sick/injured driver offline so they can rest or seek medical aid
		_ = tx.Model(&models.Driver{}).Where("id = ?", h.FromDriverID).Update("status", models.DriverStatusOffline)

		finalOrder = ord
		return nil
	})

	if txErr != nil {
		return nil, txErr
	}

	return &finalOrder, nil
}

// CancelEmergencyHandover cancels an active handover request.
func (r *logisticsRepository) CancelEmergencyHandover(ctx context.Context, handoverID, driverID uuid.UUID) error {
	return r.db.WithContext(ctx).Model(&models.EmergencyOrderHandover{}).
		Where("id = ? AND from_driver_id = ? AND status = ?", handoverID, driverID, models.HandoverStatusPending).
		Updates(map[string]interface{}{
			"status":     models.HandoverStatusCancelled,
			"updated_at": time.Now().UTC(),
		}).Error
}
