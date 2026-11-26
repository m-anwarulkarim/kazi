package finance

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func parcelKey(id uuid.UUID) string    { return "parcel_settle:" + id.String() }
func parcelRevKey(id uuid.UUID) string { return "parcel_reverse:" + id.String() }

// ParcelSplit divides one parcel delivery fee: platform commission and the rider's share.
type ParcelSplit struct {
	Fee          int64
	CommissionBP int64
	Commission   int64
	RiderPay     int64
	// UnassignedShare is the rider share kept by the platform when no rider is on the parcel.
	UnassignedShare int64
}

func computeParcelSplit(fee int64, cfg Config, hasDriver bool) ParcelSplit {
	bp := bpFromPct(cfg.ParcelCommissionPct)
	c := mulBP(fee, bp)
	if c > fee {
		c = fee
	}
	sp := ParcelSplit{Fee: fee, CommissionBP: bp, Commission: c}
	if hasDriver {
		sp.RiderPay = fee - c
	} else {
		sp.UnassignedShare = fee - c
	}
	return sp
}

// parcelLines builds the balanced lines. codGoods is the goods money a rider collects from the
// receiver on behalf of a merchant sender (owed to that merchant); it is zero otherwise.
func parcelLines(sp ParcelSplit, driverID, merchantID *uuid.UUID, cash bool, codGoods int64) []Line {
	var lines []Line
	switch {
	case cash && driverID != nil:
		lines = append(lines, Dr(AccRiderCashLiab, driverID, sp.Fee, "payment_cash"))
	case cash:
		lines = append(lines, Dr(AccCODReceivable, nil, sp.Fee, "payment_cod_no_rider"))
	default:
		lines = append(lines, Dr(AccCustomerClearing, nil, sp.Fee, "payment"))
	}
	lines = append(lines,
		Cr(AccRiderPayable, driverID, sp.RiderPay, "rider_parcel_fare"),
		Cr(AccRevenueCommission, nil, sp.Commission, "parcel_commission"),
		Cr(AccRevenueFees, nil, sp.UnassignedShare, "unassigned_rider_share"),
	)
	if codGoods > 0 && driverID != nil && merchantID != nil {
		lines = append(lines,
			Dr(AccRiderCashLiab, driverID, codGoods, "parcel_cod_goods"),
			Cr(AccMerchantPayable, merchantID, codGoods, "parcel_cod_goods"),
		)
	}
	return lines
}

// SettleCompletedParcel books a delivered parcel exactly once (idempotent, race-safe): platform
// commission, rider pay, the cash the rider holds, and any COD goods money owed to a merchant
// sender. It keeps the legacy driver_earnings / drivers.total_earnings / rider_cash_limits in step.
func SettleCompletedParcel(ctx context.Context, tx *gorm.DB, parcelID uuid.UUID) (*Result, error) {
	res := &Result{}
	err := tx.WithContext(ctx).Transaction(func(t *gorm.DB) error {
		var seen int64
		if err := t.Raw(`SELECT COUNT(*) FROM fin_journal_entries WHERE idempotency_key = ?`, parcelKey(parcelID)).Scan(&seen).Error; err != nil {
			return err
		}
		if seen > 0 {
			return nil
		}
		var p struct {
			ID            uuid.UUID  `gorm:"column:id"`
			TrackingCode  string     `gorm:"column:tracking_code"`
			DriverID      *uuid.UUID `gorm:"column:driver_id"`
			MerchantID    *uuid.UUID `gorm:"column:merchant_id"`
			Status        string     `gorm:"column:status"`
			DeliveryFee   int64      `gorm:"column:delivery_fee"`
			CODAmount     int64      `gorm:"column:cod_amount"`
			PaymentMethod string     `gorm:"column:payment_method"`
		}
		q := t.Raw(`SELECT id, tracking_code, driver_id, merchant_id, status, COALESCE(delivery_fee,0) AS delivery_fee,
		                   COALESCE(cod_amount,0) AS cod_amount, COALESCE(payment_method,'cod') AS payment_method
		            FROM parcel_orders WHERE id = ? LIMIT 1`, parcelID).Scan(&p)
		if q.Error != nil {
			return q.Error
		}
		if q.RowsAffected == 0 {
			return fmt.Errorf("finance: parcel %s not found", parcelID)
		}
		if p.Status != "delivered" {
			return ErrNotSettleable
		}
		if p.DeliveryFee <= 0 {
			return nil
		}
		if p.DriverID != nil && *p.DriverID == uuid.Nil {
			p.DriverID = nil
		}
		if p.MerchantID != nil && *p.MerchantID == uuid.Nil {
			p.MerchantID = nil
		}

		cfg := LoadConfig(ctx, t)
		sp := computeParcelSplit(p.DeliveryFee, cfg, p.DriverID != nil)
		method := strings.ToLower(strings.TrimSpace(p.PaymentMethod))
		cash := method == "cod" || method == "cash" || method == ""
		var codGoods int64
		if p.DriverID != nil && p.MerchantID != nil && p.CODAmount > 0 {
			codGoods = p.CODAmount
		}

		entryID, created, err := Post(ctx, t, Entry{
			Type:           "parcel_settlement",
			IdempotencyKey: parcelKey(parcelID),
			ParcelID:       &parcelID,
			Memo:           "Parcel " + p.TrackingCode + " delivered",
			Metadata:       map[string]any{"commission_bp": sp.CommissionBP, "cash": cash, "payment_method": method, "cod_goods": codGoods},
			Lines:          parcelLines(sp, p.DriverID, p.MerchantID, cash, codGoods),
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

		if p.DriverID != nil {
			parcelCurrency := "BDT"
			if p.MerchantID != nil {
				var cur string
				if err := t.Raw(`SELECT COALESCE(c.currency, 'BDT') FROM merchants m LEFT JOIN countries c ON c.id = m.country_id WHERE m.id = ? LIMIT 1`, *p.MerchantID).Scan(&cur).Error; err == nil && strings.TrimSpace(cur) != "" {
					parcelCurrency = strings.ToUpper(strings.TrimSpace(cur))
				}
			}
			earned, err := creditDriverEarning(t, *p.DriverID, parcelID, "delivery", sp.RiderPay, parcelCurrency,
				fmt.Sprintf("KAZI Parcel Delivery (%s)", p.TrackingCode), bstPeriodDate(eventTime(ctx)))
			if err != nil {
				return err
			}
			res.RiderEarning = earned
			held := codGoods
			if cash {
				held += sp.Fee
			}
			if held > 0 && !isBackfill(ctx) {
				if err := addRiderCash(t, *p.DriverID, held); err != nil {
					return err
				}
				res.CashHeld = held
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return res, nil
}

// ReverseParcelSettlement undoes a settled parcel (cancelled/refunded after delivery). Safe to call
// repeatedly or for a parcel that was never settled. Returns true when a reversal was newly posted.
func ReverseParcelSettlement(ctx context.Context, tx *gorm.DB, parcelID uuid.UUID, reason string) (bool, error) {
	done := false
	err := tx.WithContext(ctx).Transaction(func(t *gorm.DB) error {
		var orig struct {
			ID uuid.UUID `gorm:"column:id"`
		}
		if t.Raw(`SELECT id FROM fin_journal_entries WHERE idempotency_key = ?`, parcelKey(parcelID)).Scan(&orig).RowsAffected == 0 {
			return nil
		}
		var rows []journalLineRow
		if err := t.Raw(`SELECT account, owner_id, direction, amount, line_type FROM fin_journal_lines WHERE entry_id = ?`, orig.ID).Scan(&rows).Error; err != nil {
			return err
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
			Type: "reversal", IdempotencyKey: parcelRevKey(parcelID), ParcelID: &parcelID,
			ReversesEntryID: &orig.ID, Memo: "Reversal: " + reason, Lines: lines,
		})
		if err != nil || !created {
			return err
		}
		done = true
		return reverseLegacyDriver(t, rows, parcelID, "Parcel cancelled — earning reversed")
	})
	return done, err
}
