package logistics

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
)

// ── Penalty types ───────────────────────────────────────────────────

const (
	PenaltyTypeTimeout       = "timeout"
	PenaltyTypeDecline       = "decline"
	PenaltyTypePostAcceptCancel = "post_accept_cancel"
)

// ── Configurable penalty amounts ────────────────────────────────────

func (s *logisticsService) penaltyDeclineFine() int64 {
	return s.ridePenaltySetting("decline_fine_amount", 0) // default: no fine for decline, just logged
}

func (s *logisticsService) penaltyPostAcceptCancelFine() int64 {
	return s.ridePenaltySetting("post_accept_cancel_fine", 5000) // ৳50 in paisa
}

func (s *logisticsService) penaltyTimeoutFine() int64 {
	return s.ridePenaltySetting("timeout_fine_amount", 2000) // ৳20 in paisa
}

func (s *logisticsService) penaltyTimeoutWarningLimit() int64 {
	return s.ridePenaltySetting("timeout_warning_limit", 2) // first 2 are warnings
}

// ── Record timeout penalty ──────────────────────────────────────────

func (s *logisticsService) recordTimeoutPenalty(ctx context.Context, driverID, rideID uuid.UUID) {
	// Count previous timeouts
	var timeoutCount int64
	s.db.WithContext(ctx).Raw(`
		SELECT COUNT(*) FROM driver_penalties
		WHERE driver_id = ? AND penalty_type = 'timeout'
	`, driverID).Scan(&timeoutCount)

	warningLimit := s.penaltyTimeoutWarningLimit()
	isWarning := timeoutCount < warningLimit
	amount := int64(0)
	if !isWarning {
		amount = s.penaltyTimeoutFine()
	}

	reason := "সময়মত রাইড Accept করা হয়নি"
	s.insertPenalty(ctx, driverID, rideID, PenaltyTypeTimeout, amount, reason, isWarning)

	if isWarning {
		log.Printf("[RidePenalty] Warning #%d for driver %s (timeout)", timeoutCount+1, driverID)
	} else {
		log.Printf("[RidePenalty] Fine ৳%d for driver %s (timeout #%d)", amount/100, driverID, timeoutCount+1)
		s.deductFromWallet(ctx, driverID, rideID, amount, "Ride timeout penalty")
	}
}

// ── Record decline penalty ──────────────────────────────────────────

func (s *logisticsService) recordDeclinePenalty(ctx context.Context, driverID, rideID uuid.UUID, reason string) {
	amount := s.penaltyDeclineFine()
	isWarning := amount == 0

	s.insertPenalty(ctx, driverID, rideID, PenaltyTypeDecline, amount, reason, isWarning)

	if !isWarning && amount > 0 {
		s.deductFromWallet(ctx, driverID, rideID, amount, "Ride decline penalty")
	}
}

// ── Record post-accept cancellation penalty ─────────────────────────

func (s *logisticsService) RecordPostAcceptCancelPenalty(ctx context.Context, driverID, rideID uuid.UUID, reason string) {
	if reason == "" {
		reason = "Accept করার পর Cancel করা হয়েছে"
	}
	amount := s.penaltyPostAcceptCancelFine()

	s.insertPenalty(ctx, driverID, rideID, PenaltyTypePostAcceptCancel, amount, reason, false)
	s.deductFromWallet(ctx, driverID, rideID, amount, "Post-accept cancel penalty")

	log.Printf("[RidePenalty] Post-accept cancel fine ৳%d for driver %s, ride %s", amount/100, driverID, rideID)
}

// ── Helpers ─────────────────────────────────────────────────────────

func (s *logisticsService) insertPenalty(ctx context.Context, driverID, rideID uuid.UUID, penaltyType string, amount int64, reason string, isWarning bool) {
	s.db.WithContext(ctx).Exec(`
		INSERT INTO driver_penalties (id, driver_id, ride_id, penalty_type, amount, reason, is_warning, deducted, created_at)
		VALUES (gen_random_uuid(), ?, ?, ?, ?, ?, ?, ?, NOW())
	`, driverID, rideID, penaltyType, amount, reason, isWarning, !isWarning && amount > 0)

	// Notify driver
	var driverUserID uuid.UUID
	s.db.WithContext(ctx).Raw("SELECT user_id FROM drivers WHERE id = ?", driverID).Scan(&driverUserID)
	if driverUserID == uuid.Nil {
		return
	}

	title := "⚠️ সতর্কতা"
	body := reason
	if !isWarning && amount > 0 {
		title = "🚨 জরিমানা"
		body = fmt.Sprintf("%s — ৳%d জরিমানা করা হয়েছে", reason, amount/100)
	}

	dataMap := map[string]interface{}{
		"type":         "penalty",
		"entity_type":  "penalty",
		"penalty_type": penaltyType,
		"ride_id":      rideID.String(),
		"amount":       amount,
		"is_warning":   isWarning,
	}
	dataJSON, _ := json.Marshal(dataMap)

	s.db.WithContext(ctx).Exec(`
		INSERT INTO notifications (id, user_id, type, title, body, data, channel, is_read, sent_at, created_at)
		VALUES (gen_random_uuid(), ?, 'penalty', ?, ?, ?::jsonb, 'push', false, now(), now())
	`, driverUserID, title, body, string(dataJSON))
}

func (s *logisticsService) deductFromWallet(ctx context.Context, driverID, rideID uuid.UUID, amount int64, description string) {
	if amount <= 0 {
		return
	}

	var driverUserID uuid.UUID
	s.db.WithContext(ctx).Raw("SELECT user_id FROM drivers WHERE id = ?", driverID).Scan(&driverUserID)
	if driverUserID == uuid.Nil {
		return
	}

	// Deduct from wallet balance
	res := s.db.WithContext(ctx).Exec(`
		UPDATE wallets SET balance = balance - ?, updated_at = NOW()
		WHERE user_id = ? AND balance >= ?
	`, amount, driverUserID, amount)

	deducted := res.RowsAffected > 0

	if deducted {
		// Record transaction
		s.db.WithContext(ctx).Exec(`
			INSERT INTO wallet_transactions (id, wallet_id, user_id, type, amount, balance_after, description, reference_type, reference_id, created_at)
			SELECT gen_random_uuid(), w.id, ?, 'debit', ?, w.balance, ?, 'ride', ?, NOW()
			FROM wallets w WHERE w.user_id = ?
		`, driverUserID, amount, description, rideID, driverUserID)
	} else {
		// Not enough balance — mark as pending deduction
		s.db.WithContext(ctx).Exec(`
			UPDATE driver_penalties SET deducted = false
			WHERE driver_id = ? AND ride_id = ? AND penalty_type = (
				SELECT penalty_type FROM driver_penalties
				WHERE driver_id = ? AND ride_id = ?
				ORDER BY created_at DESC LIMIT 1
			)
		`, driverID, rideID, driverID, rideID)

		log.Printf("[RidePenalty] Insufficient wallet balance for driver %s, penalty ৳%d pending", driverID, amount/100)
	}
}

// ── Get penalty history (for API) ───────────────────────────────────

type PenaltyRecord struct {
	ID          uuid.UUID  `json:"id"`
	DriverID    uuid.UUID  `json:"driver_id"`
	RideID      uuid.UUID  `json:"ride_id"`
	PenaltyType string     `json:"penalty_type"`
	Amount      int64      `json:"amount"`
	Reason      string     `json:"reason"`
	IsWarning   bool       `json:"is_warning"`
	Deducted    bool       `json:"deducted"`
	CreatedAt   time.Time  `json:"created_at"`
}

func (s *logisticsService) GetDriverPenalties(ctx context.Context, driverID uuid.UUID, limit int) ([]PenaltyRecord, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	var records []PenaltyRecord
	err := s.db.WithContext(ctx).Raw(`
		SELECT id, driver_id, ride_id, penalty_type, amount, reason, is_warning, deducted, created_at
		FROM driver_penalties
		WHERE driver_id = ?
		ORDER BY created_at DESC
		LIMIT ?
	`, driverID, limit).Scan(&records).Error
	return records, err
}
