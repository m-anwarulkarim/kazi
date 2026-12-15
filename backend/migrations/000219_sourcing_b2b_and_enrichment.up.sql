-- 000219_sourcing_b2b_and_enrichment.up.sql
-- Adds merchant B2B stock purchase / bulk quote columns, gallery/description enrichment fields,
-- and 'quote_requested' status support on external_sourcing_orders.

BEGIN;

ALTER TABLE external_sourcing_orders
    ADD COLUMN IF NOT EXISTS order_kind VARCHAR(32) NOT NULL DEFAULT 'customer_concierge',
    ADD COLUMN IF NOT EXISTS target_unit_price_minor BIGINT,
    ADD COLUMN IF NOT EXISTS merchant_id UUID REFERENCES merchants(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS notes TEXT,
    ADD COLUMN IF NOT EXISTS image_urls JSONB NOT NULL DEFAULT '[]'::jsonb,
    ADD COLUMN IF NOT EXISTS description TEXT;

ALTER TABLE external_sourcing_orders
    DROP CONSTRAINT IF EXISTS external_sourcing_orders_status_check;

ALTER TABLE external_sourcing_orders
    ADD CONSTRAINT external_sourcing_orders_status_check CHECK (status IN (
        'quote_requested', 'quoted', 'advance_paid', 'purchasing', 'inbound_transit',
        'arrived_hub', 'out_for_delivery', 'delivered', 'cancelled', 'refunded'
    ));

CREATE INDEX IF NOT EXISTS idx_ext_sourcing_orders_kind_status
    ON external_sourcing_orders (order_kind, status, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_ext_sourcing_orders_merchant
    ON external_sourcing_orders (merchant_id)
    WHERE merchant_id IS NOT NULL;

COMMIT;
