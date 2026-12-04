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
	book_rider: '/merchant/rider-booking',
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
	{ id: 'bangladeshi', labelEn: 'Bangladeshi', labelBn: 'বাংলাদেশি' },
	{ id: 'chinese', labelEn: 'Chinese', labelBn: 'চাইনিজ' },
	{ id: 'indian', labelEn: 'Indian', labelBn: 'ইন্ডিয়ান' },
	{ id: 'fast_food', labelEn: 'Fast Food', labelBn: 'ফাস্টফুড' },
	{ id: 'thai', labelEn: 'Thai', labelBn: 'থাই' },
	{ id: 'italian', labelEn: 'Italian', labelBn: 'ইতালিয়ান' },
	{ id: 'arabic', labelEn: 'Arabic', labelBn: 'আরবীয়' },
	{ id: 'korean', labelEn: 'Korean', labelBn: 'কোরিয়ান' },
	{ id: 'desserts', labelEn: 'Desserts & Sweets', labelBn: 'ডেজার্ট ও মিষ্টি' },
	{ id: 'beverages', labelEn: 'Beverages & Juice', labelBn: 'পানীয় ও জুস' }
];

const SERVICE_MODE_OPTIONS: RegistrationFieldOption[] = [
	{ id: 'delivery', labelEn: 'Delivery', labelBn: 'ডেলিভারি' },
	{ id: 'pickup', labelEn: 'Pickup', labelBn: 'পিকআপ' },
	{ id: 'dine_in', labelEn: 'Dine-in', labelBn: 'ডাইন-ইন' }
];

const STORE_TYPE_OPTIONS: RegistrationFieldOption[] = [
	{ id: 'superstore', labelEn: 'Superstore', labelBn: 'সুপারস্টোর' },
	{ id: 'mini_mart', labelEn: 'Mini Mart', labelBn: 'মিনি মার্ট' },
	{ id: 'fresh_produce', labelEn: 'Fresh Produce', labelBn: 'ফ্রেশ প্রোডিউস' },
	{ id: 'dark_store', labelEn: 'Dark Store', labelBn: 'ডার্ক স্টোর' }
];

const GROCERY_CATEGORY_OPTIONS: RegistrationFieldOption[] = [
	{ id: 'dairy', labelEn: 'Dairy & Eggs', labelBn: 'দুগ্ধ ও ডিম' },
	{ id: 'vegetables', labelEn: 'Vegetables', labelBn: 'শাকসবজি' },
	{ id: 'fruits', labelEn: 'Fruits', labelBn: 'ফলমূল' },
	{ id: 'staples', labelEn: 'Rice & Staples', labelBn: 'চাল ও মুদি' },
	{ id: 'beverages', labelEn: 'Beverages', labelBn: 'পানীয়' },
	{ id: 'snacks', labelEn: 'Snacks & Biscuits', labelBn: 'স্ন্যাকস ও বিস্কুট' },
	{ id: 'frozen', labelEn: 'Frozen Foods', labelBn: 'ফ্রোজেন ফুড' },
	{ id: 'personal_care', labelEn: 'Personal Care', labelBn: 'ব্যক্তিগত যত্ন' },
	{ id: 'household', labelEn: 'Household', labelBn: 'গৃহস্থালি' }
];

const BUSINESS_TYPES: BusinessTypeConfig[] = [
	{
		id: 'restaurant',
		labelEn: 'Restaurant & Cafe',
		labelBn: 'রেস্তোরাঁ ও ক্যাফে',
		icon: UtensilsCrossed,
		descEn: 'Dine-in, takeaway & delivery',
		descBn: 'খাবার ও ফাস্টফুড',
		registrationFields: [
			{
				key: 'cuisines',
				type: 'multi-select',
				labelEn: 'Cuisine Types',
				labelBn: 'কুইজিন ধরন',
				required: false,
				options: CUISINE_OPTIONS
			},
			{
				key: 'avg_prep_time',
				type: 'number',
				labelEn: 'Average Prep Time (minutes)',
				labelBn: 'গড় রান্নার সময় (মিনিট)',
				placeholderEn: '25',
				placeholderBn: '২৫',
				required: false
			},
			{
				key: 'service_modes',
				type: 'multi-select',
				labelEn: 'Service Mode',
				labelBn: 'সার্ভিস মোড',
				required: false,
				options: SERVICE_MODE_OPTIONS
			},
			{
				key: 'trade_license',
				type: 'text',
				labelEn: 'Trade / Food Safety License',
				labelBn: 'ট্রেড / ফুড সেফটি লাইসেন্স',
				placeholderEn: 'Optional',
				placeholderBn: 'ঐচ্ছিক',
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
		labelBn: 'ফার্মেসি',
		icon: Pill,
		descEn: 'Medicine & Health',
		descBn: 'ওষুধ ও হেলথকেয়ার',
		registrationFields: [
			{
				key: 'drug_license_number',
				type: 'text',
				labelEn: 'Drug License Number',
				labelBn: 'ড্রাগ লাইসেন্স নম্বর',
				placeholderEn: 'e.g. DL-12345',
				placeholderBn: 'যেমন: DL-12345',
				required: true
			},
			{
				key: 'pharmacist_name',
				type: 'text',
				labelEn: 'Pharmacist Name / Reg. No.',
				labelBn: 'ফার্মাসিস্টের নাম / রেজি. নং',
				required: false
			},
			{
				key: 'is_24x7',
				type: 'toggle',
				labelEn: '24/7 Express Pharmacy',
				labelBn: '২৪/৭ এক্সপ্রেস ফার্মেসি',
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
				titleBn: 'প্রেসক্রিপশন ভল্ট',
				href: '/merchant/prescription-vault',
				icon: ClipboardCheck,
				badge: 'PHM',
				badgeType: 'ai',
				featureKey: 'prescription_vault'
			}
		],
		menuOverrides: {
			'/merchant': { title: 'Live Orders', titleBn: 'লাইভ অর্ডার' },
			'/merchant/kds': { title: 'Order Board', titleBn: 'অর্ডার বোর্ড', badge: 'QUEUE' },
			'/merchant/menu': { title: 'Medicines & Stock', titleBn: 'ওষুধ ও স্টক' }
		}
	},
	{
		id: 'grocery_mart',
		labelEn: 'Grocery & Mart',
		labelBn: 'গ্রোসারি ও মার্ট',
		icon: ShoppingBag,
		descEn: 'Groceries & FMCG',
		descBn: 'মুদি ও নিত্যপ্রয়োজনীয়',
		registrationFields: [
			{
				key: 'store_type',
				type: 'select',
				labelEn: 'Store Type',
				labelBn: 'স্টোরের ধরন',
				required: false,
				options: STORE_TYPE_OPTIONS
			},
			{
				key: 'express_packing_time',
				type: 'number',
				labelEn: 'Express Packing Time (minutes)',
				labelBn: 'এক্সপ্রেস প্যাকিং সময় (মিনিট)',
				placeholderEn: '10',
				placeholderBn: '১০',
				required: false
			},
			{
				key: 'primary_categories',
				type: 'multi-select',
				labelEn: 'Primary Categories',
				labelBn: 'প্রধান ক্যাটাগরি',
				required: false,
				options: GROCERY_CATEGORY_OPTIONS
			},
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
			'/merchant': { title: 'Live Orders', titleBn: 'লাইভ অর্ডার' },
			'/merchant/kds': { title: 'Packing Queue', titleBn: 'প্যাকিং কিউ', badge: 'EXPRESS' },
			'/merchant/menu': { title: 'Products & Stock', titleBn: 'পণ্য ও স্টক' }
		}
	},
	{
		id: 'cloud_kitchen',
		labelEn: 'Cloud Kitchen',
		labelBn: 'ক্লাউড কিচেন',
		icon: CookingPot,
		descEn: 'Delivery-only food',
		descBn: 'হোমমেড ও ডেলিভারি অনলি',
		registrationFields: [
			{
				key: 'cuisines',
				type: 'multi-select',
				labelEn: 'Cuisine Types',
				labelBn: 'কুইজিন ধরন',
				required: false,
				options: CUISINE_OPTIONS
			},
			{
				key: 'avg_prep_time',
				type: 'number',
				labelEn: 'Average Prep Time (minutes)',
				labelBn: 'গড় রান্নার সময় (মিনিট)',
				placeholderEn: '20',
				placeholderBn: '২০',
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
			'/merchant/menu': { title: 'Menu & Prep', titleBn: 'মেনু ও প্রিপারেশন' }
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
	const preset = CONFIG_MAP.get(d.base_type) ?? CONFIG_MAP.get('restaurant')!;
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
	return CONFIG_MAP.get(id) ?? CONFIG_MAP.get('restaurant')!;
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
