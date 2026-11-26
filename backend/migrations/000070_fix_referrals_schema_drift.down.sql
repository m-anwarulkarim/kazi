ALTER TABLE referrals DROP CONSTRAINT IF EXISTS referrals_status_check;
ALTER TABLE referrals ADD CONSTRAINT referrals_status_check
    CHECK (status IN ('pending', 'qualified', 'rewarded', 'expired'));

ALTER TABLE referrals DROP COLUMN IF EXISTS completed_at;
ALTER TABLE referrals DROP COLUMN IF EXISTS reward_points;

ALTER TABLE referrals RENAME COLUMN referee_id TO referred_id;
ALTER TABLE referrals ALTER COLUMN referred_id SET NOT NULL;
