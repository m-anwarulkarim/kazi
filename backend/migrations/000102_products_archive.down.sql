DROP INDEX IF EXISTS idx_products_archived_at;
ALTER TABLE products DROP COLUMN IF EXISTS archived_at, DROP COLUMN IF EXISTS archived_by, DROP COLUMN IF EXISTS archive_reason;
