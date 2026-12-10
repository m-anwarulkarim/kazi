-- 000158_staff_and_admin_rbac.up.sql
-- Granular Staff Management & Menu/Action RBAC for Merchant Panel and Admin Panel

-- ============================================================
-- 1. Extend merchant_staff for invitations, status & auditing
-- ============================================================
ALTER TABLE merchant_staff
    ALTER COLUMN user_id DROP NOT NULL;

ALTER TABLE merchant_staff
    ADD COLUMN IF NOT EXISTS status          VARCHAR(20) NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'invited', 'suspended')),
    ADD COLUMN IF NOT EXISTS invited_by      UUID REFERENCES users(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS invited_email   VARCHAR(255),
    ADD COLUMN IF NOT EXISTS invited_phone   VARCHAR(20),
    ADD COLUMN IF NOT EXISTS invite_token    VARCHAR(128),
    ADD COLUMN IF NOT EXISTS invite_expires_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS accepted_at     TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS last_active_at  TIMESTAMPTZ;

-- Replace table-level UNIQUE(merchant_id, user_id) with partial unique indexes
ALTER TABLE merchant_staff
    DROP CONSTRAINT IF EXISTS merchant_staff_merchant_id_user_id_key;

CREATE UNIQUE INDEX IF NOT EXISTS uq_merchant_staff_merchant_user
    ON merchant_staff (merchant_id, user_id)
    WHERE user_id IS NOT NULL;

CREATE UNIQUE INDEX IF NOT EXISTS uq_merchant_staff_pending_email
    ON merchant_staff (merchant_id, lower(invited_email))
    WHERE invited_email IS NOT NULL AND status = 'invited';

CREATE UNIQUE INDEX IF NOT EXISTS uq_merchant_staff_invite_token
    ON merchant_staff (invite_token)
    WHERE invite_token IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_merchant_staff_user_id
    ON merchant_staff (user_id)
    WHERE user_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_merchant_staff_status
    ON merchant_staff (merchant_id, status);

-- Sync status from legacy is_active column
UPDATE merchant_staff
SET status = CASE WHEN is_active THEN 'active' ELSE 'suspended' END,
    accepted_at = COALESCE(accepted_at, created_at)
WHERE user_id IS NOT NULL;

-- Safe backfill: populate default granular permissions for legacy active rows with empty permissions
UPDATE merchant_staff
SET permissions = CASE lower(role)
    WHEN 'manager' THEN '["dashboard.view","kds.*","orders.*","deliveries.*","menu.*","inventory.*","reservations.*","floor_live.*","floor_plan.*","returns.*","subscriptions.*","reels.*","ads.*","pricing_ai.*","copilot.*","promotions.*","analytics.view","tutorials.view","payouts.view","reviews.*","import_export.*","global_shipping.*","settings.view","support.*","prescription_vault.*"]'::jsonb
    WHEN 'cashier' THEN '["dashboard.view","kds.view","orders.view","orders.edit","deliveries.view","deliveries.create","menu.view","inventory.view","payouts.view","returns.view","support.view","tutorials.view"]'::jsonb
    WHEN 'kitchen' THEN '["dashboard.view","kds.view","kds.edit","orders.view","orders.edit","menu.view","inventory.view","support.view","tutorials.view"]'::jsonb
    WHEN 'pharmacist' THEN '["dashboard.view","orders.view","orders.edit","orders.approve","prescription_vault.*","menu.*","inventory.*","returns.*","support.view","tutorials.view"]'::jsonb
    WHEN 'dispense' THEN '["dashboard.view","orders.view","orders.edit","prescription_vault.view","prescription_vault.edit","menu.view","inventory.view","support.view","tutorials.view"]'::jsonb
    WHEN 'packer' THEN '["dashboard.view","orders.view","orders.edit","deliveries.view","inventory.view","inventory.edit","support.view","tutorials.view"]'::jsonb
    ELSE '["dashboard.view","kds.view","orders.view","menu.view","support.view","tutorials.view"]'::jsonb
END
WHERE permissions IS NULL
   OR jsonb_typeof(permissions) <> 'array'
   OR jsonb_array_length(permissions) = 0;

-- ============================================================
-- 2. Admin User Access (status, overrides & country scoping)
-- ============================================================
CREATE TABLE IF NOT EXISTS admin_user_access (
    user_id            UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    status             VARCHAR(20) NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'invited', 'suspended')),
    direct_permissions JSONB NOT NULL DEFAULT '[]'::jsonb,
    denied_permissions JSONB NOT NULL DEFAULT '[]'::jsonb,
    scoped_country_ids UUID[] NOT NULL DEFAULT '{}',
    is_global_scope    BOOLEAN NOT NULL DEFAULT false,
    invited_by         UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_admin_user_access_status
    ON admin_user_access (status);

-- Backfill all existing admin and super_admin users so none are locked out
INSERT INTO admin_user_access (user_id, status, direct_permissions, denied_permissions, scoped_country_ids, is_global_scope)
SELECT
    u.id,
    CASE WHEN u.status = 'active' THEN 'active' ELSE 'suspended' END,
    CASE
        WHEN u.role = 'super_admin' THEN '["*"]'::jsonb
        WHEN EXISTS (SELECT 1 FROM admin_user_roles aur WHERE aur.user_id = u.id) THEN '[]'::jsonb
        ELSE '["*"]'::jsonb
    END,
    '[]'::jsonb,
    CASE
        WHEN u.role = 'super_admin' THEN '{}'::uuid[]
        WHEN u.country_id IS NOT NULL THEN ARRAY[u.country_id]
        ELSE '{}'::uuid[]
    END,
    (u.role = 'super_admin' OR u.country_id IS NULL)
FROM users u
WHERE u.role IN ('admin', 'super_admin')
  AND u.deleted_at IS NULL
ON CONFLICT (user_id) DO NOTHING;

-- ============================================================
-- 3. Seed / Upsert canonical Admin Role presets
-- ============================================================
INSERT INTO admin_roles (name, display_name, description, permissions, is_system) VALUES
(
    'super_admin',
    'Super Admin',
    'Unrestricted platform-wide access including role & admin management',
    '["*"]'::jsonb,
    true
),
(
    'country_manager',
    'Country Manager',
    'Full operational control within assigned country scope',
    '["dashboard.*","orders.*","riders.*","merchants.*","catalog.*","promotions.*","operations.*","marketing.*","users.*","support.*","refunds.*","finance.view","analytics.*"]'::jsonb,
    true
),
(
    'operations',
    'Operations & Dispatch',
    'Live order management, dispatch center, riders, zones, and shifts',
    '["dashboard.view","orders.view","orders.edit","orders.approve","riders.view","riders.edit","riders.approve","operations.*","merchants.view"]'::jsonb,
    true
),
(
    'finance',
    'Finance Manager',
    'Settlements, P&L, reconciliation, payouts, cash deposits, and refund approvals',
    '["dashboard.view","orders.view","finance.*","refunds.view","refunds.approve","merchants.view","analytics.view"]'::jsonb,
    true
),
(
    'catalog',
    'Catalog & Merchandising',
    'Products, categories, cuisines, filters, discovery, and store catalog review',
    '["dashboard.view","catalog.*","merchants.view","merchants.edit","marketing.view","platform.view"]'::jsonb,
    true
),
(
    'support',
    'Customer Support',
    'Support tickets, refund claims, customer lookup, and order assistance',
    '["dashboard.view","orders.view","orders.edit","users.view","support.*","refunds.view","refunds.create","refunds.edit"]'::jsonb,
    true
)
ON CONFLICT (name) DO UPDATE SET
    display_name = EXCLUDED.display_name,
    description  = EXCLUDED.description,
    permissions  = EXCLUDED.permissions,
    is_system    = EXCLUDED.is_system,
    updated_at   = now();
