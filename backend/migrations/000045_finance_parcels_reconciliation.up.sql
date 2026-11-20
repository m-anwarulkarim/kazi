-- Migration 000045: parcel settlement reference on the journal, daily reconciliation runs, parcel commission rate.

ALTER TABLE fin_journal_entries ADD COLUMN IF NOT EXISTS parcel_id UUID;
ALTER TABLE fin_journal_lines   ADD COLUMN IF NOT EXISTS parcel_id UUID;
CREATE INDEX IF NOT EXISTS idx_fin_journal_entries_parcel ON fin_journal_entries(parcel_id) WHERE parcel_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_fin_lines_parcel ON fin_journal_lines(parcel_id) WHERE parcel_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS fin_reconciliation_runs (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    started_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    finished_at    TIMESTAMPTZ,
    window_days    INT         NOT NULL DEFAULT 7,
    status         VARCHAR(12) NOT NULL DEFAULT 'running' CHECK (status IN ('running','ok','issues','error')),
    issue_count    INT         NOT NULL DEFAULT 0,
    trigger        VARCHAR(12) NOT NULL DEFAULT 'scheduled' CHECK (trigger IN ('scheduled','manual')),
    report         JSONB       NOT NULL DEFAULT '{}'::jsonb,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_fin_recon_runs_started ON fin_reconciliation_runs(started_at DESC);

INSERT INTO system_settings (key, value, description, setting_group) VALUES
    ('finance.parcel_commission_pct', '15', 'Platform commission % on parcel delivery fees (rider receives the rest)', 'finance')
ON CONFLICT (key) DO NOTHING;
