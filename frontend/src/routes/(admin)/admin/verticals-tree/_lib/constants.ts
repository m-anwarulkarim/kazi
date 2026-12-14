import {
	Layers,
	Store,
	UtensilsCrossed,
	CookingPot,
	Cake,
	Coffee,
	ShoppingBag,
	ShoppingCart,
	Shirt,
	Laptop,
	Pill,
	HeartPulse,
	Stethoscope,
	Car,
	Bike,
	Plane,
	Package,
	Truck,
	Wrench,
	Scissors,
	Sparkles,
	Gift,
	BookOpen,
	PawPrint,
	Zap,
	PoundSterling
} from 'lucide-svelte';

export type LifecycleStatus = 'active' | 'inactive' | 'suspended';

export interface ServiceTreeNode {
	id: string;
	vertical_id: string;
	slug: string;
	name: string;
	name_bn?: string | null;
	icon?: string | null;
	sort_order: number;
	is_active: boolean;
	status?: LifecycleStatus;
	deleted_at?: string | null;
	meta_title?: string | null;
	meta_description?: string | null;
	meta_keywords?: string[];
	country_service_id?: string | null;
	country_enabled: boolean;
	country_sort_order: number;
	country_config?: Record<string, any> | null;
	merchant_count?: number;
}

export interface VerticalTreeNode {
	id: string;
	slug: string;
	name: string;
	name_bn?: string | null;
	icon?: string | null;
	sort_order: number;
	is_active: boolean;
	status?: LifecycleStatus;
	deleted_at?: string | null;
	meta_title?: string | null;
	meta_description?: string | null;
	meta_keywords?: string[];
	services: ServiceTreeNode[];
}

export interface ZoneRow {
	id: string;
	city_id: string;
	city_name: string;
	country_id: string;
	country_code: string;
	name: string;
	is_active: boolean;
}

export interface KycDocDef {
	key: string;
	label: string;
	required: boolean;
}

export interface OnboardingFieldOption {
	key: string;
	label: string;
}

export const ICON_CHOICES: { key: string; label: string; icon: any }[] = [
	{ key: 'layers', label: 'Layers', icon: Layers },
	{ key: 'store', label: 'Store', icon: Store },
	{ key: 'utensils', label: 'Food', icon: UtensilsCrossed },
	{ key: 'cooking-pot', label: 'Kitchen', icon: CookingPot },
	{ key: 'cake', label: 'Bakery', icon: Cake },
	{ key: 'coffee', label: 'Cafe', icon: Coffee },
	{ key: 'shopping-cart', label: 'Grocery', icon: ShoppingCart },
	{ key: 'shopping-bag', label: 'Retail', icon: ShoppingBag },
	{ key: 'pound-sterling', label: 'Pound', icon: PoundSterling },
	{ key: 'shirt', label: 'Fashion', icon: Shirt },
	{ key: 'cpu', label: 'Tech', icon: Laptop },
	{ key: 'pill', label: 'Pharmacy', icon: Pill },
	{ key: 'heart-pulse', label: 'Health', icon: HeartPulse },
	{ key: 'stethoscope', label: 'Lab', icon: Stethoscope },
	{ key: 'car', label: 'Car', icon: Car },
	{ key: 'bike', label: 'Bike', icon: Bike },
	{ key: 'plane', label: 'Travel', icon: Plane },
	{ key: 'package', label: 'Parcel', icon: Package },
	{ key: 'truck', label: 'Courier', icon: Truck },
	{ key: 'zap', label: 'Express', icon: Zap },
	{ key: 'wrench', label: 'Repair', icon: Wrench },
	{ key: 'scissors', label: 'Salon', icon: Scissors },
	{ key: 'sparkles', label: 'Beauty', icon: Sparkles },
	{ key: 'gift', label: 'Gifts', icon: Gift },
	{ key: 'book-open', label: 'Books', icon: BookOpen },
	{ key: 'paw-print', label: 'Pets', icon: PawPrint }
];

export function resolveIcon(key?: string | null, fallback: any = Store) {
	const k = (key || '').toLowerCase().trim();
	if (k === 'croissant') return Cake;
	const hit = ICON_CHOICES.find((c) => c.key === k);
	return hit ? hit.icon : fallback;
}

export const KYC_DOC_PRESETS: { key: string; label: string }[] = [
	{ key: 'nid_front', label: 'NID Front' },
	{ key: 'nid_back', label: 'NID Back' },
	{ key: 'voter_id', label: 'Voter ID' },
	{ key: 'driving_license', label: 'Driving License' },
	{ key: 'trade_license', label: 'Trade / Business License' },
	{ key: 'drug_license', label: 'Drug / Pharmacy License' },
	{ key: 'tin_cert', label: 'TIN / VAT / EIN Certificate' },
	{ key: 'bank_details', label: 'Bank / Payout Proof' },
	{ key: 'store_photo', label: 'Storefront Photo' }
];

export const VERTICAL_ONBOARDING_FIELDS: Record<string, OnboardingFieldOption[]> = {
	food_delivery: [
		{ key: 'cuisines', label: 'Cuisines' },
		{ key: 'prep_time', label: 'Avg Prep Time' },
		{ key: 'spice_level', label: 'Spice Level' },
		{ key: 'dietary_allergens', label: 'Dietary / Allergens' },
		{ key: 'postcode', label: 'Postcode Required' }
	],
	grocery_retail: [
		{ key: 'barcode_inventory', label: 'Barcode / SKU Inventory' },
		{ key: 'brand', label: 'Brand' },
		{ key: 'weight_unit', label: 'Weight / Unit' },
		{ key: 'stock_tracking', label: 'Stock Tracking' },
		{ key: 'postcode', label: 'Postcode Required' }
	],
	grocery_convenience: [
		{ key: 'barcode_inventory', label: 'Barcode / SKU Inventory' },
		{ key: 'brand', label: 'Brand' },
		{ key: 'weight_unit', label: 'Weight / Unit' },
		{ key: 'stock_tracking', label: 'Stock Tracking' },
		{ key: 'postcode', label: 'Postcode Required' }
	],
	pharmacy_health: [
		{ key: 'drug_license', label: 'Drug License' },
		{ key: 'rx_required', label: 'Rx / Prescription Required' },
		{ key: 'expiry_tracking', label: 'Expiry Tracking' },
		{ key: 'stock_tracking', label: 'Stock Tracking' },
		{ key: 'postcode', label: 'Postcode Required' }
	],
	rides_mobility: [
		{ key: 'vehicle_type_plate', label: 'Vehicle Type & Plate' },
		{ key: 'driver_license', label: 'Driver License Verification' },
		{ key: 'vehicle_insurance', label: 'Vehicle Insurance' },
		{ key: 'zone_lock', label: 'Zone Lock' }
	],
	parcel_courier: [
		{ key: 'max_weight_dims', label: 'Max Weight / Dimensions' },
		{ key: 'cod_enabled', label: 'COD Enabled' },
		{ key: 'pickup_dropoff_verify', label: 'Pickup / Dropoff Verification' },
		{ key: 'postcode', label: 'Postcode Required' }
	],
	home_services: [
		{ key: 'service_skill', label: 'Service Category / Skill' },
		{ key: 'nid_kyc', label: 'NID / KYC Verification' },
		{ key: 'hourly_fixed_pricing', label: 'Hourly / Fixed Pricing' },
		{ key: 'service_radius', label: 'Service Radius' }
	]
};

export const DEFAULT_ONBOARDING_FIELDS: OnboardingFieldOption[] = [
	{ key: 'kyc_verification', label: 'KYC Verification' },
	{ key: 'postcode', label: 'Postcode Required' },
	{ key: 'service_radius', label: 'Service Radius' }
];

export function fieldsForVertical(verticalSlug: string): OnboardingFieldOption[] {
	return VERTICAL_ONBOARDING_FIELDS[verticalSlug] ?? DEFAULT_ONBOARDING_FIELDS;
}

export const MERCHANT_SETTINGS_MODULES: { key: string; label: string; hint: string }[] = [
	{ key: 'cuisines', label: 'Cuisines Selector', hint: 'Restaurant / Cloud Kitchen / Bakery cuisines' },
	{ key: 'meal_slots', label: 'Meal Slots Schedule', hint: 'Breakfast / Lunch / Dinner presets' },
	{ key: 'avg_prep_time', label: 'Internal Avg Prep Time', hint: 'Dispatch & SLA prep time (internal)' },
	{ key: 'dine_in', label: 'Dine-In & Table Settings', hint: 'Table service & dine-in options' },
	{ key: 'pharmacy_compliance', label: 'Pharmacy Compliance', hint: 'Drug license, pharmacist reg & 24/7 Rx' },
	{ key: 'retail_policies', label: 'Retail Policies', hint: 'Return/exchange window & warranty' }
];

export function defaultSettingsModulesForSlug(slug: string): string[] {
	const s = (slug || '').toLowerCase();
	if (['restaurant', 'cafe', 'fast_food', 'coffee_shop', 'coffee_tea', 'home_kitchen'].includes(s)) {
		return ['cuisines', 'meal_slots', 'avg_prep_time', 'dine_in'];
	}
	if (['cloud_kitchen', 'bakery', 'bakery_sweet'].includes(s)) {
		return ['cuisines', 'avg_prep_time'];
	}
	if (['pharmacy', 'pharma_distributor'].includes(s)) {
		return ['pharmacy_compliance', 'avg_prep_time'];
	}
	return ['retail_policies'];
}

export function slugify(raw: string): string {
	return raw
		.trim()
		.toLowerCase()
		.replace(/[^a-z0-9]+/g, '_')
		.replace(/^_+|_+$/g, '');
}

export const STATUS_OPTIONS: { value: LifecycleStatus; label: string }[] = [
	{ value: 'active', label: 'Active' },
	{ value: 'inactive', label: 'Inactive' },
	{ value: 'suspended', label: 'Suspended' }
];
