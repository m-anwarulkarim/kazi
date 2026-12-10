-- 000151_zone_services_soft_delete_and_change_scope.up.sql
-- Part 2: (1) lifecycle status + soft-delete for verticals/services/country_services,
-- plus per-Zone service overrides; (2) merchant_change_requests gains merchant_id +
-- request_type so verified merchants can request Services/Cuisines/Scope changes.
-- Idempotent: safe to re-run against an already-migrated database.
BEGIN;

-- 1a. Lifecycle status + soft-delete on verticals / services / country_services.
ALTER TABLE verticals
  ADD COLUMN IF NOT EXISTS status VARCHAR(20) NOT NULL DEFAULT 'active',
  ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMPTZ;

ALTER TABLE services
  ADD COLUMN IF NOT EXISTS status VARCHAR(20) NOT NULL DEFAULT 'active',
  ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMPTZ;

ALTER TABLE country_services
  ADD COLUMN IF NOT EXISTS status VARCHAR(20) NOT NULL DEFAULT 'active',
  ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMPTZ;

DO $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'verticals_status_check') THEN
    ALTER TABLE verticals ADD CONSTRAINT verticals_status_check
      CHECK (status IN ('active', 'inactive', 'suspended'));
  END IF;
  IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'services_status_check') THEN
    ALTER TABLE services ADD CONSTRAINT services_status_check
      CHECK (status IN ('active', 'inactive', 'suspended'));
  END IF;
  IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'country_services_status_check') THEN
    ALTER TABLE country_services ADD CONSTRAINT country_services_status_check
      CHECK (status IN ('active', 'inactive', 'suspended'));
  END IF;
END $$;

-- Backfill status from the existing is_active flag (one-time; future writes keep both in sync).
UPDATE verticals SET status = CASE WHEN is_active THEN 'active' ELSE 'inactive' END WHERE status = 'active' AND NOT is_active;
UPDATE services SET status = CASE WHEN is_active THEN 'active' ELSE 'inactive' END WHERE status = 'active' AND NOT is_active;
UPDATE country_services SET status = CASE WHEN is_active THEN 'active' ELSE 'inactive' END WHERE status = 'active' AND NOT is_active;

CREATE INDEX IF NOT EXISTS idx_verticals_not_deleted ON verticals(id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_services_not_deleted ON services(id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_country_services_not_deleted ON country_services(id) WHERE deleted_at IS NULL;

-- 1b. Per-Zone/City service overrides.
CREATE TABLE IF NOT EXISTS zone_services (
  id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  zone_id    UUID NOT NULL REFERENCES zones(id) ON DELETE CASCADE,
  service_id UUID NOT NULL REFERENCES services(id) ON DELETE CASCADE,
  is_active  BOOLEAN NOT NULL DEFAULT true,
  status     VARCHAR(20) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'inactive', 'suspended')),
  config     JSONB NOT NULL DEFAULT '{}'::jsonb,
  deleted_at TIMESTAMPTZ,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (zone_id, service_id)
);
CREATE INDEX IF NOT EXISTS idx_zone_services_zone ON zone_services(zone_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_zone_services_service ON zone_services(service_id) WHERE deleted_at IS NULL;

-- 2. merchant_change_requests: link to merchants directly + classify the request.
ALTER TABLE merchant_change_requests
  ADD COLUMN IF NOT EXISTS merchant_id UUID REFERENCES merchants(id) ON DELETE CASCADE,
  ADD COLUMN IF NOT EXISTS request_type VARCHAR(30) NOT NULL DEFAULT 'profile';

DO $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'mcr_request_type_check') THEN
    ALTER TABLE merchant_change_requests ADD CONSTRAINT mcr_request_type_check
      CHECK (request_type IN ('profile', 'services', 'cuisines', 'scope'));
  END IF;
END $$;

-- Backfill merchant_id from the applicant's merchant row (matched via user_id) where still null.
UPDATE merchant_change_requests mcr
SET merchant_id = m.id
FROM merchants m
WHERE mcr.merchant_id IS NULL AND m.user_id = mcr.user_id;

CREATE INDEX IF NOT EXISTS idx_mcr_merchant ON merchant_change_requests(merchant_id);
CREATE INDEX IF NOT EXISTS idx_mcr_request_type ON merchant_change_requests(request_type);

-- `suspended` joins the existing pending/approved/rejected status values (column is
-- plain VARCHAR with no CHECK constraint, so no ALTER is needed for the new value).

COMMIT;
