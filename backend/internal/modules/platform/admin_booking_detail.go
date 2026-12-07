package platform

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"strconv"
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
	AdminNotes          string     `gorm:"column:admin_notes"`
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
	AdminNotes          string     `gorm:"column:admin_notes"`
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
			       COALESCE(d.rating_avg, 0) AS driver_rating,
			       COALESCE(rt.metadata->>'admin_notes', '') AS admin_notes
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
				"admin_notes": row.AdminNotes,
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

// UpdateAdminBookingField lets an admin edit ride or parcel fields with audit logging.
//
//	PUT /admin/bookings/{kind}/{id}/field   kind = ride | parcel
func (h *Handler) UpdateAdminBookingField(w http.ResponseWriter, r *http.Request) {
	kind := strings.ToLower(strings.TrimSpace(chi.URLParam(r, "kind")))
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid booking ID")
		return
	}
	var req struct {
		Field string `json:"field"`
		Value string `json:"value"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	field := strings.ToLower(strings.TrimSpace(req.Field))
	val := strings.TrimSpace(req.Value)
	if field == "" {
		response.Error(w, http.StatusBadRequest, "field is required")
		return
	}

	isTerminal := func(st string) bool {
		switch strings.ToLower(strings.TrimSpace(st)) {
		case "completed", "delivered", "cancelled", "canceled", "refunded":
			return true
		default:
			return false
		}
	}

	switch kind {
	case "ride":
		var current struct {
			Status string
		}
		res := h.db.WithContext(r.Context()).Raw(`SELECT status FROM ride_trips WHERE id = ?`, id).Scan(&current)
		if res.Error != nil {
			response.Error(w, http.StatusInternalServerError, "Failed to load ride")
			return
		}
		if res.RowsAffected == 0 {
			response.Error(w, http.StatusNotFound, "Ride not found")
			return
		}
		if isTerminal(current.Status) && field != "admin_notes" {
			response.Error(w, http.StatusBadRequest, fmt.Sprintf("Ride cannot be edited when status is %s", current.Status))
			return
		}
		var execErr error
		switch field {
		case "pickup_address":
			if val == "" || len(val) > 400 {
				response.Error(w, http.StatusBadRequest, "Pickup address must be 1–400 characters")
				return
			}
			execErr = h.db.WithContext(r.Context()).Exec(`UPDATE ride_trips SET pickup_address = ? WHERE id = ?`, val, id).Error
		case "dropoff_address":
			if val == "" || len(val) > 400 {
				response.Error(w, http.StatusBadRequest, "Dropoff address must be 1–400 characters")
				return
			}
			execErr = h.db.WithContext(r.Context()).Exec(`UPDATE ride_trips SET dropoff_address = ? WHERE id = ?`, val, id).Error
		case "total_fare":
			parsed, parseErr := strconv.ParseFloat(val, 64)
			if parseErr != nil || parsed < 0 {
				response.Error(w, http.StatusBadRequest, "Fare must be a non-negative number")
				return
			}
			paisa := int64(math.Round(parsed * 100))
			execErr = h.db.WithContext(r.Context()).Exec(`UPDATE ride_trips SET total_fare = ? WHERE id = ?`, paisa, id).Error
		case "payment_method":
			pm := strings.ToLower(val)
			switch pm {
			case "cash", "cod", "bkash", "nagad", "card", "wallet":
			default:
				response.Error(w, http.StatusBadRequest, "Invalid payment method")
				return
			}
			execErr = h.db.WithContext(r.Context()).Exec(`UPDATE ride_trips SET payment_method = ? WHERE id = ?`, pm, id).Error
		case "admin_notes":
			if len(val) > 500 {
				response.Error(w, http.StatusBadRequest, "Notes too long (max 500 chars)")
				return
			}
			execErr = h.db.WithContext(r.Context()).Exec(
				`UPDATE ride_trips SET metadata = jsonb_set(COALESCE(metadata, '{}'::jsonb), '{admin_notes}', to_jsonb(?::text), true) WHERE id = ?`,
				val, id,
			).Error
		default:
			response.Error(w, http.StatusBadRequest, fmt.Sprintf("Field %q cannot be edited", field))
			return
		}
		if execErr != nil {
			response.Error(w, http.StatusInternalServerError, "Failed to update ride", execErr.Error())
			return
		}
		h.writeAudit(r, "admin.booking.edit_field", "ride_trips", id.String(), map[string]interface{}{"field": field, "value": val})
		response.Success(w, http.StatusOK, "Ride updated", nil)

	case "parcel":
		var current struct {
			Status string
		}
		res := h.db.WithContext(r.Context()).Raw(`SELECT status FROM parcel_orders WHERE id = ?`, id).Scan(&current)
		if res.Error != nil {
			response.Error(w, http.StatusInternalServerError, "Failed to load parcel")
			return
		}
		if res.RowsAffected == 0 {
			response.Error(w, http.StatusNotFound, "Parcel not found")
			return
		}
		if isTerminal(current.Status) && field != "notes" {
			response.Error(w, http.StatusBadRequest, fmt.Sprintf("Parcel cannot be edited when status is %s", current.Status))
			return
		}
		var execErr error
		switch field {
		case "pickup_address":
			if val == "" || len(val) > 400 {
				response.Error(w, http.StatusBadRequest, "Pickup address must be 1–400 characters")
				return
			}
			execErr = h.db.WithContext(r.Context()).Exec(`UPDATE parcel_orders SET pickup_address = ?, updated_at = now() WHERE id = ?`, val, id).Error
		case "dropoff_address":
			if val == "" || len(val) > 400 {
				response.Error(w, http.StatusBadRequest, "Dropoff address must be 1–400 characters")
				return
			}
			execErr = h.db.WithContext(r.Context()).Exec(`UPDATE parcel_orders SET dropoff_address = ?, updated_at = now() WHERE id = ?`, val, id).Error
		case "sender_name":
			if val == "" || len(val) > 120 {
				response.Error(w, http.StatusBadRequest, "Sender name must be 1–120 characters")
				return
			}
			execErr = h.db.WithContext(r.Context()).Exec(`UPDATE parcel_orders SET sender_name = ?, updated_at = now() WHERE id = ?`, val, id).Error
		case "sender_phone":
			if val == "" || len(val) > 30 {
				response.Error(w, http.StatusBadRequest, "Sender phone must be 1–30 characters")
				return
			}
			execErr = h.db.WithContext(r.Context()).Exec(`UPDATE parcel_orders SET sender_phone = ?, updated_at = now() WHERE id = ?`, val, id).Error
		case "receiver_name":
			if val == "" || len(val) > 120 {
				response.Error(w, http.StatusBadRequest, "Receiver name must be 1–120 characters")
				return
			}
			execErr = h.db.WithContext(r.Context()).Exec(`UPDATE parcel_orders SET receiver_name = ?, updated_at = now() WHERE id = ?`, val, id).Error
		case "receiver_phone":
			if val == "" || len(val) > 30 {
				response.Error(w, http.StatusBadRequest, "Receiver phone must be 1–30 characters")
				return
			}
			execErr = h.db.WithContext(r.Context()).Exec(`UPDATE parcel_orders SET receiver_phone = ?, updated_at = now() WHERE id = ?`, val, id).Error
		case "delivery_fee":
			parsed, parseErr := strconv.ParseFloat(val, 64)
			if parseErr != nil || parsed < 0 {
				response.Error(w, http.StatusBadRequest, "Delivery fee must be a non-negative number")
				return
			}
			paisa := int64(math.Round(parsed * 100))
			execErr = h.db.WithContext(r.Context()).Exec(`UPDATE parcel_orders SET delivery_fee = ?, updated_at = now() WHERE id = ?`, paisa, id).Error
		case "cod_amount":
			parsed, parseErr := strconv.ParseFloat(val, 64)
			if parseErr != nil || parsed < 0 {
				response.Error(w, http.StatusBadRequest, "COD amount must be a non-negative number")
				return
			}
			paisa := int64(math.Round(parsed * 100))
			execErr = h.db.WithContext(r.Context()).Exec(`UPDATE parcel_orders SET cod_amount = ?, updated_at = now() WHERE id = ?`, paisa, id).Error
		case "notes":
			if len(val) > 500 {
				response.Error(w, http.StatusBadRequest, "Notes too long (max 500 chars)")
				return
			}
			execErr = h.db.WithContext(r.Context()).Exec(`UPDATE parcel_orders SET notes = ?, updated_at = now() WHERE id = ?`, val, id).Error
		default:
			response.Error(w, http.StatusBadRequest, fmt.Sprintf("Field %q cannot be edited", field))
			return
		}
		if execErr != nil {
			response.Error(w, http.StatusInternalServerError, "Failed to update parcel", execErr.Error())
			return
		}
		h.writeAudit(r, "admin.booking.edit_field", "parcel_orders", id.String(), map[string]interface{}{"field": field, "value": val})
		response.Success(w, http.StatusOK, "Parcel updated", nil)

	default:
		response.Error(w, http.StatusBadRequest, "kind must be ride or parcel")
	}
}
