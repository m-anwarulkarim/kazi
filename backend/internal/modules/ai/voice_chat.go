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
	result := s.processIntent(ctx, userID, req.Message, lang, lat, lng)

	latency := int(time.Since(start).Milliseconds())

	// Cache AI response if it was an open-ended general AI generation
	if s.cache != nil && result.intent == "general_ai" {
		_ = s.cache.Set(ctx, "chat", req.Message, &aicore.ChatResponse{Content: result.reply, Model: result.model}, 2*time.Hour)
	}

	actionPayload, _ := json.Marshal(result.action)
	intent := result.intent
	assistantMsg := models.AIMessage{
		ConversationID: conv.ID,
		Role:           "assistant",
		Content:        result.reply,
		Intent:         &intent,
		ActionPayload:  json.RawMessage(actionPayload),
		LatencyMs:      latency,
	}
	if result.action != nil {
		assistantMsg.ActionType = &result.action.Type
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
		Suggestions:    s.getSuggestions(result.intent, lang),
	}

	return resp, nil
}

func (s *AIService) processIntent(ctx context.Context, userID uuid.UUID, message, lang string, lat, lng float64) intentResult {
	msg := strings.ToLower(message)

	switch {
	case containsAny(msg, []string{"ক্ষুধা", "খিদে", "hungry", "খাবার", "কিছু খাবো", "কি খাবো", "suggest", "recommend", "সাজেস্ট", "কি খেতে"}):
		return s.handleFoodRecommendation(ctx, userID, msg, lang, lat, lng)

	case containsAny(msg, []string{"সার্চ", "search", "খুঁজ", "দেখাও", "find", "কোথায় পাবো", "আনো", "দেখান", "বের করো"}):
		return s.handleSearch(ctx, msg, lang)

	case containsAny(msg, []string{"অর্ডার", "order", "কার্ট", "cart", "যোগ", "add"}):
		return s.handleOrderIntent(ctx, userID, msg, lang)

	case containsAny(msg, []string{"ট্র্যাক", "track", "কোথায়", "where", "স্ট্যাটাস", "status"}):
		return s.handleTrackOrder(ctx, userID, lang)

	case containsAny(msg, []string{"ট্রেন্ড", "trend", "জনপ্রিয়", "popular", "বেস্ট", "best", "টপ", "top"}):
		return s.handleTrending(ctx, lang)

	case containsAny(msg, []string{"অফার", "offer", "ছাড়", "discount", "কুপন", "coupon", "প্রমো", "promo"}):
		return s.handleOffers(ctx, lang)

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
		"🎁 \"কোনো অফার আছে?\" — চলমান ডিসকাউন্ট ও কুপন জানাবো"
	if lang == "en" {
		reply = "I can help you with:\n\n" +
			"🍔 \"Suggest something to eat\" — Personalized food recommendations\n" +
			"🔍 \"Find biryani\" — Search for specific food or restaurants\n" +
			"🛒 \"I want to order\" — Help with cart and ordering\n" +
			"📍 \"Where's my order\" — Track your delivery\n" +
			"🔥 \"What's trending\" — Popular dishes right now\n" +
			"🎁 \"Any offers?\" — Current discounts and coupons"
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
	reply := "অর্ডার করতে চান? প্রথমে একটি রেস্তোরাঁ বাছুন, তারপর পছন্দের খাবার কার্টে যোগ করুন। আমি সাহায্য করছি!\n\nকী খেতে চান বলুন, আমি সেরা অপশন দেখাবো।"
	if lang == "en" {
		reply = "Want to order? First pick a restaurant, then add items to your cart. I'll help!\n\nTell me what you're craving and I'll show you the best options."
	}
	return intentResult{
		intent: "order",
		reply:  reply,
		action: &ChatAction{Type: "navigate", Payload: map[string]string{"route": "/"}},
	}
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
