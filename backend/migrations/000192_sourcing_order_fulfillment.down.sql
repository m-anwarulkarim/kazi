DROP INDEX IF EXISTS idx_external_sourcing_orders_driver;
DROP INDEX IF EXISTS uq_external_sourcing_orders_code;

ALTER TABLE external_sourcing_orders
    DROP COLUMN IF EXISTS delivered_at,
    DROP COLUMN IF EXISTS driver_assigned_at,
    DROP COLUMN IF EXISTS driver_id,
    DROP COLUMN IF EXISTS payment_method,
    DROP COLUMN IF EXISTS customer_phone,
    DROP COLUMN IF EXISTS delivery_notes,
    DROP COLUMN IF EXISTS delivery_address,
    DROP COLUMN IF EXISTS quantity,
    DROP COLUMN IF EXISTS order_code;
