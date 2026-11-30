-- Update Product Categories with clean UTF-8
UPDATE product_categories SET name_bn = 'শাহী বিরিয়ানি ও রাইস' WHERE id = 'c1111111-1111-4111-8111-111111111111';
UPDATE product_categories SET name_bn = 'বার্গার ও ফাস্টফুড' WHERE id = 'c2222222-2222-4222-8222-222222222222';
UPDATE product_categories SET name_bn = 'মিষ্টি ও পানীয়' WHERE id = 'c3333333-3333-4333-8333-333333333333';
UPDATE product_categories SET name_bn = 'গ্লোবাল স্পেশাল ও প্যাকেটজাত ফুড' WHERE id = 'c4444444-4444-4444-8444-444444444444';

-- Insert or Update Products for Haq Plus
INSERT INTO products (
  id, merchant_id, category_id, name, name_bn, description, description_bn,
  price, compare_at_price, currency, image_urls, unit, stock_quantity, stock_qty,
  track_stock, is_available, is_featured, dietary_tags, prep_time_min, sort_order, status
) VALUES
(
  '11111111-1111-4111-8111-111111111101',
  '119d0f54-f48a-47e3-a3a2-84e9b37d51b9',
  'c1111111-1111-4111-8111-111111111111',
  'Shahi Mutton Kacchi',
  'শাহী খাসির কাচ্চি বিরিয়ানি',
  'Tender marinated goat meat layered with fragrant aromatic basmati rice, potatoes, boiled egg and shahi spices.',
  'সুস্বাদু ও নরম খাসির মাংস, খাঁটি বাসমতি চাল, বিশেষ মসলা, সিদ্ধ আলু ও ডিমের ঐতিহ্যবাহী কাচ্চি বিরিয়ানি।',
  45000, 50000, 'BDT',
  ARRAY['https://images.unsplash.com/photo-1563379091339-03b21ab4a4f8?w=800&fit=crop'],
  'plate', 100, 100, true, true, true, ARRAY['halal', 'spicy'], 25, 1, 'active'
),
(
  '11111111-1111-4111-8111-111111111102',
  '119d0f54-f48a-47e3-a3a2-84e9b37d51b9',
  'c1111111-1111-4111-8111-111111111111',
  'Old Dhaka Beef Tehari',
  'পুরান ঢাকার বিফ তেহারি',
  'Traditional Chinigura rice cooked in pure mustard oil with small succulent pieces of beef and green chilies.',
  'খাঁটি সরিষার তেলে রান্না করা চিনিগুঁড়া চাল ও ছোট ছোট নরম গরুর মাংসের ঐতিহ্যবাহী পুরান ঢাকার তেহারি।',
  24000, 26000, 'BDT',
  ARRAY['https://images.unsplash.com/photo-1589302168068-964664d93dc0?w=800&fit=crop'],
  'plate', 100, 100, true, true, true, ARRAY['halal', 'spicy'], 20, 2, 'active'
),
(
  '11111111-1111-4111-8111-111111111103',
  '119d0f54-f48a-47e3-a3a2-84e9b37d51b9',
  'c1111111-1111-4111-8111-111111111111',
  'Shahi Chicken Roast with Polao',
  'মোরগ পোলাও ও রোস্ট',
  'Fragrant saffron-tinted ghee rice served with rich, mildly spiced Mughlai chicken roast.',
  'ঘি ও সুগন্ধি চালের পোলাও এর সাথে পরিবেশন করা স্পেশাল শাহী চিকেন রোস্ট।',
  26000, NULL, 'BDT',
  ARRAY['https://images.unsplash.com/photo-1633945274405-b6c8069047b0?w=800&fit=crop'],
  'plate', 100, 100, true, true, false, ARRAY['halal'], 20, 3, 'active'
),
(
  '11111111-1111-4111-8111-111111111104',
  '119d0f54-f48a-47e3-a3a2-84e9b37d51b9',
  'c2222222-2222-4222-8222-222222222222',
  'Smoky BBQ Beef Burger',
  'স্মোকি বিবিকিউ বিফ বার্গার',
  'Juicy grilled double beef patty topped with melted cheddar, smoked barbecue glaze, crisp lettuce and caramelized onions.',
  'জুসি গ্রিলড ডাবল বিফ প্যাটি, গলানো চেডার চিজ, স্মোকি বিবিকিউ সস ও ক্রিস্পি লেটুসের মজাদার বার্গার।',
  28000, 32000, 'BDT',
  ARRAY['https://images.unsplash.com/photo-1568901346375-23c9450c58cd?w=800&fit=crop'],
  'piece', 100, 100, true, true, true, ARRAY['halal'], 15, 4, 'active'
),
(
  '11111111-1111-4111-8111-111111111105',
  '119d0f54-f48a-47e3-a3a2-84e9b37d51b9',
  'c2222222-2222-4222-8222-222222222222',
  'Crispy Golden Fried Chicken',
  'ক্রিস্পি ফ্রাইড চিকেন - ২ পিস',
  'Two extra-crispy tender chicken pieces deep fried in secret blend of 11 herbs and spices.',
  'স্পেশাল মসলায় ম্যারিনেট করা ২ পিস কুড়মুড়ে গোল্ডেন ক্রিস্পি ফ্রাইড চিকেন।',
  19000, NULL, 'BDT',
  ARRAY['https://images.unsplash.com/photo-1626082927389-6cd097cdc6ec?w=800&fit=crop'],
  'box', 100, 100, true, true, false, ARRAY['halal'], 15, 5, 'active'
),
(
  '11111111-1111-4111-8111-111111111106',
  '119d0f54-f48a-47e3-a3a2-84e9b37d51b9',
  'c3333333-3333-4333-8333-333333333333',
  'Royal Kheer Rasmalai',
  'শাহী ক্ষীর রসমালাই',
  'Soft spongy cottage cheese patties soaked in thick cardamom and saffron flavored condensed milk.',
  'ঘন জাফরানি মালাই ও এলাচের সুগন্ধে ভেজানো নরম তুলতুলে সুস্বাদু শাহী রসমালাই।',
  18000, NULL, 'BDT',
  ARRAY['https://images.unsplash.com/photo-1541832676-9b763b0239ab?w=800&fit=crop'],
  'bowl', 100, 100, true, true, true, ARRAY['vegetarian'], 5, 6, 'active'
),
(
  '11111111-1111-4111-8111-111111111107',
  '119d0f54-f48a-47e3-a3a2-84e9b37d51b9',
  'c3333333-3333-4333-8333-333333333333',
  'Traditional Cold Shahi Borhani',
  'নবাবী বোরহানি - ৫০০ মি.লি.',
  'Refreshing traditional spiced yogurt drink brewed with mint, coriander, roasted cumin and black salt.',
  'পুদিনা, ধনিয়া, বিট লবণ ও ভাজা জিরার অনন্য স্বাদে তৈরি খাঁটি নবাবী বোরহানি।',
  6000, NULL, 'BDT',
  ARRAY['https://images.unsplash.com/photo-1513558161293-cdaf765ed2fd?w=800&fit=crop'],
  'bottle', 100, 100, true, true, false, ARRAY['vegetarian'], 2, 7, 'active'
),
(
  '11111111-1111-4111-8111-111111111108',
  '119d0f54-f48a-47e3-a3a2-84e9b37d51b9',
  'c4444444-4444-4444-8444-444444444444',
  'Japanese Teriyaki Salmon Bento Box',
  'জাপানিজ তেরিয়াকি বেন্টো বক্স',
  'Premium Atlantic salmon fillet glazed in sweet soy mirin teriyaki, served with Japanese sticky rice, edamame and vegetable tempura.',
  'মিষ্টি সয়া মিরিন তেরিয়াকি সসে তৈরি আটলান্টিক স্যামন মাছ, জাপানি স্টিকি রাইস ও ভেজিটেবল টেম্পুরা সমৃদ্ধ প্রিমিয়াম বেন্টো বক্স।',
  85000, 95000, 'BDT',
  ARRAY['https://images.unsplash.com/photo-1569718212165-3a8278d5f624?w=800&fit=crop'],
  'box', 50, 50, true, true, true, ARRAY['seafood'], 30, 8, 'active'
),
(
  '11111111-1111-4111-8111-111111111109',
  '119d0f54-f48a-47e3-a3a2-84e9b37d51b9',
  'c4444444-4444-4444-8444-444444444444',
  'Artisan Turkish Pistachio Baklava Tin',
  'টার্কিশ পেস্তা বাকলাভা টিন',
  'Imported 40-layer flaky phyllo pastry loaded with Antep green pistachios and sweet lemon honey drizzle.',
  '৪০ স্তরের ক্রিস্পি ফাইলো পেস্ট্রি, গ্রিন পেস্তা বাদাম ও খাঁটি মধুর তৈরি আমদানি করা প্রিমিয়াম টার্কিশ বাকলাভা।',
  120000, NULL, 'BDT',
  ARRAY['https://images.unsplash.com/photo-1519676867240-f03562e64548?w=800&fit=crop'],
  'pack', 50, 50, true, true, true, ARRAY['vegetarian'], 5, 9, 'active'
),
(
  '11111111-1111-4111-8111-111111111110',
  '119d0f54-f48a-47e3-a3a2-84e9b37d51b9',
  'c4444444-4444-4444-8444-444444444444',
  'Authentic Tonkotsu Ramen Kit',
  'টনকোৎসু রামেন কিট',
  'Rich creamy collagen broth with artisan fresh wheat noodles, nori seaweed, seasoned bamboo shoots and chili oil.',
  'আর্টিসান রামেন নুডলস, নোরি সি-উইড ও স্পেশাল ব্রথ কিটের তৈরি জাপানিজ রামেন কিট।',
  75000, NULL, 'BDT',
  ARRAY['https://images.unsplash.com/photo-1557872943-16a5ac26437e?w=800&fit=crop'],
  'kit', 50, 50, true, true, false, ARRAY['halal'], 20, 10, 'active'
)
ON CONFLICT (id) DO UPDATE SET
  name = EXCLUDED.name,
  name_bn = EXCLUDED.name_bn,
  description = EXCLUDED.description,
  description_bn = EXCLUDED.description_bn,
  price = EXCLUDED.price,
  compare_at_price = EXCLUDED.compare_at_price,
  image_urls = EXCLUDED.image_urls,
  is_available = EXCLUDED.is_available,
  is_featured = EXCLUDED.is_featured,
  category_id = EXCLUDED.category_id,
  status = 'active';
