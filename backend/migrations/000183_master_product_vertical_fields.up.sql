-- 000183_master_product_vertical_fields.up.sql
-- Adds full multi-vertical attribute parity across `master_products` and `products`:
--   Food:          ai_description, spice_level
--   Pharmacy:      requires_prescription, generic_name, dosage_strength
--   Grocery/Mart:  storage_type (ambient|chilled|frozen), shelf_life_days
--   Electronics/Retail: warranty_text

ALTER TABLE master_products
    ADD COLUMN IF NOT EXISTS ai_description TEXT,
    ADD COLUMN IF NOT EXISTS spice_level VARCHAR(20),
    ADD COLUMN IF NOT EXISTS shelf_life_days INT,
    ADD COLUMN IF NOT EXISTS requires_prescription BOOLEAN NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS generic_name VARCHAR(200),
    ADD COLUMN IF NOT EXISTS dosage_strength VARCHAR(80),
    ADD COLUMN IF NOT EXISTS storage_type VARCHAR(24),
    ADD COLUMN IF NOT EXISTS warranty_text VARCHAR(160);

ALTER TABLE products
    ADD COLUMN IF NOT EXISTS requires_prescription BOOLEAN NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS generic_name VARCHAR(200),
    ADD COLUMN IF NOT EXISTS dosage_strength VARCHAR(80),
    ADD COLUMN IF NOT EXISTS storage_type VARCHAR(24),
    ADD COLUMN IF NOT EXISTS warranty_text VARCHAR(160);

CREATE INDEX IF NOT EXISTS idx_master_products_rx ON master_products (requires_prescription) WHERE requires_prescription = true;
CREATE INDEX IF NOT EXISTS idx_products_rx ON products (requires_prescription) WHERE requires_prescription = true;
