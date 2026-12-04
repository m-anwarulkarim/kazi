-- Approved merchants can request changes to their business details; an admin approves or rejects.
CREATE TABLE IF NOT EXISTS merchant_change_requests (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    application_id   UUID        NOT NULL,
    user_id          UUID        NOT NULL,
    changes          JSONB       NOT NULL DEFAULT '{}'::jsonb,
    status           VARCHAR(20) NOT NULL DEFAULT 'pending',
    rejection_reason TEXT,
    reviewer_id      UUID,
    reviewed_at      TIMESTAMPTZ,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_mcr_status ON merchant_change_requests (status, created_at DESC);
CREATE UNIQUE INDEX IF NOT EXISTS idx_mcr_one_pending ON merchant_change_requests (application_id) WHERE status = 'pending';
