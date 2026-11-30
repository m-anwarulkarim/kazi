ALTER TABLE drivers
    DROP COLUMN IF EXISTS current_active_orders,
    DROP COLUMN IF EXISTS max_concurrent_orders;
