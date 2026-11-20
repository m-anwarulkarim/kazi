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
	Kind          string                 `json:"kind"`
	ID            uuid.UUID              `json:"id"`
	Ref           string                 `json:"ref"`
	Status        string                 `json:"status"`
	UnifiedStatus string                 `json:"unified_status"`
	Amount        int64                  `json:"amount"` // paisa
	PaymentMethod string                 `json:"payment_method"`
	Pickup        string                 `json:"pickup"`
	Dropoff       string                 `json:"dropoff"`
	CreatedAt     time.Time              `json:"created_at"`
	CustomerName  string                 `json:"customer_name"`
	CustomerPhone string                 `json:"customer_phone"`
	DriverID      *uuid.UUID             `json:"driver_id"`
	DriverName    string                 `json:"driver_name"`
	DriverPhone   string                 `json:"driver_phone"`
	CancelReason  string                 `json:"cancel_reason,omitempty"`
	Timeline      []bookingTimelineEntry `json:"timeline"`
	Extra         map[string]interface{} `json:"extra"`
}

type rideDetailRow struct {
	ID              uuid.UUID  `gorm:"column:id"`
	Ref             string     `gorm:"column:ref"`
	Status          string     `gorm:"column:status"`
	VehicleType     string     `gorm:"column:vehicle_type"`
	PickupAddress   string     `gorm:"column:pickup_address"`
	DropoffAddress  string     `gorm:"column:dropoff_address"`
	DistanceMeters  *int       `gorm:"column:distance_meters"`
	DurationSeconds *int       `gorm:"column:duration_seconds"`
	BaseFare        int64      `gorm:"column:base_fare"`
	SurgeMultiplier float64    `gorm:"column:surge_multiplier"`
	TotalFare       int64      `gorm:"column:total_fare"`
	PaymentMethod   string     `gorm:"column:payment_method"`
	RequestedAt     *time.Time `gorm:"column:requested_at"`
	AcceptedAt      *time.Time `gorm:"column:accepted_at"`
	PickedUpAt      *time.Time `gorm:"column:picked_up_at"`
	CompletedAt     *time.Time `gorm:"column:completed_at"`
	CancelledAt     *time.Time `gorm:"column:cancelled_at"`
	CancelReason    string     `gorm:"column:cancel_reason"`
	CancelledBy     string     `gorm:"column:cancelled_by"`
	CreatedAt       time.Time  `gorm:"column:created_at"`
	DriverID        *uuid.UUID `gorm:"column:driver_id"`
	CustomerName    string     `gorm:"column:customer_name"`
	CustomerPhone   string     `gorm:"column:customer_phone"`
	DriverName      string     `gorm:"column:driver_name"`
	DriverPhone     string     `gorm:"column:driver_phone"`
}

type parcelDetailRow struct {
	ID             uuid.UUID  `gorm:"column:id"`
	Ref            string     `gorm:"column:ref"`
	Status         string     `gorm:"column:status"`
	SenderName     string     `gorm:"column:sender_name"`
	SenderPhone    string     `gorm:"column:sender_phone"`
	ReceiverName   string     `gorm:"column:receiver_name"`
	ReceiverPhone  string     `gorm:"column:receiver_phone"`
	PickupAddress  string     `gorm:"column:pickup_address"`
	DropoffAddress string     `gorm:"column:dropoff_address"`
	ParcelCategory string     `gorm:"column:parcel_category"`
	WeightKg       float64    `gorm:"column:weight_kg"`
	IsFragile      bool       `gorm:"column:is_fragile"`
	DeliveryFee    int64      `gorm:"column:delivery_fee"`
	CODAmount      int64      `gorm:"column:cod_amount"`
	PaymentMethod  string     `gorm:"column:payment_method"`
	Notes          string     `gorm:"column:notes"`
	BookedByRole   string     `gorm:"column:booked_by_role"`
	AcceptedAt     *time.Time `gorm:"column:accepted_at"`
	PickedUpAt     *time.Time `gorm:"column:picked_up_at"`
	DeliveredAt    *time.Time `gorm:"column:delivered_at"`
	CancelledAt    *time.Time `gorm:"column:cancelled_at"`
	CancelReason   string     `gorm:"column:cancel_reason"`
	CreatedAt      time.Time  `gorm:"column:created_at"`
	DriverID       *uuid.UUID `gorm:"column:driver_id"`
	DriverName     string     `gorm:"column:driver_name"`
	DriverPhone    string     `gorm:"column:driver_phone"`
}

// GetAdminBookingDetail returns the full record of a ride or parcel (food orders have
// their own page at /admin/orders/{id}). Secrets such as pickup PIN / delivery OTP are
// intentionally not exposed here.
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
			       rt.distance_meters, rt.duration_seconds,
			       COALESCE(rt.base_fare, 0) AS base_fare, COALESCE(rt.surge_multiplier, 1) AS surge_multiplier,
			       COALESCE(rt.total_fare, 0) AS total_fare, COALESCE(rt.payment_method, '') AS payment_method,
			       rt.requested_at, rt.accepted_at, rt.picked_up_at, rt.completed_at, rt.cancelled_at,
			       COALESCE(rt.cancel_reason, '') AS cancel_reason, COALESCE(rt.cancelled_by, '') AS cancelled_by,
			       rt.created_at, rt.driver_id,
			       COALESCE(cu.full_name, rt.metadata->>'customer_name', '') AS customer_name,
			       COALESCE(cu.phone, rt.metadata->>'customer_phone', '') AS customer_phone,
			       COALESCE(du.full_name, '') AS driver_name, COALESCE(du.phone, '') AS driver_phone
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
		response.Success(w, http.StatusOK, "Booking detail", bookingDetail{
			Kind: "ride", ID: row.ID, Ref: row.Ref, Status: row.Status,
			UnifiedStatus: unifiedBookingStatus(row.Status, row.DriverID != nil),
			Amount:        row.TotalFare, PaymentMethod: row.PaymentMethod,
			Pickup: row.PickupAddress, Dropoff: row.DropoffAddress, CreatedAt: row.CreatedAt,
			CustomerName: row.CustomerName, CustomerPhone: row.CustomerPhone,
			DriverID: row.DriverID, DriverName: row.DriverName, DriverPhone: row.DriverPhone,
			CancelReason: row.CancelReason,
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
			SELECT p.id, p.tracking_code AS ref, p.status,
			       COALESCE(NULLIF(p.sender_name, ''), cu.full_name, '') AS sender_name,
			       COALESCE(NULLIF(p.sender_phone, ''), cu.phone, '') AS sender_phone,
			       COALESCE(p.receiver_name, '') AS receiver_name, COALESCE(p.receiver_phone, '') AS receiver_phone,
			       COALESCE(p.pickup_address, '') AS pickup_address, COALESCE(p.dropoff_address, '') AS dropoff_address,
			       COALESCE(p.parcel_category, '') AS parcel_category, COALESCE(p.weight_kg, 0) AS weight_kg,
			       COALESCE(p.is_fragile, false) AS is_fragile, COALESCE(p.delivery_fee, 0) AS delivery_fee,
			       COALESCE(p.cod_amount, 0) AS cod_amount, COALESCE(p.payment_method, '') AS payment_method,
			       COALESCE(p.notes, '') AS notes, COALESCE(p.booked_by_role, '') AS booked_by_role,
			       p.accepted_at, p.picked_up_at, p.delivered_at, p.cancelled_at,
			       COALESCE(p.cancel_reason, '') AS cancel_reason, p.created_at, p.driver_id,
			       COALESCE(du.full_name, '') AS driver_name, COALESCE(du.phone, '') AS driver_phone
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
		response.Success(w, http.StatusOK, "Booking detail", bookingDetail{
			Kind: "parcel", ID: row.ID, Ref: row.Ref, Status: row.Status,
			UnifiedStatus: unifiedBookingStatus(row.Status, row.DriverID != nil),
			Amount:        row.DeliveryFee, PaymentMethod: row.PaymentMethod,
			Pickup: row.PickupAddress, Dropoff: row.DropoffAddress, CreatedAt: row.CreatedAt,
			CustomerName: row.SenderName, CustomerPhone: row.SenderPhone,
			DriverID: row.DriverID, DriverName: row.DriverName, DriverPhone: row.DriverPhone,
			CancelReason: row.CancelReason,
			Timeline: []bookingTimelineEntry{
				{"placed", &created}, {"accepted", row.AcceptedAt}, {"picked_up", row.PickedUpAt},
				{"delivered", row.DeliveredAt}, {"cancelled", row.CancelledAt},
			},
			Extra: map[string]interface{}{
				"receiver_name": row.ReceiverName, "receiver_phone": row.ReceiverPhone,
				"parcel_category": row.ParcelCategory, "weight_kg": row.WeightKg,
				"is_fragile": row.IsFragile, "cod_amount": row.CODAmount,
				"notes": row.Notes, "booked_by_role": row.BookedByRole,
			},
		})
	case "food":
		response.Error(w, http.StatusBadRequest, "Food orders are managed at /admin/orders/{id}")
	default:
		response.Error(w, http.StatusBadRequest, "kind must be ride or parcel")
	}
}
