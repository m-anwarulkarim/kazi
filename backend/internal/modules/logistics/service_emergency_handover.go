package logistics

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/modules/notification"
)

// InitiateEmergencyHandover creates an emergency handover request with a 4-digit transfer PIN.
func (s *logisticsService) InitiateEmergencyHandover(ctx context.Context, driverID uuid.UUID, req *InitiateEmergencyHandoverRequest) (*models.EmergencyOrderHandover, error) {
	if req.OrderID == uuid.Nil {
		return nil, errors.New("order_id is required")
	}

	// Verify the order is assigned to this driver
	var ord models.Order
	if err := s.db.WithContext(ctx).First(&ord, "id = ?", req.OrderID).Error; err != nil {
		return nil, fmt.Errorf("order not found: %w", err)
	}

	if ord.DriverID == nil || *ord.DriverID != driverID {
		return nil, errors.New("you can only initiate handover for your own assigned delivery")
	}

	if ord.Status == "delivered" || ord.Status == "cancelled" {
		return nil, errors.New("cannot hand over an order that is already completed or cancelled")
	}

	// Check if there is already an active pending handover for this order
	existing, _ := s.repo.GetActiveHandoverByOrderID(ctx, req.OrderID)
	if existing != nil {
		return existing, nil
	}

	// Generate secure 4-digit transfer PIN (1000 - 9999)
	n, err := rand.Int(rand.Reader, big.NewInt(9000))
	if err != nil {
		return nil, errors.New("failed to generate secure transfer PIN")
	}
	pin := fmt.Sprintf("%04d", n.Int64()+1000)

	hType := strings.ToLower(strings.TrimSpace(req.HandoverType))
	if hType != models.HandoverTypeBroadcast {
		hType = models.HandoverTypeSpot
	}

	lat := req.Latitude
	lng := req.Longitude
	if lat == 0 && lng == 0 {
		var drv models.Driver
		if err := s.db.WithContext(ctx).First(&drv, "id = ?", driverID).Error; err == nil {
			if drv.BaseLat != nil && drv.BaseLng != nil {
				lat = *drv.BaseLat
				lng = *drv.BaseLng
			}
		}
	}

	now := time.Now().UTC()
	handover := &models.EmergencyOrderHandover{
		ID:                uuid.New(),
		OrderID:           req.OrderID,
		FromDriverID:      driverID,
		TransferPIN:       pin,
		Reason:            req.Reason,
		Notes:             strPtrIfNotEmpty(strings.TrimSpace(req.Notes)),
		Status:            models.HandoverStatusPending,
		HandoverType:      hType,
		Latitude:          lat,
		Longitude:         lng,
		RescueBonusAmount: 2000, // 20.00 BDT rescue bonus
		ExpiresAt:         now.Add(20 * time.Minute),
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	if err := s.repo.CreateEmergencyHandover(ctx, handover); err != nil {
		return nil, fmt.Errorf("failed to create emergency handover: %w", err)
	}

	// If requested, set driver status to offline immediately so they can seek rest/treatment
	if req.GoOffline {
		_ = s.repo.UpdateDriverOnlineStatus(ctx, driverID, false)
	}

	// Publish real-time event to tracking channel
	if s.nc != nil {
		data, _ := json.Marshal(map[string]interface{}{
			"type":          "emergency_handover_initiated",
			"order_id":      req.OrderID.String(),
			"handover_id":   handover.ID.String(),
			"transfer_pin":  pin,
			"reason":        req.Reason,
			"handover_type": hType,
			"expires_at":    handover.ExpiresAt,
		})
		_ = s.nc.Publish(fmt.Sprintf("tracking.%s", req.OrderID.String()), data)
		_ = s.nc.Publish("emergency.handover.alerts", data)
	}

	return handover, nil
}

// GetActiveEmergencyHandover retrieves active handover for the order.
func (s *logisticsService) GetActiveEmergencyHandover(ctx context.Context, driverID uuid.UUID, orderID uuid.UUID) (*models.EmergencyOrderHandover, error) {
	h, err := s.repo.GetActiveHandoverByOrderID(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if h == nil {
		return nil, errors.New("no active handover found for this order")
	}
	return h, nil
}

// AcceptEmergencyHandover claims and completes the transfer of an emergency delivery.
func (s *logisticsService) AcceptEmergencyHandover(ctx context.Context, claimingDriverID uuid.UUID, req *AcceptEmergencyHandoverRequest) (*models.Order, error) {
	pin := strings.TrimSpace(req.TransferPIN)
	if len(pin) != 4 {
		return nil, errors.New("valid 4-digit transfer PIN is required")
	}

	var handover *models.EmergencyOrderHandover
	var err error

	if req.HandoverID != "" {
		hid, parseErr := uuid.Parse(req.HandoverID)
		if parseErr == nil {
			handover, _ = s.repo.GetEmergencyHandoverByID(ctx, hid)
		}
	}

	if handover == nil {
		handover, err = s.repo.GetActiveHandoverByPIN(ctx, pin)
		if err != nil {
			return nil, err
		}
	}

	if handover == nil {
		return nil, errors.New("invalid or expired transfer PIN. Please verify with the rider")
	}

	if handover.TransferPIN != pin {
		return nil, errors.New("transfer PIN mismatch. Please check the 4-digit code")
	}

	if handover.FromDriverID == claimingDriverID {
		return nil, errors.New("you cannot accept your own handover request")
	}

	// Execute atomic handover in repository
	finalOrder, err := s.repo.ExecuteEmergencyHandover(ctx, handover.ID, claimingDriverID)
	if err != nil {
		return nil, err
	}

	// Fetch receiving driver user profile for notifications
	var newDriver models.Driver
	_ = s.db.WithContext(ctx).Preload("User").First(&newDriver, "id = ?", claimingDriverID)
	newDriverName := "Delivery Colleague"
	newDriverPhone := ""
	if newDriver.User != nil {
		if newDriver.User.FullName != "" {
			newDriverName = newDriver.User.FullName
		}
		newDriverPhone = newDriver.User.Phone
	}

	// 1. Publish real-time tracking update to NATS WebSocket
	if s.nc != nil {
		updatePayload, _ := json.Marshal(map[string]interface{}{
			"type":             "driver_reassigned",
			"order_id":         finalOrder.ID.String(),
			"order_status":     finalOrder.Status,
			"new_driver_id":    claimingDriverID.String(),
			"new_driver_name":  newDriverName,
			"new_driver_phone": newDriverPhone,
			"reason":           "Emergency Relay Handover",
		})
		_ = s.nc.Publish(fmt.Sprintf("tracking.%s", finalOrder.ID.String()), updatePayload)
	}

	// 2. Notify Customer (In-App & Push)
	if s.notifSvc != nil {
		title := "Delivery Rider Updated"
		body := fmt.Sprintf("Your order #%s has been taken over by fellow rider %s (%s). Your food is safely on the way!", finalOrder.OrderNumber, newDriverName, newDriverPhone)
		_, _ = s.notifSvc.SendNotification(ctx, &notification.CreateNotificationRequest{
			UserID: finalOrder.UserID,
			Type:   "order_rider_reassigned",
			Title:  title,
			Body:   body,
			Data:   models.JSON(fmt.Sprintf(`{"order_id":"%s","new_driver_name":"%s"}`, finalOrder.ID.String(), newDriverName)),
		})
	}

	// 3. Notify Original Driver
	if s.notifSvc != nil {
		var oldDriver models.Driver
		if err := s.db.WithContext(ctx).First(&oldDriver, "id = ?", handover.FromDriverID).Error; err == nil {
			title := "Handover Completed"
			body := fmt.Sprintf("Your order #%s has been successfully taken over by %s. Wishing you a speedy recovery!", finalOrder.OrderNumber, newDriverName)
			_, _ = s.notifSvc.SendNotification(ctx, &notification.CreateNotificationRequest{
				UserID: oldDriver.UserID,
				Type:   "emergency_handover_success",
				Title:  title,
				Body:   body,
				Data:   models.JSON(fmt.Sprintf(`{"order_id":"%s","status":"completed"}`, finalOrder.ID.String())),
			})
		}
	}

	// 4. Notify Merchant
	if s.notifSvc != nil && finalOrder.MerchantID != uuid.Nil {
		var m models.Merchant
		if err := s.db.WithContext(ctx).First(&m, "id = ?", finalOrder.MerchantID).Error; err == nil && m.UserID != uuid.Nil {
			title := "Emergency Rider Handover"
			body := fmt.Sprintf("Order #%s has been reassigned to new rider %s.", finalOrder.OrderNumber, newDriverName)
			_, _ = s.notifSvc.SendNotification(ctx, &notification.CreateNotificationRequest{
				UserID: m.UserID,
				Type:   "merchant_order_relay",
				Title:  title,
				Body:   body,
				Data:   models.JSON(fmt.Sprintf(`{"order_id":"%s"}`, finalOrder.ID.String())),
			})
		}
	}

	return finalOrder, nil
}

// ListAvailableEmergencyRescues lists active broadcast handovers nearby for on-duty riders.
func (s *logisticsService) ListAvailableEmergencyRescues(ctx context.Context, driverID uuid.UUID, countryID *uuid.UUID, lat, lng float64) ([]EmergencyRescueDTO, error) {
	if lat == 0 && lng == 0 {
		var drv models.Driver
		if err := s.db.WithContext(ctx).First(&drv, "id = ?", driverID).Error; err == nil {
			if drv.BaseLat != nil && drv.BaseLng != nil {
				lat = *drv.BaseLat
				lng = *drv.BaseLng
			}
		}
	}

	return s.repo.ListAvailableEmergencyRescues(ctx, countryID, lat, lng, 12.0, 20)
}

// CancelEmergencyHandover allows the original driver to cancel an active handover request.
func (s *logisticsService) CancelEmergencyHandover(ctx context.Context, driverID uuid.UUID, handoverID uuid.UUID) error {
	return s.repo.CancelEmergencyHandover(ctx, handoverID, driverID)
}
