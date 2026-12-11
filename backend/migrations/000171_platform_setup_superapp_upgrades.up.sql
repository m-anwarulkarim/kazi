-- 000171_platform_setup_superapp_upgrades.up.sql
-- Adds SuperApp scheduling to home_sections and operating_status / currency_decimals to countries.

ALTER TABLE home_sections
    ADD COLUMN IF NOT EXISTS starts_at TIMESTAMPTZ NULL,
    ADD COLUMN IF NOT EXISTS ends_at TIMESTAMPTZ NULL;

CREATE INDEX IF NOT EXISTS idx_home_sections_schedule
    ON home_sections (is_active, starts_at, ends_at);

ALTER TABLE countries
    ADD COLUMN IF NOT EXISTS operating_status VARCHAR(20) NOT NULL DEFAULT 'live',
    ADD COLUMN IF NOT EXISTS currency_decimals SMALLINT NOT NULL DEFAULT 2;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'countries_operating_status_check'
    ) THEN
        ALTER TABLE countries
            ADD CONSTRAINT countries_operating_status_check
            CHECK (operating_status IN ('live', 'soft_launch', 'paused'));
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'countries_currency_decimals_check'
    ) THEN
        ALTER TABLE countries
            ADD CONSTRAINT countries_currency_decimals_check
            CHECK (currency_decimals IN (0, 2));
    END IF;
END $$;
