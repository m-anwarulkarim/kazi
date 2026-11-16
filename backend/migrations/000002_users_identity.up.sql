-- ============================================================================
-- Migration 000002: Users & Identity (7 tables)
-- ============================================================================

-- 1. users
CREATE TABLE users (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    phone           VARCHAR(20) UNIQUE NOT NULL,
    email           VARCHAR(255) UNIQUE,
    password_hash   VARCHAR(255),
    full_name       VARCHAR(100) NOT NULL,
    avatar_url      VARCHAR(500),
    locale          VARCHAR(10) DEFAULT 'bn',
    currency        VARCHAR(3) DEFAULT 'BDT',
    timezone        VARCHAR(50) DEFAULT 'Asia/Dhaka',
    role            VARCHAR(20) NOT NULL CHECK (role IN ('customer','merchant','driver','admin','super_admin')),
    status          VARCHAR(20) DEFAULT 'active' CHECK (status IN ('active','suspended','banned','deleted')),
    email_verified  BOOLEAN DEFAULT false,
    phone_verified  BOOLEAN DEFAULT true,
    last_login_at   TIMESTAMPTZ,
    created_at      TIMESTAMPTZ DEFAULT now(),
    updated_at      TIMESTAMPTZ DEFAULT now(),
    deleted_at      TIMESTAMPTZ
);

CREATE INDEX idx_users_phone ON users(phone);
CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_role ON users(role);
CREATE INDEX idx_users_status ON users(status);
CREATE INDEX idx_users_created_at ON users USING BRIN(created_at);

-- 2. user_profiles
CREATE TABLE user_profiles (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id             UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    profile_type        VARCHAR(20) CHECK (profile_type IN ('personal','business','household','family','corporate')),
    date_of_birth       DATE,
    gender              VARCHAR(10),
    dietary_prefs       VARCHAR[],
    language_pref       VARCHAR(10) DEFAULT 'bn',
    notification_prefs  JSONB DEFAULT '{}',
    privacy_settings    JSONB DEFAULT '{}',
    created_at          TIMESTAMPTZ DEFAULT now(),
    updated_at          TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_user_profiles_user_id ON user_profiles(user_id);

-- 3. user_addresses
CREATE TABLE user_addresses (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    label           VARCHAR(50),
    full_address    TEXT NOT NULL,
    street          VARCHAR(255),
    area            VARCHAR(100),
    city            VARCHAR(100),
    state           VARCHAR(100),
    country         VARCHAR(3) DEFAULT 'BD',
    postal_code     VARCHAR(20),
    floor_unit      VARCHAR(50),
    building_name   VARCHAR(100),
    landmark        VARCHAR(255),
    safe_place_note TEXT,
    location        GEOGRAPHY(Point, 4326) NOT NULL,
    what3words      VARCHAR(100),
    is_default      BOOLEAN DEFAULT false,
    created_at      TIMESTAMPTZ DEFAULT now(),
    updated_at      TIMESTAMPTZ DEFAULT now(),
    deleted_at      TIMESTAMPTZ
);

CREATE INDEX idx_user_addresses_user_id ON user_addresses(user_id);
CREATE INDEX idx_user_addresses_location ON user_addresses USING GIST(location);
CREATE INDEX idx_user_addresses_city ON user_addresses(city);

-- 4. user_sessions
CREATE TABLE user_sessions (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id             UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash          VARCHAR(255) NOT NULL,
    device_info         JSONB,
    ip_address          INET,
    refresh_token_hash  VARCHAR(255),
    expires_at          TIMESTAMPTZ NOT NULL,
    created_at          TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_user_sessions_user_id ON user_sessions(user_id);
CREATE INDEX idx_user_sessions_expires_at ON user_sessions(expires_at);

-- 5. family_accounts
CREATE TABLE family_accounts (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id        UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name            VARCHAR(100),
    monthly_budget  BIGINT,
    created_at      TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_family_accounts_owner_id ON family_accounts(owner_id);

-- 6. family_members
CREATE TABLE family_members (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    family_id       UUID NOT NULL REFERENCES family_accounts(id) ON DELETE CASCADE,
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role            VARCHAR(20) CHECK (role IN ('owner','adult','teen','child')),
    spending_limit  BIGINT,
    is_approved     BOOLEAN DEFAULT false,
    created_at      TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_family_members_family_id ON family_members(family_id);
CREATE INDEX idx_family_members_user_id ON family_members(user_id);

-- 7. user_passkeys
CREATE TABLE user_passkeys (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    credential_id   BYTEA NOT NULL UNIQUE,
    public_key      BYTEA NOT NULL,
    sign_count      INTEGER DEFAULT 0,
    device_name     VARCHAR(100),
    created_at      TIMESTAMPTZ DEFAULT now(),
    last_used_at    TIMESTAMPTZ
);

CREATE INDEX idx_user_passkeys_user_id ON user_passkeys(user_id);
