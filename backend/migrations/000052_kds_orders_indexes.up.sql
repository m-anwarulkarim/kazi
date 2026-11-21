CREATE INDEX IF NOT EXISTS idx_orders_merchant_created ON orders (merchant_id, created_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_orders_merchant_active ON orders (merchant_id, status, created_at DESC, id DESC);
