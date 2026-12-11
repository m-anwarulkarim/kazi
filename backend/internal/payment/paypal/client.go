// Package paypal provides a dependency-free PayPal v2 Checkout client
// for creating and capturing international PayPal orders.
package paypal

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	SandboxBaseURL = "https://api-m.sandbox.paypal.com"
	LiveBaseURL    = "https://api-m.paypal.com"
)

type Config struct {
	ClientID     string
	ClientSecret string
	IsSandbox    bool
	ReturnURL    string
	CancelURL    string
}

type Client struct {
	cfg        Config
	baseURL    string
	httpClient *http.Client

	mu       sync.Mutex
	token    string
	tokenExp time.Time
}

func NewClient(cfg Config) *Client {
	baseURL := LiveBaseURL
	if cfg.IsSandbox {
		baseURL = SandboxBaseURL
	}
	return &Client{
		cfg:        cfg,
		baseURL:    baseURL,
		httpClient: &http.Client{Timeout: 25 * time.Second},
	}
}

type tokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
}

// getAccessToken fetches or returns cached OAuth bearer token
func (c *Client) getAccessToken(ctx context.Context) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.token != "" && time.Now().Before(c.tokenExp) {
		return c.token, nil
	}

	if c.cfg.ClientID == "" || c.cfg.ClientSecret == "" {
		return "", errors.New("paypal: client ID or secret not configured")
	}

	endpoint := c.baseURL + "/v1/oauth2/token"
	data := url.Values{"grant_type": {"client_credentials"}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(data.Encode()))
	if err != nil {
		return "", err
	}

	auth := base64.StdEncoding.EncodeToString([]byte(c.cfg.ClientID + ":" + c.cfg.ClientSecret))
	req.Header.Set("Authorization", "Basic "+auth)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("paypal token request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		b, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("paypal token rejected (%d): %s", resp.StatusCode, string(b))
	}

	var tr tokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tr); err != nil {
		return "", err
	}

	c.token = tr.AccessToken
	// refresh 60 seconds before expiry
	c.tokenExp = time.Now().Add(time.Duration(tr.ExpiresIn-60) * time.Second)
	return c.token, nil
}

type CreateOrderInput struct {
	OrderID     string // internal KAZI order ID
	OrderNumber string
	AmountValue float64 // formatted as string e.g. "25.00"
	Currency    string  // e.g. "USD", "GBP", "EUR"
	Description string
	ReturnURL   string
	CancelURL   string
}

type OrderResponse struct {
	ID               string `json:"id"`
	Status           string `json:"status"` // CREATED, SAVED, APPROVED, VOIDED, COMPLETED, PAYER_ACTION_REQUIRED
	ApprovalLink     string `json:"approval_link,omitempty"`
	CapturedValue    string `json:"captured_value,omitempty"`
	CapturedCurrency string `json:"captured_currency,omitempty"`
	ReferenceID      string `json:"reference_id,omitempty"`
}

// CreateOrder initiates a PayPal order and returns the approval URL for the customer
func (c *Client) CreateOrder(ctx context.Context, in CreateOrderInput) (*OrderResponse, error) {
	token, err := c.getAccessToken(ctx)
	if err != nil {
		return nil, err
	}

	returnURL := in.ReturnURL
	if returnURL == "" {
		returnURL = c.cfg.ReturnURL
	}
	cancelURL := in.CancelURL
	if cancelURL == "" {
		cancelURL = c.cfg.CancelURL
	}

	curr := strings.ToUpper(strings.TrimSpace(in.Currency))
	if curr == "" {
		curr = "USD"
	}

	payload := map[string]interface{}{
		"intent": "CAPTURE",
		"purchase_units": []map[string]interface{}{
			{
				"reference_id": in.OrderID,
				"description":  in.Description,
				"custom_id":    in.OrderNumber,
				"amount": map[string]interface{}{
					"currency_code": curr,
					"value":         fmt.Sprintf("%.2f", in.AmountValue),
				},
			},
		},
		"application_context": map[string]interface{}{
			"brand_name":   "KAZI",
			"landing_page": "BILLING",
			"user_action":  "PAY_NOW",
			"return_url":   returnURL,
			"cancel_url":   cancelURL,
		},
	}

	bodyBytes, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/v2/checkout/orders", bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("paypal create order failed: %w", err)
	}
	defer resp.Body.Close()

	respBytes, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("paypal order creation rejected (%d): %s", resp.StatusCode, string(respBytes))
	}

	var raw struct {
		ID     string `json:"id"`
		Status string `json:"status"`
		Links  []struct {
			Href   string `json:"href"`
			Rel    string `json:"rel"`
			Method string `json:"method"`
		} `json:"links"`
	}
	if err := json.Unmarshal(respBytes, &raw); err != nil {
		return nil, err
	}

	approval := ""
	for _, l := range raw.Links {
		if l.Rel == "approve" {
			approval = l.Href
			break
		}
	}

	return &OrderResponse{
		ID:           raw.ID,
		Status:       raw.Status,
		ApprovalLink: approval,
	}, nil
}

// CaptureOrder captures funds for an approved PayPal order
func (c *Client) CaptureOrder(ctx context.Context, paypalOrderID string) (*OrderResponse, error) {
	token, err := c.getAccessToken(ctx)
	if err != nil {
		return nil, err
	}

	endpoint := fmt.Sprintf("%s/v2/checkout/orders/%s/capture", c.baseURL, paypalOrderID)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewBuffer([]byte("{}")))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("paypal capture failed: %w", err)
	}
	defer resp.Body.Close()

	respBytes, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("paypal capture rejected (%d): %s", resp.StatusCode, string(respBytes))
	}

	var raw struct {
		ID            string `json:"id"`
		Status        string `json:"status"`
		PurchaseUnits []struct {
			ReferenceID string `json:"reference_id"`
			CustomID    string `json:"custom_id"`
			Payments    struct {
				Captures []struct {
					Status string `json:"status"`
					Amount struct {
						CurrencyCode string `json:"currency_code"`
						Value        string `json:"value"`
					} `json:"amount"`
				} `json:"captures"`
			} `json:"payments"`
		} `json:"purchase_units"`
	}
	if err := json.Unmarshal(respBytes, &raw); err != nil {
		return nil, err
	}

	out := &OrderResponse{
		ID:     raw.ID,
		Status: raw.Status,
	}
	if len(raw.PurchaseUnits) > 0 {
		pu := raw.PurchaseUnits[0]
		if pu.CustomID != "" {
			out.ReferenceID = pu.CustomID
		} else {
			out.ReferenceID = pu.ReferenceID
		}
		if len(pu.Payments.Captures) > 0 {
			cap0 := pu.Payments.Captures[0]
			out.CapturedValue = cap0.Amount.Value
			out.CapturedCurrency = cap0.Amount.CurrencyCode
		}
	}
	return out, nil
}
