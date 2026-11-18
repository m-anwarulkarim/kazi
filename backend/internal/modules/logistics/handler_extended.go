package logistics

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/kazi/delivery-platform/internal/shared/validator"
)

func (h *LogisticsHandler) RegisterExtendedRoutes(r chi.Router, authMiddleware func(http.Handler) http.Handler) {
	r.Group(func(protected chi.Router) {
		protected.Use(authMiddleware)

		// Onboarding
		protected.Post("/onboarding/apply", h.SubmitOnboarding)
		protected.Post("/onboarding/upload-doc", h.UploadOnboardingDoc)
		protected.Get("/onboarding/status", h.GetOnboardingStatus)

		// SOS
		protected.Post("/drivers/sos", h.TriggerSOS)
		protected.Get("/drivers/sos/active", h.GetActiveSOS)
		protected.Post("/drivers/sos/{id}/resolve", h.ResolveSOS)
		protected.Put("/drivers/sos/{id}/resolve", h.ResolveSOS)

		// Incentives
		protected.Get("/drivers/incentives", h.GetDriverIncentives)

		// Cashout
		protected.Post("/drivers/cashout", h.RequestCashout)
		protected.Get("/drivers/cashout/summary", h.GetCashoutSummary)
		protected.Get("/drivers/cashout/history", h.GetCashoutHistory)

		// Batch Orders
		protected.Post("/drivers/batch", h.CreateBatchDelivery)
		protected.Get("/drivers/batch/active", h.GetActiveBatch)
		protected.Put("/drivers/batch/items/{id}", h.UpdateBatchItem)
		protected.Post("/drivers/batch/{id}/complete", h.CompleteBatch)

		// Heatmap
		protected.Get("/drivers/heatmap", h.GetDemandHeatmap)

		// Smart Dispatch (admin)
		protected.Get("/dispatch/candidates", h.GetDispatchCandidates)

		// ETA
		protected.Get("/eta", h.CalculateETA)

		// Ride-hailing (Customer)
		protected.Post("/rides/estimate", h.GetRideEstimate)
		protected.Post("/rides/request", h.RequestRide)
		protected.Get("/rides/active", h.GetActiveRide)
		protected.Get("/rides/history", h.GetRiderTrips)
		protected.Get("/rides/{id}", h.GetRideByID)
		protected.Put("/rides/{id}/status", h.UpdateRideStatus)
		protected.Post("/rides/{id}/cancel", h.CancelRide)
		protected.Post("/rides/{id}/rate", h.RateRide)

		// Ride-hailing (Driver Console)
		protected.Get("/drivers/rides/available", h.GetAvailableRides)
		protected.Get("/drivers/rides/active", h.GetDriverActiveRide)
		protected.Post("/drivers/rides/{id}/accept", h.AcceptRide)
		protected.Get("/drivers/rides/history", h.GetDriverRideHistory)
	})
}

// ── Onboarding ──────────────────────────────────────────────────────

func (h *LogisticsHandler) SubmitOnboarding(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	var req SubmitOnboardingRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	app, err := h.service.SubmitOnboarding(r.Context(), userID, &req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusCreated, "Onboarding application submitted", app)
}

func (h *LogisticsHandler) UploadOnboardingDoc(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	var req UploadOnboardingDocRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.service.UploadOnboardingDoc(r.Context(), userID, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Document uploaded successfully", nil)
}

func (h *LogisticsHandler) GetOnboardingStatus(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	app, err := h.service.GetOnboardingStatus(r.Context(), userID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	if app == nil {
		response.Success(w, http.StatusOK, "No onboarding application found", nil)
		return
	}
	response.Success(w, http.StatusOK, "Onboarding status retrieved", app)
}

// ── SOS ─────────────────────────────────────────────────────────────

func (h *LogisticsHandler) TriggerSOS(w http.ResponseWriter, r *http.Request) {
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
	var req TriggerSOSRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	sos, err := h.service.TriggerSOS(r.Context(), driver.ID, &req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusCreated, "SOS triggered — help is on the way", sos)
}

func (h *LogisticsHandler) GetActiveSOS(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	events, err := h.service.GetActiveSOSEvents(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	if userID != uuid.Nil {
		if driver, dErr := h.service.GetDriverByUserID(r.Context(), userID); dErr == nil && driver != nil {
			filtered := make([]interface{}, 0)
			for _, ev := range events {
				if ev.DriverID == driver.ID {
					filtered = append(filtered, ev)
				}
			}
			response.Success(w, http.StatusOK, "Active SOS events", filtered)
			return
		}
	}
	response.Success(w, http.StatusOK, "Active SOS events", events)
}

func (h *LogisticsHandler) ResolveSOS(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	sosID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid SOS ID")
		return
	}
	var req struct {
		Status string `json:"status"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	status := req.Status
	if status == "" {
		status = "resolved"
	}
	if err := h.service.ResolveSOSEvent(r.Context(), sosID, status, &userID); err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "SOS event resolved", nil)
}

// ── Incentives ──────────────────────────────────────────────────────

func (h *LogisticsHandler) GetDriverIncentives(w http.ResponseWriter, r *http.Request) {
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
	incentives, err := h.service.GetDriverIncentives(r.Context(), driver.ID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Incentives retrieved", incentives)
}

// ── Cashout ─────────────────────────────────────────────────────────

func (h *LogisticsHandler) RequestCashout(w http.ResponseWriter, r *http.Request) {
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
	var req RequestCashoutRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	cashout, err := h.service.RequestCashout(r.Context(), driver.ID, &req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusCreated, "Cashout request submitted", cashout)
}

func (h *LogisticsHandler) GetCashoutSummary(w http.ResponseWriter, r *http.Request) {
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
	summary, err := h.service.GetCashoutSummary(r.Context(), driver.ID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Cashout summary", summary)
}

func (h *LogisticsHandler) GetCashoutHistory(w http.ResponseWriter, r *http.Request) {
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
	history, err := h.service.GetCashoutHistory(r.Context(), driver.ID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Cashout history", history)
}

// ── Batch Orders ────────────────────────────────────────────────────

func (h *LogisticsHandler) CreateBatchDelivery(w http.ResponseWriter, r *http.Request) {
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
	var req CreateBatchRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	batch, err := h.service.CreateBatchDelivery(r.Context(), driver.ID, &req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusCreated, "Batch delivery created", batch)
}

func (h *LogisticsHandler) GetActiveBatch(w http.ResponseWriter, r *http.Request) {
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
	batch, err := h.service.GetActiveBatch(r.Context(), driver.ID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Active batch", batch)
}

func (h *LogisticsHandler) UpdateBatchItem(w http.ResponseWriter, r *http.Request) {
	itemID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid item ID")
		return
	}
	var req UpdateBatchItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if err := h.service.UpdateBatchItem(r.Context(), itemID, req.Status); err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Batch item updated", nil)
}

func (h *LogisticsHandler) CompleteBatch(w http.ResponseWriter, r *http.Request) {
	batchID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid batch ID")
		return
	}
	if err := h.service.CompleteBatch(r.Context(), batchID); err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Batch delivery completed", nil)
}

// ── Heatmap ─────────────────────────────────────────────────────────

func (h *LogisticsHandler) GetDemandHeatmap(w http.ResponseWriter, r *http.Request) {
	var cityID *uuid.UUID
	if cidStr := r.URL.Query().Get("city_id"); cidStr != "" {
		cid, err := uuid.Parse(cidStr)
		if err == nil {
			cityID = &cid
		}
	}
	points, err := h.service.GetDemandHeatmap(r.Context(), cityID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	riderLat, errLat := strconv.ParseFloat(r.URL.Query().Get("lat"), 64)
	riderLng, errLng := strconv.ParseFloat(r.URL.Query().Get("lng"), 64)
	if errLat == nil && errLng == nil && riderLat != 0 && riderLng != 0 {
		for i := range points {
			d := haversineDistance(riderLat, riderLng, points[i].Latitude, points[i].Longitude)
			points[i].DistanceKm = float64(int(d*100+0.5)) / 100
		}
	}

	response.Success(w, http.StatusOK, "Demand heatmap data", points)
}

// ── Smart Dispatch ──────────────────────────────────────────────────

func (h *LogisticsHandler) GetDispatchCandidates(w http.ResponseWriter, r *http.Request) {
	lat, err1 := strconv.ParseFloat(r.URL.Query().Get("lat"), 64)
	lng, err2 := strconv.ParseFloat(r.URL.Query().Get("lng"), 64)
	if err1 != nil || err2 != nil {
		response.Error(w, http.StatusBadRequest, "Valid lat and lng required")
		return
	}
	candidates, err := h.service.GetDispatchCandidates(r.Context(), lat, lng)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Dispatch candidates ranked by score", candidates)
}

// ── ETA ─────────────────────────────────────────────────────────────

func (h *LogisticsHandler) CalculateETA(w http.ResponseWriter, r *http.Request) {
	fromLat, _ := strconv.ParseFloat(r.URL.Query().Get("from_lat"), 64)
	fromLng, _ := strconv.ParseFloat(r.URL.Query().Get("from_lng"), 64)
	toLat, _ := strconv.ParseFloat(r.URL.Query().Get("to_lat"), 64)
	toLng, _ := strconv.ParseFloat(r.URL.Query().Get("to_lng"), 64)

	if fromLat == 0 || fromLng == 0 || toLat == 0 || toLng == 0 {
		response.Error(w, http.StatusBadRequest, "from_lat, from_lng, to_lat, to_lng required")
		return
	}

	eta, err := h.service.CalculateETA(r.Context(), fromLat, fromLng, toLat, toLng)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "ETA calculated", eta)
}

// ── Ride-hailing ────────────────────────────────────────────────────

func (h *LogisticsHandler) RequestRide(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	var req RequestRideRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	ride, err := h.service.RequestRide(r.Context(), userID, &req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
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
		response.Error(w, http.StatusInternalServerError, err.Error())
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
		Status: "cancelled",
		Reason: body.Reason,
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
	if err := h.service.RateRide(r.Context(), rideID, req.Rating, userID); err != nil {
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
		response.Error(w, http.StatusConflict, err.Error())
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
