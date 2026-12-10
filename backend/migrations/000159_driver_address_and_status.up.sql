-- Add address, postcode, and working-location fields to drivers & driver_onboarding_applications
-- and allow 'inactive' and 'suspended' statuses on drivers.

ALTER TABLE drivers
    ADD COLUMN IF NOT EXISTS address TEXT,
    ADD COLUMN IF NOT EXISTS postcode VARCHAR(32);

ALTER TABLE driver_onboarding_applications
    ADD COLUMN IF NOT EXISTS address TEXT,
    ADD COLUMN IF NOT EXISTS postcode VARCHAR(32),
    ADD COLUMN IF NOT EXISTS base_lat DOUBLE PRECISION,
    ADD COLUMN IF NOT EXISTS base_lng DOUBLE PRECISION,
    ADD COLUMN IF NOT EXISTS base_radius_m INTEGER;

DO $$
DECLARE
    con_name TEXT;
BEGIN
    SELECT c.conname INTO con_name
    FROM pg_constraint c
    JOIN pg_class t ON t.oid = c.conrelid
    WHERE t.relname = 'drivers'
      AND c.contype = 'c'
      AND pg_get_constraintdef(c.oid) ILIKE '%status%';

    IF con_name IS NOT NULL THEN
        EXECUTE format('ALTER TABLE drivers DROP CONSTRAINT %I', con_name);
    END IF;

    ALTER TABLE drivers
        ADD CONSTRAINT drivers_status_check
        CHECK (status IN ('online', 'offline', 'busy', 'inactive', 'suspended'));
END $$;
