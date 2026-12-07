-- Rollback Migration 000130: Loyalty & Gamification Admin Hardening

DROP INDEX IF EXISTS idx_user_challenge_progress_claim;
DROP INDEX IF EXISTS idx_gamification_challenges_active_ends;
DROP INDEX IF EXISTS idx_loyalty_accounts_points;
DROP INDEX IF EXISTS idx_loyalty_accounts_tier_id;

ALTER TABLE loyalty_tiers DROP CONSTRAINT IF EXISTS chk_loyalty_tiers_multiplier;
ALTER TABLE loyalty_tiers DROP CONSTRAINT IF EXISTS chk_loyalty_tiers_min_points;

ALTER TABLE gamification_challenges DROP COLUMN IF EXISTS updated_at;
ALTER TABLE loyalty_tiers DROP COLUMN IF EXISTS updated_at;

ALTER TABLE loyalty_transactions DROP CONSTRAINT IF EXISTS loyalty_transactions_type_check;
ALTER TABLE loyalty_transactions
    ADD CONSTRAINT loyalty_transactions_type_check
    CHECK (type IN ('earn', 'redeem', 'expire', 'bonus', 'referral', 'game'));
