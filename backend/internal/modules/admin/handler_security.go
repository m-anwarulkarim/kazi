package admin

import (
	"context"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/kazi/delivery-platform/internal/shared/validator"
	"net/http"
	"strconv"
	"strings"
)

func (h *AdminHandler) GetBlockedIPs(w http.ResponseWriter, r *http.Request) {
	list, err := h.service.GetBlockedIPList(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to fetch blocked IPs", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Blocked IPs retrieved", list)
}

func (h *AdminHandler) GetSecurityStats(w http.ResponseWriter, r *http.Request) {
	stats, err := dashboardCache.get(r.Context(), "security-stats", securityStatsCacheTTL, func(ctx context.Context) (any, error) {
		return h.service.GetSecurityStats(ctx)
	})
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to fetch security stats", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Security stats retrieved", stats)
}

func (h *AdminHandler) CheckIPStatus(w http.ResponseWriter, r *http.Request) {
	ip := r.URL.Query().Get("ip")
	if ip == "" {
		response.Error(w, http.StatusBadRequest, "Missing IP query parameter")
		return
	}
	res, err := h.service.CheckIPStatus(r.Context(), ip)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to check IP", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "IP status checked", res)
}

func (h *AdminHandler) GetSuspiciousIPs(w http.ResponseWriter, r *http.Request) {
	limit := 6
	if l, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil && l > 0 {
		limit = l
	}
	candidates, err := h.service.GetSuspiciousIPCandidates(r.Context(), limit)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to fetch suspicious IPs", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Suspicious IPs retrieved", candidates)
}

func (h *AdminHandler) AddBlockedIP(w http.ResponseWriter, r *http.Request) {
	var req BlockIPInput
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	adminID := middleware.GetUserID(r)
	if adminID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	// An admin must never be able to lock themselves out by blocking their own address.
	if own := middleware.ExtractClientIP(r); own != "" && own == strings.TrimSpace(req.IPAddress) {
		response.Error(w, http.StatusConflict, "You cannot block your own IP address")
		return
	}
	if err := h.service.AddBlockedIP(r.Context(), &req, adminID); err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to block IP", err.Error())
		return
	}
	response.Success(w, http.StatusCreated, "IP successfully blocked and blacklisted", nil)
}

func (h *AdminHandler) RemoveBlockedIP(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid ID")
		return
	}
	if err := h.service.RemoveBlockedIP(r.Context(), id); err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to unblock IP", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "IP unblocked successfully", nil)
}

func (h *AdminHandler) RemoveBlockedIPByAddress(w http.ResponseWriter, r *http.Request) {
	ip := strings.TrimSpace(r.URL.Query().Get("ip"))
	if ip == "" {
		response.Error(w, http.StatusBadRequest, "IP query parameter is required")
		return
	}
	if err := h.service.RemoveBlockedIPByAddress(r.Context(), ip); err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to unblock IP", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "IP unblocked successfully", nil)
}
