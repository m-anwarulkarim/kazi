CREATE TABLE IF NOT EXISTS delivery_incidents (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id        UUID REFERENCES orders(id) ON DELETE SET NULL,
    driver_id       UUID NOT NULL REFERENCES drivers(id) ON DELETE CASCADE,
    type            VARCHAR(30) NOT NULL,
    severity        VARCHAR(10) NOT NULL DEFAULT 'medium',
    description     TEXT,
    lat             DOUBLE PRECISION,
    lng             DOUBLE PRECISION,
    photos          JSONB DEFAULT '[]',
    status          VARCHAR(20) NOT NULL DEFAULT 'reported',
    resolution      TEXT,
    resolved_by     UUID REFERENCES users(id),
    resolved_at     TIMESTAMPTZ,
    reassigned_to   UUID REFERENCES drivers(id),
    insurance_claim BOOLEAN NOT NULL DEFAULT false,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_delivery_incidents_driver ON delivery_incidents(driver_id);
CREATE INDEX idx_delivery_incidents_order ON delivery_incidents(order_id) WHERE order_id IS NOT NULL;
CREATE INDEX idx_delivery_incidents_status ON delivery_incidents(status) WHERE status NOT IN ('resolved');
