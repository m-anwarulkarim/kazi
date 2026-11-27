-- Dispatch offers are primarily stored in Redis for real-time TTL handling.
-- This table is an audit log so we can track acceptance rates, response times,
-- and debug dispatch issues. It is written to AFTER the Redis flow completes.

CREATE TABLE IF NOT EXISTS dispatch_offer_logs (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id    UUID NOT NULL REFERENCES orders(id),
    driver_id   UUID NOT NULL REFERENCES drivers(id),
    status      VARCHAR(20) NOT NULL DEFAULT 'pending',  -- pending, accepted, declined, expired
    score       DOUBLE PRECISION NOT NULL DEFAULT 0,
    distance_km DOUBLE PRECISION NOT NULL DEFAULT 0,
    attempt     INT NOT NULL DEFAULT 1,
    offered_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at  TIMESTAMPTZ NOT NULL,
    responded_at TIMESTAMPTZ,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_dispatch_offer_logs_order  ON dispatch_offer_logs(order_id);
CREATE INDEX idx_dispatch_offer_logs_driver ON dispatch_offer_logs(driver_id);
CREATE INDEX idx_dispatch_offer_logs_status ON dispatch_offer_logs(status) WHERE status = 'pending';
