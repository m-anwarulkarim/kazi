package admin

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/kazi/delivery-platform/internal/shared/validator"
)

type AdminHandler struct {
	service AdminService
}

func NewAdminHandler(service AdminService) *AdminHandler {
	return &AdminHandler{service: service}
}

func (h *AdminHandler) RegisterRoutes(r chi.Router, authMiddleware func(http.Handler) http.Handler) {
	// Overview & Analytics
	r.Get("/overview", h.GetOverview)

	// Orders Management
	r.Get("/orders", h.GetOrders)
	r.Get("/orders/{id}", h.GetOrderDetail)
	r.Put("/orders/{id}/status", h.UpdateOrderStatus)
	r.Put("/orders/{id}/call-status", h.UpdateCallStatus)
	r.Post("/orders/{id}/book-courier", h.BookCourier)

	// Courier & 3PL Logistics
	r.Get("/courier/consignments", h.GetConsignments)
	r.Post("/courier/sync", h.SyncConsignments)
	r.Get("/courier/settings", h.GetCourierSettings)
	r.Put("/courier/settings", h.SaveCourierSettings)

	// Catalog & Products
	r.Get("/catalog/products", h.GetProducts)
	r.Get("/catalog/products/{id}", h.GetProductByID)
	r.Post("/catalog/products", h.CreateProduct)
	r.Put("/catalog/products/{id}", h.UpdateProduct)

	// Categories
	r.Get("/catalog/categories", h.GetCategories)
	r.Post("/catalog/categories", h.CreateCategory)
	r.Put("/catalog/categories/{id}", h.UpdateCategory)

	// Security & Blacklist
	r.Get("/security/blocked-ips", h.GetBlockedIPs)
	r.Get("/security/stats", h.GetSecurityStats)
	r.Get("/security/check-ip", h.CheckIPStatus)
	r.Get("/security/suspicious-ips", h.GetSuspiciousIPs)
	r.Post("/security/blocked-ips", h.AddBlockedIP)
	r.Delete("/security/blocked-ips/{id}", h.RemoveBlockedIP)

	// Activities & Timeline
	r.Get("/activities", h.GetActivities)

	// Visitor Analytics
	r.Get("/visitors/stats", h.GetVisitorStats)
	r.Get("/visitors/logs", h.GetVisitorLogs)

	// Bot Traffic & Policy Management
	r.Get("/bots/stats", h.GetBotMetrics)
	r.Get("/bots/logs", h.GetBotLogs)
	r.Get("/bots/policies", h.GetBotPolicies)
	r.Put("/bots/policies/{key}", h.UpdateBotPolicy)
	r.Post("/bots/clear", h.ClearBotLogs)

	// Fleet & Operations
	r.Get("/fleet/riders", h.GetLiveRiders)
	r.Get("/stores", h.GetStores)
	r.Get("/customers", h.GetCustomers)

	// Media Gallery & Central Image Registry
	r.Get("/gallery", h.GetGalleryMedia)
	r.Get("/gallery/stats", h.GetGalleryStats)
	r.Post("/gallery/upload", h.UploadGalleryMedia)
	r.Post("/gallery/sync", h.SyncExistingMedia)
	r.Delete("/gallery/{id}", h.DeleteGalleryMedia)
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
	q := OrderListQuery{
		Status: r.URL.Query().Get("status"),
		Search: r.URL.Query().Get("search"),
	}
	if p, err := strconv.Atoi(r.URL.Query().Get("page")); err == nil {
		q.Page = p
	}
	if l, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil {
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
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid order ID")
		return
	}

	data, err := h.service.GetOrderDetail(r.Context(), uint(id))
	if err != nil {
		response.Error(w, http.StatusNotFound, "Order not found", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Order detail retrieved", data)
}

func (h *AdminHandler) UpdateOrderStatus(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid order ID")
		return
	}

	type StatusReq struct {
		Status string `json:"status" validate:"required"`
	}
	var req StatusReq
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.service.UpdateOrderStatus(r.Context(), uint(id), req.Status); err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to update status", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Order status updated successfully", nil)
}

func (h *AdminHandler) UpdateCallStatus(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid order ID")
		return
	}

	var req UpdateCallStatusRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.service.UpdateCallStatus(r.Context(), uint(id), &req); err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to update call notes", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Call status and notes updated", nil)
}

func (h *AdminHandler) BookCourier(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid order ID")
		return
	}

	var req BookCourierRequest
	_ = validator.DecodeAndValidate(r.Body, &req)

	consignment, err := h.service.BookSteadfastCourier(r.Context(), uint(id), &req)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Courier booking failed", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Steadfast 3PL consignment booked successfully", consignment)
}

func (h *AdminHandler) GetConsignments(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	list, total, err := h.service.GetConsignments(r.Context(), page, limit)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to fetch consignments", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Consignments retrieved", map[string]interface{}{
		"consignments": list,
		"total":        total,
	})
}

func (h *AdminHandler) SyncConsignments(w http.ResponseWriter, r *http.Request) {
	if err := h.service.SyncConsignments(r.Context()); err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to sync with 3PL API", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Courier status synced with Steadfast 3PL", nil)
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
	restID, _ := strconv.ParseUint(r.URL.Query().Get("restaurant_id"), 10, 32)
	items, err := h.service.GetProducts(r.Context(), uint(restID))
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to fetch products", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Products retrieved", items)
}

func (h *AdminHandler) GetProductByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid product ID")
		return
	}
	item, err := h.service.GetProductByID(r.Context(), uint(id))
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
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid product ID")
		return
	}
	var req ProductFormInput
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	item, err := h.service.UpdateProduct(r.Context(), uint(id), &req)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to update product", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Product updated successfully", item)
}

func (h *AdminHandler) GetCategories(w http.ResponseWriter, r *http.Request) {
	restID, _ := strconv.ParseUint(r.URL.Query().Get("restaurant_id"), 10, 32)
	cats, err := h.service.GetCategories(r.Context(), uint(restID))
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

func (h *AdminHandler) UpdateCategory(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid category ID")
		return
	}
	var req CategoryFormInput
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	cat, err := h.service.UpdateCategory(r.Context(), uint(id), &req)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to update category", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Category updated successfully", cat)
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
	limitStr := r.URL.Query().Get("limit")
	limit := 6
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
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
	if adminID == 0 {
		adminID = 1 // Default to Super Admin for admin operations
	}
	if err := h.service.AddBlockedIP(r.Context(), &req, adminID); err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to block IP", err.Error())
		return
	}
	response.Success(w, http.StatusCreated, "IP successfully blocked and blacklisted", nil)
}

func (h *AdminHandler) RemoveBlockedIP(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid ID")
		return
	}
	if err := h.service.RemoveBlockedIP(r.Context(), uint(id)); err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to unblock IP", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "IP unblocked successfully", nil)
}

func (h *AdminHandler) GetLiveRiders(w http.ResponseWriter, r *http.Request) {
	riders, err := h.service.GetLiveRiders(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to get riders", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Riders retrieved", riders)
}

func (h *AdminHandler) GetStores(w http.ResponseWriter, r *http.Request) {
	stores, err := h.service.GetStores(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to get stores", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Stores retrieved", stores)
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
	search := r.URL.Query().Get("search")
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit < 1 || limit > 100 {
		limit = 20
	}

	data, err := h.service.GetActivities(r.Context(), rangeFilter, search, page, limit)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to fetch activities", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Activities loaded", data)
}

func (h *AdminHandler) GetVisitorStats(w http.ResponseWriter, r *http.Request) {
	rangeFilter := r.URL.Query().Get("range")
	if rangeFilter == "" {
		rangeFilter = "30d"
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
	logs, err := h.service.GetVisitorLogs(r.Context(), limit, search)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to fetch visitor logs", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Visitor logs loaded", logs)
}

func (h *AdminHandler) GetBotMetrics(w http.ResponseWriter, r *http.Request) {
	rangeFilter := r.URL.Query().Get("range")
	if rangeFilter == "" {
		rangeFilter = "30d"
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
	logs, err := h.service.GetBotLogs(r.Context(), limit, botType)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to fetch bot logs", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Bot logs loaded", logs)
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

// ==============================================================================
// Media Gallery & Central Image Registry Handlers
// ==============================================================================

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

	// 1. Multipart Form Upload (Physical file drag & drop or file picker)
	if strings.Contains(contentType, "multipart/form-data") {
		// 20 MB max memory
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

		// Calculate SHA-256 hash of the uploaded bytes
		hash := sha256.Sum256(fileBytes)
		hashStr := hex.EncodeToString(hash[:])

		// Save to disk: uploads/gallery/<timestamp>_<filename>
		uploadDir := filepath.Join(".", "uploads", "gallery")
		_ = os.MkdirAll(uploadDir, 0755)

		cleanFilename := filepath.Base(header.Filename)
		cleanFilename = strings.ReplaceAll(cleanFilename, " ", "-")
		diskFilename := fmt.Sprintf("%d_%s", time.Now().UnixNano(), cleanFilename)
		targetPath := filepath.Join(uploadDir, diskFilename)

		if err := os.WriteFile(targetPath, fileBytes, 0644); err != nil {
			response.Error(w, http.StatusInternalServerError, "Failed to write file to storage", err.Error())
			return
		}

		fileURL := fmt.Sprintf("/uploads/gallery/%s", diskFilename)
		title := r.FormValue("title")
		if title == "" {
			title = strings.TrimSuffix(cleanFilename, filepath.Ext(cleanFilename))
		}
		sourceType := r.FormValue("source_type")
		if sourceType == "" {
			sourceType = "MANUAL_UPLOAD"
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
			SourceType:        sourceType,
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
			msg = "সতর্কতা: একই ছবি পূর্বেও আপলোড করা হয়েছিল (ডুপ্লিকেট শনাক্ত)"
		}

		response.Success(w, http.StatusCreated, msg, saved)
		return
	}

	// 2. JSON Upload (URL or Base64 or metadata)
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
	sourceType := input.SourceType
	if sourceType == "" {
		sourceType = "MANUAL_UPLOAD"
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
		// Real probe for Content-Length and Content-Type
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
		SourceType:        sourceType,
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
		msg = "সতর্কতা: এই ছবিটি পূর্বেও আপলোড করা হয়েছিল (ডুপ্লিকেট ছবি)"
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
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid gallery item ID")
		return
	}

	if err := h.service.DeleteGalleryMedia(r.Context(), uint(id)); err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to delete gallery item", err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Gallery item deleted successfully", nil)
}

