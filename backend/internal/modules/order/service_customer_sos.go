package order

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/events"
	"github.com/kazi/delivery-platform/internal/models"
)

// ── Customer SOS ────────────────────────────────────────────────────

// EmergencyNumbers holds the 3 common emergency numbers for SOS responses/alerts.
type EmergencyNumbers struct {
	Police        string `json:"police"`
	NextOfKin     string `json:"next_of_kin"`
	ControlCenter string `json:"control_center"`
}

func buildEmergencyNumbers(user *models.User) EmergencyNumbers {
	nextOfKin := ""
	if user != nil {
		if user.NextOfKinPhone != nil && strings.TrimSpace(*user.NextOfKinPhone) != "" {
			nextOfKin = strings.TrimSpace(*user.NextOfKinPhone)
		} else if user.EmergencyContactPhone != nil && strings.TrimSpace(*user.EmergencyContactPhone) != "" {
			nextOfKin = strings.TrimSpace(*user.EmergencyContactPhone)
		}
	}
	return EmergencyNumbers{
		Police:        "999",
		NextOfKin:     nextOfKin,
		ControlCenter: "+8801700000000",
	}
}

// TriggerCustomerSOSRequest is the inbound payload for a customer SOS trigger.
type TriggerCustomerSOSRequest struct {
	OrderID     string  `json:"order_id,omitempty"`
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
	SOSType     string  `json:"sos_type"`
	Description string  `json:"description,omitempty"`
}

// UpdateEmergencyContactRequest is the inbound payload for updating emergency contacts.
type UpdateEmergencyContactRequest struct {
	EmergencyContactName  string `json:"emergency_contact_name" validate:"required,max=255"`
	EmergencyContactPhone string `json:"emergency_contact_phone" validate:"required,max=20"`
}

func (s *orderService) TriggerCustomerSOS(ctx context.Context, userID uuid.UUID, req *TriggerCustomerSOSRequest) (*models.CustomerSOSEvent, error) {
	// Check for existing active SOS
	var existing models.CustomerSOSEvent
	if err := s.db.WithContext(ctx).
		Where("user_id = ? AND status = ?", userID, models.SOSStatusActive).
		First(&existing).Error; err == nil {
		return nil, errors.New("you already have an active SOS event")
	}

	var orderID *uuid.UUID
	if req.OrderID != "" {
		oid, err := uuid.Parse(req.OrderID)
		if err == nil {
			orderID = &oid
		}
	}

	sosType := strings.TrimSpace(req.SOSType)
	if sosType == "" {
		sosType = models.CustomerSOSTypeEmergency
	}

	var lat, lng *float64
	var location *models.GeoPoint
	if req.Latitude != 0 || req.Longitude != 0 {
		lat = &req.Latitude
		lng = &req.Longitude
		location = models.NewGeoPoint(req.Latitude, req.Longitude)
	}

	desc := strings.TrimSpace(req.Description)

	sos := &models.CustomerSOSEvent{
		UserID:      userID,
		OrderID:     orderID,
		Latitude:    lat,
		Longitude:   lng,
		Location:    location,
		SOSType:     sosType,
		Description: desc,
		Status:      models.SOSStatusActive,
	}

	if err := s.db.WithContext(ctx).Create(sos).Error; err != nil {
		return nil, fmt.Errorf("failed to create customer SOS event: %w", err)
	}

	// Publish Kafka event
	if s.producer != nil {
		_ = s.producer.Publish(ctx, "customer.sos_triggered", userID.String(), map[string]interface{}{
			"sos_id":  sos.ID.String(),
			"user_id": userID.String(),
			"lat":     req.Latitude,
			"lng":     req.Longitude,
			"type":    sosType,
		})
	}

	// Async notifications: emergency contact SMS, admin alerts, driver info
	go s.notifyCustomerSOSContacts(context.Background(), userID, sos)

	return sos, nil
}

// notifyCustomerSOSContacts sends SMS to emergency contact, alerts admins, and
// notifies the assigned driver (if order-linked).
func (s *orderService) notifyCustomerSOSContacts(ctx context.Context, userID uuid.UUID, sos *models.CustomerSOSEvent) {
	var user models.User
	if err := s.db.WithContext(ctx).First(&user, "id = ?", userID).Error; err != nil {
		return
	}

	// 1. SMS to Next-of-Kin / emergency contact
	emergencyNums := buildEmergencyNumbers(&user)
	if emergencyNums.NextOfKin != "" {
		if s.producer != nil {
			_ = s.producer.Publish(ctx, events.TopicNotificationSend, userID.String(), events.NotificationPayload{
				UserID:  userID.String(),
				Title:   "Emergency SOS Alert",
				Message: fmt.Sprintf("%s triggered an SOS (%s). Location: %.6f, %.6f", user.FullName, sos.SOSType, ptrFloat(sos.Latitude), ptrFloat(sos.Longitude)),
				Type:    "CUSTOMER_SOS",
				Channel: "sms",
			})
		}
	}

	// 2. Notify control center — all admins
	now := time.Now()
	var adminUsers []models.User
	s.db.WithContext(ctx).Where("role IN ? AND status = ?", []string{"admin", "super_admin"}, "active").Find(&adminUsers)
	for _, admin := range adminUsers {
		notif := models.Notification{
			ID:        uuid.New(),
			CreatedAt: now,
			UserID:    admin.ID,
			Type:      "CUSTOMER_SOS",
			Title:     "Customer SOS Alert",
			Body:      fmt.Sprintf("Customer %s triggered SOS (%s)", user.FullName, sos.SOSType),
		}
		_ = s.db.WithContext(ctx).Create(&notif).Error

		// Real-time WebSocket via notifier (OrderNotifier)
		if s.notifier != nil {
			s.notifier.Notify(ctx, admin.ID, "CUSTOMER_SOS", notif.Title, notif.Body, map[string]interface{}{
				"sos_id":            sos.ID.String(),
				"user_id":           userID.String(),
				"emergency_numbers": emergencyNums,
			})
		}
	}

	// 3. If order-linked, notify assigned driver (info only)
	if sos.OrderID != nil {
		var order models.Order
		if err := s.db.WithContext(ctx).First(&order, "id = ?", *sos.OrderID).Error; err == nil && order.DriverID != nil {
			// Look up driver's user ID
			var driver struct {
				UserID uuid.UUID
			}
			if err := s.db.WithContext(ctx).Table("drivers").Where("id = ?", *order.DriverID).Select("user_id").First(&driver).Error; err == nil {
				if s.notifier != nil {
					s.notifier.Notify(ctx, driver.UserID, "CUSTOMER_SOS",
						"Customer SOS",
						"Your customer has requested emergency help",
						map[string]interface{}{
							"sos_id":   sos.ID.String(),
							"order_id": sos.OrderID.String(),
						},
					)
				}
			}
		}
	}

	// 4. Police routing (placeholder — check system_settings)
	policeEnabled := s.getSettingBool(ctx, "sos", "police_enabled", false)
	if policeEnabled {
		// Future: integrate with local police dispatch API
		_ = policeEnabled
	}
}

func (s *orderService) GetActiveCustomerSOS(ctx context.Context, userID uuid.UUID) (*models.CustomerSOSEvent, error) {
	var sos models.CustomerSOSEvent
	if err := s.db.WithContext(ctx).
		Where("user_id = ? AND status = ?", userID, models.SOSStatusActive).
		First(&sos).Error; err != nil {
		return nil, err
	}
	return &sos, nil
}

func (s *orderService) ResolveCustomerSOS(ctx context.Context, userID uuid.UUID, sosID uuid.UUID) error {
	var sos models.CustomerSOSEvent
	if err := s.db.WithContext(ctx).First(&sos, "id = ?", sosID).Error; err != nil {
		return errors.New("SOS event not found")
	}

	if sos.UserID != userID {
		return errors.New("unauthorized: you can only resolve your own SOS alert")
	}

	if sos.Status != models.SOSStatusActive && sos.Status != models.SOSStatusAcknowledged {
		return errors.New("SOS event is not active")
	}

	now := time.Now()
	return s.db.WithContext(ctx).
		Model(&models.CustomerSOSEvent{}).
		Where("id = ?", sosID).
		Updates(map[string]interface{}{
			"status":      models.SOSStatusResolved,
			"resolved_at": now,
			"updated_at":  now,
		}).Error
}

func (s *orderService) GetCustomerSOSHistory(ctx context.Context, userID uuid.UUID, limit, offset int) ([]models.CustomerSOSEvent, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}

	var list []models.CustomerSOSEvent
	if err := s.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (s *orderService) UpdateEmergencyContact(ctx context.Context, userID uuid.UUID, req *UpdateEmergencyContactRequest) error {
	name := strings.TrimSpace(req.EmergencyContactName)
	phone := strings.TrimSpace(req.EmergencyContactPhone)
	if name == "" || phone == "" {
		return errors.New("emergency contact name and phone are required")
	}
	return s.db.WithContext(ctx).
		Model(&models.User{}).
		Where("id = ?", userID).
		Updates(map[string]interface{}{
			"emergency_contact_name":  name,
			"emergency_contact_phone": phone,
			"updated_at":              time.Now(),
		}).Error
}

// ptrFloat safely dereferences a *float64, returning 0 if nil.
func ptrFloat(f *float64) float64 {
	if f == nil {
		return 0
	}
	return *f
}
