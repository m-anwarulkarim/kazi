-- Migration: 000058_tutorials_academy.up.sql
-- Table: tutorials (Centralized Video Guides & Training Academy for Merchants and Riders)

CREATE TABLE IF NOT EXISTS tutorials (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title VARCHAR(255) NOT NULL,
    title_bn VARCHAR(255),
    description TEXT,
    description_bn TEXT,
    video_source VARCHAR(30) NOT NULL DEFAULT 'youtube', -- 'youtube', 'vimeo', 'direct'
    video_url TEXT NOT NULL,
    video_id VARCHAR(100),                               -- e.g. YouTube Video ID
    thumbnail_url TEXT,
    duration_seconds INT NOT NULL DEFAULT 0,
    audience VARCHAR(20) NOT NULL DEFAULT 'merchant',    -- 'merchant', 'rider', 'all'
    category VARCHAR(50) NOT NULL DEFAULT 'general',     -- 'onboarding', 'operations', 'finance', 'safety', 'features'
    tags TEXT[],                                         -- e.g. ARRAY['menu', 'payout', 'kds']
    action_label VARCHAR(100),                           -- e.g. 'Go to Menu'
    action_label_bn VARCHAR(100),                        -- e.g. 'মেনু পেজে যান'
    action_url VARCHAR(255),                             -- e.g. '/merchant/menu'
    key_takeaways TEXT[],                                -- Cheat sheet / bullet point notes
    key_takeaways_bn TEXT[],
    sort_order INT NOT NULL DEFAULT 0,
    is_featured BOOLEAN NOT NULL DEFAULT false,
    is_active BOOLEAN NOT NULL DEFAULT true,
    views_count INT NOT NULL DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT now(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_tutorials_audience ON tutorials(audience);
CREATE INDEX IF NOT EXISTS idx_tutorials_category ON tutorials(category);
CREATE INDEX IF NOT EXISTS idx_tutorials_is_active ON tutorials(is_active);
CREATE INDEX IF NOT EXISTS idx_tutorials_sort_order ON tutorials(sort_order);

-- Seed Initial Video Guides (Merchant & Rider)
INSERT INTO tutorials (
    title, title_bn, description, description_bn,
    video_source, video_url, video_id, thumbnail_url,
    duration_seconds, audience, category, tags,
    action_label, action_label_bn, action_url,
    key_takeaways, key_takeaways_bn,
    sort_order, is_featured, is_active, views_count
) VALUES
(
    'How to Manage Live Orders and Kitchen KDS',
    'লাইভ অর্ডার গ্রহণ ও কিচেন KDS পরিচালনা গাইড',
    'Learn how to accept orders instantly, adjust preparation time, and manage kitchen Kanban status.',
    'কীভাবে তাৎক্ষণিক অর্ডার গ্রহণ করবেন, রান্নার সময় বাড়াবেন বা কমাবেন এবং লাইভ কানবান কিচেন বোর্ড পরিচালনা করবেন।',
    'youtube', 'https://www.youtube.com/watch?v=dQw4w9WgXcQ', 'dQw4w9WgXcQ',
    'https://img.youtube.com/vi/dQw4w9WgXcQ/hqdefault.jpg',
    215, 'merchant', 'operations',
    ARRAY['kds', 'live kitchen', 'orders'],
    'Open Live KDS', 'লাইভ কিচেন খুলুন', '/merchant',
    ARRAY['Accept orders within 60 seconds to maintain high store ranking', 'Toggle Rush Hour mode during high kitchen pressure to add +15 mins automatically', 'Click Ready when packaging is complete to alert nearby riders'],
    ARRAY['স্টোর রেটিং ভালো রাখতে ৬০ সেকেন্ডের মধ্যে অর্ডার গ্রহণ করুন', 'কিচেনে চাপ বেশি থাকলে রাশ আওয়ার চালু করে স্বয়ংক্রিয়ভাবে +১৫ মিনিট বাড়িয়ে নিন', 'প্যাকেজিং শেষ হলে প্রস্তুত বাটনে চাপুন যাতে রাইডার নোটিফিকেশন পায়'],
    1, true, true, 42
),
(
    'Configuring Store Payouts & Bank Accounts',
    'স্টোর পে-আউট, বিকাশ ও ব্যাংক অ্যাকাউন্ট কনফিগারেশন',
    'Step-by-step guide to setting up bKash, Nagad, Rocket or Bank account for instant weekly payouts.',
    'কীভাবে বিকাশ, নগদ, রকেট অথবা ব্যাংক অ্যাকাউন্ট যুক্ত করবেন এবং প্রতি সপ্তাহের নিয়মিত পেআউট রিকোয়েস্ট করবেন।',
    'youtube', 'https://www.youtube.com/watch?v=dQw4w9WgXcQ', 'dQw4w9WgXcQ',
    'https://img.youtube.com/vi/dQw4w9WgXcQ/hqdefault.jpg',
    180, 'merchant', 'finance',
    ARRAY['payouts', 'bkash', 'bank transfer'],
    'Configure Payouts', 'পেআউট সেটিংস এ যান', '/merchant/settings#payout-accounts',
    ARRAY['Default payout method pre-fills automatically on withdrawal requests', 'Bank transfers take 24 hours to clear via EFT/NPSB', 'Ensure account holder name matches your trade license or NID'],
    ARRAY['ডিফল্ট পেআউট মাধ্যম নির্বাচন করলে উইথড্র রিকোয়েস্টে স্বয়ংক্রিয়ভাবে নম্বর চলে আসবে', 'ব্যাংক ট্রান্সফার EFT/NPSB মাধ্যমে ২৪ ঘণ্টার মধ্যে ক্লিয়ার হয়', 'অ্যাকাউন্ট হোল্ডারের নাম ট্রেড লাইসেন্স বা এনআইডি নামের সাথে মিল রাখুন'],
    2, false, true, 28
),
(
    'How to Accept Delivery Runs & Navigate Customers',
    'ডেলিভারি ট্রিপ গ্রহণ ও লাইভ জিপিএস নেভিগেশন গাইড',
    'Learn how to accept parcel & food delivery requests, contact customer securely and use turn-by-turn navigation.',
    'রাইডার অ্যাপে ডেলিভারি রিকোয়েস্ট গ্রহণ করা, গ্রাহকের সাথে যোগাযোগ এবং সঠিক রুটে নেভিগেশন করার সম্পূর্ণ নিয়ম।',
    'youtube', 'https://www.youtube.com/watch?v=dQw4w9WgXcQ', 'dQw4w9WgXcQ',
    'https://img.youtube.com/vi/dQw4w9WgXcQ/hqdefault.jpg',
    195, 'rider', 'operations',
    ARRAY['navigation', 'active runs', 'delivery'],
    'View Active Runs', 'অ্যাক্টিভ রান দেখুন', '/rider',
    ARRAY['Accept runs within 30 seconds for higher acceptance score', 'Always check item count at restaurant before starting trip', 'Use in-app call feature to protect customer privacy'],
    ARRAY['অ্যাকসেপ্টেন্স স্কোর বজায় রাখতে ৩০ সেকেন্ডের মধ্যে রান গ্রহণ করুন', 'রেস্তোরাঁ থেকে রওনা দেওয়ার আগে আইটেম সংখ্যা মিলিয়ে নিন', 'গ্রাহকের সাথে নিরাপদ যোগাযোগের জন্য ইন-অ্যাপ ডায়ালার ব্যবহার করুন'],
    1, true, true, 89
),
(
    'Rider Cash in Hand & Daily Deposit Rules',
    'রাইডারের ক্যাশ ইন হ্যান্ড (COD) ও ডিপোজিট নির্দেশিকা',
    'Everything you need to know about collecting Cash on Delivery and depositing safely before limits expire.',
    'কাস্টমারের কাছ থেকে ক্যাশ টাকা গ্রহণ, ক্যাশ-ইন-হ্যান্ড লিমিট এবং সময়মতো ব্যাংকে বা ওয়ালেটে টাকা জমা দেওয়ার নিয়ম।',
    'youtube', 'https://www.youtube.com/watch?v=dQw4w9WgXcQ', 'dQw4w9WgXcQ',
    'https://img.youtube.com/vi/dQw4w9WgXcQ/hqdefault.jpg',
    160, 'rider', 'finance',
    ARRAY['cash in hand', 'cashout', 'deposit'],
    'Check Cash Balance', 'ক্যাশ ব্যালেন্স চেক করুন', '/rider/cashout',
    ARRAY['Delivery earnings automatically offset your cash in hand debt', 'Deposit surplus cash via bKash or agent points before reaching limit', 'Zero fee applies on all partner cash deposits'],
    ARRAY['আপনার ডেলিভারি আর্নিংস থেকে ক্যাশ ইন হ্যান্ড ঋণ স্বয়ংক্রিয়ভাবে সমন্বয় হয়', 'সীমা শেষ হওয়ার আগেই বাড়তি ক্যাশ টাকা বিকাশ বা এজেন্ট পয়েন্টে জমা দিন', 'ক্যাশ ডিপোজিটে কোনো সার্ভিস চার্জ বা ফি কাটা হয় না'],
    2, false, true, 64
),
(
    'Unlocking Quests, Peak Hours & Daily Bonuses',
    'ডেইলি কোয়েস্ট, পিক আওয়ার ও ইনসেন্টিভ বোনাস জয় করার কৌশল',
    'Maximize your daily earnings by targeting active quests and completing trips during evening rush hours.',
    'কীভাবে পিক আওয়ারে অতিরিক্ত বোনাস পাবেন এবং প্রতিদিনের ডেলিভারি কোয়েস্ট সম্পূর্ণ করে ইনসেন্টিভ ক্লেইম করবেন।',
    'youtube', 'https://www.youtube.com/watch?v=dQw4w9WgXcQ', 'dQw4w9WgXcQ',
    'https://img.youtube.com/vi/dQw4w9WgXcQ/hqdefault.jpg',
    210, 'rider', 'features',
    ARRAY['incentives', 'peak hour', 'bonus'],
    'View Active Quests', 'সক্রিয় কোয়েস্ট দেখুন', '/rider/incentives',
    ARRAY['Evening peak hours (6 PM - 10 PM) offer guaranteed multiplier rewards', 'Check quest progress bar in real-time on your Incentives tab', 'Claimed quest bonuses are credited directly to your KAZI wallet'],
    ARRAY['সন্ধ্যা ৬টা থেকে রাত ১০টা পর্যন্ত পিক আওয়ারে ট্রিপে বোনাস রেট থাকে', 'ইনসেন্টিভ ট্যাবে রিয়েল-টাইমে কোয়েস্ট প্রগ্রেস বার লক্ষ্য করুন', 'কোয়েস্ট সম্পন্ন হলে তাৎক্ষণিক বোনাস সরাসরি ওয়ালেটে যুক্ত হবে'],
    3, true, true, 112
),
(
    'Platform Safety, Hygiene & Road Regulations',
    'প্ল্যাটফর্ম নিরাপত্তা, স্বাস্থ্যবিধি ও ট্রাফিক নিয়মাবলী',
    'Comprehensive safety guidelines for partner riders and restaurant kitchens under KAZI SuperApp standards.',
    'কাজি প্ল্যাটফর্মের মান বজায় রাখতে খাদ্য নিরাপত্তা, প্যাকেজিং স্বাস্থ্যবিধি এবং সড়ক নিরাপত্তা নিয়মাবলী।',
    'youtube', 'https://www.youtube.com/watch?v=dQw4w9WgXcQ', 'dQw4w9WgXcQ',
    'https://img.youtube.com/vi/dQw4w9WgXcQ/hqdefault.jpg',
    240, 'all', 'safety',
    ARRAY['safety', 'hygiene', 'guidelines'],
    'Emergency SOS & Rules', 'নিরাপত্তা ও এসওএস', '/rider/sos',
    ARRAY['Food packages must be securely sealed before dispatch', 'Helmets and speed limits must be respected for rider safety', 'Use Emergency SOS button in-app for instant 24/7 incident assistance'],
    ARRAY['ডেলিভারির জন্য খাদ্য প্যাকেট অবশ্যই সিলযুক্ত অবস্থায় হস্তান্তর করতে হবে', 'নিরাপত্তার স্বার্থে হেলমেট পরিধান ও নির্ধারিত গতিসীমা মেনে চলুন', 'যেকোনো দুর্ঘটনায় তাৎক্ষণিক সহায়তার জন্য অ্যাপের এসওএস বাটন চাপুন'],
    4, false, true, 55
);
