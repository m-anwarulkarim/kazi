-- Phase 1 & 2: User Taste Profile, Search-Intent Tracking & Smart Contextual Notifications

CREATE TABLE IF NOT EXISTS user_behavior_events (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id      UUID REFERENCES users(id) ON DELETE CASCADE,
    session_key  VARCHAR(120),
    event_type   VARCHAR(30) NOT NULL CHECK (event_type IN ('search', 'view_restaurant', 'view_item', 'add_to_cart', 'order', 'cuisine_click')),
    query_text   TEXT,
    cuisine_tag  VARCHAR(80),
    merchant_id  UUID,
    product_id   UUID,
    metadata     JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_ube_user_created ON user_behavior_events (user_id, created_at DESC) WHERE user_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_ube_session_created ON user_behavior_events (session_key, created_at DESC) WHERE session_key IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_ube_event_type_created ON user_behavior_events (event_type, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_ube_cuisine_tag ON user_behavior_events (cuisine_tag) WHERE cuisine_tag IS NOT NULL;

CREATE TABLE IF NOT EXISTS user_taste_profiles (
    user_id            UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    preferred_cuisines TEXT[] NOT NULL DEFAULT '{}',
    cuisine_scores     JSONB NOT NULL DEFAULT '{}'::jsonb,
    top_search_terms   TEXT[] NOT NULL DEFAULT '{}',
    last_lat           DOUBLE PRECISION,
    last_lng           DOUBLE PRECISION,
    last_area_name     VARCHAR(160),
    smart_notif_opt_in BOOLEAN NOT NULL DEFAULT TRUE,
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS smart_notification_logs (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    trigger_type    VARCHAR(40) NOT NULL,
    matched_food    VARCHAR(120),
    weather_summary VARCHAR(160),
    title           TEXT NOT NULL,
    body            TEXT NOT NULL,
    notification_id UUID,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_snl_user_created ON smart_notification_logs (user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_snl_trigger_created ON smart_notification_logs (trigger_type, created_at DESC);
