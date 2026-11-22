ALTER TABLE drivers
  DROP CONSTRAINT IF EXISTS drivers_location_mode_check;

ALTER TABLE drivers
  DROP COLUMN IF EXISTS location_mode;
