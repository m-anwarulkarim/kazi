-- 000060_merchant_auto_print.down.sql

ALTER TABLE merchants
  DROP COLUMN IF EXISTS auto_print_orders,
  DROP COLUMN IF EXISTS auto_print_format,
  DROP COLUMN IF EXISTS auto_print_copies;
