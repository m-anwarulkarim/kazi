-- 000197_currency_rates_usd_pivot.down.sql
DELETE FROM system_settings WHERE key = 'localization.base_currency';
ALTER TABLE currency_rates DROP COLUMN IF EXISTS rate_from_usd;
