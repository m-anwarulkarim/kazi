-- 000219_sourcing_b2b_and_enrichment.down.sql

BEGIN;

DROP INDEX IF EXISTS idx_ext_sourcing_orders_merchant;
DROP INDEX IF EXISTS idx_ext_sourcing_orders_kind_status;

UPDATE external_sourcing_orders
SET status = 'quoted'
WHERE status = 'quote_requested';

ALTER TABLE external_sourcing_orders
    DROP CONSTRAINT IF EXISTS external_sourcing_orders_status_check;

ALTER TABLE external_sourcing_orders
    ADD CONSTRAINT external_sourcing_orders_status_check CHECK (status IN (
        'quoted', 'advance_paid', 'purchasing', 'inbound_transit',
        'arrived_hub', 'out_for_delivery', 'delivered', 'cancelled', 'refunded'
    ));

ALTER TABLE external_sourcing_orders
    DROP COLUMN IF EXISTS description,
    DROP COLUMN IF EXISTS image_urls,
    DROP COLUMN IF EXISTS notes,
    DROP COLUMN IF EXISTS target_unit_price_minor,
    DROP COLUMN IF EXISTS order_kind;

COMMIT;
