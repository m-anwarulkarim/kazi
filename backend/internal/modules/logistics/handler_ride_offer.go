package logistics

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

// ── Accept ride offer ───────────────────────────────────────────────

func (h *LogisticsHandler) AcceptRideOffer(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	rideID, err := uuid.Parse(chi.URLParam(r, "rideID"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid ride ID")
		return
	}

	driver, err := h.service.GetDriverByUserID(r.Context(), userID)
	if err != nil || driver == nil {
		response.Error(w, http.StatusNotFound, "Driver not found")
		return
	}

	ride, err := h.service.AcceptRideOffer(r.Context(), driver.ID, rideID)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Ride accepted", ride)
}

// ── Decline ride offer ──────────────────────────────────────────────

func (h *LogisticsHandler) DeclineRideOffer(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	rideID, err := uuid.Parse(chi.URLParam(r, "rideID"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid ride ID")
		return
	}

	var req struct {
		Reason string `json:"reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Reason == "" {
		response.Error(w, http.StatusBadRequest, "কারণ উল্লেখ করুন | Reason is required")
		return
	}

	driver, err := h.service.GetDriverByUserID(r.Context(), userID)
	if err != nil || driver == nil {
		response.Error(w, http.StatusNotFound, "Driver not found")
		return
	}

	if err := h.service.DeclineRideOffer(r.Context(), driver.ID, rideID, req.Reason); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Ride declined", nil)
}

// ── Cancel ride after accept (with penalty) ─────────────────────────

func (h *LogisticsHandler) CancelRideWithPenalty(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	rideID, err := uuid.Parse(chi.URLParam(r, "rideID"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid ride ID")
		return
	}

	var req struct {
		Reason string `json:"reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Reason == "" {
		response.Error(w, http.StatusBadRequest, "বাতিলের কারণ উল্লেখ করুন | Cancellation reason is required")
		return
	}

	driver, err := h.service.GetDriverByUserID(r.Context(), userID)
	if err != nil || driver == nil {
		response.Error(w, http.StatusNotFound, "Driver not found")
		return
	}

	// Cancel via existing UpdateRideStatus
	_, err = h.service.UpdateRideStatus(r.Context(), rideID, &RideStatusUpdate{
		Status: "cancelled",
		Reason: req.Reason,
	}, userID)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	// Record penalty
	h.service.RecordPostAcceptCancelPenalty(r.Context(), driver.ID, rideID, req.Reason)

	response.Success(w, http.StatusOK, "Ride cancelled. Penalty applied.", nil)
}

// ── Penalty history ─────────────────────────────────────────────────

func (h *LogisticsHandler) GetPenaltyHistory(w http.ResponseWriter, r *http.Request) {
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

	limit := 20
	if l := r.URL.Query().Get("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil {
			limit = parsed
		}
	}

	penalties, err := h.service.GetDriverPenalties(r.Context(), driver.ID, limit)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to fetch penalties")
		return
	}

	response.Success(w, http.StatusOK, "Penalty history", penalties)
}
