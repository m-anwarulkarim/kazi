-- ============================================================================
-- Migration 000003: Geo & Service Zones (4 tables)
-- ============================================================================

-- 1. countries
CREATE TABLE countries (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code            VARCHAR(3) UNIQUE NOT NULL,
    name            VARCHAR(100) NOT NULL,
    currency        VARCHAR(3) NOT NULL,
    default_locale  VARCHAR(10),
    timezone        VARCHAR(50),
    is_active       BOOLEAN DEFAULT false,
    config          JSONB,
    created_at      TIMESTAMPTZ DEFAULT now()
);

-- 2. cities
CREATE TABLE cities (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    country_id      UUID NOT NULL REFERENCES countries(id) ON DELETE CASCADE,
    name            VARCHAR(100) NOT NULL,
    slug            VARCHAR(100) UNIQUE NOT NULL,
    boundary        GEOGRAPHY(Polygon, 4326),
    timezone        VARCHAR(50),
    is_active       BOOLEAN DEFAULT false,
    launch_date     DATE,
    config          JSONB,
    created_at      TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_cities_country_id ON cities(country_id);
CREATE INDEX idx_cities_boundary ON cities USING GIST(boundary);
CREATE INDEX idx_cities_is_active ON cities(is_active);

-- 3. zones
CREATE TABLE zones (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    city_id         UUID NOT NULL REFERENCES cities(id) ON DELETE CASCADE,
    name            VARCHAR(100) NOT NULL,
    type            VARCHAR(20) CHECK (type IN ('district','area','micro_zone','delivery_hex')),
    boundary        GEOGRAPHY(Polygon, 4326) NOT NULL,
    parent_zone_id  UUID REFERENCES zones(id),
    is_active       BOOLEAN DEFAULT true,
    config          JSONB,
    created_at      TIMESTAMPTZ DEFAULT now(),
    updated_at      TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_zones_city_id ON zones(city_id);
CREATE INDEX idx_zones_boundary ON zones USING GIST(boundary);
CREATE INDEX idx_zones_type ON zones(type);
CREATE INDEX idx_zones_parent ON zones(parent_zone_id);

-- 4. service_areas
CREATE TABLE service_areas (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    zone_id                 UUID NOT NULL REFERENCES zones(id) ON DELETE CASCADE,
    service_type            VARCHAR(30) CHECK (service_type IN ('food','grocery','pharmacy','fashion','electronics','ride','parcel','home_service')),
    is_active               BOOLEAN DEFAULT true,
    max_delivery_radius_km  NUMERIC(5,2),
    min_order_amount        BIGINT,
    delivery_fee_config     JSONB,
    created_at              TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_service_areas_zone_id ON service_areas(zone_id);
CREATE INDEX idx_service_areas_service_type ON service_areas(service_type);
