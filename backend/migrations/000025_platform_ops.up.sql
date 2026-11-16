-- ============================================================================
-- Migration 000025: Platform Ops (13 tables)
-- Tables used by the admin panel, promo system, 3PL courier, rider COD cash,
-- gateway logs, favorites and bot/visitor analytics — plus seed data.
-- ============================================================================

-- 1. promo_banners (homepage/admin banner management)
CREATE TABLE promo_banners (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title           VARCHAR(150) NOT NULL,
    subtitle        VARCHAR(255),
    image_url       VARCHAR(500) NOT NULL,
    link_url        VARCHAR(500),
    coupon_code     VARCHAR(50),
    position        VARCHAR(30) DEFAULT 'HERO_CAROUSEL',
    bg_gradient     VARCHAR(255),
    priority        INTEGER DEFAULT 0,
    is_active       BOOLEAN DEFAULT true,
    starts_at       TIMESTAMPTZ,
    ends_at         TIMESTAMPTZ,
    click_count     BIGINT DEFAULT 0,
    view_count      BIGINT DEFAULT 0,
    created_at      TIMESTAMPTZ DEFAULT now(),
    updated_at      TIMESTAMPTZ DEFAULT now(),
    deleted_at      TIMESTAMPTZ
);

CREATE INDEX idx_promo_banners_position ON promo_banners(position);
CREATE INDEX idx_promo_banners_is_active ON promo_banners(is_active);

-- 2. refund_claims (customer refund workflow tied to support tickets)
CREATE TABLE refund_claims (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    support_ticket_id   UUID NOT NULL REFERENCES support_tickets(id),
    user_id             UUID NOT NULL REFERENCES users(id),
    order_id            UUID NOT NULL,
    requested_amount    BIGINT NOT NULL,
    approved_amount     BIGINT DEFAULT 0,
    status              VARCHAR(30) DEFAULT 'pending'
                        CHECK (status IN ('pending','approved','rejected')),
    reason              TEXT,
    approved_by_id      UUID REFERENCES users(id),
    credited_at         TIMESTAMPTZ,
    created_at          TIMESTAMPTZ DEFAULT now(),
    updated_at          TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_refund_claims_user_id ON refund_claims(user_id);
CREATE INDEX idx_refund_claims_status ON refund_claims(status);
CREATE INDEX idx_refund_claims_ticket ON refund_claims(support_ticket_id);

-- 3. favorite_merchants
CREATE TABLE favorite_merchants (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    merchant_id     UUID NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
    created_at      TIMESTAMPTZ DEFAULT now(),
    UNIQUE (user_id, merchant_id)
);

CREATE INDEX idx_favorite_merchants_user_id ON favorite_merchants(user_id);

-- 4. courier_consignments (3PL: Steadfast / Pathao / RedX)
CREATE TABLE courier_consignments (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id        UUID NOT NULL,
    courier_name    VARCHAR(50) NOT NULL,
    consignment_id  VARCHAR(100) UNIQUE,
    tracking_code   VARCHAR(100),
    courier_status  VARCHAR(30) DEFAULT 'placed',
    cod_amount      BIGINT DEFAULT 0,
    courier_charge  BIGINT DEFAULT 0,
    raw_response    TEXT,
    created_at      TIMESTAMPTZ DEFAULT now(),
    updated_at      TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_courier_consignments_order_id ON courier_consignments(order_id);
CREATE INDEX idx_courier_consignments_tracking ON courier_consignments(tracking_code);
CREATE INDEX idx_courier_consignments_status ON courier_consignments(courier_status);

-- 5. rider_cash_limits (COD cash-in-hand limits per driver)
CREATE TABLE rider_cash_limits (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    rider_id        UUID UNIQUE NOT NULL REFERENCES drivers(id) ON DELETE CASCADE,
    collected_cash  BIGINT DEFAULT 0,
    max_cash_limit  BIGINT DEFAULT 500000,
    is_blocked      BOOLEAN DEFAULT false,
    last_deposit_at TIMESTAMPTZ,
    created_at      TIMESTAMPTZ DEFAULT now(),
    updated_at      TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_rider_cash_limits_blocked ON rider_cash_limits(is_blocked);

-- 6. payment_gateway_logs (raw gateway session telemetry)
CREATE TABLE payment_gateway_logs (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id        UUID NOT NULL,
    gateway         VARCHAR(50) NOT NULL,
    payment_id      VARCHAR(100),
    trx_id          VARCHAR(100),
    amount          BIGINT NOT NULL,
    status          VARCHAR(30) NOT NULL,
    raw_payload     TEXT,
    created_at      TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_pg_logs_order_id ON payment_gateway_logs(order_id);
CREATE INDEX idx_pg_logs_payment_id ON payment_gateway_logs(payment_id);
CREATE INDEX idx_pg_logs_trx_id ON payment_gateway_logs(trx_id);

-- 7. blocked_ips (WAF blacklist, backed by Redis cache)
CREATE TABLE blocked_ips (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    ip_address      VARCHAR(50) UNIQUE NOT NULL,
    phone_number    VARCHAR(20),
    block_type      VARCHAR(30) DEFAULT 'Permanent',
    reason          TEXT NOT NULL,
    blocked_by_id   UUID REFERENCES users(id),
    created_at      TIMESTAMPTZ DEFAULT now(),
    updated_at      TIMESTAMPTZ DEFAULT now()
);

-- 8. system_settings (admin key-value config, e.g. courier API keys)
CREATE TABLE system_settings (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    key             VARCHAR(100) UNIQUE NOT NULL,
    value           TEXT NOT NULL,
    description     VARCHAR(255),
    created_at      TIMESTAMPTZ DEFAULT now(),
    updated_at      TIMESTAMPTZ DEFAULT now()
);

-- 9. activity_logs (admin action timeline)
CREATE TABLE activity_logs (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID,
    user_name       VARCHAR(100) NOT NULL,
    user_role       VARCHAR(50) NOT NULL DEFAULT 'admin',
    action          VARCHAR(255) NOT NULL,
    details         TEXT NOT NULL,
    entity_type     VARCHAR(50),
    entity_id       VARCHAR(100),
    badge           VARCHAR(50),
    badge_color     VARCHAR(100),
    ip_address      VARCHAR(50),
    created_at      TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_activity_logs_user_id ON activity_logs(user_id);
CREATE INDEX idx_activity_logs_created_at ON activity_logs USING BRIN(created_at);

-- 10. visitor_logs (website traffic analytics)
CREATE TABLE visitor_logs (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    session_id      VARCHAR(100),
    ip_address      VARCHAR(50),
    path_name       VARCHAR(100),
    path_url        VARCHAR(255),
    traffic_source  VARCHAR(50) DEFAULT 'Direct',
    device_type     VARCHAR(50) DEFAULT 'Desktop',
    browser         VARCHAR(100),
    os              VARCHAR(100),
    location        VARCHAR(100) DEFAULT 'Dhaka',
    country         VARCHAR(100) DEFAULT 'Bangladesh',
    is_bd           BOOLEAN DEFAULT true,
    is_bot          BOOLEAN DEFAULT false,
    is_blocked      BOOLEAN DEFAULT false,
    duration_sec    INTEGER DEFAULT 45,
    created_at      TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_visitor_logs_session_id ON visitor_logs(session_id);
CREATE INDEX idx_visitor_logs_ip_address ON visitor_logs(ip_address);
CREATE INDEX idx_visitor_logs_is_bot ON visitor_logs(is_bot);
CREATE INDEX idx_visitor_logs_created_at ON visitor_logs USING BRIN(created_at);

-- 11. bot_activity_logs (crawler/scraper telemetry)
CREATE TABLE bot_activity_logs (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    bot_name            VARCHAR(100),
    bot_type            VARCHAR(50),
    ip_address          VARCHAR(50),
    user_agent          TEXT,
    path_url            VARCHAR(255),
    status_code         INTEGER DEFAULT 200,
    response_time_ms    INTEGER DEFAULT 45,
    bandwidth_kb        NUMERIC(10,2) DEFAULT 12.4,
    action_taken        VARCHAR(50) DEFAULT 'ALLOWED',
    created_at          TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_bot_logs_bot_name ON bot_activity_logs(bot_name);
CREATE INDEX idx_bot_logs_bot_type ON bot_activity_logs(bot_type);
CREATE INDEX idx_bot_logs_ip_address ON bot_activity_logs(ip_address);
CREATE INDEX idx_bot_logs_created_at ON bot_activity_logs USING BRIN(created_at);

-- 12. bot_crawler_policies (allow/deny per crawler)
CREATE TABLE bot_crawler_policies (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    bot_key             VARCHAR(50) UNIQUE NOT NULL,
    bot_name            VARCHAR(100) NOT NULL,
    is_allowed          BOOLEAN DEFAULT false,
    rate_limit_per_min  INTEGER DEFAULT 60,
    description         VARCHAR(255),
    updated_at          TIMESTAMPTZ DEFAULT now()
);

-- 13. gallery_media (central image registry + duplicate detection)
CREATE TABLE gallery_media (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title               VARCHAR(200) NOT NULL,
    file_name           VARCHAR(255) NOT NULL,
    file_url            VARCHAR(500) NOT NULL,
    file_size_bytes     BIGINT NOT NULL,
    file_size_formatted VARCHAR(50),
    file_hash           VARCHAR(64),
    mime_type           VARCHAR(100),
    dimensions          VARCHAR(50),
    source_type         VARCHAR(50) DEFAULT 'MANUAL_UPLOAD',
    source_name         VARCHAR(200),
    source_id           UUID,
    is_duplicate        BOOLEAN DEFAULT false,
    duplicate_of_id     UUID,
    duplicate_count     INTEGER DEFAULT 0,
    uploaded_by_id      UUID,
    uploaded_by_name    VARCHAR(100),
    created_at          TIMESTAMPTZ DEFAULT now(),
    updated_at          TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_gallery_media_file_hash ON gallery_media(file_hash);
CREATE INDEX idx_gallery_media_source_type ON gallery_media(source_type);
CREATE INDEX idx_gallery_media_is_duplicate ON gallery_media(is_duplicate);

-- ============================================================================
-- Seed data
-- ============================================================================

-- Prime membership plans
INSERT INTO subscription_plans (name, name_bn, price_monthly, price_yearly, currency, benefits, is_active, sort_order) VALUES
('KAZI Prime',      'কাজী প্রাইম',       19900,  199000, 'BDT', '{"free_deliveries": 15, "discount_pct": 5,  "priority_support": false}', true, 1),
('KAZI Prime Plus', 'কাজী প্রাইম প্লাস', 49900,  499000, 'BDT', '{"free_deliveries": 50, "discount_pct": 10, "priority_support": true}',  true, 2);

-- Default crawler policies
INSERT INTO bot_crawler_policies (bot_key, bot_name, is_allowed, rate_limit_per_min, description) VALUES
('googlebot',   'Googlebot',          true,  120, 'Google search indexing crawler'),
('bingbot',     'Bingbot',            true,  60,  'Microsoft Bing search crawler'),
('facebookbot', 'Facebook Crawler',   true,  60,  'Facebook link preview bot'),
('gptbot',      'GPTBot (OpenAI)',    false, 30,  'OpenAI training data crawler'),
('claudebot',   'ClaudeBot',          false, 30,  'Anthropic web crawler'),
('ahrefsbot',   'AhrefsBot',          false, 10,  'SEO backlink scraper'),
('semrushbot',  'SemrushBot',         false, 10,  'SEO analytics scraper'),
('scrapy',      'Generic Scraper',    false, 5,   'Unidentified scraping frameworks');

-- Default loyalty tiers
INSERT INTO loyalty_tiers (name, name_bn, min_points, multiplier, sort_order) VALUES
('Bronze',   'ব্রোঞ্জ',    0,     1.0, 1),
('Silver',   'সিলভার',    1000,  1.2, 2),
('Gold',     'গোল্ড',     5000,  1.5, 3),
('Platinum', 'প্ল্যাটিনাম', 15000, 2.0, 4);
