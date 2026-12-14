import {
	UtensilsCrossed,
	Pill,
	ShoppingBag,
	CookingPot,
	ClipboardCheck,
	Store,
	Cake,
	Shirt,
	Laptop,
	Flower2,
	Wrench,
	Gift,
	Package,
	BookOpen,
	Dumbbell,
	Scissors,
	PawPrint,
	Coffee,
	Apple,
	Smartphone,
	Sparkles,
	type Icon
} from 'lucide-svelte';
import type { ComponentType } from 'svelte';
import { businessTypeRegistry, type DynamicBusinessType } from './business-types-registry.svelte';
import { MERCHANT_VERTICAL_CONFIG, resolveSlugToVertical } from './merchant-vertical-config';

// ─── Field definition for dynamic registration forms ───

export interface RegistrationFieldOption {
	id: string;
	labelEn: string;
	labelBn: string;
}

export interface RegistrationFieldDef {
	key: string;
	type: 'text' | 'number' | 'toggle' | 'select' | 'multi-select';
	labelEn: string;
	labelBn: string;
	placeholderEn?: string;
	placeholderBn?: string;
	required: boolean;
	options?: RegistrationFieldOption[];
}

// ─── Menu override for sidebar labels/badges per business type ───

export interface MenuOverride {
	title?: string;
	titleBn?: string;
	badge?: string;
	badgeType?: 'live' | 'bonus' | 'risk' | 'ai' | 'default' | 'count';
}

export interface ExtraMenuItem {
	titleEn: string;
	titleBn: string;
	href: string;
	icon: ComponentType<Icon>;
	badge?: string;
	badgeType?: 'live' | 'bonus' | 'risk' | 'ai' | 'default' | 'count';
	featureKey: string;
}

// ─── Central Business Type Config ───

export interface BusinessTypeConfig {
	id: string;
	labelEn: string;
	labelBn: string;
	icon: ComponentType<Icon>;
	descEn: string;
	descBn: string;
	registrationFields: RegistrationFieldDef[];
	hiddenMenuPaths: string[];
	extraMenuItems: ExtraMenuItem[];
	menuOverrides: Record<string, MenuOverride>;
}

// ─── Feature key ↔ menu path mapping ───

export const FEATURE_KEY_TO_PATH: Record<string, string> = {
	live_kds: '/merchant',
	kanban_kds: '/merchant/kds',
	orders: '/merchant/orders',
	book_rider: '/merchant/deliveries',
	menu: '/merchant/menu',
	dine_in: '/merchant/reservations',
	floor_live: '/merchant/floor-live',
	floor_plan: '/merchant/floor-plan',
	returns: '/merchant/returns',
	subscriptions: '/merchant/subscriptions',
	prescription_vault: '/merchant/prescription-vault',
	reels: '/merchant/reels',
	ads: '/merchant/ads',
	pricing_ai: '/merchant/pricing-ai',
	copilot: '/merchant/ai-copilot',
	promotions: '/merchant/promotions',
	analytics: '/merchant/analytics',
	tutorials: '/merchant/tutorials',
	payouts: '/merchant/payouts',
	inventory: '/merchant/inventory',
	reviews: '/merchant/reviews',
	staff: '/merchant/staff',
	import_export: '/merchant/import-export',
	global_shipping: '/merchant/global-shipping',
	settings: '/merchant/settings',
	support: '/merchant/support',
	onboarding: '/merchant/onboarding'
};

export const PATH_TO_FEATURE_KEY: Record<string, string> = Object.fromEntries(
	Object.entries(FEATURE_KEY_TO_PATH).map(([k, v]) => [v, k])
);

// ─── Registry ───

const CUISINE_OPTIONS: RegistrationFieldOption[] = [
	{ id: 'bangladeshi', labelEn: 'Bangladeshi', labelBn: '' },
	{ id: 'chinese', labelEn: 'Chinese', labelBn: '' },
	{ id: 'indian', labelEn: 'Indian', labelBn: '' },
	{ id: 'fast_food', labelEn: 'Fast Food', labelBn: '' },
	{ id: 'thai', labelEn: 'Thai', labelBn: '' },
	{ id: 'italian', labelEn: 'Italian', labelBn: '' },
	{ id: 'arabic', labelEn: 'Arabic', labelBn: '' },
	{ id: 'korean', labelEn: 'Korean', labelBn: '' },
	{ id: 'desserts', labelEn: 'Desserts & Sweets', labelBn: '' },
	{ id: 'beverages', labelEn: 'Beverages & Juice', labelBn: '' }
];

const SERVICE_MODE_OPTIONS: RegistrationFieldOption[] = [
	{ id: 'delivery', labelEn: 'Delivery', labelBn: '' },
	{ id: 'pickup', labelEn: 'Pickup', labelBn: '' },
	{ id: 'dine_in', labelEn: 'Dine-in', labelBn: '' }
];

const STORE_TYPE_OPTIONS: RegistrationFieldOption[] = [
	{ id: 'superstore', labelEn: 'Superstore', labelBn: '' },
	{ id: 'mini_mart', labelEn: 'Mini Mart', labelBn: '' },
	{ id: 'fresh_produce', labelEn: 'Fresh Produce', labelBn: '' },
	{ id: 'dark_store', labelEn: 'Dark Store', labelBn: '' }
];

const GROCERY_CATEGORY_OPTIONS: RegistrationFieldOption[] = [
	{ id: 'dairy', labelEn: 'Dairy & Eggs', labelBn: '' },
	{ id: 'vegetables', labelEn: 'Vegetables', labelBn: '' },
	{ id: 'fruits', labelEn: 'Fruits', labelBn: '' },
	{ id: 'staples', labelEn: 'Rice & Staples', labelBn: '' },
	{ id: 'beverages', labelEn: 'Beverages', labelBn: '' },
	{ id: 'snacks', labelEn: 'Snacks & Biscuits', labelBn: '' },
	{ id: 'frozen', labelEn: 'Frozen Foods', labelBn: '' },
	{ id: 'personal_care', labelEn: 'Personal Care', labelBn: '' },
	{ id: 'household', labelEn: 'Household', labelBn: '' }
];

const BUSINESS_TYPES: BusinessTypeConfig[] = [
	{
		id: 'restaurant',
		labelEn: 'Restaurant & Cafe',
		labelBn: '',
		icon: UtensilsCrossed,
		descEn: 'Dine-in, takeaway & delivery',
		descBn: '',
		registrationFields: [
			{
				key: 'cuisines',
				type: 'multi-select',
				labelEn: 'Cuisine Types',
				labelBn: '',
				required: false,
				options: CUISINE_OPTIONS
			},
			{
				key: 'avg_prep_time',
				type: 'number',
				labelEn: 'Average Prep Time (minutes)',
				labelBn: '',
				placeholderEn: '25',
				placeholderBn: '',
				required: false
			},
			{
				key: 'service_modes',
				type: 'multi-select',
				labelEn: 'Service Mode',
				labelBn: '',
				required: false,
				options: SERVICE_MODE_OPTIONS
			},
			{
				key: 'trade_license',
				type: 'text',
				labelEn: 'Trade / Food Safety License',
				labelBn: '',
				placeholderEn: 'Optional',
				placeholderBn: '',
				required: false
			}
		],
		hiddenMenuPaths: [],
		extraMenuItems: [],
		menuOverrides: {}
	},
	{
		id: 'pharmacy',
		labelEn: 'Pharmacy',
		labelBn: '',
		icon: Pill,
		descEn: 'Medicine & Health',
		descBn: '',
		registrationFields: [
			{
				key: 'drug_license_number',
				type: 'text',
				labelEn: 'Drug License Number',
				labelBn: '',
				placeholderEn: 'e.g. DL-12345',
				placeholderBn: '',
				required: true
			},
			{
				key: 'pharmacist_name',
				type: 'text',
				labelEn: 'Pharmacist Name / Reg. No.',
				labelBn: '',
				required: false
			},
			{
				key: 'is_24x7',
				type: 'toggle',
				labelEn: '24/7 Express Pharmacy',
				labelBn: '',
				required: false
			}
		],
		hiddenMenuPaths: [
			'/merchant/reservations',
			'/merchant/floor-live',
			'/merchant/floor-plan',
			'/merchant/subscriptions'
		],
		extraMenuItems: [
			{
				titleEn: 'Prescription Vault',
				titleBn: '',
				href: '/merchant/prescription-vault',
				icon: ClipboardCheck,
				badge: 'PHM',
				badgeType: 'ai',
				featureKey: 'prescription_vault'
			}
		],
		menuOverrides: {
			'/merchant': {
				title: MERCHANT_VERTICAL_CONFIG.pharmacy.navOverrides['/merchant'].title.en,
				titleBn: MERCHANT_VERTICAL_CONFIG.pharmacy.navOverrides['/merchant'].title.bn
			},
			'/merchant/kds': {
				title: MERCHANT_VERTICAL_CONFIG.pharmacy.navOverrides['/merchant/kds'].title.en,
				titleBn: MERCHANT_VERTICAL_CONFIG.pharmacy.navOverrides['/merchant/kds'].title.bn,
				badge: MERCHANT_VERTICAL_CONFIG.pharmacy.navOverrides['/merchant/kds'].badge
			},
			'/merchant/menu': {
				title: MERCHANT_VERTICAL_CONFIG.pharmacy.navOverrides['/merchant/menu'].title.en,
				titleBn: MERCHANT_VERTICAL_CONFIG.pharmacy.navOverrides['/merchant/menu'].title.bn
			}
		}
	},
	{
		id: 'grocery_mart',
		labelEn: 'Grocery & Mart',
		labelBn: '',
		icon: ShoppingBag,
		descEn: 'Groceries & FMCG',
		descBn: '',
		registrationFields: [
			{
				key: 'store_type',
				type: 'select',
				labelEn: 'Store Type',
				labelBn: '',
				required: false,
				options: STORE_TYPE_OPTIONS
			},
			{
				key: 'express_packing_time',
				type: 'number',
				labelEn: 'Express Packing Time (minutes)',
				labelBn: '',
				placeholderEn: '10',
				placeholderBn: '',
				required: false
			},
			{
				key: 'primary_categories',
				type: 'multi-select',
				labelEn: 'Primary Categories',
				labelBn: '',
				required: false,
				options: GROCERY_CATEGORY_OPTIONS
			},
			{
				key: 'trade_license',
				type: 'text',
				labelEn: 'Trade License Number',
				labelBn: '',
				required: false
			}
		],
		hiddenMenuPaths: [
			'/merchant/reservations',
			'/merchant/floor-live',
			'/merchant/floor-plan',
			'/merchant/subscriptions'
		],
		extraMenuItems: [],
		menuOverrides: {
			'/merchant': {
				title: MERCHANT_VERTICAL_CONFIG.grocery_mart.navOverrides['/merchant'].title.en,
				titleBn: MERCHANT_VERTICAL_CONFIG.grocery_mart.navOverrides['/merchant'].title.bn
			},
			'/merchant/kds': {
				title: MERCHANT_VERTICAL_CONFIG.grocery_mart.navOverrides['/merchant/kds'].title.en,
				titleBn: MERCHANT_VERTICAL_CONFIG.grocery_mart.navOverrides['/merchant/kds'].title.bn,
				badge: MERCHANT_VERTICAL_CONFIG.grocery_mart.navOverrides['/merchant/kds'].badge
			},
			'/merchant/menu': {
				title: MERCHANT_VERTICAL_CONFIG.grocery_mart.navOverrides['/merchant/menu'].title.en,
				titleBn: MERCHANT_VERTICAL_CONFIG.grocery_mart.navOverrides['/merchant/menu'].title.bn
			}
		}
	},
	{
		id: 'retail',
		labelEn: 'Retail & Convenience',
		labelBn: 'রিটেইল ও স্টোর',
		icon: Store,
		descEn: 'Retail, convenience & general goods',
		descBn: 'রিটেইল ও জেনারেল স্টোর',
		registrationFields: [
			{
				key: 'trade_license',
				type: 'text',
				labelEn: 'Trade License Number',
				labelBn: 'ট্রেড লাইসেন্স নম্বর',
				required: false
			}
		],
		hiddenMenuPaths: [
			'/merchant/reservations',
			'/merchant/floor-live',
			'/merchant/floor-plan',
			'/merchant/subscriptions'
		],
		extraMenuItems: [],
		menuOverrides: {
			'/merchant': {
				title: MERCHANT_VERTICAL_CONFIG.retail.navOverrides['/merchant'].title.en,
				titleBn: MERCHANT_VERTICAL_CONFIG.retail.navOverrides['/merchant'].title.bn
			},
			'/merchant/kds': {
				title: MERCHANT_VERTICAL_CONFIG.retail.navOverrides['/merchant/kds'].title.en,
				titleBn: MERCHANT_VERTICAL_CONFIG.retail.navOverrides['/merchant/kds'].title.bn,
				badge: MERCHANT_VERTICAL_CONFIG.retail.navOverrides['/merchant/kds'].badge
			},
			'/merchant/menu': {
				title: MERCHANT_VERTICAL_CONFIG.retail.navOverrides['/merchant/menu'].title.en,
				titleBn: MERCHANT_VERTICAL_CONFIG.retail.navOverrides['/merchant/menu'].title.bn
			}
		}
	},
	{
		id: 'cloud_kitchen',
		labelEn: 'Cloud Kitchen',
		labelBn: '',
		icon: CookingPot,
		descEn: 'Delivery-only food',
		descBn: '',
		registrationFields: [
			{
				key: 'cuisines',
				type: 'multi-select',
				labelEn: 'Cuisine Types',
				labelBn: '',
				required: false,
				options: CUISINE_OPTIONS
			},
			{
				key: 'avg_prep_time',
				type: 'number',
				labelEn: 'Average Prep Time (minutes)',
				labelBn: '',
				placeholderEn: '20',
				placeholderBn: '',
				required: false
			}
		],
		hiddenMenuPaths: [
			'/merchant/reservations',
			'/merchant/floor-live',
			'/merchant/floor-plan'
		],
		extraMenuItems: [],
		menuOverrides: {
			'/merchant/menu': { title: 'Menu & Prep', titleBn: '' }
		}
	}
];

// ─── Icons an admin can pick for a dynamic business type ───

export const BUSINESS_TYPE_ICONS: Record<string, ComponentType<Icon>> = {
	utensils: UtensilsCrossed,
	pill: Pill,
	'shopping-bag': ShoppingBag,
	'cooking-pot': CookingPot,
	store: Store,
	cake: Cake,
	shirt: Shirt,
	laptop: Laptop,
	flower: Flower2,
	wrench: Wrench,
	gift: Gift,
	package: Package,
	book: BookOpen,
	dumbbell: Dumbbell,
	scissors: Scissors,
	paw: PawPrint,
	coffee: Coffee,
	apple: Apple,
	smartphone: Smartphone,
	sparkles: Sparkles
};

export function resolveBusinessTypeIcon(name: string | undefined): ComponentType<Icon> {
	return BUSINESS_TYPE_ICONS[name ?? ''] ?? Store;
}

// ─── Lookup helpers ───

const CONFIG_MAP = new Map(BUSINESS_TYPES.map((c) => [c.id, c]));

/** Combine an admin-managed type with the built-in preset named by its base_type. */
function fromDynamic(d: DynamicBusinessType): BusinessTypeConfig {
	const fallbackKey = resolveSlugToVertical(d.base_type || d.slug);
	const fallbackId = fallbackKey === 'food' ? 'restaurant' : fallbackKey;
	const preset = CONFIG_MAP.get(d.base_type) ?? CONFIG_MAP.get(fallbackId) ?? CONFIG_MAP.get('retail')!;
	return {
		...preset,
		id: d.slug,
		labelEn: d.label_en,
		labelBn: d.label_bn || d.label_en,
		descEn: d.description_en,
		descBn: d.description_bn || d.description_en,
		icon: resolveBusinessTypeIcon(d.icon)
	};
}

export function getBusinessTypeConfig(id: string): BusinessTypeConfig {
	const dyn = businessTypeRegistry.items.find((d) => d.slug === id);
	if (dyn) return fromDynamic(dyn);
	const exact = CONFIG_MAP.get(id);
	if (exact) return exact;
	const vertical = resolveSlugToVertical(id);
	const mappedId = vertical === 'food' ? 'restaurant' : vertical;
	return CONFIG_MAP.get(mappedId) ?? CONFIG_MAP.get('retail')!;
}

/** Admin-managed list once loaded; built-in presets while offline / before the first load. */
export function getAllBusinessTypes(): BusinessTypeConfig[] {
	return businessTypeRegistry.items.length > 0
		? businessTypeRegistry.items.map(fromDynamic)
		: BUSINESS_TYPES;
}

export function getBusinessTypeIds(): string[] {
	return getAllBusinessTypes().map((c) => c.id);
}

export function pathToFeatureKey(path: string): string | undefined {
	const clean = path.split('?')[0].replace(/\/+$/, '') || '/merchant';
	return PATH_TO_FEATURE_KEY[clean];
}
