-- ============================================================================
-- Migration 000128: Verticals Admin Hardening (cancel_reason + composite indexes)
-- ============================================================================

ALTER TABLE service_bookings
    ADD COLUMN IF NOT EXISTS cancel_reason TEXT;

CREATE INDEX IF NOT EXISTS idx_service_bookings_vertical_status_created
    ON service_bookings (vertical, status, created_at DESC);

CREATE TABLE IF NOT EXISTS prescription_edit_logs (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id          UUID NOT NULL,
    merchant_id       UUID NOT NULL,
    edited_by_user_id UUID NOT NULL,
    edited_by_name    TEXT,
    action_type       TEXT NOT NULL DEFAULT 'edit_digital',
    old_text          TEXT,
    new_text          TEXT,
    reason            TEXT,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_prescription_edit_logs_created
    ON prescription_edit_logs (created_at DESC);
