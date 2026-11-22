-- Migration 000064: Delivery Time Extension and Customer Arrival Alert System

ALTER TABLE orders 
    ADD COLUMN IF NOT EXISTS eta_extended_minutes INTEGER DEFAULT 0,
    ADD COLUMN IF NOT EXISTS eta_extension_reason TEXT,
    ADD COLUMN IF NOT EXISTS admin_eta_override TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS arrival_alert_minutes INTEGER DEFAULT 5,
    ADD COLUMN IF NOT EXISTS arrival_alert_sent_at TIMESTAMPTZ;

CREATE TABLE IF NOT EXISTS order_time_extensions (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id                UUID NOT NULL,
    driver_id               UUID REFERENCES drivers(id) ON DELETE SET NULL,
    extra_minutes           INTEGER NOT NULL CHECK (extra_minutes > 0 AND extra_minutes <= 60),
    reason                  TEXT NOT NULL,
    status                  VARCHAR(30) NOT NULL DEFAULT 'auto_applied'
                            CHECK (status IN ('auto_applied', 'admin_adjusted', 'admin_reverted')),
    previous_eta_minutes    INTEGER,
    new_eta_minutes         INTEGER,
    admin_id                UUID REFERENCES users(id) ON DELETE SET NULL,
    admin_notes             TEXT,
    created_at              TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_order_time_ext_order ON order_time_extensions(order_id);
CREATE INDEX IF NOT EXISTS idx_order_time_ext_driver ON order_time_extensions(driver_id);
CREATE INDEX IF NOT EXISTS idx_order_time_ext_created ON order_time_extensions(created_at DESC);

-- Default system settings
INSERT INTO system_settings (key, value, description, created_at, updated_at)
VALUES 
    ('logistics.default_arrival_alert_minutes', '5', 'Default minutes before arrival to trigger customer notification', now(), now()),
    ('logistics.max_eta_extension_minutes', '30', 'Max delivery time extension minutes a rider can auto-apply per order', now(), now())
ON CONFLICT (key) DO NOTHING;
