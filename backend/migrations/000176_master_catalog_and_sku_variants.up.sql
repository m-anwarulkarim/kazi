-- 000175_master_catalog_and_sku_variants.up.sql
-- Introduces Global Master Catalog (master_products), store-copy linking (products.master_product_id),
-- and Retail SKU Variants (product_sku_variants) with per-variant SKU, barcode, price, and stock.

CREATE TABLE IF NOT EXISTS master_products (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    master_category_id UUID REFERENCES merchant_categories(id) ON DELETE SET NULL,
    vertical           VARCHAR(40) NOT NULL DEFAULT 'grocery_mart',
    service_slug       VARCHAR(64),
    name               VARCHAR(200) NOT NULL,
    name_bn            VARCHAR(200),
    brand              VARCHAR(120),
    sku                VARCHAR(100),
    barcode            VARCHAR(64),
    description        TEXT,
    images             VARCHAR(500)[] NOT NULL DEFAULT '{}',
    default_price      BIGINT NOT NULL DEFAULT 0,
    currency           VARCHAR(8) NOT NULL DEFAULT 'BDT',
    unit               VARCHAR(32),
    unit_value         NUMERIC(10,3),
    dietary_tags       VARCHAR(64)[] NOT NULL DEFAULT '{}',
    allergens          VARCHAR(64)[] NOT NULL DEFAULT '{}',
    is_active          BOOLEAN NOT NULL DEFAULT true,
    created_by         UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_master_products_vertical_active
    ON master_products (vertical, is_active, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_master_products_barcode
    ON master_products (barcode)
    WHERE barcode IS NOT NULL AND barcode <> '';

ALTER TABLE products
    ADD COLUMN IF NOT EXISTS master_product_id UUID REFERENCES master_products(id) ON DELETE SET NULL;

CREATE UNIQUE INDEX IF NOT EXISTS idx_products_merchant_master_unique
    ON products (merchant_id, master_product_id)
    WHERE master_product_id IS NOT NULL AND deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS product_sku_variants (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    product_id       UUID NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    name             VARCHAR(160) NOT NULL,
    attributes       JSONB NOT NULL DEFAULT '{}'::jsonb,
    sku              VARCHAR(100),
    barcode          VARCHAR(64),
    price            BIGINT NOT NULL DEFAULT 0,
    compare_at_price BIGINT,
    cost_price       BIGINT,
    stock_quantity   INT NOT NULL DEFAULT 0,
    is_available     BOOLEAN NOT NULL DEFAULT true,
    image_url        VARCHAR(500),
    sort_order       INT NOT NULL DEFAULT 0,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_product_sku_variants_product_id
    ON product_sku_variants (product_id, sort_order ASC);

CREATE INDEX IF NOT EXISTS idx_product_sku_variants_barcode
    ON product_sku_variants (barcode)
    WHERE barcode IS NOT NULL AND barcode <> '';

ALTER TABLE order_items
    ADD COLUMN IF NOT EXISTS variant_id UUID REFERENCES product_sku_variants(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS variant_name VARCHAR(160);
