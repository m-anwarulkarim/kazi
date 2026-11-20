CREATE TABLE IF NOT EXISTS rider_cash_deposit_requests (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    driver_id      UUID NOT NULL,
    amount         BIGINT NOT NULL CHECK (amount > 0),
    received_amount BIGINT CHECK (received_amount IS NULL OR received_amount > 0),
    method         VARCHAR(30) NOT NULL,
    reference      VARCHAR(120) NOT NULL,
    status         VARCHAR(20) NOT NULL DEFAULT 'pending'
                   CHECK (status IN ('pending','confirmed','rejected','cancelled')),
    admin_note     TEXT,
    confirmed_by   UUID,
    confirmed_at   TIMESTAMPTZ,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_rcdr_driver_status ON rider_cash_deposit_requests (driver_id, status, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_rcdr_status_created ON rider_cash_deposit_requests (status, created_at DESC);

-- One live (pending/confirmed) request per payment reference, so a receipt cannot be claimed twice.
CREATE UNIQUE INDEX IF NOT EXISTS uq_rcdr_method_reference
    ON rider_cash_deposit_requests (method, lower(reference))
    WHERE status IN ('pending','confirmed');
