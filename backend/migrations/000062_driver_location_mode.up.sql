ALTER TABLE drivers
  ADD COLUMN IF NOT EXISTS location_mode VARCHAR(20) NOT NULL DEFAULT 'live_gps';

ALTER TABLE drivers
  DROP CONSTRAINT IF EXISTS drivers_location_mode_check;

ALTER TABLE drivers
  ADD CONSTRAINT drivers_location_mode_check
  CHECK (location_mode IN ('live_gps', 'working_zone'));
