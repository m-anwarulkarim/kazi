package platform

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/modules/notification"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

// syncDriverBusyStatus toggles a rider between online and busy from their unfinished workload.
// Offline and suspended riders are never touched (the UPDATE is restricted to online/busy rows).
func (h *Handler) syncDriverBusyStatus(ctx context.Context, driverID uuid.UUID) {
	if driverID == uuid.Nil {
		return
	}
	// Lock the rider row first so the workload count below cannot be stale relative to a concurrent
	// assign/unassign or another sync (each count statement then sees every committed change).
	err := h.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var cur string
		if err := tx.Raw(`SELECT status FROM drivers WHERE id = ? FOR UPDATE`, driverID).Scan(&cur).Error; err != nil {
			return err
		}
		if cur != "online" && cur != "busy" {
			return nil // offline / suspended riders are never touched
		}
		var activeCount int
		if err := tx.Raw(`
			SELECT (
				(SELECT COUNT(*) FROM orders WHERE driver_id = ? AND status NOT IN ('delivered','cancelled','refunded')) +
				(SELECT COUNT(*) FROM ride_trips WHERE driver_id = ? AND status NOT IN ('completed','cancelled')) +
				(SELECT COUNT(*) FROM parcel_orders WHERE driver_id = ? AND status NOT IN ('delivered','cancelled'))
			)::int
		`, driverID, driverID, driverID).Scan(&activeCount).Error; err != nil {
			return err
		}
		var vehicleType string
		_ = tx.Raw(`SELECT COALESCE(vehicle_type, 'bike') FROM drivers WHERE id = ?`, driverID).Scan(&vehicleType).Error
		capCfg := dispatchCoreLoadCapacities(tx)
		maxCap := capCfg.limitFor(vehicleType, "order")
		target := "online"
		if activeCount >= maxCap {
			target = "busy"
		}
		if target == cur {
			return nil
		}
		return tx.Exec(`UPDATE drivers SET status = ?, updated_at = now() WHERE id = ?`, target, driverID).Error
	})
	if err != nil {
		log.Printf("[dispatch] sync driver status %s: %v", driverID, err)
	}
}

func (h *Handler) sendDispatchNotification(ctx context.Context, userID uuid.UUID, notifType, title, body string, data map[string]interface{}) {
	if userID == uuid.Nil {
		return
	}
	if h.notifier != nil {
		h.notifier.Notify(ctx, userID, notifType, title, body, data)
		return
	}
	dataJSON := "{}"
	if data != nil {
		if b, err := json.Marshal(data); err == nil {
			dataJSON = string(b)
		}
	}
	notifID := uuid.New()
	if err := h.db.WithContext(ctx).Exec(`
		INSERT INTO notifications (id, user_id, type, title, body, data, channel, is_read, sent_at, created_at)
		VALUES (?, ?, ?, ?, ?, ?::jsonb, 'in_app', false, now(), now())
	`, notifID, userID, notifType, title, body, dataJSON).Error; err != nil {
		log.Printf("[dispatch] notification insert for %s: %v", userID, err)
	}

	if h.rdb != nil {
		_ = h.rdb.Del(ctx, fmt.Sprintf("notif:unread:%s", userID.String()))
	}

	if h.notifHub != nil {
		h.notifHub.SendNotifMessage(userID, notification.NotifWSMessage{
			Type:      "notification",
			ID:        notifID.String(),
			NotifType: notifType,
			Title:     title,
			Body:      body,
			Data:      json.RawMessage(dataJSON),
			Timestamp: time.Now().UTC().Unix(),
		})
	}
}

type dispatchDriverInfo struct {
	ID            uuid.UUID `gorm:"column:id" json:"id"`
	UserID        uuid.UUID `gorm:"column:user_id" json:"user_id"`
	Status        string    `gorm:"column:status" json:"status"`
	FullName      string    `gorm:"column:full_name" json:"full_name"`
	Phone         string    `gorm:"column:phone" json:"phone"`
	VehicleType   string    `gorm:"column:vehicle_type" json:"vehicle_type"`
	VehicleNumber string    `gorm:"column:vehicle_number" json:"vehicle_number"`
	RatingAvg     float64   `gorm:"column:rating_avg" json:"rating_avg"`
}

// AdminAssignRider assigns a rider to an order/ride/parcel inside one transaction with row locks.
func (h *Handler) AdminAssignRider(w http.ResponseWriter, r *http.Request) {
	var req dispatchCoreAssignReq
	if !dispatchCoreDecode(w, r, &req) {
		return
	}
	eType, entityID, err := dispatchCoreParseEntity(req.EntityType, req.EntityID)
	if err != nil {
		dispatchCoreFail(w, "assign", err)
		return
	}
	driverID, perr := uuid.Parse(strings.TrimSpace(req.DriverID))
	if perr != nil {
		dispatchCoreFail(w, "assign", dispatchCoreErr(http.StatusBadRequest, "invalid_driver_id",
			"Select a valid rider", ""))
		return
	}
	provided, expected, err := dispatchCoreExpected(req.ExpectedDriverID)
	if err != nil {
		dispatchCoreFail(w, "assign", err)
		return
	}
	opts := dispatchCoreAssignOpts{
		ForceOffline:     req.ForceOffline,
		ForceCapacity:    req.ForceCapacity,
		ExpectedProvided: provided,
		Expected:         expected,
		RouteSequence:    req.RouteSequence,
	}

	var res *dispatchCoreAssignResult
	txErr := h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		var e error
		res, e = dispatchCoreAssignTx(tx, eType, entityID, driverID, opts)
		return e
	})
	if txErr != nil {
		dispatchCoreFail(w, "assign", txErr)
		return
	}
	h.dispatchCoreFinishAssign(r, res, "admin.dispatch.assign_rider", nil)

	response.Success(w, http.StatusOK, dispatchCoreBi(
		fmt.Sprintf("Rider %s assigned", res.Driver.FullName),
		""), map[string]interface{}{
		"entity_type":        eType,
		"entity_id":          entityID,
		"driver":             dispatchCoreDriverPayload(res.Driver),
		"previous_driver_id": res.PrevDriver,
		"route_sequence":     res.RouteSequence,
		"chained":            res.Chained,
	})
}

// AdminUpdateOrderRouteSequence updates route_sequence on an active order so Admin can reorder chained stops ↑/↓.
func (h *Handler) AdminUpdateOrderRouteSequence(w http.ResponseWriter, r *http.Request) {
	orderID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid order ID")
		return
	}
	var req struct {
		RouteSequence int `json:"route_sequence"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.RouteSequence < 0 {
		response.Error(w, http.StatusBadRequest, "Valid non-negative route_sequence is required")
		return
	}
	res := h.db.WithContext(r.Context()).Exec(
		`UPDATE orders SET route_sequence = ?, updated_at = NOW() WHERE id = ? AND archived_at IS NULL`,
		req.RouteSequence, orderID,
	)
	if res.Error != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to update route sequence")
		return
	}
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Order not found")
		return
	}
	response.Success(w, http.StatusOK, "Route sequence updated", map[string]interface{}{
		"order_id":       orderID,
		"route_sequence": req.RouteSequence,
	})
}

// dispatchCoreFinishAssign syncs workload statuses, sends notifications and audits (all after commit).
func (h *Handler) dispatchCoreFinishAssign(r *http.Request, res *dispatchCoreAssignResult, action string, extra map[string]interface{}) {
	ctx := r.Context()
	h.syncDriverBusyStatus(ctx, res.Driver.ID)
	if res.PrevDriver != nil && *res.PrevDriver != res.Driver.ID {
		h.syncDriverBusyStatus(ctx, *res.PrevDriver)
	}
	h.dispatchCoreNotifyAssigned(ctx, res)
	payload := map[string]interface{}{
		"entity_type":        res.Entity.Kind,
		"entity_id":          res.Entity.ID,
		"driver_id":          res.Driver.ID,
		"driver_name":        res.Driver.FullName,
		"driver_status":      res.Driver.Status,
		"previous_driver_id": res.PrevDriver,
	}
	for k, v := range extra {
		payload[k] = v
	}
	h.writeAudit(r, action, res.Entity.Kind, res.Entity.ID.String(), payload)
}

// AdminAutoAssignRider assigns the nearest eligible rider (fresh GPS, compatible vehicle, spare capacity).
func (h *Handler) AdminAutoAssignRider(w http.ResponseWriter, r *http.Request) {
	var req struct {
		EntityType string `json:"entity_type"`
		EntityID   string `json:"entity_id"`
	}
	if !dispatchCoreDecode(w, r, &req) {
		return
	}
	eType, entityID, err := dispatchCoreParseEntity(req.EntityType, req.EntityID)
	if err != nil {
		dispatchCoreFail(w, "auto-assign", err)
		return
	}
	var res *dispatchCoreAutoResult
	txErr := h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		var e error
		res, e = dispatchCoreAutoAssignTx(tx, eType, entityID)
		return e
	})
	if txErr != nil {
		dispatchCoreFail(w, "auto-assign", txErr)
		return
	}
	if res.FallbackToAdmin {
		h.writeAudit(r, "admin.dispatch.auto_assign_fallback", eType, entityID.String(), map[string]interface{}{
			"cascade_tier": res.CascadeTier,
			"reason":       res.FallbackReason,
		})
		if h.rdb != nil {
			var adminIDs []uuid.UUID
			_ = h.db.WithContext(r.Context()).Raw(`SELECT id FROM users WHERE role IN ('admin', 'super_admin') AND deleted_at IS NULL`).Scan(&adminIDs).Error
			for _, aid := range adminIDs {
				notification.PublishRealtime(r.Context(), h.rdb, aid, notification.NotifWSMessage{
					Type:      "notification",
					NotifType: "dispatch_admin_fallback",
					Title:     "Manual Dispatch Required",
					Body:      fmt.Sprintf("Order %s escalated to Dispatch Center: %s", entityID.String()[:8], res.FallbackReason),
					Timestamp: time.Now().UTC().Unix(),
				})
			}
		}
		response.Success(w, http.StatusOK, "Escalated to Admin Dispatch Center for manual assignment", map[string]interface{}{
			"entity_type":       eType,
			"entity_id":         entityID,
			"driver":            nil,
			"cascade_tier":      res.CascadeTier,
			"fallback_to_admin": true,
			"fallback_reason":   res.FallbackReason,
		})
		return
	}
	var distance *float64
	if res.DistanceKm != nil {
		v := math.Round(*res.DistanceKm*100) / 100
		distance = &v
	}
	h.dispatchCoreFinishAssign(r, &res.dispatchCoreAssignResult, "admin.dispatch.auto_assign",
		map[string]interface{}{
			"distance_km":       distance,
			"cascade_tier":      res.CascadeTier,
			"is_pre_assignment": res.IsPreAssignment,
		})

	msg := fmt.Sprintf("Rider %s auto-assigned", res.Driver.FullName)
	if res.IsPreAssignment {
		msg = fmt.Sprintf("Rider %s pre-assigned (finishing current delivery)", res.Driver.FullName)
	}
	response.Success(w, http.StatusOK, dispatchCoreBi(msg, ""), map[string]interface{}{
		"entity_type":        eType,
		"entity_id":          entityID,
		"driver":             dispatchCoreDriverPayload(res.Driver),
		"previous_driver_id": nil,
		"distance_km":        distance,
		"cascade_tier":       res.CascadeTier,
		"is_pre_assignment":  res.IsPreAssignment,
		"fallback_to_admin":  false,
	})
}

// AdminUnassignRider removes the rider from a booking, refusing to disturb trips already under way.
func (h *Handler) AdminUnassignRider(w http.ResponseWriter, r *http.Request) {
	var req struct {
		EntityType string `json:"entity_type"`
		EntityID   string `json:"entity_id"`
		Force      bool   `json:"force"`
		Reason     string `json:"reason"`
	}
	if !dispatchCoreDecode(w, r, &req) {
		return
	}
	eType, entityID, err := dispatchCoreParseEntity(req.EntityType, req.EntityID)
	if err != nil {
		dispatchCoreFail(w, "unassign", err)
		return
	}
	reason := strings.TrimSpace(req.Reason)
	if rs := []rune(reason); len(rs) > 300 {
		reason = string(rs[:300])
	}
	adminID := middleware.GetUserID(r)

	ctx := r.Context()
	var res *dispatchCoreUnassignResult
	txErr := h.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var e error
		res, e = dispatchCoreUnassignTx(tx, eType, entityID, req.Force, adminID, reason)
		return e
	})
	if txErr != nil {
		dispatchCoreFail(w, "unassign", txErr)
		return
	}
	if res.PrevDriver != nil {
		h.syncDriverBusyStatus(ctx, *res.PrevDriver)
		h.dispatchCoreNotifyUnassigned(ctx, res)
		h.writeAudit(r, "admin.dispatch.unassign_rider", eType, entityID.String(), map[string]interface{}{
			"entity_type":        eType,
			"entity_id":          entityID,
			"previous_driver_id": res.PrevDriver,
			"reason":             reason,
			"forced":             res.ForcedBack,
		})
	}
	response.Success(w, http.StatusOK, dispatchCoreBi("Rider removed", ""), map[string]interface{}{
		"entity_type":        eType,
		"entity_id":          entityID,
		"previous_driver_id": res.PrevDriver,
	})
}
