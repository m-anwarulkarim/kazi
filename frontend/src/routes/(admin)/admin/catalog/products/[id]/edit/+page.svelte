<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { country } from '$lib/stores/country.svelte';
	import SpiceLevelBadge from '$lib/components/shared/SpiceLevelBadge.svelte';
	import ModifierGroupEditor, { type ModifierGroup } from '$lib/components/shared/ModifierGroupEditor.svelte';
	import SkuVariantEditor, { type SkuVariantRow } from '$lib/components/shared/SkuVariantEditor.svelte';
	import CategoryTreePicker from '$lib/components/shared/CategoryTreePicker.svelte';
	import BrandPicker from '$lib/components/shared/BrandPicker.svelte';
	import AiCatalogAssistButton from '$lib/components/shared/AiCatalogAssistButton.svelte';
	import ProductPricingSection from '$lib/components/shared/ProductPricingSection.svelte';
	import { formatCurrency } from '$lib/utils/formatters';
	import { fieldErrorClass, mapApiErrorToField, scrollToFirstError, type FieldErrors } from '$lib/utils/form-errors';
	import { getProductFormSchema } from '$lib/config/vertical-form-schemas';
	import { mediaUrl } from '$lib/utils/media-url';
	import { buildTree, pathLabels } from '$lib/utils/category-tree';
	import * as Select from '$lib/components/ui/select/index.js';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Textarea } from '$lib/components/ui/textarea/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import { toast } from 'svelte-sonner';
	import {
		ArrowLeft,
		Package,
		Save,
		Upload,
		ImagePlus,
		X,
		Plus,
		Trash2,
		Star,
		Globe,
		Layers,
		Tags,
		Loader2,
		Sparkles,
		ShieldAlert,
		SlidersHorizontal
	} from 'lucide-svelte';

	interface StoreItem {
		id: string;
		business_name: string;
		business_type?: string;
		service_slugs?: string[];
	}

	interface CategoryItem {
		id: string;
		parent_id?: string | null;
		name: string;
		name_bn?: string;
		merchant_id?: string;
		sort_order?: number;
	}

	interface VariantOptionForm {
		name: string;
		name_bn: string;
		price_modifier: number;
		is_default: boolean;
		is_available: boolean;
	}

	interface VariantForm {
		name: string;
		name_bn: string;
		is_required: boolean;
		min_select: number;
		max_select: number;
		options: VariantOptionForm[];
	}

	interface AddonForm {
		name: string;
		name_bn: string;
		price: number;
		is_available: boolean;
	}

	interface ProductData {
		id: string;
		merchant_id: string;
		category_id?: string;
		name: string;
		name_bn?: string;
		short_name?: string;
		spice_level?: string;
		ai_description?: string;
		unit?: string;
		unit_value?: number;
		description?: string;
		description_bn?: string;
		sku?: string;
		price: number;
		compare_at_price?: number;
		discount_reason?: string;
		cost_price?: number;
		currency?: string;
		image_urls?: string[];
		stock_quantity?: number;
		track_stock: boolean;
		is_available: boolean;
		is_featured?: boolean;
		prep_time_min?: number;
		dietary_tags?: string[];
		allergens?: string[];
		sort_order?: number;
		is_global_shippable?: boolean;
		shipping_weight_gram?: number;
		shipping_category?: string;
		shelf_life_days?: number;
		country_of_origin?: string;
		global_price?: number;
		global_currency?: string;
		variants?: Array<{
			name: string;
			name_bn?: string;
			is_required: boolean;
			min_select: number;
			max_select: number;
			options?: Array<{
				name: string;
				name_bn?: string;
				price_modifier: number;
				is_default: boolean;
				is_available: boolean;
			}>;
		}>;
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
		addons?: Array<{
			name: string;
			name_bn?: string;
			price: number;
			is_available: boolean;
		}>;
	}

	const DIETARY_OPTIONS = ['HALAL', 'VEG', 'VEGAN', 'SPICY', 'GLUTEN_FREE', 'ORGANIC', 'SUGAR_FREE'];
	const ALLERGEN_OPTIONS = ['PEANUTS', 'DAIRY', 'EGGS', 'WHEAT', 'SOY', 'SHELLFISH', 'TREE_NUTS'];
	const CURRENCIES = ['BDT', 'USD', 'GBP', 'EUR', 'AED', 'SAR'];
	const SHIPPING_CATS = ['ambient', 'dry', 'frozen', 'fragile'];

	let isBn = $derived(i18n.isBangla);

	let productId = $derived(page.params.id);
	let loading = $state(true);
	let saving = $state(false);
	let uploadingImage = $state(false);

	let stores = $state<StoreItem[]>([]);
	let categories = $state<CategoryItem[]>([]);
	let allCuisines = $state<{ id: string; name: string; name_bn?: string }[]>([]);
	let selectedCuisineIds = $state<string[]>([]);

	// Core form fields
	let name = $state('');
	let nameBn = $state('');
	let shortName = $state('');
	let spiceLevel = $state('');
	let showValidation = $state(false);
	let fieldErrors = $state<FieldErrors>({});
	let aiDescription = $state('');
	let unit = $state('');
	let unitValue = $state<number>(0);
	let unitGroups = $state<Array<{ id: string; name: string; name_bn?: string; units: Array<{ id: string; code: string; label: string; label_bn?: string }> }>>([]);
	let refiningAI = $state(false);
	let merchantId = $state('');
	let categoryId = $state('');
	let selectedCategoryIds = $state<string[]>([]);
	let description = $state('');
	let descriptionBn = $state('');
	let imageUrls = $state<string[]>([]);
	let newImageUrlInput = $state('');

	// Pricing & Stock
	let currency = $state(country.currencyCode);
	let basePrice = $state<number>(0);
	let compareAtPrice = $state<number>(0);
	let discountReason = $state('');
	let costPrice = $state<number>(0);
	let sku = $state('');
	let barcode = $state('');
	let brand = $state('');
	let brandId = $state<string | null>(null);
	let stockQuantity = $state<number>(50);
	let trackStock = $state(false);
	let isAvailable = $state(true);
	let isFeatured = $state(false);
	let prepTimeMin = $state<number>(20);
	let sortOrder = $state<number>(0);

	// Tags & Allergens
	let dietaryTags = $state<string[]>([]);
	let allergens = $state<string[]>([]);

	// Global Shipping
	let isGlobalShippable = $state(false);
	let globalPrice = $state<number>(0);
	let globalCurrency = $state('USD');
	let shippingCategory = $state('ambient');
	let countryOfOrigin = $state(country.code);
	let shippingWeightGram = $state<number>(0);
	let shelfLifeDays = $state<number>(0);

	// Variants, Modifiers & Add-ons
	let variants = $state<VariantForm[]>([]);
	let modifierGroups = $state<ModifierGroup[]>([]);
	let skuVariants = $state<SkuVariantRow[]>([]);
	let addons = $state<AddonForm[]>([]);

	let fileInput = $state<HTMLInputElement | null>(null);

	// Multi-level hierarchical category options for the selected merchant
	let categoryOptions = $derived.by(() => {
		const scoped = merchantId
			? categories.filter((c) => !c.merchant_id || c.merchant_id === merchantId)
			: categories;
		const tree = buildTree(scoped as any);
		const labels = pathLabels(tree, (n: any) => (isBn ? n.name_bn || n.name : n.name));
		return Array.from(labels.entries()).map(([id, label]) => ({ id, label }));
	});

	let discountPct = $derived(
		compareAtPrice > basePrice && compareAtPrice > 0
			? Math.round(((compareAtPrice - basePrice) / compareAtPrice) * 100)
			: 0
	);

	let profitMarginPct = $derived(
		costPrice > 0 && basePrice > 0 ? Math.round(((basePrice - costPrice) / basePrice) * 100) : 0
	);

	let showFoodFields = $derived.by(() => {
		const store = stores.find((s) => s.id === merchantId);
		const slugs = store?.service_slugs?.length
			? store.service_slugs
			: store?.business_type
				? [store.business_type]
				: [];
		if (slugs.length === 0) return true;
		return getProductFormSchema(slugs).some(
			(f) => f.key === 'dietary_tags' || f.key === 'spice_level' || f.key === 'cuisine_ids'
		);
	});

	function toggleTag(list: string[], val: string): string[] {
		return list.includes(val) ? list.filter((x) => x !== val) : [...list, val];
	}

	function setPrimaryImage(idx: number) {
		if (idx <= 0 || idx >= imageUrls.length) return;
		const copy = [...imageUrls];
		const [picked] = copy.splice(idx, 1);
		imageUrls = [picked, ...copy];
	}

	function removeImage(idx: number) {
		imageUrls = imageUrls.filter((_, i) => i !== idx);
	}

	function addImageByUrl() {
		const u = newImageUrlInput.trim();
		if (!u) return;
		if (!imageUrls.includes(u)) {
			imageUrls = [...imageUrls, u];
		}
		newImageUrlInput = '';
	}

	async function handleImageUpload(e: Event) {
		const target = e.target as HTMLInputElement;
		const files = target.files;
		if (!files || files.length === 0) return;
		uploadingImage = true;
		try {
			for (const file of Array.from(files)) {
				const form = new FormData();
				form.append('file', file);
				const res = await api.upload<{ url: string }>('/upload/image?folder=products', form);
				if (res.success && res.data?.url) {
					imageUrls = [...imageUrls, res.data.url];
				}
			}
			toast.success('Image(s) uploaded');
		} catch {
			toast.error('Image upload failed');
		} finally {
			uploadingImage = false;
			target.value = '';
		}
	}

	function addVariantGroup() {
		variants = [
			...variants,
			{
				name: '',
				name_bn: '',
				is_required: false,
				min_select: 0,
				max_select: 1,
				options: [{ name: '', name_bn: '', price_modifier: 0, is_default: false, is_available: true }]
			}
		];
	}

	function addVariantOption(vIdx: number) {
		variants = variants.map((v, i) =>
			i === vIdx
				? {
						...v,
						options: [
							...v.options,
							{ name: '', name_bn: '', price_modifier: 0, is_default: false, is_available: true }
						]
					}
				: v
		);
	}

	function removeVariantOption(vIdx: number, oIdx: number) {
		variants = variants.map((v, i) =>
			i === vIdx ? { ...v, options: v.options.filter((_, j) => j !== oIdx) } : v
		);
	}

	function addAddonRow() {
		addons = [...addons, { name: '', name_bn: '', price: 0, is_available: true }];
	}

	async function loadProduct() {
		loading = true;
		try {
			const [prodRes, storeRes, catRes, cuiRes, prodCuiRes] = await Promise.all([
				api.get<ProductData>(`/admin/catalog/products/${productId}`),
				api.get<StoreItem[]>('/admin/stores'),
				api.get<CategoryItem[]>('/admin/catalog/categories'),
				api.get<{ id: string; name: string; name_bn?: string }[]>('/admin/cuisines'),
				api.get<{ cuisine_ids: string[] }>(`/admin/catalog/products/${productId}/cuisines`)
			]);

			if (storeRes.success && Array.isArray(storeRes.data)) stores = storeRes.data;
			if (catRes.success && Array.isArray(catRes.data)) categories = catRes.data;
			if (cuiRes.success && Array.isArray(cuiRes.data)) allCuisines = cuiRes.data;
			api.get<any[]>('/catalog/unit-groups').then((uRes) => {
				if (uRes.success && Array.isArray(uRes.data)) unitGroups = uRes.data;
			}).catch(() => {});
			if (prodCuiRes.success && Array.isArray(prodCuiRes.data?.cuisine_ids)) {
				const validCuisineSet = new Set(allCuisines.map((c) => c.id));
				selectedCuisineIds =
					validCuisineSet.size > 0
						? prodCuiRes.data.cuisine_ids.filter((id) => validCuisineSet.has(id))
						: prodCuiRes.data.cuisine_ids;
			}

			if (prodRes.success && prodRes.data) {
				const p = prodRes.data;
				name = p.name || '';
				nameBn = p.name_bn || '';
				shortName = p.short_name || '';
				spiceLevel = p.spice_level || '';
				aiDescription = p.ai_description || '';
				unit = p.unit || '';
				unitValue = p.unit_value ?? 0;
				merchantId = p.merchant_id || stores[0]?.id || '';
				categoryId = p.category_id || '';
				const rawCatIds = (p as { category_ids?: string[] }).category_ids;
				selectedCategoryIds = Array.isArray(rawCatIds) && rawCatIds.length > 0
					? [...rawCatIds]
					: p.category_id
						? [p.category_id]
						: [];
				description = p.description || '';
				descriptionBn = p.description_bn || '';
				imageUrls = Array.isArray(p.image_urls) ? [...p.image_urls] : [];
				currency = (p.currency || 'BDT').toUpperCase();
				basePrice = Number(((p.price || 0) / 100).toFixed(2));
				compareAtPrice = p.compare_at_price ? Number((p.compare_at_price / 100).toFixed(2)) : 0;
				discountReason = p.discount_reason || '';
				costPrice = p.cost_price ? Number((p.cost_price / 100).toFixed(2)) : 0;
				sku = p.sku || '';
				barcode = (p as { barcode?: string }).barcode || '';
				brand = (p as { brand?: string }).brand || '';
				brandId = (p as { brand_id?: string | null }).brand_id ?? null;
				stockQuantity = p.stock_quantity ?? 50;
				trackStock = Boolean(p.track_stock);
				isAvailable = Boolean(p.is_available);
				isFeatured = Boolean(p.is_featured);
				prepTimeMin = p.prep_time_min ?? 20;
				sortOrder = p.sort_order ?? 0;
				dietaryTags = Array.isArray(p.dietary_tags) ? [...p.dietary_tags] : [];
				allergens = Array.isArray(p.allergens) ? [...p.allergens] : [];

				isGlobalShippable = Boolean(p.is_global_shippable);
				globalPrice = p.global_price ? Number((p.global_price / 100).toFixed(2)) : 0;
				globalCurrency = (p.global_currency || 'USD').toUpperCase();
				shippingCategory = p.shipping_category || 'ambient';
				countryOfOrigin = (p.country_of_origin || 'BD').toUpperCase();
				shippingWeightGram = p.shipping_weight_gram ?? 0;
				shelfLifeDays = p.shelf_life_days ?? 0;

				variants = (p.variants || []).map((v) => ({
					name: v.name || '',
					name_bn: v.name_bn || '',
					is_required: Boolean(v.is_required),
					min_select: v.min_select ?? 0,
					max_select: v.max_select ?? 1,
					options: (v.options || []).map((o) => ({
						name: o.name || '',
						name_bn: o.name_bn || '',
						price_modifier: Number(((o.price_modifier || 0) / 100).toFixed(2)),
						is_default: Boolean(o.is_default),
						is_available: o.is_available !== false
					}))
				}));

				modifierGroups =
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
						: variants.map((v) => ({
								name: v.name,
								is_mandatory: v.is_required,
								selection_type: v.max_select > 1 ? 'multiple' : 'single',
								min_select: v.min_select,
								max_select: Math.max(1, v.max_select),
								options: v.options.map((o) => ({
									name: o.name,
									price_delta: o.price_modifier,
									is_default: o.is_default,
									is_available: o.is_available
								}))
							}));

				addons = (p.addons || []).map((a) => ({
					name: a.name || '',
					name_bn: a.name_bn || '',
					price: Number(((a.price || 0) / 100).toFixed(2)),
					is_available: a.is_available !== false
				}));

				const rawSkuVars = (p as { sku_variants?: Array<{ id?: string; name?: string; attributes?: Record<string, string>; sku?: string; barcode?: string; price?: number; stock_quantity?: number; is_available?: boolean }> }).sku_variants;
				skuVariants = Array.isArray(rawSkuVars)
					? rawSkuVars.map((sv) => ({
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
					: [];
			} else {
				toast.error('Product not found');
			}
		} catch {
			toast.error('Failed to load product');
		} finally {
			loading = false;
		}
	}

	async function handleAIRefine() {
		if (!name.trim()) {
			toast.error('Enter product name first');
			return;
		}
		refiningAI = true;
		try {
			const res = await api.post<{
				ai_description?: string;
				suggested_allergens?: string[];
				suggested_short_name?: string;
			}>('/catalog/ai-refine-description', {
				name: name.trim(),
				raw_description: description.trim(),
				dietary_tags: dietaryTags,
				allergens,
				spice_level: spiceLevel
			});
			if (res.success && res.data) {
				if (res.data.ai_description) aiDescription = res.data.ai_description;
				if (!shortName.trim() && res.data.suggested_short_name) {
					shortName = res.data.suggested_short_name;
				}
				if (allergens.length === 0 && Array.isArray(res.data.suggested_allergens) && res.data.suggested_allergens.length > 0) {
					allergens = res.data.suggested_allergens.map((a) => a.toUpperCase());
				}
				toast.success('AI description refined (no calories)');
			}
		} finally {
			refiningAI = false;
		}
	}

	async function handleSave(e: Event) {
		e.preventDefault();
		showValidation = true;
		const errs: FieldErrors = {};
		if (!name.trim()) {
			errs.name = 'Product name is required.';
		}
		if (!merchantId) {
			errs.merchant_id = 'Please select a restaurant or store.';
		}
		if (Number(basePrice) < 0) {
			errs.base_price = 'Base price cannot be negative.';
		}
		const hasInvalidModifier = modifierGroups.some(
			(g) => !g.name.trim() || g.options.some((o) => !o.name.trim())
		);
		if (hasInvalidModifier) {
			errs.modifier_groups = 'Please fill in all Modifier Group and Option names before saving.';
		}
		fieldErrors = errs;
		if (Object.keys(errs).length > 0) {
			toast.error(Object.values(errs)[0]);
			void scrollToFirstError(errs, ['name', 'merchant_id', 'base_price', 'modifier_groups', 'cuisines']);
			return;
		}
		if (Number(costPrice) > 0 && Number(basePrice) < Number(costPrice)) {
			const loss = Number((Number(costPrice) - Number(basePrice)).toFixed(2));
			toast.warning(
				`Selling price is below Cost Price — you will lose ${formatCurrency(loss, country.current)} per item.`
			);
		}

		saving = true;
		try {
			const trimmedUnit = unit.trim();
			const matchedUnitObj = unitGroups
				.flatMap((g) => g.units || [])
				.find((u) => u.code === trimmedUnit || u.label === trimmedUnit);
			const payload = {
				merchant_id: merchantId,
				category_id: categoryId || null,
				category_ids: selectedCategoryIds,
				name: name.trim(),
				name_bn: nameBn.trim(),
				short_name: shortName.trim(),
				spice_level: spiceLevel.trim(),
				ai_description: aiDescription.trim(),
				unit: trimmedUnit,
				unit_id: matchedUnitObj?.id || null,
				unit_value: Number(unitValue) > 0 ? Number(unitValue) : null,
				description: description.trim(),
				description_bn: descriptionBn.trim(),
				image_urls: imageUrls,
				image_url: imageUrls[0] || '',
				currency,
				base_price: Math.max(0, Number(basePrice) || 0),
				compare_at_price: Number(compareAtPrice) || 0,
				discount_reason: discountReason.trim(),
				cost_price: Number(costPrice) || 0,
				sku: sku.trim(),
				barcode: barcode.trim(),
				brand: brand.trim(),
				brand_id: brandId || undefined,
				stock_quantity: Number(stockQuantity) || 0,
				track_stock: trackStock,
				is_available: isAvailable,
				is_featured: isFeatured,
				prep_time_min: Number(prepTimeMin) || 20,
				sort_order: Number(sortOrder) || 0,
				dietary_tags: dietaryTags,
				allergens,
				is_global_shippable: isGlobalShippable,
				global_price: isGlobalShippable && Number(globalPrice) > 0 ? Number(globalPrice) : 0,
				global_currency: globalCurrency,
				shipping_category: isGlobalShippable ? shippingCategory : '',
				country_of_origin: countryOfOrigin.trim().toUpperCase().slice(0, 2),
				shipping_weight_gram: Number(shippingWeightGram) || 0,
				shelf_life_days: Number(shelfLifeDays) || 0,
				modifier_groups: modifierGroups
					.filter((g) => g.name.trim())
					.map((g) => ({
						name: g.name.trim(),
						is_mandatory: Boolean(g.is_mandatory),
						selection_type: g.selection_type === 'multiple' ? 'multiple' : 'single',
						min_select: g.selection_type === 'single' ? (g.is_mandatory ? 1 : 0) : Number(g.min_select) || 0,
						max_select: g.selection_type === 'single' ? 1 : Math.max(1, Number(g.max_select) || 1),
						options: g.options
							.filter((o) => o.name.trim())
							.map((o) => ({
								name: o.name.trim(),
								price_delta: Math.round((Number(o.price_delta) || 0) * 100),
								is_default: Boolean(o.is_default),
								is_available: o.is_available !== false
							}))
					})),
				variants: modifierGroups
					.filter((g) => g.name.trim())
					.map((g) => ({
						name: g.name.trim(),
						name_bn: '',
						is_required: Boolean(g.is_mandatory),
						min_select: g.selection_type === 'single' ? (g.is_mandatory ? 1 : 0) : Number(g.min_select) || 0,
						max_select: g.selection_type === 'single' ? 1 : Math.max(1, Number(g.max_select) || 1),
						options: g.options
							.filter((o) => o.name.trim())
							.map((o) => ({
								name: o.name.trim(),
								name_bn: '',
								price_modifier: Number(o.price_delta) || 0,
								is_default: Boolean(o.is_default),
								is_available: o.is_available !== false
							}))
					})),
				sku_variants: skuVariants
					.filter((v) => v.name.trim())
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
					})),
				addons: addons
					.filter((a) => a.name.trim())
					.map((a) => ({
						...a,
						name: a.name.trim(),
						name_bn: a.name_bn.trim(),
						price: Number(a.price) || 0
					}))
			};

			const saveRes = await api.put(`/admin/catalog/products/${productId}`, payload);
			if (!saveRes.success) {
				const msg = saveRes.message || saveRes.error || 'Update failed';
				const mapped = mapApiErrorToField(msg, {
					name: /name/i,
					merchant_id: /merchant|store/i,
					base_price: /price/i,
					cuisines: /cuisine/i
				});
				if (mapped) {
					fieldErrors = { [mapped.field]: mapped.message };
					void scrollToFirstError(fieldErrors);
				}
				toast.error(msg);
				return;
			}

			// Intersect against loaded valid cuisines so stale non-cuisine IDs are never submitted.
			const validCuisineSet = new Set(allCuisines.map((c) => c.id));
			const cleanCuisineIds =
				validCuisineSet.size > 0
					? selectedCuisineIds.filter((id) => validCuisineSet.has(id))
					: [];
			try {
				const cuiRes = await api.put(`/admin/catalog/products/${productId}/cuisines`, {
					cuisine_ids: cleanCuisineIds
				});
				if (!cuiRes.success) {
					const cMsg = cuiRes.message || cuiRes.error || 'Selected cuisines could not be saved.';
					fieldErrors = { cuisines: cMsg };
					toast.error(cMsg);
					void scrollToFirstError(fieldErrors);
					return;
				}
			} catch (cErr: any) {
				const cMsg = cErr?.message || 'Selected cuisines are invalid.';
				fieldErrors = { cuisines: cMsg };
				toast.error(cMsg);
				void scrollToFirstError(fieldErrors);
				return;
			}

			toast.success('Product updated successfully');
			goto('/admin/catalog/products');
		} catch (err: any) {
			const msg = err?.message || 'Save failed';
			const mapped = mapApiErrorToField(msg, {
				name: /name/i,
				merchant_id: /merchant|store/i,
				base_price: /price/i,
				cuisines: /cuisine/i
			});
			if (mapped) {
				fieldErrors = { [mapped.field]: mapped.message };
				void scrollToFirstError(fieldErrors);
			}
			toast.error(msg);
		} finally {
			saving = false;
		}
	}

	onMount(() => {
		void loadProduct();
	});
</script>

<svelte:head>
	<title>Edit Product | KAZI Admin</title>
</svelte:head>

<form onsubmit={handleSave} class="mx-auto max-w-6xl space-y-5 pb-12">
	<!-- Sticky Action Header -->
	<div class="flex flex-wrap items-center justify-between gap-3">
		<div class="flex items-center gap-3">
			<Button type="button" variant="outline" size="sm" href="/admin/catalog/products">
				<ArrowLeft class="mr-1.5 h-4 w-4" />
				Back
			</Button>
			<div>
				<h1 class="flex items-center gap-2 text-xl font-bold text-slate-900 dark:text-white">
					<Package class="h-5 w-5 text-primary" />
					Edit Product
				</h1>
				<p class="text-xs text-slate-500 dark:text-slate-400">
					Full control over gallery, category tree, variants, add-ons & global shipping
				</p>
			</div>
		</div>

		<Button type="submit" disabled={saving || loading} class="bg-emerald-600 text-white hover:bg-emerald-700">
			{#if saving}
				<Loader2 class="mr-1.5 h-4 w-4 animate-spin" />
			{:else}
				<Save class="mr-1.5 h-4 w-4" />
			{/if}
			{saving ? 'Saving...' : 'Save Changes'}
		</Button>
	</div>

	{#if loading}
		<div class="flex items-center justify-center py-24">
			<Loader2 class="h-7 w-7 animate-spin text-primary" />
		</div>
	{:else}
		<div class="grid gap-5 lg:grid-cols-12">
			<!-- LEFT COLUMN (8 cols) -->
			<div class="min-w-0 space-y-5 lg:col-span-8">
				<!-- 1. Basic Information -->
				<Card class="border-slate-200/80 dark:border-slate-800">
					<CardHeader class="pb-3">
						<CardTitle class="text-sm font-bold">Basic Details</CardTitle>
					</CardHeader>
					<CardContent class="space-y-3.5">
						<div data-field="name">
							<div class="mb-1.5 flex flex-wrap items-center justify-between gap-2">
								<label class="text-xs font-medium text-slate-700 dark:text-slate-300" for="p-name">
									Product Name *
								</label>
								<AiCatalogAssistButton
									entityType="product"
									currentTitle={name}
									currentDescription={description}
									currentTags={dietaryTags}
									currentAllergens={allergens}
									currentSpiceLevel={spiceLevel || 'none'}
									imageUrl={imageUrls[0] || ''}
									serviceSlug={stores.find((s) => s.id === merchantId)?.business_type || ''}
									countryCode={country.code}
									onApply={(res) => {
										const prevTags = [...dietaryTags];
										const prevAllergens = [...allergens];
										name = res.title;
										description = res.description;
										if (res.suggested_tags.length > 0 && prevTags.length === 0) {
											dietaryTags = res.suggested_tags.slice(0, 5);
										}
										if (res.suggested_allergens.length > 0 && prevAllergens.length === 0) {
											allergens = res.suggested_allergens.slice(0, 6);
										}
										if (res.suggested_spice_level) {
											spiceLevel = res.suggested_spice_level;
										}
									}}
								/>
							</div>
							<Input id="p-name" bind:value={name} class={fieldErrorClass(Boolean(fieldErrors.name))} oninput={() => (fieldErrors = { ...fieldErrors, name: '' })} required />
							{#if fieldErrors.name}
								<p class="mt-1 text-xs font-medium text-red-600">{fieldErrors.name}</p>
							{/if}
						</div>

						<div class="grid grid-cols-1 gap-3 sm:grid-cols-2 xl:grid-cols-3">
							<div class="min-w-0">
								<label class="mb-1 block text-xs font-medium text-slate-700 dark:text-slate-300" for="p-short-name">
									Kitchen Short Name (KOT)
								</label>
								<Input id="p-short-name" bind:value={shortName} placeholder="e.g. CHK TK MOS" class="min-w-0 w-full" />
							</div>
							<div class="min-w-0">
								<label class="mb-1 block text-xs font-medium text-slate-700 dark:text-slate-300" for="p-spice">
									Spice Level
								</label>
								<div class="flex min-w-0 items-center gap-2">
									<select
										id="p-spice"
										bind:value={spiceLevel}
										class="h-9 min-w-0 flex-1 w-full rounded-md border border-slate-200 bg-white px-2.5 text-xs dark:border-slate-700 dark:bg-slate-900"
									>
										<option value="">None</option>
										<option value="mild">Mild</option>
										{#if spiceLevel === 'mild_medium'}
											<option value="mild_medium">Mild-Medium (Legacy)</option>
										{/if}
										<option value="medium">Medium</option>
										{#if spiceLevel === 'medium_hot'}
											<option value="medium_hot">Medium-Hot (Legacy)</option>
										{/if}
										<option value="hot">Hot</option>
										<option value="extra_hot">Extra Hot</option>
									</select>
									{#if spiceLevel && spiceLevel !== 'none'}
										<div class="shrink-0">
											<SpiceLevelBadge level={spiceLevel} compact />
										</div>
									{/if}
								</div>
							</div>
							<div class="min-w-0 sm:col-span-2 xl:col-span-1">
								<label class="mb-1 block text-xs font-medium text-slate-700 dark:text-slate-300" for="p-unit">
									Unit (Grouped)
								</label>
								<div class="grid grid-cols-[76px_minmax(0,1fr)] items-center gap-2">
									<Input id="p-unit-val" type="number" step="any" min="0" bind:value={unitValue} placeholder="Qty" class="w-full min-w-0" />
									<select
										id="p-unit"
										bind:value={unit}
										class="h-9 min-w-0 w-full rounded-md border border-slate-200 bg-white px-2 text-xs dark:border-slate-700 dark:bg-slate-900"
									>
										<option value="">Select Unit</option>
										{#each unitGroups as g}
											<optgroup label={isBn && g.name_bn ? g.name_bn : g.name}>
												{#each g.units || [] as u}
													<option value={u.code}>{isBn && u.label_bn ? u.label_bn : u.label}</option>
												{/each}
											</optgroup>
										{/each}
									</select>
								</div>
							</div>
						</div>

						<div>
							<label class="mb-1 block text-xs font-medium text-slate-700 dark:text-slate-300" for="p-desc">
								Description
							</label>
							<Textarea id="p-desc" rows={3} bind:value={description} />
						</div>

						<!-- AI Refined 2-3 Line Customer Description (No Calories) -->
						<div class="rounded-xl border border-emerald-200/70 bg-emerald-50/40 p-3 dark:border-emerald-900/60 dark:bg-emerald-950/20 space-y-2">
							<div class="flex items-center justify-between gap-2">
								<label class="text-xs font-bold text-emerald-900 dark:text-emerald-300" for="p-ai-desc">
									AI Refined Card Description (2-3 lines, No Calories)
								</label>
								<Button type="button" size="sm" variant="outline" disabled={refiningAI} onclick={handleAIRefine}>
									{#if refiningAI}
										<Loader2 class="mr-1.5 h-3.5 w-3.5 animate-spin" />
									{/if}
									AI Refine
								</Button>
							</div>
							<Textarea
								id="p-ai-desc"
								rows={2}
								bind:value={aiDescription}
								placeholder="Ingredients, dish heritage & dietary summary (2-3 lines)..."
							/>
						</div>
					</CardContent>
				</Card>

				<!-- 1b. Categories (Parent → Child → Sub-Child) in Wide Main Column -->
				<Card class="border-slate-200/80 dark:border-slate-800">
					<CardHeader class="pb-3">
						<CardTitle class="flex items-center gap-2 text-sm font-bold">
							<Layers class="h-4 w-4 text-primary" />
							Categories (Parent → Child → Sub-Child)
						</CardTitle>
					</CardHeader>
					<CardContent>
						<CategoryTreePicker
							categories={categories.filter((c) => !c.merchant_id || c.merchant_id === merchantId)}
							bind:primaryId={categoryId}
							bind:selectedIds={selectedCategoryIds}
							verticalLabel={stores.find((s) => s.id === merchantId)?.business_type || ''}
						/>
					</CardContent>
				</Card>

				<!-- 2. Multi-Image Gallery -->
				<Card class="border-slate-200/80 dark:border-slate-800">
					<CardHeader class="flex flex-row items-center justify-between pb-3">
						<CardTitle class="flex items-center gap-2 text-sm font-bold">
							<ImagePlus class="h-4 w-4 text-primary" />
							{`Image Gallery (${imageUrls.length})`}
						</CardTitle>
						<div>
							<input
								bind:this={fileInput}
								type="file"
								accept="image/*"
								multiple
								class="hidden"
								onchange={handleImageUpload}
							/>
							<Button type="button" size="sm" variant="outline" disabled={uploadingImage} onclick={() => fileInput?.click()}>
								{#if uploadingImage}
									<Loader2 class="mr-1.5 h-3.5 w-3.5 animate-spin" />
								{:else}
									<Upload class="mr-1.5 h-3.5 w-3.5" />
								{/if}
								Upload Images
							</Button>
						</div>
					</CardHeader>
					<CardContent class="space-y-3">
						{#if imageUrls.length > 0}
							<div class="grid grid-cols-2 gap-3 sm:grid-cols-4">
								{#each imageUrls as url, idx (url + idx)}
									<div class="group relative overflow-hidden rounded-xl border border-slate-200 bg-slate-50 dark:border-slate-700 dark:bg-slate-800">
										<img src={mediaUrl(url)} alt={name} class="h-28 w-full object-cover" />
										{#if idx === 0}
											<span class="absolute top-1.5 left-1.5 rounded-md bg-emerald-600 px-1.5 py-0.5 text-[10px] font-bold text-white">
												Cover
											</span>
										{:else}
											<button
												type="button"
												onclick={() => setPrimaryImage(idx)}
												class="absolute top-1.5 left-1.5 rounded-md bg-slate-900/75 px-1.5 py-0.5 text-[10px] font-semibold text-white opacity-0 transition group-hover:opacity-100"
											>
												Set Cover
											</button>
										{/if}
										<button
											type="button"
											onclick={() => removeImage(idx)}
											class="absolute top-1.5 right-1.5 flex h-6 w-6 items-center justify-center rounded-full bg-rose-600 text-white shadow-xs"
											aria-label="Remove image"
										>
											<X class="h-3.5 w-3.5" />
										</button>
									</div>
								{/each}
							</div>
						{/if}

						<div class="flex gap-2">
							<Input
								bind:value={newImageUrlInput}
								placeholder="Or paste an image URL..."
								onkeydown={(e) => {
									if (e.key === 'Enter') {
										e.preventDefault();
										addImageByUrl();
									}
								}}
							/>
							<Button type="button" variant="outline" size="sm" onclick={addImageByUrl}>
								<Plus class="mr-1 h-3.5 w-3.5" />Add
							</Button>
						</div>
					</CardContent>
				</Card>

				<!-- 3. Pricing & Margin -->
				<Card class="border-slate-200/80 dark:border-slate-800">
					<CardHeader class="flex flex-row items-center justify-between pb-3">
						<CardTitle class="text-sm font-bold">Pricing, Discount & Stock</CardTitle>
						<div class="flex items-center gap-1.5">
							{#if discountPct > 0}
								<Badge class="bg-emerald-100 text-emerald-700 dark:bg-emerald-950 dark:text-emerald-300">
									-{discountPct}% OFF
								</Badge>
							{/if}
							{#if profitMarginPct > 0}
								<Badge variant="outline">Margin {profitMarginPct}%</Badge>
							{/if}
						</div>
					</CardHeader>
					<CardContent class="space-y-3.5">
						<div class="w-40">
							<span class="mb-1 block text-xs font-medium text-slate-700 dark:text-slate-300">Currency</span>
							<Select.Root type="single" bind:value={currency}>
								<Select.Trigger class="w-full">{currency}</Select.Trigger>
								<Select.Content>
									{#each CURRENCIES as cur}
										<Select.Item value={cur} label={cur}>{cur}</Select.Item>
									{/each}
								</Select.Content>
							</Select.Root>
						</div>

						<ProductPricingSection
							bind:basePrice
							bind:compareAtPrice
							bind:costPrice
							currencySymbol={country.currencySymbol}
							{showValidation}
						/>

						<div class="grid gap-3 sm:grid-cols-4">
							<div class="sm:col-span-2">
								<label class="mb-1 block text-xs font-medium text-slate-700 dark:text-slate-300" for="p-disc-reason">
									Discount Reason
								</label>
								<Input id="p-disc-reason" bind:value={discountReason} placeholder="e.g. Weekend Offer" />
							</div>
							<div>
								<label class="mb-1 block text-xs font-medium text-slate-700 dark:text-slate-300" for="p-sku">SKU</label>
								<Input id="p-sku" bind:value={sku} />
							</div>
							<div>
								<label class="mb-1 block text-xs font-medium text-slate-700 dark:text-slate-300" for="p-barcode">Barcode (EAN/UPC)</label>
								<Input id="p-barcode" bind:value={barcode} placeholder="8941100..." class="font-mono" />
							</div>
							<div class="sm:col-span-2">
								<span class="mb-1 block text-xs font-medium text-slate-700 dark:text-slate-300">Brand</span>
								<BrandPicker
									endpoint="/admin/catalog/brands"
									bind:brandId={brandId}
									bind:brandName={brand}
									placeholder="Select or create brand..."
								/>
							</div>
							<div class="sm:col-span-2">
								<label class="mb-1 block text-xs font-medium text-slate-700 dark:text-slate-300" for="p-prep">
									{showFoodFields ? 'Kitchen Preparation Time (min)' : 'Packaging / Ready Time (min)'}
								</label>
								<Input id="p-prep" type="number" min="0" max="240" bind:value={prepTimeMin} />
							</div>
						</div>

						<div class="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-slate-200/80 bg-slate-50/70 p-3 dark:border-slate-800 dark:bg-slate-800/40">
							<div class="flex items-center gap-2.5">
								<Switch bind:checked={trackStock} />
								<span class="text-xs font-semibold text-slate-800 dark:text-slate-200">Track Stock Quantity</span>
							</div>
							{#if trackStock}
								<div class="flex items-center gap-2">
									<label class="text-xs text-slate-500" for="p-stock">Qty:</label>
									<Input id="p-stock" type="number" min="0" class="w-24" bind:value={stockQuantity} />
								</div>
							{/if}
						</div>
					</CardContent>
				</Card>

				<!-- 4. Unified Modifier / Option Groups -->
				<Card class="border-slate-200/80 dark:border-slate-800">
					<CardHeader class="flex flex-row items-center justify-between pb-3">
						<CardTitle class="flex items-center gap-2 text-sm font-bold">
							<SlidersHorizontal class="h-4 w-4 text-primary" />
							{`Modifier & Option Groups (${modifierGroups.length})`}
						</CardTitle>
					</CardHeader>
					<CardContent>
						<ModifierGroupEditor bind:groups={modifierGroups} {showValidation} />
					</CardContent>
				</Card>

				<!-- 4b. Retail SKU Variants -->
				<SkuVariantEditor
					bind:variants={skuVariants}
					currencySymbol={currency}
					defaultPrice={Number(basePrice) || 0}
				/>

				<!-- 5. Add-ons / Extras -->
				<Card class="border-slate-200/80 dark:border-slate-800">
					<CardHeader class="flex flex-row items-center justify-between pb-3">
						<CardTitle class="flex items-center gap-2 text-sm font-bold">
							<Sparkles class="h-4 w-4 text-amber-500" />
							{`Add-ons & Extras (${addons.length})`}
						</CardTitle>
						<Button type="button" size="sm" variant="outline" onclick={addAddonRow}>
							<Plus class="mr-1 h-3.5 w-3.5" />Add Extra
						</Button>
					</CardHeader>
					<CardContent class="space-y-2">
						{#if addons.length === 0}
							<p class="text-xs text-slate-400">
								No add-ons configured (e.g. Extra Cheese +40).
							</p>
						{:else}
							{#each addons as a, aIdx}
								<div class="flex flex-wrap items-center gap-2">
									<Input class="flex-1 min-w-[140px] h-9 text-xs" bind:value={a.name} placeholder="Add-on Name" />
									<Input class="w-24 h-9 text-xs" type="number" step="0.01" min="0" bind:value={a.price} placeholder="Price" />
									<Switch bind:checked={a.is_available} />
									<Button
										type="button"
										size="icon"
										variant="ghost"
										class="h-8 w-8 text-rose-600"
										onclick={() => (addons = addons.filter((_, i) => i !== aIdx))}
									>
										<Trash2 class="h-4 w-4" />
									</Button>
								</div>
							{/each}
						{/if}
					</CardContent>
				</Card>
			</div>

			<!-- RIGHT COLUMN (4 cols) -->
			<div class="min-w-0 space-y-5 lg:col-span-4">
				<!-- Store & Visibility -->
				<Card class="border-slate-200/80 dark:border-slate-800">
					<CardHeader class="pb-3">
						<CardTitle class="flex items-center gap-2 text-sm font-bold">
							<Layers class="h-4 w-4 text-primary" />
							Store & Visibility
						</CardTitle>
					</CardHeader>
					<CardContent class="space-y-3">
						<div>
							<span class="mb-1 block text-xs font-medium text-slate-700 dark:text-slate-300">Merchant Store *</span>
							<Select.Root
								type="single"
								bind:value={merchantId}
								onValueChange={() => {
									if (categoryId && !categoryOptions.some((c) => c.id === categoryId)) {
										categoryId = '';
									}
								}}
							>
								<Select.Trigger class="w-full">
									{stores.find((s) => s.id === merchantId)?.business_name ?? 'Select store'}
								</Select.Trigger>
								<Select.Content>
									{#each stores as s}
										<Select.Item value={s.id} label={s.business_name}>{s.business_name}</Select.Item>
									{/each}
								</Select.Content>
							</Select.Root>
							<p class="mt-1.5 text-[11px] text-slate-500 dark:text-slate-400">
								Need a store-independent item?
								<a
									href="/admin/catalog/master-products"
									class="font-semibold text-indigo-600 hover:underline dark:text-indigo-400"
								>
									Create in Master Catalog →
								</a>
							</p>
						</div>

						<div class="space-y-2 pt-2 border-t border-slate-100 dark:border-slate-800">
							<div class="flex items-center justify-between">
								<span class="text-xs font-semibold">Available for Order</span>
								<Switch bind:checked={isAvailable} />
							</div>
							<div class="flex items-center justify-between">
								<span class="text-xs font-semibold">Featured Product</span>
								<Switch bind:checked={isFeatured} />
							</div>
						</div>
					</CardContent>
				</Card>

				<!-- Global Shipping Controls -->
				<Card class="border-slate-200/80 dark:border-slate-800">
					<CardHeader class="pb-3">
						<CardTitle class="flex items-center justify-between text-sm font-bold">
							<span class="flex items-center gap-2">
								<Globe class="h-4 w-4 text-indigo-500" />
								Global Shipping
							</span>
							<Switch bind:checked={isGlobalShippable} />
						</CardTitle>
					</CardHeader>
					{#if isGlobalShippable}
						<CardContent class="space-y-3">
							<div class="grid grid-cols-2 gap-2.5">
								<div>
									<label class="mb-1 block text-xs font-medium" for="g-price">Global Price</label>
									<Input id="g-price" type="number" step="0.01" min="0" bind:value={globalPrice} />
								</div>
								<div>
									<span class="mb-1 block text-xs font-medium">Currency</span>
									<Select.Root type="single" bind:value={globalCurrency}>
										<Select.Trigger class="w-full">{globalCurrency}</Select.Trigger>
										<Select.Content>
											{#each CURRENCIES as cur}
												<Select.Item value={cur} label={cur}>{cur}</Select.Item>
											{/each}
										</Select.Content>
									</Select.Root>
								</div>
							</div>
							<div class="grid grid-cols-2 gap-2.5">
								<div>
									<span class="mb-1 block text-xs font-medium">Category</span>
									<Select.Root type="single" bind:value={shippingCategory}>
										<Select.Trigger class="w-full capitalize">{shippingCategory}</Select.Trigger>
										<Select.Content>
											{#each SHIPPING_CATS as sc}
												<Select.Item value={sc} label={sc}>{sc}</Select.Item>
											{/each}
										</Select.Content>
									</Select.Root>
								</div>
								<div>
									<label class="mb-1 block text-xs font-medium" for="g-origin">Origin (ISO-2)</label>
									<Input id="g-origin" maxlength={2} bind:value={countryOfOrigin} placeholder="BD" />
								</div>
							</div>
							<div class="grid grid-cols-2 gap-2.5">
								<div>
									<label class="mb-1 block text-xs font-medium" for="g-weight">Weight (g)</label>
									<Input id="g-weight" type="number" min="0" bind:value={shippingWeightGram} />
								</div>
								<div>
									<label class="mb-1 block text-xs font-medium" for="g-shelf">Shelf Life (d)</label>
									<Input id="g-shelf" type="number" min="0" bind:value={shelfLifeDays} />
								</div>
							</div>
						</CardContent>
					{/if}
				</Card>

				<!-- Dietary Tags, Allergens & Cuisines -->
				<Card class="border-slate-200/80 dark:border-slate-800">
					<CardHeader class="pb-3">
						<CardTitle class="flex items-center gap-2 text-sm font-bold">
							<Tags class="h-4 w-4 text-emerald-500" />
							Tags, Allergens & Cuisines
						</CardTitle>
					</CardHeader>
					<CardContent class="space-y-4">
						<div>
							<p class="mb-1.5 text-[11px] font-semibold text-slate-500 uppercase">Dietary Tags</p>
							<div class="flex flex-wrap gap-1.5">
								{#each DIETARY_OPTIONS as tag}
									{@const active = dietaryTags.includes(tag)}
									<button
										type="button"
										onclick={() => (dietaryTags = toggleTag(dietaryTags, tag))}
										class="rounded-lg border px-2 py-1 text-[11px] font-semibold transition {active
											? 'border-emerald-500 bg-emerald-600 text-white'
											: 'border-slate-200 text-slate-600 hover:bg-slate-50 dark:border-slate-700 dark:text-slate-300'}"
									>
										{tag}
									</button>
								{/each}
							</div>
						</div>

						<div>
							<p class="mb-1.5 flex items-center gap-1 text-[11px] font-semibold text-rose-500 uppercase">
								<ShieldAlert class="h-3 w-3" />Allergens
							</p>
							<div class="flex flex-wrap gap-1.5">
								{#each ALLERGEN_OPTIONS as al}
									{@const active = allergens.includes(al)}
									<button
										type="button"
										onclick={() => (allergens = toggleTag(allergens, al))}
										class="rounded-lg border px-2 py-1 text-[11px] font-semibold transition {active
											? 'border-rose-500 bg-rose-600 text-white'
											: 'border-slate-200 text-slate-600 hover:bg-slate-50 dark:border-slate-700 dark:text-slate-300'}"
									>
										{al}
									</button>
								{/each}
							</div>
						</div>

						{#if allCuisines.length > 0}
							<div data-field="cuisines" class="rounded-xl p-2 -mx-2 transition {fieldErrors.cuisines ? 'border border-red-500 bg-red-50/60 ring-2 ring-red-500/20' : ''}">
								<p class="mb-1.5 text-[11px] font-semibold text-slate-500 uppercase">Cuisines</p>
								{#if fieldErrors.cuisines}
									<p class="mb-2 text-xs font-medium text-red-600">{fieldErrors.cuisines}</p>
								{/if}
								<div class="flex max-h-40 flex-wrap gap-1.5 overflow-y-auto">
									{#each allCuisines as cui (cui.id)}
										{@const active = selectedCuisineIds.includes(cui.id)}
										<button
											type="button"
											onclick={() => {
												selectedCuisineIds = toggleTag(selectedCuisineIds, cui.id);
												fieldErrors = { ...fieldErrors, cuisines: '' };
											}}
											class="rounded-lg border px-2 py-1 text-[11px] font-semibold transition {active
												? 'border-primary bg-primary text-primary-foreground'
												: 'border-slate-200 text-slate-600 hover:bg-slate-50 dark:border-slate-700 dark:text-slate-300'}"
										>
											{isBn ? cui.name_bn || cui.name : cui.name}
										</button>
									{/each}
								</div>
							</div>
						{/if}
					</CardContent>
				</Card>
			</div>
		</div>
	{/if}
</form>
