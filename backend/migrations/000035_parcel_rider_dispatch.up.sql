-- Phase 2: Parcel & On-Demand Delivery Rider Dispatch Columns
ALTER TABLE parcel_orders
    ADD COLUMN IF NOT EXISTS driver_id      UUID REFERENCES drivers(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS merchant_id    UUID,
    ADD COLUMN IF NOT EXISTS booked_by_role VARCHAR(20) NOT NULL DEFAULT 'customer',
    ADD COLUMN IF NOT EXISTS cod_amount     BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS pickup_pin     VARCHAR(6),
    ADD COLUMN IF NOT EXISTS delivery_otp   VARCHAR(6),
    ADD COLUMN IF NOT EXISTS accepted_at    TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS picked_up_at   TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS delivered_at   TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS cancelled_at   TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS cancel_reason  TEXT;

CREATE INDEX IF NOT EXISTS idx_parcel_orders_status_driver ON parcel_orders(status, driver_id);
CREATE INDEX IF NOT EXISTS idx_parcel_orders_driver ON parcel_orders(driver_id) WHERE driver_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_parcel_orders_merchant ON parcel_orders(merchant_id) WHERE merchant_id IS NOT NULL;
