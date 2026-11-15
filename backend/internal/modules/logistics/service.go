package logistics

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"time"

	"github.com/kazi/delivery-platform/internal/modules/order"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type LogisticsService interface {
	GetRiderByUserID(ctx context.Context, userID uint) (*Rider, error)
	UpdateRiderLocation(ctx context.Context, riderID uint, lat, lng float64) error
	ToggleDuty(ctx context.Context, riderID uint, isOnline bool) error
	FindNearbyRiders(ctx context.Context, lat, lng float64, radiusKm float64, limit int) ([]NearbyRider, error)
	BookThirdPartyCourier(ctx context.Context, req *BookCourierRequest) (*CourierConsignment, error)
	ProcessCourierWebhook(ctx context.Context, payload *CourierWebhookPayload) error
	VerifyHandover(ctx context.Context, orderID uint, pin string) error
	VerifyDelivery(ctx context.Context, orderID uint, otp string) error
	GetRiderOrders(ctx context.Context, riderID uint) ([]order.Order, error)
	AcceptDeliveryJob(ctx context.Context, riderID uint, orderID uint) error
}

type logisticsService struct {
	repo LogisticsRepository
	db   *gorm.DB
	rdb  *redis.Client
}

func NewLogisticsService(repo LogisticsRepository, db *gorm.DB, rdb *redis.Client) LogisticsService {
	return &logisticsService{repo: repo, db: db, rdb: rdb}
}

func (s *logisticsService) GetRiderByUserID(ctx context.Context, userID uint) (*Rider, error) {
	return s.repo.FindRiderByUserID(ctx, userID)
}

func (s *logisticsService) UpdateRiderLocation(ctx context.Context, riderID uint, lat, lng float64) error {
	// 1. Update in PostgreSQL
	if err := s.repo.UpdateRiderLocation(ctx, riderID, lat, lng); err != nil {
		return err
	}

	// 2. Stream to Redis GEO for ultra-fast dispatch queries
	if s.rdb != nil {
		_ = s.rdb.GeoAdd(ctx, "riders:live_locations", &redis.GeoLocation{
			Name:      fmt.Sprintf("%d", riderID),
			Longitude: lng,
			Latitude:  lat,
		}).Err()
	}

	return nil
}

func (s *logisticsService) ToggleDuty(ctx context.Context, riderID uint, isOnline bool) error {
	if err := s.repo.UpdateRiderOnlineStatus(ctx, riderID, isOnline); err != nil {
		return err
	}

	if isOnline {
		_, _ = s.repo.StartRiderShift(ctx, riderID)
	} else {
		// Remove from Redis GEO if going offline
		if s.rdb != nil {
			_ = s.rdb.ZRem(ctx, "riders:live_locations", fmt.Sprintf("%d", riderID)).Err()
		}
	}

	return nil
}

func (s *logisticsService) FindNearbyRiders(ctx context.Context, lat, lng float64, radiusKm float64, limit int) ([]NearbyRider, error) {
	return s.repo.FindAvailableRidersNear(ctx, lat, lng, radiusKm, limit)
}

func (s *logisticsService) BookThirdPartyCourier(ctx context.Context, req *BookCourierRequest) (*CourierConsignment, error) {
	var o order.Order
	if err := s.db.WithContext(ctx).First(&o, req.OrderID).Error; err != nil {
		return nil, errors.New("order not found")
	}

	trackingCode := fmt.Sprintf("STDF-%s-%04d", time.Now().Format("20060102"), rand.Intn(10000))
	consignmentID := fmt.Sprintf("CS-%d-%d", req.OrderID, time.Now().Unix())

	consignment := &CourierConsignment{
		OrderID:       req.OrderID,
		CourierName:   req.CourierName,
		ConsignmentID: consignmentID,
		TrackingCode:  trackingCode,
		CourierStatus: "PENDING",
		CODAmount:     req.CODAmount,
		CourierCharge: 60.00, // Standard ৳60 inside city
		CreatedAt:     time.Now().UTC(),
	}

	if err := s.repo.CreateCourierConsignment(ctx, consignment); err != nil {
		return nil, fmt.Errorf("failed to save consignment: %w", err)
	}

	// Update order status to READY_FOR_PICKUP with courier designation
	_ = s.db.WithContext(ctx).Model(&order.Order{}).Where("id = ?", req.OrderID).
		Updates(map[string]interface{}{
			"status":     order.StatusReadyForPickup,
			"order_type": order.OrderTypeCourier,
		}).Error

	return consignment, nil
}

func (s *logisticsService) ProcessCourierWebhook(ctx context.Context, payload *CourierWebhookPayload) error {
	consignment, err := s.repo.GetCourierConsignmentByTracking(ctx, payload.TrackingCode)
	if err != nil || consignment == nil {
		return errors.New("consignment not found for tracking code")
	}

	status := payload.Status
	_ = s.repo.UpdateCourierStatus(ctx, payload.TrackingCode, status, "")

	if status == "delivered" || status == "DELIVERED" {
		_ = s.db.WithContext(ctx).Model(&order.Order{}).Where("id = ?", consignment.OrderID).
			Updates(map[string]interface{}{
				"status":         order.StatusDelivered,
				"payment_status": order.PaymentStatusPaid,
			}).Error
	}

	return nil
}

func (s *logisticsService) VerifyHandover(ctx context.Context, orderID uint, pin string) error {
	var o order.Order
	if err := s.db.WithContext(ctx).First(&o, orderID).Error; err != nil {
		return errors.New("order not found")
	}

	if o.HandoverPIN != pin {
		return errors.New("invalid handover PIN")
	}

	return s.db.WithContext(ctx).Model(&order.Order{}).Where("id = ?", orderID).
		Update("status", order.StatusPickedUp).Error
}

func (s *logisticsService) VerifyDelivery(ctx context.Context, orderID uint, otp string) error {
	var o order.Order
	if err := s.db.WithContext(ctx).First(&o, orderID).Error; err != nil {
		return errors.New("order not found")
	}

	if o.DeliveryOTP != otp {
		return errors.New("invalid delivery OTP")
	}

	return s.db.WithContext(ctx).Model(&order.Order{}).Where("id = ?", orderID).
		Updates(map[string]interface{}{
			"status":         order.StatusDelivered,
			"payment_status": order.PaymentStatusPaid,
		}).Error
}

func (s *logisticsService) GetRiderOrders(ctx context.Context, riderID uint) ([]order.Order, error) {
	var orders []order.Order
	err := s.db.WithContext(ctx).
		Preload("Items.Addons").
		Where("(rider_id = ? OR (rider_id IS NULL AND status IN ('READY_FOR_PICKUP', 'PREPARING'))) AND status NOT IN ('CANCELLED')", riderID).
		Order("id DESC").
		Limit(20).
		Find(&orders).Error
	return orders, err
}

func (s *logisticsService) AcceptDeliveryJob(ctx context.Context, riderID uint, orderID uint) error {
	return s.db.WithContext(ctx).Model(&order.Order{}).Where("id = ? AND (rider_id IS NULL OR rider_id = ?)", orderID, riderID).
		Updates(map[string]interface{}{
			"rider_id": riderID,
			"status":   order.StatusRiderAssigned,
		}).Error
}
