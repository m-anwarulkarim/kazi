-- ============================================================================
-- Migration 000037: Real Analytics Telemetry & Clean Demo Logs
-- Adds event_type + referrer columns to visitor_logs for true funnel analytics
-- and removes batch-seeded demo rows from activity_logs, visitor_logs, and
-- bot_activity_logs while preserving real operational records and policies.
-- ============================================================================

ALTER TABLE visitor_logs
    ADD COLUMN IF NOT EXISTS event_type VARCHAR(50) NOT NULL DEFAULT 'PAGEVIEW',
    ADD COLUMN IF NOT EXISTS referrer VARCHAR(500) DEFAULT '';

CREATE INDEX IF NOT EXISTS idx_visitor_logs_event_type ON visitor_logs(event_type);

-- Remove known batch-seeded demo visitor logs (sess_9821_* .. sess_9836_*)
DELETE FROM visitor_logs
WHERE session_id LIKE 'sess_98%'
   OR ip_address IN ('198.51.100.44', '54.210.12.98', '13.212.44.18');

-- Remove known batch-seeded demo bot logs
DELETE FROM bot_activity_logs
WHERE ip_address IN (
    '66.249.66.1', '66.249.66.2', '66.249.66.5', '66.249.66.8',
    '157.55.39.10', '157.55.39.22', '31.13.127.1',
    '20.15.240.11', '20.15.240.18', '54.240.196.15',
    '192.150.10.88', '110.242.68.3', '54.36.148.10',
    '46.229.168.65', '198.51.100.44'
);

-- Remove known batch-seeded demo activity logs (dummy IDs ORD-9821, CALL-784, etc.)
DELETE FROM activity_logs
WHERE entity_id IN (
    'ORD-9821', 'CALL-784', 'ST-48291', 'ITEM-102', 'ORD-9818',
    'WAF-992', 'MART-INV', 'ST-SYNC', 'CAT-89', 'ORD-9790',
    'ORD-9765', 'PRM-102', 'RIDER-4', 'REDIS-SYS', 'ORD-9650',
    'MCH-06', 'SIP-80', 'ORD-9580', 'PRM-50'
);
