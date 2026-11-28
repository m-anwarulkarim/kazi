package logistics

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/events"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/modules/notification"
	"gorm.io/gorm"
)

// ExtendOrderTime allows an assigned rider to immediately extend delivery time.
// It auto-applies without blocking for admin approval while notifying customer and updating ETA.
func (s *logisticsService) ExtendOrderTime(ctx context.Context, orderID, driverUserID uuid.UUID, req *ExtendOrderTimeRequest) (*models.Order, error) {
	if req == nil || req.ExtraMinutes <= 0 || req.ExtraMinutes > 60 {
		return nil, newRideError(http.StatusBadRequest, "অতিরিক্ত সময় ১ থেকে ৬০ মিনিটের মধ্যে হতে হবে", "Extra minutes must be between 1 and 60")
	}
	if len(req.Reason) < 5 {
		return nil, newRideError(http.StatusBadRequest, "সময় বৃদ্ধির কারণ কমপক্ষে ৫ অক্ষরের হতে হবে", "Reason must be at least 5 characters long")
	}

	driver, err := s.repo.FindDriverByUserID(ctx, driverUserID)
	if err != nil || driver == nil {
		return nil, newRideError(http.StatusNotFound, "রাইডার প্রোফাইল পাওয়া যায়নি", "Driver profile not found")
	}

	var ord models.Order
	if err := s.db.WithContext(ctx).Preload("Merchant").Preload("Items").First(&ord, "id = ?", orderID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, newRideError(http.StatusNotFound, "অর্ডার পাওয়া যায়নি", "Order not found")
		}
		return nil, err
	}

	if ord.DriverID == nil || *ord.DriverID != driver.ID {
		return nil, newRideError(http.StatusForbidden, "আপনি এই অর্ডারে অ্যাসাইন করা রাইডার নন", "You are not assigned to this order")
	}

	if ord.Status == "delivered" || ord.Status == "cancelled" || ord.Status == "refunded" {
		return nil, newRideError(http.StatusBadRequest, "সম্পন্ন বা বাতিল অর্ডারের সময় বাড়ানো যাবে না", "Cannot extend time for delivered or cancelled order")
	}

	// Compute previous and new ETA minutes
	prevEta := 25
	if ord.EstimatedDeliveryTime != nil && *ord.EstimatedDeliveryTime > 0 {
		prevEta = *ord.EstimatedDeliveryTime
	}
	currentExtension := 0
	if ord.ETAExtendedMinutes != nil {
		currentExtension = *ord.ETAExtendedMinutes
	}
	newExtension := currentExtension + req.ExtraMinutes
	newEta := prevEta + req.ExtraMinutes

	// Persist audit extension record and update orders in transaction
	txErr := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		extRecord := models.OrderTimeExtension{
			OrderID:            ord.ID,
			DriverID:           &driver.ID,
			ExtraMinutes:       req.ExtraMinutes,
			Reason:             req.Reason,
			Status:             "auto_applied",
			PreviousETAMinutes: &prevEta,
			NewETAMinutes:      &newEta,
			CreatedAt:          time.Now().UTC(),
			UpdatedAt:          time.Now().UTC(),
		}
		if err := tx.Create(&extRecord).Error; err != nil {
			return err
		}

		updates := map[string]interface{}{
			"eta_extended_minutes":    newExtension,
			"eta_extension_reason":     req.Reason,
			"estimated_delivery_time": newEta,
			"updated_at":               time.Now().UTC(),
		}
		return tx.Model(&models.Order{}).Where("id = ?", ord.ID).Updates(updates).Error
	})
	if txErr != nil {
		return nil, txErr
	}

	ord.ETAExtendedMinutes = &newExtension
	ord.ETAExtensionReason = &req.Reason
	ord.EstimatedDeliveryTime = &newEta

	// Publish Event to Kafka / Event Producer
	if s.producer != nil {
		_ = s.producer.Publish(ctx, events.TopicOrderEtaUpdated, ord.ID.String(), events.OrderEtaUpdatedPayload{
			OrderID:       ord.ID.String(),
			UserID:        ord.UserID.String(),
			DriverID:      driver.ID.String(),
			ExtraMinutes:  req.ExtraMinutes,
			NewEtaMinutes: newEta,
			Reason:        req.Reason,
			UpdatedBy:     "rider",
		})
	}

	// Real-time WebSocket forward to tracking hub
	if s.nc != nil {
		type wsEtaMsg struct {
			Type         string `json:"type"`
			OrderID      string `json:"order_id"`
			ExtraMinutes int    `json:"extra_minutes"`
			TotalAdded   int    `json:"total_added"`
			NewEta       int    `json:"new_eta_minutes"`
			Reason       string `json:"reason"`
			UpdatedBy    string `json:"updated_by"`
			Timestamp    int64  `json:"timestamp"`
		}
		data, _ := json.Marshal(wsEtaMsg{
			Type:         "ETA_UPDATED",
			OrderID:      ord.ID.String(),
			ExtraMinutes: req.ExtraMinutes,
			TotalAdded:   newExtension,
			NewEta:       newEta,
			Reason:       req.Reason,
			UpdatedBy:    "rider",
			Timestamp:    time.Now().UTC().Unix(),
		})
		_ = s.nc.Publish(fmt.Sprintf("tracking.%s", ord.ID.String()), data)
	}

	// Customer In-App & Device Notification
	if s.notifSvc != nil {
		title := "ডেলিভারি সময় আপডেট / Delivery Time Updated"
		body := fmt.Sprintf("আপনার অর্ডারে অতিরিক্ত %d মিনিট সময় প্রয়োজন। কারণ: %s", req.ExtraMinutes, req.Reason)
		notifData := fmt.Sprintf(`{"order_id":"%s","extra_minutes":%d,"reason":"%s"}`, ord.ID.String(), req.ExtraMinutes, req.Reason)
		_, _ = s.notifSvc.SendNotification(ctx, &notification.CreateNotificationRequest{
			UserID: ord.UserID,
			Type:   "order_eta_updated",
			Title:  title,
			Body:   body,
			Data:   models.JSON(notifData),
		})
	}

	return &ord, nil
}

// SetArrivalAlertMinutes configures how many minutes before arrival to alert the customer.
func (s *logisticsService) SetArrivalAlertMinutes(ctx context.Context, orderID, driverUserID uuid.UUID, minutes int) error {
	if minutes < 1 || minutes > 30 {
		return newRideError(http.StatusBadRequest, "নোটিফিকেশন সময় ১ থেকে ৩০ মিনিটের মধ্যে হতে হবে", "Minutes must be between 1 and 30")
	}

	driver, err := s.repo.FindDriverByUserID(ctx, driverUserID)
	if err != nil || driver == nil {
		return newRideError(http.StatusNotFound, "রাইডার প্রোফাইল পাওয়া যায়নি", "Driver profile not found")
	}

	res := s.db.WithContext(ctx).Model(&models.Order{}).
		Where("id = ? AND driver_id = ?", orderID, driver.ID).
		Update("arrival_alert_minutes", minutes)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return newRideError(http.StatusNotFound, "সক্রিয় অর্ডার পাওয়া যায়নি বা আপনি অনুমোদিত নন", "Active order not found or not assigned")
	}
	return nil
}

// TriggerArrivalAlert triggers the customer proximity arrival notification (manually or by rider).
func (s *logisticsService) TriggerArrivalAlert(ctx context.Context, orderID, driverUserID uuid.UUID) error {
	driver, err := s.repo.FindDriverByUserID(ctx, driverUserID)
	if err != nil || driver == nil {
		return newRideError(http.StatusNotFound, "রাইডার প্রোফাইল পাওয়া যায়নি", "Driver profile not found")
	}

	var ord models.Order
	if err := s.db.WithContext(ctx).First(&ord, "id = ? AND driver_id = ?", orderID, driver.ID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return newRideError(http.StatusNotFound, "অর্ডার পাওয়া যায়নি", "Order not found")
		}
		return err
	}

	now := time.Now().UTC()
	_ = s.db.WithContext(ctx).Model(&models.Order{}).Where("id = ?", ord.ID).Update("arrival_alert_sent_at", now)
	ord.ArrivalAlertSentAt = &now

	mins := 5
	if ord.ArrivalAlertMinutes != nil && *ord.ArrivalAlertMinutes > 0 {
		mins = *ord.ArrivalAlertMinutes
	}

	// Publish Event to Kafka
	if s.producer != nil {
		_ = s.producer.Publish(ctx, events.TopicOrderArrivalAlert, ord.ID.String(), events.OrderArrivalAlertPayload{
			OrderID:  ord.ID.String(),
			UserID:   ord.UserID.String(),
			DriverID: driver.ID.String(),
			Minutes:  mins,
		})
	}

	// Real-time WebSocket
	if s.nc != nil {
		type wsArrivalMsg struct {
			Type      string `json:"type"`
			OrderID   string `json:"order_id"`
			Minutes   int    `json:"minutes"`
			Timestamp int64  `json:"timestamp"`
		}
		data, _ := json.Marshal(wsArrivalMsg{
			Type:      "ARRIVAL_ALERT",
			OrderID:   ord.ID.String(),
			Minutes:   mins,
			Timestamp: time.Now().UTC().Unix(),
		})
		_ = s.nc.Publish(fmt.Sprintf("tracking.%s", ord.ID.String()), data)
	}

	// Customer Notification
	if s.notifSvc != nil {
		title := "রাইডার প্রায় পৌঁছে গেছেন! 🛵"
		body := fmt.Sprintf("রাইডার আপনার ঠিকানার কাছাকাছি আছেন (প্রায় %d মিনিটের মধ্যে উপস্থিত হবেন)। অনুগ্রহ করে প্রস্তুত থাকুন!", mins)
		notifData := fmt.Sprintf(`{"order_id":"%s","minutes":%d}`, ord.ID.String(), mins)
		_, _ = s.notifSvc.SendNotification(ctx, &notification.CreateNotificationRequest{
			UserID: ord.UserID,
			Type:   "order_arrival_alert",
			Title:  title,
			Body:   body,
			Data:   models.JSON(notifData),
		})
	}

	return nil
}

// AdminListTimeExtensions returns all delivery time extensions for admin oversight.
func (s *logisticsService) AdminListTimeExtensions(ctx context.Context, limit, offset int) ([]OrderTimeExtensionItem, int64, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}

	var count int64
	if err := s.db.WithContext(ctx).Model(&models.OrderTimeExtension{}).Count(&count).Error; err != nil {
		return nil, 0, err
	}

	type rawResult struct {
		ID                 uuid.UUID  `gorm:"column:id"`
		OrderID            uuid.UUID  `gorm:"column:order_id"`
		OrderNumber        *string    `gorm:"column:order_number"`
		DriverID           *uuid.UUID `gorm:"column:driver_id"`
		DriverName         *string    `gorm:"column:driver_name"`
		DriverPhone        *string    `gorm:"column:driver_phone"`
		CustomerName       *string    `gorm:"column:customer_name"`
		CustomerPhone      *string    `gorm:"column:customer_phone"`
		ExtraMinutes       int        `gorm:"column:extra_minutes"`
		Reason             string     `gorm:"column:reason"`
		Status             string     `gorm:"column:status"`
		PreviousETAMinutes *int       `gorm:"column:previous_eta_minutes"`
		NewETAMinutes      *int       `gorm:"column:new_eta_minutes"`
		AdminID            *uuid.UUID `gorm:"column:admin_id"`
		AdminName          *string    `gorm:"column:admin_name"`
		AdminNotes         *string    `gorm:"column:admin_notes"`
		CreatedAt          time.Time  `gorm:"column:created_at"`
		UpdatedAt          time.Time  `gorm:"column:updated_at"`
	}

	var raws []rawResult
	query := `
		SELECT 
			ote.id,
			ote.order_id,
			o.order_number,
			ote.driver_id,
			COALESCE(u_drv.name, 'Unknown Driver') AS driver_name,
			u_drv.phone AS driver_phone,
			COALESCE(u_cust.name, 'Customer') AS customer_name,
			u_cust.phone AS customer_phone,
			ote.extra_minutes,
			ote.reason,
			ote.status,
			ote.previous_eta_minutes,
			ote.new_eta_minutes,
			ote.admin_id,
			u_adm.name AS admin_name,
			ote.admin_notes,
			ote.created_at,
			ote.updated_at
		FROM order_time_extensions ote
		LEFT JOIN orders o ON o.id = ote.order_id
		LEFT JOIN drivers d ON d.id = ote.driver_id
		LEFT JOIN users u_drv ON u_drv.id = d.user_id
		LEFT JOIN users u_cust ON u_cust.id = o.user_id
		LEFT JOIN users u_adm ON u_adm.id = ote.admin_id
		ORDER BY ote.created_at DESC
		LIMIT ? OFFSET ?
	`
	if err := s.db.WithContext(ctx).Raw(query, limit, offset).Scan(&raws).Error; err != nil {
		return nil, 0, err
	}

	items := make([]OrderTimeExtensionItem, 0, len(raws))
	for _, r := range raws {
		item := OrderTimeExtensionItem{
			ID:                 r.ID.String(),
			OrderID:            r.OrderID.String(),
			ExtraMinutes:       r.ExtraMinutes,
			Reason:             r.Reason,
			Status:             r.Status,
			PreviousETAMinutes: r.PreviousETAMinutes,
			NewETAMinutes:      r.NewETAMinutes,
			CreatedAt:          r.CreatedAt,
			UpdatedAt:          r.UpdatedAt,
		}
		if r.OrderNumber != nil {
			item.OrderNumber = *r.OrderNumber
		}
		if r.DriverID != nil {
			item.DriverID = r.DriverID.String()
		}
		if r.DriverName != nil {
			item.DriverName = *r.DriverName
		}
		if r.DriverPhone != nil {
			item.DriverPhone = *r.DriverPhone
		}
		if r.CustomerName != nil {
			item.CustomerName = *r.CustomerName
		}
		if r.CustomerPhone != nil {
			item.CustomerPhone = *r.CustomerPhone
		}
		if r.AdminID != nil {
			s := r.AdminID.String()
			item.AdminID = &s
		}
		if r.AdminName != nil {
			item.AdminName = r.AdminName
		}
		if r.AdminNotes != nil {
			item.AdminNotes = r.AdminNotes
		}
		items = append(items, item)
	}

	return items, count, nil
}

// AdminOverrideOrderETA provides admin oversight to adjust or revert rider time extensions.
func (s *logisticsService) AdminOverrideOrderETA(ctx context.Context, orderID, adminUserID uuid.UUID, req *AdminOverrideOrderETARequest) (*models.Order, error) {
	if req == nil {
		return nil, newRideError(http.StatusBadRequest, "অনুরোধ সঠিক নয়", "Invalid request body")
	}

	var ord models.Order
	if err := s.db.WithContext(ctx).Preload("Merchant").Preload("Items").First(&ord, "id = ?", orderID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, newRideError(http.StatusNotFound, "অর্ডার পাওয়া যায়নি", "Order not found")
		}
		return nil, err
	}

	now := time.Now().UTC()
	var newExtension int
	var newStatus string

	if req.Action == "revert" {
		newExtension = 0
		newStatus = "admin_reverted"
	} else if req.Action == "adjust" {
		if req.NewEtaMinutes < 0 || req.NewEtaMinutes > 120 {
			return nil, newRideError(http.StatusBadRequest, "সমন্বয়কৃত মিনিট ০ থেকে ১২০ এর মধ্যে হতে হবে", "Adjusted minutes must be between 0 and 120")
		}
		newExtension = req.NewEtaMinutes
		newStatus = "admin_adjusted"
	} else {
		return nil, newRideError(http.StatusBadRequest, "অকার্যকর অ্যাকশন", "Invalid action")
	}

	txErr := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Update latest extension record for this order if present
		var ext models.OrderTimeExtension
		if err := tx.Where("order_id = ?", ord.ID).Order("created_at DESC").First(&ext).Error; err == nil {
			tx.Model(&ext).Updates(map[string]interface{}{
				"status":      newStatus,
				"admin_id":    adminUserID,
				"admin_notes": req.Notes,
				"updated_at":  now,
			})
		}

		updates := map[string]interface{}{
			"eta_extended_minutes": newExtension,
			"admin_eta_override":   now,
			"updated_at":           now,
		}
		if req.Notes != "" {
			updates["eta_extension_reason"] = fmt.Sprintf("Admin (%s): %s", req.Action, req.Notes)
		}
		return tx.Model(&models.Order{}).Where("id = ?", ord.ID).Updates(updates).Error
	})
	if txErr != nil {
		return nil, txErr
	}

	ord.ETAExtendedMinutes = &newExtension
	ord.AdminETAOverride = &now

	// Publish Event to Kafka
	if s.producer != nil {
		_ = s.producer.Publish(ctx, events.TopicOrderEtaUpdated, ord.ID.String(), events.OrderEtaUpdatedPayload{
			OrderID:       ord.ID.String(),
			UserID:        ord.UserID.String(),
			ExtraMinutes:  newExtension,
			NewEtaMinutes: newExtension,
			Reason:        req.Notes,
			UpdatedBy:     "admin",
		})
	}

	// Real-time WebSocket
	if s.nc != nil {
		type wsEtaMsg struct {
			Type         string `json:"type"`
			OrderID      string `json:"order_id"`
			ExtraMinutes int    `json:"extra_minutes"`
			TotalAdded   int    `json:"total_added"`
			Reason       string `json:"reason"`
			UpdatedBy    string `json:"updated_by"`
			Timestamp    int64  `json:"timestamp"`
		}
		data, _ := json.Marshal(wsEtaMsg{
			Type:         "ETA_UPDATED",
			OrderID:      ord.ID.String(),
			ExtraMinutes: newExtension,
			TotalAdded:   newExtension,
			Reason:       req.Notes,
			UpdatedBy:    "admin",
			Timestamp:    time.Now().UTC().Unix(),
		})
		_ = s.nc.Publish(fmt.Sprintf("tracking.%s", ord.ID.String()), data)
	}

	// Notify customer
	if s.notifSvc != nil {
		title := "ডেলিভারি সময় আপডেট (অ্যাডমিন)"
		body := "আপনার অর্ডারের ডেলিভারি সময় প্ল্যাটফর্ম অ্যাডমিন দ্বারা সমন্বয় করা হয়েছে।"
		if req.Action == "revert" {
			body = "অতিরিক্ত ডেলিভারি সময় বাতিল করা হয়েছে।"
		}
		_, _ = s.notifSvc.SendNotification(ctx, &notification.CreateNotificationRequest{
			UserID: ord.UserID,
			Type:   "order_eta_updated",
			Title:  title,
			Body:   body,
			Data:   models.JSON(fmt.Sprintf(`{"order_id":"%s","action":"%s"}`, ord.ID.String(), req.Action)),
		})
	}

	return &ord, nil
}

// checkAndSendArrivalAlertByProximity checks if rider is within arrival_alert_minutes threshold
// and fires the proximity alert once.
func (s *logisticsService) checkAndSendArrivalAlertByProximity(ctx context.Context, orderID uuid.UUID, riderLat, riderLng float64) {
	type orderLoc struct {
		ID                  uuid.UUID  `gorm:"column:id"`
		UserID              uuid.UUID  `gorm:"column:user_id"`
		DriverID            *uuid.UUID `gorm:"column:driver_id"`
		DeliveryLat         *float64   `gorm:"column:delivery_lat"`
		DeliveryLng         *float64   `gorm:"column:delivery_lng"`
		ArrivalAlertMinutes *int       `gorm:"column:arrival_alert_minutes"`
		ArrivalAlertSentAt  *time.Time `gorm:"column:arrival_alert_sent_at"`
		Status              string     `gorm:"column:status"`
	}

	var ol orderLoc
	err := s.db.WithContext(ctx).Table("orders").
		Select("id, user_id, driver_id, ST_Y(delivery_location::geometry) AS delivery_lat, ST_X(delivery_location::geometry) AS delivery_lng, arrival_alert_minutes, arrival_alert_sent_at, status").
		Where("id = ? AND arrival_alert_sent_at IS NULL AND status IN ('picked_up', 'on_the_way')", orderID).
		Scan(&ol).Error
	if err != nil || ol.ID == uuid.Nil || ol.DeliveryLat == nil || ol.DeliveryLng == nil {
		return
	}

	// Calculate distance
	distKm := haversineDistance(riderLat, riderLng, *ol.DeliveryLat, *ol.DeliveryLng)
	// Calculate estimated minutes remaining at typical urban rider transit
	etaMinutes := int(math.Ceil(distKm * 3.2))

	alertThreshold := 5
	if ol.ArrivalAlertMinutes != nil && *ol.ArrivalAlertMinutes > 0 {
		alertThreshold = *ol.ArrivalAlertMinutes
	}

	if etaMinutes <= alertThreshold {
		now := time.Now().UTC()
		// Atomic check-and-set to ensure idempotency
		res := s.db.WithContext(ctx).Exec(
			"UPDATE orders SET arrival_alert_sent_at = ? WHERE id = ? AND arrival_alert_sent_at IS NULL",
			now, ol.ID,
		)
		if res.Error != nil || res.RowsAffected == 0 {
			return
		}

		// Trigger Kafka event
		if s.producer != nil && ol.DriverID != nil {
			_ = s.producer.Publish(ctx, events.TopicOrderArrivalAlert, ol.ID.String(), events.OrderArrivalAlertPayload{
				OrderID:  ol.ID.String(),
				UserID:   ol.UserID.String(),
				DriverID: ol.DriverID.String(),
				Minutes:  etaMinutes,
			})
		}

		// Trigger Real-time WebSocket
		if s.nc != nil {
			type wsArrivalMsg struct {
				Type      string `json:"type"`
				OrderID   string `json:"order_id"`
				Minutes   int    `json:"minutes"`
				Timestamp int64  `json:"timestamp"`
			}
			data, _ := json.Marshal(wsArrivalMsg{
				Type:      "ARRIVAL_ALERT",
				OrderID:   ol.ID.String(),
				Minutes:   etaMinutes,
				Timestamp: now.Unix(),
			})
			_ = s.nc.Publish(fmt.Sprintf("tracking.%s", ol.ID.String()), data)
		}

		// Send In-App & Device Notification
		if s.notifSvc != nil {
			title := "রাইডার খুব কাছাকাছি চলে এসেছেন! 🛵"
			body := fmt.Sprintf("রাইডার আপনার ঠিকানার কাছাকাছি আছেন (প্রায় %d মিনিটের মধ্যে পৌঁছাবেন)। অনুগ্রহ করে প্রস্তুত থাকুন!", etaMinutes)
			notifData := fmt.Sprintf(`{"order_id":"%s","minutes":%d}`, ol.ID.String(), etaMinutes)
			_, _ = s.notifSvc.SendNotification(ctx, &notification.CreateNotificationRequest{
				UserID: ol.UserID,
				Type:   "order_arrival_alert",
				Title:  title,
				Body:   body,
				Data:   models.JSON(notifData),
			})
		}
	}
}
