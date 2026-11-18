DROP INDEX IF EXISTS idx_visitor_logs_event_type;
ALTER TABLE visitor_logs
    DROP COLUMN IF EXISTS referrer,
    DROP COLUMN IF EXISTS event_type;
