-- 000152_delivery_pricing_vat_wallet_postcodes.up.sql
-- Part 3: (1) per-merchant delivery timing/radius/per-mile pricing, (2) store & product
-- level VAT overrides with immutable per-line tax snapshots, (3) UK offline postcode
-- lookup table. (Task 3's closed-loop wallet guardrail is pure backend logic — no schema.)
-- Idempotent: safe to re-run against an already-migrated database.
BEGIN;

-- 1. Delivery timing, radius & per-mile/km pricing (merchants + orders).
ALTER TABLE merchants
  ADD COLUMN IF NOT EXISTS avg_prep_time_mins INT,
  ADD COLUMN IF NOT EXISTS customer_delivery_time_mins INT,
  ADD COLUMN IF NOT EXISTS free_delivery_radius NUMERIC(6,2) NOT NULL DEFAULT 0,
  ADD COLUMN IF NOT EXISTS free_delivery_min_order BIGINT NOT NULL DEFAULT 0,
  ADD COLUMN IF NOT EXISTS extra_per_mile_charge BIGINT NOT NULL DEFAULT 0,
  ADD COLUMN IF NOT EXISTS max_delivery_radius NUMERIC(6,2);

UPDATE merchants SET avg_prep_time_mins = prep_time_avg WHERE avg_prep_time_mins IS NULL AND prep_time_avg IS NOT NULL;

ALTER TABLE orders
  ADD COLUMN IF NOT EXISTS internal_prep_time_mins INT,
  ADD COLUMN IF NOT EXISTS dispatched_at TIMESTAMPTZ;

-- 2. Store & product-level editable VAT% + immutable per-line tax snapshot.
ALTER TABLE merchants
  ADD COLUMN IF NOT EXISTS vat_rate_override NUMERIC(5,2);
ALTER TABLE products
  ADD COLUMN IF NOT EXISTS vat_rate_override NUMERIC(5,2);

DO $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'merchants_vat_rate_override_check') THEN
    ALTER TABLE merchants ADD CONSTRAINT merchants_vat_rate_override_check
      CHECK (vat_rate_override IS NULL OR (vat_rate_override >= 0 AND vat_rate_override <= 100));
  END IF;
  IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'products_vat_rate_override_check') THEN
    ALTER TABLE products ADD CONSTRAINT products_vat_rate_override_check
      CHECK (vat_rate_override IS NULL OR (vat_rate_override >= 0 AND vat_rate_override <= 100));
  END IF;
END $$;

ALTER TABLE order_items
  ADD COLUMN IF NOT EXISTS vat_rate NUMERIC(5,2) NOT NULL DEFAULT 0,
  ADD COLUMN IF NOT EXISTS tax_amount BIGINT NOT NULL DEFAULT 0;

-- Compliance: order_items.vat_rate/tax_amount are a permanent snapshot once written —
-- no column here is ever intended to be cleared/nulled by application code post-completion.

-- 3. UK offline postcode lookup (Code-Point Open / Postcodes.io import target).
CREATE TABLE IF NOT EXISTS uk_postcodes (
  postcode      VARCHAR(10) PRIMARY KEY,
  postcode_norm VARCHAR(8) NOT NULL UNIQUE,
  lat           DOUBLE PRECISION NOT NULL,
  lng           DOUBLE PRECISION NOT NULL,
  district      VARCHAR(120),
  town          VARCHAR(120),
  county        VARCHAR(120)
);
CREATE INDEX IF NOT EXISTS idx_uk_postcodes_norm_prefix ON uk_postcodes (postcode_norm varchar_pattern_ops);

COMMIT;
