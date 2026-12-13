-- 000198: Enable Guest Checkout for Verified Sourcing Orders

ALTER TABLE external_sourcing_orders
    ALTER COLUMN customer_id DROP NOT NULL;

ALTER TABLE external_sourcing_orders
    ADD COLUMN IF NOT EXISTS guest_name VARCHAR(160) NULL,
    ADD COLUMN IF NOT EXISTS guest_phone VARCHAR(40) NULL,
    ADD COLUMN IF NOT EXISTS guest_email VARCHAR(160) NULL,
    ADD COLUMN IF NOT EXISTS guest_token VARCHAR(64) NULL;

CREATE INDEX IF NOT EXISTS idx_sourcing_orders_guest_lookup
    ON external_sourcing_orders (order_code, guest_token)
    WHERE guest_token IS NOT NULL;
