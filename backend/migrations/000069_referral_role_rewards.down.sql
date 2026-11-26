DROP TABLE IF EXISTS referral_reward_rules;

DROP INDEX IF EXISTS idx_referrals_referee_phone_hash;
ALTER TABLE referrals DROP COLUMN IF EXISTS referee_phone_hash;
ALTER TABLE referrals DROP COLUMN IF EXISTS payout_status;
ALTER TABLE referrals DROP COLUMN IF EXISTS reward_amount;
ALTER TABLE referrals DROP COLUMN IF EXISTS reward_type;
ALTER TABLE referrals DROP COLUMN IF EXISTS referred_role;
ALTER TABLE referrals DROP COLUMN IF EXISTS referrer_role;
