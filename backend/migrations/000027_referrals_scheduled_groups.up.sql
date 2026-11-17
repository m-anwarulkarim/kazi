-- ============================================================================
-- Migration 000027: Referrals, Scheduled Orders, Group Accounts
-- ============================================================================

-- 1. Referrals
CREATE TABLE IF NOT EXISTS referrals (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    referrer_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    referee_id      UUID REFERENCES users(id) ON DELETE SET NULL,
    code            VARCHAR(20) UNIQUE NOT NULL,
    status          VARCHAR(20) DEFAULT 'pending',
    reward_points   INTEGER DEFAULT 0,
    created_at      TIMESTAMPTZ DEFAULT now(),
    completed_at    TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_referrals_referrer ON referrals(referrer_id);
CREATE INDEX IF NOT EXISTS idx_referrals_code ON referrals(code);

-- 2. Scheduled Orders
CREATE TABLE IF NOT EXISTS scheduled_orders (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    merchant_id     UUID NOT NULL,
    items           JSONB NOT NULL DEFAULT '[]',
    delivery_address TEXT NOT NULL,
    delivery_lat    NUMERIC(10,7),
    delivery_lng    NUMERIC(10,7),
    schedule_time   VARCHAR(5) NOT NULL,
    recurrence      VARCHAR(20) DEFAULT 'once',
    days_of_week    VARCHAR(20),
    status          VARCHAR(20) DEFAULT 'active',
    next_run_at     TIMESTAMPTZ,
    last_run_at     TIMESTAMPTZ,
    payment_method  VARCHAR(20) DEFAULT 'cod',
    created_at      TIMESTAMPTZ DEFAULT now(),
    updated_at      TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_scheduled_orders_user ON scheduled_orders(user_id);
CREATE INDEX IF NOT EXISTS idx_scheduled_orders_next_run ON scheduled_orders(next_run_at) WHERE status = 'active';

-- 3. Group Accounts (Family / Corporate)
CREATE TABLE IF NOT EXISTS group_accounts (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name            VARCHAR(100) NOT NULL,
    type            VARCHAR(20) NOT NULL CHECK (type IN ('family', 'corporate')),
    owner_id        UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    budget_limit    BIGINT DEFAULT 0,
    billing_cycle   VARCHAR(20) DEFAULT 'monthly',
    is_active       BOOLEAN DEFAULT true,
    created_at      TIMESTAMPTZ DEFAULT now(),
    updated_at      TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_group_accounts_owner ON group_accounts(owner_id);

-- 4. Group Members
CREATE TABLE IF NOT EXISTS group_members (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    group_id        UUID NOT NULL REFERENCES group_accounts(id) ON DELETE CASCADE,
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role            VARCHAR(20) DEFAULT 'member',
    spending_limit  BIGINT DEFAULT 0,
    total_spent     BIGINT DEFAULT 0,
    status          VARCHAR(20) DEFAULT 'active',
    joined_at       TIMESTAMPTZ DEFAULT now(),
    UNIQUE(group_id, user_id)
);

CREATE INDEX IF NOT EXISTS idx_group_members_group ON group_members(group_id);
CREATE INDEX IF NOT EXISTS idx_group_members_user ON group_members(user_id);
