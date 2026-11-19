package order

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/modules/tracking"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/kazi/delivery-platform/internal/shared/validator"
	"gorm.io/gorm"
)

type OrderHandler struct {
	service OrderService
	hub     *tracking.Hub
	db      *gorm.DB
}

func NewOrderHandler(service OrderService, hub *tracking.Hub, db *gorm.DB) *OrderHandler {
	return &OrderHandler{service: service, hub: hub, db: db}
}

func (h *OrderHandler) RegisterRoutes(r chi.Router, authMiddleware func(http.Handler) http.Handler) {
	r.Post("/coupons/validate", h.ValidateCoupon)
	r.Get("/banners", h.GetActiveBanners)
	r.Get("/flash-sales", h.GetActiveFlashSales)
	r.Get("/campaigns", h.GetActiveCampaigns)
	r.Post("/banners/{id}/click", h.TrackBannerClick)

	r.Group(func(protected chi.Router) {
		protected.Use(authMiddleware)

		protected.Post("/", h.CreateOrder)
		protected.Get("/customer", h.GetCustomerOrders)
		protected.Get("/merchant/{merchantId}", h.GetMerchantActiveOrders)
		protected.Get("/merchant/{merchantId}/all", h.GetMerchantAllOrders)
		protected.Get("/restaurant/{merchantId}", h.GetMerchantActiveOrders)
		protected.Get("/{id}", h.GetOrderByID)
		protected.Get("/{id}/invoice", h.GetOrderInvoice)
		protected.Put("/{id}/status", h.UpdateStatus)
		protected.Put("/{id}/cancel", h.CancelOrder)
		protected.Post("/{id}/reorder", h.Reorder)
		protected.Post("/{id}/tip", h.AddTip)
		protected.Post("/{id}/photo", h.UploadDeliveryPhoto)
		protected.Put("/{id}/staff-notes", h.UpdateStaffNotes)
		protected.Post("/reviews", h.CreateReview)

		protected.Post("/support-tickets", h.CreateSupportTicket)
		protected.Get("/support-tickets", h.GetCustomerTickets)
		protected.Get("/support-tickets/{id}", h.GetTicketByID)
		protected.Post("/refund-claims", h.CreateRefundClaim)

		// Admin-only management routes (strict role check to prevent IDOR / privilege escalation)
		protected.Group(func(adminOnly chi.Router) {
			adminOnly.Use(middleware.RequireRole("admin", "super_admin"))
			adminOnly.Post("/banners", h.CreateBanner)
			adminOnly.Put("/banners/{id}", h.UpdateBanner)
			adminOnly.Delete("/banners/{id}", h.DeleteBanner)
			adminOnly.Get("/support-tickets/all", h.GetAllTickets)
			adminOnly.Put("/support-tickets/{id}", h.UpdateTicket)
			adminOnly.Get("/refund-claims", h.GetRefundClaims)
			adminOnly.Put("/refund-claims/{id}", h.UpdateRefundClaim)
		})
	})
}

func (h *OrderHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Authentication required to place order")
		return
	}

	var req CreateOrderRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	orderRecord, err := h.service.CreateOrder(r.Context(), userID, &req, r.RemoteAddr, r.UserAgent())
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusCreated, "Order placed successfully", ToOrderResponse(orderRecord))
}

func (h *OrderHandler) GetOrderByID(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid order ID")
		return
	}

	orderRecord, err := h.service.GetOrderByID(r.Context(), id)
	if err != nil || orderRecord == nil {
		response.Error(w, http.StatusNotFound, "Order not found")
		return
	}

	if !h.canViewOrder(r, userID, orderRecord) {
		response.Error(w, http.StatusForbidden, "Access denied: you cannot view this order")
		return
	}

	response.Success(w, http.StatusOK, "Order details", ToOrderResponse(orderRecord))
}

func (h *OrderHandler) GetCustomerOrders(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var status *string
	if s := r.URL.Query().Get("status"); s != "" {
		status = &s
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	orders, err := h.service.GetCustomerOrders(r.Context(), userID, status, limit, offset)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Customer orders", ToOrderResponseList(orders))
}

func (h *OrderHandler) GetMerchantActiveOrders(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	merchantID, err := uuid.Parse(chi.URLParam(r, "merchantId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid merchant ID")
		return
	}
	if !h.service.CanAccessMerchant(r.Context(), userID, middleware.GetUserRole(r), merchantID) {
		response.Error(w, http.StatusForbidden, "Access denied: not authorized to view this restaurant's orders")
		return
	}

	orders, err := h.service.GetMerchantActiveOrders(r.Context(), merchantID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Active orders", ToOrderResponseList(orders))
}

func (h *OrderHandler) GetMerchantAllOrders(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	merchantID, err := uuid.Parse(chi.URLParam(r, "merchantId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid merchant ID")
		return
	}
	if !h.service.CanAccessMerchant(r.Context(), userID, middleware.GetUserRole(r), merchantID) {
		response.Error(w, http.StatusForbidden, "Access denied: not authorized to view this restaurant's orders")
		return
	}

	var status *string
	if s := r.URL.Query().Get("status"); s != "" {
		status = &s
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	orders, err := h.service.GetMerchantAllOrders(r.Context(), merchantID, status, limit, offset)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Merchant orders", ToOrderResponseList(orders))
}

func (h *OrderHandler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	orderID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid order ID")
		return
	}

	actorID := &userID

	var req UpdateOrderStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := h.service.CanUpdateOrderStatus(r.Context(), userID, middleware.GetUserRole(r), orderID, req.Status); err != nil {
		if strings.Contains(err.Error(), "unauthorized") {
			response.Error(w, http.StatusForbidden, err.Error())
			return
		}
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	existingOrder, _ := h.service.GetOrderByID(r.Context(), orderID)
	oldStatus := ""
	if existingOrder != nil {
		oldStatus = existingOrder.Status
	}

	if err := h.service.UpdateStatus(r.Context(), orderID, req.Status, actorID, req.Notes); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	if h.hub != nil {
		h.hub.BroadcastStatusChange(orderID, req.Status, oldStatus)
	}

	response.Success(w, http.StatusOK, "Order status updated", map[string]interface{}{
		"order_id": orderID,
		"status":   strings.ToLower(strings.TrimSpace(req.Status)),
	})
}

func (h *OrderHandler) UpdateStaffNotes(w http.ResponseWriter, r *http.Request) {
	orderID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid order ID")
		return
	}

	var req UpdateStaffNotesRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := h.service.UpdateStaffNotes(r.Context(), orderID, req.StaffNotes, req.CallStatus); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Staff notes updated", nil)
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
		"discount_amount": discount,
		"discount_type":   coupon.DiscountType,
	})
}

func (h *OrderHandler) CreateReview(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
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

func (h *OrderHandler) GetActiveBanners(w http.ResponseWriter, r *http.Request) {
	position := r.URL.Query().Get("position")
	banners, err := h.service.GetActiveBanners(r.Context(), position)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Active banners", banners)
}

func (h *OrderHandler) TrackBannerClick(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid banner ID")
		return
	}
	_ = h.service.TrackBannerClick(r.Context(), id)
	response.Success(w, http.StatusOK, "Click tracked", nil)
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
	response.Success(w, http.StatusCreated, "Banner created", banner)
}

func (h *OrderHandler) UpdateBanner(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid banner ID")
		return
	}
	var req UpdatePromoBannerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	banner, err := h.service.UpdateBanner(r.Context(), id, &req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Banner updated", banner)
}

func (h *OrderHandler) DeleteBanner(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid banner ID")
		return
	}
	if err := h.service.DeleteBanner(r.Context(), id); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Banner deleted", nil)
}

func (h *OrderHandler) GetActiveFlashSales(w http.ResponseWriter, r *http.Request) {
	sales, err := h.service.GetActiveFlashSales(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Active flash sales", sales)
}

func (h *OrderHandler) GetActiveCampaigns(w http.ResponseWriter, r *http.Request) {
	campaigns, err := h.service.GetActiveCampaigns(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Active campaigns", campaigns)
}

func (h *OrderHandler) CreateSupportTicket(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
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
	if userID == uuid.Nil {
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
	response.Success(w, http.StatusOK, "Support tickets", tickets)
}

func (h *OrderHandler) GetAllTickets(w http.ResponseWriter, r *http.Request) {
	var status *string
	if s := r.URL.Query().Get("status"); s != "" {
		status = &s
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
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid ticket ID")
		return
	}
	ticket, err := h.service.GetTicketByID(r.Context(), id)
	if err != nil || ticket == nil {
		response.Error(w, http.StatusNotFound, "Support ticket not found")
		return
	}
	response.Success(w, http.StatusOK, "Support ticket details", ticket)
}

func (h *OrderHandler) UpdateTicket(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid ticket ID")
		return
	}
	var req UpdateSupportTicketRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	ticket, err := h.service.UpdateTicket(r.Context(), id, &req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Ticket updated", ticket)
}

func (h *OrderHandler) CreateRefundClaim(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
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
	var status *string
	if s := r.URL.Query().Get("status"); s != "" {
		status = &s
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
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid refund claim ID")
		return
	}
	var req UpdateRefundClaimRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	claim, err := h.service.UpdateRefundClaim(r.Context(), id, &req, userID)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Refund claim updated", claim)
}

func (h *OrderHandler) CancelOrder(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid order ID")
		return
	}
	var req CancelOrderRequest
	_ = json.NewDecoder(r.Body).Decode(&req)

	role := middleware.GetUserRole(r)
	if err := h.service.CancelOrder(r.Context(), id, userID, role, req.Reason); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	if h.hub != nil {
		h.hub.BroadcastStatusChange(id, "cancelled", "")
	}
	response.Success(w, http.StatusOK, "Order cancelled successfully", map[string]string{"status": "cancelled"})
}

func (h *OrderHandler) AddTip(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid order ID")
		return
	}
	var req AddTipRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	updated, err := h.service.AddTip(r.Context(), id, userID, req.Tip)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Tip added successfully", ToOrderResponse(updated))
}

func (h *OrderHandler) UploadDeliveryPhoto(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid order ID")
		return
	}
	var req DeliveryPhotoRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.service.UploadDeliveryPhoto(r.Context(), id, userID, middleware.GetUserRole(r), req.PhotoURL); err != nil {
		if strings.Contains(err.Error(), "unauthorized") {
			response.Error(w, http.StatusForbidden, err.Error())
			return
		}
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Delivery proof photo saved", map[string]string{"delivery_photo_url": req.PhotoURL})
}

func (h *OrderHandler) Reorder(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid order ID")
		return
	}
	payload, err := h.service.GetReorderPayload(r.Context(), id, userID)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Reorder items ready", payload)
}
