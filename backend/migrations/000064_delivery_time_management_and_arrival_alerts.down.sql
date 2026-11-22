DROP TABLE IF EXISTS order_time_extensions;

ALTER TABLE orders
    DROP COLUMN IF EXISTS eta_extended_minutes,
    DROP COLUMN IF EXISTS eta_extension_reason,
    DROP COLUMN IF EXISTS admin_eta_override,
    DROP COLUMN IF EXISTS arrival_alert_minutes,
    DROP COLUMN IF EXISTS arrival_alert_sent_at;

DELETE FROM system_settings WHERE key IN ('logistics.default_arrival_alert_minutes', 'logistics.max_eta_extension_minutes');
