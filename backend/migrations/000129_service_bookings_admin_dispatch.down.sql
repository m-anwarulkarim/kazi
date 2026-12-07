DROP INDEX IF EXISTS idx_service_bookings_provider_trgm;
DROP INDEX IF EXISTS idx_service_bookings_title_trgm;
DROP INDEX IF EXISTS idx_service_bookings_number_trgm;
DROP INDEX IF EXISTS idx_service_bookings_laundry_unassigned;
DROP INDEX IF EXISTS idx_service_bookings_created_id_desc;

ALTER TABLE service_bookings
    DROP COLUMN IF EXISTS archive_reason,
    DROP COLUMN IF EXISTS archived_by,
    DROP COLUMN IF EXISTS archived_at,
    DROP COLUMN IF EXISTS driver_id;
