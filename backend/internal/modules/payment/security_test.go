package payment

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/modules/wallet"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type fakeWallet struct {
	wallet.WalletService
	confirmCalls int
	lastRef      string
	lastAmount   int64
}

func (f *fakeWallet) ConfirmTopup(_ context.Context, ref string, amount int64, txn, by string) (*models.WalletTopupIntent, bool, error) {
	f.confirmCalls++
	f.lastRef, f.lastAmount = ref, amount
	return &models.WalletTopupIntent{Status: models.TopupStatusCompleted}, true, nil
}

func newCallbackHandler(secret string) (*PaymentHandler, *fakeWallet) {
	fw := &fakeWallet{}
	h := NewPaymentHandler(nil)
	h.ConfigureSecurity(fw, secret, "http://localhost:3000")
	return h, fw
}

func post(h http.HandlerFunc, body, signature string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/cb", strings.NewReader(body))
	if signature != "" {
		req.Header.Set(signatureHeader, signature)
	}
	rec := httptest.NewRecorder()
	h(rec, req)
	return rec
}

func TestVerifySignature(t *testing.T) {
	body := []byte(`{"a":1}`)
	good := SignBody("s3cret", body)

	if !VerifySignature("s3cret", body, good) || !VerifySignature("s3cret", body, "sha256="+good) {
		t.Fatal("valid signature must verify")
	}
	if VerifySignature("s3cret", body, SignBody("other", body)) {
		t.Fatal("wrong-secret signature must fail")
	}
	if VerifySignature("s3cret", []byte(`{"a":2}`), good) {
		t.Fatal("tampered body must fail")
	}
	if VerifySignature("", body, SignBody("", body)) {
		t.Fatal("empty secret must never verify")
	}
	if VerifySignature("s3cret", body, "") || VerifySignature("s3cret", body, "zz") {
		t.Fatal("missing or malformed signature must fail")
	}
}

func TestTopupCallbackRejectsForgedAndUnsigned(t *testing.T) {
	body := `{"payment_ref":"TOPUP-1","amount":100000,"gateway_txn_id":"T1","status":"success"}`
	h, fw := newCallbackHandler("s3cret")

	if rec := post(h.WalletTopupCallback, body, ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("unsigned callback: want 401, got %d", rec.Code)
	}
	if rec := post(h.WalletTopupCallback, body, SignBody("attacker", []byte(body))); rec.Code != http.StatusUnauthorized {
		t.Fatalf("forged callback: want 401, got %d", rec.Code)
	}
	if fw.confirmCalls != 0 {
		t.Fatalf("no credit may be attempted for forged callbacks, got %d", fw.confirmCalls)
	}
}

func TestTopupCallbackFailsClosedWithoutSecret(t *testing.T) {
	body := `{"payment_ref":"TOPUP-1","amount":100000,"gateway_txn_id":"T1","status":"success"}`
	h, fw := newCallbackHandler("")
	if rec := post(h.WalletTopupCallback, body, SignBody("", []byte(body))); rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("unconfigured secret: want 503, got %d", rec.Code)
	}
	if fw.confirmCalls != 0 {
		t.Fatal("must not confirm when no secret is configured")
	}
}

func TestTopupCallbackSignedConfirmsAndIgnoresFailedStatus(t *testing.T) {
	h, fw := newCallbackHandler("s3cret")

	ok := `{"payment_ref":"TOPUP-9","amount":123400,"gateway_txn_id":"T9","status":"success"}`
	if rec := post(h.WalletTopupCallback, ok, SignBody("s3cret", []byte(ok))); rec.Code != http.StatusOK {
		t.Fatalf("signed callback: want 200, got %d (%s)", rec.Code, rec.Body.String())
	}
	if fw.confirmCalls != 1 || fw.lastRef != "TOPUP-9" || fw.lastAmount != 123400 {
		t.Fatalf("unexpected confirm call: %+v", fw)
	}

	failed := `{"payment_ref":"TOPUP-9","amount":123400,"gateway_txn_id":"T9","status":"failed"}`
	if rec := post(h.WalletTopupCallback, failed, SignBody("s3cret", []byte(failed))); rec.Code != http.StatusBadRequest {
		t.Fatalf("failed status: want 400, got %d", rec.Code)
	}
	if fw.confirmCalls != 1 {
		t.Fatal("failed payments must not confirm")
	}
}

type fakePaymentService struct {
	PaymentService
	executeResult *ExecuteBKashResult
	executeErr    error
}

func (f *fakePaymentService) ExecuteBKashPayment(ctx context.Context, paymentID, trxID string) (*ExecuteBKashResult, error) {
	if f.executeErr != nil {
		return nil, f.executeErr
	}
	return f.executeResult, nil
}

func TestBKashCallback_RedirectFlows(t *testing.T) {
	fakeSvc := &fakePaymentService{
		executeResult: &ExecuteBKashResult{
			PaymentID:     "TR0011_TEST",
			TrxID:         "BKA998877",
			Amount:        500.0,
			InvoiceNumber: "TOPUP-12345",
			IsTopup:       true,
		},
	}

	h := NewPaymentHandler(fakeSvc)
	h.ConfigureSecurity(nil, "secret", "http://localhost:3000")

	// 1. Test Cancel
	reqCancel := httptest.NewRequest(http.MethodGet, "/api/v1/payment/bkash/callback?paymentID=TR0011_TEST&status=cancel", nil)
	recCancel := httptest.NewRecorder()
	h.BKashCallback(recCancel, reqCancel)
	if recCancel.Code != http.StatusSeeOther {
		t.Errorf("expected 303, got %d", recCancel.Code)
	}
	if recCancel.Header().Get("Location") != "http://localhost:3000/wallet?status=cancelled" {
		t.Errorf("expected cancel redirect, got %s", recCancel.Header().Get("Location"))
	}

	// 2. Test Failure
	reqFail := httptest.NewRequest(http.MethodGet, "/api/v1/payment/bkash/callback?paymentID=TR0011_TEST&status=failure", nil)
	recFail := httptest.NewRecorder()
	h.BKashCallback(recFail, reqFail)
	if recFail.Code != http.StatusSeeOther {
		t.Errorf("expected 303, got %d", recFail.Code)
	}
	if recFail.Header().Get("Location") != "http://localhost:3000/wallet?status=failed" {
		t.Errorf("expected failure redirect, got %s", recFail.Header().Get("Location"))
	}

	// 3. Test Success Top-up
	reqSuccess := httptest.NewRequest(http.MethodGet, "/api/v1/payment/bkash/callback?paymentID=TR0011_TEST&status=success", nil)
	recSuccess := httptest.NewRecorder()
	h.BKashCallback(recSuccess, reqSuccess)
	if recSuccess.Code != http.StatusSeeOther {
		t.Errorf("expected 303, got %d", recSuccess.Code)
	}
	loc := recSuccess.Header().Get("Location")
	if !strings.Contains(loc, "status=success") || !strings.Contains(loc, "trxID=BKA998877") || !strings.Contains(loc, "amount=500.00") {
		t.Errorf("expected success redirect with params, got %s", loc)
	}
}

func TestBKashCallbackRedirectsOnMissingPayment(t *testing.T) {
	h := NewPaymentHandler(nil)
	h.ConfigureSecurity(nil, "s3cret", "http://localhost:3000")
	body := `{"status":"Cancel"}`
	rec := post(h.BKashCallback, body, "")
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("cancelled bKash callback: want 303 redirect, got %d", rec.Code)
	}
}

func TestAuthenticatedTopupNeverCreditsWithoutWallet(t *testing.T) {
	h := NewPaymentHandler(nil) // no wallet service configured
	req := httptest.NewRequest(http.MethodPost, "/wallet/topup", bytes.NewReader([]byte(`{"amount":1000,"method":"bkash"}`)))
	rec := httptest.NewRecorder()
	h.TopupWallet(rec, req) // unauthenticated: no user id in context
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("want 401, got %d", rec.Code)
	}
}

// ---- SSLCommerz server-to-server validation (needs Postgres; skipped otherwise) ----

func newSSLTestService(t *testing.T, validator sslValidator, storeID, pass string) (*paymentService, PaymentRepository, *gorm.DB) {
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
	if err := db.Exec(`CREATE TABLE payment_gateway_logs (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(), order_id UUID NOT NULL, gateway VARCHAR(50) NOT NULL,
		payment_id VARCHAR(100), trx_id VARCHAR(100), amount BIGINT NOT NULL, status VARCHAR(30) NOT NULL,
		raw_payload TEXT, created_at TIMESTAMPTZ DEFAULT now())`).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(`CREATE TABLE orders (
		id UUID NOT NULL, created_at TIMESTAMPTZ DEFAULT now(), updated_at TIMESTAMPTZ DEFAULT now(), total_amount BIGINT, payment_status VARCHAR(20),
		PRIMARY KEY (id, created_at))`).Error; err != nil {
		t.Fatal(err)
	}
	repo := NewPaymentRepository(db)
	svc := &paymentService{repo: repo, db: db, sslStoreID: storeID, sslStorePass: pass, sslSandbox: true, sslValidate: validator}
	return svc, repo, db
}

func seedSSLSession(t *testing.T, repo PaymentRepository, tranID string, amount int64) {
	t.Helper()
	if err := repo.CreatePaymentGatewayLog(context.Background(), &PaymentGatewayLog{
		OrderID: uuid.New(), Gateway: GatewaySSLCommerz, PaymentID: tranID, Amount: amount, Status: "initiated",
	}); err != nil {
		t.Fatal(err)
	}
}

func sessionStatus(t *testing.T, db *gorm.DB, tranID string) string {
	var st string
	db.Raw(`SELECT status FROM payment_gateway_logs WHERE payment_id = ?`, tranID).Scan(&st)
	return st
}

func TestSSLRejectsWhenGatewayNotConfigured(t *testing.T) {
	svc, repo, db := newSSLTestService(t, nil, "", "")
	seedSSLSession(t, repo, "SSL-A", 50000)
	if _, err := svc.ExecuteSSLPayment(context.Background(), "SSL-A", "VAL1", "BANK1"); !errors.Is(err, ErrGatewayNotConfigured) {
		t.Fatalf("want ErrGatewayNotConfigured, got %v", err)
	}
	if sessionStatus(t, db, "SSL-A") != "initiated" {
		t.Fatal("session must stay unpaid")
	}
}

func TestSSLRejectsInvalidMismatchedAndForgedPayments(t *testing.T) {
	cases := []struct {
		name string
		resp sslValidation
	}{
		{"not valid", sslValidation{Status: "FAILED", TranID: "SSL-B", Amount: "500.00", CurrencyType: "BDT"}},
		{"wrong tran id", sslValidation{Status: "VALID", TranID: "SSL-OTHER", Amount: "500.00", CurrencyType: "BDT"}},
		{"amount mismatch", sslValidation{Status: "VALID", TranID: "SSL-B", Amount: "1.00", CurrencyType: "BDT"}},
		{"wrong currency", sslValidation{Status: "VALID", TranID: "SSL-B", Amount: "500.00", CurrencyType: "USD"}},
	}
	for _, c := range cases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			v := func(context.Context, string, string, string, string) (*sslValidation, error) {
				r := c.resp
				return &r, nil
			}
			svc, repo, db := newSSLTestService(t, v, "store", "pass")
			seedSSLSession(t, repo, "SSL-B", 50000)
			if _, err := svc.ExecuteSSLPayment(context.Background(), "SSL-B", "VAL1", "BANK1"); err == nil {
				t.Fatal("payment must be rejected")
			}
			if sessionStatus(t, db, "SSL-B") != "initiated" {
				t.Fatal("rejected payment must not mark the session successful")
			}
		})
	}
}

func TestSSLValidPaymentIsIdempotent(t *testing.T) {
	calls := 0
	v := func(context.Context, string, string, string, string) (*sslValidation, error) {
		calls++
		return &sslValidation{Status: "VALID", TranID: "SSL-C", Amount: "500.00", CurrencyType: "BDT", BankTranID: "BANK-C"}, nil
	}
	svc, repo, db := newSSLTestService(t, v, "store", "pass")
	seedSSLSession(t, repo, "SSL-C", 50000)

	for i := 0; i < 3; i++ {
		if _, err := svc.ExecuteSSLPayment(context.Background(), "SSL-C", "VAL1", "BANK1"); err != nil {
			t.Fatalf("attempt %d: %v", i, err)
		}
	}
	if sessionStatus(t, db, "SSL-C") != "success" {
		t.Fatal("valid payment must be recorded")
	}
	if calls != 1 {
		t.Fatalf("replayed callbacks must not re-validate or re-process, validator calls=%d", calls)
	}
}
