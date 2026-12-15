-- 000226: Dynamic Country+Vertical KYC Document Templates, Store Native Currency,
-- NASDAQ FX Auto-Sync Settings & Merchant FX Rate-Drop Protection

-- ── PART A: Dynamic KYC Document Templates & Merchant KYC Documents ──────────

CREATE TABLE IF NOT EXISTS kyc_document_templates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code VARCHAR(64) NOT NULL,
    name VARCHAR(140) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    country_id UUID REFERENCES countries(id) ON DELETE CASCADE,
    vertical VARCHAR(64) NOT NULL DEFAULT 'all',
    is_required BOOLEAN NOT NULL DEFAULT true,
    requires_file BOOLEAN NOT NULL DEFAULT true,
    requires_number BOOLEAN NOT NULL DEFAULT false,
    number_label VARCHAR(100) NOT NULL DEFAULT 'License / Registration Number',
    requires_issue_date BOOLEAN NOT NULL DEFAULT false,
    requires_expiry_date BOOLEAN NOT NULL DEFAULT false,
    accepted_mime_types TEXT[] NOT NULL DEFAULT ARRAY['image/jpeg','image/png','application/pdf'],
    sort_order INT NOT NULL DEFAULT 100,
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_kyc_document_templates_scope_code
    ON kyc_document_templates (
        COALESCE(country_id, '00000000-0000-0000-0000-000000000000'::uuid),
        vertical,
        code
    );

CREATE INDEX IF NOT EXISTS idx_kyc_document_templates_lookup
    ON kyc_document_templates (country_id, vertical, is_active, sort_order);

CREATE TABLE IF NOT EXISTS merchant_kyc_documents (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id UUID REFERENCES merchants(id) ON DELETE CASCADE,
    application_id UUID REFERENCES merchant_onboarding_applications(id) ON DELETE CASCADE,
    template_id UUID REFERENCES kyc_document_templates(id) ON DELETE SET NULL,
    doc_code VARCHAR(64) NOT NULL,
    file_url TEXT NOT NULL DEFAULT '',
    document_number VARCHAR(120) NOT NULL DEFAULT '',
    issued_at DATE,
    expires_at DATE,
    status VARCHAR(24) NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'approved', 'rejected', 'expired')),
    rejection_reason TEXT NOT NULL DEFAULT '',
    reviewed_by UUID,
    reviewed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_merchant_kyc_documents_merchant_code
    ON merchant_kyc_documents (merchant_id, doc_code);

CREATE INDEX IF NOT EXISTS idx_merchant_kyc_documents_app_code
    ON merchant_kyc_documents (application_id, doc_code);

CREATE UNIQUE INDEX IF NOT EXISTS uq_merchant_kyc_docs_merchant_code
    ON merchant_kyc_documents (merchant_id, doc_code)
    WHERE merchant_id IS NOT NULL;

CREATE UNIQUE INDEX IF NOT EXISTS uq_merchant_kyc_docs_app_code
    ON merchant_kyc_documents (application_id, doc_code)
    WHERE application_id IS NOT NULL AND merchant_id IS NULL;

-- Starter KYC templates (idempotent via unique index on scope+code)
INSERT INTO kyc_document_templates (
    code, name, description, country_id, vertical,
    is_required, requires_file, requires_number, number_label,
    requires_issue_date, requires_expiry_date, sort_order
)
VALUES
    -- Global baseline
    ('owner_id_proof', 'Owner National ID / Passport', 'Government-issued photo ID of the primary store owner or director.', NULL, 'all', true, true, true, 'ID / Passport Number', false, true, 10)
ON CONFLICT DO NOTHING;

-- Bangladesh (BD) templates
INSERT INTO kyc_document_templates (
    code, name, description, country_id, vertical,
    is_required, requires_file, requires_number, number_label,
    requires_issue_date, requires_expiry_date, sort_order
)
SELECT v.code, v.name, v.description, c.id, v.vertical,
       v.is_required, v.requires_file, v.requires_number, v.number_label,
       v.requires_issue_date, v.requires_expiry_date, v.sort_order
FROM countries c
CROSS JOIN (VALUES
    ('trade_license', 'Trade License', 'Valid City Corporation / Pourashava / Union Parishad Trade License.', 'all', true, true, true, 'Trade License Number', false, true, 20),
    ('tin_cert', 'TIN / BIN Certificate', 'e-TIN or VAT BIN certificate registered with NBR.', 'all', true, true, true, 'TIN / BIN Number', false, false, 30),
    ('drug_license', 'DGDA Drug License', 'Directorate General of Drug Administration (DGDA) retail pharmacy license.', 'pharmacy', true, true, true, 'DGDA Drug License Number', false, true, 40),
    ('bd_food_safety', 'BSTI / Food Safety Permit', 'Optional BFSA / BSTI food hygiene & safety compliance certificate.', 'food', false, true, true, 'BFSA / BSTI Permit Number', false, true, 50)
) AS v(code, name, description, vertical, is_required, requires_file, requires_number, number_label, requires_issue_date, requires_expiry_date, sort_order)
WHERE UPPER(c.code) = 'BD'
ON CONFLICT DO NOTHING;

-- United Kingdom (GB) templates
INSERT INTO kyc_document_templates (
    code, name, description, country_id, vertical,
    is_required, requires_file, requires_number, number_label,
    requires_issue_date, requires_expiry_date, sort_order
)
SELECT v.code, v.name, v.description, c.id, v.vertical,
       v.is_required, v.requires_file, v.requires_number, v.number_label,
       v.requires_issue_date, v.requires_expiry_date, v.sort_order
FROM countries c
CROSS JOIN (VALUES
    ('uk_company_reg', 'Companies House / UTR Registration', 'Certificate of Incorporation or HMRC Unique Taxpayer Reference (UTR).', 'all', true, true, true, 'Company Number / UTR', false, false, 20),
    ('uk_food_hygiene', 'FSA Food Hygiene Rating / Certificate', 'Local council Food Standards Agency (FSA) registration or hygiene rating certificate.', 'food', true, true, true, 'FSA / Council Registration ID', true, false, 30),
    ('uk_gphc_license', 'GPhC Premises Registration', 'General Pharmaceutical Council (GPhC) registered pharmacy premises number.', 'pharmacy', true, true, true, 'GPhC Registration Number', false, true, 40),
    ('uk_premises_alcohol', 'Premises Alcohol License', 'Optional local licensing authority premises license (required if selling alcohol).', 'retail', false, true, true, 'Premises License Number', false, true, 50)
) AS v(code, name, description, vertical, is_required, requires_file, requires_number, number_label, requires_issue_date, requires_expiry_date, sort_order)
WHERE UPPER(c.code) = 'GB'
ON CONFLICT DO NOTHING;

-- United States (US) templates
INSERT INTO kyc_document_templates (
    code, name, description, country_id, vertical,
    is_required, requires_file, requires_number, number_label,
    requires_issue_date, requires_expiry_date, sort_order
)
SELECT v.code, v.name, v.description, c.id, v.vertical,
       v.is_required, v.requires_file, v.requires_number, v.number_label,
       v.requires_issue_date, v.requires_expiry_date, v.sort_order
FROM countries c
CROSS JOIN (VALUES
    ('us_business_ein', 'EIN / State Business License', 'IRS Employer Identification Number (CP 575 / 147C) or State Business License.', 'all', true, true, true, 'EIN / Business License Number', false, false, 20),
    ('us_pharmacy_license', 'State Board of Pharmacy License', 'Active State Board of Pharmacy retail license.', 'pharmacy', true, true, true, 'State Pharmacy License Number', false, true, 40)
) AS v(code, name, description, vertical, is_required, requires_file, requires_number, number_label, requires_issue_date, requires_expiry_date, sort_order)
WHERE UPPER(c.code) = 'US'
ON CONFLICT DO NOTHING;

-- Backfill existing merchant_onboarding_applications.documents JSONB into merchant_kyc_documents
INSERT INTO merchant_kyc_documents (application_id, doc_code, file_url, status)
SELECT
    app.id,
    kv.key,
    kv.value,
    CASE WHEN app.status = 'approved' THEN 'approved' ELSE 'pending' END
FROM merchant_onboarding_applications app
CROSS JOIN LATERAL jsonb_each_text(COALESCE(app.documents, '{}'::jsonb)) AS kv(key, value)
WHERE kv.value IS NOT NULL AND TRIM(kv.value) <> ''
ON CONFLICT DO NOTHING;

-- Backfill existing merchants.drug_license_number into merchant_kyc_documents
INSERT INTO merchant_kyc_documents (merchant_id, doc_code, document_number, status)
SELECT
    m.id,
    CASE
        WHEN UPPER(COALESCE(c.code, 'BD')) = 'GB' THEN 'uk_gphc_license'
        WHEN UPPER(COALESCE(c.code, 'BD')) = 'US' THEN 'us_pharmacy_license'
        ELSE 'drug_license'
    END,
    TRIM(m.drug_license_number),
    CASE WHEN m.is_verified THEN 'approved' ELSE 'pending' END
FROM merchants m
LEFT JOIN countries c ON c.id = m.country_id
WHERE m.drug_license_number IS NOT NULL AND TRIM(m.drug_license_number) <> ''
ON CONFLICT DO NOTHING;

-- ── PART B: Store Native Settlement Currency, NASDAQ FX Schedule & Rate-Drop Protection ──

ALTER TABLE merchants
    ADD COLUMN IF NOT EXISTS currency VARCHAR(8) NOT NULL DEFAULT 'BDT';

UPDATE merchants m
SET currency = UPPER(TRIM(c.currency_code))
FROM countries c
WHERE m.country_id = c.id
  AND c.currency_code IS NOT NULL
  AND TRIM(c.currency_code) <> ''
  AND UPPER(TRIM(m.currency)) <> UPPER(TRIM(c.currency_code));

INSERT INTO system_settings (key, value)
VALUES
    ('localization.fx_schedule_mode', 'nasdaq_and_interval'),
    ('localization.fx_interval_minutes', '120'),
    ('localization.fx_nasdaq_window', '09:35'),
    ('localization.fx_volatility_buffer_pct', '0.5'),
    ('localization.fx_last_sync_at', ''),
    ('localization.fx_last_nasdaq_sync_date', ''),
    ('localization.fx_merchant_protection_grace_hours', '24')
ON CONFLICT (key) DO NOTHING;

CREATE TABLE IF NOT EXISTS merchant_fx_protections (
    merchant_id UUID PRIMARY KEY REFERENCES merchants(id) ON DELETE CASCADE,
    policy VARCHAR(24) NOT NULL DEFAULT 'protect_drop'
        CHECK (policy IN ('auto_sync', 'protect_drop', 'manual_lock')),
    base_currency VARCHAR(8) NOT NULL DEFAULT 'USD',
    settlement_currency VARCHAR(8) NOT NULL DEFAULT 'BDT',
    recorded_rate DOUBLE PRECISION NOT NULL,
    latest_live_rate DOUBLE PRECISION NOT NULL,
    drop_pct DOUBLE PRECISION NOT NULL DEFAULT 0,
    drop_alert_active BOOLEAN NOT NULL DEFAULT false,
    protected_until TIMESTAMPTZ,
    last_decision VARCHAR(24),
    last_decision_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Seed baseline protection records for all existing merchants
INSERT INTO merchant_fx_protections (
    merchant_id, policy, base_currency, settlement_currency,
    recorded_rate, latest_live_rate, drop_pct, drop_alert_active
)
SELECT
    m.id,
    'protect_drop',
    'USD',
    UPPER(COALESCE(NULLIF(TRIM(m.currency), ''), 'BDT')),
    COALESCE(cr.rate_from_usd, 1.0),
    COALESCE(cr.rate_from_usd, 1.0),
    0,
    false
FROM merchants m
LEFT JOIN currency_rates cr
    ON UPPER(cr.currency) = UPPER(COALESCE(NULLIF(TRIM(m.currency), ''), 'BDT'))
ON CONFLICT (merchant_id) DO NOTHING;
