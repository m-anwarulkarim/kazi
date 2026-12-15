package admin

import (
	"context"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/modules/finance"
	"time"
)

// ── Anomaly Alerts ──────────────────────────────────────────────────

const (
	defaultAnomalyAlertLimit = 100
	maxAnomalyAlertLimit     = 200
)

func (r *adminRepo) GetAnomalyAlerts(ctx context.Context, q AnomalyAlertQuery) ([]AnomalyAlert, error) {
	limit := q.Limit
	if limit <= 0 {
		limit = defaultAnomalyAlertLimit
	}
	if limit > maxAnomalyAlertLimit {
		limit = maxAnomalyAlertLimit
	}
	tx := r.db.WithContext(ctx).Order("created_at DESC").Limit(limit)
	if q.Acknowledged != nil {
		tx = tx.Where("is_acknowledged = ?", *q.Acknowledged)
	}
	if q.AlertType != "" {
		tx = tx.Where("alert_type = ?", q.AlertType)
	}
	var alerts []AnomalyAlert
	err := tx.Find(&alerts).Error
	return alerts, err
}

func (r *adminRepo) AcknowledgeAlert(ctx context.Context, id, userID uuid.UUID) error {
	now := time.Now().UTC()
	if err := r.db.WithContext(ctx).Model(&AnomalyAlert{}).Where("id = ?", id).Updates(map[string]interface{}{
		"is_acknowledged": true,
		"acknowledged_by": userID,
		"acknowledged_at": now,
	}).Error; err != nil {
		return err
	}
	// `status` mirrors is_acknowledged for readers of the raw column; it only exists once
	// migration 000221 is applied, and is_acknowledged stays the source of truth until then.
	logAdminErr("sync anomaly alert status", r.db.WithContext(ctx).
		Exec(`UPDATE anomaly_alerts SET status = 'acknowledged' WHERE id = ?`, id).Error)
	return nil
}

// ── Profitability ───────────────────────────────────────────────────

func (r *adminRepo) GetProfitabilitySummary(ctx context.Context, days int) (*ProfitabilitySummary, error) {
	if days < 1 {
		days = 30
	}
	if days > 3650 {
		days = 3650
	}
	since := time.Now().UTC().AddDate(0, 0, -days)
	s := &ProfitabilitySummary{}

	// 1. Delivered orders GMV, delivery fees, service fees, discounts, and count
	var ordAgg struct {
		TotalGMV          int64 `gorm:"column:total_gmv"`
		OrderCount        int   `gorm:"column:order_count"`
		AvgOrderValue     int64 `gorm:"column:avg_order_value"`
		TotalDeliveryFees int64 `gorm:"column:total_delivery_fees"`
		TotalServiceFees  int64 `gorm:"column:total_service_fees"`
		TotalDiscounts    int64 `gorm:"column:total_discounts"`
	}
	r.db.WithContext(ctx).Raw(`
		SELECT COALESCE(SUM(total_amount), 0)::bigint AS total_gmv,
		       COUNT(*)::int AS order_count,
		       CASE WHEN COUNT(*) > 0 THEN (COALESCE(SUM(total_amount), 0) / COUNT(*))::bigint ELSE 0::bigint END AS avg_order_value,
		       COALESCE(SUM(delivery_fee), 0)::bigint AS total_delivery_fees,
		       COALESCE(SUM(service_fee), 0)::bigint AS total_service_fees,
		       COALESCE(SUM(discount_amount), 0)::bigint AS total_discounts
		FROM orders
		WHERE status = 'delivered' AND created_at >= ?
	`, since).Scan(&ordAgg)

	s.TotalGMV = ordAgg.TotalGMV
	s.OrderCount = ordAgg.OrderCount
	s.AvgOrderValue = ordAgg.AvgOrderValue
	s.TotalDeliveryFees = ordAgg.TotalDeliveryFees
	s.TotalServiceFees = ordAgg.TotalServiceFees
	s.TotalDiscounts = ordAgg.TotalDiscounts

	// 2. Commission: prefer actual ledger entries per order, fallback to 15% of subtotal for delivered orders lacking a ledger row
	r.db.WithContext(ctx).Raw(`
		SELECT COALESCE(SUM(COALESCE(l.commission_amt, (o.subtotal * 15 / 100)::bigint)), 0)::bigint
		FROM orders o
		LEFT JOIN merchant_commission_ledger l ON l.order_id = o.id
		WHERE o.status = 'delivered' AND o.created_at >= ?
	`, since).Scan(&s.TotalCommission)
	nowUTC := time.Now().UTC()

	// 3. Merchant payouts (completed vs pending — settlement cashflow, separate from platform P&L)
	r.db.WithContext(ctx).Raw(`
		SELECT COALESCE(SUM(net_amount), 0)::bigint FROM merchant_payouts WHERE status = 'completed' AND created_at >= ?
	`, since).Scan(&s.TotalPayouts)
	r.db.WithContext(ctx).Raw(`
		SELECT COALESCE(SUM(net_amount), 0)::bigint FROM merchant_payouts WHERE status IN ('pending', 'processing', 'awaiting_second_approval') AND created_at >= ?
	`, since).Scan(&s.PendingPayouts)

	// 4. Refunds: approved refund_claims + directly refunded orders not already in approved refund_claims
	var claimRefunds, orderRefunds int64
	r.db.WithContext(ctx).Raw(`
		SELECT COALESCE(SUM(COALESCE(NULLIF(approved_amount, 0), requested_amount)), 0)::bigint
		FROM refund_claims
		WHERE status = 'approved' AND created_at >= ?
	`, since).Scan(&claimRefunds)
	r.db.WithContext(ctx).Raw(`
		SELECT COALESCE(SUM(total_amount), 0)::bigint
		FROM orders
		WHERE status = 'refunded' AND created_at >= ?
		  AND id NOT IN (SELECT order_id FROM refund_claims WHERE status = 'approved')
	`, since).Scan(&orderRefunds)
	s.TotalRefunds = claimRefunds + orderRefunds

	// 5. Reconciled Platform Net Revenue & Merchant Gross Payable
	// Real net earnings come from the finance journal (commission + service fee + the platform's share
	// of delivery fees - rider guarantee subsidies - platform-funded discounts), not from gross fees:
	// delivery fees mostly go to riders and refunds are already netted by reversal entries.
	if earned, err := finance.PlatformEarnings(ctx, r.db, since, nowUTC); err == nil {
		s.NetRevenue = earned
	} else {
		s.NetRevenue = s.TotalCommission + s.TotalServiceFees + s.TotalDeliveryFees - s.TotalDiscounts - s.TotalRefunds
	}
	s.MerchantGrossPayable = s.TotalGMV - s.TotalDeliveryFees - s.TotalServiceFees - s.TotalCommission
	if s.MerchantGrossPayable < 0 {
		s.MerchantGrossPayable = 0
	}
	if s.TotalGMV > 0 {
		s.ContributionMargin = float64(s.NetRevenue) / float64(s.TotalGMV) * 100
	}

	// 6. Real daily trend (up to last 14 days within selected window)
	chartDays := days
	if chartDays > 14 {
		chartDays = 14
	}
	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	trend := make([]ProfitabilityDayPoint, 0, chartDays)
	for i := chartDays - 1; i >= 0; i-- {
		dayStart := todayStart.AddDate(0, 0, -i)
		dayEnd := dayStart.AddDate(0, 0, 1)
		var row struct {
			GMV        int64 `gorm:"column:gmv"`
			NetRevenue int64 `gorm:"column:net_revenue"`
			Orders     int64 `gorm:"column:orders"`
		}
		r.db.WithContext(ctx).Raw(`
			SELECT COALESCE(SUM(o.total_amount), 0)::bigint AS gmv,
			       0::bigint AS net_revenue,
			       COUNT(*)::bigint AS orders
			FROM orders o
			WHERE o.status = 'delivered' AND o.created_at >= ? AND o.created_at < ?
		`, dayStart, dayEnd).Scan(&row)
		if earned, err := finance.PlatformEarnings(ctx, r.db, dayStart.UTC(), dayStart.UTC()); err == nil {
			row.NetRevenue = earned
		}

		trend = append(trend, ProfitabilityDayPoint{
			Date:       dayStart.Format("Jan 2"),
			GMV:        row.GMV,
			NetRevenue: row.NetRevenue,
			Orders:     row.Orders,
		})
	}
	s.DailyTrend = trend

	return s, nil
}
