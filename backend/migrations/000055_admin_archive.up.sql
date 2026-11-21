-- Soft delete ("archive") for admin lists. Records are never removed: money, commission and audit
-- history depend on them. An archived row is only hidden from the default admin lists.
ALTER TABLE orders                           ADD COLUMN IF NOT EXISTS archived_at TIMESTAMPTZ, ADD COLUMN IF NOT EXISTS archived_by UUID, ADD COLUMN IF NOT EXISTS archive_reason TEXT;
ALTER TABLE ride_trips                       ADD COLUMN IF NOT EXISTS archived_at TIMESTAMPTZ, ADD COLUMN IF NOT EXISTS archived_by UUID, ADD COLUMN IF NOT EXISTS archive_reason TEXT;
ALTER TABLE parcel_orders                    ADD COLUMN IF NOT EXISTS archived_at TIMESTAMPTZ, ADD COLUMN IF NOT EXISTS archived_by UUID, ADD COLUMN IF NOT EXISTS archive_reason TEXT;
ALTER TABLE merchant_onboarding_applications ADD COLUMN IF NOT EXISTS archived_at TIMESTAMPTZ, ADD COLUMN IF NOT EXISTS archived_by UUID, ADD COLUMN IF NOT EXISTS archive_reason TEXT;
ALTER TABLE driver_onboarding_applications   ADD COLUMN IF NOT EXISTS archived_at TIMESTAMPTZ, ADD COLUMN IF NOT EXISTS archived_by UUID, ADD COLUMN IF NOT EXISTS archive_reason TEXT;
