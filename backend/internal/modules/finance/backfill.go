package finance

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// BackfillRow is what settling one historical order/ride/parcel WOULD do. Nothing here is written.
type BackfillRow struct {
	Kind        string     `json:"kind"`
	ID          uuid.UUID  `json:"id"`
	Reference   string     `json:"reference"`
	At          *time.Time `json:"at,omitempty"`
	GOV         int64      `json:"gov"`
	MerchantID  *uuid.UUID `json:"merchant_id,omitempty"`
	MerchantNet int64      `json:"merchant_net"`
	LegacyNet   *int64     `json:"legacy_merchant_net,omitempty"` // existing merchant_commission_ledger net, if any
	RiderID     *uuid.UUID `json:"rider_id,omitempty"`
	RiderPay    int64      `json:"rider_pay"`
	LegacyPay   int64      `json:"legacy_rider_pay"` // driver_earnings already recorded for it
	Commission  int64      `json:"commission"`
	Tax         int64      `json:"tax"`
	Subsidy     int64      `json:"subsidy"`
	CashHeld    int64      `json:"cash_held"`
}

type BackfillTotal struct {
	ID           string `json:"id"`
	Label        string `json:"label"`
	Count        int64  `json:"count"`
	GOV          int64  `json:"gov"`
	WouldCredit  int64  `json:"would_credit"` // merchant net or rider pay the journal would book
	LegacyCredit int64  `json:"legacy_credit"`
	Delta        int64  `json:"delta"` // would_credit - legacy_credit: how the balance would change
	Commission   int64  `json:"commission"`
	CashHeld     int64  `json:"cash_held"`
}

type BackfillPlan struct {
	GeneratedAt  time.Time       `json:"generated_at"`
	DryRun       bool            `json:"dry_run"`
	Orders       int             `json:"orders"`
	Rides        int             `json:"rides"`
	Parcels      int             `json:"parcels"`
	Truncated    bool            `json:"truncated"`
	Rows         []BackfillRow   `json:"rows"`
	PerMerchant  []BackfillTotal `json:"per_merchant"`
	PerRider     []BackfillTotal `json:"per_rider"`
	TotalGOV     int64           `json:"total_gov"`
	TotalComm    int64           `json:"total_commission"`
	TotalSubsidy int64           `json:"total_subsidy"`
	TotalTax     int64           `json:"total_tax"`
}

const maxBackfillRows = 20000

// BackfillDryRun computes the journal entries that historical delivered orders, completed rides and
// delivered parcels (those with no settlement entry yet) would get, using the live settlement rules,
// and the per-merchant / per-rider balance impact. It NEVER writes anything.
func BackfillDryRun(ctx context.Context, db *gorm.DB, limit int) (*BackfillPlan, error) {
	if limit <= 0 || limit > maxBackfillRows {
		limit = 5000
	}
	cfg := LoadConfig(ctx, db)
	plan := &BackfillPlan{GeneratedAt: time.Now().UTC(), DryRun: true, Rows: []BackfillRow{}}
	merchants := map[uuid.UUID]*BackfillTotal{}
	riders := map[uuid.UUID]*BackfillTotal{}
	remaining := limit

	addMerchant := func(id uuid.UUID, r BackfillRow) {
		t := merchants[id]
		if t == nil {
			t = &BackfillTotal{ID: id.String()}
			merchants[id] = t
		}
		legacy := int64(0)
		if r.LegacyNet != nil {
			legacy = *r.LegacyNet
		} else {
			// With no ledger row the merchant was paid on the gross order total.
			legacy = r.GOV
		}
		t.Count++
		t.GOV += r.GOV
		t.WouldCredit += r.MerchantNet
		t.LegacyCredit += legacy
		t.Commission += r.Commission
	}
	addRider := func(id uuid.UUID, r BackfillRow) {
		t := riders[id]
		if t == nil {
			t = &BackfillTotal{ID: id.String()}
			riders[id] = t
		}
		t.Count++
		t.GOV += r.GOV
		t.WouldCredit += r.RiderPay
		t.LegacyCredit += r.LegacyPay
		t.Commission += r.Commission
		t.CashHeld += r.CashHeld
	}

	// ---- Orders ----
	var orders []struct {
		ID            uuid.UUID  `gorm:"column:id"`
		MerchantID    uuid.UUID  `gorm:"column:merchant_id"`
		DriverID      *uuid.UUID `gorm:"column:driver_id"`
		OrderNumber   string     `gorm:"column:order_number"`
		Subtotal      int64      `gorm:"column:subtotal"`
		DeliveryFee   int64      `gorm:"column:delivery_fee"`
		ServiceFee    int64      `gorm:"column:service_fee"`
		TaxAmount     int64      `gorm:"column:tax_amount"`
		DiscountAmt   int64      `gorm:"column:discount_amount"`
		TipAmount     int64      `gorm:"column:tip_amount"`
		TotalAmount   int64      `gorm:"column:total_amount"`
		PaymentMethod *string    `gorm:"column:payment_method"`
		At            *time.Time `gorm:"column:at"`
		LegacyNet     *int64     `gorm:"column:legacy_net"`
		LegacyPay     int64      `gorm:"column:legacy_pay"`
	}
	if err := db.WithContext(ctx).Raw(`
		SELECT o.id, o.merchant_id, o.driver_id, o.order_number,
		       COALESCE(o.subtotal,0) AS subtotal, COALESCE(o.delivery_fee,0) AS delivery_fee,
		       COALESCE(o.service_fee,0) AS service_fee, COALESCE(o.tax_amount,0) AS tax_amount,
		       COALESCE(o.discount_amount,0) AS discount_amount, COALESCE(o.tip_amount,0) AS tip_amount,
		       o.total_amount, o.payment_method, COALESCE(o.delivered_at, o.updated_at) AS at,
		       (SELECT net_to_merchant FROM merchant_commission_ledger l WHERE l.order_id = o.id LIMIT 1) AS legacy_net,
		       COALESCE((SELECT SUM(amount) FROM driver_earnings de WHERE de.order_id = o.id AND de.type IN ('delivery','tip','adjustment')), 0)::bigint AS legacy_pay
		FROM orders o
		WHERE o.status = 'delivered' AND o.total_amount > 0
		  AND NOT EXISTS (SELECT 1 FROM fin_journal_entries e WHERE e.idempotency_key = 'order_settle:' || o.id::text)
		ORDER BY o.updated_at
		LIMIT ?`, remaining+1).Scan(&orders).Error; err != nil {
		return nil, err
	}
	if len(orders) > remaining {
		plan.Truncated = true
		orders = orders[:remaining]
	}
	for _, o := range orders {
		if o.DriverID != nil && *o.DriverID == uuid.Nil {
			o.DriverID = nil
		}
		in := OrderInput{Subtotal: o.Subtotal, DeliveryFee: o.DeliveryFee, ServiceFee: o.ServiceFee, Tax: o.TaxAmount,
			Discount: o.DiscountAmt, Tip: o.TipAmount, Total: o.TotalAmount, HasDriver: o.DriverID != nil}
		pre := computeOrderSplit(in, cfg, 0)
		bp := resolveCommissionBP(ctx, db, o.MerchantID, pre.Base, cfg)
		sp := computeOrderSplit(in, cfg, bp)
		method := ""
		if o.PaymentMethod != nil {
			method = strings.ToLower(strings.TrimSpace(*o.PaymentMethod))
		}
		cod := method == "cod" || method == "cash"
		mid := o.MerchantID
		row := BackfillRow{Kind: "order", ID: o.ID, Reference: o.OrderNumber, At: o.At, GOV: o.TotalAmount,
			MerchantID: &mid, MerchantNet: sp.MerchantNet, LegacyNet: o.LegacyNet, RiderID: o.DriverID,
			RiderPay: sp.RiderDeliveryPay + sp.RiderTip, LegacyPay: o.LegacyPay, Commission: sp.Commission,
			Tax: sp.TaxPayable, Subsidy: sp.Subsidy}
		if cod && o.DriverID != nil {
			row.CashHeld = sp.PaymentTotal
		}
		plan.Rows = append(plan.Rows, row)
		plan.Orders++
		addMerchant(o.MerchantID, row)
		if o.DriverID != nil {
			addRider(*o.DriverID, row)
		}
	}
	remaining -= len(orders)

	// ---- Rides ----
	if remaining > 0 {
		var rides []struct {
			ID            uuid.UUID  `gorm:"column:id"`
			DriverID      uuid.UUID  `gorm:"column:driver_id"`
			TotalFare     int64      `gorm:"column:total_fare"`
			PaymentMethod *string    `gorm:"column:payment_method"`
			At            *time.Time `gorm:"column:at"`
			LegacyPay     int64      `gorm:"column:legacy_pay"`
		}
		if err := db.WithContext(ctx).Raw(`
			SELECT r.id, r.driver_id, r.total_fare, r.payment_method, r.completed_at AS at,
			       COALESCE((SELECT SUM(amount) FROM driver_earnings de WHERE de.order_id = r.id AND de.type IN ('delivery','tip','adjustment')), 0)::bigint AS legacy_pay
			FROM ride_trips r
			WHERE r.status = 'completed' AND r.driver_id IS NOT NULL AND r.total_fare > 0
			  AND NOT EXISTS (SELECT 1 FROM fin_journal_entries e WHERE e.idempotency_key = 'ride_settle:' || r.id::text)
			ORDER BY r.completed_at
			LIMIT ?`, remaining+1).Scan(&rides).Error; err != nil {
			return nil, err
		}
		if len(rides) > remaining {
			plan.Truncated = true
			rides = rides[:remaining]
		}
		for _, r := range rides {
			sp := computeRideSplit(r.TotalFare, cfg)
			method := "cash"
			if r.PaymentMethod != nil && strings.TrimSpace(*r.PaymentMethod) != "" {
				method = strings.ToLower(strings.TrimSpace(*r.PaymentMethod))
			}
			did := r.DriverID
			row := BackfillRow{Kind: "ride", ID: r.ID, Reference: r.ID.String()[:8], At: r.At, GOV: r.TotalFare,
				RiderID: &did, RiderPay: sp.RiderPay, LegacyPay: r.LegacyPay, Commission: sp.Commission}
			if method == "cash" {
				row.CashHeld = sp.Fare
			}
			plan.Rows = append(plan.Rows, row)
			plan.Rides++
			addRider(r.DriverID, row)
		}
		remaining -= len(rides)
	}

	// ---- Parcels ----
	if remaining > 0 {
		var parcels []struct {
			ID            uuid.UUID  `gorm:"column:id"`
			Code          string     `gorm:"column:tracking_code"`
			DriverID      *uuid.UUID `gorm:"column:driver_id"`
			MerchantID    *uuid.UUID `gorm:"column:merchant_id"`
			Fee           int64      `gorm:"column:delivery_fee"`
			CODAmount     int64      `gorm:"column:cod_amount"`
			PaymentMethod string     `gorm:"column:payment_method"`
			At            *time.Time `gorm:"column:at"`
			LegacyPay     int64      `gorm:"column:legacy_pay"`
		}
		if err := db.WithContext(ctx).Raw(`
			SELECT p.id, p.tracking_code, p.driver_id, p.merchant_id, p.delivery_fee, COALESCE(p.cod_amount,0) AS cod_amount,
			       COALESCE(p.payment_method,'cod') AS payment_method, COALESCE(p.delivered_at, p.updated_at) AS at,
			       COALESCE((SELECT SUM(amount) FROM driver_earnings de WHERE de.order_id = p.id AND de.type IN ('delivery','tip','adjustment')), 0)::bigint AS legacy_pay
			FROM parcel_orders p
			WHERE p.status = 'delivered' AND p.delivery_fee > 0
			  AND NOT EXISTS (SELECT 1 FROM fin_journal_entries e WHERE e.idempotency_key = 'parcel_settle:' || p.id::text)
			ORDER BY p.updated_at
			LIMIT ?`, remaining+1).Scan(&parcels).Error; err != nil {
			return nil, err
		}
		if len(parcels) > remaining {
			plan.Truncated = true
			parcels = parcels[:remaining]
		}
		for _, p := range parcels {
			if p.DriverID != nil && *p.DriverID == uuid.Nil {
				p.DriverID = nil
			}
			sp := computeParcelSplit(p.Fee, cfg, p.DriverID != nil)
			method := strings.ToLower(strings.TrimSpace(p.PaymentMethod))
			cash := method == "cod" || method == "cash" || method == ""
			row := BackfillRow{Kind: "parcel", ID: p.ID, Reference: p.Code, At: p.At, GOV: p.Fee, RiderID: p.DriverID,
				RiderPay: sp.RiderPay, LegacyPay: p.LegacyPay, Commission: sp.Commission}
			if p.DriverID != nil {
				if cash {
					row.CashHeld = sp.Fee
				}
				if p.MerchantID != nil && p.CODAmount > 0 {
					row.CashHeld += p.CODAmount
				}
			}
			plan.Rows = append(plan.Rows, row)
			plan.Parcels++
			if p.DriverID != nil {
				addRider(*p.DriverID, row)
			}
		}
	}

	for _, r := range plan.Rows {
		plan.TotalGOV += r.GOV
		plan.TotalComm += r.Commission
		plan.TotalSubsidy += r.Subsidy
		plan.TotalTax += r.Tax
	}

	// Names for readability.
	plan.PerMerchant = totalsList(merchants)
	plan.PerRider = totalsList(riders)
	labelTotals(ctx, db, plan.PerMerchant, `SELECT id::text AS id, COALESCE(business_name,'') AS label FROM merchants WHERE id::text IN ?`)
	labelTotals(ctx, db, plan.PerRider, `SELECT d.id::text AS id, COALESCE(u.full_name,'') AS label FROM drivers d LEFT JOIN users u ON u.id = d.user_id WHERE d.id::text IN ?`)
	return plan, nil
}

func totalsList(m map[uuid.UUID]*BackfillTotal) []BackfillTotal {
	out := make([]BackfillTotal, 0, len(m))
	for _, t := range m {
		t.Delta = t.WouldCredit - t.LegacyCredit
		out = append(out, *t)
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i].Delta, out[j].Delta
		if a < 0 {
			a = -a
		}
		if b < 0 {
			b = -b
		}
		return a > b
	})
	return out
}

func labelTotals(ctx context.Context, db *gorm.DB, totals []BackfillTotal, q string) {
	if len(totals) == 0 {
		return
	}
	ids := make([]string, 0, len(totals))
	for _, t := range totals {
		ids = append(ids, t.ID)
	}
	var rows []struct {
		ID    string `gorm:"column:id"`
		Label string `gorm:"column:label"`
	}
	if err := db.WithContext(ctx).Raw(q, ids).Scan(&rows).Error; err != nil {
		return
	}
	names := map[string]string{}
	for _, r := range rows {
		names[r.ID] = r.Label
	}
	for i := range totals {
		totals[i].Label = names[totals[i].ID]
	}
}
