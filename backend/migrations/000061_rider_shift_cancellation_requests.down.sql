-- ============================================================================
-- Migration 000061 (Down): Revert Rider Shift Cancellation Columns
-- ============================================================================

DROP INDEX IF EXISTS idx_rider_shift_bookings_cancellation;

ALTER TABLE rider_shift_bookings
    DROP COLUMN IF EXISTS cancellation_reason,
    DROP COLUMN IF EXISTS cancellation_requested_at,
    DROP COLUMN IF EXISTS cancellation_reviewed_at,
    DROP COLUMN IF EXISTS cancellation_reviewed_by,
    DROP COLUMN IF EXISTS cancellation_admin_notes;
