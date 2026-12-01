-- Emergency contact fields on users table
ALTER TABLE users ADD COLUMN IF NOT EXISTS emergency_contact_name VARCHAR(255);
ALTER TABLE users ADD COLUMN IF NOT EXISTS emergency_contact_phone VARCHAR(20);

-- Customer SOS events (mirrors driver_sos_events pattern)
CREATE TABLE IF NOT EXISTS customer_sos_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    order_id UUID REFERENCES orders(id) ON DELETE SET NULL,
    latitude DOUBLE PRECISION,
    longitude DOUBLE PRECISION,
    location GEOGRAPHY(POINT, 4326),
    sos_type VARCHAR(50) NOT NULL DEFAULT 'emergency',
    description TEXT,
    status VARCHAR(20) NOT NULL DEFAULT 'active',
    acknowledged_by UUID REFERENCES users(id),
    acknowledged_at TIMESTAMPTZ,
    resolved_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_customer_sos_user ON customer_sos_events(user_id);
CREATE INDEX IF NOT EXISTS idx_customer_sos_active ON customer_sos_events(status) WHERE status = 'active';
CREATE INDEX IF NOT EXISTS idx_customer_sos_order ON customer_sos_events(order_id) WHERE order_id IS NOT NULL;
