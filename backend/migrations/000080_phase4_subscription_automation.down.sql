DROP TABLE IF EXISTS replenish_rules;
DROP TABLE IF EXISTS subscription_runs;
DROP INDEX IF EXISTS idx_subbox_due;
ALTER TABLE subscription_boxes
    DROP COLUMN IF EXISTS failed_attempts,
    DROP COLUMN IF EXISTS last_error,
    DROP COLUMN IF EXISTS last_order_id,
    DROP COLUMN IF EXISTS last_run_at;
