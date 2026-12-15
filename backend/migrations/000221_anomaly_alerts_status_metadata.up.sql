-- anomaly_alerts was created in 000031 without `status` / `metadata`, but the order service
-- (no-rider pharmacy alert) and smart dispatch (admin fallback) INSERT using both columns, so those
-- alerts were never stored and the admin urgent banner could never fire.
-- Idempotent: a no-op for any column that was already added by hand.
ALTER TABLE anomaly_alerts
    ADD COLUMN IF NOT EXISTS status   VARCHAR(20) NOT NULL DEFAULT 'open',
    ADD COLUMN IF NOT EXISTS metadata JSONB       NOT NULL DEFAULT '{}'::jsonb;

UPDATE anomaly_alerts SET status = 'acknowledged' WHERE is_acknowledged AND status = 'open';

-- Serves the dashboard badge and the admin layout poll (open alerts, newest first).
CREATE INDEX IF NOT EXISTS idx_anomaly_alerts_open
    ON anomaly_alerts (alert_type, created_at DESC)
    WHERE is_acknowledged = false;
