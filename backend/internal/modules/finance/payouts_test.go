package finance

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func TestRequiredApprovals(t *testing.T) {
	cfg := DefaultConfig()
	cases := []struct {
		amount int64
		want   int
	}{
		{5000, 1},
		{cfg.PayoutDualApprovalThreshold, 1},
		{cfg.PayoutDualApprovalThreshold + 1, 2},
		{50_000_000, 2},
	}
	for _, c := range cases {
		if got := RequiredApprovals(c.amount, cfg); got != c.want {
			t.Fatalf("amount %d: got %d want %d", c.amount, got, c.want)
		}
	}
	cfg.PayoutDualApprovalThreshold = 0
	if RequiredApprovals(99_999_999, cfg) != 1 {
		t.Fatal("threshold 0 disables dual approval")
	}
}

func TestPayoutFee(t *testing.T) {
	if got := PayoutFee("bkash", 100000, 1.5); got != 1500 {
		t.Fatalf("bkash fee = %d", got)
	}
	if got := PayoutFee("NAGAD", 100000, 1.5); got != 1500 {
		t.Fatalf("nagad fee = %d", got)
	}
	for _, m := range []string{"bank", "wallet"} {
		if PayoutFee(m, 100000, 1.5) != 0 {
			t.Fatalf("%s must be free", m)
		}
	}
	if PayoutFee("bkash", 100000, 0) != 0 {
		t.Fatal("0% fee")
	}
}

func TestComputeRiderBalances_CashNettingAndDeposit(t *testing.T) {
	// earned 1000, nothing requested, holds 300 cash: 700 withdrawable, 300 netted.
	b := ComputeRiderBalances(100000, 0, 0, 30000)
	if b.Available != 70000 || b.CashNetted != 30000 || b.DepositNeeded != 0 {
		t.Fatalf("netting: %+v", b)
	}
	// cash exceeds unpaid earnings: nothing withdrawable, rider must deposit the difference.
	b = ComputeRiderBalances(100000, 20000, 30000, 80000)
	if b.Gross != 50000 || b.Available != 0 || b.DepositNeeded != 30000 {
		t.Fatalf("liability > payable: %+v", b)
	}
	// never negative even with inconsistent inputs.
	b = ComputeRiderBalances(1000, 5000, 5000, 0)
	if b.Available < 0 || b.Gross < 0 {
		t.Fatalf("negative balance: %+v", b)
	}
}

func TestRiderWithdrawalBlock(t *testing.T) {
	b := ComputeRiderBalances(100000, 20000, 30000, 80000)
	pe := RiderWithdrawalBlock(b, 5000)
	if pe == nil || pe.Code != "cash_deposit_required" {
		t.Fatalf("expected deposit required, got %+v", pe)
	}
	if pe.Extra["deposit_required"].(int64) != 30000 {
		t.Fatalf("deposit extra: %+v", pe.Extra)
	}
	ok := ComputeRiderBalances(100000, 0, 0, 0)
	if RiderWithdrawalBlock(ok, 100000) != nil {
		t.Fatal("full balance must be withdrawable")
	}
	if pe := RiderWithdrawalBlock(ok, 100001); pe == nil || pe.Code != "insufficient_balance" {
		t.Fatalf("expected insufficient, got %+v", pe)
	}
}

func TestDeriveMerchantBalances(t *testing.T) {
	cfg := DefaultConfig()
	cfg.MerchantReservePct = 10

	// Plain: 100000 earned, 20000 paid, 10000 held; recent 50000 -> reserve 5000.
	b := &MerchantBalances{LedgerNet: 100000, PaidOut: 20000, Held: 10000}
	deriveMerchantBalances(b, 50000, 60000, cfg)
	if b.Signed != 70000 || b.Reserve != 5000 || b.Available != 65000 {
		t.Fatalf("plain: %+v", b)
	}
	// settled-only view: 60000 settled - 20000 - 10000 - 5000 = 25000 (below instant balance).
	if b.SettledAvailable != 25000 {
		t.Fatalf("settled available = %d", b.SettledAvailable)
	}

	// Refund after payout: ledger dropped below what was paid out -> clawback, nothing withdrawable.
	b = &MerchantBalances{LedgerNet: 30000, PaidOut: 50000}
	deriveMerchantBalances(b, 0, 30000, cfg)
	if b.ClawbackDue != 20000 || b.Available != 0 || b.SettledAvailable != 0 {
		t.Fatalf("clawback: %+v", b)
	}
	// New earnings first pay the clawback down.
	b.LedgerNet += 15000
	deriveMerchantBalances(b, 15000, 30000, cfg)
	if b.ClawbackDue != 5000 || b.Available != 0 {
		t.Fatalf("after partial recovery: %+v", b)
	}

	// Balances never go negative whatever the inputs.
	b = &MerchantBalances{LedgerNet: 0, PaidOut: 1, Held: 1}
	deriveMerchantBalances(b, -5, -5, cfg)
	if b.Available < 0 || b.SettledAvailable < 0 {
		t.Fatalf("negative: %+v", b)
	}
}

func TestMerchantWithdrawalBlock(t *testing.T) {
	cfg := DefaultConfig()
	b := &MerchantBalances{LedgerNet: 100000, Cycle: "weekly", CycleStart: time.Now()}
	deriveMerchantBalances(b, 0, 40000, cfg) // only 40000 is from closed cycles

	if MerchantWithdrawalBlock(b, 100000, true) != nil {
		t.Fatal("instant wallet payout may use the whole balance")
	}
	if pe := MerchantWithdrawalBlock(b, 80000, false); pe == nil || pe.Code != "settlement_cycle_open" {
		t.Fatalf("bank payout beyond settled income: %+v", pe)
	}
	if MerchantWithdrawalBlock(b, 40000, false) != nil {
		t.Fatal("settled income is withdrawable via bank")
	}
	if pe := MerchantWithdrawalBlock(b, 200000, true); pe == nil || pe.Code != "insufficient_balance" {
		t.Fatalf("over balance: %+v", pe)
	}
	claw := &MerchantBalances{LedgerNet: 10000, PaidOut: 30000}
	deriveMerchantBalances(claw, 0, 10000, cfg)
	if pe := MerchantWithdrawalBlock(claw, 5000, true); pe == nil || pe.Code != "clawback_due" {
		t.Fatalf("clawback block: %+v", pe)
	}
}

func TestCycleStart(t *testing.T) {
	// Wed 2026-11-18 15:00 BST
	now := time.Date(2026, 11, 18, 15, 0, 0, 0, bst)
	weekly := CycleStart(now, "weekly").In(bst)
	if weekly.Weekday() != time.Monday || weekly.Day() != 16 || weekly.Hour() != 0 {
		t.Fatalf("weekly cycle start: %v", weekly)
	}
	daily := CycleStart(now, "daily").In(bst)
	if daily.Day() != 18 || daily.Hour() != 0 {
		t.Fatalf("daily cycle start: %v", daily)
	}
	// Monday itself starts its own cycle.
	mon := time.Date(2026, 11, 16, 9, 0, 0, 0, bst)
	if CycleStart(mon, "weekly").In(bst).Day() != 16 {
		t.Fatal("Monday starts the cycle")
	}
	// Sunday belongs to the previous Monday.
	sun := time.Date(2026, 11, 22, 23, 0, 0, 0, bst)
	if CycleStart(sun, "weekly").In(bst).Day() != 16 {
		t.Fatal("Sunday belongs to the Monday cycle")
	}
}

func TestParseStatementRange(t *testing.T) {
	now := time.Date(2026, 11, 18, 15, 0, 0, 0, bst)
	from, to := ParseStatementRange("2026-11-01", "2026-11-10", now)
	if !from.Before(to) || to.Sub(from) != 10*24*time.Hour {
		t.Fatalf("range %v - %v", from, to)
	}
	from, to = ParseStatementRange("", "", now)
	if to.Sub(from) != 7*24*time.Hour {
		t.Fatalf("default range %v", to.Sub(from))
	}
	from, to = ParseStatementRange("2020-01-01", "2026-11-10", now)
	if to.Sub(from) > 366*24*time.Hour {
		t.Fatal("range must be capped")
	}
	from, to = ParseStatementRange("2026-11-10", "2026-11-01", now)
	if !from.Before(to) {
		t.Fatal("inverted range must be repaired")
	}
}

// ── Database tests (rolled back; need KAZI_TEST_DB_DSN) ─────────────────────

func payoutTestOwner(t *testing.T, db *gorm.DB) uuid.UUID {
	t.Helper()
	id := firstID(db, `SELECT id FROM drivers LIMIT 1`)
	if id == uuid.Nil {
		t.Skip("no driver in test database")
	}
	return id
}

func TestIntegration_PayoutHoldReleaseCompleteFee(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	owner := payoutTestOwner(t, db)

	err := db.Transaction(func(tx *gorm.DB) error {
		holdOnly := uuid.New()
		before, _ := AccountBalance(ctx, tx, AccPayoutsClearing, &owner)
		if err := PostPayoutHold(ctx, tx, KindRider, owner, holdOnly, 10000); err != nil {
			t.Fatalf("hold: %v", err)
		}
		if err := PostPayoutHold(ctx, tx, KindRider, owner, holdOnly, 10000); err != nil { // idempotent
			t.Fatalf("hold replay: %v", err)
		}
		d, c, n := journalTotals(t, tx, payoutKey("hold", KindRider, holdOnly))
		if d != 10000 || c != 10000 || n != 2 {
			t.Fatalf("hold lines d=%d c=%d n=%d", d, c, n)
		}

		if err := PostPayoutRelease(ctx, tx, KindRider, owner, holdOnly, "test"); err != nil {
			t.Fatalf("release: %v", err)
		}
		if err := PostPayoutRelease(ctx, tx, KindRider, owner, holdOnly, "test"); err != nil {
			t.Fatalf("release replay: %v", err)
		}
		after, _ := AccountBalance(ctx, tx, AccPayoutsClearing, &owner)
		if after != before {
			t.Fatalf("hold+release must net to zero: before=%d after=%d", before, after)
		}

		// Releasing a payout that never had a hold is a harmless no-op.
		if err := PostPayoutRelease(ctx, tx, KindRider, owner, uuid.New(), "legacy"); err != nil {
			t.Fatalf("release legacy: %v", err)
		}

		// Complete with an MFS fee: cash out = amount - fee, fee is platform revenue.
		done := uuid.New()
		feeBefore, _ := AccountBalance(ctx, tx, AccRevenuePayoutFees, nil)
		cashBefore, _ := AccountBalance(ctx, tx, AccPlatformCash, nil)
		if err := PostPayoutHold(ctx, tx, KindRider, owner, done, 100000); err != nil {
			t.Fatal(err)
		}
		if err := PostPayoutComplete(ctx, tx, KindRider, owner, done, 100000, 1500); err != nil {
			t.Fatalf("complete: %v", err)
		}
		if err := PostPayoutComplete(ctx, tx, KindRider, owner, done, 100000, 1500); err != nil {
			t.Fatalf("complete replay: %v", err)
		}
		d, c, _ = journalTotals(t, tx, payoutKey("complete", KindRider, done))
		if d != c || d != 100000 {
			t.Fatalf("complete entry unbalanced d=%d c=%d", d, c)
		}
		feeAfter, _ := AccountBalance(ctx, tx, AccRevenuePayoutFees, nil)
		cashAfter, _ := AccountBalance(ctx, tx, AccPlatformCash, nil)
		if feeAfter-feeBefore != 1500 {
			t.Fatalf("fee revenue delta = %d", feeAfter-feeBefore)
		}
		if cashAfter-cashBefore != -(100000 - 1500) { // platform_cash is debit-normal, so cash out is negative
			t.Fatalf("cash delta = %d", cashAfter-cashBefore)
		}
		if err := PostPayoutComplete(ctx, tx, KindRider, owner, uuid.New(), 100, 200); err == nil {
			t.Fatal("fee above amount must be rejected")
		}
		return rollback{}
	})
	if err != nil && err.Error() != "rollback" {
		t.Fatal(err)
	}
}

func TestIntegration_DualApproval(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	cfg := DefaultConfig()
	big := cfg.PayoutDualApprovalThreshold + 100
	small := int64(5000)

	err := db.Transaction(func(tx *gorm.DB) error {
		payout := uuid.New()
		adminA, adminB := uuid.New(), uuid.New()

		st, err := RecordApproval(ctx, tx, KindMerchant, payout, adminA, big, cfg)
		if err != nil || st.Final || st.Approvals != 1 || st.Required != 2 {
			t.Fatalf("first approval: %+v %v", st, err)
		}
		// The same admin cannot be the second approver.
		if _, err := RecordApproval(ctx, tx, KindMerchant, payout, adminA, big, cfg); err == nil {
			t.Fatal("same admin approved twice")
		} else if pe, ok := AsPayoutError(err); !ok || pe.Code != "already_approved_by_you" {
			t.Fatalf("unexpected error %v", err)
		}
		st, err = RecordApproval(ctx, tx, KindMerchant, payout, adminB, big, cfg)
		if err != nil || !st.Final || st.Approvals != 2 {
			t.Fatalf("second approval: %+v %v", st, err)
		}
		// Once final, a later processing->completed step by either admin goes straight through.
		st, err = RecordApproval(ctx, tx, KindMerchant, payout, adminA, big, cfg)
		if err != nil || !st.Final {
			t.Fatalf("post-final: %+v %v", st, err)
		}

		// A small payout needs one approval, and the follow-up step by the same admin is fine.
		sp := uuid.New()
		st, err = RecordApproval(ctx, tx, KindRider, sp, adminA, small, cfg)
		if err != nil || !st.Final || st.Required != 1 {
			t.Fatalf("small first: %+v %v", st, err)
		}
		if st, err = RecordApproval(ctx, tx, KindRider, sp, adminA, small, cfg); err != nil || !st.Final {
			t.Fatalf("small follow-up: %+v %v", st, err)
		}

		counts, _ := ApprovalCounts(ctx, tx, KindMerchant, []uuid.UUID{payout})
		if counts[payout] != 2 {
			t.Fatalf("approval counts: %v", counts)
		}
		return rollback{}
	})
	if err != nil && err.Error() != "rollback" {
		t.Fatal(err)
	}
}

// Two admins racing on the same approval row must produce exactly one success for the same admin.
func TestIntegration_ApprovalRace_SameAdmin(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	cfg := DefaultConfig()
	payout, admin := uuid.New(), uuid.New()
	big := cfg.PayoutDualApprovalThreshold + 1
	defer db.Exec(`DELETE FROM payout_approvals WHERE payout_id = ?`, payout)

	var wg sync.WaitGroup
	results := make(chan error, 8)
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results <- db.Transaction(func(tx *gorm.DB) error {
				_, err := RecordApproval(ctx, tx, KindMerchant, payout, admin, big, cfg)
				return err
			})
		}()
	}
	wg.Wait()
	close(results)
	ok := 0
	for err := range results {
		if err == nil {
			ok++
		}
	}
	if ok != 1 {
		t.Fatalf("exactly one concurrent approval by the same admin must succeed, got %d", ok)
	}
	var n int64
	db.Raw(`SELECT COUNT(*) FROM payout_approvals WHERE payout_id = ?`, payout).Scan(&n)
	if n != 1 {
		t.Fatalf("approval rows = %d", n)
	}
}

func TestIntegration_NewPayoutAccountHold(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	cfg := DefaultConfig()
	owner := payoutTestOwner(t, db)
	acct := "01799" + uuid.NewString()[:6]
	now := time.Now().UTC()

	err := db.Transaction(func(tx *gorm.DB) error {
		if pe := CheckPayoutAccount(ctx, tx, KindRider, owner, "wallet", "", cfg, now); pe != nil {
			t.Fatal("wallet payouts are exempt")
		}
		pe := CheckPayoutAccount(ctx, tx, KindRider, owner, "bkash", acct, cfg, now)
		if pe == nil || pe.Code != "payout_account_on_hold" {
			t.Fatalf("new account must be held: %+v", pe)
		}
		if pe := CheckPayoutAccount(ctx, tx, KindRider, owner, "bkash", acct, cfg, now.Add(time.Hour)); pe == nil {
			t.Fatal("still inside the hold window")
		}
		if pe := CheckPayoutAccount(ctx, tx, KindRider, owner, "bkash", acct, cfg, now.Add(25*time.Hour)); pe != nil {
			t.Fatalf("after the hold the account is trusted: %+v", pe)
		}
		cfg0 := cfg
		cfg0.PayoutAccountHoldHours = 0
		if pe := CheckPayoutAccount(ctx, tx, KindRider, owner, "bkash", "01711000000", cfg0, now); pe != nil {
			t.Fatal("hold disabled")
		}
		return rollback{}
	})
	if err != nil && err.Error() != "rollback" {
		t.Fatal(err)
	}
}
