package models

import (
	"time"

	"github.com/google/uuid"
)

type Experiment struct {
	ID          uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Name        string     `gorm:"size:200;not null" json:"name"`
	Description *string    `gorm:"type:text" json:"description,omitempty"`
	Type        *string    `gorm:"size:20;column:type" json:"type,omitempty"`
	Variants    JSON       `gorm:"type:jsonb" json:"variants,omitempty"`
	Targeting   JSON       `gorm:"type:jsonb" json:"targeting,omitempty"`
	Status      string     `gorm:"size:20;default:'draft'" json:"status"`
	StartedAt   *time.Time `json:"started_at,omitempty"`
	EndedAt     *time.Time `json:"ended_at,omitempty"`
	CreatedBy   *uuid.UUID `gorm:"type:uuid" json:"created_by,omitempty"`
	CreatedAt   time.Time  `gorm:"default:now()" json:"created_at"`
}

func (Experiment) TableName() string { return "experiments" }

type ExperimentAssignment struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	ExperimentID uuid.UUID `gorm:"type:uuid;not null;index;uniqueIndex:idx_exp_user" json:"experiment_id"`
	UserID       uuid.UUID `gorm:"type:uuid;not null;index;uniqueIndex:idx_exp_user" json:"user_id"`
	Variant      string    `gorm:"size:50;not null" json:"variant"`
	CreatedAt    time.Time `gorm:"default:now()" json:"created_at"`
}

func (ExperimentAssignment) TableName() string { return "experiment_assignments" }
