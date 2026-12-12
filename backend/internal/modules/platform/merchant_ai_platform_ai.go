package platform

import (
	"encoding/json"
	"fmt"
	"github.com/google/uuid"
	aicore "github.com/kazi/delivery-platform/internal/ai"
	"github.com/kazi/delivery-platform/internal/middleware"
	aimod "github.com/kazi/delivery-platform/internal/modules/ai"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"net/http"
	"strings"
	"time"
)

// ── AI Extended Endpoints ───────────────────────────────────────────

type aiAuditMeta struct {
	Feature    string
	Prompt     string
	Response   string
	TokensIn   int
	TokensOut  int
	LatencyMs  int64
	Cached     bool
	Flagged    bool
	FlagReason string
	Status     string // success, fallback, error, blocked, rate_limited
}

func (h *Handler) recordAIAudit(r *http.Request, feature, prompt, resp string, latencyMs int) {
	h.recordAIAuditFull(r, aiAuditMeta{
		Feature:   feature,
		Prompt:    prompt,
		Response:  resp,
		LatencyMs: int64(latencyMs),
		Status:    "success",
	})
}

func (h *Handler) recordAIAuditFull(r *http.Request, meta aiAuditMeta) {
	uid := middleware.GetUserID(r)
	role := middleware.GetUserRole(r)
	if role == "" {
		if uid == uuid.Nil {
			role = "guest"
		} else {
			role = "customer"
		}
	}

	providerName := "mock"
	modelName := "mock"
	if h.ai != nil && h.ai.Provider() != nil {
		providerName = aicore.ResolveProviderName(h.ai.Provider())
		modelName = h.ai.Provider().ModelName()
	}
	if strings.TrimSpace(meta.Status) == "" {
		meta.Status = "success"
	}

	if h.ai != nil {
		h.ai.RecordAuditLog(r.Context(), aimod.AIAuditEntry{
			UserID:     uid,
			UserRole:   role,
			Feature:    meta.Feature,
			Provider:   providerName,
			Model:      modelName,
			Prompt:     meta.Prompt,
			Response:   meta.Response,
			TokensIn:   meta.TokensIn,
			TokensOut:  meta.TokensOut,
			LatencyMs:  meta.LatencyMs,
			Cached:     meta.Cached,
			Flagged:    meta.Flagged,
			FlagReason: meta.FlagReason,
			Status:     meta.Status,
		})
		return
	}

	var userPtr *uuid.UUID
	if uid != uuid.Nil {
		u := uid
		userPtr = &u
	}
	var flagReasonPtr *string
	if fr := strings.TrimSpace(meta.FlagReason); fr != "" {
		truncated := aicore.TruncateRunes(fr, 500)
		flagReasonPtr = &truncated
	}

	promptPreview := aicore.TruncateRunes(strings.TrimSpace(meta.Prompt), 300)
	respPreview := aicore.TruncateRunes(strings.TrimSpace(meta.Response), 300)

	middleware.RecordAIRequest(meta.Feature)
	_ = h.db.WithContext(r.Context()).Exec(`
		INSERT INTO ai_audit_logs (
			id, user_id, user_role, feature, provider, model,
			prompt_preview, response_preview, tokens_in, tokens_out,
			latency_ms, cached, flagged, flag_reason, status, created_at
		) VALUES (
			gen_random_uuid(), ?, ?, ?, ?, ?,
			?, ?, ?, ?,
			?, ?, ?, ?, ?, now()
		)`,
		userPtr,
		aicore.TruncateRunes(role, 30),
		aicore.TruncateRunes(meta.Feature, 60),
		aicore.TruncateRunes(providerName, 30),
		aicore.TruncateRunes(modelName, 80),
		promptPreview,
		respPreview,
		meta.TokensIn,
		meta.TokensOut,
		int(meta.LatencyMs),
		meta.Cached,
		meta.Flagged,
		flagReasonPtr,
		aicore.TruncateRunes(meta.Status, 20),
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
	auditStatus := "fallback"
	prompt := fmt.Sprintf("Create a concise %d-day meal plan for goal=%s, dietary=%s, budget=BDT %.0f using popular local dishes.", req.Days, req.Goal, req.Dietary, req.BudgetBDT)
	if h.ai != nil {
		gen, err := h.ai.GenerateContent(aimod.WithSkipAudit(r.Context()), prompt, "You are KAZI SuperApp AI Nutrition & Meal Planner. Be practical, concise, and helpful.")
		if err == nil && gen != "" {
			planText = gen
			auditStatus = "success"
		} else if err != nil {
			auditStatus = "error"
		}
	}
	if planText == "" {
		planText = fmt.Sprintf("Your %d-day (%s) meal plan is ready with an estimated daily budget of BDT %.0f. You can order the ready-to-cart items below directly.", req.Days, req.Goal, req.BudgetBDT/float64(req.Days))
	}

	h.recordAIAuditFull(r, aiAuditMeta{
		Feature:   "meal_plan",
		Prompt:    prompt,
		Response:  planText,
		LatencyMs: time.Since(start).Milliseconds(),
		Status:    auditStatus,
	})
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
	rawID := strings.TrimSpace(req.MerchantID)
	mid, err := uuid.Parse(rawID)
	if err != nil {
		if rawID != "" {
			var resolved uuid.UUID
			if qErr := h.db.WithContext(r.Context()).Raw(
				`SELECT id FROM merchants WHERE slug = ? AND deleted_at IS NULL LIMIT 1`,
				rawID,
			).Scan(&resolved).Error; qErr == nil && resolved != uuid.Nil {
				mid = resolved
			}
		}
		if mid == uuid.Nil {
			response.Success(w, http.StatusOK, "AI review summary", map[string]interface{}{
				"total_reviews":  0,
				"average_rating": 0.0,
				"positive_count": 0,
				"negative_count": 0,
				"summary":        "This store has no reviews yet — be the first to leave a review and help others!",
			})
			return
		}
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
	summary := "Based on customer reviews, food quality and packaging are satisfactory and deliveries arrive on time."
	auditStatus := "fallback"
	if len(revs) == 0 {
		summary = "This restaurant has no reviews yet — be the first to leave a review and help others!"
	} else if h.ai != nil && len(comments) > 0 {
		joined := strings.Join(comments, " | ")
		gen, err := h.ai.Summarize(aimod.WithSkipAudit(r.Context()), "Summarize these restaurant customer reviews in 2 concise Bengali sentences: "+joined, 180)
		if err == nil && gen != "" {
			summary = gen
			auditStatus = "success"
		} else if err != nil {
			auditStatus = "error"
		}
	}
	h.recordAIAuditFull(r, aiAuditMeta{
		Feature:   "review_summary",
		Prompt:    req.MerchantID,
		Response:  summary,
		LatencyMs: time.Since(start).Milliseconds(),
		Status:    auditStatus,
	})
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
		"Live KAZI SuperApp DB Metrics: TotalOrders=%d, DeliveredOrders=%d, DeliveredGMV=BDT %.2f, Merchants=%d, Users=%d, ActiveDrivers=%d.",
		kpis.TotalOrders, kpis.DeliveredCount, gmvBDT, kpis.TotalMerchants, kpis.TotalUsers, kpis.ActiveDrivers,
	)

	answer := fmt.Sprintf("Live database summary: %d total orders (%d delivered), total GMV BDT %.2f, %d merchants, %d users, and %d active riders.",
		kpis.TotalOrders, kpis.DeliveredCount, gmvBDT, kpis.TotalMerchants, kpis.TotalUsers, kpis.ActiveDrivers)
	auditStatus := "fallback"
	if h.ai != nil {
		gen, err := h.ai.GenerateContent(aimod.WithSkipAudit(r.Context()), contextStr+"\nAdmin Question: "+req.Question, "You are KAZI SuperApp Executive BI Analyst. Answer concisely in Bengali using ONLY the provided live metrics.")
		if err == nil && gen != "" {
			answer = gen
			auditStatus = "success"
		} else if err != nil {
			auditStatus = "error"
		}
	}

	h.recordAIAuditFull(r, aiAuditMeta{
		Feature:   "admin_nl_query",
		Prompt:    req.Question,
		Response:  answer,
		LatencyMs: time.Since(start).Milliseconds(),
		Status:    auditStatus,
	})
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

	reply := "Hello! I'm the KAZI SuperApp AI Assistant. How can I help you with food orders, Turbo Mart, parcels, or any other service?"
	auditStatus := "fallback"
	if h.ai != nil {
		gen, err := h.ai.GenerateContent(aimod.WithSkipAudit(r.Context()), req.Message, "You are KAZI SuperApp AI Shopping Assistant in Bangladesh. Respond concisely and warmly in Bengali unless asked in English.")
		if err == nil && gen != "" {
			reply = gen
			auditStatus = "success"
		} else if err != nil {
			auditStatus = "error"
		}
	}

	h.recordAIAuditFull(r, aiAuditMeta{
		Feature:   "chat_stream",
		Prompt:    req.Message,
		Response:  reply,
		LatencyMs: time.Since(start).Milliseconds(),
		Status:    auditStatus,
	})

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
