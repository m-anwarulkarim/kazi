-- Return points: designated locations where drivers should return after delivery.
CREATE TABLE IF NOT EXISTS return_points (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    zone_id     UUID NOT NULL REFERENCES zones(id) ON DELETE CASCADE,
    name        VARCHAR(100) NOT NULL,
    name_bn     VARCHAR(100),
    lat         DOUBLE PRECISION NOT NULL,
    lng         DOUBLE PRECISION NOT NULL,
    location    GEOGRAPHY(Point, 4326),
    capacity    INT NOT NULL DEFAULT 5,
    is_active   BOOLEAN NOT NULL DEFAULT true,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_return_points_zone ON return_points(zone_id) WHERE is_active;
CREATE INDEX idx_return_points_geo ON return_points USING gist(location);

CREATE TABLE IF NOT EXISTS driver_return_assignments (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    driver_id       UUID NOT NULL REFERENCES drivers(id) ON DELETE CASCADE,
    return_point_id UUID NOT NULL REFERENCES return_points(id) ON DELETE CASCADE,
    status          VARCHAR(20) NOT NULL DEFAULT 'assigned',
    assigned_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    arrived_at      TIMESTAMPTZ,
    departed_at     TIMESTAMPTZ
);

CREATE INDEX idx_driver_return_assign_driver ON driver_return_assignments(driver_id)
    WHERE status IN ('assigned','en_route','arrived');
CREATE INDEX idx_driver_return_assign_point ON driver_return_assignments(return_point_id)
    WHERE status IN ('assigned','en_route','arrived');
