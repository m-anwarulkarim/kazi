-- 000206_rider_pinpoint_and_route_sequence.down.sql

DROP INDEX IF EXISTS idx_orders_driver_route_seq;

ALTER TABLE orders
    DROP COLUMN IF EXISTS route_sequence;

ALTER TABLE drivers
    DROP COLUMN IF EXISTS assigned_at,
    DROP COLUMN IF EXISTS assigned_label,
    DROP COLUMN IF EXISTS assigned_lng,
    DROP COLUMN IF EXISTS assigned_lat;
