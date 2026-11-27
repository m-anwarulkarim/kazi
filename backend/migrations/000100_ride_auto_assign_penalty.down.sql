ALTER TABLE ride_trips
  DROP COLUMN IF EXISTS offered_driver_id,
  DROP COLUMN IF EXISTS offer_expires_at,
  DROP COLUMN IF EXISTS offer_attempt;

DROP TABLE IF EXISTS ride_offer_logs;
DROP TABLE IF EXISTS driver_penalties;

DELETE FROM system_settings WHERE key LIKE 'ride-penalty.%';
