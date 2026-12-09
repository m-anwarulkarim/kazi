BEGIN;

ALTER TABLE merchants
  DROP COLUMN IF EXISTS drug_license_number;

COMMIT;
