package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type AIConversation struct {
	ID            uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID        *uuid.UUID `gorm:"type:uuid;index" json:"user_id,omitempty"`
	Title         string     `gorm:"type:text;not null;default:''" json:"title"`
	Language      string     `gorm:"size:10;not null;default:'bn'" json:"language"`
	IsActive      bool       `gorm:"default:true" json:"is_active"`
	MessageCount  int        `gorm:"default:0" json:"message_count"`
	LastMessageAt *time.Time `json:"last_message_at,omitempty"`
	CreatedAt     time.Time  `gorm:"default:now()" json:"created_at"`
	UpdatedAt     time.Time  `gorm:"default:now()" json:"updated_at"`

	Messages []AIMessage `gorm:"foreignKey:ConversationID" json:"messages,omitempty"`
}

func (AIConversation) TableName() string { return "ai_conversations" }

type AIMessage struct {
	ID             uuid.UUID       `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	ConversationID uuid.UUID       `gorm:"type:uuid;not null;index" json:"conversation_id"`
	Role           string          `gorm:"size:20;not null" json:"role"`
	Content        string          `gorm:"type:text;not null" json:"content"`
	Intent         *string         `gorm:"size:50" json:"intent,omitempty"`
	ActionType     *string         `gorm:"size:50" json:"action_type,omitempty"`
	ActionPayload  json.RawMessage `gorm:"type:jsonb" json:"action_payload,omitempty"`
	ActionResult   json.RawMessage `gorm:"type:jsonb" json:"action_result,omitempty"`
	TokensUsed     int             `gorm:"default:0" json:"tokens_used"`
	LatencyMs      int             `gorm:"default:0" json:"latency_ms"`
	CreatedAt      time.Time       `gorm:"default:now()" json:"created_at"`
}

func (AIMessage) TableName() string { return "ai_messages" }
