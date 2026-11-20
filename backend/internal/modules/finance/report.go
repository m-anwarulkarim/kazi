package finance

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Report is the admin profit-and-loss view built purely from the journal (paisa, UTC period dates,
// [From, To)). Journal figures cover settlements booked since the engine went live.
type Report struct {
	From  string `json:"from"`
	To    string `json:"to"`
	Group string `json:"group"`

	GrossOrderValue   int64 `json:"gross_order_value"`
	TakeRateBP        int64 `json:"take_rate_bp"` // net revenue / GOV, basis points
	CommissionRevenue int64 `json:"commission_revenue"`
	CommissionFood    int64 `json:"commission_food"`
	CommissionRide    int64 `json:"commission_ride"`
	CommissionParcel  int64 `json:"commission_parcel"`
	FeeRevenue        int64 `json:"fee_revenue"`
	ServiceFee        int64 `json:"service_fee"`
	DeliveryShare     int64 `json:"delivery_share"`
	OtherFees         int64 `json:"other_fees"`
	PayoutFeeRevenue  int64 `json:"payout_fee_revenue"`
	Subsidy           int64 `json:"subsidy"`
	PromoExpense      int64 `json:"promo_expense"`
	Refunds           int64 `json:"refunds"`
	TaxPayable        int64 `json:"tax_payable"`
	NetRevenue        int64 `json:"net_revenue"`

	Settlements int64 `json:"settlements"`
	Reversals   int64 `json:"reversals"`

	Series      []SeriesPoint  `json:"series"`
	ByMerchant  []BreakdownRow `json:"by_merchant"`
	ByZone      []BreakdownRow `json:"by_zone"`
	ByVehicle   []BreakdownRow `json:"by_vehicle"`
	Liabilities Liabilities    `json:"liabilities"`
}

type SeriesPoint struct {
	Period      string `json:"period"`
	GOV         int64  `json:"gov"`
	Commission  int64  `json:"commission"`
	Fees        int64  `json:"fees"`
	Subsidy     int64  `json:"subsidy"`
	Promo       int64  `json:"promo"`
	NetRevenue  int64  `json:"net_revenue"`
	Settlements int64  `json:"settlements"`
}

type BreakdownRow struct {
	Key        string `json:"key"`
	Label      string `json:"label"`
	Orders     int64  `json:"orders"`
	GOV        int64  `json:"gov"`
	Commission int64  `json:"commission"`
	Fees       int64  `json:"fees"`
	NetRevenue int64  `json:"net_revenue"`
}

// Liabilities are point-in-time balances (all journal history) plus payouts still in flight.
type Liabilities struct {
	MerchantPayable      int64 `json:"merchant_payable"`
	RiderPayable         int64 `json:"rider_payable"`
	RiderCashLiability   int64 `json:"rider_cash_liability"` // cash riders hold that belongs to the platform
	TipPayable           int64 `json:"tip_payable"`
	TaxPayable           int64 `json:"tax_payable"`
	PayoutsInFlight      int64 `json:"payouts_in_flight"`
	MerchantPayoutsInFly int64 `json:"merchant_payouts_in_flight"`
	RiderCashoutsInFly   int64 `json:"rider_cashouts_in_flight"`
}

func ParseGroup(g string) string {
	switch g {
	case "week", "month":
		return g
	}
	return "day"
}

func groupExpr(group string) string {
	switch group {
	case "week":
		return "date_trunc('week', period_date::timestamp)::date"
	case "month":
		return "date_trunc('month', period_date::timestamp)::date"
	}
	return "period_date"
}

// netByEntry is a CTE that turns each journal entry into signed business figures. A reversal entry
// carries the mirrored (negated) figures, so summing entries nets refunds out automatically.
const netByEntry = `
	SELECT e.id AS entry_id, e.entry_type, e.period_date, e.order_id, e.ride_id, e.parcel_id,
	       COALESCE(SUM(CASE WHEN l.line_type LIKE 'payment%' AND l.direction = 'D' THEN l.amount
	                         WHEN l.line_type LIKE 'reversal_payment%' AND l.direction = 'C' THEN -l.amount
	                         ELSE 0 END), 0)::bigint AS gov,
	       COALESCE(SUM(CASE WHEN l.account = 'platform_revenue_commission' THEN (CASE WHEN l.direction='C' THEN l.amount ELSE -l.amount END) ELSE 0 END), 0)::bigint AS commission,
	       COALESCE(SUM(CASE WHEN l.account = 'platform_revenue_fees' THEN (CASE WHEN l.direction='C' THEN l.amount ELSE -l.amount END) ELSE 0 END), 0)::bigint AS fees,
	       COALESCE(SUM(CASE WHEN l.account = 'platform_revenue_payout_fees' THEN (CASE WHEN l.direction='C' THEN l.amount ELSE -l.amount END) ELSE 0 END), 0)::bigint AS payout_fees,
	       COALESCE(SUM(CASE WHEN l.account = 'platform_subsidy' THEN (CASE WHEN l.direction='D' THEN l.amount ELSE -l.amount END) ELSE 0 END), 0)::bigint AS subsidy,
	       COALESCE(SUM(CASE WHEN l.account = 'platform_promo_expense' THEN (CASE WHEN l.direction='D' THEN l.amount ELSE -l.amount END) ELSE 0 END), 0)::bigint AS promo,
	       COALESCE(SUM(CASE WHEN l.account = 'refunds' THEN (CASE WHEN l.direction='D' THEN l.amount ELSE -l.amount END) ELSE 0 END), 0)::bigint AS refunds,
	       COALESCE(SUM(CASE WHEN l.account = 'tax_payable' THEN (CASE WHEN l.direction='C' THEN l.amount ELSE -l.amount END) ELSE 0 END), 0)::bigint AS tax,
	       COALESCE(SUM(CASE WHEN l.line_type IN ('commission','reversal_commission') THEN (CASE WHEN l.direction='C' THEN l.amount ELSE -l.amount END) ELSE 0 END), 0)::bigint AS commission_food,
	       COALESCE(SUM(CASE WHEN l.line_type IN ('ride_commission','reversal_ride_commission') THEN (CASE WHEN l.direction='C' THEN l.amount ELSE -l.amount END) ELSE 0 END), 0)::bigint AS commission_ride,
	       COALESCE(SUM(CASE WHEN l.line_type IN ('parcel_commission','reversal_parcel_commission') THEN (CASE WHEN l.direction='C' THEN l.amount ELSE -l.amount END) ELSE 0 END), 0)::bigint AS commission_parcel,
	       COALESCE(SUM(CASE WHEN l.line_type IN ('service_fee','reversal_service_fee') THEN (CASE WHEN l.direction='C' THEN l.amount ELSE -l.amount END) ELSE 0 END), 0)::bigint AS service_fee,
	       COALESCE(SUM(CASE WHEN l.line_type IN ('delivery_margin','reversal_delivery_margin') THEN (CASE WHEN l.direction='C' THEN l.amount ELSE -l.amount END) ELSE 0 END), 0)::bigint AS delivery_margin,
	       (CASE WHEN e.entry_type LIKE '%settlement' THEN 1 WHEN e.entry_type = 'reversal' THEN -1 ELSE 0 END) AS settle_sign
	FROM fin_journal_entries e
	JOIN fin_journal_lines l ON l.entry_id = e.id AND l.period_date = e.period_date
	WHERE e.period_date >= @from AND e.period_date < @to
	GROUP BY e.id, e.entry_type, e.period_date, e.order_id, e.ride_id, e.parcel_id`

// BuildReport computes the full admin P&L for [from, to) grouped by day, week or month.
func BuildReport(ctx context.Context, db *gorm.DB, from, to time.Time, group string) (*Report, error) {
	group = ParseGroup(group)
	from, to = dateOf(from), dateOf(to)
	if !to.After(from) {
		return nil, errors.New("finance: 'to' must be after 'from'")
	}
	if to.Sub(from) > 800*24*time.Hour {
		return nil, errors.New("finance: report range too large (max ~2 years)")
	}
	rep := &Report{From: from.Format("2006-01-02"), To: to.Format("2006-01-02"), Group: group}
	args := map[string]any{"from": from, "to": to}

	// Totals
	var tot struct {
		GOV, Commission, Fees, PayoutFees, Subsidy, Promo, Refunds, Tax              int64
		CommissionFood, CommissionRide, CommissionParcel, ServiceFee, DeliveryMargin int64
		Settlements, Reversals                                                       int64
	}
	if err := db.WithContext(ctx).Raw(`
		WITH n AS (`+netByEntry+`)
		SELECT COALESCE(SUM(gov),0) AS gov, COALESCE(SUM(commission),0) AS commission, COALESCE(SUM(fees),0) AS fees,
		       COALESCE(SUM(payout_fees),0) AS payout_fees, COALESCE(SUM(subsidy),0) AS subsidy, COALESCE(SUM(promo),0) AS promo,
		       COALESCE(SUM(refunds),0) AS refunds, COALESCE(SUM(tax),0) AS tax,
		       COALESCE(SUM(commission_food),0) AS commission_food, COALESCE(SUM(commission_ride),0) AS commission_ride,
		       COALESCE(SUM(commission_parcel),0) AS commission_parcel, COALESCE(SUM(service_fee),0) AS service_fee,
		       COALESCE(SUM(delivery_margin),0) AS delivery_margin,
		       COALESCE(SUM(CASE WHEN settle_sign = 1 THEN 1 ELSE 0 END),0) AS settlements,
		       COALESCE(SUM(CASE WHEN settle_sign = -1 THEN 1 ELSE 0 END),0) AS reversals
		FROM n`, args).Row().Scan(&tot.GOV, &tot.Commission, &tot.Fees, &tot.PayoutFees, &tot.Subsidy, &tot.Promo, &tot.Refunds, &tot.Tax,
		&tot.CommissionFood, &tot.CommissionRide, &tot.CommissionParcel, &tot.ServiceFee, &tot.DeliveryMargin,
		&tot.Settlements, &tot.Reversals); err != nil {
		return nil, err
	}
	rep.GrossOrderValue = tot.GOV
	rep.CommissionRevenue, rep.CommissionFood, rep.CommissionRide, rep.CommissionParcel = tot.Commission, tot.CommissionFood, tot.CommissionRide, tot.CommissionParcel
	rep.FeeRevenue, rep.ServiceFee, rep.DeliveryShare = tot.Fees, tot.ServiceFee, tot.DeliveryMargin
	rep.OtherFees = tot.Fees - tot.ServiceFee - tot.DeliveryMargin
	rep.PayoutFeeRevenue = tot.PayoutFees
	rep.Subsidy, rep.PromoExpense, rep.Refunds, rep.TaxPayable = tot.Subsidy, tot.Promo, tot.Refunds, tot.Tax
	rep.NetRevenue = tot.Commission + tot.Fees + tot.PayoutFees - tot.Subsidy - tot.Promo
	if tot.GOV > 0 {
		rep.TakeRateBP = rep.NetRevenue * 10000 / tot.GOV
	}
	rep.Settlements, rep.Reversals = tot.Settlements, tot.Reversals

	// Time series
	var series []SeriesPoint
	rows, err := db.WithContext(ctx).Raw(`
		WITH n AS (`+netByEntry+`)
		SELECT (`+groupExpr(group)+`)::text AS period,
		       COALESCE(SUM(gov),0)::bigint, COALESCE(SUM(commission),0)::bigint, COALESCE(SUM(fees + payout_fees),0)::bigint,
		       COALESCE(SUM(subsidy),0)::bigint, COALESCE(SUM(promo),0)::bigint,
		       COALESCE(SUM(commission + fees + payout_fees - subsidy - promo),0)::bigint,
		       COALESCE(SUM(CASE WHEN settle_sign = 1 THEN 1 ELSE 0 END),0)::bigint
		FROM n GROUP BY 1 ORDER BY 1`, args).Rows()
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var p SeriesPoint
		if err := rows.Scan(&p.Period, &p.GOV, &p.Commission, &p.Fees, &p.Subsidy, &p.Promo, &p.NetRevenue, &p.Settlements); err != nil {
			rows.Close()
			return nil, err
		}
		series = append(series, p)
	}
	rows.Close()
	if series == nil {
		series = []SeriesPoint{}
	}
	rep.Series = series

	if rep.ByMerchant, err = breakdown(ctx, db, args, `
		WITH n AS (`+netByEntry+`),
		owner AS (
			SELECT DISTINCT ON (entry_id) entry_id, owner_id
			FROM fin_journal_lines
			WHERE account = 'merchant_payable' AND line_type IN ('merchant_net','reversal_merchant_net')
			  AND period_date >= @from AND period_date < @to AND owner_id IS NOT NULL
			ORDER BY entry_id, (line_type = 'merchant_net') DESC
		)
		SELECT o.owner_id::text AS key, COALESCE(m.business_name, '') AS label,
		       COALESCE(SUM(settle_sign),0)::bigint AS orders, COALESCE(SUM(gov),0)::bigint, COALESCE(SUM(commission),0)::bigint,
		       COALESCE(SUM(fees),0)::bigint, COALESCE(SUM(commission + fees - subsidy - promo),0)::bigint
		FROM n JOIN owner o ON o.entry_id = n.entry_id
		LEFT JOIN merchants m ON m.id = o.owner_id
		GROUP BY o.owner_id, m.business_name ORDER BY 4 DESC LIMIT 50`); err != nil {
		return nil, err
	}
	if rep.ByZone, err = breakdown(ctx, db, args, `
		WITH n AS (`+netByEntry+`),
		owner AS (
			SELECT DISTINCT ON (entry_id) entry_id, owner_id
			FROM fin_journal_lines
			WHERE account = 'merchant_payable' AND line_type IN ('merchant_net','reversal_merchant_net')
			  AND period_date >= @from AND period_date < @to AND owner_id IS NOT NULL
			ORDER BY entry_id, (line_type = 'merchant_net') DESC
		)
		SELECT COALESCE(m.zone_id::text, 'none') AS key, COALESCE(z.name, 'No zone') AS label,
		       COALESCE(SUM(settle_sign),0)::bigint, COALESCE(SUM(gov),0)::bigint, COALESCE(SUM(commission),0)::bigint,
		       COALESCE(SUM(fees),0)::bigint, COALESCE(SUM(commission + fees - subsidy - promo),0)::bigint
		FROM n JOIN owner o ON o.entry_id = n.entry_id
		LEFT JOIN merchants m ON m.id = o.owner_id
		LEFT JOIN zones z ON z.id = m.zone_id
		GROUP BY m.zone_id, z.name ORDER BY 4 DESC LIMIT 50`); err != nil {
		return nil, err
	}
	if rep.ByVehicle, err = breakdown(ctx, db, args, `
		WITH n AS (`+netByEntry+`)
		SELECT COALESCE(NULLIF(rt.vehicle_type, ''), 'unknown') AS key, COALESCE(NULLIF(rt.vehicle_type, ''), 'unknown') AS label,
		       COALESCE(SUM(settle_sign),0)::bigint, COALESCE(SUM(gov),0)::bigint, COALESCE(SUM(commission),0)::bigint,
		       COALESCE(SUM(fees),0)::bigint, COALESCE(SUM(commission + fees - subsidy - promo),0)::bigint
		FROM n JOIN ride_trips rt ON rt.id = n.ride_id
		GROUP BY 1 ORDER BY 4 DESC LIMIT 50`); err != nil {
		return nil, err
	}

	rep.Liabilities, err = BuildLiabilities(ctx, db)
	if err != nil {
		return nil, err
	}
	return rep, nil
}

func breakdown(ctx context.Context, db *gorm.DB, args map[string]any, q string) ([]BreakdownRow, error) {
	out := []BreakdownRow{}
	rows, err := db.WithContext(ctx).Raw(q, args).Rows()
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var b BreakdownRow
		if err := rows.Scan(&b.Key, &b.Label, &b.Orders, &b.GOV, &b.Commission, &b.Fees, &b.NetRevenue); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

// BuildLiabilities reads current balances for every payable account plus payouts in flight.
func BuildLiabilities(ctx context.Context, db *gorm.DB) (Liabilities, error) {
	var l Liabilities
	var err error
	if l.MerchantPayable, err = AccountBalance(ctx, db, AccMerchantPayable, nil); err != nil {
		return l, err
	}
	if l.RiderPayable, err = AccountBalance(ctx, db, AccRiderPayable, nil); err != nil {
		return l, err
	}
	if l.RiderCashLiability, err = AccountBalance(ctx, db, AccRiderCashLiab, nil); err != nil {
		return l, err
	}
	if l.TipPayable, err = AccountBalance(ctx, db, AccTipPayable, nil); err != nil {
		return l, err
	}
	if l.TaxPayable, err = AccountBalance(ctx, db, AccTaxPayable, nil); err != nil {
		return l, err
	}
	_ = db.WithContext(ctx).Raw(`SELECT COALESCE(SUM(amount),0)::bigint FROM merchant_payouts WHERE status IN ('pending','processing')`).Scan(&l.MerchantPayoutsInFly).Error
	_ = db.WithContext(ctx).Raw(`SELECT COALESCE(SUM(amount),0)::bigint FROM driver_cashout_requests WHERE status IN ('pending','processing')`).Scan(&l.RiderCashoutsInFly).Error
	l.PayoutsInFlight = l.MerchantPayoutsInFly + l.RiderCashoutsInFly
	return l, nil
}

// ---- Per-order breakdown (worked example) ----

type JournalLineView struct {
	Account   string     `json:"account"`
	OwnerID   *uuid.UUID `json:"owner_id,omitempty"`
	Direction string     `json:"direction"`
	Amount    int64      `json:"amount"`
	LineType  string     `json:"line_type"`
}

type JournalEntryView struct {
	ID        uuid.UUID         `json:"id"`
	Type      string            `json:"type"`
	Memo      string            `json:"memo"`
	CreatedAt time.Time         `json:"created_at"`
	Total     int64             `json:"total"`
	Reverses  *uuid.UUID        `json:"reverses_entry_id,omitempty"`
	Lines     []JournalLineView `json:"lines"`
}

// Worked is the plain-language split of one order/ride/parcel, summed over its entries (so a refund shows net).
type Worked struct {
	CustomerPaid int64 `json:"customer_paid"`
	MerchantNet  int64 `json:"merchant_net"`
	RiderPay     int64 `json:"rider_pay"`
	RiderTip     int64 `json:"rider_tip"`
	Commission   int64 `json:"commission"`
	ServiceFee   int64 `json:"service_fee"`
	DeliveryFee  int64 `json:"delivery_margin"`
	Tax          int64 `json:"tax"`
	Subsidy      int64 `json:"subsidy"`
	Promo        int64 `json:"promo"`
	PlatformNet  int64 `json:"platform_net"`
}

type EntityJournal struct {
	Kind      string             `json:"kind"`
	ID        uuid.UUID          `json:"id"`
	Reference string             `json:"reference"`
	Entries   []JournalEntryView `json:"entries"`
	Worked    Worked             `json:"worked"`
	Settled   bool               `json:"settled"`
}

var ErrUnknownKind = errors.New("finance: kind must be order, ride or parcel")

// EntityJournalFor returns the journal entries and a worked breakdown for one order, ride or parcel.
func EntityJournalFor(ctx context.Context, db *gorm.DB, kind string, id uuid.UUID) (*EntityJournal, error) {
	var col, refQ string
	switch kind {
	case "order":
		col, refQ = "order_id", `SELECT order_number FROM orders WHERE id = ?`
	case "ride":
		col, refQ = "ride_id", `SELECT id::text FROM ride_trips WHERE id = ?`
	case "parcel":
		col, refQ = "parcel_id", `SELECT tracking_code FROM parcel_orders WHERE id = ?`
	default:
		return nil, ErrUnknownKind
	}
	out := &EntityJournal{Kind: kind, ID: id, Entries: []JournalEntryView{}}
	_ = db.WithContext(ctx).Raw(refQ, id).Scan(&out.Reference).Error

	var entries []struct {
		ID        uuid.UUID  `gorm:"column:id"`
		Type      string     `gorm:"column:entry_type"`
		Memo      string     `gorm:"column:memo"`
		CreatedAt time.Time  `gorm:"column:created_at"`
		Total     int64      `gorm:"column:total_amount"`
		Reverses  *uuid.UUID `gorm:"column:reverses_entry_id"`
	}
	if err := db.WithContext(ctx).Raw(
		fmt.Sprintf(`SELECT id, entry_type, COALESCE(memo,'') AS memo, created_at, total_amount, reverses_entry_id
		             FROM fin_journal_entries WHERE %s = ? ORDER BY created_at, id`, col), id).Scan(&entries).Error; err != nil {
		return nil, err
	}
	for _, e := range entries {
		v := JournalEntryView{ID: e.ID, Type: e.Type, Memo: e.Memo, CreatedAt: e.CreatedAt, Total: e.Total, Reverses: e.Reverses, Lines: []JournalLineView{}}
		if err := db.WithContext(ctx).Raw(`
			SELECT account, owner_id, direction, amount, line_type
			FROM fin_journal_lines WHERE entry_id = ? ORDER BY direction DESC, amount DESC`, e.ID).Scan(&v.Lines).Error; err != nil {
			return nil, err
		}
		out.Entries = append(out.Entries, v)
		if e.Type != "reversal" {
			out.Settled = true
		}
	}
	out.Worked = workedFrom(out.Entries)
	return out, nil
}

// workedFrom sums credit-positive amounts by purpose over all entries; reversal entries are mirrored
// already (debits and credits swapped), so plain signed summation nets refunds out.
func workedFrom(entries []JournalEntryView) Worked {
	var w Worked
	for _, e := range entries {
		for _, l := range e.Lines {
			cr := l.Amount
			if l.Direction == DirDebit {
				cr = -cr
			}
			switch {
			case strings.HasPrefix(l.LineType, "payment") || strings.HasPrefix(l.LineType, "reversal_payment"):
				w.CustomerPaid += -cr
			case l.Account == string(AccMerchantPayable):
				w.MerchantNet += cr
			case l.Account == string(AccRiderPayable) && (l.LineType == "tip" || l.LineType == "reversal_tip"):
				w.RiderTip += cr
			case l.Account == string(AccRiderPayable):
				w.RiderPay += cr
			case l.Account == string(AccRevenueCommission):
				w.Commission += cr
			case l.LineType == "service_fee" || l.LineType == "reversal_service_fee":
				w.ServiceFee += cr
			case l.LineType == "delivery_margin" || l.LineType == "reversal_delivery_margin":
				w.DeliveryFee += cr
			case l.Account == string(AccTaxPayable):
				w.Tax += cr
			case l.Account == string(AccSubsidy):
				w.Subsidy += -cr
			case l.Account == string(AccPromoExpense):
				w.Promo += -cr
			}
		}
	}
	w.PlatformNet = w.Commission + w.ServiceFee + w.DeliveryFee - w.Subsidy - w.Promo
	return w
}

// PlatformEarnings is the platform's real net earnings between two dates (inclusive of `to`'s day):
// the journal's commission + fees - subsidies - promos (refunds already netted by reversal entries),
// plus the legacy commission ledger for orders that were never journaled (history before the engine).
func PlatformEarnings(ctx context.Context, db *gorm.DB, from, to time.Time) (int64, error) {
	lo, hi := dateOf(from), dateOf(to).AddDate(0, 0, 1)
	var journal, legacy int64
	if err := db.WithContext(ctx).Raw(`
		SELECT COALESCE(SUM(CASE
			WHEN account IN ('platform_revenue_commission','platform_revenue_fees','platform_revenue_payout_fees')
			     THEN (CASE WHEN direction = 'C' THEN amount ELSE -amount END)
			WHEN account IN ('platform_subsidy','platform_promo_expense')
			     THEN (CASE WHEN direction = 'D' THEN -amount ELSE amount END)
			ELSE 0 END), 0)::bigint
		FROM fin_journal_lines WHERE period_date >= ? AND period_date < ?`, lo, hi).Scan(&journal).Error; err != nil {
		return 0, err
	}
	if err := db.WithContext(ctx).Raw(`
		SELECT COALESCE(SUM(l.commission_amt), 0)::bigint
		FROM merchant_commission_ledger l
		WHERE l.created_at >= ? AND l.created_at < ?
		  AND NOT EXISTS (SELECT 1 FROM fin_journal_entries e WHERE e.idempotency_key = 'order_settle:' || l.order_id::text)`,
		lo, hi).Scan(&legacy).Error; err != nil {
		return 0, err
	}
	return journal + legacy, nil
}

// RecentEntry is one line of the "latest money events" list that links to an order/ride/parcel journal.
type RecentEntry struct {
	ID        uuid.UUID  `json:"id"`
	Type      string     `json:"type"`
	Kind      string     `json:"kind"` // order | ride | parcel | other
	EntityID  *uuid.UUID `json:"entity_id,omitempty"`
	Reference string     `json:"reference"`
	Total     int64      `json:"total"`
	CreatedAt time.Time  `json:"created_at"`
}

func RecentEntries(ctx context.Context, db *gorm.DB, limit int) ([]RecentEntry, error) {
	if limit <= 0 || limit > 200 {
		limit = 20
	}
	var rows []struct {
		ID        uuid.UUID  `gorm:"column:id"`
		Type      string     `gorm:"column:entry_type"`
		Total     int64      `gorm:"column:total_amount"`
		CreatedAt time.Time  `gorm:"column:created_at"`
		OrderID   *uuid.UUID `gorm:"column:order_id"`
		RideID    *uuid.UUID `gorm:"column:ride_id"`
		ParcelID  *uuid.UUID `gorm:"column:parcel_id"`
		OrderNum  *string    `gorm:"column:order_number"`
		TrackCode *string    `gorm:"column:tracking_code"`
	}
	if err := db.WithContext(ctx).Raw(`
		SELECT e.id, e.entry_type, e.total_amount, e.created_at, e.order_id, e.ride_id, e.parcel_id,
		       o.order_number, p.tracking_code
		FROM fin_journal_entries e
		LEFT JOIN orders o ON o.id = e.order_id
		LEFT JOIN parcel_orders p ON p.id = e.parcel_id
		WHERE e.entry_type LIKE '%settlement' OR e.entry_type = 'reversal'
		ORDER BY e.created_at DESC LIMIT ?`, limit).Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]RecentEntry, 0, len(rows))
	for _, r := range rows {
		e := RecentEntry{ID: r.ID, Type: r.Type, Total: r.Total, CreatedAt: r.CreatedAt, Kind: "other"}
		switch {
		case r.OrderID != nil:
			e.Kind, e.EntityID = "order", r.OrderID
			if r.OrderNum != nil {
				e.Reference = *r.OrderNum
			}
		case r.RideID != nil:
			e.Kind, e.EntityID = "ride", r.RideID
			e.Reference = r.RideID.String()[:8]
		case r.ParcelID != nil:
			e.Kind, e.EntityID = "parcel", r.ParcelID
			if r.TrackCode != nil {
				e.Reference = *r.TrackCode
			}
		}
		out = append(out, e)
	}
	return out, nil
}
