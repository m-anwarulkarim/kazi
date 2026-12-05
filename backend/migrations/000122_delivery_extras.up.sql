-- Merchant deliveries: vehicle preference, scheduled pickup, saved delivery addresses.
ALTER TABLE parcel_orders
    ADD COLUMN IF NOT EXISTS vehicle_type VARCHAR(20) NOT NULL DEFAULT 'bike',
    ADD COLUMN IF NOT EXISTS scheduled_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS dispatch_released_at TIMESTAMPTZ;

-- Scheduled parcels still waiting to be released to the rider pool.
CREATE INDEX IF NOT EXISTS idx_parcel_orders_scheduled_pending
    ON parcel_orders (scheduled_at)
    WHERE scheduled_at IS NOT NULL AND dispatch_released_at IS NULL;

CREATE TABLE IF NOT EXISTS merchant_delivery_addresses (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id    UUID NOT NULL,
    label          VARCHAR(60) NOT NULL DEFAULT '',
    receiver_name  VARCHAR(120) NOT NULL,
    receiver_phone VARCHAR(20) NOT NULL,
    address        TEXT NOT NULL,
    lat            DOUBLE PRECISION NOT NULL,
    lng            DOUBLE PRECISION NOT NULL,
    created_by     UUID,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (merchant_id, receiver_phone, address)
);
CREATE INDEX IF NOT EXISTS idx_mda_merchant ON merchant_delivery_addresses (merchant_id, created_at DESC);
