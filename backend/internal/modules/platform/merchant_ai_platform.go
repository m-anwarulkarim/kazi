package platform

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

func (h *Handler) RegisterMerchantRoutes(r chi.Router, authMw func(http.Handler) http.Handler) {
	r.Group(func(p chi.Router) {
		p.Use(authMw)

		// Merchant Retail Media Ads
		p.Get("/my/ads", h.ListMerchantAds)
		p.Post("/my/ads", h.CreateMerchantAd)
		p.Put("/my/ads/{id}", h.UpdateMerchantAd)
		p.Delete("/my/ads/{id}", h.DeleteMerchantAd)

		// Phase 3: Merchant On-Demand Rider Booking & Order Rider Dispatch
		p.Get("/my/nearby-riders", h.MerchantNearbyRiders)
		p.Get("/my/rider-requests", h.ListMerchantRiderRequests)
		p.Post("/my/book-rider", h.MerchantBookRider)
		p.Post("/my/orders/{id}/dispatch-rider", h.MerchantDispatchOrderRider)
	})
}

func (h *Handler) RegisterAIRoutes(r chi.Router, authMw func(http.Handler) http.Handler) {
	// Public or customer review summary
	r.Post("/review-summary", h.ReviewSummary)

	r.Group(func(p chi.Router) {
		p.Use(authMw)
		p.Post("/meal-plan", h.MealPlan)
		p.Post("/chat/stream", h.StreamChat)

		p.Group(func(adm chi.Router) {
			adm.Use(middleware.RequireRole("admin", "super_admin"))
			adm.Post("/admin/nl-query", h.AdminNLQuery)
		})
	})
}

func (h *Handler) resolveMerchantID(r *http.Request) uuid.UUID {
	uid := middleware.GetUserID(r)
	if uid == uuid.Nil {
		return uuid.Nil
	}
	var row struct {
		ID uuid.UUID `gorm:"column:id"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`SELECT id FROM merchants WHERE user_id = ? LIMIT 1`, uid).Scan(&row)
	if row.ID == uuid.Nil {
		role := middleware.GetUserRole(r)
		if role == "super_admin" || role == "admin" {
			_ = h.db.WithContext(r.Context()).Raw(`SELECT id FROM merchants WHERE deleted_at IS NULL ORDER BY created_at ASC LIMIT 1`).Scan(&row)
		}
	}
	return row.ID
}

// ── Merchant Product CRUD ───────────────────────────────────────────

func (h *Handler) MerchantCreateProduct(w http.ResponseWriter, r *http.Request) {
	mid := h.resolveMerchantID(r)
	if mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, "No restaurant linked to this account")
		return
	}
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
		response.Error(w, http.StatusBadRequest, "Product name and positive price are required")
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
	pricePaisa := int64(req.PriceBDT * 100)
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
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusCreated, "Product created", map[string]interface{}{
		"id": newID, "name": req.Name, "price": req.PriceBDT, "is_available": avail,
	})
}

func (h *Handler) MerchantUpdateProduct(w http.ResponseWriter, r *http.Request) {
	mid := h.resolveMerchantID(r)
	pid, err := uuid.Parse(chi.URLParam(r, "productId"))
	if mid == uuid.Nil || err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid merchant or product ID")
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
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON")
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
		updates["price"] = int64(*req.PriceBDT * 100)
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
	if err := h.db.WithContext(r.Context()).Table("products").Where("id = ? AND merchant_id = ?", pid, mid).Updates(updates).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Product updated", nil)
}

func (h *Handler) MerchantDeleteProduct(w http.ResponseWriter, r *http.Request) {
	mid := h.resolveMerchantID(r)
	pid, err := uuid.Parse(chi.URLParam(r, "productId"))
	if mid == uuid.Nil || err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid merchant or product ID")
		return
	}
	if err := h.db.WithContext(r.Context()).Exec(
		`UPDATE products SET deleted_at = now(), is_available = false, status = 'archived', updated_at = now() WHERE id = ? AND merchant_id = ?`,
		pid, mid,
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Product deleted", nil)
}

// ── Merchant Retail Media Ads ───────────────────────────────────────

func (h *Handler) ListMerchantAds(w http.ResponseWriter, r *http.Request) {
	mid := h.resolveMerchantID(r)
	if mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, "Merchant not found")
		return
	}
	var rows []struct {
		ID          uuid.UUID  `json:"id"`
		Name        string     `json:"name"`
		Type        string     `json:"type"`
		BudgetTotal int64      `json:"budget_total"`
		BudgetDaily int64      `json:"budget_daily"`
		SpentTotal  int64      `json:"spent_total"`
		BidAmount   int64      `json:"bid_amount"`
		Status      string     `json:"status"`
		StartsAt    *time.Time `json:"starts_at,omitempty"`
		EndsAt      *time.Time `json:"ends_at,omitempty"`
		CreatedAt   time.Time  `json:"created_at"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT id, name, COALESCE(type, 'sponsored_listing') AS type,
		       COALESCE(budget_total, 0) AS budget_total, COALESCE(budget_daily, 0) AS budget_daily,
		       COALESCE(spent_total, 0) AS spent_total, COALESCE(bid_amount, 0) AS bid_amount,
		       COALESCE(status, 'active') AS status, starts_at, ends_at, created_at
		FROM ad_campaigns WHERE merchant_id = ? ORDER BY created_at DESC`, mid).Scan(&rows)
	response.Success(w, http.StatusOK, "Ad campaigns", rows)
}

func (h *Handler) CreateMerchantAd(w http.ResponseWriter, r *http.Request) {
	mid := h.resolveMerchantID(r)
	if mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, "Merchant not found")
		return
	}
	var req struct {
		Name           string  `json:"name"`
		Type           string  `json:"type"`
		BudgetTotalBDT float64 `json:"budget_total_bdt"`
		BudgetDailyBDT float64 `json:"budget_daily_bdt"`
		BidAmountBDT   float64 `json:"bid_amount_bdt"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Name) == "" {
		response.Error(w, http.StatusBadRequest, "Campaign name is required")
		return
	}
	adType := req.Type
	if adType == "" {
		adType = "sponsored_listing"
	}
	if req.BudgetTotalBDT <= 0 {
		req.BudgetTotalBDT = 2000
	}
	if req.BudgetDailyBDT <= 0 {
		req.BudgetDailyBDT = 500
	}
	if req.BidAmountBDT <= 0 {
		req.BidAmountBDT = 15
	}
	id := uuid.New()
	now := time.Now().UTC()
	ends := now.Add(14 * 24 * time.Hour)
	if err := h.db.WithContext(r.Context()).Exec(`
		INSERT INTO ad_campaigns (id, merchant_id, name, type, budget_total, budget_daily, spent_total, bid_amount, status, starts_at, ends_at, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, 0, ?, 'active', ?, ?, now(), now())`,
		id, mid, strings.TrimSpace(req.Name), adType,
		int64(req.BudgetTotalBDT*100), int64(req.BudgetDailyBDT*100), int64(req.BidAmountBDT*100),
		now, ends,
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusCreated, "Ad campaign created", map[string]interface{}{"id": id, "name": req.Name, "status": "active"})
}

func (h *Handler) UpdateMerchantAd(w http.ResponseWriter, r *http.Request) {
	mid := h.resolveMerchantID(r)
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if mid == uuid.Nil || err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid ID")
		return
	}
	var req struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	if err := h.db.WithContext(r.Context()).Exec(`UPDATE ad_campaigns SET status = ?, updated_at = now() WHERE id = ? AND merchant_id = ?`, req.Status, id, mid).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Ad campaign updated", nil)
}

func (h *Handler) DeleteMerchantAd(w http.ResponseWriter, r *http.Request) {
	mid := h.resolveMerchantID(r)
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if mid == uuid.Nil || err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid ID")
		return
	}
	_ = h.db.WithContext(r.Context()).Exec(`DELETE FROM ad_campaigns WHERE id = ? AND merchant_id = ?`, id, mid)
	response.Success(w, http.StatusOK, "Ad campaign deleted", nil)
}

// ── AI Extended Endpoints ───────────────────────────────────────────

func (h *Handler) recordAIAudit(r *http.Request, feature, prompt, resp string, latencyMs int) {
	uid := middleware.GetUserID(r)
	role := middleware.GetUserRole(r)
	if role == "" {
		role = "guest"
	}
	var userPtr *uuid.UUID
	if uid != uuid.Nil {
		userPtr = &uid
	}
	if len(prompt) > 300 {
		prompt = prompt[:300]
	}
	if len(resp) > 300 {
		resp = resp[:300]
	}
	modelName := "gemini-2.0-flash"
	if h.ai != nil && h.ai.Provider() != nil {
		modelName = h.ai.Provider().ModelName()
	}
	middleware.RecordAIRequest(feature)
	_ = h.db.WithContext(r.Context()).Exec(`
		INSERT INTO ai_audit_logs (id, user_id, user_role, feature, provider, model, prompt_preview, response_preview, latency_ms, status, created_at)
		VALUES (gen_random_uuid(), ?, ?, ?, 'gemini', ?, ?, ?, ?, 'success', now())`,
		userPtr, role, feature, modelName, prompt, resp, latencyMs,
	)
}

func (h *Handler) MealPlan(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	var req struct {
		Goal      string  `json:"goal"` // weight_loss, high_protein, family_feast, budget_friendly
		Days      int     `json:"days"`
		BudgetBDT float64 `json:"budget_bdt"`
		Dietary   string  `json:"dietary"` // halal, veg, low_carb, spicy
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request")
		return
	}
	if req.Days <= 0 || req.Days > 7 {
		req.Days = 3
	}
	if req.BudgetBDT <= 0 {
		req.BudgetBDT = 1500
	}

	var products []struct {
		ID           uuid.UUID `json:"id"`
		MerchantID   uuid.UUID `json:"merchant_id"`
		MerchantName string    `json:"merchant_name"`
		Name         string    `json:"name"`
		PricePaisa   int64     `json:"-"`
		PriceBDT     float64   `json:"price_bdt"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT p.id, p.merchant_id, COALESCE(m.business_name, 'Kazi Kitchen') AS merchant_name, p.name, p.price AS price_paisa
		FROM products p
		JOIN merchants m ON m.id = p.merchant_id
		WHERE p.is_available = true AND p.deleted_at IS NULL
		ORDER BY p.is_featured DESC, p.created_at DESC LIMIT 12`).Scan(&products)
	for i := range products {
		products[i].PriceBDT = float64(products[i].PricePaisa) / 100.0
	}

	planText := ""
	prompt := fmt.Sprintf("Create a concise Bengali %d-day meal plan for goal=%s, dietary=%s, budget=৳%.0f using popular Bangladeshi dishes.", req.Days, req.Goal, req.Dietary, req.BudgetBDT)
	if h.ai != nil {
		if gen, err := h.ai.GenerateContent(r.Context(), prompt, "You are KAZI SuperApp AI Nutrition & Meal Planner in Bengali. Be practical, concise, and helpful."); err == nil && gen != "" {
			planText = gen
		}
	}
	if planText == "" {
		planText = fmt.Sprintf("আপনার %d দিনের (%s) মিল প্ল্যান তৈরি হয়েছে — দৈনিক আনুমানিক বাজেট ৳%.0f। নিচের রেডি-টু-কার্ট আইটেমগুলো সরাসরি অর্ডার করতে পারবেন।", req.Days, req.Goal, req.BudgetBDT/float64(req.Days))
	}

	h.recordAIAudit(r, "meal_plan", prompt, planText, int(time.Since(start).Milliseconds()))
	response.Success(w, http.StatusOK, "AI Meal plan generated", map[string]interface{}{
		"summary":            planText,
		"days":               req.Days,
		"budget_bdt":         req.BudgetBDT,
		"suggested_products": products,
	})
}

func (h *Handler) ReviewSummary(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	var req struct {
		MerchantID string `json:"merchant_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	mid, err := uuid.Parse(req.MerchantID)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid merchant_id")
		return
	}
	var revs []struct {
		Rating  float64 `json:"rating"`
		Comment string  `json:"comment"`
	}
	_ = h.db.WithContext(r.Context()).Raw(
		`SELECT rating::float AS rating, COALESCE(comment, '') AS comment FROM reviews WHERE merchant_id = ? ORDER BY created_at DESC LIMIT 30`,
		mid,
	).Scan(&revs)

	var sum float64
	var pos, neg int
	var comments []string
	for _, rv := range revs {
		sum += rv.Rating
		if rv.Rating >= 4 {
			pos++
		} else if rv.Rating <= 2 {
			neg++
		}
		if strings.TrimSpace(rv.Comment) != "" {
			comments = append(comments, rv.Comment)
		}
	}
	avg := 0.0
	if len(revs) > 0 {
		avg = sum / float64(len(revs))
	}
	summary := "গ্রাহকদের রিভিউ অনুযায়ী খাবারের মান ও প্যাকেজিং সন্তোষজনক এবং ডেলিভারি সময়মতো সম্পন্ন হয়েছে।"
	if len(revs) == 0 {
		summary = "এই রেস্তোরাঁয় এখনো কোনো রিভিউ যুক্ত হয়নি — প্রথম রিভিউ দিয়ে অন্যদের সাহায্য করুন!"
	} else if h.ai != nil && len(comments) > 0 {
		joined := strings.Join(comments, " | ")
		if gen, err := h.ai.Summarize(r.Context(), "Summarize these restaurant customer reviews in 2 concise Bengali sentences: "+joined, 180); err == nil && gen != "" {
			summary = gen
		}
	}
	h.recordAIAudit(r, "review_summary", req.MerchantID, summary, int(time.Since(start).Milliseconds()))
	response.Success(w, http.StatusOK, "AI review summary", map[string]interface{}{
		"total_reviews":  len(revs),
		"average_rating": avg,
		"positive_count": pos,
		"negative_count": neg,
		"summary":        summary,
	})
}

func (h *Handler) AdminNLQuery(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	var req struct {
		Question string `json:"question"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Question) == "" {
		response.Error(w, http.StatusBadRequest, "Question is required")
		return
	}

	var kpis struct {
		TotalOrders    int64 `json:"total_orders"`
		DeliveredCount int64 `json:"delivered_orders"`
		TotalGMVPaisa  int64 `json:"total_gmv_paisa"`
		TotalMerchants int64 `json:"total_merchants"`
		TotalUsers     int64 `json:"total_users"`
		ActiveDrivers  int64 `json:"active_drivers"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`SELECT COUNT(*), COUNT(*) FILTER (WHERE status='delivered'), COALESCE(SUM(total_amount) FILTER (WHERE status='delivered'),0) FROM orders`).Row().Scan(&kpis.TotalOrders, &kpis.DeliveredCount, &kpis.TotalGMVPaisa)
	_ = h.db.WithContext(r.Context()).Raw(`SELECT COUNT(*) FROM merchants`).Scan(&kpis.TotalMerchants)
	_ = h.db.WithContext(r.Context()).Raw(`SELECT COUNT(*) FROM users`).Scan(&kpis.TotalUsers)
	_ = h.db.WithContext(r.Context()).Raw(`SELECT COUNT(*) FROM drivers WHERE status IN ('online','busy')`).Scan(&kpis.ActiveDrivers)

	gmvBDT := float64(kpis.TotalGMVPaisa) / 100.0
	contextStr := fmt.Sprintf(
		"Live KAZI SuperApp DB Metrics: TotalOrders=%d, DeliveredOrders=%d, DeliveredGMV=৳%.2f, Merchants=%d, Users=%d, ActiveDrivers=%d.",
		kpis.TotalOrders, kpis.DeliveredCount, gmvBDT, kpis.TotalMerchants, kpis.TotalUsers, kpis.ActiveDrivers,
	)

	answer := fmt.Sprintf("লাইভ ডাটাবেজ বিশ্লেষণ: মোট অর্ডার %dটি (সম্পন্ন %dটি), মোট GMV ৳%.2f, মার্চেন্ট %dটি, ইউজার %d জন এবং সক্রিয় রাইডার %d জন।",
		kpis.TotalOrders, kpis.DeliveredCount, gmvBDT, kpis.TotalMerchants, kpis.TotalUsers, kpis.ActiveDrivers)
	if h.ai != nil {
		if gen, err := h.ai.GenerateContent(r.Context(), contextStr+"\nAdmin Question: "+req.Question, "You are KAZI SuperApp Executive BI Analyst. Answer concisely in Bengali using ONLY the provided live metrics."); err == nil && gen != "" {
			answer = gen
		}
	}

	h.recordAIAudit(r, "admin_nl_query", req.Question, answer, int(time.Since(start).Milliseconds()))
	response.Success(w, http.StatusOK, "NL BI query executed", map[string]interface{}{
		"question": req.Question,
		"answer":   answer,
		"metrics":  kpis,
		"gmv_bdt":  gmvBDT,
	})
}

func (h *Handler) StreamChat(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	var req struct {
		Message string `json:"message"`
		Lang    string `json:"lang"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Message) == "" {
		response.Error(w, http.StatusBadRequest, "message is required")
		return
	}

	reply := "আসসালামু আলাইকুম! আমি কাজী সুপারঅ্যাপ AI অ্যাসিস্ট্যান্ট। খাবার অর্ডার, টার্বো মার্ট, পার্সেল বা যেকোনো সেবায় কীভাবে সাহায্য করতে পারি?"
	if h.ai != nil {
		if gen, err := h.ai.GenerateContent(r.Context(), req.Message, "You are KAZI SuperApp AI Shopping Assistant in Bangladesh. Respond concisely and warmly in Bengali unless asked in English."); err == nil && gen != "" {
			reply = gen
		}
	}

	h.recordAIAudit(r, "chat_stream", req.Message, reply, int(time.Since(start).Milliseconds()))

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	flusher, ok := w.(http.Flusher)

	words := strings.Fields(reply)
	for i, word := range words {
		chunk := word
		if i < len(words)-1 {
			chunk += " "
		}
		b, _ := json.Marshal(map[string]string{"token": chunk})
		fmt.Fprintf(w, "data: %s\n\n", b)
		if ok {
			flusher.Flush()
		}
		time.Sleep(15 * time.Millisecond)
	}
	fmt.Fprintf(w, "data: {\"done\":true}\n\n")
	if ok {
		flusher.Flush()
	}
}

// ── Phase 3: Merchant On-Demand Rider Booking & Order Rider Dispatch ──

func (h *Handler) MerchantNearbyRiders(w http.ResponseWriter, r *http.Request) {
	mid := h.resolveMerchantID(r)
	if mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, "মার্চেন্ট প্রোফাইল পাওয়া যায়নি")
		return
	}

	var shop struct {
		Lat float64 `gorm:"column:lat"`
		Lng float64 `gorm:"column:lng"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT
			COALESCE(ST_Y(location::geometry), 23.7465) AS lat,
			COALESCE(ST_X(location::geometry), 90.3742) AS lng
		FROM merchants WHERE id = ? LIMIT 1
	`, mid).Scan(&shop)
	if shop.Lat == 0 {
		shop.Lat, shop.Lng = 23.7465, 90.3742
	}

	var riders []map[string]interface{}
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT
			d.id,
			COALESCE(u.full_name, 'KAZI Rider') AS full_name,
			COALESCE(u.phone, '') AS phone,
			COALESCE(d.vehicle_type, 'bike') AS vehicle_type,
			COALESCE(d.vehicle_number, '') AS vehicle_number,
			COALESCE(d.rating_avg, 4.9) AS rating_avg,
			d.status,
			CASE WHEN d.current_location IS NOT NULL
				THEN ROUND((ST_Distance(d.current_location, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography) / 1000.0)::numeric, 2)
				ELSE 1.5
			END AS distance_km
		FROM drivers d
		LEFT JOIN users u ON u.id = d.user_id
		WHERE d.status = 'online' AND d.deleted_at IS NULL
		ORDER BY distance_km ASC
		LIMIT 15
	`, shop.Lng, shop.Lat).Scan(&riders)
	if riders == nil {
		riders = []map[string]interface{}{}
	}

	response.Success(w, http.StatusOK, "Nearby online riders", map[string]interface{}{
		"online_count": len(riders),
		"shop_lat":     shop.Lat,
		"shop_lng":     shop.Lng,
		"riders":       riders,
	})
}

func (h *Handler) ListMerchantRiderRequests(w http.ResponseWriter, r *http.Request) {
	mid := h.resolveMerchantID(r)
	if mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, "মার্চেন্ট প্রোফাইল পাওয়া যায়নি")
		return
	}
	uid := middleware.GetUserID(r)

	var rows []map[string]interface{}
	_ = h.db.WithContext(r.Context()).
		Raw(parcelSelectWithDriverSQL+` WHERE p.merchant_id = ? OR (p.user_id = ? AND p.booked_by_role = 'merchant') ORDER BY p.created_at DESC LIMIT 50`, mid, uid).
		Scan(&rows)
	if rows == nil {
		rows = []map[string]interface{}{}
	}
	response.Success(w, http.StatusOK, "Merchant rider requests", rows)
}

func (h *Handler) MerchantBookRider(w http.ResponseWriter, r *http.Request) {
	mid := h.resolveMerchantID(r)
	if mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, "মার্চেন্ট প্রোফাইল পাওয়া যায়নি")
		return
	}
	uid := middleware.GetUserID(r)

	var req struct {
		SenderName     string  `json:"sender_name"`
		SenderPhone    string  `json:"sender_phone"`
		PickupAddress  string  `json:"pickup_address"`
		PickupLat      float64 `json:"pickup_lat"`
		PickupLng      float64 `json:"pickup_lng"`
		ReceiverName   string  `json:"receiver_name"`
		ReceiverPhone  string  `json:"receiver_phone"`
		DropoffAddress string  `json:"dropoff_address"`
		DropoffLat     float64 `json:"dropoff_lat"`
		DropoffLng     float64 `json:"dropoff_lng"`
		ParcelCategory string  `json:"parcel_category"`
		WeightKg       float64 `json:"weight_kg"`
		IsFragile      bool    `json:"is_fragile"`
		CODAmountBDT   float64 `json:"cod_amount_bdt"`
		PaymentMethod  string  `json:"payment_method"`
		Notes          string  `json:"notes"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "অবৈধ রিকোয়েস্ট")
		return
	}
	if strings.TrimSpace(req.ReceiverName) == "" || strings.TrimSpace(req.ReceiverPhone) == "" || strings.TrimSpace(req.DropoffAddress) == "" {
		response.Error(w, http.StatusBadRequest, "কাস্টমারের নাম, ফোন নম্বর ও ডেলিভারি ঠিকানা আবশ্যক")
		return
	}

	// Auto-fill pickup info from Merchant's store profile if not explicitly provided
	var shop struct {
		BusinessName string  `gorm:"column:business_name"`
		Phone        string  `gorm:"column:phone"`
		FullAddress  string  `gorm:"column:full_address"`
		Lat          float64 `gorm:"column:lat"`
		Lng          float64 `gorm:"column:lng"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT
			COALESCE(business_name, 'KAZI Merchant') AS business_name,
			COALESCE(phone, '') AS phone,
			COALESCE(full_address, 'ঢাকা') AS full_address,
			COALESCE(ST_Y(location::geometry), 23.7465) AS lat,
			COALESCE(ST_X(location::geometry), 90.3742) AS lng
		FROM merchants WHERE id = ? LIMIT 1
	`, mid).Scan(&shop)

	if strings.TrimSpace(req.SenderName) == "" {
		req.SenderName = shop.BusinessName
	}
	if strings.TrimSpace(req.SenderPhone) == "" {
		req.SenderPhone = shop.Phone
	}
	if strings.TrimSpace(req.PickupAddress) == "" {
		req.PickupAddress = shop.FullAddress
	}
	if req.PickupLat == 0 {
		req.PickupLat, req.PickupLng = shop.Lat, shop.Lng
	}
	if req.PickupLat == 0 {
		req.PickupLat, req.PickupLng = 23.7465, 90.3742
	}
	if req.DropoffLat == 0 {
		req.DropoffLat, req.DropoffLng = 23.7925, 90.4078
	}
	if req.WeightKg <= 0 {
		req.WeightKg = 1.0
	}
	if req.ParcelCategory == "" {
		req.ParcelCategory = "food"
	}
	if req.PaymentMethod == "" {
		req.PaymentMethod = "cod"
	}

	distKm := parcelHaversineKm(req.PickupLat, req.PickupLng, req.DropoffLat, req.DropoffLng)
	extraDist := math.Max(0, distKm-3.0) * 8.0
	feeBDT := math.Round(60.0 + extraDist + math.Max(0, req.WeightKg-1.0)*20.0)
	if feeBDT < 60 {
		feeBDT = 60
	}
	if req.IsFragile {
		feeBDT += 30
	}
	feePaisa := int64(feeBDT * 100)
	codPaisa := int64(math.Max(0, req.CODAmountBDT) * 100)

	id := uuid.New()
	code := fmt.Sprintf("KZM-%d%03d", time.Now().Unix()%10000, rand.Intn(1000))
	pickupPin := generateParcel4DigitCode()
	deliveryOTP := generateParcel4DigitCode()

	if err := h.db.WithContext(r.Context()).Exec(`
		INSERT INTO parcel_orders (
			id, tracking_code, user_id, merchant_id, booked_by_role,
			sender_name, sender_phone, pickup_address, pickup_lat, pickup_lng,
			receiver_name, receiver_phone, dropoff_address, dropoff_lat, dropoff_lng,
			parcel_category, weight_kg, is_fragile, delivery_fee, cod_amount,
			payment_method, status, notes, pickup_pin, delivery_otp, created_at, updated_at
		) VALUES (?, ?, ?, ?, 'merchant', ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'placed', ?, ?, ?, now(), now())`,
		id, code, uid, mid,
		req.SenderName, req.SenderPhone, req.PickupAddress, req.PickupLat, req.PickupLng,
		req.ReceiverName, req.ReceiverPhone, req.DropoffAddress, req.DropoffLat, req.DropoffLng,
		req.ParcelCategory, req.WeightKg, req.IsFragile, feePaisa, codPaisa,
		req.PaymentMethod, req.Notes, pickupPin, deliveryOTP,
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	var onlineCount int64
	_ = h.db.WithContext(r.Context()).Raw(`SELECT COUNT(*) FROM drivers WHERE status = 'online' AND deleted_at IS NULL`).Scan(&onlineCount)

	response.Success(w, http.StatusCreated, "KAZI রাইডার রিকোয়েস্ট সফলভাবে পাঠানো হয়েছে!", map[string]interface{}{
		"id":                    id,
		"tracking_code":         code,
		"merchant_id":           mid,
		"booked_by_role":        "merchant",
		"delivery_fee":          feeBDT,
		"cod_amount":            codPaisa,
		"distance_km":           math.Round(distKm*10) / 10,
		"pickup_pin":            pickupPin,
		"delivery_otp":          deliveryOTP,
		"status":                "placed",
		"nearby_drivers_online": onlineCount,
	})
}

func (h *Handler) MerchantDispatchOrderRider(w http.ResponseWriter, r *http.Request) {
	mid := h.resolveMerchantID(r)
	if mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, "মার্চেন্ট প্রোফাইল পাওয়া যায়নি")
		return
	}
	orderID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid order ID")
		return
	}

	var req struct {
		AutoAssign bool `json:"auto_assign"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)

	var ord struct {
		ID          uuid.UUID  `gorm:"column:id"`
		OrderNumber string     `gorm:"column:order_number"`
		MerchantID  uuid.UUID  `gorm:"column:merchant_id"`
		DriverID    *uuid.UUID `gorm:"column:driver_id"`
		Status      string     `gorm:"column:status"`
	}
	if err := h.db.WithContext(r.Context()).Table("orders").
		Select("id, order_number, merchant_id, driver_id, status").
		Where("id = ?", orderID).Take(&ord).Error; err != nil {
		response.Error(w, http.StatusNotFound, "অর্ডার পাওয়া যায়নি")
		return
	}
	uid := middleware.GetUserID(r)
	role := strings.ToLower(middleware.GetUserRole(r))
	isAdmin := role == "admin" || role == "super_admin"
	var ownsCount int64
	_ = h.db.WithContext(r.Context()).Raw(`SELECT COUNT(*) FROM merchants WHERE id = ? AND user_id = ?`, ord.MerchantID, uid).Scan(&ownsCount)
	if ord.MerchantID != mid && ownsCount == 0 && !isAdmin {
		response.Error(w, http.StatusForbidden, "এই অর্ডারটি আপনার স্টোরের নয়")
		return
	}
	if ord.Status == "delivered" || ord.Status == "cancelled" {
		response.Error(w, http.StatusBadRequest, "সম্পন্ন বা বাতিল অর্ডারে রাইডার ডাকা যাবে না")
		return
	}

	// If already assigned, return current rider details
	if ord.DriverID != nil {
		var drv map[string]interface{}
		_ = h.db.WithContext(r.Context()).Raw(`
			SELECT d.id, COALESCE(u.full_name, 'KAZI Rider') AS full_name, COALESCE(u.phone, '') AS phone,
			       COALESCE(d.vehicle_type, 'bike') AS vehicle_type, COALESCE(d.vehicle_number, '') AS vehicle_number
			FROM drivers d LEFT JOIN users u ON u.id = d.user_id WHERE d.id = ? LIMIT 1
		`, *ord.DriverID).Scan(&drv)
		response.Success(w, http.StatusOK, "এই অর্ডারে ইতিমধ্যে একজন রাইডার অ্যাসাইন করা আছে", map[string]interface{}{
			"assigned": true,
			"driver":   drv,
		})
		return
	}

	// Ensure order is visible to riders (if still pending, move to confirmed so riders can see & accept it)
	if ord.Status == "pending" {
		_ = h.db.WithContext(r.Context()).Exec(`UPDATE orders SET status = 'confirmed', updated_at = now() WHERE id = ?`, orderID)
	} else {
		_ = h.db.WithContext(r.Context()).Exec(`UPDATE orders SET updated_at = now() WHERE id = ?`, orderID)
	}

	// Count online riders & optionally auto-assign nearest online verified rider
	var candidates []struct {
		ID            uuid.UUID `gorm:"column:id"`
		FullName      string    `gorm:"column:full_name"`
		Phone         string    `gorm:"column:phone"`
		VehicleType   string    `gorm:"column:vehicle_type"`
		VehicleNumber string    `gorm:"column:vehicle_number"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT d.id, COALESCE(u.full_name, 'KAZI Rider') AS full_name, COALESCE(u.phone, '') AS phone,
		       COALESCE(d.vehicle_type, 'bike') AS vehicle_type, COALESCE(d.vehicle_number, '') AS vehicle_number
		FROM drivers d
		LEFT JOIN users u ON u.id = d.user_id
		WHERE d.status = 'online' AND d.deleted_at IS NULL
		ORDER BY d.rating_avg DESC, d.total_deliveries DESC
		LIMIT 10
	`).Scan(&candidates)

	if req.AutoAssign && len(candidates) > 0 {
		chosen := candidates[0]
		res := h.db.WithContext(r.Context()).Exec(
			`UPDATE orders SET driver_id = ?, updated_at = now() WHERE id = ? AND driver_id IS NULL`,
			chosen.ID, orderID,
		)
		if res.Error == nil && res.RowsAffected == 1 {
			response.Success(w, http.StatusOK, fmt.Sprintf("রাইডার %s অর্ডার #%s-এ অ্যাসাইন হয়েছেন!", chosen.FullName, ord.OrderNumber), map[string]interface{}{
				"assigned":               true,
				"online_riders_notified": len(candidates),
				"driver": map[string]interface{}{
					"id":             chosen.ID,
					"full_name":      chosen.FullName,
					"phone":          chosen.Phone,
					"vehicle_type":   chosen.VehicleType,
					"vehicle_number": chosen.VehicleNumber,
				},
			})
			return
		}
	}

	response.Success(w, http.StatusOK, fmt.Sprintf("অর্ডার #%s-এর জন্য %d জন অনলাইন রাইডারকে প্রায়োরিটি ডিসপ্যাচ পাঠানো হয়েছে!", ord.OrderNumber, len(candidates)), map[string]interface{}{
		"assigned":               false,
		"dispatched":             true,
		"online_riders_notified": len(candidates),
	})
}
