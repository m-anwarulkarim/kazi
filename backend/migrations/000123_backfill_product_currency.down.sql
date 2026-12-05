-- Data backfill from merchants.country_id -> countries.currency cannot be
-- losslessly reversed; no-op down migration.
SELECT 1;
