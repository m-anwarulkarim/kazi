package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

type UserFoodPreference struct {
	ID                  uuid.UUID       `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID              uuid.UUID       `json:"user_id" gorm:"type:uuid;uniqueIndex"`
	PreferredCuisines   json.RawMessage `json:"preferred_cuisines" gorm:"type:jsonb;default:'[]'"`
	PreferredItems      json.RawMessage `json:"preferred_items" gorm:"type:jsonb;default:'[]'"`
	DietaryRestrictions json.RawMessage `json:"dietary_restrictions" gorm:"type:jsonb;default:'[]'"`
	SpiceLevel          string          `json:"spice_level" gorm:"default:'medium'"`
	PriceRangeMin       int64           `json:"price_range_min" gorm:"default:0"`
	PriceRangeMax       int64           `json:"price_range_max" gorm:"default:100000"`
	FavoriteMerchants   json.RawMessage `json:"favorite_merchants" gorm:"type:jsonb;default:'[]'"`
	DislikedItems       json.RawMessage `json:"disliked_items" gorm:"type:jsonb;default:'[]'"`
	AutoLearned         bool            `json:"auto_learned" gorm:"default:true"`
	LastAnalyzedAt      *time.Time      `json:"last_analyzed_at"`
	CreatedAt           time.Time       `json:"created_at"`
	UpdatedAt           time.Time       `json:"updated_at"`
}

func (UserFoodPreference) TableName() string { return "user_food_preferences" }

func (s *AIService) GetUserPreferences(ctx context.Context, userID uuid.UUID) (*UserFoodPreference, error) {
	if userID == uuid.Nil {
		return nil, fmt.Errorf("user id is required")
	}

	var pref UserFoodPreference
	err := s.db.WithContext(ctx).Where("user_id = ?", userID).First(&pref).Error
	if err != nil {
		return s.AnalyzeOrderHistory(ctx, userID)
	}

	if pref.LastAnalyzedAt == nil || time.Since(*pref.LastAnalyzedAt) > 24*time.Hour {
		return s.AnalyzeOrderHistory(ctx, userID)
	}

	return &pref, nil
}

func (s *AIService) AnalyzeOrderHistory(ctx context.Context, userID uuid.UUID) (*UserFoodPreference, error) {
	if userID == uuid.Nil {
		return nil, fmt.Errorf("user id is required")
	}

	type itemRow struct {
		ProductName string `gorm:"column:product_name"`
		Cnt         int    `gorm:"column:cnt"`
	}
	var topItems []itemRow
	s.db.WithContext(ctx).Raw(`
		SELECT oi.product_name, COUNT(*) AS cnt
		FROM order_items oi
		JOIN orders o ON o.id = oi.order_id
		WHERE o.user_id = ? AND o.status IN ('delivered', 'completed')
		GROUP BY oi.product_name
		ORDER BY cnt DESC
		LIMIT 10
	`, userID).Scan(&topItems)

	type merchantRow struct {
		MerchantID   uuid.UUID `gorm:"column:merchant_id"`
		BusinessName string    `gorm:"column:business_name"`
		Cnt          int       `gorm:"column:cnt"`
	}
	var topMerchants []merchantRow
	s.db.WithContext(ctx).Raw(`
		SELECT o.merchant_id, m.business_name, COUNT(*) AS cnt
		FROM orders o
		JOIN merchants m ON m.id = o.merchant_id
		WHERE o.user_id = ? AND o.status IN ('delivered', 'completed')
		GROUP BY o.merchant_id, m.business_name
		ORDER BY cnt DESC
		LIMIT 5
	`, userID).Scan(&topMerchants)

	type priceRow struct {
		MinPrice int64 `gorm:"column:min_price"`
		MaxPrice int64 `gorm:"column:max_price"`
	}
	var priceRange priceRow
	s.db.WithContext(ctx).Raw(`
		SELECT COALESCE(MIN(total_amount), 0) AS min_price,
		       COALESCE(MAX(total_amount), 100000) AS max_price
		FROM orders
		WHERE user_id = ? AND status IN ('delivered', 'completed')
	`, userID).Scan(&priceRange)

	itemNames := make([]string, 0, len(topItems))
	for _, it := range topItems {
		itemNames = append(itemNames, it.ProductName)
	}

	type favMerchant struct {
		ID   uuid.UUID `json:"id"`
		Name string    `json:"name"`
	}
	favMerchants := make([]favMerchant, 0, len(topMerchants))
	for _, m := range topMerchants {
		favMerchants = append(favMerchants, favMerchant{ID: m.MerchantID, Name: m.BusinessName})
	}

	itemsJSON, _ := json.Marshal(itemNames)
	merchantsJSON, _ := json.Marshal(favMerchants)

	if priceRange.MinPrice == 0 && priceRange.MaxPrice == 0 {
		priceRange.MaxPrice = 100000
	}

	now := time.Now().UTC()

	if err := s.db.WithContext(ctx).Exec(`
		INSERT INTO user_food_preferences (
			id, user_id, preferred_items, favorite_merchants,
			price_range_min, price_range_max,
			auto_learned, last_analyzed_at, created_at, updated_at
		) VALUES (
			gen_random_uuid(), ?, ?::jsonb, ?::jsonb,
			?, ?,
			true, ?, now(), now()
		)
		ON CONFLICT (user_id) DO UPDATE SET
			preferred_items = EXCLUDED.preferred_items,
			favorite_merchants = EXCLUDED.favorite_merchants,
			price_range_min = EXCLUDED.price_range_min,
			price_range_max = EXCLUDED.price_range_max,
			auto_learned = true,
			last_analyzed_at = EXCLUDED.last_analyzed_at,
			updated_at = now()
	`, userID, string(itemsJSON), string(merchantsJSON),
		priceRange.MinPrice, priceRange.MaxPrice,
		now,
	).Error; err != nil {
		return nil, fmt.Errorf("upsert user food preferences: %w", err)
	}

	var pref UserFoodPreference
	if err := s.db.WithContext(ctx).Where("user_id = ?", userID).First(&pref).Error; err != nil {
		return nil, fmt.Errorf("read back user food preferences: %w", err)
	}

	return &pref, nil
}

func (s *AIService) GetPreferenceSummary(ctx context.Context, userID uuid.UUID, lang string) string {
	pref, err := s.GetUserPreferences(ctx, userID)
	if err != nil || pref == nil {
		if lang == "en" {
			return "No preference data available yet."
		}
		return "এখনো পছন্দের তথ্য পাওয়া যায়নি।"
	}

	var items []string
	_ = json.Unmarshal(pref.PreferredItems, &items)

	type favMerchant struct {
		ID   uuid.UUID `json:"id"`
		Name string    `json:"name"`
	}
	var merchants []favMerchant
	_ = json.Unmarshal(pref.FavoriteMerchants, &merchants)

	var parts []string

	if len(items) > 0 {
		top := items
		if len(top) > 5 {
			top = top[:5]
		}
		if lang == "en" {
			parts = append(parts, "Favorite items: "+strings.Join(top, ", "))
		} else {
			parts = append(parts, "পছন্দের খাবার: "+strings.Join(top, ", "))
		}
	}

	if len(merchants) > 0 {
		names := make([]string, 0, len(merchants))
		for _, m := range merchants {
			names = append(names, m.Name)
		}
		if len(names) > 3 {
			names = names[:3]
		}
		if lang == "en" {
			parts = append(parts, "Favorite restaurants: "+strings.Join(names, ", "))
		} else {
			parts = append(parts, "পছন্দের রেস্তোরাঁ: "+strings.Join(names, ", "))
		}
	}

	if pref.PriceRangeMin > 0 || pref.PriceRangeMax < 100000 {
		minBDT := pref.PriceRangeMin / 100
		maxBDT := pref.PriceRangeMax / 100
		if lang == "en" {
			parts = append(parts, fmt.Sprintf("Typical order range: ৳%d–৳%d", minBDT, maxBDT))
		} else {
			parts = append(parts, fmt.Sprintf("সাধারণ অর্ডার রেঞ্জ: ৳%d–৳%d", minBDT, maxBDT))
		}
	}

	if len(parts) == 0 {
		if lang == "en" {
			return "New user — no order history to analyze yet."
		}
		return "নতুন ইউজার — এখনো অর্ডার হিস্টোরি নেই।"
	}

	return strings.Join(parts, ". ") + "."
}
