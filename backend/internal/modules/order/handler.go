package order

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/modules/auth"
	"github.com/kazi/delivery-platform/internal/modules/tracking"
	"github.com/kazi/delivery-platform/internal/push"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/kazi/delivery-platform/internal/shared/validator"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type OrderHandler struct {
	service     OrderService
	hub         *tracking.Hub
	db          *gorm.DB
	rdb         *redis.Client
	authService auth.AuthService
	pusher      push.Sender
}

func NewOrderHandler(service OrderService, hub *tracking.Hub, db *gorm.DB, authService auth.AuthService) *OrderHandler {
	EnsureOrderChatSchema(db)
	return &OrderHandler{service: service, hub: hub, db: db, authService: authService}
}

func (h *OrderHandler) SetRedis(rdb *redis.Client) {
	h.rdb = rdb
}

func (h *OrderHandler) SetPusher(p push.Sender) {
	h.pusher = p
}

func (h *OrderHandler) RegisterRoutes(r chi.Router, authMiddleware, optionalAuthMiddleware func(http.Handler) http.Handler) {
	r.With(middleware.RateLimitMiddleware(h.rdb, "coupon_validate", 25, 10*time.Minute)).Post("/coupons/validate", h.ValidateCoupon)
	r.Get("/flash-sales", h.GetActiveFlashSales)
	r.Get("/campaigns", h.GetActiveCampaigns)

	// Public or Optional-Auth routes (supports both guest checkout & authenticated users)
	r.Group(func(pubOrAuth chi.Router) {
		pubOrAuth.Use(optionalAuthMiddleware)
		pubOrAuth.With(middleware.RateLimitMiddleware(h.rdb, "order_create", 20, 10*time.Minute)).Post("/", h.CreateOrder)
		pubOrAuth.Post("/quote", h.Quote)
		pubOrAuth.Get("/{id}", h.GetOrderByID)
	})

	r.Group(func(protected chi.Router) {
		protected.Use(authMiddleware)

		protected.Get("/customer", h.GetCustomerOrders)
		protected.Get("/merchant/{merchantId}", h.GetMerchantActiveOrders)
		protected.Get("/merchant/{merchantId}/all", h.GetMerchantAllOrders)
		protected.Get("/restaurant/{merchantId}", h.GetMerchantActiveOrders)
		protected.Get("/{id}/invoice", h.GetOrderInvoice)
		protected.Put("/{id}/status", h.UpdateStatus)
		protected.Put("/{id}/cancel", h.CancelOrder)
		protected.Post("/{id}/reorder", h.Reorder)
		protected.Post("/{id}/tip", h.AddTip)
		protected.Post("/{id}/photo", h.UploadDeliveryPhoto)
		protected.Get("/{id}/chat", h.ListOrderChatMessages)
		protected.Post("/{id}/chat", h.SendOrderChatMessage)
		protected.Post("/{id}/sos", h.TriggerOrderSOS)
		protected.Patch("/{id}/dropoff-mode", h.UpdateDropoffMode)
		protected.Post("/{id}/change-address", h.ChangeAddress)
		protected.Put("/{id}/staff-notes", h.UpdateStaffNotes)
		protected.Post("/reviews", h.CreateReview)

		// Order Substitutions / Negotiation
		protected.Post("/{id}/substitutions/propose", h.ProposeSubstitution)
		protected.Post("/{id}/substitutions/accept", h.AcceptSubstitution)
		protected.Post("/{id}/substitutions/customize", h.CustomizeSubstitution)
		protected.Post("/{id}/substitutions/confirm-counter", h.ConfirmCounterSubstitution)
		protected.Post("/{id}/substitutions/remove-item", h.RemoveItemSubstitution)
		protected.Get("/{id}/substitutions", h.GetOrderSubstitutions)

		// Delivery Time Control
		protected.Patch("/{id}/delivery-time", h.UpdateDeliveryTime)
		protected.Get("/{id}/delivery-time-logs", h.GetDeliveryTimeLogs)

		protected.Post("/support-tickets", h.CreateSupportTicket)
		protected.Get("/support-tickets", h.GetCustomerTickets)
		protected.Get("/support-tickets/{id}", h.GetTicketByID)
		protected.Post("/refund-claims", h.CreateRefundClaim)

		// Admin-only management routes (strict role check to prevent IDOR / privilege escalation)
		protected.Group(func(adminOnly chi.Router) {
			adminOnly.Use(middleware.RequireRole("admin", "super_admin"))
			adminOnly.Get("/support-tickets/all", h.GetAllTickets)
			adminOnly.Put("/support-tickets/{id}", h.UpdateTicket)
			adminOnly.Get("/refund-claims", h.GetRefundClaims)
			adminOnly.Put("/refund-claims/{id}", h.UpdateRefundClaim)
		})
	})
}

// TriggerOrderSOS triggers a customer SOS alert for an order and returns the 3 emergency numbers.
func (h *OrderHandler) TriggerOrderSOS(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	orderID := chi.URLParam(r, "id")
	var req TriggerCustomerSOSRequest
	_ = json.NewDecoder(r.Body).Decode(&req)
	if req.OrderID == "" {
		req.OrderID = orderID
	}
	sos, err := h.service.TriggerCustomerSOS(r.Context(), userID, &req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	var user models.User
	_ = h.db.WithContext(r.Context()).First(&user, "id = ?", userID).Error
	response.Success(w, http.StatusCreated, "SOS triggered — help is on the way", map[string]interface{}{
		"sos":               sos,
		"emergency_numbers": buildEmergencyNumbers(&user),
	})
}

func (h *OrderHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	var req CreateOrderRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	// Resolve MerchantSlug to MerchantID if needed
	if req.MerchantID == uuid.Nil && req.MerchantSlug != "" && h.db != nil {
		var m struct {
			ID uuid.UUID
		}
		if err := h.db.Table("merchants").Where("slug = ? OR LOWER(business_name) = LOWER(?)", req.MerchantSlug, strings.ToLower(req.MerchantSlug)).Select("id").First(&m).Error; err == nil && m.ID != uuid.Nil {
			req.MerchantID = m.ID
		}
	}
	if req.MerchantID == uuid.Nil {
		response.Error(w, http.StatusBadRequest, "Valid merchant is required")
		return
	}

	if orderFixRequiresRider(req.OrderType) {
		if strings.TrimSpace(req.DeliveryAddress) == "" {
			response.Error(w, http.StatusBadRequest, "Delivery address is required for delivery orders")
			return
		}
	}

	h.resolveItemRefs(&req)

	userID := middleware.GetUserID(r)
	var authResp *auth.AuthResponse

	// If unauthenticated guest checkout, create or link a guest customer account seamlessly
	if userID == uuid.Nil {
		// The phone number is unverified: a guest must never spend or borrow against its owner's account.
		if m := normalizePayMethod(req.PaymentMethod); m == PaymentMethodWallet || m == "bnpl" {
			response.Error(w, http.StatusUnauthorized, "Sign in to pay with wallet or pay later")
			return
		}
		cleanPhone := strings.TrimSpace(req.CustomerPhone)
		cleanName := strings.TrimSpace(req.CustomerName)
		if cleanPhone == "" {
			response.Error(w, http.StatusBadRequest, "Phone number is required for guest checkout")
			return
		}
		if cleanName == "" {
			cleanName = "Guest Customer"
		}

		if h.authService != nil {
			visitorIP := r.Header.Get("X-Forwarded-For")
			if visitorIP == "" {
				visitorIP = r.RemoteAddr
			}
			user, aResp, err := h.authService.GetOrCreateGuestUser(r.Context(), cleanPhone, cleanName, r.UserAgent(), visitorIP)
			if err != nil {
				response.Error(w, http.StatusInternalServerError, "Failed to create guest account: "+err.Error())
				return
			}
			userID = user.ID
			authResp = aResp
		} else {
			response.Error(w, http.StatusUnauthorized, "Authentication required to place order")
			return
		}
	}

	if req.IdempotencyKey == "" {
		req.IdempotencyKey = strings.TrimSpace(r.Header.Get("Idempotency-Key"))
	}
	if len(req.IdempotencyKey) > 128 {
		response.Error(w, http.StatusBadRequest, "Idempotency-Key must be at most 128 characters")
		return
	}

	// Phase 4 Allergen AI Guard enforcement when hard_block_allergens = true
	if h.db != nil && userID != uuid.Nil && len(req.Items) > 0 {
		var pref struct {
			AllergensJSON      string `gorm:"column:allergens_json"`
			HardBlockAllergens bool   `gorm:"column:hard_block_allergens"`
		}
		_ = h.db.WithContext(r.Context()).Raw(`
			SELECT COALESCE(allergen_tags, '[]'::jsonb)::text AS allergens_json,
			       COALESCE(hard_block_allergens, true) AS hard_block_allergens
			FROM user_food_preferences WHERE user_id = ? LIMIT 1`, userID,
		).Scan(&pref)
		var uTags []string
		_ = json.Unmarshal([]byte(pref.AllergensJSON), &uTags)
		if pref.HardBlockAllergens && len(uTags) > 0 {
			pids := make([]uuid.UUID, 0, len(req.Items))
			for _, it := range req.Items {
				if it.ProductID != uuid.Nil {
					pids = append(pids, it.ProductID)
				}
			}
			if len(pids) > 0 {
				var pRows []struct {
					Name          string `gorm:"column:name"`
					AllergensJSON string `gorm:"column:allergens_json"`
				}
				_ = h.db.WithContext(r.Context()).Raw(`
					SELECT name, COALESCE(array_to_json(allergens), '[]')::text AS allergens_json
					FROM products WHERE id IN ?`, pids,
				).Scan(&pRows)
				var blocked []string
				for _, p := range pRows {
					var pTags []string
					_ = json.Unmarshal([]byte(p.AllergensJSON), &pTags)
					for _, ut := range uTags {
						utLow := strings.ToLower(strings.TrimSpace(ut))
						for _, pt := range pTags {
							if strings.ToLower(strings.TrimSpace(pt)) == utLow {
								blocked = append(blocked, fmt.Sprintf("%s (%s)", p.Name, utLow))
								break
							}
						}
					}
				}
				if len(blocked) > 0 {
					response.Error(w, http.StatusConflict, "Allergen alert! Blocked by Allergen Guard: "+strings.Join(blocked, "; "))
					return
				}
			}
		}
	}

	visitorIP := r.Header.Get("X-Forwarded-For")
	if visitorIP == "" {
		visitorIP = r.RemoteAddr
	}

	orderRecord, err := h.service.CreateOrder(r.Context(), userID, &req, visitorIP, r.UserAgent())
	if err != nil {
		var dup *DuplicateOrderError
		if errors.As(err, &dup) {
			w.Header().Set("Idempotent-Replay", "true")
			resp := ToOrderResponse(dup.Order)
			if authResp != nil {
				resp.AccessToken = authResp.AccessToken
				resp.RefreshToken = authResp.RefreshToken
				resp.User = authResp.User
			}
			response.Success(w, http.StatusOK, "Order already placed", resp)
			return
		}
		status, msg := OrderErrorStatus(err)
		response.Error(w, status, msg)
		return
	}

	if h.db != nil && (strings.TrimSpace(req.TableNumber) != "" || strings.TrimSpace(req.CurbsideVehicle) != "") {
		_ = h.db.WithContext(r.Context()).Exec(`
			UPDATE orders
			SET table_number = COALESCE(NULLIF(?, ''), table_number),
			    curbside_vehicle = COALESCE(NULLIF(?, ''), curbside_vehicle)
			WHERE id = ?`,
			strings.TrimSpace(req.TableNumber), strings.TrimSpace(req.CurbsideVehicle), orderRecord.ID,
		).Error
		if tn := strings.TrimSpace(req.TableNumber); tn != "" {
			orderRecord.TableNumber = &tn
		}
		if cv := strings.TrimSpace(req.CurbsideVehicle); cv != "" {
			orderRecord.CurbsideVehicle = &cv
		}
	}

	resp := ToOrderResponse(orderRecord)
	if authResp != nil {
		resp.AccessToken = authResp.AccessToken
		resp.RefreshToken = authResp.RefreshToken
		resp.User = authResp.User
	}
	etaView := []OrderResponse{*resp}
	h.service.DecorateCustomerETA(r.Context(), etaView)
	resp.PrepTimeMinutes, resp.EtaExtraMinutes = etaView[0].PrepTimeMinutes, etaView[0].EtaExtraMinutes

	response.Success(w, http.StatusCreated, "Order placed successfully", resp)
}

func (h *OrderHandler) GetOrderByID(w http.ResponseWriter, r *http.Request) {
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

	userID := middleware.GetUserID(r)
	if userID != uuid.Nil {
		if !h.canViewOrder(r, userID, orderRecord) {
			response.Error(w, http.StatusForbidden, "Access denied: you cannot view this order")
			return
		}
	}
	// For guest tracking (userID == uuid.Nil), the unguessable 128-bit UUIDv4 acts as a capability token

	one := []OrderResponse{*ToOrderResponse(orderRecord)}
	EnrichOrderGeo(r.Context(), h.db, one)
	EnrichOrderRider(r.Context(), h.db, one, userID != uuid.Nil)
	EnrichOrderItemImages(r.Context(), h.db, one)
	h.service.DecorateCustomerETA(r.Context(), one)
	response.Success(w, http.StatusOK, "Order details", &one[0])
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
		orderFixListError(w, err)
		return
	}

	custList := ToOrderResponseList(orders)
	EnrichOrderItemImages(r.Context(), h.db, custList)
	h.service.DecorateCustomerETA(r.Context(), custList)
	response.Success(w, http.StatusOK, "Customer orders", custList)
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
		orderFixListError(w, err)
		return
	}

	list := ToOrderResponseList(orders)
	EnrichOrderGeo(r.Context(), h.db, list)
	EnrichOrderItemImages(r.Context(), h.db, list)
	h.service.DecorateMerchantOrders(r.Context(), orders, list)
	response.Success(w, http.StatusOK, "Active orders", list)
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
		orderFixListError(w, err)
		return
	}

	list := ToOrderResponseList(orders)
	EnrichOrderGeo(r.Context(), h.db, list)
	EnrichOrderItemImages(r.Context(), h.db, list)
	h.service.DecorateMerchantOrders(r.Context(), orders, list)
	response.Success(w, http.StatusOK, "Merchant orders", list)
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
		if errors.Is(err, ErrAwaitingPayment) {
			response.Error(w, http.StatusConflict, err.Error(), map[string]interface{}{"code": "awaiting_payment"})
			return
		}
		if strings.Contains(err.Error(), "unauthorized") {
			response.Error(w, http.StatusForbidden, err.Error())
			return
		}
		status, msg := OrderErrorStatus(err)
		response.Error(w, status, msg)
		return
	}

	existingOrder, _ := h.service.GetOrderByID(r.Context(), orderID)
	oldStatus := ""
	if existingOrder != nil {
		oldStatus = existingOrder.Status
	}

	if err := h.service.UpdateStatus(r.Context(), orderID, req.Status, actorID, req.Notes); err != nil {
		status, msg := OrderErrorStatus(err)
		response.Error(w, status, msg)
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

	userID := middleware.GetUserID(r)
	role := middleware.GetUserRole(r)
	if role != "admin" && role != "super_admin" {
		ord, findErr := h.service.GetOrderByID(r.Context(), orderID)
		if findErr != nil || ord == nil {
			response.Error(w, http.StatusNotFound, "Order not found")
			return
		}
		var allowed bool
		if h.db != nil {
			_ = h.db.WithContext(r.Context()).Raw(`
				SELECT EXISTS(
					SELECT 1 FROM merchants WHERE id = ? AND user_id = ? AND deleted_at IS NULL
					UNION
					SELECT 1 FROM merchant_staff WHERE merchant_id = ? AND user_id = ? AND is_active = true AND status = 'active'
				)`, ord.MerchantID, userID, ord.MerchantID, userID).Scan(&allowed).Error
		}
		if !allowed {
			response.Error(w, http.StatusForbidden, "Forbidden: only admins or owning store staff can update staff notes")
			return
		}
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

	if fieldErrs := validateReviewRequest(&req); len(fieldErrs) > 0 {
		response.Error(w, http.StatusUnprocessableEntity, "Validation failed", fieldErrs)
		return
	}

	review, err := h.service.CreateReview(r.Context(), userID, &req)
	if err != nil {
		status, msg := OrderErrorStatus(err)
		response.Error(w, status, msg)
		return
	}

	response.Success(w, http.StatusCreated, "Review submitted successfully", review)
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
	actorID := middleware.GetUserID(r)
	role := middleware.GetUserRole(r)
	if ticket.UserID != actorID && role != "admin" && role != "super_admin" {
		response.Error(w, http.StatusForbidden, "Forbidden: you cannot view this support ticket")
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
		status, msg := OrderErrorStatus(err)
		response.Error(w, status, msg)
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

func (h *OrderHandler) UpdateDropoffMode(w http.ResponseWriter, r *http.Request) {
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
	var req UpdateDropoffModeRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	mode, err := h.service.UpdateDropoffMode(r.Context(), id, userID, middleware.GetUserRole(r), req.DropoffMode)
	if err != nil {
		if strings.Contains(err.Error(), "unauthorized") {
			response.Error(w, http.StatusForbidden, err.Error())
			return
		}
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if h.hub != nil {
		h.hub.BroadcastOrderEvent(id, "DROPOFF_MODE_UPDATED", "Dropoff preference updated", map[string]string{"dropoff_mode": mode})
	}
	response.Success(w, http.StatusOK, "Dropoff preference updated", map[string]string{"dropoff_mode": mode})
}

func (h *OrderHandler) ChangeAddress(w http.ResponseWriter, r *http.Request) {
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
	var req ChangeAddressRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	resp, err := h.service.ChangeAddress(r.Context(), id, userID, middleware.GetUserRole(r), req)
	if err != nil {
		if strings.Contains(err.Error(), "unauthorized") {
			response.Error(w, http.StatusForbidden, err.Error())
			return
		}
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if h.hub != nil {
		h.hub.BroadcastOrderEvent(id, "DELIVERY_ADDRESS_CHANGED", "Delivery address updated", resp)
	}
	response.Success(w, http.StatusOK, "Delivery address updated", resp)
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

// resolveItemRefs maps ProductRef / ItemName hints to product IDs (shared by order creation and quotes).
func (h *OrderHandler) resolveItemRefs(req *CreateOrderRequest) {
	for idx := range req.Items {
		if req.Items[idx].ProductID == uuid.Nil && h.db != nil {
			var p struct {
				ID uuid.UUID
			}
			if req.Items[idx].ProductRef != "" {
				_ = h.db.Table("products").Where("(id::text = ? OR slug = ? OR LOWER(name) = LOWER(?)) AND merchant_id = ?", req.Items[idx].ProductRef, req.Items[idx].ProductRef, strings.ToLower(req.Items[idx].ProductRef), req.MerchantID).Select("id").First(&p).Error
			}
			if p.ID == uuid.Nil && req.Items[idx].ItemName != "" {
				_ = h.db.Table("products").Where("LOWER(name) = LOWER(?) AND merchant_id = ?", strings.ToLower(req.Items[idx].ItemName), req.MerchantID).Select("id").First(&p).Error
			}
			if p.ID != uuid.Nil {
				req.Items[idx].ProductID = p.ID
			} else {
				// Fallback: look for first available product in this merchant
				var anyProd struct{ ID uuid.UUID }
				_ = h.db.Table("products").Where("merchant_id = ? AND is_available = true", req.MerchantID).Select("id").First(&anyProd).Error
				if anyProd.ID != uuid.Nil {
					req.Items[idx].ProductID = anyProd.ID
				}
			}
		}
	}

}

// Quote previews the price of a cart (POST /orders/quote). It creates nothing.
func (h *OrderHandler) Quote(w http.ResponseWriter, r *http.Request) {
	var req CreateOrderRequest
	r.Body = http.MaxBytesReader(w, r.Body, 256<<10)
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if req.MerchantID == uuid.Nil && req.MerchantSlug != "" && h.db != nil {
		var m struct{ ID uuid.UUID }
		if err := h.db.Table("merchants").Where("slug = ? OR LOWER(business_name) = LOWER(?)", req.MerchantSlug, strings.ToLower(req.MerchantSlug)).Select("id").First(&m).Error; err == nil && m.ID != uuid.Nil {
			req.MerchantID = m.ID
		}
	}
	if req.MerchantID == uuid.Nil {
		response.Error(w, http.StatusBadRequest, "Valid merchant is required")
		return
	}
	if len(req.Items) == 0 || len(req.Items) > maxQuoteItems {
		response.Error(w, http.StatusBadRequest, "The cart must contain between 1 and 100 items")
		return
	}
	h.resolveItemRefs(&req)

	quote, err := h.service.QuoteOrder(r.Context(), middleware.GetUserID(r), &req)
	if err != nil {
		status, msg := OrderErrorStatus(err)
		response.Error(w, status, msg)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	response.Success(w, http.StatusOK, "Quote", quote)
}

func (h *OrderHandler) ProposeSubstitution(w http.ResponseWriter, r *http.Request) {
	orderID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid order ID")
		return
	}

	var req ProposeSubstitutionRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	callerID := middleware.GetUserID(r)
	callerRole := middleware.GetUserRole(r)

	sub, err := h.service.ProposeSubstitution(r.Context(), orderID, callerID, callerRole, &req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	// Broadcast real-time event to order subscribers (including customer)
	if h.hub != nil {
		h.hub.BroadcastOrderEvent(orderID, "SUBSTITUTION_PROPOSED", "Substitute product offer sent", sub)
		h.hub.BroadcastStatusChange(orderID, StatusNegotiating, StatusPending)
	}

	response.Success(w, http.StatusOK, "Substitution proposal sent successfully", sub)
}

func (h *OrderHandler) AcceptSubstitution(w http.ResponseWriter, r *http.Request) {
	orderID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid order ID")
		return
	}

	var req RespondSubstitutionRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	customerID := middleware.GetUserID(r)
	order, err := h.service.AcceptSubstitution(r.Context(), orderID, customerID, req.SubstitutionID)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	orderResp := ToOrderResponse(order)
	if h.hub != nil {
		h.hub.BroadcastOrderEvent(orderID, "SUBSTITUTION_ACCEPTED", "Customer accepted the offer", orderResp)
		h.hub.BroadcastStatusChange(orderID, StatusConfirmed, StatusNegotiating)
	}

	response.Success(w, http.StatusOK, "Substitution accepted", orderResp)
}

func (h *OrderHandler) CustomizeSubstitution(w http.ResponseWriter, r *http.Request) {
	orderID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid order ID")
		return
	}

	var req CustomizeSubstitutionRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	customerID := middleware.GetUserID(r)
	sub, err := h.service.CustomizeSubstitution(r.Context(), orderID, customerID, &req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	if h.hub != nil {
		h.hub.BroadcastOrderEvent(orderID, "SUBSTITUTION_COUNTERED", "Customer selected a preferred item", sub)
	}

	response.Success(w, http.StatusOK, "Custom substitution proposed to merchant", sub)
}

func (h *OrderHandler) ConfirmCounterSubstitution(w http.ResponseWriter, r *http.Request) {
	orderID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid order ID")
		return
	}

	var req RespondSubstitutionRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	callerID := middleware.GetUserID(r)
	// Find merchant ID for caller
	var merchant models.Merchant
	if err := h.db.WithContext(r.Context()).Select("id").First(&merchant, "user_id = ?", callerID).Error; err != nil {
		response.Error(w, http.StatusForbidden, "Merchant account not found")
		return
	}

	order, err := h.service.ConfirmCounterSubstitution(r.Context(), orderID, merchant.ID, req.SubstitutionID)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	orderResp := ToOrderResponse(order)
	if h.hub != nil {
		h.hub.BroadcastOrderEvent(orderID, "SUBSTITUTION_COUNTER_CONFIRMED", "Merchant confirmed customer substitute", orderResp)
		h.hub.BroadcastStatusChange(orderID, StatusConfirmed, StatusNegotiating)
	}

	response.Success(w, http.StatusOK, "Counter substitution confirmed", orderResp)
}

func (h *OrderHandler) RemoveItemSubstitution(w http.ResponseWriter, r *http.Request) {
	orderID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid order ID")
		return
	}

	var req RespondSubstitutionRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	customerID := middleware.GetUserID(r)
	order, err := h.service.RemoveItemSubstitution(r.Context(), orderID, customerID, req.SubstitutionID)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	orderResp := ToOrderResponse(order)
	if h.hub != nil {
		h.hub.BroadcastOrderEvent(orderID, "SUBSTITUTION_ITEM_REMOVED", "Unavailable item removed", orderResp)
		h.hub.BroadcastStatusChange(orderID, order.Status, StatusNegotiating)
	}

	response.Success(w, http.StatusOK, "Item removed from order", orderResp)
}

func (h *OrderHandler) GetOrderSubstitutions(w http.ResponseWriter, r *http.Request) {
	orderID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid order ID")
		return
	}
	ord, err := h.service.GetOrderByID(r.Context(), orderID)
	if err != nil || ord == nil {
		response.Error(w, http.StatusNotFound, "Order not found")
		return
	}
	if !h.canViewOrder(r, middleware.GetUserID(r), ord) {
		response.Error(w, http.StatusForbidden, "Forbidden: you cannot view substitutions for this order")
		return
	}

	subs, err := h.service.GetOrderSubstitutions(r.Context(), orderID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Order substitutions retrieved", subs)
}

// ─── Delivery Time Control Handlers ───────────────────────────────

func (h *OrderHandler) UpdateDeliveryTime(w http.ResponseWriter, r *http.Request) {
	orderID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid order ID")
		return
	}

	actorID := middleware.GetUserID(r)
	if actorID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	actorRole := middleware.GetUserRole(r)

	// Only assigned rider, admin, or super_admin can change delivery time
	if actorRole != "rider" && actorRole != "driver" && actorRole != "admin" && actorRole != "super_admin" {
		response.Error(w, http.StatusForbidden, "only riders and admins can update delivery time")
		return
	}
	if actorRole != "admin" && actorRole != "super_admin" {
		ord, findErr := h.service.GetOrderByID(r.Context(), orderID)
		if findErr != nil || ord == nil {
			response.Error(w, http.StatusNotFound, "order not found")
			return
		}
		var drv struct{ ID uuid.UUID }
		if h.db == nil || h.db.WithContext(r.Context()).Table("drivers").
			Select("id").Where("user_id = ? AND deleted_at IS NULL", actorID).Take(&drv).Error != nil ||
			ord.DriverID == nil || *ord.DriverID != drv.ID {
			response.Error(w, http.StatusForbidden, "only the assigned rider can extend this order's delivery time")
			return
		}
	}

	var req UpdateDeliveryTimeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.ExtraMinutes < 5 || req.ExtraMinutes > 120 {
		response.Error(w, http.StatusBadRequest, "extra_minutes must be between 5 and 120")
		return
	}
	if strings.TrimSpace(req.Reason) == "" {
		response.Error(w, http.StatusBadRequest, "reason is required")
		return
	}

	ext, err := h.service.UpdateDeliveryTime(r.Context(), orderID, actorID, actorRole, &req)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	resp := DeliveryTimeLogResponse{
		ID:                 ext.ID.String(),
		OrderID:            ext.OrderID.String(),
		ExtraMinutes:       ext.ExtraMinutes,
		Reason:             ext.Reason,
		Status:             ext.Status,
		PreviousETAMinutes: ext.PreviousETAMinutes,
		NewETAMinutes:      ext.NewETAMinutes,
		CreatedAt:          ext.CreatedAt.Format(time.RFC3339),
	}
	if ext.DriverID != nil {
		d := ext.DriverID.String()
		resp.DriverID = &d
	}
	if ext.AdminID != nil {
		a := ext.AdminID.String()
		resp.AdminID = &a
	}
	resp.AdminNotes = ext.AdminNotes

	response.Success(w, http.StatusOK, "Delivery time updated", resp)
}

func (h *OrderHandler) GetDeliveryTimeLogs(w http.ResponseWriter, r *http.Request) {
	orderID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid order ID")
		return
	}
	ord, err := h.service.GetOrderByID(r.Context(), orderID)
	if err != nil || ord == nil {
		response.Error(w, http.StatusNotFound, "order not found")
		return
	}
	if !h.canViewOrder(r, middleware.GetUserID(r), ord) {
		response.Error(w, http.StatusForbidden, "Forbidden: you cannot view delivery time logs for this order")
		return
	}

	logs, err := h.service.GetDeliveryTimeLogs(r.Context(), orderID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	var result []DeliveryTimeLogResponse
	for _, l := range logs {
		item := DeliveryTimeLogResponse{
			ID:                 l.ID.String(),
			OrderID:            l.OrderID.String(),
			ExtraMinutes:       l.ExtraMinutes,
			Reason:             l.Reason,
			Status:             l.Status,
			PreviousETAMinutes: l.PreviousETAMinutes,
			NewETAMinutes:      l.NewETAMinutes,
			CreatedAt:          l.CreatedAt.Format(time.RFC3339),
		}
		if l.DriverID != nil {
			d := l.DriverID.String()
			item.DriverID = &d
		}
		if l.AdminID != nil {
			a := l.AdminID.String()
			item.AdminID = &a
		}
		item.AdminNotes = l.AdminNotes
		result = append(result, item)
	}

	response.Success(w, http.StatusOK, "Delivery time logs", result)
}
