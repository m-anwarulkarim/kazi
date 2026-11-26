DROP TABLE IF EXISTS allergen_catalog;
DROP INDEX IF EXISTS idx_users_country_code;
ALTER TABLE orders DROP COLUMN IF EXISTS currency;
ALTER TABLE orders DROP COLUMN IF EXISTS country_code;
ALTER TABLE users  DROP COLUMN IF EXISTS country_code;
