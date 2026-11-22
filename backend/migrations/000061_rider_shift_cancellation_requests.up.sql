-- ============================================================================
-- Migration 000061: Rider Shift Cancellation Requests with Admin Approval Flow
-- ============================================================================

-- 1. Update status column type and check constraint on rider_shift_bookings to support cancellation workflow
ALTER TABLE rider_shift_bookings ALTER COLUMN status TYPE VARCHAR(50);

DO $$
BEGIN
    ALTER TABLE rider_shift_bookings DROP CONSTRAINT IF EXISTS rider_shift_bookings_status_check;
    ALTER TABLE rider_shift_bookings ADD CONSTRAINT rider_shift_bookings_status_check
        CHECK (status IN ('booked', 'cancellation_requested', 'checked_in', 'completed', 'cancelled', 'cancellation_rejected'));
EXCEPTION
    WHEN OTHERS THEN NULL;
END $$;

-- 2. Add cancellation audit and review columns
ALTER TABLE rider_shift_bookings
    ADD COLUMN IF NOT EXISTS cancellation_reason TEXT,
    ADD COLUMN IF NOT EXISTS cancellation_requested_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS cancellation_reviewed_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS cancellation_reviewed_by UUID REFERENCES users(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS cancellation_admin_notes TEXT;

-- 3. Index for performant pending requests queries in admin portal
CREATE INDEX IF NOT EXISTS idx_rider_shift_bookings_cancellation
    ON rider_shift_bookings(status, cancellation_requested_at DESC);
