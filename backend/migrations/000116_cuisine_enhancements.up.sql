-- 000116_cuisine_enhancements.up.sql
-- Enhance merchant_categories as the master Cuisine table, add product M2M tables
-- for multi-cuisine and multi-category product tagging, and seed 20 default cuisines.

ALTER TABLE merchant_categories
    ADD COLUMN IF NOT EXISTS cover_url      VARCHAR(500),
    ADD COLUMN IF NOT EXISTS description    TEXT,
    ADD COLUMN IF NOT EXISTS description_bn TEXT,
    ADD COLUMN IF NOT EXISTS color_hex      VARCHAR(7),
    ADD COLUMN IF NOT EXISTS is_featured    BOOLEAN NOT NULL DEFAULT false;

CREATE INDEX IF NOT EXISTS idx_mc_featured
    ON merchant_categories (is_featured) WHERE is_featured = true;

-- Dish <-> Cuisine many-to-many
CREATE TABLE IF NOT EXISTS product_cuisines (
    product_id UUID NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    cuisine_id UUID NOT NULL REFERENCES merchant_categories(id) ON DELETE CASCADE,
    PRIMARY KEY (product_id, cuisine_id)
);

CREATE INDEX IF NOT EXISTS idx_product_cuisines_cuisine ON product_cuisines (cuisine_id);
CREATE INDEX IF NOT EXISTS idx_product_cuisines_product ON product_cuisines (product_id);

-- Dish <-> Multiple Categories many-to-many
CREATE TABLE IF NOT EXISTS product_category_links (
    product_id  UUID NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    category_id UUID NOT NULL REFERENCES product_categories(id) ON DELETE CASCADE,
    is_primary  BOOLEAN NOT NULL DEFAULT false,
    PRIMARY KEY (product_id, category_id)
);

CREATE INDEX IF NOT EXISTS idx_pcl_category ON product_category_links (category_id);
CREATE INDEX IF NOT EXISTS idx_pcl_product  ON product_category_links (product_id);

-- Backfill existing single category_id into product_category_links
INSERT INTO product_category_links (product_id, category_id, is_primary)
SELECT id, category_id, true
FROM products
WHERE category_id IS NOT NULL
ON CONFLICT DO NOTHING;

-- Optional admin-configured suggested categories per cuisine
CREATE TABLE IF NOT EXISTS cuisine_category_suggestions (
    cuisine_id       UUID NOT NULL REFERENCES merchant_categories(id) ON DELETE CASCADE,
    category_name    VARCHAR(100) NOT NULL,
    category_name_bn VARCHAR(100),
    sort_order       INT NOT NULL DEFAULT 0,
    PRIMARY KEY (cuisine_id, category_name)
);

-- Seed 20 default cuisines (safe idempotent upsert on slug)
INSERT INTO merchant_categories (name, name_bn, slug, color_hex, sort_order, is_active, is_featured)
VALUES
    ('Bangladeshi',     'বাংলাদেশী',       'bangladeshi',     '#2E7D32', 1,  true, true),
    ('Mughlai',         'মুঘলাই',           'mughlai',         '#6A1B9A', 2,  true, true),
    ('Chinese',         'চাইনিজ',           'chinese',         '#E53935', 3,  true, true),
    ('Indian',          'ইন্ডিয়ান',         'indian',          '#FF6F00', 4,  true, true),
    ('Fast Food',       'ফাস্ট ফুড',        'fast-food',       '#FDD835', 5,  true, true),
    ('Thai',            'থাই',              'thai',            '#00897B', 6,  true, true),
    ('Italian',         'ইতালিয়ান',        'italian',         '#43A047', 7,  true, true),
    ('Japanese',        'জাপানিজ',          'japanese',        '#EC407A', 8,  true, false),
    ('Korean',          'কোরিয়ান',         'korean',          '#5C6BC0', 9,  true, false),
    ('Turkish',         'তুর্কিশ',          'turkish',         '#8D6E63', 10, true, false),
    ('Arabic',          'আরবিক',            'arabic',          '#FFB300', 11, true, false),
    ('Mexican',         'মেক্সিকান',        'mexican',         '#EF6C00', 12, true, false),
    ('Indo-Chinese',    'ইন্দো-চাইনিজ',     'indo-chinese',    '#D84315', 13, true, false),
    ('Continental',     'কন্টিনেন্টাল',     'continental',     '#1565C0', 14, true, false),
    ('BBQ & Grill',     'বিবিকিউ ও গ্রিল',  'bbq-and-grill',   '#BF360C', 15, true, true),
    ('Seafood',         'সি ফুড',           'seafood',         '#0097A7', 16, true, false),
    ('Dessert & Bakery','মিষ্টি ও বেকারি',  'dessert-bakery',  '#F48FB1', 17, true, false),
    ('Healthy & Diet',  'হেলদি ও ডায়েট',   'healthy-diet',    '#66BB6A', 18, true, false),
    ('Beverages',       'পানীয়',           'beverages',       '#42A5F5', 19, true, false),
    ('Street Food',     'স্ট্রিট ফুড',      'street-food',     '#FF7043', 20, true, false)
ON CONFLICT (slug) DO UPDATE SET
    name_bn     = COALESCE(NULLIF(merchant_categories.name_bn, ''), EXCLUDED.name_bn),
    color_hex   = COALESCE(NULLIF(merchant_categories.color_hex, ''), EXCLUDED.color_hex),
    is_featured = merchant_categories.is_featured OR EXCLUDED.is_featured;
