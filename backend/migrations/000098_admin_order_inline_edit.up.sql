-- Per-order overrides so an admin can correct one order's contact details
-- without touching the shared customer account (name/phone normally come
-- from the users table and are shared across every order for that user).
ALTER TABLE orders ADD COLUMN IF NOT EXISTS customer_name_override VARCHAR(200);
ALTER TABLE orders ADD COLUMN IF NOT EXISTS customer_phone_override VARCHAR(20);

-- Marks that total_amount was hand-adjusted by an admin, so reports/reconciliation
-- can distinguish a manual override from the normal subtotal+fees-discount+tip sum.
ALTER TABLE orders ADD COLUMN IF NOT EXISTS total_amount_adjusted_at TIMESTAMPTZ;
ALTER TABLE orders ADD COLUMN IF NOT EXISTS total_amount_adjusted_by UUID REFERENCES users(id);
