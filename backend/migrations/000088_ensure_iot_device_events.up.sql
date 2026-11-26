CREATE TABLE IF NOT EXISTS iot_device_events (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL,
    device_type     VARCHAR(30) NOT NULL,
    device_id       VARCHAR(100) NOT NULL,
    event_type      VARCHAR(30) NOT NULL,
    payload         JSONB NOT NULL DEFAULT '{}',
    action_taken    VARCHAR(30),
    order_id        UUID,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_iot_user ON iot_device_events(user_id);
CREATE INDEX IF NOT EXISTS idx_iot_device ON iot_device_events(device_id, device_type);
CREATE INDEX IF NOT EXISTS idx_iot_created ON iot_device_events(created_at DESC);
