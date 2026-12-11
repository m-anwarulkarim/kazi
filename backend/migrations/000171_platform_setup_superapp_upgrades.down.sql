-- 000171_platform_setup_superapp_upgrades.down.sql

ALTER TABLE countries
    DROP CONSTRAINT IF EXISTS countries_operating_status_check,
    DROP CONSTRAINT IF EXISTS countries_currency_decimals_check,
    DROP COLUMN IF EXISTS operating_status,
    DROP COLUMN IF EXISTS currency_decimals;

DROP INDEX IF EXISTS idx_home_sections_schedule;

ALTER TABLE home_sections
    DROP COLUMN IF EXISTS starts_at,
    DROP COLUMN IF EXISTS ends_at;
