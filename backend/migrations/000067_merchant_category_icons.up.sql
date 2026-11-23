-- Populate merchant_categories with icon images so the food-page category
-- slider can render real data instead of a hardcoded frontend array.
-- Idempotent: works whether dev_seed.sql has already inserted these rows or not.
INSERT INTO merchant_categories (name, name_bn, slug, icon_url, sort_order, is_active) VALUES
('Bengali',        'বাঙালি',         'bengali',        'https://images.unsplash.com/photo-1585937421612-70a008356fbe?w=500&auto=format&fit=crop&q=80', 1, true),
('Chinese',        'চাইনিজ',        'chinese',        'https://images.unsplash.com/photo-1555949258-eb67b1ef0ceb?w=500&auto=format&fit=crop&q=80', 2, true),
('Indian',         'ইন্ডিয়ান',      'indian',         'https://images.unsplash.com/photo-1546833999-b9f581a1996d?w=500&auto=format&fit=crop&q=80', 3, true),
('Pizza',          'পিৎজা',          'pizza',          'https://images.unsplash.com/photo-1513104890138-7c749659a591?w=500&auto=format&fit=crop&q=80', 4, true),
('Burger',         'বার্গার',         'burger',         'https://images.unsplash.com/photo-1568901346375-23c9450c58cd?w=500&auto=format&fit=crop&q=80', 5, true),
('Fast Food',      'ফাস্ট ফুড',     'fast-food',      'https://images.unsplash.com/photo-1626082927389-6cd097cdc6ec?w=500&auto=format&fit=crop&q=80', 6, true),
('Biryani',        'বিরিয়ানি',      'biryani',        'https://images.unsplash.com/photo-1563379091339-03b21ab4a4f8?w=500&auto=format&fit=crop&q=80', 7, true),
('Sweets',         'মিষ্টি',          'sweets',         'https://images.unsplash.com/photo-1578985545062-69928b1d9587?w=500&auto=format&fit=crop&q=80', 8, true),
('Healthy',        'হেলদি',          'healthy',        'https://images.unsplash.com/photo-1512621776951-a57141f2eefd?w=500&auto=format&fit=crop&q=80', 9, true),
('Middle Eastern', 'মিডল ইস্টার্ন',  'middle-eastern', 'https://images.unsplash.com/photo-1626700051175-6818013e1d4f?w=500&auto=format&fit=crop&q=80', 10, true),
('Cafe & Tea',     'ক্যাফে ও চা',   'cafe-tea',       'https://images.unsplash.com/photo-1517256064527-09c73fc73e38?w=500&auto=format&fit=crop&q=80', 11, true),
('Grocery',        'গ্রোসারি',       'grocery',        'https://images.unsplash.com/photo-1542838132-92c53300491e?w=500&auto=format&fit=crop&q=80', 12, true)
ON CONFLICT (slug) DO UPDATE SET
    icon_url = EXCLUDED.icon_url,
    name = EXCLUDED.name,
    name_bn = EXCLUDED.name_bn,
    sort_order = EXCLUDED.sort_order,
    is_active = true;
