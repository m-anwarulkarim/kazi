package payment

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/modules/wallet"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/kazi/delivery-platform/internal/shared/validator"
	"github.com/redis/go-redis/v9"
)

type PaymentHandler struct {
	service       PaymentService
	wallet        wallet.WalletService
	rdb           *redis.Client
	webhookSecret string
	clientURL     string
	stripe        StripeService
	paypal        PayPalService
}

func (h *PaymentHandler) SetRedis(rdb *redis.Client) {
	h.rdb = rdb
}

func (h *PaymentHandler) SetPayPal(ps PayPalService) {
	h.paypal = ps
}

func NewPaymentHandler(service PaymentService) *PaymentHandler {
	return &PaymentHandler{service: service}
}

// ConfigureSecurity wires the wallet service (for top-up intents), the shared
// secret used to authenticate webhooks, and the client URL for browser redirects.
func (h *PaymentHandler) ConfigureSecurity(ws wallet.WalletService, webhookSecret, clientURL string) {
	h.wallet = ws
	h.webhookSecret = webhookSecret
	h.clientURL = clientURL
}

const maxCallbackBody = 64 * 1024

func (h *PaymentHandler) RegisterRoutes(r chi.Router, authMiddleware func(http.Handler) http.Handler) {
	r.Get("/bkash/callback", h.BKashCallback)
	r.Post("/bkash/callback", h.BKashCallback)
	r.Get("/ssl/callback", h.SSLCallback)
	r.Post("/ssl/callback", h.SSLCallback)
	r.Post("/ssl/success", h.SSLCallback)
	r.Post("/ssl/fail", h.SSLCallback)
	r.Post("/ssl/cancel", h.SSLCallback)
	r.Post("/ssl/ipn", h.SSLCallback)
	r.Post("/wallet/topup/callback", h.WalletTopupCallback)
	r.Post("/stripe/webhook", h.StripeWebhook)
	r.Get("/subscriptions/plans", h.GetSubscriptionPlans)

	r.Group(func(protected chi.Router) {
		protected.Use(authMiddleware)

		protected.Get("/wallet", h.GetWallet)
		protected.With(middleware.RateLimitMiddleware(h.rdb, "wallet_topup", 15, 10*time.Minute)).Post("/wallet/topup", h.TopupWallet)
		protected.Get("/wallet/transactions", h.GetTransactions)

		protected.With(middleware.RateLimitMiddleware(h.rdb, "pay_checkout", 20, 10*time.Minute)).Post("/bkash/checkout", h.InitiateBKashCheckout)
		protected.With(middleware.RateLimitMiddleware(h.rdb, "pay_checkout", 20, 10*time.Minute)).Post("/ssl/checkout", h.InitiateSSLCheckout)
		protected.With(middleware.RateLimitMiddleware(h.rdb, "pay_checkout", 20, 10*time.Minute)).Post("/stripe/checkout", h.InitiateStripeCheckout)
		protected.With(middleware.RateLimitMiddleware(h.rdb, "pay_checkout", 20, 10*time.Minute)).Post("/paypal/checkout", h.InitiatePayPal)
		protected.With(middleware.RateLimitMiddleware(h.rdb, "pay_checkout", 20, 10*time.Minute)).Post("/paypal/capture", h.CapturePayPal)

		protected.Get("/riders/{riderId}/cash-limit", h.GetRiderCashLimit)
		protected.With(middleware.RequireRole("admin", "super_admin")).Post("/riders/{riderId}/deposit", h.RecordDeposit)

		protected.Get("/subscriptions/status", h.GetSubscriptionStatus)
		protected.Post("/subscriptions/subscribe", h.Subscribe)
		protected.Post("/subscriptions/cancel", h.CancelSubscription)
		protected.Get("/subscriptions/history", h.GetSubscriptionHistory)
	})
}

func (h *PaymentHandler) GetWallet(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	wallet, err := h.service.GetWallet(r.Context(), userID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Wallet retrieved", wallet)
}

// TopupWallet creates a PENDING top-up intent. The wallet is credited only after a
// verified confirmation (signed gateway callback or admin approval), never from this call.
func (h *PaymentHandler) TopupWallet(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	if h.wallet == nil {
		response.Error(w, http.StatusServiceUnavailable, "Top-up is not available")
		return
	}

	var req TopupWalletRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if math.IsNaN(req.Amount) || math.IsInf(req.Amount, 0) {
		response.Error(w, http.StatusBadRequest, "Invalid amount")
		return
	}

	intent, err := h.wallet.Topup(r.Context(), userID, &wallet.TopupRequest{
		Amount: int64(math.Round(req.Amount * 100)),
		Method: req.Method,
	})
	if err != nil {
		switch {
		case errors.Is(err, wallet.ErrInvalidTopupMethod), errors.Is(err, wallet.ErrTopupAmountRange):
			response.Error(w, http.StatusUnprocessableEntity, err.Error())
		case errors.Is(err, wallet.ErrTooManyPendingTopups):
			response.Error(w, http.StatusTooManyRequests, err.Error())
		default:
			response.Error(w, http.StatusInternalServerError, "Could not create the top-up request")
		}
		return
	}

	if intent.Status == "completed" {
		response.Success(w, http.StatusOK, "Wallet topped up successfully", intent)
		return
	}
	response.Success(w, http.StatusAccepted, "Top-up request created — your balance updates once the payment is confirmed", intent)
}

// WalletTopupCallback confirms a top-up. The body must be signed with
// PAYMENT_WEBHOOK_SECRET (HMAC-SHA256 hex in X-Kazi-Signature); the credited amount is
// always the amount recorded on the intent, and a repeated callback never credits twice.
func (h *PaymentHandler) WalletTopupCallback(w http.ResponseWriter, r *http.Request) {
	body, ok := h.readSignedBody(w, r)
	if !ok {
		return
	}
	if h.wallet == nil {
		response.Error(w, http.StatusServiceUnavailable, "Top-up is not available")
		return
	}

	var req WalletTopupCallbackRequest
	if err := json.Unmarshal(body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid callback body")
		return
	}
	if st := strings.ToLower(req.Status); st != "success" && st != "paid" && st != "completed" {
		response.Error(w, http.StatusBadRequest, "Payment was not successful")
		return
	}

	intent, credited, err := h.wallet.ConfirmTopup(r.Context(), req.PaymentRef, req.Amount, req.GatewayTxnID, "gateway-webhook")
	if err != nil {
		switch {
		case errors.Is(err, wallet.ErrTopupNotFound):
			response.Error(w, http.StatusNotFound, err.Error())
		case errors.Is(err, wallet.ErrTopupAmountMismatch), errors.Is(err, wallet.ErrTopupNotPending), errors.Is(err, wallet.ErrDuplicateGatewayTxn):
			response.Error(w, http.StatusConflict, err.Error())
		case errors.Is(err, wallet.ErrTopupInvalidInput):
			response.Error(w, http.StatusBadRequest, err.Error())
		default:
			response.Error(w, http.StatusInternalServerError, "Could not confirm the top-up")
		}
		return
	}
	response.Success(w, http.StatusOK, "Top-up confirmed", map[string]interface{}{"status": intent.Status, "credited": credited})
}

// readSignedBody reads a bounded body and verifies its HMAC signature; it writes the
// error response itself and returns ok=false on any failure (fail closed).
func (h *PaymentHandler) readSignedBody(w http.ResponseWriter, r *http.Request) ([]byte, bool) {
	if h.webhookSecret == "" {
		response.Error(w, http.StatusServiceUnavailable, "Payment callbacks are not configured")
		return nil, false
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, maxCallbackBody))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid callback body")
		return nil, false
	}
	if !VerifySignature(h.webhookSecret, body, r.Header.Get(signatureHeader)) {
		response.Error(w, http.StatusUnauthorized, "Invalid callback signature")
		return nil, false
	}
	return body, true
}

func (h *PaymentHandler) GetTransactions(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	transactions, err := h.service.GetTransactions(r.Context(), userID, limit, offset)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Wallet transactions ledger", transactions)
}

func (h *PaymentHandler) InitiateBKashCheckout(w http.ResponseWriter, r *http.Request) {
	var req BKashCheckoutRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	checkoutSession, err := h.service.InitiateBKashCheckout(r.Context(), userID, &req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "bKash checkout session created", checkoutSession)
}

func (h *PaymentHandler) BKashCallback(w http.ResponseWriter, r *http.Request) {
	clientURL := h.clientURL
	reqHost := r.Header.Get("X-Forwarded-Host")
	if reqHost == "" {
		reqHost = r.Host
	}
	if strings.Contains(reqHost, "localhost") || strings.Contains(reqHost, "127.0.0.1") {
		clientURL = "http://localhost:3000"
	} else if clientURL == "" {
		clientURL = "http://localhost:3000"
	}
	clientURL = strings.TrimRight(clientURL, "/")

	// 1. Extract paymentID and status from query parameters (standard bKash tokenized callback)
	paymentID := strings.TrimSpace(r.URL.Query().Get("paymentID"))
	status := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("status")))

	// 2. If not in query, check form parameters or JSON body
	if paymentID == "" {
		_ = r.ParseForm()
		paymentID = strings.TrimSpace(r.FormValue("paymentID"))
		if status == "" {
			status = strings.ToLower(strings.TrimSpace(r.FormValue("status")))
		}
	}
	if paymentID == "" && r.Body != nil {
		var req BKashCallbackRequest
		if err := json.NewDecoder(io.LimitReader(r.Body, maxCallbackBody)).Decode(&req); err == nil {
			paymentID = strings.TrimSpace(req.PaymentID)
			if status == "" {
				status = strings.ToLower(strings.TrimSpace(req.Status))
			}
		}
	}

	if paymentID == "" {
		http.Redirect(w, r, clientURL+"/wallet?status=failed&error=missing_payment_id", http.StatusSeeOther)
		return
	}

	// 3. Handle cancel or failure redirected by bKash
	if status == "cancel" || status == "cancelled" {
		http.Redirect(w, r, clientURL+"/wallet?status=cancelled", http.StatusSeeOther)
		return
	}
	if status == "failure" || status == "failed" {
		http.Redirect(w, r, clientURL+"/wallet?status=failed", http.StatusSeeOther)
		return
	}

	// 4. Finalize & execute the payment with bKash
	result, err := h.service.ExecuteBKashPayment(r.Context(), paymentID, "")
	if err != nil {
		http.Redirect(w, r, fmt.Sprintf("%s/wallet?status=failed&error=%s", clientURL, url.QueryEscape(err.Error())), http.StatusSeeOther)
		return
	}

	// 5. Redirect based on whether this was a top-up or an order
	if result.IsTopup {
		redirectTarget := fmt.Sprintf("%s/wallet?status=success&gateway=bkash&trxID=%s&amount=%.2f", clientURL, url.QueryEscape(result.TrxID), result.Amount)
		http.Redirect(w, r, redirectTarget, http.StatusSeeOther)
		return
	}

	if result.OrderID != uuid.Nil {
		redirectTarget := fmt.Sprintf("%s/orders/track/%s?payment=success&trxID=%s", clientURL, result.OrderID.String(), url.QueryEscape(result.TrxID))
		http.Redirect(w, r, redirectTarget, http.StatusSeeOther)
		return
	}

	http.Redirect(w, r, fmt.Sprintf("%s/wallet?status=success&trxID=%s", clientURL, url.QueryEscape(result.TrxID)), http.StatusSeeOther)
}

func (h *PaymentHandler) InitiateSSLCheckout(w http.ResponseWriter, r *http.Request) {
	var req SSLCheckoutRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	session, err := h.service.InitiateSSLCheckout(r.Context(), userID, &req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "SSLCommerz checkout session created", session)
}

func (h *PaymentHandler) SSLCallback(w http.ResponseWriter, r *http.Request) {
	clientURL := h.clientURL
	reqHost := r.Header.Get("X-Forwarded-Host")
	if reqHost == "" {
		reqHost = r.Host
	}
	if strings.Contains(reqHost, "localhost") || strings.Contains(reqHost, "127.0.0.1") {
		clientURL = "http://localhost:3000"
	} else if clientURL == "" {
		clientURL = "http://localhost:3000"
	}
	clientURL = strings.TrimRight(clientURL, "/")

	_ = r.ParseForm()

	status := strings.ToUpper(strings.TrimSpace(r.FormValue("status")))
	if status == "" {
		status = strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("status")))
	}

	tranID := strings.TrimSpace(r.FormValue("tran_id"))
	if tranID == "" {
		tranID = strings.TrimSpace(r.URL.Query().Get("tran_id"))
	}

	valID := strings.TrimSpace(r.FormValue("val_id"))
	if valID == "" {
		valID = strings.TrimSpace(r.URL.Query().Get("val_id"))
	}

	bankTranID := strings.TrimSpace(r.FormValue("bank_tran_id"))
	if bankTranID == "" {
		bankTranID = strings.TrimSpace(r.URL.Query().Get("bank_tran_id"))
	}

	isIPN := strings.HasSuffix(r.URL.Path, "/ipn")
	isTopup := strings.HasPrefix(tranID, "KZ-TOP-")

	// 1. Handle Cancel / Fail
	if status == "CANCELLED" || status == "CANCEL" || strings.HasSuffix(r.URL.Path, "/cancel") {
		if isIPN {
			response.Success(w, http.StatusOK, "Payment cancelled recorded", nil)
			return
		}
		if isTopup {
			http.Redirect(w, r, clientURL+"/wallet?status=cancelled", http.StatusSeeOther)
			return
		}
		http.Redirect(w, r, clientURL+"/orders?status=cancelled", http.StatusSeeOther)
		return
	}

	if status == "FAILED" || status == "FAIL" || strings.HasSuffix(r.URL.Path, "/fail") {
		errMsg := r.FormValue("error")
		if errMsg == "" {
			errMsg = r.FormValue("failedreason")
		}
		if isIPN {
			response.Error(w, http.StatusBadRequest, "Payment failed: "+errMsg)
			return
		}
		if isTopup {
			http.Redirect(w, r, fmt.Sprintf("%s/wallet?status=failed&error=%s", clientURL, url.QueryEscape(errMsg)), http.StatusSeeOther)
			return
		}
		http.Redirect(w, r, fmt.Sprintf("%s/orders?status=failed&error=%s", clientURL, url.QueryEscape(errMsg)), http.StatusSeeOther)
		return
	}

	if status != "VALID" && status != "VALIDATED" {
		if isIPN {
			response.Error(w, http.StatusBadRequest, "Invalid payment status: "+status)
			return
		}
		http.Redirect(w, r, fmt.Sprintf("%s/wallet?status=failed&error=invalid_status", clientURL), http.StatusSeeOther)
		return
	}

	// 2. Validate and execute payment
	result, err := h.service.ExecuteSSLPayment(r.Context(), tranID, valID, bankTranID)
	if err != nil {
		if isIPN {
			response.Error(w, http.StatusBadRequest, err.Error())
			return
		}
		http.Redirect(w, r, fmt.Sprintf("%s/wallet?status=failed&error=%s", clientURL, url.QueryEscape(err.Error())), http.StatusSeeOther)
		return
	}

	if isIPN {
		response.Success(w, http.StatusOK, "Payment executed successfully", result)
		return
	}

	// 3. Browser Redirect
	if result.IsTopup {
		redirectTarget := fmt.Sprintf("%s/wallet?status=success&gateway=sslcommerz&trxID=%s&amount=%.2f", clientURL, url.QueryEscape(result.ValID), result.Amount)
		http.Redirect(w, r, redirectTarget, http.StatusSeeOther)
		return
	}

	if result.OrderID != uuid.Nil {
		redirectTarget := fmt.Sprintf("%s/orders/track/%s?status=success&gateway=sslcommerz&trxID=%s", clientURL, result.OrderID.String(), url.QueryEscape(result.ValID))
		http.Redirect(w, r, redirectTarget, http.StatusSeeOther)
		return
	}

	http.Redirect(w, r, fmt.Sprintf("%s/wallet?status=success&gateway=sslcommerz&trxID=%s", clientURL, url.QueryEscape(result.ValID)), http.StatusSeeOther)
}

func (h *PaymentHandler) GetRiderCashLimit(w http.ResponseWriter, r *http.Request) {
	riderID, err := uuid.Parse(chi.URLParam(r, "riderId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid rider ID")
		return
	}

	callerID := middleware.GetUserID(r)
	role := middleware.GetUserRole(r)
	if role != "admin" && role != "super_admin" && !h.service.UserOwnsRider(r.Context(), callerID, riderID) {
		response.Error(w, http.StatusForbidden, "Forbidden")
		return
	}

	cashLimit, err := h.service.GetRiderCashLimit(r.Context(), riderID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Rider COD cash collection limit", cashLimit)
}

func (h *PaymentHandler) RecordDeposit(w http.ResponseWriter, r *http.Request) {
	riderID, err := uuid.Parse(chi.URLParam(r, "riderId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid rider ID")
		return
	}

	var req struct {
		Amount float64 `json:"amount"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if req.Amount <= 0 || req.Amount != req.Amount || req.Amount > 1e9 {
		response.Error(w, http.StatusBadRequest, "Deposit amount must be a positive number")
		return
	}

	if err := h.service.RecordRiderCashDeposit(r.Context(), riderID, req.Amount); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Rider deposit recorded, cash debt cleared", nil)
}

func (h *PaymentHandler) GetSubscriptionPlans(w http.ResponseWriter, r *http.Request) {
	plans, err := h.service.GetSubscriptionPlans(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Subscription plans", plans)
}

func (h *PaymentHandler) GetSubscriptionStatus(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	sub, err := h.service.GetSubscriptionStatus(r.Context(), userID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	if sub == nil {
		response.Success(w, http.StatusOK, "No active subscription", nil)
		return
	}

	response.Success(w, http.StatusOK, "Subscription status", sub)
}

func (h *PaymentHandler) Subscribe(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req SubscribePlanRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	sub, err := h.service.Subscribe(r.Context(), userID, &req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusCreated, "Subscription activated", sub)
}

func (h *PaymentHandler) CancelSubscription(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	if err := h.service.CancelSubscription(r.Context(), userID); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Subscription cancelled", nil)
}

func (h *PaymentHandler) GetSubscriptionHistory(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	history, err := h.service.GetSubscriptionHistory(r.Context(), userID, limit, offset)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Subscription history", history)
}
