-- Harden approval_requests with country scoping, currency code, and idempotent execution tracking

ALTER TABLE approval_requests
    ADD COLUMN IF NOT EXISTS country_id UUID NULL REFERENCES countries(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS currency_code VARCHAR(8) NOT NULL DEFAULT 'BDT',
    ADD COLUMN IF NOT EXISTS executed_at TIMESTAMPTZ NULL,
    ADD COLUMN IF NOT EXISTS execution_note TEXT NULL;

CREATE INDEX IF NOT EXISTS idx_approval_requests_country_status
    ON approval_requests(country_id, status, created_at DESC);

CREATE UNIQUE INDEX IF NOT EXISTS idx_approval_votes_unique_voter
    ON approval_votes(request_id, voter_id);
