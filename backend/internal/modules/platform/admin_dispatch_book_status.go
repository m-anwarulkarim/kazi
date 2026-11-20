package platform

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/modules/finance"
	"github.com/kazi/delivery-platform/internal/modules/order"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

// Statuses an admin may set from the dispatch center, per entity.
var dispatchBookSettable = map[string]map[string]bool{
	"order":  {"confirmed": true, "preparing": true, "ready": true, "picked_up": true, "on_the_way": true, "delivered": true, "cancelled": true},
	"ride":   {"accepted": true, "driver_arriving": true, "in_progress": true, "completed": true, "cancelled": true},
	"parcel": {"rider_assigned": true, "picked_up": true, "in_transit": true, "delivered": true, "cancelled": true},
}

// dispatchBookAllowedNext returns the statuses an admin may move an entity to. It mirrors the order
// module's admin transition graph (order.transitionRules[actorAdmin]) for orders; rides and parcels
// are defined here. An entity that needs a rider for a step but has none never offers that step.
func dispatchBookAllowedNext(entity, from string, hasRider bool) []string {
	var next []string
	switch entity {
	case "order":
		switch from {
		case "pending":
			next = []string{"confirmed", "preparing", "ready", "cancelled"}
		case "confirmed":
			next = []string{"preparing", "ready", "picked_up", "on_the_way", "cancelled"}
		case "preparing":
			next = []string{"ready", "picked_up", "on_the_way", "cancelled"}
		case "ready":
			next = []string{"picked_up", "on_the_way", "delivered", "cancelled"}
		case "picked_up":
			next = []string{"on_the_way", "delivered", "cancelled"}
		case "on_the_way":
			next = []string{"delivered", "cancelled"}
		}
		if !hasRider {
			next = dispatchBookFilter(next, "picked_up", "on_the_way", "delivered")
		}
	case "ride":
		switch from {
		case "requested":
			next = []string{"accepted", "cancelled"}
		case "accepted":
			next = []string{"driver_arriving", "in_progress", "completed", "cancelled"}
		case "driver_arriving":
			next = []string{"in_progress", "completed", "cancelled"}
		case "in_progress":
			next = []string{"completed", "cancelled"}
		}
		if !hasRider {
			next = dispatchBookFilter(next, "accepted", "driver_arriving", "in_progress", "completed")
		}
	case "parcel":
		switch from {
		case "placed":
			next = []string{"rider_assigned", "cancelled"}
		case "rider_assigned":
			next = []string{"picked_up", "in_transit", "delivered", "cancelled"}
		case "picked_up":
			next = []string{"in_transit", "delivered", "cancelled"}
		case "in_transit":
			next = []string{"delivered", "cancelled"}
		}
		if !hasRider {
			next = dispatchBookFilter(next, "rider_assigned", "picked_up", "in_transit", "delivered")
		}
	}
	if next == nil {
		next = []string{}
	}
	return next
}

func dispatchBookFilter(in []string, drop ...string) []string {
	out := make([]string, 0, len(in))
	for _, s := range in {
		keep := true
		for _, d := range drop {
			if s == d {
				keep = false
			}
		}
		if keep {
			out = append(out, s)
		}
	}
	return out
}

func dispatchBookTransitionErr(entity, from, to string, allowed []string, hasRider bool) *dispatchBookError {
	fl, tl := dispatchBookLabel2(entity, from), dispatchBookLabel2(entity, to)
	msg := fmt.Sprintf("Cannot change from '%s' to '%s' | '%s' থেকে '%s' এ পরিবর্তন করা যাবে না", fl.EN, tl.EN, fl.BN, tl.BN)
	if len(allowed) == 0 {
		msg = fmt.Sprintf("This %s is already '%s' and can no longer be changed | এটি ইতিমধ্যে '%s' অবস্থায় আছে, আর পরিবর্তন করা যাবে না", entity, fl.EN, fl.BN)
	}
	extra := map[string]interface{}{"allowed": allowed, "current_status": from}
	if !hasRider {
		extra["needs_rider"] = true
		msg += " (assign a rider first | আগে রাইডার অ্যাসাইন করুন)"
	}
	return dispatchBookErr(http.StatusConflict, "transition_not_allowed", msg, extra)
}

var dispatchBookTerminal = map[string]map[string]bool{
	"order":  {"delivered": true, "cancelled": true, "refunded": true},
	"ride":   {"completed": true, "cancelled": true},
	"parcel": {"delivered": true, "cancelled": true},
}

// dispatchBookOutcome carries what the post-commit side effects need.
type dispatchBookOutcome struct {
	Prev       string
	CustomerID uuid.UUID
	DriverID   *uuid.UUID
	Ref        string
}

// AdminUpdateDispatchStatus implements PUT /admin/dispatch/status.
func (h *Handler) AdminUpdateDispatchStatus(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req struct {
		EntityType   string `json:"entity_type"`
		EntityID     string `json:"entity_id"`
		Status       string `json:"status"`
		CancelReason string `json:"cancel_reason"`
		Reason       string `json:"reason"` // legacy alias
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&req); err != nil {
		writeDispatchBookErr(w, dispatchBookErr(http.StatusBadRequest, "invalid_request", "Invalid request | অবৈধ রিকোয়েস্ট"))
		return
	}
	entityID, err := uuid.Parse(strings.TrimSpace(req.EntityID))
	if err != nil {
		writeDispatchBookErr(w, dispatchBookErr(http.StatusBadRequest, "invalid_entity_id", "Invalid entity ID | সঠিক এন্টিটি আইডি দিন"))
		return
	}
	eType := strings.ToLower(strings.TrimSpace(req.EntityType))
	target := strings.ToLower(strings.TrimSpace(req.Status))
	reason := strings.TrimSpace(req.CancelReason)
	if reason == "" {
		reason = strings.TrimSpace(req.Reason)
	}
	if len([]rune(reason)) > 500 {
		reason = string([]rune(reason)[:500])
	}
	settable, ok := dispatchBookSettable[eType]
	if !ok {
		writeDispatchBookErr(w, dispatchBookErr(http.StatusBadRequest, "invalid_entity_type",
			"entity_type must be order, ride or parcel | entity_type অবশ্যই order, ride বা parcel হতে হবে"))
		return
	}
	if !settable[target] {
		writeDispatchBookErr(w, dispatchBookErr(http.StatusBadRequest, "invalid_status",
			fmt.Sprintf("'%s' is not a valid %s status | '%s' এই ধরনের জন্য সঠিক স্ট্যাটাস নয়", target, eType, target)))
		return
	}
	actor := middleware.GetUserID(r)

	var out *dispatchBookOutcome
	var be *dispatchBookError
	switch eType {
	case "order":
		out, be = h.dispatchBookUpdateOrder(ctx, entityID, target, reason, actor)
	case "ride":
		out, be = h.dispatchBookUpdateRide(ctx, entityID, target, reason, actor)
	case "parcel":
		out, be = h.dispatchBookUpdateParcel(ctx, entityID, target, reason)
	}
	if be != nil {
		writeDispatchBookErr(w, be)
		return
	}

	h.dispatchBookNotifyStatus(ctx, eType, entityID, target, reason, out)
	if out.DriverID != nil {
		h.syncDriverBusyStatus(ctx, *out.DriverID)
	}
	h.writeAudit(r, "admin.dispatch.update_status", eType, entityID.String(), map[string]interface{}{
		"entity_type":   eType,
		"entity_id":     entityID,
		"from_status":   out.Prev,
		"status":        target,
		"cancel_reason": reason,
	})
	response.Success(w, http.StatusOK, "Status updated | স্ট্যাটাস আপডেট হয়েছে", map[string]interface{}{
		"entity_type":     eType,
		"entity_id":       entityID,
		"status":          target,
		"previous_status": out.Prev,
	})
}

// ── Orders: through the order lifecycle ─────────────────────────────

func (h *Handler) dispatchBookUpdateOrder(ctx context.Context, id uuid.UUID, target, reason string, actor uuid.UUID) (*dispatchBookOutcome, *dispatchBookError) {
	svc := h.dispatchBookOrderService()
	if svc == nil {
		return nil, dispatchBookInternal("order lifecycle service not configured", errors.New("nil order service"))
	}
	type row struct {
		Status      string     `gorm:"column:status"`
		DriverID    *uuid.UUID `gorm:"column:driver_id"`
		UserID      uuid.UUID  `gorm:"column:user_id"`
		OrderNumber string     `gorm:"column:order_number"`
	}
	load := func() (*row, *dispatchBookError) {
		var cur row
		res := h.db.WithContext(ctx).Raw(`SELECT status, driver_id, user_id, COALESCE(order_number,'') AS order_number FROM orders WHERE id = ?`, id).Scan(&cur)
		if res.Error != nil {
			return nil, dispatchBookInternal("load order", res.Error)
		}
		if res.RowsAffected == 0 {
			return nil, dispatchBookErr(http.StatusNotFound, "not_found", "Order not found | অর্ডারটি খুঁজে পাওয়া যায়নি")
		}
		return &cur, nil
	}
	cur, be := load()
	if be != nil {
		return nil, be
	}
	external := false
	{
		var n int64
		if err := h.db.WithContext(ctx).Raw(`SELECT COUNT(*) FROM courier_consignments WHERE order_id = ?`, id).Scan(&n).Error; err == nil {
			external = n > 0
		}
	}
	if dispatchBookTerminal["order"][cur.Status] {
		return nil, dispatchBookTransitionErr("order", cur.Status, target, []string{}, true)
	}
	var actorPtr *uuid.UUID
	if actor != uuid.Nil {
		actorPtr = &actor
	}
	if err := svc.AdminUpdateStatus(ctx, id, target, actorPtr, reason, external); err != nil {
		var tr *order.TransitionError
		if errors.As(err, &tr) {
			// Re-read: the status may have moved since we looked (concurrent change).
			if fresh, fbe := load(); fbe == nil {
				cur = fresh
			}
			rider := external || (cur.DriverID != nil && *cur.DriverID != uuid.Nil)
			allowed := []string{}
			if !dispatchBookTerminal["order"][cur.Status] {
				allowed = dispatchBookAllowedNext("order", cur.Status, rider)
			}
			return nil, dispatchBookTransitionErr("order", cur.Status, target, allowed, rider || !dispatchBookNeedsRider("order", target))
		}
		if errors.Is(err, gorm.ErrRecordNotFound) || strings.Contains(strings.ToLower(err.Error()), "order not found") {
			return nil, dispatchBookErr(http.StatusNotFound, "not_found", "Order not found | অর্ডারটি খুঁজে পাওয়া যায়নি")
		}
		return nil, dispatchBookInternal("order lifecycle update", err)
	}
	ref := cur.OrderNumber
	if ref == "" {
		ref = id.String()[:8]
	}
	return &dispatchBookOutcome{Prev: cur.Status, CustomerID: cur.UserID, DriverID: cur.DriverID, Ref: "#" + ref}, nil
}

func dispatchBookNeedsRider(entity, target string) bool {
	switch entity {
	case "order":
		return target == "picked_up" || target == "on_the_way" || target == "delivered"
	case "ride":
		return target != "cancelled"
	case "parcel":
		return target != "cancelled"
	}
	return false
}

// ── Rides ───────────────────────────────────────────────────────────

func (h *Handler) dispatchBookUpdateRide(ctx context.Context, id uuid.UUID, target, reason string, actor uuid.UUID) (*dispatchBookOutcome, *dispatchBookError) {
	var out *dispatchBookOutcome
	var riderCacheID uuid.UUID
	err := h.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var cur struct {
			RiderID       uuid.UUID  `gorm:"column:rider_id"`
			DriverID      *uuid.UUID `gorm:"column:driver_id"`
			Status        string     `gorm:"column:status"`
			PaymentMethod string     `gorm:"column:payment_method"`
			TotalFare     int64      `gorm:"column:total_fare"`
			VehicleType   string     `gorm:"column:vehicle_type"`
		}
		res := tx.Raw(`
			SELECT rider_id, driver_id, status, COALESCE(payment_method,'cash') AS payment_method,
			       COALESCE(total_fare,0) AS total_fare, vehicle_type
			FROM ride_trips WHERE id = ? FOR UPDATE`, id).Scan(&cur)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return dispatchBookErr(http.StatusNotFound, "not_found", "Ride not found | রাইডটি খুঁজে পাওয়া যায়নি")
		}
		hasDriver := cur.DriverID != nil && *cur.DriverID != uuid.Nil
		allowed := []string{}
		if !dispatchBookTerminal["ride"][cur.Status] {
			allowed = dispatchBookAllowedNext("ride", cur.Status, hasDriver)
		}
		if !dispatchBookContains(allowed, target) {
			return dispatchBookTransitionErr("ride", cur.Status, target, allowed, hasDriver || !dispatchBookNeedsRider("ride", target))
		}

		switch target {
		case "accepted", "driver_arriving":
			if err := tx.Exec(`UPDATE ride_trips SET status = ?, accepted_at = COALESCE(accepted_at, now()) WHERE id = ?`, target, id).Error; err != nil {
				return err
			}
		case "in_progress":
			if err := tx.Exec(`UPDATE ride_trips SET status = 'in_progress', accepted_at = COALESCE(accepted_at, now()), picked_up_at = COALESCE(picked_up_at, now()) WHERE id = ?`, id).Error; err != nil {
				return err
			}
		case "cancelled":
			// ride_trips.cancelled_by allows rider|driver|system|admin (migration 51).
			if err := tx.Exec(`
				UPDATE ride_trips
				SET status = 'cancelled', cancelled_at = COALESCE(cancelled_at, now()),
				    cancel_reason = NULLIF(?, ''), cancelled_by = 'admin',
				    metadata = COALESCE(metadata, '{}'::jsonb) || jsonb_build_object('cancelled_by_role', 'admin', 'cancelled_by_user', ?::text)
				WHERE id = ?`, reason, actor.String(), id).Error; err != nil {
				return err
			}
			// Journal reversal (no-op unless the ride was already settled). The fare is only charged
			// at completion, so a cancelled ride never holds customer money that needs refunding.
			if _, err := finance.ReverseRideSettlement(ctx, tx, id, "ride cancelled by admin"); err != nil {
				return err
			}
		case "completed":
			if err := h.dispatchBookCompleteRide(ctx, tx, id, cur.RiderID, *cur.DriverID, cur.PaymentMethod, cur.TotalFare, cur.VehicleType); err != nil {
				return err
			}
			riderCacheID = cur.RiderID
		}
		out = &dispatchBookOutcome{Prev: cur.Status, CustomerID: cur.RiderID, DriverID: cur.DriverID, Ref: ""}
		return nil
	})
	if err != nil {
		return nil, dispatchBookAsErr("update ride status", err)
	}
	if riderCacheID != uuid.Nil && h.rdb != nil {
		_ = h.rdb.Del(ctx, fmt.Sprintf("wallet:balance:%s", riderCacheID.String()))
	}
	return out, nil
}

// dispatchBookCompleteRide mirrors logistics.UpdateRideStatus(completed): charge the passenger for
// wallet / digital rides, stamp the ride and settle driver earnings + platform commission in the
// finance journal, atomically with the status change.
func (h *Handler) dispatchBookCompleteRide(ctx context.Context, tx *gorm.DB, rideID, riderID, driverID uuid.UUID, payMethod string, fare int64, vehicle string) error {
	payMethod = strings.ToLower(strings.TrimSpace(payMethod))
	var paymentID *uuid.UUID
	switch payMethod {
	case "wallet":
		if fare > 0 {
			var w struct {
				ID      uuid.UUID `gorm:"column:id"`
				Balance int64     `gorm:"column:balance"`
			}
			res := tx.Raw(`SELECT id, balance FROM wallets WHERE user_id = ? AND is_active = true FOR UPDATE`, riderID).Scan(&w)
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected == 0 || w.Balance < fare {
				return dispatchBookErr(http.StatusConflict, "insufficient_wallet",
					fmt.Sprintf("The passenger's wallet cannot cover the fare of BDT %d. Change the payment method or ask them to top up | যাত্রীর ওয়ালেটে ৳%d ভাড়া পরিশোধের মতো ব্যালেন্স নেই। পেমেন্ট মেথড বদলান বা টপ-আপ করতে বলুন", fare/100, fare/100),
					map[string]interface{}{"fare_paisa": fare})
			}
			after := w.Balance - fare
			if err := tx.Exec(`UPDATE wallets SET balance = ?, updated_at = now() WHERE id = ?`, after, w.ID).Error; err != nil {
				return err
			}
			txID := uuid.New()
			paymentID = &txID
			if err := tx.Exec(`
				INSERT INTO wallet_transactions (id, wallet_id, type, amount, balance_after, reference_type, reference_id, description, created_at)
				VALUES (?, ?, 'debit', ?, ?, 'ride', ?, ?, now())`,
				txID, w.ID, fare, after, rideID, fmt.Sprintf("KAZI Ride Trip (%s)", strings.ToUpper(vehicle))).Error; err != nil {
				return err
			}
		}
	case "bkash", "nagad", "card":
		if fare > 0 {
			pgID := uuid.New()
			paymentID = &pgID
			trx := fmt.Sprintf("%s-%s-%s", strings.ToUpper(payMethod), pgID.String()[:8], rideID.String()[:8])
			if err := tx.Exec(`
				INSERT INTO payment_gateway_logs (id, order_id, gateway, payment_id, trx_id, amount, status, created_at)
				VALUES (?, ?, ?, ?, ?, ?, 'success', now())`,
				pgID, rideID, payMethod, "PAY-RIDE-"+rideID.String()[:8], trx, fare).Error; err != nil {
				return err
			}
		}
	}
	if err := tx.Exec(`
		UPDATE ride_trips
		SET status = 'completed', completed_at = COALESCE(completed_at, now()),
		    accepted_at = COALESCE(accepted_at, now()), picked_up_at = COALESCE(picked_up_at, now()),
		    payment_id = COALESCE(?, payment_id)
		WHERE id = ?`, paymentID, rideID).Error; err != nil {
		return err
	}
	if fare > 0 {
		settled, err := finance.SettleCompletedRide(ctx, tx, rideID)
		if err != nil {
			return err
		}
		if settled != nil && settled.Created {
			if err := tx.Exec(`UPDATE drivers SET total_deliveries = total_deliveries + 1, updated_at = now() WHERE id = ?`, driverID).Error; err != nil {
				return err
			}
			if err := tx.Exec(`UPDATE driver_shifts SET total_deliveries = total_deliveries + 1, total_earned = total_earned + ? WHERE driver_id = ? AND ended_at IS NULL`,
				settled.RiderEarning, driverID).Error; err != nil {
				return err
			}
			if inc := h.dispatchBookIncentiveService(); inc != nil {
				inc.RecordTripIncentives(ctx, driverID, settled.RiderEarning)
			}
		}
	}
	return nil
}

// ── Parcels ─────────────────────────────────────────────────────────

func (h *Handler) dispatchBookUpdateParcel(ctx context.Context, id uuid.UUID, target, reason string) (*dispatchBookOutcome, *dispatchBookError) {
	var out *dispatchBookOutcome
	err := h.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var cur struct {
			UserID       uuid.UUID  `gorm:"column:user_id"`
			DriverID     *uuid.UUID `gorm:"column:driver_id"`
			Status       string     `gorm:"column:status"`
			TrackingCode string     `gorm:"column:tracking_code"`
		}
		res := tx.Raw(`SELECT user_id, driver_id, status, tracking_code FROM parcel_orders WHERE id = ? FOR UPDATE`, id).Scan(&cur)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return dispatchBookErr(http.StatusNotFound, "not_found", "Parcel not found | পার্সেলটি খুঁজে পাওয়া যায়নি")
		}
		hasDriver := cur.DriverID != nil && *cur.DriverID != uuid.Nil
		allowed := []string{}
		if !dispatchBookTerminal["parcel"][cur.Status] {
			allowed = dispatchBookAllowedNext("parcel", cur.Status, hasDriver)
		}
		if !dispatchBookContains(allowed, target) {
			return dispatchBookTransitionErr("parcel", cur.Status, target, allowed, hasDriver || !dispatchBookNeedsRider("parcel", target))
		}
		switch target {
		case "rider_assigned":
			if err := tx.Exec(`UPDATE parcel_orders SET status = 'rider_assigned', accepted_at = COALESCE(accepted_at, now()), updated_at = now() WHERE id = ?`, id).Error; err != nil {
				return err
			}
		case "picked_up", "in_transit":
			if err := tx.Exec(`UPDATE parcel_orders SET status = ?, accepted_at = COALESCE(accepted_at, now()), picked_up_at = COALESCE(picked_up_at, now()), updated_at = now() WHERE id = ?`, target, id).Error; err != nil {
				return err
			}
		case "delivered":
			if err := tx.Exec(`UPDATE parcel_orders SET status = 'delivered', accepted_at = COALESCE(accepted_at, now()), picked_up_at = COALESCE(picked_up_at, now()), delivered_at = COALESCE(delivered_at, now()), updated_at = now() WHERE id = ?`, id).Error; err != nil {
				return err
			}
			settled, err := finance.SettleCompletedParcel(ctx, tx, id)
			if err != nil {
				return err
			}
			if settled != nil && settled.Created && hasDriver {
				if err := tx.Exec(`UPDATE drivers SET total_deliveries = total_deliveries + 1, updated_at = now() WHERE id = ?`, *cur.DriverID).Error; err != nil {
					return err
				}
				if err := tx.Exec(`UPDATE driver_shifts SET total_deliveries = total_deliveries + 1, total_earned = total_earned + ? WHERE driver_id = ? AND ended_at IS NULL`,
					settled.RiderEarning, *cur.DriverID).Error; err != nil {
					return err
				}
			}
		case "cancelled":
			if err := tx.Exec(`UPDATE parcel_orders SET status = 'cancelled', cancelled_at = COALESCE(cancelled_at, now()), cancel_reason = NULLIF(?, ''), updated_at = now() WHERE id = ?`, reason, id).Error; err != nil {
				return err
			}
			if _, err := finance.ReverseParcelSettlement(ctx, tx, id, "parcel cancelled by admin"); err != nil {
				return err
			}
		}
		out = &dispatchBookOutcome{Prev: cur.Status, CustomerID: cur.UserID, DriverID: cur.DriverID, Ref: cur.TrackingCode}
		return nil
	})
	if err != nil {
		return nil, dispatchBookAsErr("update parcel status", err)
	}
	return out, nil
}

func dispatchBookContains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

// ── Notifications ───────────────────────────────────────────────────

func (h *Handler) dispatchBookNotifyStatus(ctx context.Context, eType string, id uuid.UUID, target, reason string, out *dispatchBookOutcome) {
	lbl := dispatchBookLabel2(eType, target)
	ref := out.Ref
	if ref == "" {
		ref = "#" + id.String()[:8]
	}
	noun := map[string][2]string{"order": {"অর্ডার", "order"}, "ride": {"রাইড", "ride"}, "parcel": {"পার্সেল", "parcel"}}[eType]
	title := map[string]string{
		"order":  "অর্ডার স্ট্যাটাস আপডেট | Order Status Update",
		"ride":   "রাইড স্ট্যাটাস আপডেট | Ride Status Update",
		"parcel": "পার্সেল স্ট্যাটাস আপডেট | Parcel Status Update",
	}[eType]
	body := fmt.Sprintf("আপনার %s %s এখন '%s'। | Your %s %s is now '%s'.", noun[0], ref, lbl.BN, noun[1], ref, lbl.EN)
	if target == "cancelled" && reason != "" {
		body += fmt.Sprintf(" কারণ: %s | Reason: %s", reason, reason)
	}
	data := map[string]interface{}{"entity_type": eType, "entity_id": id.String(), "status": target}
	if reason != "" {
		data["cancel_reason"] = reason
	}
	h.sendDispatchNotification(ctx, out.CustomerID, eType+"_update", title, body, data)

	if target == "cancelled" && out.DriverID != nil {
		var du struct {
			UserID uuid.UUID `gorm:"column:user_id"`
		}
		if err := h.db.WithContext(ctx).Raw(`SELECT user_id FROM drivers WHERE id = ?`, *out.DriverID).Scan(&du).Error; err != nil {
			log.Printf("[dispatch] load driver user for cancel notification: %v", err)
			return
		}
		dbody := fmt.Sprintf("%s %s বাতিল হয়েছে। | The %s %s has been cancelled.", noun[0], ref, noun[1], ref)
		if reason != "" {
			dbody += fmt.Sprintf(" কারণ: %s | Reason: %s", reason, reason)
		}
		h.sendDispatchNotification(ctx, du.UserID, eType+"_cancelled",
			fmt.Sprintf("%s বাতিল | %s Cancelled", noun[0], strings.Title(noun[1])), dbody, data) //nolint:staticcheck
	}
}
