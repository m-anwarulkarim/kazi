package models

import (
	"time"

	"github.com/google/uuid"
)

type SupportTicket struct {
	ID           uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TicketNumber string     `gorm:"size:20;uniqueIndex;not null" json:"ticket_number"`
	UserID       uuid.UUID  `gorm:"type:uuid;not null;index" json:"user_id"`
	OrderID      *uuid.UUID `gorm:"type:uuid" json:"order_id,omitempty"`
	Category     *string    `gorm:"size:30" json:"category,omitempty"`
	Subject      *string    `gorm:"size:200" json:"subject,omitempty"`
	Description  *string    `gorm:"type:text" json:"description,omitempty"`
	Priority     string     `gorm:"size:10;default:'normal'" json:"priority"`
	Status       string     `gorm:"size:20;default:'open'" json:"status"`
	AssignedTo   *uuid.UUID `gorm:"type:uuid" json:"assigned_to,omitempty"`
	Resolution   *string    `gorm:"type:text" json:"resolution,omitempty"`
	ResolvedAt   *time.Time `json:"resolved_at,omitempty"`
	CreatedAt    time.Time  `gorm:"default:now()" json:"created_at"`
	UpdatedAt    time.Time  `gorm:"default:now()" json:"updated_at"`

	User *User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

func (SupportTicket) TableName() string { return "support_tickets" }

type SupportMessage struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TicketID      uuid.UUID `gorm:"type:uuid;not null;index" json:"ticket_id"`
	SenderID      uuid.UUID `gorm:"type:uuid;not null" json:"sender_id"`
	SenderRole    *string   `gorm:"size:20" json:"sender_role,omitempty"`
	Message       string    `gorm:"type:text;not null" json:"message"`
	Attachments   StringArr `gorm:"type:varchar(500)[]" json:"attachments,omitempty"`
	IsAIGenerated bool      `gorm:"default:false;column:is_ai_generated" json:"is_ai_generated"`
	CreatedAt     time.Time `gorm:"default:now()" json:"created_at"`

	Sender *User `gorm:"foreignKey:SenderID" json:"sender,omitempty"`
}

func (SupportMessage) TableName() string { return "support_messages" }

type Conversation struct {
	ID             uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	OrderID        *uuid.UUID `gorm:"type:uuid" json:"order_id,omitempty"`
	Type           *string    `gorm:"size:20;column:type" json:"type,omitempty"`
	ParticipantIDs UUIDArr    `gorm:"type:uuid[];not null;column:participant_ids" json:"participant_ids"`
	Status         string     `gorm:"size:20;default:'active'" json:"status"`
	CreatedAt      time.Time  `gorm:"default:now()" json:"created_at"`
	ClosedAt       *time.Time `json:"closed_at,omitempty"`

	Messages []Message `gorm:"foreignKey:ConversationID" json:"messages,omitempty"`
}

func (Conversation) TableName() string { return "conversations" }

type Message struct {
	ID             uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	ConversationID uuid.UUID  `gorm:"type:uuid;not null;index" json:"conversation_id"`
	SenderID       uuid.UUID  `gorm:"type:uuid;not null" json:"sender_id"`
	Content        string     `gorm:"type:text;not null" json:"content"`
	ContentType    string     `gorm:"size:20;default:'text'" json:"content_type"`
	MediaURL       *string    `gorm:"size:500;column:media_url" json:"media_url,omitempty"`
	IsTranslated   bool       `gorm:"default:false" json:"is_translated"`
	OriginalLang   *string    `gorm:"size:10" json:"original_lang,omitempty"`
	TranslatedText *string    `gorm:"type:text" json:"translated_text,omitempty"`
	IsRead         bool       `gorm:"default:false" json:"is_read"`
	ReadAt         *time.Time `json:"read_at,omitempty"`
	CreatedAt      time.Time  `gorm:"default:now()" json:"created_at"`
}

func (Message) TableName() string { return "messages" }
