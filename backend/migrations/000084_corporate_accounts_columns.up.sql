ALTER TABLE corporate_accounts
    ADD COLUMN IF NOT EXISTS owner_user_id      UUID REFERENCES users(id),
    ADD COLUMN IF NOT EXISTS company_email      VARCHAR(255) DEFAULT '',
    ADD COLUMN IF NOT EXISTS trade_license      VARCHAR(100) DEFAULT '',
    ADD COLUMN IF NOT EXISTS employee_count     INTEGER DEFAULT 10,
    ADD COLUMN IF NOT EXISTS per_employee_limit BIGINT DEFAULT 50000,
    ADD COLUMN IF NOT EXISTS cost_center_code   VARCHAR(50) DEFAULT '',
    ADD COLUMN IF NOT EXISTS updated_at         TIMESTAMPTZ DEFAULT now();

CREATE INDEX IF NOT EXISTS idx_corporate_accounts_owner_user ON corporate_accounts(owner_user_id);
