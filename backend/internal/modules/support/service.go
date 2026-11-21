package support

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"gorm.io/gorm"
)

type SupportService interface {
	CreateTicket(ctx context.Context, userID uuid.UUID, req *CreateTicketRequest) (*models.SupportTicket, error)
	GetTicket(ctx context.Context, id, userID uuid.UUID) (*TicketResponse, error)
	GetUserTickets(ctx context.Context, userID uuid.UUID, status string, limit, offset int) (*TicketListResponse, error)
	GetTicketStats(ctx context.Context, userID uuid.UUID) (map[string]int64, error)
	CloseTicket(ctx context.Context, id, userID uuid.UUID) error
	AddMessage(ctx context.Context, ticketID, userID uuid.UUID, req *AddMessageRequest) (*models.SupportMessage, error)
	RequestRefund(ctx context.Context, userID uuid.UUID, req *CreateRefundRequest) (*models.Refund, error)
	GetUserRefunds(ctx context.Context, userID uuid.UUID, limit, offset int) (*RefundListResponse, error)
	GetRefund(ctx context.Context, id, userID uuid.UUID) (*models.Refund, error)
}

type supportService struct {
	repo SupportRepository
	db   *gorm.DB
}

func NewSupportService(repo SupportRepository, db *gorm.DB) SupportService {
	return &supportService{repo: repo, db: db}
}

func generateTicketNumber() string {
	const chars = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, 8)
	for i := range b {
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(chars))))
		b[i] = chars[n.Int64()]
	}
	return "TKT-" + string(b)
}

func (s *supportService) CreateTicket(ctx context.Context, userID uuid.UUID, req *CreateTicketRequest) (*models.SupportTicket, error) {
	ticket := &models.SupportTicket{
		ID:           uuid.New(),
		TicketNumber: generateTicketNumber(),
		UserID:       userID,
		Status:       "open",
	}

	if req.Subject != "" {
		ticket.Subject = &req.Subject
	}
	if req.Description != "" {
		ticket.Description = &req.Description
	}

	// Normalize category to match DB constraint: order_issue, payment, refund, account, driver, merchant, other
	cat := strings.ToLower(strings.TrimSpace(req.Category))
	switch cat {
	case "order", "orders", "order_issue", "delivery":
		cat = "order_issue"
	case "payment", "payments", "payout", "payouts", "billing":
		cat = "payment"
	case "refund", "refunds":
		cat = "refund"
	case "driver", "rider", "courier":
		cat = "driver"
	case "account", "profile", "kyb", "kyc":
		cat = "account"
	case "merchant", "store", "restaurant", "menu", "catalog":
		cat = "merchant"
	default:
		if cat == "" {
			cat = "merchant"
		} else {
			cat = "other"
		}
	}
	ticket.Category = &cat

	// Normalize priority: low, normal, high, urgent
	pri := strings.ToLower(strings.TrimSpace(req.Priority))
	switch pri {
	case "low", "normal", "high", "urgent":
		// valid
	case "medium":
		pri = "normal"
	default:
		pri = "normal"
	}
	ticket.Priority = pri

	if req.OrderID != "" {
		oid, err := uuid.Parse(req.OrderID)
		if err == nil {
			ticket.OrderID = &oid
		}
	}

	if err := s.repo.CreateTicket(ctx, ticket); err != nil {
		return nil, fmt.Errorf("failed to create ticket: %w", err)
	}

	return ticket, nil
}

func (s *supportService) GetTicket(ctx context.Context, id, userID uuid.UUID) (*TicketResponse, error) {
	ticket, err := s.repo.GetTicketByID(ctx, id)
	if err != nil {
		return nil, errors.New("ticket not found")
	}
	if ticket.UserID != userID {
		return nil, errors.New("unauthorized")
	}

	messages, err := s.repo.GetMessagesByTicketID(ctx, id, 100, 0)
	if err != nil {
		messages = []models.SupportMessage{}
	}

	return &TicketResponse{
		SupportTicket: *ticket,
		Messages:      messages,
	}, nil
}

func (s *supportService) GetUserTickets(ctx context.Context, userID uuid.UUID, status string, limit, offset int) (*TicketListResponse, error) {
	tickets, total, err := s.repo.GetTicketsByUserID(ctx, userID, status, limit, offset)
	if err != nil {
		return nil, err
	}
	stats, _ := s.repo.GetTicketStatsByUserID(ctx, userID)
	return &TicketListResponse{Tickets: tickets, Total: total, Stats: stats}, nil
}

func (s *supportService) GetTicketStats(ctx context.Context, userID uuid.UUID) (map[string]int64, error) {
	return s.repo.GetTicketStatsByUserID(ctx, userID)
}

func (s *supportService) CloseTicket(ctx context.Context, id, userID uuid.UUID) error {
	return s.repo.CloseTicket(ctx, id, userID)
}

func (s *supportService) AddMessage(ctx context.Context, ticketID, userID uuid.UUID, req *AddMessageRequest) (*models.SupportMessage, error) {
	ticket, err := s.repo.GetTicketByID(ctx, ticketID)
	if err != nil {
		return nil, errors.New("ticket not found")
	}
	if ticket.UserID != userID {
		return nil, errors.New("unauthorized")
	}

	role := "merchant"
	msg := &models.SupportMessage{
		ID:         uuid.New(),
		TicketID:   ticketID,
		SenderID:   userID,
		SenderRole: &role,
		Message:    req.Message,
		CreatedAt:  time.Now().UTC(),
	}

	if len(req.Attachments) > 0 {
		msg.Attachments = req.Attachments
	}

	if err := s.repo.AddMessage(ctx, msg); err != nil {
		return nil, fmt.Errorf("failed to add message: %w", err)
	}

	// If ticket was resolved or waiting, customer/merchant replying updates status back to open
	if ticket.Status == "resolved" || ticket.Status == "waiting" {
		_ = s.repo.UpdateTicketStatus(ctx, ticketID, "open")
	}

	return msg, nil
}

func (s *supportService) RequestRefund(ctx context.Context, userID uuid.UUID, req *CreateRefundRequest) (*models.Refund, error) {
	orderID, err := uuid.Parse(req.OrderID)
	if err != nil {
		return nil, errors.New("invalid order ID")
	}

	// Look up payment for this order
	var payment models.Payment
	if err := s.db.WithContext(ctx).Where("order_id = ? AND status = ?", orderID, "completed").First(&payment).Error; err != nil {
		return nil, errors.New("no completed payment found for this order")
	}

	if req.Amount > payment.Amount {
		return nil, errors.New("refund amount cannot exceed payment amount")
	}

	reason := req.Reason
	refundTo := req.RefundTo
	if refundTo == "" {
		refundTo = "wallet"
	}

	refund := &models.Refund{
		ID:        uuid.New(),
		PaymentID: payment.ID,
		OrderID:   &orderID,
		UserID:    userID,
		Amount:    req.Amount,
		Reason:    &reason,
		Status:    "pending",
		RefundTo:  &refundTo,
	}

	if err := s.repo.CreateRefund(ctx, refund); err != nil {
		return nil, fmt.Errorf("failed to create refund request: %w", err)
	}

	return refund, nil
}

func (s *supportService) GetUserRefunds(ctx context.Context, userID uuid.UUID, limit, offset int) (*RefundListResponse, error) {
	refunds, total, err := s.repo.GetRefundsByUserID(ctx, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	return &RefundListResponse{Refunds: refunds, Total: total}, nil
}

func (s *supportService) GetRefund(ctx context.Context, id, userID uuid.UUID) (*models.Refund, error) {
	refund, err := s.repo.GetRefundByID(ctx, id)
	if err != nil {
		return nil, errors.New("refund not found")
	}
	if refund.UserID != userID {
		return nil, errors.New("unauthorized")
	}
	return refund, nil
}
