-- 000181_vertical_scoped_brands_and_units.down.sql
DROP INDEX IF EXISTS idx_brands_vertical_slug;
ALTER TABLE brands DROP COLUMN IF EXISTS vertical_slug;
