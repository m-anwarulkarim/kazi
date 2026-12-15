package admin

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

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

		r.With(h.requirePerm("merchants.view")).Get("/commission-rules", h.GetCommissionRules)
		r.With(h.requirePerm("merchants.view")).Get("/commission-rules/targets", h.GetCommissionTargets)
		r.With(h.requirePerm("merchants.view")).Post("/commission-rules/simulate", h.SimulateCommission)
		r.With(h.requirePerm("merchants.view")).Get("/commission-requests", h.GetCommissionRequests)
		r.With(h.requirePerm("merchants.approve")).Post("/commission-requests/{id}/review", h.ReviewCommissionRequest)
		r.With(h.requirePerm("merchants.create")).Post("/commission-rules", h.CreateCommissionRule)
		r.With(h.requirePerm("merchants.edit")).Put("/commission-rules/{id}", h.UpdateCommissionRule)
		r.With(h.requirePerm("merchants.delete")).Delete("/commission-rules/{id}", h.DeleteCommissionRule)

		h.RegisterAdminUserRoutes(r)
		r.With(h.requirePerm("admin.roles.view")).Get("/roles", h.GetAdminRoles)
		r.With(h.requirePerm("admin.roles.view")).Get("/roles/{id}", h.GetAdminRoleByID)
		r.With(h.requirePerm("admin.roles.create")).Post("/roles", h.CreateAdminRole)
		r.With(h.requirePerm("admin.roles.edit")).Put("/roles/{id}", h.UpdateAdminRole)
		r.With(h.requirePerm("admin.roles.delete")).Delete("/roles/{id}", h.DeleteAdminRole)
		r.With(h.requirePerm("admin.roles.view")).Get("/user-roles", h.GetAllUserRoles)
		r.With(h.requirePerm("admin.roles.edit")).Post("/user-roles", h.AssignRole)
		r.With(h.requirePerm("admin.roles.edit")).Delete("/user-roles/{userID}/{roleID}", h.RevokeRole)

		r.With(h.requirePerm("approvals.view")).Get("/approvals", h.GetApprovalRequests)
		r.With(h.requirePerm("approvals.create")).Post("/approvals", h.CreateApprovalRequest)
		r.With(h.requirePerm("approvals.approve")).Post("/approvals/{id}/vote", h.VoteApproval)
		r.With(h.requirePerm("approvals.create")).Post("/approvals/{id}/cancel", h.CancelApproval)

		r.With(h.requirePerm("analytics.view")).Get("/surge-zones", h.GetSurgeZones)
		r.With(h.requirePerm("analytics.create")).Post("/surge-zones", h.CreateSurgeZone)
		r.With(h.requirePerm("analytics.edit")).Put("/surge-zones/{id}", h.UpdateSurgeZone)
		r.With(h.requirePerm("analytics.delete")).Delete("/surge-zones/{id}", h.DeleteSurgeZone)

		r.With(h.requirePerm("analytics.view")).Get("/pricing-configs", h.GetPricingConfigs)
		r.With(h.requirePerm("analytics.create")).Post("/pricing-configs", h.CreatePricingConfig)
		r.With(h.requirePerm("analytics.edit")).Put("/pricing-configs/{id}", h.UpdatePricingConfig)
		r.With(h.requirePerm("analytics.delete")).Delete("/pricing-configs/{id}", h.DeletePricingConfig)

		r.With(h.requirePerm("refunds.view")).Get("/refund-claims", h.GetRefundClaims)
		r.With(h.requirePerm("refunds.approve")).Put("/refund-claims/{id}/review", h.ReviewRefund)

		r.With(h.requirePerm("support.view")).Get("/support-tickets", h.GetSupportTickets)
		r.With(h.requirePerm("support.view")).Get("/support-tickets/{id}", h.GetSupportTicketByID)
		r.With(h.requirePerm("support.edit")).Put("/support-tickets/{id}", h.UpdateSupportTicket)
		r.With(h.requirePerm("support.edit")).Post("/support-tickets/{id}/reply", h.ReplyToTicket)

		r.With(h.requirePerm("promotions.view")).Get("/campaigns", h.GetCampaigns)
		r.With(h.requirePerm("promotions.create")).Post("/campaigns", h.CreateCampaign)
		r.With(h.requirePerm("promotions.edit")).Put("/campaigns/{id}", h.UpdateCampaign)
		r.With(h.requirePerm("promotions.delete")).Delete("/campaigns/{id}", h.DeleteCampaign)

		r.With(h.requirePerm("analytics.view")).Get("/anomaly-alerts", h.GetAnomalyAlerts)
		r.With(h.requirePerm("analytics.edit")).Put("/anomaly-alerts/{id}/acknowledge", h.AcknowledgeAlert)

		r.With(h.requirePerm("dashboard.view")).Get("/visitors/live-count", h.GetVisitorLiveCount)

		h.RegisterFeatureFlagRoutes(r)
		h.RegisterBusinessTypeRoutes(r)
		h.RegisterChangeRequestRoutes(r)

		r.With(h.requirePerm("analytics.view")).Get("/profitability", h.GetProfitability)
		r.With(h.requirePerm("merchants.view")).Get("/merchant-applications", h.GetMerchantApplications)
		r.With(h.requirePerm("merchants.view")).Get("/merchant-applications/{id}", h.GetMerchantApplicationByID)
		r.With(h.requirePerm("merchants.edit")).Patch("/merchant-applications/{id}", h.UpdateMerchantApplication)
		r.With(h.requirePerm("merchants.edit")).Put("/merchant-applications/{id}", h.UpdateMerchantApplication)
		r.With(h.requirePerm("merchants.view")).Get("/merchant-applications/{id}/history", h.GetMerchantApplicationHistory)
		r.With(h.requirePerm("merchants.approve")).Post("/merchant-applications/{id}/review", h.ReviewMerchantApplication)

		// Meta Ads Manager (3-Level Facebook Model)
		r.With(h.requirePerm("promotions.view")).Get("/ads/overview", h.GetAdsOverview)
		r.With(h.requirePerm("promotions.view")).Get("/ads/campaigns", h.ListAdCampaigns)
		r.With(h.requirePerm("promotions.view")).Get("/ads/campaigns/{id}", h.GetAdCampaign)
		r.With(h.requirePerm("promotions.create")).Post("/ads/campaigns", h.CreateAdCampaign)
		r.With(h.requirePerm("promotions.edit")).Put("/ads/campaigns/{id}", h.UpdateAdCampaign)
		r.With(h.requirePerm("promotions.edit")).Put("/ads/campaigns/{id}/status", h.UpdateAdCampaignStatus)
		r.With(h.requirePerm("promotions.approve")).Post("/ads/campaigns/{id}/review", h.ReviewAdCampaign)
		r.With(h.requirePerm("promotions.delete")).Delete("/ads/campaigns/{id}", h.DeleteAdCampaign)

		r.With(h.requirePerm("promotions.view")).Get("/ads/ad-sets", h.ListAdSets)
		r.With(h.requirePerm("promotions.view")).Get("/ads/ad-sets/{id}", h.GetAdSet)
		r.With(h.requirePerm("promotions.create")).Post("/ads/ad-sets", h.CreateAdSet)
		r.With(h.requirePerm("promotions.edit")).Put("/ads/ad-sets/{id}", h.UpdateAdSet)
		r.With(h.requirePerm("promotions.edit")).Put("/ads/ad-sets/{id}/status", h.UpdateAdSetStatus)
		r.With(h.requirePerm("promotions.delete")).Delete("/ads/ad-sets/{id}", h.DeleteAdSet)

		r.With(h.requirePerm("promotions.view")).Get("/ads/creatives", h.ListAds)
		r.With(h.requirePerm("promotions.view")).Get("/ads/creatives/{id}", h.GetAd)
		r.With(h.requirePerm("promotions.create")).Post("/ads/creatives", h.CreateAd)
		r.With(h.requirePerm("promotions.edit")).Put("/ads/creatives/{id}", h.UpdateAd)
		r.With(h.requirePerm("promotions.edit")).Put("/ads/creatives/{id}/status", h.UpdateAdStatus)
		r.With(h.requirePerm("promotions.delete")).Delete("/ads/creatives/{id}", h.DeleteAd)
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

func (h *AdminHandler) GetAdminRoleByID(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	role, err := h.service.GetAdminRoleByID(r.Context(), id)
	if err != nil {
		response.Error(w, http.StatusNotFound, "admin role not found")
		return
	}
	response.Success(w, http.StatusOK, "Admin role retrieved", role)
}

func (h *AdminHandler) CreateAdminRole(w http.ResponseWriter, r *http.Request) {
	var req CreateRoleRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	actor := middleware.GetAdminAccess(r)
	if err := h.validateAdminPrivilegeEscalation(r.Context(), actor, "admin", nil, req.Permissions); err != nil {
		response.Error(w, http.StatusForbidden, err.Error())
		return
	}
	role, err := h.service.CreateAdminRole(r.Context(), &req)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	_ = writeAudit(h.db(), middleware.GetUserID(r), "admin.role.create", "admin_role", &role.ID, map[string]any{
		"name": role.Name, "permissions": req.Permissions,
	})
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
	actor := middleware.GetAdminAccess(r)
	if err := h.validateAdminPrivilegeEscalation(r.Context(), actor, "admin", nil, req.Permissions); err != nil {
		response.Error(w, http.StatusForbidden, err.Error())
		return
	}
	if err := h.service.UpdateAdminRole(r.Context(), id, &req); err != nil {
		if errors.Is(err, ErrSystemRoleImmutable) {
			response.Error(w, http.StatusForbidden, err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	_ = writeAudit(h.db(), middleware.GetUserID(r), "admin.role.update", "admin_role", &id, map[string]any{
		"display_name": req.DisplayName, "permissions": req.Permissions,
	})
	response.Success(w, http.StatusOK, "Admin role updated", map[string]string{"status": "updated"})
}

func (h *AdminHandler) DeleteAdminRole(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.service.DeleteAdminRole(r.Context(), id); err != nil {
		if errors.Is(err, ErrSystemRoleImmutable) {
			response.Error(w, http.StatusForbidden, err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	_ = writeAudit(h.db(), middleware.GetUserID(r), "admin.role.delete", "admin_role", &id, nil)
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
	actor := middleware.GetAdminAccess(r)
	if rid, err := uuid.Parse(req.RoleID); err == nil {
		if err := h.validateAdminPrivilegeEscalation(r.Context(), actor, "admin", []uuid.UUID{rid}, nil); err != nil {
			response.Error(w, http.StatusForbidden, err.Error())
			return
		}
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
	var countryID *uuid.UUID
	if gc := middleware.GetGeoContext(r); gc != nil && !gc.IsGlobal && gc.CountryID != uuid.Nil {
		cid := gc.CountryID
		countryID = &cid
	}
	reqs, err := h.service.GetApprovalRequests(r.Context(), status, countryID)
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
	var countryID *uuid.UUID
	currencyCode := middleware.GetCurrencyCodeFromContext(r.Context())
	if gc := middleware.GetGeoContext(r); gc != nil && !gc.IsGlobal && gc.CountryID != uuid.Nil {
		cid := gc.CountryID
		countryID = &cid
	}
	ar, err := h.service.CreateApprovalRequest(r.Context(), &req, userID, countryID, currencyCode)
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
	updated, err := h.service.VoteApproval(r.Context(), id, &req, voterID)
	if err != nil {
		switch {
		case errors.Is(err, ErrApprovalNotFound):
			response.Error(w, http.StatusNotFound, err.Error())
		case errors.Is(err, ErrSelfApprovalForbidden):
			response.Error(w, http.StatusForbidden, err.Error())
		case errors.Is(err, ErrDuplicateApprovalVote), errors.Is(err, ErrApprovalNotPending):
			response.Error(w, http.StatusConflict, err.Error())
		default:
			response.Error(w, http.StatusInternalServerError, err.Error())
		}
		return
	}
	response.Success(w, http.StatusOK, "Vote recorded", updated)
}

func (h *AdminHandler) CancelApproval(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	actorID := middleware.GetUserID(r)
	isSuperAdmin := middleware.GetUserRole(r) == "super_admin"
	updated, err := h.service.CancelApprovalRequest(r.Context(), id, actorID, isSuperAdmin)
	if err != nil {
		switch {
		case errors.Is(err, ErrApprovalNotFound):
			response.Error(w, http.StatusNotFound, err.Error())
		case errors.Is(err, ErrApprovalCancelForbidden):
			response.Error(w, http.StatusForbidden, err.Error())
		case errors.Is(err, ErrApprovalNotPending):
			response.Error(w, http.StatusConflict, err.Error())
		default:
			response.Error(w, http.StatusInternalServerError, err.Error())
		}
		return
	}
	response.Success(w, http.StatusOK, "Approval request withdrawn", updated)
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
	qs := r.URL.Query()
	q := AnomalyAlertQuery{AlertType: strings.TrimSpace(qs.Get("alert_type"))}
	if v := qs.Get("acknowledged"); v != "" {
		b := v == "true"
		q.Acknowledged = &b
	} else if strings.EqualFold(qs.Get("status"), "open") {
		open := false
		q.Acknowledged = &open
	}
	if n, err := strconv.Atoi(qs.Get("limit")); err == nil && n > 0 {
		q.Limit = n
	}
	alerts, err := h.service.GetAnomalyAlerts(r.Context(), q)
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

func (h *AdminHandler) GetMerchantApplicationByID(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid application ID", map[string]interface{}{"code": "invalid_id"})
		return
	}
	app, err := h.service.GetMerchantApplicationByID(r.Context(), id)
	if err != nil {
		adminFail(w, "GetMerchantApplicationByID", err, http.StatusNotFound)
		return
	}
	response.Success(w, http.StatusOK, "Merchant application retrieved", app)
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
