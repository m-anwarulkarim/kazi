package admin

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/kazi/delivery-platform/internal/shared/validator"
)

func (h *AdminHandler) RegisterExtendedRoutes(r chi.Router, authMiddleware func(http.Handler) http.Handler) {
	r.Group(func(r chi.Router) {
		r.Use(authMiddleware)
		r.Use(middleware.RequireRole("admin", "super_admin"))
		r.Use(func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				ctx := WithClientIP(req.Context(), middleware.ExtractClientIP(req))
				ctx = WithUserAgent(ctx, req.UserAgent())
				next.ServeHTTP(w, req.WithContext(ctx))
			})
		})

		r.Get("/commission-rules", h.GetCommissionRules)
		r.Get("/commission-rules/targets", h.GetCommissionTargets)
		r.Post("/commission-rules/simulate", h.SimulateCommission)
		r.Post("/commission-rules", h.CreateCommissionRule)
		r.Put("/commission-rules/{id}", h.UpdateCommissionRule)
		r.Delete("/commission-rules/{id}", h.DeleteCommissionRule)

		h.RegisterAdminUserRoutes(r)
		r.Get("/roles", h.GetAdminRoles)
		r.Post("/roles", h.CreateAdminRole)
		r.Put("/roles/{id}", h.UpdateAdminRole)
		r.Delete("/roles/{id}", h.DeleteAdminRole)
		r.Get("/user-roles", h.GetAllUserRoles)
		r.Post("/user-roles", h.AssignRole)
		r.Delete("/user-roles/{userID}/{roleID}", h.RevokeRole)

		r.Get("/approvals", h.GetApprovalRequests)
		r.Post("/approvals", h.CreateApprovalRequest)
		r.Post("/approvals/{id}/vote", h.VoteApproval)

		r.Get("/surge-zones", h.GetSurgeZones)
		r.Post("/surge-zones", h.CreateSurgeZone)
		r.Put("/surge-zones/{id}", h.UpdateSurgeZone)
		r.Delete("/surge-zones/{id}", h.DeleteSurgeZone)

		r.Get("/pricing-configs", h.GetPricingConfigs)
		r.Post("/pricing-configs", h.CreatePricingConfig)
		r.Put("/pricing-configs/{id}", h.UpdatePricingConfig)
		r.Delete("/pricing-configs/{id}", h.DeletePricingConfig)

		r.Get("/refund-claims", h.GetRefundClaims)
		r.Put("/refund-claims/{id}/review", h.ReviewRefund)

		r.Get("/support-tickets", h.GetSupportTickets)
		r.Get("/support-tickets/{id}", h.GetSupportTicketByID)
		r.Put("/support-tickets/{id}", h.UpdateSupportTicket)
		r.Post("/support-tickets/{id}/reply", h.ReplyToTicket)

		r.Get("/campaigns", h.GetCampaigns)
		r.Post("/campaigns", h.CreateCampaign)
		r.Put("/campaigns/{id}", h.UpdateCampaign)
		r.Delete("/campaigns/{id}", h.DeleteCampaign)

		r.Get("/anomaly-alerts", h.GetAnomalyAlerts)
		r.Put("/anomaly-alerts/{id}/acknowledge", h.AcknowledgeAlert)

		h.RegisterFeatureFlagRoutes(r)
		h.RegisterBusinessTypeRoutes(r)
		h.RegisterChangeRequestRoutes(r)

		r.Get("/profitability", h.GetProfitability)
		r.Get("/merchant-applications", h.GetMerchantApplications)
		r.Patch("/merchant-applications/{id}", h.UpdateMerchantApplication)
		r.Put("/merchant-applications/{id}", h.UpdateMerchantApplication)
		r.Get("/merchant-applications/{id}/history", h.GetMerchantApplicationHistory)
		r.Post("/merchant-applications/{id}/review", h.ReviewMerchantApplication)

		// Meta Ads Manager (3-Level Facebook Model)
		r.Get("/ads/overview", h.GetAdsOverview)
		r.Get("/ads/campaigns", h.ListAdCampaigns)
		r.Get("/ads/campaigns/{id}", h.GetAdCampaign)
		r.Post("/ads/campaigns", h.CreateAdCampaign)
		r.Put("/ads/campaigns/{id}", h.UpdateAdCampaign)
		r.Put("/ads/campaigns/{id}/status", h.UpdateAdCampaignStatus)
		r.Delete("/ads/campaigns/{id}", h.DeleteAdCampaign)

		r.Get("/ads/ad-sets", h.ListAdSets)
		r.Get("/ads/ad-sets/{id}", h.GetAdSet)
		r.Post("/ads/ad-sets", h.CreateAdSet)
		r.Put("/ads/ad-sets/{id}", h.UpdateAdSet)
		r.Put("/ads/ad-sets/{id}/status", h.UpdateAdSetStatus)
		r.Delete("/ads/ad-sets/{id}", h.DeleteAdSet)

		r.Get("/ads/creatives", h.ListAds)
		r.Get("/ads/creatives/{id}", h.GetAd)
		r.Post("/ads/creatives", h.CreateAd)
		r.Put("/ads/creatives/{id}", h.UpdateAd)
		r.Put("/ads/creatives/{id}/status", h.UpdateAdStatus)
		r.Delete("/ads/creatives/{id}", h.DeleteAd)
	})
}

// ── Commission Rules ────────────────────────────────────────────────

func (h *AdminHandler) GetCommissionRules(w http.ResponseWriter, r *http.Request) {
	rules, err := h.service.GetCommissionRules(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Commission rules retrieved", rules)
}

func (h *AdminHandler) GetCommissionTargets(w http.ResponseWriter, r *http.Request) {
	targets, err := h.service.GetCommissionTargets(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Commission rule targets retrieved", targets)
}

func (h *AdminHandler) SimulateCommission(w http.ResponseWriter, r *http.Request) {
	var req SimulateCommissionRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	res, err := h.service.SimulateCommission(r.Context(), &req)
	if err != nil {
		if errors.Is(err, ErrValidation) {
			response.Error(w, http.StatusBadRequest, err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Commission simulated", res)
}

func (h *AdminHandler) CreateCommissionRule(w http.ResponseWriter, r *http.Request) {
	var req CreateCommissionRuleRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	userID := middleware.GetUserID(r)
	rule, err := h.service.CreateCommissionRule(r.Context(), &req, userID)
	if err != nil {
		if errors.Is(err, ErrValidation) {
			response.Error(w, http.StatusBadRequest, err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusCreated, "Commission rule created", rule)
}

func (h *AdminHandler) UpdateCommissionRule(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	var req UpdateCommissionRuleRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	rule, err := h.service.UpdateCommissionRule(r.Context(), id, &req)
	if err != nil {
		switch {
		case errors.Is(err, ErrCommissionRuleNotFound):
			response.Error(w, http.StatusNotFound, err.Error())
		case errors.Is(err, ErrValidation):
			response.Error(w, http.StatusBadRequest, err.Error())
		default:
			response.Error(w, http.StatusInternalServerError, err.Error())
		}
		return
	}
	response.Success(w, http.StatusOK, "Commission rule updated", rule)
}

func (h *AdminHandler) DeleteCommissionRule(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.service.DeleteCommissionRule(r.Context(), id); err != nil {
		if errors.Is(err, ErrCommissionRuleNotFound) {
			response.Error(w, http.StatusNotFound, err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Commission rule deleted", map[string]string{"status": "deleted"})
}

// ── RBAC ────────────────────────────────────────────────────────────

func (h *AdminHandler) GetAdminRoles(w http.ResponseWriter, r *http.Request) {
	roles, err := h.service.GetAdminRoles(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Admin roles retrieved", roles)
}

func (h *AdminHandler) CreateAdminRole(w http.ResponseWriter, r *http.Request) {
	var req CreateRoleRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	role, err := h.service.CreateAdminRole(r.Context(), &req)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusCreated, "Admin role created", role)
}

func (h *AdminHandler) UpdateAdminRole(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	var req UpdateRoleRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.service.UpdateAdminRole(r.Context(), id, &req); err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Admin role updated", map[string]string{"status": "updated"})
}

func (h *AdminHandler) DeleteAdminRole(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.service.DeleteAdminRole(r.Context(), id); err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Admin role deleted", map[string]string{"status": "deleted"})
}

func (h *AdminHandler) GetAllUserRoles(w http.ResponseWriter, r *http.Request) {
	urs, err := h.service.GetAllUserRoles(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "User roles retrieved", urs)
}

func (h *AdminHandler) AssignRole(w http.ResponseWriter, r *http.Request) {
	var req AssignRoleRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	userID := middleware.GetUserID(r)
	if err := h.service.AssignRole(r.Context(), &req, userID); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusCreated, "Role assigned", map[string]string{"status": "assigned"})
}

func (h *AdminHandler) RevokeRole(w http.ResponseWriter, r *http.Request) {
	userID, err := uuid.Parse(chi.URLParam(r, "userID"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid userID")
		return
	}
	roleID, err := uuid.Parse(chi.URLParam(r, "roleID"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid roleID")
		return
	}
	if err := h.service.RevokeRole(r.Context(), userID, roleID); err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Role revoked", map[string]string{"status": "revoked"})
}

// ── Approval Workflows ──────────────────────────────────────────────

func (h *AdminHandler) GetApprovalRequests(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	reqs, err := h.service.GetApprovalRequests(r.Context(), status)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Approval requests retrieved", reqs)
}

func (h *AdminHandler) CreateApprovalRequest(w http.ResponseWriter, r *http.Request) {
	var req CreateApprovalRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	userID := middleware.GetUserID(r)
	ar, err := h.service.CreateApprovalRequest(r.Context(), &req, userID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusCreated, "Approval request created", ar)
}

func (h *AdminHandler) VoteApproval(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	var req VoteApprovalRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	voterID := middleware.GetUserID(r)
	if err := h.service.VoteApproval(r.Context(), id, &req, voterID); err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Vote recorded", map[string]string{"status": "voted"})
}

// ── Surge Pricing ───────────────────────────────────────────────────

func (h *AdminHandler) GetSurgeZones(w http.ResponseWriter, r *http.Request) {
	zones, err := h.service.GetSurgeZones(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Surge zones retrieved", zones)
}

func (h *AdminHandler) CreateSurgeZone(w http.ResponseWriter, r *http.Request) {
	var req CreateSurgeZoneRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	userID := middleware.GetUserID(r)
	sz, err := h.service.CreateSurgeZone(r.Context(), &req, userID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusCreated, "Surge zone created", sz)
}

func (h *AdminHandler) UpdateSurgeZone(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	var req UpdateSurgeZoneRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.service.UpdateSurgeZone(r.Context(), id, &req); err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Surge zone updated", map[string]string{"status": "updated"})
}

func (h *AdminHandler) DeleteSurgeZone(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.service.DeleteSurgeZone(r.Context(), id); err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Surge zone deleted", map[string]string{"status": "deleted"})
}

// ── Pricing Config ──────────────────────────────────────────────────

func (h *AdminHandler) GetPricingConfigs(w http.ResponseWriter, r *http.Request) {
	cfgs, err := h.service.GetPricingConfigs(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Pricing configs retrieved", cfgs)
}

func (h *AdminHandler) CreatePricingConfig(w http.ResponseWriter, r *http.Request) {
	var req CreatePricingConfigRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	userID := middleware.GetUserID(r)
	cfg, err := h.service.CreatePricingConfig(r.Context(), &req, userID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusCreated, "Pricing config created", cfg)
}

func (h *AdminHandler) UpdatePricingConfig(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	var req UpdatePricingConfigRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.service.UpdatePricingConfig(r.Context(), id, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Pricing config updated", map[string]string{"status": "updated"})
}

func (h *AdminHandler) DeletePricingConfig(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.service.DeletePricingConfig(r.Context(), id); err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Pricing config deleted", map[string]string{"status": "deleted"})
}

// ── Refund Claims ───────────────────────────────────────────────────

func (h *AdminHandler) GetRefundClaims(w http.ResponseWriter, r *http.Request) {
	limit := 100
	if raw := r.URL.Query().Get("limit"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			limit = parsed
		}
	}
	q := RefundListQuery{
		Status: r.URL.Query().Get("status"),
		Search: r.URL.Query().Get("search"),
		Source: r.URL.Query().Get("source"),
		Limit:  limit,
	}
	res, err := h.service.GetRefundClaims(r.Context(), q)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Refund claims retrieved", res)
}

func (h *AdminHandler) ReviewRefund(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	var req ReviewRefundRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	reviewerID := middleware.GetUserID(r)
	res, err := h.service.ReviewRefund(r.Context(), id, &req, reviewerID)
	if err != nil {
		switch {
		case errors.Is(err, ErrRefundNotFound):
			response.Error(w, http.StatusNotFound, err.Error())
		case errors.Is(err, ErrRefundAlreadyProcessed):
			response.Error(w, http.StatusConflict, err.Error())
		case errors.Is(err, ErrValidation):
			response.Error(w, http.StatusBadRequest, err.Error())
		default:
			response.Error(w, http.StatusInternalServerError, err.Error())
		}
		return
	}
	response.Success(w, http.StatusOK, "Refund reviewed", res)
}

// ── Support Tickets ─────────────────────────────────────────────────

func (h *AdminHandler) GetSupportTickets(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	tickets, err := h.service.GetSupportTickets(r.Context(), status)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Support tickets retrieved", tickets)
}

func (h *AdminHandler) GetSupportTicketByID(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	ticket, err := h.service.GetSupportTicketByID(r.Context(), id)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Support ticket retrieved", ticket)
}

func (h *AdminHandler) UpdateSupportTicket(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	var req UpdateTicketRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.service.UpdateSupportTicket(r.Context(), id, &req); err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Support ticket updated", map[string]string{"status": "updated"})
}

func (h *AdminHandler) ReplyToTicket(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	var req TicketReplyRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	senderID := middleware.GetUserID(r)
	if err := h.service.ReplyToTicket(r.Context(), id, &req, senderID); err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Reply sent", map[string]string{"status": "replied"})
}

// ── Campaigns ───────────────────────────────────────────────────────

func (h *AdminHandler) GetCampaigns(w http.ResponseWriter, r *http.Request) {
	campaigns, err := h.service.GetCampaigns(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Campaigns retrieved", campaigns)
}

func (h *AdminHandler) CreateCampaign(w http.ResponseWriter, r *http.Request) {
	var req CreateCampaignRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	userID := middleware.GetUserID(r)
	c, err := h.service.CreateCampaign(r.Context(), &req, userID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusCreated, "Campaign created", c)
}

func (h *AdminHandler) UpdateCampaign(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	var req UpdateCampaignRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.service.UpdateCampaign(r.Context(), id, &req); err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Campaign updated", map[string]string{"status": "updated"})
}

func (h *AdminHandler) DeleteCampaign(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.service.DeleteCampaign(r.Context(), id); err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Campaign deleted", map[string]string{"status": "deleted"})
}

// ── Anomaly Alerts ──────────────────────────────────────────────────

func (h *AdminHandler) GetAnomalyAlerts(w http.ResponseWriter, r *http.Request) {
	var acked *bool
	if v := r.URL.Query().Get("acknowledged"); v != "" {
		b := v == "true"
		acked = &b
	}
	alerts, err := h.service.GetAnomalyAlerts(r.Context(), acked)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Anomaly alerts retrieved", alerts)
}

func (h *AdminHandler) AcknowledgeAlert(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	userID := middleware.GetUserID(r)
	if err := h.service.AcknowledgeAlert(r.Context(), id, userID); err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Alert acknowledged", map[string]string{"status": "acknowledged"})
}

// ── Profitability ───────────────────────────────────────────────────

func (h *AdminHandler) GetProfitability(w http.ResponseWriter, r *http.Request) {
	days := 30
	if d := r.URL.Query().Get("days"); d != "" {
		if v, err := strconv.Atoi(d); err == nil && v > 0 {
			if v > 3650 {
				v = 3650
			}
			days = v
		}
	}
	summary, err := h.service.GetProfitabilitySummary(r.Context(), days)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Profitability summary", summary)
}

// ── Merchant Applications ───────────────────────────────────────────

func (h *AdminHandler) GetMerchantApplications(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	search := r.URL.Query().Get("search")
	apps, err := h.service.GetMerchantApplications(r.Context(), status, search)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Merchant applications retrieved", apps)
}

func (h *AdminHandler) UpdateMerchantApplication(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid application ID", map[string]interface{}{"code": "invalid_id"})
		return
	}
	adminID := middleware.GetUserID(r)
	if adminID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Authentication required", map[string]interface{}{"code": "unauthorized"})
		return
	}
	var req AdminUpdateMerchantAppRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error(), map[string]interface{}{"code": "validation_error"})
		return
	}
	updated, err := h.service.UpdateMerchantApplication(r.Context(), id, adminID, &req)
	if err != nil {
		adminFail(w, "UpdateMerchantApplication", err, http.StatusBadRequest)
		return
	}
	response.Success(w, http.StatusOK, "Merchant application updated", updated)
}

func (h *AdminHandler) GetMerchantApplicationHistory(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid application ID", map[string]interface{}{"code": "invalid_id"})
		return
	}
	logs, err := h.service.GetMerchantApplicationHistory(r.Context(), id)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Merchant application history retrieved", logs)
}

func (h *AdminHandler) ReviewMerchantApplication(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid application ID", map[string]interface{}{"code": "invalid_id"})
		return
	}
	var req ReviewMerchantApplicationRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error(), map[string]interface{}{"code": "validation_error"})
		return
	}
	reviewerID := middleware.GetUserID(r)
	if reviewerID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Authentication required", map[string]interface{}{"code": "unauthorized"})
		return
	}
	if err := h.service.ReviewMerchantApplication(r.Context(), id, reviewerID, &req); err != nil {
		adminFail(w, "ReviewMerchantApplication", err, http.StatusBadRequest)
		return
	}
	response.Success(w, http.StatusOK, "Merchant application reviewed", map[string]string{"status": req.Action})
}
