-- Rollback for 000068_rider_zones_and_surge.up.sql
DELETE FROM system_settings WHERE key = 'dispatch.zone_surge_automation_enabled';

DROP TABLE IF EXISTS driver_zone_violations;
DROP TABLE IF EXISTS zone_surge_state;
DROP TABLE IF EXISTS driver_zone_overrides;
DROP TABLE IF EXISTS driver_zones;
