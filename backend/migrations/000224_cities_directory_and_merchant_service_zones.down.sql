-- Rollback 000224
DROP TABLE IF EXISTS merchant_service_zones;

ALTER TABLE cities
    DROP COLUMN IF EXISTS center_lng,
    DROP COLUMN IF EXISTS center_lat;
