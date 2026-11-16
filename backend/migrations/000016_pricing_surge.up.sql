-- ============================================================================
-- Migration 000016: Pricing & Surge (2 tables)
-- ============================================================================

-- 1. pricing_rules
CREATE TABLE pricing_rules (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    city_id             UUID REFERENCES cities(id),
    service_type        VARCHAR(30),
    base_fee            BIGINT,
    per_km_fee          BIGINT,
    per_min_fee         BIGINT,
    min_fee             BIGINT,
    max_fee             BIGINT,
    surge_multiplier    NUMERIC(3,1) DEFAULT 1.0,
    rain_surge          NUMERIC(3,1) DEFAULT 1.0,
    peak_surge          NUMERIC(3,1) DEFAULT 1.0,
    is_active           BOOLEAN DEFAULT true,
    created_at          TIMESTAMPTZ DEFAULT now(),
    updated_at          TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_pricing_rules_city_id ON pricing_rules(city_id);
CREATE INDEX idx_pricing_rules_service_type ON pricing_rules(service_type);

-- 2. surge_zones
CREATE TABLE surge_zones (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    zone_id         UUID NOT NULL REFERENCES zones(id),
    multiplier      NUMERIC(3,1) NOT NULL,
    reason          VARCHAR(30),
    starts_at       TIMESTAMPTZ NOT NULL,
    ends_at         TIMESTAMPTZ,
    created_at      TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_surge_zones_zone_id ON surge_zones(zone_id);
CREATE INDEX idx_surge_zones_starts_at ON surge_zones(starts_at);
