package ai

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	aicore "github.com/kazi/delivery-platform/internal/ai"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/modules/notification"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/kazi/delivery-platform/internal/storage"
	"github.com/redis/go-redis/v9"
)

type AIHandler struct {
	service  *AIService
	s3       *storage.S3Client
	rdb      *redis.Client
	notifHub *notification.NotificationHub
}

func NewAIHandler(service *AIService) *AIHandler {
	return &AIHandler{service: service}
}

func (h *AIHandler) SetNotifHub(hub *notification.NotificationHub) {
	h.notifHub = hub
}

func (h *AIHandler) SetStorage(s3 *storage.S3Client) {
	h.s3 = s3
}

func (h *AIHandler) SetRedis(rdb *redis.Client) {
	h.rdb = rdb
}

func (h *AIHandler) rateLimitMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if h.service != nil && h.service.Limiter() != nil {
			userID := middleware.GetUserID(r)
			if userID != uuid.Nil {
				role := middleware.GetUserRole(r)
				if role == "admin" || role == "super_admin" {
					next.ServeHTTP(w, r)
					return
				}
				isPremium := role == "merchant"
				allowed, remaining, err := h.service.Limiter().Allow(r.Context(), userID, isPremium)
				if err == nil {
					w.Header().Set("X-AI-RateLimit-Remaining", strconv.Itoa(remaining))
					if !allowed {
						h.service.RecordAuditLog(r.Context(), AIAuditEntry{
							UserID:   userID,
							UserRole: role,
							Feature:  strings.TrimPrefix(r.URL.Path, "/api/v1/ai/"),
							Model:    "rate_limited",
							Prompt:   r.Method + " " + r.URL.Path,
							Status:   "rate_limited",
							Note:     "Daily AI quota exceeded",
						})
						response.Error(w, http.StatusTooManyRequests, "Daily AI quota exceeded. Please try again tomorrow.")
						return
					}
				}
			}
		}
		next.ServeHTTP(w, r)
	})
}

func (h *AIHandler) RegisterRoutes(r chi.Router, authMw func(http.Handler) http.Handler) {
	r.Get("/status", h.GetStatus)
	r.Get("/trending", h.GetTrending)
	r.Get("/suggestions", h.GetSuggestions)
	r.Get("/recommendations", h.GetRecommendations)
	r.With(middleware.RateLimitMiddleware(h.rdb, "ai_nlp_search", 30, 10*time.Minute)).Post("/search/nlp", h.NLPSearch)
	r.With(middleware.RateLimitMiddleware(h.rdb, "ai_support_chat", 20, 10*time.Minute)).Post("/support/chat", h.SupportChat)
	r.With(middleware.RateLimitMiddleware(h.rdb, "ai_public_chat", 20, 10*time.Minute)).Post("/chat/public", h.PublicChat)
	r.With(middleware.RateLimitMiddleware(h.rdb, "ai_scan_rx", 6, 15*time.Minute)).Post("/scan-prescription", h.ScanPrescription)
	r.Get("/vertical-visibility", h.GetPublicVerticalVisibility)

	// Unified 4-Role KAZI AI Copilot chat (guests allowed for customer portal; IP-rate-limited + per-user daily quota)
	r.With(middleware.RateLimitMiddleware(h.rdb, "ai_copilot_ip", 25, 10*time.Minute), h.rateLimitMiddleware).Post("/copilot/chat", h.CopilotChat)
	r.Get("/copilot/threads/current", h.GetCopilotCurrentThread)
	r.Get("/copilot/threads/{id}/messages", h.GetCopilotThreadMessages)

	r.Group(func(r chi.Router) {
		r.Use(authMw)
		r.Get("/chat/{conversationId}/history", h.GetChatHistory)

		r.Group(func(limited chi.Router) {
			limited.Use(h.rateLimitMiddleware)
			limited.Post("/copilot/confirm", h.CopilotConfirm)
			limited.Post("/copilot/cancel", h.CopilotCancel)
			limited.Post("/chat", h.Chat)
			limited.Post("/chat/stream", h.ChatStream)
			limited.Post("/translate", h.Translate)
			limited.Post("/summarize", h.Summarize)
			limited.Post("/generate", h.GenerateContent)

			// Role-scoped Portal Vision Search (Merchant, Rider, Admin)
			limited.With(middleware.RequireRole("merchant", "driver", "rider", "admin", "super_admin")).
				Post("/portal-search/vision", h.PortalVisionSearch)

			// Phase 3: Merchant Portal AI (role-restricted)
			limited.Group(func(m chi.Router) {
				m.Use(middleware.RequireRole("merchant", "admin", "super_admin"))
				m.Post("/catalog-assist", h.CatalogAssist)
				m.Post("/merchant/menu-gen", h.MerchantMenuGen)
				m.Post("/merchant/copilot", h.MerchantCopilot)
				m.Post("/merchant/review-reply", h.MerchantReviewReply)
				m.Post("/ads/optimize", h.OptimizeAdVariants)
				m.Post("/ads/poster", h.GenerateAdPosterSpec)
			})

			// Phase 4: Rider Portal AI (role-restricted)
			limited.Group(func(d chi.Router) {
				d.Use(middleware.RequireRole("driver", "rider", "admin", "super_admin"))
				d.Post("/rider/route-advice", h.RiderRouteAdvice)
			})
		})
	})
}

func (h *AIHandler) NLPSearch(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Query string  `json:"query"`
		Lat   float64 `json:"lat"`
		Lng   float64 `json:"lng"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Query) == "" {
		response.Error(w, http.StatusBadRequest, "query is required")
		return
	}

	result, err := h.service.NLPSearch(r.Context(), req.Query, req.Lat, req.Lng)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "nlp search error: "+err.Error())
		return
	}

	response.Success(w, http.StatusOK, "NLP Search Results", result)
}

func (h *AIHandler) SupportChat(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	var req SupportChatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	result, err := h.service.HandleSupportChat(r.Context(), userID, req.Message, req.Language)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "support chat error: "+err.Error())
		return
	}

	response.Success(w, http.StatusOK, "support chat response", result)
}

func (h *AIHandler) PublicChat(w http.ResponseWriter, r *http.Request) {
	var req ChatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Message == "" {
		response.Error(w, http.StatusBadRequest, "message is required")
		return
	}

	userID := middleware.GetUserID(r)
	resp, err := h.service.HandleChat(r.Context(), userID, req)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "chat error: "+err.Error())
		return
	}

	response.Success(w, http.StatusOK, "chat response", resp)
}

func (h *AIHandler) GetStatus(w http.ResponseWriter, r *http.Request) {
	provider := h.service.Provider()
	providerName := aicore.ResolveProviderName(provider)
	var modelName string
	available := false
	if provider != nil {
		modelName = provider.ModelName()
		available = provider.IsAvailable()
	}

	response.Success(w, http.StatusOK, "AI Core Status", map[string]interface{}{
		"provider":     providerName,
		"model":        modelName,
		"is_available": available,
		"cache":        h.service.Cache() != nil,
		"rate_limit":   h.service.Limiter() != nil,
	})
}

func (h *AIHandler) Translate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Text       string `json:"text"`
		SourceLang string `json:"source_lang"`
		TargetLang string `json:"target_lang"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Text == "" {
		response.Error(w, http.StatusBadRequest, "text is required")
		return
	}
	if req.SourceLang == "" {
		req.SourceLang = "en"
	}
	if req.TargetLang == "" {
		req.TargetLang = "bn"
	}

	translated, err := h.service.Translate(r.Context(), req.Text, req.SourceLang, req.TargetLang)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "translated text", map[string]string{
		"translated":  translated,
		"source_lang": req.SourceLang,
		"target_lang": req.TargetLang,
	})
}

func (h *AIHandler) Summarize(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Text      string `json:"text"`
		MaxTokens int    `json:"max_tokens"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Text == "" {
		response.Error(w, http.StatusBadRequest, "text is required")
		return
	}

	summary, err := h.service.Summarize(r.Context(), req.Text, req.MaxTokens)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "summary", map[string]string{
		"summary": summary,
	})
}

func (h *AIHandler) GenerateContent(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Prompt            string `json:"prompt"`
		SystemInstruction string `json:"system_instruction"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Prompt == "" {
		response.Error(w, http.StatusBadRequest, "prompt is required")
		return
	}

	content, err := h.service.GenerateContent(r.Context(), req.Prompt, req.SystemInstruction)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "generated content", map[string]string{
		"content": content,
	})
}

func (h *AIHandler) Chat(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "login required")
		return
	}

	var req ChatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Message == "" {
		response.Error(w, http.StatusBadRequest, "message is required")
		return
	}

	resp, err := h.service.HandleChat(r.Context(), userID, req)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "chat error")
		return
	}

	response.Success(w, http.StatusOK, "chat response", resp)
}

func (h *AIHandler) ChatStream(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "login required")
		return
	}

	var req ChatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Message == "" {
		response.Error(w, http.StatusBadRequest, "message is required")
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		response.Error(w, http.StatusInternalServerError, "streaming not supported")
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	flusher.Flush()

	resp, err := h.service.HandleChat(r.Context(), userID, req)
	if err != nil {
		sseData, _ := json.Marshal(map[string]string{"error": "chat error"})
		fmt.Fprintf(w, "data: %s\n\n", sseData)
		flusher.Flush()
		return
	}

	words := strings.Fields(resp.Reply)
	for i, word := range words {
		token := word
		if i < len(words)-1 {
			token += " "
		}
		sseData, _ := json.Marshal(map[string]string{"token": token})
		fmt.Fprintf(w, "data: %s\n\n", sseData)
		flusher.Flush()
	}

	if resp.Action != nil {
		actionData, _ := json.Marshal(map[string]interface{}{
			"action": resp.Action,
			"intent": resp.Intent,
		})
		fmt.Fprintf(w, "data: %s\n\n", actionData)
		flusher.Flush()
	}

	if len(resp.Suggestions) > 0 {
		sugData, _ := json.Marshal(map[string]interface{}{"suggestions": resp.Suggestions})
		fmt.Fprintf(w, "data: %s\n\n", sugData)
		flusher.Flush()
	}

	doneData, _ := json.Marshal(map[string]interface{}{
		"done":            true,
		"conversation_id": resp.ConversationID,
		"intent":          resp.Intent,
	})
	fmt.Fprintf(w, "data: %s\n\n", doneData)
	flusher.Flush()
}

func (h *AIHandler) GetChatHistory(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "login required")
		return
	}

	convIDStr := chi.URLParam(r, "conversationId")
	convID, err := uuid.Parse(convIDStr)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid conversation id")
		return
	}

	messages, err := h.service.GetConversationHistory(r.Context(), userID, convID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "history error")
		return
	}

	response.Success(w, http.StatusOK, "conversation history", messages)
}

func (h *AIHandler) GetRecommendations(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)

	lat, _ := strconv.ParseFloat(r.URL.Query().Get("lat"), 64)
	lng, _ := strconv.ParseFloat(r.URL.Query().Get("lng"), 64)
	if lat == 0 && lng == 0 {
		if defLat, defLng, ok := middleware.GetDefaultCoordsFromContext(r.Context()); ok {
			lat, lng = defLat, defLng
		}
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

	items, err := h.service.GetPersonalizedRecommendations(r.Context(), userID, lat, lng, limit)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "recommendation error")
		return
	}

	response.Success(w, http.StatusOK, "recommendations", items)
}

func (h *AIHandler) GetSuggestions(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	if query == "" {
		response.Error(w, http.StatusBadRequest, "query required")
		return
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

	suggestions, err := h.service.GetSmartSuggestions(r.Context(), query, limit)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "suggestions error")
		return
	}

	response.Success(w, http.StatusOK, "suggestions", suggestions)
}

func (h *AIHandler) GetTrending(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	lat, _ := strconv.ParseFloat(r.URL.Query().Get("lat"), 64)
	lng, _ := strconv.ParseFloat(r.URL.Query().Get("lng"), 64)
	items, err := h.service.GetTrendingItems(r.Context(), limit, lat, lng)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "trending error")
		return
	}

	response.Success(w, http.StatusOK, "trending items", items)
}

// ── Phase 3: Merchant AI Handlers ────────────────────────────────────

func writeMerchantAIError(w http.ResponseWriter, prefix string, err error) {
	var govErr merchantAIGovernanceError
	if errors.As(err, &govErr) || strings.Contains(strings.ToLower(err.Error()), "paused by admin governance") {
		response.Error(w, http.StatusServiceUnavailable, err.Error())
		return
	}
	var valErr merchantAIValidationError
	if errors.As(err, &valErr) {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Error(w, http.StatusInternalServerError, prefix+": "+err.Error())
}

func (h *AIHandler) MerchantMenuGen(w http.ResponseWriter, r *http.Request) {
	var req MenuGenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if strings.TrimSpace(req.ItemName) == "" {
		response.Error(w, http.StatusBadRequest, "item_name is required")
		return
	}

	result, err := h.service.GenerateMenuDescription(r.Context(), req)
	if err != nil {
		writeMerchantAIError(w, "menu generation error", err)
		return
	}

	response.Success(w, http.StatusOK, "menu description generated", result)
}

func (h *AIHandler) MerchantCopilot(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	userRole := middleware.GetUserRole(r)
	var req MerchantCopilotRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if strings.TrimSpace(req.Message) == "" && strings.TrimSpace(req.Question) != "" {
		req.Message = req.Question
	}
	if strings.TrimSpace(req.Message) == "" {
		response.Error(w, http.StatusBadRequest, "message is required")
		return
	}

	result, err := h.service.HandleMerchantCopilotWithRole(r.Context(), userID, userRole, req)
	if err != nil {
		writeMerchantAIError(w, "copilot error", err)
		return
	}

	response.Success(w, http.StatusOK, "copilot response", result)
}

func (h *AIHandler) MerchantReviewReply(w http.ResponseWriter, r *http.Request) {
	var req ReviewReplyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if strings.TrimSpace(req.ReviewText) == "" {
		response.Error(w, http.StatusBadRequest, "review_text is required")
		return
	}

	result, err := h.service.GenerateReviewReply(r.Context(), req)
	if err != nil {
		writeMerchantAIError(w, "review reply error", err)
		return
	}

	response.Success(w, http.StatusOK, "review reply generated", result)
}

// ── Phase 4: Rider AI Handler ────────────────────────────────────────

func (h *AIHandler) RiderRouteAdvice(w http.ResponseWriter, r *http.Request) {
	var req RiderRouteAdviceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	result, err := h.service.GetRiderRouteAdvice(r.Context(), req)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "route advice error: "+err.Error())
		return
	}

	response.Success(w, http.StatusOK, "rider route advice", result)
}

// ScanPrescription converts an uploaded prescription image (.webp/.jpg/.png) into a structured digital text version.
func (h *AIHandler) ScanPrescription(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ImageURL string `json:"image_url"`
		OrderID  string `json:"order_id,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.ImageURL) == "" {
		response.Error(w, http.StatusBadRequest, "image_url is required")
		return
	}

	httpClient := &http.Client{Timeout: 10 * time.Second}
	imgURL := strings.TrimSpace(req.ImageURL)
	if strings.HasPrefix(imgURL, "/") {
		imgURL = "http://127.0.0.1:8000" + imgURL
	}
	resp, err := httpClient.Get(imgURL)
	if err != nil || resp.StatusCode >= 400 {
		response.Success(w, http.StatusOK, "Digital scan fallback", map[string]any{
			"digital_text": "Unable to auto-read prescription image clearly. Pharmacy can use 'View Original' fallback.",
			"confidence":   0.0,
			"needs_review": true,
		})
		return
	}
	defer resp.Body.Close()
	imgBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	mimeType := resp.Header.Get("Content-Type")
	if mimeType == "" {
		mimeType = "image/webp"
	}

	digitalText := "Prescription uploaded (review medicines with pharmacist)"
	confidence := 0.5
	needsReview := true

	if gp, ok := h.service.Provider().(*aicore.GeminiProvider); ok && len(imgBytes) > 0 {
		prompt := `Read this medical prescription carefully and list every medicine in plain, clear structured text:
- Medicine Name & Strength (e.g. Napa Extend 665mg)
- Quantity / Duration (e.g. 10 tablets / 5 days)
- Dosage instructions (e.g. 1+0+1 after meal)
- Doctor / Clinic name & Date if visible.
If handwriting is unclear, explicitly mark [UNCLEAR - check original image].`
		sys := "You are a clinical pharmacy prescription digitizer. Be accurate, concise, and never invent medicine names."
		if out, aerr := gp.AnalyzeImage(r.Context(), imgBytes, mimeType, prompt, sys); aerr == nil && strings.TrimSpace(out) != "" {
			digitalText = strings.TrimSpace(out)
			confidence = 0.9
			needsReview = strings.Contains(strings.ToUpper(digitalText), "UNCLEAR")
		}
	}

	if oid, oerr := uuid.Parse(strings.TrimSpace(req.OrderID)); oerr == nil && h.service.db != nil {
		patch, _ := json.Marshal(map[string]any{
			"prescription_digital":      digitalText,
			"prescription_original_url": strings.TrimSpace(req.ImageURL),
			"prescription_scanned_at":   time.Now().UTC().Format(time.RFC3339),
			"prescription_needs_review": needsReview,
		})
		_ = h.service.db.WithContext(r.Context()).Exec(`
			UPDATE orders SET metadata = COALESCE(metadata, '{}'::jsonb) || ?::jsonb, updated_at = now()
			WHERE id = ?
		`, string(patch), oid).Error
	}

	response.Success(w, http.StatusOK, "Prescription digitized", map[string]any{
		"digital_text": digitalText,
		"confidence":   confidence,
		"needs_review": needsReview,
		"original_url": strings.TrimSpace(req.ImageURL),
	})
}

func (h *AIHandler) GetPublicVerticalVisibility(w http.ResponseWriter, r *http.Request) {
	if h.service == nil || h.service.db == nil {
		response.Success(w, http.StatusOK, "Vertical visibility", map[string]any{"rules": []any{}})
		return
	}
	var raw string
	err := h.service.db.WithContext(r.Context()).
		Raw(`SELECT value FROM system_settings WHERE key = 'platform.vertical_visibility' LIMIT 1`).
		Scan(&raw).Error
	if err != nil || strings.TrimSpace(raw) == "" {
		response.Success(w, http.StatusOK, "Vertical visibility", map[string]any{"rules": []any{}})
		return
	}
	var parsed any
	if json.Unmarshal([]byte(raw), &parsed) != nil {
		response.Success(w, http.StatusOK, "Vertical visibility", map[string]any{"rules": []any{}})
		return
	}
	response.Success(w, http.StatusOK, "Vertical visibility", parsed)
}

func (h *AIHandler) CopilotChat(w http.ResponseWriter, r *http.Request) {
	var req CopilotChatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if strings.TrimSpace(req.Message) == "" {
		response.Error(w, http.StatusBadRequest, "message is required")
		return
	}

	userID := middleware.GetUserID(r)
	userRole := middleware.GetUserRole(r)
	gc := middleware.GetGeoContext(r)
	adminAccess := middleware.GetAdminAccess(r)
	if adminAccess == nil && (userRole == "admin" || userRole == "super_admin") && h.service != nil && h.service.db != nil {
		adminAccess, _ = middleware.ResolveAdminAccess(r.Context(), h.service.db, nil, userID, userRole)
	}

	caller, err := h.service.ResolveCopilotCaller(r.Context(), userID, userRole, req.Portal, req.CurrentPath, req.ImageURL, gc, adminAccess)
	if err != nil {
		var actErr *CopilotActionError
		if errors.As(err, &actErr) {
			response.Error(w, actErr.Status, actErr.Message)
			return
		}
		response.Error(w, http.StatusForbidden, err.Error())
		return
	}

	// Persist Customer, Merchant & Rider threads in ai_conversations + ai_messages and enforce AI ON/OFF gate
	persistLive := caller.Portal == "customer" || caller.Portal == "merchant" || caller.Portal == "rider"
	var convID uuid.UUID
	var liveThread LiveChatThreadSummary
	if persistLive && h.service != nil && h.service.db != nil {
		convID = NormalizeConversationUUID(req.ConversationID)
		req.ConversationID = convID.String()
		thread, userMsg, hasAdminReply, upErr := h.service.UpsertLiveChatUserMessage(
			r.Context(), caller, convID, req.SessionKey, req.Message, req.ImageURL,
		)
		if upErr == nil {
			liveThread = thread
			BroadcastLiveChatEvent(h.notifHub, "live_chat_message", thread, &userMsg)
			policy := LoadLiveChatPolicy(r.Context(), h.service.db)
			if !ShouldAIReply(caller.Portal, thread.AIEnabled, thread.HandledBy, policy) {
				replyText := ""
				if !hasAdminReply {
					replyText = policy.HumanWaitReply
				}
				response.Success(w, http.StatusOK, "Message received by live support", &CopilotChatResponse{
					Reply:             replyText,
					ConversationID:    convID.String(),
					Portal:            caller.Portal,
					AIEnabled:         false,
					HandledBy:         "human_admin",
					AssignedAdminName: thread.AssignedAdminName,
					SkipAutoBubble:    hasAdminReply,
				})
				return
			}
		}
	}

	started := time.Now()
	resp, err := h.service.HandleCopilotChat(r.Context(), caller, req)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Copilot failed to respond", err.Error())
		return
	}
	resp.AIEnabled = true
	resp.HandledBy = "ai"
	if persistLive && convID != uuid.Nil && h.service != nil && h.service.db != nil {
		resp.ConversationID = convID.String()
		updatedThread, aiMsg, saveErr := h.service.SaveLiveChatReply(
			r.Context(), convID, "ai", nil, "Kazi AI", resp.Reply, "", 0, int(time.Since(started).Milliseconds()), false,
		)
		if saveErr == nil {
			liveThread = updatedThread
			BroadcastLiveChatEvent(h.notifHub, "live_chat_message", liveThread, &aiMsg)
		}
	}
	response.Success(w, http.StatusOK, "Copilot response generated", resp)
}

func (h *AIHandler) CopilotConfirm(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ActionID string `json:"action_id"`
		Portal   string `json:"portal"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.ActionID) == "" {
		response.Error(w, http.StatusBadRequest, "action_id is required")
		return
	}

	userID := middleware.GetUserID(r)
	userRole := middleware.GetUserRole(r)
	gc := middleware.GetGeoContext(r)
	adminAccess := middleware.GetAdminAccess(r)
	if adminAccess == nil && (userRole == "admin" || userRole == "super_admin") && h.service != nil && h.service.db != nil {
		adminAccess, _ = middleware.ResolveAdminAccess(r.Context(), h.service.db, nil, userID, userRole)
	}

	caller, err := h.service.ResolveCopilotCaller(r.Context(), userID, userRole, req.Portal, "", "", gc, adminAccess)
	if err != nil {
		var actErr *CopilotActionError
		if errors.As(err, &actErr) {
			response.Error(w, actErr.Status, actErr.Message)
			return
		}
		response.Error(w, http.StatusForbidden, err.Error())
		return
	}

	res, err := h.service.ConfirmCopilotAction(r.Context(), caller, strings.TrimSpace(req.ActionID))
	if err != nil {
		var actErr *CopilotActionError
		if errors.As(err, &actErr) {
			response.Error(w, actErr.Status, actErr.Message)
			return
		}
		response.Error(w, http.StatusInternalServerError, "Failed to confirm action", err.Error())
		return
	}
	response.Success(w, http.StatusOK, res.Message, res)
}

func (h *AIHandler) CopilotCancel(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ActionID string `json:"action_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.ActionID) == "" {
		response.Error(w, http.StatusBadRequest, "action_id is required")
		return
	}
	caller := CopilotCallerContext{
		UserID: middleware.GetUserID(r),
		Role:   middleware.GetUserRole(r),
	}
	if err := h.service.CancelCopilotAction(caller, strings.TrimSpace(req.ActionID)); err != nil {
		var actErr *CopilotActionError
		if errors.As(err, &actErr) {
			response.Error(w, actErr.Status, actErr.Message)
			return
		}
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Action cancelled", map[string]any{"cancelled": true})
}
