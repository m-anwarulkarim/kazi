package ai

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/google/uuid"
	aicore "github.com/kazi/delivery-platform/internal/ai"
	"gorm.io/gorm"
)

type RecommendationItem struct {
	RestaurantID   uuid.UUID `json:"restaurant_id"`
	RestaurantName string    `json:"restaurant_name"`
	Score          float64   `json:"score"`
	Reason         string    `json:"reason"`
}

type SearchSuggestion struct {
	Text     string `json:"text"`
	Category string `json:"category"`
}

type AIService struct {
	db       *gorm.DB
	provider aicore.AIProvider
	cache    *aicore.AICache
	limiter  *aicore.AIRateLimiter
	tracker  *aicore.GovernanceTracker
}

func NewAIService(db *gorm.DB) *AIService {
	return &AIService{
		db:       db,
		provider: aicore.NewMockProvider(),
		cache:    nil,
		limiter:  nil,
		tracker:  aicore.NewGovernanceTracker(1500),
	}
}

func NewAIServiceWithProvider(db *gorm.DB, provider aicore.AIProvider, cache *aicore.AICache, limiter *aicore.AIRateLimiter) *AIService {
	if provider == nil {
		provider = aicore.NewMockProvider()
	}
	return &AIService{
		db:       db,
		provider: provider,
		cache:    cache,
		limiter:  limiter,
		tracker:  aicore.NewGovernanceTracker(1500),
	}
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

// Translate translates text using the configured AIProvider with Redis caching.
func (s *AIService) Translate(ctx context.Context, text, sourceLang, targetLang string) (string, error) {
	if s.provider == nil || !s.provider.IsAvailable() {
		return "", errors.New("ai provider is not available")
	}

	cacheKey := fmt.Sprintf("%s:%s:%s", sourceLang, targetLang, text)
	if s.cache != nil {
		if cached, hit := s.cache.Get(ctx, "translate", cacheKey); hit && cached != nil {
			return cached.Content, nil
		}
	}

	res, err := s.provider.Translate(ctx, text, sourceLang, targetLang)
	if err != nil {
		return "", err
	}

	if s.cache != nil {
		_ = s.cache.Set(ctx, "translate", cacheKey, &aicore.ChatResponse{Content: res}, 24*time.Hour)
	}
	return res, nil
}

// Summarize generates a summary of the text using AIProvider with Redis caching.
func (s *AIService) Summarize(ctx context.Context, text string, maxTokens int) (string, error) {
	if s.provider == nil || !s.provider.IsAvailable() {
		return "", errors.New("ai provider is not available")
	}

	if s.cache != nil {
		if cached, hit := s.cache.Get(ctx, "summarize", text); hit && cached != nil {
			return cached.Content, nil
		}
	}

	res, err := s.provider.Summarize(ctx, text, maxTokens)
	if err != nil {
		return "", err
	}

	if s.cache != nil {
		_ = s.cache.Set(ctx, "summarize", text, &aicore.ChatResponse{Content: res}, 24*time.Hour)
	}
	return res, nil
}

// GenerateContent creates creative text using AIProvider with Redis caching.
func (s *AIService) GenerateContent(ctx context.Context, prompt string, systemInstruction string) (string, error) {
	if s.provider == nil || !s.provider.IsAvailable() {
		return "", errors.New("ai provider is not available")
	}

	cacheKey := prompt + ":" + systemInstruction
	if s.cache != nil {
		if cached, hit := s.cache.Get(ctx, "content", cacheKey); hit && cached != nil {
			return cached.Content, nil
		}
	}

	res, err := s.provider.GenerateContent(ctx, prompt, systemInstruction)
	if err != nil {
		return "", err
	}

	if s.cache != nil {
		_ = s.cache.Set(ctx, "content", cacheKey, &aicore.ChatResponse{Content: res}, 24*time.Hour)
	}
	return res, nil
}

func (s *AIService) GetPersonalizedRecommendations(ctx context.Context, userID uuid.UUID, lat, lng float64, limit int) ([]RecommendationItem, error) {
	if limit <= 0 {
		limit = 10
	}

	type result struct {
		ID         uuid.UUID `gorm:"column:id"`
		Name       string    `gorm:"column:name"`
		AvgRating  float64   `gorm:"column:avg_rating"`
		OrderCount int       `gorm:"column:order_count"`
		Distance   float64   `gorm:"column:distance"`
		UserOrders int       `gorm:"column:user_orders"`
	}

	var rows []result

	query := `
		SELECT m.id, m.business_name as name, COALESCE(m.rating_avg, 4.5) as avg_rating, COALESCE(m.rating_count, 0) as order_count,
			CASE WHEN m.location IS NOT NULL THEN
				ST_Distance(m.location::geography, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography) / 1000.0
			ELSE 5.0 END as distance,
			COALESCE(uo.cnt, 0) as user_orders
		FROM merchants m
		LEFT JOIN (
			SELECT o.merchant_id, COUNT(*) as cnt
			FROM orders o WHERE o.user_id = ? AND o.status IN ('delivered', 'completed')
			GROUP BY o.merchant_id
		) uo ON uo.merchant_id = m.id
		WHERE m.status = 'active' AND m.deleted_at IS NULL
		ORDER BY m.rating_avg DESC NULLS LAST, m.rating_count DESC NULLS LAST
		LIMIT ?
	`

	if err := s.db.WithContext(ctx).Raw(query, lng, lat, userID, limit*3).Scan(&rows).Error; err != nil {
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

		reason := "জনপ্রিয় রেস্তোরাঁ"
		if r.UserOrders > 2 {
			reason = "আপনার পছন্দের রেস্তোরাঁ"
		} else if r.Distance < 1.5 {
			reason = "আপনার কাছে"
		} else if r.AvgRating >= 4.5 {
			reason = "সর্বোচ্চ রেটিং"
		}

		items = append(items, RecommendationItem{
			RestaurantID:   r.ID,
			RestaurantName: r.Name,
			Score:          math.Round(score*100) / 100,
			Reason:         reason,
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

	var merchants []nameRow
	s.db.WithContext(ctx).Raw(
		"SELECT business_name as name, 'restaurant' as category FROM merchants WHERE status = 'active' AND deleted_at IS NULL AND business_name ILIKE ? LIMIT ?",
		"%"+query+"%", limit,
	).Scan(&merchants)

	for _, m := range merchants {
		suggestions = append(suggestions, SearchSuggestion{Text: m.Name, Category: "restaurant"})
	}

	var items []nameRow
	s.db.WithContext(ctx).Raw(
		"SELECT DISTINCT name, 'item' as category FROM products WHERE is_available = true AND deleted_at IS NULL AND name ILIKE ? LIMIT ?",
		"%"+query+"%", limit,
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
	}

	var results []trendingRow

	query := `
		SELECT oi.product_id as menu_item_id, m.id as merchant_id, oi.product_name as item_name,
			m.business_name as rest_name, COALESCE(m.full_address, '') as merchant_address,
			COALESCE(m.prep_time_avg, 25) as prep_time_avg,
			CASE WHEN m.location IS NOT NULL THEN
				ROUND((ST_Distance(m.location::geography, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography) / 1000.0)::numeric, 1)
			ELSE 2.5 END as distance_km,
			COUNT(*) as order_count
		FROM order_items oi
		JOIN orders o ON o.id = oi.order_id
		JOIN merchants m ON m.id = o.merchant_id
		WHERE o.status NOT IN ('cancelled')
		GROUP BY oi.product_id, m.id, oi.product_name, m.business_name, m.full_address, m.prep_time_avg, m.location
		ORDER BY order_count DESC
		LIMIT ?
	`

	if err := s.db.WithContext(ctx).Raw(query, lng, lat, limit).Scan(&results).Error; err != nil || len(results) == 0 {
		fallbackQuery := `
			SELECT p.id as menu_item_id, m.id as merchant_id, p.name as item_name,
				m.business_name as rest_name, COALESCE(m.full_address, '') as merchant_address,
				COALESCE(m.prep_time_avg, 25) as prep_time_avg,
				CASE WHEN m.location IS NOT NULL THEN
					ROUND((ST_Distance(m.location::geography, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography) / 1000.0)::numeric, 1)
				ELSE 2.5 END as distance_km,
				10 as order_count
			FROM products p
			JOIN merchants m ON m.id = p.merchant_id
			WHERE p.is_available = true AND p.deleted_at IS NULL AND m.status = 'active'
			ORDER BY distance_km ASC
			LIMIT ?
		`
		var fallbackResults []trendingRow
		if fErr := s.db.WithContext(ctx).Raw(fallbackQuery, lng, lat, limit).Scan(&fallbackResults).Error; fErr == nil {
			results = fallbackResults
		} else {
			return []map[string]interface{}{}, nil
		}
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
		})
	}

	return items, nil
}
