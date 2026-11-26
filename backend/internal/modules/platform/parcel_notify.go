package platform

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/events/handlers"
)

// SetNotifier wires the shared delivery path (DB + realtime + FCM) used for parcel alerts.
func (h *Handler) SetNotifier(n *handlers.Notifier) { h.notifier = n }

func parcelStatusText(status string) (string, string) {
	switch status {
	case "rider_assigned":
		return "Rider Assigned", "A rider has been assigned to pick up your parcel."
	case "picked_up":
		return "Parcel Picked Up", "The rider has picked up your parcel."
	case "in_transit":
		return "In Transit", "Your parcel is on its way to the destination."
	case "delivered":
		return "Delivered!", "Your parcel has been delivered successfully."
	case "cancelled":
		return "Parcel Cancelled", "Your parcel booking has been cancelled."
	}
	return "", ""
}

// notifyParcelRiders alerts the closest online riders that a new parcel awaits pickup.
// If no online riders are available, it falls back to alerting nearby offline riders.
func (h *Handler) notifyParcelRiders(parcelID uuid.UUID, code, pickupAddress string, lat, lng float64, owner uuid.UUID) {
	if h.notifier == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		riders := h.notifier.NearbyDriverUsers(ctx, lat, lng, 8, owner)
		if len(riders) > 0 {
			h.notifier.NotifyMany(ctx, riders, "parcel_requested", "New Parcel Pickup!",
				fmt.Sprintf("Parcel %s — Pickup: %s", code, pickupAddress),
				map[string]interface{}{"entity_type": "parcel", "entity_id": parcelID.String(), "link_url": "/rider"})
			return
		}

		// Offline rider fallback when no online riders are found
		offlineRiders := h.notifier.NearbyOfflineDriverUsers(ctx, lat, lng, 5, owner)
		if len(offlineRiders) > 0 {
			h.notifier.NotifyMany(ctx, offlineRiders, "job_opportunity", "New Parcel Opportunity Nearby!",
				fmt.Sprintf("Parcel %s awaits pickup (%s). Go online now to accept!", code, pickupAddress),
				map[string]interface{}{
					"entity_type": "parcel",
					"entity_id":   parcelID.String(),
					"link_url":    "/rider",
					"is_fallback": "true",
				})
		}
	}()
}

// notifyParcelParties tells the customer (and optionally the assigned rider) about a status change.
func (h *Handler) notifyParcelParties(parcelID uuid.UUID, title, body string, includeRider bool) {
	if h.notifier == nil || title == "" {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		var row struct {
			UserID     uuid.UUID
			RiderUser  uuid.UUID
			TrackingNo string
		}
		if err := h.db.WithContext(ctx).Raw(`
			SELECT p.user_id, COALESCE(d.user_id, '00000000-0000-0000-0000-000000000000') AS rider_user, p.tracking_code AS tracking_no
			FROM parcel_orders p LEFT JOIN drivers d ON d.id = p.driver_id WHERE p.id = ?`, parcelID).Scan(&row).Error; err != nil {
			return
		}
		data := map[string]interface{}{"entity_type": "parcel", "entity_id": parcelID.String(), "tracking_code": row.TrackingNo}
		h.notifier.Notify(ctx, row.UserID, "PARCEL", title, body, data)
		if includeRider {
			h.notifier.Notify(ctx, row.RiderUser, "PARCEL", title, body, data)
		}
	}()
}
