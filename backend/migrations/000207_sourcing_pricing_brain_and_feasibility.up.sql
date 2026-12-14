-- 000207_sourcing_pricing_brain_and_feasibility.up.sql
-- Adds Global & Per-Store Auto-Approve Amount Limit, Pricing Brain (Gap-Sharing % or Fixed + Min Margin),
-- Tiered Advance Payment Slots, Delivery Feasibility & Origin Metadata, and Admin Quote Override fields.

BEGIN;

-- 1. Extend sourcing_settings (global / country / zone / merchant scopes)
ALTER TABLE sourcing_settings
    ADD COLUMN IF NOT EXISTS auto_approve_limit_minor BIGINT,
    ADD COLUMN IF NOT EXISTS gap_sharing_enabled BOOLEAN NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS gap_share_mode VARCHAR(16) NOT NULL DEFAULT 'percentage'
        CHECK (gap_share_mode IN ('percentage', 'fixed')),
    ADD COLUMN IF NOT EXISTS gap_buyer_share_pct DOUBLE PRECISION NOT NULL DEFAULT 50.0
        CHECK (gap_buyer_share_pct >= 0 AND gap_buyer_share_pct <= 100),
    ADD COLUMN IF NOT EXISTS gap_buyer_fixed_minor BIGINT NOT NULL DEFAULT 0
        CHECK (gap_buyer_fixed_minor >= 0),
    ADD COLUMN IF NOT EXISTS gap_min_margin_pct DOUBLE PRECISION NOT NULL DEFAULT 5.0
        CHECK (gap_min_margin_pct >= 0 AND gap_min_margin_pct <= 100),
    ADD COLUMN IF NOT EXISTS advance_tiers_enabled BOOLEAN NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS advance_tiers JSONB NOT NULL DEFAULT '[]'::jsonb,
    ADD COLUMN IF NOT EXISTS deliverable_origin_countries JSONB NOT NULL DEFAULT '[]'::jsonb,
    ADD COLUMN IF NOT EXISTS blocked_origin_countries JSONB NOT NULL DEFAULT '[]'::jsonb,
    ADD COLUMN IF NOT EXISTS default_delivery_method VARCHAR(24) NOT NULL DEFAULT 'own_fleet'
        CHECK (default_delivery_method IN ('seller_direct', 'own_fleet', 'courier_api')),
    ADD COLUMN IF NOT EXISTS default_eta_days_min INT NOT NULL DEFAULT 2,
    ADD COLUMN IF NOT EXISTS default_eta_days_max INT NOT NULL DEFAULT 5;

-- 2. Extend external_sourcing_orders with Origin, Delivery Method, ETA & Admin Quote Override breakdown
ALTER TABLE external_sourcing_orders
    ADD COLUMN IF NOT EXISTS origin_country VARCHAR(8),
    ADD COLUMN IF NOT EXISTS delivery_method VARCHAR(24) NOT NULL DEFAULT 'own_fleet'
        CHECK (delivery_method IN ('seller_direct', 'own_fleet', 'courier_api')),
    ADD COLUMN IF NOT EXISTS eta_label VARCHAR(80),
    ADD COLUMN IF NOT EXISTS commission_minor BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS delivery_charge_minor BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS advance_pct DOUBLE PRECISION NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS requires_admin_quote BOOLEAN NOT NULL DEFAULT false;

-- 3. Extend products with delivery metadata for Merchant Imports quote overrides
ALTER TABLE products
    ADD COLUMN IF NOT EXISTS sourcing_origin_country VARCHAR(8),
    ADD COLUMN IF NOT EXISTS sourcing_delivery_method VARCHAR(24),
    ADD COLUMN IF NOT EXISTS sourcing_eta_label VARCHAR(80),
    ADD COLUMN IF NOT EXISTS sourcing_delivery_charge_minor BIGINT NOT NULL DEFAULT 0;

COMMIT;
