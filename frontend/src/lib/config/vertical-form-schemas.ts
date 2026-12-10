import type { CountryConfig } from '$lib/stores/country.svelte';
import type { RegistrationFieldDef, RegistrationFieldOption } from './business-types';

/**
 * Service slugs from the backend's `verticals` -> `services` tree (seeded in
 * `000142_seed_multi_country_foundation.up.sql`). Kept as static sets here — mirroring the
 * backend's own `RequiresCuisines()` vertical join and `legacyBusinessTypeServiceAlias` map —
 * since a form schema has to resolve synchronously from whatever `service_ids`/slugs the store
 * setup wizard already has in hand, without a DB round trip per keystroke.
 */
export const FOOD_SERVICE_SLUGS = new Set(['restaurant', 'cloud_kitchen', 'bakery']);
export const PHARMACY_SERVICE_SLUGS = new Set(['pharmacy']);
export const GROCERY_RETAIL_SERVICE_SLUGS = new Set([
	'grocery',
	'grocery_mart',
	'supermarket',
	'super_store',
	'retail',
	'convenience_store',
	'corner_shop',
	'pound_store',
	'fashion',
	'electronics'
]);

function isFood(serviceSlugs: string[]): boolean {
	return serviceSlugs.some((s) => FOOD_SERVICE_SLUGS.has(s));
}
function isPharmacy(serviceSlugs: string[]): boolean {
	return serviceSlugs.some((s) => PHARMACY_SERVICE_SLUGS.has(s));
}
function isGroceryRetail(serviceSlugs: string[]): boolean {
	return serviceSlugs.some((s) => GROCERY_RETAIL_SERVICE_SLUGS.has(s));
}

export interface VerticalTerminology {
	itemSingular: string;
	itemPlural: string;
	addItemLabel: string;
	sectionLabel: string;
	storeLabel: string;
}

const DEFAULT_TERMINOLOGY: VerticalTerminology = {
	itemSingular: 'Product',
	itemPlural: 'Products',
	addItemLabel: 'Add Product',
	sectionLabel: 'Category',
	storeLabel: 'Store'
};

/** Terminology a Food/Grocery/Pharmacy/Retail store should see — never one hardcoded word for every vertical. */
export function getVerticalTerminology(serviceSlugs: string[]): VerticalTerminology {
	if (isFood(serviceSlugs)) {
		return {
			itemSingular: 'Dish',
			itemPlural: 'Dishes',
			addItemLabel: 'Add Dish',
			sectionLabel: 'Menu Section',
			storeLabel: 'Restaurant'
		};
	}
	if (isPharmacy(serviceSlugs)) {
		return {
			itemSingular: 'Medicine / Item',
			itemPlural: 'Medicines / Items',
			addItemLabel: 'Add Item',
			sectionLabel: 'Category',
			storeLabel: 'Pharmacy'
		};
	}
	if (isGroceryRetail(serviceSlugs)) {
		return {
			...DEFAULT_TERMINOLOGY,
			sectionLabel: 'Aisle / Category',
			storeLabel: 'Store'
		};
	}
	return DEFAULT_TERMINOLOGY;
}

/** A registration field whose visibility (not just requiredness) depends on the selected service(s). */
export interface DynamicFieldDef extends RegistrationFieldDef {
	visible: boolean;
}

function field(def: Omit<DynamicFieldDef, 'visible'> & { visible?: boolean }): DynamicFieldDef {
	return { visible: true, ...def };
}

export const SERVICE_OPTIONS: RegistrationFieldOption[] = [
	{ id: 'restaurant', labelEn: 'Restaurant', labelBn: '' },
	{ id: 'cloud_kitchen', labelEn: 'Cloud Kitchen', labelBn: '' },
	{ id: 'bakery', labelEn: 'Bakery', labelBn: '' },
	{ id: 'grocery', labelEn: 'Grocery', labelBn: '' },
	{ id: 'supermarket', labelEn: 'Supermarket', labelBn: '' },
	{ id: 'super_store', labelEn: 'Super Store', labelBn: '' },
	{ id: 'convenience_store', labelEn: 'Convenience Store', labelBn: '' },
	{ id: 'corner_shop', labelEn: 'Corner Shop', labelBn: '' },
	{ id: 'pound_store', labelEn: 'Pound Store', labelBn: '' },
	{ id: 'fashion', labelEn: 'Fashion', labelBn: '' },
	{ id: 'electronics', labelEn: 'Electronics', labelBn: '' },
	{ id: 'pharmacy', labelEn: 'Pharmacy', labelBn: '' }
];

/**
 * Store Setup schema. `service_ids` supports selecting more than one service at once (e.g. a
 * Superstore offering both Grocery and Pharmacy), and `cuisine_ids` is required/visible only
 * when a Food service is among them.
 */
export function getStoreFormSchema(serviceSlugs: string[], countryConfig: CountryConfig): DynamicFieldDef[] {
	const food = isFood(serviceSlugs);
	const pharmacy = isPharmacy(serviceSlugs);
	return [
		field({
			key: 'service_ids',
			type: 'multi-select',
			labelEn: 'Services Offered',
			labelBn: '',
			required: true,
			options: SERVICE_OPTIONS
		}),
		field({
			key: 'cuisine_ids',
			type: 'multi-select',
			labelEn: 'Cuisine Types',
			labelBn: '',
			required: food,
			visible: food
		}),
		field({
			key: 'drug_license_number',
			type: 'text',
			labelEn: 'Drug License Number',
			labelBn: '',
			required: pharmacy,
			visible: pharmacy
		}),
		field({
			key: 'postcode',
			type: 'text',
			labelEn: countryConfig.config?.postcode_label || 'Postcode',
			labelBn: '',
			required: !!countryConfig.config?.postcode_required,
			visible: true
		}),
		field({
			key: 'phone_code',
			type: 'text',
			labelEn: 'Phone Prefix',
			labelBn: '',
			placeholderEn: countryConfig.phone_code,
			required: false,
			visible: true
		})
	];
}

/**
 * Product Creation schema: toggles which fields apply per service. A store offering more than
 * one service (e.g. Grocery + Pharmacy) gets the union of each service's fields.
 */
export function getProductFormSchema(serviceSlugs: string[]): DynamicFieldDef[] {
	const food = isFood(serviceSlugs);
	const groceryRetail = isGroceryRetail(serviceSlugs);
	const pharmacy = isPharmacy(serviceSlugs);

	const fields: DynamicFieldDef[] = [
		field({ key: 'name', type: 'text', labelEn: 'Name', labelBn: '', required: true }),
		field({ key: 'price', type: 'number', labelEn: 'Price', labelBn: '', required: true }),
		field({ key: 'modifier_groups', type: 'multi-select', labelEn: 'Modifier Groups', labelBn: '', required: false })
	];

	if (food) {
		fields.push(
			field({ key: 'cuisine_ids', type: 'multi-select', labelEn: 'Cuisine Types', labelBn: '', required: false }),
			field({ key: 'spice_level', type: 'select', labelEn: 'Spice Level', labelBn: '', required: false }),
			field({ key: 'prep_time', type: 'number', labelEn: 'Prep Time (minutes)', labelBn: '', required: false }),
			field({ key: 'allergens', type: 'multi-select', labelEn: 'Allergens', labelBn: '', required: false }),
			field({ key: 'dietary_tags', type: 'multi-select', labelEn: 'Dietary Tags', labelBn: '', required: false })
		);
	}

	if (groceryRetail) {
		fields.push(
			field({ key: 'sku', type: 'text', labelEn: 'SKU', labelBn: '', required: false }),
			field({ key: 'barcode', type: 'text', labelEn: 'Barcode', labelBn: '', required: false }),
			field({ key: 'brand', type: 'text', labelEn: 'Brand', labelBn: '', required: false }),
			field({ key: 'weight_unit', type: 'select', labelEn: 'Weight Unit', labelBn: '', required: false }),
			field({ key: 'track_stock', type: 'toggle', labelEn: 'Track Stock', labelBn: '', required: false }),
			field({ key: 'stock_quantity', type: 'number', labelEn: 'Stock Quantity', labelBn: '', required: false })
		);
	}

	if (pharmacy) {
		fields.push(
			field({ key: 'generic_name', type: 'text', labelEn: 'Generic Name', labelBn: '', required: false }),
			field({ key: 'dosage', type: 'text', labelEn: 'Dosage', labelBn: '', required: false }),
			field({ key: 'requires_prescription', type: 'toggle', labelEn: 'Requires Prescription', labelBn: '', required: false }),
			field({ key: 'expiry_tracking', type: 'toggle', labelEn: 'Expiry Tracking', labelBn: '', required: false }),
			field({ key: 'manufacturer', type: 'text', labelEn: 'Manufacturer', labelBn: '', required: false }),
			field({ key: 'stock_quantity', type: 'number', labelEn: 'Stock Quantity', labelBn: '', required: false })
		);
	}

	return fields;
}

/** Default modifier-group templates offered when adding a product, per vertical. */
export interface ModifierOptionTemplate {
	name: string;
	priceDelta: number;
	isDefault?: boolean;
}
export interface ModifierGroupTemplate {
	name: string;
	isMandatory: boolean;
	selectionType: 'single' | 'multiple';
	minSelect: number;
	maxSelect: number;
	options: ModifierOptionTemplate[];
}

export function getDefaultModifierGroupTemplates(serviceSlugs: string[]): ModifierGroupTemplate[] {
	if (isFood(serviceSlugs)) {
		return [
			{
				name: 'Size / Base',
				isMandatory: true,
				selectionType: 'single',
				minSelect: 1,
				maxSelect: 1,
				options: [
					{ name: 'Regular', priceDelta: 0, isDefault: true },
					{ name: 'Large', priceDelta: 0 }
				]
			},
			{
				name: 'Toppings / Add-ons',
				isMandatory: false,
				selectionType: 'multiple',
				minSelect: 0,
				maxSelect: 5,
				options: []
			}
		];
	}
	if (isGroceryRetail(serviceSlugs)) {
		return [
			{
				name: 'Size',
				isMandatory: true,
				selectionType: 'single',
				minSelect: 1,
				maxSelect: 1,
				options: []
			},
			{
				name: 'Color',
				isMandatory: true,
				selectionType: 'single',
				minSelect: 1,
				maxSelect: 1,
				options: []
			}
		];
	}
	return [];
}
