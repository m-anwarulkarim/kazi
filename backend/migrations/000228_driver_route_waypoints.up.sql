-- ============================================================================
-- Migration 000228: Rider Planned Waypoints ("Go-To" Map Pins)
-- 100% idempotent, transaction-safe (no CONCURRENTLY).
-- ============================================================================

CREATE TABLE IF NOT EXISTS driver_route_waypoints (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    driver_id UUID NOT NULL REFERENCES drivers(id) ON DELETE CASCADE,
    zone_id UUID REFERENCES zones(id) ON DELETE SET NULL,
    label VARCHAR(200) NOT NULL DEFAULT 'Standby Waypoint',
    note TEXT,
    lat DOUBLE PRECISION NOT NULL,
    lng DOUBLE PRECISION NOT NULL,
    sequence_order INT NOT NULL DEFAULT 1,
    status VARCHAR(24) NOT NULL DEFAULT 'pending',
    created_by UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_driver_route_waypoints_driver_status
    ON driver_route_waypoints (driver_id, status, sequence_order ASC);
