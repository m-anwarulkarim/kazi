// Package stripe is a minimal, dependency-free Stripe client for UK card payments:
// PaymentIntents (cards, Apple Pay, Google Pay via automatic payment methods) and webhook verification.
package stripe

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const DefaultBaseURL = "https://api.stripe.com"

type Client struct {
	SecretKey string
	BaseURL   string
	HTTP      *http.Client
}

func New(secretKey string) *Client {
	return &Client{SecretKey: secretKey, BaseURL: DefaultBaseURL, HTTP: &http.Client{Timeout: 20 * time.Second}}
}

type PaymentIntentInput struct {
	AmountMinor    int64  // pence for GBP
	Currency       string // ISO code, e.g. "GBP"
	OrderID        string
	Description    string
	ReceiptEmail   string
	IdempotencyKey string // required: a retry must never double-charge
}

type PaymentIntent struct {
	ID           string `json:"id"`
	ClientSecret string `json:"client_secret"`
	Status       string `json:"status"`
	Amount       int64  `json:"amount"`
	Currency     string `json:"currency"`
}

type apiError struct {
	Error struct {
		Type    string `json:"type"`
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

// CreatePaymentIntent creates a PaymentIntent. The browser/app confirms it with the returned client secret.
func (c *Client) CreatePaymentIntent(ctx context.Context, in PaymentIntentInput) (*PaymentIntent, error) {
	if c.SecretKey == "" {
		return nil, errors.New("stripe: secret key not configured")
	}
	if in.AmountMinor <= 0 {
		return nil, errors.New("stripe: amount must be positive")
	}
	if strings.TrimSpace(in.Currency) == "" || strings.TrimSpace(in.IdempotencyKey) == "" {
		return nil, errors.New("stripe: currency and idempotency key are required")
	}
	form := url.Values{}
	form.Set("amount", strconv.FormatInt(in.AmountMinor, 10))
	form.Set("currency", strings.ToLower(strings.TrimSpace(in.Currency)))
	form.Set("automatic_payment_methods[enabled]", "true")
	if in.OrderID != "" {
		form.Set("metadata[order_id]", in.OrderID)
	}
	if in.Description != "" {
		form.Set("description", in.Description)
	}
	if in.ReceiptEmail != "" {
		form.Set("receipt_email", in.ReceiptEmail)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(c.BaseURL, "/")+"/v1/payment_intents", strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.SecretKey)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Idempotency-Key", in.IdempotencyKey)

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("stripe: request failed: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode/100 != 2 {
		var ae apiError
		_ = json.Unmarshal(body, &ae)
		return nil, fmt.Errorf("stripe: %d %s: %s", resp.StatusCode, ae.Error.Code, ae.Error.Message)
	}
	var pi PaymentIntent
	if err := json.Unmarshal(body, &pi); err != nil {
		return nil, fmt.Errorf("stripe: bad response: %w", err)
	}
	return &pi, nil
}

// VerifyWebhook checks the Stripe-Signature header (t=...,v1=...) against the raw request body.
// Reject anything outside the tolerance window to stop replayed events.
func VerifyWebhook(payload []byte, sigHeader, secret string, tolerance time.Duration, now time.Time) error {
	if secret == "" {
		return errors.New("stripe: webhook secret not configured")
	}
	var ts int64
	var sigs []string
	for _, part := range strings.Split(sigHeader, ",") {
		kv := strings.SplitN(strings.TrimSpace(part), "=", 2)
		if len(kv) != 2 {
			continue
		}
		switch kv[0] {
		case "t":
			v, err := strconv.ParseInt(kv[1], 10, 64)
			if err != nil {
				return errors.New("stripe: bad timestamp")
			}
			ts = v
		case "v1":
			sigs = append(sigs, kv[1])
		}
	}
	if ts == 0 || len(sigs) == 0 {
		return errors.New("stripe: malformed signature header")
	}
	if d := now.Sub(time.Unix(ts, 0)); d > tolerance || d < -tolerance {
		return errors.New("stripe: timestamp outside tolerance")
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(strconv.FormatInt(ts, 10)))
	mac.Write([]byte("."))
	mac.Write(payload)
	want := mac.Sum(nil)
	for _, s := range sigs {
		got, err := hex.DecodeString(s)
		if err == nil && hmac.Equal(got, want) {
			return nil
		}
	}
	return errors.New("stripe: signature mismatch")
}
