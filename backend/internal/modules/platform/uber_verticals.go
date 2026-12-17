package platform

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

type ShopForMeRequest struct {
	ID                uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	RequestNumber     string     `gorm:"size:40;uniqueIndex;not null" json:"request_number"`
	UserID            uuid.UUID  `gorm:"type:uuid;not null;index" json:"user_id"`
	DriverID          *uuid.UUID `gorm:"type:uuid" json:"driver_id,omitempty"`
	StoreName         string     `gorm:"size:200;not null" json:"store_name"`
	StoreAddress      string     `json:"store_address,omitempty"`
	ItemDescription   string     `json:"item_description"`
	ReferenceImageURL string     `json:"reference_image_url,omitempty"`
	EstimatedBudget   int64      `json:"estimated_budget"`
	Currency          string     `gorm:"size:3;default:'BDT'" json:"currency"`
	ShelfPhotoURL     string     `json:"shelf_photo_url,omitempty"`
	ActualPrice       int64      `json:"actual_price"`
	ReceiptImageURL   string     `json:"receipt_image_url,omitempty"`
	CustomerApproved  bool       `json:"customer_approved"`
	DeliveryAddress   string     `json:"delivery_address"`
	DeliveryLat       float64    `json:"delivery_lat"`
	DeliveryLng       float64    `json:"delivery_lng"`
	Status            string     `gorm:"size:30;default:'requested'" json:"status"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

func (ShopForMeRequest) TableName() string { return "shop_for_me_requests" }

type RideEatsAddon struct {
	ID           uuid.UUID       `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	RideID       string          `gorm:"size:80;not null" json:"ride_id"`
	UserID       uuid.UUID       `gorm:"type:uuid;not null;index" json:"user_id"`
	MerchantID   uuid.UUID       `gorm:"type:uuid;not null" json:"merchant_id"`
	MerchantName string          `gorm:"size:200;not null" json:"merchant_name"`
	ItemsJSON    json.RawMessage `gorm:"column:items_json;type:jsonb" json:"items"`
	Subtotal     int64           `json:"subtotal"`
	Currency     string          `gorm:"size:3;default:'BDT'" json:"currency"`
	Status       string          `gorm:"size:30;default:'scheduled'" json:"status"`
	CreatedAt    time.Time       `json:"created_at"`
}

func (RideEatsAddon) TableName() string { return "ride_eats_addons" }

// RegisterUberVerticalRoutes mounts Photo-to-Cart Grocery, Shop for Me, and Eats for the Way.
func (h *Handler) RegisterUberVerticalRoutes(api chi.Router, authMiddleware func(http.Handler) http.Handler) {
	// Photo-to-Cart Grocery matcher (public or authenticated)
	api.Post("/catalog/photo-to-cart", h.PhotoToCartMatch)

	// Shop for Me (Customer)
	api.Route("/shop-for-me", func(r chi.Router) {
		r.Use(authMiddleware)
		r.Post("/", h.CreateShopForMe)
		r.Get("/my", h.ListMyShopForMe)
		r.Post("/{id}/approve", h.CustomerApproveShopForMe)
	})

	// Shop for Me (Rider / Personal Shopper)
	api.Route("/rider/shop-for-me", func(r chi.Router) {
		r.Use(authMiddleware)
		r.Get("/", h.RiderListShopForMe)
		r.Post("/{id}/accept", h.RiderAcceptShopForMe)
		r.Post("/{id}/shelf-quote", h.RiderSendShelfQuote)
		r.Post("/{id}/complete", h.RiderCompleteShopForMe)
	})

	// Eats for the Way (Ride + Coffee/Snacks pre-order)
	api.Route("/rides/eats-for-the-way", func(r chi.Router) {
		r.Use(authMiddleware)
		r.Post("/", h.CreateRideEatsAddon)
		r.Get("/my", h.ListMyRideEatsAddons)
	})
}

var qtyPrefixRegex = regexp.MustCompile(`^\s*(\d+)\s*[xX×]?\s+(.+)$`)

// PhotoToCartMatch parses lines from a photographed/typed grocery list or recipe
// and matches each item against live available store products with proper base currency.
func (h *Handler) PhotoToCartMatch(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ItemsText string `json:"items_text"`
		ImageURL  string `json:"image_url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	rawLines := strings.FieldsFunc(req.ItemsText, func(c rune) bool {
		return c == '\n' || c == ',' || c == ';'
	})

	type matchedProduct struct {
		ID           uuid.UUID `gorm:"column:id" json:"id"`
		MerchantID   uuid.UUID `gorm:"column:merchant_id" json:"merchant_id"`
		MerchantName string    `gorm:"column:merchant_name" json:"merchant_name"`
		Name         string    `gorm:"column:name" json:"name"`
		Price        int64     `gorm:"column:price" json:"price"`
		Currency     string    `gorm:"column:currency" json:"currency"`
		ImageURL     string    `gorm:"column:image_url" json:"image_url"`
	}
	type matchResult struct {
		Query    string          `json:"query"`
		Quantity int             `json:"quantity"`
		Matched  *matchedProduct `json:"matched,omitempty"`
	}

	results := make([]matchResult, 0, len(rawLines))
	for _, raw := range rawLines {
		line := strings.TrimSpace(strings.TrimLeft(raw, "-•* "))
		if line == "" {
			continue
		}
		qty := 1
		query := line
		if m := qtyPrefixRegex.FindStringSubmatch(line); len(m) == 3 {
			if n, err := strconv.Atoi(m[1]); err == nil && n > 0 && n <= 20 {
				qty = n
				query = strings.TrimSpace(m[2])
			}
		}

		var hit matchedProduct
		prefixQ := query + "%"
		containsQ := "%" + query + "%"
		err := h.db.WithContext(r.Context()).Raw(`
			SELECT p.id, p.merchant_id, COALESCE(m.business_name, '') AS merchant_name,
			       p.name, p.price,
			       COALESCE(NULLIF(p.currency, ''), NULLIF(c.currency, ''), 'BDT') AS currency,
			       COALESCE(p.image_urls[1], '') AS image_url
			FROM products p
			JOIN merchants m ON m.id = p.merchant_id
			LEFT JOIN countries c ON c.id = m.country_id
			WHERE p.is_available = true AND p.deleted_at IS NULL AND p.archived_at IS NULL
			  AND (p.name ILIKE ? OR p.name_bn ILIKE ?)
			ORDER BY CASE WHEN p.name ILIKE ? THEN 0 ELSE 1 END, p.price ASC
			LIMIT 1
		`, containsQ, containsQ, prefixQ).Scan(&hit).Error

		resItem := matchResult{Query: query, Quantity: qty}
		if err == nil && hit.ID != uuid.Nil {
			hCopy := hit
			resItem.Matched = &hCopy
		}
		results = append(results, resItem)
	}

	response.Success(w, http.StatusOK, "Grocery list matched", map[string]any{
		"items": results,
		"total": len(results),
	})
}

func (h *Handler) CreateShopForMe(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	var req struct {
		StoreName         string  `json:"store_name"`
		StoreAddress      string  `json:"store_address"`
		ItemDescription   string  `json:"item_description"`
		ReferenceImageURL string  `json:"reference_image_url"`
		EstimatedBudget   int64   `json:"estimated_budget"`
		Currency          string  `json:"currency"`
		DeliveryAddress   string  `json:"delivery_address"`
		DeliveryLat       float64 `json:"delivery_lat"`
		DeliveryLng       float64 `json:"delivery_lng"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if strings.TrimSpace(req.StoreName) == "" || strings.TrimSpace(req.ItemDescription) == "" || strings.TrimSpace(req.DeliveryAddress) == "" {
		response.Error(w, http.StatusBadRequest, "store_name, item_description, and delivery_address are required")
		return
	}
	cur := strings.ToUpper(strings.TrimSpace(req.Currency))
	if cur == "" {
		cur = "BDT"
	}
	item := ShopForMeRequest{
		RequestNumber:     fmt.Sprintf("SFM-%s-%s", time.Now().Format("20060102"), strings.ToUpper(uuid.New().String()[:6])),
		UserID:            userID,
		StoreName:         strings.TrimSpace(req.StoreName),
		StoreAddress:      strings.TrimSpace(req.StoreAddress),
		ItemDescription:   strings.TrimSpace(req.ItemDescription),
		ReferenceImageURL: strings.TrimSpace(req.ReferenceImageURL),
		EstimatedBudget:   req.EstimatedBudget,
		Currency:          cur,
		DeliveryAddress:   strings.TrimSpace(req.DeliveryAddress),
		DeliveryLat:       req.DeliveryLat,
		DeliveryLng:       req.DeliveryLng,
		Status:            "requested",
	}
	if err := h.db.WithContext(r.Context()).Create(&item).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to create Shop for Me request")
		return
	}
	response.Success(w, http.StatusCreated, "Shop for Me request created", item)
}

func (h *Handler) ListMyShopForMe(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	var list []ShopForMeRequest
	if err := h.db.WithContext(r.Context()).Where("user_id = ?", userID).Order("created_at DESC").Limit(25).Find(&list).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load requests")
		return
	}
	response.Success(w, http.StatusOK, "Shop for Me requests retrieved", list)
}

func (h *Handler) CustomerApproveShopForMe(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request ID")
		return
	}
	if err := h.db.WithContext(r.Context()).Exec(
		"UPDATE shop_for_me_requests SET customer_approved = true, status = 'approved', updated_at = NOW() WHERE id = ? AND user_id = ?",
		id, userID,
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to approve quote")
		return
	}
	response.Success(w, http.StatusOK, "Shelf price approved; shopper can now purchase", map[string]any{"id": id, "status": "approved"})
}

func (h *Handler) RiderListShopForMe(w http.ResponseWriter, r *http.Request) {
	var list []ShopForMeRequest
	if err := h.db.WithContext(r.Context()).
		Where("status IN ?", []string{"requested", "shopper_assigned", "awaiting_approval", "approved", "purchased"}).
		Order("created_at DESC").
		Limit(30).
		Find(&list).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load shopper requests")
		return
	}
	response.Success(w, http.StatusOK, "Shopper requests retrieved", list)
}

func (h *Handler) RiderAcceptShopForMe(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request ID")
		return
	}
	var driverID uuid.UUID
	if managedID, ok := middleware.GetManagedRiderID(r.Context()); ok {
		driverID = managedID
	} else {
		_ = h.db.WithContext(r.Context()).Raw("SELECT id FROM drivers WHERE user_id = ? LIMIT 1", userID).Scan(&driverID).Error
	}
	if driverID == uuid.Nil {
		response.Error(w, http.StatusForbidden, "Driver profile required")
		return
	}
	if err := h.db.WithContext(r.Context()).Exec(
		"UPDATE shop_for_me_requests SET driver_id = ?, status = 'shopper_assigned', updated_at = NOW() WHERE id = ?",
		driverID, id,
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to accept request")
		return
	}
	response.Success(w, http.StatusOK, "Shop for Me accepted", map[string]any{"id": id, "status": "shopper_assigned"})
}

func (h *Handler) RiderSendShelfQuote(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request ID")
		return
	}
	var req struct {
		ShelfPhotoURL string `json:"shelf_photo_url"`
		ActualPrice   int64  `json:"actual_price"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.ShelfPhotoURL) == "" || req.ActualPrice <= 0 {
		response.Error(w, http.StatusBadRequest, "shelf_photo_url and actual_price are required")
		return
	}
	if err := h.db.WithContext(r.Context()).Exec(
		"UPDATE shop_for_me_requests SET shelf_photo_url = ?, actual_price = ?, status = 'awaiting_approval', updated_at = NOW() WHERE id = ?",
		strings.TrimSpace(req.ShelfPhotoURL), req.ActualPrice, id,
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to send shelf quote")
		return
	}
	response.Success(w, http.StatusOK, "Shelf photo and price sent to customer for approval", map[string]any{"id": id, "status": "awaiting_approval"})
}

func (h *Handler) RiderCompleteShopForMe(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request ID")
		return
	}
	var req struct {
		ReceiptImageURL string `json:"receipt_image_url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.ReceiptImageURL) == "" {
		response.Error(w, http.StatusBadRequest, "receipt_image_url is required")
		return
	}
	if err := h.db.WithContext(r.Context()).Exec(
		"UPDATE shop_for_me_requests SET receipt_image_url = ?, status = 'delivered', updated_at = NOW() WHERE id = ?",
		strings.TrimSpace(req.ReceiptImageURL), id,
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to complete Shop for Me")
		return
	}
	response.Success(w, http.StatusOK, "Shop for Me delivered with receipt", map[string]any{"id": id, "status": "delivered"})
}

func (h *Handler) CreateRideEatsAddon(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	var req struct {
		RideID       string          `json:"ride_id"`
		MerchantID   uuid.UUID       `json:"merchant_id"`
		MerchantName string          `json:"merchant_name"`
		Items        json.RawMessage `json:"items"`
		Subtotal     int64           `json:"subtotal"`
		Currency     string          `json:"currency"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.RideID == "" || req.MerchantID == uuid.Nil {
		response.Error(w, http.StatusBadRequest, "ride_id and merchant_id are required")
		return
	}
	cur := strings.ToUpper(strings.TrimSpace(req.Currency))
	if cur == "" {
		cur = "BDT"
	}
	addon := RideEatsAddon{
		RideID:       strings.TrimSpace(req.RideID),
		UserID:       userID,
		MerchantID:   req.MerchantID,
		MerchantName: strings.TrimSpace(req.MerchantName),
		ItemsJSON:    req.Items,
		Subtotal:     req.Subtotal,
		Currency:     cur,
		Status:       "scheduled",
	}
	if err := h.db.WithContext(r.Context()).Create(&addon).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to schedule Eats for the Way")
		return
	}
	response.Success(w, http.StatusCreated, "Eats for the Way scheduled for your ride", addon)
}

func (h *Handler) ListMyRideEatsAddons(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	var list []RideEatsAddon
	if err := h.db.WithContext(r.Context()).Where("user_id = ?", userID).Order("created_at DESC").Limit(20).Find(&list).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load ride eats addons")
		return
	}
	response.Success(w, http.StatusOK, "Ride eats addons retrieved", list)
}
