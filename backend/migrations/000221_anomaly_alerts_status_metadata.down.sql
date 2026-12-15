DROP INDEX IF EXISTS idx_anomaly_alerts_open;
ALTER TABLE anomaly_alerts
    DROP COLUMN IF EXISTS metadata,
    DROP COLUMN IF EXISTS status;
