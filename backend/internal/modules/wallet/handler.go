package wallet

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/kazi/delivery-platform/internal/shared/validator"
)

type WalletHandler struct {
	service WalletService
}

func NewWalletHandler(service WalletService) *WalletHandler {
	return &WalletHandler{service: service}
}

func (h *WalletHandler) RegisterRoutes(r chi.Router, authMiddleware func(http.Handler) http.Handler) {
	r.Group(func(protected chi.Router) {
		protected.Use(authMiddleware)
		protected.Get("/", h.GetBalance)
		protected.Get("/transactions", h.GetTransactions)
		protected.Post("/topup", h.Topup)
		protected.Post("/pin", h.SetPIN)

		protected.Group(func(admin chi.Router) {
			admin.Use(middleware.RequireRole("admin", "super_admin"))
			admin.With(middleware.RequireAdminPermission(h.service.GetDB(), nil, "finance.view")).Get("/admin/topups", h.AdminListTopups)
			admin.With(middleware.RequireAdminPermission(h.service.GetDB(), nil, "finance.approve")).Post("/admin/topups/{id}/approve", h.AdminApproveTopup)
			admin.With(middleware.RequireAdminPermission(h.service.GetDB(), nil, "finance.approve")).Post("/admin/topups/{id}/reject", h.AdminRejectTopup)
		})
	})
}

func (h *WalletHandler) GetBalance(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	wallet, err := h.service.GetBalance(r.Context(), userID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Wallet balance retrieved", wallet)
}

func (h *WalletHandler) GetTransactions(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if limit <= 0 {
		limit = 20
	}

	txs, total, err := h.service.GetTransactions(r.Context(), userID, limit, offset)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Transactions retrieved", TransactionListResponse{
		Transactions: txs,
		Total:        total,
		Limit:        limit,
		Offset:       offset,
	})
}

func (h *WalletHandler) Topup(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req TopupRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	intent, err := h.service.Topup(r.Context(), userID, &req)
	if err != nil {
		writeTopupError(w, err)
		return
	}

	if intent.Status == models.TopupStatusCompleted {
		response.Success(w, http.StatusOK, "Wallet topped up successfully", intent)
		return
	}
	response.Success(w, http.StatusAccepted,
		"Top-up request created — your balance updates once the payment is confirmed",
		intent)
}

func writeTopupError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrInvalidTopupMethod), errors.Is(err, ErrTopupAmountRange), errors.Is(err, ErrTopupInvalidInput):
		response.Error(w, http.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, ErrTooManyPendingTopups):
		response.Error(w, http.StatusTooManyRequests, err.Error())
	case errors.Is(err, ErrTopupNotFound):
		response.Error(w, http.StatusNotFound, err.Error())
	case errors.Is(err, ErrTopupAmountMismatch), errors.Is(err, ErrTopupNotPending), errors.Is(err, ErrDuplicateGatewayTxn):
		response.Error(w, http.StatusConflict, err.Error())
	default:
		response.Error(w, http.StatusInternalServerError, "Could not process the top-up, please try again")
	}
}

func (h *WalletHandler) AdminListTopups(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	list, err := h.service.ListTopups(r.Context(), r.URL.Query().Get("status"), limit)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to list top-ups")
		return
	}
	response.Success(w, http.StatusOK, "Top-up requests", list)
}

func (h *WalletHandler) AdminApproveTopup(w http.ResponseWriter, r *http.Request) {
	adminID := middleware.GetUserID(r)
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid top-up id")
		return
	}
	var req struct {
		GatewayTxnID string `json:"gateway_txn_id" validate:"required"`
	}
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	intent, credited, err := h.service.ApproveTopup(r.Context(), id, req.GatewayTxnID, adminID)
	if err != nil {
		writeTopupError(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Top-up approved", map[string]interface{}{"intent": intent, "credited": credited})
}

func (h *WalletHandler) AdminRejectTopup(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid top-up id")
		return
	}
	var req struct {
		Reason string `json:"reason"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	if err := h.service.RejectTopup(r.Context(), id, req.Reason); err != nil {
		writeTopupError(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Top-up rejected", nil)
}

func (h *WalletHandler) SetPIN(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req SetPINRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.service.SetPIN(r.Context(), userID, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "PIN set successfully", nil)
}
