ALTER TABLE drivers
    ADD COLUMN IF NOT EXISTS max_concurrent_orders INT NOT NULL DEFAULT 1,
    ADD COLUMN IF NOT EXISTS current_active_orders INT NOT NULL DEFAULT 0;

UPDATE drivers SET max_concurrent_orders = 3
WHERE vehicle_type IN ('car', 'van', 'truck');

UPDATE drivers SET max_concurrent_orders = 2
WHERE vehicle_type = 'bicycle';
