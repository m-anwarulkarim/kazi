package support

import (
	"github.com/kazi/delivery-platform/internal/models"
)

type CreateTicketRequest struct {
	OrderID     string `json:"order_id,omitempty" validate:"omitempty,uuid"`
	Category    string `json:"category,omitempty" validate:"omitempty,max=30"`
	Subject     string `json:"subject" validate:"required,max=200"`
	Description string `json:"description" validate:"required"`
	Priority    string `json:"priority,omitempty" validate:"omitempty,oneof=low normal high urgent"`
}

type AddMessageRequest struct {
	Message     string   `json:"message" validate:"required"`
	Attachments []string `json:"attachments,omitempty"`
}

type CreateRefundRequest struct {
	OrderID  string `json:"order_id" validate:"required,uuid"`
	Amount   int64  `json:"amount" validate:"required,gt=0"`
	Reason   string `json:"reason" validate:"required"`
	RefundTo string `json:"refund_to,omitempty" validate:"omitempty,oneof=wallet original"`
}

type TicketResponse struct {
	models.SupportTicket
	Messages []models.SupportMessage `json:"messages,omitempty"`
}

type TicketListResponse struct {
	Tickets []models.SupportTicket `json:"tickets"`
	Total   int64                  `json:"total"`
}

type RefundListResponse struct {
	Refunds []models.Refund `json:"refunds"`
	Total   int64           `json:"total"`
}
