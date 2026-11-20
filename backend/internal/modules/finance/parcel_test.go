package finance

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func TestParcelSplit_BalancedAllShapes(t *testing.T) {
	cfg := DefaultConfig()
	drv, mer := uuid.New(), uuid.New()
	for _, fee := range []int64{1, 99, 6000, 12345, 999999} {
		for _, hasDriver := range []bool{true, false} {
			for _, cash := range []bool{true, false} {
				sp := computeParcelSplit(fee, cfg, hasDriver)
				if sp.Commission+sp.RiderPay+sp.UnassignedShare != fee {
					t.Fatalf("fee %d split does not add up: %+v", fee, sp)
				}
				var d *uuid.UUID
				if hasDriver {
					d = &drv
				}
				mustBalanced(t, parcelLines(sp, d, nil, cash, 0))
				mustBalanced(t, parcelLines(sp, d, &mer, cash, 25000))
			}
		}
	}
}

func TestParcelSplit_DefaultCommission15(t *testing.T) {
	sp := computeParcelSplit(6000, DefaultConfig(), true)
	if sp.Commission != 900 || sp.RiderPay != 5100 {
		t.Fatalf("15%% of 6000 = 900, rider 5100; got %+v", sp)
	}
}

func TestParcelLines_CODGoodsOwedToMerchant(t *testing.T) {
	drv, mer := uuid.New(), uuid.New()
	sp := computeParcelSplit(6000, DefaultConfig(), true)
	lines := parcelLines(sp, &drv, &mer, true, 25000)
	var merchantCredit, riderCashDebit int64
	for _, l := range lines {
		if l.Account == AccMerchantPayable && l.Direction == DirCredit {
			merchantCredit += l.Amount
		}
		if l.Account == AccRiderCashLiab && l.Direction == DirDebit {
			riderCashDebit += l.Amount
		}
	}
	if merchantCredit != 25000 || riderCashDebit != 6000+25000 {
		t.Fatalf("merchant credit %d (want 25000), rider cash %d (want 31000)", merchantCredit, riderCashDebit)
	}
}

func TestIntegration_ParcelSettlement_Idempotent_Reversal(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	driverID := firstID(db, `SELECT id FROM drivers LIMIT 1`)
	userID := firstID(db, `SELECT id FROM users LIMIT 1`)
	if driverID == uuid.Nil || userID == uuid.Nil {
		t.Skip("no seed data")
	}

	err := db.Transaction(func(tx *gorm.DB) error {
		parcelID := uuid.New()
		if err := tx.Exec(`
			INSERT INTO parcel_orders (id, tracking_code, user_id, sender_name, sender_phone, pickup_address,
			                           receiver_name, receiver_phone, dropoff_address, delivery_fee, payment_method,
			                           status, driver_id, delivered_at)
			VALUES (?, ?, ?, 'S', '01700000000', 'A', 'R', '01800000000', 'B', 6000, 'cod', 'delivered', ?, now())`,
			parcelID, "TP"+parcelID.String()[:8], userID, driverID).Error; err != nil {
			t.Fatalf("seed parcel: %v", err)
		}
		var cashBefore, earnBefore int64
		tx.Raw(`SELECT COALESCE(collected_cash,0) FROM rider_cash_limits WHERE rider_id = ?`, driverID).Scan(&cashBefore)
		tx.Raw(`SELECT total_earnings FROM drivers WHERE id = ?`, driverID).Scan(&earnBefore)

		r1, err := SettleCompletedParcel(ctx, tx, parcelID)
		if err != nil || !r1.Created {
			t.Fatalf("first settle: %+v %v", r1, err)
		}
		d, c, _ := journalTotals(t, tx, parcelKey(parcelID))
		if d != c || d != 6000 {
			t.Fatalf("journal D=%d C=%d, want 6000 each", d, c)
		}
		if r1.Commission != 900 || r1.RiderEarning != 5100 || r1.CashHeld != 6000 {
			t.Fatalf("split: %+v", r1)
		}

		r2, err := SettleCompletedParcel(ctx, tx, parcelID)
		if err != nil || r2.Created {
			t.Fatalf("replay must be a no-op: %+v %v", r2, err)
		}
		var entries int64
		tx.Raw(`SELECT COUNT(*) FROM fin_journal_entries WHERE parcel_id = ?`, parcelID).Scan(&entries)
		if entries != 1 {
			t.Fatalf("expected 1 entry, got %d", entries)
		}
		var cashAfter, earnAfter int64
		tx.Raw(`SELECT COALESCE(collected_cash,0) FROM rider_cash_limits WHERE rider_id = ?`, driverID).Scan(&cashAfter)
		tx.Raw(`SELECT total_earnings FROM drivers WHERE id = ?`, driverID).Scan(&earnAfter)
		if cashAfter-cashBefore != 6000 || earnAfter-earnBefore != 5100 {
			t.Fatalf("legacy mirrors: cash %+d earnings %+d", cashAfter-cashBefore, earnAfter-earnBefore)
		}

		ok, err := ReverseParcelSettlement(ctx, tx, parcelID, "test cancel")
		if err != nil || !ok {
			t.Fatalf("reverse: %v %v", ok, err)
		}
		if again, _ := ReverseParcelSettlement(ctx, tx, parcelID, "test cancel"); again {
			t.Fatalf("second reversal must be a no-op")
		}
		var net int64
		tx.Raw(`SELECT COALESCE(SUM(CASE WHEN direction='D' THEN amount ELSE -amount END),0)::bigint
		        FROM fin_journal_lines WHERE parcel_id = ?`, parcelID).Scan(&net)
		if net != 0 {
			t.Fatalf("entry + reversal should net to zero, got %d", net)
		}
		var cashEnd, earnEnd int64
		tx.Raw(`SELECT COALESCE(collected_cash,0) FROM rider_cash_limits WHERE rider_id = ?`, driverID).Scan(&cashEnd)
		tx.Raw(`SELECT total_earnings FROM drivers WHERE id = ?`, driverID).Scan(&earnEnd)
		if cashEnd != cashBefore || earnEnd != earnBefore {
			t.Fatalf("after reversal cash %d/%d earnings %d/%d", cashEnd, cashBefore, earnEnd, earnBefore)
		}
		return rollback{}
	})
	if err != nil && err.Error() != "rollback" {
		t.Fatal(err)
	}
}
