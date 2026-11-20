package order

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Integration tests against a real schema. Run with:
//
//	DISPATCH_TEST_DSN="host=localhost port=55435 user=postgres password=tmp dbname=kazi_test sslmode=disable" \
//	  go test ./internal/modules/order/ -run OrderFix -v
const (
	fixMerchantID = "b0000000-0000-0000-0000-000000000003" // Pizza Palace
	fixProductID  = "e0000000-0000-0000-0000-000000000011" // 550 BDT
)

type fixEnv struct {
	t        *testing.T
	db       *gorm.DB
	svc      *orderService
	ctx      context.Context
	merchant uuid.UUID
	owner    uuid.UUID
	userIDs  []uuid.UUID
	orderIDs []uuid.UUID
}

func newFixEnv(t *testing.T) *fixEnv {
	dsn := os.Getenv("DISPATCH_TEST_DSN")
	if dsn == "" {
		t.Skip("DISPATCH_TEST_DSN not set")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatalf("db: %v", err)
	}
	e := &fixEnv{t: t, db: db, ctx: context.Background(), merchant: uuid.MustParse(fixMerchantID)}
	e.svc = NewOrderService(NewOrderRepository(db), db, nil).(*orderService)
	var ownerRow struct{ UserID uuid.UUID }
	if err := db.Raw(`SELECT user_id FROM merchants WHERE id = ?`, e.merchant).Scan(&ownerRow).Error; err != nil || ownerRow.UserID == uuid.Nil {
		t.Fatalf("merchant owner: %v", err)
	}
	e.owner = ownerRow.UserID
	// Remember and restore merchant flags we flip.
	var orig struct {
		Busy bool
		Auto bool
	}
	db.Raw(`SELECT is_busy AS busy, auto_accept_orders AS auto FROM merchants WHERE id = ?`, e.merchant).Scan(&orig)
	t.Cleanup(func() {
		db.Exec(`UPDATE merchants SET is_busy = ?, auto_accept_orders = ? WHERE id = ?`, orig.Busy, orig.Auto, e.merchant)
		e.cleanup()
	})
	return e
}

func (e *fixEnv) exec(sql string, args ...interface{}) {
	e.t.Helper()
	if err := e.db.Exec(sql, args...).Error; err != nil {
		e.t.Fatalf("exec %.70s: %v", sql, err)
	}
}

func (e *fixEnv) cleanup() {
	d := e.db
	for _, id := range e.orderIDs {
		d.Exec(`DELETE FROM fin_journal_lines WHERE entry_id IN (SELECT id FROM fin_journal_entries WHERE order_id = ?)`, id)
		d.Exec(`DELETE FROM fin_journal_entries WHERE order_id = ?`, id)
		d.Exec(`DELETE FROM merchant_commission_ledger WHERE order_id = ?`, id)
		d.Exec(`DELETE FROM order_status_history WHERE order_id = ?`, id)
		d.Exec(`DELETE FROM order_items WHERE order_id = ?`, id)
		d.Exec(`DELETE FROM orders WHERE id = ?`, id)
	}
	for _, id := range e.userIDs {
		d.Exec(`DELETE FROM wallets WHERE user_id = ?`, id)
		d.Exec(`DELETE FROM users WHERE id = ?`, id)
	}
	d.Exec(`DELETE FROM system_settings WHERE key = 'order-settings.auto_cancel_minutes' AND description = 'orderfix-test'`)
}

func (e *fixEnv) customer() uuid.UUID {
	id := uuid.New()
	e.exec(`INSERT INTO users (id, phone, full_name, role) VALUES (?, ?, 'OrderFix Test', 'customer')`,
		id, fmt.Sprintf("+8801%09d", rand.Intn(1_000_000_000)))
	e.userIDs = append(e.userIDs, id)
	return id
}

func (e *fixEnv) place(orderType string) (*models.Order, error) {
	e.t.Helper()
	cust := e.customer()
	req := &CreateOrderRequest{
		MerchantID:      e.merchant,
		OrderType:       orderType,
		PaymentMethod:   "cod",
		DeliveryAddress: "Test address",
		DeliveryLat:     23.7461,
		DeliveryLng:     90.3742,
		Items:           []OrderItemRequest{{ProductID: uuid.MustParse(fixProductID), ItemName: "Test", Quantity: 1}},
	}
	o, err := e.svc.CreateOrder(e.ctx, cust, req, "", "orderfix-test")
	if o != nil {
		e.orderIDs = append(e.orderIDs, o.ID)
	}
	return o, err
}

func (e *fixEnv) must(orderType string) *models.Order {
	e.t.Helper()
	o, err := e.place(orderType)
	if err != nil {
		e.t.Fatalf("place %s order: %v", orderType, err)
	}
	return o
}

func (e *fixEnv) status(id uuid.UUID) string {
	var s string
	e.db.Raw(`SELECT status FROM orders WHERE id = ?`, id).Scan(&s)
	return s
}

func (e *fixEnv) historyCount(id uuid.UUID, status string) int64 {
	var n int64
	e.db.Raw(`SELECT COUNT(*) FROM order_status_history WHERE order_id = ? AND status = ?`, id, status).Scan(&n)
	return n
}

// merchantStep validates through the real permission path and applies the status as the merchant owner.
func (e *fixEnv) merchantStep(id uuid.UUID, to string) error {
	if err := e.svc.CanUpdateOrderStatus(e.ctx, e.owner, "merchant", id, to); err != nil {
		return err
	}
	return e.svc.UpdateStatus(e.ctx, id, to, &e.owner, "")
}

func TestOrderFixPickupCompletedByMerchant(t *testing.T) {
	for _, ty := range []string{OrderTypePickup, OrderTypeDineIn} {
		t.Run(ty, func(t *testing.T) {
			e := newFixEnv(t)
			e.exec(`UPDATE merchants SET auto_accept_orders = false, is_busy = false WHERE id = ?`, e.merchant)
			o := e.must(ty)
			if o.Status != StatusPending {
				t.Fatalf("new %s order should be pending, got %s", ty, o.Status)
			}
			if err := e.merchantStep(o.ID, StatusDelivered); err == nil {
				t.Fatal("cannot complete a pending order")
			}
			for _, st := range []string{StatusConfirmed, StatusPreparing, StatusReady} {
				if err := e.merchantStep(o.ID, st); err != nil {
					t.Fatalf("-> %s: %v", st, err)
				}
			}
			if err := e.merchantStep(o.ID, StatusPickedUp); err == nil {
				t.Fatal("pickup order must not offer picked_up")
			}
			if err := e.merchantStep(o.ID, StatusDelivered); err != nil {
				t.Fatalf("ready -> delivered (collected) must work without a rider: %v", err)
			}
			if got := e.status(o.ID); got != StatusDelivered {
				t.Fatalf("status = %s", got)
			}
			var row struct {
				DeliveredAt   *time.Time
				PaymentStatus string
				DriverID      *uuid.UUID
			}
			e.db.Raw(`SELECT delivered_at, payment_status, driver_id FROM orders WHERE id = ?`, o.ID).Scan(&row)
			if row.DeliveredAt == nil || row.PaymentStatus != PaymentStatusPaid || row.DriverID != nil {
				t.Fatalf("delivered_at/payment/driver wrong: %+v", row)
			}
			if n := e.historyCount(o.ID, StatusDelivered); n != 1 {
				t.Fatalf("expected 1 delivered history row, got %d", n)
			}
			var entries int64
			e.db.Raw(`SELECT COUNT(*) FROM fin_journal_entries WHERE idempotency_key = ?`, "order_settle:"+o.ID.String()).Scan(&entries)
			if entries != 1 {
				t.Fatalf("finance settlement missing for rider-less order (entries=%d)", entries)
			}
			var ledger int64
			e.db.Raw(`SELECT COUNT(*) FROM merchant_commission_ledger WHERE order_id = ?`, o.ID).Scan(&ledger)
			if ledger != 1 {
				t.Fatalf("merchant commission ledger row missing (rows=%d)", ledger)
			}
			if err := e.merchantStep(o.ID, StatusCancelled); err == nil {
				t.Fatal("delivered order must stay final")
			}
		})
	}
}

func TestOrderFixAdminCanCompletePickupFromReady(t *testing.T) {
	e := newFixEnv(t)
	e.exec(`UPDATE merchants SET auto_accept_orders = false WHERE id = ?`, e.merchant)
	o := e.must(OrderTypePickup)
	for _, st := range []string{StatusConfirmed, StatusPreparing, StatusReady} {
		if err := e.merchantStep(o.ID, st); err != nil {
			t.Fatal(err)
		}
	}
	if err := e.svc.AdminUpdateStatus(e.ctx, o.ID, StatusPickedUp, nil, "", false); err == nil {
		t.Fatal("admin must not push a pickup order to picked_up")
	}
	if err := e.svc.AdminUpdateStatus(e.ctx, o.ID, StatusDelivered, nil, "", false); err != nil {
		t.Fatalf("admin collected: %v", err)
	}
}

func TestOrderFixAutoAccept(t *testing.T) {
	e := newFixEnv(t)

	e.exec(`UPDATE merchants SET auto_accept_orders = false WHERE id = ?`, e.merchant)
	manual := e.must(OrderTypePickup)
	if manual.Status != StatusPending || e.status(manual.ID) != StatusPending {
		t.Fatalf("non-auto merchant order must stay pending, got %s / %s", manual.Status, e.status(manual.ID))
	}

	e.exec(`UPDATE merchants SET auto_accept_orders = true WHERE id = ?`, e.merchant)
	auto := e.must(OrderTypePickup)
	if auto.Status != StatusConfirmed || e.status(auto.ID) != StatusConfirmed {
		t.Fatalf("auto-accept order must be confirmed right after creation, got %s / %s", auto.Status, e.status(auto.ID))
	}
	var conf *time.Time
	e.db.Raw(`SELECT confirmed_at FROM orders WHERE id = ?`, auto.ID).Scan(&conf)
	if conf == nil {
		t.Fatal("confirmed_at not set")
	}
	if n := e.historyCount(auto.ID, StatusConfirmed); n != 1 {
		t.Fatalf("expected one confirmed history row, got %d", n)
	}
	var sys int64
	e.db.Raw(`SELECT COUNT(*) FROM order_status_history WHERE order_id = ? AND status = 'confirmed' AND changed_by IS NULL`, auto.ID).Scan(&sys)
	if sys != 1 {
		t.Fatal("auto-accept must be recorded as a system actor (NULL changed_by)")
	}

	// Idempotent: running again changes nothing, and never moves an advanced order backwards.
	e.svc.autoAcceptNewOrder(e.ctx, auto)
	if n := e.historyCount(auto.ID, StatusConfirmed); n != 1 {
		t.Fatalf("auto-accept not idempotent, confirmed rows=%d", n)
	}
	if err := e.merchantStep(auto.ID, StatusPreparing); err != nil {
		t.Fatal(err)
	}
	stale := *auto
	stale.Status = StatusPending
	e.svc.autoAcceptNewOrder(e.ctx, &stale)
	if got := e.status(auto.ID); got != StatusPreparing {
		t.Fatalf("auto-accept moved an advanced order backwards: %s", got)
	}
}

type failingStatusRepo struct{ OrderRepository }

func (failingStatusRepo) UpdateStatus(context.Context, uuid.UUID, string, *uuid.UUID, string) error {
	return errors.New("simulated failure")
}

func TestOrderFixAutoAcceptFailureDoesNotFailCheckout(t *testing.T) {
	e := newFixEnv(t)
	e.exec(`UPDATE merchants SET auto_accept_orders = true WHERE id = ?`, e.merchant)
	e.svc.repo = failingStatusRepo{e.svc.repo}
	o, err := e.place(OrderTypePickup)
	if err != nil || o == nil {
		t.Fatalf("checkout must succeed even if auto-accept fails: %v", err)
	}
	if got := e.status(o.ID); got != StatusPending {
		t.Fatalf("order should remain pending after failed auto-accept, got %s", got)
	}
}

func TestOrderFixBusyETA(t *testing.T) {
	e := newFixEnv(t)
	e.exec(`UPDATE merchants SET auto_accept_orders = false, is_busy = false WHERE id = ?`, e.merchant)
	normal := e.must(OrderTypePickup)
	nresp := []OrderResponse{*ToOrderResponse(normal)}
	e.svc.DecorateCustomerETA(e.ctx, nresp)
	if nresp[0].EtaExtraMinutes != 0 {
		t.Fatalf("non-busy extra = %d", nresp[0].EtaExtraMinutes)
	}
	base := nresp[0].PrepTimeMinutes

	e.exec(`UPDATE merchants SET is_busy = true WHERE id = ?`, e.merchant)
	// a busy merchant remains orderable (rush mode only slows the ETA)
	busyOrder, err := e.place(OrderTypePickup)
	if err != nil {
		t.Fatalf("busy merchant must still accept orders: %v", err)
	}
	bresp := []OrderResponse{*ToOrderResponse(busyOrder)}
	e.svc.DecorateCustomerETA(e.ctx, bresp)
	if bresp[0].EtaExtraMinutes != 15 || bresp[0].PrepTimeMinutes != base+15 {
		t.Fatalf("busy ETA: extra=%d prep=%d want 15 / %d", bresp[0].EtaExtraMinutes, bresp[0].PrepTimeMinutes, base+15)
	}

	// finished orders are not slowed
	done := []OrderResponse{{RestaurantID: fixMerchantID, Status: StatusDelivered, PrepTimeMinutes: 25}}
	e.svc.DecorateCustomerETA(e.ctx, done)
	if done[0].EtaExtraMinutes != 0 || done[0].PrepTimeMinutes != 25 {
		t.Fatalf("delivered order must not get +15: %+v", done[0])
	}

	// quote exposes the surcharge too
	cust := e.customer()
	q, err := e.svc.QuoteOrder(e.ctx, cust, &CreateOrderRequest{
		MerchantID: e.merchant, OrderType: OrderTypePickup, PaymentMethod: "cod", DeliveryLat: 23.7461, DeliveryLng: 90.3742,
		Items: []OrderItemRequest{{ProductID: uuid.MustParse(fixProductID), ItemName: "Test", Quantity: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !q.MerchantBusy || q.EtaExtraMinutes != 15 || !q.Deliverable {
		t.Fatalf("quote busy fields: busy=%v extra=%d deliverable=%v reason=%q", q.MerchantBusy, q.EtaExtraMinutes, q.Deliverable, q.Reason)
	}
}

func TestOrderFixMerchantListFields(t *testing.T) {
	e := newFixEnv(t)
	e.exec(`UPDATE merchants SET auto_accept_orders = false, is_busy = false WHERE id = ?`, e.merchant)
	pending := e.must(OrderTypePickup)
	moving := e.must(OrderTypeDelivery)
	if err := e.merchantStep(moving.ID, StatusConfirmed); err != nil {
		t.Fatal(err)
	}

	setMinutes := func(v string) {
		e.exec(`INSERT INTO system_settings (key, value, setting_group, description) VALUES ('order-settings.auto_cancel_minutes', ?, 'order-settings', 'orderfix-test')
			ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value`, v)
	}
	// restore any pre-existing value at the end
	var prev *string
	e.db.Raw(`SELECT value FROM system_settings WHERE key = 'order-settings.auto_cancel_minutes'`).Scan(&prev)
	t.Cleanup(func() {
		if prev != nil {
			e.db.Exec(`UPDATE system_settings SET value = ? WHERE key = 'order-settings.auto_cancel_minutes'`, *prev)
		}
	})

	fetch := func() map[uuid.UUID]OrderResponse {
		orders, err := e.svc.GetMerchantAllOrders(e.ctx, e.merchant, nil, 200, 0)
		if err != nil {
			t.Fatal(err)
		}
		list := ToOrderResponseList(orders)
		e.svc.DecorateMerchantOrders(e.ctx, orders, list)
		out := map[uuid.UUID]OrderResponse{}
		for _, r := range list {
			out[uuid.MustParse(r.ID)] = r
		}
		return out
	}

	setMinutes("20")
	got := fetch()
	p := got[pending.ID]
	if p.OrderType != OrderTypePickup || p.RequiresRider {
		t.Fatalf("pickup list item: type=%q requires_rider=%v", p.OrderType, p.RequiresRider)
	}
	if p.AutoCancelAt == nil {
		t.Fatal("pending order must carry auto_cancel_at")
	}
	at, err := time.Parse(time.RFC3339, *p.AutoCancelAt)
	if err != nil {
		t.Fatal(err)
	}
	var created time.Time
	e.db.Raw(`SELECT created_at FROM orders WHERE id = ?`, pending.ID).Scan(&created)
	if d := at.Sub(created.UTC()); d < 20*time.Minute-time.Second || d > 20*time.Minute+time.Second {
		t.Fatalf("auto_cancel_at - created_at = %v, want 20m", d)
	}
	m := got[moving.ID]
	if !m.RequiresRider || m.AutoCancelAt != nil {
		t.Fatalf("confirmed delivery order: requires_rider=%v auto_cancel_at=%v", m.RequiresRider, m.AutoCancelAt)
	}

	setMinutes("0")
	if got := fetch(); got[pending.ID].AutoCancelAt != nil {
		t.Fatal("auto_cancel_at must be null when the setting is 0")
	}
}

func TestOrderFixPricingByOrderType(t *testing.T) {
	e := newFixEnv(t)
	e.exec(`UPDATE merchants SET auto_accept_orders = false, is_busy = false WHERE id = ?`, e.merchant)
	cust := e.customer()
	req := func(ty string, priority bool) *CreateOrderRequest {
		return &CreateOrderRequest{
			MerchantID: e.merchant, OrderType: ty, PaymentMethod: "cod", IsPriority: priority,
			DeliveryAddress: "Test address", DeliveryLat: 23.7461, DeliveryLng: 90.3742,
			Items: []OrderItemRequest{{ProductID: uuid.MustParse(fixProductID), ItemName: "Test", Quantity: 1}},
		}
	}
	del, err := e.svc.QuoteOrder(e.ctx, cust, req(OrderTypeDelivery, true))
	if err != nil {
		t.Fatal(err)
	}
	if del.DeliveryFee <= 0 || del.PriorityFee <= 0 {
		t.Fatalf("delivery order must be charged delivery + priority fee: %+v", del)
	}
	for _, ty := range []string{OrderTypePickup, OrderTypeDineIn} {
		q, err := e.svc.QuoteOrder(e.ctx, cust, req(ty, true))
		if err != nil {
			t.Fatal(err)
		}
		if q.DeliveryFee != 0 || q.PriorityFee != 0 {
			t.Fatalf("%s: delivery=%d priority=%d, want 0/0", ty, q.DeliveryFee, q.PriorityFee)
		}
		if q.ServiceFee != del.ServiceFee || q.Subtotal != del.Subtotal || q.Tax != del.Tax {
			t.Fatalf("%s: service fee/subtotal/tax must match delivery: %+v vs %+v", ty, q, del)
		}
		if want := del.Total - del.DeliveryFee - del.PriorityFee; q.Total != want {
			t.Fatalf("%s: total=%d want %d", ty, q.Total, want)
		}
		// checkout agrees with the quote and stores the same amounts
		o, err := e.place(ty)
		if err != nil {
			t.Fatal(err)
		}
		var row struct{ DeliveryFee, TotalAmount int64 }
		e.db.Raw(`SELECT delivery_fee, total_amount FROM orders WHERE id = ?`, o.ID).Scan(&row)
		if row.DeliveryFee != 0 || row.TotalAmount != q.Total {
			t.Fatalf("%s: stored delivery=%d total=%d, quote total=%d", ty, row.DeliveryFee, row.TotalAmount, q.Total)
		}
	}
}

// paymentSuccessHook mimics what the payment module does right after a gateway marks the order paid.
func (e *fixEnv) paymentSuccessHook(id uuid.UUID) {
	e.t.Helper()
	e.exec(`UPDATE orders SET payment_status = 'paid' WHERE id = ?`, id)
	if err := e.svc.AutoAcceptIfEligible(e.ctx, id); err != nil {
		e.t.Fatal(err)
	}
}

func TestOrderFixAutoAcceptAfterOnlinePayment(t *testing.T) {
	for _, auto := range []bool{true, false} {
		t.Run(fmt.Sprintf("auto=%v", auto), func(t *testing.T) {
			e := newFixEnv(t)
			e.exec(`UPDATE merchants SET auto_accept_orders = ? WHERE id = ?`, auto, e.merchant)
			cust := e.customer()
			o, err := e.svc.CreateOrder(e.ctx, cust, &CreateOrderRequest{
				MerchantID: e.merchant, OrderType: OrderTypePickup, PaymentMethod: "bkash",
				DeliveryAddress: "Test address", DeliveryLat: 23.7461, DeliveryLng: 90.3742,
				Items: []OrderItemRequest{{ProductID: uuid.MustParse(fixProductID), ItemName: "Test", Quantity: 1}},
			}, "", "orderfix-test")
			if err != nil {
				t.Fatalf("bkash order: %v", err)
			}
			e.orderIDs = append(e.orderIDs, o.ID)
			if got := e.status(o.ID); got != StatusPending {
				t.Fatalf("unpaid online order must stay pending, got %s", got)
			}
			// idempotent while still unpaid
			if err := e.svc.AutoAcceptIfEligible(e.ctx, o.ID); err != nil || e.status(o.ID) != StatusPending {
				t.Fatalf("unpaid order must not be accepted (err=%v status=%s)", err, e.status(o.ID))
			}
			e.paymentSuccessHook(o.ID)
			e.paymentSuccessHook(o.ID) // twice is safe
			want := StatusPending
			if auto {
				want = StatusConfirmed
			}
			if got := e.status(o.ID); got != want {
				t.Fatalf("after payment: status=%s want %s", got, want)
			}
			var sys, all int64
			e.db.Raw(`SELECT COUNT(*) FROM order_status_history WHERE order_id = ? AND status = 'confirmed'`, o.ID).Scan(&all)
			e.db.Raw(`SELECT COUNT(*) FROM order_status_history WHERE order_id = ? AND status = 'confirmed' AND changed_by IS NULL`, o.ID).Scan(&sys)
			if auto && (all != 1 || sys != 1) {
				t.Fatalf("expected exactly one system-actor confirmed row, got all=%d system=%d", all, sys)
			}
			if !auto && all != 0 {
				t.Fatalf("normal merchant must have no confirmed row, got %d", all)
			}
		})
	}
}
