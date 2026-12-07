-- ============================================================================
-- Migration 000129: Unified /admin/bookings support for service_bookings
-- Adds soft-archive columns, optional rider assignment (e.g. Laundry pickup/drop),
-- and indexes matching 000050_admin_bookings_indexes.
-- ============================================================================

ALTER TABLE service_bookings
    ADD COLUMN IF NOT EXISTS driver_id      UUID REFERENCES drivers(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS archived_at    TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS archived_by    UUID REFERENCES users(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS archive_reason TEXT;

-- Paginated newest/oldest feed scan
CREATE INDEX IF NOT EXISTS idx_service_bookings_created_id_desc
    ON service_bookings (created_at DESC, id DESC);

-- Unassigned Laundry pickup/delivery lookups (headline card + Awaiting Rider filter)
CREATE INDEX IF NOT EXISTS idx_service_bookings_laundry_unassigned
    ON service_bookings (created_at DESC)
    WHERE vertical = 'laundry'
      AND driver_id IS NULL
      AND archived_at IS NULL
      AND status NOT IN ('completed', 'cancelled');

-- Trigram search on fields admins type in /admin/bookings
CREATE EXTENSION IF NOT EXISTS pg_trgm;

CREATE INDEX IF NOT EXISTS idx_service_bookings_number_trgm
    ON service_bookings USING gin (booking_number gin_trgm_ops);

CREATE INDEX IF NOT EXISTS idx_service_bookings_title_trgm
    ON service_bookings USING gin (service_title gin_trgm_ops);

CREATE INDEX IF NOT EXISTS idx_service_bookings_provider_trgm
    ON service_bookings USING gin (provider_name gin_trgm_ops);
