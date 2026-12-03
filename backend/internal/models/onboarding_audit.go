package models

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// OnboardingAuditLog records every applicant or admin modification on
// merchant_onboarding_applications and driver_onboarding_applications.
type OnboardingAuditLog struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	EntityType    string    `gorm:"size:30;not null;index" json:"entity_type"`
	EntityID      uuid.UUID `gorm:"type:uuid;not null;index" json:"entity_id"`
	ActorID       uuid.UUID `gorm:"type:uuid;not null" json:"actor_id"`
	ActorName     string    `gorm:"-" json:"actor_name,omitempty"`
	ActorRole     string    `gorm:"size:20;not null" json:"actor_role"`
	Action        string    `gorm:"size:30;not null" json:"action"`
	ChangedFields JSON      `gorm:"type:jsonb;default:'{}'" json:"changed_fields"`
	Reason        *string   `gorm:"type:text" json:"reason,omitempty"`
	CreatedAt     time.Time `gorm:"default:now()" json:"created_at"`
}

func (OnboardingAuditLog) TableName() string { return "onboarding_audit_logs" }

var onboardingAuditOnce sync.Once

// EnsureOnboardingAuditSchema idempotently adds edit/correction columns and the audit table
// when running against a database that has not yet applied migration 000095.
func EnsureOnboardingAuditSchema(db *gorm.DB) {
	if db == nil {
		return
	}
	onboardingAuditOnce.Do(func() {
		_ = db.Exec(`
			ALTER TABLE merchant_onboarding_applications
				ADD COLUMN IF NOT EXISTS correction_note TEXT,
				ADD COLUMN IF NOT EXISTS last_edited_by UUID,
				ADD COLUMN IF NOT EXISTS last_edited_at TIMESTAMPTZ,
				ADD COLUMN IF NOT EXISTS metadata JSONB DEFAULT '{}'::jsonb;
			ALTER TABLE driver_onboarding_applications
				ADD COLUMN IF NOT EXISTS correction_note TEXT,
				ADD COLUMN IF NOT EXISTS last_edited_by UUID,
				ADD COLUMN IF NOT EXISTS last_edited_at TIMESTAMPTZ;
			CREATE TABLE IF NOT EXISTS onboarding_audit_logs (
				id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
				entity_type VARCHAR(30) NOT NULL,
				entity_id UUID NOT NULL,
				actor_id UUID NOT NULL,
				actor_role VARCHAR(20) NOT NULL,
				action VARCHAR(30) NOT NULL,
				changed_fields JSONB NOT NULL DEFAULT '{}'::jsonb,
				reason TEXT,
				created_at TIMESTAMPTZ NOT NULL DEFAULT now()
			);
			CREATE INDEX IF NOT EXISTS idx_onboarding_audit_entity
				ON onboarding_audit_logs (entity_type, entity_id, created_at DESC);
		`).Error
	})
}

// FieldChange captures a single field's before/after value for audit logs.
type FieldChange struct {
	Old interface{} `json:"old"`
	New interface{} `json:"new"`
}

// RecordOnboardingAudit persists an audit entry if db is non-nil.
func RecordOnboardingAudit(ctx context.Context, db *gorm.DB, entityType string, entityID, actorID uuid.UUID, actorRole, action string, changes map[string]FieldChange, reason string) {
	if db == nil || entityID == uuid.Nil || actorID == uuid.Nil {
		return
	}
	EnsureOnboardingAuditSchema(db)
	if changes == nil {
		changes = map[string]FieldChange{}
	}
	raw, _ := json.Marshal(changes)
	var reasonPtr *string
	if reason != "" {
		reasonPtr = &reason
	}
	entry := OnboardingAuditLog{
		EntityType:    entityType,
		EntityID:      entityID,
		ActorID:       actorID,
		ActorRole:     actorRole,
		Action:        action,
		ChangedFields: JSON(raw),
		Reason:        reasonPtr,
		CreatedAt:     time.Now().UTC(),
	}
	_ = db.WithContext(ctx).Create(&entry).Error
}

// ListOnboardingAuditLogs returns chronological history (newest first) enriched with actor full_name.
func ListOnboardingAuditLogs(ctx context.Context, db *gorm.DB, entityType string, entityID uuid.UUID) ([]OnboardingAuditLog, error) {
	if db == nil {
		return []OnboardingAuditLog{}, nil
	}
	EnsureOnboardingAuditSchema(db)
	var rows []OnboardingAuditLog
	err := db.WithContext(ctx).Raw(`
		SELECT l.id, l.entity_type, l.entity_id, l.actor_id,
		       COALESCE(u.full_name, '') AS actor_name,
		       l.actor_role, l.action, l.changed_fields, l.reason, l.created_at
		FROM onboarding_audit_logs l
		LEFT JOIN users u ON u.id = l.actor_id
		WHERE l.entity_type = ? AND l.entity_id = ?
		ORDER BY l.created_at DESC
		LIMIT 50`, entityType, entityID,
	).Scan(&rows).Error
	if rows == nil {
		rows = []OnboardingAuditLog{}
	}
	return rows, err
}
