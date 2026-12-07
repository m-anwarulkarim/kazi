BEGIN;

-- 1. Users for the new merchants
INSERT INTO users (id, phone, email, full_name, role, status, phone_verified, email_verified)
VALUES
  ('a0000000-0000-0000-0000-000000000030', '+8801700000030', 'sultans@kazi.local', 'Sultan''s Dine Manager', 'merchant', 'active', true, true),
  ('a0000000-0000-0000-0000-000000000031', '+8801700000031', 'chillox@kazi.local', 'Chillox Banani Manager', 'merchant', 'active', true, true),
  ('a0000000-0000-0000-0000-000000000032', '+8801700000032', 'pizzahut@kazi.local', 'Pizza Hut Manager', 'merchant', 'active', true, true),
  ('a0000000-0000-0000-0000-000000000033', '+8801700000033', 'starkabab@kazi.local', 'Star Kabab Manager', 'merchant', 'active', true, true),
  ('a0000000-0000-0000-0000-000000000034', '+8801700000034', 'madchef@kazi.local', 'Madchef Dhanmondi Manager', 'merchant', 'active', true, true)
ON CONFLICT (id) DO UPDATE SET
  full_name = EXCLUDED.full_name,
  email = EXCLUDED.email;

-- 2. Merchants
INSERT INTO merchants (
  id, user_id, business_name, slug, business_type, description,
  location, full_address, city_id, zone_id, commission_rate,
  is_verified, is_featured, status, rating_avg, rating_count, prep_time_avg,
  cover_image_url, logo_url
)
VALUES
  (
    'b0000000-0000-0000-0000-000000000030',
    'a0000000-0000-0000-0000-000000000030',
    'Sultan''s Dine - Dhanmondi',
    'sultans-dine',
    'restaurant',
    'The king of authentic Basmati Kacchi Biryani, Shahi Morog Polao, Rezala, and Firni.',
    ST_SetSRID(ST_MakePoint(90.3750, 23.7470), 4326),
    'House 43, Road 9A, Satmasjid Road, Dhanmondi, Dhaka 1209',
    'c1000000-0000-0000-0000-000000000001',
    'c2000000-0000-0000-0000-000000000001',
    18.00, true, true, 'active', 4.9, 1250, 25,
    'https://images.unsplash.com/photo-1589302168068-964664d93dc0?w=1200&auto=format&fit=crop&q=80',
    'https://images.unsplash.com/photo-1589302168068-964664d93dc0?w=120&auto=format&fit=crop&q=80'
  ),
  (
    'b0000000-0000-0000-0000-000000000031',
    'a0000000-0000-0000-0000-000000000031',
    'Chillox - Banani',
    'chillox',
    'restaurant',
    'Mouthwatering juicy gourmet beef burgers, crispy chicken, and spicy naga wings.',
    ST_SetSRID(ST_MakePoint(90.4045, 23.7942), 4326),
    'Road 11, Block D, Banani, Dhaka 1213',
    'c1000000-0000-0000-0000-000000000001',
    'c2000000-0000-0000-0000-000000000001',
    18.00, true, true, 'active', 4.8, 980, 20,
    'https://images.unsplash.com/photo-1568901346375-23c9450c58cd?w=1200&auto=format&fit=crop&q=80',
    'https://images.unsplash.com/photo-1568901346375-23c9450c58cd?w=120&auto=format&fit=crop&q=80'
  ),
  (
    'b0000000-0000-0000-0000-000000000032',
    'a0000000-0000-0000-0000-000000000032',
    'Pizza Hut - Dhanmondi',
    'pizza-hut',
    'restaurant',
    'World-famous Pan Pizzas, cheesy stuffed crusts, pastas, and garlic bread.',
    ST_SetSRID(ST_MakePoint(90.3742, 23.7461), 4326),
    'Road 27 (Old), Dhanmondi, Dhaka 1209',
    'c1000000-0000-0000-0000-000000000001',
    'c2000000-0000-0000-0000-000000000001',
    20.00, true, true, 'active', 4.7, 850, 25,
    'https://images.unsplash.com/photo-1513104890138-7c749659a591?w=1200&auto=format&fit=crop&q=80',
    'https://images.unsplash.com/photo-1513104890138-7c749659a591?w=120&auto=format&fit=crop&q=80'
  ),
  (
    'b0000000-0000-0000-0000-000000000033',
    'a0000000-0000-0000-0000-000000000033',
    'Star Kabab - Dhanmondi',
    'star-kabab',
    'restaurant',
    'Classic Dhakaiya Kacchi Biryani, mutton leg roast, grilled kebabs, and famous faluda.',
    ST_SetSRID(ST_MakePoint(90.3735, 23.7455), 4326),
    'House 22, Road 2, Dhanmondi, Dhaka 1205',
    'c1000000-0000-0000-0000-000000000001',
    'c2000000-0000-0000-0000-000000000001',
    15.00, true, true, 'active', 4.8, 1420, 20,
    'https://images.unsplash.com/photo-1555939594-58d7cb561ad1?w=1200&auto=format&fit=crop&q=80',
    'https://images.unsplash.com/photo-1555939594-58d7cb561ad1?w=120&auto=format&fit=crop&q=80'
  ),
  (
    'b0000000-0000-0000-0000-000000000034',
    'a0000000-0000-0000-0000-000000000034',
    'Madchef - Dhanmondi',
    'madchef',
    'restaurant',
    'Artisanal handcrafted burgers, signature BBQ chicken, and cheesy poutine.',
    ST_SetSRID(ST_MakePoint(90.3755, 23.7480), 4326),
    'Navana Square, Road 11A, Dhanmondi, Dhaka 1209',
    'c1000000-0000-0000-0000-000000000001',
    'c2000000-0000-0000-0000-000000000001',
    18.00, true, true, 'active', 4.7, 670, 25,
    'https://images.unsplash.com/photo-1550547660-d9450f859349?w=1200&auto=format&fit=crop&q=80',
    'https://images.unsplash.com/photo-1550547660-d9450f859349?w=120&auto=format&fit=crop&q=80'
  )
ON CONFLICT (id) DO UPDATE SET
  business_name = EXCLUDED.business_name,
  slug = EXCLUDED.slug,
  status = 'active',
  rating_avg = EXCLUDED.rating_avg;

-- 3. Categories for Sultan's Dine
INSERT INTO product_categories (id, merchant_id, name, name_bn, sort_order, is_active)
VALUES
  ('d0000000-0000-0000-0000-000000000030', 'b0000000-0000-0000-0000-000000000030', 'Kacchi & Biryani', 'কাচ্চি ও বিরিয়ানি', 1, true),
  ('d0000000-0000-0000-0000-000000000031', 'b0000000-0000-0000-0000-000000000030', 'Sides & Desserts', 'সাইডস ও মিষ্টি', 2, true),
  ('d0000000-0000-0000-0000-000000000032', 'b0000000-0000-0000-0000-000000000031', 'Burgers & Wings', 'বার্গার ও উইংস', 1, true),
  ('d0000000-0000-0000-0000-000000000033', 'b0000000-0000-0000-0000-000000000032', 'Pizzas & Pastas', 'পিজ্জা ও পাস্তা', 1, true),
  ('d0000000-0000-0000-0000-000000000034', 'b0000000-0000-0000-0000-000000000033', 'Kabab & Biryani', 'কাবাব ও বিরিয়ানি', 1, true),
  ('d0000000-0000-0000-0000-000000000035', 'b0000000-0000-0000-0000-000000000034', 'Burgers & Fries', 'বার্গার ও ফ্রাইস', 1, true)
ON CONFLICT (id) DO NOTHING;

-- 4. Products for Sultan's Dine & Others
INSERT INTO products (
  id, merchant_id, category_id, name, name_bn, description, description_bn,
  price, compare_at_price, image_urls, is_available, is_featured, status
)
VALUES
  -- Sultan's Dine Dishes
  (
    'e0000000-0000-0000-0000-000000000030',
    'b0000000-0000-0000-0000-000000000030',
    'd0000000-0000-0000-0000-000000000030',
    'Sultan''s Basmati Kacchi Biryani',
    'সুলতান্স বাসমতি কাচ্চি বিরিয়ানি',
    'Authentic premium basmati rice cooked with tender mutton piece, soft potato, and aromatic shahi spices.',
    'রসালো খাসির মাংস, সেদ্ধ আলু ও সুগন্ধি বাসমতি চালে তৈরি শাহী কাচ্চি।',
    38000, 42000,
    ARRAY['https://images.unsplash.com/photo-1589302168068-964664d93dc0?w=600&auto=format&fit=crop&q=80'],
    true, true, 'active'
  ),
  (
    'e0000000-0000-0000-0000-000000000031',
    'b0000000-0000-0000-0000-000000000030',
    'd0000000-0000-0000-0000-000000000030',
    'Sultan''s Kacchi Khadok Platter',
    'সুলতান্স কাচ্চি খাদক প্ল্যাটার',
    'Special platter with 2 pieces mutton kacchi, 1 piece jali kabab, firni, and a cold borhani.',
    '২ পিস খাসির কাচ্চি, ১টি জালি কাবাব, শাহী ফিরনি ও ঠাণ্ডা বোরহানি।',
    52000, 58000,
    ARRAY['https://images.unsplash.com/photo-1563379091339-03b21ab4a4f8?w=600&auto=format&fit=crop&q=80'],
    true, true, 'active'
  ),
  (
    'e0000000-0000-0000-0000-000000000032',
    'b0000000-0000-0000-0000-000000000030',
    'd0000000-0000-0000-0000-000000000030',
    'Shahi Morog Polao',
    'শাহী মোরগ পোলাও',
    'Traditional Chinigura polao with a quarter piece tender country chicken and rich gravy.',
    'চিনিগুঁড়া সুগন্ধি চাল ও রসালো দেশি মুরগির ঐতিহ্যবাহী মোরগ পোলাও।',
    28000, 31000,
    ARRAY['https://images.unsplash.com/photo-1546833999-b9f581a1996d?w=600&auto=format&fit=crop&q=80'],
    true, false, 'active'
  ),
  (
    'e0000000-0000-0000-0000-000000000033',
    'b0000000-0000-0000-0000-000000000030',
    'd0000000-0000-0000-0000-000000000031',
    'Sultan''s Special Beef Rezala',
    'সুলতান্স স্পেশাল বিফ রেজালা',
    'Slow-cooked succulent beef in rich yogurt, nuts, and Mughlai aromatic gravy.',
    'দই ও বাদাম বাটায় রান্না করা ঐতিহ্যবাহী ঘন ও সুস্বাদু বিফ রেজালা।',
    24000, NULL,
    ARRAY['https://images.unsplash.com/photo-1546833999-b9f581a1996d?w=600&auto=format&fit=crop&q=80'],
    true, false, 'active'
  ),
  (
    'e0000000-0000-0000-0000-000000000034',
    'b0000000-0000-0000-0000-000000000030',
    'd0000000-0000-0000-0000-000000000031',
    'Traditional Borhani (250ml)',
    'ঐতিহ্যবাহী বোরহানি (২৫০ মি.লি.)',
    'Refreshing spiced yogurt drink blended with mint, coriander, mustard, and green chili.',
    'টক দই, পুদিনা পাতা ও শাহী মসলার দারুণ রিফ্রেশিং বোরহানি।',
    8000, NULL,
    ARRAY['https://images.unsplash.com/photo-1556881286-fc6915169721?w=600&auto=format&fit=crop&q=80'],
    true, false, 'active'
  ),
  (
    'e0000000-0000-0000-0000-000000000035',
    'b0000000-0000-0000-0000-000000000030',
    'd0000000-0000-0000-0000-000000000031',
    'Shahi Jafarani Firni',
    'শাহী জাফরানি ফিরni',
    'Rich milk pudding infused with saffron, cardamom, pistachio, and raisins in earthen cup.',
    'জাফরান ও বাদাম সহযোগে তৈরি মাটির পাত্রের খাঁটি শাহী ফিরনি।',
    7000, NULL,
    ARRAY['https://images.unsplash.com/photo-1578985545062-69928b1d9587?w=600&auto=format&fit=crop&q=80'],
    true, false, 'active'
  ),
  -- Chillox Dishes
  (
    'e0000000-0000-0000-0000-000000000036',
    'b0000000-0000-0000-0000-000000000031',
    'd0000000-0000-0000-0000-000000000032',
    'Chillox Classic Beef Burger',
    'চিলক্স ক্লাসিক বিফ বার্গার',
    'Grilled juicy beef patty topped with melted cheddar, lettuce, pickles, and signature burger sauce.',
    'রসালো গ্রিল্ড বিফ প্যাটি, গলিত চেডার চিজ ও স্পেশাল চিলক্স সস।',
    28000, 32000,
    ARRAY['https://images.unsplash.com/photo-1568901346375-23c9450c58cd?w=600&auto=format&fit=crop&q=80'],
    true, true, 'active'
  ),
  (
    'e0000000-0000-0000-0000-000000000037',
    'b0000000-0000-0000-0000-000000000031',
    'd0000000-0000-0000-0000-000000000032',
    'Naga Drums & Wings (6 pcs)',
    'নাগা ড্রামস ও উইংস (৬ পিস)',
    'Crispy golden fried chicken wings tossed in fiery ghost pepper (Naga) sauce.',
    'মুচমুচে ফ্রাইড চিকেন উইংস খাঁটি নাগা মরিচের স্পাইসি সসে মাখানো।',
    26000, NULL,
    ARRAY['https://images.unsplash.com/photo-1569058242253-92a9c755a0ec?w=600&auto=format&fit=crop&q=80'],
    true, false, 'active'
  ),
  -- Pizza Hut Dishes
  (
    'e0000000-0000-0000-0000-000000000038',
    'b0000000-0000-0000-0000-000000000032',
    'd0000000-0000-0000-0000-000000000033',
    'Super Supreme Beef Pizza (Medium)',
    'সুপার সুপ্রিম বিফ পিজ্জা (মিডিয়াম)',
    'Loaded with seasoned beef, pepperoni, mushrooms, green peppers, onions, and black olives.',
    'বিফ, পেপারোনি, মাশরুম ও মোজারেলা চিজের বিখ্যাত প্যান পিজ্জা।',
    69000, 75000,
    ARRAY['https://images.unsplash.com/photo-1513104890138-7c749659a591?w=600&auto=format&fit=crop&q=80'],
    true, true, 'active'
  ),
  -- Star Kabab Dishes
  (
    'e0000000-0000-0000-0000-000000000039',
    'b0000000-0000-0000-0000-000000000033',
    'd0000000-0000-0000-0000-000000000034',
    'Star Mutton Kacchi Biryani',
    'স্টার খাসির কাচ্চি বিরিয়ানি',
    'Classic Old Dhaka style mutton kacchi biryani with soft potato and salad.',
    'ঐতিহ্যবাহী পুরান ঢাকা স্টাইলের খাঁটি খাসির কাচ্চি বিরিয়ানি।',
    34000, NULL,
    ARRAY['https://images.unsplash.com/photo-1555939594-58d7cb561ad1?w=600&auto=format&fit=crop&q=80'],
    true, true, 'active'
  ),
  (
    'e0000000-0000-0000-0000-000000000040',
    'b0000000-0000-0000-0000-000000000033',
    'd0000000-0000-0000-0000-000000000034',
    'Star Special Royal Faluda',
    'স্টার স্পেশাল রাজকীয় ফালুদা',
    'Signature cold dessert layered with noodles, sabudana, jelly, fresh fruits, and ice cream.',
    'আইসক্রিম, তাজা ফল, জেলি ও পেস্তা বাদামের শাহী ফালুদা।',
    16000, NULL,
    ARRAY['https://images.unsplash.com/photo-1563805042-7684c019e1cb?w=600&auto=format&fit=crop&q=80'],
    true, false, 'active'
  )
ON CONFLICT (id) DO UPDATE SET
  name = EXCLUDED.name,
  name_bn = EXCLUDED.name_bn,
  price = EXCLUDED.price,
  is_available = true;

COMMIT;
