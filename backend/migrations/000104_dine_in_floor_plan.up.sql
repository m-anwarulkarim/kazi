-- Dine-in floor plans: areas, tables, decorative objects, joinable table
-- combinations, per-merchant booking rules, and real table links on reservations.

CREATE TABLE IF NOT EXISTS floor_areas (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id    UUID NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
    name           VARCHAR(60) NOT NULL,
    name_bn        VARCHAR(60),
    sort_order     INTEGER NOT NULL DEFAULT 0,
    grid_cols      INTEGER NOT NULL DEFAULT 24 CHECK (grid_cols BETWEEN 6 AND 80),
    grid_rows      INTEGER NOT NULL DEFAULT 16 CHECK (grid_rows BETWEEN 6 AND 80),
    is_reservable  BOOLEAN NOT NULL DEFAULT TRUE,
    is_active      BOOLEAN NOT NULL DEFAULT TRUE,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_floor_areas_merchant ON floor_areas(merchant_id, sort_order);

CREATE TABLE IF NOT EXISTS dining_tables (
    id                   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id          UUID NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
    area_id              UUID NOT NULL REFERENCES floor_areas(id) ON DELETE CASCADE,
    code                 VARCHAR(20) NOT NULL,
    shape                VARCHAR(12) NOT NULL DEFAULT 'square'
                         CHECK (shape IN ('round', 'square', 'rect', 'booth', 'bar')),
    min_capacity         INTEGER NOT NULL DEFAULT 1 CHECK (min_capacity >= 1),
    max_capacity         INTEGER NOT NULL DEFAULT 4 CHECK (max_capacity BETWEEN 1 AND 40),
    x                    INTEGER NOT NULL DEFAULT 0 CHECK (x >= 0),
    y                    INTEGER NOT NULL DEFAULT 0 CHECK (y >= 0),
    w                    INTEGER NOT NULL DEFAULT 2 CHECK (w BETWEEN 1 AND 20),
    h                    INTEGER NOT NULL DEFAULT 2 CHECK (h BETWEEN 1 AND 20),
    rotation             SMALLINT NOT NULL DEFAULT 0 CHECK (rotation IN (0, 90, 180, 270)),
    features             TEXT[] NOT NULL DEFAULT '{}',
    is_reservable        BOOLEAN NOT NULL DEFAULT TRUE,
    is_active            BOOLEAN NOT NULL DEFAULT TRUE,
    -- live service state (set by host/staff from the live floor view)
    live_status          VARCHAR(12) NOT NULL DEFAULT 'free'
                         CHECK (live_status IN ('free', 'seated', 'ordered', 'bill', 'cleaning')),
    live_since           TIMESTAMPTZ,
    live_party_size      INTEGER,
    live_reservation_id  UUID REFERENCES table_reservations(id) ON DELETE SET NULL,
    created_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT chk_dining_tables_capacity CHECK (max_capacity >= min_capacity)
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_dining_tables_code ON dining_tables(merchant_id, lower(code));
CREATE INDEX IF NOT EXISTS idx_dining_tables_area ON dining_tables(area_id);

CREATE TABLE IF NOT EXISTS floor_objects (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id  UUID NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
    area_id      UUID NOT NULL REFERENCES floor_areas(id) ON DELETE CASCADE,
    kind         VARCHAR(16) NOT NULL
                 CHECK (kind IN ('door', 'window', 'toilet', 'kitchen', 'counter', 'bar',
                                 'pillar', 'wall', 'plant', 'stairs', 'cashier', 'label')),
    label        VARCHAR(40),
    x            INTEGER NOT NULL DEFAULT 0 CHECK (x >= 0),
    y            INTEGER NOT NULL DEFAULT 0 CHECK (y >= 0),
    w            INTEGER NOT NULL DEFAULT 1 CHECK (w BETWEEN 1 AND 80),
    h            INTEGER NOT NULL DEFAULT 1 CHECK (h BETWEEN 1 AND 80),
    rotation     SMALLINT NOT NULL DEFAULT 0 CHECK (rotation IN (0, 90, 180, 270)),
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_floor_objects_area ON floor_objects(area_id);

CREATE TABLE IF NOT EXISTS table_combinations (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id   UUID NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
    table_ids     UUID[] NOT NULL CHECK (cardinality(table_ids) BETWEEN 2 AND 6),
    min_capacity  INTEGER NOT NULL DEFAULT 1 CHECK (min_capacity >= 1),
    max_capacity  INTEGER NOT NULL CHECK (max_capacity BETWEEN 2 AND 80),
    is_active     BOOLEAN NOT NULL DEFAULT TRUE,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_table_combos_merchant ON table_combinations(merchant_id);

CREATE TABLE IF NOT EXISTS merchant_booking_settings (
    merchant_id          UUID PRIMARY KEY REFERENCES merchants(id) ON DELETE CASCADE,
    enabled              BOOLEAN NOT NULL DEFAULT TRUE,
    timezone             VARCHAR(50) NOT NULL DEFAULT 'Asia/Dhaka',
    slot_interval_min    INTEGER NOT NULL DEFAULT 15 CHECK (slot_interval_min IN (10, 15, 20, 30, 60)),
    turn_times           JSONB NOT NULL DEFAULT '{"2":60,"4":75,"6":90,"8":105,"default":120}',
    buffer_min           INTEGER NOT NULL DEFAULT 10 CHECK (buffer_min BETWEEN 0 AND 60),
    max_covers_per_slot  INTEGER CHECK (max_covers_per_slot IS NULL OR max_covers_per_slot > 0),
    min_lead_min         INTEGER NOT NULL DEFAULT 30 CHECK (min_lead_min BETWEEN 0 AND 1440),
    max_advance_days     INTEGER NOT NULL DEFAULT 30 CHECK (max_advance_days BETWEEN 1 AND 365),
    hold_no_show_min     INTEGER NOT NULL DEFAULT 15 CHECK (hold_no_show_min BETWEEN 0 AND 120),
    max_party_size       INTEGER NOT NULL DEFAULT 20 CHECK (max_party_size BETWEEN 1 AND 80),
    allow_table_choice   BOOLEAN NOT NULL DEFAULT FALSE,
    auto_confirm         BOOLEAN NOT NULL DEFAULT FALSE,
    service_hours        JSONB NOT NULL DEFAULT
        '{"mon":[{"open":"11:00","close":"23:00"}],"tue":[{"open":"11:00","close":"23:00"}],"wed":[{"open":"11:00","close":"23:00"}],"thu":[{"open":"11:00","close":"23:00"}],"fri":[{"open":"11:00","close":"23:00"}],"sat":[{"open":"11:00","close":"23:00"}],"sun":[{"open":"11:00","close":"23:00"}]}',
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT now()
);

ALTER TABLE table_reservations ADD COLUMN IF NOT EXISTS table_ids          UUID[] NOT NULL DEFAULT '{}';
ALTER TABLE table_reservations ADD COLUMN IF NOT EXISTS area_id            UUID REFERENCES floor_areas(id) ON DELETE SET NULL;
ALTER TABLE table_reservations ADD COLUMN IF NOT EXISTS duration_min       INTEGER NOT NULL DEFAULT 90;
ALTER TABLE table_reservations ADD COLUMN IF NOT EXISTS seating_preference VARCHAR(20);
ALTER TABLE table_reservations ADD COLUMN IF NOT EXISTS seated_at          TIMESTAMPTZ;

ALTER TABLE table_reservations DROP CONSTRAINT IF EXISTS table_reservations_status_check;
ALTER TABLE table_reservations ADD CONSTRAINT table_reservations_status_check
    CHECK (status IN ('pending', 'confirmed', 'seated', 'completed', 'cancelled', 'no_show'));

CREATE INDEX IF NOT EXISTS idx_table_res_tables ON table_reservations USING GIN (table_ids);
