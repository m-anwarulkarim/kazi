BEGIN;

-- The models.Merchant struct already declares DrugLicenseNumber (admin/_lib/StoreFormModal's
-- Pharmacy service now collects it), but no prior migration ever added the column -- this is
-- that migration, matching the model's `gorm:"size:100"` tag.
ALTER TABLE merchants
  ADD COLUMN IF NOT EXISTS drug_license_number VARCHAR(100);

COMMIT;
