-- 000138_country_zone_foundation.down.sql
BEGIN;

DROP INDEX IF EXISTS idx_zones_country_city;
DROP INDEX IF EXISTS idx_zones_country_active;
ALTER TABLE zones
  DROP COLUMN IF EXISTS radius_km,
  DROP COLUMN IF EXISTS center_lng,
  DROP COLUMN IF EXISTS center_lat,
  DROP COLUMN IF EXISTS country_id;

DROP TRIGGER IF EXISTS trg_sync_countries_currency ON countries;
DROP FUNCTION IF EXISTS sync_countries_currency();

DROP INDEX IF EXISTS idx_countries_active_code;
ALTER TABLE countries
  DROP CONSTRAINT IF EXISTS countries_distance_unit_check;
ALTER TABLE countries
  DROP COLUMN IF EXISTS updated_at,
  DROP COLUMN IF EXISTS default_lng,
  DROP COLUMN IF EXISTS default_lat,
  DROP COLUMN IF EXISTS tax_rules,
  DROP COLUMN IF EXISTS distance_unit,
  DROP COLUMN IF EXISTS phone_code,
  DROP COLUMN IF EXISTS currency_symbol,
  DROP COLUMN IF EXISTS currency_code;

COMMIT;
