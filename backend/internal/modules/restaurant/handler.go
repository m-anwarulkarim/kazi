package restaurant

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/kazi/delivery-platform/internal/shared/validator"
)

type RestaurantHandler struct {
	service RestaurantService
}

func NewRestaurantHandler(service RestaurantService) *RestaurantHandler {
	return &RestaurantHandler{service: service}
}

func (h *RestaurantHandler) RegisterRoutes(r chi.Router, authMiddleware func(http.Handler) http.Handler) {
	// Public Endpoints
	r.Get("/", h.GetRestaurants)
	r.Get("/nearby", h.GetNearby)
	r.Get("/cuisines", h.GetCuisineTags)
	r.Get("/cuisines/{id}/restaurants", h.GetRestaurantsByCuisine)
	r.Get("/{idOrSlug}", h.GetRestaurant)
	r.Get("/{id}/menu", h.GetMenu)

	// Protected Endpoints (Merchant / Customer / Admin)
	r.Group(func(protected chi.Router) {
		protected.Use(authMiddleware)

		// Customer favorites
		protected.Get("/favorites", h.GetFavorites)
		protected.Post("/{id}/favorite", h.AddFavorite)
		protected.Delete("/{id}/favorite", h.RemoveFavorite)

		// Merchant / Admin management
		protected.Post("/", h.CreateRestaurant)
		protected.Put("/{id}", h.UpdateRestaurant)
		protected.Put("/{id}/busy", h.ToggleBusy)
		protected.Put("/{id}/status", h.UpdateStatus)
		protected.Post("/{id}/menu-items", h.CreateMenuItem)
		protected.Put("/{id}/menu-items/{itemId}/availability", h.UpdateItemAvailability)
		protected.Post("/{id}/cuisines", h.LinkCuisine)
		protected.Delete("/{id}/cuisines/{tagId}", h.UnlinkCuisine)
	})
}

func (h *RestaurantHandler) GetRestaurants(w http.ResponseWriter, r *http.Request) {
	var zoneID *uint
	if zStr := r.URL.Query().Get("zone_id"); zStr != "" {
		if z, err := strconv.ParseUint(zStr, 10, 32); err == nil {
			val := uint(z)
			zoneID = &val
		}
	}

	var storeType *StoreType
	if st := r.URL.Query().Get("store_type"); st != "" {
		t := StoreType(st)
		storeType = &t
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	list, err := h.service.GetRestaurants(r.Context(), zoneID, storeType, limit, offset)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Restaurants retrieved", list)
}

func (h *RestaurantHandler) GetNearby(w http.ResponseWriter, r *http.Request) {
	latStr := r.URL.Query().Get("lat")
	lngStr := r.URL.Query().Get("lng")

	lat, err1 := strconv.ParseFloat(latStr, 64)
	lng, err2 := strconv.ParseFloat(lngStr, 64)

	if err1 != nil || err2 != nil {
		response.Error(w, http.StatusBadRequest, "Valid latitude (lat) and longitude (lng) are required")
		return
	}

	radiusKm, _ := strconv.ParseFloat(r.URL.Query().Get("radius_km"), 64)
	if radiusKm <= 0 {
		radiusKm = 10.0 // Default 10km radius
	}

	var storeType *StoreType
	if st := r.URL.Query().Get("store_type"); st != "" {
		t := StoreType(st)
		storeType = &t
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

	nearby, err := h.service.GetNearbyRestaurants(r.Context(), lat, lng, radiusKm, storeType, limit)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Nearby restaurants retrieved", nearby)
}

func (h *RestaurantHandler) GetRestaurant(w http.ResponseWriter, r *http.Request) {
	param := chi.URLParam(r, "idOrSlug")
	if id, err := strconv.ParseUint(param, 10, 32); err == nil {
		rest, err := h.service.GetRestaurantByID(r.Context(), uint(id))
		if err != nil || rest == nil {
			response.Error(w, http.StatusNotFound, "Restaurant not found")
			return
		}
		response.Success(w, http.StatusOK, "Restaurant details", rest)
		return
	}

	rest, err := h.service.GetRestaurantBySlug(r.Context(), param)
	if err != nil || rest == nil {
		response.Error(w, http.StatusNotFound, "Restaurant not found")
		return
	}
	response.Success(w, http.StatusOK, "Restaurant details", rest)
}

func (h *RestaurantHandler) GetMenu(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid restaurant ID")
		return
	}

	menu, err := h.service.GetRestaurantMenu(r.Context(), uint(id))
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Menu retrieved", menu)
}

func (h *RestaurantHandler) CreateRestaurant(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == 0 {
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

func (h *RestaurantHandler) UpdateRestaurant(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid restaurant ID")
		return
	}

	var req UpdateRestaurantRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	rest, err := h.service.UpdateRestaurant(r.Context(), uint(id), &req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Restaurant updated", rest)
}

func (h *RestaurantHandler) ToggleBusy(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid restaurant ID")
		return
	}

	var req struct {
		IsBusy bool `json:"is_busy"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := h.service.ToggleBusy(r.Context(), uint(id), req.IsBusy); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Busy mode updated", map[string]bool{"is_busy": req.IsBusy})
}

func (h *RestaurantHandler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid restaurant ID")
		return
	}

	var req struct {
		Status StoreStatus `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := h.service.UpdateStatus(r.Context(), uint(id), req.Status); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Restaurant status updated", map[string]StoreStatus{"status": req.Status})
}

func (h *RestaurantHandler) CreateMenuItem(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid restaurant ID")
		return
	}

	var req CreateMenuItemRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	req.RestaurantID = uint(id)

	item, err := h.service.CreateMenuItem(r.Context(), &req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusCreated, "Menu item created successfully", item)
}

func (h *RestaurantHandler) UpdateItemAvailability(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	restID, err1 := strconv.ParseUint(idStr, 10, 32)
	itemIdStr := chi.URLParam(r, "itemId")
	itemID, err2 := strconv.ParseUint(itemIdStr, 10, 32)

	if err1 != nil || err2 != nil {
		response.Error(w, http.StatusBadRequest, "Invalid restaurant or item ID")
		return
	}

	var req UpdateItemAvailabilityRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := h.service.UpdateItemAvailability(r.Context(), uint(restID), uint(itemID), req.IsAvailable); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Item availability updated", map[string]bool{"is_available": req.IsAvailable})
}

func (h *RestaurantHandler) GetFavorites(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == 0 {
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
	if userID == 0 {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid restaurant ID")
		return
	}

	if err := h.service.ToggleFavorite(r.Context(), userID, uint(id), true); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Added to favorites", nil)
}

func (h *RestaurantHandler) RemoveFavorite(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == 0 {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid restaurant ID")
		return
	}

	if err := h.service.ToggleFavorite(r.Context(), userID, uint(id), false); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Removed from favorites", nil)
}

func (h *RestaurantHandler) GetCuisineTags(w http.ResponseWriter, r *http.Request) {
	tags, err := h.service.GetCuisineTags(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Cuisine tags retrieved", tags)
}

func (h *RestaurantHandler) GetRestaurantsByCuisine(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid cuisine tag ID")
		return
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	list, err := h.service.GetRestaurantsByCuisine(r.Context(), uint(id), limit, offset)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Restaurants by cuisine", list)
}

func (h *RestaurantHandler) LinkCuisine(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid restaurant ID")
		return
	}

	var req LinkCuisineRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.service.LinkCuisine(r.Context(), uint(id), req.CuisineTagID); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Cuisine linked to restaurant", nil)
}

func (h *RestaurantHandler) UnlinkCuisine(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid restaurant ID")
		return
	}

	tagIdStr := chi.URLParam(r, "tagId")
	tagID, err := strconv.ParseUint(tagIdStr, 10, 32)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid cuisine tag ID")
		return
	}

	if err := h.service.UnlinkCuisine(r.Context(), uint(id), uint(tagID)); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Cuisine unlinked from restaurant", nil)
}
