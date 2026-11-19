package blog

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

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

// RegisterPublicRoutes mounts unauthenticated read-only endpoints (mount on the /api/v1 root).
func (h *Handler) RegisterPublicRoutes(r chi.Router) {
	r.Get("/blog/posts", h.ListPublished)
	r.Get("/blog/posts/{slug}", h.GetPublishedBySlug)
}

// RegisterAdminRoutes mounts admin-only CRUD (mount inside the /admin route group).
func (h *Handler) RegisterAdminRoutes(r chi.Router, authMw func(http.Handler) http.Handler) {
	r.Group(func(p chi.Router) {
		p.Use(authMw)
		p.Use(middleware.RequireRole("admin", "super_admin"))
		p.Post("/blog/posts", h.Create)
		p.Get("/blog/posts", h.ListAll)
		p.Get("/blog/posts/{id}", h.GetByID)
		p.Put("/blog/posts/{id}", h.Update)
		p.Delete("/blog/posts/{id}", h.Delete)
	})
}

func (h *Handler) ListPublished(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	res, err := h.service.ListPublished(r.Context(), page)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load posts")
		return
	}
	response.Success(w, http.StatusOK, "Blog posts", res)
}

func (h *Handler) GetPublishedBySlug(w http.ResponseWriter, r *http.Request) {
	p, err := h.service.GetPublishedBySlug(r.Context(), chi.URLParam(r, "slug"))
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			response.Error(w, http.StatusNotFound, "Post not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Failed to load post")
		return
	}
	response.Success(w, http.StatusOK, "Blog post", p)
}

func (h *Handler) ListAll(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	res, err := h.service.ListAll(r.Context(), page, limit)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load posts")
		return
	}
	response.Success(w, http.StatusOK, "All blog posts", res)
}

func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid post ID")
		return
	}
	p, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			response.Error(w, http.StatusNotFound, "Post not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Failed to load post")
		return
	}
	response.Success(w, http.StatusOK, "Blog post", p)
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreatePostRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	p, err := h.service.Create(r.Context(), &req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusCreated, "Post created", p)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid post ID")
		return
	}
	var req UpdatePostRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	p, err := h.service.Update(r.Context(), id, &req)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			response.Error(w, http.StatusNotFound, "Post not found")
			return
		}
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Post updated", p)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid post ID")
		return
	}
	if err := h.service.Delete(r.Context(), id); err != nil {
		if errors.Is(err, ErrNotFound) {
			response.Error(w, http.StatusNotFound, "Post not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Failed to delete post")
		return
	}
	response.Success(w, http.StatusOK, "Post deleted", nil)
}
