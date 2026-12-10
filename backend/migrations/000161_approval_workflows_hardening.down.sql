-- Rollback 000161_approval_workflows_hardening

DROP INDEX IF EXISTS idx_approval_votes_unique_voter;
DROP INDEX IF EXISTS idx_approval_requests_country_status;

ALTER TABLE approval_requests
    DROP COLUMN IF EXISTS execution_note,
    DROP COLUMN IF EXISTS executed_at,
    DROP COLUMN IF EXISTS currency_code,
    DROP COLUMN IF EXISTS country_id;
