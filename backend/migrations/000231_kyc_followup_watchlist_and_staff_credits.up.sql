-- Migration 000231: Non-Blocking KYC Pending Docs Follow-Up, Watchlist & Staff Promotion Credit Ledger
-- Idempotent & transactional (no CONCURRENTLY).

ALTER TABLE merchants
    ADD COLUMN IF NOT EXISTS pending_docs_followup BOOLEAN NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS followup_claimed_by UUID REFERENCES users(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS followup_claimed_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS followup_last_contacted_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS followup_notes TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS followup_resolved_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS followup_resolved_by UUID REFERENCES users(id) ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS idx_merchants_pending_docs_followup
    ON merchants (pending_docs_followup, followup_claimed_by)
    WHERE pending_docs_followup = true AND deleted_at IS NULL;

ALTER TABLE merchant_onboarding_applications
    ADD COLUMN IF NOT EXISTS pending_docs_followup BOOLEAN NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS followup_claimed_by UUID REFERENCES users(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS followup_claimed_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS followup_last_contacted_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS followup_notes TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS followup_resolved_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS followup_resolved_by UUID REFERENCES users(id) ON DELETE SET NULL;

CREATE TABLE IF NOT EXISTS admin_staff_credits (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    staff_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    staff_name VARCHAR(160) NOT NULL DEFAULT '',
    category VARCHAR(32) NOT NULL CHECK (category IN ('pending_docs_resolved', 'defaulter_recovered', 'complaint_resolved', 'manual_bonus')),
    points INTEGER NOT NULL DEFAULT 10,
    entity_type VARCHAR(40) NOT NULL DEFAULT '',
    entity_id UUID,
    dedup_key VARCHAR(160) UNIQUE,
    summary TEXT NOT NULL DEFAULT '',
    awarded_by UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_admin_staff_credits_staff_created
    ON admin_staff_credits (staff_user_id, created_at DESC);

INSERT INTO system_settings (key, value, description, setting_group)
VALUES
    ('watchlist.credit_pending_docs', '10', 'Staff promotion credit points awarded for resolving a Pending Docs store follow-up', 'watchlist'),
    ('watchlist.credit_defaulter', '15', 'Staff promotion credit points awarded for recovering a defaulter balance/invoice', 'watchlist'),
    ('watchlist.credit_complaint', '10', 'Staff promotion credit points awarded for resolving an escalated complaint', 'watchlist')
ON CONFLICT (key) DO NOTHING;
