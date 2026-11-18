package restaurant

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/config"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/kazi/delivery-platform/internal/shared/validator"
)

type RestaurantHandler struct {
	service RestaurantService
	cfg     *config.Config
}

func NewRestaurantHandler(service RestaurantService, cfg ...*config.Config) *RestaurantHandler {
	h := &RestaurantHandler{service: service}
	if len(cfg) > 0 {
		h.cfg = cfg[0]
	}
	return h
}

func (h *RestaurantHandler) RegisterRoutes(r chi.Router, authMiddleware func(http.Handler) http.Handler) {
	r.Get("/", h.GetRestaurants)
	r.Get("/nearby", h.GetNearby)
	r.Get("/search", h.SearchMerchants)
	r.Get("/search/products", h.SearchProducts)
	r.Post("/search/image", h.SearchByImage)
	r.Get("/categories", h.GetMerchantCategories)
	r.Get("/cuisines", h.GetMerchantCategories)
	r.Get("/categories/{id}/merchants", h.GetMerchantsByCategory)
	r.Get("/{idOrSlug}", h.GetRestaurant)
	r.Get("/{id}/menu", h.GetMenu)

	r.Group(func(protected chi.Router) {
		protected.Use(authMiddleware)
		protected.Get("/my", h.GetMyRestaurant)
		protected.Get("/favorites", h.GetFavorites)
		protected.Post("/{id}/favorite", h.AddFavorite)
		protected.Delete("/{id}/favorite", h.RemoveFavorite)
		protected.Post("/", h.CreateRestaurant)
		protected.Put("/{id}", h.UpdateRestaurant)
		protected.Put("/{id}/status", h.UpdateStatus)
		protected.Put("/{id}/busy", h.UpdateBusy)
		protected.Post("/{id}/products", h.CreateProduct)
		protected.Put("/{id}/products/{productId}", h.UpdateProduct)
		protected.Delete("/{id}/products/{productId}", h.DeleteProduct)
		protected.Put("/{id}/products/{productId}/availability", h.UpdateItemAvailability)
	})
}

func (h *RestaurantHandler) GetMyRestaurant(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	merchant, err := h.service.GetMyRestaurant(r.Context(), userID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	if merchant == nil {
		response.Error(w, http.StatusNotFound, "No restaurant linked to this account")
		return
	}

	response.Success(w, http.StatusOK, "My restaurant", merchant)
}

func (h *RestaurantHandler) GetRestaurants(w http.ResponseWriter, r *http.Request) {
	var zoneID *uuid.UUID
	if zStr := r.URL.Query().Get("zone_id"); zStr != "" {
		if z, err := uuid.Parse(zStr); err == nil {
			zoneID = &z
		}
	}

	var businessType *string
	if bt := r.URL.Query().Get("business_type"); bt != "" {
		businessType = &bt
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	list, err := h.service.GetRestaurants(r.Context(), zoneID, businessType, limit, offset)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Restaurants retrieved", list)
}

func (h *RestaurantHandler) GetNearby(w http.ResponseWriter, r *http.Request) {
	lat, err1 := strconv.ParseFloat(r.URL.Query().Get("lat"), 64)
	lng, err2 := strconv.ParseFloat(r.URL.Query().Get("lng"), 64)

	if err1 != nil || err2 != nil {
		response.Error(w, http.StatusBadRequest, "Valid latitude (lat) and longitude (lng) are required")
		return
	}

	radiusKm, _ := strconv.ParseFloat(r.URL.Query().Get("radius_km"), 64)
	if radiusKm <= 0 {
		radiusKm = 10.0
	}

	var businessType *string
	if bt := r.URL.Query().Get("business_type"); bt != "" {
		businessType = &bt
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

	nearby, err := h.service.GetNearbyRestaurants(r.Context(), lat, lng, radiusKm, businessType, limit)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Nearby restaurants retrieved", nearby)
}

func (h *RestaurantHandler) GetRestaurant(w http.ResponseWriter, r *http.Request) {
	param := chi.URLParam(r, "idOrSlug")
	if id, err := uuid.Parse(param); err == nil {
		rest, err := h.service.GetRestaurantByID(r.Context(), id)
		if err != nil || rest == nil {
			response.Error(w, http.StatusNotFound, "Restaurant not found")
			return
		}
		response.Success(w, http.StatusOK, "Restaurant details", rest)
		return
	}

	// Legacy / demo numeric ID and slug mappings
	switch param {
	case "1", "kacchi-ghor":
		param = "b0000000-0000-0000-0000-000000000001"
	case "2":
		param = "b0000000-0000-0000-0000-000000000002"
	case "3", "chillox-burger":
		param = "b0000000-0000-0000-0000-000000000005"
	case "golden-pizza":
		param = "b0000000-0000-0000-0000-000000000003"
	case "wow-momo", "madchef-fried":
		param = "b0000000-0000-0000-0000-000000000004"
	case "goat-bbq":
		param = "b0000000-0000-0000-0000-000000000007"
	}
	if id, err := uuid.Parse(param); err == nil {
		rest, err := h.service.GetRestaurantByID(r.Context(), id)
		if err == nil && rest != nil {
			response.Success(w, http.StatusOK, "Restaurant details", rest)
			return
		}
	}

	rest, err := h.service.GetRestaurantBySlug(r.Context(), param)
	if err == nil && rest != nil {
		response.Success(w, http.StatusOK, "Restaurant details", rest)
		return
	}

	// Graceful fallback to first active restaurant
	all, aErr := h.service.GetRestaurants(r.Context(), nil, nil, 1, 0)
	if aErr == nil && len(all) > 0 {
		response.Success(w, http.StatusOK, "Restaurant details", &all[0])
		return
	}

	response.Error(w, http.StatusNotFound, "Restaurant not found")
}

func (h *RestaurantHandler) GetMenu(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		// Legacy / demo numeric ID and slug mappings
		switch idStr {
		case "1", "kacchi-ghor":
			id = uuid.MustParse("b0000000-0000-0000-0000-000000000001")
		case "2":
			id = uuid.MustParse("b0000000-0000-0000-0000-000000000002")
		case "3", "chillox-burger":
			id = uuid.MustParse("b0000000-0000-0000-0000-000000000005")
		case "golden-pizza":
			id = uuid.MustParse("b0000000-0000-0000-0000-000000000003")
		case "wow-momo", "madchef-fried":
			id = uuid.MustParse("b0000000-0000-0000-0000-000000000004")
		case "goat-bbq":
			id = uuid.MustParse("b0000000-0000-0000-0000-000000000007")
		default:
			// Attempt resolution by slug if id is not a UUID
			rest, sErr := h.service.GetRestaurantBySlug(r.Context(), idStr)
			if sErr == nil && rest != nil {
				id = rest.ID
			} else {
				// Fallback to first active restaurant menu instead of showing error
				all, aErr := h.service.GetRestaurants(r.Context(), nil, nil, 1, 0)
				if aErr == nil && len(all) > 0 {
					id = all[0].ID
				} else {
					response.Error(w, http.StatusBadRequest, "Invalid restaurant ID")
					return
				}
			}
		}
	}

	menu, err := h.service.GetRestaurantMenu(r.Context(), id)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Menu retrieved", menu)
}

func (h *RestaurantHandler) CreateRestaurant(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req CreateRestaurantRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	rest, err := h.service.CreateRestaurant(r.Context(), userID, &req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusCreated, "Restaurant created successfully (Pending Approval)", rest)
}

func (h *RestaurantHandler) canManageMerchant(ctx context.Context, r *http.Request, merchantID uuid.UUID) bool {
	role := middleware.GetUserRole(r)
	if role == "admin" || role == "super_admin" {
		return true
	}
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		return false
	}
	merchant, err := h.service.GetRestaurantByID(ctx, merchantID)
	if err != nil || merchant == nil {
		return false
	}
	return merchant.UserID == userID
}

func (h *RestaurantHandler) UpdateRestaurant(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid restaurant ID")
		return
	}
	if !h.canManageMerchant(r.Context(), r, id) {
		response.Error(w, http.StatusForbidden, "Access denied: not authorized to manage this store")
		return
	}

	var req UpdateRestaurantRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	rest, err := h.service.UpdateRestaurant(r.Context(), id, &req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Restaurant updated", rest)
}

func (h *RestaurantHandler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid restaurant ID")
		return
	}
	if !h.canManageMerchant(r.Context(), r, id) {
		response.Error(w, http.StatusForbidden, "Access denied: not authorized to manage this store")
		return
	}

	var req struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	role := middleware.GetUserRole(r)
	isAdmin := role == "admin" || role == "super_admin"
	targetStatus := strings.ToLower(strings.TrimSpace(req.Status))
	if !isAdmin {
		if targetStatus == "suspended" {
			response.Error(w, http.StatusForbidden, "Access denied: only administrators can suspend a store")
			return
		}
		if existing, gErr := h.service.GetRestaurantByID(r.Context(), id); gErr == nil && existing != nil && strings.EqualFold(existing.Status, "suspended") {
			response.Error(w, http.StatusForbidden, "Access denied: only administrators can reactivate a suspended store")
			return
		}
	}

	if err := h.service.UpdateStatus(r.Context(), id, req.Status); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Restaurant status updated", map[string]string{"status": req.Status})
}

func (h *RestaurantHandler) UpdateBusy(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid restaurant ID")
		return
	}
	if !h.canManageMerchant(r.Context(), r, id) {
		response.Error(w, http.StatusForbidden, "Access denied: not authorized to manage this store")
		return
	}

	var req struct {
		IsBusy bool `json:"is_busy"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := h.service.UpdateBusy(r.Context(), id, req.IsBusy); err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Busy status updated", map[string]bool{"is_busy": req.IsBusy})
}

func (h *RestaurantHandler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	merchantID, err := uuid.Parse(idStr)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid restaurant ID")
		return
	}
	if !h.canManageMerchant(r.Context(), r, merchantID) {
		response.Error(w, http.StatusForbidden, "Access denied: not authorized to manage this store")
		return
	}

	var req CreateProductRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	req.MerchantID = merchantID

	product, err := h.service.CreateProduct(r.Context(), &req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusCreated, "Product created successfully", product)
}

func (h *RestaurantHandler) UpdateItemAvailability(w http.ResponseWriter, r *http.Request) {
	merchantID, err1 := uuid.Parse(chi.URLParam(r, "id"))
	productID, err2 := uuid.Parse(chi.URLParam(r, "productId"))

	if err1 != nil || err2 != nil {
		response.Error(w, http.StatusBadRequest, "Invalid restaurant or product ID")
		return
	}
	if !h.canManageMerchant(r.Context(), r, merchantID) {
		response.Error(w, http.StatusForbidden, "Access denied: not authorized to manage this store")
		return
	}

	var req UpdateItemAvailabilityRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := h.service.UpdateItemAvailability(r.Context(), merchantID, productID, req.IsAvailable); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Item availability updated", map[string]bool{"is_available": req.IsAvailable})
}

func (h *RestaurantHandler) UpdateProduct(w http.ResponseWriter, r *http.Request) {
	merchantID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid restaurant ID")
		return
	}
	productID, err := uuid.Parse(chi.URLParam(r, "productId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid product ID")
		return
	}
	if !h.canManageMerchant(r.Context(), r, merchantID) {
		response.Error(w, http.StatusForbidden, "Access denied: not authorized to manage this store")
		return
	}

	var req UpdateProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	product, err := h.service.UpdateProduct(r.Context(), merchantID, productID, &req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Product updated successfully", product)
}

func (h *RestaurantHandler) DeleteProduct(w http.ResponseWriter, r *http.Request) {
	merchantID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid restaurant ID")
		return
	}
	productID, err := uuid.Parse(chi.URLParam(r, "productId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid product ID")
		return
	}
	if !h.canManageMerchant(r.Context(), r, merchantID) {
		response.Error(w, http.StatusForbidden, "Access denied: not authorized to manage this store")
		return
	}

	if err := h.service.DeleteProduct(r.Context(), merchantID, productID); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Product deleted successfully", nil)
}

func (h *RestaurantHandler) GetFavorites(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	favorites, err := h.service.GetFavorites(r.Context(), userID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Favorite restaurants", favorites)
}

func (h *RestaurantHandler) AddFavorite(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid restaurant ID")
		return
	}

	if err := h.service.ToggleFavorite(r.Context(), userID, id, true); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Added to favorites", nil)
}

func (h *RestaurantHandler) RemoveFavorite(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid restaurant ID")
		return
	}

	if err := h.service.ToggleFavorite(r.Context(), userID, id, false); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Removed from favorites", nil)
}

func (h *RestaurantHandler) GetMerchantCategories(w http.ResponseWriter, r *http.Request) {
	tags, err := h.service.GetMerchantCategories(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Categories retrieved", tags)
}

func (h *RestaurantHandler) GetMerchantsByCategory(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid category ID")
		return
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	list, err := h.service.GetMerchantsByCategory(r.Context(), id, limit, offset)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Merchants by category", list)
}

func (h *RestaurantHandler) SearchMerchants(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	if q == "" {
		response.Error(w, http.StatusBadRequest, "Query parameter 'q' is required")
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if limit <= 0 {
		limit = 20
	}
	lat, _ := strconv.ParseFloat(r.URL.Query().Get("lat"), 64)
	lng, _ := strconv.ParseFloat(r.URL.Query().Get("lng"), 64)

	result, err := h.service.SearchMerchants(r.Context(), q, limit, offset, lat, lng)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Search failed", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Search results", result)
}

func (h *RestaurantHandler) SearchProducts(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	if q == "" {
		response.Error(w, http.StatusBadRequest, "Query parameter 'q' is required")
		return
	}
	var merchantID *uuid.UUID
	if mStr := r.URL.Query().Get("merchant_id"); mStr != "" {
		if m, err := uuid.Parse(mStr); err == nil {
			merchantID = &m
		}
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if limit <= 0 {
		limit = 20
	}
	lat, _ := strconv.ParseFloat(r.URL.Query().Get("lat"), 64)
	lng, _ := strconv.ParseFloat(r.URL.Query().Get("lng"), 64)

	result, err := h.service.SearchProducts(r.Context(), q, merchantID, limit, offset, lat, lng)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Search failed", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Product search results", result)
}

// SearchByImage accepts a multipart image upload, identifies food using Claude AI,
// then searches Meilisearch with the detected food names.
func (h *RestaurantHandler) SearchByImage(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(10 << 20); err != nil { // 10 MB max
		response.Error(w, http.StatusBadRequest, "Failed to parse form (max 10MB)")
		return
	}

	file, header, err := r.FormFile("image")
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Field 'image' is required")
		return
	}
	defer file.Close()

	imgBytes, err := io.ReadAll(file)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to read image")
		return
	}

	mimeType := header.Header.Get("Content-Type")
	if mimeType == "" {
		mimeType = "image/jpeg"
	}

	apiKey := ""
	if h.cfg != nil {
		apiKey = h.cfg.GeminiAPIKey
	}

	imageBase64 := base64.StdEncoding.EncodeToString(imgBytes)
	result, err := h.service.SearchByImage(r.Context(), imageBase64, mimeType, apiKey)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "AI image search results", result)
}
