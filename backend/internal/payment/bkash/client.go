package bkash

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

const (
	tokenRedisKey  = "bkash:id_token"
	defaultTimeout = 15 * time.Second
)

var (
	ErrTokenGrantFailed   = errors.New("failed to obtain bKash auth token")
	ErrCreatePaymentFail  = errors.New("failed to create bKash payment session")
	ErrExecutePaymentFail = errors.New("failed to execute bKash payment")
	ErrInvalidCredentials = errors.New("invalid bKash merchant credentials")
)

type Config struct {
	BaseURL     string
	AppKey      string
	AppSecret   string
	Username    string
	Password    string
	CallbackURL string
}

type Client interface {
	GrantToken(ctx context.Context) (string, error)
	CreatePayment(ctx context.Context, req *CreatePaymentRequest) (*CreatePaymentResponse, error)
	ExecutePayment(ctx context.Context, paymentID string) (*ExecutePaymentResponse, error)
	QueryPayment(ctx context.Context, paymentID string) (*QueryPaymentResponse, error)
	RefundPayment(ctx context.Context, req *RefundPaymentRequest) (*RefundPaymentResponse, error)
	DisburseB2C(ctx context.Context, req *DisburseRequest) (*DisburseResponse, error)
}

type client struct {
	cfg        Config
	rdb        *redis.Client
	httpClient *http.Client
	logger     *zap.Logger
}

func NewClient(cfg Config, rdb *redis.Client, logger *zap.Logger) Client {
	if logger == nil {
		logger = zap.NewNop()
	}
	baseURL := strings.TrimRight(cfg.BaseURL, "/")
	if baseURL == "" {
		baseURL = "https://tokenized.sandbox.bka.sh/v1.2.0-beta"
	}
	cfg.BaseURL = baseURL

	return &client{
		cfg: cfg,
		rdb: rdb,
		httpClient: &http.Client{
			Timeout: defaultTimeout,
		},
		logger: logger,
	}
}

func (c *client) GrantToken(ctx context.Context) (string, error) {
	// 1. Try to read from Redis cache
	if c.rdb != nil {
		val, err := c.rdb.Get(ctx, tokenRedisKey).Result()
		if err == nil && val != "" {
			return val, nil
		}
	}

	// 2. Request new token from bKash
	url := fmt.Sprintf("%s/tokenized/checkout/token/grant", c.cfg.BaseURL)
	reqBody := GrantTokenRequest{
		AppKey:    c.cfg.AppKey,
		AppSecret: c.cfg.AppSecret,
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(bodyBytes))
	if err != nil {
		return "", err
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set("username", c.cfg.Username)
	httpReq.Header.Set("password", c.cfg.Password)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		c.logger.Error("bKash GrantToken network error", zap.Error(err), zap.String("url", url))
		return "", fmt.Errorf("%w: %v", ErrTokenGrantFailed, err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
	if err != nil {
		return "", err
	}

	var res GrantTokenResponse
	if err := json.Unmarshal(respBytes, &res); err != nil {
		c.logger.Error("bKash GrantToken JSON unmarshal failed", zap.Error(err), zap.String("raw", string(respBytes)))
		return "", fmt.Errorf("%w: invalid response format", ErrTokenGrantFailed)
	}

	if res.StatusCode != "0000" && res.StatusCode != "" {
		c.logger.Warn("bKash GrantToken returned error status",
			zap.String("statusCode", res.StatusCode),
			zap.String("statusMessage", res.StatusMessage))
		return "", fmt.Errorf("%w: [%s] %s", ErrTokenGrantFailed, res.StatusCode, res.StatusMessage)
	}

	if res.IDToken == "" {
		return "", errors.New("bKash GrantToken returned empty id_token")
	}

	// 3. Cache token in Redis (subtract 2 minutes for safety margin)
	ttl := time.Duration(res.ExpiresIn)*time.Second - 2*time.Minute
	if ttl <= 0 {
		ttl = 50 * time.Minute
	}
	if c.rdb != nil {
		_ = c.rdb.Set(ctx, tokenRedisKey, res.IDToken, ttl).Err()
	}

	return res.IDToken, nil
}

func (c *client) CreatePayment(ctx context.Context, req *CreatePaymentRequest) (*CreatePaymentResponse, error) {
	token, err := c.GrantToken(ctx)
	if err != nil {
		return nil, fmt.Errorf("bKash auth failed: %w", err)
	}

	if req.Mode == "" {
		req.Mode = "0011"
	}
	if req.Currency == "" {
		req.Currency = "BDT"
	}
	if req.Intent == "" {
		req.Intent = "sale"
	}
	if req.CallbackURL == "" {
		req.CallbackURL = c.cfg.CallbackURL
	}

	url := fmt.Sprintf("%s/tokenized/checkout/create", c.cfg.BaseURL)
	bodyBytes, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set("authorization", token)
	httpReq.Header.Set("x-app-key", c.cfg.AppKey)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		c.logger.Error("bKash CreatePayment network error", zap.Error(err), zap.String("url", url))
		return nil, fmt.Errorf("%w: %v", ErrCreatePaymentFail, err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
	if err != nil {
		return nil, err
	}

	var res CreatePaymentResponse
	if err := json.Unmarshal(respBytes, &res); err != nil {
		c.logger.Error("bKash CreatePayment JSON unmarshal failed", zap.Error(err), zap.String("raw", string(respBytes)))
		return nil, fmt.Errorf("%w: invalid response format", ErrCreatePaymentFail)
	}

	if res.StatusCode != "0000" && res.StatusCode != "" {
		c.logger.Warn("bKash CreatePayment error",
			zap.String("statusCode", res.StatusCode),
			zap.String("statusMessage", res.StatusMessage))
		return nil, fmt.Errorf("%w: [%s] %s", ErrCreatePaymentFail, res.StatusCode, res.StatusMessage)
	}

	return &res, nil
}

func (c *client) ExecutePayment(ctx context.Context, paymentID string) (*ExecutePaymentResponse, error) {
	token, err := c.GrantToken(ctx)
	if err != nil {
		return nil, fmt.Errorf("bKash auth failed: %w", err)
	}

	url := fmt.Sprintf("%s/tokenized/checkout/execute", c.cfg.BaseURL)
	reqBody := ExecutePaymentRequest{
		PaymentID: paymentID,
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set("authorization", token)
	httpReq.Header.Set("x-app-key", c.cfg.AppKey)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		c.logger.Error("bKash ExecutePayment network error", zap.Error(err), zap.String("url", url))
		return nil, fmt.Errorf("%w: %v", ErrExecutePaymentFail, err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
	if err != nil {
		return nil, err
	}

	var res ExecutePaymentResponse
	if err := json.Unmarshal(respBytes, &res); err != nil {
		c.logger.Error("bKash ExecutePayment JSON unmarshal failed", zap.Error(err), zap.String("raw", string(respBytes)))
		return nil, fmt.Errorf("%w: invalid response format", ErrExecutePaymentFail)
	}

	if res.StatusCode != "0000" && res.StatusCode != "" {
		c.logger.Warn("bKash ExecutePayment error",
			zap.String("statusCode", res.StatusCode),
			zap.String("statusMessage", res.StatusMessage))
		return nil, fmt.Errorf("%w: [%s] %s", ErrExecutePaymentFail, res.StatusCode, res.StatusMessage)
	}

	return &res, nil
}

func (c *client) QueryPayment(ctx context.Context, paymentID string) (*QueryPaymentResponse, error) {
	token, err := c.GrantToken(ctx)
	if err != nil {
		return nil, fmt.Errorf("bKash auth failed: %w", err)
	}

	url := fmt.Sprintf("%s/tokenized/checkout/payment/status", c.cfg.BaseURL)
	reqBody := QueryPaymentRequest{
		PaymentID: paymentID,
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set("authorization", token)
	httpReq.Header.Set("x-app-key", c.cfg.AppKey)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
	if err != nil {
		return nil, err
	}

	var res QueryPaymentResponse
	if err := json.Unmarshal(respBytes, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

func (c *client) DisburseB2C(ctx context.Context, req *DisburseRequest) (*DisburseResponse, error) {
	token, err := c.GrantToken(ctx)
	if err != nil {
		return nil, fmt.Errorf("bKash auth failed: %w", err)
	}

	url := fmt.Sprintf("%s/tokenized/checkout/payment/disburse", c.cfg.BaseURL)
	bodyBytes, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set("authorization", token)
	httpReq.Header.Set("x-app-key", c.cfg.AppKey)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		c.logger.Error("bKash DisburseB2C network error", zap.Error(err), zap.String("url", url))
		return nil, fmt.Errorf("bkash disburse network error: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
	if err != nil {
		return nil, err
	}

	var res DisburseResponse
	if err := json.Unmarshal(respBytes, &res); err != nil {
		c.logger.Error("bKash DisburseB2C JSON unmarshal failed", zap.Error(err), zap.String("raw", string(respBytes)))
		return nil, fmt.Errorf("bkash disburse: invalid response format: %w", err)
	}

	if res.StatusCode != "0000" && res.StatusCode != "" {
		c.logger.Warn("bKash DisburseB2C error",
			zap.String("statusCode", res.StatusCode),
			zap.String("statusMessage", res.StatusMessage),
			zap.String("invoice", req.MerchantInvoiceNumber))
		return nil, fmt.Errorf("bkash disburse failed: [%s] %s", res.StatusCode, res.StatusMessage)
	}
	if res.TransactionStatus != "Completed" {
		return nil, fmt.Errorf("bkash disburse: unexpected status %q (trxID=%s)", res.TransactionStatus, res.TrxID)
	}

	return &res, nil
}

func (c *client) RefundPayment(ctx context.Context, req *RefundPaymentRequest) (*RefundPaymentResponse, error) {
	token, err := c.GrantToken(ctx)
	if err != nil {
		return nil, fmt.Errorf("bKash auth failed: %w", err)
	}

	url := fmt.Sprintf("%s/tokenized/checkout/payment/refund", c.cfg.BaseURL)
	bodyBytes, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set("authorization", token)
	httpReq.Header.Set("x-app-key", c.cfg.AppKey)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
	if err != nil {
		return nil, err
	}

	var res RefundPaymentResponse
	if err := json.Unmarshal(respBytes, &res); err != nil {
		return nil, err
	}

	return &res, nil
}
