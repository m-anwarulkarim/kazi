package logistics

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/modules/auth"
	"github.com/kazi/delivery-platform/internal/modules/finance"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/kazi/delivery-platform/internal/shared/validator"
)

func (h *LogisticsHandler) RegisterExtendedRoutes(r chi.Router, authMiddleware, optionalAuthMiddleware func(http.Handler) http.Handler) {
	// Public endpoints for both logged-in and guest users
	r.Post("/rides/estimate", h.GetRideEstimate)
	r.Get("/geocode", h.GeocodeSearch)
	r.Get("/reverse-geocode", h.ReverseGeocode)
	r.Get("/cities", h.ListActiveCities)

	// Ride request (supports both authenticated and seamless guest booking)
	r.Group(func(pubOrAuth chi.Router) {
		pubOrAuth.Use(optionalAuthMiddleware)
		pubOrAuth.Post("/rides/request", h.RequestRide)
	})

	r.Group(func(protected chi.Router) {
		protected.Use(authMiddleware)

		// Onboarding (Applicant)
		protected.Post("/onboarding/apply", h.SubmitOnboarding)
		protected.Patch("/onboarding/apply", h.UpdateOnboarding)
		protected.Put("/onboarding/apply", h.UpdateOnboarding)
		protected.Patch("/onboarding", h.UpdateOnboarding)
		protected.Put("/onboarding", h.UpdateOnboarding)
		protected.Post("/onboarding/upload-doc", h.UploadOnboardingDoc)
		protected.Post("/onboarding/submit", h.SubmitOnboardingForReview)
		protected.Get("/onboarding/status", h.GetOnboardingStatus)
		protected.Get("/onboarding/history", h.GetOnboardingHistory)
		protected.Get("/onboarding/check-nid", h.CheckNIDAvailability)

		// Onboarding (Admin Review)
		protected.Group(func(adminOnly chi.Router) {
			adminOnly.Use(middleware.RequireRole("admin", "super_admin"))
			adminOnly.Get("/onboarding/applications", h.ListOnboardingApplications)
			adminOnly.Patch("/onboarding/applications/{id}", h.AdminUpdateOnboardingApplication)
			adminOnly.Put("/onboarding/applications/{id}", h.AdminUpdateOnboardingApplication)
			adminOnly.Get("/onboarding/applications/{id}/history", h.AdminGetOnboardingApplicationHistory)
			adminOnly.Post("/onboarding/review", h.ReviewOnboarding)

			// Admin Rider Incentives & Quests
			adminOnly.Get("/admin/incentives", h.AdminGetIncentives)
			adminOnly.Post("/admin/incentives", h.AdminCreateIncentive)
			adminOnly.Put("/admin/incentives/{id}", h.AdminUpdateIncentive)
			adminOnly.Patch("/admin/incentives/{id}/toggle", h.AdminToggleIncentive)
			adminOnly.Delete("/admin/incentives/{id}", h.AdminDeleteIncentive)
			adminOnly.Get("/admin/incentives/{id}/participants", h.AdminGetIncentiveParticipants)

			// Admin Rider Shifts & Cancellations
			adminOnly.Get("/admin/shifts/overview", h.AdminGetShiftsOverview)
			adminOnly.Get("/admin/shifts/cancellations", h.AdminListShiftCancellations)
			adminOnly.Post("/admin/shifts/cancellations/{id}/approve", h.AdminApproveShiftCancellation)
			adminOnly.Post("/admin/shifts/cancellations/{id}/reject", h.AdminRejectShiftCancellation)
		})

		// SOS
		protected.Post("/drivers/sos", h.TriggerSOS)
		protected.Get("/drivers/sos/active", h.GetActiveSOS)
		protected.Get("/drivers/sos/history", h.GetDriverSOSHistory)
		protected.Post("/drivers/sos/{id}/resolve", h.ResolveSOS)
		protected.Put("/drivers/sos/{id}/resolve", h.ResolveSOS)

		// Emergency Order Handover & Relay
		protected.Post("/drivers/emergency/handover/initiate", h.InitiateEmergencyHandover)
		protected.Get("/drivers/emergency/handover/active", h.GetActiveEmergencyHandover)
		protected.Post("/drivers/emergency/handover/accept", h.AcceptEmergencyHandover)
		protected.Get("/drivers/emergency/rescues/available", h.ListAvailableEmergencyRescues)
		protected.Post("/drivers/emergency/handover/{id}/cancel", h.CancelEmergencyHandover)

		// Incentives
		protected.Get("/drivers/incentives", h.GetDriverIncentives)
		protected.Post("/drivers/incentives/{id}/claim", h.ClaimIncentiveBonus)

		// Cashout & Payout Accounts
		protected.Post("/drivers/cashout", h.RequestCashout)
		protected.Post("/drivers/cashout/{id}/cancel", h.CancelCashout)
		protected.Get("/drivers/cashout/summary", h.GetCashoutSummary)
		protected.Get("/drivers/cashout/statement", h.GetCashoutStatement)
		protected.Get("/drivers/cashout/history", h.GetCashoutHistory)
		protected.Get("/drivers/payout-accounts", h.GetPayoutAccounts)
		protected.Put("/drivers/payout-accounts", h.UpdatePayoutAccounts)

		// Rider cash in hand (COD) — limit status and deposit requests
		protected.Get("/drivers/cash/status", h.GetCashStatus)
		protected.Get("/drivers/cash/deposits", h.ListMyCashDeposits)
		protected.Post("/drivers/cash/deposits", h.CreateCashDepositRequest)
		protected.Post("/drivers/cash/deposits/{id}/cancel", h.CancelCashDepositRequest)
		protected.Post("/drivers/cash/deposits/pay", h.PayCashDeposit)
		protected.Group(func(adminOnly chi.Router) {
			adminOnly.Use(middleware.RequireRole("admin", "super_admin"))
			adminOnly.Get("/admin/cash-deposits", h.AdminListCashDeposits)
			adminOnly.Get("/admin/cash-deposits/summary", h.AdminGetCashDepositSummary)
			adminOnly.Get("/admin/cash-deposits/riders", h.AdminSearchDriversForCash)
			adminOnly.Post("/admin/cash-deposits/manual", h.AdminCreateManualCashDeposit)
			adminOnly.Post("/admin/cash-deposits/{id}/confirm", h.AdminConfirmCashDeposit)
			adminOnly.Post("/admin/cash-deposits/{id}/reject", h.AdminRejectCashDeposit)

			// Delivery Time Extensions Oversight (Admin)
			adminOnly.Get("/admin/orders/time-extensions", h.AdminListTimeExtensions)
			adminOnly.Post("/admin/orders/{id}/override-eta", h.AdminOverrideOrderETA)

			// Return Points Management (Admin)
			adminOnly.Get("/admin/return-points", h.ListReturnPoints)
			adminOnly.Post("/admin/return-points", h.CreateReturnPoint)

			// Incident Management (Admin)
			adminOnly.Get("/admin/incidents", h.AdminListIncidents)
			adminOnly.Post("/admin/incidents/{id}/resolve", h.AdminResolveIncident)
		})

		// Batch Orders
		protected.Post("/drivers/batch", h.CreateBatchDelivery)
		protected.Get("/drivers/batch/active", h.GetActiveBatch)
		protected.Put("/drivers/batch/items/{id}", h.UpdateBatchItem)
		protected.Post("/drivers/batch/{id}/complete", h.CompleteBatch)

		// Working Zone
		protected.Get("/drivers/me/working-zone", h.GetWorkingZone)
		protected.Get("/drivers/me/zone-overview", h.GetRiderZoneOverview)
		protected.Put("/drivers/me/working-zone", h.SetWorkingZone)
		protected.Delete("/drivers/me/working-zone", h.ClearWorkingZone)
		protected.Put("/drivers/me/location-mode", h.SetLocationMode)
		protected.Put("/drivers/me/pharmacy-24-7", h.SetPharmacy247)

		// Heatmap
		protected.Get("/drivers/heatmap", h.GetDemandHeatmap)

		// Shift Booking & Schedule
		protected.Get("/drivers/shifts", h.GetDriverShifts)
		protected.Post("/drivers/shifts/{id}/book", h.BookDriverShift)
		protected.Delete("/drivers/shifts/{id}/book", h.CancelDriverShift)
		protected.Post("/drivers/shifts/{id}/request-cancel", h.RequestCancelDriverShift)

		// Smart Dispatch (admin)
		protected.Get("/dispatch/candidates", h.GetDispatchCandidates)

		// ETA
		protected.Get("/eta", h.CalculateETA)

		// Delivery Time Extension & Proximity Arrival Alert (Rider)
		protected.Post("/orders/{id}/extend-time", h.ExtendOrderTime)
		protected.Put("/orders/{id}/arrival-alert-setting", h.SetArrivalAlertSetting)
		protected.Post("/orders/{id}/trigger-arrival-alert", h.TriggerArrivalAlert)

		// Ride-hailing (Customer)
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

		// Ride offer accept/decline & penalties
		protected.Post("/drivers/rides/{rideID}/offer/accept", h.AcceptRideOffer)
		protected.Post("/drivers/rides/{rideID}/offer/decline", h.DeclineRideOffer)
		protected.Post("/rides/{rideID}/cancel-with-penalty", h.CancelRideWithPenalty)
		protected.Get("/drivers/penalties", h.GetPenaltyHistory)
	})
}

// ── Onboarding ──────────────────────────────────────────────────────

func (h *LogisticsHandler) SubmitOnboarding(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Authentication required")
		return
	}
	var req SubmitOnboardingRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error(), map[string]interface{}{"code": "validation_error"})
		return
	}
	app, err := h.service.SubmitOnboarding(r.Context(), userID, &req)
	if err != nil {
		logisticsFail(w, "SubmitOnboarding", err, http.StatusBadRequest)
		return
	}
	response.Success(w, http.StatusCreated, "Onboarding application submitted", app)
}

func (h *LogisticsHandler) UpdateOnboarding(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Authentication required")
		return
	}
	var req SubmitOnboardingRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error(), map[string]interface{}{"code": "validation_error"})
		return
	}
	app, err := h.service.UpdateOnboarding(r.Context(), userID, &req)
	if err != nil {
		logisticsFail(w, "UpdateOnboarding", err, http.StatusBadRequest)
		return
	}
	response.Success(w, http.StatusOK, "Onboarding application updated", DriverOnboardingStatusResponse{
		DriverOnboardingApplication: *app,
		MissingDocuments:            computeRiderMissingDocs(app),
	})
}

func (h *LogisticsHandler) GetOnboardingHistory(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Authentication required")
		return
	}
	logs, err := h.service.GetOnboardingAuditLogs(r.Context(), userID)
	if err != nil {
		logisticsFail(w, "GetOnboardingHistory", err, http.StatusInternalServerError)
		return
	}
	response.Success(w, http.StatusOK, "Onboarding history retrieved", logs)
}

func (h *LogisticsHandler) AdminUpdateOnboardingApplication(w http.ResponseWriter, r *http.Request) {
	adminID := middleware.GetUserID(r)
	appID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid application ID")
		return
	}
	var req AdminUpdateRiderAppRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	app, err := h.service.AdminUpdateOnboardingApplication(r.Context(), appID, adminID, &req)
	if err != nil {
		logisticsFail(w, "AdminUpdateOnboardingApplication", err, http.StatusBadRequest)
		return
	}
	response.Success(w, http.StatusOK, "Rider application updated", app)
}

func (h *LogisticsHandler) AdminGetOnboardingApplicationHistory(w http.ResponseWriter, r *http.Request) {
	appID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid application ID")
		return
	}
	logs, err := h.service.GetOnboardingAuditLogsByAppID(r.Context(), appID)
	if err != nil {
		logisticsFail(w, "AdminGetOnboardingApplicationHistory", err, http.StatusInternalServerError)
		return
	}
	response.Success(w, http.StatusOK, "Rider application history retrieved", logs)
}

func (h *LogisticsHandler) ListActiveCities(w http.ResponseWriter, r *http.Request) {
	cities, err := h.service.ListActiveCities(r.Context())
	if err != nil {
		log.Printf("[logistics] ListActiveCities: %v", err)
		response.Error(w, http.StatusInternalServerError, "Failed to load active cities")
		return
	}
	response.Success(w, http.StatusOK, "Active cities retrieved", cities)
}

func (h *LogisticsHandler) UploadOnboardingDoc(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Authentication required")
		return
	}
	var req UploadOnboardingDocRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error(), map[string]interface{}{"code": "validation_error"})
		return
	}
	app, err := h.service.UploadOnboardingDoc(r.Context(), userID, &req)
	if err != nil {
		logisticsFail(w, "UploadOnboardingDoc", err, http.StatusBadRequest)
		return
	}
	response.Success(w, http.StatusOK, "Document uploaded successfully", app)
}

// SubmitOnboardingForReview is the applicant's explicit "Submit for review" action.
func (h *LogisticsHandler) SubmitOnboardingForReview(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Authentication required")
		return
	}
	app, err := h.service.SubmitOnboardingForReview(r.Context(), userID)
	if err != nil {
		logisticsFail(w, "SubmitOnboardingForReview", err, http.StatusBadRequest)
		return
	}
	response.Success(w, http.StatusOK, "Application submitted for review", DriverOnboardingStatusResponse{
		DriverOnboardingApplication: *app,
		MissingDocuments:            computeRiderMissingDocs(app),
	})
}

func computeRiderMissingDocs(app *models.DriverOnboardingApplication) []string {
	if app.Status == models.OnboardingApproved {
		return []string{}
	}
	missing := make([]string, 0)
	if app.NIDFrontURL == nil || strings.TrimSpace(*app.NIDFrontURL) == "" {
		missing = append(missing, "nid_front")
	}
	if app.NIDBackURL == nil || strings.TrimSpace(*app.NIDBackURL) == "" {
		missing = append(missing, "nid_back")
	}
	if app.LicenseURL == nil || strings.TrimSpace(*app.LicenseURL) == "" {
		missing = append(missing, "license")
	}
	if app.VehiclePhotoURL == nil || strings.TrimSpace(*app.VehiclePhotoURL) == "" {
		missing = append(missing, "vehicle_photo")
	}
	if app.SelfieURL == nil || strings.TrimSpace(*app.SelfieURL) == "" {
		missing = append(missing, "selfie")
	}
	return missing
}

func (h *LogisticsHandler) GetOnboardingStatus(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Authentication required")
		return
	}
	app, err := h.service.GetOnboardingStatus(r.Context(), userID)
	if err != nil {
		log.Printf("[logistics] GetOnboardingStatus: %v", err)
		response.Error(w, http.StatusInternalServerError, "Failed to get onboarding status")
		return
	}
	if app == nil {
		response.Success(w, http.StatusOK, "No onboarding application found", nil)
		return
	}
	missing := computeRiderMissingDocs(app)
	resp := DriverOnboardingStatusResponse{
		DriverOnboardingApplication: *app,
		MissingDocuments:            missing,
	}
	response.Success(w, http.StatusOK, "Onboarding status retrieved", resp)
}

func (h *LogisticsHandler) CheckNIDAvailability(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Authentication required")
		return
	}
	nid := strings.TrimSpace(r.URL.Query().Get("nid"))
	if nid == "" {
		response.JSON(w, http.StatusOK, map[string]interface{}{"nid_taken": false})
		return
	}
	taken, err := h.service.CheckNIDTaken(r.Context(), userID, nid)
	if err != nil {
		response.JSON(w, http.StatusOK, map[string]interface{}{"nid_taken": false})
		return
	}
	msg := ""
	if taken {
		msg = "NID number is already registered to another approved partner"
	}
	response.JSON(w, http.StatusOK, map[string]interface{}{"nid_taken": taken, "nid_message": msg})
}

func (h *LogisticsHandler) ListOnboardingApplications(w http.ResponseWriter, r *http.Request) {
	statusFilter := strings.TrimSpace(r.URL.Query().Get("status"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	apps, total, err := h.service.ListOnboardingApplications(r.Context(), statusFilter, limit, offset)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Onboarding applications retrieved", map[string]interface{}{
		"applications": apps,
		"total":        total,
	})
}

func (h *LogisticsHandler) ReviewOnboarding(w http.ResponseWriter, r *http.Request) {
	reviewerID := middleware.GetUserID(r)
	if reviewerID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Authentication required")
		return
	}
	var req ReviewOnboardingRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error(), map[string]interface{}{"code": "validation_error"})
		return
	}
	if err := h.service.ReviewOnboarding(r.Context(), reviewerID, &req); err != nil {
		logisticsFail(w, "ReviewOnboarding", err, http.StatusBadRequest)
		return
	}
	response.Success(w, http.StatusOK, "Onboarding application reviewed", nil)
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
	nextOfKin := ""
	if driver.User != nil {
		if driver.User.NextOfKinPhone != nil && strings.TrimSpace(*driver.User.NextOfKinPhone) != "" {
			nextOfKin = strings.TrimSpace(*driver.User.NextOfKinPhone)
		} else if driver.User.EmergencyContactPhone != nil && strings.TrimSpace(*driver.User.EmergencyContactPhone) != "" {
			nextOfKin = strings.TrimSpace(*driver.User.EmergencyContactPhone)
		}
	}
	response.Success(w, http.StatusCreated, "SOS triggered — help is on the way", map[string]interface{}{
		"sos": sos,
		"emergency_numbers": map[string]string{
			"police":         "999",
			"next_of_kin":    nextOfKin,
			"control_center": "+8801700000000",
		},
	})
}

func (h *LogisticsHandler) GetActiveSOS(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	role := strings.ToLower(strings.TrimSpace(middleware.GetUserRole(r)))
	isAdmin := role == "admin" || role == "super_admin"

	// Admins calling with ?scope=all see all active SOS alerts across fleet;
	// Drivers (and admin viewing their own rider portal without scope=all) see only their own active SOS.
	if isAdmin && strings.EqualFold(r.URL.Query().Get("scope"), "all") {
		events, err := h.service.GetActiveSOSEvents(r.Context())
		if err != nil {
			response.Error(w, http.StatusInternalServerError, err.Error())
			return
		}
		response.Success(w, http.StatusOK, "Active SOS events", h.enrichAdminSOSEvents(events))
		return
	}

	driver, dErr := h.service.GetDriverByUserID(r.Context(), userID)
	if dErr != nil || driver == nil {
		if isAdmin {
			events, err := h.service.GetActiveSOSEvents(r.Context())
			if err != nil {
				response.Error(w, http.StatusInternalServerError, err.Error())
				return
			}
			response.Success(w, http.StatusOK, "Active SOS events", h.enrichAdminSOSEvents(events))
			return
		}
		response.Error(w, http.StatusForbidden, "Driver profile required")
		return
	}

	active, err := h.service.GetActiveSOSByDriver(r.Context(), driver.ID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	out := make([]models.DriverSOSEvent, 0, 1)
	if active != nil {
		out = append(out, *active)
	}
	response.Success(w, http.StatusOK, "Active SOS events", out)
}

func (h *LogisticsHandler) enrichAdminSOSEvents(events []models.DriverSOSEvent) []map[string]interface{} {
	out := make([]map[string]interface{}, 0, len(events))
	for _, ev := range events {
		item := map[string]interface{}{
			"id":             ev.ID,
			"driver_id":      ev.DriverID,
			"order_id":       ev.OrderID,
			"latitude":       ev.Latitude,
			"longitude":      ev.Longitude,
			"live_latitude":  ev.Latitude,
			"live_longitude": ev.Longitude,
			"sos_type":       ev.SOSType,
			"description":    ev.Description,
			"status":         ev.Status,
			"created_at":     ev.CreatedAt,
		}
		out = append(out, item)
	}
	return out
}

func (h *LogisticsHandler) GetDriverSOSHistory(w http.ResponseWriter, r *http.Request) {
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
	history, err := h.service.GetDriverSOSHistory(r.Context(), driver.ID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	if history == nil {
		history = []models.DriverSOSEvent{}
	}
	response.Success(w, http.StatusOK, "SOS history retrieved", history)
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
	if err := h.service.ResolveSOSEvent(r.Context(), userID, middleware.GetUserRole(r), sosID, status); err != nil {
		if strings.Contains(err.Error(), "unauthorized") {
			response.Error(w, http.StatusForbidden, err.Error())
			return
		}
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "SOS event updated", nil)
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

func (h *LogisticsHandler) ClaimIncentiveBonus(w http.ResponseWriter, r *http.Request) {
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
	ruleID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid incentive rule ID")
		return
	}
	res, err := h.service.ClaimIncentiveBonus(r.Context(), driver.ID, ruleID)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, res.Message, res)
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
	req.IdempotencyKey = strings.TrimSpace(r.Header.Get("Idempotency-Key"))
	cashout, err := h.service.RequestCashout(r.Context(), driver.ID, &req)
	if err != nil {
		if pe, ok := finance.AsPayoutError(err); ok {
			response.Error(w, pe.HTTP, pe.Message, pe.Extra)
			return
		}
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if cashout != nil && cashout.Replayed {
		w.Header().Set("Idempotent-Replay", "true")
		response.Success(w, http.StatusOK, "Cashout request already submitted", cashout)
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

func (h *LogisticsHandler) GetCashoutStatement(w http.ResponseWriter, r *http.Request) {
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
	from, to := finance.ParseStatementRange(r.URL.Query().Get("from"), r.URL.Query().Get("to"), time.Now())
	st, err := h.service.GetRiderStatement(r.Context(), driver.ID, from, to)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Could not build statement")
		return
	}
	response.Success(w, http.StatusOK, "Earnings statement", st)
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
	statusFilter := strings.TrimSpace(r.URL.Query().Get("status"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 {
		limit = 50
	} else if limit > 100 {
		limit = 100
	}
	history, err := h.service.GetCashoutHistory(r.Context(), driver.ID, statusFilter, limit)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Cashout history", history)
}

func (h *LogisticsHandler) CancelCashout(w http.ResponseWriter, r *http.Request) {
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
	cashoutID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid cashout ID")
		return
	}
	if err := h.service.CancelCashout(r.Context(), driver.ID, cashoutID); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "ক্যাশআউট রিকোয়েস্ট বাতিল করা হয়েছে", nil)
}

func (h *LogisticsHandler) GetPayoutAccounts(w http.ResponseWriter, r *http.Request) {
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
	acct, err := h.service.GetPayoutAccounts(r.Context(), driver.ID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Payout accounts retrieved", acct)
}

func (h *LogisticsHandler) UpdatePayoutAccounts(w http.ResponseWriter, r *http.Request) {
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
	var req DriverPayoutAccount
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	updated, err := h.service.UpdatePayoutAccounts(r.Context(), driver.ID, &req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "পেআউট অ্যাকাউন্ট সংরক্ষণ করা হয়েছে", updated)
}

func (h *LogisticsHandler) GetEarningsLedger(w http.ResponseWriter, r *http.Request) {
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
	earningType := strings.TrimSpace(r.URL.Query().Get("type"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 {
		limit = 50
	} else if limit > 100 {
		limit = 100
	}
	entries, err := h.service.GetEarningsLedger(r.Context(), driver.ID, earningType, limit)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Earnings ledger retrieved", entries)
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

// ── Shift Booking & Schedule ────────────────────────────────────────

func (h *LogisticsHandler) GetDriverShifts(w http.ResponseWriter, r *http.Request) {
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
	overview, err := h.service.GetDriverShiftsOverview(r.Context(), driver.ID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Driver shifts retrieved", overview)
}

func (h *LogisticsHandler) BookDriverShift(w http.ResponseWriter, r *http.Request) {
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
	slotID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid shift slot ID")
		return
	}
	slot, err := h.service.BookDriverShift(r.Context(), driver.ID, slotID)
	if err != nil {
		response.Error(w, http.StatusConflict, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Shift booked successfully", slot)
}

func (h *LogisticsHandler) CancelDriverShift(w http.ResponseWriter, r *http.Request) {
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
	slotID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid shift slot ID")
		return
	}
	if err := h.service.CancelDriverShift(r.Context(), driver.ID, slotID); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Shift booking cancelled", nil)
}

func (h *LogisticsHandler) RequestCancelDriverShift(w http.ResponseWriter, r *http.Request) {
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
	slotID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid shift slot ID")
		return
	}
	var req RequestShiftCancellationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	req.Reason = strings.TrimSpace(req.Reason)
	if req.Reason == "" {
		response.Error(w, http.StatusBadRequest, "Cancellation reason is required")
		return
	}

	if err := h.service.RequestDriverShiftCancellation(r.Context(), driver.ID, slotID, req.Reason); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Shift cancellation request submitted for admin review", nil)
}

func (h *LogisticsHandler) AdminGetShiftsOverview(w http.ResponseWriter, r *http.Request) {
	overview, err := h.service.AdminGetShiftsOverview(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Admin shifts overview retrieved", overview)
}

func (h *LogisticsHandler) AdminListShiftCancellations(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	items, err := h.service.AdminListShiftCancellations(r.Context(), status)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Shift cancellation requests retrieved", items)
}

func (h *LogisticsHandler) AdminApproveShiftCancellation(w http.ResponseWriter, r *http.Request) {
	adminID := middleware.GetUserID(r)
	if adminID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	bookingID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid booking ID")
		return
	}
	var req AdminReviewShiftCancellationRequest
	_ = json.NewDecoder(r.Body).Decode(&req)

	item, err := h.service.AdminReviewShiftCancellation(r.Context(), bookingID, adminID, true, req.Notes)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Shift cancellation approved successfully", item)
}

func (h *LogisticsHandler) AdminRejectShiftCancellation(w http.ResponseWriter, r *http.Request) {
	adminID := middleware.GetUserID(r)
	if adminID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	bookingID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid booking ID")
		return
	}
	var req AdminReviewShiftCancellationRequest
	_ = json.NewDecoder(r.Body).Decode(&req)

	item, err := h.service.AdminReviewShiftCancellation(r.Context(), bookingID, adminID, false, req.Notes)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Shift cancellation request rejected", item)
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
	var req RequestRideRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	userID := middleware.GetUserID(r)
	var authResp *auth.AuthResponse

	// Seamless guest booking if unauthenticated
	if userID == uuid.Nil {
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
				response.Error(w, http.StatusInternalServerError, "গেস্ট অ্যাকাউন্ট তৈরি করা যায়নি: "+err.Error())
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
	results, err := h.service.GeocodeSearch(r.Context(), q, lat, lng, lang)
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

