package platform

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

// dispatchCoreNoun returns the English noun for an entity type.
func dispatchCoreNoun(eType string) (en, bn string) {
	switch eType {
	case "ride":
		return "ride", ""
	case "parcel":
		return "parcel", ""
	case "service":
		return "service booking", ""
	}
	return "order", ""
}

func dispatchCoreRef(e *dispatchCoreEntity) string {
	if e.Label != "" {
		return e.Label
	}
	return e.ID.String()[:8]
}

func dispatchCoreNotifData(e *dispatchCoreEntity, extra map[string]interface{}) map[string]interface{} {
	d := map[string]interface{}{"entity_type": e.Kind, "entity_id": e.ID.String(), "ref": dispatchCoreRef(e)}
	for k, v := range extra {
		d[k] = v
	}
	return d
}

// dispatchCoreNotifyAssigned tells the new rider, the previous rider (if replaced) and the customer.
// Every text is "<English>"; raw status codes are never shown.
func (h *Handler) dispatchCoreNotifyAssigned(ctx context.Context, res *dispatchCoreAssignResult) {
	if res.Unchanged {
		return
	}
	e, drv := res.Entity, res.Driver
	en, _ := dispatchCoreNoun(e.Kind)
	ref := dispatchCoreRef(e)

	// The rider is told what to do next, not just that something changed.
	if res.Chained && e.Kind == "order" {
		stopNum := res.RouteSequence
		if stopNum <= 0 {
			stopNum = res.ActiveCountBefore + 1
		}
		h.sendDispatchNotification(ctx, drv.UserID, "order_chained",
			dispatchCoreBi("New Stop Added to Your Route (+1)", ""),
			dispatchCoreBi(
				fmt.Sprintf("Dispatch chained order %s as Stop #%d on your active route. Check your map for the updated multi-stop path.", ref, stopNum),
				""),
			dispatchCoreNotifData(e, map[string]interface{}{
				"chained":        true,
				"route_sequence": stopNum,
				"stop_number":    stopNum,
			}))
	} else {
		h.sendDispatchNotification(ctx, drv.UserID, e.Kind+"_assigned",
			dispatchCoreBi("New job for you", ""),
			dispatchCoreBi(
				fmt.Sprintf("Dispatch gave you the %s %s. Open it to see the pickup and drop-off details, then head out.", en, ref),
				""),
			dispatchCoreNotifData(e, map[string]interface{}{
				"route_sequence": res.RouteSequence,
			}))
	}

	if res.PrevDriver != nil {
		h.dispatchCoreNotifyDriverRemoved(ctx, *res.PrevDriver, e, "reassigned")
	}

	// The customer learns who is coming and where to follow it.
	custEn := fmt.Sprintf("%s will take care of your %s %s. You can follow it live from the %s page.", drv.FullName, en, ref, en)
	if e.Kind == "ride" {
		custEn = fmt.Sprintf("%s will pick you up for ride %s. Follow the driver live from the ride page.", drv.FullName, ref)
	}
	h.sendDispatchNotification(ctx, e.CustomerID, e.Kind+"_update",
		dispatchCoreBi("Your rider is on the way", ""),
		dispatchCoreBi(custEn, ""),
		dispatchCoreNotifData(e, map[string]interface{}{"driver_name": drv.FullName, "driver_phone": drv.Phone}))
}

// dispatchCoreNotifyDriverRemoved tells a rider the job was taken away from them.
func (h *Handler) dispatchCoreNotifyDriverRemoved(ctx context.Context, driverID uuid.UUID, e *dispatchCoreEntity, why string) {
	var row struct {
		UserID uuid.UUID `gorm:"column:user_id"`
	}
	if err := h.db.WithContext(ctx).Raw(`SELECT user_id FROM drivers WHERE id = ?`, driverID).Scan(&row).Error; err != nil || row.UserID == uuid.Nil {
		return
	}
	userID := row.UserID
	en, _ := dispatchCoreNoun(e.Kind)
	ref := dispatchCoreRef(e)
	h.sendDispatchNotification(ctx, userID, e.Kind+"_unassigned",
		dispatchCoreBi("Job removed", ""),
		dispatchCoreBi(
			fmt.Sprintf("You were removed from the %s %s by dispatch.", en, ref),
			""),
		dispatchCoreNotifData(e, map[string]interface{}{"reason": why}))
}

// dispatchCoreNotifyUnassigned tells the previous rider and the customer.
func (h *Handler) dispatchCoreNotifyUnassigned(ctx context.Context, res *dispatchCoreUnassignResult) {
	if res.PrevDriver == nil {
		return
	}
	e := res.Entity
	h.dispatchCoreNotifyDriverRemoved(ctx, *res.PrevDriver, e, "unassigned")
	en, _ := dispatchCoreNoun(e.Kind)
	ref := dispatchCoreRef(e)
	h.sendDispatchNotification(ctx, e.CustomerID, e.Kind+"_update",
		dispatchCoreBi("Finding a new rider", ""),
		dispatchCoreBi(
			fmt.Sprintf("Your rider was changed for the %s %s. We are finding a new rider for you.", en, ref),
			""),
		dispatchCoreNotifData(e, nil))
}
