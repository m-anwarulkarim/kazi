package ai

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	maxDailyAIOrders    = 10
	maxDailySpendBDT    = 15000
	maxSingleOrderBDT   = 5000
	cancelWindowMinutes = 5
	cooldownBetweenSecs = 30
	maxItemsPerOrder    = 20
	minOrderAmountBDT   = 50
)

type SafetyGuard struct {
	db *gorm.DB
}

func NewSafetyGuard(db *gorm.DB) *SafetyGuard {
	return &SafetyGuard{db: db}
}

type SafetyCheck struct {
	Allowed  bool
	Reason   string
	ReasonBn string
}

func (sg *SafetyGuard) ValidateOrder(ctx context.Context, userID uuid.UUID, amountBDT float64, itemCount int) SafetyCheck {
	if amountBDT > maxSingleOrderBDT {
		return SafetyCheck{
			Allowed:  false,
			Reason:   fmt.Sprintf("Order exceeds maximum limit of BDT %d", maxSingleOrderBDT),
			ReasonBn: fmt.Sprintf("Order exceeds maximum limit of BDT %d", maxSingleOrderBDT),
		}
	}

	if amountBDT < minOrderAmountBDT {
		return SafetyCheck{
			Allowed:  false,
			Reason:   fmt.Sprintf("Order must be at least BDT %d", minOrderAmountBDT),
			ReasonBn: fmt.Sprintf("Order must be at least BDT %d", minOrderAmountBDT),
		}
	}

	if itemCount > maxItemsPerOrder {
		return SafetyCheck{
			Allowed:  false,
			Reason:   fmt.Sprintf("Maximum %d items per order", maxItemsPerOrder),
			ReasonBn: fmt.Sprintf("Maximum %d items per order", maxItemsPerOrder),
		}
	}

	var dailyCount int64
	today := time.Now().UTC().Truncate(24 * time.Hour)
	sg.db.WithContext(ctx).Raw(`
		SELECT COUNT(*) FROM ai_order_audit
		WHERE user_id = ? AND created_at >= ? AND tool_name = 'place_order'
	`, userID, today).Scan(&dailyCount)

	if dailyCount >= maxDailyAIOrders {
		return SafetyCheck{
			Allowed:  false,
			Reason:   fmt.Sprintf("Daily AI order limit reached (%d orders)", maxDailyAIOrders),
			ReasonBn: fmt.Sprintf("Daily AI order limit reached (%d orders)", maxDailyAIOrders),
		}
	}

	var dailySpendPaisa int64
	sg.db.WithContext(ctx).Raw(`
		SELECT COALESCE(SUM(spending_amount), 0) FROM ai_order_audit
		WHERE user_id = ? AND created_at >= ? AND tool_name = 'place_order'
	`, userID, today).Scan(&dailySpendPaisa)

	dailySpendBDT := float64(dailySpendPaisa) / 100
	if dailySpendBDT+amountBDT > maxDailySpendBDT {
		return SafetyCheck{
			Allowed:  false,
			Reason:   fmt.Sprintf("Daily AI spending limit would exceed BDT %d", maxDailySpendBDT),
			ReasonBn: fmt.Sprintf("Daily AI spending limit would exceed BDT %d", maxDailySpendBDT),
		}
	}

	var lastOrderTime *time.Time
	sg.db.WithContext(ctx).Raw(`
		SELECT MAX(created_at) FROM ai_order_audit
		WHERE user_id = ? AND tool_name = 'place_order'
	`, userID).Scan(&lastOrderTime)

	if lastOrderTime != nil && time.Since(*lastOrderTime).Seconds() < cooldownBetweenSecs {
		return SafetyCheck{
			Allowed:  false,
			Reason:   "Please wait a moment before placing another order",
			ReasonBn: "Please wait a moment before placing another order",
		}
	}

	return SafetyCheck{Allowed: true}
}

func (sg *SafetyGuard) CanCancelAIOrder(ctx context.Context, orderID uuid.UUID) SafetyCheck {
	var createdAt time.Time
	err := sg.db.WithContext(ctx).Raw(`
		SELECT o.created_at FROM orders o
		INNER JOIN ai_order_audit a ON a.tool_output LIKE '%' || o.id::text || '%'
		WHERE o.id = ? LIMIT 1
	`, orderID).Scan(&createdAt).Error

	if err != nil {
		return SafetyCheck{
			Allowed:  false,
			Reason:   "Order not found or not placed by AI",
			ReasonBn: "Order not found or not placed by AI",
		}
	}

	elapsed := time.Since(createdAt).Minutes()
	if elapsed > cancelWindowMinutes {
		return SafetyCheck{
			Allowed:  false,
			Reason:   fmt.Sprintf("Cancel window expired (%d minutes)", cancelWindowMinutes),
			ReasonBn: fmt.Sprintf("Cancel window expired (%d minutes)", cancelWindowMinutes),
		}
	}

	return SafetyCheck{Allowed: true}
}

func (sg *SafetyGuard) RecordAudit(ctx context.Context, userID uuid.UUID, toolName, input, output string, confidence float64, spendingPaisa int64, confirmed bool) {
	sg.db.WithContext(ctx).Exec(`
		INSERT INTO ai_order_audit (id, user_id, action, tool_name, tool_input, tool_output, ai_confidence, spending_amount, user_confirmed, status, created_at)
		VALUES (?, ?, ?, ?, ?::jsonb, ?::jsonb, ?, ?, ?, 'completed', NOW())
	`, uuid.New(), userID, toolName, toolName, input, output, confidence, spendingPaisa, confirmed)
}
