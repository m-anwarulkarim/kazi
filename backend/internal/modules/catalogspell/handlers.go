package catalogspell

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) RegisterRoutes(r chi.Router, authMw func(http.Handler) http.Handler) {
	r.Route("/catalog/spelling", func(sub chi.Router) {
		sub.Use(authMw)
		sub.Get("/local-match", h.LocalMatch)
		sub.Post("/ai-verify", h.AIVerify)
	})
}

func (h *Handler) LocalMatch(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	vertical := strings.TrimSpace(r.URL.Query().Get("vertical"))
	res := h.svc.LocalMatch(r.Context(), q, vertical)
	response.Success(w, http.StatusOK, "", res)
}

func (h *Handler) AIVerify(w http.ResponseWriter, r *http.Request) {
	var req AIVerifyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		response.Error(w, http.StatusBadRequest, "Product name is required")
		return
	}
	res, err := h.svc.AIVerify(r.Context(), req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "", res)
}
