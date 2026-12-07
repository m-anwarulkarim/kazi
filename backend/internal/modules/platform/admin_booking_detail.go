package platform

import (
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

type bookingTimelineEntry struct {
	Key string     `json:"key"`
	At  *time.Time `json:"at"`
}

type bookingDetail struct {
	Kind                string                 `json:"kind"`
	ID                  uuid.UUID              `json:"id"`
	Ref                 string                 `json:"ref"`
	Status              string                 `json:"status"`
	UnifiedStatus       string                 `json:"unified_status"`
	Amount              int64                  `json:"amount"` // paisa
	PaymentMethod       string                 `json:"payment_method"`
	Pickup              string                 `json:"pickup"`
	Dropoff             string                 `json:"dropoff"`
	PickupLat           *float64               `json:"pickup_lat,omitempty"`
	PickupLng           *float64               `json:"pickup_lng,omitempty"`
	DropoffLat          *float64               `json:"dropoff_lat,omitempty"`
	DropoffLng          *float64               `json:"dropoff_lng,omitempty"`
	CreatedAt           time.Time              `json:"created_at"`
	Archived            bool                   `json:"archived"`
	HasCodes            bool                   `json:"has_codes"`
	RequiresRider       bool                   `json:"requires_rider"`
	AwaitingRider       bool                   `json:"awaiting_rider"`
	AllowedNextStatuses []string               `json:"allowed_next_statuses"`
	CustomerID          *uuid.UUID             `json:"customer_id,omitempty"`
	CustomerName        string                 `json:"customer_name"`
	CustomerPhone       string                 `json:"customer_phone"`
	DriverID            *uuid.UUID             `json:"driver_id"`
	DriverName          string                 `json:"driver_name"`
	DriverPhone         string                 `json:"driver_phone"`
	DriverVehicleType   string                 `json:"driver_vehicle_type,omitempty"`
	DriverVehicleNumber string                 `json:"driver_vehicle_number,omitempty"`
	DriverRating        float64                `json:"driver_rating,omitempty"`
	CancelReason        string                 `json:"cancel_reason,omitempty"`
	Timeline            []bookingTimelineEntry `json:"timeline"`
	Extra               map[string]interface{} `json:"extra"`
}

type rideDetailRow struct {
	ID                  uuid.UUID  `gorm:"column:id"`
	Ref                 string     `gorm:"column:ref"`
	Status              string     `gorm:"column:status"`
	VehicleType         string     `gorm:"column:vehicle_type"`
	PickupAddress       string     `gorm:"column:pickup_address"`
	DropoffAddress      string     `gorm:"column:dropoff_address"`
	PickupLat           *float64   `gorm:"column:pickup_lat"`
	PickupLng           *float64   `gorm:"column:pickup_lng"`
	DropoffLat          *float64   `gorm:"column:dropoff_lat"`
	DropoffLng          *float64   `gorm:"column:dropoff_lng"`
	DistanceMeters      *int       `gorm:"column:distance_meters"`
	DurationSeconds     *int       `gorm:"column:duration_seconds"`
	BaseFare            int64      `gorm:"column:base_fare"`
	SurgeMultiplier     float64    `gorm:"column:surge_multiplier"`
	TotalFare           int64      `gorm:"column:total_fare"`
	PaymentMethod       string     `gorm:"column:payment_method"`
	RequestedAt         *time.Time `gorm:"column:requested_at"`
	AcceptedAt          *time.Time `gorm:"column:accepted_at"`
	PickedUpAt          *time.Time `gorm:"column:picked_up_at"`
	CompletedAt         *time.Time `gorm:"column:completed_at"`
	CancelledAt         *time.Time `gorm:"column:cancelled_at"`
	CancelReason        string     `gorm:"column:cancel_reason"`
	CancelledBy         string     `gorm:"column:cancelled_by"`
	CreatedAt           time.Time  `gorm:"column:created_at"`
	Archived            bool       `gorm:"column:archived"`
	HasCodes            bool       `gorm:"column:has_codes"`
	CustomerID          *uuid.UUID `gorm:"column:customer_id"`
	DriverID            *uuid.UUID `gorm:"column:driver_id"`
	CustomerName        string     `gorm:"column:customer_name"`
	CustomerPhone       string     `gorm:"column:customer_phone"`
	DriverName          string     `gorm:"column:driver_name"`
	DriverPhone         string     `gorm:"column:driver_phone"`
	DriverVehicleType   string     `gorm:"column:driver_vehicle_type"`
	DriverVehicleNumber string     `gorm:"column:driver_vehicle_number"`
	DriverRating        float64    `gorm:"column:driver_rating"`
}

type parcelDetailRow struct {
	ID                  uuid.UUID  `gorm:"column:id"`
	Ref                 string     `gorm:"column:ref"`
	Status              string     `gorm:"column:status"`
	CustomerID          *uuid.UUID `gorm:"column:customer_id"`
	SenderName          string     `gorm:"column:sender_name"`
	SenderPhone         string     `gorm:"column:sender_phone"`
	ReceiverName        string     `gorm:"column:receiver_name"`
	ReceiverPhone       string     `gorm:"column:receiver_phone"`
	PickupAddress       string     `gorm:"column:pickup_address"`
	DropoffAddress      string     `gorm:"column:dropoff_address"`
	PickupLat           *float64   `gorm:"column:pickup_lat"`
	PickupLng           *float64   `gorm:"column:pickup_lng"`
	DropoffLat          *float64   `gorm:"column:dropoff_lat"`
	DropoffLng          *float64   `gorm:"column:dropoff_lng"`
	ParcelCategory      string     `gorm:"column:parcel_category"`
	VehicleType         string     `gorm:"column:vehicle_type"`
	WeightKg            float64    `gorm:"column:weight_kg"`
	IsFragile           bool       `gorm:"column:is_fragile"`
	DeliveryFee         int64      `gorm:"column:delivery_fee"`
	CODAmount           int64      `gorm:"column:cod_amount"`
	PaymentMethod       string     `gorm:"column:payment_method"`
	Notes               string     `gorm:"column:notes"`
	BookedByRole        string     `gorm:"column:booked_by_role"`
	ScheduledAt         *time.Time `gorm:"column:scheduled_at"`
	AcceptedAt          *time.Time `gorm:"column:accepted_at"`
	PickedUpAt          *time.Time `gorm:"column:picked_up_at"`
	DeliveredAt         *time.Time `gorm:"column:delivered_at"`
	CancelledAt         *time.Time `gorm:"column:cancelled_at"`
	CancelReason        string     `gorm:"column:cancel_reason"`
	CreatedAt           time.Time  `gorm:"column:created_at"`
	Archived            bool       `gorm:"column:archived"`
	HasCodes            bool       `gorm:"column:has_codes"`
	DriverID            *uuid.UUID `gorm:"column:driver_id"`
	DriverName          string     `gorm:"column:driver_name"`
	DriverPhone         string     `gorm:"column:driver_phone"`
	DriverVehicleType   string     `gorm:"column:driver_vehicle_type"`
	DriverVehicleNumber string     `gorm:"column:driver_vehicle_number"`
	DriverRating        float64    `gorm:"column:driver_rating"`
}

// GetAdminBookingDetail returns the full record of a ride or parcel (food orders have
// their own page at /admin/orders/{id}). Secrets such as pickup PIN / delivery OTP are
// intentionally not exposed here (use POST /admin/dispatch/reveal-codes for audited reveal).
//
//	GET /admin/bookings/{kind}/{id}   kind = ride | parcel
func (h *Handler) GetAdminBookingDetail(w http.ResponseWriter, r *http.Request) {
	kind := strings.ToLower(strings.TrimSpace(chi.URLParam(r, "kind")))
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid booking ID")
		return
	}

	switch kind {
	case "ride":
		var row rideDetailRow
		res := h.db.WithContext(r.Context()).Raw(`
			SELECT rt.id, 'RID-' || UPPER(LEFT(rt.id::text, 8)) AS ref, rt.status,
			       COALESCE(rt.vehicle_type, '') AS vehicle_type,
			       COALESCE(rt.pickup_address, '') AS pickup_address, COALESCE(rt.dropoff_address, '') AS dropoff_address,
			       CASE WHEN rt.pickup_location IS NOT NULL THEN ST_Y(rt.pickup_location::geometry) ELSE NULL END AS pickup_lat,
			       CASE WHEN rt.pickup_location IS NOT NULL THEN ST_X(rt.pickup_location::geometry) ELSE NULL END AS pickup_lng,
			       CASE WHEN rt.dropoff_location IS NOT NULL THEN ST_Y(rt.dropoff_location::geometry) ELSE NULL END AS dropoff_lat,
			       CASE WHEN rt.dropoff_location IS NOT NULL THEN ST_X(rt.dropoff_location::geometry) ELSE NULL END AS dropoff_lng,
			       rt.distance_meters, rt.duration_seconds,
			       COALESCE(rt.base_fare, 0) AS base_fare, COALESCE(rt.surge_multiplier, 1) AS surge_multiplier,
			       COALESCE(rt.total_fare, 0) AS total_fare, COALESCE(rt.payment_method, '') AS payment_method,
			       rt.requested_at, rt.accepted_at, rt.picked_up_at, rt.completed_at, rt.cancelled_at,
			       COALESCE(rt.cancel_reason, '') AS cancel_reason, COALESCE(rt.cancelled_by, '') AS cancelled_by,
			       rt.created_at, (rt.archived_at IS NOT NULL) AS archived,
			       (COALESCE(rt.metadata->>'start_pin', '') <> '') AS has_codes,
			       rt.rider_id AS customer_id, rt.driver_id,
			       COALESCE(cu.full_name, rt.metadata->>'customer_name', '') AS customer_name,
			       COALESCE(cu.phone, rt.metadata->>'customer_phone', '') AS customer_phone,
			       COALESCE(du.full_name, '') AS driver_name, COALESCE(du.phone, '') AS driver_phone,
			       COALESCE(d.vehicle_type, '') AS driver_vehicle_type,
			       COALESCE(d.vehicle_number, '') AS driver_vehicle_number,
			       COALESCE(d.rating_avg, 0) AS driver_rating
			FROM ride_trips rt
			LEFT JOIN users cu ON cu.id = rt.rider_id
			LEFT JOIN drivers d ON d.id = rt.driver_id
			LEFT JOIN users du ON du.id = d.user_id
			WHERE rt.id = ?`, id).Scan(&row)
		if res.Error != nil {
			log.Printf("[admin_bookings] ride detail %s failed: %v", id, res.Error)
			response.Error(w, http.StatusInternalServerError, "Failed to load booking")
			return
		}
		if res.RowsAffected == 0 {
			response.Error(w, http.StatusNotFound, "Booking not found")
			return
		}
		hasDriver := row.DriverID != nil
		unified := unifiedBookingStatus(row.Status, hasDriver)
		awaiting := !hasDriver && unified != bkDelivered && unified != bkCancelled && unified != bkRefunded
		response.Success(w, http.StatusOK, "Booking detail", bookingDetail{
			Kind: "ride", ID: row.ID, Ref: row.Ref, Status: row.Status,
			UnifiedStatus:       unified,
			Amount:              row.TotalFare,
			PaymentMethod:       row.PaymentMethod,
			Pickup:              row.PickupAddress,
			Dropoff:             row.DropoffAddress,
			PickupLat:           row.PickupLat,
			PickupLng:           row.PickupLng,
			DropoffLat:          row.DropoffLat,
			DropoffLng:          row.DropoffLng,
			CreatedAt:           row.CreatedAt,
			Archived:            row.Archived,
			HasCodes:            row.HasCodes,
			RequiresRider:       true,
			AwaitingRider:       awaiting,
			AllowedNextStatuses: dispatchBookAllowedNext("ride", strings.ToLower(strings.TrimSpace(row.Status)), hasDriver),
			CustomerID:          row.CustomerID,
			CustomerName:        row.CustomerName,
			CustomerPhone:       row.CustomerPhone,
			DriverID:            row.DriverID,
			DriverName:          row.DriverName,
			DriverPhone:         row.DriverPhone,
			DriverVehicleType:   row.DriverVehicleType,
			DriverVehicleNumber: row.DriverVehicleNumber,
			DriverRating:        row.DriverRating,
			CancelReason:        row.CancelReason,
			Timeline: []bookingTimelineEntry{
				{"requested", row.RequestedAt}, {"accepted", row.AcceptedAt}, {"picked_up", row.PickedUpAt},
				{"completed", row.CompletedAt}, {"cancelled", row.CancelledAt},
			},
			Extra: map[string]interface{}{
				"vehicle_type": row.VehicleType, "distance_meters": row.DistanceMeters,
				"duration_seconds": row.DurationSeconds, "base_fare": row.BaseFare,
				"surge_multiplier": row.SurgeMultiplier, "cancelled_by": row.CancelledBy,
			},
		})
	case "parcel":
		var row parcelDetailRow
		res := h.db.WithContext(r.Context()).Raw(`
			SELECT p.id, p.tracking_code AS ref, p.status, p.user_id AS customer_id,
			       COALESCE(NULLIF(p.sender_name, ''), cu.full_name, '') AS sender_name,
			       COALESCE(NULLIF(p.sender_phone, ''), cu.phone, '') AS sender_phone,
			       COALESCE(p.receiver_name, '') AS receiver_name, COALESCE(p.receiver_phone, '') AS receiver_phone,
			       COALESCE(p.pickup_address, '') AS pickup_address, COALESCE(p.dropoff_address, '') AS dropoff_address,
			       p.pickup_lat, p.pickup_lng, p.dropoff_lat, p.dropoff_lng,
			       COALESCE(p.parcel_category, '') AS parcel_category, COALESCE(p.vehicle_type, '') AS vehicle_type,
			       COALESCE(p.weight_kg, 0) AS weight_kg,
			       COALESCE(p.is_fragile, false) AS is_fragile, COALESCE(p.delivery_fee, 0) AS delivery_fee,
			       COALESCE(p.cod_amount, 0) AS cod_amount, COALESCE(p.payment_method, '') AS payment_method,
			       COALESCE(p.notes, '') AS notes, COALESCE(p.booked_by_role, '') AS booked_by_role,
			       p.scheduled_at, p.accepted_at, p.picked_up_at, p.delivered_at, p.cancelled_at,
			       COALESCE(p.cancel_reason, '') AS cancel_reason, p.created_at,
			       (p.archived_at IS NOT NULL) AS archived,
			       (COALESCE(p.pickup_pin, '') <> '' OR COALESCE(p.delivery_otp, '') <> '') AS has_codes,
			       p.driver_id,
			       COALESCE(du.full_name, '') AS driver_name, COALESCE(du.phone, '') AS driver_phone,
			       COALESCE(d.vehicle_type, '') AS driver_vehicle_type,
			       COALESCE(d.vehicle_number, '') AS driver_vehicle_number,
			       COALESCE(d.rating_avg, 0) AS driver_rating
			FROM parcel_orders p
			LEFT JOIN users cu ON cu.id = p.user_id
			LEFT JOIN drivers d ON d.id = p.driver_id
			LEFT JOIN users du ON du.id = d.user_id
			WHERE p.id = ?`, id).Scan(&row)
		if res.Error != nil {
			log.Printf("[admin_bookings] parcel detail %s failed: %v", id, res.Error)
			response.Error(w, http.StatusInternalServerError, "Failed to load booking")
			return
		}
		if res.RowsAffected == 0 {
			response.Error(w, http.StatusNotFound, "Booking not found")
			return
		}
		created := row.CreatedAt
		hasDriver := row.DriverID != nil
		unified := unifiedBookingStatus(row.Status, hasDriver)
		awaiting := !hasDriver && unified != bkDelivered && unified != bkCancelled && unified != bkRefunded
		response.Success(w, http.StatusOK, "Booking detail", bookingDetail{
			Kind: "parcel", ID: row.ID, Ref: row.Ref, Status: row.Status,
			UnifiedStatus:       unified,
			Amount:              row.DeliveryFee,
			PaymentMethod:       row.PaymentMethod,
			Pickup:              row.PickupAddress,
			Dropoff:             row.DropoffAddress,
			PickupLat:           row.PickupLat,
			PickupLng:           row.PickupLng,
			DropoffLat:          row.DropoffLat,
			DropoffLng:          row.DropoffLng,
			CreatedAt:           row.CreatedAt,
			Archived:            row.Archived,
			HasCodes:            row.HasCodes,
			RequiresRider:       true,
			AwaitingRider:       awaiting,
			AllowedNextStatuses: dispatchBookAllowedNext("parcel", strings.ToLower(strings.TrimSpace(row.Status)), hasDriver),
			CustomerID:          row.CustomerID,
			CustomerName:        row.SenderName,
			CustomerPhone:       row.SenderPhone,
			DriverID:            row.DriverID,
			DriverName:          row.DriverName,
			DriverPhone:         row.DriverPhone,
			DriverVehicleType:   row.DriverVehicleType,
			DriverVehicleNumber: row.DriverVehicleNumber,
			DriverRating:        row.DriverRating,
			CancelReason:        row.CancelReason,
			Timeline: []bookingTimelineEntry{
				{"placed", &created}, {"accepted", row.AcceptedAt}, {"picked_up", row.PickedUpAt},
				{"delivered", row.DeliveredAt}, {"cancelled", row.CancelledAt},
			},
			Extra: map[string]interface{}{
				"receiver_name": row.ReceiverName, "receiver_phone": row.ReceiverPhone,
				"parcel_category": row.ParcelCategory, "vehicle_type": row.VehicleType,
				"weight_kg": row.WeightKg, "is_fragile": row.IsFragile,
				"cod_amount": row.CODAmount, "notes": row.Notes,
				"booked_by_role": row.BookedByRole, "scheduled_at": row.ScheduledAt,
			},
		})
	case "food":
		response.Error(w, http.StatusBadRequest, "Food orders are managed at /admin/orders/{id}")
	default:
		response.Error(w, http.StatusBadRequest, "kind must be ride or parcel")
	}
}
