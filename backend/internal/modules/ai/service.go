package ai

import (
	"context"
	"fmt"
	"math"
	"sort"

	"github.com/google/uuid"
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
	db *gorm.DB
}

func NewAIService(db *gorm.DB) *AIService {
	return &AIService{db: db}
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

func (s *AIService) GetTrendingItems(ctx context.Context, limit int) ([]map[string]interface{}, error) {
	if limit <= 0 {
		limit = 10
	}

	var results []struct {
		MenuItemID uuid.UUID `gorm:"column:menu_item_id"`
		ItemName   string    `gorm:"column:item_name"`
		RestName   string    `gorm:"column:rest_name"`
		OrderCount int64     `gorm:"column:order_count"`
	}

	query := `
		SELECT oi.product_id as menu_item_id, oi.product_name as item_name, m.business_name as rest_name, COUNT(*) as order_count
		FROM order_items oi
		JOIN orders o ON o.id = oi.order_id
		JOIN merchants m ON m.id = o.merchant_id
		WHERE o.status NOT IN ('cancelled')
		GROUP BY oi.product_id, oi.product_name, m.business_name
		ORDER BY order_count DESC
		LIMIT ?
	`

	if err := s.db.WithContext(ctx).Raw(query, limit).Scan(&results).Error; err != nil {
		// Fallback if no order items exist yet: return top active products
		var fallbackResults []struct {
			MenuItemID uuid.UUID `gorm:"column:menu_item_id"`
			ItemName   string    `gorm:"column:item_name"`
			RestName   string    `gorm:"column:rest_name"`
			OrderCount int64     `gorm:"column:order_count"`
		}
		fallbackQuery := `
			SELECT p.id as menu_item_id, p.name as item_name, m.business_name as rest_name, 10 as order_count
			FROM products p
			JOIN merchants m ON m.id = p.merchant_id
			WHERE p.is_available = true
			LIMIT ?
		`
		if fErr := s.db.WithContext(ctx).Raw(fallbackQuery, limit).Scan(&fallbackResults).Error; fErr == nil {
			results = fallbackResults
		} else {
			return []map[string]interface{}{}, nil
		}
	}

	// If results are empty (new database with no orders), populate with available products
	if len(results) == 0 {
		var fallbackResults []struct {
			MenuItemID uuid.UUID `gorm:"column:menu_item_id"`
			ItemName   string    `gorm:"column:item_name"`
			RestName   string    `gorm:"column:rest_name"`
			OrderCount int64     `gorm:"column:order_count"`
		}
		fallbackQuery := `
			SELECT p.id as menu_item_id, p.name as item_name, m.business_name as rest_name, 10 as order_count
			FROM products p
			JOIN merchants m ON m.id = p.merchant_id
			WHERE p.is_available = true
			LIMIT ?
		`
		_ = s.db.WithContext(ctx).Raw(fallbackQuery, limit).Scan(&fallbackResults).Error
		results = fallbackResults
	}

	items := make([]map[string]interface{}, 0, len(results))
	for _, r := range results {
		items = append(items, map[string]interface{}{
			"menu_item_id":    r.MenuItemID,
			"name":            r.ItemName,
			"restaurant_name": r.RestName,
			"order_count":     r.OrderCount,
		})
	}

	return items, nil
}
