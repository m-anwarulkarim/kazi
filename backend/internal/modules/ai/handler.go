package ai

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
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

	r.Group(func(r chi.Router) {
		r.Use(authMw)
		r.Post("/chat", h.Chat)
		r.Get("/chat/{conversationId}/history", h.GetChatHistory)
	})
}

func (h *AIHandler) Chat(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "login required")
		return
	}

	var req ChatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Message == "" {
		response.Error(w, http.StatusBadRequest, "message is required")
		return
	}

	resp, err := h.service.HandleChat(r.Context(), userID, req)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "chat error")
		return
	}

	response.Success(w, http.StatusOK, "chat response", resp)
}

func (h *AIHandler) GetChatHistory(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "login required")
		return
	}

	convIDStr := chi.URLParam(r, "conversationId")
	convID, err := uuid.Parse(convIDStr)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid conversation id")
		return
	}

	messages, err := h.service.GetConversationHistory(r.Context(), userID, convID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "history error")
		return
	}

	response.Success(w, http.StatusOK, "conversation history", messages)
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
