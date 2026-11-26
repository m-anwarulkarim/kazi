-- ============================================================================
-- Migration 000070: Fix Referrals Schema Drift
-- Migration 000019 created `referrals` with columns (referred_id NOT NULL,
-- referrer_reward, referred_reward, qualified_at) matching the dead
-- internal/models/referral.go struct. The actually-used application code
-- (internal/modules/referral/model.go + service/repository, active since
-- before this session and extended in it) has always expected a different
-- shape (referee_id nullable, reward_points, completed_at, status includes
-- 'completed') — confirmed live: POST /referrals/generate failed with
-- "column referee_id does not exist" until this migration. Reconciles the
-- live table to match the code everything actually runs against.
-- ============================================================================

-- A referral exists (code generated) before anyone has redeemed it, so the
-- referee column must be nullable, not NOT NULL.
ALTER TABLE referrals ALTER COLUMN referred_id DROP NOT NULL;
ALTER TABLE referrals RENAME COLUMN referred_id TO referee_id;

ALTER TABLE referrals ADD COLUMN IF NOT EXISTS reward_points INTEGER DEFAULT 0;
ALTER TABLE referrals ADD COLUMN IF NOT EXISTS completed_at TIMESTAMPTZ;

-- The active code sets status = 'completed', which the original CHECK
-- constraint (pending/qualified/rewarded/expired) never allowed.
ALTER TABLE referrals DROP CONSTRAINT IF EXISTS referrals_status_check;
ALTER TABLE referrals ADD CONSTRAINT referrals_status_check
    CHECK (status IN ('pending', 'completed', 'qualified', 'rewarded', 'expired'));

-- referrer_reward / referred_reward / qualified_at are no longer written by
-- the active code but are left in place (not dropped) in case anything
-- historical/analytics-side still reads them — harmless to keep.
