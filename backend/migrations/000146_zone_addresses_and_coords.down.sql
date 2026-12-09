-- 000146_zone_addresses_and_coords.down.sql
DROP INDEX IF EXISTS idx_zone_road_rules_zone_type;

ALTER TABLE zone_road_rules
  DROP COLUMN IF EXISTS postcode,
  DROP COLUMN IF EXISTS entry_type,
  DROP COLUMN IF EXISTS lng,
  DROP COLUMN IF EXISTS lat;
