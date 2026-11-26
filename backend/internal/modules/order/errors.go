package order

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/kazi/delivery-platform/internal/models"
)

var (
	ErrInvalidTransition = errors.New("invalid order status transition")
	ErrTooManyOpenOrders = errors.New("too many open orders")
	ErrNoWallet          = errors.New("no active wallet")
	ErrWalletCurrency    = errors.New("wallet currency does not match the order currency")
	ErrOutOfDeliveryZone = errors.New("delivery address is out of range")
	ErrReviewExists      = errors.New("review already exists")
)

// TransitionError explains why a status change was refused.
type TransitionError struct {
	From, To string
	Msg      string
}

func (e *TransitionError) Error() string { return e.Msg }
func (e *TransitionError) Unwrap() error { return ErrInvalidTransition }

// DuplicateOrderError carries the order that already satisfies a repeated checkout.
type DuplicateOrderError struct {
	Order *models.Order
}

func (e *DuplicateOrderError) Error() string { return "duplicate order submission" }

// InsufficientWalletError is returned when a wallet cannot cover the order total.
type InsufficientWalletError struct {
	Needed, Balance int64
}

func (e *InsufficientWalletError) Error() string {
	return fmt.Sprintf("ওয়ালেটে পর্যাপ্ত ব্যালেন্স নেই (প্রয়োজন ৳%d, আছে ৳%d) | Insufficient wallet balance (need ৳%d, have ৳%d)",
		e.Needed/100, e.Balance/100, e.Needed/100, e.Balance/100)
}

// DeliveryRangeError is returned when the drop-off is beyond the merchant's delivery radius.
type DeliveryRangeError struct {
	DistanceKm, MaxKm float64
}

func (e *DeliveryRangeError) Error() string {
	return fmt.Sprintf("Delivery address is outside this restaurant's delivery range (%.1f km, max %.0f km)",
		e.DistanceKm, e.MaxKm)
}
func (e *DeliveryRangeError) Unwrap() error { return ErrOutOfDeliveryZone }

const (
	msgTooManyOpenOrders = "You have too many active orders, please wait for earlier ones to finish"
	msgNoWallet          = "No active wallet found, top up your wallet or choose another payment method"
	msgReviewExists      = "You have already reviewed this order"
	msgDBConflict        = "This request was already processed or conflicts with existing data"
	msgDBReference       = "Some referenced data (item, restaurant or order) does not exist"
	msgDBInvalid         = "The request contains invalid data"
)

// MapDBError converts a raw PostgreSQL error into a clean client status and message.
func MapDBError(err error) (int, string, bool) {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return mapSQLState(pgErr.Code, pgErr.ConstraintName)
	}
	s := err.Error()
	for _, code := range []string{"23505", "23503", "23514", "23502", "22P02"} {
		if strings.Contains(s, "SQLSTATE "+code) {
			return mapSQLState(code, "")
		}
	}
	if strings.Contains(s, "duplicate key value") {
		return mapSQLState("23505", "")
	}
	if strings.Contains(s, "violates foreign key constraint") {
		return mapSQLState("23503", "")
	}
	return 0, "", false
}

func mapSQLState(code, constraint string) (int, string, bool) {
	switch code {
	case "23505":
		return http.StatusConflict, msgDBConflict, true
	case "23503":
		return http.StatusUnprocessableEntity, msgDBReference, true
	case "23514", "23502", "22P02":
		return http.StatusBadRequest, msgDBInvalid, true
	}
	return 0, "", false
}

// OrderErrorStatus maps domain errors raised on checkout/status/review paths to an HTTP status
// and a client-safe message. Raw database errors never reach the client.
func OrderErrorStatus(err error) (int, string) {
	var rangeErr *DeliveryRangeError
	var walletErr *InsufficientWalletError
	var trErr *TransitionError
	var prErr *PricingError
	switch {
	case errors.As(err, &prErr):
		return http.StatusUnprocessableEntity, prErr.Msg
	case errors.As(err, &rangeErr):
		return http.StatusUnprocessableEntity, rangeErr.Error()
	case errors.As(err, &walletErr):
		return http.StatusPaymentRequired, walletErr.Error()
	case errors.Is(err, ErrNoWallet):
		return http.StatusPaymentRequired, msgNoWallet
	case errors.Is(err, ErrWalletCurrency):
		return http.StatusPaymentRequired, "Your wallet currency does not match this order's currency"
	case errors.Is(err, ErrTooManyOpenOrders):
		return http.StatusConflict, msgTooManyOpenOrders
	case errors.Is(err, ErrReviewExists):
		return http.StatusConflict, msgReviewExists
	case errors.Is(err, ErrAwaitingPayment):
		return http.StatusConflict, ErrAwaitingPayment.Error()
	case errors.As(err, &trErr):
		return http.StatusConflict, trErr.Msg
	}
	if st, msg, ok := MapDBError(err); ok {
		return st, msg
	}
	if strings.HasPrefix(err.Error(), "failed to ") {
		log.Printf("[order] internal error: %v", err)
		return http.StatusInternalServerError, "Something went wrong, please try again"
	}
	return http.StatusBadRequest, err.Error()
}
