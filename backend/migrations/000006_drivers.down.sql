-- ============================================================================
-- Rollback 000006: Drop Drivers tables
-- ============================================================================

DROP TABLE IF EXISTS driver_shifts;
DROP TABLE IF EXISTS driver_payouts;
DROP TABLE IF EXISTS driver_earnings;
ALTER TABLE orders DROP CONSTRAINT IF EXISTS fk_orders_driver;
DROP TABLE IF EXISTS drivers;
