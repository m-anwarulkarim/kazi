-- 000135_combine_orders.up.sql
-- Multi-Store Combine Orders (Meituan / Grab / Uber style):
--   - Single checkout across 2-5 stores with 1x base fee + per-stop mileage
--   - 10-15% pre-authorization variance buffer (default 12%)
--   - Hot-food-last route optimization (ordered stop_sequence)
--   - Mandatory driver receipt photo per stop + country-level customer receipt flag

BEGIN;

CREATE TABLE IF NOT EXISTS combine_orders (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  order_number VARCHAR(40) NOT NULL UNIQUE,
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  driver_id UUID REFERENCES drivers(id) ON DELETE SET NULL,
  currency VARCHAR(3) NOT NULL DEFAULT 'BDT',
  estimated_subtotal BIGINT NOT NULL DEFAULT 0,
  pre_auth_buffer_pct NUMERIC(5,2) NOT NULL DEFAULT 12.00,
  pre_auth_hold_total BIGINT NOT NULL DEFAULT 0,
  final_subtotal BIGINT NOT NULL DEFAULT 0,
  base_delivery_fee BIGINT NOT NULL DEFAULT 0,
  mileage_fee BIGINT NOT NULL DEFAULT 0,
  total_distance_km NUMERIC(8,2) NOT NULL DEFAULT 0,
  estimated_minutes INT NOT NULL DEFAULT 35,
  delivery_address TEXT NOT NULL,
  delivery_lat DOUBLE PRECISION NOT NULL,
  delivery_lng DOUBLE PRECISION NOT NULL,
  send_digital_receipt BOOLEAN NOT NULL DEFAULT FALSE,
  status VARCHAR(30) NOT NULL DEFAULT 'confirmed', -- confirmed | picking | on_the_way | delivered | cancelled
  notes TEXT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_combine_orders_user ON combine_orders (user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_combine_orders_driver_status ON combine_orders (driver_id, status);

CREATE TABLE IF NOT EXISTS combine_order_stops (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  combine_order_id UUID NOT NULL REFERENCES combine_orders(id) ON DELETE CASCADE,
  merchant_id UUID NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
  merchant_name VARCHAR(200) NOT NULL,
  business_type VARCHAR(50) NOT NULL DEFAULT 'restaurant',
  is_hot_food BOOLEAN NOT NULL DEFAULT FALSE,
  stop_sequence INT NOT NULL DEFAULT 1,
  pickup_lat DOUBLE PRECISION NOT NULL DEFAULT 0,
  pickup_lng DOUBLE PRECISION NOT NULL DEFAULT 0,
  items_json JSONB NOT NULL DEFAULT '[]'::jsonb,
  estimated_subtotal BIGINT NOT NULL DEFAULT 0,
  actual_subtotal BIGINT NOT NULL DEFAULT 0,
  receipt_image_url TEXT,
  status VARCHAR(30) NOT NULL DEFAULT 'pending', -- pending | arrived | picked_up
  picked_up_at TIMESTAMPTZ,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_combine_order_stops_order ON combine_order_stops (combine_order_id, stop_sequence ASC);

COMMIT;
