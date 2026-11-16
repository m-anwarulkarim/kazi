-- ============================================================================
-- Migration 000010: Notifications (4 tables)
-- ============================================================================

-- 1. notifications (partitioned by month)
CREATE TABLE notifications (
    id              UUID NOT NULL DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    type            VARCHAR(30) NOT NULL,
    title           VARCHAR(200) NOT NULL,
    body            TEXT NOT NULL,
    data            JSONB,
    channel         VARCHAR(20) CHECK (channel IN ('push','sms','email','whatsapp','in_app')),
    is_read         BOOLEAN DEFAULT false,
    read_at         TIMESTAMPTZ,
    sent_at         TIMESTAMPTZ,
    created_at      TIMESTAMPTZ DEFAULT now(),

    PRIMARY KEY (id, created_at)
) PARTITION BY RANGE (created_at);

CREATE TABLE notifications_y2026m11 PARTITION OF notifications
    FOR VALUES FROM ('2026-11-01') TO ('2026-12-01');
CREATE TABLE notifications_y2026m12 PARTITION OF notifications
    FOR VALUES FROM ('2026-12-01') TO ('2027-01-01');
CREATE TABLE notifications_y2027m01 PARTITION OF notifications
    FOR VALUES FROM ('2027-01-01') TO ('2027-02-01');

CREATE INDEX idx_notifications_user_id ON notifications(user_id);
CREATE INDEX idx_notifications_is_read ON notifications(is_read);
CREATE INDEX idx_notifications_type ON notifications(type);
CREATE INDEX idx_notifications_created_at ON notifications USING BRIN(created_at);

-- 2. notification_templates
CREATE TABLE notification_templates (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    slug            VARCHAR(100) UNIQUE NOT NULL,
    title_template  TEXT NOT NULL,
    body_template   TEXT NOT NULL,
    channels        VARCHAR(20)[],
    is_active       BOOLEAN DEFAULT true,
    created_at      TIMESTAMPTZ DEFAULT now()
);

-- 3. notification_preferences
CREATE TABLE notification_preferences (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id             UUID UNIQUE NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    push_enabled        BOOLEAN DEFAULT true,
    sms_enabled         BOOLEAN DEFAULT true,
    email_enabled       BOOLEAN DEFAULT true,
    whatsapp_enabled    BOOLEAN DEFAULT false,
    quiet_hours         JSONB,
    disabled_types      VARCHAR[],
    updated_at          TIMESTAMPTZ DEFAULT now()
);

-- 4. push_tokens
CREATE TABLE push_tokens (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token           TEXT NOT NULL,
    platform        VARCHAR(10) CHECK (platform IN ('ios','android','web')),
    is_active       BOOLEAN DEFAULT true,
    created_at      TIMESTAMPTZ DEFAULT now(),
    updated_at      TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_push_tokens_user_id ON push_tokens(user_id);
