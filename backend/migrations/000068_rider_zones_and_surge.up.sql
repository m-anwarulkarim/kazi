-- ============================================================================
-- Migration 000068: Rider Zone Assignment + Surge-Assist
-- Lets admins restrict a rider to one or more existing `zones`, grant
-- per-rider zone-restriction overrides, and auto/manually relax a zone's
-- restriction when it is overloaded ("surge-assist"). Logs violations for
-- review. See migrations/000003_geo_zones.up.sql for the `zones` table.
-- ============================================================================

-- 1. driver_zones: many-to-many — which zones a rider is allowed to work in.
-- A rider with no rows here is unrestricted (opt-in feature, doesn't break
-- existing riders).
CREATE TABLE driver_zones (
    driver_id   UUID NOT NULL REFERENCES drivers(id) ON DELETE CASCADE,
    zone_id     UUID NOT NULL REFERENCES zones(id) ON DELETE CASCADE,
    created_at  TIMESTAMPTZ DEFAULT now(),
    PRIMARY KEY (driver_id, zone_id)
);

CREATE INDEX idx_driver_zones_driver_id ON driver_zones(driver_id);
CREATE INDEX idx_driver_zones_zone_id ON driver_zones(zone_id);

-- 2. driver_zone_overrides: per-rider exception to zone restriction.
-- zone_id NULL = no restriction at all for this rider while the override is
-- active. valid_until NULL = permanent until revoked.
CREATE TABLE driver_zone_overrides (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    driver_id       UUID NOT NULL REFERENCES drivers(id) ON DELETE CASCADE,
    zone_id         UUID REFERENCES zones(id) ON DELETE CASCADE,
    reason          TEXT,
    granted_by      UUID REFERENCES users(id),
    valid_until     TIMESTAMPTZ,
    revoked_at      TIMESTAMPTZ,
    created_at      TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_driver_zone_overrides_driver_id ON driver_zone_overrides(driver_id);
CREATE INDEX idx_driver_zone_overrides_active ON driver_zone_overrides(driver_id) WHERE revoked_at IS NULL;

-- 3. zone_surge_state: one row per zone currently (or previously) in surge-assist.
-- activated_by = 'system' for automatic activation, or the admin user's UUID
-- (as text) for a manual declare. expires_at NULL = no auto-expiry (manual
-- surges left running until an admin turns them off); automatic activations
-- always set a bounded expires_at.
CREATE TABLE zone_surge_state (
    zone_id         UUID PRIMARY KEY REFERENCES zones(id) ON DELETE CASCADE,
    is_active       BOOLEAN DEFAULT false,
    activated_by    TEXT,
    reason          TEXT,
    activated_at    TIMESTAMPTZ,
    expires_at      TIMESTAMPTZ,
    updated_at      TIMESTAMPTZ DEFAULT now()
);

-- 4. driver_zone_violations: ledger of riders found outside every assigned
-- zone with no active override and no active surge-assist for their position.
CREATE TABLE driver_zone_violations (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    driver_id               UUID NOT NULL REFERENCES drivers(id) ON DELETE CASCADE,
    lat                     DOUBLE PRECISION NOT NULL,
    lng                     DOUBLE PRECISION NOT NULL,
    nearest_zone_id         UUID REFERENCES zones(id),
    distance_km_outside     NUMERIC(6,2),
    detected_at             TIMESTAMPTZ DEFAULT now(),
    reviewed                BOOLEAN DEFAULT false,
    reviewed_by             UUID REFERENCES users(id),
    review_note             TEXT
);

CREATE INDEX idx_driver_zone_violations_driver_id ON driver_zone_violations(driver_id);
CREATE INDEX idx_driver_zone_violations_detected_at ON driver_zone_violations(detected_at);

-- 5. Global automation toggle (reuses the existing generic system_settings
-- key/value store — see migrations/000025_platform_ops.up.sql and
-- migrations/000032_stability_partitions_ai_audit.up.sql for setting_group).
-- When 'true', an overloaded zone auto-activates surge-assist. When 'false',
-- admins are notified instead and must declare surge manually.
INSERT INTO system_settings (key, value, setting_group, description)
VALUES (
    'dispatch.zone_surge_automation_enabled',
    'false',
    'dispatch',
    'When true, zone surge-assist activates automatically when a zone is overloaded; when false, admins are notified instead and must declare surge manually.'
)
ON CONFLICT (key) DO NOTHING;
