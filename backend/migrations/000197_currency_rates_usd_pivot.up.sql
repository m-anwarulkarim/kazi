-- 000197_currency_rates_usd_pivot.up.sql
-- Adds rate_from_usd (USD-anchored precision) to currency_rates and sets USD as the
-- default configurable base/pivot currency in system_settings.

ALTER TABLE currency_rates
    ADD COLUMN IF NOT EXISTS rate_from_usd DOUBLE PRECISION NOT NULL DEFAULT 1.0;

-- Backfill rate_from_usd accurately from existing rate_from_bdt
UPDATE currency_rates cr
SET rate_from_usd = CASE
    WHEN cr.currency = 'USD' THEN 1.0
    WHEN COALESCE(u.rate_from_bdt, 0) > 0 THEN ROUND((cr.rate_from_bdt / u.rate_from_bdt)::numeric, 6)::double precision
    ELSE cr.rate_from_usd
END
FROM (SELECT rate_from_bdt FROM currency_rates WHERE currency = 'USD' LIMIT 1) u;

-- Seed default base currency = USD in system_settings (idempotent)
INSERT INTO system_settings (id, key, value, description, setting_group, created_at, updated_at)
SELECT gen_random_uuid(), 'localization.base_currency', 'USD', 'Default base/pivot currency for FX rate display and live sync', 'localization', now(), now()
WHERE NOT EXISTS (SELECT 1 FROM system_settings WHERE key = 'localization.base_currency');
