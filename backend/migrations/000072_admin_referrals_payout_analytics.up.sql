-- ============================================================================
-- Migration 000072: Admin Referrals Payout Tracking & Performance Indexes
-- ============================================================================

ALTER TABLE referrals ADD COLUMN IF NOT EXISTS payout_reference VARCHAR(100);
ALTER TABLE referrals ADD COLUMN IF NOT EXISTS payout_notes TEXT;
ALTER TABLE referrals ADD COLUMN IF NOT EXISTS paid_by UUID REFERENCES users(id) ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS idx_referrals_status_payout ON referrals(status, payout_status, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_referrals_created_at ON referrals(created_at DESC);
