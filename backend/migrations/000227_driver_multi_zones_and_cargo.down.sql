-- ============================================================================
-- Rollback Migration 000227: Rider Multi-Zone Assignment & Multi-Order Capacity
-- ============================================================================

ALTER TABLE drivers
    ALTER COLUMN max_concurrent_orders SET DEFAULT 1;

DROP INDEX IF EXISTS uq_driver_zones_driver_zone;

ALTER TABLE driver_zones
    DROP COLUMN IF EXISTS is_primary;
