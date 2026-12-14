-- 000204_dual_mode_fx_engine.up.sql
-- Adds Dual-Mode FX support (base_pivot vs direct_pair), per-currency markup_mode
-- (percentage | fixed | both), fixed_markup, auto_sync, and currency_pair_rates table.

BEGIN;

ALTER TABLE currency_rates
    ADD COLUMN IF NOT EXISTS markup_mode VARCHAR(16) NOT NULL DEFAULT 'percentage'
        CHECK (markup_mode IN ('percentage', 'fixed', 'both')),
    ADD COLUMN IF NOT EXISTS fixed_markup DOUBLE PRECISION NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS auto_sync BOOLEAN NOT NULL DEFAULT true;

CREATE TABLE IF NOT EXISTS currency_pair_rates (
    source_currency VARCHAR(8) NOT NULL,
    target_currency VARCHAR(8) NOT NULL,
    rate DOUBLE PRECISION NOT NULL CHECK (rate > 0),
    is_manual_override BOOLEAN NOT NULL DEFAULT false,
    source VARCHAR(40) NOT NULL DEFAULT 'live_sync',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (source_currency, target_currency)
);

CREATE INDEX IF NOT EXISTS idx_currency_pair_rates_target
    ON currency_pair_rates (target_currency);

INSERT INTO system_settings (id, key, value, description, setting_group, created_at, updated_at)
SELECT
    gen_random_uuid(),
    'localization.fx_conversion_mode',
    'base_pivot',
    'FX conversion mode: base_pivot (via base_currency) or direct_pair (source->target direct rate)',
    'localization',
    now(),
    now()
WHERE NOT EXISTS (
    SELECT 1 FROM system_settings WHERE key = 'localization.fx_conversion_mode'
);

-- Seed initial direct pair rates from existing active currency_rates (non-destructive)
INSERT INTO currency_pair_rates (source_currency, target_currency, rate, is_manual_override, source, updated_at)
SELECT
    UPPER(src.currency),
    UPPER(dst.currency),
    ROUND((dst.rate_from_bdt / src.rate_from_bdt)::numeric, 6)::double precision,
    false,
    'seed_pivot',
    now()
FROM currency_rates src
CROSS JOIN currency_rates dst
WHERE src.is_active = true
  AND dst.is_active = true
  AND src.currency <> dst.currency
  AND src.rate_from_bdt > 0
  AND dst.rate_from_bdt > 0
ON CONFLICT (source_currency, target_currency) DO NOTHING;

COMMIT;
