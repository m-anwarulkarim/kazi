ALTER TABLE drivers
    DROP COLUMN IF EXISTS address,
    DROP COLUMN IF EXISTS postcode;

ALTER TABLE driver_onboarding_applications
    DROP COLUMN IF EXISTS address,
    DROP COLUMN IF EXISTS postcode,
    DROP COLUMN IF EXISTS base_lat,
    DROP COLUMN IF EXISTS base_lng,
    DROP COLUMN IF EXISTS base_radius_m;
