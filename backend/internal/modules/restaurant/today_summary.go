package restaurant

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

// restoFixDhaka is Asia/Dhaka (UTC+6, no DST since 2009). A fixed zone avoids depending on the
// tzdata database being present in minimal containers.
var restoFixDhaka = time.FixedZone("Asia/Dhaka", 6*3600)

// TodaySummary is the merchant dashboard "today" card. Money is BDT (paisa / 100).
//
// Definitions (all "today" = the Asia/Dhaka calendar day):
//   - delivered_orders: orders with status 'delivered' whose delivered_at falls in today.
//   - cancelled_orders: status 'cancelled' whose cancelled_at (updated_at if NULL) falls in today.
//   - active_orders:    orders right now not in (delivered, cancelled, refunded); not day-bound.
//   - gross_sales_bdt:  sum of orders.subtotal (items only: no delivery/service fee, tax or tip)
//     of today's delivered orders.
//   - commission_bdt / net_earnings_bdt: as booked by finance.SettleDeliveredOrder into
//     merchant_commission_ledger (commission_amt / net_to_merchant). Delivered orders without a
//     ledger row yet (settlement pending) fall back to subtotal x merchants.commission_rate with
//     net = gross - commission.
type TodaySummary struct {
	Date            string  `json:"date"`
	DeliveredOrders int64   `json:"delivered_orders"`
	CancelledOrders int64   `json:"cancelled_orders"`
	ActiveOrders    int64   `json:"active_orders"`
	GrossSalesBDT   float64 `json:"gross_sales_bdt"`
	NetEarningsBDT  float64 `json:"net_earnings_bdt"`
	CommissionBDT   float64 `json:"commission_bdt"`
}

// restoFixDhakaDay returns the Dhaka calendar date string and the [start,end) UTC instants of the
// Dhaka day containing now.
func restoFixDhakaDay(now time.Time) (date string, start, end time.Time) {
	local := now.In(restoFixDhaka)
	startLocal := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, restoFixDhaka)
	return startLocal.Format("2006-01-02"), startLocal.UTC(), startLocal.AddDate(0, 0, 1).UTC()
}

func restoFixPaisaToBDT(p int64) float64 { return float64(p) / 100.0 }

// restoFixTodaySummary computes the summary for the Dhaka day containing now.
func restoFixTodaySummary(ctx context.Context, db *gorm.DB, merchantID uuid.UUID, now time.Time) (*TodaySummary, error) {
	date, start, end := restoFixDhakaDay(now)

	var delivered struct {
		Cnt        int64 `gorm:"column:cnt"`
		Gross      int64 `gorm:"column:gross"`
		Commission int64 `gorm:"column:commission"`
		Net        int64 `gorm:"column:net"`
	}
	if err := db.WithContext(ctx).Raw(`
		WITH d AS (
			SELECT o.subtotal, m.commission_rate, l.commission_amt, l.net_to_merchant
			FROM orders o
			JOIN merchants m ON m.id = o.merchant_id
			LEFT JOIN LATERAL (
				SELECT commission_amt, net_to_merchant
				FROM merchant_commission_ledger
				WHERE order_id = o.id
				ORDER BY created_at ASC
				LIMIT 1
			) l ON true
			WHERE o.merchant_id = ? AND o.status = 'delivered'
			  AND o.delivered_at >= ? AND o.delivered_at < ?
		)
		SELECT COUNT(*)::bigint AS cnt,
		       COALESCE(SUM(subtotal), 0)::bigint AS gross,
		       COALESCE(SUM(COALESCE(commission_amt, ROUND(subtotal * commission_rate / 100.0))), 0)::bigint AS commission,
		       COALESCE(SUM(COALESCE(net_to_merchant, subtotal - ROUND(subtotal * commission_rate / 100.0))), 0)::bigint AS net
		FROM d`, merchantID, start, end).Scan(&delivered).Error; err != nil {
		return nil, fmt.Errorf("today summary (delivered): %w", err)
	}

	var other struct {
		Cancelled int64 `gorm:"column:cancelled"`
		Active    int64 `gorm:"column:active"`
	}
	if err := db.WithContext(ctx).Raw(`
		SELECT COUNT(*) FILTER (WHERE status = 'cancelled'
		                          AND COALESCE(cancelled_at, updated_at) >= ?
		                          AND COALESCE(cancelled_at, updated_at) < ?)::bigint AS cancelled,
		       COUNT(*) FILTER (WHERE status NOT IN ('delivered','cancelled','refunded'))::bigint AS active
		FROM orders
		WHERE merchant_id = ?`, start, end, merchantID).Scan(&other).Error; err != nil {
		return nil, fmt.Errorf("today summary (cancelled/active): %w", err)
	}

	return &TodaySummary{
		Date:            date,
		DeliveredOrders: delivered.Cnt,
		CancelledOrders: other.Cancelled,
		ActiveOrders:    other.Active,
		GrossSalesBDT:   restoFixPaisaToBDT(delivered.Gross),
		NetEarningsBDT:  restoFixPaisaToBDT(delivered.Net),
		CommissionBDT:   restoFixPaisaToBDT(delivered.Commission),
	}, nil
}

func (s *restaurantService) GetTodaySummary(ctx context.Context, merchantID uuid.UUID) (*TodaySummary, error) {
	return restoFixTodaySummary(ctx, s.db, merchantID, time.Now())
}

func (s *restaurantService) ResolveMerchantAccess(ctx context.Context, userID uuid.UUID) (*MerchantAccess, error) {
	return restoFixResolveAccess(ctx, s.db, userID)
}

// GetTodaySummary serves GET /restaurants/my/today-summary for the owner and for manager/cashier
// staff. Kitchen staff (and unknown staff roles) are refused: earnings are financial data.
func (h *RestaurantHandler) GetTodaySummary(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, restoFixMsgUnauthorized)
		return
	}
	access, err := h.service.ResolveMerchantAccess(r.Context(), userID)
	if err != nil {
		restoFixFail(w, "today-summary resolve access", err, http.StatusInternalServerError)
		return
	}
	if access == nil {
		response.Error(w, http.StatusForbidden, restoFixMsgMerchantNotFound)
		return
	}
	switch access.Role {
	case restoFixRoleOwner, restoFixRoleManager, restoFixRoleCashier:
	default:
		restoFixCoded(w, http.StatusForbidden, "role_forbidden",
			"Your staff role cannot view earnings | আপনার স্টাফ ভূমিকায় আয়ের তথ্য দেখা যাবে না", nil)
		return
	}
	sum, err := h.service.GetTodaySummary(r.Context(), access.MerchantID)
	if err != nil {
		restoFixFail(w, "today-summary", err, http.StatusInternalServerError)
		return
	}
	response.Success(w, http.StatusOK, "Today's summary | আজকের সারসংক্ষেপ", sum)
}
