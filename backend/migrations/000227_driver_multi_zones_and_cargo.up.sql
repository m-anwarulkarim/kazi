-- ============================================================================
-- Migration 000227: Rider Multi-Zone Assignment & Multi-Order Capacity Control
-- 100% idempotent, transaction-safe (no CONCURRENTLY).
-- ============================================================================

-- 1. Ensure driver_zones has is_primary flag for primary/home working zone
ALTER TABLE driver_zones
    ADD COLUMN IF NOT EXISTS is_primary BOOLEAN NOT NULL DEFAULT false;

-- 2. Deduplicate any legacy duplicate (driver_id, zone_id) rows before unique index
DELETE FROM driver_zones a
USING driver_zones b
WHERE a.ctid < b.ctid
  AND a.driver_id = b.driver_id
  AND a.zone_id = b.zone_id;

-- 3. Indexes for fast multi-zone lookups & upsert conflict targets
CREATE UNIQUE INDEX IF NOT EXISTS uq_driver_zones_driver_zone
    ON driver_zones(driver_id, zone_id);

CREATE INDEX IF NOT EXISTS idx_driver_zones_zone_id
    ON driver_zones(zone_id);

-- 4. Backfill existing drivers.zone_id into driver_zones as primary
INSERT INTO driver_zones (driver_id, zone_id, is_primary)
SELECT d.id, d.zone_id, true
FROM drivers d
WHERE d.zone_id IS NOT NULL
  AND EXISTS (SELECT 1 FROM zones z WHERE z.id = d.zone_id)
ON CONFLICT (driver_id, zone_id) DO UPDATE
SET is_primary = true;

-- 5. Raise default multi-order concurrency capacity from 1 to 3
ALTER TABLE drivers
    ALTER COLUMN max_concurrent_orders SET DEFAULT 3;

UPDATE drivers
SET max_concurrent_orders = 3
WHERE deleted_at IS NULL
  AND (max_concurrent_orders IS NULL OR max_concurrent_orders <= 1);
