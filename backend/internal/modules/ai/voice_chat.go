package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	aicore "github.com/kazi/delivery-platform/internal/ai"
	"github.com/kazi/delivery-platform/internal/models"
	"gorm.io/gorm"
)

type ChatRequest struct {
	ConversationID string  `json:"conversation_id,omitempty"`
	Message        string  `json:"message"`
	Language       string  `json:"language,omitempty"`
	Lat            float64 `json:"lat,omitempty"`
	Lng            float64 `json:"lng,omitempty"`
}

type ChatAction struct {
	Type    string      `json:"type"`
	Payload interface{} `json:"payload,omitempty"`
}

type ChatResponse struct {
	ConversationID string      `json:"conversation_id"`
	Reply          string      `json:"reply"`
	Intent         string      `json:"intent,omitempty"`
	Action         *ChatAction `json:"action,omitempty"`
	Suggestions    []string    `json:"suggestions,omitempty"`
}

type intentResult struct {
	intent    string
	action    *ChatAction
	reply     string
	model     string
	tokensIn  int
	tokensOut int
	status    string
}

func (s *AIService) HandleChat(ctx context.Context, userID uuid.UUID, req ChatRequest) (*ChatResponse, error) {
	start := time.Now()

	lang := req.Language
	if lang == "" {
		lang = "bn"
	}

	// 1. Rate Limiting Check
	if s.limiter != nil && userID != uuid.Nil {
		allowed, _, err := s.limiter.Allow(ctx, userID, false)
		if err == nil && !allowed {
			reply := "আজকের জন্য আপনার দৈনিক AI রিকোয়েস্ট সীমা শেষ হয়েছে। অনুগ্রহ করে আগামীকাল চেষ্টা করুন।"
			if lang == "en" {
				reply = "Your daily AI request limit has been reached. Please try again tomorrow."
			}
			s.RecordAuditLog(ctx, AIAuditEntry{
				UserID:    userID,
				Feature:   "customer_chat",
				Model:     "rate_limited",
				Prompt:    req.Message,
				Response:  reply,
				LatencyMs: time.Since(start).Milliseconds(),
				Status:    "rate_limited",
				Note:      "daily rate limit exceeded",
			})
			return &ChatResponse{
				ConversationID: req.ConversationID,
				Reply:          reply,
				Intent:         "rate_limited",
				Suggestions:    s.getSuggestions("help", lang),
			}, nil
		}
	}

	// 2. Cache Check (Exact message match)
	if s.cache != nil {
		if cached, hit := s.cache.Get(ctx, "chat", req.Message); hit && cached != nil {
			s.RecordAuditLog(ctx, AIAuditEntry{
				UserID:    userID,
				Feature:   "customer_chat",
				Model:     cached.Model,
				Prompt:    req.Message,
				Response:  cached.Content,
				LatencyMs: time.Since(start).Milliseconds(),
				Cached:    true,
				Status:    "success",
				Note:      "intent=cached_response",
			})
			return &ChatResponse{
				ConversationID: req.ConversationID,
				Reply:          cached.Content,
				Intent:         "cached_response",
				Suggestions:    s.getSuggestions("general", lang),
			}, nil
		}
	}

	var conv models.AIConversation
	if req.ConversationID != "" {
		convID, err := uuid.Parse(req.ConversationID)
		if err == nil {
			if userID != uuid.Nil {
				s.db.WithContext(ctx).Where("id = ? AND user_id = ?", convID, userID).First(&conv)
			} else {
				s.db.WithContext(ctx).Where("id = ?", convID).First(&conv)
			}
		}
	}

	if conv.ID == uuid.Nil {
		var uid *uuid.UUID
		if userID != uuid.Nil {
			u := userID
			uid = &u
		}
		conv = models.AIConversation{
			UserID:   uid,
			Language: lang,
			IsActive: true,
		}
		if err := s.db.WithContext(ctx).Create(&conv).Error; err != nil {
			return nil, fmt.Errorf("create conversation: %w", err)
		}
	}

	userMsg := models.AIMessage{
		ConversationID: conv.ID,
		Role:           "user",
		Content:        req.Message,
	}
	s.db.WithContext(ctx).Create(&userMsg)

	lat, lng := req.Lat, req.Lng
	if lat == 0 && lng == 0 {
		lat, lng = 23.7461, 90.3742
	}

	var result intentResult
	var agentSuggestions []string

	if s.provider != nil && s.provider.IsAvailable() {
		state := &AgentState{
			ConversationID: conv.ID,
			UserID:         userID,
			Lang:           lang,
			Lat:            lat,
			Lng:            lng,
		}

		// Restore pending cart from previous message if awaiting confirmation
		var lastCartAction struct {
			ActionPayload json.RawMessage `gorm:"column:action_payload"`
		}
		if err := s.db.WithContext(ctx).Raw(`
			SELECT action_payload FROM ai_messages
			WHERE conversation_id = ? AND role = 'assistant' AND action_type = 'cart_preview'
			ORDER BY created_at DESC LIMIT 1`, conv.ID,
		).Scan(&lastCartAction).Error; err == nil && len(lastCartAction.ActionPayload) > 0 {
			var preview aicore.CartPreview
			if err := json.Unmarshal(lastCartAction.ActionPayload, &preview); err != nil || preview.MerchantID == "" {
				var wrapper struct {
					Payload aicore.CartPreview `json:"payload"`
				}
				if err := json.Unmarshal(lastCartAction.ActionPayload, &wrapper); err == nil && wrapper.Payload.MerchantID != "" {
					preview = wrapper.Payload
				}
			}

			if preview.MerchantID != "" {
				var orderedCount int64
				s.db.WithContext(ctx).Raw(`
					SELECT count(1) FROM ai_messages
					WHERE conversation_id = ? AND role = 'assistant' AND action_type = 'order_confirmed'
						AND created_at > (
							SELECT created_at FROM ai_messages
							WHERE conversation_id = ? AND role = 'assistant' AND action_type = 'cart_preview'
							ORDER BY created_at DESC LIMIT 1
						)`, conv.ID, conv.ID,
				).Scan(&orderedCount)
				if orderedCount == 0 {
					state.PendingCart = &preview
					state.AwaitingConfirm = true
				}
			}
		}

		agentResp, err := s.RunAgentLoop(ctx, state, req.Message)
		if err == nil && agentResp != nil {
			result = intentResult{
				intent: agentResp.Intent,
				reply:  agentResp.Reply,
				action: agentResp.Action,
				model:  s.provider.ModelName(),
				status: "success",
			}
			agentSuggestions = agentResp.Suggestions
		} else {
			result = s.processIntent(ctx, userID, req.Message, lang, lat, lng)
		}
	} else {
		result = s.processIntent(ctx, userID, req.Message, lang, lat, lng)
	}

	latency := int(time.Since(start).Milliseconds())

	// Cache AI response if it was an open-ended general AI generation
	if s.cache != nil && result.intent == "general_ai" {
		_ = s.cache.Set(ctx, "chat", req.Message, &aicore.ChatResponse{Content: result.reply, Model: result.model}, 2*time.Hour)
	}

	var actionPayload []byte
	var actionType *string
	if result.action != nil {
		actionType = &result.action.Type
		if result.action.Payload != nil {
			actionPayload, _ = json.Marshal(result.action.Payload)
		}
	}
	intent := result.intent
	assistantMsg := models.AIMessage{
		ConversationID: conv.ID,
		Role:           "assistant",
		Content:        result.reply,
		Intent:         &intent,
		ActionType:     actionType,
		ActionPayload:  json.RawMessage(actionPayload),
		LatencyMs:      latency,
	}
	s.db.WithContext(ctx).Create(&assistantMsg)

	now := time.Now()
	s.db.WithContext(ctx).Model(&conv).Updates(map[string]interface{}{
		"message_count":   gorm.Expr("message_count + 2"),
		"last_message_at": now,
		"title":           s.generateTitle(req.Message, conv.Title),
	})

	auditModel := result.model
	if auditModel == "" {
		auditModel = "intent-engine"
	}
	auditStatus := result.status
	if auditStatus == "" {
		auditStatus = "success"
	}
	s.RecordAuditLog(ctx, AIAuditEntry{
		UserID:    userID,
		Feature:   "customer_chat",
		Model:     auditModel,
		Prompt:    req.Message,
		Response:  result.reply,
		TokensIn:  result.tokensIn,
		TokensOut: result.tokensOut,
		LatencyMs: int64(latency),
		Cached:    false,
		Status:    auditStatus,
		Note:      "intent=" + result.intent,
	})

	resp := &ChatResponse{
		ConversationID: conv.ID.String(),
		Reply:          result.reply,
		Intent:         result.intent,
		Action:         result.action,
		Suggestions:    agentSuggestions,
	}
	if len(resp.Suggestions) == 0 {
		resp.Suggestions = s.getSuggestions(result.intent, lang)
	}

	return resp, nil
}

func (s *AIService) processIntent(ctx context.Context, userID uuid.UUID, message, lang string, lat, lng float64) intentResult {
	msg := strings.ToLower(message)

	switch {
	// 1. Order Cancellation & Refunds (Priority: Handle customer issues first)
	case containsAny(msg, []string{"বাতিল", "cancel", "ক্যান্সেল", "বাদ দাও", "অর্ডার বাতিল"}):
		return s.handleCancelIntent(ctx, userID, msg, lang)

	case containsAny(msg, []string{"রিফান্ড", "refund", "টাকা ফেরত", "ফেরত", "ক্ষতিপূরণ"}):
		return s.handleRefundIntent(ctx, userID, lang)

	case containsAny(msg, []string{"সমস্যা", "problem", "অভিযোগ", "complaint", "সাপোর্ট", "support", "টিকেট", "ticket", "খারাপ", "পচা", "ঠান্ডা", "দেরি"}):
		return s.handleSupportIntent(ctx, userID, lang)

	case containsAny(msg, []string{"ট্র্যাক", "track", "কোথায়", "where", "স্ট্যাটাস", "status", "দেরি হচ্ছে"}):
		return s.handleTrackOrder(ctx, userID, lang)

	// 2. Order Confirmation
	case containsAny(msg, []string{"হ্যাঁ", "yes", "কনফার্ম", "confirm", "অর্ডার দাও", "place order", "ঠিক আছে", "ok"}):
		return s.handleOrderConfirmFromChat(ctx, userID, msg, lang)

	// 3. Address & Profile
	case containsAny(msg, []string{"ঠিকানা", "address", "অ্যাড্রেস", "লোকেশন চেঞ্জ"}):
		return s.handleAddressIntent(ctx, userID, lang)

	case containsAny(msg, []string{"আবার অর্ডার", "reorder", "রিঅর্ডার", "আগের অর্ডার", "পুনরায়"}):
		return s.handleReorderIntent(ctx, userID, lang)

	case containsAny(msg, []string{"প্রোফাইল", "profile", "নাম চেঞ্জ", "ইমেইল", "আমার তথ্য", "my info"}):
		return s.handleProfileIntent(ctx, userID, lang)

	// 4. Food Search & Discovery
	case containsAny(msg, []string{"সার্চ", "search", "খুঁজ", "দেখাও", "find", "কোথায় পাবো", "আনো", "দেখান", "বের করো"}):
		return s.handleSearch(ctx, msg, lang)

	case containsAny(msg, []string{"ক্ষুধা", "খিদে", "hungry", "খাবার", "কিছু খাবো", "কি খাবো", "suggest", "recommend", "সাজেস্ট", "কি খেতে"}):
		return s.handleFoodRecommendation(ctx, userID, msg, lang, lat, lng)

	case containsAny(msg, []string{"অর্ডার", "order", "কার্ট", "cart", "যোগ", "add"}):
		return s.handleOrderIntent(ctx, userID, msg, lang)

	case containsAny(msg, []string{"ট্রেন্ড", "trend", "জনপ্রিয়", "popular", "বেস্ট", "best", "টপ", "top"}):
		return s.handleTrending(ctx, lang)

	case containsAny(msg, []string{"অফার", "offer", "ছাড়", "discount", "কুপন", "coupon", "প্রমো", "promo"}):
		return s.handleOffers(ctx, lang)

	// 5. Conversational Basics
	case containsAny(msg, []string{"হ্যালো", "hello", "হাই", "hi", "হেই", "hey", "আসসালামু", "সালাম"}):
		return s.handleGreeting(lang)

	case containsAny(msg, []string{"ধন্যবাদ", "thanks", "thank", "শুকরিয়া"}):
		return s.handleThanks(lang)

	case containsAny(msg, []string{"বাই", "bye", "বিদায়", "see you"}):
		return s.handleBye(lang)

	case containsAny(msg, []string{"সাহায্য", "help", "কি করতে পারো", "কি পারো"}):
		return s.handleHelp(lang)

	default:
		return s.handleGeneralWithAI(ctx, msg, lang)
	}
}

func (s *AIService) handleGreeting(lang string) intentResult {
	reply := "আসসালামু আলাইকুম! আমি কাজী AI — আপনার ফুড অ্যাসিস্ট্যান্ট। আজ কী খেতে মন চাইছে? আমাকে বলুন, আমি খুঁজে দিচ্ছি!"
	if lang == "en" {
		reply = "Hello! I'm KAZI AI — your food assistant. What are you craving today? Just tell me and I'll find the best options!"
	}
	return intentResult{intent: "greeting", reply: reply}
}

func (s *AIService) handleThanks(lang string) intentResult {
	reply := "আপনাকেও ধন্যবাদ! আর কিছু লাগলে বলবেন — আমি এখানেই আছি।"
	if lang == "en" {
		reply = "You're welcome! Let me know if you need anything else."
	}
	return intentResult{intent: "thanks", reply: reply}
}

func (s *AIService) hasPendingCartPreview(ctx context.Context, userID uuid.UUID) bool {
	var actionType string
	err := s.db.WithContext(ctx).Raw(`
		SELECT COALESCE(action_type, '') FROM ai_messages
		WHERE conversation_id IN (
			SELECT id FROM ai_conversations WHERE user_id = ? ORDER BY last_message_at DESC LIMIT 1
		) AND role = 'assistant'
		ORDER BY created_at DESC LIMIT 1`, userID,
	).Row().Scan(&actionType)
	return err == nil && actionType == "cart_preview"
}

func (s *AIService) handleBye(lang string) intentResult {
	reply := "আল্লাহ হাফেজ! ভালো থাকবেন। যখনই দরকার হবে, 'হেই কাজী' বলুন!"
	if lang == "en" {
		reply = "Goodbye! Take care. Just say 'Hey KAZI' whenever you need me!"
	}
	return intentResult{intent: "bye", reply: reply}
}

func (s *AIService) handleHelp(lang string) intentResult {
	reply := "আমি আপনাকে এভাবে সাহায্য করতে পারি:\n\n" +
		"🍔 \"কিছু খাবার সাজেস্ট করো\" — আপনার পছন্দ অনুযায়ী খাবার রেকমেন্ড করবো\n" +
		"🔍 \"বিরিয়ানি খুঁজে দাও\" — নির্দিষ্ট খাবার বা রেস্তোরাঁ সার্চ করবো\n" +
		"🛒 \"অর্ডার করতে চাই\" — কার্টে যোগ ও অর্ডার করতে সাহায্য করবো\n" +
		"📍 \"অর্ডার কোথায়\" — আপনার অর্ডার ট্র্যাক করবো\n" +
		"🔥 \"ট্রেন্ডিং কী\" — জনপ্রিয় খাবার দেখাবো\n" +
		"🎁 \"কোনো অফার আছে?\" — চলমান ডিসকাউন্ট ও কুপন জানাবো\n" +
		"❌ \"অর্ডার বাতিল করো\" — পেন্ডিং অর্ডার বাতিল করবো\n" +
		"💰 \"রিফান্ড চাই\" — রিফান্ড রিকোয়েস্ট করবো\n" +
		"🏠 \"ঠিকানা চেঞ্জ করো\" — ডেলিভারি ঠিকানা আপডেট করবো\n" +
		"🔄 \"আবার অর্ডার করো\" — আগের অর্ডার রিপিট করবো\n" +
		"👤 \"প্রোফাইল দেখাও\" — প্রোফাইল দেখা ও আপডেট করবো\n" +
		"🎫 \"সমস্যা আছে\" — সাপোর্ট টিকেট তৈরি করবো"
	if lang == "en" {
		reply = "I can help you with:\n\n" +
			"🍔 \"Suggest something to eat\" — Personalized food recommendations\n" +
			"🔍 \"Find biryani\" — Search for specific food or restaurants\n" +
			"🛒 \"I want to order\" — Help with cart and ordering\n" +
			"📍 \"Where's my order\" — Track your delivery\n" +
			"🔥 \"What's trending\" — Popular dishes right now\n" +
			"🎁 \"Any offers?\" — Current discounts and coupons\n" +
			"❌ \"Cancel order\" — Cancel a pending order\n" +
			"💰 \"Request refund\" — Submit a refund request\n" +
			"🏠 \"Change address\" — Update delivery address\n" +
			"🔄 \"Reorder\" — Repeat a previous order\n" +
			"👤 \"My profile\" — View and update profile\n" +
			"🎫 \"I have a problem\" — Create a support ticket"
	}
	return intentResult{intent: "help", reply: reply}
}

func (s *AIService) handleFoodRecommendation(ctx context.Context, userID uuid.UUID, msg, lang string, lat, lng float64) intentResult {
	recs, err := s.GetPersonalizedRecommendations(ctx, userID, lat, lng, 5)
	if err != nil || len(recs) == 0 {
		reply := "দুঃখিত, এই মুহূর্তে রেকমেন্ডেশন পাওয়া যায়নি। একটু পরে আবার চেষ্টা করুন।"
		if lang == "en" {
			reply = "Sorry, couldn't get recommendations right now. Please try again later."
		}
		return intentResult{intent: "recommendation", reply: reply}
	}

	var sb strings.Builder
	if lang == "en" {
		sb.WriteString("Here are my top picks for you:\n\n")
	} else {
		sb.WriteString("আপনার জন্য আমার সেরা পছন্দগুলো:\n\n")
	}

	for i, rec := range recs {
		sb.WriteString(fmt.Sprintf("%d. **%s** — %s\n", i+1, rec.RestaurantName, rec.Reason))
	}

	if lang == "en" {
		sb.WriteString("\nWant to order from any of these? Just tell me!")
	} else {
		sb.WriteString("\nএদের মধ্যে কোনোটা থেকে অর্ডার করবেন? আমাকে বলুন!")
	}

	payload := map[string]interface{}{"restaurants": recs}
	return intentResult{
		intent: "recommendation",
		reply:  sb.String(),
		action: &ChatAction{Type: "show_restaurants", Payload: payload},
	}
}

func (s *AIService) handleSearch(ctx context.Context, msg, lang string) intentResult {
	query := extractSearchQuery(msg)
	if query == "" {
		reply := "কী খুঁজছেন বলুন — যেমন 'বিরিয়ানি খুঁজে দাও' বা 'পিজ্জা কোথায় পাবো'।"
		if lang == "en" {
			reply = "Tell me what you're looking for — like 'find biryani' or 'where can I get pizza'."
		}
		return intentResult{intent: "search_clarify", reply: reply}
	}

	suggestions, _ := s.GetSmartSuggestions(ctx, query, 5)

	if len(suggestions) == 0 {
		reply := fmt.Sprintf("'%s' দিয়ে কিছু পাওয়া যায়নি। অন্য কিছু দিয়ে চেষ্টা করুন।", query)
		if lang == "en" {
			reply = fmt.Sprintf("Nothing found for '%s'. Try something else.", query)
		}
		return intentResult{intent: "search_empty", reply: reply}
	}

	var sb strings.Builder
	if lang == "en" {
		sb.WriteString(fmt.Sprintf("Found these for '%s':\n\n", query))
	} else {
		sb.WriteString(fmt.Sprintf("'%s' দিয়ে যা পেয়েছি:\n\n", query))
	}

	for i, s := range suggestions {
		label := "🏪"
		if s.Category == "item" {
			label = "🍽️"
		}
		sb.WriteString(fmt.Sprintf("%d. %s %s\n", i+1, label, s.Text))
	}

	if lang == "en" {
		sb.WriteString("\nWant to see any of these?")
	} else {
		sb.WriteString("\nকোনোটায় যেতে চান? বলুন!")
	}

	return intentResult{
		intent: "search",
		reply:  sb.String(),
		action: &ChatAction{Type: "search_results", Payload: map[string]interface{}{"query": query, "results": suggestions}},
	}
}

func (s *AIService) handleOrderIntent(ctx context.Context, userID uuid.UUID, msg, lang string) intentResult {
	if userID == uuid.Nil {
		reply := "অর্ডার করতে হলে আগে লগইন করুন।"
		if lang == "en" {
			reply = "Please login first to place an order."
		}
		return intentResult{intent: "order_login_required", reply: reply,
			action: &ChatAction{Type: "navigate", Payload: map[string]string{"route": "/auth/login"}}}
	}

	query := extractOrderQuery(msg)
	if query == "" {
		reply := "কী অর্ডার করতে চান বলুন — যেমন 'বিরিয়ানি অর্ডার করো' বা 'পিজ্জা আনো'।"
		if lang == "en" {
			reply = "Tell me what to order — like 'order biryani' or 'get me pizza'."
		}
		return intentResult{intent: "order_clarify", reply: reply}
	}

	prefs, _ := s.GetUserPreferences(ctx, userID)
	_ = prefs

	type menuHit struct {
		ProductID    uuid.UUID `gorm:"column:product_id"`
		ProductName  string    `gorm:"column:product_name"`
		Price        int64     `gorm:"column:price"`
		MerchantID   uuid.UUID `gorm:"column:merchant_id"`
		MerchantName string    `gorm:"column:merchant_name"`
		PrepTime     int       `gorm:"column:prep_time"`
		Rating       float64   `gorm:"column:rating"`
	}

	var hits []menuHit
	searchSQL := `
		SELECT p.id as product_id, p.name as product_name, p.price,
			m.id as merchant_id, m.business_name as merchant_name,
			COALESCE(m.prep_time_avg, 25) as prep_time,
			COALESCE(m.rating_avg, 4.0) as rating
		FROM products p
		JOIN merchants m ON m.id = p.merchant_id
		WHERE p.is_available = true AND p.deleted_at IS NULL
			AND m.status = 'active' AND m.deleted_at IS NULL
			AND (p.name ILIKE ? OR COALESCE(p.name_bn, '') ILIKE ?)
		ORDER BY rating DESC
		LIMIT 10
	`
	pattern := "%" + query + "%"
	s.db.WithContext(ctx).Raw(searchSQL, pattern, pattern).Scan(&hits)

	if len(hits) == 0 {
		reply := fmt.Sprintf("'%s' খুঁজে কোনো আইটেম পাওয়া যায়নি। অন্য কিছু ট্রাই করুন।", query)
		if lang == "en" {
			reply = fmt.Sprintf("No items found for '%s'. Try something else.", query)
		}
		return intentResult{intent: "order_not_found", reply: reply}
	}

	grouped := make(map[uuid.UUID][]menuHit)
	var merchantOrder []uuid.UUID
	for _, h := range hits {
		if _, exists := grouped[h.MerchantID]; !exists {
			merchantOrder = append(merchantOrder, h.MerchantID)
		}
		grouped[h.MerchantID] = append(grouped[h.MerchantID], h)
	}

	type cartItemDTO struct {
		ProductID    string  `json:"product_id"`
		ProductName  string  `json:"product_name"`
		Quantity     int     `json:"quantity"`
		UnitPrice    float64 `json:"unit_price"`
		MerchantID   string  `json:"merchant_id"`
		MerchantName string  `json:"merchant_name"`
	}

	bestMerchant := merchantOrder[0]
	bestItems := grouped[bestMerchant]
	var cartItems []cartItemDTO
	var subtotal float64
	for _, h := range bestItems {
		if len(cartItems) >= 3 {
			break
		}
		priceBDT := float64(h.Price) / 100.0
		cartItems = append(cartItems, cartItemDTO{
			ProductID:    h.ProductID.String(),
			ProductName:  h.ProductName,
			Quantity:     1,
			UnitPrice:    priceBDT,
			MerchantID:   h.MerchantID.String(),
			MerchantName: h.MerchantName,
		})
		subtotal += priceBDT
	}

	deliveryFee := 60.0
	total := subtotal + deliveryFee

	var address string
	var addrRow struct {
		FullAddress string `gorm:"column:full_address"`
	}
	s.db.WithContext(ctx).Raw(
		"SELECT full_address FROM user_addresses WHERE user_id = ? AND deleted_at IS NULL ORDER BY is_default DESC, created_at DESC LIMIT 1", userID,
	).Scan(&addrRow)
	address = addrRow.FullAddress

	cartPreview := map[string]interface{}{
		"merchant_id":   bestMerchant.String(),
		"merchant_name": bestItems[0].MerchantName,
		"items":         cartItems,
		"subtotal":      subtotal,
		"delivery_fee":  deliveryFee,
		"total":         total,
		"address":       address,
	}

	var sb strings.Builder
	if lang == "en" {
		sb.WriteString(fmt.Sprintf("I found **%s** for you! Here's your cart:\n\n", bestItems[0].MerchantName))
	} else {
		sb.WriteString(fmt.Sprintf("**%s** থেকে আপনার জন্য কার্ট তৈরি করেছি:\n\n", bestItems[0].MerchantName))
	}
	for i, item := range cartItems {
		sb.WriteString(fmt.Sprintf("%d. %s — ৳%.0f\n", i+1, item.ProductName, item.UnitPrice))
	}
	if lang == "en" {
		sb.WriteString(fmt.Sprintf("\nSubtotal: ৳%.0f + Delivery: ৳%.0f = **Total: ৳%.0f**", subtotal, deliveryFee, total))
		if address != "" {
			sb.WriteString(fmt.Sprintf("\nDelivery to: %s", address))
		}
		sb.WriteString("\n\n**Confirm this order?** Say 'yes' or 'no'.")
	} else {
		sb.WriteString(fmt.Sprintf("\nসাবটোটাল: ৳%.0f + ডেলিভারি: ৳%.0f = **মোট: ৳%.0f**", subtotal, deliveryFee, total))
		if address != "" {
			sb.WriteString(fmt.Sprintf("\nডেলিভারি ঠিকানা: %s", address))
		}
		sb.WriteString("\n\n**এই অর্ডার কনফার্ম করবেন?** 'হ্যাঁ' বা 'না' বলুন।")
	}

	return intentResult{
		intent: "order_preview",
		reply:  sb.String(),
		action: &ChatAction{Type: "cart_preview", Payload: cartPreview},
	}
}

func extractOrderQuery(msg string) string {
	stopWords := map[string]bool{
		"অর্ডার": true, "order": true, "কার্ট": true, "cart": true, "যোগ": true, "add": true,
		"করো": true, "করে": true, "দাও": true, "আনো": true, "আমার": true, "আমাকে": true,
		"জন্য": true, "একটু": true, "দিন": true, "প্লিজ": true, "please": true, "get": true,
		"me": true, "want": true, "চাই": true, "লাগবে": true, "i": true, "to": true,
		"some": true, "করতে": true,
		"can": true, "you": true, "food": true, "khabar": true, "khana": true,
		"amar": true, "amake": true, "jonno": true, "ektu": true, "din": true,
		"karo": true, "kore": true, "dao": true, "ano": true, "chai": true,
		"lagbe": true, "the": true, "a": true, "an": true, "of": true, "for": true,
		"my": true, "give": true, "bring": true, "need": true, "like": true,
		"would": true, "could": true, "do": true, "korte": true,
		"খাবার": true, "খানা": true,
	}
	words := strings.Fields(msg)
	var kept []string
	for _, w := range words {
		if !stopWords[w] {
			kept = append(kept, w)
		}
	}
	return strings.TrimSpace(strings.Join(kept, " "))
}

func (s *AIService) handleOrderConfirm(ctx context.Context, userID uuid.UUID, lang string, cartPayload interface{}) intentResult {
	cartData, ok := cartPayload.(map[string]interface{})
	if !ok || cartData == nil {
		reply := "কোনো অর্ডার কনফার্ম করার জন্য তৈরি নেই। আগে কিছু অর্ডার করতে বলুন।"
		if lang == "en" {
			reply = "No order ready to confirm. Tell me what you'd like to order first."
		}
		return intentResult{intent: "order_no_cart", reply: reply}
	}

	merchantIDStr, _ := cartData["merchant_id"].(string)
	merchantID, err := uuid.Parse(merchantIDStr)
	if err != nil {
		return intentResult{intent: "order_error", reply: "অর্ডার প্রসেস করতে সমস্যা হয়েছে।"}
	}

	items, _ := cartData["items"].([]interface{})
	total, _ := cartData["total"].(float64)
	address, _ := cartData["address"].(string)

	if total > 5000 {
		reply := fmt.Sprintf("⚠️ AI অর্ডারের সীমা ৳৫,০০০। আপনার কার্ট ৳%.0f। ম্যানুয়ালি অর্ডার করুন।", total)
		if lang == "en" {
			reply = fmt.Sprintf("⚠️ AI order limit is ৳5,000. Your cart is ৳%.0f. Please order manually.", total)
		}
		return intentResult{intent: "order_limit_exceeded", reply: reply,
			action: &ChatAction{Type: "navigate", Payload: map[string]string{"route": "/"}}}
	}

	orderID := uuid.New()
	orderNumber := fmt.Sprintf("KZ-%s", strings.ToUpper(orderID.String()[:8]))

	itemsTotal := int64(total*100) - 6000
	if itemsTotal < 0 {
		itemsTotal = 0
	}

	err = s.db.WithContext(ctx).Exec(`
		INSERT INTO orders (id, order_number, user_id, merchant_id, status, order_type,
			subtotal, delivery_fee, service_fee, tax_amount, discount_amount, tip_amount, total_amount,
			payment_method, payment_status, delivery_address, created_at, updated_at)
		VALUES (?, ?, ?, ?, 'pending', 'delivery',
			?, 6000, 0, 0, 0, 0, ?,
			'cod', 'pending', ?, now(), now())`,
		orderID, orderNumber, userID, merchantID,
		itemsTotal, int64(total*100), address,
	).Error
	if err != nil {
		reply := "অর্ডার তৈরি করতে সমস্যা হয়েছে। দয়া করে আবার চেষ্টা করুন।"
		if lang == "en" {
			reply = "Failed to create order. Please try again."
		}
		return intentResult{intent: "order_error", reply: reply}
	}

	for _, rawItem := range items {
		itemMap, ok := rawItem.(map[string]interface{})
		if !ok {
			continue
		}
		productIDStr, _ := itemMap["product_id"].(string)
		productName, _ := itemMap["product_name"].(string)
		unitPrice, _ := itemMap["unit_price"].(float64)
		qty := 1
		if q, ok := itemMap["quantity"].(float64); ok && q > 0 {
			qty = int(q)
		}
		s.db.WithContext(ctx).Exec(`
			INSERT INTO order_items (id, order_id, product_id, product_name, quantity, unit_price, total_price, created_at)
			VALUES (gen_random_uuid(), ?, ?, ?, ?, ?, ?, now())`,
			orderID, productIDStr, productName, qty, int64(unitPrice*100), int64(unitPrice*float64(qty)*100),
		)
	}

	s.db.WithContext(ctx).Exec(`
		INSERT INTO ai_order_audit (id, user_id, order_id, action, tool_name, spending_amount, user_confirmed, status, created_at)
		VALUES (gen_random_uuid(), ?, ?, 'place_order', 'ai_agent', ?, true, 'completed', now())`,
		userID, orderID, int64(total*100),
	)

	s.db.WithContext(ctx).Exec(`
		INSERT INTO ai_audit_logs (
			id, user_id, user_role, feature, provider, model,
			prompt_preview, response_preview, tokens_in, tokens_out,
			latency_ms, cached, flagged, flag_reason, status, created_at
		) VALUES (
			gen_random_uuid(), ?, 'customer', 'order_placed', 'intent_engine', 'intent_engine',
			?, ?, 0, 0, 0, false, false, NULL, 'success', now()
		)`,
		userID,
		fmt.Sprintf("order_id=%s total=%.0f", orderID, total),
		fmt.Sprintf("order_number=%s confirmed=true", orderNumber),
	)

	var sb strings.Builder
	if lang == "en" {
		sb.WriteString(fmt.Sprintf("✅ **Order placed successfully!**\n\nOrder: **%s**\nTotal: **৳%.0f**\n\nTrack your order for live updates.", orderNumber, total))
	} else {
		sb.WriteString(fmt.Sprintf("✅ **অর্ডার সফল হয়েছে!**\n\nঅর্ডার নম্বর: **%s**\nমোট: **৳%.0f**\n\nলাইভ আপডেটের জন্য অর্ডার ট্র্যাক করুন।", orderNumber, total))
	}

	return intentResult{
		intent: "order_placed",
		reply:  sb.String(),
		action: &ChatAction{Type: "order_confirmed", Payload: map[string]interface{}{
			"order_id":      orderID.String(),
			"order_number":  orderNumber,
			"total":         total,
			"merchant_name": cartData["merchant_name"],
		}},
	}
}

func (s *AIService) handleOrderConfirmFromChat(ctx context.Context, userID uuid.UUID, msg, lang string) intentResult {
	var lastAction struct {
		ActionPayload json.RawMessage `gorm:"column:action_payload"`
	}
	err := s.db.WithContext(ctx).Raw(`
		SELECT action_payload FROM ai_messages
		WHERE conversation_id IN (
			SELECT id FROM ai_conversations WHERE user_id = ? ORDER BY last_message_at DESC LIMIT 1
		) AND role = 'assistant' AND action_type = 'cart_preview'
		ORDER BY created_at DESC LIMIT 1`, userID,
	).Scan(&lastAction).Error

	if err != nil || len(lastAction.ActionPayload) == 0 {
		reply := "কোনো পেন্ডিং অর্ডার নেই। আগে কিছু অর্ডার করতে বলুন।"
		if lang == "en" {
			reply = "No pending order found. Tell me what you'd like to order."
		}
		return intentResult{intent: "confirm_no_cart", reply: reply}
	}

	var cartPayload map[string]interface{}
	if err := json.Unmarshal(lastAction.ActionPayload, &cartPayload); err != nil {
		return intentResult{intent: "order_error", reply: "অর্ডার ডেটা পড়তে সমস্যা হয়েছে।"}
	}

	if payload, ok := cartPayload["payload"]; ok {
		if pm, ok := payload.(map[string]interface{}); ok {
			cartPayload = pm
		}
	}

	return s.handleOrderConfirm(ctx, userID, lang, cartPayload)
}

func (s *AIService) handleTrackOrder(ctx context.Context, userID uuid.UUID, lang string) intentResult {
	var latestOrder struct {
		ID     uuid.UUID `gorm:"column:id"`
		Status string    `gorm:"column:status"`
	}
	err := s.db.WithContext(ctx).Raw(
		"SELECT id, status FROM orders WHERE user_id = ? ORDER BY created_at DESC LIMIT 1", userID,
	).Scan(&latestOrder).Error

	if err != nil || latestOrder.ID == uuid.Nil {
		reply := "আপনার কোনো সাম্প্রতিক অর্ডার পাওয়া যায়নি। নতুন অর্ডার দিতে চান?"
		if lang == "en" {
			reply = "No recent orders found. Would you like to place a new order?"
		}
		return intentResult{intent: "track_empty", reply: reply}
	}

	statusMap := map[string]string{
		"pending":    "অপেক্ষমাণ",
		"confirmed":  "কনফার্মড",
		"preparing":  "তৈরি হচ্ছে",
		"ready":      "রেডি",
		"picked_up":  "রাইডার নিয়েছে",
		"on_the_way": "পথে আছে",
		"delivered":  "ডেলিভারি সম্পন্ন",
		"cancelled":  "বাতিল",
	}

	statusBn := statusMap[latestOrder.Status]
	if statusBn == "" {
		statusBn = latestOrder.Status
	}

	reply := fmt.Sprintf("আপনার সর্বশেষ অর্ডারের স্ট্যাটাস: **%s**।\n\nবিস্তারিত দেখতে অর্ডার পেজে যান।", statusBn)
	if lang == "en" {
		reply = fmt.Sprintf("Your latest order status: **%s**.\n\nGo to orders page for details.", latestOrder.Status)
	}

	return intentResult{
		intent: "track",
		reply:  reply,
		action: &ChatAction{Type: "navigate", Payload: map[string]string{"route": fmt.Sprintf("/orders/%s", latestOrder.ID)}},
	}
}

func (s *AIService) handleTrending(ctx context.Context, lang string) intentResult {
	items, _ := s.GetTrendingItems(ctx, 5)
	if len(items) == 0 {
		reply := "এই মুহূর্তে ট্রেন্ডিং ডাটা পাওয়া যাচ্ছে না।"
		if lang == "en" {
			reply = "No trending data available right now."
		}
		return intentResult{intent: "trending", reply: reply}
	}

	var sb strings.Builder
	if lang == "en" {
		sb.WriteString("Here's what's trending right now:\n\n")
	} else {
		sb.WriteString("এখন যা ট্রেন্ডিং:\n\n")
	}

	for i, item := range items {
		name := fmt.Sprintf("%v", item["name"])
		rest := fmt.Sprintf("%v", item["restaurant_name"])
		sb.WriteString(fmt.Sprintf("%d. 🔥 **%s** — %s\n", i+1, name, rest))
	}

	if lang == "en" {
		sb.WriteString("\nWant to try any of these?")
	} else {
		sb.WriteString("\nকোনোটা ট্রাই করবেন?")
	}

	return intentResult{
		intent: "trending",
		reply:  sb.String(),
		action: &ChatAction{Type: "show_trending", Payload: items},
	}
}

func (s *AIService) handleOffers(ctx context.Context, lang string) intentResult {
	var campaigns []struct {
		Code  string `gorm:"column:code"`
		Title string `gorm:"column:title"`
		Value int64  `gorm:"column:value"`
		Type  string `gorm:"column:type"`
	}
	s.db.WithContext(ctx).Raw(
		"SELECT code, title, value, type FROM campaigns WHERE is_active = true AND expires_at > NOW() ORDER BY created_at DESC LIMIT 5",
	).Scan(&campaigns)

	if len(campaigns) == 0 {
		reply := "এই মুহূর্তে কোনো বিশেষ অফার চালু নেই। তবে নতুন অফার এলে আমি জানাবো!"
		if lang == "en" {
			reply = "No special offers available right now. I'll let you know when new ones arrive!"
		}
		return intentResult{intent: "offers_empty", reply: reply}
	}

	var sb strings.Builder
	if lang == "en" {
		sb.WriteString("Current offers:\n\n")
	} else {
		sb.WriteString("চলমান অফারসমূহ:\n\n")
	}

	for i, c := range campaigns {
		if c.Type == "percentage" {
			sb.WriteString(fmt.Sprintf("%d. 🎁 **%d%% ছাড়** — কোড: `%s`\n", i+1, c.Value/100, c.Code))
		} else if c.Type == "free_delivery" {
			sb.WriteString(fmt.Sprintf("%d. 🚴 **ফ্রি ডেলিভারি** — কোড: `%s`\n", i+1, c.Code))
		} else {
			sb.WriteString(fmt.Sprintf("%d. 💰 **৳%d ছাড়** — কোড: `%s`\n", i+1, c.Value/100, c.Code))
		}
	}

	return intentResult{intent: "offers", reply: sb.String()}
}

func (s *AIService) handleGeneralWithAI(ctx context.Context, msg, lang string) intentResult {
	if s.provider != nil && s.provider.IsAvailable() {
		sysPrompt := "You are KAZI AI, the official intelligent voice and chat assistant for KAZI SuperApp delivery platform in Bangladesh. Answer user queries helpfully, politely, and concisely. If the user writes or speaks in Bengali, reply in natural conversational Bengali. If in English, reply in English. Prioritize food, menus, recommendations, and delivery assistance."
		chatReq := aicore.ChatRequest{
			SystemPrompt: sysPrompt,
			Messages: []aicore.Message{
				{Role: "user", Content: msg},
			},
			MaxTokens:   512,
			Temperature: 0.7,
		}
		resp, err := s.provider.Chat(ctx, chatReq)
		if err == nil && resp != nil && strings.TrimSpace(resp.Content) != "" {
			return intentResult{
				intent:    "general_ai",
				reply:     strings.TrimSpace(resp.Content),
				model:     resp.Model,
				tokensIn:  resp.TokensUsed.PromptTokens,
				tokensOut: resp.TokensUsed.CompletionTokens,
				status:    "success",
			}
		}
		fb := s.handleGeneral(msg, lang)
		fb.status = "fallback"
		return fb
	}
	fb := s.handleGeneral(msg, lang)
	fb.status = "fallback"
	return fb
}

func (s *AIService) handleGeneral(msg, lang string) intentResult {
	reply := "আমি ঠিক বুঝতে পারিনি। আপনি কি খাবার খুঁজছেন, অর্ডার ট্র্যাক করতে চাইছেন, নাকি অন্য কিছু? 'সাহায্য' বলুন সব অপশন দেখতে।"
	if lang == "en" {
		reply = "I didn't quite understand. Are you looking for food, tracking an order, or something else? Say 'help' to see all options."
	}
	return intentResult{intent: "unknown", reply: reply}
}

func (s *AIService) getSuggestions(intent, lang string) []string {
	if lang == "en" {
		switch intent {
		case "greeting", "help":
			return []string{"Suggest food", "What's trending", "Any offers?", "Track order"}
		case "recommendation", "search":
			return []string{"Order from #1", "Show more", "Something else"}
		case "trending":
			return []string{"Order now", "Suggest for me", "Any offers?"}
		default:
			return []string{"Suggest food", "Search", "Help"}
		}
	}
	switch intent {
	case "greeting", "help":
		return []string{"খাবার সাজেস্ট করো", "কী ট্রেন্ডিং", "কোনো অফার আছে?", "অর্ডার ট্র্যাক"}
	case "recommendation", "search":
		return []string{"১ নম্বর থেকে অর্ডার", "আরো দেখাও", "অন্য কিছু"}
	case "trending":
		return []string{"অর্ডার করতে চাই", "আমার জন্য সাজেস্ট করো", "অফার দেখাও"}
	default:
		return []string{"খাবার সাজেস্ট করো", "খুঁজে দাও", "সাহায্য"}
	}
}

func (s *AIService) generateTitle(message, existing string) string {
	if existing != "" {
		return existing
	}
	if len([]rune(message)) > 50 {
		return string([]rune(message)[:50]) + "..."
	}
	return message
}

func (s *AIService) GetConversationHistory(ctx context.Context, userID uuid.UUID, conversationID uuid.UUID) ([]models.AIMessage, error) {
	var messages []models.AIMessage
	query := s.db.WithContext(ctx).Where("conversation_id = ?", conversationID)
	if userID != uuid.Nil {
		query = query.Joins("JOIN ai_conversations c ON c.id = ai_messages.conversation_id AND c.user_id = ?", userID)
	}
	err := query.Order("ai_messages.created_at ASC").
		Limit(50).
		Find(&messages).Error
	return messages, err
}

func containsAny(s string, keywords []string) bool {
	for _, kw := range keywords {
		if strings.Contains(s, kw) {
			return true
		}
	}
	return false
}

func extractSearchQuery(msg string) string {
	removeWords := []string{
		"সার্চ", "search", "খুঁজ", "খুঁজে", "দাও", "দেখাও", "find", "কোথায়", "পাবো", "করো", "দিন", "করে",
		"আমার", "আমাকে", "আমাদের", "জন্য", "আনো", "একটু", "দেন", "প্লিজ", "please",
		"দেখান", "বের", "কিছু", "একটা", "ভালো", "the", "me", "some", "show", "get",
	}
	result := msg
	for _, w := range removeWords {
		result = strings.ReplaceAll(result, w, "")
	}
	return strings.TrimSpace(result)
}
