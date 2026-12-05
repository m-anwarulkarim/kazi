-- Optional country of origin for products (ISO 3166-1 alpha-2).
ALTER TABLE products ADD COLUMN IF NOT EXISTS country_of_origin VARCHAR(2);
