-- ============================================================================
-- Migration 000009: Loyalty & Gamification (5 tables)
-- ============================================================================

-- 1. loyalty_tiers
CREATE TABLE loyalty_tiers (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name            VARCHAR(50) NOT NULL,
    name_bn         VARCHAR(50),
    min_points      INTEGER NOT NULL,
    multiplier      NUMERIC(3,1) DEFAULT 1.0,
    benefits        JSONB,
    icon_url        VARCHAR(500),
    sort_order      INTEGER
);

-- 2. loyalty_accounts
CREATE TABLE loyalty_accounts (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID UNIQUE NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    tier_id         UUID REFERENCES loyalty_tiers(id),
    total_points    INTEGER DEFAULT 0,
    available_points INTEGER DEFAULT 0,
    lifetime_points INTEGER DEFAULT 0,
    tier_expires_at TIMESTAMPTZ,
    created_at      TIMESTAMPTZ DEFAULT now(),
    updated_at      TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_loyalty_accounts_user_id ON loyalty_accounts(user_id);

-- 3. loyalty_transactions (partitioned by month)
CREATE TABLE loyalty_transactions (
    id              UUID NOT NULL DEFAULT gen_random_uuid(),
    account_id      UUID NOT NULL REFERENCES loyalty_accounts(id) ON DELETE CASCADE,
    type            VARCHAR(20) CHECK (type IN ('earn','redeem','expire','bonus','referral','game')),
    points          INTEGER NOT NULL,
    balance_after   INTEGER NOT NULL,
    reference_type  VARCHAR(30),
    reference_id    UUID,
    description     TEXT,
    created_at      TIMESTAMPTZ DEFAULT now(),

    PRIMARY KEY (id, created_at)
) PARTITION BY RANGE (created_at);

CREATE TABLE loyalty_transactions_y2026m11 PARTITION OF loyalty_transactions
    FOR VALUES FROM ('2026-11-01') TO ('2026-12-01');
CREATE TABLE loyalty_transactions_y2026m12 PARTITION OF loyalty_transactions
    FOR VALUES FROM ('2026-12-01') TO ('2027-01-01');
CREATE TABLE loyalty_transactions_y2027m01 PARTITION OF loyalty_transactions
    FOR VALUES FROM ('2027-01-01') TO ('2027-02-01');

CREATE INDEX idx_loyalty_tx_account_id ON loyalty_transactions(account_id);
CREATE INDEX idx_loyalty_tx_created_at ON loyalty_transactions USING BRIN(created_at);

-- 4. gamification_challenges
CREATE TABLE gamification_challenges (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title           VARCHAR(200),
    title_bn        VARCHAR(200),
    description     TEXT,
    type            VARCHAR(20) CHECK (type IN ('daily','weekly','monthly','milestone','streak')),
    target_action   VARCHAR(30),
    target_value    INTEGER,
    reward_points   INTEGER,
    reward_type     VARCHAR(20),
    starts_at       TIMESTAMPTZ,
    ends_at         TIMESTAMPTZ,
    is_active       BOOLEAN DEFAULT true,
    created_at      TIMESTAMPTZ DEFAULT now()
);

-- 5. user_challenge_progress
CREATE TABLE user_challenge_progress (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    challenge_id    UUID NOT NULL REFERENCES gamification_challenges(id) ON DELETE CASCADE,
    current_value   INTEGER DEFAULT 0,
    is_completed    BOOLEAN DEFAULT false,
    completed_at    TIMESTAMPTZ,
    reward_claimed  BOOLEAN DEFAULT false,
    created_at      TIMESTAMPTZ DEFAULT now(),
    updated_at      TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_user_challenge_user_id ON user_challenge_progress(user_id);
CREATE INDEX idx_user_challenge_challenge_id ON user_challenge_progress(challenge_id);
