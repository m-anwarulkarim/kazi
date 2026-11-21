ALTER TABLE drivers
  DROP COLUMN IF EXISTS base_lat,
  DROP COLUMN IF EXISTS base_lng,
  DROP COLUMN IF EXISTS base_radius_m,
  DROP COLUMN IF EXISTS base_zone_name,
  DROP COLUMN IF EXISTS base_zone_set_at;
