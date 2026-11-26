package referral

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/kazi/delivery-platform/internal/shared/validator"
)

type ReferralHandler struct {
	service ReferralService
}

func NewReferralHandler(service ReferralService) *ReferralHandler {
	return &ReferralHandler{service: service}
}

func (h *ReferralHandler) RegisterRoutes(r chi.Router, authMiddleware func(http.Handler) http.Handler) {
	// Public: a prospective signup following a deep link isn't logged in yet.
	r.Get("/resolve/{code}", h.ResolveCode)

	r.Group(func(protected chi.Router) {
		protected.Use(authMiddleware)
		protected.Post("/generate", h.GenerateCode)
		protected.Post("/apply", h.ApplyCode)
		protected.Get("/my", h.GetMyReferrals)
		protected.Get("/stats", h.GetStats)
	})
}

// ResolveCode implements GET /referrals/resolve/{code} — used by the signup page to show
// "You were invited by <name>" before the account even exists. Never returns the referrer's
// phone/email, only their public display name.
func (h *ReferralHandler) ResolveCode(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")
	valid, referrerName, err := h.service.ResolveCode(r.Context(), code)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	resp := map[string]interface{}{"valid": valid}
	if valid && referrerName != "" {
		resp["referrer_name"] = referrerName
	}
	response.Success(w, http.StatusOK, "Referral code resolved", resp)
}

func (h *ReferralHandler) GenerateCode(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	ref, err := h.service.GenerateCode(r.Context(), userID)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusCreated, "Referral code generated", ref)
}

func (h *ReferralHandler) ApplyCode(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req ApplyReferralRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.service.ApplyCode(r.Context(), userID, req.Code, ""); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Referral code applied successfully", nil)
}

func (h *ReferralHandler) GetMyReferrals(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	refs, total, err := h.service.GetMyReferrals(r.Context(), userID, limit, offset)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "My referrals", map[string]interface{}{
		"referrals": refs,
		"total":     total,
	})
}

func (h *ReferralHandler) GetStats(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	stats, err := h.service.GetStats(r.Context(), userID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Referral stats", stats)
}
