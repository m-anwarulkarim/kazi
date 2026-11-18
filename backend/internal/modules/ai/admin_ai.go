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

// ── 1. AI Governance Dashboard & Config ──────────────────────────────

func (s *AIService) GetGovernanceDashboard(ctx context.Context) aicore.GovernanceSnapshot {
	return s.Tracker().Snapshot(s.provider)
}

func (s *AIService) UpdateGovernanceConfig(ctx context.Context, cfg aicore.GovernanceConfig) aicore.GovernanceConfig {
	var updatedBy uuid.UUID
	if ctx != nil {
		if val := ctx.Value(middleware.UserIDKey); val != nil {
			if uid, ok := val.(uuid.UUID); ok {
				updatedBy = uid
			}
		}
	}
	if policy, err := s.SaveGovernancePolicy(ctx, cfg, updatedBy); err == nil && policy != nil {
		return aicore.GovernanceConfig{
			DailyBudget:        policy.DailyBudget,
			ContentFilterMode:  policy.ContentFilterMode,
			HumanOverrideAlert: policy.HumanOverrideAlert,
			FeatureFlags:       policy.FeatureFlags,
		}
	}
	return s.Tracker().GetConfig()
}

// ── 2. Admin NL BI Queries (Safe Parameterized Analytics) ────────────

type AdminNLBIRequest struct {
	Question string `json:"question"`
	Days     int    `json:"days,omitempty"` // default 7
}

type BIKPICard struct {
	Label string `json:"label"`
	Value string `json:"value"`
	Hint  string `json:"hint,omitempty"`
}

type AdminNLBIResponse struct {
	Question   string        `json:"question"`
	Intent     string        `json:"intent"`
	Answer     string        `json:"answer"`
	SQLPreview string        `json:"sql_preview"`
	KPIs       []BIKPICard   `json:"kpis"`
	Columns    []string      `json:"columns"`
	Rows       [][]string    `json:"rows"`
	FollowUps  []string      `json:"follow_ups"`
	ModelUsed  string        `json:"model_used"`
	LatencyMs  int64         `json:"latency_ms"`
}

type platformBISnapshot struct {
	WindowDays         int
	OrdersToday        int64
	OrdersWindow       int64
	CompletedWindow    int64
	CancelledWindow    int64
	CancelRatePct      float64
	RevenueWindowBDT   float64
	RevenueTodayBDT    float64
	AvgOrderValBDT     float64
	TotalUsers         int64
	NewUsersWindow     int64
	TotalMerchants     int64
	ActiveMerchants    int64
	TotalDrivers       int64
	OnlineDrivers      int64
	OpenSupportTickets int64
	AvgReviewRating    float64
	TotalReviews       int64
	TopMerchants       []biMerchantRow
	StatusBreakdown    []biStatusRow
}

type biMerchantRow struct {
	Name       string  `gorm:"column:name"`
	Orders     int64   `gorm:"column:orders"`
	RevenueRaw int64   `gorm:"column:revenue"`
	Rating     float64 `gorm:"column:rating"`
}

type biStatusRow struct {
	Status string `gorm:"column:status"`
	Count  int64  `gorm:"column:cnt"`
}

func (s *AIService) HandleAdminNLBI(ctx context.Context, req AdminNLBIRequest) (*AdminNLBIResponse, error) {
	start := time.Now()
	q := strings.TrimSpace(req.Question)
	if q == "" {
		return nil, fmt.Errorf("question is required")
	}

	if !s.Tracker().IsFeatureEnabled("admin_nl_bi") {
		return nil, fmt.Errorf("Admin NL BI feature is currently paused by governance policy")
	}

	// Security guardrail: block SQL injection / destructive attempts immediately
	if safe, reason := s.Tracker().CheckContentSafety(q); !safe {
		s.RecordAuditLog(ctx, AIAuditEntry{
			UserRole:   "admin",
			Feature:    "admin_nl_bi",
			Model:      "guardrail",
			Prompt:     q,
			LatencyMs:  time.Since(start).Milliseconds(),
			Flagged:    true,
			FlagReason: reason,
			Status:     "blocked",
			Note:       reason,
		})
		return nil, fmt.Errorf("%s", reason)
	}

	days := req.Days
	if days <= 0 || days > 90 {
		days = 7
		if strings.Contains(q, "৩০") || strings.Contains(strings.ToLower(q), "30") || strings.Contains(q, "মাস") {
			days = 30
		} else if strings.Contains(q, "আজ") || strings.Contains(strings.ToLower(q), "today") {
			days = 1
		}
	}

	snap := s.collectPlatformBISnapshot(ctx, days)
	intent, sqlPreview, cols, rows, kpis := buildBIPresentation(q, snap)

	answer := buildFallbackBIAnswer(intent, snap)
	modelUsed := "sql-engine"
	promptTok := 0
	outputTok := 0
	status := "fallback"

	if s.provider != nil && s.provider.IsAvailable() && s.provider.ModelName() != "mock" {
		sysPrompt := fmt.Sprintf(`You are KAZI SuperApp Chief Data Analyst assisting the Super Admin in Bangladesh.
Answer the admin's BI question in concise, executive Bengali (3-4 sentences max) strictly grounded ONLY in the verified live PostgreSQL database metrics below. Never invent numbers.

Verified Live Platform Metrics (Last %d days):
- Today's Orders: %d (Revenue: ৳%.0f)
- %d-Day Total Orders: %d | Completed: %d | Cancelled: %d (Cancel Rate: %.1f%%)
- %d-Day Revenue: ৳%.0f | Avg Order Value: ৳%.0f
- Users: %d total (+%d new)
- Merchants: %d total (%d active)
- Drivers: %d total (%d online right now)
- Open Support Tickets: %d | Avg Rating: %.2f★ (%d reviews)
- Top Merchants: %s

Provide a clear answer + 1 concrete operational recommendation.`,
			snap.WindowDays, snap.OrdersToday, snap.RevenueTodayBDT,
			snap.WindowDays, snap.OrdersWindow, snap.CompletedWindow, snap.CancelledWindow, snap.CancelRatePct,
			snap.WindowDays, snap.RevenueWindowBDT, snap.AvgOrderValBDT,
			snap.TotalUsers, snap.NewUsersWindow,
			snap.TotalMerchants, snap.ActiveMerchants,
			snap.TotalDrivers, snap.OnlineDrivers,
			snap.OpenSupportTickets, snap.AvgReviewRating, snap.TotalReviews,
			formatTopMerchantsSummary(snap.TopMerchants))

		aiResp, err := s.provider.Chat(ctx, aicore.ChatRequest{
			SystemPrompt: sysPrompt,
			Messages:     []aicore.Message{{Role: "user", Content: q}},
			MaxTokens:    320,
			Temperature:  0.3,
		})
		if err == nil && aiResp != nil && strings.TrimSpace(aiResp.Content) != "" {
			answer = strings.TrimSpace(aiResp.Content)
			modelUsed = aiResp.Model
			promptTok = aiResp.TokensUsed.PromptTokens
			outputTok = aiResp.TokensUsed.CompletionTokens
			status = "success"
		} else if err != nil {
			status = "error"
		}
	}

	latency := time.Since(start).Milliseconds()
	s.RecordAuditLog(ctx, AIAuditEntry{
		UserRole:  "admin",
		Feature:   "admin_nl_bi",
		Model:     modelUsed,
		Prompt:    q,
		Response:  answer,
		TokensIn:  promptTok,
		TokensOut: outputTok,
		LatencyMs: latency,
		Status:    status,
		Note:      fmt.Sprintf("intent=%s, window=%dd", intent, days),
	})

	return &AdminNLBIResponse{
		Question:   q,
		Intent:     intent,
		Answer:     answer,
		SQLPreview: sqlPreview,
		KPIs:       kpis,
		Columns:    cols,
		Rows:       rows,
		FollowUps: []string{
			"গত ৭ দিনে কয়টি অর্ডার ক্যানসেল হয়েছে?",
			"টপ ৫ মার্চেন্টের বিক্রি ও রেটিং দেখাও",
			"রাইডার ফ্লিট ও অনলাইন স্ট্যাটাস কেমন?",
			"গত ৩০ দিনের মোট রেভিনিউ ও গ্রোথ রিপোর্ট",
		},
		ModelUsed: modelUsed,
		LatencyMs: latency,
	}, nil
}

func (s *AIService) collectPlatformBISnapshot(ctx context.Context, days int) platformBISnapshot {
	snap := platformBISnapshot{WindowDays: days}
	if s.db == nil {
		return snap
	}

	windowStart := time.Now().UTC().AddDate(0, 0, -days)
	todayStart := time.Now().UTC().Truncate(24 * time.Hour)

	var winAgg struct {
		Total     int64 `gorm:"column:total"`
		Completed int64 `gorm:"column:completed"`
		Cancelled int64 `gorm:"column:cancelled"`
		Rev       int64 `gorm:"column:rev"`
	}
	_ = s.db.WithContext(ctx).Table("orders").
		Select(`COUNT(*) as total,
			COUNT(*) FILTER (WHERE status IN ('delivered','completed')) as completed,
			COUNT(*) FILTER (WHERE status = 'cancelled') as cancelled,
			COALESCE(SUM(CASE WHEN status != 'cancelled' THEN total_amount ELSE 0 END), 0) as rev`).
		Where("created_at >= ?", windowStart).
		Scan(&winAgg).Error

	snap.OrdersWindow = winAgg.Total
	snap.CompletedWindow = winAgg.Completed
	snap.CancelledWindow = winAgg.Cancelled
	if winAgg.Total > 0 {
		snap.CancelRatePct = float64(winAgg.Cancelled) / float64(winAgg.Total) * 100.0
	}
	snap.RevenueWindowBDT = float64(winAgg.Rev) / 100.0
	if winAgg.Total-winAgg.Cancelled > 0 {
		snap.AvgOrderValBDT = snap.RevenueWindowBDT / float64(winAgg.Total-winAgg.Cancelled)
	}

	var todayAgg struct {
		Total int64 `gorm:"column:total"`
		Rev   int64 `gorm:"column:rev"`
	}
	_ = s.db.WithContext(ctx).Table("orders").
		Select("COUNT(*) as total, COALESCE(SUM(CASE WHEN status != 'cancelled' THEN total_amount ELSE 0 END), 0) as rev").
		Where("created_at >= ?", todayStart).
		Scan(&todayAgg).Error
	snap.OrdersToday = todayAgg.Total
	snap.RevenueTodayBDT = float64(todayAgg.Rev) / 100.0

	_ = s.db.WithContext(ctx).Table("users").Count(&snap.TotalUsers).Error
	_ = s.db.WithContext(ctx).Table("users").Where("created_at >= ?", windowStart).Count(&snap.NewUsersWindow).Error

	_ = s.db.WithContext(ctx).Table("merchants").Where("deleted_at IS NULL").Count(&snap.TotalMerchants).Error
	_ = s.db.WithContext(ctx).Table("merchants").Where("status IN ('active','approved') AND deleted_at IS NULL").Count(&snap.ActiveMerchants).Error

	_ = s.db.WithContext(ctx).Table("drivers").Count(&snap.TotalDrivers).Error
	_ = s.db.WithContext(ctx).Table("drivers").Where("status = 'online'").Count(&snap.OnlineDrivers).Error

	_ = s.db.WithContext(ctx).Table("support_tickets").Where("status IN ('open','in_progress')").Count(&snap.OpenSupportTickets).Error

	var revAgg struct {
		Avg float64 `gorm:"column:avg_rating"`
		Cnt int64   `gorm:"column:cnt"`
	}
	_ = s.db.WithContext(ctx).Table("reviews").
		Select("COALESCE(AVG(rating), 0) as avg_rating, COUNT(*) as cnt").
		Scan(&revAgg).Error
	snap.AvgReviewRating = revAgg.Avg
	snap.TotalReviews = revAgg.Cnt

	_ = s.db.WithContext(ctx).Table("orders o").
		Select("m.business_name as name, COUNT(o.id) as orders, COALESCE(SUM(o.total_amount), 0) as revenue, COALESCE(m.rating_avg, 0) as rating").
		Joins("JOIN merchants m ON m.id = o.merchant_id").
		Where("o.created_at >= ? AND o.status != 'cancelled'", windowStart).
		Group("m.id, m.business_name, m.rating_avg").
		Order("revenue DESC").
		Limit(5).
		Scan(&snap.TopMerchants).Error

	_ = s.db.WithContext(ctx).Table("orders").
		Select("status, COUNT(*) as cnt").
		Where("created_at >= ?", windowStart).
		Group("status").
		Order("cnt DESC").
		Scan(&snap.StatusBreakdown).Error

	return snap
}

func buildBIPresentation(q string, s platformBISnapshot) (intent, sqlPreview string, cols []string, rows [][]string, kpis []BIKPICard) {
	lower := strings.ToLower(q)

	switch {
	case strings.Contains(lower, "মার্চেন্ট") || strings.Contains(lower, "রেস্তোরাঁ") || strings.Contains(lower, "merchant") || strings.Contains(lower, "টপ"):
		intent = "top_merchants"
		sqlPreview = fmt.Sprintf("SELECT m.business_name, COUNT(o.id) AS orders, SUM(o.total_amount)/100.0 AS revenue_bdt, m.rating_avg\nFROM orders o JOIN merchants m ON m.id = o.merchant_id\nWHERE o.created_at >= NOW() - INTERVAL '%d days' AND o.status != 'cancelled'\nGROUP BY m.id ORDER BY revenue_bdt DESC LIMIT 5;", s.WindowDays)
		cols = []string{"মার্চেন্ট নাম", "অর্ডার সংখ্যা", "মোট বিক্রি (BDT)", "রেটিং"}
		for _, m := range s.TopMerchants {
			rows = append(rows, []string{m.Name, fmt.Sprintf("%d", m.Orders), fmt.Sprintf("৳%.0f", float64(m.RevenueRaw)/100.0), fmt.Sprintf("%.1f★", m.Rating)})
		}
		kpis = []BIKPICard{
			{Label: "মোট মার্চেন্ট", Value: fmt.Sprintf("%d", s.TotalMerchants), Hint: fmt.Sprintf("%d সক্রিয়", s.ActiveMerchants)},
			{Label: fmt.Sprintf("%d দিনের বিক্রি", s.WindowDays), Value: fmt.Sprintf("৳%.0f", s.RevenueWindowBDT)},
			{Label: "গড় অর্ডার ভ্যালু", Value: fmt.Sprintf("৳%.0f", s.AvgOrderValBDT)},
		}

	case strings.Contains(lower, "রাইডার") || strings.Contains(lower, "ড্রাইভার") || strings.Contains(lower, "rider") || strings.Contains(lower, "fleet"):
		intent = "rider_fleet"
		sqlPreview = "SELECT status, COUNT(*) AS driver_count FROM drivers GROUP BY status;"
		cols = []string{"মেট্রিক", "মান", "অবস্থা"}
		offline := s.TotalDrivers - s.OnlineDrivers
		if offline < 0 {
			offline = 0
		}
		rows = [][]string{
			{"অনলাইন রাইডার", fmt.Sprintf("%d", s.OnlineDrivers), "সক্রিয় ডিউটিতে"},
			{"অফলাইন রাইডার", fmt.Sprintf("%d", offline), "ডিউটির বাইরে"},
			{"মোট নিবন্ধিত রাইডার", fmt.Sprintf("%d", s.TotalDrivers), "প্ল্যাটফর্ম ফ্লিট"},
		}
		kpis = []BIKPICard{
			{Label: "অনলাইন রাইডার", Value: fmt.Sprintf("%d", s.OnlineDrivers), Hint: "এই মুহূর্তে সক্রিয়"},
			{Label: "মোট ফ্লিট", Value: fmt.Sprintf("%d", s.TotalDrivers)},
			{Label: "আজকের অর্ডার", Value: fmt.Sprintf("%d", s.OrdersToday)},
		}

	case strings.Contains(lower, "ক্যানসেল") || strings.Contains(lower, "cancel") || strings.Contains(lower, "অর্ডার") || strings.Contains(lower, "order"):
		intent = "orders_cancellations"
		sqlPreview = fmt.Sprintf("SELECT status, COUNT(*) AS order_count\nFROM orders\nWHERE created_at >= NOW() - INTERVAL '%d days'\nGROUP BY status ORDER BY order_count DESC;", s.WindowDays)
		cols = []string{"অর্ডার স্ট্যাটাস", "অর্ডার সংখ্যা"}
		for _, st := range s.StatusBreakdown {
			rows = append(rows, []string{st.Status, fmt.Sprintf("%d", st.Count)})
		}
		if len(rows) == 0 {
			rows = [][]string{
				{"মোট অর্ডার", fmt.Sprintf("%d", s.OrdersWindow)},
				{"সম্পন্ন (Completed)", fmt.Sprintf("%d", s.CompletedWindow)},
				{"ক্যানসেল (Cancelled)", fmt.Sprintf("%d", s.CancelledWindow)},
			}
		}
		kpis = []BIKPICard{
			{Label: fmt.Sprintf("%d দিনের অর্ডার", s.WindowDays), Value: fmt.Sprintf("%d", s.OrdersWindow)},
			{Label: "ক্যানসেল অর্ডার", Value: fmt.Sprintf("%d", s.CancelledWindow), Hint: fmt.Sprintf("%.1f%% ক্যানসেল রেট", s.CancelRatePct)},
			{Label: "মোট রেভিনিউ", Value: fmt.Sprintf("৳%.0f", s.RevenueWindowBDT)},
		}

	default:
		intent = "executive_overview"
		sqlPreview = fmt.Sprintf("-- Read-Only Executive Snapshot (%d Days)\nSELECT COUNT(*) AS orders, SUM(total_amount)/100.0 AS revenue_bdt FROM orders WHERE created_at >= NOW() - INTERVAL '%d days';", s.WindowDays, s.WindowDays)
		cols = []string{"প্ল্যাটফর্ম মেট্রিক", "বর্তমান মান"}
		rows = [][]string{
			{fmt.Sprintf("গত %d দিনের মোট অর্ডার", s.WindowDays), fmt.Sprintf("%dটি (ক্যানসেল: %d)", s.OrdersWindow, s.CancelledWindow)},
			{fmt.Sprintf("গত %d দিনের মোট রেভিনিউ", s.WindowDays), fmt.Sprintf("৳%.0f", s.RevenueWindowBDT)},
			{"মোট ইউজার / নতুন ইউজার", fmt.Sprintf("%d (+%d নতুন)", s.TotalUsers, s.NewUsersWindow)},
			{"সক্রিয় মার্চেন্ট / রাইডার অনলাইন", fmt.Sprintf("%d মার্চেন্ট · %d রাইডার", s.ActiveMerchants, s.OnlineDrivers)},
			{"ওপেন সাপোর্ট টিকেট / গড় রেটিং", fmt.Sprintf("%d টিকেট · %.2f★", s.OpenSupportTickets, s.AvgReviewRating)},
		}
		kpis = []BIKPICard{
			{Label: fmt.Sprintf("%d দিনের রেভিনিউ", s.WindowDays), Value: fmt.Sprintf("৳%.0f", s.RevenueWindowBDT), Hint: fmt.Sprintf("আজ ৳%.0f", s.RevenueTodayBDT)},
			{Label: "মোট অর্ডার", Value: fmt.Sprintf("%d", s.OrdersWindow), Hint: fmt.Sprintf("%.1f%% ক্যানসেল", s.CancelRatePct)},
			{Label: "অনলাইন রাইডার", Value: fmt.Sprintf("%d / %d", s.OnlineDrivers, s.TotalDrivers)},
			{Label: "ওপেন টিকেট", Value: fmt.Sprintf("%d", s.OpenSupportTickets), Hint: fmt.Sprintf("%.1f★ গড় রেটিং", s.AvgReviewRating)},
		}
	}

	return intent, sqlPreview, cols, rows, kpis
}

func formatTopMerchantsSummary(list []biMerchantRow) string {
	if len(list) == 0 {
		return "None yet"
	}
	parts := make([]string, 0, len(list))
	for _, m := range list {
		parts = append(parts, fmt.Sprintf("%s (%d orders, ৳%.0f)", m.Name, m.Orders, float64(m.RevenueRaw)/100.0))
	}
	return strings.Join(parts, "; ")
}

func buildFallbackBIAnswer(intent string, s platformBISnapshot) string {
	switch intent {
	case "top_merchants":
		if len(s.TopMerchants) == 0 {
			return fmt.Sprintf("গত %d দিনে কোনো মার্চেন্ট অর্ডার রেকর্ড পাওয়া যায়নি। বর্তমানে প্ল্যাটফর্মে মোট %dটি মার্চেন্ট (%dটি সক্রিয়) রয়েছে।", s.WindowDays, s.TotalMerchants, s.ActiveMerchants)
		}
		top := s.TopMerchants[0]
		return fmt.Sprintf("গত %d দিনে শীর্ষ মার্চেন্ট হলো **%s** (%dটি অর্ডার, ৳%.0f বিক্রি)। মোট %dটি সক্রিয় মার্চেন্ট থেকে প্ল্যাটফর্মের মোট রেভিনিউ ৳%.0f। পরামর্শ: টপ মার্চেন্টদের সাথে ফিচার্ড ক্যাম্পেইন চালালে কনভার্সন আরও বাড়বে।",
			s.WindowDays, top.Name, top.Orders, float64(top.RevenueRaw)/100.0, s.ActiveMerchants, s.RevenueWindowBDT)
	case "rider_fleet":
		return fmt.Sprintf("বর্তমানে মোট %d জন নিবন্ধিত রাইডারের মধ্যে **%d জন অনলাইন** আছেন এবং আজ %dটি অর্ডার এসেছে। পিক আওয়ারে সার্জ ইনসেন্টিভ চালু রাখলে অফলাইন রাইডারদের দ্রুত অনলাইনে আনা সম্ভব।",
			s.TotalDrivers, s.OnlineDrivers, s.OrdersToday)
	case "orders_cancellations":
		return fmt.Sprintf("গত %d দিনে মোট **%dটি অর্ডার** এসেছে, যার মধ্যে **%dটি সম্পন্ন** এবং **%dটি ক্যানসেল** হয়েছে (ক্যানসেল রেট: **%.1f%%**)। মোট রেভিনিউ ৳%.0f। ক্যানসেল কমাতে কিচেন প্রস্তুতির সময় ও রাইডার অ্যাসাইনমেন্ট মনিটর করুন।",
			s.WindowDays, s.OrdersWindow, s.CompletedWindow, s.CancelledWindow, s.CancelRatePct, s.RevenueWindowBDT)
	default:
		return fmt.Sprintf("গত %d দিনের এক্সিকিউটিভ সারাংশ: মোট **%dটি অর্ডার** থেকে **৳%.0f রেভিনিউ** (গড় অর্ডার ৳%.0f, ক্যানসেল রেট %.1f%%)। প্ল্যাটফর্মে %d জন ইউজার, %dটি সক্রিয় মার্চেন্ট, %d জন অনলাইন রাইডার এবং %dটি ওপেন সাপোর্ট টিকেট রয়েছে।",
			s.WindowDays, s.OrdersWindow, s.RevenueWindowBDT, s.AvgOrderValBDT, s.CancelRatePct, s.TotalUsers, s.ActiveMerchants, s.OnlineDrivers, s.OpenSupportTickets)
	}
}

// ── 3. AI Marketing Content Generator (M15) ──────────────────────────

type MarketingGenRequest struct {
	Channel        string `json:"channel"`         // push_notification, promo_banner, sms, email, social_post
	CampaignGoal   string `json:"campaign_goal"`   // discount, festival, winback, new_launch, free_delivery
	TargetAudience string `json:"target_audience"` // all, inactive_users, vip_customers, new_users
	OfferDetails   string `json:"offer_details"`
	Tone           string `json:"tone"`     // exciting, urgent, friendly, premium
	Language       string `json:"language"` // bn, en
}

type MarketingCopyVariant struct {
	VariantLabel string `json:"variant_label"`
	Title        string `json:"title"`
	Body         string `json:"body"`
	CTA          string `json:"cta"`
	PromoCode    string `json:"promo_code"`
	BestSendTime string `json:"best_send_time"`
}

type MarketingGenResponse struct {
	Channel   string                 `json:"channel"`
	Variants  []MarketingCopyVariant `json:"variants"`
	ModelUsed string                 `json:"model_used"`
	Cached    bool                   `json:"cached"`
}

func (s *AIService) GenerateMarketingContent(ctx context.Context, req MarketingGenRequest) (*MarketingGenResponse, error) {
	start := time.Now()
	if !s.Tracker().IsFeatureEnabled("marketing_gen") {
		return nil, fmt.Errorf("Marketing Content Generator is paused by governance policy")
	}

	if req.Channel == "" {
		req.Channel = "push_notification"
	}
	if req.CampaignGoal == "" {
		req.CampaignGoal = "discount"
	}
	if req.TargetAudience == "" {
		req.TargetAudience = "all"
	}
	if req.Tone == "" {
		req.Tone = "exciting"
	}
	if req.Language == "" {
		req.Language = "bn"
	}
	offer := strings.TrimSpace(req.OfferDetails)
	if offer == "" {
		offer = "৩০% ছাড় + ফ্রি ডেলিভারি"
	}

	userPrompt := fmt.Sprintf("Channel: %s\nGoal: %s\nTarget Audience: %s\nTone: %s\nOffer Details: %s",
		req.Channel, req.CampaignGoal, req.TargetAudience, req.Tone, offer)

	cacheKey := fmt.Sprintf("%s|%s|%s|%s|%s|%s", req.Channel, req.CampaignGoal, req.TargetAudience, req.Tone, req.Language, offer)
	if s.cache != nil {
		if cached, hit := s.cache.Get(ctx, "admin_marketing_gen", cacheKey); hit && cached != nil {
			var out MarketingGenResponse
			if err := json.Unmarshal([]byte(cached.Content), &out); err == nil && len(out.Variants) > 0 {
				out.Cached = true
				s.RecordAuditLog(ctx, AIAuditEntry{
					UserRole:  "admin",
					Feature:   "marketing_gen",
					Model:     out.ModelUsed,
					Prompt:    userPrompt,
					Response:  out.Variants[0].Title,
					LatencyMs: time.Since(start).Milliseconds(),
					Cached:    true,
					Status:    "success",
					Note:      req.Channel,
				})
				return &out, nil
			}
		}
	}

	result := buildFallbackMarketingVariants(req, offer)
	promptTok := 0
	outputTok := 0
	status := "fallback"

	if s.provider != nil && s.provider.IsAvailable() && s.provider.ModelName() != "mock" {
		langDesc := "natural, high-converting Bangladeshi Bengali"
		if req.Language == "en" {
			langDesc = "punchy English for Bangladesh urban audience"
		}
		sysPrompt := fmt.Sprintf(`You are Head of Growth Marketing at KAZI SuperApp (Bangladesh food & parcel delivery app).
Generate 3 distinct marketing copy variants in %s.
Return ONLY raw valid JSON (no markdown fences) matching this exact schema:
{
  "variants": [
    {
      "variant_label": "Variant A (আকর্ষণীয়)",
      "title": "catchy headline max 50 chars",
      "body": "persuasive copy max 140 chars",
      "cta": "short action button text",
      "promo_code": "UPPERCASE_CODE",
      "best_send_time": "e.g. সন্ধ্যা ৭:০০ টা (BST)"
    }
  ]
}`, langDesc)

		aiResp, err := s.provider.Chat(ctx, aicore.ChatRequest{
			SystemPrompt: sysPrompt,
			Messages:     []aicore.Message{{Role: "user", Content: userPrompt}},
			MaxTokens:    600,
			Temperature:  0.8,
		})
		if err == nil && aiResp != nil && aiResp.Content != "" {
			raw := stripJSONFences(aiResp.Content)
			var parsed struct {
				Variants []MarketingCopyVariant `json:"variants"`
			}
			if jsonErr := json.Unmarshal([]byte(raw), &parsed); jsonErr == nil && len(parsed.Variants) > 0 {
				result.Variants = parsed.Variants
				result.ModelUsed = aiResp.Model
				promptTok = aiResp.TokensUsed.PromptTokens
				outputTok = aiResp.TokensUsed.CompletionTokens
				status = "success"
			}
		} else if err != nil {
			status = "error"
		}
	}

	if s.cache != nil {
		if encoded, err := json.Marshal(result); err == nil {
			s.cache.Set(ctx, "admin_marketing_gen", cacheKey, &aicore.ChatResponse{
				Content: string(encoded),
				Model:   result.ModelUsed,
			}, 2*time.Hour)
		}
	}

	respPreview := ""
	if len(result.Variants) > 0 {
		respPreview = result.Variants[0].Title + " — " + result.Variants[0].Body
	}
	s.RecordAuditLog(ctx, AIAuditEntry{
		UserRole:  "admin",
		Feature:   "marketing_gen",
		Model:     result.ModelUsed,
		Prompt:    userPrompt,
		Response:  respPreview,
		TokensIn:  promptTok,
		TokensOut: outputTok,
		LatencyMs: time.Since(start).Milliseconds(),
		Cached:    false,
		Status:    status,
		Note:      fmt.Sprintf("channel=%s, goal=%s", req.Channel, req.CampaignGoal),
	})

	return result, nil
}

func buildFallbackMarketingVariants(req MarketingGenRequest, offer string) *MarketingGenResponse {
	if req.Language == "en" {
		return &MarketingGenResponse{
			Channel:   req.Channel,
			ModelUsed: "mock",
			Variants: []MarketingCopyVariant{
				{
					VariantLabel: "Variant A — High Urgency",
					Title:        "Flash Deal: Grab Your Favorite Meal Now!",
					Body:         fmt.Sprintf("Craving something delicious? Enjoy %s on KAZI today. Limited slots available!", offer),
					CTA:          "Order Now",
					PromoCode:    "KAZIFLASH",
					BestSendTime: "7:15 PM BST (Dinner Peak)",
				},
				{
					VariantLabel: "Variant B — Friendly Warmth",
					Title:        "Dinner Sorted in 25 Minutes!",
					Body:         fmt.Sprintf("Skip the cooking tonight — get %s delivered hot straight to your doorstep.", offer),
					CTA:          "Explore Menu",
					PromoCode:    "KAZILOVE",
					BestSendTime: "12:15 PM BST (Lunch Peak)",
				},
				{
					VariantLabel: "Variant C — VIP Exclusive",
					Title:        "Exclusive Reward Unlocked for You",
					Body:         fmt.Sprintf("As a valued KAZI member, unlock %s on your next restaurant order.", offer),
					CTA:          "Claim Offer",
					PromoCode:    "KAZIVIP",
					BestSendTime: "5:00 PM BST (Evening Snack)",
				},
			},
		}
	}

	return &MarketingGenResponse{
		Channel:   req.Channel,
		ModelUsed: "mock",
		Variants: []MarketingCopyVariant{
			{
				VariantLabel: "ভ্যারিয়েন্ট A — ফ্ল্যাশ আর্জেন্সি",
				Title:        "⚡ ঝড়ো অফার! প্রিয় খাবারে দারুণ ছাড়!",
				Body:         fmt.Sprintf("ক্ষুধা লেগেছে? এখনই KAZI-তে অর্ডার করে উপভোগ করুন %s — অফারটি সীমিত সময়ের জন্য!", offer),
				CTA:          "এখনই অর্ডার করুন",
				PromoCode:    "KAZI30",
				BestSendTime: "সন্ধ্যা ৭:১৫ টা (ডিনার পিক)",
			},
			{
				VariantLabel: "ভ্যারিয়েন্ট B — আবেগী ও বন্ধুত্বপূর্ণ",
				Title:        "🍲 আজ রান্না থাক, গরম খাবার আসছে দরজায়!",
				Body:         fmt.Sprintf("পরিবার বা বন্ধুদের সাথে আড্ডা জমুক পছন্দের খাবারে। সাথে পাচ্ছেন %s!", offer),
				CTA:          "মেনু দেখুন",
				PromoCode:    "ADDA25",
				BestSendTime: "দুপুর ১২:১৫ টা (লাঞ্চ পিক)",
			},
			{
				VariantLabel: "ভ্যারিয়েন্ট C — প্রিমিয়াম / VIP অফার",
				Title:        "👑 আপনার জন্য স্পেশাল KAZI রিওয়ার্ড!",
				Body:         fmt.Sprintf("আমাদের প্রিয় গ্রাহক হিসেবে আপনার পরবর্তী অর্ডারে আনলক হয়েছে %s। এখনই ক্লেইম করুন।", offer),
				CTA:          "অফার নিন",
				PromoCode:    "KAZIVIP",
				BestSendTime: "বিকাল ৫:০০ টা (ইভিনিং স্ন্যাকস)",
			},
		},
	}
}
