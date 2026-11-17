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
		ID           uuid.UUID `gorm:"column:id"`
		Name         string    `gorm:"column:name"`
		AvgRating    float64   `gorm:"column:avg_rating"`
		OrderCount   int       `gorm:"column:order_count"`
		Distance     float64   `gorm:"column:distance"`
		UserOrders   int       `gorm:"column:user_orders"`
	}

	var rows []result

	query := `
		SELECT r.id, r.name, r.avg_rating, r.total_orders as order_count,
			ST_Distance(r.location::geography, ST_MakePoint(?, ?)::geography) / 1000.0 as distance,
			COALESCE(uo.cnt, 0) as user_orders
		FROM restaurants r
		LEFT JOIN (
			SELECT o.restaurant_id, COUNT(*) as cnt
			FROM orders o WHERE o.customer_id = ? AND o.status = 'delivered'
			GROUP BY o.restaurant_id
		) uo ON uo.restaurant_id = r.id
		WHERE r.is_active = true AND r.is_open = true
		ORDER BY r.avg_rating DESC, r.total_orders DESC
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

	var restaurants []nameRow
	s.db.WithContext(ctx).Raw(
		"SELECT name, 'restaurant' as category FROM restaurants WHERE is_active = true AND name ILIKE ? LIMIT ?",
		"%"+query+"%", limit,
	).Scan(&restaurants)

	for _, r := range restaurants {
		suggestions = append(suggestions, SearchSuggestion{Text: r.Name, Category: "restaurant"})
	}

	var items []nameRow
	s.db.WithContext(ctx).Raw(
		"SELECT DISTINCT name, 'item' as category FROM menu_items WHERE is_available = true AND name ILIKE ? LIMIT ?",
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
		MenuItemID   uuid.UUID `gorm:"column:menu_item_id"`
		ItemName     string    `gorm:"column:item_name"`
		RestName     string    `gorm:"column:rest_name"`
		OrderCount   int64     `gorm:"column:order_count"`
	}

	query := `
		SELECT oi.menu_item_id, mi.name as item_name, r.name as rest_name, COUNT(*) as order_count
		FROM order_items oi
		JOIN menu_items mi ON mi.id = oi.menu_item_id
		JOIN restaurants r ON r.id = mi.restaurant_id
		JOIN orders o ON o.id = oi.order_id
		WHERE o.created_at > NOW() - INTERVAL '7 days' AND o.status = 'delivered'
		GROUP BY oi.menu_item_id, mi.name, r.name
		ORDER BY order_count DESC
		LIMIT ?
	`

	if err := s.db.WithContext(ctx).Raw(query, limit).Scan(&results).Error; err != nil {
		return nil, err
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
