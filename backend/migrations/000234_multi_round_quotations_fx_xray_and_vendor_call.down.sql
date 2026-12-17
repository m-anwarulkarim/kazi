-- 000234_multi_round_quotations_fx_xray_and_vendor_call.down.sql

DELETE FROM system_settings
WHERE key IN ('sourcing.fx_conversion_fee_pct', 'calling.call_center_permissions_url');

DROP TABLE IF EXISTS quotation_negotiation_rounds;

ALTER TABLE external_sourcing_orders
    DROP COLUMN IF EXISTS delivery_price_unconfirmed,
    DROP COLUMN IF EXISTS fx_rate_applied,
    DROP COLUMN IF EXISTS fx_fee_pct,
    DROP COLUMN IF EXISTS usd_intermediate_minor,
    DROP COLUMN IF EXISTS raw_shipping_minor,
    DROP COLUMN IF EXISTS raw_source_currency,
    DROP COLUMN IF EXISTS raw_source_price_minor,
    DROP COLUMN IF EXISTS vendor_phone,
    DROP COLUMN IF EXISTS vendor_name,
    DROP COLUMN IF EXISTS assigned_agent_name,
    DROP COLUMN IF EXISTS assigned_agent_id,
    DROP COLUMN IF EXISTS accepted_round_id,
    DROP COLUMN IF EXISTS last_offered_by,
    DROP COLUMN IF EXISTS negotiation_round;

ALTER TABLE external_sourcing_orders
    DROP CONSTRAINT IF EXISTS external_sourcing_orders_status_check;

ALTER TABLE external_sourcing_orders
    ADD CONSTRAINT external_sourcing_orders_status_check
    CHECK (status IN (
        'quote_requested',
        'quoted',
        'advance_paid',
        'purchasing',
        'inbound_transit',
        'arrived_hub',
        'out_for_delivery',
        'delivered',
        'cancelled',
        'refunded'
    ));
