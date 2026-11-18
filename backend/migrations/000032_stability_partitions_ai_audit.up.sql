-- 000032: Stability DEFAULT Partitions, AI Audit Logs, System Settings & Merchant Busy Flag

-- 1. Ensure DEFAULT partitions exist for all 8 partitioned tables so inserts never fail after Feb 2027
DO $$
DECLARE
    tbl TEXT;
    part_name TEXT;
    tables TEXT[] := ARRAY[
        'orders',
        'order_tracking',
        'wallet_transactions',
        'ledger_entries',
        'notifications',
        'audit_logs',
        'ad_impressions',
        'experiment_assignments'
    ];
BEGIN
    FOREACH tbl IN ARRAY tables LOOP
        IF EXISTS (
            SELECT 1 FROM pg_partitioned_table pt
            JOIN pg_class c ON c.oid = pt.partrelid
            WHERE c.relname = tbl
        ) THEN
            part_name := tbl || '_default';
            IF NOT EXISTS (SELECT 1 FROM pg_class WHERE relname = part_name) THEN
                EXECUTE format('CREATE TABLE %I PARTITION OF %I DEFAULT', part_name, tbl);
            END IF;
        END IF;
    END LOOP;
END $$;

-- 2. AI Governance & Audit Logs (AI_INTEGRATION_PLAN.md §11)
CREATE TABLE IF NOT EXISTS ai_audit_logs (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID REFERENCES users(id) ON DELETE SET NULL,
    user_role       VARCHAR(30) NOT NULL DEFAULT 'customer',
    feature         VARCHAR(60) NOT NULL,
    provider        VARCHAR(30) NOT NULL DEFAULT 'gemini',
    model           VARCHAR(80) NOT NULL DEFAULT 'gemini-2.0-flash',
    prompt_preview  TEXT,
    response_preview TEXT,
    tokens_in       INT NOT NULL DEFAULT 0,
    tokens_out      INT NOT NULL DEFAULT 0,
    latency_ms      INT NOT NULL DEFAULT 0,
    cached          BOOLEAN NOT NULL DEFAULT false,
    flagged         BOOLEAN NOT NULL DEFAULT false,
    flag_reason     TEXT,
    status          VARCHAR(20) NOT NULL DEFAULT 'success',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_ai_audit_logs_created ON ai_audit_logs(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_ai_audit_logs_feature ON ai_audit_logs(feature, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_ai_audit_logs_flagged ON ai_audit_logs(flagged) WHERE flagged = true;

-- 3. Extend existing system_settings table with setting_group for categorized admin settings
ALTER TABLE system_settings ADD COLUMN IF NOT EXISTS setting_group VARCHAR(80) NOT NULL DEFAULT 'general';
CREATE INDEX IF NOT EXISTS idx_system_settings_group ON system_settings(setting_group);

-- 4. Ensure merchants.is_busy column is recorded in migrations
ALTER TABLE merchants ADD COLUMN IF NOT EXISTS is_busy BOOLEAN DEFAULT false;
