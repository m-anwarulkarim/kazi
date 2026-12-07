package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	aicore "github.com/kazi/delivery-platform/internal/ai"
	"github.com/kazi/delivery-platform/internal/middleware"
	"gorm.io/gorm"
)

type skipAuditCtxKey struct{}

// WithSkipAudit marks a context so inner helper calls (e.g. Summarize/GenerateContent)
// do not emit duplicate audit rows when an outer handler records a specialized feature audit.
func WithSkipAudit(ctx context.Context) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, skipAuditCtxKey{}, true)
}

func shouldSkipAudit(ctx context.Context) bool {
	if ctx == nil {
		return false
	}
	v, ok := ctx.Value(skipAuditCtxKey{}).(bool)
	return ok && v
}

// TruncateRunes truncates s to at most max Unicode runes without corrupting multi-byte UTF-8 (e.g. Bengali).
func TruncateRunes(s string, max int) string {
	return aicore.TruncateRunes(s, max)
}

// AIAuditEntry captures the complete audit payload for an AI invocation.
type AIAuditEntry struct {
	UserID     uuid.UUID
	UserRole   string
	Feature    string
	Provider   string
	Model      string
	Prompt     string
	Response   string
	TokensIn   int
	TokensOut  int
	LatencyMs  int64
	Cached     bool
	Flagged    bool
	FlagReason string
	Status     string // success, error, blocked, rate_limited, fallback
	Note       string
}

// GovernancePolicy represents the persisted row in ai_governance_policies (id = 1).
type GovernancePolicy struct {
	DailyBudget        int             `json:"daily_budget"`
	ContentFilterMode  string          `json:"content_filter_mode"`
	HumanOverrideAlert bool            `json:"human_override_alert"`
	FeatureFlags       map[string]bool `json:"feature_flags"`
	UpdatedBy          *uuid.UUID      `json:"updated_by,omitempty"`
	UpdatedAt          time.Time       `json:"updated_at"`
}

type RecommendationItem struct {
	RestaurantID   uuid.UUID `json:"restaurant_id"`
	RestaurantName string    `json:"restaurant_name"`
	Slug           string    `json:"slug,omitempty"`
	LogoURL        string    `json:"logo_url,omitempty"`
	CoverImageURL  string    `json:"cover_image_url,omitempty"`
	RatingAvg      float64   `json:"rating_avg,omitempty"`
	DistanceKm     float64   `json:"distance_km"`
	PrepTimeAvg    int       `json:"prep_time_avg"`
	Score          float64   `json:"score"`
	Reason         string    `json:"reason"`
	ReasonEn       string    `json:"reason_en"`
	ReasonBn       string    `json:"reason_bn"`
}

type SearchSuggestion struct {
	Text     string `json:"text"`
	Category string `json:"category"`
}

type AIService struct {
	db          *gorm.DB
	provider    aicore.AIProvider
	cache       *aicore.AICache
	limiter     *aicore.AIRateLimiter
	tracker     *aicore.GovernanceTracker
	orderPlacer OrderPlacer
	orderQuoter OrderQuoter
}

func NewAIService(db *gorm.DB) *AIService {
	svc := &AIService{
		db:       db,
		provider: aicore.NewMockProvider(),
		cache:    nil,
		limiter:  nil,
		tracker:  aicore.NewGovernanceTracker(1500),
	}
	if db != nil {
		_, _ = svc.LoadGovernancePolicy(context.Background())
	}
	return svc
}

func NewAIServiceWithProvider(db *gorm.DB, provider aicore.AIProvider, cache *aicore.AICache, limiter *aicore.AIRateLimiter) *AIService {
	if provider == nil {
		provider = aicore.NewMockProvider()
	}
	svc := &AIService{
		db:       db,
		provider: provider,
		cache:    cache,
		limiter:  limiter,
		tracker:  aicore.NewGovernanceTracker(1500),
	}
	if db != nil {
		_, _ = svc.LoadGovernancePolicy(context.Background())
	}
	return svc
}

// Tracker returns the AI GovernanceTracker.
func (s *AIService) Tracker() *aicore.GovernanceTracker {
	if s.tracker == nil {
		s.tracker = aicore.NewGovernanceTracker(1500)
	}
	return s.tracker
}

// Provider returns the underlying aicore.AIProvider.
func (s *AIService) Provider() aicore.AIProvider {
	return s.provider
}

// Cache returns the underlying AICache.
func (s *AIService) Cache() *aicore.AICache {
	return s.cache
}

// Limiter returns the underlying AIRateLimiter.
func (s *AIService) Limiter() *aicore.AIRateLimiter {
	return s.limiter
}

// RecordAuditLog updates in-memory governance telemetry and persists an audit row into ai_audit_logs.
func (s *AIService) RecordAuditLog(ctx context.Context, entry AIAuditEntry) {
	if ctx == nil {
		ctx = context.Background()
	}

	if entry.UserID == uuid.Nil {
		if val := ctx.Value(middleware.UserIDKey); val != nil {
			if uid, ok := val.(uuid.UUID); ok {
				entry.UserID = uid
			}
		}
	}
	if strings.TrimSpace(entry.UserRole) == "" {
		if val := ctx.Value(middleware.UserRoleKey); val != nil {
			if role, ok := val.(string); ok && strings.TrimSpace(role) != "" {
				entry.UserRole = strings.TrimSpace(role)
			}
		}
	}
	if strings.TrimSpace(entry.UserRole) == "" {
		if entry.UserID == uuid.Nil {
			entry.UserRole = "guest"
		} else {
			entry.UserRole = "customer"
		}
	}
	if strings.TrimSpace(entry.Feature) == "" {
		entry.Feature = "unknown"
	}
	if strings.TrimSpace(entry.Provider) == "" {
		entry.Provider = aicore.ResolveProviderName(s.provider)
	}
	if strings.TrimSpace(entry.Model) == "" {
		if s.provider != nil {
			entry.Model = s.provider.ModelName()
		} else {
			entry.Model = "mock"
		}
	}
	if strings.TrimSpace(entry.Status) == "" {
		entry.Status = "success"
	}
	if entry.LatencyMs < 0 {
		entry.LatencyMs = 0
	}

	if !entry.Flagged && strings.TrimSpace(entry.Prompt) != "" {
		if safe, reason := s.Tracker().CheckContentSafety(entry.Prompt); !safe {
			entry.Flagged = true
			entry.FlagReason = reason
			entry.Status = "blocked"
		}
	}

	note := strings.TrimSpace(entry.Note)
	if note == "" && strings.TrimSpace(entry.FlagReason) != "" {
		note = entry.FlagReason
	} else if note == "" {
		note = TruncateRunes(strings.TrimSpace(entry.Prompt), 120)
	}

	s.Tracker().Record(aicore.AuditEvent{
		Feature:          entry.Feature,
		Model:            entry.Model,
		PromptTokens:     entry.TokensIn,
		CompletionTokens: entry.TokensOut,
		LatencyMs:        entry.LatencyMs,
		Cached:           entry.Cached,
		Status:           entry.Status,
		Note:             note,
	})
	middleware.RecordAIRequest(entry.Feature)

	if s.db == nil {
		return
	}

	var userPtr *uuid.UUID
	if entry.UserID != uuid.Nil {
		u := entry.UserID
		userPtr = &u
	}
	var flagReasonPtr *string
	if fr := strings.TrimSpace(entry.FlagReason); fr != "" {
		truncated := TruncateRunes(fr, 500)
		flagReasonPtr = &truncated
	}

	promptPreview := TruncateRunes(strings.TrimSpace(entry.Prompt), 300)
	responsePreview := TruncateRunes(strings.TrimSpace(entry.Response), 300)

	_ = s.db.WithContext(ctx).Exec(`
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
		TruncateRunes(entry.UserRole, 30),
		TruncateRunes(entry.Feature, 60),
		TruncateRunes(entry.Provider, 30),
		TruncateRunes(entry.Model, 80),
		promptPreview,
		responsePreview,
		entry.TokensIn,
		entry.TokensOut,
		int(entry.LatencyMs),
		entry.Cached,
		entry.Flagged,
		flagReasonPtr,
		TruncateRunes(entry.Status, 20),
	).Error
}

// LoadGovernancePolicy loads row id = 1 from ai_governance_policies and syncs it into GovernanceTracker.
func (s *AIService) LoadGovernancePolicy(ctx context.Context) (*GovernancePolicy, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	current := s.Tracker().GetConfig()
	policy := &GovernancePolicy{
		DailyBudget:        current.DailyBudget,
		ContentFilterMode:  current.ContentFilterMode,
		HumanOverrideAlert: current.HumanOverrideAlert,
		FeatureFlags:       current.FeatureFlags,
		UpdatedAt:          time.Now().UTC(),
	}

	if s.db == nil {
		return policy, nil
	}

	var row struct {
		DailyBudget        int        `gorm:"column:daily_budget"`
		ContentFilterMode  string     `gorm:"column:content_filter_mode"`
		HumanOverrideAlert bool       `gorm:"column:human_override_alert"`
		FeatureFlagsRaw    []byte     `gorm:"column:feature_flags"`
		UpdatedBy          *uuid.UUID `gorm:"column:updated_by"`
		UpdatedAt          time.Time  `gorm:"column:updated_at"`
	}
	res := s.db.WithContext(ctx).Raw(`
		SELECT daily_budget, content_filter_mode, human_override_alert,
		       COALESCE(feature_flags, '{}'::jsonb) AS feature_flags,
		       updated_by, updated_at
		FROM ai_governance_policies
		WHERE id = 1
		LIMIT 1`,
	).Scan(&row)
	if res.Error != nil {
		return policy, res.Error
	}
	if res.RowsAffected == 0 {
		return policy, nil
	}

	flags := aicore.DefaultFeatureFlags()
	if len(row.FeatureFlagsRaw) > 0 {
		var dbFlags map[string]bool
		if err := json.Unmarshal(row.FeatureFlagsRaw, &dbFlags); err == nil {
			for k, v := range dbFlags {
				flags[k] = v
			}
		}
	}

	applied := s.Tracker().ApplyConfig(aicore.GovernanceConfig{
		DailyBudget:        row.DailyBudget,
		ContentFilterMode:  row.ContentFilterMode,
		HumanOverrideAlert: row.HumanOverrideAlert,
		FeatureFlags:       flags,
	})

	policy.DailyBudget = applied.DailyBudget
	policy.ContentFilterMode = applied.ContentFilterMode
	policy.HumanOverrideAlert = applied.HumanOverrideAlert
	policy.FeatureFlags = applied.FeatureFlags
	policy.UpdatedBy = row.UpdatedBy
	if !row.UpdatedAt.IsZero() {
		policy.UpdatedAt = row.UpdatedAt
	}
	return policy, nil
}

// SaveGovernancePolicy updates GovernanceTracker live and persists row id = 1 in ai_governance_policies.
func (s *AIService) SaveGovernancePolicy(ctx context.Context, cfg aicore.GovernanceConfig, updatedBy uuid.UUID) (*GovernancePolicy, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	updated := s.Tracker().UpdateConfig(cfg)
	now := time.Now().UTC()

	var updatedByPtr *uuid.UUID
	if updatedBy != uuid.Nil {
		u := updatedBy
		updatedByPtr = &u
	}

	policy := &GovernancePolicy{
		DailyBudget:        updated.DailyBudget,
		ContentFilterMode:  updated.ContentFilterMode,
		HumanOverrideAlert: updated.HumanOverrideAlert,
		FeatureFlags:       updated.FeatureFlags,
		UpdatedBy:          updatedByPtr,
		UpdatedAt:          now,
	}

	if s.db == nil {
		return policy, nil
	}

	flagsJSON, err := json.Marshal(updated.FeatureFlags)
	if err != nil {
		flagsJSON = []byte("{}")
	}

	if err := s.db.WithContext(ctx).Exec(`
		INSERT INTO ai_governance_policies (
			id, daily_budget, content_filter_mode, human_override_alert,
			feature_flags, updated_by, updated_at
		) VALUES (1, ?, ?, ?, ?::jsonb, ?, ?)
		ON CONFLICT (id) DO UPDATE SET
			daily_budget = EXCLUDED.daily_budget,
			content_filter_mode = EXCLUDED.content_filter_mode,
			human_override_alert = EXCLUDED.human_override_alert,
			feature_flags = EXCLUDED.feature_flags,
			updated_by = EXCLUDED.updated_by,
			updated_at = EXCLUDED.updated_at`,
		updated.DailyBudget,
		updated.ContentFilterMode,
		updated.HumanOverrideAlert,
		string(flagsJSON),
		updatedByPtr,
		now,
	).Error; err != nil {
		return nil, fmt.Errorf("persist ai governance policy: %w", err)
	}

	return policy, nil
}

// Translate translates text using the configured AIProvider with Redis caching.
func (s *AIService) Translate(ctx context.Context, text, sourceLang, targetLang string) (string, error) {
	start := time.Now()
	if s.provider == nil || !s.provider.IsAvailable() {
		if !shouldSkipAudit(ctx) {
			s.RecordAuditLog(ctx, AIAuditEntry{
				Feature:   "translate",
				Prompt:    text,
				LatencyMs: time.Since(start).Milliseconds(),
				Status:    "error",
				Note:      "ai provider is not available",
			})
		}
		return "", errors.New("ai provider is not available")
	}

	cacheKey := fmt.Sprintf("%s:%s:%s", sourceLang, targetLang, text)
	if s.cache != nil {
		if cached, hit := s.cache.Get(ctx, "translate", cacheKey); hit && cached != nil {
			if !shouldSkipAudit(ctx) {
				s.RecordAuditLog(ctx, AIAuditEntry{
					Feature:   "translate",
					Prompt:    text,
					Response:  cached.Content,
					LatencyMs: time.Since(start).Milliseconds(),
					Cached:    true,
					Status:    "success",
					Note:      fmt.Sprintf("%s->%s", sourceLang, targetLang),
				})
			}
			return cached.Content, nil
		}
	}

	res, err := s.provider.Translate(ctx, text, sourceLang, targetLang)
	if err != nil {
		if !shouldSkipAudit(ctx) {
			s.RecordAuditLog(ctx, AIAuditEntry{
				Feature:   "translate",
				Prompt:    text,
				LatencyMs: time.Since(start).Milliseconds(),
				Status:    "error",
				Note:      err.Error(),
			})
		}
		return "", err
	}

	if s.cache != nil {
		_ = s.cache.Set(ctx, "translate", cacheKey, &aicore.ChatResponse{Content: res}, 24*time.Hour)
	}
	if !shouldSkipAudit(ctx) {
		s.RecordAuditLog(ctx, AIAuditEntry{
			Feature:   "translate",
			Prompt:    text,
			Response:  res,
			LatencyMs: time.Since(start).Milliseconds(),
			Cached:    false,
			Status:    "success",
			Note:      fmt.Sprintf("%s->%s", sourceLang, targetLang),
		})
	}
	return res, nil
}

// Summarize generates a summary of the text using AIProvider with Redis caching.
func (s *AIService) Summarize(ctx context.Context, text string, maxTokens int) (string, error) {
	start := time.Now()
	if s.provider == nil || !s.provider.IsAvailable() {
		if !shouldSkipAudit(ctx) {
			s.RecordAuditLog(ctx, AIAuditEntry{
				Feature:   "summarize",
				Prompt:    text,
				LatencyMs: time.Since(start).Milliseconds(),
				Status:    "error",
				Note:      "ai provider is not available",
			})
		}
		return "", errors.New("ai provider is not available")
	}

	if s.cache != nil {
		if cached, hit := s.cache.Get(ctx, "summarize", text); hit && cached != nil {
			if !shouldSkipAudit(ctx) {
				s.RecordAuditLog(ctx, AIAuditEntry{
					Feature:   "summarize",
					Prompt:    text,
					Response:  cached.Content,
					LatencyMs: time.Since(start).Milliseconds(),
					Cached:    true,
					Status:    "success",
				})
			}
			return cached.Content, nil
		}
	}

	res, err := s.provider.Summarize(ctx, text, maxTokens)
	if err != nil {
		if !shouldSkipAudit(ctx) {
			s.RecordAuditLog(ctx, AIAuditEntry{
				Feature:   "summarize",
				Prompt:    text,
				LatencyMs: time.Since(start).Milliseconds(),
				Status:    "error",
				Note:      err.Error(),
			})
		}
		return "", err
	}

	if s.cache != nil {
		_ = s.cache.Set(ctx, "summarize", text, &aicore.ChatResponse{Content: res}, 24*time.Hour)
	}
	if !shouldSkipAudit(ctx) {
		s.RecordAuditLog(ctx, AIAuditEntry{
			Feature:   "summarize",
			Prompt:    text,
			Response:  res,
			LatencyMs: time.Since(start).Milliseconds(),
			Cached:    false,
			Status:    "success",
		})
	}
	return res, nil
}

// GenerateContent creates creative text using AIProvider with Redis caching.
func (s *AIService) GenerateContent(ctx context.Context, prompt string, systemInstruction string) (string, error) {
	start := time.Now()
	if s.provider == nil || !s.provider.IsAvailable() {
		if !shouldSkipAudit(ctx) {
			s.RecordAuditLog(ctx, AIAuditEntry{
				Feature:   "generate_content",
				Prompt:    prompt,
				LatencyMs: time.Since(start).Milliseconds(),
				Status:    "error",
				Note:      "ai provider is not available",
			})
		}
		return "", errors.New("ai provider is not available")
	}

	cacheKey := prompt + ":" + systemInstruction
	if s.cache != nil {
		if cached, hit := s.cache.Get(ctx, "content", cacheKey); hit && cached != nil {
			if !shouldSkipAudit(ctx) {
				s.RecordAuditLog(ctx, AIAuditEntry{
					Feature:   "generate_content",
					Prompt:    prompt,
					Response:  cached.Content,
					LatencyMs: time.Since(start).Milliseconds(),
					Cached:    true,
					Status:    "success",
				})
			}
			return cached.Content, nil
		}
	}

	res, err := s.provider.GenerateContent(ctx, prompt, systemInstruction)
	if err != nil {
		if !shouldSkipAudit(ctx) {
			s.RecordAuditLog(ctx, AIAuditEntry{
				Feature:   "generate_content",
				Prompt:    prompt,
				LatencyMs: time.Since(start).Milliseconds(),
				Status:    "error",
				Note:      err.Error(),
			})
		}
		return "", err
	}

	if s.cache != nil {
		_ = s.cache.Set(ctx, "content", cacheKey, &aicore.ChatResponse{Content: res}, 24*time.Hour)
	}
	if !shouldSkipAudit(ctx) {
		s.RecordAuditLog(ctx, AIAuditEntry{
			Feature:   "generate_content",
			Prompt:    prompt,
			Response:  res,
			LatencyMs: time.Since(start).Milliseconds(),
			Cached:    false,
			Status:    "success",
		})
	}
	return res, nil
}

func (s *AIService) GetPersonalizedRecommendations(ctx context.Context, userID uuid.UUID, lat, lng float64, limit int) ([]RecommendationItem, error) {
	if limit <= 0 {
		limit = 10
	}

	type result struct {
		ID            uuid.UUID `gorm:"column:id"`
		Name          string    `gorm:"column:name"`
		Slug          string    `gorm:"column:slug"`
		LogoURL       string    `gorm:"column:logo_url"`
		CoverImageURL string    `gorm:"column:cover_image_url"`
		AvgRating     float64   `gorm:"column:avg_rating"`
		OrderCount    int       `gorm:"column:order_count"`
		PrepTimeAvg   int       `gorm:"column:prep_time_avg"`
		Distance      float64   `gorm:"column:distance"`
		UserOrders    int       `gorm:"column:user_orders"`
	}

	var rows []result

	// Read admin-configured delivery radius (default 15 km)
	var radiusKm float64 = 15.0
	{
		var raw string
		if err := s.db.WithContext(ctx).Raw(
			"SELECT value FROM system_settings WHERE key = 'delivery-charge.max_delivery_radius_km'",
		).Scan(&raw).Error; err == nil && raw != "" {
			var v float64
			if json.Unmarshal([]byte(raw), &v) == nil && v > 0 {
				radiusKm = v
			}
		}
	}

	query := `
		SELECT m.id, m.business_name as name, COALESCE(m.slug, '') as slug,
			COALESCE(NULLIF(m.logo_url, ''), NULLIF(m.logo, ''), '') as logo_url,
			COALESCE(NULLIF(m.cover_image_url, ''), NULLIF(m.cover_image, ''), '') as cover_image_url,
			COALESCE(m.rating_avg, 0) as avg_rating, COALESCE(m.rating_count, 0) as order_count,
			COALESCE(NULLIF(m.prep_time_avg, 0), 25) as prep_time_avg,
			CASE WHEN m.location IS NOT NULL THEN
				ROUND((ST_Distance(m.location::geography, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography) / 1000.0)::numeric, 1)
			ELSE 2.5 END as distance,
			COALESCE(uo.cnt, 0) as user_orders
		FROM merchants m
		LEFT JOIN (
			SELECT o.merchant_id, COUNT(*) as cnt
			FROM orders o WHERE o.user_id = ? AND o.status IN ('delivered', 'completed')
			GROUP BY o.merchant_id
		) uo ON uo.merchant_id = m.id
		WHERE m.status = 'active' AND m.deleted_at IS NULL
			AND COALESCE(NULLIF(m.business_type, ''), 'restaurant') IN ('restaurant', 'cloud_kitchen', 'cafe', 'bakery', 'takeaway')
			AND (m.location IS NULL OR ST_Distance(m.location::geography, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography) / 1000.0 <= ?)
		ORDER BY m.rating_avg DESC NULLS LAST, m.rating_count DESC NULLS LAST
		LIMIT ?
	`

	if err := s.db.WithContext(ctx).Raw(query, lng, lat, userID, lng, lat, radiusKm, limit*3).Scan(&rows).Error; err != nil {
		return nil, fmt.Errorf("recommendation query: %w", err)
	}

	items := make([]RecommendationItem, 0, len(rows))
	for _, r := range rows {
		score := r.AvgRating*0.3 + math.Min(float64(r.OrderCount)/100, 1)*0.2
		if r.Distance > 0 {
			score += math.Max(0, 1-r.Distance/10) * 0.2
		}
		if r.UserOrders > 0 {
			score += math.Min(float64(r.UserOrders)/5, 1) * 0.3
		}

		reasonEn := "Popular restaurant"
		reasonBn := "জনপ্রিয় রেস্টুরেন্ট"
		if r.UserOrders > 2 {
			reasonEn = "Your favorite"
			reasonBn = "আপনার পছন্দের"
		} else if r.Distance < 1.5 {
			reasonEn = "Right nearby"
			reasonBn = "একদম কাছেই"
		} else if r.AvgRating >= 4.5 && r.OrderCount > 0 {
			reasonEn = "Top rated"
			reasonBn = "সর্বোচ্চ রেটিং"
		}

		items = append(items, RecommendationItem{
			RestaurantID:   r.ID,
			RestaurantName: r.Name,
			Slug:           r.Slug,
			LogoURL:        r.LogoURL,
			CoverImageURL:  r.CoverImageURL,
			RatingAvg:      math.Round(r.AvgRating*10) / 10,
			DistanceKm:     math.Round(r.Distance*10) / 10,
			PrepTimeAvg:    r.PrepTimeAvg,
			Score:          math.Round(score*100) / 100,
			Reason:         reasonEn,
			ReasonEn:       reasonEn,
			ReasonBn:       reasonBn,
		})
	}

	sort.Slice(items, func(i, j int) bool { return items[i].Score > items[j].Score })
	if len(items) > limit {
		items = items[:limit]
	}

	return items, nil
}

func (s *AIService) GetSmartSuggestions(ctx context.Context, query string, limit int) ([]SearchSuggestion, error) {
	if limit <= 0 {
		limit = 5
	}

	type nameRow struct {
		Name     string `gorm:"column:name"`
		Category string `gorm:"column:category"`
	}

	var suggestions []SearchSuggestion

	cleanQ := strings.TrimSpace(query)
	if cleanQ == "" {
		return nil, nil
	}
	prefixQ := cleanQ + "%"
	containsQ := "%" + cleanQ + "%"

	var merchants []nameRow
	s.db.WithContext(ctx).Raw(
		`SELECT business_name as name, 'restaurant' as category
		 FROM merchants
		 WHERE status = 'active' AND deleted_at IS NULL AND business_name ILIKE ?
		 ORDER BY CASE WHEN business_name ILIKE ? THEN 0 ELSE 1 END, LENGTH(business_name) ASC
		 LIMIT ?`,
		containsQ, prefixQ, limit,
	).Scan(&merchants)

	for _, m := range merchants {
		suggestions = append(suggestions, SearchSuggestion{Text: m.Name, Category: "restaurant"})
	}

	var items []nameRow
	s.db.WithContext(ctx).Raw(
		`SELECT name, 'item' as category
		 FROM (
		   SELECT DISTINCT name
		   FROM products
		   WHERE is_available = true AND deleted_at IS NULL AND archived_at IS NULL AND name ILIKE ?
		 ) sub
		 ORDER BY CASE WHEN name ILIKE ? THEN 0 ELSE 1 END, LENGTH(name) ASC
		 LIMIT ?`,
		containsQ, prefixQ, limit,
	).Scan(&items)

	for _, item := range items {
		suggestions = append(suggestions, SearchSuggestion{Text: item.Name, Category: "item"})
	}

	if len(suggestions) > limit {
		suggestions = suggestions[:limit]
	}

	return suggestions, nil
}

func (s *AIService) GetTrendingItems(ctx context.Context, limit int, coords ...float64) ([]map[string]interface{}, error) {
	if limit <= 0 {
		limit = 10
	}
	lat, lng := 23.7461, 90.3742
	if len(coords) >= 2 && (coords[0] != 0 || coords[1] != 0) {
		lat = coords[0]
		lng = coords[1]
	}

	type trendingRow struct {
		MenuItemID      uuid.UUID `gorm:"column:menu_item_id"`
		MerchantID      uuid.UUID `gorm:"column:merchant_id"`
		ItemName        string    `gorm:"column:item_name"`
		RestName        string    `gorm:"column:rest_name"`
		MerchantAddress string    `gorm:"column:merchant_address"`
		PrepTimeAvg     int       `gorm:"column:prep_time_avg"`
		DistanceKm      float64   `gorm:"column:distance_km"`
		OrderCount      int64     `gorm:"column:order_count"`
		ImageURL        string    `gorm:"column:image_url"`
	}

	var results []trendingRow

	query := `
		SELECT oi.product_id as menu_item_id, m.id as merchant_id, oi.product_name as item_name,
			COALESCE(MAX(p.image_urls[1]), '') as image_url,
			m.business_name as rest_name, COALESCE(m.full_address, '') as merchant_address,
			COALESCE(m.prep_time_avg, 25) as prep_time_avg,
			CASE WHEN m.location IS NOT NULL THEN
				ROUND((ST_Distance(m.location::geography, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography) / 1000.0)::numeric, 1)
			ELSE 2.5 END as distance_km,
			COUNT(*) as order_count
		FROM order_items oi
		JOIN orders o ON o.id = oi.order_id
		JOIN merchants m ON m.id = o.merchant_id
		LEFT JOIN products p ON p.id = oi.product_id
		WHERE o.status NOT IN ('cancelled', 'refunded')
			AND o.created_at >= now() - interval '30 days'
			AND m.status = 'active' AND m.deleted_at IS NULL
			AND (m.location IS NULL OR ST_DWithin(m.location, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography, 15000))
		GROUP BY oi.product_id, m.id, oi.product_name, m.business_name, m.full_address, m.prep_time_avg, m.location
		ORDER BY order_count DESC
		LIMIT ?
	`

	// Only real orders count as "trending". With no recent orders nearby the list is empty;
	// it is never padded with made-up order counts.
	if err := s.db.WithContext(ctx).Raw(query, lng, lat, lng, lat, limit).Scan(&results).Error; err != nil {
		return nil, fmt.Errorf("trending query: %w", err)
	}

	items := make([]map[string]interface{}, 0, len(results))
	for _, r := range results {
		items = append(items, map[string]interface{}{
			"menu_item_id":     r.MenuItemID,
			"merchant_id":      r.MerchantID,
			"name":             r.ItemName,
			"restaurant_name":  r.RestName,
			"merchant_address": r.MerchantAddress,
			"prep_time_avg":    r.PrepTimeAvg,
			"distance_km":      r.DistanceKm,
			"order_count":      r.OrderCount,
			"image_url":        r.ImageURL,
		})
	}

	return items, nil
}
