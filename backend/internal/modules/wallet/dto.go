package wallet

import (
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
)

type WalletResponse struct {
	ID         uuid.UUID `json:"id"`
	UserID     uuid.UUID `json:"user_id"`
	Balance    int64     `json:"balance"`
	Currency   string    `json:"currency"`
	IsActive   bool      `json:"is_active"`
	DailyLimit int64     `json:"daily_limit"`
	CreatedAt  time.Time `json:"created_at"`
}

type TransactionResponse struct {
	models.WalletTransaction
}

type TopupRequest struct {
	Amount int64  `json:"amount" validate:"required,min=1000,max=5000000"`
	Method string `json:"method" validate:"required"`
}

type TransferRequest struct {
	RecipientPhone string `json:"recipient_phone" validate:"required"`
	Amount         int64  `json:"amount" validate:"required,min=100"`
	PIN            string `json:"pin" validate:"required"`
}

type SetPINRequest struct {
	PIN string `json:"pin" validate:"required,len=4"`
}

type TransactionListResponse struct {
	Transactions []models.WalletTransaction `json:"transactions"`
	Total        int64                      `json:"total"`
	Limit        int                        `json:"limit"`
	Offset       int                        `json:"offset"`
}
