-- Dispatchers: people who may use the dispatch board for their own zones without being admins.
CREATE TABLE IF NOT EXISTS dispatch_staff (
    user_id     UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    access      VARCHAR(5) NOT NULL DEFAULT 'read' CHECK (access IN ('read', 'write')),
    active      BOOLEAN NOT NULL DEFAULT true,
    created_by  UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- A dispatcher with no zones sees nothing.
CREATE TABLE IF NOT EXISTS dispatch_staff_zones (
    user_id  UUID NOT NULL REFERENCES dispatch_staff(user_id) ON DELETE CASCADE,
    zone_id  UUID NOT NULL REFERENCES zones(id) ON DELETE CASCADE,
    PRIMARY KEY (user_id, zone_id)
);
