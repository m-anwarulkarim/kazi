-- 000206_rider_pinpoint_and_route_sequence.up.sql
-- Adds Admin pinpoint standby positioning fields on drivers (zone_id remains nullable for out-of-zone placement)
-- and multi-order chaining route_sequence ordering on orders.

ALTER TABLE drivers
    ADD COLUMN IF NOT EXISTS assigned_lat DOUBLE PRECISION,
    ADD COLUMN IF NOT EXISTS assigned_lng DOUBLE PRECISION,
    ADD COLUMN IF NOT EXISTS assigned_label VARCHAR(160),
    ADD COLUMN IF NOT EXISTS assigned_at TIMESTAMPTZ;

ALTER TABLE orders
    ADD COLUMN IF NOT EXISTS route_sequence INT NOT NULL DEFAULT 0;

CREATE INDEX IF NOT EXISTS idx_orders_driver_route_seq
    ON orders (driver_id, route_sequence, created_at)
    WHERE driver_id IS NOT NULL;
