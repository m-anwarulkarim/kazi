// Package finance is the single source of truth for money movement: an append-only,
// always-balanced double-entry journal plus the settlement rules (commission, tax, rider pay,
// tips, subsidies, COD cash liability) that post to it. All amounts are BIGINT paisa.
package finance

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Account string

const (
	AccCustomerClearing  Account = "customer_payments_clearing"
	AccCODReceivable     Account = "cod_receivable"
	AccRiderCashLiab     Account = "rider_cash_liability"
	AccMerchantPayable   Account = "merchant_payable"
	AccRiderPayable      Account = "rider_payable"
	AccTaxPayable        Account = "tax_payable"
	AccTipPayable        Account = "tip_payable"
	AccRevenueCommission Account = "platform_revenue_commission"
	AccRevenueFees       Account = "platform_revenue_fees"
	AccRevenuePayoutFees Account = "platform_revenue_payout_fees"
	AccSubsidy           Account = "platform_subsidy"
	AccPromoExpense      Account = "platform_promo_expense"
	AccRefunds           Account = "refunds"
	AccPayoutsClearing   Account = "payouts_clearing"
	AccPlatformCash      Account = "platform_cash"
)

// debitNormal accounts (assets / expenses) grow with debits; all others grow with credits.
var debitNormal = map[Account]bool{
	AccCustomerClearing: true,
	AccCODReceivable:    true,
	AccRiderCashLiab:    true,
	AccSubsidy:          true,
	AccPromoExpense:     true,
	AccRefunds:          true,
	AccPayoutsClearing:  true,
	AccPlatformCash:     true,
}

var validAccounts = map[Account]bool{
	AccMerchantPayable:   true,
	AccRiderPayable:      true,
	AccTaxPayable:        true,
	AccTipPayable:        true,
	AccRevenueCommission: true,
	AccRevenueFees:       true,
	AccRevenuePayoutFees: true,
}

func init() {
	for a := range debitNormal {
		validAccounts[a] = true
	}
}

const (
	DirDebit  = "D"
	DirCredit = "C"
)

type Line struct {
	Account   Account
	OwnerID   *uuid.UUID
	Direction string
	Amount    int64
	LineType  string
}

func Dr(acc Account, owner *uuid.UUID, amount int64, lineType string) Line {
	return Line{Account: acc, OwnerID: owner, Direction: DirDebit, Amount: amount, LineType: lineType}
}

func Cr(acc Account, owner *uuid.UUID, amount int64, lineType string) Line {
	return Line{Account: acc, OwnerID: owner, Direction: DirCredit, Amount: amount, LineType: lineType}
}

type Entry struct {
	Type            string
	IdempotencyKey  string
	OrderID         *uuid.UUID
	RideID          *uuid.UUID
	ParcelID        *uuid.UUID
	ReversesEntryID *uuid.UUID
	Memo            string
	Metadata        map[string]any
	Lines           []Line
	At              time.Time
}

var (
	ErrUnbalanced = errors.New("finance: journal entry is not balanced")
	ErrEmptyEntry = errors.New("finance: journal entry has no postable lines")
)

// normalize drops zero-amount lines, validates the rest and returns the entry total (sum of debits).
func (e *Entry) normalize() (int64, error) {
	if strings.TrimSpace(e.IdempotencyKey) == "" || strings.TrimSpace(e.Type) == "" {
		return 0, errors.New("finance: entry type and idempotency key are required")
	}
	kept := e.Lines[:0:0]
	var debits, credits int64
	for _, l := range e.Lines {
		if l.Amount == 0 {
			continue
		}
		if l.Amount < 0 {
			return 0, fmt.Errorf("finance: negative amount on %s line", l.Account)
		}
		if !validAccounts[l.Account] {
			return 0, fmt.Errorf("finance: unknown account %q", l.Account)
		}
		switch l.Direction {
		case DirDebit:
			debits += l.Amount
		case DirCredit:
			credits += l.Amount
		default:
			return 0, fmt.Errorf("finance: invalid direction %q", l.Direction)
		}
		kept = append(kept, l)
	}
	if len(kept) < 2 {
		return 0, ErrEmptyEntry
	}
	if debits != credits {
		return 0, fmt.Errorf("%w: debits=%d credits=%d", ErrUnbalanced, debits, credits)
	}
	e.Lines = kept
	return debits, nil
}

func dateOf(t time.Time) time.Time {
	t = t.UTC()
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// Post writes one balanced entry atomically. It is idempotent on IdempotencyKey: a repeat (or a
// concurrent duplicate) returns the existing entry id with created=false and writes nothing.
// Pass a *gorm.DB that is already inside a transaction to make the entry part of it.
func Post(ctx context.Context, tx *gorm.DB, e Entry) (id uuid.UUID, created bool, err error) {
	total, err := e.normalize()
	if err != nil {
		return uuid.Nil, false, err
	}
	at := e.At
	if bt, ok := backfillAt(ctx); ok {
		if e.Metadata == nil {
			e.Metadata = map[string]any{}
		}
		e.Metadata["backfill"] = true
		if at.IsZero() && !bt.IsZero() {
			at = bt.UTC()
		}
	}
	if at.IsZero() {
		at = time.Now().UTC()
	}
	period := dateOf(at)

	err = tx.WithContext(ctx).Transaction(func(t *gorm.DB) error {
		newID := uuid.New()
		meta := "{}"
		if len(e.Metadata) > 0 {
			if b, mErr := json.Marshal(e.Metadata); mErr == nil {
				meta = string(b)
			}
		}
		res := t.Exec(`
			INSERT INTO fin_journal_entries
				(id, entry_type, idempotency_key, order_id, ride_id, parcel_id, reverses_entry_id, memo, metadata, total_amount, period_date, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?::jsonb, ?, ?, ?)
			ON CONFLICT (idempotency_key) DO NOTHING`,
			newID, e.Type, e.IdempotencyKey, e.OrderID, e.RideID, e.ParcelID, e.ReversesEntryID, e.Memo, meta, total, period, at)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return t.Raw(`SELECT id FROM fin_journal_entries WHERE idempotency_key = ?`, e.IdempotencyKey).Row().Scan(&id)
		}

		placeholders := make([]string, 0, len(e.Lines))
		args := make([]any, 0, len(e.Lines)*11)
		for _, l := range e.Lines {
			placeholders = append(placeholders, "(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)")
			args = append(args, uuid.New(), newID, string(l.Account), l.OwnerID, l.Direction, l.Amount, l.LineType, e.OrderID, e.RideID, e.ParcelID, period)
		}
		if err := t.Exec(`
			INSERT INTO fin_journal_lines
				(id, entry_id, account, owner_id, direction, amount, line_type, order_id, ride_id, parcel_id, period_date)
			VALUES `+strings.Join(placeholders, ", "), args...).Error; err != nil {
			return err
		}
		id = newID
		created = true
		return nil
	})
	if err != nil {
		return uuid.Nil, false, err
	}
	return id, created, nil
}
