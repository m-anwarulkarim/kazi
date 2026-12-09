-- 000139_verticals_and_services_tree.up.sql
-- Root "vertical" groups (food_delivery, grocery_retail, ...) and the child "service"
-- business types under them, plus a per-country enablement pivot. This sits alongside
-- the existing admin-managed `business_types` table (which keeps working unchanged);
-- `business_types` gets optional vertical_id/service_id columns so the two can be
-- cross-referenced during the transition.
BEGIN;

CREATE TABLE IF NOT EXISTS verticals (
  id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  slug       VARCHAR(50) UNIQUE NOT NULL,
  name       VARCHAR(100) NOT NULL,
  name_bn    VARCHAR(100),
  icon       VARCHAR(100),
  sort_order INT NOT NULL DEFAULT 0,
  is_active  BOOLEAN NOT NULL DEFAULT true,
  config     JSONB NOT NULL DEFAULT '{}'::jsonb,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS services (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  vertical_id UUID NOT NULL REFERENCES verticals(id) ON DELETE RESTRICT,
  slug        VARCHAR(60) UNIQUE NOT NULL,
  name        VARCHAR(100) NOT NULL,
  name_bn     VARCHAR(100),
  icon        VARCHAR(100),
  sort_order  INT NOT NULL DEFAULT 0,
  is_active   BOOLEAN NOT NULL DEFAULT true,
  config      JSONB NOT NULL DEFAULT '{}'::jsonb,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_services_vertical_active ON services(vertical_id, is_active, sort_order);

CREATE TABLE IF NOT EXISTS country_services (
  id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  country_id UUID NOT NULL REFERENCES countries(id) ON DELETE CASCADE,
  service_id UUID NOT NULL REFERENCES services(id) ON DELETE CASCADE,
  is_active  BOOLEAN NOT NULL DEFAULT true,
  sort_order INT NOT NULL DEFAULT 0,
  config     JSONB NOT NULL DEFAULT '{}'::jsonb,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE(country_id, service_id)
);

CREATE INDEX IF NOT EXISTS idx_country_services_country_active ON country_services(country_id, is_active, sort_order);

-- Cross-link the existing admin-managed business_types tree to the new canonical
-- vertical/service tree without changing any existing business_types behavior.
ALTER TABLE business_types
  ADD COLUMN IF NOT EXISTS vertical_id UUID REFERENCES verticals(id),
  ADD COLUMN IF NOT EXISTS service_id  UUID REFERENCES services(id);

-- Multi-service stores (e.g. a Superstore that is both "grocery" and "fashion"):
-- a merchant has exactly one primary business_type/service (unchanged, see
-- merchants.service_id in 000141) but can additionally offer other services.
-- Table only here; backfilled from merchants.service_id in 000141, once that
-- column exists and is populated.
CREATE TABLE IF NOT EXISTS merchant_services (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  merchant_id UUID NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
  service_id  UUID NOT NULL REFERENCES services(id) ON DELETE CASCADE,
  is_primary  BOOLEAN NOT NULL DEFAULT false,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE(merchant_id, service_id)
);

CREATE INDEX IF NOT EXISTS idx_merchant_services_merchant ON merchant_services(merchant_id);
CREATE INDEX IF NOT EXISTS idx_merchant_services_service ON merchant_services(service_id);

COMMIT;
