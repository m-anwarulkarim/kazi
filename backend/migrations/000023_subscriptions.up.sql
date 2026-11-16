-- ============================================================================
-- Migration 000023: Subscriptions & Membership (2 tables)
-- ============================================================================

-- 1. subscription_plans
CREATE TABLE subscription_plans (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name            VARCHAR(100) NOT NULL,
    name_bn         VARCHAR(100),
    price_monthly   BIGINT,
    price_yearly    BIGINT,
    currency        VARCHAR(3) DEFAULT 'BDT',
    benefits        JSONB,
    is_active       BOOLEAN DEFAULT true,
    sort_order      INTEGER,
    created_at      TIMESTAMPTZ DEFAULT now()
);

-- 2. subscriptions
CREATE TABLE subscriptions (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id                 UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    plan_id                 UUID NOT NULL REFERENCES subscription_plans(id),
    status                  VARCHAR(20) DEFAULT 'active' CHECK (status IN ('active','paused','cancelled','expired')),
    billing_cycle           VARCHAR(10) CHECK (billing_cycle IN ('monthly','yearly')),
    current_period_start    TIMESTAMPTZ,
    current_period_end      TIMESTAMPTZ,
    cancelled_at            TIMESTAMPTZ,
    cancel_reason           TEXT,
    created_at              TIMESTAMPTZ DEFAULT now(),
    updated_at              TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_subscriptions_user_id ON subscriptions(user_id);
CREATE INDEX idx_subscriptions_status ON subscriptions(status);
