package platform

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

// dispatchCoreNoun returns the English / Bangla noun for an entity type.
func dispatchCoreNoun(eType string) (en, bn string) {
	switch eType {
	case "ride":
		return "ride", "রাইড"
	case "parcel":
		return "parcel", "পার্সেল"
	case "service":
		return "service booking", "সার্ভিস বুকিং"
	}
	return "order", "অর্ডার"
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
	en, bn := dispatchCoreNoun(e.Kind)
	ref := dispatchCoreRef(e)

	// The rider is told what to do next, not just that something changed.
	h.sendDispatchNotification(ctx, drv.UserID, e.Kind+"_assigned",
		dispatchCoreBi("New job for you", "আপনার জন্য নতুন কাজ"),
		dispatchCoreBi(
			fmt.Sprintf("Dispatch gave you the %s %s. Open it to see the pickup and drop-off details, then head out.", en, ref),
			fmt.Sprintf("ডিসপ্যাচ আপনাকে %s %s দিয়েছে। Pickup ও ডেলিভারির ঠিকানা দেখতে খুলুন, তারপর রওনা দিন।", bn, ref)),
		dispatchCoreNotifData(e, nil))

	if res.PrevDriver != nil {
		h.dispatchCoreNotifyDriverRemoved(ctx, *res.PrevDriver, e, "reassigned")
	}

	// The customer learns who is coming and where to follow it.
	custEn := fmt.Sprintf("%s will take care of your %s %s. You can follow it live from the %s page.", drv.FullName, en, ref, en)
	custBn := fmt.Sprintf("%s আপনার %s %s পৌঁছে দেবেন। %s পেজ থেকে লাইভ ট্র্যাক করতে পারবেন।", drv.FullName, bn, ref, bn)
	if e.Kind == "ride" {
		custEn = fmt.Sprintf("%s will pick you up for ride %s. Follow the driver live from the ride page.", drv.FullName, ref)
		custBn = fmt.Sprintf("%s আপনাকে নিতে আসছেন (রাইড %s)। রাইড পেজ থেকে ড্রাইভারকে লাইভ দেখুন।", drv.FullName, ref)
	}
	h.sendDispatchNotification(ctx, e.CustomerID, e.Kind+"_update",
		dispatchCoreBi("Your rider is on the way", "আপনার রাইডার ঠিক হয়েছে"),
		dispatchCoreBi(custEn, custBn),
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
	en, bn := dispatchCoreNoun(e.Kind)
	ref := dispatchCoreRef(e)
	h.sendDispatchNotification(ctx, userID, e.Kind+"_unassigned",
		dispatchCoreBi("Job removed", "জব সরানো হয়েছে"),
		dispatchCoreBi(
			fmt.Sprintf("You were removed from the %s %s by dispatch.", en, ref),
			fmt.Sprintf("ডিসপ্যাচ আপনাকে %s %s থেকে সরিয়ে দিয়েছে।", bn, ref)),
		dispatchCoreNotifData(e, map[string]interface{}{"reason": why}))
}

// dispatchCoreNotifyUnassigned tells the previous rider and the customer.
func (h *Handler) dispatchCoreNotifyUnassigned(ctx context.Context, res *dispatchCoreUnassignResult) {
	if res.PrevDriver == nil {
		return
	}
	e := res.Entity
	h.dispatchCoreNotifyDriverRemoved(ctx, *res.PrevDriver, e, "unassigned")
	en, bn := dispatchCoreNoun(e.Kind)
	ref := dispatchCoreRef(e)
	h.sendDispatchNotification(ctx, e.CustomerID, e.Kind+"_update",
		dispatchCoreBi("Finding a new rider", "নতুন রাইডার খোঁজা হচ্ছে"),
		dispatchCoreBi(
			fmt.Sprintf("Your rider was changed for the %s %s. We are finding a new rider for you.", en, ref),
			fmt.Sprintf("আপনার %s %s-এর রাইডার পরিবর্তন হচ্ছে। আমরা নতুন রাইডার খুঁজছি।", bn, ref)),
		dispatchCoreNotifData(e, nil))
}
