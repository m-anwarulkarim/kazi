package payment

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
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
	// Public Payment Gateway Callback
	r.Post("/bkash/callback", h.BKashCallback)

	// Protected Endpoints
	r.Group(func(protected chi.Router) {
		protected.Use(authMiddleware)

		// Digital Wallet
		protected.Get("/wallet", h.GetWallet)
		protected.Post("/wallet/topup", h.TopupWallet)
		protected.Get("/wallet/transactions", h.GetTransactions)

		// Payment Gateway initiation
		protected.Post("/bkash/checkout", h.InitiateBKashCheckout)

		// Rider COD cash management
		protected.Get("/riders/{riderId}/cash-limit", h.GetRiderCashLimit)
		protected.Post("/riders/{riderId}/deposit", h.RecordDeposit)

		// VIP / Prime Subscription
		protected.Get("/vip/plans", h.GetVIPPlans)
		protected.Get("/vip/status", h.GetVIPStatus)
		protected.Post("/vip/subscribe", h.SubscribeVIP)
		protected.Post("/vip/cancel", h.CancelVIP)
		protected.Get("/vip/history", h.GetVIPHistory)
	})
}

func (h *PaymentHandler) GetWallet(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == 0 {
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
	if userID == 0 {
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
	if userID == 0 {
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

func (h *PaymentHandler) GetRiderCashLimit(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "riderId")
	riderID, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid rider ID")
		return
	}

	cashLimit, err := h.service.GetRiderCashLimit(r.Context(), uint(riderID))
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Rider COD cash collection limit", cashLimit)
}

func (h *PaymentHandler) RecordDeposit(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "riderId")
	riderID, err := strconv.ParseUint(idStr, 10, 32)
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

	if err := h.service.RecordRiderCashDeposit(r.Context(), uint(riderID), req.Amount); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Rider deposit recorded, cash debt cleared", nil)
}

func (h *PaymentHandler) GetVIPPlans(w http.ResponseWriter, r *http.Request) {
	plans := h.service.GetVIPPlans(r.Context())
	response.Success(w, http.StatusOK, "VIP subscription plans", plans)
}

func (h *PaymentHandler) GetVIPStatus(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == 0 {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	sub, err := h.service.GetVIPStatus(r.Context(), userID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	if sub == nil {
		response.Success(w, http.StatusOK, "No active VIP subscription", nil)
		return
	}

	response.Success(w, http.StatusOK, "VIP subscription status", sub)
}

func (h *PaymentHandler) SubscribeVIP(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == 0 {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req SubscribeVIPRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	sub, err := h.service.SubscribeVIP(r.Context(), userID, &req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusCreated, "VIP subscription activated", sub)
}

func (h *PaymentHandler) CancelVIP(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == 0 {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	if err := h.service.CancelVIP(r.Context(), userID); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "VIP subscription cancelled", nil)
}

func (h *PaymentHandler) GetVIPHistory(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == 0 {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	history, err := h.service.GetVIPHistory(r.Context(), userID, limit, offset)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "VIP subscription history", history)
}
