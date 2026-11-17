package payment

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/kazi/delivery-platform/internal/shared/validator"
)

type PaymentHandler struct {
	service PaymentService
}

func NewPaymentHandler(service PaymentService) *PaymentHandler {
	return &PaymentHandler{service: service}
}

func (h *PaymentHandler) RegisterRoutes(r chi.Router, authMiddleware func(http.Handler) http.Handler) {
	r.Post("/bkash/callback", h.BKashCallback)
	r.Post("/ssl/callback", h.SSLCallback)

	r.Group(func(protected chi.Router) {
		protected.Use(authMiddleware)

		protected.Get("/wallet", h.GetWallet)
		protected.Post("/wallet/topup", h.TopupWallet)
		protected.Get("/wallet/transactions", h.GetTransactions)

		protected.Post("/bkash/checkout", h.InitiateBKashCheckout)
		protected.Post("/ssl/checkout", h.InitiateSSLCheckout)

		protected.Get("/riders/{riderId}/cash-limit", h.GetRiderCashLimit)
		protected.Post("/riders/{riderId}/deposit", h.RecordDeposit)

		protected.Get("/subscriptions/plans", h.GetSubscriptionPlans)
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

func (h *PaymentHandler) TopupWallet(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req TopupWalletRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	wallet, err := h.service.TopupWallet(r.Context(), userID, req.Amount, "MANUAL-TOPUP")
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Wallet topped up successfully", wallet)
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

	checkoutSession, err := h.service.InitiateBKashCheckout(r.Context(), &req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "bKash checkout session created", checkoutSession)
}

func (h *PaymentHandler) BKashCallback(w http.ResponseWriter, r *http.Request) {
	var req BKashCallbackRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid callback body")
		return
	}

	if req.Status != "Success" && req.Status != "success" {
		response.Error(w, http.StatusBadRequest, "Payment was not successful")
		return
	}

	if err := h.service.ExecuteBKashPayment(r.Context(), req.PaymentID, ""); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Payment executed successfully", nil)
}

func (h *PaymentHandler) InitiateSSLCheckout(w http.ResponseWriter, r *http.Request) {
	var req SSLCheckoutRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	session, err := h.service.InitiateSSLCheckout(r.Context(), &req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "SSLCommerz checkout session created", session)
}

func (h *PaymentHandler) SSLCallback(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid callback body")
		return
	}

	status := r.FormValue("status")
	if status != "VALID" && status != "VALIDATED" {
		response.Error(w, http.StatusBadRequest, "Payment was not successful: "+status)
		return
	}

	tranID := r.FormValue("tran_id")
	valID := r.FormValue("val_id")
	bankTranID := r.FormValue("bank_tran_id")

	if err := h.service.ExecuteSSLPayment(r.Context(), tranID, valID, bankTranID); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Payment executed successfully", nil)
}

func (h *PaymentHandler) GetRiderCashLimit(w http.ResponseWriter, r *http.Request) {
	riderID, err := uuid.Parse(chi.URLParam(r, "riderId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid rider ID")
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
