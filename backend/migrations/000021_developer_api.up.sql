-- ============================================================================
-- Migration 000021: Developer & API (3 tables)
-- ============================================================================

-- 1. api_keys
CREATE TABLE api_keys (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id     UUID REFERENCES merchants(id),
    name            VARCHAR(100),
    key_hash        VARCHAR(255) NOT NULL,
    key_prefix      VARCHAR(10) NOT NULL,
    permissions     VARCHAR[],
    rate_limit      INTEGER DEFAULT 1000,
    is_active       BOOLEAN DEFAULT true,
    last_used_at    TIMESTAMPTZ,
    expires_at      TIMESTAMPTZ,
    created_at      TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_api_keys_merchant_id ON api_keys(merchant_id);
CREATE INDEX idx_api_keys_key_prefix ON api_keys(key_prefix);

-- 2. webhooks
CREATE TABLE webhooks (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id     UUID NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
    url             VARCHAR(500) NOT NULL,
    events          VARCHAR[] NOT NULL,
    secret_hash     VARCHAR(255),
    is_active       BOOLEAN DEFAULT true,
    last_triggered  TIMESTAMPTZ,
    failure_count   INTEGER DEFAULT 0,
    created_at      TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_webhooks_merchant_id ON webhooks(merchant_id);

-- 3. mini_apps
CREATE TABLE mini_apps (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    developer_id    UUID NOT NULL REFERENCES users(id),
    name            VARCHAR(100) NOT NULL,
    slug            VARCHAR(100) UNIQUE,
    description     TEXT,
    icon_url        VARCHAR(500),
    app_url         VARCHAR(500),
    permissions     VARCHAR[],
    status          VARCHAR(20) DEFAULT 'review' CHECK (status IN ('review','approved','rejected','suspended')),
    install_count   INTEGER DEFAULT 0,
    created_at      TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_mini_apps_developer_id ON mini_apps(developer_id);
CREATE INDEX idx_mini_apps_status ON mini_apps(status);
