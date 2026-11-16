-- ============================================================================
-- Migration 000008: Promotions & Coupons (3 tables)
-- ============================================================================

-- 1. coupons
CREATE TABLE coupons (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code                VARCHAR(50) UNIQUE NOT NULL,
    title               VARCHAR(200) NOT NULL,
    title_bn            VARCHAR(200),
    description         TEXT,
    type                VARCHAR(20) CHECK (type IN ('percentage','fixed','free_delivery','bogo','cashback')),
    value               BIGINT NOT NULL,
    max_discount        BIGINT,
    min_order_amount    BIGINT,
    max_uses_total      INTEGER,
    max_uses_per_user   INTEGER DEFAULT 1,
    used_count          INTEGER DEFAULT 0,
    applicable_to       VARCHAR(20) CHECK (applicable_to IN ('all','food','grocery','pharmacy','specific_merchants')),
    merchant_ids        UUID[],
    city_ids            UUID[],
    zone_ids            UUID[],
    user_segment        VARCHAR(30),
    starts_at           TIMESTAMPTZ NOT NULL,
    expires_at          TIMESTAMPTZ NOT NULL,
    is_active           BOOLEAN DEFAULT true,
    created_by          UUID REFERENCES users(id),
    created_at          TIMESTAMPTZ DEFAULT now(),
    updated_at          TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_coupons_code ON coupons(code);
CREATE INDEX idx_coupons_is_active ON coupons(is_active);
CREATE INDEX idx_coupons_starts_at ON coupons(starts_at);
CREATE INDEX idx_coupons_expires_at ON coupons(expires_at);
CREATE INDEX idx_coupons_applicable_to ON coupons(applicable_to);

-- Add FK from orders.coupon_id now that coupons table exists
ALTER TABLE orders ADD CONSTRAINT fk_orders_coupon FOREIGN KEY (coupon_id) REFERENCES coupons(id);

-- 2. coupon_usages
CREATE TABLE coupon_usages (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    coupon_id       UUID NOT NULL REFERENCES coupons(id) ON DELETE CASCADE,
    user_id         UUID NOT NULL REFERENCES users(id),
    order_id        UUID NOT NULL,
    discount_amount BIGINT NOT NULL,
    created_at      TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_coupon_usages_coupon_id ON coupon_usages(coupon_id);
CREATE INDEX idx_coupon_usages_user_id ON coupon_usages(user_id);
CREATE INDEX idx_coupon_usages_coupon_user ON coupon_usages(coupon_id, user_id);

-- 3. flash_sales
CREATE TABLE flash_sales (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title           VARCHAR(200) NOT NULL,
    title_bn        VARCHAR(200),
    merchant_id     UUID REFERENCES merchants(id),
    product_ids     UUID[],
    discount_type   VARCHAR(20) CHECK (discount_type IN ('percentage','fixed')),
    discount_value  BIGINT,
    starts_at       TIMESTAMPTZ NOT NULL,
    ends_at         TIMESTAMPTZ NOT NULL,
    max_orders      INTEGER,
    used_count      INTEGER DEFAULT 0,
    is_active       BOOLEAN DEFAULT true,
    created_at      TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_flash_sales_merchant_id ON flash_sales(merchant_id);
CREATE INDEX idx_flash_sales_is_active ON flash_sales(is_active);
