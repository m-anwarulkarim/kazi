DROP TRIGGER IF EXISTS trg_fin_lines_balanced ON fin_journal_lines;
DROP TABLE IF EXISTS fin_journal_lines;
DROP TABLE IF EXISTS fin_journal_entries;
DROP FUNCTION IF EXISTS fin_journal_check_balanced();
DROP FUNCTION IF EXISTS fin_journal_immutable();
DELETE FROM system_settings WHERE key LIKE 'finance.%';
