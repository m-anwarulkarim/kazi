DROP INDEX IF EXISTS idx_countries_deleted_at;

ALTER TABLE countries
    DROP COLUMN IF EXISTS deleted_at;

ALTER TABLE drivers
    DROP COLUMN IF EXISTS landmark;

ALTER TABLE merchants
    DROP COLUMN IF EXISTS cod_status,
    DROP COLUMN IF EXISTS cod_enabled,
    DROP COLUMN IF EXISTS landmark,
    DROP COLUMN IF EXISTS business_models;
