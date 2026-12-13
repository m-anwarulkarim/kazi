-- 000198 down: Revert guest checkout columns on external_sourcing_orders

DROP INDEX IF EXISTS idx_sourcing_orders_guest_lookup;

ALTER TABLE external_sourcing_orders
    DROP COLUMN IF EXISTS guest_token,
    DROP COLUMN IF EXISTS guest_email,
    DROP COLUMN IF EXISTS guest_phone,
    DROP COLUMN IF EXISTS guest_name;
