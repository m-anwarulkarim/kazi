package finance

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type StatementPayout struct {
	ID        uuid.UUID  `json:"id" gorm:"column:id"`
	Amount    int64      `json:"amount" gorm:"column:amount"`
	Fee       int64      `json:"fee" gorm:"column:fee"`
	Net       int64      `json:"net_amount" gorm:"column:net"`
	Method    string     `json:"method" gorm:"column:method"`
	Status    string     `json:"status" gorm:"column:status"`
	CreatedAt time.Time  `json:"created_at" gorm:"column:created_at"`
	SettledAt *time.Time `json:"settled_at,omitempty" gorm:"column:settled_at"`
}

type MerchantStatementItem struct {
	OrderID        uuid.UUID `json:"order_id" gorm:"column:order_id"`
	OrderNumber    string    `json:"order_number" gorm:"column:order_number"`
	At             time.Time `json:"at" gorm:"column:at"`
	Sales          int64     `json:"sales" gorm:"column:sales"`
	CommissionRate float64   `json:"commission_rate" gorm:"column:commission_rate"`
	Commission     int64     `json:"commission" gorm:"column:commission"`
	VAT            int64     `json:"vat" gorm:"column:vat"`
	Net            int64     `json:"net" gorm:"column:net"`
}

// MerchantStatement is the itemised settlement statement for a date range [From, To).
// VAT is the order tax collected on the platform's behalf; it is shown for transparency and is
// never part of the merchant's net.
type MerchantStatement struct {
	From            time.Time               `json:"from"`
	To              time.Time               `json:"to"`
	Orders          int                     `json:"orders"`
	Items           []MerchantStatementItem `json:"items"`
	TotalSales      int64                   `json:"total_sales"`
	TotalCommission int64                   `json:"total_commission"`
	TotalVAT        int64                   `json:"total_vat"`
	TotalNet        int64                   `json:"total_net"`
	Adjustments     int64                   `json:"adjustments"` // refund reversals booked in the period (negative)
	Payouts         []StatementPayout       `json:"payouts"`
	PayoutsTotal    int64                   `json:"payouts_total"`
	PayoutFees      int64                   `json:"payout_fees"`
	OpeningBalance  int64                   `json:"opening_balance"`
	ClosingBalance  int64                   `json:"closing_balance"`
}

func merchantBalanceAt(ctx context.Context, db *gorm.DB, merchantID uuid.UUID, at time.Time) (int64, error) {
	var earned, out int64
	if err := db.WithContext(ctx).Raw(`
		SELECT COALESCE(SUM(net_to_merchant), 0)::bigint FROM merchant_commission_ledger
		WHERE merchant_id = ? AND created_at < ?`, merchantID, at).Scan(&earned).Error; err != nil {
		return 0, err
	}
	if err := db.WithContext(ctx).Raw(`
		SELECT COALESCE(SUM(amount), 0)::bigint FROM merchant_payouts
		WHERE merchant_id = ? AND created_at < ? AND status IN (`+HeldOrDoneStatusesSQL+`)`, merchantID, at).Scan(&out).Error; err != nil {
		return 0, err
	}
	return earned - out, nil
}

func GetMerchantStatement(ctx context.Context, db *gorm.DB, merchantID uuid.UUID, from, to time.Time) (*MerchantStatement, error) {
	st := &MerchantStatement{From: from, To: to, Items: []MerchantStatementItem{}, Payouts: []StatementPayout{}}

	if err := db.WithContext(ctx).Raw(`
		SELECT l.order_id, COALESCE(o.order_number, '') AS order_number, l.created_at AS at,
		       l.order_total AS sales, l.commission_rate, l.commission_amt AS commission,
		       COALESCE(o.tax_amount, 0)::bigint AS vat, l.net_to_merchant AS net
		FROM merchant_commission_ledger l
		LEFT JOIN orders o ON o.id = l.order_id
		WHERE l.merchant_id = ? AND l.created_at >= ? AND l.created_at < ?
		ORDER BY l.created_at ASC
		LIMIT 5000`, merchantID, from, to).Scan(&st.Items).Error; err != nil {
		return nil, err
	}
	for _, it := range st.Items {
		st.TotalSales += it.Sales
		st.TotalCommission += it.Commission
		st.TotalVAT += it.VAT
		st.TotalNet += it.Net
	}
	st.Orders = len(st.Items)

	_ = db.WithContext(ctx).Raw(`
		SELECT COALESCE(SUM(CASE WHEN l.direction = 'D' THEN l.amount ELSE -l.amount END), 0)::bigint
		FROM fin_journal_lines l JOIN fin_journal_entries e ON e.id = l.entry_id
		WHERE l.account = 'merchant_payable' AND l.owner_id = ? AND e.reverses_entry_id IS NOT NULL
		  AND e.entry_type NOT LIKE 'payout%' AND e.created_at >= ? AND e.created_at < ?`,
		merchantID, from, to).Scan(&st.Adjustments).Error
	st.Adjustments = -st.Adjustments

	if err := db.WithContext(ctx).Raw(`
		SELECT id, amount, fee, net_amount AS net, method, status, created_at, settled_at
		FROM merchant_payouts
		WHERE merchant_id = ? AND created_at >= ? AND created_at < ?
		ORDER BY created_at ASC`, merchantID, from, to).Scan(&st.Payouts).Error; err != nil {
		return nil, err
	}
	for _, p := range st.Payouts {
		if p.Status == StatusCompleted {
			st.PayoutsTotal += p.Amount
			st.PayoutFees += p.Fee
		}
	}

	var err error
	if st.OpeningBalance, err = merchantBalanceAt(ctx, db, merchantID, from); err != nil {
		return nil, err
	}
	if st.ClosingBalance, err = merchantBalanceAt(ctx, db, merchantID, to); err != nil {
		return nil, err
	}
	return st, nil
}

type RiderStatementLine struct {
	Type   string `json:"type" gorm:"column:type"`
	Count  int64  `json:"count" gorm:"column:cnt"`
	Amount int64  `json:"amount" gorm:"column:amount"`
}

// RiderStatement breaks a date range [From, To) into delivery pay, tips, incentives and
// adjustments, shows what was paid out and the cash still netted against earnings.
type RiderStatement struct {
	From           time.Time            `json:"from"`
	To             time.Time            `json:"to"`
	Lines          []RiderStatementLine `json:"lines"`
	Deliveries     int64                `json:"deliveries"`
	TotalEarned    int64                `json:"total_earned"`
	GuaranteeTopup int64                `json:"guarantee_topup"` // part of delivery pay funded by the platform minimum
	CashHeld       int64                `json:"cash_held"`
	CashNetted     int64                `json:"cash_netted"`
	DepositNeeded  int64                `json:"deposit_required"`
	Payouts        []StatementPayout    `json:"payouts"`
	PayoutsTotal   int64                `json:"payouts_total"`
	PayoutFees     int64                `json:"payout_fees"`
	OpeningBalance int64                `json:"opening_balance"`
	ClosingBalance int64                `json:"closing_balance"`
}

func riderBalanceAt(ctx context.Context, db *gorm.DB, driverID uuid.UUID, at time.Time) (int64, error) {
	var earned, out int64
	if err := db.WithContext(ctx).Raw(`
		SELECT COALESCE(SUM(amount), 0)::bigint FROM driver_earnings WHERE driver_id = ? AND created_at < ?`,
		driverID, at).Scan(&earned).Error; err != nil {
		return 0, err
	}
	if err := db.WithContext(ctx).Raw(`
		SELECT COALESCE(SUM(amount), 0)::bigint FROM driver_cashout_requests
		WHERE driver_id = ? AND created_at < ? AND status IN (`+HeldOrDoneStatusesSQL+`)`, driverID, at).Scan(&out).Error; err != nil {
		return 0, err
	}
	return earned - out, nil
}

func GetRiderStatement(ctx context.Context, db *gorm.DB, driverID uuid.UUID, from, to time.Time) (*RiderStatement, error) {
	st := &RiderStatement{From: from, To: to, Lines: []RiderStatementLine{}, Payouts: []StatementPayout{}}

	if err := db.WithContext(ctx).Raw(`
		SELECT COALESCE(type, 'other') AS type, COUNT(*)::bigint AS cnt, COALESCE(SUM(amount), 0)::bigint AS amount
		FROM driver_earnings
		WHERE driver_id = ? AND created_at >= ? AND created_at < ?
		GROUP BY COALESCE(type, 'other') ORDER BY 3 DESC`, driverID, from, to).Scan(&st.Lines).Error; err != nil {
		return nil, err
	}
	for _, l := range st.Lines {
		st.TotalEarned += l.Amount
		if l.Type == "delivery" {
			st.Deliveries = l.Count
		}
	}

	_ = db.WithContext(ctx).Raw(`
		SELECT COALESCE(SUM(CASE WHEN l.direction = 'D' THEN l.amount ELSE -l.amount END), 0)::bigint
		FROM fin_journal_lines l JOIN orders o ON o.id = l.order_id
		WHERE l.account = 'platform_subsidy' AND o.driver_id = ?
		  AND l.period_date >= ?::date AND l.period_date < ?::date`, driverID, from, to).Scan(&st.GuaranteeTopup).Error

	if err := db.WithContext(ctx).Raw(`
		SELECT id, amount, fee, (amount - fee) AS net, method, status, created_at, processed_at AS settled_at
		FROM driver_cashout_requests
		WHERE driver_id = ? AND created_at >= ? AND created_at < ?
		ORDER BY created_at ASC`, driverID, from, to).Scan(&st.Payouts).Error; err != nil {
		return nil, err
	}
	for _, p := range st.Payouts {
		if p.Status == StatusCompleted {
			st.PayoutsTotal += p.Amount
			st.PayoutFees += p.Fee
		}
	}

	if b, err := GetRiderBalances(ctx, db, driverID); err == nil {
		st.CashHeld, st.CashNetted, st.DepositNeeded = b.CashHeld, b.CashNetted, b.DepositNeeded
	}

	var err error
	if st.OpeningBalance, err = riderBalanceAt(ctx, db, driverID, from); err != nil {
		return nil, err
	}
	if st.ClosingBalance, err = riderBalanceAt(ctx, db, driverID, to); err != nil {
		return nil, err
	}
	return st, nil
}

// ParseStatementRange reads from/to (YYYY-MM-DD, Bangladesh time) and returns [from, to) in UTC.
// The default is the last 7 days, and the range is capped at 366 days.
func ParseStatementRange(fromStr, toStr string, now time.Time) (time.Time, time.Time) {
	day := func(s string) (time.Time, bool) {
		t, err := time.ParseInLocation("2006-01-02", s, bst)
		return t, err == nil
	}
	n := now.In(bst)
	todayStart := time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, bst)
	to := todayStart.AddDate(0, 0, 1)
	if t, ok := day(toStr); ok {
		to = t.AddDate(0, 0, 1)
	}
	from := to.AddDate(0, 0, -7)
	if t, ok := day(fromStr); ok {
		from = t
	}
	if !from.Before(to) {
		from = to.AddDate(0, 0, -1)
	}
	if to.Sub(from) > 366*24*time.Hour {
		from = to.AddDate(0, 0, -366)
	}
	return from.UTC(), to.UTC()
}
