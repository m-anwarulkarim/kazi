package order

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

// orderFixBusyExtraMinutes is the rush-mode surcharge on the customer ETA while a merchant is busy.
const orderFixBusyExtraMinutes = 15

// orderFixAutoCancelAt returns created_at (or the scheduled slot, exactly as the auto-cancel sweep
// times it) + minutes for pending orders; nil when disabled or the order is not pending.
func orderFixAutoCancelAt(o *models.Order, minutes int64) *time.Time {
	if o == nil || minutes <= 0 || o.Status != StatusPending {
		return nil
	}
	anchor := o.CreatedAt
	if o.ScheduledAt != nil {
		anchor = *o.ScheduledAt
	}
	t := anchor.UTC().Add(time.Duration(minutes) * time.Minute)
	return &t
}

// DecorateMerchantOrders adds the merchant-facing lifecycle fields (requires_rider, auto_cancel_at) to
// list, which must be index-aligned with orders.
func (s *orderService) DecorateMerchantOrders(ctx context.Context, orders []models.Order, list []OrderResponse) {
	minutes := s.getSettingInt64(ctx, "order-settings", "auto_cancel_minutes", 15)
	for i := range list {
		if i >= len(orders) {
			break
		}
		list[i].RequiresRider = orderFixRequiresRider(orders[i].OrderType)
		if t := orderFixAutoCancelAt(&orders[i], minutes); t != nil {
			str := t.Format(time.RFC3339)
			list[i].AutoCancelAt = &str
		} else {
			list[i].AutoCancelAt = nil
		}
	}
}

// orderFixBusyMerchants returns the subset of merchant ids that are currently busy.
func orderFixBusyMerchants(ctx context.Context, s *orderService, ids []uuid.UUID) map[uuid.UUID]bool {
	out := map[uuid.UUID]bool{}
	if s.db == nil || len(ids) == 0 {
		return out
	}
	var busy []uuid.UUID
	if err := s.db.WithContext(ctx).Raw(
		`SELECT id FROM merchants WHERE id IN ? AND is_busy = true AND deleted_at IS NULL`, ids).Scan(&busy).Error; err != nil {
		log.Printf("[order] busy lookup failed: %v", err)
		return out
	}
	for _, id := range busy {
		out[id] = true
	}
	return out
}

// DecorateCustomerETA adds the busy-mode surcharge to the customer-facing prep ETA of orders that are
// still being prepared: eta_extra_minutes is 15 (else 0) and prep_time_minutes grows by the same.
func (s *orderService) DecorateCustomerETA(ctx context.Context, list []OrderResponse) {
	var ids []uuid.UUID
	seen := map[uuid.UUID]bool{}
	for i := range list {
		if !orderFixETAApplies(list[i].Status) {
			continue
		}
		if id, err := uuid.Parse(list[i].RestaurantID); err == nil && !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	busy := orderFixBusyMerchants(ctx, s, ids)
	for i := range list {
		list[i].EtaExtraMinutes = 0
		if !orderFixETAApplies(list[i].Status) {
			continue
		}
		if id, err := uuid.Parse(list[i].RestaurantID); err == nil && busy[id] {
			list[i].EtaExtraMinutes = orderFixBusyExtraMinutes
			list[i].PrepTimeMinutes += orderFixBusyExtraMinutes
		}
	}
}

func orderFixETAApplies(status string) bool {
	switch status {
	case StatusPending, StatusConfirmed, StatusPreparing:
		return true
	}
	return false
}

// orderFixAutoAcceptEligible decides whether a freshly created order may be auto-accepted: it must be
// pending and either not need an online payment, or already be paid.
func orderFixAutoAcceptEligible(o *models.Order) bool {
	if o == nil || o.Status != StatusPending {
		return false
	}
	if o.PaymentStatus == PaymentStatusPaid {
		return true
	}
	pm := ""
	if o.PaymentMethod != nil {
		pm = strings.ToLower(strings.TrimSpace(*o.PaymentMethod))
	}
	return pm == "" || pm == PaymentMethodCOD
}

// autoAcceptNewOrder moves a just-created order pending -> confirmed through the normal lifecycle
// (UpdateStatus: row lock, history row, confirmed_at, events) as the system actor when the merchant has
// auto_accept_orders on. It never returns an error and never panics: checkout must not fail because of it.
// Safe to call repeatedly: it only acts on orders that are still pending.
func (s *orderService) autoAcceptNewOrder(ctx context.Context, o *models.Order) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("[order] auto-accept panic for order %v: %v", o.ID, r)
		}
	}()
	if s.db == nil || o == nil {
		return
	}
	bg, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()

	var m struct {
		AutoAccept bool `gorm:"column:auto_accept_orders"`
	}
	if err := s.db.WithContext(bg).Raw(
		`SELECT COALESCE(auto_accept_orders, false) AS auto_accept_orders FROM merchants WHERE id = ? AND deleted_at IS NULL`,
		o.MerchantID).Scan(&m).Error; err != nil {
		log.Printf("[order] auto-accept lookup failed for order %s: %v", o.ID, err)
		return
	}
	if !m.AutoAccept {
		return
	}
	// Re-read so a merchant/system that already moved the order is never moved backwards.
	cur, err := s.repo.FindByID(bg, o.ID)
	if err != nil || cur == nil {
		log.Printf("[order] auto-accept re-read failed for order %s: %v", o.ID, err)
		return
	}
	if !orderFixAutoAcceptEligible(cur) {
		return
	}
	if err := s.UpdateStatus(bg, o.ID, StatusConfirmed, nil, "Auto-accepted by merchant setting"); err != nil {
		log.Printf("[order] auto-accept failed for order %s: %v", o.ID, err)
		return
	}
	now := time.Now().UTC()
	o.Status = StatusConfirmed
	o.ConfirmedAt = &now
}

// orderFixListError logs the real cause and returns a bilingual generic message (no DB text to clients).
func orderFixListError(w http.ResponseWriter, err error) {
	log.Printf("[order] list orders failed: %v", err)
	response.Error(w, http.StatusInternalServerError, "অর্ডার লোড করা যায়নি | Could not load orders")
}

// AutoAcceptIfEligible applies the merchant's auto-accept setting to an existing order, e.g. right after an
// online payment succeeds. Idempotent and safe for any merchant/order: it only moves pending, payable orders of
// auto-accept merchants to confirmed (system actor) and otherwise does nothing. Accept failures are logged.
func (s *orderService) AutoAcceptIfEligible(ctx context.Context, orderID uuid.UUID) error {
	if s.db == nil {
		return nil
	}
	o, err := s.repo.FindByID(ctx, orderID)
	if err != nil || o == nil {
		return errors.New("order not found")
	}
	s.autoAcceptNewOrder(ctx, o)
	return nil
}

// ErrAwaitingPayment is returned when merchant/staff attempts to confirm/cook/ready an unpaid online order.
var ErrAwaitingPayment = errors.New("Waiting for the customer's online payment — you can start cooking once it is paid | গ্রাহকের অনলাইন পেমেন্টের অপেক্ষায় — পেমেন্ট হলে রান্না শুরু করুন")

// orderFixIsUnpaidOnline reports whether an order is an online order awaiting payment in an active status.
func orderFixIsUnpaidOnline(paymentStatus string, paymentMethod *string, status string) bool {
	ps := strings.ToLower(strings.TrimSpace(paymentStatus))
	if ps == "paid" {
		return false
	}
	pm := ""
	if paymentMethod != nil {
		pm = strings.ToLower(strings.TrimSpace(*paymentMethod))
	}
	if pm == "" || pm == "cod" || pm == "cash" {
		return false
	}
	st := strings.ToLower(strings.TrimSpace(status))
	switch st {
	case StatusPending, StatusConfirmed, StatusPreparing, StatusReady:
		return true
	default:
		return false
	}
}
