DROP INDEX IF EXISTS idx_onboarding_audit_entity;
DROP TABLE IF EXISTS onboarding_audit_logs;

ALTER TABLE driver_onboarding_applications
    DROP COLUMN IF EXISTS last_edited_at,
    DROP COLUMN IF EXISTS last_edited_by,
    DROP COLUMN IF EXISTS correction_note;

ALTER TABLE merchant_onboarding_applications
    DROP COLUMN IF EXISTS last_edited_at,
    DROP COLUMN IF EXISTS last_edited_by,
    DROP COLUMN IF EXISTS correction_note;
