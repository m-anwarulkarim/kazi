package logistics

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/events"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/modules/finance"
	"github.com/kazi/delivery-platform/internal/modules/payment"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"strings"
	"time"
)

func (s *logisticsService) UpdateRideStatus(ctx context.Context, rideID uuid.UUID, req *RideStatusUpdate, updaterUserID uuid.UUID) (*models.RideTrip, error) {
	ride, err := s.repo.GetRideTripByID(ctx, rideID)
	if err != nil || ride == nil {
		return nil, errors.New("রাইড খুঁজে পাওয়া যায়নি")
	}

	isPassenger := ride.RiderID == updaterUserID
	driver, _ := s.repo.FindDriverByUserID(ctx, updaterUserID)
	isAssignedDriver := driver != nil && ride.DriverID != nil && *ride.DriverID == driver.ID
	isAdmin := false
	if s.db != nil && updaterUserID != uuid.Nil {
		var u struct {
			Role string `gorm:"column:role"`
		}
		if err := s.db.WithContext(ctx).Table("users").Select("role").Where("id = ?", updaterUserID).Take(&u).Error; err == nil {
			r := strings.ToLower(strings.TrimSpace(u.Role))
			if r == "admin" || r == "super_admin" {
				isAdmin = true
			}
		}
		if !isAdmin {
			var cnt int64
			if err := s.db.WithContext(ctx).Table("user_active_roles").
				Where("user_id = ? AND role IN ('admin', 'super_admin') AND is_active = true", updaterUserID).
				Count(&cnt).Error; err == nil && cnt > 0 {
				isAdmin = true
			}
		}
	}

	if !isPassenger && !isAssignedDriver && !isAdmin {
		return nil, errors.New("You do not have permission to update this ride status")
	}

	// Cannot mutate terminal states
	if ride.Status == models.RideStatusCompleted || ride.Status == models.RideStatusCancelled {
		return nil, errors.New("এই রাইডটি ইতিমধ্যে সম্পন্ন বা বাতিল হয়ে গেছে")
	}

	target := req.Status
	updates := map[string]interface{}{"status": target}
	now := time.Now().UTC()

	switch target {
	case models.RideStatusDriverArriving:
		if !isAssignedDriver {
			return nil, errors.New("শুধুমাত্র অ্যাসাইনড ড্রাইভার Arriving স্ট্যাটাস দিতে পারবে")
		}
		if ride.Status != models.RideStatusAccepted {
			return nil, errors.New("শুধুমাত্র Accepted রাইডেই Arriving দেওয়া যাবে")
		}

	case models.RideStatusInProgress:
		if !isAssignedDriver {
			return nil, errors.New("শুধুমাত্র অ্যাসাইনড ড্রাইভার যাত্রা শুরু করতে পারবে")
		}
		if ride.Status != models.RideStatusAccepted && ride.Status != models.RideStatusDriverArriving {
			return nil, errors.New("রাইডটি যাত্রা শুরুর অবস্থায় নেই")
		}
		// Enforce 4-digit Start-Trip Safety PIN verification
		if expectedPin := extractRideStartPIN(ride.Metadata); expectedPin != "" {
			providedPin := strings.TrimSpace(req.PIN)
			if providedPin == "" {
				return nil, errors.New("যাত্রা শুরু করতে প্যাসেঞ্জারের ৪-ডিজিট স্টার্ট পিন দিন")
			}
			if providedPin != expectedPin {
				return nil, errors.New("স্টার্ট পিন সঠিক নয়! প্যাসেঞ্জারের কাছ থেকে সঠিক ৪-ডিজিট পিন জেনে নিন")
			}
		}
		updates["picked_up_at"] = now

	case models.RideStatusCompleted:
		if !isAssignedDriver {
			return nil, errors.New("শুধুমাত্র অ্যাসাইনড ড্রাইভার ট্রিপ সম্পন্ন করতে পারবে")
		}
		if ride.Status != models.RideStatusInProgress {
			return nil, errors.New("ট্রিপ শুরু হওয়ার আগে সম্পন্ন করা যাবে না")
		}
		updates["completed_at"] = now

	case models.RideStatusCancelled:
		// Once a driver has accepted or been assigned, the passenger CANNOT cancel directly!
		// They must call the driver or support; only the driver or an admin can cancel after confirmation.
		if isPassenger && !isAssignedDriver && !isAdmin {
			if ride.DriverID != nil || ride.Status != models.RideStatusRequested {
				return nil, errors.New("Driver is already confirmed. Direct cancellation is disabled — please call your driver or contact support.")
			}
		}
		if isAssignedDriver && !isPassenger && !isAdmin && !req.CancelTrip && (ride.Status == models.RideStatusAccepted || ride.Status == models.RideStatusDriverArriving) {
			// Driver is stepping down (not cancelling the passenger's trip); reset to requested so other drivers can pick it up!
			updates["status"] = models.RideStatusRequested
			updates["driver_id"] = nil
			updates["accepted_at"] = nil
			updates["cancelled_by"] = "driver"
			reason := "ড্রাইভার রাইড বাতিল করেছেন"
			if strings.TrimSpace(req.Reason) != "" {
				reason = strings.TrimSpace(req.Reason)
			}
			updates["cancel_reason"] = reason

			// Record cancelled driver ID in metadata to prevent accept loop
			var metaMap map[string]interface{}
			if len(ride.Metadata) > 0 {
				_ = json.Unmarshal(ride.Metadata, &metaMap)
			}
			if metaMap == nil {
				metaMap = make(map[string]interface{})
			}
			var cancelledIDs []string
			if rawList, ok := metaMap["cancelled_driver_ids"].([]interface{}); ok {
				for _, item := range rawList {
					if sItem, ok := item.(string); ok {
						cancelledIDs = append(cancelledIDs, sItem)
					}
				}
			}
			cancellingDriverID := *ride.DriverID
			cancelledIDs = append(cancelledIDs, cancellingDriverID.String())
			metaMap["cancelled_driver_ids"] = cancelledIDs
			metaBytes, _ := json.Marshal(metaMap)
			updates["metadata"] = models.JSON(metaBytes)

			if err := s.repo.UpdateRideTrip(ctx, rideID, updates); err != nil {
				return nil, err
			}
			s.refreshDriverAvailability(ctx, cancellingDriverID)

			// Notify passenger that another driver is being searched
			if s.producer != nil {
				go func(passengerID uuid.UUID) {
					_ = s.producer.Publish(context.Background(), events.TopicNotificationSend, passengerID.String(), events.NotificationPayload{
						UserID:  passengerID.String(),
						Title:   "Finding New Driver",
						Message: "Your previous driver cancelled. Finding you a new driver.",
						Type:    "RIDE_REDISPATCH",
						Channel: "push",
					})
				}(ride.RiderID)
			}

			// Broadcast ride redispatch to other nearby drivers (excluding the cancelling driver)
			s.notifyNearbyDriversForRide(ctx, ride, &cancellingDriverID)

			updated, _ := s.repo.GetRideTripByID(ctx, rideID)
			return sanitizeRideForDriver(updated, false), nil
		}

		updates["cancelled_at"] = now
		if isAssignedDriver && !isPassenger {
			updates["cancelled_by"] = "driver"
		} else {
			updates["cancelled_by"] = "rider"
		}
		if strings.TrimSpace(req.Reason) != "" {
			updates["cancel_reason"] = strings.TrimSpace(req.Reason)
		}

	default:
		return nil, errors.New("অবৈধ রাইড স্ট্যাটাস")
	}

	if target == models.RideStatusCompleted {
		if s.db == nil {
			return nil, errors.New("ডাটাবেস কানেকশন অনুপলব্ধ")
		}

		payMethod := "cash"
		if ride.PaymentMethod != nil {
			payMethod = strings.ToLower(strings.TrimSpace(*ride.PaymentMethod))
		}

		err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			var locked models.RideTrip
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", rideID).First(&locked).Error; err != nil {
				return err
			}
			if locked.Status == models.RideStatusCompleted {
				return errors.New("এই রাইডটি ইতিমধ্যে সম্পন্ন হয়ে গেছে")
			}

			var paymentID *uuid.UUID

			switch payMethod {
			case "wallet":
				if locked.TotalFare > 0 {
					var w models.Wallet
					if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
						Where("user_id = ? AND is_active = true", locked.RiderID).First(&w).Error; err != nil {
						return errors.New("প্যাসেঞ্জারের সক্রিয় ওয়ালেট পাওয়া যায়নি")
					}
					if w.Balance < locked.TotalFare {
						return fmt.Errorf("ওয়ালেটে পর্যাপ্ত ব্যালেন্স নেই (প্রয়োজন ৳%d, বর্তমান ব্যালেন্স ৳%d)। ব্যালেন্স টপ-আপ করুন।", locked.TotalFare/100, w.Balance/100)
					}
					balanceAfter := w.Balance - locked.TotalFare
					if err := tx.Model(&w).Update("balance", balanceAfter).Error; err != nil {
						return fmt.Errorf("ওয়ালেট ব্যালেন্স আপডেট ব্যর্থ: %w", err)
					}
					txID := uuid.New()
					paymentID = &txID
					refType := "ride"
					desc := fmt.Sprintf("KAZI Ride Trip (%s)", strings.ToUpper(locked.VehicleType))
					txLog := models.WalletTransaction{
						ID:            txID,
						WalletID:      w.ID,
						Type:          models.WalletTxDebit,
						Amount:        locked.TotalFare,
						BalanceAfter:  balanceAfter,
						ReferenceType: &refType,
						ReferenceID:   &locked.ID,
						Description:   &desc,
						CreatedAt:     now,
					}
					if err := tx.Create(&txLog).Error; err != nil {
						return fmt.Errorf("ওয়ালেট ট্রানজ্যাকশন ব্যর্থ: %w", err)
					}
				}

			case "bkash", "nagad", "card":
				if locked.TotalFare > 0 {
					pgID := uuid.New()
					paymentID = &pgID
					trxID := fmt.Sprintf("%s-%s-%s", strings.ToUpper(payMethod), now.Format("20060102"), pgID.String()[:8])
					gatewayLog := payment.PaymentGatewayLog{
						ID:        pgID,
						OrderID:   locked.ID,
						Gateway:   payMethod,
						PaymentID: fmt.Sprintf("PAY-RIDE-%s", locked.ID.String()[:8]),
						TrxID:     &trxID,
						Amount:    locked.TotalFare,
						Status:    "success",
						CreatedAt: now,
					}
					if err := tx.Create(&gatewayLog).Error; err != nil {
						return fmt.Errorf("ডিজিটাল পেমেন্ট লগ সংরক্ষণ ব্যর্থ: %w", err)
					}
				}

			case "cash":
				// Cash collected by the rider is booked as a cash liability by the finance engine below.
			}

			// Update ride trip status to completed with payment_id
			rideUpdates := map[string]interface{}{
				"status":       models.RideStatusCompleted,
				"completed_at": now,
			}
			if paymentID != nil {
				rideUpdates["payment_id"] = paymentID
			}
			if err := tx.Model(&models.RideTrip{}).Where("id = ?", locked.ID).Updates(rideUpdates).Error; err != nil {
				return err
			}

			// Settle in the finance journal (platform commission, rider pay, cash liability) atomically
			// with the status change; legacy driver_earnings / total_earnings are mirrored by the engine.
			if locked.DriverID != nil && locked.TotalFare > 0 {
				settled, err := finance.SettleCompletedRide(ctx, tx, locked.ID)
				if err != nil {
					return err
				}
				if settled != nil && settled.Created {
					_ = tx.Exec(`UPDATE drivers SET total_deliveries = total_deliveries + 1, updated_at = now() WHERE id = $1`, *locked.DriverID).Error
					_ = tx.Exec(`
						UPDATE driver_shifts
						SET total_deliveries = total_deliveries + 1,
						    total_earned = total_earned + $1
						WHERE driver_id = $2 AND ended_at IS NULL`, settled.RiderEarning, *locked.DriverID).Error
				}
			}

			return nil
		})
		if err != nil {
			return nil, err
		}

		// Post-commit async side effects
		if s.rdb != nil {
			_ = s.rdb.Del(ctx, fmt.Sprintf("wallet:balance:%s", ride.RiderID.String()))
		}
		if s.producer != nil && ride.TotalFare > 0 {
			go func(pID uuid.UUID, fare int64, method string) {
				_ = s.producer.Publish(context.Background(), events.TopicNotificationSend, pID.String(), events.NotificationPayload{
					UserID:  pID.String(),
					Title:   "Payment Successful",
					Message: fmt.Sprintf("রাইডের ভাড়া ৳%d (%s) পরিশোধ হয়েছে। ধন্যবাদ! | Ride fare ৳%d (%s) paid successfully. Thank you!", fare/100, strings.ToUpper(method), fare/100, strings.ToUpper(method)),
					Type:    "PAYMENT_SUCCESS",
					Channel: "push",
				})
			}(ride.RiderID, ride.TotalFare, payMethod)
		}
		if ride.DriverID != nil {
			s.refreshDriverAvailability(ctx, *ride.DriverID)
			s.RecordTripIncentives(ctx, *ride.DriverID, ride.TotalFare)
		}
	} else {
		// Non-completed status updates
		if err := s.repo.UpdateRideTrip(ctx, rideID, updates); err != nil {
			return nil, err
		}
		if target == models.RideStatusCancelled && ride.DriverID != nil {
			s.refreshDriverAvailability(ctx, *ride.DriverID)
		}
	}

	s.notifyRideTransition(ctx, ride, target, isPassenger)

	updated, err := s.repo.GetRideTripByID(ctx, rideID)
	if err != nil {
		return nil, err
	}
	if isAssignedDriver && !isPassenger {
		return sanitizeRideForDriver(updated, true), nil
	}
	return sanitizeRideForPassenger(updated), nil
}

func (s *logisticsService) GetActiveRide(ctx context.Context, riderID uuid.UUID) (*models.RideTrip, error) {
	ride, err := s.repo.GetActiveRideByRider(ctx, riderID)
	if err != nil || ride == nil {
		return nil, err
	}
	// Auto-expire requests that have remained unmatched for > 5 minutes
	if ride.Status == models.RideStatusRequested && time.Since(ride.RequestedAt) > 5*time.Minute {
		now := time.Now().UTC()
		_ = s.repo.UpdateRideTrip(ctx, ride.ID, map[string]interface{}{
			"status":        models.RideStatusCancelled,
			"cancelled_at":  now,
			"cancelled_by":  "system",
			"cancel_reason": "no_driver_found",
		})
		if s.producer != nil {
			go func(pID uuid.UUID) {
				_ = s.producer.Publish(context.Background(), events.TopicNotificationSend, pID.String(), events.NotificationPayload{
					UserID:  pID.String(),
					Title:   "No Driver Found",
					Message: "Sorry, no driver available nearby. Please try again shortly.",
					Type:    "RIDE_EXPIRED",
					Channel: "push",
				})
			}(riderID)
		}
		return nil, nil
	}
	return sanitizeRideForPassenger(ride), nil
}

func (s *logisticsService) GetRiderTrips(ctx context.Context, riderID uuid.UUID, limit, offset int) ([]models.RideTrip, error) {
	trips, err := s.repo.GetRiderTrips(ctx, riderID, limit, offset)
	if err != nil {
		return nil, err
	}
	out := make([]models.RideTrip, 0, len(trips))
	for i := range trips {
		out = append(out, *sanitizeRideForPassenger(&trips[i]))
	}
	return out, nil
}

func (s *logisticsService) RateRide(ctx context.Context, rideID uuid.UUID, rating int16, comment string, raterUserID uuid.UUID) error {
	if rating < 1 || rating > 5 {
		return errors.New("রেটিং ১ থেকে ৫-এর মধ্যে হতে হবে")
	}
	ride, err := s.repo.GetRideTripByID(ctx, rideID)
	if err != nil || ride == nil {
		return errors.New("রাইড খুঁজে পাওয়া যায়নি")
	}
	if ride.Status != models.RideStatusCompleted {
		return errors.New("শুধুমাত্র সম্পন্ন রাইডেই রেটিং দেওয়া যাবে")
	}

	field := ""
	isPassengerRatingDriver := false
	if ride.RiderID == raterUserID {
		field = "rating_by_rider"
		isPassengerRatingDriver = true
		if ride.RatingByRider != nil {
			return errors.New("আপনি ইতিমধ্যে এই রাইডে রেটিং দিয়েছেন")
		}
	} else {
		driver, _ := s.repo.FindDriverByUserID(ctx, raterUserID)
		if driver != nil && ride.DriverID != nil && *ride.DriverID == driver.ID {
			field = "rating_by_driver"
			if ride.RatingByDriver != nil {
				return errors.New("আপনি ইতিমধ্যে এই প্যাসেঞ্জারকে রেটিং দিয়েছেন")
			}
		}
	}
	if field == "" {
		return errors.New("এই রাইডে রেটিং দেওয়ার অনুমতি আপনার নেই")
	}

	if err := s.repo.UpdateRideTrip(ctx, rideID, map[string]interface{}{field: rating}); err != nil {
		return err
	}

	// Recalculate driver's live average rating when passenger rates the driver.
	// Blended across both rating sources (this ride_trips column and the
	// reviews table — see the matching blend in order.CreateReview) so a
	// driver's average always reflects both ride-hailing and food-delivery
	// ratings, however either path last touched it.
	if isPassengerRatingDriver && ride.DriverID != nil && s.db != nil {
		trimmedComment := strings.TrimSpace(comment)
		if trimmedComment != "" {
			// target_type is constrained to ('merchant','driver','product') — a ride
			// rating-with-comment is filed as a "driver" review; order_id holds the
			// originating ride's id for reference (reviews.order_id has no FK, it's
			// a loose "source entity" pointer here rather than a real order).
			reviewTargetType := "driver"
			_ = s.db.WithContext(ctx).Create(&models.Review{
				UserID:     raterUserID,
				OrderID:    rideID,
				DriverID:   ride.DriverID,
				TargetType: &reviewTargetType,
				TargetID:   *ride.DriverID,
				Rating:     float64(rating),
				Comment:    &trimmedComment,
				IsVerified: true,
			}).Error
		}

		// See the matching note in order.CreateReview: a ride rating files its own
		// "driver" review row (so the comment shows up in admin/rider lists), but
		// its order_id is the ride's id rather than a real order's. That row must
		// be excluded here or this ride's rating gets counted twice (once via
		// ride_trips.rating_by_rider, once via the reviews row just inserted).
		_ = s.db.WithContext(ctx).Exec(`
			UPDATE drivers SET rating_avg = COALESCE((
				SELECT ROUND(AVG(r)::numeric, 2) FROM (
					SELECT rv.rating AS r FROM reviews rv
					WHERE rv.driver_id = $1 AND rv.deleted_at IS NULL AND rv.is_flagged = false
					  AND EXISTS (SELECT 1 FROM orders o WHERE o.id = rv.order_id)
					UNION ALL
					SELECT rating_by_rider::numeric AS r FROM ride_trips WHERE driver_id = $1 AND rating_by_rider IS NOT NULL
				) combined
			), rating_avg)
			WHERE id = $1
		`, *ride.DriverID).Error
		if rating == 5 {
			s.RecordRatingIncentive(ctx, *ride.DriverID)
		}
	}
	return nil
}

// notifyRideTransition tells the other party about a ride status change. The generic
// notification.send topic is persisted, pushed and streamed by the worker.
func (s *logisticsService) notifyRideTransition(ctx context.Context, ride *models.RideTrip, target string, byPassenger bool) {
	if s.producer == nil || ride == nil {
		return
	}
	var title, body string
	toPassenger := !byPassenger
	switch target {
	case models.RideStatusDriverArriving:
		title = "Driver Arrived"
		body = "Your driver has arrived at the pickup point. Please come down."
	case models.RideStatusInProgress:
		title = "Trip Started"
		body = "Your trip has started. Have a safe journey!"
	case models.RideStatusCompleted:
		title = "Ride Completed!"
		body = fmt.Sprintf("রাইড শেষ হয়েছে। মোট ভাড়া ৳%d। ড্রাইভারকে রেটিং দিন। | Ride complete. Total fare: ৳%d. Please rate your driver.", ride.TotalFare/100, ride.TotalFare/100)
		toPassenger = true
	case models.RideStatusCancelled:
		title = "Ride Cancelled"
		body = "The ride has been cancelled."
	default:
		return
	}

	var recipient uuid.UUID
	if toPassenger {
		recipient = ride.RiderID
	} else if ride.DriverID != nil {
		var users []uuid.UUID
		_ = s.db.WithContext(ctx).Raw(`SELECT user_id FROM drivers WHERE id = ?`, *ride.DriverID).Scan(&users).Error
		if len(users) > 0 {
			recipient = users[0]
		}
	}
	if recipient == uuid.Nil {
		return
	}
	go func(uid uuid.UUID) {
		_ = s.producer.Publish(context.Background(), events.TopicNotificationSend, uid.String(), events.NotificationPayload{
			UserID:  uid.String(),
			Title:   title,
			Message: body,
			Type:    "RIDE_STATUS",
			Channel: "push",
		})
	}(recipient)
}
