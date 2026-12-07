-- ============================================================================
-- Migration 000130: Loyalty & Gamification Admin Hardening
-- ============================================================================

-- 1. Ensure future monthly partitions + DEFAULT partition on loyalty_transactions
-- Prevents hard crash ("no partition of relation loyalty_transactions found") from 2027-02-01 onward
CREATE TABLE IF NOT EXISTS loyalty_transactions_y2027m02 PARTITION OF loyalty_transactions
    FOR VALUES FROM ('2027-02-01') TO ('2027-03-01');
CREATE TABLE IF NOT EXISTS loyalty_transactions_y2027m03 PARTITION OF loyalty_transactions
    FOR VALUES FROM ('2027-03-01') TO ('2027-04-01');
CREATE TABLE IF NOT EXISTS loyalty_transactions_y2027m04 PARTITION OF loyalty_transactions
    FOR VALUES FROM ('2027-04-01') TO ('2027-05-01');
CREATE TABLE IF NOT EXISTS loyalty_transactions_y2027m05 PARTITION OF loyalty_transactions
    FOR VALUES FROM ('2027-05-01') TO ('2027-06-01');
CREATE TABLE IF NOT EXISTS loyalty_transactions_y2027m06 PARTITION OF loyalty_transactions
    FOR VALUES FROM ('2027-06-01') TO ('2027-07-01');
CREATE TABLE IF NOT EXISTS loyalty_transactions_default PARTITION OF loyalty_transactions DEFAULT;

-- 2. Allow 'adjustment' transaction type for admin manual point credits/debits
ALTER TABLE loyalty_transactions DROP CONSTRAINT IF EXISTS loyalty_transactions_type_check;
ALTER TABLE loyalty_transactions
    ADD CONSTRAINT loyalty_transactions_type_check
    CHECK (type IN ('earn', 'redeem', 'expire', 'bonus', 'referral', 'game', 'adjustment'));

-- 3. Add updated_at tracking + safety constraints on loyalty_tiers & gamification_challenges
ALTER TABLE loyalty_tiers
    ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ DEFAULT now();

ALTER TABLE gamification_challenges
    ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ DEFAULT now();

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'chk_loyalty_tiers_min_points'
    ) THEN
        ALTER TABLE loyalty_tiers
            ADD CONSTRAINT chk_loyalty_tiers_min_points CHECK (min_points >= 0);
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'chk_loyalty_tiers_multiplier'
    ) THEN
        ALTER TABLE loyalty_tiers
            ADD CONSTRAINT chk_loyalty_tiers_multiplier CHECK (multiplier >= 1.0 AND multiplier <= 9.9);
    END IF;
END $$;

-- 4. Performance indexes for Admin Loyalty Analytics, Member Lookup & Challenge Stats
CREATE INDEX IF NOT EXISTS idx_loyalty_accounts_tier_id ON loyalty_accounts(tier_id);
CREATE INDEX IF NOT EXISTS idx_loyalty_accounts_points ON loyalty_accounts(available_points DESC);
CREATE INDEX IF NOT EXISTS idx_gamification_challenges_active_ends ON gamification_challenges(is_active, ends_at);
CREATE INDEX IF NOT EXISTS idx_user_challenge_progress_claim ON user_challenge_progress(challenge_id, is_completed, reward_claimed);

-- 5. Backfill default tier benefits only if empty/NULL
UPDATE loyalty_tiers
SET benefits = '["1x base points on every order", "Access to weekly challenges", "Birthday bonus points"]'::jsonb,
    updated_at = now()
WHERE LOWER(name) = 'bronze' AND (benefits IS NULL OR benefits = '[]'::jsonb);

UPDATE loyalty_tiers
SET benefits = '["1.2x accelerated points earning", "2 free delivery vouchers / month", "Priority chat support"]'::jsonb,
    updated_at = now()
WHERE LOWER(name) = 'silver' AND (benefits IS NULL OR benefits = '[]'::jsonb);

UPDATE loyalty_tiers
SET benefits = '["1.5x accelerated points earning", "Free delivery on orders above 300 BDT", "Early access to flash deals", "Dedicated support queue"]'::jsonb,
    updated_at = now()
WHERE LOWER(name) = 'gold' AND (benefits IS NULL OR benefits = '[]'::jsonb);

UPDATE loyalty_tiers
SET benefits = '["2.0x maximum points multiplier", "Unlimited free standard delivery", "VIP priority dispatch & support", "Exclusive partner dining perks"]'::jsonb,
    updated_at = now()
WHERE LOWER(name) = 'platinum' AND (benefits IS NULL OR benefits = '[]'::jsonb);
