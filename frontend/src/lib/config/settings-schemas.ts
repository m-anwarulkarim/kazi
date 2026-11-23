export interface SettingField {
	key: string;
	label: string;
	type: 'text' | 'number' | 'password' | 'boolean' | 'select' | 'textarea';
	placeholder?: string;
	defaultValue: string | number | boolean;
	options?: Array<{ value: string; label: string }>;
	hint?: string;
}

export interface SettingSnippet {
	label: string;
	value: string;
	hint?: string;
}

export interface SettingGroupSchema {
	group: string;
	title: string;
	englishTitle: string;
	description: string;
	testLabel?: string;
	relatedLink?: { label: string; href: string };
	snippets?: SettingSnippet[];
	fields: SettingField[];
}

export const SETTINGS_SCHEMAS: Record<string, SettingGroupSchema> = {
	'delivery-charge': {
		group: 'delivery-charge',
		title: 'ডেলিভারি চার্জ ও জোন প্রাইসিং',
		englishTitle: 'Delivery Charge Configuration',
		description: 'বেস ডেলিভারি ফি, ঢাকা/বাইরের ফ্ল্যাট চার্জ, প্রতি কিলোমিটার রেট এবং ফ্রি ডেলিভারি থ্রেশহোল্ড কনফিগার করুন।',
		testLabel: 'চার্জ কনফিগ যাচাই করুন',
		relatedLink: { label: 'ডায়নামিক প্রাইসিং ও সার্জ ইঞ্জিন দেখুন →', href: '/admin/pricing-engine' },
		fields: [
			{ key: 'base_fee_bdt', label: 'বেস ডেলিভারি ফি (৳)', type: 'number', defaultValue: 30, hint: 'প্রথম ২ কিমি-এর জন্য নির্ধারিত বেস চার্জ' },
			{ key: 'per_km_fee_bdt', label: 'প্রতি কিলোমিটার চার্জ (৳)', type: 'number', defaultValue: 10 },
			{ key: 'inside_dhaka_flat_bdt', label: 'ঢাকার ভেতরে স্ট্যান্ডার্ড ফ্ল্যাট চার্জ (৳)', type: 'number', defaultValue: 60 },
			{ key: 'outside_dhaka_flat_bdt', label: 'ঢাকার বাইরে ফ্ল্যাট চার্জ (৳)', type: 'number', defaultValue: 120 },
			{ key: 'free_delivery_min_bdt', label: 'ফ্রি ডেলিভারি মিনিমাম অর্ডার (৳)', type: 'number', defaultValue: 500 },
			{ key: 'priority_fee_bdt', label: 'প্রাইওরিটি এক্সপ্রেস ফি (৳)', type: 'number', defaultValue: 25 },
			{ key: 'max_delivery_radius_km', label: 'সর্বোচ্চ ডেলিভারি রেডিয়াস (কিমি)', type: 'number', defaultValue: 15 },
			{ key: 'rain_surge_enabled', label: 'বৃষ্টি/দুর্যোগ সার্জ অটো-সক্রিয়', type: 'boolean', defaultValue: true, hint: 'প্রতিকূল আবহাওয়ায় স্বয়ংক্রিয় সার্জ মাল্টিপ্লায়ার চালু হবে' },
			{ key: 'night_surge_enabled', label: 'রাত ১১টার পর নাইট সার্জ সক্রিয়', type: 'boolean', defaultValue: false }
		]
	},
	'advance-payment': {
		group: 'advance-payment',
		title: 'অ্যাডভান্স পেমেন্ট রুলস',
		englishTitle: 'Advance Payment Rules',
		description: 'হাই-ভ্যালু বা হাই-রিস্ক COD অর্ডারে বাধ্যতামূলক আংশিক অগ্রিম পেমেন্ট নিয়ম সেট করুন।',
		testLabel: 'অ্যাডভান্স রুল যাচাই করুন',
		fields: [
			{ key: 'enabled', label: 'অ্যাডভান্স পেমেন্ট বাধ্যতামূলক', type: 'boolean', defaultValue: false, hint: 'চালু করলে নির্ধারিত সীমার ওপরের COD অর্ডারে অগ্রিম পেমেন্ট লাগবে' },
			{ key: 'threshold_bdt', label: 'সর্বনিম্ন অর্ডার সীমা (৳)', type: 'number', defaultValue: 2500 },
			{ key: 'advance_type', label: 'অগ্রিম হিসাবের ধরন', type: 'select', defaultValue: 'percentage', options: [
				{ value: 'percentage', label: 'অর্ডারের শতাংশ (%)' },
				{ value: 'fixed', label: 'নির্দিষ্ট টাকা (৳)' },
				{ value: 'delivery_only', label: 'শুধুমাত্র ডেলিভারি চার্জ' }
			]},
			{ key: 'advance_percent', label: 'অগ্রিম শতাংশ (%) বা নির্দিষ্ট টাকা', type: 'number', defaultValue: 20 },
			{ key: 'require_for_new_users', label: 'নতুন কাস্টমারের হাই-ভ্যালু অর্ডারে বাধ্যতামূলক', type: 'boolean', defaultValue: true },
			{ key: 'exempt_prime_users', label: 'প্রাইম / VIP মেম্বারদের ছাড় দিন', type: 'boolean', defaultValue: true }
		]
	},
	sms: {
		group: 'sms',
		title: 'SMS ও OTP গেটওয়ে',
		englishTitle: 'SMS & OTP Gateway',
		description: 'OTP লগইন এবং অর্ডার স্ট্যাটাস নোটিফিকেশন পাঠানোর জন্য SMS প্রোভাইডার ও টেমপ্লেট সেট করুন।',
		testLabel: 'SMS গেটওয়ে টেস্ট করুন',
		fields: [
			{ key: 'enabled', label: 'SMS গেটওয়ে সক্রিয়', type: 'boolean', defaultValue: true },
			{ key: 'provider', label: 'SMS প্রোভাইডার', type: 'select', defaultValue: 'sslwireless', options: [
				{ value: 'sslwireless', label: 'SSL Wireless (BD)' },
				{ value: 'bulksmsbd', label: 'BulkSMS BD' },
				{ value: 'mimsms', label: 'MiMSMS BD' },
				{ value: 'twilio', label: 'Twilio International' },
				{ value: 'mock', label: 'Development Mock (Console)' }
			]},
			{ key: 'api_url', label: 'Gateway API Endpoint', type: 'text', defaultValue: 'https://smsplus.sslwireless.com/api/v3/send-sms', placeholder: 'https://...' },
			{ key: 'api_key', label: 'API Key / Token', type: 'password', defaultValue: '', placeholder: 'SMS API Key' },
			{ key: 'sender_id', label: 'Sender ID / Masking', type: 'text', defaultValue: 'KAZIAPP' },
			{ key: 'otp_expiry_sec', label: 'OTP মেয়াদ (সেকেন্ড)', type: 'number', defaultValue: 120 },
			{ key: 'send_order_confirm_sms', label: 'অর্ডার কনফার্ম হলে SMS পাঠাও', type: 'boolean', defaultValue: true },
			{ key: 'send_delivery_otp_sms', label: 'ডেলিভারি OTP SMS পাঠাও', type: 'boolean', defaultValue: true },
			{ key: 'otp_template', label: 'OTP মেসেজ টেমপ্লেট', type: 'textarea', defaultValue: 'আপনার KAZI ভেরিফিকেশন কোড: {{otp}}। ২ মিনিটের মধ্যে ব্যবহার করুন।' }
		]
	},
	'fraud-check': {
		group: 'fraud-check',
		title: 'ফ্রড চেক ও রিস্ক গার্ড',
		englishTitle: 'Fraud Detection Settings',
		description: 'ফেক অর্ডার, রিটার্ন রেশিও ও কুপন অপব্যবহার রোধে রিস্ক স্কোরিং থ্রেশহোল্ড ও কুরিয়ার ফ্রড API নির্ধারণ করুন।',
		testLabel: 'ফ্রড কনফিগ যাচাই করুন',
		relatedLink: { label: 'লাইভ ফ্রড ডিটেকশন ও স্কোর সিমুলেটর →', href: '/admin/security/fraud' },
		fields: [
			{ key: 'enabled', label: 'অটো ফ্রড স্কোরিং ইঞ্জিন চালু', type: 'boolean', defaultValue: true },
			{ key: 'auto_block_score', label: 'অটো-ব্লক রিস্ক স্কোর (0-100)', type: 'number', defaultValue: 80, hint: 'এই স্কোরের ওপরে গেলে অর্ডার রিভিউ কিউতে আটকে যাবে' },
			{ key: 'max_cod_orders_per_hour', label: 'ঘণ্টায় সর্বোচ্চ COD অর্ডার', type: 'number', defaultValue: 3 },
			{ key: 'min_courier_success_pct', label: 'কুরিয়ার ন্যূনতম ডেলিভারি সাফল্য (%)', type: 'number', defaultValue: 60, hint: 'এর নিচে হলে COD বন্ধ হয়ে অ্যাডভান্স পেমেন্ট চাইবে' },
			{ key: 'block_duplicate_coupon_ip', label: 'একই IP থেকে ডুপ্লিকেট কুপন ব্লক', type: 'boolean', defaultValue: true },
			{ key: 'block_vpn_checkout', label: 'VPN/Proxy থেকে হাই-ভ্যালু COD ব্লক', type: 'boolean', defaultValue: false },
			{ key: 'courier_fraud_api_key', label: 'Steadfast / Pathao Fraud Check API Key', type: 'password', defaultValue: '' }
		]
	},
	'payment-methods': {
		group: 'payment-methods',
		title: 'পেমেন্ট গেটওয়ে সেটিংস',
		englishTitle: 'Payment Methods & Gateways',
		description: 'Cash on Delivery, bKash, Nagad, Rocket, KAZI Wallet এবং SSLCommerz সক্রিয় ও কনফিগার করুন।',
		testLabel: 'পেমেন্ট গেটওয়ে স্ট্যাটাস যাচাই করুন',
		fields: [
			{ key: 'sandbox_mode', label: 'Sandbox / Test Mode', type: 'boolean', defaultValue: true, hint: 'লাইভ লেনদেনের আগে Sandbox বন্ধ করুন' },
			{ key: 'cod_enabled', label: 'Cash on Delivery (COD) চালু', type: 'boolean', defaultValue: true },
			{ key: 'wallet_enabled', label: 'KAZI Wallet পেমেন্ট চালু', type: 'boolean', defaultValue: true },
			{ key: 'bkash_enabled', label: 'bKash টোকেনাইজড পেমেন্ট চালু', type: 'boolean', defaultValue: true },
			{ key: 'bkash_app_key', label: 'bKash App Key', type: 'password', defaultValue: '' },
			{ key: 'bkash_app_secret', label: 'bKash App Secret', type: 'password', defaultValue: '' },
			{ key: 'bkash_username', label: 'bKash Merchant Username', type: 'text', defaultValue: '' },
			{ key: 'nagad_enabled', label: 'Nagad পেমেন্ট চালু', type: 'boolean', defaultValue: true },
			{ key: 'nagad_merchant_id', label: 'Nagad Merchant ID', type: 'text', defaultValue: '' },
			{ key: 'rocket_enabled', label: 'Rocket (DBBL) MFS চালু', type: 'boolean', defaultValue: false },
			{ key: 'rocket_merchant_number', label: 'Rocket Merchant Number', type: 'text', defaultValue: '' },
			{ key: 'sslcommerz_enabled', label: 'SSLCommerz (Visa/Master/Amex) চালু', type: 'boolean', defaultValue: true },
			{ key: 'sslcommerz_store_id', label: 'SSLCommerz Store ID', type: 'text', defaultValue: '' },
			{ key: 'sslcommerz_store_pass', label: 'SSLCommerz Store Password', type: 'password', defaultValue: '' }
		]
	},
	finance: {
		group: 'finance',
		title: 'Payout & Finance Controls',
		englishTitle: 'Payout & Finance Controls',
		description: 'Configure payout safety hold periods, settlement cycles, processing fees, dual-approval thresholds, and dispute reserves.',
		relatedLink: { label: 'Go to Finance & Settlements Dashboard →', href: '/admin/finance' },
		fields: [
			{
				key: 'payout_account_hold_hours',
				label: 'New Payout Account Safety Hold (Hours)',
				type: 'number',
				defaultValue: 24,
				hint: 'Waiting period before a newly added payout account (bKash/Nagad/Bank) can receive withdrawals. Set to 0 to disable hold (immediate payout for testing).'
			},
			{
				key: 'settlement_cycle',
				label: 'Merchant Settlement Cycle',
				type: 'select',
				defaultValue: 'weekly',
				options: [
					{ value: 'daily', label: 'Daily (Every 24 Hours)' },
					{ value: 'weekly', label: 'Weekly (Every Monday)' }
				],
				hint: 'Determines whether non-wallet merchant withdrawal requests can be submitted daily or on a weekly Monday cycle.'
			},
			{
				key: 'rider_payout_fee_pct',
				label: 'MFS Payout Processing Fee (%)',
				type: 'number',
				defaultValue: 1.5,
				hint: 'Processing fee deducted on bKash, Nagad, and Rocket payout disbursements.'
			},
			{
				key: 'payout_dual_approval_threshold',
				label: 'Dual-Admin Approval Threshold (Paisa)',
				type: 'number',
				defaultValue: 2000000,
				hint: 'Withdrawals above this amount (e.g. 2,000,000 paisa = ৳20,000) require approval from two distinct administrators for security.'
			},
			{
				key: 'merchant_reserve_pct',
				label: 'Dispute & Refund Reserve (%)',
				type: 'number',
				defaultValue: 0,
				hint: 'Share of net earnings from the last 14 days held in reserve against potential customer dispute claims.'
			},
			{
				key: 'default_commission_pct',
				label: 'Platform Base Commission (%)',
				type: 'number',
				defaultValue: 15,
				hint: 'Standard platform commission deducted from merchant food orders.'
			},
			{
				key: 'rider_min_delivery_pay',
				label: 'Rider Minimum Delivery Pay (Paisa)',
				type: 'number',
				defaultValue: 8000,
				hint: 'Guaranteed minimum base pay per delivery in Paisa (8,000 paisa = ৳80).'
			}
		]
	},
	email: {
		group: 'email',
		title: 'ইমেইল ও SMTP কনফিগারেশন',
		englishTitle: 'Email & SMTP Configuration',
		description: 'ইনভয়েস, পাসওয়ার্ড রিসেট এবং ক্যাম্পেইন ইমেইল পাঠানোর SMTP সেটিংস।',
		fields: [
			{ key: 'smtp_host', label: 'SMTP Host', type: 'text', defaultValue: 'smtp.gmail.com' },
			{ key: 'smtp_port', label: 'SMTP Port', type: 'number', defaultValue: 587 },
			{ key: 'smtp_user', label: 'SMTP Username', type: 'text', defaultValue: '' },
			{ key: 'smtp_pass', label: 'SMTP Password', type: 'password', defaultValue: '' },
			{ key: 'from_address', label: 'From Email', type: 'text', defaultValue: 'no-reply@kazi.com.bd' }
		]
	},
	'social-login': {
		group: 'social-login',
		title: 'সোশ্যাল লগইন (Google / Facebook / Apple)',
		englishTitle: 'Social Login OAuth',
		description: '১-ক্লিক Google, Facebook এবং Apple লগইন OAuth ক্রেডেনশিয়াল পরিচালনা করুন।',
		testLabel: 'OAuth কনফিগারেশন যাচাই করুন',
		snippets: [
			{ label: 'Google OAuth Authorized Redirect URI', value: 'https://kazi.com.bd/api/v1/auth/google/callback', hint: 'Google Cloud Console → Credentials-এ এই URL যোগ করুন' },
			{ label: 'Facebook OAuth Redirect URI', value: 'https://kazi.com.bd/api/v1/auth/facebook/callback' }
		],
		fields: [
			{ key: 'google_enabled', label: 'Google Sign-In চালু', type: 'boolean', defaultValue: true },
			{ key: 'google_client_id', label: 'Google Client ID', type: 'text', defaultValue: '934384186684-sb75rm58e4jr5j4phd46rm0a5nj4c7fc.apps.googleusercontent.com' },
			{ key: 'google_client_secret', label: 'Google Client Secret', type: 'password', defaultValue: '' },
			{ key: 'facebook_enabled', label: 'Facebook Login চালু', type: 'boolean', defaultValue: false, hint: 'এই ফিচারটি এখনও ব্যাকএন্ডে ইমপ্লিমেন্ট করা হয়নি — শুধু কনফিগারেশন সংরক্ষিত হবে (Not yet implemented — stores configuration only)' },
			{ key: 'facebook_app_id', label: 'Facebook App ID', type: 'text', defaultValue: '' },
			{ key: 'facebook_app_secret', label: 'Facebook App Secret', type: 'password', defaultValue: '' },
			{ key: 'apple_enabled', label: 'Sign in with Apple (iOS) চালু', type: 'boolean', defaultValue: false, hint: 'এই ফিচারটি এখনও ব্যাকএন্ডে ইমপ্লিমেন্ট করা হয়নি — শুধু কনফিগারেশন সংরক্ষিত হবে (Not yet implemented — stores configuration only)' }
		]
	},
	'facebook-pixel': {
		group: 'facebook-pixel',
		title: 'Facebook Pixel ও Conversions API (CAPI)',
		englishTitle: 'Meta Pixel & Conversions API',
		description: 'বিজ্ঞাপন কনভার্শন ট্র্যাকিং এবং সার্ভার-সাইড CAPI ইভেন্ট (PageView, AddToCart, Purchase) কনফিগার করুন।',
		testLabel: 'Pixel কনফিগারেশন যাচাই করুন',
		fields: [
			{ key: 'enabled', label: 'Facebook Pixel সক্রিয়', type: 'boolean', defaultValue: false },
			{ key: 'pixel_id', label: 'Meta Pixel ID', type: 'text', defaultValue: '', placeholder: 'e.g. 123456789012345' },
			{ key: 'capi_enabled', label: 'Server-Side Conversions API (CAPI) চালু', type: 'boolean', defaultValue: false },
			{ key: 'capi_access_token', label: 'Conversions API Access Token', type: 'password', defaultValue: '' },
			{ key: 'test_event_code', label: 'Test Event Code (ঐচ্ছিক)', type: 'text', defaultValue: '', placeholder: 'TEST12345' },
			{ key: 'track_purchase', label: 'Purchase ও AddToCart ইভেন্ট ট্র্যাক করুন', type: 'boolean', defaultValue: true }
		]
	},
	'facebook-domain': {
		group: 'facebook-domain',
		title: 'Facebook ডোমেইন ভেরিফিকেশন',
		englishTitle: 'Meta Domain Verification',
		description: 'Meta Business Manager-এর জন্য ডোমেইন ভেরিফিকেশন মেটা ট্যাগ ও DNS TXT রেকর্ড যুক্ত করুন।',
		testLabel: 'ডোমেইন ভেরিফিকেশন যাচাই করুন',
		snippets: [
			{ label: 'HTML Meta Tag ফরম্যাট (স্বয়ংক্রিয়ভাবে হেডে যুক্ত হবে)', value: '<meta name="facebook-domain-verification" content="YOUR_VERIFICATION_CODE" />' }
		],
		fields: [
			{ key: 'verification_token', label: 'Meta Verification Content Code', type: 'text', defaultValue: '', placeholder: 'abc123xyz456...' },
			{ key: 'dns_txt_record', label: 'DNS TXT রেকর্ড (বিকল্প)', type: 'text', defaultValue: '', placeholder: 'facebook-domain-verification=...' },
			{ key: 'verified', label: 'ভেরিফায়েড স্ট্যাটাস', type: 'boolean', defaultValue: false }
		]
	},
	'facebook-catalog': {
		group: 'facebook-catalog',
		title: 'Facebook ক্যাটালগ XML ফিড',
		englishTitle: 'Facebook Product Catalog Sync',
		description: 'লাইভ প্রোডাক্ট ক্যাটালগ XML/RSS ফিড Meta Commerce Manager-এ স্বয়ংক্রিয় সিঙ্ক করুন।',
		testLabel: 'ক্যাটালগ ফিড ও প্রোডাক্ট সংখ্যা যাচাই করুন',
		snippets: [
			{ label: 'লাইভ Facebook / Google Commerce XML Feed URL', value: '/api/v1/catalog/facebook-feed.xml', hint: 'Meta Commerce Manager → Data Sources → Scheduled Feed-এ এই URL দিন' }
		],
		fields: [
			{ key: 'auto_sync', label: 'অটোমেটিক ক্যাটালগ ফিড সক্রিয়', type: 'boolean', defaultValue: true },
			{ key: 'catalog_id', label: 'Meta Catalog ID', type: 'text', defaultValue: '', placeholder: 'e.g. 9876543210' },
			{ key: 'sync_interval_hours', label: 'সিঙ্ক ইন্টারভ্যাল (ঘণ্টা)', type: 'number', defaultValue: 6 },
			{ key: 'exclude_out_of_stock', label: 'স্টক-আউট আইটেম ফিড থেকে বাদ দিন', type: 'boolean', defaultValue: true },
			{ key: 'feed_currency', label: 'ফিড কারেন্সি', type: 'select', defaultValue: 'BDT', options: [
				{ value: 'BDT', label: 'BDT (৳)' },
				{ value: 'USD', label: 'USD ($)' }
			]}
		]
	},
	'tiktok-pixel': {
		group: 'tiktok-pixel',
		title: 'TikTok Pixel ও Events API',
		englishTitle: 'TikTok Ads Pixel',
		description: 'TikTok বিজ্ঞাপনের ইভেন্ট ও কনভার্শন ট্র্যাকিং পিক্সেল সেট করুন।',
		testLabel: 'TikTok Pixel যাচাই করুন',
		fields: [
			{ key: 'enabled', label: 'TikTok Pixel সক্রিয়', type: 'boolean', defaultValue: false },
			{ key: 'pixel_id', label: 'TikTok Pixel ID', type: 'text', defaultValue: '', placeholder: 'CXXXXXXXXXXXXXXX' },
			{ key: 'events_api_enabled', label: 'TikTok Events API (Server-side) চালু', type: 'boolean', defaultValue: false },
			{ key: 'access_token', label: 'Events API Access Token', type: 'password', defaultValue: '' },
			{ key: 'test_event_code', label: 'Test Event Code', type: 'text', defaultValue: '' }
		]
	},
	'tag-manager': {
		group: 'tag-manager',
		title: 'Google Tag Manager, GA4 ও Data Layer',
		englishTitle: 'GTM & Google Analytics 4',
		description: 'GTM কন্টেইনার, GA4 মেজারমেন্ট আইডি এবং ই-কমার্স ডেটা লেয়ার ইভেন্ট যুক্ত করুন।',
		testLabel: 'GTM ও GA4 কনফিগ যাচাই করুন',
		fields: [
			{ key: 'gtm_enabled', label: 'Google Tag Manager সক্রিয়', type: 'boolean', defaultValue: false },
			{ key: 'gtm_container_id', label: 'GTM Container ID', type: 'text', defaultValue: '', placeholder: 'GTM-XXXXXXX' },
			{ key: 'ga4_enabled', label: 'Google Analytics 4 (GA4) সক্রিয়', type: 'boolean', defaultValue: false },
			{ key: 'ga4_measurement_id', label: 'GA4 Measurement ID', type: 'text', defaultValue: '', placeholder: 'G-XXXXXXXXXX' },
			{ key: 'ecommerce_datalayer', label: 'GA4 E-commerce Data Layer (view_item, purchase) চালু', type: 'boolean', defaultValue: true }
		]
	},
	'search-console': {
		group: 'search-console',
		title: 'Google Search Console ও SEO',
		englishTitle: 'SEO, Sitemap & Search Console',
		description: 'গুগল সাইট ভেরিফিকেশন, XML সাইটম্যাপ, ডিফল্ট মেটা টাইটেল এবং OpenGraph SEO কনফিগার করুন।',
		testLabel: 'সাইটম্যাপ ও ইনডেক্সযোগ্য পেজ যাচাই করুন',
		snippets: [
			{ label: 'লাইভ XML Sitemap URL', value: '/api/v1/sitemap.xml', hint: 'Google Search Console → Sitemaps সেকশনে এই URL সাবমিট করুন' }
		],
		fields: [
			{ key: 'verification_code', label: 'Google Site Verification Code', type: 'text', defaultValue: '', placeholder: 'google-site-verification token' },
			{ key: 'meta_title', label: 'ডিফল্ট SEO টাইটেল', type: 'text', defaultValue: 'KAZI SuperApp — ফুড, মার্ট ও পার্সেল ডেলিভারি' },
			{ key: 'meta_description', label: 'ডিফল্ট মেটা বিবরণ', type: 'textarea', defaultValue: 'বাংলাদেশের দ্রুততম ফুড, গ্রোসারি, ফার্মেসি ও পার্সেল ডেলিভারি সুপারঅ্যাপ।' },
			{ key: 'og_image_url', label: 'ডিফল্ট Social Share (OG) Image URL', type: 'text', defaultValue: 'https://kazi.com.bd/og-cover.jpg' },
			{ key: 'robots_allow_index', label: 'সার্চ ইঞ্জিন ইনডেক্সিং অনুমোদিত (index, follow)', type: 'boolean', defaultValue: true }
		]
	},
	offers: {
		group: 'offers',
		title: 'অফার ও ডিসকাউন্ট পলিসি',
		englishTitle: 'Offers & Discount Policy',
		description: 'কুপন স্ট্যাকিং, ফ্ল্যাশ ডিল, রেফারেল বোনাস এবং প্রথম অর্ডার অফার পলিসি নির্ধারণ করুন।',
		testLabel: 'অফার পলিসি যাচাই করুন',
		relatedLink: { label: 'সকল ক্যাম্পেইন ও কুপন ম্যানেজ করুন →', href: '/admin/campaigns' },
		fields: [
			{ key: 'first_order_coupon', label: 'প্রথম অর্ডার কুপন কোড', type: 'text', defaultValue: 'WELCOME50' },
			{ key: 'first_order_free_delivery', label: 'নতুন ইউজারের প্রথম অর্ডারে ফ্রি ডেলিভারি', type: 'boolean', defaultValue: true },
			{ key: 'flash_deals_enabled', label: 'হোমপেজ ফ্ল্যাশ ডিল সেকশন চালু', type: 'boolean', defaultValue: true },
			{ key: 'max_discount_pct', label: 'সর্বোচ্চ ডিসকাউন্ট লিমিট (%)', type: 'number', defaultValue: 50 },
			{ key: 'min_cart_for_voucher_bdt', label: 'ভাউচার ব্যবহারের সর্বনিম্ন কার্ট মূল্য (৳)', type: 'number', defaultValue: 200 },
			{ key: 'referral_bonus_bdt', label: 'রেফারেল বোনাস (৳)', type: 'number', defaultValue: 100 },
			{ key: 'allow_coupon_stacking', label: 'একাধিক কুপন একসাথে ব্যবহার অনুমোদিত', type: 'boolean', defaultValue: false }
		]
	},
	chat: {
		group: 'chat',
		title: 'লাইভ চ্যাট ও WhatsApp উইজেট',
		englishTitle: 'Live Chat & Support Widget',
		description: 'কাস্টমার সাপোর্ট লাইভ চ্যাট, AI অটো-রিপ্লাই, WhatsApp ফ্লোটিং উইজেট এবং মেসেঞ্জার প্লাগইন কনফিগার করুন।',
		testLabel: 'চ্যাট উইজেট কনফিগ যাচাই করুন',
		relatedLink: { label: 'সাপোর্ট টিকেট ইনবক্স দেখুন →', href: '/admin/support-tickets' },
		fields: [
			{ key: 'ai_first_enabled', label: 'AI ফার্স্ট অটো-রিপ্লাই চালু', type: 'boolean', defaultValue: true },
			{ key: 'whatsapp_enabled', label: 'WhatsApp ফ্লোটিং বাটন দেখান', type: 'boolean', defaultValue: true },
			{ key: 'whatsapp_number', label: 'WhatsApp সাপোর্ট নম্বর', type: 'text', defaultValue: '+8801700000099' },
			{ key: 'widget_position', label: 'উইজেটের অবস্থান', type: 'select', defaultValue: 'bottom-right', options: [
				{ value: 'bottom-right', label: 'নিচে ডানদিকে (Bottom Right)' },
				{ value: 'bottom-left', label: 'নিচে বামদিকে (Bottom Left)' }
			]},
			{ key: 'greeting_message', label: 'স্বাগত বার্তা (Greeting)', type: 'textarea', defaultValue: 'আসসালামু আলাইকুম! KAZI সাপোর্টে স্বাগতম। কীভাবে সাহায্য করতে পারি?' },
			{ key: 'messenger_page_id', label: 'Facebook Page ID (ঐচ্ছিক)', type: 'text', defaultValue: '' },
			{ key: 'tawkto_widget_id', label: 'Tawk.to / Crisp Widget ID (ঐচ্ছিক)', type: 'text', defaultValue: '' }
		]
	},
	currency: {
		group: 'currency',
		title: 'কারেন্সি, দেশ ও ভ্যাট সেটিংস',
		englishTitle: 'Currency, Country & VAT Settings',
		description: 'ডিফল্ট মুদ্রা, টাইমজোন, প্রতীক অবস্থান এবং ভ্যাট/সার্ভিস ফি শতাংশ নির্ধারণ করুন।',
		testLabel: 'কারেন্সি ও ভ্যাট যাচাই করুন',
		fields: [
			{ key: 'country', label: 'ডিফল্ট দেশ', type: 'select', defaultValue: 'BD', options: [
				{ value: 'BD', label: 'Bangladesh (বাংলাদেশ)' },
				{ value: 'US', label: 'United States' },
				{ value: 'AE', label: 'United Arab Emirates' }
			]},
			{ key: 'timezone', label: 'সিস্টেম টাইমজোন', type: 'select', defaultValue: 'Asia/Dhaka', options: [
				{ value: 'Asia/Dhaka', label: 'Asia/Dhaka (GMT+6)' },
				{ value: 'UTC', label: 'UTC (GMT+0)' }
			]},
			{ key: 'currency_code', label: 'ডিফল্ট কারেন্সি', type: 'select', defaultValue: 'BDT', options: [
				{ value: 'BDT', label: 'BDT (৳)' },
				{ value: 'USD', label: 'USD ($)' }
			]},
			{ key: 'symbol_position', label: 'প্রতীক অবস্থান', type: 'select', defaultValue: 'left', options: [
				{ value: 'left', label: 'বামে (৳৫০০)' },
				{ value: 'right', label: 'ডানে (৫০০৳)' }
			]},
			{ key: 'usd_exchange_rate', label: '১ USD সমান কত BDT', type: 'number', defaultValue: 120 },
			{ key: 'vat_percent', label: 'ডিফল্ট VAT (%)', type: 'number', defaultValue: 5 },
			{ key: 'service_fee_bdt', label: 'প্ল্যাটফর্ম সার্ভিস ফি (৳)', type: 'number', defaultValue: 5 },
			{ key: 'tax_inclusive_prices', label: 'মেনু মূল্যে VAT অন্তর্ভুক্ত (Tax Inclusive)', type: 'boolean', defaultValue: true }
		]
	},
	domains: {
		group: 'domains',
		title: 'ডোমেইন ও হোয়াইট-লেবেল SSL',
		englishTitle: 'Custom Domains & Edge SSL',
		description: 'প্রাইমারি ওয়েব ডোমেইন, API সাব-ডোমেইন, কাস্টম CNAME এবং Cloudflare Edge SSL কনফিগার করুন।',
		testLabel: 'ডোমেইন ও SSL স্ট্যাটাস যাচাই করুন',
		snippets: [
			{ label: 'কাস্টম ডোমেইন CNAME রেকর্ড', value: 'CNAME @ -> proxy.kazi.com.bd (Cloudflare Proxied)', hint: 'আপনার ডোমেইন DNS প্যানেলে এই CNAME যুক্ত করুন' }
		],
		fields: [
			{ key: 'primary_domain', label: 'প্রাইমারি ওয়েব ডোমেইন', type: 'text', defaultValue: 'kazi.com.bd' },
			{ key: 'api_domain', label: 'API সাব-ডোমেইন', type: 'text', defaultValue: 'api.kazi.com.bd' },
			{ key: 'merchant_domain', label: 'মার্চেন্ট পোর্টাল ডোমেইন', type: 'text', defaultValue: 'partner.kazi.com.bd' },
			{ key: 'force_https', label: 'HTTPS রিডাইরেক্ট বাধ্যতামূলক', type: 'boolean', defaultValue: true },
			{ key: 'cloudflare_edge_ssl', label: 'Cloudflare Edge SSL (Full Strict) চালু', type: 'boolean', defaultValue: true }
		]
	},
	'order-settings': {
		group: 'order-settings',
		title: 'অর্ডার পলিসি ও রাইডার ক্যাপাসিটি',
		englishTitle: 'Order Policy & Rider Capacity',
		description: 'রাইডারের একই সাথে সর্বোচ্চ ডেলিভারি ধারণক্ষমতা (ক্যাপাসিটি), অটো অর্ডার কনফার্মেশন ও ক্যান্সেল পলিসি কনফিগার করুন।',
		testLabel: 'অর্ডার পলিসি যাচাই করুন',
		fields: [
			{ key: 'max_capacity_bike', label: 'মোটরসাইকেলে সর্বোচ্চ সক্রিয় অর্ডার (ক্যাপাসিটি)', type: 'number', defaultValue: 3 },
			{ key: 'max_capacity_bicycle', label: 'বাইসাইকেলে সর্বোচ্চ সক্রিয় অর্ডার (ক্যাপাসিটি)', type: 'number', defaultValue: 2 },
			{ key: 'max_capacity_parcel', label: 'পার্সেল ডেলিভারিতে সর্বোচ্চ সক্রিয় পার্সেল (ক্যাপাসিটি)', type: 'number', defaultValue: 5 },
			{ key: 'max_capacity_ride', label: 'রাইড ট্রিপে সর্বোচ্চ সক্রিয় যাত্রী (ক্যাপাসিটি)', type: 'number', defaultValue: 1 },
			{ key: 'min_order_bdt', label: 'মিনিমাম অর্ডার মূল্য (৳)', type: 'number', defaultValue: 100 },
			{ key: 'max_cod_limit_bdt', label: 'সর্বোচ্চ COD অর্ডার লিমিট (৳)', type: 'number', defaultValue: 10000 },
			{ key: 'auto_confirm_orders', label: 'অর্ডার অটো-কনফার্ম চালু', type: 'boolean', defaultValue: false },
			{ key: 'auto_cancel_minutes', label: 'মার্চেন্ট রেসপন্স না করলে অটো-ক্যান্সেল (মিনিট)', type: 'number', defaultValue: 15 },
			{ key: 'customer_cancel_window_min', label: 'কাস্টমার ফ্রি ক্যান্সেল সময়সীমা (মিনিট)', type: 'number', defaultValue: 5 },
			{ key: 'scheduled_orders_enabled', label: 'অ্যাডভান্স শিডিউল অর্ডার চালু', type: 'boolean', defaultValue: true },
			{ key: 'require_delivery_otp', label: 'ডেলিভারিতে ৪ সংখ্যার OTP যাচাই বাধ্যতামূলক', type: 'boolean', defaultValue: true },
			{ key: 'require_dropoff_photo', label: 'ড্রপ-অফ প্রুফ ফটো বাধ্যতামূলক', type: 'boolean', defaultValue: false }
		]
	},
	products: {
		group: 'products',
		title: 'প্রোডাক্ট ও ক্যাটালগ পলিসি',
		englishTitle: 'Product Catalog Rules',
		description: 'স্টক ট্র্যাকিং, লো-স্টক অ্যালার্ট, ভ্যারিয়েন্ট ও কাস্টমার রিভিউ পলিসি নির্ধারণ করুন।',
		testLabel: 'প্রোডাক্ট পলিসি যাচাই করুন',
		relatedLink: { label: 'সকল প্রোডাক্ট ক্যাটালগ দেখুন →', href: '/admin/catalog/products' },
		fields: [
			{ key: 'auto_approve_menu', label: 'মার্চেন্টের নতুন ডিশ অটো-অ্যাপ্রুভ', type: 'boolean', defaultValue: true },
			{ key: 'default_low_stock_alert', label: 'ডিফল্ট লো-স্টক অ্যালার্ট সংখ্যা', type: 'number', defaultValue: 5 },
			{ key: 'max_images_per_product', label: 'প্রতি প্রোডাক্টে সর্বোচ্চ ছবি', type: 'number', defaultValue: 5 },
			{ key: 'allow_variants_addons', label: 'প্রোডাক্ট ভ্যারিয়েন্ট ও অ্যাড-অন চালু', type: 'boolean', defaultValue: true },
			{ key: 'show_out_of_stock', label: 'স্টক-আউট আইটেম ধূসর করে দেখাও', type: 'boolean', defaultValue: true },
			{ key: 'allow_customer_reviews', label: 'কাস্টমার রিভিউ ও রেটিং চালু', type: 'boolean', defaultValue: true },
			{ key: 'verified_purchase_only', label: 'শুধু ভেরিফায়েড অর্ডার থেকেই রিভিউ', type: 'boolean', defaultValue: true }
		]
	},
	blog: {
		group: 'blog',
		title: 'ব্লগ ও কনটেন্ট CMS',
		englishTitle: 'Blog & Content Settings',
		relatedLink: { label: 'ব্লগ পোস্ট লিখুন ও ম্যানেজ করুন →', href: '/admin/blog-posts' },
		description: 'ফুড ব্লগ, রেসিপি আর্টিকেল, SEO স্কিমা এবং ইউজার কমেন্ট মডারেশন সেটিংস।',
		testLabel: 'ব্লগ কনফিগ যাচাই করুন',
		fields: [
			{ key: 'blog_enabled', label: 'ব্লগ সেকশন চালু', type: 'boolean', defaultValue: true },
			{ key: 'posts_per_page', label: 'প্রতি পেজে আর্টিকেল সংখ্যা', type: 'number', defaultValue: 12 },
			{ key: 'featured_posts_count', label: 'ফিচার্ড আর্টিকেল সংখ্যা', type: 'number', defaultValue: 3 },
			{ key: 'default_author_name', label: 'ডিফল্ট লেখকের নাম', type: 'text', defaultValue: 'KAZI Editorial Team' },
			{ key: 'moderate_comments', label: 'কমেন্ট পাবলিশের আগে অ্যাডমিন অ্যাপ্রুভাল', type: 'boolean', defaultValue: true },
			{ key: 'seo_schema_markup', label: 'Article JSON-LD SEO Schema সক্রিয়', type: 'boolean', defaultValue: true }
		]
	},
	invoices: {
		group: 'invoices',
		title: 'ইনভয়েস ও থার্মাল প্রিন্টার সেটিংস',
		englishTitle: 'Invoice, VAT Challan & Thermal Receipt',
		description: '৮০mm থার্মাল প্রিন্টার রিসিপ্ট ও PDF ইনভয়েসের কোম্পানির নাম, BIN/VAT নম্বর, QR কোড ও ফুটার বার্তা।',
		testLabel: 'ইনভয়েস টেমপ্লেট যাচাই করুন',
		fields: [
			{ key: 'company_legal_name', label: 'প্রতিষ্ঠানের আইনি নাম', type: 'text', defaultValue: 'KAZI Technologies Ltd.' },
			{ key: 'company_address', label: 'অফিসের ঠিকানা', type: 'text', defaultValue: 'House 12, Road 27, Dhanmondi, Dhaka-1209' },
			{ key: 'support_phone', label: 'হেল্পলাইন / ইনভয়েস ফোন নম্বর', type: 'text', defaultValue: '+880 9612-16999' },
			{ key: 'bin_vat_number', label: 'BIN / VAT রেজিস্ট্রেশন নম্বর (Mushak 6.3)', type: 'text', defaultValue: 'BIN-004928174-0102' },
			{ key: 'invoice_prefix', label: 'ইনভয়েস প্রিফিক্স', type: 'text', defaultValue: 'INV-KZ' },
			{ key: 'printer_width', label: 'থার্মাল প্রিন্টার পেপার সাইজ', type: 'select', defaultValue: '80mm', options: [
				{ value: '80mm', label: '80mm Thermal POS (স্ট্যান্ডার্ড)' },
				{ value: '58mm', label: '58mm Compact POS' },
				{ value: 'a4', label: 'A4 PDF ইনভয়েস' }
			]},
			{ key: 'show_qr_code', label: 'রিসিপ্টে অর্ডার ট্র্যাকিং QR কোড দেখাও', type: 'boolean', defaultValue: true },
			{ key: 'show_vat_breakdown', label: 'ভ্যাট ব্রেকডাউন আলাদা করে দেখাও', type: 'boolean', defaultValue: true },
			{ key: 'auto_email_invoice', label: 'ডেলিভারি শেষে অটো PDF ইনভয়েস ইমেইল', type: 'boolean', defaultValue: true },
			{ key: 'footer_note', label: 'ইনভয়েস ফুটার বার্তা', type: 'textarea', defaultValue: 'KAZI SuperApp-এর সাথে থাকার জন্য ধন্যবাদ!' }
		]
	},
	'reward-points': {
		group: 'reward-points',
		title: 'রিওয়ার্ড পয়েন্ট ও লয়্যালটি রুলস',
		englishTitle: 'Loyalty & Reward Points Rules',
		description: 'অর্ডারে পয়েন্ট অর্জন, রিডিম ভ্যালু, সাইনআপ বোনাস এবং পয়েন্টের মেয়াদ নির্ধারণ করুন।',
		testLabel: 'লয়্যালটি রুল যাচাই করুন',
		fields: [
			{ key: 'enabled', label: 'লয়্যালটি পয়েন্ট প্রোগ্রাম চালু', type: 'boolean', defaultValue: true },
			{ key: 'points_per_100_bdt', label: 'প্রতি ৳১০০ অর্ডারে অর্জিত পয়েন্ট', type: 'number', defaultValue: 10 },
			{ key: 'bdt_per_100_points', label: '১০০ পয়েন্টের সমমূল্য (৳)', type: 'number', defaultValue: 25 },
			{ key: 'min_redeem_points', label: 'রিডিমের ন্যূনতম পয়েন্ট', type: 'number', defaultValue: 100 },
			{ key: 'max_order_redeem_pct', label: 'অর্ডারের সর্বোচ্চ কত % পয়েন্ট দিয়ে পরিশোধযোগ্য', type: 'number', defaultValue: 30 },
			{ key: 'signup_bonus_points', label: 'নতুন অ্যাকাউন্ট সাইনআপ বোনাস পয়েন্ট', type: 'number', defaultValue: 50 },
			{ key: 'expiry_days', label: 'পয়েন্টের মেয়াদ (দিন)', type: 'number', defaultValue: 180 }
		]
	},
	epbx: {
		group: 'epbx',
		title: 'ePBX অটো কল ও ক্লাউড কল সেন্টার',
		englishTitle: 'Cloud ePBX, Auto-IVR & Call Masking',
		description: 'অটোমেটিক IVR অর্ডার কনফার্মেশন কল, নম্বর মাস্কিং, ড্রপ কল অ্যালার্ট এবং SIP VoIP কনফিগারেশন।',
		testLabel: 'ePBX কানেকশন যাচাই করুন',
		fields: [
			{ key: 'enabled', label: 'ePBX ও কল মাস্কিং চালু', type: 'boolean', defaultValue: false },
			{ key: 'provider', label: 'VoIP / ePBX প্রোভাইডার', type: 'select', defaultValue: 'brilliant', options: [
				{ value: 'brilliant', label: 'Brilliant Cloud PBX (BD)' },
				{ value: 'amberit', label: 'AmberIT IP Telephony' },
				{ value: 'twilio', label: 'Twilio Voice' },
				{ value: 'custom', label: 'Custom Asterisk / FreePBX' }
			]},
			{ key: 'sip_endpoint', label: 'SIP / Webhook URL', type: 'text', defaultValue: '', placeholder: 'https://pbx.example.com/api/call' },
			{ key: 'api_secret', label: 'ePBX API Secret / Token', type: 'password', defaultValue: '' },
			{ key: 'hotline_number', label: 'কাস্টমার হটলাইন নম্বর', type: 'text', defaultValue: '16999' },
			{ key: 'auto_ivr_confirm', label: 'হাই-ভ্যালু COD অর্ডারে অটো IVR কনফার্মেশন কল', type: 'boolean', defaultValue: false },
			{ key: 'drop_call_alert', label: 'মিসড / ড্রপ কল অ্যালার্ট নোটিফিকেশন', type: 'boolean', defaultValue: true }
		]
	},
	bizmation: {
		group: 'bizmation',
		title: 'Bizmation ERP ও POS সিঙ্ক',
		englishTitle: 'ERP, Accounting & POS Sync',
		description: 'এক্সটার্নাল POS, ক্লাউড অ্যাকাউন্টিং ERP ও ইনভেন্টরি ওয়েবহুক রিয়েল-টাইম সিঙ্ক কনফিগার করুন।',
		testLabel: 'ERP Webhook যাচাই করুন',
		fields: [
			{ key: 'enabled', label: 'ERP অটো-সিঙ্ক চালু', type: 'boolean', defaultValue: false },
			{ key: 'webhook_url', label: 'ERP Webhook Endpoint', type: 'text', defaultValue: '', placeholder: 'https://erp.example.com/webhooks/kazi' },
			{ key: 'api_secret', label: 'Webhook Signing Secret (HMAC)', type: 'password', defaultValue: '' },
			{ key: 'sync_orders', label: 'অর্ডার ও সেটেলমেন্ট সিঙ্ক চালু', type: 'boolean', defaultValue: true },
			{ key: 'sync_inventory', label: 'রিয়েল-টাইম ইনভেন্টরি সিঙ্ক চালু', type: 'boolean', defaultValue: true },
			{ key: 'sync_accounting', label: 'ইনভয়েস ও ভ্যাট লেজার সিঙ্ক চালু', type: 'boolean', defaultValue: false },
			{ key: 'sync_interval_min', label: 'ব্যাকগ্রাউন্ড সিঙ্ক ইন্টারভ্যাল (মিনিট)', type: 'number', defaultValue: 15 }
		]
	}
};
