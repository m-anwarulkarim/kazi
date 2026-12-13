-- Migration 000192: Concierge Sourcing Order Fulfillment Columns (Stage 4)

ALTER TABLE external_sourcing_orders
    ADD COLUMN IF NOT EXISTS order_code VARCHAR(32) NULL,
    ADD COLUMN IF NOT EXISTS quantity INTEGER NOT NULL DEFAULT 1 CHECK (quantity >= 1),
    ADD COLUMN IF NOT EXISTS delivery_address TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS delivery_notes TEXT NULL,
    ADD COLUMN IF NOT EXISTS customer_phone VARCHAR(32) NULL,
    ADD COLUMN IF NOT EXISTS payment_method VARCHAR(32) NOT NULL DEFAULT 'wallet'
        CHECK (payment_method IN ('wallet', 'cod_advance_pending', 'manual_bank')),
    ADD COLUMN IF NOT EXISTS driver_id UUID NULL REFERENCES drivers(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS driver_assigned_at TIMESTAMPTZ NULL,
    ADD COLUMN IF NOT EXISTS delivered_at TIMESTAMPTZ NULL;

CREATE UNIQUE INDEX IF NOT EXISTS uq_external_sourcing_orders_code
    ON external_sourcing_orders (order_code)
    WHERE order_code IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_external_sourcing_orders_driver
    ON external_sourcing_orders (driver_id)
    WHERE driver_id IS NOT NULL;
