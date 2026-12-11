package order

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const walletRefOrder = "order"

func isWalletOrder(o *models.Order) bool {
	return o != nil && o.PaymentMethod != nil && strings.EqualFold(*o.PaymentMethod, PaymentMethodWallet)
}

// debitWalletForOrder charges the customer's wallet inside the order-creation transaction.
// The wallet row is locked and the balance re-checked in the UPDATE so concurrent checkouts
// can never overdraw it. On success the order is marked paid.
func debitWalletForOrder(tx *gorm.DB, o *models.Order) error {
	if !isWalletOrder(o) || o.TotalAmount <= 0 {
		return nil
	}
	var w models.Wallet
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("user_id = ? AND is_active = true", o.UserID).First(&w).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNoWallet
		}
		return err
	}
	// Never mix currencies: a GBP order cannot be paid from a BDT wallet (or the reverse).
	var walletCur string
	if err := tx.Raw(`SELECT COALESCE(currency, 'BDT') FROM wallets WHERE id = ?`, w.ID).Scan(&walletCur).Error; err != nil {
		return err
	}
	if orderCur := strings.ToUpper(strings.TrimSpace(o.Currency)); orderCur != "" && !strings.EqualFold(walletCur, orderCur) {
		return ErrWalletCurrency
	}
	if w.Balance < o.TotalAmount {
		return &InsufficientWalletError{Needed: o.TotalAmount, Balance: w.Balance}
	}
	res := tx.Model(&models.Wallet{}).Where("id = ? AND balance >= ?", w.ID, o.TotalAmount).
		Updates(map[string]interface{}{
			"balance":    gorm.Expr("balance - ?", o.TotalAmount),
			"updated_at": time.Now().UTC(),
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return &InsufficientWalletError{Needed: o.TotalAmount, Balance: w.Balance}
	}

	refType := walletRefOrder
	desc := fmt.Sprintf("Order payment %s", o.OrderNumber)
	orderID := o.ID
	entry := models.WalletTransaction{
		ID:            uuid.New(),
		WalletID:      w.ID,
		Type:          models.WalletTxDebit,
		Amount:        o.TotalAmount,
		BalanceAfter:  w.Balance - o.TotalAmount,
		ReferenceType: &refType,
		ReferenceID:   &orderID,
		Description:   &desc,
		CreatedAt:     time.Now().UTC(),
	}
	if err := tx.Create(&entry).Error; err != nil {
		return err
	}
	o.PaymentStatus = PaymentStatusPaid
	return nil
}

// refundWalletForOrder returns a wallet-paid order's money to the customer. It is idempotent:
// the order row is locked, only a paid wallet order is refunded, and it is then marked refunded.
func refundWalletForOrder(tx *gorm.DB, orderID uuid.UUID) error {
	var o models.Order
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&o, "id = ?", orderID).Error; err != nil {
		return err
	}
	// members' shares of a group order go back whichever way the order itself was paid
	if err := reverseGroupShares(tx, orderID); err != nil {
		return err
	}
	if !isWalletOrder(&o) || o.PaymentStatus != PaymentStatusPaid || o.TotalAmount <= 0 {
		return nil
	}

	var already int64
	if err := tx.Model(&models.WalletTransaction{}).
		Where("reference_type = ? AND reference_id = ? AND type = ?", walletRefOrder, o.ID, models.WalletTxRefund).
		Count(&already).Error; err != nil {
		return err
	}
	if already == 0 {
		var w models.Wallet
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("user_id = ?", o.UserID).First(&w).Error; err != nil {
			return err
		}
		// Never refund more than was actually debited from this customer's wallet for this order.
		var totalDebited int64
		_ = tx.Model(&models.WalletTransaction{}).
			Select("COALESCE(SUM(ABS(amount)), 0)").
			Where("wallet_id = ? AND reference_id = ? AND reference_type IN ? AND type = ?",
				w.ID, o.ID, []string{walletRefOrder, "order_tip"}, models.WalletTxDebit).
			Scan(&totalDebited).Error
		refundAmount := o.TotalAmount
		if totalDebited > 0 && refundAmount > totalDebited {
			refundAmount = totalDebited
		}
		if refundAmount <= 0 {
			return nil
		}

		newBalance := w.Balance + refundAmount
		if err := tx.Model(&models.Wallet{}).Where("id = ?", w.ID).
			Updates(map[string]interface{}{"balance": newBalance, "updated_at": time.Now().UTC()}).Error; err != nil {
			return err
		}
		refType := walletRefOrder
		desc := fmt.Sprintf("Refund for cancelled order %s", o.OrderNumber)
		refID := o.ID
		entry := models.WalletTransaction{
			ID:            uuid.New(),
			WalletID:      w.ID,
			Type:          models.WalletTxRefund,
			Amount:        refundAmount,
			BalanceAfter:  newBalance,
			ReferenceType: &refType,
			ReferenceID:   &refID,
			Description:   &desc,
			CreatedAt:     time.Now().UTC(),
		}
		if err := tx.Create(&entry).Error; err != nil {
			return err
		}
	}
	return tx.Model(&models.Order{}).Where("id = ?", o.ID).
		Updates(map[string]interface{}{"payment_status": PaymentStatusRefunded, "updated_at": time.Now().UTC()}).Error
}
