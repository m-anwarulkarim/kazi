-- Driver preferred areas: riders can mark zones they prefer to work in.
-- Used by dispatch engine to give priority to drivers near their preferred area.
CREATE TABLE IF NOT EXISTS driver_preferred_areas (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    driver_id   UUID NOT NULL REFERENCES drivers(id) ON DELETE CASCADE,
    zone_id     UUID REFERENCES zones(id) ON DELETE SET NULL,
    label       VARCHAR(100),
    center_lat  DOUBLE PRECISION NOT NULL,
    center_lng  DOUBLE PRECISION NOT NULL,
    radius_km   DOUBLE PRECISION NOT NULL DEFAULT 3.0,
    priority    INT NOT NULL DEFAULT 1,
    is_active   BOOLEAN NOT NULL DEFAULT true,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_driver_preferred_areas_driver ON driver_preferred_areas(driver_id) WHERE is_active;
