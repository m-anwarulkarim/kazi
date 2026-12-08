-- 000136_shop_for_me_and_eats_on_way.up.sql
-- Adds Uber-benchmark Phase 2 tables:
--   1. shop_for_me_requests: Personal shopping from unlisted local stores with live shelf photo approval & receipt capture
--   2. ride_eats_addons: Cross-vertical "Eats for the Way" coffee/snack pre-orders attached to rides

BEGIN;

CREATE TABLE IF NOT EXISTS shop_for_me_requests (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  request_number VARCHAR(40) NOT NULL UNIQUE,
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  driver_id UUID REFERENCES drivers(id) ON DELETE SET NULL,
  store_name VARCHAR(200) NOT NULL,
  store_address TEXT,
  item_description TEXT NOT NULL,
  reference_image_url TEXT,
  estimated_budget BIGINT NOT NULL DEFAULT 0,
  currency VARCHAR(3) NOT NULL DEFAULT 'BDT',
  shelf_photo_url TEXT,
  actual_price BIGINT NOT NULL DEFAULT 0,
  receipt_image_url TEXT,
  customer_approved BOOLEAN NOT NULL DEFAULT FALSE,
  delivery_address TEXT NOT NULL,
  delivery_lat DOUBLE PRECISION NOT NULL DEFAULT 0,
  delivery_lng DOUBLE PRECISION NOT NULL DEFAULT 0,
  status VARCHAR(30) NOT NULL DEFAULT 'requested', -- requested | shopper_assigned | awaiting_approval | approved | purchased | delivered | cancelled
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_shop_for_me_user ON shop_for_me_requests (user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_shop_for_me_status ON shop_for_me_requests (status, created_at DESC);

CREATE TABLE IF NOT EXISTS ride_eats_addons (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  ride_id VARCHAR(80) NOT NULL,
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  merchant_id UUID NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
  merchant_name VARCHAR(200) NOT NULL,
  items_json JSONB NOT NULL DEFAULT '[]'::jsonb,
  subtotal BIGINT NOT NULL DEFAULT 0,
  currency VARCHAR(3) NOT NULL DEFAULT 'BDT',
  status VARCHAR(30) NOT NULL DEFAULT 'scheduled', -- scheduled | preparing | picked_up | delivered | cancelled
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_ride_eats_addons_user ON ride_eats_addons (user_id, created_at DESC);

COMMIT;
