-- ============================================================================
-- Migration 000074 (down): Remove merchant country link + UK seed
-- ============================================================================

DELETE FROM countries WHERE code = 'GB';
DROP INDEX IF EXISTS idx_merchants_country_id;
ALTER TABLE merchants DROP COLUMN IF EXISTS country_id;
