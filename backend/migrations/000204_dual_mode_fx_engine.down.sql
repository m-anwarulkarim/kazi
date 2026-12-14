-- 000204_dual_mode_fx_engine.down.sql

BEGIN;

DELETE FROM system_settings WHERE key = 'localization.fx_conversion_mode';
DROP TABLE IF EXISTS currency_pair_rates;

ALTER TABLE currency_rates
    DROP COLUMN IF EXISTS auto_sync,
    DROP COLUMN IF EXISTS fixed_markup,
    DROP COLUMN IF EXISTS markup_mode;

COMMIT;
