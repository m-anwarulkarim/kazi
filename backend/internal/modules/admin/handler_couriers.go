package admin

import (
	"encoding/json"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/kazi/delivery-platform/internal/shared/validator"
	"net/http"
	"strconv"
	"strings"
)

func (h *AdminHandler) BookCourier(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid order ID")
		return
	}
	var req BookCourierRequest
	_ = validator.DecodeAndValidate(r.Body, &req)

	consignment, err := h.service.BookSteadfastCourier(r.Context(), id, &req)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Courier booking failed", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Steadfast 3PL consignment booked successfully", consignment)
}

func (h *AdminHandler) GetConsignments(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	q := ConsignmentListQuery{
		Status:   r.URL.Query().Get("status"),
		Provider: r.URL.Query().Get("provider"),
		Search:   r.URL.Query().Get("search"),
		Page:     page,
		Limit:    limit,
	}
	data, err := h.service.GetConsignmentsEnriched(r.Context(), q)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to fetch consignments", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Consignments retrieved", data)
}

func (h *AdminHandler) SyncConsignments(w http.ResponseWriter, r *http.Request) {
	var req CourierSyncRequest
	_ = json.NewDecoder(r.Body).Decode(&req)
	res, err := h.service.SyncConsignmentsDetailed(r.Context(), req.SimulateAdvance)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to sync with 3PL API", err.Error())
		return
	}
	response.Success(w, http.StatusOK, res.Message, res)
}

func (h *AdminHandler) TestCourierConnection(w http.ResponseWriter, r *http.Request) {
	res, err := h.service.TestCourierConnection(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to test courier connection", err.Error())
		return
	}
	response.Success(w, http.StatusOK, res.Message, res)
}

func (h *AdminHandler) UpdateConsignmentStatus(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid consignment ID")
		return
	}
	var req UpdateConsignmentStatusRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	updated, err := h.service.UpdateConsignmentStatus(r.Context(), id, &req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Failed to update consignment status", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Consignment status updated", updated)
}

func (h *AdminHandler) GetEligibleCourierOrders(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	orders, err := h.service.GetEligibleOrdersForCourier(r.Context(), limit)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to fetch eligible orders", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Eligible orders retrieved", orders)
}

func (h *AdminHandler) HandleCourierWebhook(w http.ResponseWriter, r *http.Request) {
	provider := chi.URLParam(r, "provider")
	var payload CourierWebhookPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid webhook payload")
		return
	}
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		authHeader = r.Header.Get("X-Webhook-Secret")
	}
	updated, err := h.service.ProcessCourierWebhook(r.Context(), provider, authHeader, &payload)
	if err != nil {
		statusCode := http.StatusBadRequest
		if strings.Contains(strings.ToLower(err.Error()), "unauthorized") {
			statusCode = http.StatusUnauthorized
		} else if strings.Contains(strings.ToLower(err.Error()), "not found") {
			statusCode = http.StatusNotFound
		}
		response.Error(w, statusCode, "Webhook processing failed", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Courier webhook processed", updated)
}

func (h *AdminHandler) GetCourierSettings(w http.ResponseWriter, r *http.Request) {
	settings, err := h.service.GetCourierSettings(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to get settings", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Courier settings retrieved", settings)
}

func (h *AdminHandler) SaveCourierSettings(w http.ResponseWriter, r *http.Request) {
	var req CourierSettingsInput
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.service.SaveCourierSettings(r.Context(), &req); err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to save settings", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Courier configuration saved successfully", nil)
}
