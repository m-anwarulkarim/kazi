-- 000133_zone_roads.up.sql
-- Stores road names grabbed from OpenStreetMap Overpass (or manually entered) inside each delivery zone
-- Especially useful for Bangladesh zones where postcodes are coarse and road-level dispatch is critical.

BEGIN;

CREATE TABLE IF NOT EXISTS zone_road_rules (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  zone_id UUID NOT NULL REFERENCES zones(id) ON DELETE CASCADE,
  road_name VARCHAR(200) NOT NULL,
  road_name_bn VARCHAR(200),
  highway_type VARCHAR(50),
  source VARCHAR(30) NOT NULL DEFAULT 'overpass',
  is_active BOOLEAN NOT NULL DEFAULT TRUE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (zone_id, road_name)
);

CREATE INDEX IF NOT EXISTS idx_zone_road_rules_zone ON zone_road_rules (zone_id, is_active);

COMMIT;
