-- 000138_country_zone_foundation.up.sql
-- Foundation for the unified multi-vendor, multi-country, location-based schema.
-- Additive and backward-compatible: legacy columns (countries.currency, etc.) are kept
-- and kept in sync; nothing here can break an existing query.
BEGIN;

-- ── countries ───────────────────────────────────────────────────────────────
ALTER TABLE countries
  ADD COLUMN IF NOT EXISTS currency_code  VARCHAR(3),
  ADD COLUMN IF NOT EXISTS currency_symbol VARCHAR(10) NOT NULL DEFAULT '',
  ADD COLUMN IF NOT EXISTS phone_code     VARCHAR(10) NOT NULL DEFAULT '',
  ADD COLUMN IF NOT EXISTS distance_unit  VARCHAR(10) NOT NULL DEFAULT 'km',
  ADD COLUMN IF NOT EXISTS tax_rules      JSONB NOT NULL DEFAULT '{}'::jsonb,
  ADD COLUMN IF NOT EXISTS default_lat    DOUBLE PRECISION,
  ADD COLUMN IF NOT EXISTS default_lng    DOUBLE PRECISION,
  ADD COLUMN IF NOT EXISTS updated_at     TIMESTAMPTZ NOT NULL DEFAULT now();

-- Backfill the new canonical currency_code from the legacy currency column, then
-- lock it down. Every existing row has a non-null `currency`, so this is safe.
UPDATE countries SET currency_code = currency WHERE currency_code IS NULL;
ALTER TABLE countries ALTER COLUMN currency_code SET NOT NULL;

-- Keep currency_code and the legacy currency column in sync from here on, so old
-- code that still writes `currency` directly does not silently drift from the
-- new canonical column.
CREATE OR REPLACE FUNCTION sync_countries_currency() RETURNS trigger AS $$
BEGIN
  IF NEW.currency_code IS DISTINCT FROM NEW.currency THEN
    IF TG_OP = 'INSERT' OR OLD.currency IS DISTINCT FROM NEW.currency THEN
      NEW.currency_code := NEW.currency;
    ELSE
      NEW.currency := NEW.currency_code;
    END IF;
  END IF;
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_sync_countries_currency ON countries;
CREATE TRIGGER trg_sync_countries_currency
  BEFORE INSERT OR UPDATE ON countries
  FOR EACH ROW EXECUTE FUNCTION sync_countries_currency();

ALTER TABLE countries
  DROP CONSTRAINT IF EXISTS countries_distance_unit_check;
ALTER TABLE countries
  ADD CONSTRAINT countries_distance_unit_check CHECK (distance_unit IN ('km', 'miles'));

CREATE INDEX IF NOT EXISTS idx_countries_active_code ON countries(is_active, code);

-- ── zones ───────────────────────────────────────────────────────────────────
ALTER TABLE zones
  ADD COLUMN IF NOT EXISTS country_id UUID REFERENCES countries(id) ON DELETE CASCADE,
  ADD COLUMN IF NOT EXISTS center_lat DOUBLE PRECISION,
  ADD COLUMN IF NOT EXISTS center_lng DOUBLE PRECISION,
  ADD COLUMN IF NOT EXISTS radius_km  NUMERIC(6,2);

-- Backfill zones.country_id via the city it belongs to.
UPDATE zones z
SET country_id = c.country_id
FROM cities c
WHERE z.city_id = c.id AND z.country_id IS NULL;

-- Backfill the centroid of each zone's boundary polygon (zones.boundary is NOT NULL
-- today, but guard with IS NOT NULL in case a future nullable boundary is introduced).
UPDATE zones
SET center_lat = ST_Y(ST_Centroid(boundary::geometry)),
    center_lng = ST_X(ST_Centroid(boundary::geometry))
WHERE boundary IS NOT NULL AND (center_lat IS NULL OR center_lng IS NULL);

CREATE INDEX IF NOT EXISTS idx_zones_country_active ON zones(country_id, is_active);
CREATE INDEX IF NOT EXISTS idx_zones_country_city ON zones(country_id, city_id);

COMMIT;
