package logistics

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

// ── Dispatch Offer Handlers ─────────────────────────────────────────

// GetPendingDispatchOffer returns any pending offer for the authenticated driver.
// GET /drivers/dispatch-offer
func (h *LogisticsHandler) GetPendingDispatchOffer(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	driver, err := h.service.GetDriverByUserID(r.Context(), userID)
	if err != nil || driver == nil {
		response.Error(w, http.StatusNotFound, "Driver not found")
		return
	}

	offer, err := h.service.GetPendingDispatchOffer(r.Context(), driver.ID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to check dispatch offers")
		return
	}

	if offer == nil {
		response.Success(w, http.StatusOK, "No pending offers", nil)
		return
	}

	response.Success(w, http.StatusOK, "Pending dispatch offer", offer)
}

// RespondToDispatchOffer lets a driver accept or decline a dispatch offer.
// POST /drivers/dispatch-offer/{id}/respond
// Body: { "accept": true }
func (h *LogisticsHandler) RespondToDispatchOffer(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	offerIDStr := chi.URLParam(r, "id")
	offerID, err := uuid.Parse(offerIDStr)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid offer ID")
		return
	}

	var body struct {
		Accept bool   `json:"accept"`
		Reason string `json:"reason,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	driver, err := h.service.GetDriverByUserID(r.Context(), userID)
	if err != nil || driver == nil {
		response.Error(w, http.StatusNotFound, "Driver not found")
		return
	}

	if err := h.service.RespondToDispatchOffer(r.Context(), offerID, driver.ID, body.Accept, body.Reason); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	msg := "Offer declined"
	if body.Accept {
		msg = "Delivery accepted"
	}
	response.Success(w, http.StatusOK, msg, nil)
}
