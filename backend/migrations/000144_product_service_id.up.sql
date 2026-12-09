-- Phase 4 Step 3: a Superstore selling across several services (e.g. Grocery + Pharmacy) needs
-- to say which single service each PRODUCT belongs to, so its form fields and discovery
-- placement follow that product's own vertical rather than always the store's primary one.
-- Nullable and backfilled to each merchant's primary service: existing single-service stores are
-- completely unaffected (every product simply inherits the one service the store already has).
ALTER TABLE products ADD COLUMN IF NOT EXISTS service_id UUID REFERENCES services(id) ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS idx_products_service_id ON products (service_id) WHERE service_id IS NOT NULL;

UPDATE products p
SET service_id = ms.service_id
FROM merchant_services ms
WHERE ms.merchant_id = p.merchant_id
  AND ms.is_primary = true
  AND p.service_id IS NULL;
