package restaurant

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/kazi/delivery-platform/internal/shared/validator"
)

func (h *RestaurantHandler) RegisterExtendedRoutes(r chi.Router, authMiddleware func(http.Handler) http.Handler) {
	r.Group(func(p chi.Router) {
		p.Use(authMiddleware)

		// Onboarding (applicant endpoints)
		p.Post("/onboarding", h.SubmitOnboarding)
		p.Post("/onboarding/docs", h.UploadOnboardingDoc)
		p.Get("/onboarding/status", h.GetOnboardingStatus)

		// Onboarding review — restricted strictly to admins
		p.Group(func(adminOnly chi.Router) {
			adminOnly.Use(middleware.RequireRole("admin", "super_admin"))
			adminOnly.Post("/onboarding/review", h.ReviewOnboarding)
		})

		// Analytics
		p.Get("/my/analytics", h.GetAnalytics)
		p.Get("/my/analytics/top-items", h.GetTopItems)
		p.Get("/my/analytics/revenue-chart", h.GetRevenueChart)
		p.Get("/my/analytics/peak-hours", h.GetPeakHours)

		// Payouts
		p.Get("/my/payouts/summary", h.GetPayoutSummary)
		p.Post("/my/payouts/request", h.RequestPayout)
		p.Post("/my/payouts/{id}/cancel", h.CancelPayout)
		p.Get("/my/payouts/history", h.GetPayoutHistory)
		p.Get("/my/payouts/commissions", h.GetCommissionHistory)
		p.Get("/my/payout-accounts", h.GetPayoutAccounts)
		p.Put("/my/payout-accounts", h.UpdatePayoutAccounts)

		// Inventory
		p.Get("/my/inventory/items", h.GetInventoryItems)
		p.Post("/my/inventory/stock", h.UpdateStock)
		p.Get("/my/inventory/alerts", h.GetStockAlerts)
		p.Get("/my/inventory/logs/{productId}", h.GetStockLogs)
		p.Put("/my/inventory/threshold", h.UpdateLowStockThreshold)

		// KDS & Full Merchant Menu (includes unavailable items for quick toggle)
		p.Get("/my/menu", h.GetMyMenuAll)
		p.Get("/my/kds/orders", h.GetKDSOrders)
		p.Put("/my/kds/orders/{orderId}/prep-time", h.UpdatePrepTime)

		// Staff
		p.Get("/my/staff", h.GetStaff)
		p.Post("/my/staff", h.AddStaff)
		p.Put("/my/staff/{staffId}", h.UpdateStaffMember)
		p.Delete("/my/staff/{staffId}", h.RemoveStaff)

		// Promotions
		p.Get("/my/promotions", h.GetPromotions)
		p.Post("/my/promotions", h.CreatePromotion)
		p.Put("/my/promotions/{promoId}/toggle", h.TogglePromotion)
		p.Delete("/my/promotions/{promoId}", h.DeletePromotion)

		// Reviews
		p.Get("/my/reviews", h.GetMerchantReviews)
		p.Post("/my/reviews/{reviewId}/respond", h.RespondToReview)

		// Categories
		p.Post("/my/categories", h.CreateMerchantCategory)
		p.Put("/my/categories/{catId}", h.UpdateMerchantCategory)
		p.Delete("/my/categories/{catId}", h.DeleteMerchantCategory)

		// Products (my restaurant shorthand)
		p.Post("/my/products", h.CreateMyProduct)
		p.Put("/my/products/{productId}", h.UpdateMyProduct)
		p.Delete("/my/products/{productId}", h.DeleteMyProduct)

		// Store hours & settings
		p.Put("/my/store-hours", h.UpdateStoreHours)
		p.Put("/my/settings", h.UpdateMerchantSettings)
	})
}

// ── helpers ─────────────────────────────────────────────────────────

func (h *RestaurantHandler) getMerchantIDForUser(r *http.Request) (uuid.UUID, error) {
	userID := middleware.GetUserID(r)
	merchant, err := h.service.GetMyRestaurant(r.Context(), userID)
	if err != nil || merchant == nil {
		return uuid.Nil, err
	}
	return merchant.ID, nil
}

func queryInt(r *http.Request, key string, def int) int {
	v := r.URL.Query().Get(key)
	if n, err := strconv.Atoi(v); err == nil && n > 0 {
		return n
	}
	return def
}

// ── Onboarding ──────────────────────────────────────────────────────

func (h *RestaurantHandler) SubmitOnboarding(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	var req SubmitMerchantOnboardingRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	app, err := h.service.SubmitMerchantOnboarding(r.Context(), userID, &req)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusCreated, "Application submitted", app)
}

func (h *RestaurantHandler) UploadOnboardingDoc(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	var req UploadMerchantDocRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.service.UploadMerchantDoc(r.Context(), userID, &req); err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Document uploaded", nil)
}

func (h *RestaurantHandler) GetOnboardingStatus(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	app, err := h.service.GetMyOnboardingStatus(r.Context(), userID)
	if err != nil {
		response.Success(w, http.StatusOK, "No application submitted yet", nil)
		return
	}
	response.Success(w, http.StatusOK, "Onboarding status", app)
}

func (h *RestaurantHandler) ReviewOnboarding(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	var req ReviewMerchantOnboardingRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.service.ReviewMerchantOnboarding(r.Context(), userID, &req); err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Application reviewed", nil)
}

// ── Analytics ───────────────────────────────────────────────────────

func (h *RestaurantHandler) GetAnalytics(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, "Merchant not found")
		return
	}
	days := queryInt(r, "days", 30)
	data, err := h.service.GetMerchantAnalytics(r.Context(), mid, days)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Analytics summary", data)
}

func (h *RestaurantHandler) GetTopItems(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, "Merchant not found")
		return
	}
	days := queryInt(r, "days", 30)
	limit := queryInt(r, "limit", 10)
	items, err := h.service.GetMerchantTopItems(r.Context(), mid, days, limit)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Top selling items", items)
}

func (h *RestaurantHandler) GetRevenueChart(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, "Merchant not found")
		return
	}
	days := queryInt(r, "days", 30)
	chart, err := h.service.GetMerchantRevenueChart(r.Context(), mid, days)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Revenue chart", chart)
}

func (h *RestaurantHandler) GetPeakHours(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, "Merchant not found")
		return
	}
	days := queryInt(r, "days", 30)
	data, err := h.service.GetMerchantPeakHours(r.Context(), mid, days)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Peak hours", data)
}

// ── Payouts ─────────────────────────────────────────────────────────

func (h *RestaurantHandler) GetPayoutSummary(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, "Merchant not found")
		return
	}
	data, err := h.service.GetMerchantPayoutSummary(r.Context(), mid)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Payout summary", data)
}

func (h *RestaurantHandler) RequestPayout(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, "Merchant not found")
		return
	}
	var req RequestPayoutRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	payout, err := h.service.RequestPayout(r.Context(), mid, &req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusCreated, "Payout requested", payout)
}

func (h *RestaurantHandler) CancelPayout(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, "Merchant not found")
		return
	}
	payoutID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid payout ID")
		return
	}
	if err := h.service.CancelPayout(r.Context(), mid, payoutID); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "পেআউট অনুরোধ বাতিল করা হয়েছে", nil)
}

func (h *RestaurantHandler) GetPayoutHistory(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, "Merchant not found")
		return
	}
	statusFilter := strings.TrimSpace(r.URL.Query().Get("status"))
	limit := queryInt(r, "limit", 50)
	if limit > 100 {
		limit = 100
	}
	payouts, err := h.service.GetMerchantPayoutHistory(r.Context(), mid, statusFilter, limit)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Payout history", payouts)
}

func (h *RestaurantHandler) GetCommissionHistory(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, "Merchant not found")
		return
	}
	limit := queryInt(r, "limit", 50)
	if limit > 100 {
		limit = 100
	}
	entries, err := h.service.GetMerchantCommissionHistory(r.Context(), mid, limit)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Commission history", entries)
}

func (h *RestaurantHandler) GetPayoutAccounts(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, "Merchant not found")
		return
	}
	acct, err := h.service.GetPayoutAccounts(r.Context(), mid)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Payout accounts retrieved", acct)
}

func (h *RestaurantHandler) UpdatePayoutAccounts(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, "Merchant not found")
		return
	}
	var req MerchantPayoutAccount
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	updated, err := h.service.UpdatePayoutAccounts(r.Context(), mid, &req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "পেআউট অ্যাকাউন্ট সংরক্ষণ করা হয়েছে", updated)
}

// ── Inventory ───────────────────────────────────────────────────────

func (h *RestaurantHandler) GetInventoryItems(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, "Merchant not found")
		return
	}
	data, err := h.service.GetInventoryItems(r.Context(), mid)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Inventory overview", data)
}

func (h *RestaurantHandler) UpdateStock(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, "Merchant not found")
		return
	}
	var req UpdateStockRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.ProductID == uuid.Nil {
		response.Error(w, http.StatusBadRequest, "product_id is required")
		return
	}
	if strings.TrimSpace(req.Reason) == "" {
		req.Reason = "manual"
	}
	result, err := h.service.UpdateStock(r.Context(), mid, &req)
	if err != nil {
		if errors.Is(err, ErrInventoryProductNotFound) {
			response.Error(w, http.StatusNotFound, "Product not found")
			return
		}
		if errors.Is(err, ErrInvalidStockRequest) {
			response.Error(w, http.StatusBadRequest, err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Stock updated", result)
}

func (h *RestaurantHandler) GetStockAlerts(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, "Merchant not found")
		return
	}
	alerts, err := h.service.GetStockAlerts(r.Context(), mid)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Stock alerts", alerts)
}

func (h *RestaurantHandler) GetStockLogs(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, "Merchant not found")
		return
	}
	pid, err := uuid.Parse(chi.URLParam(r, "productId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid product ID")
		return
	}
	limit := queryInt(r, "limit", 20)
	logs, err := h.service.GetStockLogs(r.Context(), mid, pid, limit)
	if err != nil {
		if errors.Is(err, ErrInventoryProductNotFound) {
			response.Error(w, http.StatusNotFound, "Product not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Stock logs", logs)
}

func (h *RestaurantHandler) UpdateLowStockThreshold(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, "Merchant not found")
		return
	}
	var req UpdateLowStockThresholdRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.service.UpdateLowStockThreshold(r.Context(), mid, req.LowStockThreshold); err != nil {
		if errors.Is(err, ErrInvalidStockRequest) {
			response.Error(w, http.StatusBadRequest, err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Low stock threshold updated", UpdateLowStockThresholdResponse{
		LowStockThreshold: req.LowStockThreshold,
	})
}

// ── KDS & Merchant Menu ─────────────────────────────────────────────

func (h *RestaurantHandler) GetMyMenuAll(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, "Merchant not found")
		return
	}
	menu, err := h.service.GetMerchantMenuAll(r.Context(), mid)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Merchant menu retrieved", menu)
}

func (h *RestaurantHandler) GetKDSOrders(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, "Merchant not found")
		return
	}
	orders, err := h.service.GetKDSOrders(r.Context(), mid)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "KDS orders", orders)
}

func (h *RestaurantHandler) UpdatePrepTime(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, "Merchant not found")
		return
	}
	oid, err := uuid.Parse(chi.URLParam(r, "orderId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid order ID")
		return
	}
	var req UpdatePrepTimeRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.service.UpdateOrderPrepTime(r.Context(), mid, oid, req.PrepTimeMin); err != nil {
		response.Error(w, http.StatusForbidden, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Prep time updated", nil)
}

// ── Staff ───────────────────────────────────────────────────────────

func (h *RestaurantHandler) GetStaff(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, "Merchant not found")
		return
	}
	staff, err := h.service.GetStaff(r.Context(), mid)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Staff list", staff)
}

func (h *RestaurantHandler) AddStaff(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, "Merchant not found")
		return
	}
	var req AddStaffRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	staff, err := h.service.AddStaff(r.Context(), mid, &req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusCreated, "Staff added", staff)
}

func (h *RestaurantHandler) UpdateStaffMember(w http.ResponseWriter, r *http.Request) {
	sid, err := uuid.Parse(chi.URLParam(r, "staffId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid staff ID")
		return
	}
	var req UpdateStaffRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if err := h.service.UpdateStaffMember(r.Context(), sid, &req); err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Staff updated", nil)
}

func (h *RestaurantHandler) RemoveStaff(w http.ResponseWriter, r *http.Request) {
	sid, err := uuid.Parse(chi.URLParam(r, "staffId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid staff ID")
		return
	}
	if err := h.service.RemoveStaff(r.Context(), sid); err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Staff removed", nil)
}

// ── Promotions ──────────────────────────────────────────────────────

func (h *RestaurantHandler) GetPromotions(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, "Merchant not found")
		return
	}
	promos, err := h.service.GetPromotions(r.Context(), mid)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Promotions", promos)
}

func (h *RestaurantHandler) CreatePromotion(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, "Merchant not found")
		return
	}
	var req CreatePromotionRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	promo, err := h.service.CreatePromotion(r.Context(), mid, &req)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusCreated, "Promotion created", promo)
}

func (h *RestaurantHandler) TogglePromotion(w http.ResponseWriter, r *http.Request) {
	pid, err := uuid.Parse(chi.URLParam(r, "promoId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid promotion ID")
		return
	}
	var body struct {
		Active bool `json:"active"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if err := h.service.TogglePromotion(r.Context(), pid, body.Active); err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Promotion updated", nil)
}

func (h *RestaurantHandler) DeletePromotion(w http.ResponseWriter, r *http.Request) {
	pid, err := uuid.Parse(chi.URLParam(r, "promoId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid promotion ID")
		return
	}
	if err := h.service.DeletePromotion(r.Context(), pid); err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Promotion deleted", nil)
}

// ── Reviews ─────────────────────────────────────────────────────────

func (h *RestaurantHandler) GetMerchantReviews(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, "Merchant not found")
		return
	}
	limit := queryInt(r, "limit", 20)
	offset := queryInt(r, "offset", 0)
	reviews, err := h.service.GetMerchantReviews(r.Context(), mid, limit, offset)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Reviews", reviews)
}

func (h *RestaurantHandler) RespondToReview(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, "Merchant not found")
		return
	}
	rid, err := uuid.Parse(chi.URLParam(r, "reviewId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid review ID")
		return
	}
	var req ReviewResponseRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.service.RespondToReview(r.Context(), mid, rid, req.ResponseText); err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Response saved", nil)
}

// ── Categories ──────────────────────────────────────────────────────

func (h *RestaurantHandler) CreateMerchantCategory(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, "Merchant not found")
		return
	}
	var req CreateCategoryRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	cat, err := h.service.CreateMerchantCategory(r.Context(), mid, &req)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusCreated, "Category created", cat)
}

func (h *RestaurantHandler) UpdateMerchantCategory(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, "Merchant not found")
		return
	}
	cid, err := uuid.Parse(chi.URLParam(r, "catId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid category ID")
		return
	}
	var req UpdateCategoryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if err := h.service.UpdateMerchantCategory(r.Context(), mid, cid, &req); err != nil {
		response.Error(w, http.StatusNotFound, "Category not found or access denied", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Category updated", nil)
}

func (h *RestaurantHandler) DeleteMerchantCategory(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, "Merchant not found")
		return
	}
	cid, err := uuid.Parse(chi.URLParam(r, "catId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid category ID")
		return
	}
	if err := h.service.DeleteMerchantCategory(r.Context(), mid, cid); err != nil {
		response.Error(w, http.StatusNotFound, "Category not found or access denied", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Category deleted", nil)
}

// ── My Products (shorthand for authenticated merchant) ──────────────

func (h *RestaurantHandler) CreateMyProduct(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, "Merchant not found")
		return
	}
	var req CreateProductRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	req.MerchantID = mid
	product, err := h.service.CreateProduct(r.Context(), &req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusCreated, "Product created successfully", product)
}

func (h *RestaurantHandler) UpdateMyProduct(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, "Merchant not found")
		return
	}
	pid, err := uuid.Parse(chi.URLParam(r, "productId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid product ID")
		return
	}
	var req UpdateProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	product, err := h.service.UpdateProduct(r.Context(), mid, pid, &req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Product updated successfully", product)
}

func (h *RestaurantHandler) DeleteMyProduct(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, "Merchant not found")
		return
	}
	pid, err := uuid.Parse(chi.URLParam(r, "productId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid product ID")
		return
	}
	if err := h.service.DeleteProduct(r.Context(), mid, pid); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Product deleted successfully", nil)
}

// ── Store Hours & Settings ──────────────────────────────────────────

func (h *RestaurantHandler) UpdateStoreHours(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, "Merchant not found")
		return
	}
	var req UpdateStoreHoursRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if err := h.service.UpdateStoreHours(r.Context(), mid, &req); err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Store hours updated", nil)
}

func (h *RestaurantHandler) UpdateMerchantSettings(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, "Merchant not found")
		return
	}
	var settings map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&settings); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	allowed := map[string]bool{
		"auto_accept_orders":  true,
		"kds_enabled":         true,
		"low_stock_threshold": true,
		"payout_method":       true,
		"payout_schedule":     true,
	}
	filtered := make(map[string]interface{})
	for k, v := range settings {
		if allowed[k] {
			filtered[k] = v
		}
	}
	if len(filtered) == 0 {
		response.Error(w, http.StatusBadRequest, "No valid settings provided")
		return
	}
	if err := h.service.UpdateMerchantSettings(r.Context(), mid, filtered); err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Settings updated", nil)
}
