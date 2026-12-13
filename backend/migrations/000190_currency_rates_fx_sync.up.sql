-- 000190: Track manual Admin overrides and FX sync source on currency_rates

ALTER TABLE currency_rates
    ADD COLUMN IF NOT EXISTS is_manual_override BOOLEAN NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS source VARCHAR(40) NOT NULL DEFAULT 'seed';

-- Reset legacy 000085 commission_pct placeholders (15-18%) to 0.00 so Admin can configure an explicit FX buffer % (e.g. 1.5%)
UPDATE currency_rates
SET commission_pct = 0
WHERE source = 'seed'
  AND commission_pct IN (15.00, 16.00, 17.50, 18.00);
