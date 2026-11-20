package admin

import (
	"github.com/go-chi/chi/v5"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/kazi/delivery-platform/internal/shared/validator"
	"net/http"
	"strconv"
)

func (h *AdminHandler) GetBotMetrics(w http.ResponseWriter, r *http.Request) {
	rangeFilter := r.URL.Query().Get("range")
	if rangeFilter == "" {
		rangeFilter = "7days"
	}
	metrics, err := h.service.GetBotMetrics(r.Context(), rangeFilter)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to fetch bot metrics", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Bot metrics loaded", metrics)
}

func (h *AdminHandler) GetBotLogs(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit < 1 || limit > 100 {
		limit = 30
	}
	botType := r.URL.Query().Get("bot_type")
	rangeFilter := r.URL.Query().Get("range")
	search := r.URL.Query().Get("search")
	logs, err := h.service.GetBotLogs(r.Context(), limit, botType, rangeFilter, search)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to fetch bot logs", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Bot logs loaded", logs)
}

func (h *AdminHandler) GetBotPolicies(w http.ResponseWriter, r *http.Request) {
	policies, err := h.service.GetBotPolicies(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to fetch bot policies", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Bot policies loaded", policies)
}

func (h *AdminHandler) UpdateBotPolicy(w http.ResponseWriter, r *http.Request) {
	key := chi.URLParam(r, "key")
	if key == "" {
		response.Error(w, http.StatusBadRequest, "Invalid bot key")
		return
	}
	var req UpdatePolicyInput
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid payload", err.Error())
		return
	}
	if err := h.service.UpdateBotPolicy(r.Context(), key, req.IsAllowed); err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to update bot policy", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Bot policy updated", nil)
}

func (h *AdminHandler) ClearBotLogs(w http.ResponseWriter, r *http.Request) {
	if err := h.service.ClearBotLogs(r.Context()); err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to clear bot logs", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Bot logs cleared", nil)
}
