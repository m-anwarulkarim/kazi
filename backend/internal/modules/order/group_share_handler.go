package order

import (
	"errors"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

// shareRequest takes the payer from the session only, never from the request.
func shareRequest(w http.ResponseWriter, r *http.Request) (groupID, userID uuid.UUID, ok bool) {
	userID = middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return uuid.Nil, uuid.Nil, false
	}
	groupID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid group order ID")
		return uuid.Nil, uuid.Nil, false
	}
	return groupID, userID, true
}

func writeShareError(w http.ResponseWriter, err error) {
	var short *InsufficientWalletError
	switch {
	case errors.Is(err, ErrShareNotMember):
		response.Error(w, http.StatusForbidden, err.Error())
	case errors.Is(err, ErrShareHost), errors.Is(err, ErrShareNotOpen), errors.Is(err, ErrShareNotSplit),
		errors.Is(err, ErrSharePaid), errors.Is(err, ErrShareNothingDue):
		response.Error(w, http.StatusConflict, err.Error())
	case errors.As(err, &short), errors.Is(err, ErrNoWallet), errors.Is(err, ErrWalletCurrency):
		response.Error(w, http.StatusPaymentRequired, err.Error())
	default:
		log.Printf("[group-order] share payment: %v", err)
		response.Error(w, http.StatusInternalServerError, "Could not complete the payment")
	}
}

func (h *GroupOrderHandler) MyShare(w http.ResponseWriter, r *http.Request) {
	groupID, userID, ok := shareRequest(w, r)
	if !ok {
		return
	}
	info, err := h.service.MyShare(r.Context(), groupID, userID)
	if err != nil {
		writeShareError(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Your share", info)
}

func (h *GroupOrderHandler) PayShare(w http.ResponseWriter, r *http.Request) {
	groupID, userID, ok := shareRequest(w, r)
	if !ok {
		return
	}
	if err := h.service.PayShare(r.Context(), groupID, userID); err != nil {
		writeShareError(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Share paid", nil)
}
