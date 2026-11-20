package wallet

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// newTestDB creates an isolated schema (real 000042 migration applied) and drops it
// afterwards. It is skipped unless KAZI_TEST_DB_DSN points at a Postgres instance.
func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := os.Getenv("KAZI_TEST_DB_DSN")
	if dsn == "" {
		t.Skip("KAZI_TEST_DB_DSN not set")
	}
	boot, err := gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: logger.Discard})
	if err != nil {
		t.Skipf("postgres unavailable: %v", err)
	}
	schema := "t_" + uuid.New().String()[:8]
	if err := boot.Exec("CREATE SCHEMA " + schema).Error; err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		boot.Exec("DROP SCHEMA " + schema + " CASCADE")
		if sqlDB, e := boot.DB(); e == nil {
			sqlDB.Close()
		}
	})

	db, err := gorm.Open(postgres.Open(dsn+" search_path="+schema), &gorm.Config{Logger: logger.Discard})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if sqlDB, e := db.DB(); e == nil {
			sqlDB.Close()
		}
	})

	ddl := []string{
		`CREATE TABLE users (id UUID PRIMARY KEY)`,
		`CREATE TABLE wallets (
			id UUID PRIMARY KEY, user_id UUID NOT NULL UNIQUE, balance BIGINT DEFAULT 0,
			currency VARCHAR(3) DEFAULT 'BDT', is_active BOOLEAN DEFAULT true, pin_hash VARCHAR(255),
			daily_limit BIGINT DEFAULT 50000000, monthly_limit BIGINT,
			created_at TIMESTAMPTZ DEFAULT now(), updated_at TIMESTAMPTZ DEFAULT now())`,
		`CREATE TABLE wallet_transactions (
			id UUID NOT NULL, wallet_id UUID NOT NULL, type VARCHAR(20) NOT NULL, amount BIGINT NOT NULL,
			balance_after BIGINT NOT NULL, reference_type VARCHAR(30), reference_id UUID, description TEXT,
			created_at TIMESTAMPTZ DEFAULT now(), PRIMARY KEY (id, created_at))`,
	}
	for _, q := range ddl {
		if err := db.Exec(q).Error; err != nil {
			t.Fatal(err)
		}
	}
	mig, err := os.ReadFile(filepath.Join("..", "..", "..", "migrations", "000042_wallet_topup_intents.up.sql"))
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(string(mig)).Error; err != nil {
		t.Fatalf("migration 000042 failed: %v", err)
	}
	return db
}

func newTestUser(t *testing.T, db *gorm.DB) uuid.UUID {
	t.Helper()
	id := uuid.New()
	if err := db.Exec(`INSERT INTO users (id) VALUES (?)`, id).Error; err != nil {
		t.Fatal(err)
	}
	return id
}

func balanceOf(t *testing.T, db *gorm.DB, userID uuid.UUID) int64 {
	t.Helper()
	var b int64
	if err := db.Raw(`SELECT COALESCE(SUM(balance),0) FROM wallets WHERE user_id = ?`, userID).Scan(&b).Error; err != nil {
		t.Fatal(err)
	}
	return b
}

func newSvc(db *gorm.DB, opts ...Option) *walletService {
	return NewWalletService(NewWalletRepository(db), db, nil, opts...).(*walletService)
}

func TestTopupRejectsUnknownMethodAndBadAmounts(t *testing.T) {
	s := &walletService{} // validation fails before any DB access
	ctx := context.Background()
	uid := uuid.New()

	if _, err := s.Topup(ctx, uid, &TopupRequest{Amount: 50000, Method: "monopoly"}); err != ErrInvalidTopupMethod {
		t.Fatalf("want ErrInvalidTopupMethod, got %v", err)
	}
	if _, err := s.Topup(ctx, uid, &TopupRequest{Amount: MinTopupPaisa - 1, Method: "bkash"}); err != ErrTopupAmountRange {
		t.Fatalf("want ErrTopupAmountRange (low), got %v", err)
	}
	if _, err := s.Topup(ctx, uid, &TopupRequest{Amount: MaxTopupPaisa + 1, Method: "bkash"}); err != ErrTopupAmountRange {
		t.Fatalf("want ErrTopupAmountRange (high), got %v", err)
	}
}

func TestTopupCreatesPendingIntentWithoutCreditingAndCreatesWallet(t *testing.T) {
	db := newTestDB(t)
	uid := newTestUser(t, db) // no wallet exists yet
	s := newSvc(db)

	intent, err := s.Topup(context.Background(), uid, &TopupRequest{Amount: 100000, Method: "bkash"})
	if err != nil {
		t.Fatalf("topup before wallet exists must work: %v", err)
	}
	if intent.Status != models.TopupStatusPending {
		t.Fatalf("want pending, got %s", intent.Status)
	}
	if got := balanceOf(t, db, uid); got != 0 {
		t.Fatalf("balance must stay 0 until confirmed, got %d", got)
	}
	var txCount int64
	db.Raw(`SELECT COUNT(*) FROM wallet_transactions`).Scan(&txCount)
	if txCount != 0 {
		t.Fatalf("no wallet transaction may exist before confirmation, got %d", txCount)
	}
}

func TestDevAutoConfirmIsOffByDefault(t *testing.T) {
	db := newTestDB(t)
	uid := newTestUser(t, db)

	off, err := newSvc(db).Topup(context.Background(), uid, &TopupRequest{Amount: 100000, Method: "bkash"})
	if err != nil || off.Status != models.TopupStatusPending || balanceOf(t, db, uid) != 0 {
		t.Fatalf("default service must not auto-confirm: err=%v status=%v", err, off)
	}

	on, err := newSvc(db, WithDevAutoConfirm(true)).Topup(context.Background(), uid, &TopupRequest{Amount: 100000, Method: "bkash"})
	if err != nil || on.Status != models.TopupStatusCompleted || balanceOf(t, db, uid) != 100000 {
		t.Fatalf("explicit dev flag should credit: err=%v", err)
	}
}

func TestConfirmTopupCreditsExactlyOnceUnderConcurrency(t *testing.T) {
	db := newTestDB(t)
	uid := newTestUser(t, db)
	s := newSvc(db)
	intent, err := s.Topup(context.Background(), uid, &TopupRequest{Amount: 250000, Method: "nagad"})
	if err != nil {
		t.Fatal(err)
	}

	var credited int32
	var wg sync.WaitGroup
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, did, err := s.ConfirmTopup(context.Background(), intent.PaymentRef, intent.Amount, "TRX-ONCE", "gateway-webhook")
			if err != nil {
				t.Errorf("confirm: %v", err)
				return
			}
			if did {
				atomic.AddInt32(&credited, 1)
			}
		}()
	}
	wg.Wait()

	if credited != 1 {
		t.Fatalf("exactly one confirm may credit, got %d", credited)
	}
	if got := balanceOf(t, db, uid); got != 250000 {
		t.Fatalf("balance must be credited once (250000), got %d", got)
	}
	var tx int64
	db.Raw(`SELECT COUNT(*) FROM wallet_transactions WHERE reference_id = ?`, intent.ID).Scan(&tx)
	if tx != 1 {
		t.Fatalf("want 1 ledger row, got %d", tx)
	}
}

func TestConfirmTopupRejectsAmountMismatch(t *testing.T) {
	db := newTestDB(t)
	uid := newTestUser(t, db)
	s := newSvc(db)
	intent, _ := s.Topup(context.Background(), uid, &TopupRequest{Amount: 100000, Method: "bkash"})

	if _, _, err := s.ConfirmTopup(context.Background(), intent.PaymentRef, 900000, "TRX-X", "gateway-webhook"); err != ErrTopupAmountMismatch {
		t.Fatalf("want ErrTopupAmountMismatch, got %v", err)
	}
	if got := balanceOf(t, db, uid); got != 0 {
		t.Fatalf("mismatched amount must not credit, got %d", got)
	}
	var status string
	db.Raw(`SELECT status FROM wallet_topup_intents WHERE id = ?`, intent.ID).Scan(&status)
	if status != models.TopupStatusPending {
		t.Fatalf("intent should stay pending, got %s", status)
	}
}

func TestConfirmTopupUnknownRefAndReusedGatewayTxn(t *testing.T) {
	db := newTestDB(t)
	uid := newTestUser(t, db)
	s := newSvc(db)

	if _, _, err := s.ConfirmTopup(context.Background(), "TOPUP-"+uuid.NewString(), 100000, "TRX-1", "gateway-webhook"); err != ErrTopupNotFound {
		t.Fatalf("want ErrTopupNotFound, got %v", err)
	}

	a, _ := s.Topup(context.Background(), uid, &TopupRequest{Amount: 100000, Method: "bkash"})
	b, _ := s.Topup(context.Background(), uid, &TopupRequest{Amount: 100000, Method: "bkash"})
	if _, _, err := s.ConfirmTopup(context.Background(), a.PaymentRef, a.Amount, "TRX-SAME", "gateway-webhook"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.ConfirmTopup(context.Background(), b.PaymentRef, b.Amount, "TRX-SAME", "gateway-webhook"); err != ErrDuplicateGatewayTxn {
		t.Fatalf("reusing a gateway txn id must fail, got %v", err)
	}
	if got := balanceOf(t, db, uid); got != 100000 {
		t.Fatalf("only the first confirmation may credit, got %d", got)
	}
}

func TestAdminApproveTopupCreditsOnceAndRejectBlocksCredit(t *testing.T) {
	db := newTestDB(t)
	uid := newTestUser(t, db)
	s := newSvc(db)
	admin := uuid.New()

	ok, _ := s.Topup(context.Background(), uid, &TopupRequest{Amount: 300000, Method: "bank"})
	if _, did, err := s.ApproveTopup(context.Background(), ok.ID, "BANK-REF-1", admin); err != nil || !did {
		t.Fatalf("approve: did=%v err=%v", did, err)
	}
	if _, did, _ := s.ApproveTopup(context.Background(), ok.ID, "BANK-REF-1", admin); did {
		t.Fatal("second approve must not credit again")
	}

	rejected, _ := s.Topup(context.Background(), uid, &TopupRequest{Amount: 100000, Method: "bank"})
	if err := s.RejectTopup(context.Background(), rejected.ID, "no payment found"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.ApproveTopup(context.Background(), rejected.ID, "BANK-REF-2", admin); err != ErrTopupNotPending {
		t.Fatalf("rejected intent must not be approvable, got %v", err)
	}
	if got := balanceOf(t, db, uid); got != 300000 {
		t.Fatalf("want 300000, got %d (%s)", got, fmt.Sprint(got))
	}
}
