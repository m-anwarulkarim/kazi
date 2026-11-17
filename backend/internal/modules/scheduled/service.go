package scheduled

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"gorm.io/gorm"
)

type ScheduledOrderService interface {
	Create(ctx context.Context, userID uuid.UUID, req *CreateScheduledOrderRequest) (*ScheduledOrder, error)
	GetMyOrders(ctx context.Context, userID uuid.UUID) ([]ScheduledOrder, error)
	Cancel(ctx context.Context, id, userID uuid.UUID) error
	ProcessDueOrders(ctx context.Context) (int, error)
}

type scheduledOrderService struct {
	repo ScheduledOrderRepository
	db   *gorm.DB
}

func NewScheduledOrderService(repo ScheduledOrderRepository, db *gorm.DB) ScheduledOrderService {
	return &scheduledOrderService{repo: repo, db: db}
}

func (s *scheduledOrderService) Create(ctx context.Context, userID uuid.UUID, req *CreateScheduledOrderRequest) (*ScheduledOrder, error) {
	itemsJSON, err := json.Marshal(req.Items)
	if err != nil {
		return nil, fmt.Errorf("invalid items: %w", err)
	}

	pm := req.PaymentMethod
	if pm == "" {
		pm = "cod"
	}

	nextRun := calculateNextRun(req.ScheduleTime, req.Recurrence, req.DaysOfWeek)

	so := &ScheduledOrder{
		UserID:          userID,
		MerchantID:      req.MerchantID,
		Items:           models.JSON(itemsJSON),
		DeliveryAddress: req.DeliveryAddress,
		DeliveryLat:     req.DeliveryLat,
		DeliveryLng:     req.DeliveryLng,
		ScheduleTime:    req.ScheduleTime,
		Recurrence:      req.Recurrence,
		Status:          "active",
		PaymentMethod:   pm,
		NextRunAt:       nextRun,
		CreatedAt:       time.Now().UTC(),
		UpdatedAt:       time.Now().UTC(),
	}
	if req.DaysOfWeek != "" {
		so.DaysOfWeek = &req.DaysOfWeek
	}

	if err := s.repo.Create(ctx, so); err != nil {
		return nil, err
	}
	return so, nil
}

func (s *scheduledOrderService) GetMyOrders(ctx context.Context, userID uuid.UUID) ([]ScheduledOrder, error) {
	return s.repo.GetByUserID(ctx, userID)
}

func (s *scheduledOrderService) Cancel(ctx context.Context, id, userID uuid.UUID) error {
	return s.repo.Cancel(ctx, id, userID)
}

func (s *scheduledOrderService) ProcessDueOrders(ctx context.Context) (int, error) {
	orders, err := s.repo.GetPendingDue(ctx, time.Now().UTC())
	if err != nil {
		return 0, err
	}

	processed := 0
	for _, o := range orders {
		now := time.Now().UTC()
		var next *time.Time
		switch o.Recurrence {
		case "daily":
			t := now.Add(24 * time.Hour)
			next = &t
		case "weekly":
			t := now.Add(7 * 24 * time.Hour)
			next = &t
		}

		_ = s.repo.UpdateNextRun(ctx, o.ID, next, now)
		processed++
	}
	return processed, nil
}

func calculateNextRun(scheduleTime, recurrence, daysOfWeek string) *time.Time {
	now := time.Now().UTC()
	hour, min := 12, 0
	fmt.Sscanf(scheduleTime, "%d:%d", &hour, &min)

	next := time.Date(now.Year(), now.Month(), now.Day(), hour, min, 0, 0, time.UTC)
	if next.Before(now) {
		next = next.Add(24 * time.Hour)
	}
	return &next
}
