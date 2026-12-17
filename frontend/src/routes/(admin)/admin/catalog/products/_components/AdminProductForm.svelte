<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { api } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { country } from '$lib/stores/country.svelte';
	import ModifierGroupEditor, { type ModifierGroup } from '$lib/components/shared/ModifierGroupEditor.svelte';
	import SkuVariantEditor, { type SkuVariantRow } from '$lib/components/shared/SkuVariantEditor.svelte';
	import CategoryTreePicker from '$lib/components/shared/CategoryTreePicker.svelte';
	import BrandPicker from '$lib/components/shared/BrandPicker.svelte';
	import { verticalsTree } from '$lib/stores/verticals-tree.svelte';
	import UnitPicker from '$lib/components/shared/UnitPicker.svelte';
	import StorePicker from '$lib/components/shared/StorePicker.svelte';
	import AiCatalogAssistButton from '$lib/components/shared/AiCatalogAssistButton.svelte';
	import UniversalSpellingGuard from '$lib/components/catalog/UniversalSpellingGuard.svelte';
	import SeoMetadataSection from '$lib/components/shared/SeoMetadataSection.svelte';
	import FoodAttributesSection from '$lib/components/shared/FoodAttributesSection.svelte';
	import ProductPricingSection from '$lib/components/shared/ProductPricingSection.svelte';
	import ProductReelField from '$lib/components/shared/ProductReelField.svelte';
	import {
		dateTimeLocalToIso,
		isoToDateTimeLocal,
		normalizeDiscountTiers,
		tiersMajorToMinor,
		tiersMinorToMajor,
		type ProductDiscountMode,
		type ProductDiscountTierMajor
	} from '$lib/utils/product-tiers';
	import CommissionModeEditor, { validateTierDrafts, type TierDraft } from '$lib/components/shared/CommissionModeEditor.svelte';
	import { formatCurrency } from '$lib/utils/formatters';
	import { fieldErrorClass, mapApiErrorToField, sanitizeErrorMessage, scrollToFirstError, type FieldErrors } from '$lib/utils/form-errors';
	import { getProductFormSchema } from '$lib/config/vertical-form-schemas';
	import { resolveLocalized } from '$lib/utils/localized-field';
	import { mediaUrl } from '$lib/utils/media-url';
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
		BadgeDollarSign,
		Trash2,
		Globe,
		Layers,
		Tags,
		Loader2,
		Sparkles,
		SlidersHorizontal,
		Store
	} from 'lucide-svelte';

	let {
		mode,
		catalogKind = 'store',
		productId = ''
	}: {
		mode: 'create' | 'edit';
		catalogKind?: 'store' | 'master';
		productId?: string;
	} = $props();

	interface StoreItem {
		id: string;
		business_name: string;
		business_type?: string;
		service_slugs?: string[];
		currency?: string;
		country?: { currency?: string; currency_code?: string };
	}

	interface CategoryItem {
		id: string;
		parent_id?: string | null;
		name: string;
		name_bn?: string;
		vertical?: string;
		merchant_id?: string;
		sort_order?: number;
		children?: CategoryItem[];
	}

	interface UnitItem {
		id?: string;
		code: string;
		label: string;
		label_bn?: string;
		translations?: Record<string, Record<string, string>>;
	}

	interface UnitGroup {
		id: string;
		name: string;
		name_bn?: string;
		translations?: Record<string, Record<string, string>>;
		units?: UnitItem[];
	}

	interface AddonForm {
		name: string;
		name_bn: string;
		price: number;
		is_available: boolean;
	}

	const CURRENCIES = ['BDT', 'USD', 'GBP', 'EUR', 'AED', 'SAR'];
	const SHIPPING_CATS = ['ambient', 'dry', 'frozen', 'fragile'];
	let MASTER_VERTICALS = $derived.by(() => {
		const opts = verticalsTree.options({
			legacyMasterSlug: true,
			lang: i18n.isBangla ? 'bn' : 'en'
		});
		return opts.map((o) => ({ value: o.id, label: o.label }));
	});

	let isBn = $derived(i18n.isBangla);
	let loading = $state(true);
	let saving = $state(false);
	let uploadingImage = $state(false);
	let refiningAI = $state(false);
	let showValidation = $state(false);
	let fieldErrors = $state<FieldErrors>({});

	let stores = $state<StoreItem[]>([]);
	let categories = $state<CategoryItem[]>([]);
	let globalCategories = $state<CategoryItem[]>([]);
	let unitGroups = $state<UnitGroup[]>([]);
	let allCuisines = $state<{ id: string; name: string; name_bn?: string }[]>([]);
	let cuisineSearch = $state('');
	const filteredCuisines = $derived.by(() => {
		const q = cuisineSearch.trim().toLowerCase();
		if (!q) return allCuisines;
		return allCuisines.filter(
			(c) =>
				(c.name || '').toLowerCase().includes(q) ||
				(c.name_bn || '').toLowerCase().includes(q)
		);
	});

	// Core fields
	let name = $state('');
	let nameBn = $state('');
	let shortName = $state('');
	let spiceLevel = $state('none');
	let aiDescription = $state('');
	let unit = $state('');
	let customUnit = $state('');
	let unitValue = $state<number>(0);
	let merchantId = $state('');
	let selectedMerchantIds = $state<string[]>([]);
	let storeSearch = $state('');
	let extraAssignIds = $state<string[]>([]);
	let assigningExtra = $state(false);
	let lastMerchantId = $state('');
	let masterVertical = $state('food');
	let masterCurrency = $state('');
	let loadedUnitRaw = $state('');
	let lastWasMaster = $state(true);
	let categoryId = $state('');
	let selectedCategoryIds = $state<string[]>([]);
	let description = $state('');
	let descriptionBn = $state('');
	let seoSlug = $state('');
	let metaTitle = $state('');
	let metaDescription = $state('');
	let metaKeywords = $state<string[]>([]);
	let imageUrls = $state<string[]>([]);
	let videoUrl = $state('');
	let reelId = $state<string | null>(null);
	let newImageUrlInput = $state('');

	// Pricing & Stock
	let basePrice = $state<number>(0);
	let compareAtPrice = $state<number>(0);
	let discountMode = $state<ProductDiscountMode>('none');
	let discountTiers = $state<ProductDiscountTierMajor[]>([]);
	let discountStartsAt = $state('');
	let discountEndsAt = $state('');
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

	// Tags, Allergens & Cuisines
	let dietaryTags = $state<string[]>([]);
	let allergens = $state<string[]>([]);
	let selectedCuisineIds = $state<string[]>([]);

	// Global Shipping
	let isGlobalShippable = $state(false);
	let globalPrice = $state<number>(0);
	let globalCurrency = $state('USD');
	let shippingCategory = $state('ambient');
	let countryOfOrigin = $state(country.code);
	let shippingWeightGram = $state<number>(0);
	let shelfLifeDays = $state<number>(0);

	// Vertical-Specific Fields (Pharmacy / Grocery / Electronics & Retail)
	let requiresPrescription = $state(false);
	let genericName = $state('');
	let dosageStrength = $state('');
	let storageType = $state('');
	let warrantyText = $state('');
	let generatingImage = $state(false);

	// Modifiers, SKU Variants & Add-ons
	let modifierGroups = $state<ModifierGroup[]>([]);
	let skuVariants = $state<SkuVariantRow[]>([]);
	let addons = $state<AddonForm[]>([]);

	let fileInput = $state<HTMLInputElement | null>(null);
	let pricingHasError = $state(false);

	// Product-level Commission Override state (Store Products)
	let productCommissionId = $state<string>('');
	let useCustomCommission = $state(false);
	let commCalcType = $state<'percentage' | 'flat_amount' | 'tiered'>('percentage');
	let commTierBasis = $state<'amount' | 'quantity'>('amount');
	let commApplyPer = $state<'order' | 'item'>('item');
	let commPct = $state<number>(15);
	let commFlatMajor = $state<number>(0);
	let commTiers = $state<TierDraft[]>([
		{ min_major: '0', max_major: '500', rate_type: 'percentage', rate_value: '15' },
		{ min_major: '500', max_major: '', rate_type: 'percentage', rate_value: '12' }
	]);

	let isDetachingToMaster = $derived(false);
	let isMasterMode = $derived(catalogKind === 'master');

	let backHref = $derived(catalogKind === 'master' ? '/admin/catalog/products?tab=unassigned' : '/admin/catalog/products');

	let pageTitle = $derived(
		mode === 'create'
			? catalogKind === 'master'
				? 'New Master Product'
				: 'Add Product'
			: catalogKind === 'master'
				? 'Edit Master Product'
				: 'Edit Product'
	);

	let submitLabel = $derived.by(() => {
		if (saving) return 'Saving...';
		if (isDetachingToMaster) return 'Move to Master Catalog';
		if (mode === 'edit') return 'Save Changes';
		return isMasterMode ? 'Save to Master Catalog' : 'Save Product';
	});

	function normalizeVerticalSlug(raw: string): string {
		const v = (raw || '').toLowerCase().trim().replace(/-/g, '_');
		if (!v) return '';
		if (['food', 'restaurant', 'cloud_kitchen', 'bakery', 'cafe', 'cafe_tea', 'fast_food', 'sweet_shop', 'dining', 'dine_in', 'catering'].includes(v)) {
			return 'food';
		}
		if (['grocery', 'grocery_mart', 'supermarket', 'super_store', 'superstore', 'mart', 'convenience_store', 'corner_shop', 'pound_store', 'fresh_market', 'meat_fish'].includes(v)) {
			return 'grocery_mart';
		}
		if (['pharmacy', 'medicine', 'healthcare'].includes(v)) return 'pharmacy';
		return v;
	}

	let activeVerticalSlug = $derived.by(() => {
		if (isMasterMode) return normalizeVerticalSlug(masterVertical);
		const store = stores.find((s) => s.id === merchantId);
		const raw = store?.service_slugs?.[0] || store?.business_type || '';
		return normalizeVerticalSlug(raw);
	});

	let lastUnitsVerticalKey = $state('');
	$effect(() => {
		const v = activeVerticalSlug;
		const key = `units:${v}`;
		if (key === lastUnitsVerticalKey) return;
		lastUnitsVerticalKey = key;
		const qs = v ? `?vertical=${encodeURIComponent(v)}` : '';
		api
			.get<UnitGroup[]>(`/catalog/unit-groups${qs}`)
			.then((res) => {
				if (res.success && Array.isArray(res.data)) {
					unitGroups = res.data;
					if (loadedUnitRaw) applyUnitValue(loadedUnitRaw);
				}
			})
			.catch(() => {});
	});

	function treeContainsId(nodes: CategoryItem[], targetId: string): boolean {
		for (const n of nodes) {
			if (n.id === targetId) return true;
			if (Array.isArray(n.children) && n.children.length > 0 && treeContainsId(n.children, targetId)) {
				return true;
			}
		}
		return false;
	}

	let availableCategories = $derived.by(() => {
		if (isMasterMode) {
			const v = masterVertical.toLowerCase();
			return globalCategories.filter((c) => {
				const cv = (c.vertical || '').toLowerCase();
				if (!cv) return true;
				if (v === 'grocery_mart') return cv === 'grocery_mart' || cv === 'grocery' || cv === 'mart';
				if (v === 'retail') return cv === 'retail' || cv === 'convenience' || cv === 'convenience_store';
				return cv === v;
			});
		}
		return categories.filter((c) => {
			if (c.merchant_id) return c.merchant_id === merchantId;
			const cv = normalizeVerticalSlug(c.vertical || '');
			if (!cv || !activeVerticalSlug) return true;
			return cv === activeVerticalSlug;
		});
	});

	let selectedStoreCurrency = $derived.by(() => {
		if (isMasterMode && masterCurrency) return masterCurrency;
		const store = stores.find((s) => s.id === merchantId);
		return (
			store?.currency ||
			store?.country?.currency ||
			store?.country?.currency_code ||
			i18n.currency ||
			country.current.currency ||
			'BDT'
		).toUpperCase();
	});

	let selectedCurrencySymbol = $derived(
		i18n.fxRates[selectedStoreCurrency]?.symbol ?? selectedStoreCurrency
	);

	let discountPct = $derived(
		compareAtPrice > basePrice && compareAtPrice > 0
			? Math.round(((compareAtPrice - basePrice) / compareAtPrice) * 100)
			: 0
	);

	let profitMarginPct = $derived(
		costPrice > 0 && basePrice > 0 ? Math.round(((basePrice - costPrice) / basePrice) * 100) : 0
	);

	let showFoodFields = $derived.by(() => {
		if (isMasterMode) return masterVertical === 'food';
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

	function toggleCuisine(id: string) {
		if (selectedCuisineIds.includes(id)) {
			selectedCuisineIds = selectedCuisineIds.filter((c) => c !== id);
		} else if (selectedCuisineIds.length < 5) {
			selectedCuisineIds = [...selectedCuisineIds, id];
		} else {
			toast.error('Maximum 5 cuisines per dish');
		}
		fieldErrors = { ...fieldErrors, cuisines: '' };
	}

	function setPrimaryImage(idx: number) {
		if (idx <= 0 || idx >= imageUrls.length) return;
		const copy = [...imageUrls];
		const [picked] = copy.splice(idx, 1);
		imageUrls = [picked, ...copy];
	}

	function removeImage(idx: number) {
		imageUrls = imageUrls.filter((_, i) => i !== idx);
		fieldErrors = { ...fieldErrors, image_url: '' };
	}

	function addImageByUrl() {
		const u = newImageUrlInput.trim();
		if (!u) return;
		if (!imageUrls.includes(u)) {
			imageUrls = [...imageUrls, u];
		}
		newImageUrlInput = '';
		fieldErrors = { ...fieldErrors, image_url: '' };
	}

	function moveImage(idx: number, delta: -1 | 1) {
		const nextIdx = idx + delta;
		if (nextIdx < 0 || nextIdx >= imageUrls.length) return;
		const copy = [...imageUrls];
		const [moved] = copy.splice(idx, 1);
		copy.splice(nextIdx, 0, moved);
		imageUrls = copy;
	}

	async function handleImageUpload(e: Event) {
		const target = e.target as HTMLInputElement;
		const files = target.files;
		if (!files || files.length === 0) return;
		const fileList = Array.from(files);
		uploadingImage = true;
		let uploadedCount = 0;
		const errors: string[] = [];
		try {
			for (const file of fileList) {
				try {
					const form = new FormData();
					form.append('file', file);
					const res = await api.upload<{ url: string }>('/upload?folder=products', form);
					if (res.success && res.data?.url) {
						imageUrls = [...imageUrls, res.data.url];
						uploadedCount++;
					} else {
						errors.push(`${file.name}: ${res.error || res.message || 'Upload rejected'}`);
					}
				} catch (err: any) {
					errors.push(`${file.name}: ${err?.message || 'Upload failed'}`);
				}
			}
			if (uploadedCount > 0) {
				fieldErrors = { ...fieldErrors, image_url: '' };
				if (errors.length === 0) {
					toast.success(uploadedCount === 1 ? 'Image uploaded' : `${uploadedCount} images uploaded`);
				} else {
					toast.warning(`${uploadedCount} of ${fileList.length} images uploaded. ${errors[0]}`);
				}
			} else if (errors.length > 0) {
				toast.error(errors[0]);
			}
		} finally {
			uploadingImage = false;
			target.value = '';
		}
	}

	function addAddonRow() {
		addons = [...addons, { name: '', name_bn: '', price: 0, is_available: true }];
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
				toast.success('AI description refined');
			}
		} finally {
			refiningAI = false;
		}
	}

	function applyUnitValue(rawUnit: string) {
		const trimmed = (rawUnit || '').trim();
		if (!trimmed) {
			unit = '';
			customUnit = '';
			return;
		}
		const allCodes = unitGroups.flatMap((g) => (g.units || []).map((u) => u.code));
		if (allCodes.length === 0 || allCodes.includes(trimmed)) {
			unit = trimmed;
			customUnit = '';
		} else {
			unit = '__custom__';
			customUnit = trimmed;
		}
	}

	async function loadInitialData() {
		loading = true;
		try {
			const [storeRes, catRes, globalCatRes, unitRes, cuiRes] = await Promise.all([
				api.get<StoreItem[]>('/admin/stores'),
				api.get<CategoryItem[]>('/admin/catalog/categories'),
				api.get<CategoryItem[]>('/admin/catalog/global-categories?taxonomy_type=category').catch(() => ({ success: false, data: [] as CategoryItem[] })),
				api.get<UnitGroup[]>('/catalog/unit-groups').catch(() => ({ success: false, data: [] as UnitGroup[] })),
				api.get<{ id: string; name: string; name_bn?: string }[]>('/admin/cuisines').catch(() => ({ success: false, data: [] }))
			]);

			if (storeRes.success && Array.isArray(storeRes.data)) stores = storeRes.data;
			if (catRes.success && Array.isArray(catRes.data)) categories = catRes.data;
			if (globalCatRes.success && Array.isArray(globalCatRes.data)) globalCategories = globalCatRes.data;
			if (unitRes.success && Array.isArray(unitRes.data)) unitGroups = unitRes.data;
			if (cuiRes.success && Array.isArray(cuiRes.data)) allCuisines = cuiRes.data;

			if (mode === 'create') {
				const paramMerchantId = page.url.searchParams.get('merchant_id')?.trim() || '';
				if (paramMerchantId && stores.some((s) => s.id === paramMerchantId)) {
					merchantId = paramMerchantId;
					selectedMerchantIds = [paramMerchantId];
					lastMerchantId = paramMerchantId;
					lastWasMaster = false;
				} else {
					merchantId = '';
					selectedMerchantIds = [];
					lastMerchantId = '';
					lastWasMaster = true;
				}
				return;
			}

			if (!productId) return;

			if (catalogKind === 'master') {
				const mpRes = await api.get<Record<string, any>>(`/admin/catalog/master-products/${productId}`);
				if (mpRes.success && mpRes.data) {
					const mp = mpRes.data;
					name = mp.name || '';
					nameBn = mp.name_bn || '';
					masterVertical = (mp.vertical || 'food').toLowerCase();
					masterCurrency = (mp.currency || '').toUpperCase();
					description = mp.description || '';
					aiDescription = mp.ai_description || '';
					spiceLevel = mp.spice_level || 'none';
					shelfLifeDays = mp.shelf_life_days ?? 0;
					requiresPrescription = Boolean(mp.requires_prescription);
					genericName = mp.generic_name || '';
					dosageStrength = mp.dosage_strength || '';
					storageType = mp.storage_type || '';
					warrantyText = mp.warranty_text || '';
					seoSlug = mp.slug || '';
					metaTitle = mp.meta_title || '';
					metaDescription = mp.meta_description || '';
					metaKeywords = Array.isArray(mp.meta_keywords) ? [...mp.meta_keywords] : [];
					brand = mp.brand || '';
					brandId = mp.brand_id ?? null;
					sku = mp.sku || '';
					barcode = mp.barcode || '';
					basePrice = Number(((mp.default_price || 0) / 100).toFixed(2));
					unitValue = mp.unit_value ?? 0;
					loadedUnitRaw = mp.unit || '';
					applyUnitValue(loadedUnitRaw);
					imageUrls = Array.isArray(mp.images) ? [...mp.images] : [];
					dietaryTags = Array.isArray(mp.dietary_tags) ? [...mp.dietary_tags] : [];
					allergens = Array.isArray(mp.allergens) ? [...mp.allergens] : [];
					isAvailable = mp.is_active !== false;
					categoryId = mp.master_category_id || '';
					selectedCategoryIds = mp.master_category_id ? [mp.master_category_id] : [];
					if (Array.isArray(mp.default_modifier_groups)) {
						modifierGroups = mp.default_modifier_groups.map((g: any) => ({
							name: g.name || '',
							is_mandatory: Boolean(g.is_mandatory),
							selection_type: g.selection_type === 'multiple' ? 'multiple' : 'single',
							min_select: g.min_select ?? 0,
							max_select: g.max_select ?? 1,
							options: (g.options || []).map((o: any) => ({
								name: o.name || '',
								price_delta: Number(((o.price_delta || 0) / 100).toFixed(2)),
								is_default: Boolean(o.is_default),
								is_available: o.is_available !== false
							}))
						}));
					}
					if (Array.isArray(mp.default_addons)) {
						addons = mp.default_addons.map((a: any) => ({
							name: a.name || '',
							name_bn: a.name_bn || '',
							price: Number(a.price || 0),
							is_available: a.is_available !== false
						}));
					}
					if (Array.isArray(mp.default_sku_variants)) {
						skuVariants = mp.default_sku_variants.map((sv: any) => ({
							name: sv.name || '',
							size: sv.attributes?.size || '',
							color: sv.attributes?.color || '',
							pack: sv.attributes?.pack || '',
							sku: sv.sku || '',
							barcode: sv.barcode || '',
							price: Number(sv.price || 0),
							stock_quantity: sv.stock_quantity ?? 0,
							is_available: sv.is_available !== false
						}));
					}
				} else {
					toast.error('Master product not found');
				}
				return;
			}

			// Store product edit
			const [prodRes, prodCuiRes] = await Promise.all([
				api.get<Record<string, any>>(`/admin/catalog/products/${productId}`),
				api.get<{ cuisine_ids: string[] }>(`/admin/catalog/products/${productId}/cuisines`).catch(() => ({ success: false, data: { cuisine_ids: [] } }))
			]);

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
				spiceLevel = p.spice_level || 'none';
				aiDescription = p.ai_description || '';
				unitValue = p.unit_value ?? 0;
				loadedUnitRaw = p.unit || '';
				applyUnitValue(loadedUnitRaw);
				merchantId = p.merchant_id || stores[0]?.id || '';
				lastMerchantId = merchantId;
				lastWasMaster = false;
				categoryId = p.category_id || '';
				selectedCategoryIds =
					Array.isArray(p.category_ids) && p.category_ids.length > 0
						? [...p.category_ids]
						: p.category_id
							? [p.category_id]
							: [];
				description = p.description || '';
				descriptionBn = p.description_bn || '';
				imageUrls = Array.isArray(p.image_urls) ? [...p.image_urls] : [];
				videoUrl = p.video_url || '';
				reelId = p.reel_id || null;
				basePrice = Number(((p.price || 0) / 100).toFixed(2));
				compareAtPrice = p.compare_at_price ? Number((p.compare_at_price / 100).toFixed(2)) : 0;
				discountMode = (p.discount_mode as ProductDiscountMode) || (compareAtPrice > basePrice ? 'single' : 'none');
				discountTiers = tiersMinorToMajor(discountMode, normalizeDiscountTiers(discountMode, p.discount_tiers).tiers);
				discountStartsAt = isoToDateTimeLocal(p.discount_starts_at);
				discountEndsAt = isoToDateTimeLocal(p.discount_ends_at);
				discountReason = p.discount_reason || '';
				costPrice = p.cost_price ? Number((p.cost_price / 100).toFixed(2)) : 0;
				sku = p.sku || '';
				barcode = p.barcode || '';
				brand = p.brand || '';
				brandId = p.brand_id ?? null;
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
				countryOfOrigin = (p.country_of_origin || country.code || 'BD').toUpperCase();
				shippingWeightGram = p.shipping_weight_gram ?? 0;
				shelfLifeDays = p.shelf_life_days ?? 0;
				requiresPrescription = Boolean(p.requires_prescription);
				genericName = p.generic_name || '';
				dosageStrength = p.dosage_strength || '';
				storageType = p.storage_type || '';
				warrantyText = p.warranty_text || '';
				seoSlug = p.slug || '';
				metaTitle = p.meta_title || '';
				metaDescription = p.meta_description || '';
				metaKeywords = Array.isArray(p.meta_keywords) ? [...p.meta_keywords] : [];

				const rawModGroups = Array.isArray(p.modifier_groups) ? p.modifier_groups : [];
				const rawVariants = Array.isArray(p.variants) ? p.variants : [];
				modifierGroups =
					rawModGroups.length > 0
						? rawModGroups.map((g: any) => ({
								id: g.id,
								name: g.name || '',
								is_mandatory: Boolean(g.is_mandatory),
								selection_type: g.selection_type === 'multiple' ? 'multiple' : 'single',
								min_select: g.min_select ?? 0,
								max_select: g.max_select ?? 1,
								options: (g.options || []).map((o: any) => ({
									id: o.id,
									name: o.name || '',
									price_delta: Number(((o.price_delta || 0) / 100).toFixed(2)),
									is_default: Boolean(o.is_default),
									is_available: o.is_available !== false
								}))
							}))
						: rawVariants.map((v: any) => ({
								name: v.name || '',
								is_mandatory: Boolean(v.is_required),
								selection_type: (v.max_select ?? 1) > 1 ? 'multiple' : 'single',
								min_select: v.min_select ?? 0,
								max_select: Math.max(1, v.max_select ?? 1),
								options: (v.options || []).map((o: any) => ({
									name: o.name || '',
									price_delta: Number(((o.price_modifier || 0) / 100).toFixed(2)),
									is_default: Boolean(o.is_default),
									is_available: o.is_available !== false
								}))
							}));

				addons = (p.addons || []).map((a: any) => ({
					name: a.name || '',
					name_bn: a.name_bn || '',
					price: Number(((a.price || 0) / 100).toFixed(2)),
					is_available: a.is_available !== false
				}));

				// Load any existing product-level commission rule
				try {
					const rulesRes = await api.get<any[]>('/admin/commission-rules');
					if (rulesRes.success && Array.isArray(rulesRes.data)) {
						const prodRule = rulesRes.data.find(
							(r: any) => r.rule_type === 'product' && r.product_id === productId
						);
						if (prodRule) {
							productCommissionId = prodRule.id;
							useCustomCommission = Boolean(prodRule.is_active);
							commCalcType =
								prodRule.calc_type === 'flat_amount' || prodRule.calc_type === 'tiered'
									? prodRule.calc_type
									: 'percentage';
							commTierBasis = prodRule.tier_basis === 'quantity' ? 'quantity' : 'amount';
							commApplyPer = prodRule.apply_per === 'order' ? 'order' : 'item';
							commPct = Number(prodRule.commission_pct ?? 15);
							commFlatMajor = Number(((prodRule.flat_amount || 0) / 100).toFixed(2));
							if (Array.isArray(prodRule.tiers) && prodRule.tiers.length > 0) {
								const scale = commTierBasis === 'quantity' ? 1 : 100;
								commTiers = prodRule.tiers.map((t: any) => ({
									min_major: String((t.min_amount || 0) / scale),
									max_major: t.max_amount != null ? String(t.max_amount / scale) : '',
									rate_type: t.rate_type === 'flat_amount' ? 'flat_amount' : 'percentage',
									rate_value:
										t.rate_type === 'flat_amount'
											? String(((t.rate_value || 0) / 100).toFixed(2))
											: String(t.rate_value ?? 0)
								}));
							}
						}
					}
				} catch {
					// Non-blocking: product form still loads if commission rules fetch fails
				}

				skuVariants = Array.isArray(p.sku_variants)
					? p.sku_variants.map((sv: any) => ({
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
			toast.error('Failed to load product details');
		} finally {
			loading = false;
		}
	}

	async function handleSubmit(e: Event) {
		e.preventDefault();
		showValidation = true;
		const errs: FieldErrors = {};
		if (!name.trim()) {
			errs.name = 'Product name is required.';
		}
		if (catalogKind === 'store' && !merchantId && selectedMerchantIds.length === 0) {
			errs.merchant_id = 'Please select at least one Store before saving a store product.';
		}
		if (Number(basePrice) < 0 || pricingHasError) {
			errs.base_price = pricingHasError ? 'Offer price cannot exceed Regular price.' : 'Price cannot be negative.';
		}
		const hasInvalidModifier = modifierGroups.some(
			(g) => !g.name.trim() || g.options.some((o) => !o.name.trim())
		);
		if (hasInvalidModifier) {
			errs.modifier_groups = 'Please fill in all Modifier Group and Option names.';
		}
		if (!isMasterMode && useCustomCommission && commCalcType === 'tiered') {
			const tierErr = validateTierDrafts(commTiers, commTierBasis);
			if (tierErr) {
				errs.commission_tiers = tierErr;
			}
		}
		fieldErrors = errs;
		if (Object.keys(errs).length > 0) {
			toast.error(Object.values(errs)[0]);
			void scrollToFirstError(errs, ['name', 'merchant_id', 'base_price', 'commission_tiers', 'modifier_groups', 'cuisines']);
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
			const resolvedUnit = (unit === '__custom__' ? customUnit : unit).trim();

			// MASTER CATALOG CREATE OR EDIT
			if (isMasterMode) {
				const masterPayload = {
					vertical: masterVertical || 'food',
					name: name.trim(),
					name_bn: nameBn.trim() || undefined,
					description: description.trim() || undefined,
					ai_description: aiDescription.trim() || undefined,
					spice_level: showFoodFields && spiceLevel && spiceLevel !== 'none' ? spiceLevel : undefined,
					shelf_life_days: Number(shelfLifeDays) > 0 ? Number(shelfLifeDays) : null,
					requires_prescription: Boolean(requiresPrescription),
					generic_name: genericName.trim() || undefined,
					dosage_strength: dosageStrength.trim() || undefined,
					storage_type: storageType.trim() || undefined,
					warranty_text: warrantyText.trim() || undefined,
					slug: seoSlug.trim(),
					meta_title: metaTitle.trim(),
					meta_description: metaDescription.trim(),
					meta_keywords: metaKeywords,
					images: imageUrls,
					image_url: imageUrls[0] || '',
					default_price: Math.max(0, Number(basePrice) || 0),
					currency: selectedStoreCurrency,
					unit: resolvedUnit || undefined,
					unit_value: Number(unitValue) > 0 ? Number(unitValue) : null,
					brand_id: brandId || undefined,
					brand: brand.trim() || undefined,
					sku: sku.trim() || undefined,
					barcode: barcode.trim() || undefined,
					dietary_tags: dietaryTags,
					allergens,
					is_active: Boolean(isAvailable),
					master_category_id: categoryId || null,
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
					addons: addons
						.filter((a) => a.name.trim())
						.map((a) => ({
							name: a.name.trim(),
							name_bn: a.name_bn.trim(),
							price: Number(a.price) || 0,
							is_available: a.is_available !== false
						})),
					sku_variants: skuVariants
						.filter((v) => v.name.trim())
						.map((v, idx) => ({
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
						}))
				};

				const res = isDetachingToMaster && productId
					? await api.post(`/admin/catalog/products/${productId}/move-to-master`, masterPayload)
					: mode === 'edit' && productId
						? await api.put(`/admin/catalog/master-products/${productId}`, masterPayload)
						: await api.post('/admin/catalog/master-products', masterPayload);

				if (res.success) {
					toast.success(
						isDetachingToMaster
							? 'Product moved to Master Catalog'
							: mode === 'edit'
								? 'Master product updated'
								: 'Product saved to Master Catalog'
					);
					goto('/admin/catalog/products?tab=unassigned');
				} else {
					const fallback = isDetachingToMaster
						? 'Could not move product to Master Catalog. Please try again.'
						: 'Could not save Master Product. Please try again.';
					const msg = sanitizeErrorMessage(res.error || res.message, fallback);
					const mapped = mapApiErrorToField(msg, {
						name: /name/i,
						base_price: /price/i,
						image_url: /image_url|image/i,
						sku: /sku|barcode/i,
						category: /category/i,
						vertical: /vertical/i
					});
					if (mapped) {
						fieldErrors = { [mapped.field]: mapped.message };
						void scrollToFirstError(fieldErrors);
					}
					toast.error(msg);
				}
				return;
			}

			// STORE PRODUCT CREATE OR EDIT
			const matchedUnitObj = unitGroups
				.flatMap((g) => g.units || [])
				.find((u) => u.code === resolvedUnit || u.label === resolvedUnit);

			const payload = {
				merchant_id: merchantId,
				merchant_ids: mode === 'create' && selectedMerchantIds.length > 0 ? selectedMerchantIds : undefined,
				category_id: categoryId || null,
				category_ids: selectedCategoryIds,
				name: name.trim(),
				name_bn: nameBn.trim(),
				short_name: shortName.trim(),
				spice_level: showFoodFields && spiceLevel && spiceLevel !== 'none' ? spiceLevel.trim() : '',
				ai_description: aiDescription.trim(),
				unit: resolvedUnit,
				unit_id: matchedUnitObj?.id || null,
				unit_value: Number(unitValue) > 0 ? Number(unitValue) : null,
				description: description.trim(),
				description_bn: descriptionBn.trim(),
				image_urls: imageUrls,
				image_url: imageUrls[0] || '',
				video_url: videoUrl.trim(),
				reel_id: reelId || null,
				currency: selectedStoreCurrency,
				base_price: Math.max(0, Number(basePrice) || 0),
				compare_at_price: Number(compareAtPrice) || 0,
				discount_mode: discountMode,
				discount_tiers: tiersMajorToMinor(discountMode, discountTiers),
				discount_starts_at: dateTimeLocalToIso(discountStartsAt),
				discount_ends_at: dateTimeLocalToIso(discountEndsAt),
				discount_reason: discountReason.trim(),
				cost_price: Number(costPrice) || 0,
				sku: sku.trim(),
				barcode: barcode.trim(),
				brand: brand.trim(),
				brand_id: brandId || undefined,
				stock_quantity: trackStock ? Number(stockQuantity) || 0 : 0,
				track_stock: Boolean(trackStock),
				is_available: Boolean(isAvailable),
				is_featured: Boolean(isFeatured),
				prep_time_min: Number(prepTimeMin) > 0 ? Number(prepTimeMin) : 20,
				sort_order: Number(sortOrder) || 0,
				dietary_tags: showFoodFields || activeVerticalSlug === 'grocery_mart' ? dietaryTags : [],
				allergens: showFoodFields ? allergens : [],
				is_global_shippable: Boolean(isGlobalShippable),
				global_price: isGlobalShippable && Number(globalPrice) > 0 ? Number(globalPrice) : 0,
				global_currency: globalCurrency,
				shipping_category: isGlobalShippable ? shippingCategory : '',
				country_of_origin: countryOfOrigin.trim().toUpperCase().slice(0, 2),
				shipping_weight_gram: Number(shippingWeightGram) || 0,
				shelf_life_days: Number(shelfLifeDays) || 0,
				requires_prescription: Boolean(requiresPrescription),
				generic_name: genericName.trim() || undefined,
				dosage_strength: dosageStrength.trim() || undefined,
				storage_type: storageType.trim() || undefined,
				warranty_text: warrantyText.trim() || undefined,
				slug: seoSlug.trim() || undefined,
				meta_title: metaTitle.trim(),
				meta_description: metaDescription.trim(),
				meta_keywords: metaKeywords,
				modifier_groups: modifierGroups
					.filter((g) => g.name.trim())
					.map((g) => ({
						name: g.name.trim(),
						is_mandatory: Boolean(g.is_mandatory),
						selection_type: g.selection_type === 'multiple' ? 'multiple' : 'single',
						min_select: g.selection_type === 'single' ? (g.is_mandatory ? 1 : 0) : Number(g.min_select) || 0,
						max_select: g.selection_type === 'single' ? 1 : Math.max(1, Number(g.max_select) || g.options.length || 1),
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
						max_select: g.selection_type === 'single' ? 1 : Math.max(1, Number(g.max_select) || g.options.length || 1),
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

			const saveRes =
				mode === 'edit' && productId
					? await api.put<{ id?: string }>(`/admin/catalog/products/${productId}`, payload)
					: await api.post<{ id?: string }>('/admin/catalog/products', payload);

			if (!saveRes.success) {
				const msg = sanitizeErrorMessage(saveRes.message || saveRes.error, 'Could not save product. Please check the highlighted fields and try again.');
				const mapped = mapApiErrorToField(msg, {
					name: /name/i,
					merchant_id: /merchant|store/i,
					base_price: /price/i,
					image_url: /image_url|image/i,
					sku: /sku|barcode/i,
					category: /category/i,
					cuisines: /cuisine/i
				});
				if (mapped) {
					fieldErrors = { [mapped.field]: mapped.message };
					void scrollToFirstError(fieldErrors);
				}
				toast.error(msg);
				return;
			}

			const targetId = mode === 'edit' ? productId : saveRes.data?.id || '';
			if (targetId) {
				if (useCustomCommission) {
					const scale = commTierBasis === 'quantity' ? 1 : 100;
					const builtTiers =
						commCalcType === 'tiered'
							? commTiers
									.map((td) => {
										const minM = parseFloat(td.min_major);
										const maxM = td.max_major.trim() === '' ? null : parseFloat(td.max_major);
										const rv = parseFloat(td.rate_value);
										return {
											min_amount: Math.round(minM * scale),
											max_amount: maxM === null ? null : Math.round(maxM * scale),
											rate_type: td.rate_type,
											rate_value: td.rate_type === 'flat_amount' ? Math.round(rv * 100) : rv
										};
									})
									.sort((a, b) => a.min_amount - b.min_amount)
							: [];
					const commPayload = {
						name: `${name.trim()} — Product Commission`,
						rule_type: 'product',
						product_id: targetId,
						merchant_id: merchantId || undefined,
						calc_type: commCalcType,
						tier_basis: commTierBasis,
						apply_per: commApplyPer,
						commission_pct: commCalcType === 'percentage' ? Number(commPct) || 0 : 0,
						flat_amount: commCalcType === 'flat_amount' ? Math.round((Number(commFlatMajor) || 0) * 100) : 0,
						tiers: builtTiers,
						is_active: true,
						priority: 60
					};
					try {
						if (productCommissionId) {
							await api.put(`/admin/commission-rules/${productCommissionId}`, commPayload);
						} else {
							await api.post('/admin/commission-rules', commPayload);
						}
					} catch {
						toast.warning('Product saved, but custom commission rule could not be updated.');
					}
				} else if (productCommissionId) {
					try {
						await api.put(`/admin/commission-rules/${productCommissionId}`, { is_active: false });
					} catch {
						// Non-blocking
					}
				}
			}
			if (targetId && showFoodFields && (mode === 'edit' || selectedCuisineIds.length > 0)) {
				const validCuisineSet = new Set(allCuisines.map((c) => c.id));
				const cleanCuisineIds =
					validCuisineSet.size > 0
						? selectedCuisineIds.filter((id) => validCuisineSet.has(id))
						: [];
				try {
					const cuiRes = await api.put(`/admin/catalog/products/${targetId}/cuisines`, {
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
			}

			toast.success(
				mode === 'edit'
					? 'Product updated successfully'
					: selectedMerchantIds.length > 1
						? `Product created across ${selectedMerchantIds.length} stores`
						: 'Product created successfully'
			);
			goto('/admin/catalog/products');
		} catch (err: any) {
			const fallback = isDetachingToMaster
				? 'Could not move product to Master Catalog. Please try again.'
				: 'Could not save product. Please try again.';
			const msg = sanitizeErrorMessage(err?.message, fallback);
			const mapped = mapApiErrorToField(msg, {
				name: /name/i,
				merchant_id: /merchant|store/i,
				base_price: /price/i,
				image_url: /image_url|image/i,
				sku: /sku|barcode/i,
				category: /category/i,
				vertical: /vertical/i,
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

	async function handleGenerateAIImage() {
		if (generatingImage) return;
		if (!name.trim()) {
			fieldErrors = { ...fieldErrors, name: 'Enter a product name first to generate an AI studio photo.' };
			toast.error('Enter a product name first to generate an AI image.');
			void scrollToFirstError(fieldErrors);
			return;
		}
		generatingImage = true;
		try {
			const res = await api.post<{ url?: string; model_used?: string }>('/admin/ai/generate-product-image', {
				name: name.trim(),
				vertical: activeVerticalSlug || masterVertical || 'food',
				description: description.trim(),
				brand: brand.trim()
			});
			if (res.success && res.data?.url) {
				if (!imageUrls.includes(res.data.url)) {
					imageUrls = [...imageUrls, res.data.url];
				}
				toast.success('AI studio product image generated');
			} else {
				toast.error(sanitizeErrorMessage(res.error || res.message, 'Could not generate image right now.'));
			}
		} catch (err: any) {
			toast.error(sanitizeErrorMessage(err?.message, 'AI image generation failed. Please try again.'));
		} finally {
			generatingImage = false;
		}
	}

	onMount(() => {
		void verticalsTree.load();
		void loadInitialData();
	});
</script>

<svelte:head>
	<title>{pageTitle} | KAZI Admin</title>
</svelte:head>

<form onsubmit={handleSubmit} class="mx-auto max-w-6xl space-y-5 pb-12">
	<!-- Sticky Action Header -->
	<div class="flex flex-wrap items-center justify-between gap-3">
		<div class="flex items-center gap-3">
			<Button type="button" variant="outline" size="sm" href={backHref}>
				<ArrowLeft class="mr-1.5 h-4 w-4" />
				Back
			</Button>
			<div>
				<h1 class="flex items-center gap-2 text-xl font-bold text-slate-900 dark:text-white">
					<Package class="h-5 w-5 text-[#5B4DFF]" />
					{pageTitle}
				</h1>
				<p class="text-xs text-slate-500 dark:text-slate-400">
					{isMasterMode
						? 'Store-independent Master Catalog item — assign to one or more merchants anytime'
						: 'Configure details, categories, gallery, pricing, modifiers & global shipping'}
				</p>
			</div>
		</div>

		<Button type="submit" disabled={saving || loading} class="bg-[#5B4DFF] text-white hover:bg-[#493CE8] cursor-pointer">
			{#if saving}
				<Loader2 class="mr-1.5 h-4 w-4 animate-spin" />
			{:else}
				<Save class="mr-1.5 h-4 w-4" />
			{/if}
			{submitLabel}
		</Button>
	</div>

	{#if loading}
		<div class="flex items-center justify-center py-24">
			<Loader2 class="h-7 w-7 animate-spin text-[#5B4DFF]" />
		</div>
	{:else}
		<div class="grid gap-5 lg:grid-cols-12">
			<!-- LEFT COLUMN (8 cols) -->
			<div class="min-w-0 space-y-5 lg:col-span-8">
				<!-- 1. Basic Details -->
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
										name = res.title;
										description = res.description;
										if (res.suggested_tags?.length) {
											dietaryTags = res.suggested_tags.slice(0, 5);
										}
										if (res.suggested_allergens?.length) {
											allergens = res.suggested_allergens.slice(0, 6);
										}
										if (res.suggested_spice_level) {
											spiceLevel = res.suggested_spice_level;
										}
									}}
								/>
							</div>
							<Input
								id="p-name"
								bind:value={name}
								placeholder="e.g. Basmati Mutton Kacchi Biryani"
								class={fieldErrorClass(Boolean(fieldErrors.name))}
								oninput={() => (fieldErrors = { ...fieldErrors, name: '' })}
								required
							/>
							<UniversalSpellingGuard
								{name}
								vertical={stores.find((s) => s.id === merchantId)?.business_type || ''}
								isStoreForm={!isMasterMode}
								onApplyCanonical={(p) => {
									name = p.name;
									if (p.nameBn && !nameBn.trim()) nameBn = p.nameBn;
									if (p.shortName && !shortName.trim()) shortName = p.shortName;
									if (p.description && !description.trim()) description = p.description;
								}}
								onKeepStoreNameLinkMaster={(p) => {
									if (p.shortName && !shortName.trim()) shortName = p.shortName;
								}}
							/>
							{#if fieldErrors.name}
								<p class="mt-1 text-xs font-medium text-red-600">{fieldErrors.name}</p>
							{/if}
						</div>

						<div class="grid grid-cols-1 gap-3 sm:grid-cols-2 {!isMasterMode && showFoodFields ? 'xl:grid-cols-3' : ''}">
							{#if !isMasterMode && showFoodFields}
								<div class="min-w-0">
									<label class="mb-1 block text-xs font-medium text-slate-700 dark:text-slate-300" for="p-short-name">
										Kitchen Short Name (KOT)
									</label>
									<Input id="p-short-name" bind:value={shortName} placeholder="e.g. CHK TK MOS" class="min-w-0 w-full" />
								</div>
							{/if}

							<div class="min-w-0">
								<div class="mb-1 flex items-center justify-between gap-2">
									<span class="block text-xs font-medium text-slate-700 dark:text-slate-300">
										Brand (optional)
									</span>
									<a
										href="/admin/catalog/brands"
										class="text-[11px] font-semibold text-[#5B4DFF] hover:underline shrink-0"
									>
										Manage Brands →
									</a>
								</div>
								<BrandPicker
									endpoint="/admin/catalog/brands"
									verticalSlug={activeVerticalSlug}
									bind:brandId={brandId}
									bind:brandName={brand}
									placeholder="Select or create brand..."
								/>
							</div>

							<div class="min-w-0 {!isMasterMode && showFoodFields ? 'sm:col-span-2 xl:col-span-1' : ''}">
								<label class="mb-1 block text-xs font-medium text-slate-700 dark:text-slate-300" for="p-unit">
									Unit (Grouped)
								</label>
								<div class="grid grid-cols-[76px_minmax(0,1fr)] items-center gap-2">
									<Input id="p-unit-val" type="number" step="any" min="0" bind:value={unitValue} placeholder="Qty" class="h-10 w-full min-w-0 rounded-xl" />
									<UnitPicker
										id="p-unit"
										{unitGroups}
										bind:value={unit}
										allowCustom
										placeholder="Select Unit"
										onchange={() => (loadedUnitRaw = '')}
									/>
								</div>
								{#if unit === '__custom__'}
									<Input
										id="p-custom-unit"
										bind:value={customUnit}
										placeholder="e.g. 1 pack / 500g"
										class="mt-2 h-8.5 text-xs"
									/>
								{/if}
							</div>
						</div>

						<div>
							<label class="mb-1 block text-xs font-medium text-slate-700 dark:text-slate-300" for="p-desc">
								Description
							</label>
							<Textarea
								id="p-desc"
								rows={3}
								bind:value={description}
								placeholder="Enter ingredients, preparation style, portion size, and highlights..."
							/>
						</div>

						{#if showFoodFields}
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
						{/if}
					</CardContent>
				</Card>

				{#if !isMasterMode}
					<ProductReelField bind:videoUrl bind:reelId {merchantId} mode="admin" />
				{/if}

				<!-- 2. Categories (Parent → Child → Sub-Child) -->
				<Card class="border-slate-200/80 dark:border-slate-800">
					<CardHeader class="pb-3">
						<CardTitle class="flex items-center gap-2 text-sm font-bold">
							<Layers class="h-4 w-4 text-[#5B4DFF]" />
							Categories (Parent → Child → Sub-Child)
						</CardTitle>
					</CardHeader>
					<CardContent>
						{#if availableCategories.length === 0}
							<div class="rounded-xl border border-amber-200 bg-amber-50/80 dark:border-amber-500/30 dark:bg-amber-950/25 p-4 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
								<div class="space-y-0.5">
									<p class="text-xs font-bold text-amber-900 dark:text-amber-200">
										Categories for this business type haven't been configured yet
									</p>
									<p class="text-[11px] text-amber-800/80 dark:text-amber-300/80">
										Create at least one category for this {isMasterMode ? 'vertical' : 'store'} so products can be organized cleanly.
									</p>
								</div>
								<a
									href={isMasterMode
										? '/admin/catalog/categories'
										: merchantId
											? `/admin/catalog/categories/create?merchant=${merchantId}`
											: '/admin/catalog/categories'}
									class="inline-flex h-9 items-center justify-center gap-1.5 rounded-xl bg-indigo-600 px-3.5 text-xs font-bold text-white hover:bg-indigo-700 transition-colors shrink-0"
								>
									Manage Categories →
								</a>
							</div>
						{:else}
							<CategoryTreePicker
								categories={availableCategories}
								multi={!isMasterMode}
								bind:primaryId={categoryId}
								bind:selectedIds={selectedCategoryIds}
								verticalLabel={isMasterMode ? masterVertical : (stores.find((s) => s.id === merchantId)?.business_type || '')}
							/>
						{/if}
					</CardContent>
				</Card>

				<!-- 3. Multi-Image Gallery -->
				<Card
					data-field="image_url"
					class="border-slate-200/80 dark:border-slate-800 {fieldErrorClass(Boolean(fieldErrors.image_url))}"
				>
					<CardHeader class="flex flex-row items-center justify-between pb-3">
						<CardTitle class="flex items-center gap-2 text-sm font-bold">
							<ImagePlus class="h-4 w-4 text-[#5B4DFF]" />
							{`Image Gallery (${imageUrls.length})`}
						</CardTitle>
						<div class="flex items-center gap-2">
							<Button
								type="button"
								size="sm"
								variant="outline"
								disabled={generatingImage}
								onclick={handleGenerateAIImage}
								class="border-violet-200 bg-violet-50/80 text-violet-700 hover:bg-violet-100 hover:text-violet-800 cursor-pointer"
							>
								{#if generatingImage}
									<Loader2 class="mr-1.5 h-3.5 w-3.5 animate-spin" />
									Generating...
								{:else}
									<Sparkles class="mr-1.5 h-3.5 w-3.5" />
									AI Generate Image
								{/if}
							</Button>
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
						{#if fieldErrors.image_url}
							<p class="text-xs font-medium text-red-600">{fieldErrors.image_url}</p>
						{/if}
						{#if imageUrls.length > 0}
							<div class="grid grid-cols-2 gap-3 sm:grid-cols-4">
								{#each imageUrls as url, idx (url + idx)}
									<div class="group relative overflow-hidden rounded-xl border border-slate-200 bg-slate-50 dark:border-slate-700 dark:bg-slate-800">
										<img src={mediaUrl(url)} alt={name || 'Product'} class="h-28 w-full object-cover" />
										{#if idx === 0}
											<span class="absolute top-1.5 left-1.5 rounded-md bg-emerald-600 px-1.5 py-0.5 text-[10px] font-bold text-white">
												Cover
											</span>
										{:else}
											<button
												type="button"
												onclick={() => setPrimaryImage(idx)}
												class="absolute top-1.5 left-1.5 rounded-md bg-slate-900/75 px-1.5 py-0.5 text-[10px] font-semibold text-white opacity-0 transition group-hover:opacity-100 cursor-pointer"
											>
												Set Cover
											</button>
										{/if}
										<button
											type="button"
											onclick={() => removeImage(idx)}
											class="absolute top-1.5 right-1.5 flex h-6 w-6 items-center justify-center rounded-full bg-rose-600 text-white shadow-xs cursor-pointer"
											aria-label="Remove image"
										>
											<X class="h-3.5 w-3.5" />
										</button>
										{#if imageUrls.length > 1}
											<div class="absolute bottom-1.5 right-1.5 flex items-center gap-1 opacity-0 transition group-hover:opacity-100">
												<button
													type="button"
													disabled={idx === 0}
													onclick={() => moveImage(idx, -1)}
													class="flex h-6 w-6 items-center justify-center rounded-md bg-slate-900/80 text-white text-xs font-bold disabled:opacity-35 cursor-pointer"
													aria-label="Move image left"
													title="Move left"
												>
													←
												</button>
												<button
													type="button"
													disabled={idx === imageUrls.length - 1}
													onclick={() => moveImage(idx, 1)}
													class="flex h-6 w-6 items-center justify-center rounded-md bg-slate-900/80 text-white text-xs font-bold disabled:opacity-35 cursor-pointer"
													aria-label="Move image right"
													title="Move right"
												>
													→
												</button>
											</div>
										{/if}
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

				<!-- 4. Pricing, Discount & Stock -->
				<Card class="border-slate-200/80 dark:border-slate-800">
					<CardHeader class="flex flex-row items-center justify-between pb-3">
						<CardTitle class="text-sm font-bold">
							Pricing, Discount & Stock ({selectedStoreCurrency})
						</CardTitle>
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
						<div data-field="base_price">
							<ProductPricingSection
								bind:basePrice
								bind:compareAtPrice
								bind:costPrice
								bind:discountMode
								bind:discountTiers
								bind:discountStartsAt
								bind:discountEndsAt
								bind:hasError={pricingHasError}
								unitLabel={(unit === '__custom__' ? customUnit : unit) || 'pcs'}
								currencySymbol={selectedCurrencySymbol}
								hideCompareAndCost={isMasterMode}
								{showValidation}
							/>
							{#if fieldErrors.base_price}
								<p class="mt-1 text-xs font-medium text-red-600">{fieldErrors.base_price}</p>
							{/if}
						</div>

						<div class="grid gap-3 sm:grid-cols-2">
							{#if !isMasterMode}
								<div>
									<label class="mb-1 block text-xs font-medium text-slate-700 dark:text-slate-300" for="p-disc-reason">
										Discount Reason
									</label>
									<Input id="p-disc-reason" bind:value={discountReason} placeholder="e.g. Weekend Offer" />
								</div>
								<div>
									<label class="mb-1 block text-xs font-medium text-slate-700 dark:text-slate-300" for="p-prep">
										{showFoodFields ? 'Kitchen Preparation Time (min)' : 'Packaging / Ready Time (min)'}
									</label>
									<Input id="p-prep" type="number" min="0" max="240" bind:value={prepTimeMin} />
								</div>
							{/if}
							<div>
								<label class="mb-1 block text-xs font-medium text-slate-700 dark:text-slate-300" for="p-sku">
									SKU Code
								</label>
								<Input id="p-sku" bind:value={sku} placeholder="e.g. KB-KACHI-01" class="font-mono" />
							</div>
							<div>
								<label class="mb-1 block text-xs font-medium text-slate-700 dark:text-slate-300" for="p-barcode">
									Barcode (EAN / UPC)
								</label>
								<Input id="p-barcode" bind:value={barcode} placeholder="e.g. 8941100310123" class="font-mono" />
							</div>
						</div>

						{#if !isMasterMode}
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
						{/if}
					</CardContent>
				</Card>

				<!-- 4b. Platform Commission -->
				<Card class="border-slate-200/80 dark:border-slate-800" data-field="commission_tiers">
					<CardHeader class="flex flex-row items-center justify-between gap-3 pb-3">
						<CardTitle class="flex items-center gap-2 text-sm font-bold">
							<BadgeDollarSign class="h-4 w-4 text-emerald-600 dark:text-emerald-400" />
							Platform Commission
						</CardTitle>
						{#if !isMasterMode}
							<div class="inline-flex rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-100 dark:bg-slate-800 p-0.5 text-[11px] font-bold">
								<button
									type="button"
									onclick={() => (useCustomCommission = false)}
									class="px-2.5 py-1 rounded-lg cursor-pointer transition-colors {!useCustomCommission
										? 'bg-white dark:bg-slate-900 text-slate-900 dark:text-white shadow-2xs'
										: 'text-slate-500 dark:text-slate-400'}"
								>
									Inherit Default
								</button>
								<button
									type="button"
									onclick={() => (useCustomCommission = true)}
									class="px-2.5 py-1 rounded-lg cursor-pointer transition-colors {useCustomCommission
										? 'bg-[#5B4DFF] text-white shadow-2xs'
										: 'text-slate-500 dark:text-slate-400'}"
								>
									Custom Rule
								</button>
							</div>
						{/if}
					</CardHeader>
					<CardContent>
						{#if isMasterMode}
							<div class="rounded-xl border border-slate-200/80 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-900/50 px-3.5 py-3 text-xs text-slate-600 dark:text-slate-400">
								Master Catalog templates inherit each store&apos;s Category, Store, or Global commission rate when imported by a merchant.
							</div>
						{:else if !useCustomCommission}
							<div class="flex flex-wrap items-center justify-between gap-2 rounded-xl border border-slate-200/80 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-900/50 px-3.5 py-3 text-xs">
								<span class="text-slate-600 dark:text-slate-300">
									Inheriting active <strong class="text-slate-900 dark:text-white">Category → Store → Zone → Global</strong> commission rule.
								</span>
								<button
									type="button"
									onclick={() => (useCustomCommission = true)}
									class="text-xs font-bold text-[#5B4DFF] dark:text-indigo-400 hover:underline cursor-pointer"
								>
									Override for this product →
								</button>
							</div>
						{:else}
							<CommissionModeEditor
								bind:calcType={commCalcType}
								bind:tierBasis={commTierBasis}
								bind:applyPer={commApplyPer}
								bind:commissionPct={commPct}
								bind:flatAmountMajor={commFlatMajor}
								bind:tiers={commTiers}
								currencyCode={selectedStoreCurrency}
								currencySymbol={selectedCurrencySymbol}
								samplePriceMajor={Number(basePrice) > 0 ? Number(basePrice) : 500}
								errors={{ tiers: fieldErrors.commission_tiers }}
								onClearError={() => {
									if (fieldErrors.commission_tiers) {
										const next = { ...fieldErrors };
										delete next.commission_tiers;
										fieldErrors = next;
									}
								}}
							/>
						{/if}
					</CardContent>
				</Card>

				<!-- 5. Modifier / Option Groups -->
				<Card class="border-slate-200/80 dark:border-slate-800" data-field="modifier_groups">
					<CardHeader class="flex flex-row items-center justify-between pb-3">
						<CardTitle class="flex items-center gap-2 text-sm font-bold">
							<SlidersHorizontal class="h-4 w-4 text-[#5B4DFF]" />
							{`Modifier & Option Groups (${modifierGroups.length})`}
						</CardTitle>
					</CardHeader>
					<CardContent>
						{#if fieldErrors.modifier_groups}
							<p class="mb-2 text-xs font-medium text-red-600">{fieldErrors.modifier_groups}</p>
						{/if}
						<ModifierGroupEditor bind:groups={modifierGroups} {showValidation} />
					</CardContent>
				</Card>

				<!-- 6. Retail SKU Variants -->
				<SkuVariantEditor
					bind:variants={skuVariants}
					currencySymbol={selectedCurrencySymbol}
					defaultPrice={Number(basePrice) || 0}
				/>

				<!-- 7. Add-ons / Extras -->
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
								No add-ons configured (e.g. Extra Cheese +{selectedStoreCurrency === 'BDT' ? '৳40' : selectedStoreCurrency === 'GBP' ? '£1.50' : `${selectedStoreCurrency} 1.50`}).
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

				<!-- SEO & Search Metadata -->
				<SeoMetadataSection
					bind:slug={seoSlug}
					bind:metaTitle
					bind:metaDescription
					bind:metaKeywords
					sourceName={name}
					sourceDescription={description}
					urlPrefix="/products/"
				/>
			</div>

			<!-- RIGHT COLUMN (4 cols) -->
			<div class="min-w-0 space-y-5 lg:col-span-4">
				<!-- 1. Store & Visibility -->
				<Card class="border-slate-200/80 dark:border-slate-800">
					<CardHeader class="pb-3">
						<CardTitle class="flex items-center gap-2 text-sm font-bold">
							<Layers class="h-4 w-4 text-[#5B4DFF]" />
							Store & Visibility
						</CardTitle>
					</CardHeader>
					<CardContent class="space-y-3">
						{#if mode === 'edit' && catalogKind === 'master'}
							<div class="space-y-2.5">
								<div class="inline-flex w-full items-center gap-2 rounded-xl border border-indigo-200 bg-indigo-50/80 px-3 py-2 text-xs font-bold text-indigo-700">
									<Layers class="h-4 w-4 shrink-0" />
									<span>Master Catalog (Store-Independent)</span>
								</div>
								<div>
									<label class="mb-1.5 block text-xs font-medium text-slate-700 dark:text-slate-300" for="master-vertical-edit">
										Target Vertical / Business Type *
									</label>
									<Select.Root
										type="single"
										value={masterVertical}
										onValueChange={(v) => {
											if (!v || v === masterVertical) return;
											masterVertical = v;
											categoryId = '';
											selectedCategoryIds = [];
										}}
									>
										<Select.Trigger
											id="master-vertical-edit"
											class="h-10 w-full rounded-xl border border-slate-200 bg-white px-3 text-xs font-semibold text-slate-800 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100"
										>
											{MASTER_VERTICALS.find((mv) => mv.value === masterVertical)?.label || 'Select vertical'}
										</Select.Trigger>
										<Select.Content>
											{#each MASTER_VERTICALS as mv (mv.value)}
												<Select.Item value={mv.value} label={mv.label}>{mv.label}</Select.Item>
											{/each}
										</Select.Content>
									</Select.Root>
								</div>
								<Button
									type="button"
									variant="outline"
									size="sm"
									href="/admin/catalog/products?tab=unassigned"
									class="w-full gap-1.5 text-xs font-bold"
								>
									<Store class="h-3.5 w-3.5" />
									Assign to Stores
								</Button>
							</div>
						{:else}
							<div data-field="merchant_id">
								{#if mode === 'create'}
									<div class="mb-1.5 flex items-center justify-between gap-2">
										<span class="block text-xs font-medium text-slate-700 dark:text-slate-300">
											Stores / Merchants <span class="text-rose-500">*</span> ({selectedMerchantIds.length === 0 ? 'Select at least 1 store' : `${selectedMerchantIds.length} selected`})
										</span>
										{#if selectedMerchantIds.length > 0 && catalogKind !== 'store'}
											<button
												type="button"
												onclick={() => {
													const prevStore = stores.find((s) => s.id === merchantId);
													const prevVert = normalizeVerticalSlug(prevStore?.service_slugs?.[0] || prevStore?.business_type || 'food');
													if (prevVert) masterVertical = prevVert;
													selectedMerchantIds = [];
													merchantId = '';
													lastMerchantId = '';
													categoryId = '';
													selectedCategoryIds = [];
													lastWasMaster = true;
												}}
												class="text-[11px] font-bold text-slate-500 hover:text-rose-600 cursor-pointer"
											>
												Clear
											</button>
										{/if}
									</div>
									<Input
										bind:value={storeSearch}
										placeholder="Search stores (select 1 or more)..."
										class="mb-2 h-8.5 text-xs"
									/>
									<div class="max-h-40 space-y-1 overflow-y-auto rounded-xl border p-2 dark:bg-slate-900/50 {fieldErrors.merchant_id ? 'border-rose-400 bg-rose-50/40 dark:border-rose-500/70' : 'border-slate-200 bg-slate-50/70 dark:border-slate-700'}">
										{#each stores.filter((s) => !storeSearch.trim() || s.business_name.toLowerCase().includes(storeSearch.trim().toLowerCase())) as store (store.id)}
											{@const checked = selectedMerchantIds.includes(store.id)}
											<label class="flex cursor-pointer items-center justify-between gap-2 rounded-lg px-2 py-1.5 text-xs transition hover:bg-white dark:hover:bg-slate-800 {checked ? 'bg-indigo-50/90 font-semibold text-indigo-800 dark:bg-indigo-950/50 dark:text-indigo-200' : 'text-slate-700 dark:text-slate-300'}">
												<span class="flex items-center gap-2 min-w-0">
													<input
														type="checkbox"
														{checked}
														onchange={() => {
															fieldErrors = { ...fieldErrors, merchant_id: '' };
															const next = checked
																? selectedMerchantIds.filter((id) => id !== store.id)
																: [...selectedMerchantIds, store.id];
															selectedMerchantIds = next;
															const prevId = merchantId;
															merchantId = next[0] || '';
															const nowMaster = !merchantId;
															if (nowMaster !== lastWasMaster) {
																if (nowMaster && prevId) {
																	const prevStore = stores.find((s) => s.id === prevId);
																	const prevVert = normalizeVerticalSlug(prevStore?.service_slugs?.[0] || prevStore?.business_type || 'food');
																	if (prevVert) masterVertical = prevVert;
																}
																categoryId = '';
																selectedCategoryIds = [];
																lastWasMaster = nowMaster;
															} else if (categoryId && !treeContainsId(availableCategories, categoryId)) {
																categoryId = '';
																selectedCategoryIds = [];
															}
															lastMerchantId = merchantId;
														}}
														class="h-3.5 w-3.5 rounded accent-[#5B4DFF]"
													/>
													<span class="truncate">{store.business_name}</span>
												</span>
												{#if store.business_type}
													<span class="shrink-0 text-[10px] text-slate-400">{store.business_type}</span>
												{/if}
											</label>
										{/each}
									</div>
									{#if fieldErrors.merchant_id}
										<p class="mt-1.5 text-xs font-semibold text-rose-600 dark:text-rose-400">
											{fieldErrors.merchant_id}
										</p>
									{/if}
								{:else}
									<label class="mb-1.5 block text-xs font-medium text-slate-700 dark:text-slate-300" for="restaurant-select">
										Restaurant / Store <span class="text-rose-500">*</span>
									</label>
									<StorePicker
										id="restaurant-select"
										{stores}
										bind:value={merchantId}
										invalid={Boolean(fieldErrors.merchant_id)}
										emptyLabel="Select a Store..."
										onchange={() => {
											fieldErrors = { ...fieldErrors, merchant_id: '' };
											const nowMaster = !merchantId;
											if (nowMaster !== lastWasMaster) {
												if (nowMaster && lastMerchantId) {
													const prevStore = stores.find((s) => s.id === lastMerchantId);
													const prevVert = normalizeVerticalSlug(prevStore?.service_slugs?.[0] || prevStore?.business_type || 'food');
													if (prevVert) masterVertical = prevVert;
												}
												categoryId = '';
												selectedCategoryIds = [];
												lastWasMaster = nowMaster;
											} else if (categoryId && !treeContainsId(availableCategories, categoryId)) {
												categoryId = '';
												selectedCategoryIds = [];
											}
											lastMerchantId = merchantId;
										}}
									/>
									{#if fieldErrors.merchant_id}
										<p class="mt-1.5 text-xs font-semibold text-rose-600 dark:text-rose-400">
											{fieldErrors.merchant_id}
										</p>
									{/if}
									{#if !isMasterMode && productId}
										<div class="mt-3 rounded-xl border border-slate-200/80 bg-slate-50/70 p-2.5 dark:border-slate-800 dark:bg-slate-900/40 space-y-2">
											<div class="flex items-center justify-between gap-2">
												<span class="text-[11px] font-bold text-slate-700 dark:text-slate-200">
													Assign to Additional Stores
												</span>
												{#if extraAssignIds.length > 0}
													<Button
														type="button"
														size="sm"
														disabled={assigningExtra}
														onclick={async () => {
															assigningExtra = true;
															try {
																const res = await api.post<{ assigned?: number; skipped?: number }>(
																	`/admin/catalog/products/${productId}/assign`,
																	{ merchant_ids: extraAssignIds }
																);
																if (res.success) {
																	toast.success(`Assigned to ${res.data?.assigned ?? extraAssignIds.length} store(s)`);
																	extraAssignIds = [];
																} else {
																	toast.error(res.message || res.error || 'Could not assign stores');
																}
															} catch {
																toast.error('Could not assign stores');
															} finally {
																assigningExtra = false;
															}
														}}
														class="h-7 px-2.5 text-[11px] font-bold bg-[#5B4DFF] text-white hover:bg-[#493CE8]"
													>
														{assigningExtra ? 'Assigning...' : `Assign (${extraAssignIds.length})`}
													</Button>
												{/if}
											</div>
											<div class="max-h-28 space-y-1 overflow-y-auto">
												{#each stores.filter((s) => s.id !== merchantId) as st (st.id)}
													{@const picked = extraAssignIds.includes(st.id)}
													<label class="flex cursor-pointer items-center gap-2 rounded-lg px-1.5 py-1 text-[11px] hover:bg-white dark:hover:bg-slate-800">
														<input
															type="checkbox"
															checked={picked}
															onchange={() => {
																extraAssignIds = picked
																	? extraAssignIds.filter((id) => id !== st.id)
																	: [...extraAssignIds, st.id];
															}}
															class="h-3.5 w-3.5 rounded accent-[#5B4DFF]"
														/>
														<span class="truncate">{st.business_name}</span>
													</label>
												{/each}
											</div>
										</div>
									{/if}
								{/if}
								{#if fieldErrors.merchant_id}
									<p class="mt-1 text-xs font-medium text-red-600">{fieldErrors.merchant_id}</p>
								{/if}
								{#if isMasterMode}
									<div class="mt-2 inline-flex items-center gap-1.5 rounded-lg border border-indigo-200 bg-indigo-50/80 px-2.5 py-1.5 text-[11px] font-semibold text-indigo-700">
										<Layers class="h-3.5 w-3.5 shrink-0" />
										<span>
											{isDetachingToMaster
												? 'Moving to Master Catalog — will detach from the previous store'
												: 'Saving to Master Catalog — assign to one or more merchants anytime'}
										</span>
									</div>
									<div class="mt-3">
										<label class="mb-1.5 block text-xs font-medium text-slate-700 dark:text-slate-300" for="master-vertical-create">
											Target Vertical / Business Type *
										</label>
										<Select.Root
											type="single"
											value={masterVertical}
											onValueChange={(v) => {
												if (!v || v === masterVertical) return;
												masterVertical = v;
												categoryId = '';
												selectedCategoryIds = [];
											}}
										>
											<Select.Trigger
												id="master-vertical-create"
												class="h-10 w-full rounded-xl border border-slate-200 bg-white px-3 text-xs font-semibold text-slate-800 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100"
											>
												{MASTER_VERTICALS.find((mv) => mv.value === masterVertical)?.label || 'Select vertical'}
											</Select.Trigger>
											<Select.Content>
												{#each MASTER_VERTICALS as mv (mv.value)}
													<Select.Item value={mv.value} label={mv.label}>{mv.label}</Select.Item>
												{/each}
											</Select.Content>
										</Select.Root>
									</div>
								{/if}
							</div>
						{/if}

						<div class="space-y-2.5 pt-2 border-t border-slate-100 dark:border-slate-800">
							<div class="flex items-center justify-between">
								<span class="text-xs font-semibold">
									{isMasterMode ? 'Active in Master Catalog' : 'Available for Order'}
								</span>
								<Switch bind:checked={isAvailable} />
							</div>
							{#if !isMasterMode}
								<div class="flex items-center justify-between">
									<span class="text-xs font-semibold">Featured Product</span>
									<Switch bind:checked={isFeatured} />
								</div>
								<div class="pt-1">
									<label class="mb-1 block text-xs font-medium text-slate-700 dark:text-slate-300" for="p-sort-order">
										Sort Order
									</label>
									<Input id="p-sort-order" type="number" bind:value={sortOrder} placeholder="0" class="h-9 text-xs" />
								</div>
							{/if}
						</div>
					</CardContent>
				</Card>

				{#if !isMasterMode}
					<!-- 2. Global Shipping Controls -->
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
				{/if}

				<!-- Vertical-Specific Attributes (Pharmacy / Grocery / Electronics & Retail) -->
				{#if activeVerticalSlug === 'pharmacy' || activeVerticalSlug === 'grocery_mart' || activeVerticalSlug === 'electronics' || activeVerticalSlug === 'retail'}
					<Card class="border-slate-200/80 dark:border-slate-800">
						<CardHeader class="pb-3">
							<CardTitle class="flex items-center gap-2 text-sm font-bold">
								<SlidersHorizontal class="h-4 w-4 text-[#5B4DFF]" />
								{#if activeVerticalSlug === 'pharmacy'}
									Pharmacy &amp; Dosage Details
								{:else if activeVerticalSlug === 'grocery_mart'}
									Storage &amp; Shelf Life
								{:else}
									Warranty &amp; Spec Details
								{/if}
							</CardTitle>
						</CardHeader>
						<CardContent class="space-y-3">
							{#if activeVerticalSlug === 'pharmacy'}
								<div class="flex items-center justify-between rounded-xl border border-rose-200/70 bg-rose-50/40 px-3 py-2.5">
									<div>
										<div class="text-xs font-bold text-slate-900">Requires Prescription (Rx)</div>
										<div class="text-[11px] text-slate-500">Customers must upload a valid prescription at checkout</div>
									</div>
									<Switch bind:checked={requiresPrescription} />
								</div>
								<div>
									<label class="mb-1 block text-xs font-medium text-slate-700 dark:text-slate-300" for="p-generic">
										Generic Name
									</label>
									<Input id="p-generic" bind:value={genericName} placeholder="e.g. Paracetamol, Omeprazole" class="h-9 text-xs" />
								</div>
								<div>
									<label class="mb-1 block text-xs font-medium text-slate-700 dark:text-slate-300" for="p-dosage">
										Dosage / Strength
									</label>
									<Input id="p-dosage" bind:value={dosageStrength} placeholder="e.g. 500mg, 20mg, 100ml" class="h-9 text-xs" />
								</div>
							{:else if activeVerticalSlug === 'grocery_mart'}
								<div>
									<label class="mb-1 block text-xs font-medium text-slate-700 dark:text-slate-300" for="p-storage">
										Storage Type
									</label>
									<Select.Root
										type="single"
										value={storageType || '__none__'}
										onValueChange={(v) => {
											storageType = v === '__none__' ? '' : v;
										}}
									>
										<Select.Trigger
											id="p-storage"
											class="h-10 w-full rounded-xl border border-slate-200 bg-white px-3 text-xs font-medium text-slate-800 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100"
										>
											{storageType === 'ambient'
												? 'Ambient (Room Temp)'
												: storageType === 'chilled'
													? 'Chilled (Refrigerated)'
													: storageType === 'frozen'
														? 'Frozen'
														: 'Not specified'}
										</Select.Trigger>
										<Select.Content>
											<Select.Item value="__none__" label="Not specified">Not specified</Select.Item>
											<Select.Item value="ambient" label="Ambient (Room Temp)">Ambient (Room Temp)</Select.Item>
											<Select.Item value="chilled" label="Chilled (Refrigerated)">Chilled (Refrigerated)</Select.Item>
											<Select.Item value="frozen" label="Frozen">Frozen</Select.Item>
										</Select.Content>
									</Select.Root>
								</div>
								<div>
									<label class="mb-1 block text-xs font-medium text-slate-700 dark:text-slate-300" for="p-shelf-days">
										Shelf Life (Days)
									</label>
									<Input id="p-shelf-days" type="number" min="0" bind:value={shelfLifeDays} placeholder="e.g. 7, 30, 180" class="h-9 text-xs" />
								</div>
							{:else}
								<div>
									<label class="mb-1 block text-xs font-medium text-slate-700 dark:text-slate-300" for="p-warranty">
										Warranty Information
									</label>
									<Input id="p-warranty" bind:value={warrantyText} placeholder="e.g. 1 Year Official Warranty" class="h-9 text-xs" />
								</div>
							{/if}
						</CardContent>
					</Card>
				{/if}

				<!-- 3. Attributes, Allergens & Cuisines -->
				{#if showFoodFields || activeVerticalSlug === 'grocery_mart'}
					<Card class="border-slate-200/80 dark:border-slate-800">
						<CardHeader class="pb-3">
							<CardTitle class="flex items-center gap-2 text-sm font-bold">
								<Tags class="h-4 w-4 text-emerald-500" />
								Attributes, Allergens & Cuisines
							</CardTitle>
						</CardHeader>
						<CardContent class="space-y-4">
							<FoodAttributesSection
								bind:spiceLevel
								bind:dietaryTags
								bind:allergens
								showSpiceAndAllergens={showFoodFields}
								verticalSlug={activeVerticalSlug}
								manageHref="/admin/catalog/filters-units"
							/>

							{#if !isMasterMode && allCuisines.length > 0}
								<div
									data-field="cuisines"
									class="rounded-xl pt-3 border-t border-slate-100 dark:border-slate-800 transition {fieldErrors.cuisines ? 'border border-red-500 bg-red-50/60 p-2 ring-2 ring-red-500/20' : ''}"
								>
									<p class="mb-1.5 text-[11px] font-semibold text-slate-500 uppercase">Cuisines (max 5)</p>
									{#if fieldErrors.cuisines}
										<p class="mb-2 text-xs font-medium text-red-600">{fieldErrors.cuisines}</p>
									{/if}
									<div class="relative mb-2">
										<input
											type="text"
											bind:value={cuisineSearch}
											placeholder="Search cuisines..."
											class="h-8 w-full rounded-lg border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 px-2.5 pr-7 text-xs text-slate-800 dark:text-slate-100 placeholder:text-slate-400 outline-none focus:border-[#5B4DFF]"
										/>
										{#if cuisineSearch}
											<button
												type="button"
												onclick={() => (cuisineSearch = '')}
												aria-label="Clear cuisine search"
												class="absolute right-2 top-1/2 -translate-y-1/2 text-slate-400 hover:text-slate-700 cursor-pointer"
											>
												<X class="h-3.5 w-3.5" />
											</button>
										{/if}
									</div>
									<div class="flex max-h-40 flex-wrap gap-1.5 overflow-y-auto">
										{#each filteredCuisines as cui (cui.id)}
											{@const active = selectedCuisineIds.includes(cui.id)}
											<button
												type="button"
												onclick={() => toggleCuisine(cui.id)}
												class="rounded-lg border px-2 py-1 text-[11px] font-semibold transition cursor-pointer {active
													? 'border-[#5B4DFF] bg-[#5B4DFF] text-white'
													: 'border-slate-200 text-slate-600 hover:bg-slate-50 dark:border-slate-700 dark:text-slate-300'}"
											>
												{isBn ? cui.name_bn || cui.name : cui.name}
											</button>
										{:else}
											<p class="text-[11px] text-slate-400 py-1">No matching cuisines</p>
										{/each}
									</div>
								</div>
							{/if}
						</CardContent>
					</Card>
				{/if}
			</div>
		</div>
	{/if}
</form>
