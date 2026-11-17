package scheduled

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ScheduledOrderRepository interface {
	Create(ctx context.Context, so *ScheduledOrder) error
	GetByUserID(ctx context.Context, userID uuid.UUID) ([]ScheduledOrder, error)
	GetByID(ctx context.Context, id uuid.UUID) (*ScheduledOrder, error)
	Cancel(ctx context.Context, id, userID uuid.UUID) error
	GetPendingDue(ctx context.Context, before time.Time) ([]ScheduledOrder, error)
	UpdateNextRun(ctx context.Context, id uuid.UUID, nextRun *time.Time, lastRun time.Time) error
}

type scheduledOrderRepository struct {
	db *gorm.DB
}

func NewScheduledOrderRepository(db *gorm.DB) ScheduledOrderRepository {
	return &scheduledOrderRepository{db: db}
}

func (r *scheduledOrderRepository) Create(ctx context.Context, so *ScheduledOrder) error {
	if so.ID == uuid.Nil {
		so.ID = uuid.New()
	}
	return r.db.WithContext(ctx).Create(so).Error
}

func (r *scheduledOrderRepository) GetByUserID(ctx context.Context, userID uuid.UUID) ([]ScheduledOrder, error) {
	var orders []ScheduledOrder
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND status != 'cancelled'", userID).
		Order("created_at DESC").
		Find(&orders).Error
	return orders, err
}

func (r *scheduledOrderRepository) GetByID(ctx context.Context, id uuid.UUID) (*ScheduledOrder, error) {
	var so ScheduledOrder
	err := r.db.WithContext(ctx).First(&so, "id = ?", id).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &so, err
}

func (r *scheduledOrderRepository) Cancel(ctx context.Context, id, userID uuid.UUID) error {
	res := r.db.WithContext(ctx).Model(&ScheduledOrder{}).
		Where("id = ? AND user_id = ? AND status = 'active'", id, userID).
		Update("status", "cancelled")
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return res.Error
}

func (r *scheduledOrderRepository) GetPendingDue(ctx context.Context, before time.Time) ([]ScheduledOrder, error) {
	var orders []ScheduledOrder
	err := r.db.WithContext(ctx).
		Where("status = 'active' AND next_run_at IS NOT NULL AND next_run_at <= ?", before).
		Limit(100).
		Find(&orders).Error
	return orders, err
}

func (r *scheduledOrderRepository) UpdateNextRun(ctx context.Context, id uuid.UUID, nextRun *time.Time, lastRun time.Time) error {
	updates := map[string]interface{}{
		"last_run_at": lastRun,
		"updated_at":  time.Now().UTC(),
	}
	if nextRun != nil {
		updates["next_run_at"] = *nextRun
	} else {
		updates["next_run_at"] = nil
		updates["status"] = "completed"
	}
	return r.db.WithContext(ctx).Model(&ScheduledOrder{}).Where("id = ?", id).Updates(updates).Error
}
