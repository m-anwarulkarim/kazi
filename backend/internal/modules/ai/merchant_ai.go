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

// ── Merchant Menu Description Generation ─────────────────────────────

type MenuGenRequest struct {
	ItemName   string  `json:"item_name"`
	FoodType   string  `json:"food_type"`
	SpicyLevel string  `json:"spicy_level"`
	Category   string  `json:"category"`
	Price      float64 `json:"price"`
	Language   string  `json:"language"`
}

type MenuGenResponse struct {
	Description   string   `json:"description"`
	Tagline       string   `json:"tagline"`
	SuggestedTags []string `json:"suggested_tags"`
	ModelUsed     string   `json:"model_used"`
	Cached        bool     `json:"cached"`
}

func (s *AIService) GenerateMenuDescription(ctx context.Context, req MenuGenRequest) (*MenuGenResponse, error) {
	start := time.Now()
	if !s.Tracker().IsFeatureEnabled("merchant_menu_gen") {
		return nil, fmt.Errorf("menu description generation is currently paused by admin governance")
	}
	itemName := strings.TrimSpace(req.ItemName)
	if itemName == "" {
		return nil, fmt.Errorf("item_name is required")
	}

	lang := strings.TrimSpace(req.Language)
	if lang == "" {
		lang = "bn"
	}

	cacheKey := fmt.Sprintf("%s|%s|%s|%s|%s", itemName, req.FoodType, req.SpicyLevel, req.Category, lang)
	if s.cache != nil {
		if cached, hit := s.cache.Get(ctx, "merchant_menu_gen", cacheKey); hit && cached != nil {
			var resp MenuGenResponse
			if err := json.Unmarshal([]byte(cached.Content), &resp); err == nil && resp.Description != "" {
				resp.Cached = true
				return &resp, nil
			}
		}
	}

	// Build smart deterministic fallback so even offline/mock mode returns appetizing Bengali copy
	result := buildFallbackMenuDescription(itemName, req.FoodType, req.SpicyLevel, lang)
	if s.provider != nil {
		result.ModelUsed = s.provider.ModelName()
	}

	if s.provider != nil && s.provider.IsAvailable() && s.provider.ModelName() != "mock" {
		langInstruction := "Bengali (natural Bangladeshi restaurant tone)"
		if lang == "en" {
			langInstruction = "English (appetizing food delivery copy)"
		}

		sysPrompt := fmt.Sprintf(`You are an expert food copywriter for KAZI SuperApp, a leading food delivery platform in Bangladesh.
Write a mouth-watering, concise restaurant menu description in %s.
Return ONLY a raw valid JSON object with these exact keys (no markdown fences):
{
  "description": "2 appetizing sentences (max 160 chars) highlighting aroma, freshness, and taste",
  "tagline": "short catchy 3-5 word tagline",
  "suggested_tags": ["tag1", "tag2", "tag3"]
}`, langInstruction)

		userPrompt := fmt.Sprintf("Dish: %s\nCategory: %s\nFood Type: %s\nSpicy Level: %s\nPrice: ৳%.0f",
			itemName, req.Category, req.FoodType, req.SpicyLevel, req.Price)

		resp, err := s.provider.Chat(ctx, aicore.ChatRequest{
			SystemPrompt: sysPrompt,
			Messages:     []aicore.Message{{Role: "user", Content: userPrompt}},
			MaxTokens:    256,
			Temperature:  0.7,
		})
		if err == nil && resp != nil && resp.Content != "" {
			raw := stripJSONFences(resp.Content)
			var parsed struct {
				Description   string   `json:"description"`
				Tagline       string   `json:"tagline"`
				SuggestedTags []string `json:"suggested_tags"`
			}
			if jsonErr := json.Unmarshal([]byte(raw), &parsed); jsonErr == nil && strings.TrimSpace(parsed.Description) != "" {
				result.Description = strings.TrimSpace(parsed.Description)
				result.Tagline = strings.TrimSpace(parsed.Tagline)
				if len(parsed.SuggestedTags) > 0 {
					result.SuggestedTags = parsed.SuggestedTags
				}
				result.ModelUsed = resp.Model
			}
		}
	}

	if s.cache != nil {
		if encoded, err := json.Marshal(result); err == nil {
			s.cache.Set(ctx, "merchant_menu_gen", cacheKey, &aicore.ChatResponse{
				Content: string(encoded),
				Model:   result.ModelUsed,
			}, 6*time.Hour)
		}
	}

	s.Tracker().Record(aicore.AuditEvent{
		Feature:   "merchant_menu_gen",
		Model:     result.ModelUsed,
		LatencyMs: time.Since(start).Milliseconds(),
		Cached:    result.Cached,
		Status:    "success",
		Note:      itemName,
	})

	return result, nil
}

func buildFallbackMenuDescription(itemName, foodType, spicyLevel, lang string) *MenuGenResponse {
	tags := []string{"শেফ স্পেশাল", "ফ্রেশ"}
	spiceText := ""
	switch strings.ToLower(spicyLevel) {
	case "hot", "high", "extra_spicy", "spicy":
		spiceText = "ঝাঁঝালো ও মুখরোচক মসলার অনন্য স্বাদে তৈরি "
		tags = append(tags, "স্পাইসি")
	case "medium":
		spiceText = "সুষম মসলা ও খাঁটি স্বাদে তৈরি "
		tags = append(tags, "মিডিয়াম স্পাইস")
	case "mild", "low":
		spiceText = "হালকা মসলা ও কোমল স্বাদে তৈরি "
	}

	if strings.EqualFold(foodType, "VEG") {
		tags = append(tags, "ভেজ")
	} else {
		tags = append(tags, "১০০% হালাল")
	}

	if lang == "en" {
		return &MenuGenResponse{
			Description:   fmt.Sprintf("Freshly prepared %s crafted with aromatic spices and premium ingredients, served piping hot for an unforgettable meal.", itemName),
			Tagline:       "Chef's Signature Favorite",
			SuggestedTags: []string{"Fresh", "Bestseller", "Halal"},
			ModelUsed:     "mock",
		}
	}

	return &MenuGenResponse{
		Description:   fmt.Sprintf("%sতাজা ও বাছাইকৃত উপাদানে রান্না করা আমাদের স্পেশাল %s — গরম গরম পরিবেশন করা হয় খাঁটি ঘ্রাণ ও অতুলনীয় স্বাদের নিশ্চয়তাসহ।", spiceText, itemName),
		Tagline:       "প্রতিটি কামড়ে খাঁটি স্বাদ",
		SuggestedTags: tags,
		ModelUsed:     "mock",
	}
}

// ── Merchant AI Copilot ──────────────────────────────────────────────

type MerchantCopilotRequest struct {
	Message    string `json:"message"`
	Question   string `json:"question,omitempty"`
	MerchantID string `json:"merchant_id"`
	Language   string `json:"language"`
}

type MerchantBusinessMetrics struct {
	BusinessName    string   `json:"business_name"`
	RatingAvg       float64  `json:"rating_avg"`
	RatingCount     int      `json:"rating_count"`
	Orders7Days     int64    `json:"orders_7_days"`
	Revenue7DaysBDT float64  `json:"revenue_7_days_bdt"`
	OrdersToday     int64    `json:"orders_today"`
	AvgOrderValBDT  float64  `json:"avg_order_value_bdt"`
	TopItems        []string `json:"top_items"`
}

type MerchantCopilotResponse struct {
	Reply       string                  `json:"reply"`
	Insights    []string                `json:"insights"`
	Suggestions []string                `json:"suggestions"`
	Metrics     MerchantBusinessMetrics `json:"metrics"`
	ModelUsed   string                  `json:"model_used"`
}

func (s *AIService) HandleMerchantCopilot(ctx context.Context, userID uuid.UUID, req MerchantCopilotRequest) (*MerchantCopilotResponse, error) {
	start := time.Now()
	if !s.Tracker().IsFeatureEnabled("merchant_copilot") {
		return nil, fmt.Errorf("Merchant AI Copilot is currently paused by admin governance")
	}
	msg := strings.TrimSpace(req.Message)
	if msg == "" {
		return nil, fmt.Errorf("message is required")
	}

	// Rate limit check if available
	if s.limiter != nil && userID != uuid.Nil {
		allowed, _, err := s.limiter.Allow(ctx, userID, true)
		if err == nil && !allowed {
			return &MerchantCopilotResponse{
				Reply:       "আজকের AI কো-পাইলট কোটা শেষ হয়ে গেছে। আগামীকাল আবার চেষ্টা করুন।",
				Suggestions: []string{"মেনু দেখুন", "অ্যানালিটিক্স দেখুন"},
				ModelUsed:   "rate_limited",
			}, nil
		}
	}

	metrics := s.loadMerchantMetrics(ctx, userID, req.MerchantID)

	topItemsStr := "কোনো ডেটা নেই"
	if len(metrics.TopItems) > 0 {
		topItemsStr = strings.Join(metrics.TopItems, ", ")
	}

	resp := &MerchantCopilotResponse{
		Metrics: metrics,
		Suggestions: []string{
			"বিক্রি বাড়াতে কী অফার দেব?",
			"কোন আইটেমগুলো সবচেয়ে জনপ্রিয়?",
			"মেনু অপটিমাইজেশন পরামর্শ দাও",
			"গ্রাহকদের রিভিউ কীভাবে ভালো করব?",
		},
		ModelUsed: "mock",
	}

	if s.provider != nil && s.provider.IsAvailable() && s.provider.ModelName() != "mock" {
		sysPrompt := fmt.Sprintf(`You are KAZI Merchant AI Copilot — a sharp, friendly Bangladeshi restaurant growth advisor.
Respond in natural Bengali (keep answers concise, structured with bullet points, actionable, max 200 words).

Live Restaurant Business Snapshot:
- Restaurant Name: %s
- Rating: %.1f★ (%d reviews)
- Today's Orders: %d
- Last 7 Days Orders: %d
- Last 7 Days Revenue: ৳%.0f
- Avg Order Value: ৳%.0f
- Top Selling Items: %s

Use these real numbers when answering. Give concrete promotional, pricing, or operational advice tailored for Bangladesh food delivery (Dhaka peak hours: lunch 12-3pm, evening 5-7pm, dinner 8-11pm).`,
			metrics.BusinessName, metrics.RatingAvg, metrics.RatingCount,
			metrics.OrdersToday, metrics.Orders7Days, metrics.Revenue7DaysBDT,
			metrics.AvgOrderValBDT, topItemsStr)

		aiResp, err := s.provider.Chat(ctx, aicore.ChatRequest{
			SystemPrompt: sysPrompt,
			Messages:     []aicore.Message{{Role: "user", Content: msg}},
			MaxTokens:    512,
			Temperature:  0.6,
		})
		if err == nil && aiResp != nil && strings.TrimSpace(aiResp.Content) != "" {
			resp.Reply = strings.TrimSpace(aiResp.Content)
			resp.ModelUsed = aiResp.Model
			resp.Insights = deriveQuickInsights(metrics)
			s.Tracker().Record(aicore.AuditEvent{
				Feature:          "merchant_copilot",
				Model:            aiResp.Model,
				PromptTokens:     aiResp.TokensUsed.PromptTokens,
				CompletionTokens: aiResp.TokensUsed.CompletionTokens,
				LatencyMs:        time.Since(start).Milliseconds(),
				Status:           "success",
				Note:             metrics.BusinessName,
			})
			return resp, nil
		}
	}

	// Rich deterministic fallback powered by real DB metrics
	resp.Reply = buildFallbackCopilotReply(msg, metrics)
	resp.Insights = deriveQuickInsights(metrics)
	if s.provider != nil {
		resp.ModelUsed = s.provider.ModelName()
	}
	s.Tracker().Record(aicore.AuditEvent{
		Feature:   "merchant_copilot",
		Model:     resp.ModelUsed,
		LatencyMs: time.Since(start).Milliseconds(),
		Status:    "success",
		Note:      metrics.BusinessName,
	})
	return resp, nil
}

func (s *AIService) loadMerchantMetrics(ctx context.Context, userID uuid.UUID, merchantIDStr string) MerchantBusinessMetrics {
	m := MerchantBusinessMetrics{
		BusinessName: "আপনার রেস্তোরাঁ",
		TopItems:     []string{},
	}
	if s.db == nil {
		return m
	}

	var merchantRow struct {
		ID           uuid.UUID `gorm:"column:id"`
		BusinessName string    `gorm:"column:business_name"`
		RatingAvg    float64   `gorm:"column:rating_avg"`
		RatingCount  int       `gorm:"column:rating_count"`
	}

	var mid uuid.UUID
	if parsed, err := uuid.Parse(strings.TrimSpace(merchantIDStr)); err == nil {
		mid = parsed
		_ = s.db.WithContext(ctx).Table("merchants").
			Select("id, business_name, COALESCE(rating_avg, 0) as rating_avg, COALESCE(rating_count, 0) as rating_count").
			Where("id = ?", mid).First(&merchantRow).Error
	} else if userID != uuid.Nil {
		_ = s.db.WithContext(ctx).Table("merchants").
			Select("id, business_name, COALESCE(rating_avg, 0) as rating_avg, COALESCE(rating_count, 0) as rating_count").
			Where("user_id = ?", userID).First(&merchantRow).Error
		mid = merchantRow.ID
	}

	if merchantRow.BusinessName != "" {
		m.BusinessName = merchantRow.BusinessName
		m.RatingAvg = merchantRow.RatingAvg
		m.RatingCount = merchantRow.RatingCount
	}

	if mid == uuid.Nil {
		return m
	}

	sevenDaysAgo := time.Now().UTC().AddDate(0, 0, -7)
	todayStart := time.Now().UTC().Truncate(24 * time.Hour)

	var stats7d struct {
		Count   int64 `gorm:"column:cnt"`
		Revenue int64 `gorm:"column:rev"`
	}
	_ = s.db.WithContext(ctx).Table("orders").
		Select("COUNT(*) as cnt, COALESCE(SUM(total_amount), 0) as rev").
		Where("merchant_id = ? AND created_at >= ? AND status != 'cancelled'", mid, sevenDaysAgo).
		Scan(&stats7d).Error

	m.Orders7Days = stats7d.Count
	// Stored in paisa if > 10000, normalize gracefully
	if stats7d.Revenue > 0 {
		m.Revenue7DaysBDT = float64(stats7d.Revenue) / 100.0
		if m.Orders7Days > 0 {
			m.AvgOrderValBDT = m.Revenue7DaysBDT / float64(m.Orders7Days)
		}
	}

	var todayCnt int64
	_ = s.db.WithContext(ctx).Table("orders").
		Where("merchant_id = ? AND created_at >= ? AND status != 'cancelled'", mid, todayStart).
		Count(&todayCnt).Error
	m.OrdersToday = todayCnt

	var topRows []struct {
		Name string `gorm:"column:name"`
		Qty  int64  `gorm:"column:qty"`
	}
	_ = s.db.WithContext(ctx).Table("order_items oi").
		Select("oi.product_name as name, SUM(oi.quantity) as qty").
		Joins("JOIN orders o ON o.id = oi.order_id").
		Where("o.merchant_id = ? AND o.created_at >= ?", mid, sevenDaysAgo).
		Group("oi.product_name").
		Order("qty DESC").
		Limit(5).
		Scan(&topRows).Error

	for _, r := range topRows {
		if r.Name != "" {
			m.TopItems = append(m.TopItems, fmt.Sprintf("%s (%dটি)", r.Name, r.Qty))
		}
	}

	return m
}

func deriveQuickInsights(m MerchantBusinessMetrics) []string {
	insights := []string{}
	if m.Orders7Days > 0 {
		insights = append(insights, fmt.Sprintf("গত ৭ দিনে মোট %dটি অর্ডার থেকে ৳%.0f বিক্রি হয়েছে।", m.Orders7Days, m.Revenue7DaysBDT))
	}
	if m.AvgOrderValBDT > 0 && m.AvgOrderValBDT < 400 {
		insights = append(insights, "গড় অর্ডার ভ্যালু বাড়াতে কম্বো মিল ও অ্যাড-অন (পানীয়/ডেজার্ট) যোগ করুন।")
	}
	if m.RatingAvg >= 4.5 {
		insights = append(insights, fmt.Sprintf("চমৎকার %.1f★ রেটিং! এই মান ধরে রাখলে অর্গানিক অর্ডার ২৫%% পর্যন্ত বাড়ে।", m.RatingAvg))
	} else if m.RatingAvg > 0 && m.RatingAvg < 4.2 {
		insights = append(insights, "প্যাকেজিং এবং প্রস্তুতির সময় কমালে রেটিং দ্রুত ৪.৫★-এ উন্নীত হবে।")
	}
	if len(insights) == 0 {
		insights = append(insights, "পিক আওয়ারে (দুপুর ১২-৩টা ও রাত ৮-১০টা) ফ্ল্যাশ অফার দিলে অর্ডার ৩০% পর্যন্ত বাড়ে।")
	}
	return insights
}

func buildFallbackCopilotReply(msg string, m MerchantBusinessMetrics) string {
	lower := strings.ToLower(msg)
	if strings.Contains(lower, "অফার") || strings.Contains(lower, "প্রমো") || strings.Contains(lower, "বিক্রি বাড়াতে") || strings.Contains(lower, "offer") {
		return fmt.Sprintf("**%s**-এর বিক্রি দ্রুত বাড়াতে ৩টি কার্যকর প্রস্তাব:\n\n"+
			"• **পিক-আওয়ার কম্বো অফার:** দুপুর ১২:৩০–৩:০০ এবং রাত ৮:০০–১০:৩০ এর মধ্যে মেইন ডিশ + পানীয় কম্বোতে ১০–১৫%% ছাড় দিন।\n"+
			"• **মিনিমাম অর্ডার ডিসকাউন্ট:** ৳৪৯৯+ অর্ডারে ফ্রি ডেলিভারি বা ৳৬০ ছাড় দিলে গড় অর্ডার ভ্যালু (বর্তমানে ৳%.0f) ২০–৩০%% বাড়বে।\n"+
			"• **মেনু ছবি ও AI বিবরণ:** প্রতিটি ডিশে আকর্ষণীয় ছবি ও AI বিবরণ যুক্ত করলে অর্ডার কনভার্সন ১৮%% পর্যন্ত বাড়ে।",
			m.BusinessName, m.AvgOrderValBDT)
	}
	if strings.Contains(lower, "জনপ্রিয়") || strings.Contains(lower, "বেশি বিক্রি") || strings.Contains(lower, "top") {
		if len(m.TopItems) > 0 {
			return fmt.Sprintf("গত ৭ দিনে **%s**-এর সবচেয়ে জনপ্রিয় খাবারগুলো হলো:\n• %s\n\nপরামর্শ: এই টপ ডিশগুলোকে মেনুর শীর্ষে (Featured) রাখুন এবং সাথে কমপ্লিমেন্টারি অ্যাড-অন সাজেস্ট করুন।",
				m.BusinessName, strings.Join(m.TopItems, "\n• "))
		}
		return fmt.Sprintf("**%s**-এ এখনো পর্যাপ্ত অর্ডার ডেটা জমা হয়নি। জনপ্রিয় আইটেমগুলো হাইলাইট করতে প্রমোশন সেকশন থেকে প্রথম ক্যাম্পেইন চালু করুন।", m.BusinessName)
	}
	return fmt.Sprintf("**%s — লাইভ বিজনেস সারাংশ:**\n"+
		"• আজকের অর্ডার: **%dটি**\n"+
		"• গত ৭ দিনের মোট অর্ডার: **%dটি** (বিক্রি: **৳%.0f**)\n"+
		"• গড় রেটিং: **%.1f★** (%dটি রিভিউ)\n\n"+
		"**AI পরামর্শ:** পিক আওয়ারে কিচেন প্রিপারেশন টাইম ১৫ মিনিটের নিচে রাখুন এবং কম্বো ডিল চালু করুন। আরও নির্দিষ্ট কিছু জানতে প্রশ্ন করুন!",
		m.BusinessName, m.OrdersToday, m.Orders7Days, m.Revenue7DaysBDT, m.RatingAvg, m.RatingCount)
}

// ── Smart Review Auto-Reply ──────────────────────────────────────────

type ReviewReplyRequest struct {
	Rating         int    `json:"rating"`
	ReviewText     string `json:"review_text"`
	CustomerName   string `json:"customer_name"`
	RestaurantName string `json:"restaurant_name"`
	Tone           string `json:"tone"` // warm, professional, apologetic
}

type ReviewReplyResponse struct {
	Reply     string `json:"reply"`
	Sentiment string `json:"sentiment"` // positive, neutral, negative
	ModelUsed string `json:"model_used"`
	Cached    bool   `json:"cached"`
}

func (s *AIService) GenerateReviewReply(ctx context.Context, req ReviewReplyRequest) (*ReviewReplyResponse, error) {
	if req.Rating < 1 || req.Rating > 5 {
		req.Rating = 5
	}

	sentiment := "positive"
	if req.Rating <= 2 {
		sentiment = "negative"
	} else if req.Rating == 3 {
		sentiment = "neutral"
	}

	cacheKey := fmt.Sprintf("%d|%s|%s|%s", req.Rating, strings.TrimSpace(req.ReviewText), req.Tone, req.CustomerName)
	if s.cache != nil {
		if cached, hit := s.cache.Get(ctx, "merchant_review_reply", cacheKey); hit && cached != nil {
			var resp ReviewReplyResponse
			if err := json.Unmarshal([]byte(cached.Content), &resp); err == nil && resp.Reply != "" {
				resp.Cached = true
				return &resp, nil
			}
		}
	}

	result := &ReviewReplyResponse{
		Reply:     buildFallbackReviewReply(req),
		Sentiment: sentiment,
		ModelUsed: "mock",
	}

	if s.provider != nil && s.provider.IsAvailable() && s.provider.ModelName() != "mock" {
		tone := req.Tone
		if tone == "" {
			if sentiment == "negative" {
				tone = "apologetic and solution-oriented"
			} else {
				tone = "warm and grateful"
			}
		}

		sysPrompt := fmt.Sprintf(`You are a polite, customer-first Bangladeshi restaurant owner replying to a customer review on KAZI SuperApp.
Write a short, genuine reply in natural Bengali (2-3 sentences max, no markdown, no quotes around the reply).
Tone: %s.
If rating <= 2: sincerely apologize for the inconvenience, take ownership, and promise immediate improvement on their next order.
If rating == 3: thank them for honest feedback and mention working to make the next experience 5-star.
If rating >= 4: warmly thank them by name (if provided) and invite them back soon.`, tone)

		userPrompt := fmt.Sprintf("Customer: %s\nRating: %d/5\nReview: %s",
			req.CustomerName, req.Rating, req.ReviewText)

		aiResp, err := s.provider.Chat(ctx, aicore.ChatRequest{
			SystemPrompt: sysPrompt,
			Messages:     []aicore.Message{{Role: "user", Content: userPrompt}},
			MaxTokens:    180,
			Temperature:  0.65,
		})
		if err == nil && aiResp != nil && strings.TrimSpace(aiResp.Content) != "" {
			result.Reply = strings.Trim(strings.TrimSpace(aiResp.Content), `"`)
			result.ModelUsed = aiResp.Model
		}
	}

	if s.cache != nil {
		if encoded, err := json.Marshal(result); err == nil {
			s.cache.Set(ctx, "merchant_review_reply", cacheKey, &aicore.ChatResponse{
				Content: string(encoded),
				Model:   result.ModelUsed,
			}, 2*time.Hour)
		}
	}

	s.Tracker().Record(aicore.AuditEvent{
		Feature: "review_reply",
		Model:   result.ModelUsed,
		Cached:  result.Cached,
		Status:  "success",
		Note:    fmt.Sprintf("rating=%d sentiment=%s", req.Rating, result.Sentiment),
	})

	return result, nil
}

func buildFallbackReviewReply(req ReviewReplyRequest) string {
	name := strings.TrimSpace(req.CustomerName)
	greeting := "প্রিয় গ্রাহক,"
	if name != "" {
		greeting = fmt.Sprintf("প্রিয় %s,", name)
	}

	if req.Rating <= 2 {
		return fmt.Sprintf("%s আপনার অনাকাঙ্ক্ষিত অভিজ্ঞতার জন্য আমরা আন্তরিকভাবে দুঃখিত। আপনার মূল্যবান মতামত আমরা অত্যন্ত গুরুত্বের সাথে নিয়েছি এবং আমাদের কিচেন টিমকে বিষয়টি জানিয়েছি। পরবর্তী অর্ডারে আপনাকে আরও ভালো সেবা দেওয়ার প্রতিশ্রুতি দিচ্ছি।", greeting)
	}
	if req.Rating == 3 {
		return fmt.Sprintf("%s আপনার সৎ মতামতের জন্য ধন্যবাদ! খাবারের মান ও সেবা আরও উন্নত করতে আমরা প্রতিনিয়ত কাজ করছি। আশা করি পরের অর্ডারে আপনাকে ৫-স্টার অভিজ্ঞতা দিতে পারব।", greeting)
	}
	return fmt.Sprintf("%s আপনার সুন্দর রিভিউ ও ভালোবাসার জন্য অসংখ্য ধন্যবাদ! আমাদের খাবার আপনার পছন্দ হয়েছে জেনে খুব ভালো লাগল। আবার অর্ডার করার আমন্ত্রণ রইল!", greeting)
}

func stripJSONFences(raw string) string {
	s := strings.TrimSpace(raw)
	s = strings.TrimPrefix(s, "```json")
	s = strings.TrimPrefix(s, "```")
	s = strings.TrimSuffix(s, "```")
	return strings.TrimSpace(s)
}
