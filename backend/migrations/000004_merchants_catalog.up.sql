-- ============================================================================
-- Migration 000004: Merchants & Catalog (7 tables)
-- ============================================================================

-- 1. merchants
CREATE TABLE merchants (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id             UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    business_name       VARCHAR(200) NOT NULL,
    slug                VARCHAR(200) UNIQUE NOT NULL,
    business_type       VARCHAR(30) CHECK (business_type IN ('restaurant','grocery','pharmacy','fashion','electronics','retail','cloud_kitchen','dark_store')),
    description         TEXT,
    logo_url            VARCHAR(500),
    cover_image_url     VARCHAR(500),
    phone               VARCHAR(20),
    email               VARCHAR(255),
    location            GEOGRAPHY(Point, 4326) NOT NULL,
    full_address        TEXT,
    city_id             UUID REFERENCES cities(id),
    zone_id             UUID REFERENCES zones(id),
    tax_id              VARCHAR(100),
    bank_account        JSONB,
    commission_rate     NUMERIC(5,2) DEFAULT 20.00,
    is_verified         BOOLEAN DEFAULT false,
    is_featured         BOOLEAN DEFAULT false,
    status              VARCHAR(20) DEFAULT 'pending' CHECK (status IN ('pending','active','suspended','closed')),
    rating_avg          NUMERIC(3,2) DEFAULT 0,
    rating_count        INTEGER DEFAULT 0,
    prep_time_avg       INTEGER,
    operating_hours     JSONB,
    config              JSONB,
    created_at          TIMESTAMPTZ DEFAULT now(),
    updated_at          TIMESTAMPTZ DEFAULT now(),
    deleted_at          TIMESTAMPTZ
);

CREATE INDEX idx_merchants_user_id ON merchants(user_id);
CREATE INDEX idx_merchants_location ON merchants USING GIST(location);
CREATE INDEX idx_merchants_city_id ON merchants(city_id);
CREATE INDEX idx_merchants_zone_id ON merchants(zone_id);
CREATE INDEX idx_merchants_business_type ON merchants(business_type);
CREATE INDEX idx_merchants_status ON merchants(status);
CREATE INDEX idx_merchants_rating_avg ON merchants(rating_avg);
CREATE INDEX idx_merchants_slug ON merchants(slug);

-- 2. merchant_categories
CREATE TABLE merchant_categories (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name            VARCHAR(100) NOT NULL,
    name_bn         VARCHAR(100),
    slug            VARCHAR(100) UNIQUE NOT NULL,
    parent_id       UUID REFERENCES merchant_categories(id),
    icon_url        VARCHAR(500),
    sort_order      INTEGER DEFAULT 0,
    is_active       BOOLEAN DEFAULT true
);

CREATE INDEX idx_merchant_categories_parent ON merchant_categories(parent_id);

-- 3. merchant_category_map
CREATE TABLE merchant_category_map (
    merchant_id     UUID NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
    category_id     UUID NOT NULL REFERENCES merchant_categories(id) ON DELETE CASCADE,
    PRIMARY KEY (merchant_id, category_id)
);

-- 4. product_categories
CREATE TABLE product_categories (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id     UUID NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
    name            VARCHAR(100) NOT NULL,
    name_bn         VARCHAR(100),
    sort_order      INTEGER DEFAULT 0,
    is_active       BOOLEAN DEFAULT true,
    schedule        JSONB
);

CREATE INDEX idx_product_categories_merchant_id ON product_categories(merchant_id);

-- 5. products
CREATE TABLE products (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id         UUID NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
    category_id         UUID REFERENCES product_categories(id),
    name                VARCHAR(200) NOT NULL,
    name_bn             VARCHAR(200),
    description         TEXT,
    description_bn      TEXT,
    sku                 VARCHAR(100),
    price               BIGINT NOT NULL,
    compare_at_price    BIGINT,
    cost_price          BIGINT,
    currency            VARCHAR(3) DEFAULT 'BDT',
    image_urls          VARCHAR(500)[],
    unit                VARCHAR(20),
    unit_value          NUMERIC(10,3),
    stock_quantity      INTEGER,
    track_stock         BOOLEAN DEFAULT false,
    is_available        BOOLEAN DEFAULT true,
    is_featured         BOOLEAN DEFAULT false,
    dietary_tags        VARCHAR[],
    nutritional_info    JSONB,
    allergens           VARCHAR[],
    prep_time_min       INTEGER,
    sort_order          INTEGER DEFAULT 0,
    status              VARCHAR(20) DEFAULT 'active' CHECK (status IN ('active','draft','archived')),
    created_at          TIMESTAMPTZ DEFAULT now(),
    updated_at          TIMESTAMPTZ DEFAULT now(),
    deleted_at          TIMESTAMPTZ
);

CREATE INDEX idx_products_merchant_id ON products(merchant_id);
CREATE INDEX idx_products_category_id ON products(category_id);
CREATE INDEX idx_products_status ON products(status);
CREATE INDEX idx_products_is_available ON products(is_available);
CREATE INDEX idx_products_price ON products(price);
CREATE INDEX idx_products_dietary_tags ON products USING GIN(dietary_tags);
CREATE INDEX idx_products_name_trgm ON products USING GIN(name gin_trgm_ops);

-- 6. product_variants
CREATE TABLE product_variants (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    product_id      UUID NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    name            VARCHAR(100) NOT NULL,
    name_bn         VARCHAR(100),
    is_required     BOOLEAN DEFAULT false,
    min_select      INTEGER DEFAULT 0,
    max_select      INTEGER DEFAULT 1,
    sort_order      INTEGER DEFAULT 0
);

CREATE INDEX idx_product_variants_product_id ON product_variants(product_id);

-- 7. product_variant_options
CREATE TABLE product_variant_options (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    variant_id      UUID NOT NULL REFERENCES product_variants(id) ON DELETE CASCADE,
    name            VARCHAR(100) NOT NULL,
    name_bn         VARCHAR(100),
    price_modifier  BIGINT DEFAULT 0,
    is_default      BOOLEAN DEFAULT false,
    is_available    BOOLEAN DEFAULT true,
    sort_order      INTEGER DEFAULT 0
);

CREATE INDEX idx_product_variant_options_variant_id ON product_variant_options(variant_id);

-- 8. product_addons
CREATE TABLE product_addons (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    product_id      UUID NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    name            VARCHAR(100) NOT NULL,
    name_bn         VARCHAR(100),
    price           BIGINT NOT NULL,
    is_available    BOOLEAN DEFAULT true,
    sort_order      INTEGER DEFAULT 0
);

CREATE INDEX idx_product_addons_product_id ON product_addons(product_id);
