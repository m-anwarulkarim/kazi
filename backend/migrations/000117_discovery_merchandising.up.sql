-- 000117_discovery_merchandising.up.sql
-- Admin merchandising pins, visibility/badge toggles, and view event tracking
-- for Trending (24-48h) vs Popular (All-Time), Admin-only Premium Picks,
-- Global Favourite Brands, and Activity-driven Recommended for you.

CREATE TABLE IF NOT EXISTS discovery_section_pins (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    section_key VARCHAR(64) NOT NULL,
    item_type   VARCHAR(20) NOT NULL, -- 'product' | 'merchant'
    item_id     UUID NOT NULL,
    position    INT NOT NULL DEFAULT 1,
    is_active   BOOLEAN NOT NULL DEFAULT true,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (section_key, item_type, item_id)
);

CREATE INDEX IF NOT EXISTS idx_dsp_section_pos
    ON discovery_section_pins (section_key, is_active, position);

CREATE TABLE IF NOT EXISTS discovery_settings (
    key        VARCHAR(64) PRIMARY KEY,
    value      TEXT NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO discovery_settings (key, value) VALUES
    ('show_sold_badge',         'true'),
    ('show_views_badge',        'true'),
    ('enable_recommended',      'true'),
    ('enable_premium_picks',    'true'),
    ('enable_top_trending',     'true'),
    ('enable_popular',          'true'),
    ('enable_favourite_brands', 'true'),
    ('trending_window_hours',   '48')
ON CONFLICT (key) DO NOTHING;

CREATE TABLE IF NOT EXISTS discovery_view_events (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    target_type VARCHAR(20) NOT NULL, -- 'product' | 'merchant'
    target_id   UUID NOT NULL,
    user_id     UUID,
    session_key VARCHAR(120),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_dve_target_time
    ON discovery_view_events (target_type, target_id, created_at DESC);
