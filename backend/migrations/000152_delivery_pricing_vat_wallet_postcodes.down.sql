-- 000152_delivery_pricing_vat_wallet_postcodes.down.sql
BEGIN;

DROP TABLE IF EXISTS uk_postcodes;

ALTER TABLE order_items DROP COLUMN IF EXISTS tax_amount;
ALTER TABLE order_items DROP COLUMN IF EXISTS vat_rate;

ALTER TABLE products DROP CONSTRAINT IF EXISTS products_vat_rate_override_check;
ALTER TABLE merchants DROP CONSTRAINT IF EXISTS merchants_vat_rate_override_check;

ALTER TABLE products DROP COLUMN IF EXISTS vat_rate_override;
ALTER TABLE merchants DROP COLUMN IF EXISTS vat_rate_override;

ALTER TABLE orders DROP COLUMN IF EXISTS dispatched_at;
ALTER TABLE orders DROP COLUMN IF EXISTS internal_prep_time_mins;

ALTER TABLE merchants
  DROP COLUMN IF EXISTS max_delivery_radius,
  DROP COLUMN IF EXISTS extra_per_mile_charge,
  DROP COLUMN IF EXISTS free_delivery_min_order,
  DROP COLUMN IF EXISTS free_delivery_radius,
  DROP COLUMN IF EXISTS customer_delivery_time_mins,
  DROP COLUMN IF EXISTS avg_prep_time_mins;

COMMIT;
