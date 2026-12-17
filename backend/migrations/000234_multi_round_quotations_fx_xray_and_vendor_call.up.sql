-- 000234_multi_round_quotations_fx_xray_and_vendor_call.up.sql
-- Multi-Round Quotation Negotiation, 2-Hop Supplier FX X-Ray (CNY -> USD + FX -> Local),
-- Scoped Call Vendor Assignment & Call Center Policy Sync

-- 1. Update external_sourcing_orders status CHECK constraint to allow multi-round negotiation states
ALTER TABLE external_sourcing_orders
    DROP CONSTRAINT IF EXISTS external_sourcing_orders_status_check;

ALTER TABLE external_sourcing_orders
    ADD CONSTRAINT external_sourcing_orders_status_check
    CHECK (status IN (
        'quote_requested',
        'quoted',
        'counter_offered',
        'approved',
        'rejected',
        'advance_paid',
        'purchasing',
        'inbound_transit',
        'arrived_hub',
        'out_for_delivery',
        'delivered',
        'cancelled',
        'refunded'
    ));

-- 2. Extend external_sourcing_orders with negotiation, vendor call & 2-hop FX X-Ray fields
ALTER TABLE external_sourcing_orders
    ADD COLUMN IF NOT EXISTS negotiation_round INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS last_offered_by VARCHAR(20),
    ADD COLUMN IF NOT EXISTS accepted_round_id UUID,
    ADD COLUMN IF NOT EXISTS assigned_agent_id UUID,
    ADD COLUMN IF NOT EXISTS assigned_agent_name VARCHAR(140),
    ADD COLUMN IF NOT EXISTS vendor_name VARCHAR(180),
    ADD COLUMN IF NOT EXISTS vendor_phone VARCHAR(60),
    ADD COLUMN IF NOT EXISTS raw_source_price_minor BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS raw_source_currency VARCHAR(10) NOT NULL DEFAULT 'USD',
    ADD COLUMN IF NOT EXISTS raw_shipping_minor BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS usd_intermediate_minor BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS fx_fee_pct NUMERIC(6,3) NOT NULL DEFAULT 2.500,
    ADD COLUMN IF NOT EXISTS fx_rate_applied NUMERIC(16,6) NOT NULL DEFAULT 1.000000,
    ADD COLUMN IF NOT EXISTS delivery_price_unconfirmed BOOLEAN NOT NULL DEFAULT false;

-- 3. Create quotation_negotiation_rounds history table for unlimited counter-offer rounds
CREATE TABLE IF NOT EXISTS quotation_negotiation_rounds (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    sourcing_order_id UUID NOT NULL REFERENCES external_sourcing_orders(id) ON DELETE CASCADE,
    round_number INTEGER NOT NULL,
    actor_role VARCHAR(20) NOT NULL CHECK (actor_role IN ('admin', 'customer', 'merchant')),
    actor_id UUID,
    actor_name VARCHAR(140),
    action_type VARCHAR(24) NOT NULL CHECK (action_type IN ('initial_request', 'quote', 'counter_offer', 'approved', 'rejected')),
    unit_price_minor BIGINT NOT NULL DEFAULT 0,
    shipping_minor BIGINT NOT NULL DEFAULT 0,
    total_price_minor BIGINT NOT NULL DEFAULT 0,
    quantity INTEGER NOT NULL DEFAULT 1,
    currency VARCHAR(10) NOT NULL DEFAULT 'BDT',
    eta_label VARCHAR(120),
    note TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_quotation_rounds_order
    ON quotation_negotiation_rounds (sourcing_order_id, round_number ASC);

-- 4. Seed Admin-configurable FX conversion fee & Call Center permissions endpoint
INSERT INTO system_settings (id, key, value, setting_group, description, created_at, updated_at)
VALUES
    (gen_random_uuid(), 'sourcing.fx_conversion_fee_pct', '2.5', 'sourcing', 'Default intermediate USD FX conversion fee percentage for Supplier X-Ray pricing', NOW(), NOW()),
    (gen_random_uuid(), 'calling.call_center_permissions_url', '"https://call.kaziai.tech/api/v1/calls/permissions"', 'calling', 'Authoritative Call Center permissions endpoint for Customer-to-Rider and Rider-to-Customer calling', NOW(), NOW())
ON CONFLICT (key) DO NOTHING;
