DROP TABLE IF EXISTS merchant_delivery_addresses;
DROP INDEX IF EXISTS idx_parcel_orders_scheduled_pending;
ALTER TABLE parcel_orders
    DROP COLUMN IF EXISTS dispatch_released_at,
    DROP COLUMN IF EXISTS scheduled_at,
    DROP COLUMN IF EXISTS vehicle_type;
