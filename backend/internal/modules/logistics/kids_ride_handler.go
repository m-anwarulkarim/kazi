package logistics

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

// RegisterKidsRideRoutes registers customer/parent and driver kids ride endpoints
func (h *LogisticsHandler) RegisterKidsRideRoutes(r chi.Router, authMiddleware func(http.Handler) http.Handler) {
	// Public verified school directory & kids rides feature config
	r.Get("/kids/schools", h.ListSchoolInstitutions)
	r.Get("/kids/config", h.GetKidsRidesConfig)

	r.Group(func(p chi.Router) {
		p.Use(authMiddleware)

		// Child Profiles & Authorized Contacts
		p.Get("/kids/profiles", h.ListChildProfiles)
		p.Post("/kids/profiles", h.CreateChildProfile)
		p.Get("/kids/profiles/{id}", h.GetChildProfile)
		p.Delete("/kids/profiles/{id}", h.DeleteChildProfile)
		p.Post("/kids/profiles/{id}/guardians", h.AddAuthorizedGuardian)
		p.Delete("/kids/guardians/{id}", h.DeleteAuthorizedGuardian)

		// School Management (Verified Schools, Daily Attendance / Absent Toggle, Gate Handover PIN, Transport Passes)
		p.Post("/kids/schools", h.CreateSchoolInstitution)
		p.Get("/kids/school-overview", h.GetKidsSchoolOverview)
		p.Post("/kids/attendance/absent", h.ToggleChildAbsentToday)
		p.Post("/kids/attendance/checkin", h.RecordSchoolCheckin)
		p.Post("/kids/transport-pass", h.UpsertSchoolTransportPass)

		// Recurring School Schedule
		p.Get("/kids/recurring", h.ListRecurringKidsRides)
		p.Post("/kids/recurring", h.CreateRecurringKidsRide)
		p.Put("/kids/recurring/{id}/toggle", h.ToggleRecurringKidsRide)

		// Instant / Single Kids Ride Booking
		p.Post("/rides/kids/request", h.RequestKidsRide)

		// Driver Verification & Drop-off Handover Photo
		p.Post("/rides/kids/{id}/verify-codeword", h.DriverVerifyCodeWord)
		p.Post("/rides/kids/{id}/dropoff-photo", h.DriverUploadDropoffPhoto)
	})
}

// RegisterKidsRideAdminRoutes registers mission control and CareDriver certification
func (h *LogisticsHandler) RegisterKidsRideAdminRoutes(r chi.Router, authMiddleware func(http.Handler) http.Handler) {
	r.Group(func(adminOnly chi.Router) {
		adminOnly.Use(authMiddleware, middleware.RequireRole("admin", "super_admin"))

		adminOnly.Get("/kids-rides/live", h.AdminListKidsRidesLive)
		adminOnly.Get("/kids-rides/settings", h.AdminGetKidsRidesSettings)
		adminOnly.Put("/kids-rides/settings", h.AdminUpdateKidsRidesSettings)
		adminOnly.Post("/drivers/{id}/care-cert", h.AdminCertifyDriver)
	})
}

// -----------------------------------------------------------------------------
// Kids Rides Feature Config (Public + Admin Toggle)
// -----------------------------------------------------------------------------

func (h *LogisticsHandler) GetKidsRidesConfig(w http.ResponseWriter, r *http.Request) {
	enabled := h.service.IsChildProfilesEnabled(r.Context())
	response.Success(w, http.StatusOK, "Kids rides config", map[string]interface{}{
		"allow_child_profiles": enabled,
	})
}

func (h *LogisticsHandler) AdminGetKidsRidesSettings(w http.ResponseWriter, r *http.Request) {
	enabled := h.service.IsChildProfilesEnabled(r.Context())
	response.Success(w, http.StatusOK, "Kids rides settings", map[string]interface{}{
		"allow_child_profiles": enabled,
	})
}

func (h *LogisticsHandler) AdminUpdateKidsRidesSettings(w http.ResponseWriter, r *http.Request) {
	var body struct {
		AllowChildProfiles bool `json:"allow_child_profiles"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if err := h.service.SetChildProfilesEnabled(r.Context(), body.AllowChildProfiles); err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to update kids rides settings")
		return
	}
	response.Success(w, http.StatusOK, "Kids rides settings updated", map[string]interface{}{
		"allow_child_profiles": body.AllowChildProfiles,
	})
}

// -----------------------------------------------------------------------------
// Child Profiles Handlers
// -----------------------------------------------------------------------------

func (h *LogisticsHandler) CreateChildProfile(w http.ResponseWriter, r *http.Request) {
	parentID := middleware.GetUserID(r)
	if parentID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req CreateChildProfileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	profile, err := h.service.CreateChildProfile(r.Context(), parentID, req)
	if err != nil {
		cashErrStatus(w, err)
		return
	}

	response.Success(w, http.StatusCreated, "Child profile created successfully", profile)
}

func (h *LogisticsHandler) ListChildProfiles(w http.ResponseWriter, r *http.Request) {
	parentID := middleware.GetUserID(r)
	if parentID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	list, err := h.service.ListChildProfiles(r.Context(), parentID)
	if err != nil {
		cashErrStatus(w, err)
		return
	}

	response.Success(w, http.StatusOK, "Child profiles", list)
}

func (h *LogisticsHandler) GetChildProfile(w http.ResponseWriter, r *http.Request) {
	parentID := middleware.GetUserID(r)
	if parentID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	childID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid child ID")
		return
	}

	profile, err := h.service.GetChildProfile(r.Context(), parentID, childID)
	if err != nil {
		cashErrStatus(w, err)
		return
	}

	response.Success(w, http.StatusOK, "Child profile", profile)
}

func (h *LogisticsHandler) DeleteChildProfile(w http.ResponseWriter, r *http.Request) {
	parentID := middleware.GetUserID(r)
	if parentID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	childID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid child ID")
		return
	}

	if err := h.service.DeleteChildProfile(r.Context(), parentID, childID); err != nil {
		cashErrStatus(w, err)
		return
	}

	response.Success(w, http.StatusOK, "Child profile deleted", nil)
}

// -----------------------------------------------------------------------------
// Authorized Guardians Handlers
// -----------------------------------------------------------------------------

func (h *LogisticsHandler) AddAuthorizedGuardian(w http.ResponseWriter, r *http.Request) {
	parentID := middleware.GetUserID(r)
	if parentID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	childID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid child ID")
		return
	}

	var req AddAuthorizedGuardianRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	g, err := h.service.AddAuthorizedGuardian(r.Context(), parentID, childID, req)
	if err != nil {
		cashErrStatus(w, err)
		return
	}

	response.Success(w, http.StatusCreated, "Authorized guardian added", g)
}

func (h *LogisticsHandler) DeleteAuthorizedGuardian(w http.ResponseWriter, r *http.Request) {
	parentID := middleware.GetUserID(r)
	if parentID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	guardianID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid guardian ID")
		return
	}

	if err := h.service.DeleteAuthorizedGuardian(r.Context(), parentID, guardianID); err != nil {
		cashErrStatus(w, err)
		return
	}

	response.Success(w, http.StatusOK, "Authorized guardian deleted", nil)
}

// -----------------------------------------------------------------------------
// Recurring Rides Handlers
// -----------------------------------------------------------------------------

func (h *LogisticsHandler) CreateRecurringKidsRide(w http.ResponseWriter, r *http.Request) {
	parentID := middleware.GetUserID(r)
	if parentID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req CreateRecurringKidsRideRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	rec, err := h.service.CreateRecurringKidsRide(r.Context(), parentID, req)
	if err != nil {
		cashErrStatus(w, err)
		return
	}

	response.Success(w, http.StatusCreated, "Recurring school commute scheduled", rec)
}

func (h *LogisticsHandler) ListRecurringKidsRides(w http.ResponseWriter, r *http.Request) {
	parentID := middleware.GetUserID(r)
	if parentID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	list, err := h.service.ListRecurringKidsRides(r.Context(), parentID)
	if err != nil {
		cashErrStatus(w, err)
		return
	}

	response.Success(w, http.StatusOK, "Recurring school commute schedules", list)
}

func (h *LogisticsHandler) ToggleRecurringKidsRide(w http.ResponseWriter, r *http.Request) {
	parentID := middleware.GetUserID(r)
	if parentID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	scheduleID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid schedule ID")
		return
	}

	var body struct {
		IsActive bool `json:"is_active"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := h.service.ToggleRecurringKidsRide(r.Context(), parentID, scheduleID, body.IsActive); err != nil {
		cashErrStatus(w, err)
		return
	}

	response.Success(w, http.StatusOK, "Schedule updated", map[string]bool{"is_active": body.IsActive})
}

// -----------------------------------------------------------------------------
// Kids Ride Request & Handover Handlers
// -----------------------------------------------------------------------------

func (h *LogisticsHandler) RequestKidsRide(w http.ResponseWriter, r *http.Request) {
	parentID := middleware.GetUserID(r)
	if parentID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req RequestKidsRideRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	trip, err := h.service.RequestKidsRide(r.Context(), parentID, req)
	if err != nil {
		cashErrStatus(w, err)
		return
	}

	response.Success(w, http.StatusCreated, "Kids SafeRide requested", trip)
}

func (h *LogisticsHandler) DriverVerifyCodeWord(w http.ResponseWriter, r *http.Request) {
	driverID, ok := h.riderForRequest(w, r)
	if !ok {
		return
	}

	rideID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid ride ID")
		return
	}

	var req VerifyCodeWordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := h.service.DriverVerifyCodeWord(r.Context(), driverID, rideID, req.CodeWord, req.StartOTP); err != nil {
		cashErrStatus(w, err)
		return
	}

	response.Success(w, http.StatusOK, "Code-word verified successfully! Child boarded.", nil)
}

func (h *LogisticsHandler) DriverUploadDropoffPhoto(w http.ResponseWriter, r *http.Request) {
	driverID, ok := h.riderForRequest(w, r)
	if !ok {
		return
	}

	rideID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid ride ID")
		return
	}

	var req DropoffPhotoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	trip, err := h.service.DriverUploadDropoffPhoto(r.Context(), driverID, rideID, req)
	if err != nil {
		cashErrStatus(w, err)
		return
	}

	response.Success(w, http.StatusOK, "Drop-off photo verified and ride completed successfully", trip)
}

// -----------------------------------------------------------------------------
// Admin Handlers
// -----------------------------------------------------------------------------

func (h *LogisticsHandler) AdminListKidsRidesLive(w http.ResponseWriter, r *http.Request) {
	items, err := h.service.AdminListKidsRidesLive(r.Context())
	if err != nil {
		cashErrStatus(w, err)
		return
	}

	response.Success(w, http.StatusOK, "Kids rides live fleet", items)
}

func (h *LogisticsHandler) AdminCertifyDriver(w http.ResponseWriter, r *http.Request) {
	adminID := middleware.GetUserID(r)
	if adminID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	driverID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid driver ID")
		return
	}

	var req DriverCareCertRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	cert, err := h.service.AdminCertifyDriver(r.Context(), adminID, driverID, req)
	if err != nil {
		cashErrStatus(w, err)
		return
	}

	response.Success(w, http.StatusOK, "Driver care certification updated", cert)
}
