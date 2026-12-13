ALTER TABLE currency_rates
    DROP COLUMN IF EXISTS source,
    DROP COLUMN IF EXISTS is_manual_override;
