-- 000060_merchant_auto_print.up.sql
-- Add auto-print configuration fields to merchants table

ALTER TABLE merchants
  ADD COLUMN IF NOT EXISTS auto_print_orders BOOLEAN NOT NULL DEFAULT false,
  ADD COLUMN IF NOT EXISTS auto_print_format VARCHAR(20) NOT NULL DEFAULT 'kot',
  ADD COLUMN IF NOT EXISTS auto_print_copies INT NOT NULL DEFAULT 1;

COMMENT ON COLUMN merchants.auto_print_orders IS 'Automatically trigger receipt/KOT printing upon new order arrival';
COMMENT ON COLUMN merchants.auto_print_format IS 'Print format: kot (kitchen ticket), receipt (customer receipt), or both';
COMMENT ON COLUMN merchants.auto_print_copies IS 'Number of copies to auto-print per order (1-5)';
