package ai

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

type AIHandler struct {
	service *AIService
}

func NewAIHandler(service *AIService) *AIHandler {
	return &AIHandler{service: service}
}

func (h *AIHandler) RegisterRoutes(r chi.Router, authMw func(http.Handler) http.Handler) {
	r.Get("/trending", h.GetTrending)
	r.Get("/suggestions", h.GetSuggestions)
	r.Get("/recommendations", h.GetRecommendations)
}

func (h *AIHandler) GetRecommendations(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)

	lat, _ := strconv.ParseFloat(r.URL.Query().Get("lat"), 64)
	if lat == 0 {
		lat = 23.7461
	}
	lng, _ := strconv.ParseFloat(r.URL.Query().Get("lng"), 64)
	if lng == 0 {
		lng = 90.3742
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

	items, err := h.service.GetPersonalizedRecommendations(r.Context(), userID, lat, lng, limit)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "recommendation error")
		return
	}

	response.Success(w, http.StatusOK, "recommendations", items)
}

func (h *AIHandler) GetSuggestions(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	if query == "" {
		response.Error(w, http.StatusBadRequest, "query required")
		return
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

	suggestions, err := h.service.GetSmartSuggestions(r.Context(), query, limit)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "suggestions error")
		return
	}

	response.Success(w, http.StatusOK, "suggestions", suggestions)
}

func (h *AIHandler) GetTrending(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	items, err := h.service.GetTrendingItems(r.Context(), limit)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "trending error")
		return
	}

	response.Success(w, http.StatusOK, "trending items", items)
}
