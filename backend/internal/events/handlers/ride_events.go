package handlers

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/events"
	"github.com/kazi/delivery-platform/internal/models"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type RideEventHandler struct {
	db       *gorm.DB
	log      *zap.Logger
	notifier *Notifier
}

func NewRideEventHandler(db *gorm.DB, log *zap.Logger) *RideEventHandler {
	return &RideEventHandler{db: db, log: log}
}

func (h *RideEventHandler) SetNotifier(n *Notifier) { h.notifier = n }

// HandleRideRequested notifies nearby drivers about a new ride request.
func (h *RideEventHandler) HandleRideRequested(ctx context.Context, event events.Event) error {
	var payload events.RidePayload
	raw, _ := json.Marshal(event.Payload)
	if err := json.Unmarshal(raw, &payload); err != nil {
		return err
	}

	h.log.Info("ride.requested",
		zap.String("ride_id", payload.RideID),
		zap.String("rider_id", payload.RiderID),
	)

	if h.notifier == nil {
		return nil
	}

	rideID, err := uuid.Parse(payload.RideID)
	if err != nil {
		return nil
	}

	var ride models.RideTrip
	if err := h.db.WithContext(ctx).Where("id = ?", rideID).First(&ride).Error; err != nil {
		h.log.Warn("ride not found for notification", zap.String("ride_id", payload.RideID), zap.Error(err))
		return nil
	}

	pickup := ride.PickupAddress
	pickupText := "নতুন লোকেশন"
	if pickup != nil && *pickup != "" {
		pickupText = *pickup
	}

	data := map[string]interface{}{
		"entity_type":  "ride",
		"ride_id":      payload.RideID,
		"vehicle_type": ride.VehicleType,
		"link_url":     fmt.Sprintf("/rider/rides/%s", payload.RideID),
	}

	// Notify nearby online drivers (up to 10, exclude the rider themselves)
	pickupLat := ride.PickupLocation.Lat
	pickupLng := ride.PickupLocation.Lng
	nearbyDrivers := h.notifier.NearbyDriverUsers(ctx, pickupLat, pickupLng, 10, ride.RiderID)
	if len(nearbyDrivers) > 0 {
		title := "নতুন রাইড রিকোয়েস্ট! | New Ride Request!"
		body := fmt.Sprintf("%s থেকে পিকআপ। | Pickup from %s.", pickupText, pickupText)
		h.notifier.NotifyMany(ctx, nearbyDrivers, "RIDE", title, body, data)
	}

	// If no online drivers, notify nearby offline ones
	if len(nearbyDrivers) == 0 {
		offlineDrivers := h.notifier.NearbyOfflineDriverUsers(ctx, pickupLat, pickupLng, 5, ride.RiderID)
		if len(offlineDrivers) > 0 {
			title := "নতুন রাইড রিকোয়েস্ট! | New Ride Request!"
			body := fmt.Sprintf("%s থেকে পিকআপ। আপনি অনলাইন নন, তবে কাছেই একটি রাইড আছে। | Pickup from %s. You're offline, but there's a ride nearby.", pickupText, pickupText)
			h.notifier.NotifyMany(ctx, offlineDrivers, "RIDE", title, body, data)
		}
	}

	return nil
}

// HandleRideStatusChanged notifies rider and driver about ride status updates.
func (h *RideEventHandler) HandleRideStatusChanged(ctx context.Context, event events.Event) error {
	var payload events.RidePayload
	raw, _ := json.Marshal(event.Payload)
	if err := json.Unmarshal(raw, &payload); err != nil {
		return err
	}

	h.log.Info("ride.status_changed",
		zap.String("ride_id", payload.RideID),
		zap.String("status", payload.Status),
	)

	if h.notifier == nil {
		return nil
	}

	riderID, err := uuid.Parse(payload.RiderID)
	if err != nil {
		return nil
	}

	data := map[string]interface{}{
		"entity_type": "ride",
		"ride_id":     payload.RideID,
		"status":      payload.Status,
		"link_url":    fmt.Sprintf("/rides/%s", payload.RideID),
	}
	driverData := map[string]interface{}{
		"entity_type": "ride",
		"ride_id":     payload.RideID,
		"status":      payload.Status,
		"link_url":    fmt.Sprintf("/rider/rides/%s", payload.RideID),
	}

	title, body := rideStatusNotificationText(payload.Status)
	if title == "" {
		return nil
	}

	// Always notify the rider (customer)
	h.notifier.Notify(ctx, riderID, "RIDE", title, body, data)

	// Notify driver for specific statuses
	if payload.DriverID != "" {
		driverID, err := uuid.Parse(payload.DriverID)
		if err == nil && driverID != uuid.Nil {
			// Look up driver's user_id
			var driverUserID uuid.UUID
			h.db.WithContext(ctx).Raw(`SELECT user_id FROM drivers WHERE id = ?`, driverID).Scan(&driverUserID)
			if driverUserID != uuid.Nil {
				dTitle, dBody := rideStatusDriverText(payload.Status)
				if dTitle != "" {
					h.notifier.Notify(ctx, driverUserID, "RIDE", dTitle, dBody, driverData)
				}
			}
		}
	}

	return nil
}

func rideStatusNotificationText(status string) (string, string) {
	switch status {
	case models.RideStatusAccepted:
		return "রাইড গৃহীত! | Ride Accepted!",
			"একজন ড্রাইভার আপনার রাইড গ্রহণ করেছেন। তিনি আসছেন। | A driver has accepted your ride. They're on the way."
	case models.RideStatusDriverArriving:
		return "ড্রাইভার আসছেন | Driver Arriving",
			"আপনার ড্রাইভার পিকআপ পয়েন্টে এসে গেছেন। | Your driver has arrived at the pickup point."
	case models.RideStatusInProgress:
		return "যাত্রা শুরু | Ride Started",
			"আপনার যাত্রা শুরু হয়েছে। শুভ যাত্রা! | Your ride has started. Have a safe trip!"
	case models.RideStatusCompleted:
		return "যাত্রা সম্পন্ন | Ride Completed",
			"আপনার যাত্রা সফলভাবে সম্পন্ন হয়েছে। ধন্যবাদ! | Your ride has been completed successfully. Thank you!"
	case models.RideStatusCancelled:
		return "রাইড বাতিল | Ride Cancelled",
			"আপনার রাইড বাতিল করা হয়েছে। | Your ride has been cancelled."
	default:
		return "", ""
	}
}

func rideStatusDriverText(status string) (string, string) {
	switch status {
	case models.RideStatusCancelled:
		return "রাইড বাতিল হয়েছে | Ride Cancelled",
			"যাত্রী রাইড বাতিল করেছেন। | The rider has cancelled the ride."
	case models.RideStatusCompleted:
		return "যাত্রা সম্পন্ন | Trip Completed",
			"যাত্রা সফলভাবে শেষ হয়েছে। | The trip has been completed successfully."
	default:
		return "", ""
	}
}
