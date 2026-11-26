-- ============================================================================
-- Migration 000069: Role-Aware, Qualification-Gated Referral Rewards
-- Extends the existing `referrals` table (package internal/modules/referral)
-- with role tracking, reward-type/amount, merchant manual-payout flagging, and
-- a phone-hash fraud guard. Adds an admin-configurable reward-tier table.
-- ============================================================================

ALTER TABLE referrals ADD COLUMN referrer_role VARCHAR(20);
ALTER TABLE referrals ADD COLUMN referred_role VARCHAR(20); -- filled in only once qualification resolves the referred person's actual role
ALTER TABLE referrals ADD COLUMN reward_type VARCHAR(20); -- 'loyalty_points' | 'wallet_cash' | 'pending_manual'
ALTER TABLE referrals ADD COLUMN reward_amount BIGINT; -- paisa for wallet_cash, raw point count for loyalty_points
ALTER TABLE referrals ADD COLUMN payout_status VARCHAR(20) DEFAULT 'n/a'; -- 'n/a' | 'pending_manual' | 'paid' — only meaningful for merchant-tier referrals
ALTER TABLE referrals ADD COLUMN referee_phone_hash VARCHAR(64); -- sha256 of the referred user's phone at signup time

CREATE INDEX idx_referrals_referee_phone_hash ON referrals(referee_phone_hash) WHERE referee_phone_hash IS NOT NULL;

CREATE TABLE referral_reward_rules (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    referrer_role       VARCHAR(20) NOT NULL, -- 'customer' | 'driver' | 'merchant' | 'any'
    referred_role       VARCHAR(20) NOT NULL, -- 'customer' | 'driver' | 'merchant'
    reward_type         VARCHAR(20) NOT NULL, -- 'loyalty_points' | 'wallet_cash' | 'pending_manual'
    reward_amount       BIGINT NOT NULL,      -- paisa for wallet_cash, point count for loyalty_points, ignored for pending_manual
    qualification_type  VARCHAR(30) NOT NULL, -- 'first_delivered_order' | 'role_promoted'
    is_active           BOOLEAN DEFAULT true,
    created_at          TIMESTAMPTZ DEFAULT now(),
    updated_at          TIMESTAMPTZ DEFAULT now(),
    UNIQUE(referrer_role, referred_role)
);

-- Starting defaults — admins can edit reward_amount/is_active via the admin API, not fixed.
INSERT INTO referral_reward_rules (referrer_role, referred_role, reward_type, reward_amount, qualification_type) VALUES
('any', 'customer', 'loyalty_points', 50, 'first_delivered_order'),
('any', 'driver', 'wallet_cash', 30000, 'role_promoted'),
('any', 'merchant', 'pending_manual', 0, 'role_promoted');
