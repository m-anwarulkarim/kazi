package logistics

import (
	"context"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/events"
	"github.com/kazi/delivery-platform/internal/models"
	"strings"
)

// ── SOS ─────────────────────────────────────────────────────────────

func (s *logisticsService) TriggerSOS(ctx context.Context, driverID uuid.UUID, req *TriggerSOSRequest) (*models.DriverSOSEvent, error) {
	active, _ := s.repo.GetActiveSOSByDriver(ctx, driverID)
	if active != nil {
		return nil, errors.New("you already have an active SOS event")
	}

	var orderID *uuid.UUID
	if req.OrderID != "" {
		oid, err := uuid.Parse(req.OrderID)
		if err == nil {
			orderID = &oid
		}
	}

	sos := &models.DriverSOSEvent{
		DriverID:    driverID,
		OrderID:     orderID,
		Latitude:    req.Latitude,
		Longitude:   req.Longitude,
		Location:    models.NewGeoPoint(req.Latitude, req.Longitude),
		SOSType:     req.SOSType,
		Description: strPtrIfNotEmpty(strings.TrimSpace(req.Description)),
		Status:      models.SOSStatusActive,
	}

	if err := s.repo.CreateSOSEvent(ctx, sos); err != nil {
		return nil, err
	}

	if s.producer != nil {
		_ = s.producer.Publish(ctx, "driver.sos_triggered", driverID.String(), map[string]interface{}{
			"sos_id":    sos.ID.String(),
			"driver_id": driverID.String(),
			"lat":       req.Latitude,
			"lng":       req.Longitude,
			"type":      req.SOSType,
		})
	}

	go s.notifySOSContacts(context.Background(), driverID, sos)

	return sos, nil
}

func (s *logisticsService) notifySOSContacts(ctx context.Context, driverID uuid.UUID, sos *models.DriverSOSEvent) {
	var driver models.Driver
	if err := s.db.WithContext(ctx).Preload("User").First(&driver, "id = ?", driverID).Error; err != nil {
		return
	}

	if driver.SOSContactPhone != nil && *driver.SOSContactPhone != "" && driver.User != nil {
		if s.producer != nil {
			_ = s.producer.Publish(ctx, events.TopicNotificationSend, driver.UserID.String(), events.NotificationPayload{
				UserID:  driver.UserID.String(),
				Title:   "Emergency SOS Alert",
				Message: fmt.Sprintf("%s triggered an SOS (%s). Location: %s", driver.User.FullName, sos.SOSType, formatLatLng(sos.Latitude, sos.Longitude)),
				Type:    "SOS",
				Channel: "sms",
			})
		}
	}
}

func (s *logisticsService) ResolveSOSEvent(ctx context.Context, callerUserID uuid.UUID, callerRole string, sosID uuid.UUID, status string) error {
	sos, err := s.repo.GetSOSEventByID(ctx, sosID)
	if err != nil {
		return err
	}
	if sos == nil {
		return errors.New("SOS event not found")
	}

	role := strings.ToLower(strings.TrimSpace(callerRole))
	isAdmin := role == "admin" || role == "super_admin"
	if !isAdmin {
		drv, dErr := s.repo.FindDriverByUserID(ctx, callerUserID)
		if dErr != nil || drv == nil || drv.ID != sos.DriverID {
			return errors.New("unauthorized: you can only resolve your own SOS alert")
		}
	}

	target := strings.ToLower(strings.TrimSpace(status))
	if target == "" {
		target = models.SOSStatusResolved
	}
	switch target {
	case models.SOSStatusResolved, models.SOSStatusFalseAlarm:
		// allowed for owning driver or admin
	case models.SOSStatusAcknowledged:
		if !isAdmin {
			return errors.New("unauthorized: only safety dispatch admins can acknowledge SOS alerts")
		}
	default:
		return errors.New("invalid status: must be resolved, false_alarm, or acknowledged")
	}

	return s.repo.UpdateSOSStatus(ctx, sosID, target, &callerUserID)
}

func (s *logisticsService) GetActiveSOSEvents(ctx context.Context) ([]models.DriverSOSEvent, error) {
	return s.repo.ListActiveSOSEvents(ctx, 50)
}

func (s *logisticsService) GetActiveSOSByDriver(ctx context.Context, driverID uuid.UUID) (*models.DriverSOSEvent, error) {
	return s.repo.GetActiveSOSByDriver(ctx, driverID)
}

func (s *logisticsService) GetDriverSOSHistory(ctx context.Context, driverID uuid.UUID) ([]models.DriverSOSEvent, error) {
	return s.repo.GetDriverSOSHistory(ctx, driverID, 20)
}
