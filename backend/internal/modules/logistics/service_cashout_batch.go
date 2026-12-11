package logistics

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/modules/finance"
	"time"
)

// Incentives & atomic Cashout implemented in earnings_incentives.go

func (s *logisticsService) GetCashoutSummary(ctx context.Context, driverID uuid.UUID) (*CashoutSummary, error) {
	return s.repo.GetCashoutSummary(ctx, driverID)
}

func (s *logisticsService) GetRiderStatement(ctx context.Context, driverID uuid.UUID, from, to time.Time) (*finance.RiderStatement, error) {
	return finance.GetRiderStatement(ctx, s.db, driverID, from, to)
}

func (s *logisticsService) GetCashoutHistory(ctx context.Context, driverID uuid.UUID, statusFilter string, limit int) ([]models.DriverCashoutRequest, error) {
	return s.repo.GetDriverCashoutHistory(ctx, driverID, statusFilter, limit)
}

// ── Batch Orders ────────────────────────────────────────────────────

func (s *logisticsService) CreateBatchDelivery(ctx context.Context, driverID uuid.UUID, req *CreateBatchRequest) (*models.BatchDeliveryGroup, error) {
	existing, _ := s.repo.GetActiveBatchByDriver(ctx, driverID)
	if existing != nil {
		return nil, errors.New("you already have an active batch delivery")
	}

	batch := &models.BatchDeliveryGroup{
		DriverID:    driverID,
		Status:      models.BatchStatusActive,
		TotalOrders: len(req.OrderIDs),
	}

	if err := s.repo.CreateBatchGroup(ctx, batch); err != nil {
		return nil, err
	}

	for i, oidStr := range req.OrderIDs {
		oid, err := uuid.Parse(oidStr)
		if err != nil {
			continue
		}

		item := models.BatchDeliveryItem{
			BatchID:        batch.ID,
			OrderID:        oid,
			SequenceNumber: i + 1,
			Status:         models.BatchItemPending,
		}

		s.db.WithContext(ctx).Create(&item)

		s.db.WithContext(ctx).Model(&models.Order{}).Where("id = ?", oid).Update("driver_id", driverID)
	}

	return s.repo.GetActiveBatchByDriver(ctx, driverID)
}

func (s *logisticsService) GetActiveBatch(ctx context.Context, driverID uuid.UUID) (*models.BatchDeliveryGroup, error) {
	return s.repo.GetActiveBatchByDriver(ctx, driverID)
}

func (s *logisticsService) UpdateBatchItem(ctx context.Context, driverID, itemID uuid.UUID, status string) error {
	var owned int64
	if err := s.db.WithContext(ctx).Raw(`
		SELECT COUNT(*) FROM batch_delivery_items bi
		JOIN batch_delivery_groups bg ON bg.id = bi.batch_id
		WHERE bi.id = ? AND bg.driver_id = ?`, itemID, driverID).Scan(&owned).Error; err != nil || owned == 0 {
		return errors.New("batch item not found or not owned by this driver")
	}
	return s.repo.UpdateBatchItemStatus(ctx, itemID, status)
}

func (s *logisticsService) CompleteBatch(ctx context.Context, driverID, batchID uuid.UUID) error {
	var owned int64
	if err := s.db.WithContext(ctx).Table("batch_delivery_groups").
		Where("id = ? AND driver_id = ?", batchID, driverID).Count(&owned).Error; err != nil || owned == 0 {
		return errors.New("batch not found or not owned by this driver")
	}
	return s.repo.CompleteBatch(ctx, batchID)
}
