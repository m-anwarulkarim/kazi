package admin

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/email"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/kazi/delivery-platform/internal/shared/validator"
	"github.com/kazi/delivery-platform/internal/storage"
	"gorm.io/gorm"
)

type AdminHandler struct {
	service  AdminService
	s3Client *storage.S3Client
	mailer   email.Mailer
}

func NewAdminHandler(service AdminService, s3Client *storage.S3Client) *AdminHandler {
	return &AdminHandler{service: service, s3Client: s3Client}
}

func (h *AdminHandler) SetMailer(mailer email.Mailer) {
	h.mailer = mailer
}

func (h *AdminHandler) RegisterRoutes(r chi.Router, authMiddleware func(http.Handler) http.Handler) {
	r.Group(func(r chi.Router) {
		r.Use(authMiddleware)
		r.Use(middleware.RequireRole("admin", "super_admin"))
		r.Use(func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				ctx := WithClientIP(req.Context(), middleware.ExtractClientIP(req))
				next.ServeHTTP(w, req.WithContext(ctx))
			})
		})

		r.Get("/overview", h.GetOverview)

		r.Get("/orders", h.GetOrders)
		r.Get("/orders/{id}", h.GetOrderDetail)
		r.Put("/orders/{id}/status", h.UpdateOrderStatus)
		r.Put("/orders/{id}/payment-status", h.UpdatePaymentStatus)
		r.Put("/orders/{id}/call-status", h.UpdateCallStatus)
		r.Post("/orders/{id}/book-courier", h.BookCourier)

		r.Get("/courier/consignments", h.GetConsignments)
		r.Put("/courier/consignments/{id}/status", h.UpdateConsignmentStatus)
		r.Get("/courier/eligible-orders", h.GetEligibleCourierOrders)
		r.Post("/courier/sync", h.SyncConsignments)
		r.Post("/courier/test", h.TestCourierConnection)
		r.Get("/courier/settings", h.GetCourierSettings)
		r.Put("/courier/settings", h.SaveCourierSettings)

		r.Get("/email/settings", h.GetEmailSettings)
		r.Put("/email/settings", h.SaveEmailSettings)
		r.Post("/email/test", h.SendTestEmail)

		r.Get("/catalog/products", h.GetProducts)
		r.Get("/catalog/products/{id}", h.GetProductByID)
		r.Post("/catalog/products", h.CreateProduct)
		r.Put("/catalog/products/{id}", h.UpdateProduct)
		r.Put("/catalog/products/{id}/availability", h.ToggleProductAvailability)
		r.Delete("/catalog/products/{id}", h.DeleteProduct)

		r.Get("/catalog/categories", h.GetCategories)
		r.Get("/catalog/categories/{id}", h.GetCategoryByID)
		r.Post("/catalog/categories", h.CreateCategory)
		r.Put("/catalog/categories/{id}", h.UpdateCategory)
		r.Put("/catalog/categories/{id}/status", h.ToggleCategoryStatus)
		r.Delete("/catalog/categories/{id}", h.DeleteCategory)

		r.Get("/catalog/global-categories", h.GetGlobalCategories)
		r.Post("/catalog/global-categories", h.CreateGlobalCategory)
		r.Put("/catalog/global-categories/{id}", h.UpdateGlobalCategory)
		r.Put("/catalog/global-categories/{id}/status", h.ToggleGlobalCategoryStatus)
		r.Delete("/catalog/global-categories/{id}", h.DeleteGlobalCategory)

		r.Get("/security/blocked-ips", h.GetBlockedIPs)
		r.Get("/security/stats", h.GetSecurityStats)
		r.Get("/security/check-ip", h.CheckIPStatus)
		r.Get("/security/suspicious-ips", h.GetSuspiciousIPs)
		r.Post("/security/blocked-ips", h.AddBlockedIP)
		r.Delete("/security/blocked-ips/by-ip", h.RemoveBlockedIPByAddress)
		r.Delete("/security/blocked-ips/{id}", h.RemoveBlockedIP)

		r.Get("/activities", h.GetActivities)

		r.Get("/visitors/stats", h.GetVisitorStats)
		r.Get("/visitors/logs", h.GetVisitorLogs)

		r.Get("/bots/stats", h.GetBotMetrics)
		r.Get("/bots/logs", h.GetBotLogs)
		r.Get("/bots/policies", h.GetBotPolicies)
		r.Put("/bots/policies/{key}", h.UpdateBotPolicy)
		r.Post("/bots/clear", h.ClearBotLogs)

		r.Get("/fleet/drivers", h.GetLiveDrivers)
		r.Get("/stores", h.GetStores)
		r.Post("/stores", h.CreateStore)
		r.Put("/stores/{id}", h.UpdateStore)
		r.Put("/stores/{id}/status", h.UpdateStoreStatus)
		r.Delete("/stores/{id}", h.DeleteStore)
		r.Get("/customers", h.GetCustomers)

		r.Get("/gallery", h.GetGalleryMedia)
		r.Get("/gallery/stats", h.GetGalleryStats)
		r.Post("/gallery/upload", h.UploadGalleryMedia)
		r.Post("/gallery/sync", h.SyncExistingMedia)
		r.Delete("/gallery/{id}", h.DeleteGalleryMedia)
	})
}

func (h *AdminHandler) GetOverview(w http.ResponseWriter, r *http.Request) {
	data, err := h.service.GetOverview(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load admin overview", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Admin overview loaded successfully", data)
}

func (h *AdminHandler) GetOrders(w http.ResponseWriter, r *http.Request) {
	qs := r.URL.Query()
	q := OrderListQuery{
		Status:        qs.Get("status"),
		Search:        qs.Get("search"),
		PaymentMethod: qs.Get("payment_method"),
		PaymentStatus: qs.Get("payment_status"),
		MerchantID:    qs.Get("merchant_id"),
		DateFrom:      qs.Get("date_from"),
		DateTo:        qs.Get("date_to"),
	}
	if p, err := strconv.Atoi(qs.Get("page")); err == nil {
		q.Page = p
	}
	if l, err := strconv.Atoi(qs.Get("limit")); err == nil {
		q.Limit = l
	}

	data, err := h.service.GetOrders(r.Context(), q)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to fetch orders", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Orders retrieved", data)
}

func (h *AdminHandler) GetOrderDetail(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid order ID")
		return
	}
	data, err := h.service.GetOrderDetail(r.Context(), id)
	if err != nil {
		response.Error(w, http.StatusNotFound, "Order not found", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Order detail retrieved", data)
}

func (h *AdminHandler) UpdateOrderStatus(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid order ID")
		return
	}
	var req UpdateOrderStatusRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.service.UpdateOrderStatus(r.Context(), id, &req); err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to update status", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Order status updated successfully", nil)
}

func (h *AdminHandler) UpdatePaymentStatus(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid order ID")
		return
	}
	var req UpdatePaymentStatusRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.service.UpdatePaymentStatus(r.Context(), id, &req); err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to update payment status", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Payment status updated successfully", nil)
}

func (h *AdminHandler) UpdateCallStatus(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid order ID")
		return
	}
	var req UpdateCallStatusRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.service.UpdateCallStatus(r.Context(), id, &req); err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to update call notes", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Call status and notes updated", nil)
}

func (h *AdminHandler) BookCourier(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid order ID")
		return
	}
	var req BookCourierRequest
	_ = validator.DecodeAndValidate(r.Body, &req)

	consignment, err := h.service.BookSteadfastCourier(r.Context(), id, &req)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Courier booking failed", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Steadfast 3PL consignment booked successfully", consignment)
}

func (h *AdminHandler) GetConsignments(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	q := ConsignmentListQuery{
		Status:   r.URL.Query().Get("status"),
		Provider: r.URL.Query().Get("provider"),
		Search:   r.URL.Query().Get("search"),
		Page:     page,
		Limit:    limit,
	}
	data, err := h.service.GetConsignmentsEnriched(r.Context(), q)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to fetch consignments", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Consignments retrieved", data)
}

func (h *AdminHandler) SyncConsignments(w http.ResponseWriter, r *http.Request) {
	var req CourierSyncRequest
	_ = json.NewDecoder(r.Body).Decode(&req)
	res, err := h.service.SyncConsignmentsDetailed(r.Context(), req.SimulateAdvance)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to sync with 3PL API", err.Error())
		return
	}
	response.Success(w, http.StatusOK, res.Message, res)
}

func (h *AdminHandler) TestCourierConnection(w http.ResponseWriter, r *http.Request) {
	res, err := h.service.TestCourierConnection(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to test courier connection", err.Error())
		return
	}
	response.Success(w, http.StatusOK, res.Message, res)
}

func (h *AdminHandler) UpdateConsignmentStatus(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid consignment ID")
		return
	}
	var req UpdateConsignmentStatusRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	updated, err := h.service.UpdateConsignmentStatus(r.Context(), id, &req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Failed to update consignment status", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Consignment status updated", updated)
}

func (h *AdminHandler) GetEligibleCourierOrders(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	orders, err := h.service.GetEligibleOrdersForCourier(r.Context(), limit)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to fetch eligible orders", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Eligible orders retrieved", orders)
}

func (h *AdminHandler) HandleCourierWebhook(w http.ResponseWriter, r *http.Request) {
	provider := chi.URLParam(r, "provider")
	var payload CourierWebhookPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid webhook payload")
		return
	}
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		authHeader = r.Header.Get("X-Webhook-Secret")
	}
	updated, err := h.service.ProcessCourierWebhook(r.Context(), provider, authHeader, &payload)
	if err != nil {
		statusCode := http.StatusBadRequest
		if strings.Contains(strings.ToLower(err.Error()), "unauthorized") {
			statusCode = http.StatusUnauthorized
		} else if strings.Contains(strings.ToLower(err.Error()), "not found") {
			statusCode = http.StatusNotFound
		}
		response.Error(w, statusCode, "Webhook processing failed", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Courier webhook processed", updated)
}

func (h *AdminHandler) GetCourierSettings(w http.ResponseWriter, r *http.Request) {
	settings, err := h.service.GetCourierSettings(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to get settings", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Courier settings retrieved", settings)
}

func (h *AdminHandler) SaveCourierSettings(w http.ResponseWriter, r *http.Request) {
	var req CourierSettingsInput
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.service.SaveCourierSettings(r.Context(), &req); err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to save settings", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Courier configuration saved successfully", nil)
}

func (h *AdminHandler) GetProducts(w http.ResponseWriter, r *http.Request) {
	merchantID := uuid.Nil
	if s := r.URL.Query().Get("merchant_id"); s != "" {
		if parsed, err := uuid.Parse(s); err == nil {
			merchantID = parsed
		}
	}
	items, err := h.service.GetProducts(r.Context(), merchantID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to fetch products", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Products retrieved", items)
}

func (h *AdminHandler) GetProductByID(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid product ID")
		return
	}
	item, err := h.service.GetProductByID(r.Context(), id)
	if err != nil {
		response.Error(w, http.StatusNotFound, "Product not found", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Product details retrieved", item)
}

func (h *AdminHandler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	var req ProductFormInput
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	item, err := h.service.CreateProduct(r.Context(), &req)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to create product", err.Error())
		return
	}
	response.Success(w, http.StatusCreated, "Product created successfully", item)
}

func (h *AdminHandler) UpdateProduct(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid product ID")
		return
	}
	var req ProductFormInput
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	item, err := h.service.UpdateProduct(r.Context(), id, &req)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to update product", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Product updated successfully", item)
}

func (h *AdminHandler) ToggleProductAvailability(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid product ID")
		return
	}
	item, err := h.service.ToggleProductAvailability(r.Context(), id)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to toggle product availability", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Product availability updated", item)
}

func (h *AdminHandler) DeleteProduct(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid product ID")
		return
	}
	if err := h.service.DeleteProduct(r.Context(), id); err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to delete product", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Product deleted successfully", nil)
}

func (h *AdminHandler) GetCategories(w http.ResponseWriter, r *http.Request) {
	merchantID := uuid.Nil
	if s := r.URL.Query().Get("merchant_id"); s != "" {
		if parsed, err := uuid.Parse(s); err == nil {
			merchantID = parsed
		}
	}
	cats, err := h.service.GetCategories(r.Context(), merchantID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to fetch categories", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Categories retrieved", cats)
}

func (h *AdminHandler) CreateCategory(w http.ResponseWriter, r *http.Request) {
	var req CategoryFormInput
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	cat, err := h.service.CreateCategory(r.Context(), &req)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to create category", err.Error())
		return
	}
	response.Success(w, http.StatusCreated, "Category created successfully", cat)
}

func (h *AdminHandler) GetCategoryByID(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid category ID")
		return
	}
	cat, err := h.service.GetCategoryByID(r.Context(), id)
	if err != nil {
		response.Error(w, http.StatusNotFound, "Category not found", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Category fetched successfully", cat)
}

func (h *AdminHandler) UpdateCategory(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid category ID")
		return
	}
	var req CategoryFormInput
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	cat, err := h.service.UpdateCategory(r.Context(), id, &req)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to update category", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Category updated successfully", cat)
}

func (h *AdminHandler) ToggleCategoryStatus(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid category ID")
		return
	}
	cat, err := h.service.ToggleCategoryStatus(r.Context(), id)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to toggle category status", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Category status updated", cat)
}

func (h *AdminHandler) DeleteCategory(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid category ID")
		return
	}
	if err := h.service.DeleteCategory(r.Context(), id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Error(w, http.StatusNotFound, "Category not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Failed to delete category", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Category deleted successfully", nil)
}

func (h *AdminHandler) GetGlobalCategories(w http.ResponseWriter, r *http.Request) {
	items, err := h.service.GetGlobalCategories(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to fetch global categories", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Global categories retrieved", items)
}

func (h *AdminHandler) CreateGlobalCategory(w http.ResponseWriter, r *http.Request) {
	var req GlobalCategoryFormInput
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	item, err := h.service.CreateGlobalCategory(r.Context(), &req)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to create global category", err.Error())
		return
	}
	response.Success(w, http.StatusCreated, "Global category created successfully", item)
}

func (h *AdminHandler) UpdateGlobalCategory(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid global category ID")
		return
	}
	var req GlobalCategoryFormInput
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	item, err := h.service.UpdateGlobalCategory(r.Context(), id, &req)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Error(w, http.StatusNotFound, "Global category not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Failed to update global category", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Global category updated successfully", item)
}

func (h *AdminHandler) ToggleGlobalCategoryStatus(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid global category ID")
		return
	}
	item, err := h.service.ToggleGlobalCategoryStatus(r.Context(), id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Error(w, http.StatusNotFound, "Global category not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Failed to toggle global category status", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Global category status updated", item)
}

func (h *AdminHandler) DeleteGlobalCategory(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid global category ID")
		return
	}
	if err := h.service.DeleteGlobalCategory(r.Context(), id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Error(w, http.StatusNotFound, "Global category not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Failed to delete global category", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Global category deleted successfully", nil)
}

func (h *AdminHandler) GetBlockedIPs(w http.ResponseWriter, r *http.Request) {
	list, err := h.service.GetBlockedIPList(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to fetch blocked IPs", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Blocked IPs retrieved", list)
}

func (h *AdminHandler) GetSecurityStats(w http.ResponseWriter, r *http.Request) {
	stats, err := h.service.GetSecurityStats(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to fetch security stats", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Security stats retrieved", stats)
}

func (h *AdminHandler) CheckIPStatus(w http.ResponseWriter, r *http.Request) {
	ip := r.URL.Query().Get("ip")
	if ip == "" {
		response.Error(w, http.StatusBadRequest, "Missing IP query parameter")
		return
	}
	res, err := h.service.CheckIPStatus(r.Context(), ip)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to check IP", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "IP status checked", res)
}

func (h *AdminHandler) GetSuspiciousIPs(w http.ResponseWriter, r *http.Request) {
	limit := 6
	if l, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil && l > 0 {
		limit = l
	}
	candidates, err := h.service.GetSuspiciousIPCandidates(r.Context(), limit)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to fetch suspicious IPs", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Suspicious IPs retrieved", candidates)
}

func (h *AdminHandler) AddBlockedIP(w http.ResponseWriter, r *http.Request) {
	var req BlockIPInput
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	adminID := middleware.GetUserID(r)
	if adminID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	if err := h.service.AddBlockedIP(r.Context(), &req, adminID); err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to block IP", err.Error())
		return
	}
	response.Success(w, http.StatusCreated, "IP successfully blocked and blacklisted", nil)
}

func (h *AdminHandler) RemoveBlockedIP(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid ID")
		return
	}
	if err := h.service.RemoveBlockedIP(r.Context(), id); err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to unblock IP", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "IP unblocked successfully", nil)
}

func (h *AdminHandler) RemoveBlockedIPByAddress(w http.ResponseWriter, r *http.Request) {
	ip := strings.TrimSpace(r.URL.Query().Get("ip"))
	if ip == "" {
		response.Error(w, http.StatusBadRequest, "IP query parameter is required")
		return
	}
	if err := h.service.RemoveBlockedIPByAddress(r.Context(), ip); err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to unblock IP", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "IP unblocked successfully", nil)
}

func (h *AdminHandler) GetLiveDrivers(w http.ResponseWriter, r *http.Request) {
	drivers, err := h.service.GetLiveDrivers(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to get drivers", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Drivers retrieved", drivers)
}

func (h *AdminHandler) GetStores(w http.ResponseWriter, r *http.Request) {
	stores, err := h.service.GetStores(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to get stores", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Stores retrieved", stores)
}

func (h *AdminHandler) CreateStore(w http.ResponseWriter, r *http.Request) {
	ownerID := middleware.GetUserID(r)
	if ownerID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	var req AdminStoreFormInput
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	store, err := h.service.CreateStore(r.Context(), ownerID, &req)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to create store", err.Error())
		return
	}
	response.Success(w, http.StatusCreated, "Store created successfully", store)
}

func (h *AdminHandler) UpdateStore(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid store ID")
		return
	}
	var req AdminStoreFormInput
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	store, err := h.service.UpdateStore(r.Context(), id, &req)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Error(w, http.StatusNotFound, "Store not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Failed to update store", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Store updated successfully", store)
}

func (h *AdminHandler) UpdateStoreStatus(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid store ID")
		return
	}
	var req AdminStoreStatusInput
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	store, err := h.service.UpdateStoreStatus(r.Context(), id, req.Status)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Error(w, http.StatusNotFound, "Store not found")
			return
		}
		response.Error(w, http.StatusBadRequest, "Failed to update store status", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Store status updated successfully", store)
}

func (h *AdminHandler) DeleteStore(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid store ID")
		return
	}
	if err := h.service.DeleteStore(r.Context(), id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Error(w, http.StatusNotFound, "Store not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Failed to delete store", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Store deleted successfully", nil)
}

func (h *AdminHandler) GetCustomers(w http.ResponseWriter, r *http.Request) {
	customers, err := h.service.GetCustomers(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to get customers", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Customers retrieved", customers)
}

func (h *AdminHandler) GetActivities(w http.ResponseWriter, r *http.Request) {
	rangeFilter := r.URL.Query().Get("range")
	if rangeFilter == "" {
		rangeFilter = "today"
	}
	scope := r.URL.Query().Get("scope")
	search := r.URL.Query().Get("search")
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit < 1 || limit > 100 {
		limit = 20
	}
	userID := middleware.GetUserID(r)

	data, err := h.service.GetActivities(r.Context(), rangeFilter, scope, userID, search, page, limit)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to fetch activities", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Activities loaded", data)
}

func (h *AdminHandler) GetVisitorStats(w http.ResponseWriter, r *http.Request) {
	rangeFilter := r.URL.Query().Get("range")
	if rangeFilter == "" {
		rangeFilter = "today"
	}
	stats, err := h.service.GetVisitorStats(r.Context(), rangeFilter)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to fetch visitor stats", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Visitor stats loaded", stats)
}

func (h *AdminHandler) GetVisitorLogs(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit < 1 || limit > 100 {
		limit = 30
	}
	search := r.URL.Query().Get("search")
	rangeFilter := r.URL.Query().Get("range")
	logs, err := h.service.GetVisitorLogs(r.Context(), limit, search, rangeFilter)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to fetch visitor logs", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Visitor logs loaded", logs)
}

func (h *AdminHandler) GetBotMetrics(w http.ResponseWriter, r *http.Request) {
	rangeFilter := r.URL.Query().Get("range")
	if rangeFilter == "" {
		rangeFilter = "7days"
	}
	metrics, err := h.service.GetBotMetrics(r.Context(), rangeFilter)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to fetch bot metrics", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Bot metrics loaded", metrics)
}

func (h *AdminHandler) GetBotLogs(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit < 1 || limit > 100 {
		limit = 30
	}
	botType := r.URL.Query().Get("bot_type")
	rangeFilter := r.URL.Query().Get("range")
	search := r.URL.Query().Get("search")
	logs, err := h.service.GetBotLogs(r.Context(), limit, botType, rangeFilter, search)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to fetch bot logs", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Bot logs loaded", logs)
}

// TrackVisitorEvent ingests real first-party storefront pageview & conversion funnel telemetry.
func (h *AdminHandler) TrackVisitorEvent(w http.ResponseWriter, r *http.Request) {
	var req TrackAnalyticsRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, 8192)).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid analytics payload")
		return
	}

	ua := r.UserAgent()
	if isBot, _, _, _ := middleware.DetectBot(ua); isBot {
		response.Success(w, http.StatusAccepted, "Ignored bot traffic", nil)
		return
	}

	pathURL := strings.TrimSpace(req.PathURL)
	if pathURL == "" {
		pathURL = "/"
	}
	if len(pathURL) > 250 {
		pathURL = pathURL[:250]
	}
	// Never track admin/merchant/rider portal pages in public visitor analytics
	if strings.HasPrefix(pathURL, "/admin") || strings.HasPrefix(pathURL, "/merchant") || strings.HasPrefix(pathURL, "/rider") {
		response.Success(w, http.StatusAccepted, "Portal path excluded", nil)
		return
	}

	clientIP := middleware.ExtractClientIP(r)
	sessionID := strings.TrimSpace(req.SessionID)
	if sessionID == "" {
		sum := sha256.Sum256([]byte(clientIP + "|" + ua + "|" + time.Now().Format("2006-01-02")))
		sessionID = "s_" + hex.EncodeToString(sum[:8])
	}
	if len(sessionID) > 96 {
		sessionID = sessionID[:96]
	}

	eventType := strings.ToUpper(strings.TrimSpace(req.EventType))
	switch eventType {
	case "PAGEVIEW", "VIEW_CONTENT", "ADD_TO_CART", "INITIATE_CHECKOUT", "PURCHASE":
	default:
		eventType = "PAGEVIEW"
	}

	deviceType, browser, osName := parseUserAgent(ua)
	trafficSource := classifyTrafficSource(req.TrafficSource, req.Referrer, pathURL)
	location, country, isBD := resolveVisitorGeo(r, clientIP)
	pathName := strings.TrimSpace(req.PathName)
	if pathName == "" {
		pathName = humanizePathName(pathURL)
	}
	if len(pathName) > 96 {
		pathName = pathName[:96]
	}
	referrer := strings.TrimSpace(req.Referrer)
	if len(referrer) > 480 {
		referrer = referrer[:480]
	}

	entry := &VisitorLog{
		SessionID:     sessionID,
		IPAddress:     clientIP,
		PathName:      pathName,
		PathURL:       pathURL,
		EventType:     eventType,
		Referrer:      referrer,
		TrafficSource: trafficSource,
		DeviceType:    deviceType,
		Browser:       browser,
		OS:            osName,
		Location:      location,
		Country:       country,
		IsBD:          isBD,
		IsBot:         false,
		IsBlocked:     false,
		DurationSec:   req.DurationSec,
		CreatedAt:     time.Now(),
	}

	go func(ev *VisitorLog) {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = h.service.RecordVisitorEvent(ctx, ev)
	}(entry)

	response.Success(w, http.StatusAccepted, "Tracked", map[string]string{
		"session_id": sessionID,
		"event_type": eventType,
	})
}

func parseUserAgent(ua string) (deviceType, browser, osName string) {
	lower := strings.ToLower(ua)
	deviceType = "Desktop"
	if strings.Contains(lower, "ipad") || strings.Contains(lower, "tablet") {
		deviceType = "Tablet"
	} else if strings.Contains(lower, "mobile") || strings.Contains(lower, "android") || strings.Contains(lower, "iphone") || strings.Contains(lower, "ipod") {
		deviceType = "Mobile"
	}

	switch {
	case strings.Contains(lower, "edg/"):
		browser = "Edge"
	case strings.Contains(lower, "opr/") || strings.Contains(lower, "opera"):
		browser = "Opera"
	case strings.Contains(lower, "chrome/") && !strings.Contains(lower, "chromium"):
		browser = "Chrome"
	case strings.Contains(lower, "firefox/"):
		browser = "Firefox"
	case strings.Contains(lower, "safari/") && !strings.Contains(lower, "chrome/"):
		browser = "Safari"
	default:
		browser = "Other"
	}

	switch {
	case strings.Contains(lower, "windows"):
		osName = "Windows"
	case strings.Contains(lower, "android"):
		osName = "Android"
	case strings.Contains(lower, "iphone") || strings.Contains(lower, "ipad") || strings.Contains(lower, "ios"):
		osName = "iOS"
	case strings.Contains(lower, "mac os x") || strings.Contains(lower, "macintosh"):
		osName = "macOS"
	case strings.Contains(lower, "linux"):
		osName = "Linux"
	default:
		osName = "Other"
	}
	return deviceType, browser, osName
}

func classifyTrafficSource(explicit, referrer, pathURL string) string {
	if s := strings.TrimSpace(explicit); s != "" {
		return s
	}
	lowerPath := strings.ToLower(pathURL)
	if strings.Contains(lowerPath, "utm_source=facebook") || strings.Contains(lowerPath, "fbclid=") {
		return "Facebook"
	}
	if strings.Contains(lowerPath, "utm_source=google") || strings.Contains(lowerPath, "gclid=") {
		return "Google Search"
	}
	if strings.Contains(lowerPath, "utm_source=instagram") {
		return "Instagram"
	}
	if strings.Contains(lowerPath, "utm_source=tiktok") {
		return "TikTok"
	}

	ref := strings.TrimSpace(referrer)
	if ref == "" {
		return "Direct"
	}
	parsed, err := url.Parse(ref)
	if err != nil || parsed.Host == "" {
		return "Direct"
	}
	host := strings.ToLower(parsed.Host)
	switch {
	case strings.Contains(host, "localhost") || strings.Contains(host, "127.0.0.1") || strings.Contains(host, "kazi"):
		return "Direct"
	case strings.Contains(host, "facebook.com") || strings.Contains(host, "fb.com") || strings.Contains(host, "m.facebook"):
		return "Facebook"
	case strings.Contains(host, "google."):
		return "Google Search"
	case strings.Contains(host, "instagram.com"):
		return "Instagram"
	case strings.Contains(host, "tiktok.com"):
		return "TikTok"
	case strings.Contains(host, "youtube.com") || strings.Contains(host, "youtu.be"):
		return "YouTube"
	case strings.Contains(host, "bing.com") || strings.Contains(host, "duckduckgo.com"):
		return "Organic Search"
	default:
		return "Referral (" + host + ")"
	}
}

func resolveVisitorGeo(r *http.Request, clientIP string) (location, country string, isBD bool) {
	cfCountry := strings.ToUpper(strings.TrimSpace(r.Header.Get("CF-IPCountry")))
	cfCity := strings.TrimSpace(r.Header.Get("CF-IPCity"))
	if cfCountry != "" && cfCountry != "XX" && cfCountry != "T1" {
		country = cfCountry
		if cfCountry == "BD" {
			country = "Bangladesh"
			isBD = true
		}
		if cfCity != "" {
			location = cfCity
		} else {
			location = country
		}
		return location, country, isBD
	}

	parsedIP := net.ParseIP(clientIP)
	if parsedIP != nil && (parsedIP.IsLoopback() || parsedIP.IsPrivate()) {
		return "Local Network", "Local", false
	}
	return "Unknown", "Unknown", false
}

func humanizePathName(pathURL string) string {
	clean := pathURL
	if idx := strings.Index(clean, "?"); idx != -1 {
		clean = clean[:idx]
	}
	switch {
	case clean == "/" || clean == "":
		return "Home"
	case strings.HasPrefix(clean, "/restaurants"):
		return "Restaurants & Menu"
	case strings.HasPrefix(clean, "/mart"):
		return "Turbo Mart"
	case strings.HasPrefix(clean, "/rides"):
		return "Rides"
	case strings.HasPrefix(clean, "/parcel"):
		return "Parcel Delivery"
	case strings.HasPrefix(clean, "/cart"):
		return "Cart & Checkout"
	case strings.HasPrefix(clean, "/track"):
		return "Order Tracking"
	case strings.HasPrefix(clean, "/orders"):
		return "My Orders"
	case strings.HasPrefix(clean, "/prime"):
		return "KAZI Prime"
	case strings.HasPrefix(clean, "/offers"):
		return "Offers & Deals"
	default:
		return clean
	}
}

func (h *AdminHandler) GetBotPolicies(w http.ResponseWriter, r *http.Request) {
	policies, err := h.service.GetBotPolicies(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to fetch bot policies", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Bot policies loaded", policies)
}

func (h *AdminHandler) UpdateBotPolicy(w http.ResponseWriter, r *http.Request) {
	key := chi.URLParam(r, "key")
	if key == "" {
		response.Error(w, http.StatusBadRequest, "Invalid bot key")
		return
	}
	var req UpdatePolicyInput
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid payload", err.Error())
		return
	}
	if err := h.service.UpdateBotPolicy(r.Context(), key, req.IsAllowed); err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to update bot policy", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Bot policy updated", nil)
}

func (h *AdminHandler) ClearBotLogs(w http.ResponseWriter, r *http.Request) {
	if err := h.service.ClearBotLogs(r.Context()); err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to clear bot logs", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Bot logs cleared", nil)
}

func (h *AdminHandler) GetGalleryMedia(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	search := r.URL.Query().Get("search")
	sourceType := r.URL.Query().Get("source_type")
	dupOnly := r.URL.Query().Get("duplicate_only") == "true"

	q := GalleryListQuery{
		Search:        search,
		SourceType:    sourceType,
		DuplicateOnly: dupOnly,
		Page:          page,
		Limit:         limit,
	}

	res, err := h.service.GetGalleryMedia(r.Context(), q)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to fetch gallery media", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Gallery media retrieved", res)
}

func (h *AdminHandler) GetGalleryStats(w http.ResponseWriter, r *http.Request) {
	stats, err := h.service.GetGalleryStats(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load gallery stats", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Gallery stats retrieved", stats)
}

func (h *AdminHandler) UploadGalleryMedia(w http.ResponseWriter, r *http.Request) {
	contentType := r.Header.Get("Content-Type")

	if strings.Contains(contentType, "multipart/form-data") {
		if err := r.ParseMultipartForm(20 << 20); err != nil {
			response.Error(w, http.StatusBadRequest, "File too large or invalid multipart form", err.Error())
			return
		}

		file, header, err := r.FormFile("file")
		if err != nil {
			response.Error(w, http.StatusBadRequest, "No file provided under 'file' key", err.Error())
			return
		}
		defer file.Close()

		fileBytes, err := io.ReadAll(file)
		if err != nil {
			response.Error(w, http.StatusInternalServerError, "Failed to read uploaded file", err.Error())
			return
		}

		hash := sha256.Sum256(fileBytes)
		hashStr := hex.EncodeToString(hash[:])

		cleanFilename := filepath.Base(header.Filename)
		cleanFilename = strings.ReplaceAll(cleanFilename, " ", "-")
		diskFilename := fmt.Sprintf("%d_%s", time.Now().UnixNano(), cleanFilename)

		var fileURL string
		if h.s3Client != nil {
			objectPath := storage.ObjectPath("gallery", diskFilename)
			url, uploadErr := h.s3Client.Upload(r.Context(), objectPath, bytes.NewReader(fileBytes), int64(len(fileBytes)), header.Header.Get("Content-Type"))
			if uploadErr != nil {
				response.Error(w, http.StatusInternalServerError, "Failed to upload file to S3", uploadErr.Error())
				return
			}
			fileURL = url
		} else {
			uploadDir := filepath.Join(".", "uploads", "gallery")
			_ = os.MkdirAll(uploadDir, 0755)
			targetPath := filepath.Join(uploadDir, diskFilename)
			if err := os.WriteFile(targetPath, fileBytes, 0644); err != nil {
				response.Error(w, http.StatusInternalServerError, "Failed to write file to storage", err.Error())
				return
			}
			fileURL = fmt.Sprintf("/uploads/gallery/%s", diskFilename)
		}
		title := r.FormValue("title")
		if title == "" {
			title = strings.TrimSuffix(cleanFilename, filepath.Ext(cleanFilename))
		}
		srcType := r.FormValue("source_type")
		if srcType == "" {
			srcType = "MANUAL_UPLOAD"
		}
		sourceName := r.FormValue("source_name")
		if sourceName == "" {
			sourceName = "অ্যাডমিন গ্যালারি আপলোড"
		}

		item := &GalleryMedia{
			Title:             title,
			FileName:          cleanFilename,
			FileURL:           fileURL,
			FileSizeBytes:     int64(len(fileBytes)),
			FileSizeFormatted: FormatFileSize(int64(len(fileBytes))),
			FileHash:          hashStr,
			MimeType:          header.Header.Get("Content-Type"),
			Dimensions:        "1200 × 800",
			SourceType:        srcType,
			SourceName:        sourceName,
			UploadedByName:    "সুপার অ্যাডমিন",
			CreatedAt:         time.Now(),
			UpdatedAt:         time.Now(),
		}

		saved, err := h.service.SaveGalleryMedia(r.Context(), item)
		if err != nil {
			response.Error(w, http.StatusInternalServerError, "Failed to save gallery item", err.Error())
			return
		}

		msg := "ইমেজ সফলভাবে আপলোড সম্পন্ন হয়েছে"
		if saved.IsDuplicate {
			msg = "সতর্কতা: একই ছবি পূর্বেও আপলোড করা হয়েছিল (ডুপ্লিকেট শনাক্ত)"
		}
		response.Success(w, http.StatusCreated, msg, saved)
		return
	}

	var input UploadImageInput
	if err := validator.DecodeAndValidate(r.Body, &input); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid upload payload", err.Error())
		return
	}

	if input.FileURL == "" {
		response.Error(w, http.StatusBadRequest, "FileURL is required")
		return
	}

	hashStr := input.FileHash
	if hashStr == "" {
		h := sha256.Sum256([]byte(input.FileURL))
		hashStr = hex.EncodeToString(h[:])
	}

	title := input.Title
	if title == "" {
		title = input.FileName
	}
	srcType := input.SourceType
	if srcType == "" {
		srcType = "MANUAL_UPLOAD"
	}
	sourceName := input.SourceName
	if sourceName == "" {
		sourceName = "ওয়েবসাইট আপলোড"
	}

	fileSize := input.FileSizeBytes
	fileSizeFormatted := input.FileSizeFormatted
	mimeType := input.MimeType
	if mimeType == "" {
		mimeType = "image/webp"
	}
	dimensions := input.Dimensions
	if dimensions == "" {
		dimensions = "1200 × 800"
	}

	if fileSize == 0 && strings.HasPrefix(input.FileURL, "http") {
		client := &http.Client{Timeout: 3 * time.Second}
		if headResp, err := client.Head(input.FileURL); err == nil && headResp.StatusCode == 200 {
			if headResp.ContentLength > 0 {
				fileSize = headResp.ContentLength
				fileSizeFormatted = FormatFileSize(fileSize)
			}
			if ct := headResp.Header.Get("Content-Type"); ct != "" {
				mimeType = ct
			}
			headResp.Body.Close()
		}
	}
	if fileSize == 0 {
		fileSize = 348160
		fileSizeFormatted = FormatFileSize(fileSize)
	}

	item := &GalleryMedia{
		Title:             title,
		FileName:          input.FileName,
		FileURL:           input.FileURL,
		FileSizeBytes:     fileSize,
		FileSizeFormatted: fileSizeFormatted,
		FileHash:          hashStr,
		MimeType:          mimeType,
		Dimensions:        dimensions,
		SourceType:        srcType,
		SourceName:        sourceName,
		SourceID:          input.SourceID,
		UploadedByName:    "সুপার অ্যাডমিন",
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}

	saved, err := h.service.SaveGalleryMedia(r.Context(), item)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to register gallery item", err.Error())
		return
	}

	msg := "ইমেজ সফলভাবে গ্যালারিতে সংরক্ষিত হয়েছে"
	if saved.IsDuplicate {
		msg = "সতর্কতা: এই ছবিটি পূর্বেও আপলোড করা হয়েছিল (ডুপ্লিকেট ছবি)"
	}
	response.Success(w, http.StatusCreated, msg, saved)
}

func (h *AdminHandler) SyncExistingMedia(w http.ResponseWriter, r *http.Request) {
	count, err := h.service.SyncExistingMedia(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to sync website media", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Website media synchronized successfully", map[string]interface{}{
		"synced_count": count,
	})
}

func (h *AdminHandler) DeleteGalleryMedia(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid gallery item ID")
		return
	}
	if err := h.service.DeleteGalleryMedia(r.Context(), id); err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to delete gallery item", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Gallery item deleted successfully", nil)
}
