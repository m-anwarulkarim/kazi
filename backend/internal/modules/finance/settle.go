package finance

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var ErrNotSettleable = errors.New("finance: order or ride is not in a settleable state")

// Result describes what a settlement call did. Created=false means it was a safe replay.
type Result struct {
	Created      bool
	EntryID      uuid.UUID
	Commission   int64
	MerchantNet  int64
	RiderEarning int64 // delivery/ride pay + tip credited to the rider (0 if no rider)
	CashHeld     int64 // COD / cash-ride money the rider now owes the platform
	Subsidy      int64
}

func orderKey(id uuid.UUID) string    { return "order_settle:" + id.String() }
func orderRevKey(id uuid.UUID) string { return "order_reverse:" + id.String() }
func rideKey(id uuid.UUID) string     { return "ride_settle:" + id.String() }
func rideRevKey(id uuid.UUID) string  { return "ride_reverse:" + id.String() }

func bstPeriodDate(now time.Time) time.Time {
	b := now.UTC().Add(6 * time.Hour)
	return time.Date(b.Year(), b.Month(), b.Day(), 0, 0, 0, 0, time.UTC)
}

// SettleDeliveredOrder books a delivered order exactly once (idempotent, race-safe) and keeps the
// legacy tables (merchant_commission_ledger, driver_earnings, drivers.total_earnings,
// rider_cash_limits) in step so existing screens keep working.
// Pass a *gorm.DB; if it is already a transaction the settlement joins it.
func SettleDeliveredOrder(ctx context.Context, tx *gorm.DB, orderID uuid.UUID) (*Result, error) {
	res := &Result{}
	err := tx.WithContext(ctx).Transaction(func(t *gorm.DB) error {
		var seen int64
		if err := t.Raw(`SELECT COUNT(*) FROM fin_journal_entries WHERE idempotency_key = ?`, orderKey(orderID)).Scan(&seen).Error; err != nil {
			return err
		}
		if seen > 0 {
			return nil
		}

		var o struct {
			ID            uuid.UUID  `gorm:"column:id"`
			MerchantID    uuid.UUID  `gorm:"column:merchant_id"`
			DriverID      *uuid.UUID `gorm:"column:driver_id"`
			OrderNumber   string     `gorm:"column:order_number"`
			Status        string     `gorm:"column:status"`
			Subtotal      int64      `gorm:"column:subtotal"`
			DeliveryFee   int64      `gorm:"column:delivery_fee"`
			ServiceFee    int64      `gorm:"column:service_fee"`
			TaxAmount     int64      `gorm:"column:tax_amount"`
			DiscountAmt   int64      `gorm:"column:discount_amount"`
			TipAmount     int64      `gorm:"column:tip_amount"`
			TotalAmount   int64      `gorm:"column:total_amount"`
			PaymentMethod *string    `gorm:"column:payment_method"`
			Currency      string     `gorm:"column:currency"`
		}
		q := t.Raw(`
			SELECT id, merchant_id, driver_id, order_number, status,
			       COALESCE(subtotal,0) AS subtotal, COALESCE(delivery_fee,0) AS delivery_fee,
			       COALESCE(service_fee,0) AS service_fee, COALESCE(tax_amount,0) AS tax_amount,
			       COALESCE(discount_amount,0) AS discount_amount, COALESCE(tip_amount,0) AS tip_amount,
			       total_amount, payment_method, COALESCE(NULLIF(currency,''), 'BDT') AS currency
			FROM orders WHERE id = ? LIMIT 1`, orderID).Scan(&o)
		if q.Error != nil {
			return q.Error
		}
		if q.RowsAffected == 0 {
			return fmt.Errorf("finance: order %s not found", orderID)
		}
		if o.Status != "delivered" {
			return ErrNotSettleable
		}
		if o.TotalAmount <= 0 {
			return nil
		}
		if o.DriverID != nil && *o.DriverID == uuid.Nil {
			o.DriverID = nil
		}

		cfg := LoadConfig(ctx, t)
		in := OrderInput{
			Subtotal: o.Subtotal, DeliveryFee: o.DeliveryFee, ServiceFee: o.ServiceFee, Tax: o.TaxAmount,
			Discount: o.DiscountAmt, Tip: o.TipAmount, Total: o.TotalAmount, HasDriver: o.DriverID != nil,
		}
		// Commission base needs tax/discount first; resolve hybrid rules against line items & base.
		pre := computeOrderSplit(in, cfg, 0)

		type orderItemRow struct {
			ID         uuid.UUID  `gorm:"column:id"`
			ProductID  *uuid.UUID `gorm:"column:product_id"`
			CategoryID *uuid.UUID `gorm:"column:category_id"`
			Name       string     `gorm:"column:name"`
			Quantity   int        `gorm:"column:quantity"`
			LineTotal  int64      `gorm:"column:line_total"`
		}
		var itemRows []orderItemRow
		_ = t.Raw(`
			SELECT oi.id, oi.product_id, p.category_id, COALESCE(oi.name, '') AS name,
			       COALESCE(oi.quantity, 1) AS quantity, COALESCE(oi.total_price, 0) AS line_total
			FROM order_items oi
			LEFT JOIN products p ON p.id = oi.product_id
			WHERE oi.order_id = ?
		`, orderID).Scan(&itemRows).Error

		lineInputs := make([]CommissionLineInput, 0, len(itemRows))
		for _, ir := range itemRows {
			oid := ir.ID
			lineInputs = append(lineInputs, CommissionLineInput{
				OrderItemID:       &oid,
				ProductID:         ir.ProductID,
				ProductCategoryID: ir.CategoryID,
				Name:              ir.Name,
				Quantity:          ir.Quantity,
				LineTotal:         ir.LineTotal,
			})
		}

		evalRes, _ := EvaluateOrderCommissionDB(ctx, t, o.MerchantID, nil, pre.Base, lineInputs, cfg)
		sp := computeOrderSplitWithAmount(in, cfg, evalRes.TotalCommission, evalRes.EffectiveRateBP)
		breakdownJSON, _ := json.Marshal(evalRes)

		method := ""
		if o.PaymentMethod != nil {
			method = strings.ToLower(strings.TrimSpace(*o.PaymentMethod))
		}
		cod := method == "cod" || method == "cash"

		entryID, created, err := Post(ctx, t, Entry{
			Type:           "order_settlement",
			IdempotencyKey: orderKey(orderID),
			OrderID:        &orderID,
			Memo:           "Order " + o.OrderNumber + " delivered",
			Metadata: map[string]any{
				"commission_bp": sp.CommissionBP, "tax_inclusive": sp.TaxInclusive,
				"cod": cod, "payment_method": method,
			},
			Lines: orderLines(sp, orderID, o.MerchantID, o.DriverID, cod),
		})
		if err != nil {
			return err
		}
		res.EntryID = entryID
		if !created {
			return nil
		}
		res.Created = true
		res.Commission, res.MerchantNet, res.Subsidy = sp.Commission, sp.MerchantNet, sp.Subsidy

		// Legacy mirror: merchant ledger (including hybrid breakdown snapshot).
		if err := t.Exec(`
			INSERT INTO merchant_commission_ledger
				(id, merchant_id, order_id, order_total, commission_rate, commission_amt, tax_on_commission, net_to_merchant, breakdown, created_at)
			VALUES (gen_random_uuid(), ?, ?, ?, ?, ?, 0, ?, ?::jsonb, now())
			ON CONFLICT (order_id) DO NOTHING`,
			o.MerchantID, orderID, o.Subtotal, float64(sp.CommissionBP)/100.0, sp.Commission, sp.MerchantNet, string(breakdownJSON)).Error; err != nil {
			return err
		}

		// Persist hybrid commission snapshot onto orders & order_items (best-effort if columns exist)
		_ = t.Exec(`
			UPDATE orders
			SET commission_amount = ?, commission_breakdown = ?::jsonb
			WHERE id = ?`,
			sp.Commission, string(breakdownJSON), orderID).Error
		for _, lb := range evalRes.Lines {
			if lb.OrderItemID != nil && *lb.OrderItemID != uuid.Nil {
				_ = t.Exec(`
					UPDATE order_items
					SET commission_rule_id = ?, commission_calc_type = ?, commission_amount = ?
					WHERE id = ?`,
					lb.RuleID, lb.CalcType, lb.CommissionAmount, *lb.OrderItemID).Error
			}
		}

		// Legacy mirror: rider earnings + running total.
		if o.DriverID != nil {
			period := bstPeriodDate(eventTime(ctx))
			earned, err := creditDriverEarning(t, *o.DriverID, orderID, "delivery", sp.RiderDeliveryPay, o.Currency,
				fmt.Sprintf("Delivery completed — #%s", o.OrderNumber), period)
			if err != nil {
				return err
			}
			tip, err := creditDriverEarning(t, *o.DriverID, orderID, "tip", sp.RiderTip, o.Currency,
				fmt.Sprintf("Customer tip — #%s", o.OrderNumber), period)
			if err != nil {
				return err
			}
			res.RiderEarning = earned + tip
			if cod && !isBackfill(ctx) {
				if err := addRiderCash(t, *o.DriverID, sp.PaymentTotal); err != nil {
					return err
				}
				res.CashHeld = sp.PaymentTotal
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return res, nil
}

// SettleCompletedRide books a completed ride exactly once: platform commission, rider pay, and
// (for cash rides) the cash the rider is holding for the platform.
func SettleCompletedRide(ctx context.Context, tx *gorm.DB, rideID uuid.UUID) (*Result, error) {
	res := &Result{}
	err := tx.WithContext(ctx).Transaction(func(t *gorm.DB) error {
		var seen int64
		if err := t.Raw(`SELECT COUNT(*) FROM fin_journal_entries WHERE idempotency_key = ?`, rideKey(rideID)).Scan(&seen).Error; err != nil {
			return err
		}
		if seen > 0 {
			return nil
		}
		var r struct {
			ID            uuid.UUID  `gorm:"column:id"`
			DriverID      *uuid.UUID `gorm:"column:driver_id"`
			Status        string     `gorm:"column:status"`
			TotalFare     int64      `gorm:"column:total_fare"`
			PaymentMethod *string    `gorm:"column:payment_method"`
			VehicleType   string     `gorm:"column:vehicle_type"`
			Currency      string     `gorm:"column:currency"`
		}
		q := t.Raw(`SELECT id, driver_id, status, COALESCE(total_fare,0) AS total_fare, payment_method,
		                   COALESCE(vehicle_type,'') AS vehicle_type, COALESCE(NULLIF(currency,''), 'BDT') AS currency
		            FROM ride_trips WHERE id = ? LIMIT 1`, rideID).Scan(&r)
		if q.Error != nil {
			return q.Error
		}
		if q.RowsAffected == 0 {
			return fmt.Errorf("finance: ride %s not found", rideID)
		}
		if r.Status != "completed" {
			return ErrNotSettleable
		}
		if r.DriverID == nil || *r.DriverID == uuid.Nil || r.TotalFare <= 0 {
			return nil
		}

		cfg := LoadConfig(ctx, t)
		sp := computeRideSplit(r.TotalFare, cfg)
		method := "cash"
		if r.PaymentMethod != nil && strings.TrimSpace(*r.PaymentMethod) != "" {
			method = strings.ToLower(strings.TrimSpace(*r.PaymentMethod))
		}
		cash := method == "cash"

		entryID, created, err := Post(ctx, t, Entry{
			Type:           "ride_settlement",
			IdempotencyKey: rideKey(rideID),
			RideID:         &rideID,
			Memo:           "Ride completed",
			Metadata:       map[string]any{"commission_bp": sp.CommissionBP, "cash": cash, "payment_method": method},
			Lines:          rideLines(sp, *r.DriverID, cash),
		})
		if err != nil {
			return err
		}
		res.EntryID = entryID
		if !created {
			return nil
		}
		res.Created = true
		res.Commission = sp.Commission

		desc := fmt.Sprintf("KAZI Ride Trip (%s)", strings.ToUpper(r.VehicleType))
		earned, err := creditDriverEarning(t, *r.DriverID, rideID, "delivery", sp.RiderPay, r.Currency, desc, bstPeriodDate(eventTime(ctx)))
		if err != nil {
			return err
		}
		res.RiderEarning = earned
		if cash && !isBackfill(ctx) {
			if err := addRiderCash(t, *r.DriverID, sp.Fare); err != nil {
				return err
			}
			res.CashHeld = sp.Fare
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return res, nil
}

// creditDriverEarning writes the legacy earning row and bumps drivers.total_earnings once per
// (driver, reference, type). Returns the amount credited (0 if skipped).
func creditDriverEarning(t *gorm.DB, driverID, refID uuid.UUID, typ string, amount int64, currency, desc string, period time.Time) (int64, error) {
	if amount <= 0 {
		return 0, nil
	}
	if strings.TrimSpace(currency) == "" {
		currency = "BDT"
	}
	var existing int64
	if err := t.Raw(`SELECT COUNT(*) FROM driver_earnings WHERE driver_id = ? AND order_id = ? AND type = ?`, driverID, refID, typ).Scan(&existing).Error; err != nil {
		return 0, err
	}
	if existing > 0 {
		return 0, nil
	}
	if err := t.Exec(`
		INSERT INTO driver_earnings (id, driver_id, order_id, type, amount, currency, description, period_date, created_at)
		VALUES (gen_random_uuid(), ?, ?, ?, ?, ?, ?, ?, now())`,
		driverID, refID, typ, amount, strings.ToUpper(currency), desc, period).Error; err != nil {
		return 0, err
	}
	if err := t.Exec(`UPDATE drivers SET total_earnings = total_earnings + ?, updated_at = now() WHERE id = ?`, amount, driverID).Error; err != nil {
		return 0, err
	}
	return amount, nil
}

// addRiderCash raises the rider's outstanding cash (what they owe the platform) and blocks them
// at the limit, matching the existing rider_cash_limits behaviour.
func addRiderCash(t *gorm.DB, driverID uuid.UUID, amount int64) error {
	if amount <= 0 {
		return nil
	}
	return t.Exec(`
		INSERT INTO rider_cash_limits (id, rider_id, collected_cash, max_cash_limit, is_blocked, updated_at)
		VALUES (gen_random_uuid(), ?, ?, 500000, (?::bigint >= 500000), now())
		ON CONFLICT (rider_id) DO UPDATE SET
			collected_cash = rider_cash_limits.collected_cash + EXCLUDED.collected_cash,
			is_blocked = (rider_cash_limits.collected_cash + EXCLUDED.collected_cash) >= rider_cash_limits.max_cash_limit,
			updated_at = now()`,
		driverID, amount, amount).Error
}

type commissionRule struct {
	RuleType      string     `gorm:"column:rule_type"`
	ZoneID        *uuid.UUID `gorm:"column:zone_id"`
	MerchantID    *uuid.UUID `gorm:"column:merchant_id"`
	CategoryID    *uuid.UUID `gorm:"column:category_id"`
	CommissionPct float64    `gorm:"column:commission_pct"`
	Priority      int        `gorm:"column:priority"`
	CreatedAt     time.Time  `gorm:"column:created_at"`
}

func ruleSpecificity(t string) int {
	switch t {
	case "merchant":
		return 4
	case "category":
		return 3
	case "zone":
		return 2
	}
	return 1
}

// resolveCommissionBP picks the merchant's commission rate in basis points with the same
// precedence as the admin commission-rules simulator: highest priority, then most specific
// rule (merchant > category > zone > global), then newest; else the merchant's own rate; else default.
func resolveCommissionBP(ctx context.Context, t *gorm.DB, merchantID uuid.UUID, base int64, cfg Config) int64 {
	var m struct {
		ZoneID         *uuid.UUID `gorm:"column:zone_id"`
		CommissionRate *float64   `gorm:"column:commission_rate"`
	}
	hasMerchant := t.WithContext(ctx).Raw(`SELECT zone_id, commission_rate FROM merchants WHERE id = ? LIMIT 1`, merchantID).Scan(&m).RowsAffected > 0

	var categoryID *uuid.UUID
	var cat struct {
		CategoryID uuid.UUID `gorm:"column:category_id"`
	}
	if t.WithContext(ctx).Raw(`SELECT category_id FROM merchant_category_map WHERE merchant_id = ? LIMIT 1`, merchantID).Scan(&cat).RowsAffected > 0 && cat.CategoryID != uuid.Nil {
		categoryID = &cat.CategoryID
	}

	var rules []commissionRule
	if err := t.WithContext(ctx).Raw(`
		SELECT rule_type, zone_id, merchant_id, category_id, commission_pct, priority, created_at
		FROM commission_rules
		WHERE is_active = true
		  AND (starts_at IS NULL OR starts_at <= now())
		  AND (ends_at IS NULL OR ends_at >= now())
		  AND min_order <= ?`, base).Scan(&rules).Error; err == nil {
		matched := rules[:0:0]
		for _, r := range rules {
			switch r.RuleType {
			case "global":
				matched = append(matched, r)
			case "zone":
				if m.ZoneID != nil && r.ZoneID != nil && *r.ZoneID == *m.ZoneID {
					matched = append(matched, r)
				}
			case "category":
				if categoryID != nil && r.CategoryID != nil && *r.CategoryID == *categoryID {
					matched = append(matched, r)
				}
			case "merchant":
				if r.MerchantID != nil && *r.MerchantID == merchantID {
					matched = append(matched, r)
				}
			}
		}
		if len(matched) > 0 {
			sort.SliceStable(matched, func(i, j int) bool {
				if matched[i].Priority != matched[j].Priority {
					return matched[i].Priority > matched[j].Priority
				}
				si, sj := ruleSpecificity(matched[i].RuleType), ruleSpecificity(matched[j].RuleType)
				if si != sj {
					return si > sj
				}
				return matched[i].CreatedAt.After(matched[j].CreatedAt)
			})
			return bpFromPct(matched[0].CommissionPct)
		}
	}
	if hasMerchant && m.CommissionRate != nil {
		return bpFromPct(*m.CommissionRate)
	}
	return bpFromPct(cfg.DefaultCommissionPct)
}

type journalLineRow struct {
	Account   string     `gorm:"column:account"`
	OwnerID   *uuid.UUID `gorm:"column:owner_id"`
	Direction string     `gorm:"column:direction"`
	Amount    int64      `gorm:"column:amount"`
	LineType  string     `gorm:"column:line_type"`
}

// reverseEntry posts the exact mirror of a settled entry (debits <-> credits). Returns the original
// lines when a new reversal was created, nil when there was nothing to reverse or it already was.
func reverseEntry(ctx context.Context, t *gorm.DB, origKey, revKey, memo string, orderID, rideID *uuid.UUID) ([]journalLineRow, error) {
	var orig struct {
		ID uuid.UUID `gorm:"column:id"`
	}
	if t.WithContext(ctx).Raw(`SELECT id FROM fin_journal_entries WHERE idempotency_key = ?`, origKey).Scan(&orig).RowsAffected == 0 {
		return nil, nil
	}
	var rows []journalLineRow
	if err := t.WithContext(ctx).Raw(`
		SELECT account, owner_id, direction, amount, line_type FROM fin_journal_lines WHERE entry_id = ?`, orig.ID).Scan(&rows).Error; err != nil {
		return nil, err
	}
	lines := make([]Line, 0, len(rows))
	for _, r := range rows {
		dir := DirDebit
		if r.Direction == DirDebit {
			dir = DirCredit
		}
		lines = append(lines, Line{Account: Account(r.Account), OwnerID: r.OwnerID, Direction: dir, Amount: r.Amount, LineType: "reversal_" + r.LineType})
	}
	_, created, err := Post(ctx, t, Entry{
		Type: "reversal", IdempotencyKey: revKey, OrderID: orderID, RideID: rideID,
		ReversesEntryID: &orig.ID, Memo: memo, Lines: lines,
	})
	if err != nil || !created {
		return nil, err
	}
	return rows, nil
}

func sumLines(rows []journalLineRow, account Account, dir string) (int64, *uuid.UUID) {
	var total int64
	var owner *uuid.UUID
	for _, r := range rows {
		if Account(r.Account) == account && r.Direction == dir {
			total += r.Amount
			if r.OwnerID != nil {
				owner = r.OwnerID
			}
		}
	}
	return total, owner
}

func reverseLegacyDriver(t *gorm.DB, rows []journalLineRow, refID uuid.UUID, desc string) error {
	pay, driver := sumLines(rows, AccRiderPayable, DirCredit)
	if pay > 0 && driver != nil {
		var cur string
		_ = t.Raw(`SELECT COALESCE(NULLIF(currency,''), 'BDT') FROM driver_earnings WHERE driver_id = ? AND order_id = ? LIMIT 1`, *driver, refID).Scan(&cur).Error
		if strings.TrimSpace(cur) == "" {
			cur = "BDT"
		}
		if err := t.Exec(`
			INSERT INTO driver_earnings (id, driver_id, order_id, type, amount, currency, description, period_date, created_at)
			VALUES (gen_random_uuid(), ?, ?, 'adjustment', ?, ?, ?, ?, now())`,
			*driver, refID, -pay, strings.ToUpper(cur), desc, bstPeriodDate(time.Now())).Error; err != nil {
			return err
		}
		if err := t.Exec(`UPDATE drivers SET total_earnings = total_earnings - ?, updated_at = now() WHERE id = ?`, pay, *driver).Error; err != nil {
			return err
		}
	}
	cash, cashDriver := sumLines(rows, AccRiderCashLiab, DirDebit)
	if cash > 0 && cashDriver != nil {
		if err := t.Exec(`
			UPDATE rider_cash_limits
			SET collected_cash = GREATEST(collected_cash - ?, 0),
			    is_blocked = (GREATEST(collected_cash - ?, 0) >= max_cash_limit), updated_at = now()
			WHERE rider_id = ?`, cash, cash, *cashDriver).Error; err != nil {
			return err
		}
	}
	return nil
}

// ReverseOrderSettlement undoes a settled order (refund after delivery). Safe to call repeatedly or
// for an order that was never settled. Returns true when a reversal was newly posted.
// The journal keeps the full history; the legacy merchant ledger row is zeroed so payout totals
// exclude it (recovering money already paid out is a payout-side concern).
func ReverseOrderSettlement(ctx context.Context, tx *gorm.DB, orderID uuid.UUID, reason string) (bool, error) {
	done := false
	err := tx.WithContext(ctx).Transaction(func(t *gorm.DB) error {
		rows, err := reverseEntry(ctx, t, orderKey(orderID), orderRevKey(orderID), "Reversal: "+reason, &orderID, nil)
		if err != nil || rows == nil {
			return err
		}
		done = true
		if err := t.Exec(`UPDATE merchant_commission_ledger SET commission_amt = 0, net_to_merchant = 0 WHERE order_id = ?`, orderID).Error; err != nil {
			return err
		}
		return reverseLegacyDriver(t, rows, orderID, "Order refunded — earning reversed")
	})
	return done, err
}

// ReverseRideSettlement undoes a settled ride (fare refunded).
func ReverseRideSettlement(ctx context.Context, tx *gorm.DB, rideID uuid.UUID, reason string) (bool, error) {
	done := false
	err := tx.WithContext(ctx).Transaction(func(t *gorm.DB) error {
		rows, err := reverseEntry(ctx, t, rideKey(rideID), rideRevKey(rideID), "Reversal: "+reason, nil, &rideID)
		if err != nil || rows == nil {
			return err
		}
		done = true
		return reverseLegacyDriver(t, rows, rideID, "Ride refunded — earning reversed")
	})
	return done, err
}

// RecordRiderCashDeposit journals a rider handing cash to the platform (reduces what they owe).
// ref makes it idempotent; the legacy rider_cash_limits row is updated by the caller.
func RecordRiderCashDeposit(ctx context.Context, tx *gorm.DB, driverID uuid.UUID, amount int64, ref string) (bool, error) {
	if amount <= 0 {
		return false, nil
	}
	_, created, err := Post(ctx, tx, Entry{
		Type: "rider_cash_deposit", IdempotencyKey: "rider_deposit:" + ref, Memo: "Rider cash deposit",
		Lines: []Line{
			Dr(AccPlatformCash, nil, amount, "cash_deposit"),
			Cr(AccRiderCashLiab, &driverID, amount, "cash_deposit"),
		},
	})
	return created, err
}
