-- Homepage composition: an ordered, admin-editable list of sections.
CREATE TABLE IF NOT EXISTS home_sections (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    key               VARCHAR(60) NOT NULL UNIQUE,
    type              VARCHAR(30) NOT NULL,
    title_en          VARCHAR(120) NOT NULL DEFAULT '',
    title_bn          VARCHAR(120) NOT NULL DEFAULT '',
    subtitle_en       VARCHAR(200) NOT NULL DEFAULT '',
    subtitle_bn       VARCHAR(200) NOT NULL DEFAULT '',
    sort_order        INT NOT NULL DEFAULT 100,
    is_active         BOOLEAN NOT NULL DEFAULT true,
    is_system         BOOLEAN NOT NULL DEFAULT false,
    config            JSONB NOT NULL DEFAULT '{}'::jsonb,
    allowed_countries JSONB NOT NULL DEFAULT '[]'::jsonb,
    allowed_cities    JSONB NOT NULL DEFAULT '[]'::jsonb,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_home_sections_order ON home_sections (is_active, sort_order);

-- Default layout (the app also seeds this on first start when the table is empty).
INSERT INTO home_sections (key, type, title_en, title_bn, subtitle_en, subtitle_bn, sort_order, config, is_system)
SELECT * FROM (VALUES
    ('recommended', 'recommended', 'Recommended for you', 'আপনার জন্য সাজেস্টেড', 'Stores picked from what you like and what is near you', 'আপনার পছন্দ ও কাছের স্টোর থেকে বাছাই', 10, '{"limit":12}'::jsonb, true),
    ('services', 'services', 'Everything you need, in one tap', 'সবকিছু এক ট্যাপে', '', '', 20, '{}'::jsonb, true),
    ('ad-home-1', 'ad_slot', '', '', '', '', 30, '{"placement":"banner","limit":3}'::jsonb, true),
    ('global-services', 'global_services', 'Available Worldwide', 'বিশ্বব্যাপী সেবা', '', '', 40, '{}'::jsonb, true),
    ('collection', 'collection_teaser', 'Collection — every product in one place', 'কালেকশন — সব প্রোডাক্ট এক জায়গায়', 'Local stores and worldwide shipping together', 'লোকাল স্টোর ও গ্লোবাল শিপিং একসাথে', 50, '{"href":"/food?mode=collection"}'::jsonb, true),
    ('food-near-you', 'category_stores', 'Food near you', 'আপনার কাছের খাবার', '', '', 60, '{"business_type":"restaurant","limit":12,"href":"/food"}'::jsonb, true),
    ('trending', 'trending', 'Trending this week', 'এই সপ্তাহের ট্রেন্ডিং', '', '', 70, '{"limit":12}'::jsonb, true),
    ('popular', 'popular', 'All-time popular', 'সর্বকালের জনপ্রিয়', '', '', 80, '{"limit":12}'::jsonb, true),
    ('ad-home-2', 'ad_slot', '', '', '', '', 90, '{"placement":"featured","limit":3}'::jsonb, true),
    ('trust', 'trust', '', '', '', '', 100, '{}'::jsonb, true)
) AS v(key, type, title_en, title_bn, subtitle_en, subtitle_bn, sort_order, config, is_system)
WHERE NOT EXISTS (SELECT 1 FROM home_sections);
