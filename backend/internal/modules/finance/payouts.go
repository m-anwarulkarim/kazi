package finance

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// PayoutKind says whose payout this is. Rider cashouts and merchant payouts share one money
// lifecycle: hold -> (approve) -> complete, or hold -> release.
type PayoutKind string

const (
	KindRider    PayoutKind = "rider"
	KindMerchant PayoutKind = "merchant"
)

const (
	StatusPending        = "pending"
	StatusProcessing     = "processing"
	StatusAwaitingSecond = "awaiting_second_approval"
	StatusCompleted      = "completed"
)

// HeldStatusesSQL lists the statuses whose amount is still reserved against the balance.
const HeldStatusesSQL = "'pending','processing','awaiting_second_approval'"

// HeldOrDoneStatusesSQL adds completed payouts (used for daily-cap checks).
const HeldOrDoneStatusesSQL = HeldStatusesSQL + ",'completed'"

// PayoutError is a business-rule rejection that handlers can turn into a proper status code
// together with machine-readable extras (for example how much cash a rider must deposit).
type PayoutError struct {
	Code    string
	HTTP    int
	Message string
	Extra   map[string]any
}

func (e *PayoutError) Error() string { return e.Message }

// AsPayoutError unwraps a *PayoutError from err.
func AsPayoutError(err error) (*PayoutError, bool) {
	var pe *PayoutError
	if errors.As(err, &pe) {
		return pe, true
	}
	return nil, false
}

func payableAccount(k PayoutKind) Account {
	if k == KindRider {
		return AccRiderPayable
	}
	return AccMerchantPayable
}

func payoutKey(stage string, k PayoutKind, id uuid.UUID) string {
	return fmt.Sprintf("payout:%s:%s:%s", stage, k, id)
}

// ── Journal postings ────────────────────────────────────────────────────────

// PostPayoutHold reserves the amount: the owner's payable drops and the money sits in
// payouts_clearing until the payout completes or is released.
func PostPayoutHold(ctx context.Context, tx *gorm.DB, kind PayoutKind, ownerID, payoutID uuid.UUID, amount int64) error {
	if amount <= 0 {
		return errors.New("finance: payout amount must be positive")
	}
	_, _, err := Post(ctx, tx, Entry{
		Type:           "payout_hold",
		IdempotencyKey: payoutKey("hold", kind, payoutID),
		Memo:           fmt.Sprintf("%s payout hold", kind),
		Metadata:       map[string]any{"payout_id": payoutID.String(), "kind": string(kind)},
		Lines: []Line{
			Dr(payableAccount(kind), &ownerID, amount, "payout_hold"),
			Cr(AccPayoutsClearing, &ownerID, amount, "payout_hold"),
		},
	})
	return err
}

func findEntryID(ctx context.Context, tx *gorm.DB, key string) (uuid.UUID, error) {
	var id uuid.UUID
	err := tx.WithContext(ctx).Raw(`SELECT id FROM fin_journal_entries WHERE idempotency_key = ?`, key).Row().Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return uuid.Nil, nil
	}
	return id, err
}

// PostPayoutRelease undoes a hold with a reversal entry (cancel, reject or fail). It is a no-op
// for payouts created before the engine existed (no hold was ever posted) and idempotent.
func PostPayoutRelease(ctx context.Context, tx *gorm.DB, kind PayoutKind, ownerID, payoutID uuid.UUID, reason string) error {
	holdID, err := findEntryID(ctx, tx, payoutKey("hold", kind, payoutID))
	if err != nil {
		return err
	}
	if holdID == uuid.Nil {
		return nil
	}
	var amount int64
	if err := tx.WithContext(ctx).Raw(
		`SELECT total_amount FROM fin_journal_entries WHERE id = ?`, holdID).Scan(&amount).Error; err != nil {
		return err
	}
	_, _, err = Post(ctx, tx, Entry{
		Type:            "payout_release",
		IdempotencyKey:  payoutKey("release", kind, payoutID),
		ReversesEntryID: &holdID,
		Memo:            "Payout released: " + reason,
		Metadata:        map[string]any{"payout_id": payoutID.String(), "kind": string(kind), "reason": reason},
		Lines: []Line{
			Dr(AccPayoutsClearing, &ownerID, amount, "payout_release"),
			Cr(payableAccount(kind), &ownerID, amount, "payout_release"),
		},
	})
	return err
}

// PostPayoutComplete moves the held money out: cash leaves the platform for (amount - fee) and
// the fee is booked as platform revenue. If the payout predates the engine (no hold) the hold is
// posted first so the books stay consistent.
func PostPayoutComplete(ctx context.Context, tx *gorm.DB, kind PayoutKind, ownerID, payoutID uuid.UUID, amount, fee int64) error {
	if fee < 0 || fee > amount {
		return errors.New("finance: invalid payout fee")
	}
	if err := PostPayoutHold(ctx, tx, kind, ownerID, payoutID, amount); err != nil {
		return err
	}
	_, _, err := Post(ctx, tx, Entry{
		Type:           "payout_complete",
		IdempotencyKey: payoutKey("complete", kind, payoutID),
		Memo:           fmt.Sprintf("%s payout completed", kind),
		Metadata:       map[string]any{"payout_id": payoutID.String(), "kind": string(kind), "fee": fee},
		Lines: []Line{
			Dr(AccPayoutsClearing, &ownerID, amount, "payout_complete"),
			Cr(AccPlatformCash, nil, amount-fee, "payout_cash_out"),
			Cr(AccRevenuePayoutFees, nil, fee, "payout_fee"),
		},
	})
	return err
}

// ── Approvals (maker/checker) ───────────────────────────────────────────────

// RequiredApprovals is 2 for payouts above the dual-approval threshold, otherwise 1.
func RequiredApprovals(amount int64, cfg Config) int {
	if cfg.PayoutDualApprovalThreshold > 0 && amount > cfg.PayoutDualApprovalThreshold {
		return 2
	}
	return 1
}

type ApprovalState struct {
	Approvals int
	Required  int
	Final     bool
}

// RecordApproval stores one admin's approval. The same admin cannot approve twice, so a large
// payout always needs two different people. Call it inside the transaction that holds the
// payout row lock.
func RecordApproval(ctx context.Context, tx *gorm.DB, kind PayoutKind, payoutID, adminID uuid.UUID, amount int64, cfg Config) (*ApprovalState, error) {
	required := RequiredApprovals(amount, cfg)
	var existing int64
	if err := tx.WithContext(ctx).Raw(`
		SELECT COUNT(DISTINCT admin_id) FROM payout_approvals
		WHERE payout_kind = ? AND payout_id = ? AND action = 'approve'`, string(kind), payoutID).Scan(&existing).Error; err != nil {
		return nil, err
	}
	if int(existing) >= required {
		return &ApprovalState{Approvals: int(existing), Required: required, Final: true}, nil
	}
	res := tx.WithContext(ctx).Exec(`
		INSERT INTO payout_approvals (payout_kind, payout_id, admin_id, action)
		VALUES (?, ?, ?, 'approve') ON CONFLICT DO NOTHING`, string(kind), payoutID, adminID)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, &PayoutError{
			Code: "already_approved_by_you", HTTP: http.StatusConflict,
			Message: "আপনি ইতিমধ্যে এটি অনুমোদন করেছেন, দ্বিতীয় অনুমোদন অন্য অ্যাডমিনকে দিতে হবে | You already approved this payout; a different admin must give the second approval",
		}
	}
	var n int64
	if err := tx.WithContext(ctx).Raw(`
		SELECT COUNT(DISTINCT admin_id) FROM payout_approvals
		WHERE payout_kind = ? AND payout_id = ? AND action = 'approve'`, string(kind), payoutID).Scan(&n).Error; err != nil {
		return nil, err
	}
	req := RequiredApprovals(amount, cfg)
	return &ApprovalState{Approvals: int(n), Required: req, Final: int(n) >= req}, nil
}

// RecordRejection stores the admin decision for the audit trail.
func RecordRejection(ctx context.Context, tx *gorm.DB, kind PayoutKind, payoutID, adminID uuid.UUID, note string) error {
	return tx.WithContext(ctx).Exec(`
		INSERT INTO payout_approvals (payout_kind, payout_id, admin_id, action, note)
		VALUES (?, ?, ?, 'reject', NULLIF(?, '')) ON CONFLICT DO NOTHING`, string(kind), payoutID, adminID, note).Error
}

// ApprovalCounts returns distinct approver counts per payout id.
func ApprovalCounts(ctx context.Context, db *gorm.DB, kind PayoutKind, ids []uuid.UUID) (map[uuid.UUID]int, error) {
	out := map[uuid.UUID]int{}
	if len(ids) == 0 {
		return out, nil
	}
	var rows []struct {
		PayoutID uuid.UUID `gorm:"column:payout_id"`
		N        int       `gorm:"column:n"`
	}
	if err := db.WithContext(ctx).Raw(`
		SELECT payout_id, COUNT(DISTINCT admin_id)::int AS n FROM payout_approvals
		WHERE payout_kind = ? AND action = 'approve' AND payout_id IN ? GROUP BY payout_id`, string(kind), ids).Scan(&rows).Error; err != nil {
		return nil, err
	}
	for _, r := range rows {
		out[r.PayoutID] = r.N
	}
	return out, nil
}

// ── New payout account hold ─────────────────────────────────────────────────

// CheckPayoutAccount enforces the cooling-off period for a payout account that has never been
// paid before. The first sighting is recorded (outside any caller transaction, so it survives
// the rejection); once the hold hours pass, the account is trusted. Wallet payouts are exempt.
func CheckPayoutAccount(ctx context.Context, db *gorm.DB, kind PayoutKind, ownerID uuid.UUID, method, accountNumber string, cfg Config, now time.Time) *PayoutError {
	method = strings.ToLower(strings.TrimSpace(method))
	accountNumber = strings.TrimSpace(accountNumber)
	if method == "wallet" || accountNumber == "" || cfg.PayoutAccountHoldHours <= 0 {
		return nil
	}

	var paidBefore int64
	table, ownerCol := "driver_cashout_requests", "driver_id"
	if kind == KindMerchant {
		table, ownerCol = "merchant_payouts", "merchant_id"
	}
	if err := db.WithContext(ctx).Raw(fmt.Sprintf(`
		SELECT COUNT(*) FROM %s WHERE %s = ? AND method = ? AND account_number = ? AND status = 'completed'`,
		table, ownerCol), ownerID, method, accountNumber).Scan(&paidBefore).Error; err == nil && paidBefore > 0 {
		return nil
	}

	var firstSeen time.Time
	if err := db.WithContext(ctx).Raw(`
		INSERT INTO payout_accounts_seen (owner_kind, owner_id, method, account_number, first_seen_at)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT (owner_kind, owner_id, method, account_number) DO UPDATE SET owner_kind = EXCLUDED.owner_kind
		RETURNING first_seen_at`, string(kind), ownerID, method, accountNumber, now).Scan(&firstSeen).Error; err != nil {
		return nil // fail open on bookkeeping errors; amounts and approvals still protect the money
	}
	releaseAt := firstSeen.Add(time.Duration(cfg.PayoutAccountHoldHours) * time.Hour)
	if now.Before(releaseAt) {
		return &PayoutError{
			Code: "payout_account_on_hold", HTTP: http.StatusLocked,
			Message: fmt.Sprintf("নতুন পেআউট অ্যাকাউন্ট নিরাপত্তার জন্য %d ঘণ্টা অপেক্ষমাণ থাকে | New payout accounts are on a %d-hour safety hold", cfg.PayoutAccountHoldHours, cfg.PayoutAccountHoldHours),
			Extra:   map[string]any{"available_at": releaseAt.UTC().Format(time.RFC3339), "hold_hours": cfg.PayoutAccountHoldHours},
		}
	}
	return nil
}

// ── Fees ────────────────────────────────────────────────────────────────────

// PayoutFee is the platform fee charged on an MFS payout; bank and wallet payouts are free.
func PayoutFee(method string, amount int64, pct float64) int64 {
	switch strings.ToLower(method) {
	case "bkash", "nagad", "rocket":
		return mulBP(amount, bpFromPct(pct))
	}
	return 0
}

// ── Balances ────────────────────────────────────────────────────────────────

const merchantReserveWindowDays = 14

var bst = time.FixedZone("BST", 6*3600)

// CycleStart is the start of the current settlement cycle in Bangladesh time: today for a daily
// cycle, the most recent Monday for a weekly one.
func CycleStart(now time.Time, cycle string) time.Time {
	n := now.In(bst)
	day := time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, bst)
	if cycle == "daily" {
		return day.UTC()
	}
	back := (int(day.Weekday()) + 6) % 7 // Monday = 0
	return day.AddDate(0, 0, -back).UTC()
}

// MerchantBalances is the merchant's money position, derived from the settlement ledger (net of
// commission, VAT and tips) minus payouts. A refund after payout shows up as a negative Signed
// balance (clawback) that future earnings pay down before anything new can be withdrawn.
type MerchantBalances struct {
	LedgerNet             int64     `json:"ledger_net"`
	PaidOut               int64     `json:"paid_out"`
	Held                  int64     `json:"held"`
	Signed                int64     `json:"signed_balance"`
	Reserve               int64     `json:"reserve"`
	Available             int64     `json:"available"`         // instant (wallet) payouts
	SettledAvailable      int64     `json:"settled_available"` // bank / MFS payouts (settled cycles only)
	ClawbackDue           int64     `json:"clawback_due"`
	UnsettledLegacyOrders int64     `json:"unsettled_legacy_orders"`
	CycleStart            time.Time `json:"cycle_start"`
	Cycle                 string    `json:"settlement_cycle"`
}

func GetMerchantBalances(ctx context.Context, db *gorm.DB, merchantID uuid.UUID, cfg Config, now time.Time) (*MerchantBalances, error) {
	b := &MerchantBalances{Cycle: cfg.SettlementCycle, CycleStart: CycleStart(now, cfg.SettlementCycle)}

	if err := db.WithContext(ctx).Raw(`
		SELECT COALESCE(SUM(net_to_merchant), 0)::bigint FROM merchant_commission_ledger WHERE merchant_id = ?`,
		merchantID).Scan(&b.LedgerNet).Error; err != nil {
		return nil, err
	}
	var recentNet, settledNet int64
	if err := db.WithContext(ctx).Raw(`
		SELECT COALESCE(SUM(net_to_merchant) FILTER (WHERE created_at >= ?), 0)::bigint,
		       COALESCE(SUM(net_to_merchant) FILTER (WHERE created_at < ?), 0)::bigint
		FROM merchant_commission_ledger WHERE merchant_id = ?`,
		now.AddDate(0, 0, -merchantReserveWindowDays), b.CycleStart, merchantID).Row().Scan(&recentNet, &settledNet); err != nil {
		return nil, err
	}
	if err := db.WithContext(ctx).Raw(`
		SELECT COALESCE(SUM(amount) FILTER (WHERE status = 'completed'), 0)::bigint,
		       COALESCE(SUM(amount) FILTER (WHERE status IN (`+HeldStatusesSQL+`)), 0)::bigint
		FROM merchant_payouts WHERE merchant_id = ?`, merchantID).Row().Scan(&b.PaidOut, &b.Held); err != nil {
		return nil, err
	}
	_ = db.WithContext(ctx).Raw(`
		SELECT COUNT(*) FROM orders o
		WHERE o.merchant_id = ? AND o.status = 'delivered'
		  AND NOT EXISTS (SELECT 1 FROM merchant_commission_ledger l WHERE l.order_id = o.id)`, merchantID).Scan(&b.UnsettledLegacyOrders).Error

	deriveMerchantBalances(b, recentNet, settledNet, cfg)
	return b, nil
}

// deriveMerchantBalances fills the computed fields from the raw ledger sums. Pure, so it can be
// tested without a database. Available amounts are never negative; a negative Signed balance is
// reported as ClawbackDue and must be paid down by new earnings before anything can be withdrawn.
func deriveMerchantBalances(b *MerchantBalances, recentNet, settledNet int64, cfg Config) {
	b.Signed = b.LedgerNet - b.PaidOut - b.Held
	b.ClawbackDue = 0
	if b.Signed < 0 {
		b.ClawbackDue = -b.Signed
	}
	b.Reserve = 0
	if recentNet > 0 {
		b.Reserve = mulBP(recentNet, bpFromPct(cfg.MerchantReservePct))
	}
	b.Available = maxInt64(0, b.Signed-b.Reserve)
	settledSigned := settledNet - b.PaidOut - b.Held - b.Reserve
	b.SettledAvailable = maxInt64(0, minInt64(settledSigned, b.Available))
}

func maxInt64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}

func minInt64(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}

// RiderBalances is the rider's money position. Cash the rider still holds for the platform is
// netted against what the platform owes: Available = earnings - requested/paid - cash held.
type RiderBalances struct {
	TotalEarnings int64 `json:"total_earnings"`
	Held          int64 `json:"pending"`
	PaidOut       int64 `json:"paid_out"`
	CashHeld      int64 `json:"cash_held"`
	Gross         int64 `json:"gross_unpaid"`      // earnings not yet requested or paid
	CashNetted    int64 `json:"cash_netted"`       // part of Gross reserved against held cash
	DepositNeeded int64 `json:"deposit_required"`  // cash the rider must hand in before withdrawing
	Available     int64 `json:"available_balance"` // withdrawable now
}

func ComputeRiderBalances(totalEarnings, held, paid, cashHeld int64) RiderBalances {
	b := RiderBalances{TotalEarnings: totalEarnings, Held: held, PaidOut: paid, CashHeld: cashHeld}
	b.Gross = maxInt64(0, totalEarnings-held-paid)
	b.CashNetted = minInt64(cashHeld, b.Gross)
	b.DepositNeeded = maxInt64(0, cashHeld-b.Gross)
	b.Available = b.Gross - b.CashNetted
	return b
}

func GetRiderBalances(ctx context.Context, db *gorm.DB, driverID uuid.UUID) (*RiderBalances, error) {
	var earnings int64
	if err := db.WithContext(ctx).Raw(`SELECT COALESCE(total_earnings,0)::bigint FROM drivers WHERE id = ?`, driverID).Scan(&earnings).Error; err != nil {
		return nil, err
	}
	var held, paid int64
	if err := db.WithContext(ctx).Raw(`
		SELECT COALESCE(SUM(amount) FILTER (WHERE status IN (`+HeldStatusesSQL+`)), 0)::bigint,
		       COALESCE(SUM(amount) FILTER (WHERE status = 'completed'), 0)::bigint
		FROM driver_cashout_requests WHERE driver_id = ?`, driverID).Row().Scan(&held, &paid); err != nil {
		return nil, err
	}
	b := ComputeRiderBalances(earnings, held, paid, RiderCashHeld(ctx, db, driverID))
	return &b, nil
}

// RiderWithdrawalBlock returns the rejection to show when a rider asks for more than they can
// withdraw, telling them exactly how much cash to deposit when held cash exceeds earnings.
func RiderWithdrawalBlock(b RiderBalances, requested int64) *PayoutError {
	if requested <= b.Available {
		return nil
	}
	if b.CashHeld > 0 && b.DepositNeeded > 0 {
		return &PayoutError{
			Code: "cash_deposit_required", HTTP: http.StatusConflict,
			Message: fmt.Sprintf("আপনার কাছে ক্যাশ জমা আছে, আগে ৳%.2f জমা দিন | You hold platform cash; deposit ৳%.2f before withdrawing", float64(b.DepositNeeded)/100, float64(b.DepositNeeded)/100),
			Extra:   map[string]any{"cash_held": b.CashHeld, "deposit_required": b.DepositNeeded, "available_balance": b.Available},
		}
	}
	return &PayoutError{
		Code: "insufficient_balance", HTTP: http.StatusBadRequest,
		Message: "পর্যাপ্ত ব্যালেন্স নেই | Insufficient balance",
		Extra:   map[string]any{"available_balance": b.Available, "cash_held": b.CashHeld, "cash_netted": b.CashNetted},
	}
}

// MerchantWithdrawalBlock explains why a merchant cannot withdraw the requested amount: a refund
// clawback still being paid down, the settlement cycle not having closed yet, or plain shortage.
func MerchantWithdrawalBlock(b *MerchantBalances, requested int64, instant bool) *PayoutError {
	avail := b.SettledAvailable
	if instant {
		avail = b.Available
	}
	if requested <= avail {
		return nil
	}
	extra := map[string]any{
		"available_balance": avail,
		"instant_available": b.Available,
		"settled_available": b.SettledAvailable,
		"reserve":           b.Reserve,
		"clawback_due":      b.ClawbackDue,
		"settlement_cycle":  b.Cycle,
		"cycle_start":       b.CycleStart.UTC().Format(time.RFC3339),
		"requested":         requested,
		"unsettled_orders":  b.UnsettledLegacyOrders,
	}
	if b.ClawbackDue > 0 {
		return &PayoutError{
			Code: "clawback_due", HTTP: http.StatusConflict, Extra: extra,
			Message: fmt.Sprintf("রিফান্ডের কারণে ৳%.2f সমন্বয় বাকি, নতুন আয় থেকে আগে তা কাটা হবে | ৳%.2f is owed back from earlier refunds and is netted against new earnings first", float64(b.ClawbackDue)/100, float64(b.ClawbackDue)/100),
		}
	}
	if !instant && b.Available > avail && requested <= b.Available {
		return &PayoutError{
			Code: "settlement_cycle_open", HTTP: http.StatusConflict, Extra: extra,
			Message: "এই আয় এখনো সেটেলমেন্ট চক্রে আসেনি, ব্যাংক/এমএফএস পেআউট চক্র শেষে পাবেন; এখনই চাইলে কাজী ওয়ালেট বেছে নিন | This income is still in the current settlement cycle; bank/MFS payouts open after it closes, or choose KAZI Wallet for an instant transfer",
		}
	}
	return &PayoutError{
		Code: "insufficient_balance", HTTP: http.StatusBadRequest, Extra: extra,
		Message: "পর্যাপ্ত ব্যালেন্স নেই | Insufficient balance",
	}
}
