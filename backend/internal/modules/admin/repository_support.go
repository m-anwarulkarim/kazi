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
	if err := r.db.WithContext(ctx).Create(msg).Error; err != nil {
		return err
	}
	// Sync to support_messages so merchant chat sees the admin's reply in real-time
	_ = r.db.WithContext(ctx).Table("support_messages").Create(map[string]interface{}{
		"id":              msg.ID,
		"ticket_id":       msg.TicketID,
		"sender_id":       msg.SenderID,
		"sender_role":     "admin",
		"message":         msg.Message,
		"is_ai_generated": false,
		"created_at":      msg.CreatedAt,
	}).Error
	return nil
}

func (r *adminRepo) GenerateTicketNumber(ctx context.Context) string {
	return fmt.Sprintf("TKT-%d", time.Now().UnixMilli()%100000000)
}
