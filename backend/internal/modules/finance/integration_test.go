package finance

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Runs against a real Postgres (set KAZI_TEST_DB_DSN). Every statement happens inside a
// transaction that is rolled back, so nothing is left in the books.
func openTestDB(t *testing.T) *gorm.DB {
	dsn := os.Getenv("KAZI_TEST_DB_DSN")
	if dsn == "" {
		t.Skip("KAZI_TEST_DB_DSN not set")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	return db
}

func firstID(db *gorm.DB, q string) uuid.UUID {
	var id uuid.UUID
	_ = db.Raw(q).Row().Scan(&id)
	return id
}

type rollback struct{}

func (rollback) Error() string { return "rollback" }

func journalTotals(t *testing.T, tx *gorm.DB, key string) (d, c int64, n int64) {
	t.Helper()
	if err := tx.Raw(`
		SELECT COALESCE(SUM(l.amount) FILTER (WHERE l.direction='D'),0)::bigint,
		       COALESCE(SUM(l.amount) FILTER (WHERE l.direction='C'),0)::bigint,
		       COUNT(l.id)::bigint
		FROM fin_journal_entries e JOIN fin_journal_lines l ON l.entry_id = e.id
		WHERE e.idempotency_key = ?`, key).Row().Scan(&d, &c, &n); err != nil {
		t.Fatalf("totals: %v", err)
	}
	return
}

func TestIntegration_OrderSettlement_Idempotent_Reversal(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	merchantID := firstID(db, `SELECT id FROM merchants WHERE deleted_at IS NULL LIMIT 1`)
	userID := firstID(db, `SELECT id FROM users LIMIT 1`)
	driverID := firstID(db, `SELECT id FROM drivers LIMIT 1`)
	if merchantID == uuid.Nil || userID == uuid.Nil || driverID == uuid.Nil {
		t.Skip("no seed data")
	}

	err := db.Transaction(func(tx *gorm.DB) error {
		orderID := uuid.New()
		if err := tx.Exec(`
			INSERT INTO orders (id, created_at, order_number, user_id, merchant_id, driver_id, status, payment_status, payment_method,
			                    subtotal, delivery_fee, service_fee, tax_amount, discount_amount, tip_amount, total_amount)
			VALUES (?, now(), ?, ?, ?, ?, 'delivered', 'paid', 'cod', 36000, 3000, 500, 1714, 0, 500, 40000)`,
			orderID, "T"+orderID.String()[:8], userID, merchantID, driverID).Error; err != nil {
			t.Fatalf("seed order: %v", err)
		}
		var cashBefore, earnBefore int64
		tx.Raw(`SELECT COALESCE(collected_cash,0) FROM rider_cash_limits WHERE rider_id = ?`, driverID).Scan(&cashBefore)
		tx.Raw(`SELECT total_earnings FROM drivers WHERE id = ?`, driverID).Scan(&earnBefore)

		r1, err := SettleDeliveredOrder(ctx, tx, orderID)
		if err != nil || !r1.Created {
			t.Fatalf("first settle: %+v %v", r1, err)
		}
		d, c, n := journalTotals(t, tx, orderKey(orderID))
		if d != c || d != 40000+5000 || n < 5 { // payment 40000 + 5000 subsidy (min rider pay 8000 vs fee 3000)
			t.Fatalf("journal D=%d C=%d lines=%d", d, c, n)
		}

		// Replay must not write anything or double-credit the rider / cash.
		r2, err := SettleDeliveredOrder(ctx, tx, orderID)
		if err != nil || r2.Created {
			t.Fatalf("replay should be a no-op: %+v %v", r2, err)
		}
		var entries int64
		tx.Raw(`SELECT COUNT(*) FROM fin_journal_entries WHERE order_id = ?`, orderID).Scan(&entries)
		if entries != 1 {
			t.Fatalf("expected 1 entry, got %d", entries)
		}
		var cashAfter, earnAfter int64
		tx.Raw(`SELECT COALESCE(collected_cash,0) FROM rider_cash_limits WHERE rider_id = ?`, driverID).Scan(&cashAfter)
		tx.Raw(`SELECT total_earnings FROM drivers WHERE id = ?`, driverID).Scan(&earnAfter)
		if cashAfter-cashBefore != 40000 {
			t.Fatalf("COD cash held should rise by the order total, got %d", cashAfter-cashBefore)
		}
		if earnAfter-earnBefore != r1.RiderEarning || r1.RiderEarning != 8000+500 {
			t.Fatalf("rider earning %d (delta %d), want delivery 8000 + tip 500", r1.RiderEarning, earnAfter-earnBefore)
		}
		var led int64
		tx.Raw(`SELECT COUNT(*) FROM merchant_commission_ledger WHERE order_id = ?`, orderID).Scan(&led)
		if led != 1 {
			t.Fatalf("legacy ledger rows %d", led)
		}

		// Refund after delivery: mirror entry, legacy rows reversed, replay-safe.
		ok, err := ReverseOrderSettlement(ctx, tx, orderID, "test refund")
		if err != nil || !ok {
			t.Fatalf("reverse: %v %v", ok, err)
		}
		if again, _ := ReverseOrderSettlement(ctx, tx, orderID, "test refund"); again {
			t.Fatalf("second reversal must be a no-op")
		}
		var net int64
		tx.Raw(`SELECT COALESCE(SUM(CASE WHEN direction='D' THEN amount ELSE -amount END),0)::bigint
		        FROM fin_journal_lines WHERE order_id = ? AND account <> 'tax_payable'`, orderID).Scan(&net)
		if net != 0 {
			t.Fatalf("entry + reversal should net to zero, got %d", net)
		}
		var cashEnd int64
		tx.Raw(`SELECT COALESCE(collected_cash,0) FROM rider_cash_limits WHERE rider_id = ?`, driverID).Scan(&cashEnd)
		if cashEnd != cashBefore {
			t.Fatalf("cash held after reversal %d want %d", cashEnd, cashBefore)
		}
		return rollback{}
	})
	if err != nil && err.Error() != "rollback" {
		t.Fatal(err)
	}
}

func TestIntegration_RideSettlement_CashAndWallet(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	driverID := firstID(db, `SELECT id FROM drivers LIMIT 1`)
	tmplID := firstID(db, `SELECT id FROM ride_trips LIMIT 1`)
	if driverID == uuid.Nil || tmplID == uuid.Nil {
		t.Skip("no seed data")
	}

	for _, method := range []string{"cash", "wallet"} {
		err := db.Transaction(func(tx *gorm.DB) error {
			rideID := uuid.New()
			// Clone an existing ride row so every NOT NULL column is satisfied, then adjust.
			if err := tx.Exec(`
				CREATE TEMP TABLE _rt ON COMMIT DROP AS SELECT * FROM ride_trips WHERE id = ?`, tmplID).Error; err != nil {
				t.Fatalf("clone: %v", err)
			}
			if err := tx.Exec(`
				UPDATE _rt SET id = ?, driver_id = ?, status = 'completed', total_fare = 25050, payment_method = ?,
				               created_at = now()`, rideID, driverID, method).Error; err != nil {
				t.Fatalf("adjust: %v", err)
			}
			if err := tx.Exec(`INSERT INTO ride_trips SELECT * FROM _rt`).Error; err != nil {
				t.Fatalf("insert ride: %v", err)
			}
			var cashBefore int64
			tx.Raw(`SELECT COALESCE(collected_cash,0) FROM rider_cash_limits WHERE rider_id = ?`, driverID).Scan(&cashBefore)

			r, err := SettleCompletedRide(ctx, tx, rideID)
			if err != nil || !r.Created {
				t.Fatalf("%s settle: %+v %v", method, r, err)
			}
			d, c, _ := journalTotals(t, tx, rideKey(rideID))
			if d != c || d != 25050 {
				t.Fatalf("%s journal D=%d C=%d", method, d, c)
			}
			if r.Commission != 3758 || r.RiderEarning != 25050-3758 {
				t.Fatalf("%s split: %+v", method, r)
			}
			var cashAfter int64
			tx.Raw(`SELECT COALESCE(collected_cash,0) FROM rider_cash_limits WHERE rider_id = ?`, driverID).Scan(&cashAfter)
			wantCash := int64(0)
			if method == "cash" {
				wantCash = 25050
			}
			if cashAfter-cashBefore != wantCash {
				t.Fatalf("%s: cash held delta %d want %d", method, cashAfter-cashBefore, wantCash)
			}
			if again, _ := SettleCompletedRide(ctx, tx, rideID); again.Created {
				t.Fatalf("%s: replay must be a no-op", method)
			}
			return rollback{}
		})
		if err != nil && err.Error() != "rollback" {
			t.Fatal(err)
		}
	}
	_ = time.Now
}
