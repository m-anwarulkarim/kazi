-- Migration 000034: Set English ('en') as default user locale and ensure all primary content columns are in English.
-- Dedicated *_bn columns remain preserved for users toggling to Bangla.

ALTER TABLE users ALTER COLUMN locale SET DEFAULT 'en';
ALTER TABLE user_profiles ALTER COLUMN language_pref SET DEFAULT 'en';
UPDATE users SET locale = 'en' WHERE locale = 'bn' OR locale IS NULL;
UPDATE user_profiles SET language_pref = 'en' WHERE language_pref = 'bn' OR language_pref IS NULL;

-- Preserve Bengali text in *_bn columns before normalizing primary columns to English
UPDATE products SET name_bn = name WHERE name_bn IS NULL AND name ~ E'[\u0980-\u09FF]';
UPDATE products SET description_bn = description WHERE description_bn IS NULL AND description ~ E'[\u0980-\u09FF]';

-- Users
UPDATE users SET full_name = 'Super Admin' WHERE id = 'a0000000-0000-0000-0000-000000000001';
UPDATE users SET full_name = 'Kacchi Bhai Manager' WHERE id = 'a0000000-0000-0000-0000-000000000002';
UPDATE users SET full_name = 'Turbo Mart Manager' WHERE id = 'a0000000-0000-0000-0000-000000000003';
UPDATE users SET full_name = 'Rakib Hossain (Rider)' WHERE id = 'a0000000-0000-0000-0000-000000000004';
UPDATE users SET full_name = 'Anwarul Karim' WHERE id = 'a0000000-0000-0000-0000-000000000005';

-- Merchants
UPDATE merchants SET
  business_name = 'Kacchi Bhai - Dhanmondi',
  description   = 'The ultimate destination for authentic Basmati Kacchi Biryani and Mughlai cuisine',
  full_address  = 'House 12, Road 7, Dhanmondi, Dhaka 1205'
WHERE id = 'b0000000-0000-0000-0000-000000000001';

UPDATE merchants SET
  business_name = 'Turbo Express Mart (Dhanmondi)',
  description   = 'Superfast 10-15 minute grocery delivery — fresh milk, eggs, vegetables, and daily essentials',
  full_address  = 'Plot 5, Satmasjid Road, Dhanmondi, Dhaka 1205'
WHERE id = 'b0000000-0000-0000-0000-000000000002';

UPDATE merchants SET
  business_name = 'Shwapno Super Shop (Dhanmondi 8/A)',
  description   = 'Bangladesh''s leading super shop — top-quality groceries, fresh fruits, fish, and meat',
  full_address  = 'Road 8/A, Dhanmondi, Dhaka 1209'
WHERE id = 'b0000000-0000-0000-0000-000000000021';

UPDATE merchants SET
  business_name = 'Unimart Express (Gulshan-2)',
  description   = 'Premium and imported groceries, fresh bakery items, and organic food products',
  full_address  = 'Gulshan Centre Point, Road 90, Gulshan-2, Dhaka'
WHERE id = 'b0000000-0000-0000-0000-000000000022';

UPDATE merchants SET
  business_name = 'Meena Bazar (Dhanmondi 27)',
  description   = 'Fast delivery of farm-fresh produce, homemade spices, and dairy essentials',
  full_address  = '27 Old (16 New), Dhanmondi, Dhaka 1209'
WHERE id = 'b0000000-0000-0000-0000-000000000023';

UPDATE merchants SET
  business_name = 'Turbo Pharmacy & Health Care 24/7',
  description   = 'Emergency medicines, prescription drugs, OTC care, and first-aid supplies in 15 minutes',
  full_address  = 'Road 4, Dhanmondi, Dhaka'
WHERE id = 'b0000000-0000-0000-0000-000000000024';

UPDATE merchants SET
  business_name = 'Shwapno Super Shop (Uttara Sector 7)',
  description   = 'Uttara''s trusted grocery hub — express delivery of fresh vegetables, dairy, and essentials',
  full_address  = 'Rabindra Sarani, Sector 7, Uttara, Dhaka 1230'
WHERE id = 'b0000000-0000-0000-0000-000000000025';

UPDATE merchants SET
  business_name = 'Turbo Express Mart (Mirpur 10)',
  description   = 'Fastest 10-minute delivery — eggs, milk, snacks, beverages, and daily groceries',
  full_address  = 'Near Mirpur 10 Circle, Dhaka 1216'
WHERE id = 'b0000000-0000-0000-0000-000000000026';

UPDATE merchants SET
  business_name = 'Turbo Mart Express (Domar Bazar, Nilphamari)',
  description   = 'Domar Upazila''s first digital supermart — pure ghee, fresh vegetables, eggs, and daily necessities',
  full_address  = 'Station Road, Domar Bazar, Nilphamari'
WHERE id = 'b0000000-0000-0000-0000-000000000027';

UPDATE merchants SET
  business_name = 'Nilphamari Grocery & Fresh Agro Mart',
  description   = 'Local farm-fresh milk, eggs, fresh vegetables, and branded grocery essentials',
  full_address  = 'Chowrasta Mor, Nilphamari Sadar'
WHERE id = 'b0000000-0000-0000-0000-000000000028';

UPDATE merchants SET
  business_name = 'Turbo Mart (Rangpur Central)',
  description   = 'Rangpur City''s fastest express delivery mart — groceries, fresh fruits, and daily essentials',
  full_address  = 'Jahaj Company Mor, Rangpur Central'
WHERE id = 'b0000000-0000-0000-0000-000000000029';

UPDATE merchants SET
  full_address = 'House 1, Road 7, Dhanmondi, Dhaka 1205'
WHERE id = 'b0000000-0000-0000-0000-000000000099';

-- Product Units
UPDATE products SET unit = '1 L'       WHERE unit = '১ লিটার';
UPDATE products SET unit = '1.25 L'    WHERE unit = '১.২৫ লিটার';
UPDATE products SET unit = '5 L'       WHERE unit = '৫ লিটার';
UPDATE products SET unit = '50 ml'     WHERE unit = '৫০ মিলি';
UPDATE products SET unit = '200 ml'    WHERE unit = '২০০ মিলি';
UPDATE products SET unit = '500 ml'    WHERE unit = '৫০০ মিলি';
UPDATE products SET unit = '100 g'     WHERE unit = '১০০ গ্রাম';
UPDATE products SET unit = '120 g'     WHERE unit = '১২০ গ্রাম';
UPDATE products SET unit = '140 g'     WHERE unit = '১৪০ গ্রাম';
UPDATE products SET unit = '200 g'     WHERE unit = '২০০ গ্রাম';
UPDATE products SET unit = '250 g'     WHERE unit = '২৫০ গ্রাম';
UPDATE products SET unit = '350 g'     WHERE unit = '৩৫০ গ্রাম';
UPDATE products SET unit = '500 g'     WHERE unit = '৫০০ গ্রাম';
UPDATE products SET unit = '1 kg'      WHERE unit = '১ কেজি';
UPDATE products SET unit = '2 kg'      WHERE unit = '২ কেজি';
UPDATE products SET unit = '5 kg'      WHERE unit = '৫ কেজি';
UPDATE products SET unit = '1 pc'      WHERE unit = '১ পিস';
UPDATE products SET unit = '10 pcs'    WHERE unit = '১০ পিস';
UPDATE products SET unit = '12 pcs'    WHERE unit = '১২ পিস';
UPDATE products SET unit = '20 pcs'    WHERE unit = '২০ পিস';
UPDATE products SET unit = '1 pack'    WHERE unit = '১ প্যাক';
UPDATE products SET unit = '5 packs'   WHERE unit = '৫ প্যাক';
UPDATE products SET unit = '1 basket'  WHERE unit = '১ বাস্কেট';

-- Promo Banners
UPDATE promo_banners SET title = 'Turbo Mart — In 15 Minutes', subtitle = 'Groceries delivered to your doorstep at lightning speed' WHERE title = 'টার্বো মার্ট — ১৫ মিনিটে';
UPDATE promo_banners SET title = 'Up to 50% OFF!', subtitle = 'Use code WELCOME50 on your first order' WHERE title = '৫০% পর্যন্ত ছাড়!';
UPDATE promo_banners SET title = 'Free Delivery Week', subtitle = 'Enjoy completely free delivery on orders above ৳500' WHERE title = 'ফ্রি ডেলিভারি সপ্তাহ';
