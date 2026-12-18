package platform

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// MerchantVerticalTuple holds a merchant's vertical classification fields for checkout isolation checks.
type MerchantVerticalTuple struct {
	ID           uuid.UUID `gorm:"column:id"`
	BusinessType string    `gorm:"column:business_type"`
	VerticalSlug string    `gorm:"column:vertical_slug"`
	ServiceSlug  string    `gorm:"column:service_slug"`
}

// HasBlockedFoodMultiCheckout returns true when a multi-merchant checkout payload (2+ merchants)
// contains ANY cooked-food restaurant merchant (blocking both Restaurant+Restaurant and Restaurant+NonFood).
func HasBlockedFoodMultiCheckout(merchants []MerchantVerticalTuple) bool {
	if len(merchants) <= 1 {
		return false
	}
	for _, m := range merchants {
		if IsFoodRestaurantVertical(m.BusinessType, m.ServiceSlug) || IsFoodRestaurantVertical(m.VerticalSlug, "") {
			return true
		}
	}
	return false
}

// CheckMultiCheckoutFoodIsolation queries live merchant verticals for a multi-merchant checkout request
// and returns a user-facing error message if any cooked-food restaurant is being combined with another merchant.
func CheckMultiCheckoutFoodIsolation(ctx context.Context, db *gorm.DB, merchantIDStrings []string) string {
	if db == nil || len(merchantIDStrings) <= 1 {
		return ""
	}
	seen := make(map[uuid.UUID]struct{}, len(merchantIDStrings))
	ids := make([]uuid.UUID, 0, len(merchantIDStrings))
	for _, raw := range merchantIDStrings {
		id, err := uuid.Parse(strings.TrimSpace(raw))
		if err != nil || id == uuid.Nil {
			continue
		}
		if _, ok := seen[id]; !ok {
			seen[id] = struct{}{}
			ids = append(ids, id)
		}
	}
	if len(ids) <= 1 {
		return ""
	}
	var rows []MerchantVerticalTuple
	_ = db.WithContext(ctx).Raw(`
		SELECT m.id,
		       COALESCE(m.business_type, '') AS business_type,
		       COALESCE(v.slug, '') AS vertical_slug,
		       COALESCE(s.slug, '') AS service_slug
		FROM merchants m
		LEFT JOIN verticals v ON v.id = m.vertical_id
		LEFT JOIN services s ON s.id = m.service_id
		WHERE m.id IN ?
	`, ids).Scan(&rows).Error

	if HasBlockedFoodMultiCheckout(rows) {
		return "Restaurant food orders must be placed one restaurant at a time and cannot be combined with other restaurants or stores."
	}
	return ""
}
