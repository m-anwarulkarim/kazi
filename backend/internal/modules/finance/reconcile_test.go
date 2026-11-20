package finance

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func findIssue(rep *ReconReport, check, refContains string) *ReconIssue {
	for i := range rep.Issues {
		if rep.Issues[i].Check == check && strings.Contains(rep.Issues[i].Ref+rep.Issues[i].Detail, refContains) {
			return &rep.Issues[i]
		}
	}
	return nil
}

// An unbalanced entry can only exist uncommitted (the DB trigger refuses it at commit), so the test
// injects one inside a transaction, proves Reconcile flags it, then rolls everything back.
func TestIntegration_Reconcile_DetectsInjectedImbalance(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	err := db.Transaction(func(tx *gorm.DB) error {
		entryID := uuid.New()
		today := dateOf(time.Now())
		if err := tx.Exec(`
			INSERT INTO fin_journal_entries (id, entry_type, idempotency_key, total_amount, period_date)
			VALUES (?, 'test_injected', ?, 1000, ?)`, entryID, "test_inject:"+entryID.String(), today).Error; err != nil {
			t.Fatalf("inject entry: %v", err)
		}
		if err := tx.Exec(`
			INSERT INTO fin_journal_lines (id, entry_id, account, direction, amount, line_type, period_date)
			VALUES (gen_random_uuid(), ?, 'platform_cash', 'D', 1000, 't', ?),
			       (gen_random_uuid(), ?, 'platform_revenue_fees', 'C', 400, 't', ?)`, entryID, today, entryID, today).Error; err != nil {
			t.Fatalf("inject lines: %v", err)
		}

		rep, err := Reconcile(ctx, tx, 7)
		if err != nil {
			t.Fatalf("reconcile: %v", err)
		}
		is := findIssue(rep, "journal_balanced", entryID.String())
		if is == nil {
			t.Fatalf("injected imbalance not detected; issues: %+v", rep.Issues)
		}
		if is.Severity != SevError || is.Amount != 600 {
			t.Fatalf("expected error severity and difference 600, got %+v", is)
		}
		if rep.IssueCount < 1 {
			t.Fatalf("issue count should include the imbalance, got %d", rep.IssueCount)
		}

		// A persisted run records the failure.
		run, err := RunReconciliation(ctx, tx, 7, "manual")
		if err != nil {
			t.Fatalf("run: %v", err)
		}
		if run.Status != "issues" || run.IssueCount < 1 {
			t.Fatalf("run should report issues, got %s/%d", run.Status, run.IssueCount)
		}
		back, err := GetReconRun(ctx, tx, run.ID)
		if err != nil || back.Report.IssueCount != run.IssueCount {
			t.Fatalf("stored run mismatch: %+v %v", back, err)
		}
		return rollback{}
	})
	if err != nil && err.Error() != "rollback" {
		t.Fatal(err)
	}
}

func TestIntegration_Reconcile_DetectsSettlementGap_AndMirrorDrift(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	merchantID := firstID(db, `SELECT id FROM merchants WHERE deleted_at IS NULL LIMIT 1`)
	userID := firstID(db, `SELECT id FROM users LIMIT 1`)
	driverID := firstID(db, `SELECT id FROM drivers LIMIT 1`)
	if merchantID == uuid.Nil || userID == uuid.Nil || driverID == uuid.Nil {
		t.Skip("no seed data")
	}
	var cutoverCount int64
	db.Raw(`SELECT COUNT(*) FROM fin_journal_entries WHERE entry_type LIKE '%settlement'`).Scan(&cutoverCount)

	err := db.Transaction(func(tx *gorm.DB) error {
		// A settled order first so a cutover exists even on an empty journal.
		okID := uuid.New()
		if err := tx.Exec(`
			INSERT INTO orders (id, created_at, order_number, user_id, merchant_id, driver_id, status, payment_status, payment_method,
			                    subtotal, delivery_fee, service_fee, tax_amount, discount_amount, tip_amount, total_amount)
			VALUES (?, now(), ?, ?, ?, ?, 'delivered', 'paid', 'wallet', 20000, 3000, 500, 0, 0, 0, 23500)`,
			okID, "R"+okID.String()[:8], userID, merchantID, driverID).Error; err != nil {
			t.Fatalf("seed order: %v", err)
		}
		if _, err := SettleDeliveredOrder(ctx, tx, okID); err != nil {
			t.Fatalf("settle: %v", err)
		}

		// A delivered order that never reached the journal (settlement gap).
		gapID := uuid.New()
		if err := tx.Exec(`
			INSERT INTO orders (id, created_at, updated_at, order_number, user_id, merchant_id, driver_id, status, payment_status, payment_method,
			                    subtotal, delivery_fee, service_fee, tax_amount, discount_amount, tip_amount, total_amount)
			VALUES (?, now(), now() - interval '10 minutes', ?, ?, ?, ?, 'delivered', 'paid', 'wallet', 10000, 3000, 500, 0, 0, 0, 13500)`,
			gapID, "G"+gapID.String()[:8], userID, merchantID, driverID).Error; err != nil {
			t.Fatalf("seed gap order: %v", err)
		}

		// Tamper with the legacy mirror of the settled order: merchant ledger and rider earnings.
		if err := tx.Exec(`UPDATE merchant_commission_ledger SET net_to_merchant = net_to_merchant + 777 WHERE order_id = ?`, okID).Error; err != nil {
			t.Fatalf("tamper ledger: %v", err)
		}
		if err := tx.Exec(`UPDATE driver_earnings SET amount = amount + 55 WHERE order_id = ? AND type = 'delivery'`, okID).Error; err != nil {
			t.Fatalf("tamper earnings: %v", err)
		}

		rep, err := Reconcile(ctx, tx, 7)
		if err != nil {
			t.Fatalf("reconcile: %v", err)
		}
		if findIssue(rep, "settlement_gaps", gapID.String()) == nil {
			t.Fatalf("settlement gap not detected: %+v", rep.Issues)
		}
		if findIssue(rep, "settlement_gaps", okID.String()) != nil {
			t.Fatalf("a settled order must not be reported as a gap")
		}
		if is := findIssue(rep, "merchant_mirror", okID.String()); is == nil || is.Amount != -777 {
			t.Fatalf("merchant ledger drift not detected (want -777): %+v", is)
		}
		if is := findIssue(rep, "rider_mirror", okID.String()); is == nil || is.Amount != -55 {
			t.Fatalf("rider earnings drift not detected (want -55): %+v", is)
		}
		return rollback{}
	})
	if err != nil && err.Error() != "rollback" {
		t.Fatal(err)
	}
}

func TestIntegration_Report_NetsRefund_AndWorkedBreakdown(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	merchantID := firstID(db, `SELECT id FROM merchants WHERE deleted_at IS NULL LIMIT 1`)
	userID := firstID(db, `SELECT id FROM users LIMIT 1`)
	driverID := firstID(db, `SELECT id FROM drivers LIMIT 1`)
	if merchantID == uuid.Nil || userID == uuid.Nil || driverID == uuid.Nil {
		t.Skip("no seed data")
	}
	from := dateOf(time.Now())
	to := from.AddDate(0, 0, 1)

	err := db.Transaction(func(tx *gorm.DB) error {
		base, err := BuildReport(ctx, tx, from, to, "day")
		if err != nil {
			t.Fatalf("base report: %v", err)
		}
		orderID := uuid.New()
		if err := tx.Exec(`
			INSERT INTO orders (id, created_at, order_number, user_id, merchant_id, driver_id, status, payment_status, payment_method,
			                    subtotal, delivery_fee, service_fee, tax_amount, discount_amount, tip_amount, total_amount)
			VALUES (?, now(), ?, ?, ?, ?, 'delivered', 'paid', 'wallet', 20000, 9000, 500, 0, 0, 0, 29500)`,
			orderID, "P"+orderID.String()[:8], userID, merchantID, driverID).Error; err != nil {
			t.Fatalf("seed order: %v", err)
		}
		if _, err := SettleDeliveredOrder(ctx, tx, orderID); err != nil {
			t.Fatalf("settle: %v", err)
		}
		after, err := BuildReport(ctx, tx, from, to, "day")
		if err != nil {
			t.Fatalf("report after: %v", err)
		}
		if after.GrossOrderValue-base.GrossOrderValue != 29500 {
			t.Fatalf("GOV delta %d, want 29500", after.GrossOrderValue-base.GrossOrderValue)
		}
		if after.Settlements-base.Settlements != 1 {
			t.Fatalf("settlement count delta %d", after.Settlements-base.Settlements)
		}
		// Platform net = commission + service fee + delivery margin - subsidy, from the worked view.
		j, err := EntityJournalFor(ctx, tx, "order", orderID)
		if err != nil || !j.Settled || len(j.Entries) != 1 {
			t.Fatalf("entity journal: %+v %v", j, err)
		}
		if j.Worked.CustomerPaid != 29500 {
			t.Fatalf("worked customer paid %d", j.Worked.CustomerPaid)
		}
		if got := after.NetRevenue - base.NetRevenue; got != j.Worked.PlatformNet {
			t.Fatalf("report net delta %d != worked platform net %d", got, j.Worked.PlatformNet)
		}

		// After a refund the order nets to nothing in the report.
		if _, err := ReverseOrderSettlement(ctx, tx, orderID, "test"); err != nil {
			t.Fatalf("reverse: %v", err)
		}
		refunded, err := BuildReport(ctx, tx, from, to, "day")
		if err != nil {
			t.Fatalf("report refunded: %v", err)
		}
		if refunded.GrossOrderValue != base.GrossOrderValue || refunded.NetRevenue != base.NetRevenue {
			t.Fatalf("refund must net out: GOV %d vs %d, net %d vs %d", refunded.GrossOrderValue, base.GrossOrderValue, refunded.NetRevenue, base.NetRevenue)
		}
		j2, _ := EntityJournalFor(ctx, tx, "order", orderID)
		if j2.Worked.CustomerPaid != 0 || j2.Worked.PlatformNet != 0 || len(j2.Entries) != 2 {
			t.Fatalf("worked view after refund should net to zero: %+v entries=%d", j2.Worked, len(j2.Entries))
		}
		return rollback{}
	})
	if err != nil && err.Error() != "rollback" {
		t.Fatal(err)
	}
}

func TestBackfillDryRun_WritesNothing(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	var before, linesBefore int64
	db.Raw(`SELECT COUNT(*) FROM fin_journal_entries`).Scan(&before)
	db.Raw(`SELECT COUNT(*) FROM fin_journal_lines`).Scan(&linesBefore)
	var earnBefore int64
	db.Raw(`SELECT COALESCE(SUM(total_earnings),0)::bigint FROM drivers`).Scan(&earnBefore)

	plan, err := BackfillDryRun(ctx, db, 200)
	if err != nil {
		t.Fatalf("dry run: %v", err)
	}
	if !plan.DryRun {
		t.Fatalf("plan must be flagged as dry run")
	}
	var after, linesAfter, earnAfter int64
	db.Raw(`SELECT COUNT(*) FROM fin_journal_entries`).Scan(&after)
	db.Raw(`SELECT COUNT(*) FROM fin_journal_lines`).Scan(&linesAfter)
	db.Raw(`SELECT COALESCE(SUM(total_earnings),0)::bigint FROM drivers`).Scan(&earnAfter)
	if before != after || linesBefore != linesAfter || earnBefore != earnAfter {
		t.Fatalf("dry run must not write anything (entries %d->%d, lines %d->%d, earnings %d->%d)", before, after, linesBefore, linesAfter, earnBefore, earnAfter)
	}
}

func TestTakaFormatting_AndCSVSafe(t *testing.T) {
	cases := map[int64]string{0: "0.00", 5: "0.05", 12345: "123.45", -250: "-2.50"}
	for in, want := range cases {
		if got := taka(in); got != want {
			t.Fatalf("taka(%d)=%s want %s", in, got, want)
		}
	}
	if csvSafe("=cmd|' /C calc'!A0") != "'=cmd|' /C calc'!A0" || csvSafe("Kacchi") != "Kacchi" {
		t.Fatalf("csvSafe must neutralise formulas only")
	}
}
