-- ============================================================================
-- Migration 000114: Delivery Group Orders
-- Separate from dine-in group orders (000105). Supports delivery/pickup
-- group ordering with split billing, payment links, and marketing capture.
-- ============================================================================

-- ═══════════ 1. Group Orders (master) ═══════════
CREATE TABLE IF NOT EXISTS group_orders (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id         UUID NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
    master_user_id      UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,

    share_code          VARCHAR(12) NOT NULL,
    invite_link         VARCHAR(500),
    qr_code_url         VARCHAR(500),

    order_type          VARCHAR(20) NOT NULL DEFAULT 'delivery'
                        CHECK (order_type IN ('delivery', 'pickup')),
    status              VARCHAR(20) NOT NULL DEFAULT 'open'
                        CHECK (status IN ('open', 'locked', 'submitted', 'completed', 'cancelled')),

    -- Delivery details (from master)
    address_id          UUID REFERENCES user_addresses(id),
    delivery_location   GEOGRAPHY(Point, 4326),
    delivery_address    TEXT,
    delivery_note       TEXT,

    -- Split billing
    bill_split_mode     VARCHAR(16) NOT NULL DEFAULT 'single'
                        CHECK (bill_split_mode IN ('single', 'equal', 'per_item')),

    -- Totals (BIGINT paisa, same as orders table)
    subtotal            BIGINT NOT NULL DEFAULT 0,
    delivery_fee        BIGINT NOT NULL DEFAULT 0,
    service_fee         BIGINT NOT NULL DEFAULT 0,
    tax_amount          BIGINT NOT NULL DEFAULT 0,
    discount_amount     BIGINT NOT NULL DEFAULT 0,
    total_amount        BIGINT NOT NULL DEFAULT 0,

    -- Timing
    deadline            TIMESTAMPTZ,
    max_members         INTEGER DEFAULT 10,
    order_id            UUID,

    -- Metadata
    metadata            JSONB DEFAULT '{}',
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_group_orders_share_code
    ON group_orders(share_code);
CREATE INDEX IF NOT EXISTS idx_group_orders_master
    ON group_orders(master_user_id, status);
CREATE INDEX IF NOT EXISTS idx_group_orders_merchant
    ON group_orders(merchant_id, status);
CREATE INDEX IF NOT EXISTS idx_group_orders_created
    ON group_orders(created_at DESC);

-- ═══════════ 2. Group Members ═══════════
CREATE TABLE IF NOT EXISTS group_order_members (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    group_order_id      UUID NOT NULL REFERENCES group_orders(id) ON DELETE CASCADE,
    user_id             UUID REFERENCES users(id) ON DELETE SET NULL,

    -- Guest support (non-registered users join via link)
    guest_name          VARCHAR(100),
    guest_phone         VARCHAR(20),

    role                VARCHAR(16) NOT NULL DEFAULT 'member'
                        CHECK (role IN ('master', 'member')),
    status              VARCHAR(16) NOT NULL DEFAULT 'browsing'
                        CHECK (status IN ('browsing', 'ready', 'paid', 'removed')),

    -- Trust & payment policy
    is_trusted          BOOLEAN NOT NULL DEFAULT FALSE,
    order_count         INTEGER NOT NULL DEFAULT 0,
    payment_method      VARCHAR(20)
                        CHECK (payment_method IN ('card', 'wallet', 'bkash', 'nagad', 'cod')),

    -- Member subtotal
    subtotal            BIGINT NOT NULL DEFAULT 0,
    share_amount        BIGINT NOT NULL DEFAULT 0,

    -- Marketing capture
    device_fingerprint  VARCHAR(255),
    device_info         JSONB DEFAULT '{}',
    referral_source     VARCHAR(100),

    joined_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    ready_at            TIMESTAMPTZ,
    paid_at             TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_group_members_group
    ON group_order_members(group_order_id);
CREATE INDEX IF NOT EXISTS idx_group_members_user
    ON group_order_members(user_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_group_members_user_group
    ON group_order_members(group_order_id, user_id) WHERE user_id IS NOT NULL;

-- ═══════════ 3. Group Order Items ═══════════
CREATE TABLE IF NOT EXISTS group_order_items (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    group_order_id      UUID NOT NULL REFERENCES group_orders(id) ON DELETE CASCADE,
    member_id           UUID NOT NULL REFERENCES group_order_members(id) ON DELETE CASCADE,

    product_id          UUID NOT NULL,
    variant_id          UUID,
    product_name        VARCHAR(255) NOT NULL,
    product_name_bn     VARCHAR(255),
    product_image_url   VARCHAR(500),

    quantity            INTEGER NOT NULL DEFAULT 1 CHECK (quantity > 0),
    unit_price          BIGINT NOT NULL,
    total_price         BIGINT NOT NULL,

    special_instructions TEXT,
    addons              JSONB DEFAULT '[]',

    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_group_items_group
    ON group_order_items(group_order_id);
CREATE INDEX IF NOT EXISTS idx_group_items_member
    ON group_order_items(member_id);

-- ═══════════ 4. Group Order Payments ═══════════
CREATE TABLE IF NOT EXISTS group_order_payments (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    group_order_id      UUID NOT NULL REFERENCES group_orders(id) ON DELETE CASCADE,
    member_id           UUID NOT NULL REFERENCES group_order_members(id) ON DELETE CASCADE,

    amount              BIGINT NOT NULL,
    payment_method      VARCHAR(20) NOT NULL
                        CHECK (payment_method IN ('card', 'wallet', 'bkash', 'nagad', 'cod')),
    payment_status      VARCHAR(20) NOT NULL DEFAULT 'pending'
                        CHECK (payment_status IN ('pending', 'processing', 'paid', 'failed', 'refunded')),

    -- Payment link for push/SMS
    payment_link        VARCHAR(500),
    payment_link_sent   BOOLEAN NOT NULL DEFAULT FALSE,
    payment_link_sent_at TIMESTAMPTZ,
    payment_link_opened_at TIMESTAMPTZ,

    transaction_id      VARCHAR(100),
    gateway_response    JSONB DEFAULT '{}',

    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    paid_at             TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_group_payments_group
    ON group_order_payments(group_order_id);
CREATE INDEX IF NOT EXISTS idx_group_payments_member
    ON group_order_payments(member_id);
CREATE INDEX IF NOT EXISTS idx_group_payments_status
    ON group_order_payments(payment_status);

-- ═══════════ 5. Triggers for updated_at ═══════════
CREATE OR REPLACE FUNCTION update_group_orders_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = now();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_group_orders_updated_at
    BEFORE UPDATE ON group_orders
    FOR EACH ROW EXECUTE FUNCTION update_group_orders_updated_at();

CREATE TRIGGER trg_group_order_items_updated_at
    BEFORE UPDATE ON group_order_items
    FOR EACH ROW EXECUTE FUNCTION update_group_orders_updated_at();
