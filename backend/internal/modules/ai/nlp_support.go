package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	aicore "github.com/kazi/delivery-platform/internal/ai"
)

// NLPSearchIntent models the semantic tags extracted from a food query.
type NLPSearchIntent struct {
	Cuisine     string `json:"cuisine"`
	Dietary     string `json:"dietary"`
	PriceRange  string `json:"price_range"`
	Mood        string `json:"mood"`
	CleanQuery  string `json:"clean_query"`
	Explanation string `json:"explanation"`
}

type NLPMerchantHit struct {
	ID           uuid.UUID `json:"id"`
	BusinessName string    `json:"business_name"`
	LogoURL      string    `json:"logo_url,omitempty"`
	FullAddress  string    `json:"full_address,omitempty"`
	RatingAvg    float64   `json:"rating_avg"`
	RatingCount  int       `json:"rating_count"`
	PrepTimeAvg  int       `json:"prep_time_avg"`
	DistanceKm   float64   `json:"distance_km"`
	CuisineType  string    `json:"cuisine_type,omitempty"`
}

type NLPProductHit struct {
	ID              uuid.UUID `json:"id"`
	MerchantID      uuid.UUID `json:"merchant_id"`
	MerchantName    string    `json:"merchant_name"`
	MerchantAddress string    `json:"merchant_address,omitempty"`
	PrepTimeAvg     int       `json:"prep_time_avg"`
	DistanceKm      float64   `json:"distance_km"`
	Name            string    `json:"name"`
	Description     string    `json:"description,omitempty"`
	Price           int64     `json:"price"`
	CompareAtPrice  int64     `json:"compare_at_price,omitempty"`
	ImageURL        string    `json:"image_url,omitempty"`
}

type NLPSearchResponse struct {
	Intent      NLPSearchIntent  `json:"intent"`
	Merchants   []NLPMerchantHit `json:"merchants"`
	Products    []NLPProductHit  `json:"products"`
	Explanation string           `json:"explanation"`
	Cached      bool             `json:"cached"`
}

// NLPSearch extracts semantic intent using Gemini 2.0 Flash and executes structured matching.
func (s *AIService) NLPSearch(ctx context.Context, query string, lat, lng float64) (*NLPSearchResponse, error) {
	start := time.Now()
	cleanQuery := strings.TrimSpace(query)
	if cleanQuery == "" {
		return &NLPSearchResponse{
			Intent:      NLPSearchIntent{CleanQuery: ""},
			Merchants:   []NLPMerchantHit{},
			Products:    []NLPProductHit{},
			Explanation: "অনুগ্রহ করে কোনো খাবার বা রেস্তোরাঁর নাম লিখুন।",
		}, nil
	}

	if lat == 0 && lng == 0 {
		lat = 23.7461
		lng = 90.3742
	}
	cacheKey := fmt.Sprintf("%s|%.3f,%.3f", cleanQuery, lat, lng)

	// 1. Check Redis cache
	if s.cache != nil {
		if cached, hit := s.cache.Get(ctx, "nlp_search", cacheKey); hit && cached != nil {
			var resp NLPSearchResponse
			if err := json.Unmarshal([]byte(cached.Content), &resp); err == nil {
				resp.Cached = true
				s.RecordAuditLog(ctx, AIAuditEntry{
					Feature:   "nlp_search",
					Model:     cached.Model,
					Prompt:    cleanQuery,
					Response:  resp.Explanation,
					LatencyMs: time.Since(start).Milliseconds(),
					Cached:    true,
					Status:    "success",
					Note:      cleanQuery,
				})
				return &resp, nil
			}
		}
	}

	// 2. Extract semantic intent via AI
	intent := NLPSearchIntent{
		CleanQuery:  cleanQuery,
		Explanation: fmt.Sprintf("'%s' এর জন্য সেরা ফলাফলসমূহ", cleanQuery),
	}

	modelName := "fallback"
	promptTok, outTok := 0, 0
	status := "fallback"
	if s.provider != nil && s.provider.IsAvailable() {
		modelName = s.provider.ModelName()
		sysPrompt := `You are the food search semantic parser for KAZI SuperApp delivery platform in Bangladesh.
Analyze the user's food query and return a compact JSON object with exact keys:
{
  "cuisine": "food cuisine like biryani, burger, bengali, fast food, etc. or empty",
  "dietary": "dietary preference like low-oil, spicy, vegetarian, healthy, or empty",
  "price_range": "budget, mid, premium, or empty",
  "mood": "comfort, party, quick, healthy, or empty",
  "clean_query": "extracted core food item or restaurant keyword",
  "explanation": "concise 1-sentence Bengali explanation of what is searched"
}
Output ONLY raw valid JSON. Do not include markdown codeblocks or quotes around the JSON.`

		chatReq := aicore.ChatRequest{
			SystemPrompt: sysPrompt,
			Messages: []aicore.Message{
				{Role: "user", Content: cleanQuery},
			},
			MaxTokens:   256,
			Temperature: 0.2,
		}

		resp, err := s.provider.Chat(ctx, chatReq)
		if err == nil && resp != nil && resp.Content != "" {
			modelName = resp.Model
			promptTok = resp.TokensUsed.PromptTokens
			outTok = resp.TokensUsed.CompletionTokens
			status = "success"

			raw := strings.TrimSpace(resp.Content)
			raw = strings.TrimPrefix(raw, "```json")
			raw = strings.TrimPrefix(raw, "```")
			raw = strings.TrimSuffix(raw, "```")
			raw = strings.TrimSpace(raw)

			var parsed NLPSearchIntent
			if jsonErr := json.Unmarshal([]byte(raw), &parsed); jsonErr == nil && parsed.CleanQuery != "" {
				intent = parsed
			}
		} else if err != nil {
			status = "error"
		}
	}

	// 3. Database search using clean query & cuisine
	searchTerm := intent.CleanQuery
	if searchTerm == "" {
		searchTerm = cleanQuery
	}
	likePattern := "%" + searchTerm + "%"

	var merchants []NLPMerchantHit
	if s.db != nil {
		s.db.WithContext(ctx).Raw(`
			SELECT id, business_name, COALESCE(logo_url, '') as logo_url,
				COALESCE(full_address, '') as full_address,
				COALESCE(rating_avg, 4.5) as rating_avg, COALESCE(rating_count, 0) as rating_count,
				COALESCE(prep_time_avg, 25) as prep_time_avg,
				CASE WHEN location IS NOT NULL THEN
					ROUND((ST_Distance(location::geography, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography) / 1000.0)::numeric, 1)
				ELSE 2.5 END as distance_km,
				COALESCE(business_type, '') as cuisine_type
			FROM merchants
			WHERE status = 'active' AND deleted_at IS NULL
				AND (business_name ILIKE ? OR description ILIKE ? OR ? ILIKE ('%' || business_name || '%'))
			ORDER BY distance_km ASC, rating_avg DESC
			LIMIT 10
		`, lng, lat, likePattern, likePattern, searchTerm).Scan(&merchants)
	}

	var products []NLPProductHit
	if s.db != nil {
		s.db.WithContext(ctx).Raw(`
			SELECT p.id, p.merchant_id, COALESCE(m.business_name, '') as merchant_name,
				COALESCE(m.full_address, '') as merchant_address,
				COALESCE(m.prep_time_avg, 25) as prep_time_avg,
				CASE WHEN m.location IS NOT NULL THEN
					ROUND((ST_Distance(m.location::geography, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography) / 1000.0)::numeric, 1)
				ELSE 2.5 END as distance_km,
				p.name, COALESCE(p.description, '') as description,
				p.price, COALESCE(p.compare_at_price, 0) as compare_at_price,
				COALESCE(p.image_urls[1], '') as image_url
			FROM products p
			LEFT JOIN merchants m ON m.id = p.merchant_id
			WHERE p.is_available = true AND p.deleted_at IS NULL
				AND (p.name ILIKE ? OR p.name_bn ILIKE ? OR p.description ILIKE ?)
			ORDER BY distance_km ASC, p.price ASC
			LIMIT 20
		`, lng, lat, likePattern, likePattern, likePattern).Scan(&products)
	}

	result := &NLPSearchResponse{
		Intent:      intent,
		Merchants:   merchants,
		Products:    products,
		Explanation: intent.Explanation,
		Cached:      false,
	}

	// 4. Save to Redis cache
	if s.cache != nil {
		if data, err := json.Marshal(result); err == nil {
			_ = s.cache.Set(ctx, "nlp_search", cacheKey, &aicore.ChatResponse{Content: string(data), Model: modelName}, 1*time.Hour)
		}
	}

	s.RecordAuditLog(ctx, AIAuditEntry{
		Feature:   "nlp_search",
		Model:     modelName,
		Prompt:    cleanQuery,
		Response:  result.Explanation,
		TokensIn:  promptTok,
		TokensOut: outTok,
		LatencyMs: time.Since(start).Milliseconds(),
		Cached:    false,
		Status:    status,
		Note:      cleanQuery,
	})

	return result, nil
}

// SupportChatRequest represents a message sent to the AI Customer Support bot.
type SupportChatRequest struct {
	Message  string `json:"message"`
	Language string `json:"language,omitempty"`
}

// SupportChatResponse represents the resolution and actions returned by AI Support.
type SupportChatResponse struct {
	Reply        string      `json:"reply"`
	Action       *ChatAction `json:"action,omitempty"`
	Suggestions  []string    `json:"suggestions,omitempty"`
	OrderContext string      `json:"order_context,omitempty"`
}

// HandleSupportChat provides 24/7 AI-driven customer service with order context and escalation.
func (s *AIService) HandleSupportChat(ctx context.Context, userID uuid.UUID, message, lang string) (*SupportChatResponse, error) {
	if lang == "" {
		lang = "bn"
	}
	cleanMsg := strings.TrimSpace(message)
	if cleanMsg == "" {
		reply := "আসসালামু আলাইকুম! KAZI কাস্টমার কেয়ারে আপনাকে স্বাগতম। আপনার অর্ডার বা কোনো সমস্যা সম্পর্কে বলুন — আমি সাহায্য করছি।"
		if lang == "en" {
			reply = "Welcome to KAZI Customer Care! Please describe your order issue or query — I'm here to assist 24/7."
		}
		return &SupportChatResponse{
			Reply: reply,
			Suggestions: []string{
				"আমার অর্ডার কোথায়?",
				"দেরি হচ্ছে কেন?",
				"রিফান্ড পলিসি কী?",
				"সাপোর্ট টিকিট খুলুন",
			},
		}, nil
	}

	// Fetch recent orders for context if user is logged in
	var recentOrders []struct {
		OrderNumber string    `gorm:"column:order_number"`
		Status      string    `gorm:"column:status"`
		TotalAmount int64     `gorm:"column:total_amount"`
		CreatedAt   time.Time `gorm:"column:created_at"`
	}
	var orderContextStr string
	if s.db != nil && userID != uuid.Nil {
		s.db.WithContext(ctx).Raw(`
			SELECT order_number, status, total_amount, created_at
			FROM orders
			WHERE user_id = ?
			ORDER BY created_at DESC
			LIMIT 2
		`, userID).Scan(&recentOrders)

		if len(recentOrders) > 0 {
			var sb strings.Builder
			for _, o := range recentOrders {
				sb.WriteString(fmt.Sprintf("অর্ডার #%s (স্ট্যাটাস: %s, পরিমাণ: ৳%d); ", o.OrderNumber, o.Status, o.TotalAmount/100))
			}
			orderContextStr = sb.String()
		}
	}

	// Determine if user wants human escalation or ticket
	lowerMsg := strings.ToLower(cleanMsg)
	isTicketIntent := containsAny(lowerMsg, []string{"টিকেট", "টিকিট", "অভিযোগ", "complaint", "ticket", "মানুষের সাথে কথা", "কথা বলতে চাই", "agent", "human"})

	// System prompt for Support AI
	sysPrompt := fmt.Sprintf(`You are KAZI Care, the 24/7 empathetic Customer Support AI Assistant for KAZI SuperApp delivery platform in Bangladesh.
Key Policies:
1. Delivery Time: Usually 30-45 minutes depending on traffic. Riders can be tracked live in app.
2. Refund Policy: If an item is damaged or missing, customer must claim within 2 hours of delivery. Approved refunds are credited to bKash/Nagad/Wallet within 24 hours.
3. Order Cancellation: Orders can only be cancelled before the restaurant begins preparation.
4. Support Tickets: If issue cannot be resolved by AI, offer to open a formal support ticket.

Customer Info:
%s

Tone: Respectful, reassuring, and concise. Reply in Bengali if user asks in Bengali, English if in English.`,
		func() string {
			if orderContextStr != "" {
				return "Recent Orders: " + orderContextStr
			}
			return "No recent orders found on record (guest or new account)."
		}(),
	)

	reply := "আপনার বার্তার জন্য ধন্যবাদ। আমাদের টিম সার্বক্ষণিক আপনার সেবায় নিয়োজিত। বিস্তারিত কোনো সমস্যা হলে অনুগ্রহ করে আমাদের সাপোর্ট টিকিট তৈরি করুন।"
	if lang == "en" {
		reply = "Thank you for reaching out. If you are experiencing an order issue, please open a support ticket and our team will resolve it swiftly."
	}

	supportStart := time.Now()
	modelName := "fallback"
	promptTok, outTok := 0, 0
	status := "fallback"
	if s.provider != nil && s.provider.IsAvailable() {
		modelName = s.provider.ModelName()
		chatReq := aicore.ChatRequest{
			SystemPrompt: sysPrompt,
			Messages: []aicore.Message{
				{Role: "user", Content: cleanMsg},
			},
			MaxTokens:   512,
			Temperature: 0.4,
		}
		if aiResp, err := s.provider.Chat(ctx, chatReq); err == nil && aiResp != nil && aiResp.Content != "" {
			reply = strings.TrimSpace(aiResp.Content)
			modelName = aiResp.Model
			promptTok = aiResp.TokensUsed.PromptTokens
			outTok = aiResp.TokensUsed.CompletionTokens
			status = "success"
		} else if err != nil {
			status = "error"
		}
	}
	s.RecordAuditLog(ctx, AIAuditEntry{
		UserID:    userID,
		Feature:   "support_chat",
		Model:     modelName,
		Prompt:    cleanMsg,
		Response:  reply,
		TokensIn:  promptTok,
		TokensOut: outTok,
		LatencyMs: time.Since(supportStart).Milliseconds(),
		Status:    status,
	})

	resp := &SupportChatResponse{
		Reply:        reply,
		OrderContext: orderContextStr,
		Suggestions: []string{
			"অর্ডার ট্র্যাক করুন",
			"রিফান্ড পলিসি",
			"সাপোর্ট টিকিট ফর্ম",
			"অন্য সমস্যা",
		},
	}

	if isTicketIntent {
		resp.Action = &ChatAction{
			Type: "create_ticket",
			Payload: map[string]string{
				"subject":  cleanMsg,
				"category": "order_issue",
			},
		}
	}

	return resp, nil
}
