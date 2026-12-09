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

// InitiateEmergencyHandover handles driver emergency handover request.
func (h *LogisticsHandler) InitiateEmergencyHandover(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	driver, err := h.service.GetDriverByUserID(r.Context(), userID)
	if err != nil || driver == nil {
		response.Error(w, http.StatusNotFound, "Driver profile not found")
		return
	}

	var req InitiateEmergencyHandoverRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	handover, err := h.service.InitiateEmergencyHandover(r.Context(), driver.ID, &req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Emergency handover initiated successfully", handover)
}

// GetActiveEmergencyHandover retrieves active handover for a specific order.
func (h *LogisticsHandler) GetActiveEmergencyHandover(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	driver, err := h.service.GetDriverByUserID(r.Context(), userID)
	if err != nil || driver == nil {
		response.Error(w, http.StatusNotFound, "Driver profile not found")
		return
	}

	orderIDStr := r.URL.Query().Get("order_id")
	if orderIDStr == "" {
		response.Error(w, http.StatusBadRequest, "order_id query param is required")
		return
	}
	orderID, err := uuid.Parse(orderIDStr)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid order_id")
		return
	}

	handover, err := h.service.GetActiveEmergencyHandover(r.Context(), driver.ID, orderID)
	if err != nil {
		response.Error(w, http.StatusNotFound, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Active handover retrieved", handover)
}

// AcceptEmergencyHandover claims an emergency handover by transfer PIN or handover ID.
func (h *LogisticsHandler) AcceptEmergencyHandover(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	driver, err := h.service.GetDriverByUserID(r.Context(), userID)
	if err != nil || driver == nil {
		response.Error(w, http.StatusNotFound, "Driver profile not found")
		return
	}

	var req AcceptEmergencyHandoverRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	ord, err := h.service.AcceptEmergencyHandover(r.Context(), driver.ID, &req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Emergency handover accepted successfully! Order is now assigned to you.", ord)
}

// ListAvailableEmergencyRescues returns nearby active emergency broadcast handovers.
func (h *LogisticsHandler) ListAvailableEmergencyRescues(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	driver, err := h.service.GetDriverByUserID(r.Context(), userID)
	if err != nil || driver == nil {
		response.Error(w, http.StatusNotFound, "Driver profile not found")
		return
	}

	lat, _ := strconv.ParseFloat(r.URL.Query().Get("lat"), 64)
	lng, _ := strconv.ParseFloat(r.URL.Query().Get("lng"), 64)

	rescues, err := h.service.ListAvailableEmergencyRescues(r.Context(), driver.ID, driver.CountryID, lat, lng)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Available emergency rescues retrieved", rescues)
}

// CancelEmergencyHandover cancels a pending handover.
func (h *LogisticsHandler) CancelEmergencyHandover(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	driver, err := h.service.GetDriverByUserID(r.Context(), userID)
	if err != nil || driver == nil {
		response.Error(w, http.StatusNotFound, "Driver profile not found")
		return
	}

	idStr := chi.URLParam(r, "id")
	handoverID, err := uuid.Parse(idStr)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid handover id")
		return
	}

	if err := h.service.CancelEmergencyHandover(r.Context(), driver.ID, handoverID); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Emergency handover cancelled successfully", nil)
}
