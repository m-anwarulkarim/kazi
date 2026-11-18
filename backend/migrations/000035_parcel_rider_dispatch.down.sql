DROP INDEX IF EXISTS idx_parcel_orders_merchant;
DROP INDEX IF EXISTS idx_parcel_orders_driver;
DROP INDEX IF EXISTS idx_parcel_orders_status_driver;

ALTER TABLE parcel_orders
    DROP COLUMN IF EXISTS cancel_reason,
    DROP COLUMN IF EXISTS cancelled_at,
    DROP COLUMN IF EXISTS delivered_at,
    DROP COLUMN IF EXISTS picked_up_at,
    DROP COLUMN IF EXISTS accepted_at,
    DROP COLUMN IF EXISTS delivery_otp,
    DROP COLUMN IF EXISTS pickup_pin,
    DROP COLUMN IF EXISTS cod_amount,
    DROP COLUMN IF EXISTS booked_by_role,
    DROP COLUMN IF EXISTS merchant_id,
    DROP COLUMN IF EXISTS driver_id;
