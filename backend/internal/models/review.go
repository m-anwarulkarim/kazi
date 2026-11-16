package models

import (
	"time"

	"github.com/google/uuid"
)

type Review struct {
	ID         uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID     uuid.UUID  `gorm:"type:uuid;not null;index" json:"user_id"`
	OrderID    uuid.UUID  `gorm:"type:uuid;not null" json:"order_id"`
	MerchantID *uuid.UUID `gorm:"type:uuid;index" json:"merchant_id,omitempty"`
	DriverID   *uuid.UUID `gorm:"type:uuid;index" json:"driver_id,omitempty"`
	TargetType *string    `gorm:"size:20" json:"target_type,omitempty"`
	TargetID   uuid.UUID  `gorm:"type:uuid;not null" json:"target_id"`
	Rating     float64    `gorm:"type:numeric(2,1);not null" json:"rating"`
	Comment    *string    `gorm:"type:text" json:"comment,omitempty"`
	ImageURLs  StringArr  `gorm:"type:varchar(500)[];column:image_urls" json:"image_urls,omitempty"`
	Sentiment  *string    `gorm:"size:10" json:"sentiment,omitempty"`
	IsVerified bool       `gorm:"default:true" json:"is_verified"`
	IsFlagged  bool       `gorm:"default:false" json:"is_flagged"`
	Reply      *string    `gorm:"type:text" json:"reply,omitempty"`
	RepliedAt  *time.Time `json:"replied_at,omitempty"`
	CreatedAt  time.Time  `gorm:"default:now()" json:"created_at"`
	UpdatedAt  time.Time  `gorm:"default:now()" json:"updated_at"`
	DeletedAt  *time.Time `gorm:"index" json:"-"`

	User *User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

func (Review) TableName() string { return "reviews" }
