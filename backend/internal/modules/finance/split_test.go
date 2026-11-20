package finance

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

func sums(lines []Line) (d, c int64) {
	for _, l := range lines {
		if l.Direction == DirDebit {
			d += l.Amount
		} else {
			c += l.Amount
		}
	}
	return
}

func mustBalanced(t *testing.T, lines []Line) {
	t.Helper()
	e := Entry{Type: "t", IdempotencyKey: "k", Lines: lines}
	if _, err := e.normalize(); err != nil {
		d, c := sums(lines)
		t.Fatalf("not balanced: %v (D=%d C=%d)", err, d, c)
	}
}

var (
	mID = uuid.New()
	dID = uuid.New()
	oID = uuid.New()
)

func TestOrderSplit_TaxInclusive_Wallet(t *testing.T) {
	// Real shape from a live order: subtotal 36000 incl. VAT 1714, delivery 3000, service 500 => 39500.
	in := OrderInput{Subtotal: 36000, DeliveryFee: 3000, ServiceFee: 500, Tax: 1714, Total: 39500, HasDriver: true}
	sp := computeOrderSplit(in, DefaultConfig(), 1500)

	if !sp.TaxInclusive || sp.TaxPayable != 1714 {
		t.Fatalf("expected inclusive tax carved out, got %+v", sp)
	}
	if sp.Base != 36000-1714 {
		t.Fatalf("commission base must exclude tax, got %d", sp.Base)
	}
	if sp.Commission != mulBP(34286, 1500) || sp.MerchantNet != sp.Base-sp.Commission {
		t.Fatalf("bad commission/net: %+v", sp)
	}
	// Rider guaranteed 8000 vs fee 3000 => 5000 platform subsidy.
	if sp.RiderDeliveryPay != 8000 || sp.Subsidy != 5000 {
		t.Fatalf("expected subsidy 5000, got %+v", sp)
	}
	if sp.Residual != 0 {
		t.Fatalf("residual should be zero, got %d", sp.Residual)
	}
	lines := orderLines(sp, oID, mID, &dID, false)
	mustBalanced(t, lines)

	// Platform net = commission + service fee - subsidy.
	var rev int64
	for _, l := range lines {
		switch {
		case l.Account == AccRevenueCommission || l.Account == AccRevenueFees:
			rev += l.Amount
		case l.Account == AccSubsidy:
			rev -= l.Amount
		}
	}
	if want := sp.Commission + 500 - 5000; rev != want {
		t.Fatalf("platform net %d want %d", rev, want)
	}
}

func TestOrderSplit_TaxExclusive_TipToRider(t *testing.T) {
	in := OrderInput{Subtotal: 50000, DeliveryFee: 9000, ServiceFee: 500, Tax: 2500, Tip: 1000, Total: 50000 + 9000 + 500 + 2500 + 1000, HasDriver: true}
	sp := computeOrderSplit(in, DefaultConfig(), 1500)
	if sp.TaxInclusive {
		t.Fatalf("tax added on top must not be carved from subtotal")
	}
	if sp.Base != 50000 {
		t.Fatalf("base should be full subtotal, got %d", sp.Base)
	}
	if sp.RiderTip != 1000 {
		t.Fatalf("tip must go 100%% to the rider")
	}
	if sp.Subsidy != 0 || sp.RiderDeliveryPay != 9000 {
		t.Fatalf("no subsidy when fee >= guarantee: %+v", sp)
	}
	mustBalanced(t, orderLines(sp, oID, mID, &dID, false))
}

func TestOrderSplit_TipNeverGoesToMerchant(t *testing.T) {
	in := OrderInput{Subtotal: 10000, DeliveryFee: 8000, Tip: 3000, Total: 21000, HasDriver: true}
	sp := computeOrderSplit(in, DefaultConfig(), 2000)
	if sp.Base != 10000 || sp.Commission != 2000 || sp.MerchantNet != 8000 {
		t.Fatalf("commission/net must ignore delivery fee and tip: %+v", sp)
	}
	lines := orderLines(sp, oID, mID, &dID, false)
	for _, l := range lines {
		if l.Account == AccMerchantPayable && l.Amount != 8000 {
			t.Fatalf("merchant credited %d", l.Amount)
		}
	}
	mustBalanced(t, lines)
}

func TestOrderSplit_PlatformFundedDiscount(t *testing.T) {
	in := OrderInput{Subtotal: 40000, DeliveryFee: 8000, ServiceFee: 500, Discount: 5000, Total: 40000 + 8000 + 500 - 5000, HasDriver: true}
	sp := computeOrderSplit(in, DefaultConfig(), 1500)
	if sp.PromoExpense != 5000 || sp.Base != 40000 {
		t.Fatalf("platform-funded promo: %+v", sp)
	}
	if sp.Residual != 0 {
		t.Fatalf("residual %d", sp.Residual)
	}
	mustBalanced(t, orderLines(sp, oID, mID, &dID, false))
}

func TestOrderSplit_MerchantFundedDiscount(t *testing.T) {
	cfg := DefaultConfig()
	cfg.DiscountFundedBy = "merchant"
	in := OrderInput{Subtotal: 40000, DeliveryFee: 8000, Discount: 5000, Total: 43000, HasDriver: true}
	sp := computeOrderSplit(in, cfg, 1500)
	if sp.PromoExpense != 0 || sp.Base != 35000 {
		t.Fatalf("merchant-funded discount reduces the commission base: %+v", sp)
	}
	mustBalanced(t, orderLines(sp, oID, mID, &dID, false))
}

func TestOrderSplit_COD_CashLiability(t *testing.T) {
	in := OrderInput{Subtotal: 30000, DeliveryFee: 6000, ServiceFee: 500, Total: 36500, HasDriver: true}
	sp := computeOrderSplit(in, DefaultConfig(), 1500)
	lines := orderLines(sp, oID, mID, &dID, true)
	mustBalanced(t, lines)
	found := false
	for _, l := range lines {
		if l.Account == AccRiderCashLiab && l.Direction == DirDebit && l.Amount == 36500 && *l.OwnerID == dID {
			found = true
		}
		if l.Account == AccCustomerClearing {
			t.Fatalf("COD must not touch customer clearing")
		}
	}
	if !found {
		t.Fatalf("COD must book the full amount as rider cash liability")
	}
}

func TestOrderSplit_NoRider_3PL(t *testing.T) {
	in := OrderInput{Subtotal: 20000, DeliveryFee: 6000, Tip: 500, Total: 26500, HasDriver: false}
	sp := computeOrderSplit(in, DefaultConfig(), 1500)
	if sp.RiderDeliveryPay != 0 || sp.Subsidy != 0 || sp.TipHeld != 500 || sp.DeliveryMargin != 6000 {
		t.Fatalf("no-rider split wrong: %+v", sp)
	}
	lines := orderLines(sp, oID, mID, nil, true)
	mustBalanced(t, lines)
	for _, l := range lines {
		if l.Account == AccRiderPayable && l.Amount > 0 {
			t.Fatalf("no rider payable expected")
		}
		if l.Account == AccRiderCashLiab && l.Amount > 0 {
			t.Fatalf("no rider => cod_receivable, not rider cash liability")
		}
	}
}

func TestOrderSplit_DeliveryShare(t *testing.T) {
	cfg := DefaultConfig()
	cfg.RiderDeliverySharePct = 80
	cfg.RiderMinDeliveryPay = 0
	in := OrderInput{Subtotal: 20000, DeliveryFee: 10001, Total: 30001, HasDriver: true}
	sp := computeOrderSplit(in, cfg, 1500)
	if sp.RiderDeliveryPay != 8000 || sp.DeliveryMargin != 2001 {
		t.Fatalf("share split wrong: %+v", sp)
	}
	mustBalanced(t, orderLines(sp, oID, mID, &dID, false))
}

func TestRounding_HalfUp_NoPaisaLost(t *testing.T) {
	cases := []struct{ base, bp, want int64 }{
		{1, 1500, 0}, {3, 1500, 0}, {4, 1500, 1}, {33333, 1500, 5000}, {10001, 1250, 1250}, {0, 1500, 0},
	}
	for _, c := range cases {
		if got := mulBP(c.base, c.bp); got != c.want {
			t.Errorf("mulBP(%d,%d)=%d want %d", c.base, c.bp, got, c.want)
		}
	}
	for base := int64(1); base < 5000; base += 7 {
		in := OrderInput{Subtotal: base, DeliveryFee: 3333, ServiceFee: 77, Total: base + 3333 + 77, HasDriver: true}
		sp := computeOrderSplit(in, DefaultConfig(), 1575)
		if sp.Residual != 0 {
			t.Fatalf("base=%d residual=%d", base, sp.Residual)
		}
		mustBalanced(t, orderLines(sp, oID, mID, &dID, false))
	}
}

func TestResidualAbsorbsInconsistentTotals(t *testing.T) {
	// Total that does not match the components must still post a balanced entry.
	in := OrderInput{Subtotal: 10000, DeliveryFee: 3000, Total: 14000, HasDriver: true}
	sp := computeOrderSplit(in, DefaultConfig(), 1500)
	if sp.Residual == 0 {
		t.Fatalf("expected a non-zero residual")
	}
	mustBalanced(t, orderLines(sp, oID, mID, &dID, false))

	in.Total = 9000
	sp = computeOrderSplit(in, DefaultConfig(), 1500)
	mustBalanced(t, orderLines(sp, oID, mID, &dID, false))
}

func TestRideSplit(t *testing.T) {
	cfg := DefaultConfig()
	sp := computeRideSplit(25050, cfg)
	if sp.Commission != 3758 || sp.RiderPay != 25050-3758 {
		t.Fatalf("ride split: %+v", sp)
	}
	mustBalanced(t, rideLines(sp, dID, false))

	cash := rideLines(sp, dID, true)
	mustBalanced(t, cash)
	if cash[0].Account != AccRiderCashLiab || cash[0].Amount != 25050 {
		t.Fatalf("cash ride must book the fare as rider cash liability: %+v", cash[0])
	}
}

func TestReversalMirrorsBalanced(t *testing.T) {
	in := OrderInput{Subtotal: 36000, DeliveryFee: 3000, ServiceFee: 500, Tax: 1714, Tip: 500, Total: 40000, HasDriver: true}
	sp := computeOrderSplit(in, DefaultConfig(), 1500)
	orig := orderLines(sp, oID, mID, &dID, true)
	var rev []Line
	for _, l := range orig {
		d := DirDebit
		if l.Direction == DirDebit {
			d = DirCredit
		}
		rev = append(rev, Line{Account: l.Account, OwnerID: l.OwnerID, Direction: d, Amount: l.Amount})
	}
	mustBalanced(t, rev)
	// Net effect of entry + reversal is zero on every account.
	net := map[Account]int64{}
	for _, l := range append(orig, rev...) {
		if l.Direction == DirDebit {
			net[l.Account] += l.Amount
		} else {
			net[l.Account] -= l.Amount
		}
	}
	for a, v := range net {
		if v != 0 {
			t.Fatalf("account %s net %d after reversal", a, v)
		}
	}
}

func TestEntryValidation(t *testing.T) {
	bad := Entry{Type: "t", IdempotencyKey: "k", Lines: []Line{
		Dr(AccPlatformCash, nil, 100, ""), Cr(AccTaxPayable, nil, 90, ""),
	}}
	if _, err := bad.normalize(); !errors.Is(err, ErrUnbalanced) {
		t.Fatalf("want ErrUnbalanced, got %v", err)
	}
	empty := Entry{Type: "t", IdempotencyKey: "k", Lines: []Line{Dr(AccPlatformCash, nil, 0, "")}}
	if _, err := empty.normalize(); !errors.Is(err, ErrEmptyEntry) {
		t.Fatalf("want ErrEmptyEntry, got %v", err)
	}
	unknown := Entry{Type: "t", IdempotencyKey: "k", Lines: []Line{Dr("bogus", nil, 1, ""), Cr(AccTaxPayable, nil, 1, "")}}
	if _, err := unknown.normalize(); err == nil {
		t.Fatalf("unknown account must be rejected")
	}
	neg := Entry{Type: "t", IdempotencyKey: "k", Lines: []Line{Dr(AccPlatformCash, nil, -1, ""), Cr(AccTaxPayable, nil, 1, "")}}
	if _, err := neg.normalize(); err == nil {
		t.Fatalf("negative amount must be rejected")
	}
	zero := Entry{Type: "t", IdempotencyKey: "k", Lines: []Line{
		Dr(AccPlatformCash, nil, 5, ""), Cr(AccTaxPayable, nil, 5, ""), Cr(AccRevenueFees, nil, 0, ""),
	}}
	if total, err := zero.normalize(); err != nil || total != 5 || len(zero.Lines) != 2 {
		t.Fatalf("zero lines must be dropped: total=%d err=%v lines=%d", total, err, len(zero.Lines))
	}
}

func TestBPConversion(t *testing.T) {
	if bpFromPct(15) != 1500 || bpFromPct(12.5) != 1250 || bpFromPct(-3) != 0 || bpFromPct(250) != 10000 {
		t.Fatalf("bpFromPct wrong")
	}
}
