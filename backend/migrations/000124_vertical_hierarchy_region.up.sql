-- Phase 3 & Phase 6: Parent-Child Hierarchy & Region/City Controls for business_types and service_items

ALTER TABLE business_types
    ADD COLUMN IF NOT EXISTS parent_id UUID NULL REFERENCES business_types(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS allowed_countries JSONB NOT NULL DEFAULT '[]'::jsonb,
    ADD COLUMN IF NOT EXISTS allowed_cities JSONB NOT NULL DEFAULT '[]'::jsonb;

CREATE INDEX IF NOT EXISTS idx_business_types_parent_id ON business_types(parent_id);

ALTER TABLE service_items
    ADD COLUMN IF NOT EXISTS parent_id UUID NULL REFERENCES service_items(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS allowed_countries JSONB NOT NULL DEFAULT '[]'::jsonb,
    ADD COLUMN IF NOT EXISTS allowed_cities JSONB NOT NULL DEFAULT '[]'::jsonb;

CREATE INDEX IF NOT EXISTS idx_service_items_parent_id ON service_items(parent_id);

-- Seed Retail parent and child business types (Super Store, Pound Store, Corner Shop)
INSERT INTO business_types (slug, label_en, label_bn, description_en, description_bn, icon, base_type, sort_order, is_active, is_system)
VALUES ('retail', 'Retail', 'রিটেইল', 'Super stores, pound stores & corner shops', 'সুপার স্টোর, পাউন্ড স্টোর ও কর্নার শপ', 'store', 'grocery_mart', 35, true, true)
ON CONFLICT (slug) DO NOTHING;

INSERT INTO business_types (slug, label_en, label_bn, description_en, description_bn, icon, base_type, sort_order, is_active, is_system, parent_id)
SELECT v.slug, v.label_en, v.label_bn, v.description_en, v.description_bn, v.icon, 'grocery_mart', v.sort_order, true, false, p.id
FROM (VALUES
    ('super_store', 'Super Store', 'সুপার স্টোর', 'Large supermarkets & hypermarkets', 'বড় সুপারমার্কেট ও হাইপারমার্কেট', 'shopping-bag', 36),
    ('pound_store', 'Pound Store', 'পাউন্ড স্টোর', 'Value & discount everyday stores', 'সাশ্রয়ী ও ডিসকাউন্ট নিত্যপণ্য স্টোর', 'tag', 37),
    ('corner_shop', 'Corner Shop', 'কর্নার শপ', 'Local neighbourhood convenience shops', 'স্থানীয় পাড়ার কনভিনিয়েন্স শপ', 'store', 38)
) AS v(slug, label_en, label_bn, description_en, description_bn, icon, sort_order)
CROSS JOIN (SELECT id FROM business_types WHERE slug = 'retail' LIMIT 1) AS p
ON CONFLICT (slug) DO NOTHING;
