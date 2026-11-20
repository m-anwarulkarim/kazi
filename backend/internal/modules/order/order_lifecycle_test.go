package order

import (
	"testing"
	"time"

	"github.com/kazi/delivery-platform/internal/models"
)

type ruleCase struct {
	orderType string
	actor     statusActor
	from, to  string
	hasRider  bool
	allowed   bool
}

func TestStateMachineByOrderTypeAndActor(t *testing.T) {
	cases := []ruleCase{
		// delivery: unchanged behaviour
		{OrderTypeDelivery, actorMerchant, StatusReady, StatusPickedUp, true, true},
		{OrderTypeDelivery, actorMerchant, StatusReady, StatusPickedUp, false, false},
		{OrderTypeDelivery, actorMerchant, StatusReady, StatusDelivered, true, false},
		{OrderTypeDelivery, actorAdmin, StatusReady, StatusDelivered, true, true},
		{OrderTypeDelivery, actorAdmin, StatusReady, StatusDelivered, false, false},
		{OrderTypeDelivery, actorAdmin, StatusOnTheWay, StatusDelivered, true, true},
		{OrderTypeDelivery, actorDriver, StatusPickedUp, StatusOnTheWay, true, true},
		{OrderTypeDelivery, actorDriver, StatusOnTheWay, StatusDelivered, true, false},
		// scheduled and unknown/empty types behave as delivery
		{OrderTypeScheduled, actorMerchant, StatusReady, StatusDelivered, true, false},
		{"", actorMerchant, StatusReady, StatusDelivered, false, false},
		{"", actorMerchant, StatusReady, StatusPickedUp, false, false},
		// pickup and dine-in: no rider ever needed
		{OrderTypePickup, actorMerchant, StatusReady, StatusDelivered, false, true},
		{OrderTypeDineIn, actorMerchant, StatusReady, StatusDelivered, false, true},
		{OrderTypePickup, actorAdmin, StatusReady, StatusDelivered, false, true},
		{OrderTypeDineIn, actorAdmin, StatusReady, StatusDelivered, false, true},
		{OrderTypePickup, actorMerchant, StatusPending, StatusConfirmed, false, true},
		{OrderTypePickup, actorMerchant, StatusConfirmed, StatusPreparing, false, true},
		{OrderTypePickup, actorMerchant, StatusPreparing, StatusReady, false, true},
		{OrderTypePickup, actorMerchant, StatusPending, StatusCancelled, false, true},
		{OrderTypePickup, actorAdmin, StatusDelivered, StatusRefunded, false, true},
		// ...but they never go through the rider legs, and cannot skip ahead
		{OrderTypePickup, actorMerchant, StatusReady, StatusPickedUp, false, false},
		{OrderTypePickup, actorMerchant, StatusReady, StatusOnTheWay, false, false},
		{OrderTypeDineIn, actorAdmin, StatusReady, StatusPickedUp, false, false},
		{OrderTypeDineIn, actorAdmin, StatusConfirmed, StatusOnTheWay, false, false},
		{OrderTypePickup, actorMerchant, StatusPreparing, StatusDelivered, false, false},
		{OrderTypePickup, actorMerchant, StatusPending, StatusDelivered, false, false},
		{OrderTypePickup, actorAdmin, StatusConfirmed, StatusDelivered, false, false},
		{OrderTypePickup, actorDriver, StatusReady, StatusDelivered, true, false},
		{OrderTypePickup, actorDriver, StatusPickedUp, StatusOnTheWay, true, false},
		// terminal orders stay frozen for every type
		{OrderTypePickup, actorMerchant, StatusDelivered, StatusCancelled, false, false},
		{OrderTypePickup, actorAdmin, StatusCancelled, StatusReady, false, false},
		{OrderTypeDineIn, actorMerchant, StatusReady, StatusReady, false, false},
	}
	for _, c := range cases {
		err := validateStatusTransitionFor(c.actor, c.orderType, c.from, c.to, c.hasRider)
		if (err == nil) != c.allowed {
			t.Errorf("type=%q actor=%s %s->%s rider=%v: allowed=%v, got err=%v", c.orderType, actorNames[c.actor], c.from, c.to, c.hasRider, c.allowed, err)
		}
	}
}

func TestLegacyValidateIsDeliverySemantics(t *testing.T) {
	if err := validateStatusTransition(actorMerchant, StatusReady, StatusDelivered, true); err == nil {
		t.Fatal("legacy validateStatusTransition must keep delivery rules (merchant cannot deliver)")
	}
}

func TestOrderRequiresRider(t *testing.T) {
	want := map[string]bool{
		OrderTypeDelivery: true, OrderTypeScheduled: true, "": true, "food": true,
		OrderTypePickup: false, OrderTypeDineIn: false, " Pickup ": false, "DINE_IN": false,
	}
	for ty, w := range want {
		if got := orderFixRequiresRider(ty); got != w {
			t.Errorf("orderFixRequiresRider(%q)=%v want %v", ty, got, w)
		}
	}
	if !ToOrderResponse(&models.Order{OrderType: OrderTypeDelivery}).RequiresRider || ToOrderResponse(&models.Order{OrderType: OrderTypePickup}).RequiresRider {
		t.Fatal("requires_rider mapping wrong")
	}
}

func TestAutoCancelAtMath(t *testing.T) {
	created := time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC)
	o := &models.Order{Status: StatusPending}
	o.CreatedAt = created
	if got := orderFixAutoCancelAt(o, 15); got == nil || !got.Equal(created.Add(15*time.Minute)) {
		t.Fatalf("pending +15 = %v", got)
	}
	if orderFixAutoCancelAt(o, 0) != nil || orderFixAutoCancelAt(o, -5) != nil {
		t.Fatal("disabled setting must give nil")
	}
	o.Status = StatusConfirmed
	if orderFixAutoCancelAt(o, 15) != nil {
		t.Fatal("non-pending orders have no auto-cancel")
	}
	o.Status = StatusPending
	slot := created.Add(2 * time.Hour)
	o.ScheduledAt = &slot
	if got := orderFixAutoCancelAt(o, 10); got == nil || !got.Equal(slot.Add(10*time.Minute)) {
		t.Fatalf("scheduled orders are timed from the slot like the sweep, got %v", got)
	}
}

func TestAutoAcceptEligibility(t *testing.T) {
	cod, bkash := "cod", "bkash"
	cases := []struct {
		o    models.Order
		want bool
	}{
		{models.Order{Status: StatusPending, PaymentMethod: &cod, PaymentStatus: PaymentStatusPending}, true},
		{models.Order{Status: StatusPending, PaymentMethod: &bkash, PaymentStatus: PaymentStatusPending}, false},
		{models.Order{Status: StatusPending, PaymentMethod: &bkash, PaymentStatus: PaymentStatusPaid}, true},
		{models.Order{Status: StatusConfirmed, PaymentMethod: &cod}, false},
		{models.Order{Status: StatusCancelled, PaymentMethod: &cod}, false},
	}
	for i, c := range cases {
		if got := orderFixAutoAcceptEligible(&c.o); got != c.want {
			t.Errorf("case %d: got %v want %v", i, got, c.want)
		}
	}
	if orderFixAutoAcceptEligible(nil) {
		t.Fatal("nil order is never eligible")
	}
}

func TestAssemblePriceByOrderType(t *testing.T) {
	// mirrors priceOrder: rider-less types carry no delivery / priority fee; everything else is identical.
	base := priceInputs{Subtotal: 55000, ServiceFee: 500, Tip: 0, Discount: 1000, VATPercent: 5, TaxInclusive: true}
	for _, c := range []struct {
		ty   string
		want int64
	}{
		{OrderTypeDelivery, 55000 + 3000 + 2500 + 500 - 1000},
		{OrderTypeScheduled, 55000 + 3000 + 2500 + 500 - 1000},
		{OrderTypePickup, 55000 + 500 - 1000},
		{OrderTypeDineIn, 55000 + 500 - 1000},
	} {
		in := base
		if orderFixRequiresRider(c.ty) {
			in.DeliveryFee, in.PriorityFee = 3000, 2500
		}
		if got := assemblePrice(in).Total; got != c.want {
			t.Errorf("%s total=%d want %d", c.ty, got, c.want)
		}
	}
}
