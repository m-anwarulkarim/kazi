-- Migration 000188: KAZI 3-Tier Zero-Miss Sourcing & Concierge Engine (Stage 1)
-- Creates sourcing_settings, partner_api_sources, external_product_cache, and external_sourcing_orders.

CREATE TABLE IF NOT EXISTS sourcing_settings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    scope_type VARCHAR(24) NOT NULL DEFAULT 'global'
        CHECK (scope_type IN ('global', 'country', 'zone', 'merchant')),
    scope_id UUID NULL,

    -- 1. Feature Toggles
    customer_sourcing_enabled BOOLEAN NOT NULL DEFAULT false,
    merchant_import_enabled BOOLEAN NOT NULL DEFAULT false,
    tier2_partner_apis_enabled BOOLEAN NOT NULL DEFAULT false,
    tier3_web_search_enabled BOOLEAN NOT NULL DEFAULT false,

    -- 2. Domain Governance (JSONB arrays of lowercase domain strings)
    allowed_domains JSONB NOT NULL DEFAULT '[]'::jsonb,
    blocked_domains JSONB NOT NULL DEFAULT '[]'::jsonb,

    -- 3. Pricing, Commission & Advance Payment Rules (minor currency units: paisa/pence)
    commission_type VARCHAR(16) NOT NULL DEFAULT 'percentage'
        CHECK (commission_type IN ('fixed', 'percentage', 'tiered')),
    commission_fixed BIGINT NOT NULL DEFAULT 0,
    commission_pct NUMERIC(5,2) NOT NULL DEFAULT 10.00,
    commission_tiers JSONB NOT NULL DEFAULT '[]'::jsonb,
    inbound_shipping_buffer BIGINT NOT NULL DEFAULT 0,
    last_mile_delivery_fee BIGINT NOT NULL DEFAULT 0,
    customer_advance_pct NUMERIC(5,2) NOT NULL DEFAULT 30.00,

    -- 4. Merchant Import Controls
    merchant_max_markup_pct NUMERIC(5,2) NOT NULL DEFAULT 25.00,
    merchant_import_approval_mode VARCHAR(24) NOT NULL DEFAULT 'admin_review'
        CHECK (merchant_import_approval_mode IN ('auto_approve', 'admin_review')),

    updated_by UUID NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_sourcing_settings_scope
    ON sourcing_settings (scope_type, COALESCE(scope_id, '00000000-0000-0000-0000-000000000000'::uuid));

-- Seed default global configuration row (idempotent)
INSERT INTO sourcing_settings (
    scope_type,
    scope_id,
    customer_sourcing_enabled,
    merchant_import_enabled,
    tier2_partner_apis_enabled,
    tier3_web_search_enabled,
    allowed_domains,
    blocked_domains,
    commission_type,
    commission_fixed,
    commission_pct,
    commission_tiers,
    inbound_shipping_buffer,
    last_mile_delivery_fee,
    customer_advance_pct,
    merchant_max_markup_pct,
    merchant_import_approval_mode
)
SELECT
    'global',
    NULL,
    false,
    false,
    false,
    false,
    '[]'::jsonb,
    '[]'::jsonb,
    'percentage',
    0,
    10.00,
    '[]'::jsonb,
    5000,
    6000,
    30.00,
    25.00,
    'admin_review'
WHERE NOT EXISTS (
    SELECT 1 FROM sourcing_settings WHERE scope_type = 'global' AND scope_id IS NULL
);

CREATE TABLE IF NOT EXISTS partner_api_sources (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(160) NOT NULL,
    slug VARCHAR(160) NOT NULL,
    adapter_type VARCHAR(40) NOT NULL DEFAULT 'rest_json'
        CHECK (adapter_type IN ('shopify', 'woocommerce', 'rest_json', 'affiliate_feed', 'custom')),
    base_url TEXT NOT NULL,
    credentials_encrypted TEXT NOT NULL DEFAULT '',
    credentials_hint VARCHAR(32) NOT NULL DEFAULT '',
    country_codes JSONB NOT NULL DEFAULT '[]'::jsonb,
    is_enabled BOOLEAN NOT NULL DEFAULT true,
    sync_status VARCHAR(24) NOT NULL DEFAULT 'idle'
        CHECK (sync_status IN ('idle', 'syncing', 'healthy', 'error')),
    last_synced_at TIMESTAMPTZ NULL,
    last_error TEXT NULL,
    priority INTEGER NOT NULL DEFAULT 100,
    rate_limit_rpm INTEGER NOT NULL DEFAULT 60,
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_by UUID NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_partner_api_sources_slug
    ON partner_api_sources (slug) WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_partner_api_sources_enabled_priority
    ON partner_api_sources (is_enabled, priority ASC) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS external_product_cache (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    source_tier SMALLINT NOT NULL DEFAULT 3 CHECK (source_tier IN (2, 3)),
    partner_source_id UUID NULL REFERENCES partner_api_sources(id) ON DELETE SET NULL,
    source_domain VARCHAR(255) NOT NULL,
    source_url TEXT NOT NULL,
    external_id VARCHAR(255) NULL,
    title TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    brand VARCHAR(160) NULL,
    category_hint VARCHAR(160) NULL,
    images JSONB NOT NULL DEFAULT '[]'::jsonb,
    raw_price_minor BIGINT NOT NULL DEFAULT 0,
    currency VARCHAR(8) NOT NULL DEFAULT 'BDT',
    availability VARCHAR(32) NOT NULL DEFAULT 'unknown',
    attributes JSONB NOT NULL DEFAULT '{}'::jsonb,
    fetched_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at TIMESTAMPTZ NOT NULL DEFAULT (now() + interval '12 hours'),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_external_product_cache_url
    ON external_product_cache (source_url);

CREATE INDEX IF NOT EXISTS idx_external_product_cache_domain
    ON external_product_cache (source_domain, expires_at DESC);

CREATE TABLE IF NOT EXISTS external_sourcing_orders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id UUID NULL REFERENCES orders(id) ON DELETE SET NULL,
    customer_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    merchant_id UUID NULL REFERENCES merchants(id) ON DELETE SET NULL,
    country_id UUID NULL REFERENCES countries(id) ON DELETE SET NULL,
    source_tier SMALLINT NOT NULL DEFAULT 3 CHECK (source_tier IN (2, 3)),
    partner_source_id UUID NULL REFERENCES partner_api_sources(id) ON DELETE SET NULL,
    source_url TEXT NOT NULL,
    source_domain VARCHAR(255) NOT NULL DEFAULT '',
    product_snapshot JSONB NOT NULL DEFAULT '{}'::jsonb,
    source_cost_minor BIGINT NOT NULL DEFAULT 0,
    commission_minor BIGINT NOT NULL DEFAULT 0,
    inbound_shipping_minor BIGINT NOT NULL DEFAULT 0,
    last_mile_fee_minor BIGINT NOT NULL DEFAULT 0,
    total_price_minor BIGINT NOT NULL DEFAULT 0,
    advance_required_minor BIGINT NOT NULL DEFAULT 0,
    advance_paid_minor BIGINT NOT NULL DEFAULT 0,
    currency VARCHAR(8) NOT NULL DEFAULT 'BDT',
    status VARCHAR(32) NOT NULL DEFAULT 'quoted'
        CHECK (status IN (
            'quoted', 'advance_paid', 'purchasing', 'inbound_transit',
            'arrived_hub', 'out_for_delivery', 'delivered', 'cancelled', 'refunded'
        )),
    admin_notes TEXT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_external_sourcing_orders_status
    ON external_sourcing_orders (status, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_external_sourcing_orders_customer
    ON external_sourcing_orders (customer_id, created_at DESC);
