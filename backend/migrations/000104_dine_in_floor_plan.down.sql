DROP INDEX IF EXISTS idx_table_res_tables;
UPDATE table_reservations SET status = 'cancelled' WHERE status = 'no_show';
ALTER TABLE table_reservations DROP CONSTRAINT IF EXISTS table_reservations_status_check;
ALTER TABLE table_reservations ADD CONSTRAINT table_reservations_status_check
    CHECK (status IN ('pending', 'confirmed', 'seated', 'completed', 'cancelled'));
ALTER TABLE table_reservations DROP COLUMN IF EXISTS seated_at;
ALTER TABLE table_reservations DROP COLUMN IF EXISTS seating_preference;
ALTER TABLE table_reservations DROP COLUMN IF EXISTS duration_min;
ALTER TABLE table_reservations DROP COLUMN IF EXISTS area_id;
ALTER TABLE table_reservations DROP COLUMN IF EXISTS table_ids;

DROP TABLE IF EXISTS merchant_booking_settings;
DROP TABLE IF EXISTS table_combinations;
DROP TABLE IF EXISTS floor_objects;
DROP TABLE IF EXISTS dining_tables;
DROP TABLE IF EXISTS floor_areas;
