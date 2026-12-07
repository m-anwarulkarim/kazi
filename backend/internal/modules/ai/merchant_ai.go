package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	aicore "github.com/kazi/delivery-platform/internal/ai"
	"github.com/kazi/delivery-platform/internal/middleware"
)

type merchantAIValidationError string

func (e merchantAIValidationError) Error() string { return string(e) }

type merchantAIGovernanceError string

func (e merchantAIGovernanceError) Error() string { return string(e) }

func isEnglishLang(lang string) bool {
	l := strings.ToLower(strings.TrimSpace(lang))
	return l == "en" || strings.HasPrefix(l, "en-") || l == "english"
}

func userRoleFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if role, ok := ctx.Value(middleware.UserRoleKey).(string); ok {
		return strings.TrimSpace(role)
	}
	return ""
}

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
		return nil, merchantAIGovernanceError("menu description generation is currently paused by admin governance")
	}
	itemName := strings.TrimSpace(req.ItemName)
	if itemName == "" {
		return nil, merchantAIValidationError("item_name is required")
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
				s.RecordAuditLog(ctx, AIAuditEntry{
					UserRole:  "merchant",
					Feature:   "merchant_menu_gen",
					Model:     resp.ModelUsed,
					Prompt:    itemName,
					Response:  resp.Description,
					LatencyMs: time.Since(start).Milliseconds(),
					Cached:    true,
					Status:    "success",
					Note:      itemName,
				})
				return &resp, nil
			}
		}
	}

	// Build smart deterministic fallback so even offline/mock mode returns appetizing Bengali copy
	result := buildFallbackMenuDescription(itemName, req.FoodType, req.SpicyLevel, lang)
	if s.provider != nil {
		result.ModelUsed = s.provider.ModelName()
	}

	promptTok, outTok := 0, 0
	status := "fallback"
	userPrompt := fmt.Sprintf(`Dish: %s
Category: %s
Food Type: %s
Spicy Level: %s
Price: %.0f`,
		itemName, req.Category, req.FoodType, req.SpicyLevel, req.Price)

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

		resp, err := s.provider.Chat(ctx, aicore.ChatRequest{
			SystemPrompt: sysPrompt,
			Messages:     []aicore.Message{{Role: "user", Content: userPrompt}},
			MaxTokens:    256,
			Temperature:  0.7,
		})
		if err == nil && resp != nil && resp.Content != "" {
			promptTok = resp.TokensUsed.PromptTokens
			outTok = resp.TokensUsed.CompletionTokens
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
				status = "success"
			}
		} else if err != nil {
			status = "error"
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

	s.RecordAuditLog(ctx, AIAuditEntry{
		UserRole:  "merchant",
		Feature:   "merchant_menu_gen",
		Model:     result.ModelUsed,
		Prompt:    userPrompt,
		Response:  result.Description,
		TokensIn:  promptTok,
		TokensOut: outTok,
		LatencyMs: time.Since(start).Milliseconds(),
		Cached:    result.Cached,
		Status:    status,
		Note:      itemName,
	})

	return result, nil
}

func buildFallbackMenuDescription(itemName, foodType, spicyLevel, lang string) *MenuGenResponse {
	tags := []string{"Chef's Special", "Fresh"}
	spiceText := ""
	switch strings.ToLower(spicyLevel) {
	case "hot", "high", "extra_spicy", "spicy":
		spiceText = "Made with a bold, spicy and savoury blend of spices — "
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
		Tagline:       "প্রতি কামড়ে খাঁটি স্বাদ",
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
	return s.HandleMerchantCopilotWithRole(ctx, userID, userRoleFromContext(ctx), req)
}

func (s *AIService) HandleMerchantCopilotWithRole(ctx context.Context, userID uuid.UUID, userRole string, req MerchantCopilotRequest) (*MerchantCopilotResponse, error) {
	start := time.Now()
	if !s.Tracker().IsFeatureEnabled("merchant_copilot") {
		return nil, merchantAIGovernanceError("Merchant AI Copilot is currently paused by admin governance")
	}
	msg := strings.TrimSpace(req.Message)
	if msg == "" {
		msg = strings.TrimSpace(req.Question)
	}
	if msg == "" {
		return nil, merchantAIValidationError("message is required")
	}

	en := isEnglishLang(req.Language)
	lang := "bn"
	if en {
		lang = "en"
	}

	auditRole := strings.TrimSpace(userRole)
	if auditRole == "" {
		auditRole = "merchant"
	}

	metrics := s.loadMerchantMetrics(ctx, userID, userRole, req.MerchantID, lang)

	topItemsStr := "কোনো data নেই"
	if en {
		topItemsStr = "No sales data yet"
	}
	if len(metrics.TopItems) > 0 {
		topItemsStr = strings.Join(metrics.TopItems, ", ")
	}

	suggestions := []string{
		"sales বাড়াতে কী offer দেব?",
		"কোন আইটেমগুলো সবচেয়ে জনপ্রিয়?",
		"মেনু অপমাইজেশন পরামর্শ দাও",
		"গ্রাহকদের রিভিউ কীভাবে ভালো করব?",
	}
	if en {
		suggestions = []string{
			"What promotions should I run to boost sales?",
			"Which menu items are my top sellers?",
			"Give me menu optimization tips",
			"How can I improve customer ratings and reviews?",
		}
	}

	resp := &MerchantCopilotResponse{
		Metrics:     metrics,
		Suggestions: suggestions,
		ModelUsed:   "mock",
	}

	fallbackStatus := "fallback"
	if s.provider != nil && s.provider.IsAvailable() && s.provider.ModelName() != "mock" {
		var sysPrompt string
		if en {
			sysPrompt = fmt.Sprintf(`You are KAZI Merchant AI Copilot — a sharp, executive restaurant growth advisor for Bangladesh food delivery.
Respond in concise, actionable executive English (structured with bullet points, max 200 words).

Live Restaurant Business Snapshot:
- Restaurant Name: %s
- Rating: %.1f/5 (%d reviews)
- Today's Orders: %d
- Last 7 Days Orders: %d
- Last 7 Days Revenue: %.0f
- Avg Order Value: %.0f
- Top Selling Items: %s

Use these real numbers when answering. Give concrete promotional, pricing, or operational advice tailored for Bangladesh food delivery (Dhaka peak hours: lunch 12-3pm, evening 5-7pm, dinner 8-11pm).`,
				metrics.BusinessName, metrics.RatingAvg, metrics.RatingCount,
				metrics.OrdersToday, metrics.Orders7Days, metrics.Revenue7DaysBDT,
				metrics.AvgOrderValBDT, topItemsStr)
		} else {
			sysPrompt = fmt.Sprintf(`You are KAZI Merchant AI Copilot — a sharp, friendly Bangladeshi restaurant growth advisor.
Respond in natural Bengali (keep answers concise, structured with bullet points, actionable, max 200 words).

Live Restaurant Business Snapshot:
- Restaurant Name: %s
- Rating: %.1f/5 (%d reviews)
- Today's Orders: %d
- Last 7 Days Orders: %d
- Last 7 Days Revenue: %.0f
- Avg Order Value: %.0f
- Top Selling Items: %s

Use these real numbers when answering. Give concrete promotional, pricing, or operational advice tailored for Bangladesh food delivery (Dhaka peak hours: lunch 12-3pm, evening 5-7pm, dinner 8-11pm).`,
				metrics.BusinessName, metrics.RatingAvg, metrics.RatingCount,
				metrics.OrdersToday, metrics.Orders7Days, metrics.Revenue7DaysBDT,
				metrics.AvgOrderValBDT, topItemsStr)
		}

		aiResp, err := s.provider.Chat(ctx, aicore.ChatRequest{
			SystemPrompt: sysPrompt,
			Messages:     []aicore.Message{{Role: "user", Content: msg}},
			MaxTokens:    512,
			Temperature:  0.6,
		})
		if err == nil && aiResp != nil && strings.TrimSpace(aiResp.Content) != "" {
			resp.Reply = strings.TrimSpace(aiResp.Content)
			resp.ModelUsed = aiResp.Model
			resp.Insights = deriveQuickInsights(metrics, lang)
			s.RecordAuditLog(ctx, AIAuditEntry{
				UserID:    userID,
				UserRole:  auditRole,
				Feature:   "merchant_copilot",
				Model:     aiResp.Model,
				Prompt:    msg,
				Response:  resp.Reply,
				TokensIn:  aiResp.TokensUsed.PromptTokens,
				TokensOut: aiResp.TokensUsed.CompletionTokens,
				LatencyMs: time.Since(start).Milliseconds(),
				Status:    "success",
				Note:      metrics.BusinessName,
			})
			return resp, nil
		}
		if err != nil {
			fallbackStatus = "error"
		}
	}

	// Rich deterministic fallback powered by real DB metrics
	resp.Reply = buildFallbackCopilotReply(msg, metrics, lang)
	resp.Insights = deriveQuickInsights(metrics, lang)
	if s.provider != nil {
		resp.ModelUsed = s.provider.ModelName()
	}
	s.RecordAuditLog(ctx, AIAuditEntry{
		UserID:    userID,
		UserRole:  auditRole,
		Feature:   "merchant_copilot",
		Model:     resp.ModelUsed,
		Prompt:    msg,
		Response:  resp.Reply,
		LatencyMs: time.Since(start).Milliseconds(),
		Status:    fallbackStatus,
		Note:      metrics.BusinessName,
	})
	return resp, nil
}

func (s *AIService) loadMerchantMetrics(ctx context.Context, userID uuid.UUID, userRole string, merchantIDStr string, lang string) MerchantBusinessMetrics {
	en := isEnglishLang(lang)
	defaultName := "your restaurant"
	if en {
		defaultName = "Your Restaurant"
	}
	m := MerchantBusinessMetrics{
		BusinessName: defaultName,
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

	roleLower := strings.ToLower(strings.TrimSpace(userRole))
	isAdmin := roleLower == "admin" || roleLower == "super_admin"

	var mid uuid.UUID
	if parsed, err := uuid.Parse(strings.TrimSpace(merchantIDStr)); err == nil && parsed != uuid.Nil {
		if isAdmin {
			_ = s.db.WithContext(ctx).Table("merchants").
				Select("id, business_name, COALESCE(rating_avg, 0) as rating_avg, COALESCE(rating_count, 0) as rating_count").
				Where("id = ?", parsed).First(&merchantRow).Error
			mid = merchantRow.ID
		} else if userID != uuid.Nil {
			// Prevent cross-merchant IDOR: non-admin callers may only access a requested merchant_id
			// if they own it (merchants.user_id = userID) or are active staff in merchant_staff.
			_ = s.db.WithContext(ctx).Raw(`
				SELECT m.id, m.business_name, COALESCE(m.rating_avg, 0) AS rating_avg, COALESCE(m.rating_count, 0) AS rating_count
				FROM merchants m
				WHERE m.id = ?
				  AND (
				      m.user_id = ?
				      OR EXISTS (
				          SELECT 1 FROM merchant_staff ms
				          WHERE ms.merchant_id = m.id AND ms.user_id = ? AND ms.is_active = true
				      )
				  )
				LIMIT 1`, parsed, userID, userID).Scan(&merchantRow)
			mid = merchantRow.ID
		}
	}

	// Fallback to caller's own merchant (also used if requested merchant_id was unauthorized/ignored)
	if mid == uuid.Nil && userID != uuid.Nil {
		_ = s.db.WithContext(ctx).Table("merchants").
			Select("id, business_name, COALESCE(rating_avg, 0) as rating_avg, COALESCE(rating_count, 0) as rating_count").
			Where("user_id = ?", userID).First(&merchantRow).Error
		if merchantRow.ID == uuid.Nil {
			_ = s.db.WithContext(ctx).Raw(`
				SELECT m.id, m.business_name, COALESCE(m.rating_avg, 0) AS rating_avg, COALESCE(m.rating_count, 0) AS rating_count
				FROM merchants m
				JOIN merchant_staff ms ON ms.merchant_id = m.id
				WHERE ms.user_id = ? AND ms.is_active = true
				ORDER BY ms.created_at ASC
				LIMIT 1`, userID).Scan(&merchantRow)
		}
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
			if en {
				m.TopItems = append(m.TopItems, fmt.Sprintf("%s (%d sold)", r.Name, r.Qty))
			} else {
				m.TopItems = append(m.TopItems, fmt.Sprintf("%s (%d)", r.Name, r.Qty))
			}
		}
	}

	return m
}

func deriveQuickInsights(m MerchantBusinessMetrics, lang string) []string {
	insights := []string{}
	if isEnglishLang(lang) {
		if m.Orders7Days > 0 {
			insights = append(insights, fmt.Sprintf("%d orders in the last 7 days generated %.0f in revenue.", m.Orders7Days, m.Revenue7DaysBDT))
		}
		if m.AvgOrderValBDT > 0 && m.AvgOrderValBDT < 400 {
			insights = append(insights, "Introduce combo meals and beverage/dessert add-ons to lift your average order value.")
		}
		if m.RatingAvg >= 4.5 {
			insights = append(insights, fmt.Sprintf("Strong %.1f/5 rating! Maintaining this quality drives up to 25%% higher organic order conversion.", m.RatingAvg))
		} else if m.RatingAvg > 0 && m.RatingAvg < 4.2 {
			insights = append(insights, "Tightening packaging quality and kitchen prep time can help lift your rating above 4.5/5.")
		}
		if len(insights) == 0 {
			insights = append(insights, "Running flash deals during Dhaka peak hours (12-3pm & 8-10pm) can boost order volume by up to 30%.")
		}
		return insights
	}

	if m.Orders7Days > 0 {
		insights = append(insights, fmt.Sprintf("Last ৭ দিনে Total %d order থেকে %.0f sales হয়েছে।", m.Orders7Days, m.Revenue7DaysBDT))
	}
	if m.AvgOrderValBDT > 0 && m.AvgOrderValBDT < 400 {
		insights = append(insights, "Average order value বাড়াতে কম্বো মিল ও অ্যাড-অন (পানীয়/ডেজার্ট) যোগ please।")
	}
	if m.RatingAvg >= 4.5 {
		insights = append(insights, fmt.Sprintf("চমৎকার %.1f/5 Rating! এই Value ধরে রাখলে অর্গানিক order ২৫%% পর্যন্ত বাড়ে।", m.RatingAvg))
	} else if m.RatingAvg > 0 && m.RatingAvg < 4.2 {
		insights = append(insights, "প্যাকেজিং and তৈরির সময় কমালে Rating দ্রুত ৪.৫/৫-এ উন্নীত হবে।")
	}
	if len(insights) == 0 {
		insights = append(insights, "পিক আওয়ারে (দুপুর ১২-৩টা ও রাত ৮-১০টা) ফ্ল্যাশ offer দিলে order 30% পর্যন্ত বাড়ে।")
	}
	return insights
}

func buildFallbackCopilotReply(msg string, m MerchantBusinessMetrics, lang string) string {
	lower := strings.ToLower(msg)
	if isEnglishLang(lang) {
		if strings.Contains(lower, "offer") || strings.Contains(lower, "promo") || strings.Contains(lower, "boost") || strings.Contains(lower, "sales") || strings.Contains(lower, "discount") {
			return fmt.Sprintf("3 high-impact strategies to grow sales for **%s**:\n\n"+
				"• **Peak-Hour Combo Deals:** Offer 10-15%% off main + beverage combos during lunch (12:30-3:00pm) and dinner (8:00-10:30pm).\n"+
				"• **Minimum-Order Threshold Promo:** Free delivery or ৳60 off orders over ৳499 can raise your average order value (currently %.0f) by 20-30%%.\n"+
				"• **Menu Optimization & Sponsored Search:** High-res dish photos, crisp descriptions, and targeted Sponsored Search ads can lift conversion by up to 18%%.",
				m.BusinessName, m.AvgOrderValBDT)
		}
		if strings.Contains(lower, "top") || strings.Contains(lower, "popular") || strings.Contains(lower, "best") || strings.Contains(lower, "selling") {
			if len(m.TopItems) > 0 {
				return fmt.Sprintf("Top-selling items for **%s** over the last 7 days:\n• %s\n\nRecommendation: Pin these bestsellers to the top of your menu as Featured items and pair them with high-margin add-ons.",
					m.BusinessName, strings.Join(m.TopItems, "\n• "))
			}
			return fmt.Sprintf("**%s** does not have enough recent item sales data yet. Launch a featured dish promotion or Sponsored Search campaign to build momentum.", m.BusinessName)
		}
		return fmt.Sprintf("**%s — Live Executive Snapshot:**\n"+
			"• Today's Orders: **%d**\n"+
			"• Last 7 Days Orders: **%d** (Revenue: **%.0f**)\n"+
			"• Average Rating: **%.1f/5** (%d reviews)\n\n"+
			"**AI Recommendation:** Keep kitchen prep time under 15 minutes during peak hours and bundle top dishes with drinks to lift average ticket size. Ask a specific question for a tailored action plan!",
			m.BusinessName, m.OrdersToday, m.Orders7Days, m.Revenue7DaysBDT, m.RatingAvg, m.RatingCount)
	}

	if strings.Contains(lower, "offer") || strings.Contains(lower, "প্রমো") || strings.Contains(lower, "বিক্রি বাড়াতে") || strings.Contains(lower, "offer") {
		return fmt.Sprintf("**%s**-এর sales দ্রুত বাড়াতে ৩ কার্যকর প্রস্তাব:\n\n"+
			"• **পিক-আওয়ার কম্বো offer:** দুপুর ১২:30–৩:০০ and রাত ৮:০০–১০:30 এর মধ্যে মেইন ডিশ + পানীয় কম্বোতে ১০–১৫%% discount day।\n"+
			"• **মিনিমাম order ডিসকাউন্ট:** ৳৪৯৯+ অর্ডারে ফ্রি Delivery or ৳৬০ discount দিলে Average order value (বর্তমানে %.0f) ২০–30%% বাড়বে।\n"+
			"• **মেনু ছবি ও AI বিবরণ:** প্রতি ডিশে আকর্ষণীয় ছবি ও AI বিবরণ যুক্ত করলে order কনভার্সন ১৮%% পর্যন্ত বাড়ে।",
			m.BusinessName, m.AvgOrderValBDT)
	}
	if strings.Contains(lower, "জনপ্রিয়") || strings.Contains(lower, "বেশি বিক্রি") || strings.Contains(lower, "top") {
		if len(m.TopItems) > 0 {
			return fmt.Sprintf("Last ৭ দিনে **%s**-এর সবচেয়ে জনপ্রিয় খাবারগুলো হলো:\n• %s\n\nপরামর্শ: এই top ডিশগুলোকে মেনুর শীর্ষে (Featured) রাখুন and সাথে কমপ্লিমেন্টারি অ্যাড-অন সাজেস্ট please।",
				m.BusinessName, strings.Join(m.TopItems, "\n• "))
		}
		return fmt.Sprintf("**%s**-এ এখনো পর্যাপ্ত order data জমা হয়নি। জনপ্রিয় আইটেমগুলো হাইলাইট করতে প্রমোশন সেকশন থেকে প্রথম ক্যাম্পেইন চালু please।", m.BusinessName)
	}
	return fmt.Sprintf("**%s — লাইভ বিজনেস সারাংশ:**\n"+
		"• Today's orders: **%d**\n"+
		"• Last ৭ day total orders: **%d** (sales: **%.0f**)\n"+
		"• average Rating: **%.1f/5** (%d রিভিউ)\n\n"+
		"**AI পরামর্শ:** পিক আওয়ারে কিচেন প্রিপারেশন টাইম ১৫ মিনিটের নিচে রাখুন and কম্বো ডিল চালু please। আরও নির্দিষ্ট something জানতে প্রশ্ন please!",
		m.BusinessName, m.OrdersToday, m.Orders7Days, m.Revenue7DaysBDT, m.RatingAvg, m.RatingCount)
}

// ── Smart Review Auto-Reply ──────────────────────────────────────────

type ReviewReplyRequest struct {
	Rating         int    `json:"rating"`
	ReviewText     string `json:"review_text"`
	CustomerName   string `json:"customer_name"`
	RestaurantName string `json:"restaurant_name"`
	Tone           string `json:"tone"` // warm, professional, apologetic
	Language       string `json:"language"`
}

type ReviewReplyResponse struct {
	Reply     string `json:"reply"`
	Sentiment string `json:"sentiment"` // positive, neutral, negative
	ModelUsed string `json:"model_used"`
	Cached    bool   `json:"cached"`
}

func (s *AIService) GenerateReviewReply(ctx context.Context, req ReviewReplyRequest) (*ReviewReplyResponse, error) {
	start := time.Now()
	if !s.Tracker().IsFeatureEnabled("review_reply") {
		return nil, merchantAIGovernanceError("AI review auto-reply is currently paused by admin governance")
	}

	reviewText := strings.TrimSpace(req.ReviewText)
	if reviewText == "" {
		return nil, merchantAIValidationError("review_text is required")
	}
	req.ReviewText = reviewText

	if req.Rating < 1 || req.Rating > 5 {
		req.Rating = 5
	}

	en := isEnglishLang(req.Language)
	lang := "bn"
	if en {
		lang = "en"
	}

	sentiment := "positive"
	if req.Rating <= 2 {
		sentiment = "negative"
	} else if req.Rating == 3 {
		sentiment = "neutral"
	}

	userPrompt := fmt.Sprintf("Customer: %s\nRating: %d/5\nReview: %s",
		req.CustomerName, req.Rating, req.ReviewText)

	cacheKey := fmt.Sprintf("%d|%s|%s|%s|%s", req.Rating, req.ReviewText, req.Tone, req.CustomerName, lang)
	if s.cache != nil {
		if cached, hit := s.cache.Get(ctx, "merchant_review_reply", cacheKey); hit && cached != nil {
			var resp ReviewReplyResponse
			if err := json.Unmarshal([]byte(cached.Content), &resp); err == nil && resp.Reply != "" {
				resp.Cached = true
				s.RecordAuditLog(ctx, AIAuditEntry{
					UserRole:  "merchant",
					Feature:   "review_reply",
					Model:     resp.ModelUsed,
					Prompt:    userPrompt,
					Response:  resp.Reply,
					LatencyMs: time.Since(start).Milliseconds(),
					Cached:    true,
					Status:    "success",
					Note:      fmt.Sprintf("rating=%d sentiment=%s lang=%s", req.Rating, resp.Sentiment, lang),
				})
				return &resp, nil
			}
		}
	}

	result := &ReviewReplyResponse{
		Reply:     buildFallbackReviewReply(req),
		Sentiment: sentiment,
		ModelUsed: "mock",
	}
	if s.provider != nil {
		result.ModelUsed = s.provider.ModelName()
	}

	promptTok, outTok := 0, 0
	status := "fallback"
	if s.provider != nil && s.provider.IsAvailable() && s.provider.ModelName() != "mock" {
		tone := req.Tone
		if tone == "" {
			if sentiment == "negative" {
				tone = "apologetic and solution-oriented"
			} else {
				tone = "warm and grateful"
			}
		}

		langInstruction := "natural Bengali"
		if en {
			langInstruction = "clear, warm English"
		}

		sysPrompt := fmt.Sprintf(`You are a polite, customer-first Bangladeshi restaurant owner replying to a customer review on KAZI SuperApp.
Write a short, genuine reply in %s (2-3 sentences max, no markdown, no quotes around the reply).
Tone: %s.
If rating <= 2: sincerely apologize for the inconvenience, take ownership, and promise immediate improvement on their next order.
If rating == 3: thank them for honest feedback and mention working to make the next experience 5-star.
If rating >= 4: warmly thank them by name (if provided) and invite them back soon.`, langInstruction, tone)

		aiResp, err := s.provider.Chat(ctx, aicore.ChatRequest{
			SystemPrompt: sysPrompt,
			Messages:     []aicore.Message{{Role: "user", Content: userPrompt}},
			MaxTokens:    180,
			Temperature:  0.65,
		})
		if err == nil && aiResp != nil && strings.TrimSpace(aiResp.Content) != "" {
			result.Reply = strings.Trim(strings.TrimSpace(aiResp.Content), `"`)
			result.ModelUsed = aiResp.Model
			promptTok = aiResp.TokensUsed.PromptTokens
			outTok = aiResp.TokensUsed.CompletionTokens
			status = "success"
		} else if err != nil {
			status = "error"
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

	s.RecordAuditLog(ctx, AIAuditEntry{
		UserRole:  "merchant",
		Feature:   "review_reply",
		Model:     result.ModelUsed,
		Prompt:    userPrompt,
		Response:  result.Reply,
		TokensIn:  promptTok,
		TokensOut: outTok,
		LatencyMs: time.Since(start).Milliseconds(),
		Cached:    result.Cached,
		Status:    status,
		Note:      fmt.Sprintf("rating=%d sentiment=%s lang=%s", req.Rating, result.Sentiment, lang),
	})

	return result, nil
}

func buildFallbackReviewReply(req ReviewReplyRequest) string {
	name := strings.TrimSpace(req.CustomerName)
	if isEnglishLang(req.Language) {
		greeting := "Dear valued customer,"
		if name != "" {
			greeting = fmt.Sprintf("Dear %s,", name)
		}
		if req.Rating <= 2 {
			return fmt.Sprintf("%s we sincerely apologize for the disappointing experience with your order. We have shared your feedback directly with our kitchen team to prevent this from happening again, and we promise to deliver a much better experience next time.", greeting)
		}
		if req.Rating == 3 {
			return fmt.Sprintf("%s thank you for your honest feedback! We are continuously working to improve our food quality and delivery speed, and we look forward to earning a 5-star review on your next order.", greeting)
		}
		return fmt.Sprintf("%s thank you so much for your kind review and support! We are delighted you enjoyed your meal and look forward to serving you again soon.", greeting)
	}

	greeting := "প্রিয় গ্রাহক,"
	if name != "" {
		greeting = fmt.Sprintf("প্রিয় %s,", name)
	}

	if req.Rating <= 2 {
		return fmt.Sprintf("%s your অনাকাঙ্ক্ষিত অভিজ্ঞতার for আমরা আন্তরিকভাবে Sorry। your মূল্যবান মতামত আমরা অত্যন্ত গুরুত্বের সাথে নিয়েছি and আমাদের কিচেন টিমকে বিষয় জানিয়েছি। পরবর্তী অর্ডারে আপনাকে আরও ভালো সেবা দেওয়ার প্রতিশ্রুতি দিচ্ছি।", greeting)
	}
	if req.Rating == 3 {
		return fmt.Sprintf("%s your সৎ মতামতের for ধন্যবাদ! খাবারের Value ও সেবা আরও উন্নত করতে আমরা প্রতিনিয়ত কাজ করছি। আশা করি পরের অর্ডারে আপনাকে ৫-স্টার অভিজ্ঞতা দিতে পারব।", greeting)
	}
	return fmt.Sprintf("%s your সুন্দর রিভিউ ও ভালোবাসার for অসংখ্য ধন্যবাদ! আমাদের food your pick হয়েছে জেনে খুব ভালো লাগল। আবার order করার আমন্ত্রণ রইল!", greeting)
}

func stripJSONFences(raw string) string {
	s := strings.TrimSpace(raw)
	s = strings.TrimPrefix(s, "```json")
	s = strings.TrimPrefix(s, "```")
	s = strings.TrimSuffix(s, "```")
	return strings.TrimSpace(s)
}
