package logistics

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/kazi/delivery-platform/internal/shared/validator"
)

type LogisticsHandler struct {
	service LogisticsService
}

func NewLogisticsHandler(service LogisticsService) *LogisticsHandler {
	return &LogisticsHandler{service: service}
}

func (h *LogisticsHandler) RegisterRoutes(r chi.Router, authMiddleware func(http.Handler) http.Handler) {
	// Public 3PL Webhook
	r.Post("/courier/webhook", h.CourierWebhook)

	// Protected Endpoints
	r.Group(func(protected chi.Router) {
		protected.Use(authMiddleware)

		// Rider endpoints
		protected.Get("/riders/profile", h.GetRiderProfile)
		protected.Post("/riders/location", h.UpdateLocation)
		protected.Post("/riders/duty", h.ToggleDuty)
		protected.Get("/riders/nearby", h.GetNearbyRiders)
		protected.Get("/riders/orders", h.GetRiderOrders)
		protected.Post("/riders/orders/{id}/accept", h.AcceptDeliveryJob)

		// Verification handovers
		protected.Post("/orders/verify-handover", h.VerifyHandover)
		protected.Post("/orders/verify-delivery", h.VerifyDelivery)

		// 3PL Courier booking
		protected.Post("/courier/book", h.BookCourier)
	})
}

func (h *LogisticsHandler) GetRiderProfile(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == 0 {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	rider, err := h.service.GetRiderByUserID(r.Context(), userID)
	if err != nil || rider == nil {
		response.Error(w, http.StatusNotFound, "Rider profile not found")
		return
	}

	response.Success(w, http.StatusOK, "Rider profile retrieved", rider)
}

func (h *LogisticsHandler) UpdateLocation(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == 0 {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	rider, err := h.service.GetRiderByUserID(r.Context(), userID)
	if err != nil || rider == nil {
		response.Error(w, http.StatusNotFound, "Rider not found")
		return
	}

	var req UpdateLocationRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.service.UpdateRiderLocation(r.Context(), rider.ID, req.Latitude, req.Longitude); err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Location updated successfully", nil)
}

func (h *LogisticsHandler) ToggleDuty(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == 0 {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	rider, err := h.service.GetRiderByUserID(r.Context(), userID)
	if err != nil || rider == nil {
		response.Error(w, http.StatusNotFound, "Rider not found")
		return
	}

	var req ToggleDutyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := h.service.ToggleDuty(r.Context(), rider.ID, req.IsOnline); err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Duty shift updated", map[string]bool{"is_online": req.IsOnline})
}

func (h *LogisticsHandler) GetNearbyRiders(w http.ResponseWriter, r *http.Request) {
	lat, err1 := strconv.ParseFloat(r.URL.Query().Get("lat"), 64)
	lng, err2 := strconv.ParseFloat(r.URL.Query().Get("lng"), 64)

	if err1 != nil || err2 != nil {
		response.Error(w, http.StatusBadRequest, "Valid latitude (lat) and longitude (lng) required")
		return
	}

	radiusKm, _ := strconv.ParseFloat(r.URL.Query().Get("radius_km"), 64)
	if radiusKm <= 0 {
		radiusKm = 5.0
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

	riders, err := h.service.FindNearbyRiders(r.Context(), lat, lng, radiusKm, limit)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Nearby riders retrieved", riders)
}

func (h *LogisticsHandler) VerifyHandover(w http.ResponseWriter, r *http.Request) {
	var req VerifyHandoverRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.service.VerifyHandover(r.Context(), req.OrderID, req.PIN); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Handover verified. Order is now PICKED_UP", nil)
}

func (h *LogisticsHandler) VerifyDelivery(w http.ResponseWriter, r *http.Request) {
	var req VerifyDeliveryRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.service.VerifyDelivery(r.Context(), req.OrderID, req.OTP); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Delivery verified. Order is now DELIVERED", nil)
}

func (h *LogisticsHandler) BookCourier(w http.ResponseWriter, r *http.Request) {
	var req BookCourierRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	consignment, err := h.service.BookThirdPartyCourier(r.Context(), &req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusCreated, "Courier booked successfully", consignment)
}

func (h *LogisticsHandler) CourierWebhook(w http.ResponseWriter, r *http.Request) {
	var payload CourierWebhookPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid webhook body")
		return
	}

	if err := h.service.ProcessCourierWebhook(r.Context(), &payload); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Webhook processed successfully", nil)
}

func (h *LogisticsHandler) GetRiderOrders(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == 0 {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	rider, err := h.service.GetRiderByUserID(r.Context(), userID)
	if err != nil || rider == nil {
		response.Error(w, http.StatusNotFound, "Rider profile not found")
		return
	}

	orders, err := h.service.GetRiderOrders(r.Context(), rider.ID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Rider orders retrieved", orders)
}

func (h *LogisticsHandler) AcceptDeliveryJob(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == 0 {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	rider, err := h.service.GetRiderByUserID(r.Context(), userID)
	if err != nil || rider == nil {
		response.Error(w, http.StatusNotFound, "Rider profile not found")
		return
	}

	orderIDStr := chi.URLParam(r, "id")
	orderID, err := strconv.ParseUint(orderIDStr, 10, 32)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid order ID")
		return
	}

	if err := h.service.AcceptDeliveryJob(r.Context(), rider.ID, uint(orderID)); err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Delivery job accepted", nil)
}
