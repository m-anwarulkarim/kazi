package promotion

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/kazi/delivery-platform/internal/shared/validator"
)

type PromotionHandler struct {
	service PromotionService
}

func NewPromotionHandler(service PromotionService) *PromotionHandler {
	return &PromotionHandler{service: service}
}

func (h *PromotionHandler) RegisterRoutes(r chi.Router, authMiddleware func(http.Handler) http.Handler) {
	r.Get("/coupons", h.GetActiveCoupons)
	r.Get("/flash-sales", h.GetActiveFlashSales)

	r.Group(func(protected chi.Router) {
		protected.Use(authMiddleware)
		protected.Post("/coupons/validate", h.ValidateCoupon)
		protected.Post("/coupons/apply", h.ApplyCoupon)
	})
}

// geoCountryID returns the caller's resolved country, or nil for a genuine cross-country
// (super_admin "all") view -- nil means "do not filter by country" everywhere it's passed.
func geoCountryID(r *http.Request) *uuid.UUID {
	gc := middleware.GetGeoContext(r)
	if gc == nil || gc.IsGlobal || gc.CountryID == uuid.Nil {
		return nil
	}
	id := gc.CountryID
	return &id
}

func geoZoneID(r *http.Request) *uuid.UUID {
	gc := middleware.GetGeoContext(r)
	if gc == nil {
		return nil
	}
	return gc.ZoneID
}

func (h *PromotionHandler) GetActiveCoupons(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	coupons, total, err := h.service.GetActiveCoupons(r.Context(), geoCountryID(r), geoZoneID(r), limit, offset)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Active coupons retrieved", map[string]interface{}{
		"coupons": coupons,
		"total":   total,
	})
}

func (h *PromotionHandler) GetActiveFlashSales(w http.ResponseWriter, r *http.Request) {
	sales, err := h.service.GetActiveFlashSales(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Active flash sales retrieved", sales)
}

func (h *PromotionHandler) ValidateCoupon(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req ValidateCouponRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	result, err := h.service.ValidateCoupon(r.Context(), userID, geoCountryID(r), &req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Coupon is valid", result)
}

func (h *PromotionHandler) ApplyCoupon(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req ApplyCouponRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	usage, err := h.service.ApplyCoupon(r.Context(), userID, geoCountryID(r), &req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Coupon applied successfully", usage)
}
