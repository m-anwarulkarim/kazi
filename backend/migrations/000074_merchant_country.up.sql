-- ============================================================================
-- Migration 000074: Merchant Country Link + UK Country Seed
-- Wires the long-dormant `countries` table (code/currency/locale/timezone)
-- into `merchants` so currency can be resolved per-merchant instead of
-- hardcoded BDT everywhere, and seeds a UK row for multi-country support.
-- ============================================================================

ALTER TABLE merchants ADD COLUMN IF NOT EXISTS country_id UUID REFERENCES countries(id);

-- Backfill existing merchants to the seeded BD country (if present).
UPDATE merchants SET country_id = (SELECT id FROM countries WHERE code = 'BD' LIMIT 1)
WHERE country_id IS NULL;

CREATE INDEX IF NOT EXISTS idx_merchants_country_id ON merchants(country_id);

-- Seed UK country row (additive; does not touch the existing BD row).
INSERT INTO countries (code, name, currency, default_locale, timezone, is_active)
SELECT 'GB', 'United Kingdom', 'GBP', 'en', 'Europe/London', true
WHERE NOT EXISTS (SELECT 1 FROM countries WHERE code = 'GB');
