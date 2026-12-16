-- Rollback Migration 000231

DELETE FROM system_settings WHERE key IN (
    'watchlist.credit_pending_docs',
    'watchlist.credit_defaulter',
    'watchlist.credit_complaint'
);

DROP INDEX IF EXISTS idx_admin_staff_credits_staff_created;
DROP TABLE IF EXISTS admin_staff_credits;

ALTER TABLE merchant_onboarding_applications
    DROP COLUMN IF EXISTS followup_resolved_by,
    DROP COLUMN IF EXISTS followup_resolved_at,
    DROP COLUMN IF EXISTS followup_notes,
    DROP COLUMN IF EXISTS followup_last_contacted_at,
    DROP COLUMN IF EXISTS followup_claimed_at,
    DROP COLUMN IF EXISTS followup_claimed_by,
    DROP COLUMN IF EXISTS pending_docs_followup;

DROP INDEX IF EXISTS idx_merchants_pending_docs_followup;

ALTER TABLE merchants
    DROP COLUMN IF EXISTS followup_resolved_by,
    DROP COLUMN IF EXISTS followup_resolved_at,
    DROP COLUMN IF EXISTS followup_notes,
    DROP COLUMN IF EXISTS followup_last_contacted_at,
    DROP COLUMN IF EXISTS followup_claimed_at,
    DROP COLUMN IF EXISTS followup_claimed_by,
    DROP COLUMN IF EXISTS pending_docs_followup;
