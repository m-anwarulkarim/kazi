package stripe

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"
)

func sign(payload, secret string, ts int64) string {
	m := hmac.New(sha256.New, []byte(secret))
	m.Write([]byte(strconv.FormatInt(ts, 10) + "." + payload))
	return fmt.Sprintf("t=%d,v1=%s", ts, hex.EncodeToString(m.Sum(nil)))
}

func TestVerifyWebhook(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	body := `{"id":"evt_1"}`
	good := sign(body, "whsec_x", now.Unix())
	if err := VerifyWebhook([]byte(body), good, "whsec_x", 5*time.Minute, now); err != nil {
		t.Fatalf("valid signature rejected: %v", err)
	}
	if VerifyWebhook([]byte(body+" "), good, "whsec_x", 5*time.Minute, now) == nil {
		t.Error("tampered body accepted")
	}
	if VerifyWebhook([]byte(body), good, "other", 5*time.Minute, now) == nil {
		t.Error("wrong secret accepted")
	}
	old := sign(body, "whsec_x", now.Add(-time.Hour).Unix())
	if VerifyWebhook([]byte(body), old, "whsec_x", 5*time.Minute, now) == nil {
		t.Error("replayed old event accepted")
	}
	if VerifyWebhook([]byte(body), "garbage", "whsec_x", time.Minute, now) == nil || VerifyWebhook([]byte(body), good, "", time.Minute, now) == nil {
		t.Error("malformed header or empty secret accepted")
	}
}

func TestCreatePaymentIntent(t *testing.T) {
	var gotAuth, gotIdem, gotCur, gotAmt string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		gotAuth, gotIdem = r.Header.Get("Authorization"), r.Header.Get("Idempotency-Key")
		gotCur, gotAmt = r.PostForm.Get("currency"), r.PostForm.Get("amount")
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{"id":"pi_1","client_secret":"pi_1_secret","status":"requires_payment_method","amount":1250,"currency":"gbp"}`))
	}))
	defer srv.Close()
	c := New("sk_test_123")
	c.BaseURL = srv.URL
	pi, err := c.CreatePaymentIntent(context.Background(), PaymentIntentInput{AmountMinor: 1250, Currency: "GBP", OrderID: "o1", IdempotencyKey: "k1"})
	if err != nil || pi.ID != "pi_1" || pi.ClientSecret == "" {
		t.Fatalf("got %+v %v", pi, err)
	}
	if gotAuth != "Bearer sk_test_123" || gotIdem != "k1" || gotCur != "gbp" || gotAmt != "1250" {
		t.Errorf("bad request: %q %q %q %q", gotAuth, gotIdem, gotCur, gotAmt)
	}
}

func TestCreatePaymentIntentValidationAndErrors(t *testing.T) {
	c := New("sk")
	for _, in := range []PaymentIntentInput{{AmountMinor: 0, Currency: "GBP", IdempotencyKey: "k"}, {AmountMinor: 5, Currency: "", IdempotencyKey: "k"}, {AmountMinor: 5, Currency: "GBP"}} {
		if _, err := c.CreatePaymentIntent(context.Background(), in); err == nil {
			t.Errorf("expected validation error for %+v", in)
		}
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(402)
		_, _ = w.Write([]byte(`{"error":{"type":"card_error","code":"card_declined","message":"Your card was declined."}}`))
	}))
	defer srv.Close()
	c.BaseURL = srv.URL
	if _, err := c.CreatePaymentIntent(context.Background(), PaymentIntentInput{AmountMinor: 5, Currency: "GBP", IdempotencyKey: "k"}); err == nil {
		t.Fatal("402 must be an error")
	}
	if _, err := New("").CreatePaymentIntent(context.Background(), PaymentIntentInput{AmountMinor: 5, Currency: "GBP", IdempotencyKey: "k"}); err == nil {
		t.Fatal("missing key must be an error")
	}
}
