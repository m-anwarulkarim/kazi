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
		title: 'Delivery Charge & Zone Pricing',
		englishTitle: 'Delivery Charge Configuration',
		description: 'Configure base delivery fee, inside/outside Dhaka flat rate, per-kilometre rate and free delivery threshold.',
		testLabel: 'Verify charge config',
		relatedLink: { label: 'See dynamic pricing & surge engine →', href: '/admin/pricing-engine' },
		fields: [
			{ key: 'base_fee_bdt', label: 'Base delivery fee', type: 'number', defaultValue: 30, hint: 'Base charge for the first 2 km' },
			{ key: 'per_km_fee_bdt', label: 'Per-kilometre charge', type: 'number', defaultValue: 10 },
			{ key: 'inside_dhaka_flat_bdt', label: 'Inside-Dhaka standard flat charge', type: 'number', defaultValue: 60 },
			{ key: 'outside_dhaka_flat_bdt', label: 'Outside-Dhaka flat charge', type: 'number', defaultValue: 120 },
			{ key: 'free_delivery_min_bdt', label: 'Free-delivery minimum order', type: 'number', defaultValue: 500 },
			{ key: 'priority_fee_bdt', label: 'Priority express fee', type: 'number', defaultValue: 25 },
			{ key: 'max_delivery_radius_km', label: 'Maximum delivery radius (km)', type: 'number', defaultValue: 15 },
			{ key: 'rain_surge_enabled', label: 'Auto-enable rain/weather surge', type: 'boolean', defaultValue: true, hint: 'Auto surge multiplier triggers in bad weather' },
			{ key: 'night_surge_enabled', label: 'Enable night surge after 11 PM', type: 'boolean', defaultValue: false }
		]
	},
	'advance-payment': {
		group: 'advance-payment',
		title: 'Advance Payment Rules',
		englishTitle: 'Advance Payment Rules',
		description: 'Set rules for mandatory partial advance payment on high-value or high-risk COD orders.',
		testLabel: 'Verify advance rule',
		fields: [
			{ key: 'enabled', label: 'Advance payment mandatory', type: 'boolean', defaultValue: false, hint: 'When enabled, COD orders above the threshold require advance payment' },
			{ key: 'threshold_bdt', label: 'Minimum order threshold', type: 'number', defaultValue: 2500 },
			{ key: 'advance_type', label: 'Advance calculation type', type: 'select', defaultValue: 'percentage', options: [
				{ value: 'percentage', label: 'Percentage of order (%)' },
				{ value: 'fixed', label: 'Fixed amount' },
				{ value: 'delivery_only', label: 'Delivery charge only' }
			]},
			{ key: 'advance_percent', label: 'Advance percent (%) or fixed amount', type: 'number', defaultValue: 20 },
			{ key: 'require_for_new_users', label: 'Required on new customers\' high-value orders', type: 'boolean', defaultValue: true },
			{ key: 'exempt_prime_users', label: 'Exempt Prime / VIP members', type: 'boolean', defaultValue: true }
		]
	},
	sms: {
		group: 'sms',
		title: 'SMS & OTP Gateway',
		englishTitle: 'SMS & OTP Gateway',
		description: 'Set up the SMS provider and templates for OTP login and order status notifications.',
		testLabel: 'Test SMS gateway',
		fields: [
			{ key: 'enabled', label: 'SMS gateway enabled', type: 'boolean', defaultValue: true },
			{ key: 'provider', label: 'SMS provider', type: 'select', defaultValue: 'sslwireless', options: [
				{ value: 'sslwireless', label: 'SSL Wireless (BD)' },
				{ value: 'bulksmsbd', label: 'BulkSMS BD' },
				{ value: 'mimsms', label: 'MiMSMS BD' },
				{ value: 'twilio', label: 'Twilio International' },
				{ value: 'mock', label: 'Development Mock (Console)' }
			]},
			{ key: 'api_url', label: 'Gateway API Endpoint', type: 'text', defaultValue: 'https://smsplus.sslwireless.com/api/v3/send-sms', placeholder: 'https://...' },
			{ key: 'api_key', label: 'API Key / Token', type: 'password', defaultValue: '', placeholder: 'SMS API Key' },
			{ key: 'sender_id', label: 'Sender ID / Masking', type: 'text', defaultValue: 'KAZIAPP' },
			{ key: 'otp_expiry_sec', label: 'OTP lifetime (seconds)', type: 'number', defaultValue: 120 },
			{ key: 'send_order_confirm_sms', label: 'Send SMS on order confirmation', type: 'boolean', defaultValue: true },
			{ key: 'send_delivery_otp_sms', label: 'Send delivery OTP via SMS', type: 'boolean', defaultValue: true },
			{ key: 'otp_template', label: 'OTP message template', type: 'textarea', defaultValue: 'Your KAZI verification code is {{otp}}. Use within 2 minutes.' }
		]
	},
	'fraud-check': {
		group: 'fraud-check',
		title: 'Fraud Check & Risk Guard',
		englishTitle: 'Fraud Detection Settings',
		description: 'Configure risk-scoring thresholds and courier fraud APIs to block fake orders, high return ratios and coupon abuse.',
		testLabel: 'Verify fraud config',
		relatedLink: { label: 'Live fraud detection & score simulator →', href: '/admin/security/fraud' },
		fields: [
			{ key: 'enabled', label: 'Enable auto fraud scoring engine', type: 'boolean', defaultValue: true },
			{ key: 'auto_block_score', label: 'Auto-block risk score (0-100)', type: 'number', defaultValue: 80, hint: 'Orders above this score are held in the review queue' },
			{ key: 'max_cod_orders_per_hour', label: 'Maximum COD orders per hour', type: 'number', defaultValue: 3 },
			{ key: 'min_courier_success_pct', label: 'Minimum courier delivery success (%)', type: 'number', defaultValue: 60, hint: 'Below this, COD is disabled and advance payment is required' },
			{ key: 'block_duplicate_coupon_ip', label: 'Block duplicate coupons from the same IP', type: 'boolean', defaultValue: true },
			{ key: 'block_vpn_checkout', label: 'Block high-value COD from VPN/Proxy', type: 'boolean', defaultValue: false },
			{ key: 'courier_fraud_api_key', label: 'Steadfast / Pathao Fraud Check API Key', type: 'password', defaultValue: '' }
		]
	},
	'payment-methods': {
		group: 'payment-methods',
		title: 'Payment Gateway Settings',
		englishTitle: 'Payment Methods & Gateways',
		description: 'Enable and configure Cash on Delivery, bKash, Nagad, Rocket, KAZI Wallet and SSLCommerz.',
		testLabel: 'Verify payment gateway status',
		fields: [
			{ key: 'sandbox_mode', label: 'Sandbox / Test Mode', type: 'boolean', defaultValue: true, hint: 'Turn off Sandbox before taking live transactions' },
			{ key: 'cod_enabled', label: 'Enable Cash on Delivery (COD)', type: 'boolean', defaultValue: true },
			{ key: 'wallet_enabled', label: 'Enable KAZI Wallet payment', type: 'boolean', defaultValue: true },
			{ key: 'bkash_enabled', label: 'Enable bKash tokenised payment', type: 'boolean', defaultValue: true },
			{ key: 'bkash_app_key', label: 'bKash App Key', type: 'password', defaultValue: '' },
			{ key: 'bkash_app_secret', label: 'bKash App Secret', type: 'password', defaultValue: '' },
			{ key: 'bkash_username', label: 'bKash Merchant Username', type: 'text', defaultValue: '' },
			{ key: 'nagad_enabled', label: 'Enable Nagad payment', type: 'boolean', defaultValue: true },
			{ key: 'nagad_merchant_id', label: 'Nagad Merchant ID', type: 'text', defaultValue: '' },
			{ key: 'rocket_enabled', label: 'Enable Rocket (DBBL) MFS', type: 'boolean', defaultValue: false },
			{ key: 'rocket_merchant_number', label: 'Rocket Merchant Number', type: 'text', defaultValue: '' },
			{ key: 'sslcommerz_enabled', label: 'Enable SSLCommerz (Visa/Master/Amex)', type: 'boolean', defaultValue: true },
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
				hint: 'Withdrawals above this amount (e.g. 2,000,000 minor units) require approval from two distinct administrators for security.'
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
				hint: 'Guaranteed minimum base pay per delivery, in minor units.'
			}
		]
	},
	email: {
		group: 'email',
		title: 'Email & SMTP Configuration',
		englishTitle: 'Email & SMTP Configuration',
		description: 'SMTP settings for invoices, password resets and campaign emails.',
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
		title: 'Social Login (Google / Facebook / Apple)',
		englishTitle: 'Social Login OAuth',
		description: 'Manage one-click Google, Facebook and Apple OAuth sign-in credentials.',
		testLabel: 'Verify OAuth configuration',
		snippets: [
			{ label: 'Google OAuth Authorized Redirect URI', value: 'https://kazi.com.bd/api/v1/auth/google/callback', hint: 'Add this URL under Google Cloud Console → Credentials' },
			{ label: 'Facebook OAuth Redirect URI', value: 'https://kazi.com.bd/api/v1/auth/facebook/callback' }
		],
		fields: [
			{ key: 'google_enabled', label: 'Enable Google Sign-In', type: 'boolean', defaultValue: true },
			{ key: 'google_client_id', label: 'Google Client ID', type: 'text', defaultValue: '934384186684-sb75rm58e4jr5j4phd46rm0a5nj4c7fc.apps.googleusercontent.com' },
			{ key: 'google_client_secret', label: 'Google Client Secret', type: 'password', defaultValue: '' },
			{ key: 'facebook_enabled', label: 'Enable Facebook Login', type: 'boolean', defaultValue: false, hint: 'Not yet implemented in the backend — this stores configuration only' },
			{ key: 'facebook_app_id', label: 'Facebook App ID', type: 'text', defaultValue: '' },
			{ key: 'facebook_app_secret', label: 'Facebook App Secret', type: 'password', defaultValue: '' },
			{ key: 'apple_enabled', label: 'Enable Sign in with Apple (iOS)', type: 'boolean', defaultValue: false, hint: 'Not yet implemented in the backend — this stores configuration only' }
		]
	},
	'facebook-pixel': {
		group: 'facebook-pixel',
		title: 'Facebook Pixel & Conversions API (CAPI)',
		englishTitle: 'Meta Pixel & Conversions API',
		description: 'Configure ad conversion tracking and server-side CAPI events (PageView, AddToCart, Purchase).',
		testLabel: 'Verify Pixel configuration',
		fields: [
			{ key: 'enabled', label: 'Facebook Pixel enabled', type: 'boolean', defaultValue: false },
			{ key: 'pixel_id', label: 'Meta Pixel ID', type: 'text', defaultValue: '', placeholder: 'e.g. 123456789012345' },
			{ key: 'capi_enabled', label: 'Enable Server-Side Conversions API (CAPI)', type: 'boolean', defaultValue: false },
			{ key: 'capi_access_token', label: 'Conversions API Access Token', type: 'password', defaultValue: '' },
			{ key: 'test_event_code', label: 'Test Event Code (optional)', type: 'text', defaultValue: '', placeholder: 'TEST12345' },
			{ key: 'track_purchase', label: 'Track Purchase and AddToCart events', type: 'boolean', defaultValue: true }
		]
	},
	'facebook-domain': {
		group: 'facebook-domain',
		title: 'Facebook Domain Verification',
		englishTitle: 'Meta Domain Verification',
		description: 'Add the domain verification meta tag and DNS TXT record required by Meta Business Manager.',
		testLabel: 'Verify domain verification',
		snippets: [
			{ label: 'HTML meta tag (added automatically to the page head)', value: '<meta name="facebook-domain-verification" content="YOUR_VERIFICATION_CODE" />' }
		],
		fields: [
			{ key: 'verification_token', label: 'Meta Verification Content Code', type: 'text', defaultValue: '', placeholder: 'abc123xyz456...' },
			{ key: 'dns_txt_record', label: 'DNS TXT record (alternative)', type: 'text', defaultValue: '', placeholder: 'facebook-domain-verification=...' },
			{ key: 'verified', label: 'Verified status', type: 'boolean', defaultValue: false }
		]
	},
	'facebook-catalog': {
		group: 'facebook-catalog',
		title: 'Facebook Catalog XML Feed',
		englishTitle: 'Facebook Product Catalog Sync',
		description: 'Auto-sync the live product catalog XML/RSS feed to Meta Commerce Manager.',
		testLabel: 'Verify catalog feed and product count',
		snippets: [
			{ label: 'Live Facebook / Google Commerce XML feed URL', value: '/api/v1/catalog/facebook-feed.xml', hint: 'Add this URL under Meta Commerce Manager → Data Sources → Scheduled Feed' }
		],
		fields: [
			{ key: 'auto_sync', label: 'Enable automatic catalog feed', type: 'boolean', defaultValue: true },
			{ key: 'catalog_id', label: 'Meta Catalog ID', type: 'text', defaultValue: '', placeholder: 'e.g. 9876543210' },
			{ key: 'sync_interval_hours', label: 'Sync interval (hours)', type: 'number', defaultValue: 6 },
			{ key: 'exclude_out_of_stock', label: 'Exclude out-of-stock items from the feed', type: 'boolean', defaultValue: true },
			{ key: 'feed_currency', label: 'Feed currency', type: 'select', defaultValue: 'BDT', options: [
				{ value: 'BDT', label: 'BDT' },
				{ value: 'USD', label: 'USD ($)' }
			]}
		]
	},
	'tiktok-pixel': {
		group: 'tiktok-pixel',
		title: 'TikTok Pixel & Events API',
		englishTitle: 'TikTok Ads Pixel',
		description: 'Set up TikTok advertising event and conversion tracking pixel.',
		testLabel: 'Verify TikTok Pixel',
		fields: [
			{ key: 'enabled', label: 'TikTok Pixel enabled', type: 'boolean', defaultValue: false },
			{ key: 'pixel_id', label: 'TikTok Pixel ID', type: 'text', defaultValue: '', placeholder: 'CXXXXXXXXXXXXXXX' },
			{ key: 'events_api_enabled', label: 'Enable TikTok Events API (server-side)', type: 'boolean', defaultValue: false },
			{ key: 'access_token', label: 'Events API Access Token', type: 'password', defaultValue: '' },
			{ key: 'test_event_code', label: 'Test Event Code', type: 'text', defaultValue: '' }
		]
	},
	'tag-manager': {
		group: 'tag-manager',
		title: 'Google Tag Manager, GA4 & Data Layer',
		englishTitle: 'GTM & Google Analytics 4',
		description: 'Add the GTM container, GA4 measurement ID and e-commerce data layer events.',
		testLabel: 'Verify GTM & GA4 config',
		fields: [
			{ key: 'gtm_enabled', label: 'Google Tag Manager enabled', type: 'boolean', defaultValue: false },
			{ key: 'gtm_container_id', label: 'GTM Container ID', type: 'text', defaultValue: '', placeholder: 'GTM-XXXXXXX' },
			{ key: 'ga4_enabled', label: 'Google Analytics 4 (GA4) enabled', type: 'boolean', defaultValue: false },
			{ key: 'ga4_measurement_id', label: 'GA4 Measurement ID', type: 'text', defaultValue: '', placeholder: 'G-XXXXXXXXXX' },
			{ key: 'ecommerce_datalayer', label: 'Enable GA4 e-commerce data layer (view_item, purchase)', type: 'boolean', defaultValue: true }
		]
	},
	'search-console': {
		group: 'search-console',
		title: 'Google Search Console & SEO',
		englishTitle: 'SEO, Sitemap & Search Console',
		description: 'Configure Google site verification, XML sitemap, default meta title and OpenGraph SEO.',
		testLabel: 'Verify sitemap and indexable pages',
		snippets: [
			{ label: 'Live XML Sitemap URL', value: '/api/v1/sitemap.xml', hint: 'Submit this URL under Google Search Console → Sitemaps' }
		],
		fields: [
			{ key: 'verification_code', label: 'Google Site Verification Code', type: 'text', defaultValue: '', placeholder: 'google-site-verification token' },
			{ key: 'meta_title', label: 'Default SEO title', type: 'text', defaultValue: 'KAZI SuperApp — Food, Mart & Parcel Delivery' },
			{ key: 'meta_description', label: 'Default meta description', type: 'textarea', defaultValue: 'The fastest food, grocery, pharmacy and parcel delivery super-app in Bangladesh.' },
			{ key: 'og_image_url', label: 'Default Social Share (OG) image URL', type: 'text', defaultValue: 'https://kazi.com.bd/og-cover.jpg' },
			{ key: 'robots_allow_index', label: 'Allow search engine indexing (index, follow)', type: 'boolean', defaultValue: true }
		]
	},
	offers: {
		group: 'offers',
		title: 'Offer & Discount Policy',
		englishTitle: 'Offers & Discount Policy',
		description: 'Configure coupon stacking, flash deals, referral bonus and first-order offer policy.',
		testLabel: 'Verify offer policy',
		relatedLink: { label: 'Manage all campaigns & coupons →', href: '/admin/campaigns' },
		fields: [
			{ key: 'first_order_coupon', label: 'First-order coupon code', type: 'text', defaultValue: 'WELCOME50' },
			{ key: 'first_order_free_delivery', label: 'Free delivery on a new user\'s first order', type: 'boolean', defaultValue: true },
			{ key: 'flash_deals_enabled', label: 'Enable homepage flash deal section', type: 'boolean', defaultValue: true },
			{ key: 'max_discount_pct', label: 'Maximum discount limit (%)', type: 'number', defaultValue: 50 },
			{ key: 'min_cart_for_voucher_bdt', label: 'Minimum cart value to use a voucher', type: 'number', defaultValue: 200 },
			{ key: 'referral_bonus_bdt', label: 'Referral bonus', type: 'number', defaultValue: 100 },
			{ key: 'allow_coupon_stacking', label: 'Allow multiple coupons to be used together', type: 'boolean', defaultValue: false }
		]
	},
	chat: {
		group: 'chat',
		title: 'Live Chat & WhatsApp Widget',
		englishTitle: 'Live Chat & Support Widget',
		description: 'Configure customer support live chat, AI auto-reply, floating WhatsApp widget and Messenger plugin.',
		testLabel: 'Verify chat widget config',
		relatedLink: { label: 'Open support ticket inbox →', href: '/admin/support-tickets' },
		fields: [
			{ key: 'ai_first_enabled', label: 'Enable AI-first auto-reply', type: 'boolean', defaultValue: true },
			{ key: 'whatsapp_enabled', label: 'Show WhatsApp floating button', type: 'boolean', defaultValue: true },
			{ key: 'whatsapp_number', label: 'WhatsApp support number', type: 'text', defaultValue: '+8801700000099' },
			{ key: 'widget_position', label: 'Widget position', type: 'select', defaultValue: 'bottom-right', options: [
				{ value: 'bottom-right', label: 'Bottom right' },
				{ value: 'bottom-left', label: 'Bottom left' }
			]},
			{ key: 'greeting_message', label: 'Greeting message', type: 'textarea', defaultValue: 'Welcome to KAZI Support! How can we help?' },
			{ key: 'messenger_page_id', label: 'Facebook Page ID (optional)', type: 'text', defaultValue: '' },
			{ key: 'tawkto_widget_id', label: 'Tawk.to / Crisp Widget ID (optional)', type: 'text', defaultValue: '' }
		]
	},
	currency: {
		group: 'currency',
		title: 'Currency, Country & VAT Settings',
		englishTitle: 'Currency, Country & VAT Settings',
		description: 'Set the default currency, timezone, symbol placement and VAT / service fee percentage.',
		testLabel: 'Verify currency & VAT',
		fields: [
			{ key: 'country', label: 'Default country', type: 'select', defaultValue: 'BD', options: [
				{ value: 'BD', label: 'Bangladesh' },
				{ value: 'US', label: 'United States' },
				{ value: 'AE', label: 'United Arab Emirates' }
			]},
			{ key: 'timezone', label: 'System timezone', type: 'select', defaultValue: 'Asia/Dhaka', options: [
				{ value: 'Asia/Dhaka', label: 'Asia/Dhaka (GMT+6)' },
				{ value: 'UTC', label: 'UTC (GMT+0)' }
			]},
			{ key: 'currency_code', label: 'Default currency', type: 'select', defaultValue: 'BDT', options: [
				{ value: 'BDT', label: 'BDT' },
				{ value: 'USD', label: 'USD ($)' }
			]},
			{ key: 'symbol_position', label: 'Symbol position', type: 'select', defaultValue: 'left', options: [
				{ value: 'left', label: 'Before amount (e.g. $500)' },
				{ value: 'right', label: 'After amount (e.g. 500 Tk)' }
			]},
			{ key: 'usd_exchange_rate', label: '1 USD equals how many BDT', type: 'number', defaultValue: 120 },
			{ key: 'vat_percent', label: 'Default VAT (%)', type: 'number', defaultValue: 5 },
			{ key: 'service_fee_bdt', label: 'Platform service fee', type: 'number', defaultValue: 5 },
			{ key: 'tax_inclusive_prices', label: 'Menu prices are VAT-inclusive', type: 'boolean', defaultValue: true }
		]
	},
	domains: {
		group: 'domains',
		title: 'Domain & White-label SSL',
		englishTitle: 'Custom Domains & Edge SSL',
		description: 'Configure the primary web domain, API sub-domain, custom CNAME and Cloudflare Edge SSL.',
		testLabel: 'Verify domain & SSL status',
		snippets: [
			{ label: 'Custom domain CNAME record', value: 'CNAME @ -> proxy.kazi.com.bd (Cloudflare Proxied)', hint: 'Add this CNAME in your domain DNS panel' }
		],
		fields: [
			{ key: 'primary_domain', label: 'Primary web domain', type: 'text', defaultValue: 'kazi.com.bd' },
			{ key: 'api_domain', label: 'API sub-domain', type: 'text', defaultValue: 'api.kazi.com.bd' },
			{ key: 'merchant_domain', label: 'Merchant portal domain', type: 'text', defaultValue: 'partner.kazi.com.bd' },
			{ key: 'force_https', label: 'Force HTTPS redirect', type: 'boolean', defaultValue: true },
			{ key: 'cloudflare_edge_ssl', label: 'Enable Cloudflare Edge SSL (Full Strict)', type: 'boolean', defaultValue: true }
		]
	},
	'order-settings': {
		group: 'order-settings',
		title: 'Order Policy & Rider Capacity',
		englishTitle: 'Order Policy & Rider Capacity',
		description: 'Configure rider concurrent-delivery capacity, auto order confirmation and cancellation policy.',
		testLabel: 'Verify order policy',
		fields: [
			{
				key: 'checkout_flow_mode',
				label: 'চেকআউট ফ্লো স্টাইল / Checkout Flow Mode',
				type: 'select',
				defaultValue: 'multi_step',
				hint: 'মাল্টি-স্টেপ উইজার্ড (৩টি আলাদা পেজ) অথবা ১-পেজ এক্সপ্রেস চেকআউট (এক পেজে নাম, ঠিকানা ও পেমেন্ট সিলেক্ট করে এক ক্লিকে অর্ডার)',
				options: [
					{ value: 'multi_step', label: 'Multi-Step Wizard (কার্ট ➔ ডেলিভারি ➔ পেমেন্ট ৩টি পেজে — রিলোড প্রুফ)' },
					{ value: 'single_page', label: '1-Page Express Checkout (এক পেজে নাম, ঠিকানা ও পেমেন্ট সিলেক্ট করে এক ক্লিকে অর্ডার)' }
				]
			},
			{ key: 'max_capacity_bike', label: 'Max concurrent orders on motorbike (capacity)', type: 'number', defaultValue: 3 },
			{ key: 'max_capacity_bicycle', label: 'Max concurrent orders on bicycle (capacity)', type: 'number', defaultValue: 2 },
			{ key: 'max_capacity_parcel', label: 'Max concurrent parcels on parcel delivery (capacity)', type: 'number', defaultValue: 5 },
			{ key: 'max_capacity_ride', label: 'Max concurrent passengers on ride trip (capacity)', type: 'number', defaultValue: 1 },
			{ key: 'min_order_bdt', label: 'Minimum order value', type: 'number', defaultValue: 100 },
			{ key: 'max_cod_limit_bdt', label: 'Maximum COD order limit', type: 'number', defaultValue: 10000 },
			{ key: 'auto_confirm_orders', label: 'Enable auto order confirmation', type: 'boolean', defaultValue: false },
			{ key: 'auto_cancel_minutes', label: 'Auto-cancel when merchant does not respond (minutes)', type: 'number', defaultValue: 15 },
			{ key: 'customer_cancel_window_min', label: 'Customer free-cancel window (minutes)', type: 'number', defaultValue: 5 },
			{ key: 'scheduled_orders_enabled', label: 'Enable advance scheduled orders', type: 'boolean', defaultValue: true },
			{ key: 'require_delivery_otp', label: 'Require 4-digit OTP verification on delivery', type: 'boolean', defaultValue: true },
			{ key: 'require_dropoff_photo', label: 'Require drop-off proof photo', type: 'boolean', defaultValue: false }
		]
	},
	products: {
		group: 'products',
		title: 'Product & Catalog Policy',
		englishTitle: 'Product Catalog Rules',
		description: 'Configure stock tracking, low-stock alerts, variants and customer review policy.',
		testLabel: 'Verify product policy',
		relatedLink: { label: 'View all product catalogs →', href: '/admin/catalog/products' },
		fields: [
			{ key: 'auto_approve_menu', label: 'Auto-approve new merchant dishes', type: 'boolean', defaultValue: true },
			{ key: 'default_low_stock_alert', label: 'Default low-stock alert threshold', type: 'number', defaultValue: 5 },
			{ key: 'max_images_per_product', label: 'Maximum images per product', type: 'number', defaultValue: 5 },
			{ key: 'allow_variants_addons', label: 'Enable product variants & add-ons', type: 'boolean', defaultValue: true },
			{ key: 'show_out_of_stock', label: 'Grey out out-of-stock items', type: 'boolean', defaultValue: true },
			{ key: 'allow_customer_reviews', label: 'Enable customer reviews & ratings', type: 'boolean', defaultValue: true },
			{ key: 'verified_purchase_only', label: 'Only allow reviews from verified orders', type: 'boolean', defaultValue: true }
		]
	},
	blog: {
		group: 'blog',
		title: 'Blog & Content CMS',
		englishTitle: 'Blog & Content Settings',
		relatedLink: { label: 'Write & manage blog posts →', href: '/admin/blog-posts' },
		description: 'Food blog, recipe articles, SEO schema and user comment moderation settings.',
		testLabel: 'Verify blog config',
		fields: [
			{ key: 'blog_enabled', label: 'Enable blog section', type: 'boolean', defaultValue: true },
			{ key: 'posts_per_page', label: 'Articles per page', type: 'number', defaultValue: 12 },
			{ key: 'featured_posts_count', label: 'Featured article count', type: 'number', defaultValue: 3 },
			{ key: 'default_author_name', label: 'Default author name', type: 'text', defaultValue: 'KAZI Editorial Team' },
			{ key: 'moderate_comments', label: 'Require admin approval before publishing comments', type: 'boolean', defaultValue: true },
			{ key: 'seo_schema_markup', label: 'Enable Article JSON-LD SEO schema', type: 'boolean', defaultValue: true }
		]
	},
	invoices: {
		group: 'invoices',
		title: 'Invoice & Thermal Printer Settings',
		englishTitle: 'Invoice, VAT Challan & Thermal Receipt',
		description: '80mm thermal printer receipt and PDF invoice company name, BIN/VAT number, QR code and footer message.',
		testLabel: 'Verify invoice template',
		fields: [
			{ key: 'company_legal_name', label: 'Legal company name', type: 'text', defaultValue: 'KAZI Technologies Ltd.' },
			{ key: 'company_address', label: 'Office address', type: 'text', defaultValue: 'House 12, Road 27, Dhanmondi, Dhaka-1209' },
			{ key: 'support_phone', label: 'Helpline / invoice phone number', type: 'text', defaultValue: '+880 9612-16999' },
			{ key: 'bin_vat_number', label: 'BIN / VAT registration number (Mushak 6.3)', type: 'text', defaultValue: 'BIN-004928174-0102' },
			{ key: 'invoice_prefix', label: 'Invoice prefix', type: 'text', defaultValue: 'INV-KZ' },
			{ key: 'printer_width', label: 'Thermal printer paper size', type: 'select', defaultValue: '80mm', options: [
				{ value: '80mm', label: '80mm Thermal POS (standard)' },
				{ value: '58mm', label: '58mm Compact POS' },
				{ value: 'a4', label: 'A4 PDF invoice' }
			]},
			{ key: 'show_qr_code', label: 'Show order tracking QR code on the receipt', type: 'boolean', defaultValue: true },
			{ key: 'show_vat_breakdown', label: 'Show VAT breakdown separately', type: 'boolean', defaultValue: true },
			{ key: 'auto_email_invoice', label: 'Email auto PDF invoice after delivery', type: 'boolean', defaultValue: true },
			{ key: 'footer_note', label: 'Invoice footer message', type: 'textarea', defaultValue: 'Thank you for choosing KAZI SuperApp!' }
		]
	},
	'reward-points': {
		group: 'reward-points',
		title: 'Reward Points & Loyalty Rules',
		englishTitle: 'Loyalty & Reward Points Rules',
		description: 'Configure points earned per order, redemption value, sign-up bonus and points expiry.',
		testLabel: 'Verify loyalty rules',
		fields: [
			{ key: 'enabled', label: 'Enable loyalty points programme', type: 'boolean', defaultValue: true },
			{ key: 'points_per_100_bdt', label: 'Points earned per 100 BDT equivalent', type: 'number', defaultValue: 10 },
			{ key: 'bdt_per_100_points', label: 'Value of 100 points', type: 'number', defaultValue: 25 },
			{ key: 'min_redeem_points', label: 'Minimum points for redemption', type: 'number', defaultValue: 100 },
			{ key: 'max_order_redeem_pct', label: 'Maximum % of an order payable with points', type: 'number', defaultValue: 30 },
			{ key: 'signup_bonus_points', label: 'New account sign-up bonus points', type: 'number', defaultValue: 50 },
			{ key: 'expiry_days', label: 'Points lifetime (days)', type: 'number', defaultValue: 180 }
		]
	},
	epbx: {
		group: 'epbx',
		title: 'ePBX Auto-Call & Cloud Call Center',
		englishTitle: 'Cloud ePBX, Auto-IVR & Call Masking',
		description: 'Automatic IVR order confirmation calls, number masking, dropped-call alerts and SIP VoIP configuration.',
		testLabel: 'Verify ePBX connection',
		fields: [
			{ key: 'enabled', label: 'Enable ePBX & call masking', type: 'boolean', defaultValue: false },
			{ key: 'provider', label: 'VoIP / ePBX provider', type: 'select', defaultValue: 'brilliant', options: [
				{ value: 'brilliant', label: 'Brilliant Cloud PBX (BD)' },
				{ value: 'amberit', label: 'AmberIT IP Telephony' },
				{ value: 'twilio', label: 'Twilio Voice' },
				{ value: 'custom', label: 'Custom Asterisk / FreePBX' }
			]},
			{ key: 'sip_endpoint', label: 'SIP / Webhook URL', type: 'text', defaultValue: '', placeholder: 'https://pbx.example.com/api/call' },
			{ key: 'api_secret', label: 'ePBX API Secret / Token', type: 'password', defaultValue: '' },
			{ key: 'hotline_number', label: 'Customer hotline number', type: 'text', defaultValue: '16999' },
			{ key: 'auto_ivr_confirm', label: 'Auto IVR confirmation call on high-value COD orders', type: 'boolean', defaultValue: false },
			{ key: 'drop_call_alert', label: 'Missed / dropped call alert notification', type: 'boolean', defaultValue: true }
		]
	},
	bizmation: {
		group: 'bizmation',
		title: 'Bizmation ERP & POS Sync',
		englishTitle: 'ERP, Accounting & POS Sync',
		description: 'Configure real-time sync for external POS, cloud accounting ERP and inventory webhooks.',
		testLabel: 'Verify ERP webhook',
		fields: [
			{ key: 'enabled', label: 'Enable ERP auto-sync', type: 'boolean', defaultValue: false },
			{ key: 'webhook_url', label: 'ERP Webhook Endpoint', type: 'text', defaultValue: '', placeholder: 'https://erp.example.com/webhooks/kazi' },
			{ key: 'api_secret', label: 'Webhook Signing Secret (HMAC)', type: 'password', defaultValue: '' },
			{ key: 'sync_orders', label: 'Enable order & settlement sync', type: 'boolean', defaultValue: true },
			{ key: 'sync_inventory', label: 'Enable real-time inventory sync', type: 'boolean', defaultValue: true },
			{ key: 'sync_accounting', label: 'Enable invoice & VAT ledger sync', type: 'boolean', defaultValue: false },
			{ key: 'sync_interval_min', label: 'Background sync interval (minutes)', type: 'number', defaultValue: 15 }
		]
	}
};
