package finance

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// AccountBalance returns an account's balance in its natural direction (debit-normal accounts:
// debits - credits; the rest: credits - debits). owner==nil sums every owner (platform total).
// It only covers money booked through the journal (settlements made after the engine went live).
func AccountBalance(ctx context.Context, db *gorm.DB, acc Account, owner *uuid.UUID) (int64, error) {
	var net int64
	q := `SELECT COALESCE(SUM(CASE WHEN direction = 'D' THEN amount ELSE -amount END), 0)::bigint
	      FROM fin_journal_lines WHERE account = ?`
	args := []any{string(acc)}
	if owner != nil {
		q += ` AND owner_id = ?`
		args = append(args, *owner)
	}
	if err := db.WithContext(ctx).Raw(q, args...).Scan(&net).Error; err != nil {
		return 0, err
	}
	if debitNormal[acc] {
		return net, nil
	}
	return -net, nil
}

// MerchantPayable is what the platform owes the merchant for journal-settled orders.
func MerchantPayable(ctx context.Context, db *gorm.DB, merchantID uuid.UUID) (int64, error) {
	return AccountBalance(ctx, db, AccMerchantPayable, &merchantID)
}

// RiderJournalBalances is the journal view of a rider: earned-but-unpaid vs cash held for the platform.
type RiderJournalBalances struct {
	Payable       int64 // rider_payable: platform owes the rider
	CashLiability int64 // rider_cash_liability: rider owes the platform (COD / cash rides, net of deposits)
	Net           int64 // Payable - CashLiability (negative = rider owes the platform)
	Withdrawable  int64 // max(Net, 0)
}

func GetRiderJournalBalances(ctx context.Context, db *gorm.DB, driverID uuid.UUID) (*RiderJournalBalances, error) {
	p, err := AccountBalance(ctx, db, AccRiderPayable, &driverID)
	if err != nil {
		return nil, err
	}
	c, err := AccountBalance(ctx, db, AccRiderCashLiab, &driverID)
	if err != nil {
		return nil, err
	}
	b := &RiderJournalBalances{Payable: p, CashLiability: c, Net: p - c}
	if b.Net > 0 {
		b.Withdrawable = b.Net
	}
	return b, nil
}

// PnL is the platform's profit and loss over a date range (journal period_date, [from, to)).
type PnL struct {
	CommissionRevenue int64
	FeeRevenue        int64 // service fees + delivery-fee margin + adjustments
	PayoutFeeRevenue  int64
	Subsidy           int64 // rider guarantee shortfall
	PromoExpense      int64 // platform-funded discounts
	NetRevenue        int64 // revenue - subsidy - promo
	TaxPayable        int64 // VAT collected, owed to the authorities (not revenue)
}

func PlatformPnL(ctx context.Context, db *gorm.DB, from, to time.Time) (*PnL, error) {
	var rows []struct {
		Account string `gorm:"column:account"`
		Net     int64  `gorm:"column:net"`
	}
	if err := db.WithContext(ctx).Raw(`
		SELECT account, COALESCE(SUM(CASE WHEN direction = 'D' THEN amount ELSE -amount END), 0)::bigint AS net
		FROM fin_journal_lines
		WHERE period_date >= ? AND period_date < ?
		  AND account IN ('platform_revenue_commission','platform_revenue_fees','platform_revenue_payout_fees',
		                  'platform_subsidy','platform_promo_expense','tax_payable')
		GROUP BY account`, dateOf(from), dateOf(to)).Scan(&rows).Error; err != nil {
		return nil, err
	}
	p := &PnL{}
	for _, r := range rows {
		switch Account(r.Account) {
		case AccRevenueCommission:
			p.CommissionRevenue = -r.Net
		case AccRevenueFees:
			p.FeeRevenue = -r.Net
		case AccRevenuePayoutFees:
			p.PayoutFeeRevenue = -r.Net
		case AccSubsidy:
			p.Subsidy = r.Net
		case AccPromoExpense:
			p.PromoExpense = r.Net
		case AccTaxPayable:
			p.TaxPayable = -r.Net
		}
	}
	p.NetRevenue = p.CommissionRevenue + p.FeeRevenue + p.PayoutFeeRevenue - p.Subsidy - p.PromoExpense
	return p, nil
}

// RiderCashHeld is the cash a rider currently holds that belongs to the platform. It reads the
// legacy rider_cash_limits row (which the engine keeps in step), so it also covers history.
func RiderCashHeld(ctx context.Context, db *gorm.DB, driverID uuid.UUID) int64 {
	var held int64
	_ = db.WithContext(ctx).Raw(`SELECT COALESCE(collected_cash, 0)::bigint FROM rider_cash_limits WHERE rider_id = ?`, driverID).Scan(&held).Error
	if held < 0 {
		return 0
	}
	return held
}

// RiderWithdrawable is the amount a rider may cash out: lifetime earnings minus cash requested or
// paid out minus the cash they are still holding for the platform (netting).
type RiderWithdrawable struct {
	TotalEarnings int64
	Pending       int64
	Completed     int64
	CashHeld      int64
	Available     int64
}

func GetRiderWithdrawable(ctx context.Context, db *gorm.DB, driverID uuid.UUID) (*RiderWithdrawable, error) {
	var w RiderWithdrawable
	if err := db.WithContext(ctx).Raw(`SELECT COALESCE(total_earnings,0)::bigint FROM drivers WHERE id = ?`, driverID).Scan(&w.TotalEarnings).Error; err != nil {
		return nil, err
	}
	if err := db.WithContext(ctx).Raw(`
		SELECT COALESCE(SUM(amount) FILTER (WHERE status IN ('pending','processing','awaiting_second_approval')), 0)::bigint,
		       COALESCE(SUM(amount) FILTER (WHERE status = 'completed'), 0)::bigint
		FROM driver_cashout_requests WHERE driver_id = ?`, driverID).Row().Scan(&w.Pending, &w.Completed); err != nil {
		return nil, err
	}
	w.CashHeld = RiderCashHeld(ctx, db, driverID)
	w.Available = w.TotalEarnings - w.Pending - w.Completed - w.CashHeld
	if w.Available < 0 {
		w.Available = 0
	}
	return &w, nil
}
