package logistics

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/modules/auth"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/kazi/delivery-platform/internal/shared/validator"
)

type LogisticsHandler struct {
	service     LogisticsService
	authService auth.AuthService
}

func NewLogisticsHandler(service LogisticsService) *LogisticsHandler {
	return &LogisticsHandler{service: service}
}

func (h *LogisticsHandler) SetAuthService(authService auth.AuthService) {
	h.authService = authService
}

func (h *LogisticsHandler) RegisterRoutes(r chi.Router, authMiddleware func(http.Handler) http.Handler) {
	r.Group(func(protected chi.Router) {
		protected.Use(authMiddleware)

		protected.Get("/drivers/profile", h.GetDriverProfile)
		protected.Get("/drivers/manageable", h.ListManageableRiders)
		protected.Post("/drivers/location", h.UpdateLocation)
		protected.Post("/drivers/duty", h.ToggleDuty)
		protected.Get("/drivers/reviews", h.GetDriverReviews)
		protected.Get("/drivers/nearby", h.GetNearbyDrivers)
		protected.Get("/drivers/orders", h.GetDriverOrders)
		protected.Get("/drivers/available-orders", h.GetAvailableOrders)
		protected.Post("/drivers/orders/{id}/accept", h.AcceptDeliveryJob)
		protected.Get("/drivers/dispatch-offer", h.GetPendingDispatchOffer)
		protected.Post("/drivers/dispatch-offer/{id}/respond", h.RespondToDispatchOffer)
		protected.Get("/drivers/earnings", h.GetDriverEarnings)
		protected.Get("/drivers/earnings/ledger", h.GetDriverEarningsLedger)
		protected.Get("/drivers/deliveries", h.GetDriverDeliveryHistory)
		protected.Put("/drivers/profile", h.UpdateDriverProfile)

		protected.Post("/orders/verify-handover", h.VerifyHandover)
		protected.Post("/orders/verify-delivery", h.VerifyDelivery)
		protected.Post("/orders/{id}/arrived-at-restaurant", h.ArrivedAtRestaurant)
		// Clean alias for non-food verticals (grocery/pharmacy/retail/parcel pickup points
		// aren't "restaurants"): same handler, same behavior, just a name that isn't
		// food-specific. The original route stays registered too -- zero 404 risk for any
		// client still calling it.
		protected.Post("/orders/{id}/arrived-at-pickup", h.ArrivedAtRestaurant)

		protected.Get("/drivers/me/working-zone", h.GetWorkingZone)
		protected.Get("/drivers/me/zone-overview", h.GetRiderZoneOverview)
		protected.Put("/drivers/me/working-zone", h.SetWorkingZone)
		protected.Delete("/drivers/me/working-zone", h.ClearWorkingZone)

		// Preferred areas
		protected.Get("/drivers/preferred-areas", h.ListPreferredAreas)
		protected.Post("/drivers/preferred-areas", h.CreatePreferredArea)
		protected.Delete("/drivers/preferred-areas/{id}", h.DeletePreferredArea)

		// Incidents
		protected.Post("/drivers/incidents", h.ReportIncident)
		protected.Get("/drivers/incidents", h.ListDriverIncidents)

		// Return points (read-only for drivers)
		protected.Get("/return-points", h.ListReturnPoints)
	})
}

func (h *LogisticsHandler) GetDriverProfile(w http.ResponseWriter, r *http.Request) {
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

	response.Success(w, http.StatusOK, "Driver profile retrieved", driver)
}

func (h *LogisticsHandler) UpdateLocation(w http.ResponseWriter, r *http.Request) {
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

	var req UpdateLocationRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	insideAssignedZone, resolvedZoneID, err := h.service.UpdateDriverLocation(r.Context(), driver.ID, driver.ZoneID, req.Latitude, req.Longitude)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	resp := map[string]interface{}{
		"inside_assigned_zone": insideAssignedZone,
		// Deprecated alias kept for any older client still reading this name.
		"outside_assigned_zone": !insideAssignedZone,
	}
	if resolvedZoneID != nil {
		resp["resolved_zone_id"] = resolvedZoneID.String()
	}
	response.Success(w, http.StatusOK, "Location updated successfully", resp)
}

func (h *LogisticsHandler) ToggleDuty(w http.ResponseWriter, r *http.Request) {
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

	var req ToggleDutyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := h.service.ToggleDuty(r.Context(), driver.ID, req.IsOnline); err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Duty shift updated", map[string]bool{"is_online": req.IsOnline})
}

func (h *LogisticsHandler) GetDriverReviews(w http.ResponseWriter, r *http.Request) {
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
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	items, total, err := h.service.GetDriverReviews(r.Context(), driver.ID, limit, offset)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Reviews retrieved", map[string]interface{}{"data": items, "total": total})
}

func (h *LogisticsHandler) GetNearbyDrivers(w http.ResponseWriter, r *http.Request) {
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

	drivers, err := h.service.FindNearbyDrivers(r.Context(), lat, lng, radiusKm, limit)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Nearby drivers retrieved", drivers)
}

func (h *LogisticsHandler) VerifyHandover(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	var req VerifyHandoverRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.service.VerifyHandover(r.Context(), userID, middleware.GetUserRole(r), req.OrderID, req.PIN); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Handover verified. Order is now picked up", nil)
}

func (h *LogisticsHandler) ArrivedAtRestaurant(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	orderID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid order ID")
		return
	}
	var req ArrivedAtRestaurantRequest
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&req)
	}
	res, err := h.service.ArrivedAtRestaurant(r.Context(), userID, middleware.GetUserRole(r), orderID, req.Latitude, req.Longitude)
	if err != nil {
		response.Error(w, statusFromError(err, http.StatusBadRequest), err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Arrival at restaurant confirmed", res)
}

func (h *LogisticsHandler) VerifyDelivery(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	var req VerifyDeliveryRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.service.VerifyDelivery(r.Context(), userID, middleware.GetUserRole(r), req.OrderID, req.OTP); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Delivery verified. Order is now delivered", nil)
}

func (h *LogisticsHandler) GetDriverOrders(w http.ResponseWriter, r *http.Request) {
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

	orders, err := h.service.GetDriverOrders(r.Context(), driver.ID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Driver orders retrieved", orders)
}

func (h *LogisticsHandler) AcceptDeliveryJob(w http.ResponseWriter, r *http.Request) {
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

	orderID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid order ID")
		return
	}

	if err := h.service.AcceptDeliveryJob(r.Context(), driver.ID, orderID); err != nil {
		response.Error(w, statusFromError(err, http.StatusConflict), err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Delivery job accepted", nil)
}

func (h *LogisticsHandler) GetAvailableOrders(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	// Country/zone bound to the requesting driver's own profile, never a client-supplied
	// header: a rider must never be offered -- let alone able to pull up, by hand-crafting
	// this request -- orders placed in a country or zone they aren't assigned to.
	driver, err := h.service.GetDriverByUserID(r.Context(), userID)
	if err != nil || driver == nil {
		response.Error(w, http.StatusNotFound, "Driver profile not found")
		return
	}

	lat, err1 := strconv.ParseFloat(r.URL.Query().Get("lat"), 64)
	lng, err2 := strconv.ParseFloat(r.URL.Query().Get("lng"), 64)
	if err1 != nil || err2 != nil {
		lat, lng = 0, 0
	}
	radiusKm, _ := strconv.ParseFloat(r.URL.Query().Get("radius_km"), 64)
	if radiusKm <= 0 {
		radiusKm = 10.0
	}

	orders, err := h.service.GetAvailableOrders(r.Context(), driver.CountryID, driver.ZoneID, lat, lng, radiusKm)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Available orders retrieved", orders)
}

func (h *LogisticsHandler) GetDriverEarnings(w http.ResponseWriter, r *http.Request) {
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
	earnings, err := h.service.GetDriverEarnings(r.Context(), driver.ID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Earnings retrieved", earnings)
}

func (h *LogisticsHandler) GetDriverEarningsLedger(w http.ResponseWriter, r *http.Request) {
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
	category := r.URL.Query().Get("category")
	period := r.URL.Query().Get("period")
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	ledger, err := h.service.GetDriverEarningsLedger(r.Context(), driver.ID, category, period, limit, offset)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Earnings ledger retrieved", ledger)
}

func (h *LogisticsHandler) GetDriverDeliveryHistory(w http.ResponseWriter, r *http.Request) {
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
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	orders, err := h.service.GetDriverDeliveryHistory(r.Context(), driver.ID, limit, offset)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Delivery history retrieved", orders)
}

func (h *LogisticsHandler) UpdateDriverProfile(w http.ResponseWriter, r *http.Request) {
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
	var req UpdateDriverProfileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	updated, err := h.service.UpdateDriverProfile(r.Context(), driver.ID, &req)
	if err != nil {
		if errors.Is(err, ErrDuplicatePhone) || errors.Is(err, ErrDuplicateEmail) {
			response.Error(w, http.StatusConflict, err.Error())
			return
		}
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Profile updated", updated)
}
