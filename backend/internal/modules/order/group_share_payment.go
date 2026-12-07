package order

// A member pays their share of a split group order from their wallet into the host's wallet.
// The host still pays the order itself, so the rider's and the merchant's money is unchanged.

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/kazi/delivery-platform/internal/models"
)

const walletRefGroupShare = "group_share"

var (
	ErrShareNotMember  = errors.New("you are not a member of this group order")
	ErrShareHost       = errors.New("you are the host: you pay the order itself")
	ErrShareNotOpen    = errors.New("shares can be paid only after the order is placed and while it is not cancelled")
	ErrShareNotSplit   = errors.New("this group order is not split between members")
	ErrSharePaid       = errors.New("you have already paid your share")
	ErrShareNothingDue = errors.New("there is nothing for you to pay")
)

// ShareInfo is what a member sees before paying.
type ShareInfo struct {
	GroupName     string `json:"group_name"`
	OrderNumber   string `json:"order_number"`
	HostName      string `json:"host_name"`
	Amount        int64  `json:"amount"`
	Currency      string `json:"currency"`
	Paid          bool   `json:"paid"`
	WalletBalance int64  `json:"wallet_balance"`
	WalletUsable  bool   `json:"wallet_usable"` // same currency as the order
	Blocked       string `json:"blocked,omitempty"`
}

// checkSharePayable is the whole rule for whether a share may be paid now.
func checkSharePayable(groupStatus, split, orderStatus string, isHost, paid bool, amount int64) error {
	switch {
	case isHost:
		return ErrShareHost
	case paid:
		return ErrSharePaid
	case split != "equal" && split != "per_item":
		return ErrShareNotSplit
	case groupStatus != "submitted" || orderStatus == StatusCancelled || orderStatus == "refunded":
		return ErrShareNotOpen
	case amount <= 0:
		return ErrShareNothingDue
	default:
		return nil
	}
}

type shareContext struct {
	group  models.GroupOrder
	member models.GroupOrderMember
	order  models.Order
}

// loadShare reads the group, the caller's membership and the linked order. With lock set the
// order and member rows are locked, which serialises paying with cancelling.
func loadShare(db *gorm.DB, groupID, userID uuid.UUID, lock bool) (*shareContext, error) {
	row := func() *gorm.DB {
		if lock {
			return db.Clauses(clause.Locking{Strength: "UPDATE"})
		}
		return db
	}
	var c shareContext
	if err := db.First(&c.group, "id = ?", groupID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrShareNotMember
		}
		return nil, err
	}
	if c.group.OrderID == nil {
		return nil, ErrShareNotOpen
	}
	if err := row().First(&c.order, "id = ?", *c.group.OrderID).Error; err != nil {
		return nil, err
	}
	err := row().Where("group_order_id = ? AND user_id = ? AND status <> ?", groupID, userID, "removed").First(&c.member).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrShareNotMember
	}
	return &c, err
}

func (c *shareContext) payable(userID uuid.UUID) error {
	return checkSharePayable(c.group.Status, c.group.BillSplitMode, c.order.Status,
		c.group.MasterUserID == userID, c.member.PaidAt != nil, c.member.ShareAmount)
}

func (s *groupOrderService) MyShare(ctx context.Context, groupID, userID uuid.UUID) (*ShareInfo, error) {
	db := s.db.WithContext(ctx)
	c, err := loadShare(db, groupID, userID, false)
	if err != nil {
		return nil, err
	}
	info := &ShareInfo{
		OrderNumber: c.order.OrderNumber,
		Amount:      c.member.ShareAmount,
		Currency:    c.order.Currency,
		Paid:        c.member.PaidAt != nil,
	}
	var names struct {
		GroupName string
		HostName  string
	}
	if err := db.Raw(`SELECT COALESCE(g.name, '') AS group_name, COALESCE(u.full_name, '') AS host_name
		FROM group_orders g LEFT JOIN users u ON u.id = g.master_user_id WHERE g.id = ?`, groupID).Scan(&names).Error; err != nil {
		return nil, err
	}
	info.GroupName, info.HostName = names.GroupName, names.HostName
	var wallet struct {
		Balance  int64
		Currency string
	}
	if err := db.Raw(`SELECT balance, COALESCE(currency, 'BDT') AS currency FROM wallets WHERE user_id = ? AND is_active`, userID).Scan(&wallet).Error; err != nil {
		return nil, err
	}
	info.WalletBalance, info.WalletUsable = wallet.Balance, strings.EqualFold(wallet.Currency, c.order.Currency)
	if err := c.payable(userID); err != nil && !errors.Is(err, ErrSharePaid) {
		info.Blocked = err.Error()
	}
	return info, nil
}

func (s *groupOrderService) PayShare(ctx context.Context, groupID, userID uuid.UUID) error {
	var host uuid.UUID
	var amount int64
	var orderNumber string
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		c, err := loadShare(tx, groupID, userID, true)
		if err != nil {
			return err
		}
		if err := c.payable(userID); err != nil {
			return err
		}
		host, amount, orderNumber = c.group.MasterUserID, c.member.ShareAmount, c.order.OrderNumber
		if err := moveBetweenWallets(tx, userID, host, amount, c.order.Currency, c.member.ID,
			"Group order share "+orderNumber, "Group order share received "+orderNumber); err != nil {
			return err
		}
		now := time.Now().UTC()
		if err := tx.Exec(`UPDATE group_order_members SET paid_at = ?, payment_method = 'wallet' WHERE id = ?`, now, c.member.ID).Error; err != nil {
			return err
		}
		return tx.Exec(`INSERT INTO group_order_payments (id, group_order_id, member_id, amount, payment_method, payment_status)
			VALUES (?, ?, ?, ?, 'wallet', 'paid')`, uuid.New(), groupID, c.member.ID, amount).Error
	})
	if err != nil {
		return err
	}
	if s.notifier != nil {
		s.notifier.Notify(ctx, host, "GROUP_SHARE_RECEIVED", "Share received",
			fmt.Sprintf("A member paid their share of order %s into your wallet.", orderNumber),
			map[string]interface{}{"group_order_id": groupID.String(), "amount": amount})
	}
	return nil
}

// moveBetweenWallets transfers inside tx. Wallets are locked in user id order so two opposite
// transfers cannot deadlock, and the payer can never go below zero.
func moveBetweenWallets(tx *gorm.DB, from, to uuid.UUID, amount int64, currency string, ref uuid.UUID, fromNote, toNote string) error {
	if err := tx.Exec(`INSERT INTO wallets (id, user_id, balance, currency, is_active, created_at, updated_at)
		VALUES (gen_random_uuid(), ?, 0, ?, true, now(), now()) ON CONFLICT (user_id) DO NOTHING`, to, currency).Error; err != nil {
		return err
	}
	type walletRow struct {
		ID       uuid.UUID
		UserID   uuid.UUID
		Balance  int64
		Currency string
	}
	var rows []walletRow
	if err := tx.Raw(`SELECT id, user_id, balance, COALESCE(currency, 'BDT') AS currency FROM wallets
		WHERE user_id IN (?, ?) AND is_active ORDER BY user_id FOR UPDATE`, from, to).Scan(&rows).Error; err != nil {
		return err
	}
	byUser := map[uuid.UUID]walletRow{}
	for _, w := range rows {
		if !strings.EqualFold(w.Currency, currency) {
			return ErrWalletCurrency
		}
		byUser[w.UserID] = w
	}
	payer, okFrom := byUser[from]
	payee, okTo := byUser[to]
	if !okFrom || !okTo {
		return ErrNoWallet
	}
	if payer.Balance < amount {
		return &InsufficientWalletError{Needed: amount, Balance: payer.Balance}
	}
	steps := []struct {
		wallet walletRow
		delta  int64
		txType string
		note   string
	}{
		{payer, -amount, models.WalletTxDebit, fromNote},
		{payee, amount, models.WalletTxCredit, toNote},
	}
	refType := walletRefGroupShare
	for _, step := range steps {
		if err := tx.Exec(`UPDATE wallets SET balance = balance + ?, updated_at = now() WHERE id = ?`, step.delta, step.wallet.ID).Error; err != nil {
			return err
		}
		note, refID := step.note, ref
		if err := tx.Create(&models.WalletTransaction{
			ID: uuid.New(), WalletID: step.wallet.ID, Type: step.txType, Amount: amount,
			BalanceAfter: step.wallet.Balance + step.delta, ReferenceType: &refType, ReferenceID: &refID,
			Description: &note, CreatedAt: time.Now().UTC(),
		}).Error; err != nil {
			return err
		}
	}
	return nil
}

// reverseGroupShares returns paid shares to members when the group's order is cancelled. If the
// host has already spent the money the order is still cancelled and the share is flagged for support.
func reverseGroupShares(tx *gorm.DB, orderID uuid.UUID) error {
	var paid []struct {
		ID       uuid.UUID
		MemberID uuid.UUID
		Amount   int64
		Member   uuid.UUID
		Host     uuid.UUID
		Currency string
		Number   string
	}
	if err := tx.Raw(`
		SELECT p.id, p.member_id, p.amount, m.user_id AS member, g.master_user_id AS host,
		       o.currency, o.order_number AS number
		FROM group_order_payments p
		JOIN group_orders g ON g.id = p.group_order_id
		JOIN group_order_members m ON m.id = p.member_id
		JOIN orders o ON o.id = g.order_id
		WHERE g.order_id = ? AND p.payment_status = 'paid' AND p.payment_method = 'wallet'
		FOR UPDATE OF p`, orderID).Scan(&paid).Error; err != nil {
		return err
	}
	for _, p := range paid {
		err := moveBetweenWallets(tx, p.Host, p.Member, p.Amount, p.Currency, p.MemberID,
			"Group order share returned "+p.Number, "Group order share refund "+p.Number)
		var short *InsufficientWalletError
		if errors.As(err, &short) || errors.Is(err, ErrNoWallet) || errors.Is(err, ErrWalletCurrency) {
			log.Printf("[group-order] share %s of order %s needs manual refund: %v", p.ID, p.Number, err)
			if err := tx.Exec(`UPDATE group_order_payments SET gateway_response = '{"refund_due": true}'::jsonb WHERE id = ?`, p.ID).Error; err != nil {
				return err
			}
			continue
		}
		if err != nil {
			return err
		}
		if err := tx.Exec(`UPDATE group_order_payments SET payment_status = 'refunded' WHERE id = ?`, p.ID).Error; err != nil {
			return err
		}
	}
	return nil
}
