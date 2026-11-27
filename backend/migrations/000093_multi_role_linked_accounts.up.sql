-- ============================================================
-- Migration 093: Multi-role support + Linked accounts
-- ============================================================

-- 1. User Roles junction table (one user can be customer + merchant + rider)
CREATE TABLE IF NOT EXISTS user_active_roles (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role        VARCHAR(20) NOT NULL CHECK (role IN ('customer','merchant','driver','admin','super_admin')),
    is_active   BOOLEAN DEFAULT true,
    applied_at  TIMESTAMPTZ DEFAULT now(),
    approved_at TIMESTAMPTZ,
    approved_by UUID REFERENCES users(id),
    created_at  TIMESTAMPTZ DEFAULT now(),
    UNIQUE(user_id, role)
);

CREATE INDEX IF NOT EXISTS idx_uar_user ON user_active_roles(user_id);
CREATE INDEX IF NOT EXISTS idx_uar_role ON user_active_roles(role);

-- 2. Linked accounts — multiple phone numbers / accounts under one primary
CREATE TABLE IF NOT EXISTS linked_accounts (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    primary_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    linked_user_id  UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    link_type       VARCHAR(20) DEFAULT 'self' CHECK (link_type IN ('self','family','business')),
    label           VARCHAR(50),  -- "Personal", "Business", "Mom's account"
    linked_at       TIMESTAMPTZ DEFAULT now(),
    linked_by       UUID REFERENCES users(id),
    is_active       BOOLEAN DEFAULT true,
    UNIQUE(primary_user_id, linked_user_id),
    CHECK (primary_user_id != linked_user_id)
);

CREATE INDEX IF NOT EXISTS idx_la_primary ON linked_accounts(primary_user_id);
CREATE INDEX IF NOT EXISTS idx_la_linked  ON linked_accounts(linked_user_id);

-- 3. Seed existing users into user_active_roles based on their current role
INSERT INTO user_active_roles (user_id, role, is_active, approved_at)
SELECT id, role, true, created_at
FROM users
WHERE deleted_at IS NULL
ON CONFLICT (user_id, role) DO NOTHING;

-- 4. Also give every merchant-role user a 'customer' role (everyone can order)
INSERT INTO user_active_roles (user_id, role, is_active, approved_at)
SELECT id, 'customer', true, created_at
FROM users
WHERE role IN ('merchant', 'driver', 'admin', 'super_admin')
  AND deleted_at IS NULL
ON CONFLICT (user_id, role) DO NOTHING;

