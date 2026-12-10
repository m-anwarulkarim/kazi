-- Rollback 000160_full_editable_profiles_and_addresses

ALTER TABLE drivers
    DROP COLUMN IF EXISTS vehicle_color,
    DROP COLUMN IF EXISTS vehicle_model,
    DROP COLUMN IF EXISTS vehicle_brand,
    DROP COLUMN IF EXISTS city_name;

ALTER TABLE merchants
    DROP COLUMN IF EXISTS owner_name,
    DROP COLUMN IF EXISTS city_name,
    DROP COLUMN IF EXISTS postcode;
