-- ============================================================================
-- Migration 000073: Emergency Order Handover & Proximity Relay
-- ============================================================================

CREATE TABLE IF NOT EXISTS emergency_order_handovers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id UUID NOT NULL, -- orders is partitioned (composite PK id,created_at); no FK possible, see ai_order_audit for precedent
    from_driver_id UUID NOT NULL REFERENCES drivers(id) ON DELETE CASCADE,
    to_driver_id UUID REFERENCES drivers(id) ON DELETE SET NULL,
    transfer_pin VARCHAR(10) NOT NULL,
    reason VARCHAR(50) NOT NULL,
    notes TEXT,
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    handover_type VARCHAR(20) NOT NULL DEFAULT 'spot',
    latitude NUMERIC(10, 7) NOT NULL,
    longitude NUMERIC(10, 7) NOT NULL,
    rescue_bonus_amount BIGINT NOT NULL DEFAULT 2000,
    expires_at TIMESTAMPTZ NOT NULL,
    claimed_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_eoh_status ON emergency_order_handovers(status);
CREATE INDEX IF NOT EXISTS idx_eoh_order_id ON emergency_order_handovers(order_id);
CREATE INDEX IF NOT EXISTS idx_eoh_from_driver ON emergency_order_handovers(from_driver_id);
CREATE INDEX IF NOT EXISTS idx_eoh_to_driver ON emergency_order_handovers(to_driver_id);
CREATE INDEX IF NOT EXISTS idx_eoh_transfer_pin ON emergency_order_handovers(transfer_pin);
CREATE INDEX IF NOT EXISTS idx_eoh_expires_at ON emergency_order_handovers(expires_at);
CREATE INDEX IF NOT EXISTS idx_eoh_created_at ON emergency_order_handovers(created_at DESC);
