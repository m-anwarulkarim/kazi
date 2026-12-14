/**
 * Single source of truth for Merchant Portal vertical adaptation.
 * Covers: food | grocery_mart | pharmacy | retail
 *
 * Unknown non-food slugs ALWAYS default to 'retail' (never 'food'), so new verticals
 * never accidentally leak restaurant terminology (KDS, Kitchen, Cooking, Dish, Allergens, KOT).
 */

export type MerchantVerticalKey = 'food' | 'grocery_mart' | 'pharmacy' | 'retail';

export type VerticalActionIconKey = 'cooking-pot' | 'package' | 'pill' | 'store';

export interface LocalizedText {
	en: string;
	bn: string;
}

export interface VerticalNavOverride {
	title: LocalizedText;
	badge?: string;
	badgeType?: 'live' | 'bonus' | 'risk' | 'ai' | 'default' | 'count';
}

export interface MerchantVerticalOrderLabels {
	/** Tab / column header for active in-progress orders */
	inProgressTab: LocalizedText;
	/** Dashboard KPI card title (uppercase) */
	inProgressCardTitle: LocalizedText;
	/** Dashboard KPI card subtitle */
	inProgressSubtitle: LocalizedText;
	/** Primary button label to transition ACCEPTED -> PREPARING */
	startAction: LocalizedText;
	/** Checkbox inside Accept Order dialog */
	startActionImmediate: LocalizedText;
	/** Toast when accepted + started immediately */
	acceptedAndStartedToast: (orderNumber: string) => string;
	/** Toast when transitioned to in-progress */
	startedToast: (orderNumber: string) => string;
	/** In-progress status pill label */
	preparingStatusLabel: LocalizedText;
	/** Accessible / tooltip label for ticket print button */
	printTicketLabel: LocalizedText;
	/** Short prefix used in print document title (e.g. KOT / Slip / Rx) */
	printTicketPrefix: string;
	/** Aria label prefix for ticket card */
	ticketCardAriaPrefix: string;
	/** Board page heading (/merchant/kds) */
	boardTitle: LocalizedText;
	/** Board page subtitle */
	boardSubtitle: LocalizedText;
	/** Analytics average fulfillment time label */
	prepTimeMetric: LocalizedText;
	/** Semantic icon key for accept/start buttons and KPI cards */
	actionIconKey: VerticalActionIconKey;
	/** Bottom nav label for /merchant */
	mobileLiveNavLabel: LocalizedText;
	/** Dashboard "on the way" rider description (e.g. "Rider has the food" / "Rider has the products") */
	riderHasItemsLabel: LocalizedText;
	/** Dashboard live section heading (e.g. "Kitchen Display" / "Order Queue") */
	dashboardLiveHeading: LocalizedText;
	/** Dashboard stock toggle heading (e.g. "Menu Item Availability" / "Product Stock & Availability") */
	stockToggleHeading: LocalizedText;
	/** Dashboard stock toggle subtitle pattern */
	stockToggleSubtitle: LocalizedText;
	/** Dashboard empty stock placeholder (e.g. "No menu items added yet") */
	emptyStockPlaceholder: LocalizedText;
	/** Short print format name for settings radio (e.g. "KOT" / "Packing Slip") */
	printTicketShort: LocalizedText;
	/** Short description of print format (e.g. "Kitchen ticket" / "Order pick list") */
	printTicketShortDesc: LocalizedText;
	/** Menu table column label for prep/packaging time */
	prepTimeColumnLabel: LocalizedText;
	/** Analytics dispatch speed label */
	dispatchSpeedLabel: LocalizedText;
	/** Fallback icon key for menu items ('utensils' | 'package' | 'pill') */
	fallbackItemIcon: string;
	/** KDS empty state heading (e.g. "No kitchen tickets here" / "No dispatch tickets here") */
	emptyStateTitle: LocalizedText;
	/** KDS syncing label (e.g. "Syncing kitchen tickets…" / "Syncing order tickets…") */
	syncingLabel: LocalizedText;
}

export interface MerchantVerticalCatalogLabels {
	catalogTitle: LocalizedText;
	catalogNoun: LocalizedText;
	itemSingular: LocalizedText;
	itemPlural: LocalizedText;
	viewCatalogCta: LocalizedText;
	emptyCategoryHint: LocalizedText;
	substitutePromptTitle: LocalizedText;
	sponsoredSearchDesc: LocalizedText;
	aiGeneratorTitle: LocalizedText;
	aiItemNameLabel: LocalizedText;
	aiPrepTipPrompt: string;
	aiPopularItemsPrompt: string;
	aiOptimizePrompt: string;
	aiWelcomeMessage: string;
	aiInputPlaceholder: string;
}

export interface MerchantVerticalConfig {
	key: MerchantVerticalKey;
	label: LocalizedText;
	/** Nav overrides keyed by route path (e.g. '/merchant', '/merchant/kds', '/merchant/menu') */
	navOverrides: Record<string, VerticalNavOverride>;
	/** Paths hidden by default for this vertical (unless multi-service or admin-enabled) */
	hiddenPaths: string[];
	/** Extra feature paths surfaced for this vertical */
	extraPaths: string[];
	orderLabels: MerchantVerticalOrderLabels;
	catalogLabels: MerchantVerticalCatalogLabels;
}

const FOOD_ALIASES = new Set([
	'food',
	'food_delivery',
	'restaurant',
	'restaurants',
	'cloud_kitchen',
	'bakery',
	'cafe',
	'fast_food',
	'sweet_shop',
	'sweets',
	'catering',
	'dine_in'
]);

const PHARMACY_ALIASES = new Set([
	'pharmacy',
	'pharmacy_health',
	'medicine',
	'medicines',
	'medical',
	'health',
	'healthcare',
	'chemist',
	'drugstore'
]);

const GROCERY_ALIASES = new Set([
	'grocery',
	'grocery_mart',
	'grocery_convenience',
	'supermarket',
	'mart',
	'mini_mart',
	'superstore',
	'fresh_produce',
	'dark_store',
	'turbo_mart',
	'fmcg'
]);

const RETAIL_ALIASES = new Set([
	'retail',
	'retail_shopping',
	'convenience',
	'convenience_store',
	'pound_store',
	'fashion',
	'electronics',
	'home_living',
	'beauty',
	'books',
	'sports',
	'pet_store',
	'gifts',
	'hardware',
	'apparel',
	'general_store'
]);

function normalizeSlug(raw?: string | null): string {
	return String(raw ?? '')
		.trim()
		.toLowerCase()
		.replace(/[\s-]+/g, '_');
}

/**
 * Resolve a single slug to its canonical MerchantVerticalKey.
 * Unknown non-empty slugs default to 'retail' (never 'food').
 */
export function resolveSlugToVertical(rawSlug?: string | null): MerchantVerticalKey {
	const slug = normalizeSlug(rawSlug);
	if (!slug) return 'retail';
	if (FOOD_ALIASES.has(slug)) return 'food';
	if (PHARMACY_ALIASES.has(slug)) return 'pharmacy';
	if (GROCERY_ALIASES.has(slug)) return 'grocery_mart';
	if (RETAIL_ALIASES.has(slug)) return 'retail';
	// Safe default for any future/custom non-food business type
	return 'retail';
}

/**
 * Resolve the primary MerchantVerticalKey for a store from its `business_type` and `serviceSlugs`.
 * - Checks `businessType` first if provided.
 * - Falls back to `serviceSlugs` if `businessType` is missing/empty.
 * - Unknown non-food slugs safely resolve to `'retail'` (NEVER `'food'`).
 */
export function resolveMerchantVertical(
	businessType?: string | null,
	serviceSlugs?: string[] | null
): MerchantVerticalKey {
	const bt = normalizeSlug(businessType);
	if (bt) {
		return resolveSlugToVertical(bt);
	}
	const slugs = (serviceSlugs ?? []).map(normalizeSlug).filter(Boolean);
	if (slugs.length === 0) return 'retail';
	// If any explicit primary slug matches, prefer first slug's vertical
	return resolveSlugToVertical(slugs[0]);
}

/** True when the given slug represents a food/restaurant vertical. */
export function isFoodVerticalSlug(rawSlug?: string | null): boolean {
	return FOOD_ALIASES.has(normalizeSlug(rawSlug));
}

/** True when the given slug represents a pharmacy vertical. */
export function isPharmacyVerticalSlug(rawSlug?: string | null): boolean {
	return PHARMACY_ALIASES.has(normalizeSlug(rawSlug));
}

/** Pick localized string from a LocalizedText entry. */
export function pickVerticalText(text: LocalizedText, isBn: boolean): string {
	return isBn ? (text.bn || text.en) : text.en;
}

export const MERCHANT_VERTICAL_CONFIG: Record<MerchantVerticalKey, MerchantVerticalConfig> = {
	food: {
		key: 'food',
		label: { en: 'Restaurant & Food', bn: 'রেস্টুরেন্ট ও ফুড' },
		navOverrides: {
			'/merchant': { title: { en: 'Live KDS', bn: 'লাইভ কেডিএস' } },
			'/merchant/kds': { title: { en: 'Kanban KDS', bn: 'কানবান কেডিএস' }, badge: 'KDS' },
			'/merchant/menu': { title: { en: 'Menu & Stock', bn: 'মেনু ও স্টক' } },
			'/merchant/subscriptions': { title: { en: 'Boxes & Allergens', bn: 'বক্স ও অ্যালার্জেন' } }
		},
		hiddenPaths: ['/merchant/prescription-vault'],
		extraPaths: [],
		orderLabels: {
			inProgressTab: { en: 'Cooking', bn: 'রান্না হচ্ছে' },
			inProgressCardTitle: { en: 'IN THE KITCHEN', bn: 'রান্নাঘরে আছে' },
			inProgressSubtitle: { en: 'Accepted & cooking', bn: 'গৃহীত ও রান্না চলছে' },
			startAction: { en: 'Start Cooking', bn: 'রান্না শুরু করুন' },
			startActionImmediate: { en: 'Start cooking right away', bn: 'এখনই রান্না শুরু করুন' },
			acceptedAndStartedToast: (n) => `Order #${n} accepted — cooking started`,
			startedToast: (n) => `Cooking started for #${n}`,
			preparingStatusLabel: { en: 'Cooking', bn: 'রান্না হচ্ছে' },
			printTicketLabel: { en: 'Print Kitchen Ticket (KOT)', bn: 'কিচেন টিকেট (KOT) প্রিন্ট' },
			printTicketPrefix: 'KOT',
			ticketCardAriaPrefix: 'Kitchen ticket',
			boardTitle: { en: 'Kitchen Display (KDS)', bn: 'কিচেন ডিসপ্লে (KDS)' },
			boardSubtitle: { en: 'Live tickets, prep timers & rider handover', bn: 'লাইভ টিকেট, প্রস্তুতি সময় ও রাইডার হস্তান্তর' },
			prepTimeMetric: { en: 'Avg Prep Time (min)', bn: 'গড় প্রস্তুতি সময় (মিনিট)' },
			actionIconKey: 'cooking-pot',
			mobileLiveNavLabel: { en: 'Live KDS', bn: 'লাইভ কেডিএস' },
			riderHasItemsLabel: { en: 'Rider has the food', bn: 'রাইডার খাবার নিয়ে গেছে' },
			dashboardLiveHeading: { en: 'Kitchen Display', bn: 'কিচেন ডিসপ্লে' },
			stockToggleHeading: { en: 'Menu Item Availability', bn: 'মেনু আইটেম প্রাপ্যতা' },
			stockToggleSubtitle: { en: 'Switch items on/off quickly', bn: 'আইটেম দ্রুত চালু/বন্ধ করুন' },
			emptyStockPlaceholder: { en: 'No menu items added yet', bn: 'এখনো কোনো মেনু আইটেম যোগ হয়নি' },
			printTicketShort: { en: 'KOT', bn: 'KOT' },
			printTicketShortDesc: { en: 'Kitchen ticket', bn: 'কিচেন টিকেট' },
			prepTimeColumnLabel: { en: 'Prep Time', bn: 'প্রস্তুতির সময়' },
			dispatchSpeedLabel: { en: 'Kitchen Dispatch Speed', bn: 'কিচেন ডিসপ্যাচ স্পিড' },
			fallbackItemIcon: 'utensils',
			emptyStateTitle: { en: 'No kitchen tickets here', bn: 'এখানে কোনো কিচেন টিকেট নেই' },
			syncingLabel: { en: 'Syncing kitchen tickets…', bn: 'কিচেন টিকেট সিঙ্ক হচ্ছে…' }
		},
		catalogLabels: {
			catalogTitle: { en: 'Menu & Stock', bn: 'মেনু ও স্টক' },
			catalogNoun: { en: 'menu', bn: 'মেনু' },
			itemSingular: { en: 'Dish', bn: 'ডিশ' },
			itemPlural: { en: 'Dishes', bn: 'ডিশসমূহ' },
			viewCatalogCta: { en: 'View Menu', bn: 'মেনু দেখুন' },
			emptyCategoryHint: {
				en: 'Create your first root category to start organizing your menu. You can then add subcategories under any root category.',
				bn: 'আপনার মেনু সাজাতে প্রথম মূল ক্যাটাগরি তৈরি করুন। এরপর যেকোনো ক্যাটাগরির অধীনে সাব-ক্যাটাগরি যোগ করতে পারবেন।'
			},
			substitutePromptTitle: { en: 'Select Replacement Dish from Menu', bn: 'মেনু থেকে বিকল্প ডিশ নির্বাচন করুন' },
			sponsoredSearchDesc: {
				en: 'Shows your dishes at the very top when customers search in the app.',
				bn: 'কাস্টমার অ্যাপে সার্চ করলে আপনার ডিশ সবার উপরে দেখাবে।'
			},
			aiGeneratorTitle: { en: 'AI Menu Description Generator', bn: 'AI মেনু ডেসক্রিপশন জেনারেটর' },
			aiItemNameLabel: { en: 'Dish Name', bn: 'ডিশের নাম' },
			aiPrepTipPrompt: 'Give kitchen prep tips to reduce rider waiting time during peak hours',
			aiPopularItemsPrompt: 'Which menu items are the most popular?',
			aiOptimizePrompt: 'Give me menu optimization recommendations',
			aiWelcomeMessage:
				"Welcome! I am **KAZI Merchant AI Copilot**. Ask me anything about your restaurant's live orders, sales, popular menu items, or promotion strategy.",
			aiInputPlaceholder: 'Ask a question about your restaurant, sales, or menu...'
		}
	},

	grocery_mart: {
		key: 'grocery_mart',
		label: { en: 'Grocery & Mart', bn: 'গ্রোসারি ও মার্ট' },
		navOverrides: {
			'/merchant': { title: { en: 'Live Orders', bn: 'লাইভ অর্ডার' } },
			'/merchant/kds': { title: { en: 'Order Packing Board', bn: 'অর্ডার প্যাকিং বোর্ড' }, badge: 'PACK' },
			'/merchant/menu': { title: { en: 'Products & Stock', bn: 'পণ্য ও স্টক' } },
			'/merchant/subscriptions': { title: { en: 'Subscription Boxes', bn: 'সাবস্ক্রিপশন বক্স' } }
		},
		hiddenPaths: [
			'/merchant/reservations',
			'/merchant/floor-live',
			'/merchant/floor-plan',
			'/merchant/subscriptions',
			'/merchant/prescription-vault'
		],
		extraPaths: [],
		orderLabels: {
			inProgressTab: { en: 'Packing', bn: 'প্যাকিং চলছে' },
			inProgressCardTitle: { en: 'PACKING & PREPARING', bn: 'প্যাকিং চলছে' },
			inProgressSubtitle: { en: 'Accepted & packing items', bn: 'গৃহীত ও পণ্য প্যাক করা হচ্ছে' },
			startAction: { en: 'Start Packing', bn: 'প্যাকিং শুরু করুন' },
			startActionImmediate: { en: 'Start packing right away', bn: 'এখনই প্যাকিং শুরু করুন' },
			acceptedAndStartedToast: (n) => `Order #${n} accepted — packing started`,
			startedToast: (n) => `Packing started for #${n}`,
			preparingStatusLabel: { en: 'Packing', bn: 'প্যাকিং হচ্ছে' },
			printTicketLabel: { en: 'Print Packing Slip', bn: 'প্যাকিং স্লিপ প্রিন্ট' },
			printTicketPrefix: 'PACK',
			ticketCardAriaPrefix: 'Packing slip',
			boardTitle: { en: 'Order Packing Board', bn: 'অর্ডার প্যাকিং বোর্ড' },
			boardSubtitle: { en: 'Live grocery orders, packing timers & rider handover', bn: 'লাইভ গ্রোসারি অর্ডার, প্যাকিং সময় ও রাইডার হস্তান্তর' },
			prepTimeMetric: { en: 'Avg Packing Time (min)', bn: 'গড় প্যাকিং সময় (মিনিট)' },
			actionIconKey: 'package',
			mobileLiveNavLabel: { en: 'Live Orders', bn: 'লাইভ অর্ডার' },
			riderHasItemsLabel: { en: 'Rider has the products', bn: 'রাইডার পণ্য নিয়ে গেছে' },
			dashboardLiveHeading: { en: 'Order Queue', bn: 'অর্ডার কিউ' },
			stockToggleHeading: { en: 'Product Stock & Availability', bn: 'পণ্য স্টক ও প্রাপ্যতা' },
			stockToggleSubtitle: { en: 'Switch products on/off quickly', bn: 'পণ্য দ্রুত চালু/বন্ধ করুন' },
			emptyStockPlaceholder: { en: 'No products added yet', bn: 'এখনো কোনো পণ্য যোগ হয়নি' },
			printTicketShort: { en: 'Packing Slip', bn: 'প্যাকিং স্লিপ' },
			printTicketShortDesc: { en: 'Order pick list', bn: 'অর্ডার পিক লিস্ট' },
			prepTimeColumnLabel: { en: 'Packaging Time', bn: 'প্যাকেজিং সময়' },
			dispatchSpeedLabel: { en: 'Order Packing Speed', bn: 'অর্ডার প্যাকিং স্পিড' },
			fallbackItemIcon: 'package',
			emptyStateTitle: { en: 'No packing tickets here', bn: 'এখানে কোনো প্যাকিং টিকেট নেই' },
			syncingLabel: { en: 'Syncing order tickets…', bn: 'অর্ডার টিকেট সিঙ্ক হচ্ছে…' }
		},
		catalogLabels: {
			catalogTitle: { en: 'Products & Stock', bn: 'পণ্য ও স্টক' },
			catalogNoun: { en: 'catalog', bn: 'ক্যাটালগ' },
			itemSingular: { en: 'Product', bn: 'পণ্য' },
			itemPlural: { en: 'Products', bn: 'পণ্যসমূহ' },
			viewCatalogCta: { en: 'View Store', bn: 'স্টোর দেখুন' },
			emptyCategoryHint: {
				en: 'Create your first root category to start organizing your store catalog. You can then add subcategories under any root category.',
				bn: 'আপনার স্টোরের ক্যাটালগ সাজাতে প্রথম মূল ক্যাটাগরি তৈরি করুন। এরপর সাব-ক্যাটাগরি যোগ করতে পারবেন।'
			},
			substitutePromptTitle: { en: 'Select Replacement Product from Catalog', bn: 'ক্যাটালগ থেকে বিকল্প পণ্য নির্বাচন করুন' },
			sponsoredSearchDesc: {
				en: 'Shows your products at the very top when customers search in the app.',
				bn: 'কাস্টমার অ্যাপে সার্চ করলে আপনার পণ্য সবার উপরে দেখাবে।'
			},
			aiGeneratorTitle: { en: 'AI Product Description Generator', bn: 'AI পণ্য ডেসক্রিপশন জেনারেটর' },
			aiItemNameLabel: { en: 'Product Name', bn: 'পণ্যের নাম' },
			aiPrepTipPrompt: 'Give order packing workflow tips to reduce courier waiting time during peak hours',
			aiPopularItemsPrompt: 'Which grocery products are the best sellers?',
			aiOptimizePrompt: 'Give me catalog and stock optimization recommendations',
			aiWelcomeMessage:
				"Welcome! I am **KAZI Merchant AI Copilot**. Ask me anything about your store's live orders, sales, top-selling products, or promotion strategy.",
			aiInputPlaceholder: 'Ask a question about your store, sales, or products...'
		}
	},

	pharmacy: {
		key: 'pharmacy',
		label: { en: 'Pharmacy & Health', bn: 'ফার্মেসি ও স্বাস্থ্য' },
		navOverrides: {
			'/merchant': { title: { en: 'Dispense Counter', bn: 'ডিসপেন্স কাউন্টার' } },
			'/merchant/kds': { title: { en: 'Rx & Dispatch Queue', bn: 'প্রেসক্রিপশন ও ডিসপ্যাচ' }, badge: 'QUEUE' },
			'/merchant/menu': { title: { en: 'Medicines & Stock', bn: 'ওষুধ ও স্টক' } }
		},
		hiddenPaths: [
			'/merchant/reservations',
			'/merchant/floor-live',
			'/merchant/floor-plan',
			'/merchant/subscriptions'
		],
		extraPaths: ['/merchant/prescription-vault'],
		orderLabels: {
			inProgressTab: { en: 'Dispensing', bn: 'ডিসপেন্স হচ্ছে' },
			inProgressCardTitle: { en: 'VERIFYING & PACKING', bn: 'যাচাই ও প্যাকিং' },
			inProgressSubtitle: { en: 'Accepted & packing medicines', bn: 'গৃহীত ও ওষুধ প্যাকিং চলছে' },
			startAction: { en: 'Verify & Dispense', bn: 'যাচাই ও ডিসপেন্স করুন' },
			startActionImmediate: { en: 'Start dispensing right away', bn: 'এখনই ডিসপেন্স শুরু করুন' },
			acceptedAndStartedToast: (n) => `Order #${n} accepted — dispensing started`,
			startedToast: (n) => `Dispensing started for #${n}`,
			preparingStatusLabel: { en: 'Dispensing', bn: 'ডিসপেন্স হচ্ছে' },
			printTicketLabel: { en: 'Print Dispense Slip', bn: 'ডিসপেন্স স্লিপ প্রিন্ট' },
			printTicketPrefix: 'RX',
			ticketCardAriaPrefix: 'Dispense slip',
			boardTitle: { en: 'Pharmacy Order & Rx Board', bn: 'ফার্মেসি অর্ডার ও প্রেসক্রিপশন বোর্ড' },
			boardSubtitle: {
				en: 'Live prescription & medicine queue, packing & courier handover',
				bn: 'লাইভ প্রেসক্রিপশন ও ওষুধ কিউ, প্যাকিং ও কুরিয়ার হস্তান্তর'
			},
			prepTimeMetric: { en: 'Avg Dispense Time (min)', bn: 'গড় ডিসপেন্স সময় (মিনিট)' },
			actionIconKey: 'pill',
			mobileLiveNavLabel: { en: 'Counter', bn: 'কাউন্টার' },
			riderHasItemsLabel: { en: 'Rider has the medicines', bn: 'রাইডার ওষুধ নিয়ে গেছে' },
			dashboardLiveHeading: { en: 'Pharmacy Order Queue', bn: 'ফার্মেসি অর্ডার কিউ' },
			stockToggleHeading: { en: 'Medicine Stock & Availability', bn: 'ওষুধ স্টক ও প্রাপ্যতা' },
			stockToggleSubtitle: { en: 'Switch medicines on/off quickly', bn: 'ওষুধ দ্রুত চালু/বন্ধ করুন' },
			emptyStockPlaceholder: { en: 'No medicines added yet', bn: 'এখনো কোনো ওষুধ যোগ হয়নি' },
			printTicketShort: { en: 'Rx Slip', bn: 'আরএক্স স্লিপ' },
			printTicketShortDesc: { en: 'Pharmacy dispense slip', bn: 'ফার্মেসি ডিসপেন্স স্লিপ' },
			prepTimeColumnLabel: { en: 'Dispense Time', bn: 'ডিসপেন্স সময়' },
			dispatchSpeedLabel: { en: 'Dispense Speed', bn: 'ডিসপেন্স স্পিড' },
			fallbackItemIcon: 'pill',
			emptyStateTitle: { en: 'No prescription tickets here', bn: 'এখানে কোনো প্রেসক্রিপশন টিকেট নেই' },
			syncingLabel: { en: 'Syncing Rx tickets…', bn: 'Rx টিকেট সিঙ্ক হচ্ছে…' }
		},
		catalogLabels: {
			catalogTitle: { en: 'Medicines & Stock', bn: 'ওষুধ ও স্টক' },
			catalogNoun: { en: 'medicine catalog', bn: 'ওষুধের তালিকা' },
			itemSingular: { en: 'Medicine', bn: 'ওষুধ' },
			itemPlural: { en: 'Medicines', bn: 'ওষুধসমূহ' },
			viewCatalogCta: { en: 'View Pharmacy', bn: 'ফার্মেসি দেখুন' },
			emptyCategoryHint: {
				en: 'Create your first root category to start organizing your medicines & healthcare products.',
				bn: 'আপনার ওষুধ ও স্বাস্থ্যপণ্য সাজাতে প্রথম মূল ক্যাটাগরি তৈরি করুন।'
			},
			substitutePromptTitle: { en: 'Select Replacement Medicine from Stock', bn: 'স্টক থেকে বিকল্প ওষুধ নির্বাচন করুন' },
			sponsoredSearchDesc: {
				en: 'Shows your healthcare products at the very top when customers search in the app.',
				bn: 'কাস্টমার অ্যাপে সার্চ করলে আপনার স্বাস্থ্যপণ্য সবার উপরে দেখাবে।'
			},
			aiGeneratorTitle: { en: 'AI Medicine & Product Description Generator', bn: 'AI ওষুধ ও পণ্য ডেসক্রিপশন জেনারেটর' },
			aiItemNameLabel: { en: 'Medicine / Product Name', bn: 'ওষুধ / পণ্যের নাম' },
			aiPrepTipPrompt: 'Give prescription verification and medicine packing tips to reduce dispatch delays',
			aiPopularItemsPrompt: 'Which medicines and health items are the most ordered?',
			aiOptimizePrompt: 'Give me pharmacy inventory and expiry management recommendations',
			aiWelcomeMessage:
				"Welcome! I am **KAZI Pharmacy AI Copilot**. Ask me anything about live orders, prescription queue, medicine inventory, or sales insights.",
			aiInputPlaceholder: 'Ask a question about your pharmacy, sales, or medicines...'
		}
	},

	retail: {
		key: 'retail',
		label: { en: 'Retail & Convenience', bn: 'রিটেইল ও স্টোর' },
		navOverrides: {
			'/merchant': { title: { en: 'Live Orders', bn: 'লাইভ অর্ডার' } },
			'/merchant/kds': { title: { en: 'Dispatch Queue', bn: 'ডিসপ্যাচ কিউ' }, badge: 'PACK' },
			'/merchant/menu': { title: { en: 'Products & Stock', bn: 'পণ্য ও স্টক' } }
		},
		hiddenPaths: [
			'/merchant/reservations',
			'/merchant/floor-live',
			'/merchant/floor-plan',
			'/merchant/subscriptions',
			'/merchant/prescription-vault'
		],
		extraPaths: [],
		orderLabels: {
			inProgressTab: { en: 'Packing', bn: 'প্যাকিং চলছে' },
			inProgressCardTitle: { en: 'PACKING & DISPATCH', bn: 'প্যাকিং ও ডিসপ্যাচ' },
			inProgressSubtitle: { en: 'Accepted & packing items', bn: 'গৃহীত ও পণ্য প্যাক করা হচ্ছে' },
			startAction: { en: 'Start Packing', bn: 'প্যাকিং শুরু করুন' },
			startActionImmediate: { en: 'Start packing right away', bn: 'এখনই প্যাকিং শুরু করুন' },
			acceptedAndStartedToast: (n) => `Order #${n} accepted — packing started`,
			startedToast: (n) => `Packing started for #${n}`,
			preparingStatusLabel: { en: 'Packing', bn: 'প্যাকিং হচ্ছে' },
			printTicketLabel: { en: 'Print Packing Slip', bn: 'প্যাকিং স্লিপ প্রিন্ট' },
			printTicketPrefix: 'PACK',
			ticketCardAriaPrefix: 'Packing slip',
			boardTitle: { en: 'Order Dispatch Queue', bn: 'অর্ডার ডিসপ্যাচ কিউ' },
			boardSubtitle: { en: 'Live store orders, packing timers & courier handover', bn: 'লাইভ স্টোর অর্ডার, প্যাকিং সময় ও কুরিয়ার হস্তান্তর' },
			prepTimeMetric: { en: 'Avg Packing Time (min)', bn: 'গড় প্যাকিং সময় (মিনিট)' },
			actionIconKey: 'store',
			mobileLiveNavLabel: { en: 'Live Orders', bn: 'লাইভ অর্ডার' },
			riderHasItemsLabel: { en: 'Rider has the products', bn: 'রাইডার পণ্য নিয়ে গেছে' },
			dashboardLiveHeading: { en: 'Order Dispatch Queue', bn: 'অর্ডার ডিসপ্যাচ কিউ' },
			stockToggleHeading: { en: 'Product Stock & Availability', bn: 'পণ্য স্টক ও প্রাপ্যতা' },
			stockToggleSubtitle: { en: 'Switch products on/off quickly', bn: 'পণ্য দ্রুত চালু/বন্ধ করুন' },
			emptyStockPlaceholder: { en: 'No products added yet', bn: 'এখনো কোনো পণ্য যোগ হয়নি' },
			printTicketShort: { en: 'Packing Slip', bn: 'প্যাকিং স্লিপ' },
			printTicketShortDesc: { en: 'Order pick list', bn: 'অর্ডার পিক লিস্ট' },
			prepTimeColumnLabel: { en: 'Packaging Time', bn: 'প্যাকেজিং সময়' },
			dispatchSpeedLabel: { en: 'Order Dispatch Speed', bn: 'অর্ডার ডিসপ্যাচ স্পিড' },
			fallbackItemIcon: 'package',
			emptyStateTitle: { en: 'No dispatch tickets here', bn: 'এখানে কোনো ডিসপ্যাচ টিকেট নেই' },
			syncingLabel: { en: 'Syncing order tickets…', bn: 'অর্ডার টিকেট সিঙ্ক হচ্ছে…' }
		},
		catalogLabels: {
			catalogTitle: { en: 'Products & Stock', bn: 'পণ্য ও স্টক' },
			catalogNoun: { en: 'catalog', bn: 'ক্যাটালগ' },
			itemSingular: { en: 'Product', bn: 'পণ্য' },
			itemPlural: { en: 'Products', bn: 'পণ্যসমূহ' },
			viewCatalogCta: { en: 'View Store', bn: 'স্টোর দেখুন' },
			emptyCategoryHint: {
				en: 'Create your first root category to start organizing your store products. You can then add subcategories under any root category.',
				bn: 'আপনার স্টোরের পণ্য সাজাতে প্রথম মূল ক্যাটাগরি তৈরি করুন। এরপর সাব-ক্যাটাগরি যোগ করতে পারবেন।'
			},
			substitutePromptTitle: { en: 'Select Replacement Product from Catalog', bn: 'ক্যাটালগ থেকে বিকল্প পণ্য নির্বাচন করুন' },
			sponsoredSearchDesc: {
				en: 'Shows your products at the very top when customers search in the app.',
				bn: 'কাস্টমার অ্যাপে সার্চ করলে আপনার পণ্য সবার উপরে দেখাবে।'
			},
			aiGeneratorTitle: { en: 'AI Product Description Generator', bn: 'AI পণ্য ডেসক্রিপশন জেনারেটর' },
			aiItemNameLabel: { en: 'Product Name', bn: 'পণ্যের নাম' },
			aiPrepTipPrompt: 'Give order packing and fulfillment tips to speed up courier handover during peak hours',
			aiPopularItemsPrompt: 'Which store products are the most popular?',
			aiOptimizePrompt: 'Give me product catalog and pricing optimization recommendations',
			aiWelcomeMessage:
				"Welcome! I am **KAZI Merchant AI Copilot**. Ask me anything about your store's live orders, sales, popular products, or promotion strategy.",
			aiInputPlaceholder: 'Ask a question about your store, sales, or products...'
		}
	}
};

export function getMerchantVerticalConfig(
	businessType?: string | null,
	serviceSlugs?: string[] | null
): MerchantVerticalConfig {
	const key = resolveMerchantVertical(businessType, serviceSlugs);
	return MERCHANT_VERTICAL_CONFIG[key];
}

/**
 * Pure helper for sidebar/route-guard checks across single- and multi-service stores.
 * Computes the union of extraPaths and intersection of hiddenPaths across all store services.
 */
export function resolveMultiServicePaths(
	businessType?: string | null,
	serviceSlugs?: string[] | null
): {
	primaryVertical: MerchantVerticalKey;
	primaryConfig: MerchantVerticalConfig;
	hiddenPaths: Set<string>;
	extraPaths: Set<string>;
	hasFood: boolean;
	hasPharmacy: boolean;
} {
	const primaryVertical = resolveMerchantVertical(businessType, serviceSlugs);
	const primaryConfig = MERCHANT_VERTICAL_CONFIG[primaryVertical];

	const rawSlugs =
		serviceSlugs && serviceSlugs.length > 0
			? serviceSlugs
			: businessType
				? [businessType]
				: [primaryVertical];

	const verticals = Array.from(new Set(rawSlugs.map((s) => resolveSlugToVertical(s))));
	const configs = verticals.map((v) => MERCHANT_VERTICAL_CONFIG[v]);

	// Intersection of hiddenPaths: a path hides only if EVERY service on the store hides it.
	const hiddenPaths = configs.reduce<Set<string>>((acc, c, idx) => {
		if (idx === 0) return new Set(c.hiddenPaths);
		const cur = new Set(c.hiddenPaths);
		return new Set([...acc].filter((p) => cur.has(p)));
	}, new Set<string>());

	// Cloud kitchen is a food vertical but does not have dine-in floor/tables.
	const isOnlyCloudKitchen =
		rawSlugs.length > 0 && rawSlugs.every((s) => normalizeSlug(s) === 'cloud_kitchen');
	if (isOnlyCloudKitchen) {
		hiddenPaths.add('/merchant/reservations');
		hiddenPaths.add('/merchant/floor-live');
		hiddenPaths.add('/merchant/floor-plan');
	}

	// Union of extraPaths: e.g., a Grocery + Pharmacy Superstore gets Prescription Vault.
	const extraPaths = new Set<string>();
	for (const c of configs) {
		for (const p of c.extraPaths) extraPaths.add(p);
	}

	const hasFood = verticals.includes('food');
	const hasPharmacy = verticals.includes('pharmacy');

	return { primaryVertical, primaryConfig, hiddenPaths, extraPaths, hasFood, hasPharmacy };
}
