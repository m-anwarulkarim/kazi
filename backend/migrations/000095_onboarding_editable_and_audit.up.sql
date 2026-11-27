-- Support editable onboarding applications (Merchant & Rider),
-- admin "request changes" workflow, and field-level audit history.

ALTER TABLE merchant_onboarding_applications
    ADD COLUMN IF NOT EXISTS correction_note TEXT,
    ADD COLUMN IF NOT EXISTS last_edited_by UUID,
    ADD COLUMN IF NOT EXISTS last_edited_at TIMESTAMPTZ;

ALTER TABLE driver_onboarding_applications
    ADD COLUMN IF NOT EXISTS correction_note TEXT,
    ADD COLUMN IF NOT EXISTS last_edited_by UUID,
    ADD COLUMN IF NOT EXISTS last_edited_at TIMESTAMPTZ;

CREATE TABLE IF NOT EXISTS onboarding_audit_logs (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    entity_type     VARCHAR(30) NOT NULL, -- 'merchant_app' | 'rider_app'
    entity_id       UUID NOT NULL,
    actor_id        UUID NOT NULL,
    actor_role      VARCHAR(20) NOT NULL, -- 'applicant' | 'admin'
    action          VARCHAR(30) NOT NULL, -- 'edit' | 'request_changes' | 'resubmit' | 'approve' | 'reject'
    changed_fields  JSONB NOT NULL DEFAULT '{}'::jsonb,
    reason          TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_onboarding_audit_entity
    ON onboarding_audit_logs (entity_type, entity_id, created_at DESC);
