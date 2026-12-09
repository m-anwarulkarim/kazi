-- 000141_core_entities_geo_isolation.up.sql
-- Adds country/zone/vertical/service scoping (+ lat/lng where missing) across every
-- core entity, with safe backfills from existing data. Nothing here removes or
-- renames a column, so every existing query keeps working unchanged.
BEGIN;

-- NOTE on ordering: `verticals`/`services` (000139) are empty until the seed
-- migration (000142) inserts them, so the service_id/vertical_id backfills below
-- are a best-effort first pass that will mostly no-op on a fresh database and
-- leave those columns NULL. 000142 re-runs the same backfills (guarded by
-- IS NULL, so safe to repeat) after seeding, which is what actually populates
-- them on a database that applies 000138..000142 in order.

-- ── merchants ───────────────────────────────────────────────────────────────
ALTER TABLE merchants
  ADD COLUMN IF NOT EXISTS vertical_id UUID REFERENCES verticals(id),
  ADD COLUMN IF NOT EXISTS service_id  UUID REFERENCES services(id),
  ADD COLUMN IF NOT EXISTS lat DOUBLE PRECISION,
  ADD COLUMN IF NOT EXISTS lng DOUBLE PRECISION;

UPDATE merchants
SET lat = ST_Y(location::geometry),
    lng = ST_X(location::geometry)
WHERE lat IS NULL OR lng IS NULL;

UPDATE merchants m
SET country_id = c.country_id
FROM cities c
WHERE m.city_id = c.id AND m.country_id IS NULL;

-- Direct slug match (as the merchant's business_type was historically set to the
-- matching business_types.slug).
UPDATE merchants m
SET service_id = s.id, vertical_id = s.vertical_id
FROM services s
WHERE s.slug = m.business_type AND m.service_id IS NULL;

-- A few business_types slugs predate the new services tree and don't match it
-- 1:1 (e.g. the "grocery_mart" / retail family) — map those explicitly so real
-- merchants aren't left unscoped.
UPDATE merchants m
SET service_id = s.id, vertical_id = s.vertical_id
FROM services s
WHERE m.service_id IS NULL
  AND s.slug = 'grocery'
  AND m.business_type IN ('grocery_mart', 'retail', 'super_store', 'pound_store', 'corner_shop');

CREATE INDEX IF NOT EXISTS idx_merchants_country_zone_status ON merchants(country_id, zone_id, status);
CREATE INDEX IF NOT EXISTS idx_merchants_country_vertical_service ON merchants(country_id, vertical_id, service_id, status);

-- Multi-service stores pivot (table created in 000139): seed each merchant's
-- existing primary service as `is_primary = true`, now that merchants.service_id
-- is populated above.
INSERT INTO merchant_services (merchant_id, service_id, is_primary)
SELECT m.id, m.service_id, true
FROM merchants m
WHERE m.service_id IS NOT NULL
ON CONFLICT (merchant_id, service_id) DO NOTHING;

-- ── drivers ─────────────────────────────────────────────────────────────────
UPDATE drivers d
SET country_id = c.id
FROM countries c
WHERE c.code = d.country_code AND d.country_id IS NULL;

CREATE INDEX IF NOT EXISTS idx_drivers_country_zone_status ON drivers(country_id, zone_id, status);

-- ── orders (partitioned by created_at; ADD COLUMN/CREATE INDEX on the parent
-- cascade to every existing and future partition automatically) ─────────────
ALTER TABLE orders
  ADD COLUMN IF NOT EXISTS country_id UUID REFERENCES countries(id),
  ADD COLUMN IF NOT EXISTS zone_id UUID REFERENCES zones(id),
  ADD COLUMN IF NOT EXISTS vertical_id UUID REFERENCES verticals(id),
  ADD COLUMN IF NOT EXISTS service_id UUID REFERENCES services(id),
  ADD COLUMN IF NOT EXISTS delivery_lat DOUBLE PRECISION,
  ADD COLUMN IF NOT EXISTS delivery_lng DOUBLE PRECISION;

UPDATE orders o
SET delivery_lat = ST_Y(delivery_location::geometry),
    delivery_lng = ST_X(delivery_location::geometry)
WHERE delivery_location IS NOT NULL AND (delivery_lat IS NULL OR delivery_lng IS NULL);

UPDATE orders o
SET country_id = m.country_id, zone_id = m.zone_id, vertical_id = m.vertical_id, service_id = m.service_id
FROM merchants m
WHERE o.merchant_id = m.id AND o.country_id IS NULL;

-- Fallback for any order whose merchant has no country_id yet: match by the
-- order's own legacy country_code.
UPDATE orders o
SET country_id = c.id
FROM countries c
WHERE c.code = o.country_code AND o.country_id IS NULL;

CREATE INDEX IF NOT EXISTS idx_orders_country_zone_status ON orders(country_id, zone_id, status, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_orders_country_vertical ON orders(country_id, vertical_id, created_at DESC);

-- ── users ───────────────────────────────────────────────────────────────────
ALTER TABLE users
  ADD COLUMN IF NOT EXISTS country_id UUID REFERENCES countries(id),
  ADD COLUMN IF NOT EXISTS zone_id UUID REFERENCES zones(id);

UPDATE users u
SET country_id = c.id
FROM countries c
WHERE c.code = u.country_code AND u.country_id IS NULL;

CREATE INDEX IF NOT EXISTS idx_users_country_zone ON users(country_id, zone_id);

-- ── user_addresses ──────────────────────────────────────────────────────────
ALTER TABLE user_addresses
  ADD COLUMN IF NOT EXISTS country_id UUID REFERENCES countries(id),
  ADD COLUMN IF NOT EXISTS zone_id UUID REFERENCES zones(id),
  ADD COLUMN IF NOT EXISTS lat DOUBLE PRECISION,
  ADD COLUMN IF NOT EXISTS lng DOUBLE PRECISION;

UPDATE user_addresses a
SET lat = ST_Y(location::geometry),
    lng = ST_X(location::geometry)
WHERE lat IS NULL OR lng IS NULL;

UPDATE user_addresses a
SET country_id = c.id
FROM countries c
WHERE c.code = a.country AND a.country_id IS NULL;

CREATE INDEX IF NOT EXISTS idx_user_addresses_country_zone ON user_addresses(country_id, zone_id);

-- ── banners ─────────────────────────────────────────────────────────────────
ALTER TABLE banners
  ADD COLUMN IF NOT EXISTS country_id UUID REFERENCES countries(id),
  ADD COLUMN IF NOT EXISTS zone_id UUID REFERENCES zones(id),
  ADD COLUMN IF NOT EXISTS vertical_id UUID REFERENCES verticals(id),
  ADD COLUMN IF NOT EXISTS service_id UUID REFERENCES services(id);

CREATE INDEX IF NOT EXISTS idx_banners_country_zone_pos ON banners(country_id, zone_id, position, is_active, sort_order);

-- ── campaigns ───────────────────────────────────────────────────────────────
ALTER TABLE campaigns
  ADD COLUMN IF NOT EXISTS country_id UUID REFERENCES countries(id),
  ADD COLUMN IF NOT EXISTS zone_id UUID REFERENCES zones(id),
  ADD COLUMN IF NOT EXISTS vertical_id UUID REFERENCES verticals(id),
  ADD COLUMN IF NOT EXISTS service_id UUID REFERENCES services(id);

CREATE INDEX IF NOT EXISTS idx_campaigns_country_zone_active ON campaigns(country_id, zone_id, is_active, starts_at, ends_at);

-- ── coupons ─────────────────────────────────────────────────────────────────
ALTER TABLE coupons
  ADD COLUMN IF NOT EXISTS country_id UUID REFERENCES countries(id),
  ADD COLUMN IF NOT EXISTS zone_id UUID REFERENCES zones(id),
  ADD COLUMN IF NOT EXISTS vertical_id UUID REFERENCES verticals(id),
  ADD COLUMN IF NOT EXISTS service_id UUID REFERENCES services(id);

CREATE INDEX IF NOT EXISTS idx_coupons_country_zone_active ON coupons(country_id, zone_id, is_active, starts_at, expires_at);

-- ── flash_sales ─────────────────────────────────────────────────────────────
ALTER TABLE flash_sales
  ADD COLUMN IF NOT EXISTS country_id UUID REFERENCES countries(id),
  ADD COLUMN IF NOT EXISTS zone_id UUID REFERENCES zones(id),
  ADD COLUMN IF NOT EXISTS vertical_id UUID REFERENCES verticals(id);

CREATE INDEX IF NOT EXISTS idx_flash_sales_country_zone_active ON flash_sales(country_id, zone_id, is_active, starts_at, ends_at);

-- ── merchant_promotions ─────────────────────────────────────────────────────
ALTER TABLE merchant_promotions
  ADD COLUMN IF NOT EXISTS country_id UUID REFERENCES countries(id),
  ADD COLUMN IF NOT EXISTS zone_id UUID REFERENCES zones(id),
  ADD COLUMN IF NOT EXISTS vertical_id UUID REFERENCES verticals(id);

UPDATE merchant_promotions mp
SET country_id = m.country_id, zone_id = m.zone_id, vertical_id = m.vertical_id
FROM merchants m
WHERE mp.merchant_id = m.id AND mp.country_id IS NULL;

CREATE INDEX IF NOT EXISTS idx_merchant_promotions_country_zone_active ON merchant_promotions(country_id, zone_id, is_active, starts_at, ends_at);

COMMIT;
