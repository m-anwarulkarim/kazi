-- ══════════════════════════════════════════════════════════════
-- Migration 000031: Admin Extended Features
-- Commission Rules, RBAC, Approval Workflows, Surge Pricing,
-- Dynamic Pricing, Refund Claims, Support Tickets, Banners, Campaigns
-- ══════════════════════════════════════════════════════════════

-- ── Commission Rules (zone/merchant-level dynamic commission) ──
CREATE TABLE IF NOT EXISTS commission_rules (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name            VARCHAR(200) NOT NULL,
    rule_type       VARCHAR(30) NOT NULL DEFAULT 'global',  -- global, zone, merchant, category
    zone_id         UUID REFERENCES zones(id),
    merchant_id     UUID REFERENCES merchants(id),
    category_id     UUID REFERENCES merchant_categories(id),
    commission_pct  NUMERIC(5,2) NOT NULL DEFAULT 15.00,
    service_fee     BIGINT NOT NULL DEFAULT 0,
    min_order       BIGINT NOT NULL DEFAULT 0,
    is_active       BOOLEAN NOT NULL DEFAULT true,
    priority        INT NOT NULL DEFAULT 0,
    starts_at       TIMESTAMPTZ,
    ends_at         TIMESTAMPTZ,
    created_by      UUID REFERENCES users(id),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_commission_rules_type ON commission_rules(rule_type, is_active);

-- ── Admin Roles & Permissions (RBAC) ──
CREATE TABLE IF NOT EXISTS admin_roles (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name            VARCHAR(50) NOT NULL UNIQUE,
    display_name    VARCHAR(100) NOT NULL,
    description     TEXT,
    permissions     JSONB NOT NULL DEFAULT '[]',
    is_system       BOOLEAN NOT NULL DEFAULT false,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS admin_user_roles (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL REFERENCES users(id),
    role_id         UUID NOT NULL REFERENCES admin_roles(id),
    assigned_by     UUID REFERENCES users(id),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(user_id, role_id)
);
CREATE INDEX idx_admin_user_roles_user ON admin_user_roles(user_id);

-- Seed default roles
INSERT INTO admin_roles (name, display_name, description, permissions, is_system) VALUES
('super_admin', 'সুপার অ্যাডমিন', 'Full system access', '["*"]', true),
('admin', 'অ্যাডমিন', 'General admin access', '["orders.*","catalog.*","stores.*","customers.*","fleet.*","analytics.*"]', true),
('support', 'সাপোর্ট', 'Customer support access', '["orders.read","orders.update_status","customers.read","support_tickets.*","refund_claims.*"]', true),
('finance', 'ফাইন্যান্স', 'Financial operations', '["orders.read","payouts.*","commission.*","refund_claims.*","analytics.*"]', true)
ON CONFLICT (name) DO NOTHING;

-- ── Approval Workflows ──
CREATE TABLE IF NOT EXISTS approval_requests (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    request_type    VARCHAR(50) NOT NULL,  -- payout_release, merchant_ban, large_refund, pricing_change
    reference_id    UUID,
    reference_type  VARCHAR(50),
    title           VARCHAR(300) NOT NULL,
    description     TEXT,
    amount          BIGINT DEFAULT 0,
    requested_by    UUID NOT NULL REFERENCES users(id),
    status          VARCHAR(20) NOT NULL DEFAULT 'pending',  -- pending, approved, rejected, expired
    required_approvals INT NOT NULL DEFAULT 2,
    current_approvals  INT NOT NULL DEFAULT 0,
    metadata        JSONB DEFAULT '{}',
    expires_at      TIMESTAMPTZ,
    resolved_at     TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_approval_requests_status ON approval_requests(status, created_at DESC);

CREATE TABLE IF NOT EXISTS approval_votes (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    request_id      UUID NOT NULL REFERENCES approval_requests(id),
    voter_id        UUID NOT NULL REFERENCES users(id),
    vote            VARCHAR(10) NOT NULL,  -- approve, reject
    comment         TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(request_id, voter_id)
);

-- ── Surge Pricing Zones ──
CREATE TABLE IF NOT EXISTS surge_zones (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    zone_id         UUID REFERENCES zones(id),
    name            VARCHAR(200) NOT NULL,
    surge_multiplier NUMERIC(4,2) NOT NULL DEFAULT 1.00,
    reason          VARCHAR(100),
    is_active       BOOLEAN NOT NULL DEFAULT false,
    auto_trigger    BOOLEAN NOT NULL DEFAULT false,
    trigger_threshold INT DEFAULT 20,
    starts_at       TIMESTAMPTZ,
    ends_at         TIMESTAMPTZ,
    created_by      UUID REFERENCES users(id),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- ── Dynamic Pricing Config ──
CREATE TABLE IF NOT EXISTS pricing_configs (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name            VARCHAR(200) NOT NULL,
    config_type     VARCHAR(30) NOT NULL DEFAULT 'delivery',  -- delivery, service_fee, platform_fee
    base_fare       BIGINT NOT NULL DEFAULT 3000,
    per_km_rate     BIGINT NOT NULL DEFAULT 500,
    per_min_rate    BIGINT NOT NULL DEFAULT 200,
    min_fare        BIGINT NOT NULL DEFAULT 2000,
    max_fare        BIGINT DEFAULT NULL,
    rain_multiplier NUMERIC(4,2) NOT NULL DEFAULT 1.20,
    night_multiplier NUMERIC(4,2) NOT NULL DEFAULT 1.15,
    peak_multiplier NUMERIC(4,2) NOT NULL DEFAULT 1.30,
    zone_id         UUID REFERENCES zones(id),
    is_active       BOOLEAN NOT NULL DEFAULT true,
    created_by      UUID REFERENCES users(id),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- ── Refund Claims ──
CREATE TABLE IF NOT EXISTS refund_claims (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id        UUID NOT NULL,
    user_id         UUID NOT NULL REFERENCES users(id),
    merchant_id     UUID REFERENCES merchants(id),
    amount          BIGINT NOT NULL,
    reason          VARCHAR(50) NOT NULL,  -- wrong_item, missing_item, quality, late_delivery, other
    description     TEXT,
    evidence_urls   JSONB DEFAULT '[]',
    status          VARCHAR(20) NOT NULL DEFAULT 'pending',  -- pending, under_review, approved, rejected, refunded
    reviewed_by     UUID REFERENCES users(id),
    review_notes    TEXT,
    refunded_at     TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_refund_claims_status ON refund_claims(status, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_refund_claims_order ON refund_claims(order_id);

-- ── Support Tickets ──
CREATE TABLE IF NOT EXISTS support_tickets (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    ticket_number   VARCHAR(20) NOT NULL UNIQUE,
    user_id         UUID NOT NULL REFERENCES users(id),
    order_id        UUID,
    category        VARCHAR(50) NOT NULL DEFAULT 'general',  -- order, payment, delivery, account, merchant, general
    subject         VARCHAR(300) NOT NULL,
    description     TEXT NOT NULL,
    priority        VARCHAR(20) NOT NULL DEFAULT 'medium',   -- low, medium, high, urgent
    status          VARCHAR(20) NOT NULL DEFAULT 'open',     -- open, in_progress, waiting, resolved, closed
    assigned_to     UUID REFERENCES users(id),
    resolved_at     TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_support_tickets_status ON support_tickets(status, priority, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_support_tickets_user ON support_tickets(user_id);

CREATE TABLE IF NOT EXISTS support_ticket_messages (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    ticket_id       UUID NOT NULL REFERENCES support_tickets(id),
    sender_id       UUID NOT NULL REFERENCES users(id),
    is_admin        BOOLEAN NOT NULL DEFAULT false,
    message         TEXT NOT NULL,
    attachments     JSONB DEFAULT '[]',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_ticket_messages_ticket ON support_ticket_messages(ticket_id, created_at);

-- ── Banners ──
CREATE TABLE IF NOT EXISTS banners (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title           VARCHAR(200) NOT NULL,
    image_url       VARCHAR(500) NOT NULL,
    link_url        VARCHAR(500),
    link_type       VARCHAR(30) DEFAULT 'url',  -- url, merchant, category, product, screen
    link_ref        VARCHAR(200),
    position        VARCHAR(30) NOT NULL DEFAULT 'home_top',  -- home_top, home_middle, category, merchant
    sort_order      INT NOT NULL DEFAULT 0,
    is_active       BOOLEAN NOT NULL DEFAULT true,
    starts_at       TIMESTAMPTZ,
    ends_at         TIMESTAMPTZ,
    target_audience VARCHAR(30) DEFAULT 'all',  -- all, new_users, returning, segment
    impressions     INT NOT NULL DEFAULT 0,
    clicks          INT NOT NULL DEFAULT 0,
    created_by      UUID REFERENCES users(id),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_banners_position ON banners(position, is_active, sort_order);

-- ── Campaigns ──
CREATE TABLE IF NOT EXISTS campaigns (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name            VARCHAR(200) NOT NULL,
    campaign_type   VARCHAR(30) NOT NULL DEFAULT 'discount',  -- discount, cashback, free_delivery, flash_sale, referral
    description     TEXT,
    discount_type   VARCHAR(20) DEFAULT 'percentage',  -- percentage, flat
    discount_value  INT NOT NULL DEFAULT 0,
    min_order       BIGINT NOT NULL DEFAULT 0,
    max_discount    BIGINT,
    budget          BIGINT DEFAULT 0,
    spent           BIGINT NOT NULL DEFAULT 0,
    usage_limit     INT,
    used_count      INT NOT NULL DEFAULT 0,
    coupon_code     VARCHAR(50),
    target_audience VARCHAR(30) DEFAULT 'all',
    zone_ids        JSONB DEFAULT '[]',
    merchant_ids    JSONB DEFAULT '[]',
    is_active       BOOLEAN NOT NULL DEFAULT true,
    starts_at       TIMESTAMPTZ NOT NULL,
    ends_at         TIMESTAMPTZ NOT NULL,
    created_by      UUID REFERENCES users(id),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_campaigns_active ON campaigns(is_active, starts_at, ends_at);

-- ── Anomaly Alerts ──
CREATE TABLE IF NOT EXISTS anomaly_alerts (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    alert_type      VARCHAR(50) NOT NULL,  -- order_drop, revenue_drop, driver_shortage, high_cancel_rate, delivery_delay
    severity        VARCHAR(20) NOT NULL DEFAULT 'warning',  -- info, warning, critical
    title           VARCHAR(300) NOT NULL,
    description     TEXT,
    metric_name     VARCHAR(100),
    expected_value  NUMERIC(12,2),
    actual_value    NUMERIC(12,2),
    zone_id         UUID REFERENCES zones(id),
    is_acknowledged BOOLEAN NOT NULL DEFAULT false,
    acknowledged_by UUID REFERENCES users(id),
    acknowledged_at TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_anomaly_alerts_type ON anomaly_alerts(alert_type, is_acknowledged, created_at DESC);
