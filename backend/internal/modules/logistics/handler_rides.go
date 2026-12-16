// handler_rides.go handles ride-hailing lifecycle endpoints, geocoding proxies, delivery time extensions, and arrival alerts.
package logistics

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/modules/auth"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/kazi/delivery-platform/internal/shared/validator"
)

func (h *LogisticsHandler) RequestRide(w http.ResponseWriter, r *http.Request) {
	var req RequestRideRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	userID := middleware.GetUserID(r)
	var authResp *auth.AuthResponse

	// Seamless guest booking if unauthenticated
	if userID == uuid.Nil {
		// The phone number is unverified: a guest ride must never be charged to its owner's wallet.
		if strings.EqualFold(strings.TrimSpace(req.PaymentMethod), "wallet") {
			response.Error(w, http.StatusUnauthorized, "Sign in to pay with wallet")
			return
		}
		cleanPhone := strings.TrimSpace(req.CustomerPhone)
		cleanName := strings.TrimSpace(req.CustomerName)
		if cleanPhone == "" {
			response.Error(w, http.StatusBadRequest, "Phone number is required for guest booking")
			return
		}
		if cleanName == "" {
			cleanName = "Guest Rider"
		}
		if h.authService != nil {
			visitorIP := r.Header.Get("X-Forwarded-For")
			if visitorIP == "" {
				visitorIP = r.RemoteAddr
			}
			user, aResp, err := h.authService.GetOrCreateGuestUser(r.Context(), cleanPhone, cleanName, r.UserAgent(), visitorIP)
			if err != nil {
				response.Error(w, http.StatusInternalServerError, "Failed to create guest account: "+err.Error())
				return
			}
			userID = user.ID
			authResp = aResp
		} else {
			response.Error(w, http.StatusUnauthorized, "Authentication required to request ride")
			return
		}
	}

	ride, err := h.service.RequestRide(r.Context(), userID, &req)
	if err != nil {
		response.Error(w, statusFromError(err, http.StatusBadRequest), err.Error())
		return
	}

	if authResp != nil {
		rideBytes, _ := json.Marshal(ride)
		var respMap map[string]interface{}
		_ = json.Unmarshal(rideBytes, &respMap)
		if respMap == nil {
			respMap = make(map[string]interface{})
		}
		respMap["ride"] = ride
		respMap["access_token"] = authResp.AccessToken
		respMap["refresh_token"] = authResp.RefreshToken
		respMap["user"] = authResp.User
		response.Success(w, http.StatusCreated, "Ride requested", respMap)
		return
	}

	response.Success(w, http.StatusCreated, "Ride requested", ride)
}

func (h *LogisticsHandler) GetRideEstimate(w http.ResponseWriter, r *http.Request) {
	var req RequestRideRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	estimate, err := h.service.GetRideEstimate(r.Context(), &req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Fare estimate", estimate)
}

func (h *LogisticsHandler) GetActiveRide(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	ride, err := h.service.GetActiveRide(r.Context(), userID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Active ride", ride)
}

func (h *LogisticsHandler) GetRideByID(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	rideID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid ride ID")
		return
	}
	ride, err := h.service.GetRideByID(r.Context(), rideID, userID)
	if err != nil {
		response.Error(w, http.StatusForbidden, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Ride details retrieved", ride)
}

func (h *LogisticsHandler) UpdateRideStatus(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	rideID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid ride ID")
		return
	}
	var req RideStatusUpdate
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	ride, err := h.service.UpdateRideStatus(r.Context(), rideID, &req, userID)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Ride status updated", ride)
}

func (h *LogisticsHandler) CancelRide(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	rideID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid ride ID")
		return
	}
	var body CancelRideRequest
	_ = json.NewDecoder(r.Body).Decode(&body)
	ride, err := h.service.UpdateRideStatus(r.Context(), rideID, &RideStatusUpdate{
		Status:     "cancelled",
		Reason:     body.Reason,
		CancelTrip: body.CancelTrip,
	}, userID)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Ride cancelled", ride)
}

func (h *LogisticsHandler) RateRide(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	rideID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid ride ID")
		return
	}
	var req RateRideRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if err := h.service.RateRide(r.Context(), rideID, req.Rating, req.Comment, userID); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Ride rated", nil)
}

func (h *LogisticsHandler) GetRiderTrips(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	trips, err := h.service.GetRiderTrips(r.Context(), userID, limit, offset)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Ride history", trips)
}

// ── Driver Ride-hailing Console Handlers ────────────────────────────

func (h *LogisticsHandler) GetAvailableRides(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	driver, err := h.service.GetDriverByUserID(r.Context(), userID)
	if err != nil || driver == nil {
		response.Error(w, http.StatusForbidden, "Driver profile not found")
		return
	}
	rides, err := h.service.GetAvailableRides(r.Context(), driver.ID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Available ride requests", rides)
}

func (h *LogisticsHandler) GetDriverActiveRide(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	driver, err := h.service.GetDriverByUserID(r.Context(), userID)
	if err != nil || driver == nil {
		response.Error(w, http.StatusForbidden, "Driver profile not found")
		return
	}
	ride, err := h.service.GetDriverActiveRide(r.Context(), driver.ID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Driver active ride", ride)
}

func (h *LogisticsHandler) AcceptRide(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	driver, err := h.service.GetDriverByUserID(r.Context(), userID)
	if err != nil || driver == nil {
		response.Error(w, http.StatusForbidden, "Driver profile not found")
		return
	}
	rideID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid ride ID")
		return
	}
	ride, err := h.service.AcceptRide(r.Context(), driver.ID, rideID)
	if err != nil {
		response.Error(w, statusFromError(err, http.StatusConflict), err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Ride accepted successfully", ride)
}

func (h *LogisticsHandler) GetDriverRideHistory(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	driver, err := h.service.GetDriverByUserID(r.Context(), userID)
	if err != nil || driver == nil {
		response.Error(w, http.StatusForbidden, "Driver profile not found")
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	trips, err := h.service.GetDriverRideHistory(r.Context(), driver.ID, limit, offset)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Driver ride history", trips)
}

func (h *LogisticsHandler) GeocodeSearch(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if len(q) < 2 {
		response.Success(w, http.StatusOK, "Locations", []GeocodeLocation{})
		return
	}
	// Optional caller location: when present, search results are soft-biased toward it
	// (country-agnostic "near me" ranking) instead of being forced into one hardcoded country.
	var lat, lng *float64
	if v, err := strconv.ParseFloat(r.URL.Query().Get("lat"), 64); err == nil && v != 0 {
		lat = &v
	}
	if v, err := strconv.ParseFloat(r.URL.Query().Get("lng"), 64); err == nil && v != 0 {
		lng = &v
	}
	lang := strings.TrimSpace(r.URL.Query().Get("lang"))
	if lang == "" {
		lang = strings.TrimSpace(r.Header.Get("Accept-Language"))
	}
	countryCode := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("country")))
	if countryCode == "" || countryCode == "ALL" {
		if gc := middleware.GetGeoContext(r); gc != nil && !gc.IsGlobal && gc.CountryCode != "" {
			countryCode = strings.ToUpper(strings.TrimSpace(gc.CountryCode))
		} else {
			countryCode = ""
		}
	}
	results, err := h.service.GeocodeSearch(r.Context(), q, lat, lng, lang, countryCode)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Locations", results)
}

func (h *LogisticsHandler) ReverseGeocode(w http.ResponseWriter, r *http.Request) {
	lat, err1 := strconv.ParseFloat(strings.TrimSpace(r.URL.Query().Get("lat")), 64)
	lng, err2 := strconv.ParseFloat(strings.TrimSpace(r.URL.Query().Get("lng")), 64)
	if err1 != nil || err2 != nil || lat < -90 || lat > 90 || lng < -180 || lng > 180 {
		response.Error(w, http.StatusBadRequest, "Valid lat and lng query parameters are required")
		return
	}
	lang := strings.TrimSpace(r.URL.Query().Get("lang"))
	if lang == "" {
		lang = strings.TrimSpace(r.Header.Get("Accept-Language"))
	}
	res, err := h.service.ReverseGeocode(r.Context(), lat, lng, lang)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Address resolved", res)
}

// ── Delivery Time Extensions & Customer Arrival Proximity Alert ──────

func (h *LogisticsHandler) ExtendOrderTime(w http.ResponseWriter, r *http.Request) {
	orderIDStr := chi.URLParam(r, "id")
	orderID, err := uuid.Parse(orderIDStr)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid order ID")
		return
	}
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Authentication required")
		return
	}

	var req ExtendOrderTimeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	updatedOrder, err := h.service.ExtendOrderTime(r.Context(), orderID, userID, &req)
	if err != nil {
		logisticsFail(w, "ExtendOrderTime", err, http.StatusBadRequest)
		return
	}

	response.Success(w, http.StatusOK, "Delivery time extended successfully", updatedOrder)
}

func (h *LogisticsHandler) SetArrivalAlertSetting(w http.ResponseWriter, r *http.Request) {
	orderIDStr := chi.URLParam(r, "id")
	orderID, err := uuid.Parse(orderIDStr)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid order ID")
		return
	}
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Authentication required")
		return
	}

	var req SetArrivalAlertRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := h.service.SetArrivalAlertMinutes(r.Context(), orderID, userID, req.Minutes); err != nil {
		logisticsFail(w, "SetArrivalAlertSetting", err, http.StatusBadRequest)
		return
	}

	response.Success(w, http.StatusOK, "Arrival alert setting updated", map[string]interface{}{
		"arrival_alert_minutes": req.Minutes,
	})
}

func (h *LogisticsHandler) TriggerArrivalAlert(w http.ResponseWriter, r *http.Request) {
	orderIDStr := chi.URLParam(r, "id")
	orderID, err := uuid.Parse(orderIDStr)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid order ID")
		return
	}
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Authentication required")
		return
	}

	if err := h.service.TriggerArrivalAlert(r.Context(), orderID, userID); err != nil {
		logisticsFail(w, "TriggerArrivalAlert", err, http.StatusBadRequest)
		return
	}

	response.Success(w, http.StatusOK, "Customer arrival notification sent", nil)
}

func (h *LogisticsHandler) AdminListTimeExtensions(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	items, total, err := h.service.AdminListTimeExtensions(r.Context(), limit, offset)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Time extensions fetched", map[string]interface{}{
		"items": items,
		"total": total,
	})
}

func (h *LogisticsHandler) AdminOverrideOrderETA(w http.ResponseWriter, r *http.Request) {
	orderIDStr := chi.URLParam(r, "id")
	orderID, err := uuid.Parse(orderIDStr)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid order ID")
		return
	}
	adminUserID := middleware.GetUserID(r)
	if adminUserID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Authentication required")
		return
	}

	var req AdminOverrideOrderETARequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	updatedOrder, err := h.service.AdminOverrideOrderETA(r.Context(), orderID, adminUserID, &req)
	if err != nil {
		logisticsFail(w, "AdminOverrideOrderETA", err, http.StatusBadRequest)
		return
	}

	response.Success(w, http.StatusOK, "Delivery ETA overridden by admin", updatedOrder)
}
