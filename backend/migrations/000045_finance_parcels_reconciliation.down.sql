DROP TABLE IF EXISTS fin_reconciliation_runs;
DELETE FROM system_settings WHERE key = 'finance.parcel_commission_pct';
DROP INDEX IF EXISTS idx_fin_lines_parcel;
DROP INDEX IF EXISTS idx_fin_journal_entries_parcel;
ALTER TABLE fin_journal_lines   DROP COLUMN IF EXISTS parcel_id;
ALTER TABLE fin_journal_entries DROP COLUMN IF EXISTS parcel_id;
