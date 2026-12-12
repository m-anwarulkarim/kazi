package platform

import (
	"encoding/json"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/modules/restaurant"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
	"math"
	"net/http"
	"strings"
	"time"
)

func (h *Handler) RegisterMerchantRoutes(r chi.Router, authMw func(http.Handler) http.Handler) {
	// Public Retail Media Ad Serving & Event Tracking
	r.Get("/ads/active", h.ServeActiveAds)
	r.Post("/ads/{id}/event", h.TrackPublicAdEvent)

	r.Group(func(p chi.Router) {
		p.Use(authMw)

		// Merchant Retail Media Ads (enforced by 'ads' feature flag)
		p.Group(func(ads chi.Router) {
			ads.Use(restaurant.RequireMerchantFeature(h.db, "ads"))
			ads.Get("/my/ads", h.ListMerchantAds)
			ads.Get("/my/ads/{id}", h.GetMerchantAdDetails)
			ads.Post("/my/ads", h.CreateMerchantAd)
			ads.Put("/my/ads/{id}", h.UpdateMerchantAd)
			ads.Delete("/my/ads/{id}", h.DeleteMerchantAd)
			ads.Post("/my/ads/{id}/simulate-event", h.RecordMerchantAdEvent)
		})

		// Phase 3: Merchant On-Demand Rider Booking & Order Rider Dispatch
		p.Get("/my/delivery-config", h.MerchantDeliveryConfig)
		p.Get("/my/nearby-riders", h.MerchantNearbyRiders)
		p.Get("/my/rider-requests", h.ListMerchantRiderRequests)
		p.Get("/my/delivery-addresses", h.ListDeliveryAddresses)
		p.Post("/my/delivery-addresses", h.SaveDeliveryAddress)
		p.Delete("/my/delivery-addresses/{id}", h.RemoveDeliveryAddress)
		p.Get("/my/delivery-orders", h.ListDeliveryOrders)
		p.Post("/my/book-rider", h.MerchantBookRider)
		p.Post("/my/book-rider/estimate", h.MerchantEstimateRider)
		p.Post("/my/orders/{id}/dispatch-rider", h.MerchantDispatchOrderRider)

		// Phase 3: Merchant Dine-In Reservations, Table QRs & Return Inspections
		h.RegisterPhase3MerchantRoutes(p)

		// Phase 4: Merchant Subscription Boxes & Product Allergen Tagging
		h.RegisterPhase4MerchantSubscriptionRoutes(p)
		h.RegisterPhase4MerchantAllergenRoutes(p)

		// Phase 5: Shoppable Reels & Live Shopping Streams (enforced by 'reels' feature flag)
		p.Group(func(reels chi.Router) {
			reels.Use(restaurant.RequireMerchantFeature(h.db, "reels"))
			h.RegisterPhase5MerchantReelsRoutes(reels)
		})

		// Phase 6: AI Dynamic Pricing, Competitor Intelligence & Waste/Expiry Rescue (enforced by 'pricing_ai' feature flag)
		p.Group(func(pricing chi.Router) {
			pricing.Use(restaurant.RequireMerchantFeature(h.db, "pricing_ai"))
			h.RegisterPhase6MerchantPricingRoutes(pricing)
		})

		// Phase 8: Dark Store Telemetry & 3D/AR Product Models
		h.RegisterPhase8MerchantRoutes(p)
	})
}

func (h *Handler) RegisterAIRoutes(r chi.Router, authMw func(http.Handler) http.Handler) {
	// Public or customer review summary (IP rate-limited)
	r.With(middleware.RateLimitMiddleware(h.rdb, "ai_review_summary", 20, 10*time.Minute)).Post("/review-summary", h.ReviewSummary)

	r.Group(func(p chi.Router) {
		p.Use(authMw)
		p.Post("/meal-plan", h.MealPlan)
		p.Post("/chat/stream", h.StreamChat)

		// Phase 4: Allergen AI Guard, Multimodal Photo-to-Order, AI Spending Coach & Bundles
		h.RegisterPhase4AIRoutes(p)

		p.Group(func(adm chi.Router) {
			adm.Use(middleware.RequireRole("admin", "super_admin"))
			adm.Post("/admin/nl-query", h.AdminNLQuery)
		})
	})
}

// ── Merchant Product CRUD ───────────────────────────────────────────

func (h *Handler) MerchantCreateProduct(w http.ResponseWriter, r *http.Request) {
	acc := h.merchantFixAccessFor(r, "")
	if !merchantFixGate(w, acc, merchantFixRoleOwner, merchantFixRoleManager, merchantFixRoleAdmin) {
		return
	}
	mid := acc.MerchantID
	var req struct {
		CategoryID    string   `json:"category_id"`
		Name          string   `json:"name"`
		NameBn        string   `json:"name_bn"`
		Description   string   `json:"description"`
		PriceBDT      float64  `json:"price"`
		ImageURL      string   `json:"image_url"`
		PrepTimeMin   int      `json:"prep_time_min"`
		StockQuantity int      `json:"stock_quantity"`
		IsAvailable   *bool    `json:"is_available"`
		DietaryTags   []string `json:"dietary_tags"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Name) == "" || req.PriceBDT <= 0 {
		merchantFixFail(w, http.StatusBadRequest, "invalid_product", "Product name and positive price are required", "")
		return
	}
	var catID *uuid.UUID
	if cid, err := uuid.Parse(req.CategoryID); err == nil {
		catID = &cid
	} else {
		var fb struct{ ID uuid.UUID }
		if err := h.db.WithContext(r.Context()).Raw(`SELECT id FROM product_categories WHERE merchant_id = ? LIMIT 1`, mid).Scan(&fb).Error; err == nil && fb.ID != uuid.Nil {
			catID = &fb.ID
		}
	}
	avail := true
	if req.IsAvailable != nil {
		avail = *req.IsAvailable
	}
	prep := req.PrepTimeMin
	if prep <= 0 {
		prep = 20
	}
	stock := req.StockQuantity
	if stock <= 0 {
		stock = 50
	}
	pricePaisa := int64(math.Round(req.PriceBDT * 100))
	imgJSON := `[]`
	if strings.TrimSpace(req.ImageURL) != "" {
		b, _ := json.Marshal([]string{strings.TrimSpace(req.ImageURL)})
		imgJSON = string(b)
	}
	newID := uuid.New()
	if err := h.db.WithContext(r.Context()).Exec(`
		INSERT INTO products (id, merchant_id, category_id, name, name_bn, description, price, currency, image_urls, stock_quantity, track_stock, is_available, prep_time_min, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, NULLIF(?, ''), NULLIF(?, ''), ?, 'BDT', ?::jsonb, ?, true, ?, ?, 'active', now(), now())`,
		newID, mid, catID, strings.TrimSpace(req.Name), strings.TrimSpace(req.NameBn), strings.TrimSpace(req.Description),
		pricePaisa, imgJSON, stock, avail, prep,
	).Error; err != nil {
		merchantFixInternal(w, "product write", err)
		return
	}
	response.Success(w, http.StatusCreated, "Product created", map[string]interface{}{
		"id": newID, "name": req.Name, "price": req.PriceBDT, "is_available": avail,
	})
}

func (h *Handler) MerchantUpdateProduct(w http.ResponseWriter, r *http.Request) {
	acc := h.merchantFixAccessFor(r, "")
	if !merchantFixGate(w, acc, merchantFixRoleOwner, merchantFixRoleManager, merchantFixRoleAdmin) {
		return
	}
	mid := acc.MerchantID
	pid, err := uuid.Parse(chi.URLParam(r, "productId"))
	if err != nil {
		merchantFixFail(w, http.StatusBadRequest, "invalid_product", "Invalid product ID", "")
		return
	}
	var req struct {
		CategoryID    *string  `json:"category_id"`
		Name          *string  `json:"name"`
		NameBn        *string  `json:"name_bn"`
		Description   *string  `json:"description"`
		PriceBDT      *float64 `json:"price"`
		ImageURL      *string  `json:"image_url"`
		PrepTimeMin   *int     `json:"prep_time_min"`
		StockQuantity *int     `json:"stock_quantity"`
		IsAvailable   *bool    `json:"is_available"`
		Allergens     []string `json:"allergens"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		merchantFixFail(w, http.StatusBadRequest, "invalid_request", "Invalid request", "")
		return
	}
	updates := map[string]interface{}{"updated_at": time.Now().UTC()}
	if req.Name != nil && strings.TrimSpace(*req.Name) != "" {
		updates["name"] = strings.TrimSpace(*req.Name)
	}
	if req.NameBn != nil {
		updates["name_bn"] = strings.TrimSpace(*req.NameBn)
	}
	if req.Description != nil {
		updates["description"] = strings.TrimSpace(*req.Description)
	}
	if req.PriceBDT != nil && *req.PriceBDT > 0 {
		updates["price"] = int64(math.Round(*req.PriceBDT * 100))
	}
	if req.PrepTimeMin != nil && *req.PrepTimeMin > 0 {
		updates["prep_time_min"] = *req.PrepTimeMin
	}
	if req.StockQuantity != nil && *req.StockQuantity >= 0 {
		updates["stock_quantity"] = *req.StockQuantity
	}
	if req.IsAvailable != nil {
		updates["is_available"] = *req.IsAvailable
	}
	if req.CategoryID != nil {
		if cid, err := uuid.Parse(*req.CategoryID); err == nil {
			updates["category_id"] = cid
		}
	}
	if req.ImageURL != nil && strings.TrimSpace(*req.ImageURL) != "" {
		b, _ := json.Marshal([]string{strings.TrimSpace(*req.ImageURL)})
		updates["image_urls"] = gorm.Expr("?::jsonb", string(b))
	}
	if req.Allergens != nil {
		joined := strings.Join(sanitizeStringTags(req.Allergens), ",")
		updates["allergens"] = gorm.Expr("COALESCE(string_to_array(NULLIF(?, ''), ','), '{}'::varchar[])", joined)
	}
	if err := h.db.WithContext(r.Context()).Table("products").Where("id = ? AND merchant_id = ?", pid, mid).Updates(updates).Error; err != nil {
		merchantFixInternal(w, "product write", err)
		return
	}
	response.Success(w, http.StatusOK, "Product updated", nil)
}

func (h *Handler) MerchantDeleteProduct(w http.ResponseWriter, r *http.Request) {
	acc := h.merchantFixAccessFor(r, "")
	if !merchantFixGate(w, acc, merchantFixRoleOwner, merchantFixRoleManager, merchantFixRoleAdmin) {
		return
	}
	mid := acc.MerchantID
	pid, err := uuid.Parse(chi.URLParam(r, "productId"))
	if err != nil {
		merchantFixFail(w, http.StatusBadRequest, "invalid_product", "Invalid product ID", "")
		return
	}
	if err := h.db.WithContext(r.Context()).Exec(
		`UPDATE products SET deleted_at = now(), is_available = false, status = 'archived', updated_at = now() WHERE id = ? AND merchant_id = ?`,
		pid, mid,
	).Error; err != nil {
		merchantFixInternal(w, "product write", err)
		return
	}
	response.Success(w, http.StatusOK, "Product deleted", nil)
}
