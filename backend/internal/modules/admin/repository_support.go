package admin

import (
	"context"
	"fmt"
	"github.com/google/uuid"
	"time"
)

// ── Support Tickets ─────────────────────────────────────────────────

func (r *adminRepo) GetSupportTickets(ctx context.Context, status string, limit int) ([]SupportTicket, error) {
	if limit <= 0 {
		limit = 20
	}
	q := r.db.WithContext(ctx).Preload("User").Order("CASE priority WHEN 'urgent' THEN 1 WHEN 'high' THEN 2 WHEN 'medium' THEN 3 ELSE 4 END, created_at DESC").Limit(limit)
	if status != "" {
		q = q.Where("status = ?", status)
	}
	var tickets []SupportTicket
	err := q.Find(&tickets).Error
	return tickets, err
}

func (r *adminRepo) GetSupportTicketByID(ctx context.Context, id uuid.UUID) (*SupportTicket, error) {
	var t SupportTicket
	err := r.db.WithContext(ctx).Preload("User").Preload("Messages.Sender").First(&t, "id = ?", id).Error
	return &t, err
}

func (r *adminRepo) CreateSupportTicket(ctx context.Context, ticket *SupportTicket) error {
	return r.db.WithContext(ctx).Create(ticket).Error
}

func (r *adminRepo) UpdateSupportTicket(ctx context.Context, id uuid.UUID, updates map[string]interface{}) error {
	updates["updated_at"] = time.Now().UTC()
	return r.db.WithContext(ctx).Model(&SupportTicket{}).Where("id = ?", id).Updates(updates).Error
}

func (r *adminRepo) AddTicketMessage(ctx context.Context, msg *SupportTicketMessage) error {
	return r.db.WithContext(ctx).Create(msg).Error
}

func (r *adminRepo) GenerateTicketNumber(ctx context.Context) string {
	return fmt.Sprintf("TKT-%d", time.Now().UnixMilli()%100000000)
}
