import { api } from '$lib/api';
import type { ModifierGroup } from '$lib/components/shared/ModifierGroupEditor.svelte';
import type { SkuVariantRow } from '$lib/components/shared/SkuVariantEditor.svelte';
import {
	dateTimeLocalToIso,
	isoToDateTimeLocal,
	normalizeDiscountTiers,
	tiersMajorToMinor,
	tiersMinorToMajor,
	type ProductDiscountMode,
	type ProductDiscountTier,
	type ProductDiscountTierMajor
} from '$lib/utils/product-tiers';

export type DietaryType = 'NON_VEG' | 'VEG' | 'SPICY';

export const UNCATEGORIZED_ID = 'uncategorized';
export const NIL_UUID = '00000000-0000-0000-0000-000000000000';

export type CategoryPermissionMode = 'full_access' | 'subcategories_only' | 'read_only';

export interface MerchantCategoryPolicy {
	effective_mode: CategoryPermissionMode;
	source: 'global' | 'country' | 'merchant_override';
	note?: string;
	admin_root_protection?: 'lock_both' | 'lock_delete_only' | 'unlocked';
	protect_admin_roots: boolean;
	allow_reorder: boolean;
	allow_icon_upload: boolean;
	can_create_root: boolean;
	can_create_subcategory: boolean;
	can_edit_root: boolean;
	can_delete_root: boolean;
	can_edit_admin_roots?: boolean;
	can_delete_admin_roots?: boolean;
	root_categories_count: number;
	sub_categories_count: number;
}

export const DEFAULT_MERCHANT_CATEGORY_POLICY: MerchantCategoryPolicy = {
	effective_mode: 'full_access',
	source: 'global',
	admin_root_protection: 'lock_both',
	protect_admin_roots: true,
	allow_reorder: true,
	allow_icon_upload: true,
	can_create_root: true,
	can_create_subcategory: true,
	can_edit_root: true,
	can_delete_root: true,
	can_edit_admin_roots: false,
	can_delete_admin_roots: false,
	root_categories_count: 0,
	sub_categories_count: 0
};

interface RawProduct {
	id: string;
	merchant_id?: string;
	category_id?: string | null;
	name?: string;
	name_bn?: string;
	short_name?: string;
	description?: string;
	description_bn?: string;
	ai_description?: string;
	country_of_origin?: string;
	sku?: string;
	barcode?: string;
	brand?: string;
	brand_id?: string | null;
	price?: number;
	compare_at_price?: number | null;
	cost_price?: number | null;
	discount_mode?: string;
	discount_tiers?: ProductDiscountTier[] | string | null;
	discount_starts_at?: string | null;
	discount_ends_at?: string | null;
	discount_reason?: string;
	image_url?: string;
	image_urls?: string[];
	video_url?: string;
	reel_id?: string | null;
	stock_quantity?: number | null;
	prep_time_min?: number | null;
	dietary_tags?: string[];
	spice_level?: string;
	spicy_level?: string;
	unit?: string;
	unit_id?: string | null;
	unit_value?: number | null;
	allergens?: string[];
	vat_rate_override?: number | null;
	is_available?: boolean;
	modifier_groups?: Array<{
		id?: string;
		name: string;
		is_mandatory: boolean;
		selection_type: 'single' | 'multiple';
		min_select: number;
		max_select: number;
		options?: Array<{
			id?: string;
			name: string;
			price_delta: number;
			is_default: boolean;
			is_available: boolean;
		}>;
	}>;
	variants?: Array<{
		name: string;
		is_required: boolean;
		min_select?: number;
		max_select: number;
		options?: Array<{
			name: string;
			price_modifier: number;
			is_default?: boolean;
			is_available?: boolean;
		}>;
	}>;
	addons?: Array<{
		id?: string;
		name: string;
		image_url?: string;
		price: number;
		is_available?: boolean;
	}>;
	sku_variants?: Array<{
		id?: string;
		name: string;
		attributes?: Record<string, string>;
		sku?: string;
		barcode?: string;
		price?: number;
		stock_quantity?: number;
		is_available?: boolean;
	}>;
}

interface RawCategory {
	id?: string;
	category_id?: string;
	merchant_id?: string;
	restaurant_id?: string;
	parent_id?: string | null;
	name?: string;
	name_bn?: string;
	slug?: string;
	icon_url?: string;
	sort_order?: number;
	is_active?: boolean;
	created_by_role?: string;
	is_locked_by_admin?: boolean;
	master_category_id?: string | null;
	allow_merchant_subcategories?: boolean;
	meta_title?: string;
	meta_description?: string;
	meta_keywords?: string[];
	products?: RawProduct[];
	items?: RawProduct[];
}

export interface MenuItem {
	id: string;
	restaurant_id: string;
	category_id: string;
	category_name: string;
	name: string;
	name_bn: string;
	short_name?: string;
	description: string;
	ai_description?: string;
	spice_level?: string;
	unit?: string;
	unit_id?: string;
	unit_value?: number | null;
	allergens?: string[];
	image_url: string;
	image_urls?: string[];
	video_url?: string;
	reel_id?: string | null;
	base_price: number; // BDT
	compare_at_price: number | null; // BDT or null
	cost_price?: number | null;
	discount_mode?: ProductDiscountMode;
	discount_tiers?: ProductDiscountTier[];
	discount_starts_at?: string | null;
	discount_ends_at?: string | null;
	discount_reason: string;
	prep_time_min: number | null;
	country_of_origin?: string;
	sku?: string;
	barcode?: string;
	brand?: string;
	brand_id?: string | null;
	vat_rate_override?: number | null;
	stock_quantity: number | null;
	dietary_tags: string[];
	food_type: DietaryType;
	spicy_level: string;
	is_available: boolean;
	addons?: Array<{ id?: string; name: string; image_url?: string; price: number }>;
	modifier_groups?: ModifierGroup[];
	sku_variants?: SkuVariantRow[];
}

export interface MenuCategory {
	id: string;
	restaurant_id: string;
	parent_id?: string | null;
	name: string;
	name_bn: string;
	slug?: string;
	icon_url?: string;
	sort_order: number;
	is_active?: boolean;
	created_by_role?: string;
	is_locked_by_admin?: boolean;
	master_category_id?: string | null;
	allow_merchant_subcategories?: boolean;
	meta_title?: string;
	meta_description?: string;
	meta_keywords?: string[];
	children?: MenuCategory[];
	items: MenuItem[];
}

export interface CategoryTreeItem {
	id: string;
	merchant_id: string;
	parent_id?: string | null;
	name: string;
	name_bn?: string;
	slug?: string;
	icon_url?: string;
	sort_order: number;
	is_active: boolean;
	created_by_role?: string;
	is_locked_by_admin?: boolean;
	master_category_id?: string | null;
	allow_merchant_subcategories?: boolean;
	meta_title?: string;
	meta_description?: string;
	meta_keywords?: string[];
	children?: CategoryTreeItem[];
}

export function canMerchantEditCategory(
	cat: { parent_id?: string | null; created_by_role?: string; is_locked_by_admin?: boolean },
	policy: MerchantCategoryPolicy
): boolean {
	if (policy.effective_mode === 'read_only') return false;
	const prot = policy.admin_root_protection || (policy.protect_admin_roots ? 'lock_both' : 'unlocked');
	const isRoot = !cat.parent_id || cat.parent_id === NIL_UUID;
	const isAdminRoot = isRoot && (Boolean(cat.is_locked_by_admin) || (cat.created_by_role || '').toLowerCase() === 'admin');
	if (isAdminRoot || cat.is_locked_by_admin) return prot !== 'lock_both';
	if (isRoot && policy.effective_mode === 'subcategories_only') return prot !== 'lock_both';
	return true;
}

export function canMerchantDeleteCategory(
	cat: { parent_id?: string | null; created_by_role?: string; is_locked_by_admin?: boolean },
	policy: MerchantCategoryPolicy
): boolean {
	if (policy.effective_mode === 'read_only') return false;
	const prot = policy.admin_root_protection || (policy.protect_admin_roots ? 'lock_both' : 'unlocked');
	const isRoot = !cat.parent_id || cat.parent_id === NIL_UUID;
	const isAdminRoot = isRoot && (Boolean(cat.is_locked_by_admin) || (cat.created_by_role || '').toLowerCase() === 'admin');
	if (isAdminRoot || cat.is_locked_by_admin) return prot === 'unlocked';
	if (isRoot && policy.effective_mode === 'subcategories_only') return prot === 'unlocked';
	return true;
}

export function isMerchantCategoryProtected(
	cat: { parent_id?: string | null; created_by_role?: string; is_locked_by_admin?: boolean },
	policy: MerchantCategoryPolicy
): boolean {
	return !canMerchantEditCategory(cat, policy) && !canMerchantDeleteCategory(cat, policy);
}

export function findCategoryInTree(
	nodes: CategoryTreeItem[],
	targetId: string
): CategoryTreeItem | null {
	for (const node of nodes) {
		if (node.id === targetId) return node;
		if (node.children?.length) {
			const found = findCategoryInTree(node.children, targetId);
			if (found) return found;
		}
	}
	return null;
}

export interface ProductVariantOptionState {
	name: string;
	image_url?: string;
	price_modifier: number | '';
	is_default?: boolean;
}

export interface ProductVariantGroupState {
	name: string;
	is_required: boolean;
	max_select: number;
	options: ProductVariantOptionState[];
}

export interface ProductAddonState {
	name: string;
	image_url?: string;
	price: number | '';
}

export interface ProductFormState {
	name: string;
	name_bn: string;
	short_name?: string;
	description: string;
	ai_description?: string;
	spice_level?: string;
	unit?: string;
	unit_id?: string;
	unit_value?: number | '';
	allergens?: string[];
	price: number | '';
	compare_at_price: number | '';
	cost_price?: number | '';
	discount_mode?: ProductDiscountMode;
	discount_tiers?: ProductDiscountTierMajor[];
	discount_starts_at?: string;
	discount_ends_at?: string;
	discount_reason: string;
	category_id: string;
	image_url: string;
	image_urls?: string[];
	video_url?: string;
	reel_id?: string | null;
	prep_time_min: number | '';
	/** optional ISO country code of origin; empty = not set */
	country_of_origin: string;
	sku?: string;
	barcode?: string;
	brand?: string;
	brand_id?: string | null;
	stock_quantity: number | '';
	low_stock_threshold?: number | '';
	dietary_type: DietaryType;
	dietary_tags?: string[];
	variants?: ProductVariantGroupState[];
	addons?: ProductAddonState[];
	modifier_groups?: ModifierGroup[];
	sku_variants?: SkuVariantRow[];
	// Global shipping fields
	is_global_shippable: boolean;
	shipping_weight_gram: number | '';
	shipping_category: string;
	shelf_life_days: number | '';
	global_price: number | '';
	global_currency: string;
	/** Which service (by slug, e.g. "grocery"/"pharmacy") this product belongs to, for a
	 * multi-service Superstore. Empty/undefined = inherit the store's primary service. */
	service_slug?: string;
	/** Product-level VAT% override: null = inherit the store's VAT setting, 0 = exempt, otherwise a custom %. */
	vat_rate_override?: number | null;
	/** Whether the product is live/available for customers; false allows saving as a 0-price draft. */
	is_available?: boolean;
	slug?: string;
	meta_title?: string;
	meta_description?: string;
	meta_keywords?: string[];
}

export function detectDietaryType(tags: string[]): DietaryType {
	const lower = tags.map((t) => t.toLowerCase());
	if (lower.includes('veg') || lower.includes('vegetarian')) return 'VEG';
	if (lower.includes('spicy')) return 'SPICY';
	return 'NON_VEG';
}

export function dietaryTypeToTags(type: DietaryType): string[] {
	if (type === 'VEG') return ['veg'];
	if (type === 'SPICY') return ['spicy'];
	return ['non_veg'];
}

export function emptyProductForm(categoryId = ''): ProductFormState {
	return {
		name: '',
		name_bn: '',
		short_name: '',
		description: '',
		ai_description: '',
		spice_level: '',
		unit: '',
		allergens: [],
		price: '',
		compare_at_price: '',
		discount_mode: 'none',
		discount_tiers: [],
		discount_starts_at: '',
		discount_ends_at: '',
		discount_reason: '',
		category_id: categoryId && categoryId !== UNCATEGORIZED_ID ? categoryId : '',
		image_url: '',
		image_urls: [],
		video_url: '',
		reel_id: null,
		prep_time_min: 20,
		country_of_origin: '',
		sku: '',
		barcode: '',
		brand: '',
		brand_id: null,
		stock_quantity: 50,
		dietary_type: 'NON_VEG',
		addons: [],
		modifier_groups: [],
		sku_variants: [],
		is_global_shippable: false,
		shipping_weight_gram: '',
		shipping_category: 'dry',
		shelf_life_days: '',
		global_price: '',
		global_currency: 'USD',
		vat_rate_override: null,
		is_available: true
	};
}

export function productToForm(item: MenuItem): ProductFormState {
	return {
		name: item.name,
		name_bn: item.name_bn || '',
		short_name: item.short_name || '',
		description: item.description || '',
		ai_description: item.ai_description || '',
		spice_level: item.spice_level || item.spicy_level || '',
		unit: item.unit || '',
		unit_id: item.unit_id || '',
		unit_value: item.unit_value ?? '',
		allergens: Array.isArray(item.allergens) ? [...item.allergens] : [],
		price: item.base_price,
		compare_at_price: item.compare_at_price ?? '',
		cost_price: item.cost_price != null && item.cost_price > 0 ? item.cost_price : '',
		discount_mode:
			item.discount_mode ||
			(item.compare_at_price != null && item.compare_at_price > item.base_price ? 'single' : 'none'),
		discount_tiers: tiersMinorToMajor(
			item.discount_mode || 'none',
			normalizeDiscountTiers(item.discount_mode, item.discount_tiers).tiers
		),
		discount_starts_at: isoToDateTimeLocal(item.discount_starts_at),
		discount_ends_at: isoToDateTimeLocal(item.discount_ends_at),
		discount_reason: item.discount_reason || '',
		category_id: item.category_id && item.category_id !== UNCATEGORIZED_ID ? item.category_id : '',
		image_url: item.image_url || (item.image_urls?.[0] ?? ''),
		image_urls:
			Array.isArray(item.image_urls) && item.image_urls.length > 0
				? [...item.image_urls]
				: item.image_url
					? [item.image_url]
					: [],
		video_url: item.video_url || '',
		reel_id: item.reel_id ?? null,
		prep_time_min: item.prep_time_min !== null ? item.prep_time_min : '',
		country_of_origin: item.country_of_origin || '',
		sku: item.sku || '',
		barcode: item.barcode || '',
		brand: item.brand || '',
		brand_id: item.brand_id ?? null,
		stock_quantity: item.stock_quantity !== null ? item.stock_quantity : '',
		dietary_type: item.food_type,
		addons: Array.isArray(item.addons)
			? item.addons.map((a) => ({
					name: a.name,
					image_url: a.image_url || '',
					price: a.price
				}))
			: [],
		modifier_groups: Array.isArray(item.modifier_groups)
			? item.modifier_groups.map((g) => ({
					...g,
					options: (g.options || []).map((o) => ({ ...o }))
				}))
			: [],
		sku_variants: Array.isArray(item.sku_variants)
			? item.sku_variants.map((v) => ({ ...v }))
			: [],
		is_global_shippable: (item as any).is_global_shippable ?? false,
		shipping_weight_gram: (item as any).shipping_weight_gram ?? '',
		shipping_category: (item as any).shipping_category || 'dry',
		shelf_life_days: (item as any).shelf_life_days ?? '',
		global_price: (item as any).global_price ? Math.round(Number((item as any).global_price) / 100) : '',
		global_currency: (item as any).global_currency || 'USD',
		// Left unset on edit (rather than guessed) so an untouched selector never overwrites
		// whatever service this product is already assigned to server-side.
		service_slug: '',
		vat_rate_override: item.vat_rate_override ?? null,
		is_available: item.is_available ?? true,
		slug: (item as any).slug || '',
		meta_title: (item as any).meta_title || '',
		meta_description: (item as any).meta_description || '',
		meta_keywords: Array.isArray((item as any).meta_keywords) ? [...(item as any).meta_keywords] : []
	};
}

export type PayloadResult =
	| { ok: true; payload: Record<string, unknown> }
	| { ok: false; error: string };

/** Validates the product form and builds the API payload (prices are sent in BDT, as before). */
export function buildProductPayload(form: ProductFormState): PayloadResult {
	if (!form.name.trim()) {
		return { ok: false, error: 'Please enter a product name' };
	}
	const rawPrice = form.price === '' || form.price === null || form.price === undefined ? 0 : Number(form.price);
	if (!Number.isFinite(rawPrice) || rawPrice < 0) {
		return { ok: false, error: 'Price must be 0 or greater' };
	}
	if (form.is_available !== false && rawPrice <= 0) {
		return {
			ok: false,
			error: 'Selling price must be greater than 0 for an available product (or mark it Unavailable/Draft to save at 0).'
		};
	}
	const priceVal = rawPrice;

	const payload: Record<string, unknown> = {
		name: form.name.trim(),
		name_bn: form.name_bn.trim() || form.name.trim(),
		short_name: (form.short_name || '').trim(),
		description: form.description.trim(),
		ai_description: (form.ai_description || '').trim(),
		spice_level: (form.spice_level || '').trim(),
		unit: (form.unit || '').trim(),
		...(form.unit_id ? { unit_id: form.unit_id } : {}),
		...(form.unit_value !== '' && form.unit_value !== null && form.unit_value !== undefined && Number(form.unit_value) > 0
			? { unit_value: Number(form.unit_value) }
			: {}),
		allergens: Array.isArray(form.allergens) ? form.allergens : [],
		price: priceVal,
		...(() => {
			const cleanImages = Array.from(
				new Set(
					(Array.isArray(form.image_urls) && form.image_urls.length > 0
						? form.image_urls
						: form.image_url.trim()
							? [form.image_url.trim()]
							: []
					)
						.map((u) => String(u || '').trim())
						.filter(Boolean)
				)
			);
			return {
				image_url: cleanImages[0] ?? '',
				image_urls: cleanImages,
		video_url: (form.video_url || '').trim(),
		reel_id: form.reel_id || null
			};
		})(),
		dietary_tags: dietaryTypeToTags(form.dietary_type),
		...(form.is_available !== undefined ? { is_available: form.is_available } : {})
	};

	if (form.cost_price !== '' && form.cost_price !== null && form.cost_price !== undefined) {
		const cpVal = Number(form.cost_price);
		if (Number.isFinite(cpVal) && cpVal >= 0) {
			payload.cost_price = cpVal;
		}
	}

	if (form.category_id && form.category_id !== UNCATEGORIZED_ID) {
		payload.category_id = form.category_id;
	}

	if (form.service_slug) {
		payload.service_slug = form.service_slug;
	}

	if (form.compare_at_price !== '' && form.compare_at_price !== null) {
		const cmpVal = Number(form.compare_at_price);
		payload.compare_at_price = Number.isFinite(cmpVal) && cmpVal > 0 ? cmpVal : 0;
	} else {
		payload.compare_at_price = 0;
	}
	payload.discount_reason = form.discount_reason.trim();
	const dMode: ProductDiscountMode = form.discount_mode || 'none';
	payload.discount_mode = dMode;
	payload.discount_tiers = tiersMajorToMinor(dMode, form.discount_tiers || []);
	payload.discount_starts_at = dateTimeLocalToIso(form.discount_starts_at);
	payload.discount_ends_at = dateTimeLocalToIso(form.discount_ends_at);

	if (form.prep_time_min !== '' && form.prep_time_min !== null) {
		const prepVal = Number(form.prep_time_min);
		if (Number.isFinite(prepVal) && prepVal >= 0) {
			payload.prep_time_min = Math.round(prepVal);
		}
	}

	// optional; an empty string clears a previously set origin
	payload.country_of_origin = (form.country_of_origin || '').trim().toUpperCase();
	if (form.sku !== undefined) payload.sku = (form.sku || '').trim();
	if (form.barcode !== undefined) payload.barcode = (form.barcode || '').trim();
	if (form.brand !== undefined) payload.brand = (form.brand || '').trim();
	if (form.brand_id) payload.brand_id = form.brand_id;
	if (form.slug !== undefined) payload.slug = (form.slug || '').trim();
	if (form.meta_title !== undefined) payload.meta_title = (form.meta_title || '').trim();
	if (form.meta_description !== undefined) payload.meta_description = (form.meta_description || '').trim();
	if (Array.isArray(form.meta_keywords)) payload.meta_keywords = form.meta_keywords;

	// null = inherit the store's VAT setting, 0 = exempt (explicit), otherwise the custom %.
	payload.vat_rate_override =
		form.vat_rate_override === null || form.vat_rate_override === undefined
			? null
			: Number(form.vat_rate_override);

	if (form.stock_quantity !== '' && form.stock_quantity !== null) {
		const stockVal = Number(form.stock_quantity);
		if (Number.isFinite(stockVal) && stockVal >= 0) {
			payload.stock_quantity = Math.round(stockVal);
		}
	}

	if (form.low_stock_threshold !== '' && form.low_stock_threshold !== null && form.low_stock_threshold !== undefined) {
		const minStockVal = Number(form.low_stock_threshold);
		if (Number.isFinite(minStockVal) && minStockVal >= 0) {
			payload.low_stock_threshold = Math.round(minStockVal);
		}
	}

	if (Array.isArray(form.modifier_groups)) {
		const cleanGroups = form.modifier_groups
			.filter((g) => g.name.trim().length > 0)
			.map((g) => {
				const selType = g.selection_type === 'multiple' ? 'multiple' : 'single';
				const maxSel = selType === 'single' ? 1 : Math.max(1, Number(g.max_select) || 1);
				const minSel =
					selType === 'single'
						? g.is_mandatory
							? 1
							: 0
						: Math.min(maxSel, Math.max(g.is_mandatory ? 1 : 0, Number(g.min_select) || 0));
				return {
					name: g.name.trim(),
					is_mandatory: !!g.is_mandatory,
					selection_type: selType,
					min_select: minSel,
					max_select: maxSel,
					options: (g.options || [])
						.filter((o) => o.name.trim().length > 0)
						.map((o) => ({
							name: o.name.trim(),
							price_delta: Math.round((Number(o.price_delta) || 0) * 100),
							is_default: !!o.is_default,
							is_available: o.is_available !== false
						}))
				};
			});
		payload.modifier_groups = cleanGroups;
		// Mirror into legacy variants so older clients/consumers stay in sync
		payload.variants = cleanGroups.map((g) => ({
			name: g.name,
			is_required: g.is_mandatory,
			min_select: g.min_select,
			max_select: g.max_select,
			options: g.options.map((o) => ({
				name: o.name,
				price_modifier: Number((o.price_delta / 100).toFixed(2)),
				is_default: o.is_default
			}))
		}));
	} else if (Array.isArray(form.variants)) {
		payload.variants = form.variants
			.filter((v) => v.name.trim().length > 0)
			.map((v) => ({
				name: v.name.trim(),
				is_required: !!v.is_required,
				min_select: v.is_required ? 1 : 0,
				max_select: Math.max(1, Number(v.max_select) || 1),
				options: (v.options || [])
					.filter((o) => o.name.trim().length > 0)
					.map((o) => ({
						name: o.name.trim(),
						image_url: o.image_url?.trim() || '',
						price_modifier: Number(o.price_modifier) || 0,
						is_default: !!o.is_default
					}))
			}));
	}

	if (Array.isArray(form.addons)) {
		payload.addons = form.addons
			.filter((a) => a.name.trim().length > 0)
			.map((a) => ({
				name: a.name.trim(),
				image_url: a.image_url?.trim() || '',
				price: Number(a.price) || 0
			}));
	}

	if (Array.isArray(form.sku_variants)) {
		payload.sku_variants = form.sku_variants
			.filter((v) => v.name.trim().length > 0)
			.map((v, idx) => ({
				id: v.id || undefined,
				name: v.name.trim(),
				attributes: {
					...(v.size?.trim() ? { size: v.size.trim() } : {}),
					...(v.color?.trim() ? { color: v.color.trim() } : {}),
					...(v.pack?.trim() ? { pack: v.pack.trim() } : {})
				},
				sku: v.sku.trim(),
				barcode: v.barcode.trim(),
				price: Number(v.price) || 0,
				stock_quantity: Math.max(0, Number(v.stock_quantity) || 0),
				is_available: v.is_available !== false,
				sort_order: idx
			}));
	}

	// Global shipping fields
	payload.is_global_shippable = !!form.is_global_shippable;
	if (form.is_global_shippable) {
		payload.shipping_category = form.shipping_category || 'dry';
		payload.global_currency = form.global_currency || 'USD';

		if (form.shipping_weight_gram !== '' && form.shipping_weight_gram !== null) {
			const wVal = Number(form.shipping_weight_gram);
			if (Number.isFinite(wVal) && wVal > 0) payload.shipping_weight_gram = Math.round(wVal);
		}
		if (form.shelf_life_days !== '' && form.shelf_life_days !== null) {
			const slVal = Number(form.shelf_life_days);
			if (Number.isFinite(slVal) && slVal > 0) payload.shelf_life_days = Math.round(slVal);
		}
		if (form.global_price !== '' && form.global_price !== null) {
			const gpVal = Number(form.global_price);
			if (Number.isFinite(gpVal) && gpVal > 0) payload.global_price = gpVal;
		}
	}

	return { ok: true, payload };
}

export async function fetchMerchantId(): Promise<string | null> {
	try {
		const res = await api.get<{ id: string }>('/restaurants/my');
		if (res.success && res.data) return res.data.id;
	} catch (e) {
		console.warn('Failed to fetch merchant profile', e);
	}
	return null;
}

/** Loads the merchant's whole menu. Returns null when the request fails. */
export async function fetchMenu(merchantId: string | null = null): Promise<MenuCategory[] | null> {
	try {
		const res = await api.get<RawCategory[]>('/restaurants/my/menu');
		if (!res.success || !Array.isArray(res.data)) return null;

		return res.data.map((cat) => {
			const rawCatId = cat.id || cat.category_id || '';
			const catId = !rawCatId || rawCatId === NIL_UUID ? UNCATEGORIZED_ID : rawCatId;
			const catName =
				cat.name ||
				cat.name_bn ||
				(catId === UNCATEGORIZED_ID ? 'Uncategorized Items' : 'Menu Category');
			const rawProducts = cat.products || cat.items || [];

			return {
				id: catId,
				restaurant_id: cat.merchant_id || cat.restaurant_id || merchantId || '',
				parent_id: cat.parent_id ?? null,
				name: catName,
				name_bn: cat.name_bn || '',
				slug: cat.slug,
				icon_url: cat.icon_url || '',
				sort_order: cat.sort_order ?? 0,
				is_active: cat.is_active ?? true,
				created_by_role: cat.created_by_role,
				is_locked_by_admin: cat.is_locked_by_admin ?? false,
				meta_title: cat.meta_title || '',
				meta_description: cat.meta_description || '',
				meta_keywords: Array.isArray(cat.meta_keywords) ? [...cat.meta_keywords] : [],
				items: rawProducts.map((p): MenuItem => {
					const tags = Array.isArray(p.dietary_tags) ? p.dietary_tags.map((t) => String(t)) : [];
					const foodType = detectDietaryType(tags);
					const compareAtPaisa = p.compare_at_price;
					const compareAtBdt =
						compareAtPaisa != null && Number(compareAtPaisa) > 0
							? Number((Number(compareAtPaisa) / 100).toFixed(2))
							: null;
					const costPricePaisa = p.cost_price;
					const costPriceBdt =
						costPricePaisa != null && Number(costPricePaisa) > 0
							? Number((Number(costPricePaisa) / 100).toFixed(2))
							: null;
					const resolvedSpiceLevel = p.spice_level || p.spicy_level || '';
					return {
						id: p.id,
						restaurant_id: p.merchant_id || merchantId || '',
						category_id: p.category_id || catId,
						category_name: catId === UNCATEGORIZED_ID ? '' : catName,
						name: p.name || p.name_bn || '',
						name_bn: p.name_bn || '',
						short_name: p.short_name || '',
						description: p.description_bn || p.description || '',
						ai_description: p.ai_description || '',
						spice_level: resolvedSpiceLevel,
						unit: p.unit || '',
						unit_id: p.unit_id || '',
						unit_value: p.unit_value != null ? Number(p.unit_value) : null,
						allergens: Array.isArray(p.allergens) ? p.allergens.map((a) => String(a)) : [],
						image_url:
							p.image_url ||
							(Array.isArray(p.image_urls) && p.image_urls.length > 0 ? p.image_urls[0] : '') ||
							'',
						image_urls:
							Array.isArray(p.image_urls) && p.image_urls.length > 0
								? p.image_urls.map((u) => String(u || '').trim()).filter(Boolean)
								: p.image_url
									? [p.image_url]
									: [],
						video_url: typeof p.video_url === 'string' ? p.video_url : '',
						reel_id: p.reel_id ? String(p.reel_id) : null,
						base_price: Number((Number(p.price || 0) / 100).toFixed(2)),
						compare_at_price: compareAtBdt,
						cost_price: costPriceBdt,
						discount_mode: (p.discount_mode as ProductDiscountMode) || undefined,
						discount_tiers: normalizeDiscountTiers(p.discount_mode, p.discount_tiers).tiers,
						discount_starts_at: p.discount_starts_at || null,
						discount_ends_at: p.discount_ends_at || null,
						discount_reason: p.discount_reason || '',
						prep_time_min: p.prep_time_min != null ? Number(p.prep_time_min) : null,
						country_of_origin: p.country_of_origin || '',
						sku: p.sku || '',
						barcode: p.barcode || '',
						brand: p.brand || '',
						brand_id: p.brand_id ?? null,
						vat_rate_override: p.vat_rate_override ?? null,
						stock_quantity: p.stock_quantity != null ? Number(p.stock_quantity) : null,
						dietary_tags: tags,
						food_type: foodType,
						spicy_level: resolvedSpiceLevel || (foodType === 'SPICY' ? 'SPICY' : ''),
						is_available: p.is_available ?? true,
						addons: Array.isArray(p.addons)
							? p.addons.map((a) => ({
									id: a.id,
									name: a.name || '',
									image_url: a.image_url || '',
									price: Number(((a.price || 0) / 100).toFixed(2))
								}))
							: [],
						sku_variants: Array.isArray(p.sku_variants)
							? p.sku_variants.map((sv) => ({
									id: sv.id,
									name: sv.name || '',
									size: sv.attributes?.size || '',
									color: sv.attributes?.color || '',
									pack: sv.attributes?.pack || '',
									sku: sv.sku || '',
									barcode: sv.barcode || '',
									price: Number(((sv.price || 0) / 100).toFixed(2)),
									stock_quantity: sv.stock_quantity ?? 0,
									is_available: sv.is_available !== false
								}))
							: [],
						modifier_groups:
							Array.isArray(p.modifier_groups) && p.modifier_groups.length > 0
								? p.modifier_groups.map((g) => ({
										id: g.id,
										name: g.name || '',
										is_mandatory: Boolean(g.is_mandatory),
										selection_type: g.selection_type === 'multiple' ? 'multiple' : 'single',
										min_select: g.min_select ?? 0,
										max_select: g.max_select ?? 1,
										options: (g.options || []).map((o) => ({
											id: o.id,
											name: o.name || '',
											price_delta: Number(((o.price_delta || 0) / 100).toFixed(2)),
											is_default: Boolean(o.is_default),
											is_available: o.is_available !== false
										}))
									}))
								: Array.isArray(p.variants) && p.variants.length > 0
									? p.variants.map((v) => ({
											name: v.name || '',
											is_mandatory: Boolean(v.is_required),
											selection_type: (v.max_select ?? 1) > 1 ? 'multiple' : 'single',
											min_select: v.min_select ?? (v.is_required ? 1 : 0),
											max_select: Math.max(1, v.max_select ?? 1),
											options: (v.options || []).map((o) => ({
												name: o.name || '',
												price_delta: Number(((o.price_modifier || 0) / 100).toFixed(2)),
												is_default: Boolean(o.is_default),
												is_available: o.is_available !== false
											}))
										}))
									: []
					};
				})
			};
		});
	} catch {
		return null;
	}
}

export async function fetchCategoryTree(vertical?: string): Promise<CategoryTreeItem[] | null> {
	try {
		const qs = vertical && vertical.trim() ? `?vertical=${encodeURIComponent(vertical.trim())}` : '';
		const res = await api.get<CategoryTreeItem[]>(`/restaurants/my/categories/tree${qs}`);
		if (!res.success || !Array.isArray(res.data)) return null;
		return res.data;
	} catch {
		return null;
	}
}

export async function fetchCategoryPolicy(): Promise<MerchantCategoryPolicy> {
	try {
		const res = await api.get<MerchantCategoryPolicy>('/restaurants/my/category-policy');
		if (res.success && res.data) {
			return res.data;
		}
	} catch {
		// fall back to full_access if endpoint unreachable
	}
	return { ...DEFAULT_MERCHANT_CATEGORY_POLICY };
}
