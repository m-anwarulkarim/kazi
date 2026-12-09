-- 000146_zone_addresses_and_coords.up.sql
-- Extend zone_road_rules to store deep address metadata (roads, areas/bazaars,
-- buildings/house addresses, and postcodes) with exact lat/lng coordinates so
-- Visual Zone Studio can render zoom-gated (zoom >= 16) pins without lag.

ALTER TABLE zone_road_rules
  ADD COLUMN IF NOT EXISTS lat        DOUBLE PRECISION,
  ADD COLUMN IF NOT EXISTS lng        DOUBLE PRECISION,
  ADD COLUMN IF NOT EXISTS entry_type VARCHAR(24) NOT NULL DEFAULT 'road',
  ADD COLUMN IF NOT EXISTS postcode   VARCHAR(32) NOT NULL DEFAULT '';

CREATE INDEX IF NOT EXISTS idx_zone_road_rules_zone_type
  ON zone_road_rules(zone_id, entry_type)
  WHERE is_active = true;
