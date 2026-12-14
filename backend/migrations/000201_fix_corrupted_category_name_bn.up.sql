-- Fix corrupted '???' mojibake in product_categories.name_bn with clean UTF-8 Bengali names.
UPDATE product_categories SET name_bn = 'সিগনেচার বেন্টো বক্স' WHERE slug = 'signature-bento-boxes' AND name_bn LIKE '%???%';
UPDATE product_categories SET name_bn = 'গ্লোবাল গুরমেট প্যাকস' WHERE slug = 'global-gourmet-packs' AND name_bn LIKE '%???%';
UPDATE product_categories SET name_bn = 'ডেইরি, ডিম ও বেকারি' WHERE slug = 'dairy-eggs-and-bakery' AND name_bn LIKE '%???%';
UPDATE product_categories SET name_bn = 'চাল, তেল ও নিত্যপণ্য' WHERE slug = 'rice-oil-and-staples' AND name_bn LIKE '%???%';
UPDATE product_categories SET name_bn = 'তাজা শাকসবজি ও ফলমূল' WHERE slug = 'fresh-vegetables-and-fruits' AND name_bn LIKE '%???%';
UPDATE product_categories SET name_bn = 'গ্যাস্ট্রিক ও অ্যাসিডিটি' WHERE slug = 'gastric' AND name_bn LIKE '%???%';
UPDATE product_categories SET name_bn = 'জ্বর ও ব্যথা' WHERE slug = 'fever-pain' AND name_bn LIKE '%???%';
UPDATE product_categories SET name_bn = 'ভিটামিন ও সাপ্লিমেন্ট' WHERE slug = 'vitamins' AND name_bn LIKE '%???%';
UPDATE product_categories SET name_bn = 'হাইজিন ও সুরক্ষা' WHERE slug = 'hygiene' AND name_bn LIKE '%???%';

-- Safety net: clear any remaining corrupted '???' placeholder strings in product_categories / merchant_categories
UPDATE product_categories SET name_bn = '' WHERE name_bn LIKE '%???%';
UPDATE merchant_categories SET name_bn = '' WHERE name_bn LIKE '%???%';
