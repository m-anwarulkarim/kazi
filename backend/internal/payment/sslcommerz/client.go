package sslcommerz

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"go.uber.org/zap"
)

const (
	defaultTimeout    = 15 * time.Second
	sandboxBaseURL    = "https://sandbox.sslcommerz.com"
	productionBaseURL = "https://securepay.sslcommerz.com"
)

var (
	ErrSessionInitFailed = errors.New("failed to initialize SSLCommerz payment session")
	ErrValidationFailed  = errors.New("failed to validate SSLCommerz payment")
	ErrInvalidConfig     = errors.New("invalid SSLCommerz store credentials")
)

type Config struct {
	BaseURL    string
	StoreID    string
	StorePass  string
	IsSandbox  bool
	SuccessURL string
	FailURL    string
	CancelURL  string
	IPNURL     string
}

type Client interface {
	InitSession(ctx context.Context, req *InitSessionRequest) (*InitSessionResponse, error)
	ValidatePayment(ctx context.Context, valID string) (*ValidationResponse, error)
}

type client struct {
	cfg        Config
	httpClient *http.Client
	logger     *zap.Logger
}

func NewClient(cfg Config, logger *zap.Logger) Client {
	if logger == nil {
		logger = zap.NewNop()
	}

	baseURL := strings.TrimRight(cfg.BaseURL, "/")
	if baseURL == "" {
		if cfg.IsSandbox {
			baseURL = sandboxBaseURL
		} else {
			baseURL = productionBaseURL
		}
	}
	cfg.BaseURL = baseURL

	return &client{
		cfg: cfg,
		httpClient: &http.Client{
			Timeout: defaultTimeout,
		},
		logger: logger,
	}
}

func (c *client) InitSession(ctx context.Context, req *InitSessionRequest) (*InitSessionResponse, error) {
	if c.cfg.StoreID == "" || c.cfg.StorePass == "" {
		return nil, ErrInvalidConfig
	}

	storeID := req.StoreID
	if storeID == "" {
		storeID = c.cfg.StoreID
	}
	storePass := req.StorePass
	if storePass == "" {
		storePass = c.cfg.StorePass
	}

	successURL := req.SuccessURL
	if successURL == "" {
		successURL = c.cfg.SuccessURL
	}
	failURL := req.FailURL
	if failURL == "" {
		failURL = c.cfg.FailURL
	}
	cancelURL := req.CancelURL
	if cancelURL == "" {
		cancelURL = c.cfg.CancelURL
	}
	ipnURL := req.IPNURL
	if ipnURL == "" {
		ipnURL = c.cfg.IPNURL
	}

	currency := req.Currency
	if currency == "" {
		currency = "BDT"
	}
	prodCategory := req.ProductCategory
	if prodCategory == "" {
		prodCategory = "General"
	}
	prodName := req.ProductName
	if prodName == "" {
		prodName = "KAZI Service"
	}
	prodProfile := req.ProductProfile
	if prodProfile == "" {
		prodProfile = "general"
	}
	shippingMethod := req.ShippingMethod
	if shippingMethod == "" {
		shippingMethod = "NO"
	}

	cusName := req.CustomerName
	if cusName == "" {
		cusName = "Customer"
	}
	cusEmail := req.CustomerEmail
	if cusEmail == "" {
		cusEmail = "customer@kaziapp.com"
	}
	cusAdd1 := req.CustomerAdd1
	if cusAdd1 == "" {
		cusAdd1 = "Dhaka, Bangladesh"
	}
	cusCity := req.CustomerCity
	if cusCity == "" {
		cusCity = "Dhaka"
	}
	cusPost := req.CustomerPostcode
	if cusPost == "" {
		cusPost = "1200"
	}
	cusCountry := req.CustomerCountry
	if cusCountry == "" {
		cusCountry = "Bangladesh"
	}
	cusPhone := req.CustomerPhone
	if cusPhone == "" {
		cusPhone = "01700000000"
	}

	form := url.Values{}
	form.Set("store_id", storeID)
	form.Set("store_passwd", storePass)
	form.Set("total_amount", fmt.Sprintf("%.2f", req.TotalAmount))
	form.Set("currency", currency)
	form.Set("tran_id", req.TranID)
	form.Set("success_url", successURL)
	form.Set("fail_url", failURL)
	form.Set("cancel_url", cancelURL)
	if ipnURL != "" {
		form.Set("ipn_url", ipnURL)
	}

	form.Set("cus_name", cusName)
	form.Set("cus_email", cusEmail)
	form.Set("cus_add1", cusAdd1)
	form.Set("cus_city", cusCity)
	form.Set("cus_postcode", cusPost)
	form.Set("cus_country", cusCountry)
	form.Set("cus_phone", cusPhone)

	form.Set("shipping_method", shippingMethod)
	form.Set("product_name", prodName)
	form.Set("product_category", prodCategory)
	form.Set("product_profile", prodProfile)

	if req.MultiCardName != "" {
		form.Set("multi_card_name", req.MultiCardName)
	}

	if req.ValueA != "" {
		form.Set("value_a", req.ValueA)
	}
	if req.ValueB != "" {
		form.Set("value_b", req.ValueB)
	}
	if req.ValueC != "" {
		form.Set("value_c", req.ValueC)
	}
	if req.ValueD != "" {
		form.Set("value_d", req.ValueD)
	}

	initURL := fmt.Sprintf("%s/gwprocess/v4/api.php", c.cfg.BaseURL)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, initURL, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, fmt.Errorf("create http request failed: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	// Use standard browser User-Agent so bot protection in SSLCommerz doesn't drop request
	httpReq.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")

	c.logger.Debug("Initiating SSLCommerz payment session",
		zap.String("tran_id", req.TranID),
		zap.Float64("amount", req.TotalAmount),
		zap.String("init_url", initURL),
	)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrSessionInitFailed, err)
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		c.logger.Error("SSLCommerz returned non-200 status",
			zap.Int("status_code", resp.StatusCode),
			zap.String("body", string(bodyBytes)),
		)
		return nil, fmt.Errorf("%w: HTTP status %d", ErrSessionInitFailed, resp.StatusCode)
	}

	var sessionResp InitSessionResponse
	if err := json.Unmarshal(bodyBytes, &sessionResp); err != nil {
		return nil, fmt.Errorf("failed to parse SSLCommerz response: %w (body: %s)", err, string(bodyBytes))
	}

	if sessionResp.Status != "SUCCESS" {
		c.logger.Warn("SSLCommerz session creation failed",
			zap.String("status", sessionResp.Status),
			zap.String("failed_reason", sessionResp.FailedReason),
		)
		return nil, fmt.Errorf("%w: %s", ErrSessionInitFailed, sessionResp.FailedReason)
	}

	if sessionResp.GatewayPageURL == "" && sessionResp.RedirectGatewayURL != "" {
		sessionResp.GatewayPageURL = sessionResp.RedirectGatewayURL
	}

	return &sessionResp, nil
}

func (c *client) ValidatePayment(ctx context.Context, valID string) (*ValidationResponse, error) {
	if c.cfg.StoreID == "" || c.cfg.StorePass == "" {
		return nil, ErrInvalidConfig
	}
	if strings.TrimSpace(valID) == "" {
		return nil, errors.New("val_id cannot be empty")
	}

	q := url.Values{}
	q.Set("val_id", valID)
	q.Set("store_id", c.cfg.StoreID)
	q.Set("store_passwd", c.cfg.StorePass)
	q.Set("format", "json")

	valURL := fmt.Sprintf("%s/validator/api/validationserverAPI.php?%s", c.cfg.BaseURL, q.Encode())
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, valURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create validation request failed: %w", err)
	}

	httpReq.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrValidationFailed, err)
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read validation body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: HTTP status %d", ErrValidationFailed, resp.StatusCode)
	}

	var valResp ValidationResponse
	if err := json.Unmarshal(bodyBytes, &valResp); err != nil {
		return nil, fmt.Errorf("failed to parse validation response: %w (body: %s)", err, string(bodyBytes))
	}

	if valResp.Status != "VALID" && valResp.Status != "VALIDATED" {
		c.logger.Warn("SSLCommerz validation status not valid",
			zap.String("status", valResp.Status),
			zap.String("val_id", valID),
			zap.String("error", valResp.ErrorMessage),
		)
		return &valResp, fmt.Errorf("%w: status %s", ErrValidationFailed, valResp.Status)
	}

	return &valResp, nil
}
