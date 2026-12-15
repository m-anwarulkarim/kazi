-- ============================================================================
-- Rollback Migration 000228: Rider Planned Waypoints ("Go-To" Map Pins)
-- ============================================================================

DROP INDEX IF EXISTS idx_driver_route_waypoints_driver_status;
DROP TABLE IF EXISTS driver_route_waypoints;
