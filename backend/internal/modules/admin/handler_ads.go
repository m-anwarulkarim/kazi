package admin

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/kazi/delivery-platform/internal/shared/validator"
)

func validateSafeAdURL(field string, raw *string) error {
	if raw == nil {
		return nil
	}
	v := strings.TrimSpace(*raw)
	if v == "" {
		return nil
	}
	lower := strings.ToLower(v)
	if strings.HasPrefix(lower, "javascript:") || strings.HasPrefix(lower, "data:") || strings.HasPrefix(lower, "vbscript:") {
		return fmt.Errorf("%s contains an unsafe URL scheme", field)
	}
	if !strings.HasPrefix(v, "/") && !strings.HasPrefix(lower, "http://") && !strings.HasPrefix(lower, "https://") {
		return fmt.Errorf("%s must be a relative path (/...) or http(s) URL", field)
	}
	return nil
}

func validateAdDateRange(startsAt, endsAt *time.Time) error {
	if startsAt != nil && endsAt != nil && !endsAt.After(*startsAt) {
		return fmt.Errorf("ends_at must be after starts_at")
	}
	return nil
}

// ── Overview ────────────────────────────────────────────────────────

func (h *AdminHandler) GetAdsOverview(w http.ResponseWriter, r *http.Request) {
	var merchantID *uuid.UUID
	if midStr := r.URL.Query().Get("merchant_id"); midStr != "" {
		if id, err := uuid.Parse(midStr); err == nil {
			merchantID = &id
		}
	}
	s, err := h.service.GetAdsSummary(r.Context(), merchantID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to fetch ads summary: "+err.Error())
		return
	}
	response.JSON(w, http.StatusOK, s)
}

// ── Level 1: Campaigns ──────────────────────────────────────────────

func (h *AdminHandler) ListAdCampaigns(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	limit, _ := strconv.Atoi(q.Get("limit"))
	status := q.Get("status")
	search := q.Get("search")

	var merchantID *uuid.UUID
	if midStr := q.Get("merchant_id"); midStr != "" {
		if id, err := uuid.Parse(midStr); err == nil {
			merchantID = &id
		}
	}

	items, total, err := h.service.ListAdCampaigns(r.Context(), merchantID, status, search, page, limit)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to list campaigns: "+err.Error())
		return
	}

	response.JSON(w, http.StatusOK, map[string]interface{}{
		"campaigns": items,
		"total":     total,
		"page":      page,
		"limit":     limit,
	})
}

func (h *AdminHandler) GetAdCampaign(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid campaign ID")
		return
	}
	camp, err := h.service.GetAdCampaignByID(r.Context(), id)
	if err != nil {
		response.Error(w, http.StatusNotFound, "Campaign not found")
		return
	}
	response.JSON(w, http.StatusOK, camp)
}

func (h *AdminHandler) CreateAdCampaign(w http.ResponseWriter, r *http.Request) {
	var req CreateAdCampaignRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := validateAdDateRange(req.StartsAt, req.EndsAt); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	item, err := h.service.CreateAdCampaign(r.Context(), &req)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to create campaign: "+err.Error())
		return
	}
	response.JSON(w, http.StatusCreated, item)
}

func (h *AdminHandler) UpdateAdCampaign(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid campaign ID")
		return
	}
	var req UpdateAdCampaignRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if err := validateAdDateRange(req.StartsAt, req.EndsAt); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.service.UpdateAdCampaign(r.Context(), id, &req); err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to update campaign: "+err.Error())
		return
	}

	updated, _ := h.service.GetAdCampaignByID(r.Context(), id)
	response.JSON(w, http.StatusOK, updated)
}

func (h *AdminHandler) UpdateAdCampaignStatus(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid campaign ID")
		return
	}
	var body struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	status := strings.ToLower(strings.TrimSpace(body.Status))
	if status == "" {
		status = "paused"
	}

	if err := h.service.UpdateAdCampaign(r.Context(), id, &UpdateAdCampaignRequest{Status: &status}); err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to update status: "+err.Error())
		return
	}
	response.JSON(w, http.StatusOK, map[string]interface{}{"id": id, "status": status})
}

func (h *AdminHandler) ReviewAdCampaign(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid campaign ID")
		return
	}
	reviewerID := middleware.GetUserID(r)
	var body struct {
		Action string `json:"action"`
		Reason string `json:"reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	action := strings.ToLower(strings.TrimSpace(body.Action))
	if action != "approve" && action != "reject" {
		response.Error(w, http.StatusBadRequest, "action must be 'approve' or 'reject'")
		return
	}
	reason := strings.TrimSpace(body.Reason)
	if action == "reject" && len([]rune(reason)) < 3 {
		response.Error(w, http.StatusBadRequest, "rejection reason (at least 3 characters) is required")
		return
	}
	item, err := h.service.ReviewAdCampaign(r.Context(), id, reviewerID, action, reason)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "not found") {
			response.Error(w, http.StatusNotFound, err.Error())
			return
		}
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Ad campaign reviewed", item)
}

func (h *AdminHandler) DeleteAdCampaign(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid campaign ID")
		return
	}
	if err := h.service.DeleteAdCampaign(r.Context(), id); err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to delete campaign: "+err.Error())
		return
	}
	response.JSON(w, http.StatusOK, map[string]interface{}{"deleted": true})
}

// ── Level 2: Ad Sets ────────────────────────────────────────────────

func (h *AdminHandler) ListAdSets(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	limit, _ := strconv.Atoi(q.Get("limit"))
	status := q.Get("status")
	search := q.Get("search")

	var campaignID *uuid.UUID
	if cidStr := q.Get("campaign_id"); cidStr != "" {
		if id, err := uuid.Parse(cidStr); err == nil {
			campaignID = &id
		}
	}
	var merchantID *uuid.UUID
	if midStr := q.Get("merchant_id"); midStr != "" {
		if id, err := uuid.Parse(midStr); err == nil {
			merchantID = &id
		}
	}

	items, total, err := h.service.ListAdSets(r.Context(), campaignID, merchantID, status, search, page, limit)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to list ad sets: "+err.Error())
		return
	}

	response.JSON(w, http.StatusOK, map[string]interface{}{
		"ad_sets": items,
		"total":   total,
		"page":    page,
		"limit":   limit,
	})
}

func (h *AdminHandler) GetAdSet(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid ad set ID")
		return
	}
	set, err := h.service.GetAdSetByID(r.Context(), id)
	if err != nil {
		response.Error(w, http.StatusNotFound, "Ad set not found")
		return
	}
	response.JSON(w, http.StatusOK, set)
}

func (h *AdminHandler) CreateAdSet(w http.ResponseWriter, r *http.Request) {
	var req CreateAdSetRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := validateAdDateRange(req.StartsAt, req.EndsAt); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	item, err := h.service.CreateAdSet(r.Context(), &req)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to create ad set: "+err.Error())
		return
	}
	response.JSON(w, http.StatusCreated, item)
}

func (h *AdminHandler) UpdateAdSet(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid ad set ID")
		return
	}
	var req UpdateAdSetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if err := validateAdDateRange(req.StartsAt, req.EndsAt); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.service.UpdateAdSet(r.Context(), id, &req); err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to update ad set: "+err.Error())
		return
	}

	updated, _ := h.service.GetAdSetByID(r.Context(), id)
	response.JSON(w, http.StatusOK, updated)
}

func (h *AdminHandler) UpdateAdSetStatus(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid ad set ID")
		return
	}
	var body struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	status := strings.ToLower(strings.TrimSpace(body.Status))
	if status == "" {
		status = "paused"
	}

	if err := h.service.UpdateAdSet(r.Context(), id, &UpdateAdSetRequest{Status: &status}); err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to update status: "+err.Error())
		return
	}
	response.JSON(w, http.StatusOK, map[string]interface{}{"id": id, "status": status})
}

func (h *AdminHandler) DeleteAdSet(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid ad set ID")
		return
	}
	if err := h.service.DeleteAdSet(r.Context(), id); err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to delete ad set: "+err.Error())
		return
	}
	response.JSON(w, http.StatusOK, map[string]interface{}{"deleted": true})
}

// ── Level 3: Ads / Creatives ────────────────────────────────────────

func (h *AdminHandler) ListAds(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	limit, _ := strconv.Atoi(q.Get("limit"))
	status := q.Get("status")
	search := q.Get("search")

	var campaignID *uuid.UUID
	if cidStr := q.Get("campaign_id"); cidStr != "" {
		if id, err := uuid.Parse(cidStr); err == nil {
			campaignID = &id
		}
	}
	var adSetID *uuid.UUID
	if asidStr := q.Get("ad_set_id"); asidStr != "" {
		if id, err := uuid.Parse(asidStr); err == nil {
			adSetID = &id
		}
	}
	var merchantID *uuid.UUID
	if midStr := q.Get("merchant_id"); midStr != "" {
		if id, err := uuid.Parse(midStr); err == nil {
			merchantID = &id
		}
	}

	items, total, err := h.service.ListAds(r.Context(), campaignID, adSetID, merchantID, status, search, page, limit)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to list ads: "+err.Error())
		return
	}

	response.JSON(w, http.StatusOK, map[string]interface{}{
		"ads":   items,
		"total": total,
		"page":  page,
		"limit": limit,
	})
}

func (h *AdminHandler) GetAd(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid ad ID")
		return
	}
	ad, err := h.service.GetAdByID(r.Context(), id)
	if err != nil {
		response.Error(w, http.StatusNotFound, "Ad not found")
		return
	}
	response.JSON(w, http.StatusOK, ad)
}

func (h *AdminHandler) CreateAd(w http.ResponseWriter, r *http.Request) {
	var req CreateAdRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := validateSafeAdURL("media_url", req.MediaURL); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := validateSafeAdURL("cta_link", req.CTALink); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	item, err := h.service.CreateAd(r.Context(), &req)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to create ad: "+err.Error())
		return
	}
	response.JSON(w, http.StatusCreated, item)
}

func (h *AdminHandler) UpdateAd(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid ad ID")
		return
	}
	var req UpdateAdRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if err := validateSafeAdURL("media_url", req.MediaURL); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := validateSafeAdURL("cta_link", req.CTALink); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.service.UpdateAd(r.Context(), id, &req); err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to update ad: "+err.Error())
		return
	}

	updated, _ := h.service.GetAdByID(r.Context(), id)
	response.JSON(w, http.StatusOK, updated)
}

func (h *AdminHandler) UpdateAdStatus(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid ad ID")
		return
	}
	var body struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	status := strings.ToLower(strings.TrimSpace(body.Status))
	if status == "" {
		status = "paused"
	}

	if err := h.service.UpdateAd(r.Context(), id, &UpdateAdRequest{Status: &status}); err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to update status: "+err.Error())
		return
	}
	response.JSON(w, http.StatusOK, map[string]interface{}{"id": id, "status": status})
}

func (h *AdminHandler) DeleteAd(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid ad ID")
		return
	}
	if err := h.service.DeleteAd(r.Context(), id); err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to delete ad: "+err.Error())
		return
	}
	response.JSON(w, http.StatusOK, map[string]interface{}{"deleted": true})
}
