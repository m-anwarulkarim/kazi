package order

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/kazi/delivery-platform/internal/shared/validator"
)

type OrderHandler struct {
	service OrderService
}

func NewOrderHandler(service OrderService) *OrderHandler {
	return &OrderHandler{service: service}
}

func (h *OrderHandler) RegisterRoutes(r chi.Router, authMiddleware func(http.Handler) http.Handler) {
	// Public Endpoints
	r.Post("/coupons/validate", h.ValidateCoupon)
	r.Get("/banners", h.GetActiveBanners)
	r.Get("/campaigns", h.GetActiveCampaigns)
	r.Post("/banners/{id}/click", h.TrackBannerClick)

	// Protected Endpoints
	r.Group(func(protected chi.Router) {
		protected.Use(authMiddleware)

		// Core Order CRUD
		protected.Post("/", h.CreateOrder)
		protected.Get("/customer", h.GetCustomerOrders)
		protected.Get("/restaurant/{restaurantId}", h.GetRestaurantActiveOrders)
		protected.Get("/{id}", h.GetOrderByID)
		protected.Put("/{id}/status", h.UpdateStatus)
		protected.Put("/{id}/staff-notes", h.UpdateStaffNotes)
		protected.Post("/reviews", h.CreateReview)

		// Promo Banners (Admin)
		protected.Post("/banners", h.CreateBanner)
		protected.Put("/banners/{id}", h.UpdateBanner)
		protected.Delete("/banners/{id}", h.DeleteBanner)

		// Promo Campaigns (Admin)
		protected.Post("/campaigns", h.CreateCampaign)

		// Support Tickets
		protected.Post("/support-tickets", h.CreateSupportTicket)
		protected.Get("/support-tickets", h.GetCustomerTickets)
		protected.Get("/support-tickets/all", h.GetAllTickets)
		protected.Get("/support-tickets/{id}", h.GetTicketByID)
		protected.Put("/support-tickets/{id}", h.UpdateTicket)

		// Refund Claims
		protected.Post("/refund-claims", h.CreateRefundClaim)
		protected.Get("/refund-claims", h.GetRefundClaims)
		protected.Put("/refund-claims/{id}", h.UpdateRefundClaim)
	})
}

func (h *OrderHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == 0 {
		response.Error(w, http.StatusUnauthorized, "Authentication required to place order")
		return
	}

	var req CreateOrderRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	visitorIP := r.RemoteAddr
	userAgent := r.UserAgent()

	orderRecord, err := h.service.CreateOrder(r.Context(), userID, &req, visitorIP, userAgent)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusCreated, "Order placed successfully", orderRecord)
}

func (h *OrderHandler) GetOrderByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid order ID")
		return
	}

	orderRecord, err := h.service.GetOrderByID(r.Context(), uint(id))
	if err != nil || orderRecord == nil {
		response.Error(w, http.StatusNotFound, "Order not found")
		return
	}

	response.Success(w, http.StatusOK, "Order details", orderRecord)
}

func (h *OrderHandler) GetCustomerOrders(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == 0 {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	orders, err := h.service.GetCustomerOrders(r.Context(), userID, limit, offset)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Customer orders", orders)
}

func (h *OrderHandler) GetRestaurantActiveOrders(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "restaurantId")
	restaurantID, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid restaurant ID")
		return
	}

	orders, err := h.service.GetRestaurantActiveOrders(r.Context(), uint(restaurantID))
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Live kitchen active orders", orders)
}

func (h *OrderHandler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	orderID, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid order ID")
		return
	}

	userID := middleware.GetUserID(r)
	var changedByID *uint
	if userID > 0 {
		changedByID = &userID
	}

	var req UpdateOrderStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := h.service.UpdateStatus(r.Context(), uint(orderID), req.Status, changedByID, req.Notes); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Order status updated", map[string]interface{}{
		"order_id": orderID,
		"status":   req.Status,
	})
}

func (h *OrderHandler) UpdateStaffNotes(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	orderID, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid order ID")
		return
	}

	var req UpdateStaffNotesRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := h.service.UpdateStaffNotes(r.Context(), uint(orderID), req.StaffNotes, req.CallStatus); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Internal staff notes updated successfully", nil)
}

func (h *OrderHandler) ValidateCoupon(w http.ResponseWriter, r *http.Request) {
	var req ValidateCouponRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	coupon, discount, err := h.service.ValidateCoupon(r.Context(), req.Code, req.OrderAmount)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Coupon is valid", map[string]interface{}{
		"code":            coupon.Code,
		"title":           coupon.Title,
		"discount_amount": discount,
		"discount_type":   coupon.DiscountType,
	})
}

func (h *OrderHandler) CreateReview(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == 0 {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req CreateReviewRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	review, err := h.service.CreateReview(r.Context(), userID, &req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusCreated, "Review submitted successfully", review)
}

// ========================================================================
// Promo Banner Handlers
// ========================================================================

func (h *OrderHandler) GetActiveBanners(w http.ResponseWriter, r *http.Request) {
	position := BannerPosition(r.URL.Query().Get("position"))
	banners, err := h.service.GetActiveBanners(r.Context(), position)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Active promo banners", banners)
}

func (h *OrderHandler) TrackBannerClick(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid banner ID")
		return
	}
	if err := h.service.TrackBannerClick(r.Context(), uint(id)); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Banner click tracked", nil)
}

func (h *OrderHandler) CreateBanner(w http.ResponseWriter, r *http.Request) {
	var req CreatePromoBannerRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	banner, err := h.service.CreateBanner(r.Context(), &req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusCreated, "Promo banner created", banner)
}

func (h *OrderHandler) UpdateBanner(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid banner ID")
		return
	}
	var req UpdatePromoBannerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	banner, err := h.service.UpdateBanner(r.Context(), uint(id), &req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Promo banner updated", banner)
}

func (h *OrderHandler) DeleteBanner(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid banner ID")
		return
	}
	if err := h.service.DeleteBanner(r.Context(), uint(id)); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Promo banner deleted", nil)
}

// ========================================================================
// Promo Campaign Handlers
// ========================================================================

func (h *OrderHandler) GetActiveCampaigns(w http.ResponseWriter, r *http.Request) {
	campaigns, err := h.service.GetActiveCampaigns(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Active promo campaigns", campaigns)
}

func (h *OrderHandler) CreateCampaign(w http.ResponseWriter, r *http.Request) {
	var req CreatePromoCampaignRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	campaign, err := h.service.CreateCampaign(r.Context(), &req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusCreated, "Promo campaign created", campaign)
}

// ========================================================================
// Support Ticket Handlers
// ========================================================================

func (h *OrderHandler) CreateSupportTicket(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == 0 {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	var req CreateSupportTicketRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	ticket, err := h.service.CreateSupportTicket(r.Context(), userID, &req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusCreated, "Support ticket created", ticket)
}

func (h *OrderHandler) GetCustomerTickets(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == 0 {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	tickets, err := h.service.GetCustomerTickets(r.Context(), userID, limit, offset)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Customer support tickets", tickets)
}

func (h *OrderHandler) GetAllTickets(w http.ResponseWriter, r *http.Request) {
	var status *TicketStatus
	if s := r.URL.Query().Get("status"); s != "" {
		ts := TicketStatus(s)
		status = &ts
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	tickets, err := h.service.GetAllTickets(r.Context(), status, limit, offset)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "All support tickets", tickets)
}

func (h *OrderHandler) GetTicketByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid ticket ID")
		return
	}
	ticket, err := h.service.GetTicketByID(r.Context(), uint(id))
	if err != nil || ticket == nil {
		response.Error(w, http.StatusNotFound, "Support ticket not found")
		return
	}
	response.Success(w, http.StatusOK, "Support ticket details", ticket)
}

func (h *OrderHandler) UpdateTicket(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid ticket ID")
		return
	}
	var req UpdateSupportTicketRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	ticket, err := h.service.UpdateTicket(r.Context(), uint(id), &req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Support ticket updated", ticket)
}

// ========================================================================
// Refund Claim Handlers
// ========================================================================

func (h *OrderHandler) CreateRefundClaim(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == 0 {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	var req CreateRefundClaimRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	claim, err := h.service.CreateRefundClaim(r.Context(), userID, &req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusCreated, "Refund claim submitted", claim)
}

func (h *OrderHandler) GetRefundClaims(w http.ResponseWriter, r *http.Request) {
	var status *RefundStatus
	if s := r.URL.Query().Get("status"); s != "" {
		rs := RefundStatus(s)
		status = &rs
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	claims, err := h.service.GetRefundClaims(r.Context(), status, limit, offset)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Refund claims", claims)
}

func (h *OrderHandler) UpdateRefundClaim(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == 0 {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid refund claim ID")
		return
	}
	var req UpdateRefundClaimRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	claim, err := h.service.UpdateRefundClaim(r.Context(), uint(id), &req, userID)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Refund claim updated", claim)
}
