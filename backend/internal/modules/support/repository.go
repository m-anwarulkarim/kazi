package support

import (
	"context"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"gorm.io/gorm"
)

type SupportRepository interface {
	CreateTicket(ctx context.Context, ticket *models.SupportTicket) error
	GetTicketByID(ctx context.Context, id uuid.UUID) (*models.SupportTicket, error)
	GetTicketsByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]models.SupportTicket, int64, error)
	UpdateTicketStatus(ctx context.Context, id uuid.UUID, status string) error
	AddMessage(ctx context.Context, msg *models.SupportMessage) error
	GetMessagesByTicketID(ctx context.Context, ticketID uuid.UUID, limit, offset int) ([]models.SupportMessage, error)
	CreateRefund(ctx context.Context, refund *models.Refund) error
	GetRefundsByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]models.Refund, int64, error)
	GetRefundByID(ctx context.Context, id uuid.UUID) (*models.Refund, error)
}

type supportRepository struct {
	db *gorm.DB
}

func NewSupportRepository(db *gorm.DB) SupportRepository {
	return &supportRepository{db: db}
}

func (r *supportRepository) CreateTicket(ctx context.Context, ticket *models.SupportTicket) error {
	return r.db.WithContext(ctx).Create(ticket).Error
}

func (r *supportRepository) GetTicketByID(ctx context.Context, id uuid.UUID) (*models.SupportTicket, error) {
	var ticket models.SupportTicket
	err := r.db.WithContext(ctx).Preload("User").Where("id = ?", id).First(&ticket).Error
	if err != nil {
		return nil, err
	}
	return &ticket, nil
}

func (r *supportRepository) GetTicketsByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]models.SupportTicket, int64, error) {
	var tickets []models.SupportTicket
	var total int64

	q := r.db.WithContext(ctx).Model(&models.SupportTicket{}).Where("user_id = ?", userID)
	q.Count(&total)

	if limit <= 0 {
		limit = 20
	}
	err := q.Order("created_at DESC").Limit(limit).Offset(offset).Find(&tickets).Error
	return tickets, total, err
}

func (r *supportRepository) UpdateTicketStatus(ctx context.Context, id uuid.UUID, status string) error {
	return r.db.WithContext(ctx).Model(&models.SupportTicket{}).Where("id = ?", id).Update("status", status).Error
}

func (r *supportRepository) AddMessage(ctx context.Context, msg *models.SupportMessage) error {
	return r.db.WithContext(ctx).Create(msg).Error
}

func (r *supportRepository) GetMessagesByTicketID(ctx context.Context, ticketID uuid.UUID, limit, offset int) ([]models.SupportMessage, error) {
	var messages []models.SupportMessage
	if limit <= 0 {
		limit = 50
	}
	err := r.db.WithContext(ctx).
		Where("ticket_id = ?", ticketID).
		Order("created_at ASC").
		Limit(limit).Offset(offset).
		Find(&messages).Error
	return messages, err
}

func (r *supportRepository) CreateRefund(ctx context.Context, refund *models.Refund) error {
	return r.db.WithContext(ctx).Create(refund).Error
}

func (r *supportRepository) GetRefundsByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]models.Refund, int64, error) {
	var refunds []models.Refund
	var total int64

	q := r.db.WithContext(ctx).Model(&models.Refund{}).Where("user_id = ?", userID)
	q.Count(&total)

	if limit <= 0 {
		limit = 20
	}
	err := q.Order("created_at DESC").Limit(limit).Offset(offset).Find(&refunds).Error
	return refunds, total, err
}

func (r *supportRepository) GetRefundByID(ctx context.Context, id uuid.UUID) (*models.Refund, error) {
	var refund models.Refund
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&refund).Error
	if err != nil {
		return nil, err
	}
	return &refund, nil
}
