package payment

import "testing"

const okEvent = `{"id":"evt_1","type":"payment_intent.succeeded","data":{"object":{"id":"pi_1","amount":1250,"amount_received":1250,"currency":"gbp","status":"succeeded","metadata":{"order_id":"o1"}}}}`

func TestParseStripeEvent(t *testing.T) {
	ev, err := parseStripeEvent([]byte(okEvent))
	if err != nil || ev.Type != "payment_intent.succeeded" || ev.Data.Object.ID != "pi_1" || ev.Data.Object.Metadata["order_id"] != "o1" {
		t.Fatalf("got %+v %v", ev, err)
	}
	for _, bad := range []string{`{}`, `not json`, `{"id":"x"}`} {
		if _, err := parseStripeEvent([]byte(bad)); err == nil {
			t.Errorf("%q must be rejected", bad)
		}
	}
}

func TestValidateStripeSuccess(t *testing.T) {
	ev, _ := parseStripeEvent([]byte(okEvent))
	if err := validateStripeSuccess(ev, 1250, "GBP"); err != nil {
		t.Fatalf("valid payment rejected: %v", err)
	}
	if validateStripeSuccess(ev, 1251, "GBP") == nil {
		t.Error("amount mismatch accepted")
	}
	if validateStripeSuccess(ev, 1250, "BDT") == nil {
		t.Error("currency mismatch accepted")
	}
	ev.Data.Object.Status = "requires_payment_method"
	if validateStripeSuccess(ev, 1250, "GBP") == nil {
		t.Error("unsucceeded intent accepted")
	}
}
