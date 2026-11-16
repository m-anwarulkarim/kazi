-- ============================================================================
-- Migration 000019: Referrals & Affiliates (3 tables)
-- ============================================================================

-- 1. referral_codes
CREATE TABLE referral_codes (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID UNIQUE NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    code            VARCHAR(20) UNIQUE NOT NULL,
    total_referrals INTEGER DEFAULT 0,
    total_earned    BIGINT DEFAULT 0,
    created_at      TIMESTAMPTZ DEFAULT now()
);

-- 2. referrals
CREATE TABLE referrals (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    referrer_id     UUID NOT NULL REFERENCES users(id),
    referred_id     UUID NOT NULL REFERENCES users(id),
    code            VARCHAR(20) NOT NULL,
    referrer_reward BIGINT,
    referred_reward BIGINT,
    status          VARCHAR(20) DEFAULT 'pending' CHECK (status IN ('pending','qualified','rewarded','expired')),
    qualified_at    TIMESTAMPTZ,
    created_at      TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_referrals_referrer_id ON referrals(referrer_id);
CREATE INDEX idx_referrals_referred_id ON referrals(referred_id);

-- 3. creator_storefronts
CREATE TABLE creator_storefronts (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL REFERENCES users(id),
    name            VARCHAR(100),
    slug            VARCHAR(100) UNIQUE,
    bio             TEXT,
    avatar_url      VARCHAR(500),
    follower_count  INTEGER DEFAULT 0,
    commission_rate NUMERIC(5,2),
    total_earned    BIGINT DEFAULT 0,
    is_active       BOOLEAN DEFAULT true,
    created_at      TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_creator_storefronts_user_id ON creator_storefronts(user_id);
