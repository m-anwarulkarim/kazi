-- Product rails on the home page: "Order again", "Picked for you" and "Trending now", all as products.
-- Admins own them afterwards (reorder, hide, edit, remove) from Admin > Home sections; this only adds the
-- rows once and never overwrites a row an admin already has under the same key.
INSERT INTO home_sections (key, type, title_en, title_bn, subtitle_en, subtitle_bn, sort_order, config, is_system)
VALUES
    ('reorder-products', 'reorder', 'Order again', 'আবার অর্ডার করুন', 'Things you ordered before, ready to add in one tap', 'আগে যা অর্ডার করেছেন, এক ট্যাপে আবার নিন', 5, '{"limit":12}'::jsonb, false),
    ('recommended-products', 'recommended', 'Picked for you', 'আপনার জন্য বাছাই', 'Products from stores near you', 'আপনার কাছের দোকানের পণ্য', 15, '{"scope":"local","cards":"products","limit":12}'::jsonb, false),
    ('trending-products', 'trending', 'Trending now', 'এখন ট্রেন্ডিং', 'What people near you are ordering this week', 'এই সপ্তাহে আপনার এলাকায় যা বেশি অর্ডার হচ্ছে', 55, '{"scope":"local","cards":"products","limit":12}'::jsonb, false)
ON CONFLICT (key) DO NOTHING;
