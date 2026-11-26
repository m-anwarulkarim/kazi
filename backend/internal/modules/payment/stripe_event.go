package payment

import (
	"encoding/json"
	"errors"
	"strings"
)

// stripeEvent is the subset of a Stripe webhook event the platform needs.
type stripeEvent struct {
	ID   string `json:"id"`
	Type string `json:"type"`
	Data struct {
		Object struct {
			ID       string            `json:"id"`
			Amount   int64             `json:"amount"`
			Received int64             `json:"amount_received"`
			Currency string            `json:"currency"`
			Status   string            `json:"status"`
			Metadata map[string]string `json:"metadata"`
		} `json:"object"`
	} `json:"data"`
}

func parseStripeEvent(payload []byte) (*stripeEvent, error) {
	var ev stripeEvent
	if err := json.Unmarshal(payload, &ev); err != nil {
		return nil, err
	}
	if ev.ID == "" || ev.Type == "" {
		return nil, errors.New("stripe: malformed event")
	}
	return &ev, nil
}

// validateStripeSuccess re-checks a succeeded PaymentIntent against what WE stored when the session was
// created: the amount must equal the stored order total and the currency must be the order's currency.
// Nothing the browser or the event body claims about the price is trusted on its own.
func validateStripeSuccess(ev *stripeEvent, storedAmountMinor int64, orderCurrency string) error {
	o := ev.Data.Object
	if o.Status != "" && o.Status != "succeeded" {
		return errors.New("payment intent is not succeeded")
	}
	paid := o.Received
	if paid == 0 {
		paid = o.Amount
	}
	if paid != storedAmountMinor {
		return ErrAmountMismatch
	}
	if !strings.EqualFold(o.Currency, orderCurrency) {
		return errors.New("currency mismatch")
	}
	return nil
}
