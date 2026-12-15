-- 000225_fix_utf8_mojibake_across_catalog_and_marketing.down.sql
-- Irreversible data repair (restored double-encoded CP1252 mojibake to valid UTF-8); no-op down.
DROP FUNCTION IF EXISTS kazi_fix_cp1252_utf8(text);
