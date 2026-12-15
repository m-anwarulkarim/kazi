-- Rollback 000226: KYC Document Templates & FX Rate-Drop Protection

DROP TABLE IF EXISTS merchant_fx_protections;

DELETE FROM system_settings WHERE key IN (
    'localization.fx_schedule_mode',
    'localization.fx_interval_minutes',
    'localization.fx_nasdaq_window',
    'localization.fx_volatility_buffer_pct',
    'localization.fx_last_sync_at',
    'localization.fx_last_nasdaq_sync_date',
    'localization.fx_merchant_protection_grace_hours'
);

ALTER TABLE merchants DROP COLUMN IF EXISTS currency;

DROP TABLE IF EXISTS merchant_kyc_documents;
DROP TABLE IF EXISTS kyc_document_templates;
