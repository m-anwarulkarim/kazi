<script lang="ts">
	import { untrack, onMount } from 'svelte';
	import { api } from '$lib/api';
	import { mediaUrl } from '$lib/utils/media-url';
	import { PLACEHOLDER_IMG } from '$lib/utils/placeholder';
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import { country } from '$lib/stores/country.svelte';
	import SpiceLevelBadge from '$lib/components/shared/SpiceLevelBadge.svelte';
	import ModifierGroupEditor, { type ModifierGroup } from '$lib/components/shared/ModifierGroupEditor.svelte';
	import SkuVariantEditor from '$lib/components/shared/SkuVariantEditor.svelte';
	import CategoryTreePicker from '$lib/components/shared/CategoryTreePicker.svelte';
	import BrandPicker from '$lib/components/shared/BrandPicker.svelte';
	import UnitPicker from '$lib/components/shared/UnitPicker.svelte';
	import * as Select from '$lib/components/ui/select/index.js';
	import AiCatalogAssistButton from '$lib/components/shared/AiCatalogAssistButton.svelte';
	import UniversalSpellingGuard from '$lib/components/catalog/UniversalSpellingGuard.svelte';
	import SeoMetadataSection from '$lib/components/shared/SeoMetadataSection.svelte';
	import ProductPricingSection from '$lib/components/shared/ProductPricingSection.svelte';
	import ProductReelField from '$lib/components/shared/ProductReelField.svelte';
	import type { ProductDiscountMode, ProductDiscountTierMajor } from '$lib/utils/product-tiers';
	import { formatCurrency } from '$lib/utils/formatters';
	import { scrollToFirstError, type FieldErrors } from '$lib/utils/form-errors';
	import { toast } from 'svelte-sonner';
	import { Button } from '$lib/components/ui/button/index.js';
	import CountrySelect from '$lib/components/shared/country-select.svelte';
	import { getProductFormSchema, getVerticalTerminology, SERVICE_OPTIONS } from '$lib/config/vertical-form-schemas';
	import { Upload, RefreshCw, Globe, Plus, Trash2, Layers, UtensilsCrossed, FolderTree, Star, Check, ArrowRight, ArrowLeft, ArrowUpRight, BadgeDollarSign, Search, Sparkles, X } from 'lucide-svelte';
	import { merchantStore } from '../_lib/merchant.svelte';
	import {
		buildProductPayload,
		fetchCategoryTree,
		fetchCategoryPolicy,
		DEFAULT_MERCHANT_CATEGORY_POLICY,
		UNCATEGORIZED_ID,
		type MenuCategory,
		type CategoryTreeItem,
		type MerchantCategoryPolicy,
		type ProductFormState,
		type ProductVariantGroupState,
		type ProductAddonState
	} from '../_lib/menu';

	interface CuisineTag {
		id: string;
		name: string;
		name_bn?: string;
		icon_url?: string;
		color_hex?: string;
	}

	export interface ProductTagSelection {
		cuisineIds: string[];
		categoryIds: string[];
		primaryCategoryId: string;
	}

	interface Props {
		categories: MenuCategory[];
		initial: ProductFormState;
		initialCuisineIds?: string[];
		initialCategoryIds?: string[];
		submitLabel: string;
		saving?: boolean;
		/** Backend `services` slugs this store offers (e.g. `['restaurant']`, `['grocery','pharmacy']`). Empty/omitted keeps the legacy, food-forward behavior so existing call sites are unaffected. */
		serviceSlugs?: string[];
		onsubmit: (payload: Record<string, unknown>, tags: ProductTagSelection) => void;
		oncancel: () => void;
	}

	let {
		categories,
		initial,
		initialCuisineIds = [],
		initialCategoryIds = [],
		submitLabel,
		saving = false,
		serviceSlugs = [],
		onsubmit,
		oncancel
	}: Props = $props();

	let linkedMasterProductId = $state<string | null>(null);
	let canonicalMasterName = $state('');

	let form = $state<ProductFormState>(
		untrack(() => ({
			...initial,
			is_available: initial.is_available ?? true,
			brand: initial.brand ?? '',
			brand_id: initial.brand_id ?? null,
			slug: initial.slug ?? '',
			meta_title: initial.meta_title ?? '',
			meta_description: initial.meta_description ?? '',
			meta_keywords: Array.isArray(initial.meta_keywords) ? [...initial.meta_keywords] : [],
			country_of_origin: initial.country_of_origin ?? '',
			variants: initial.variants ? initial.variants.map((v) => ({ ...v, options: [...v.options] })) : [],
			addons: initial.addons ? initial.addons.map((a) => ({ ...a })) : [],
			sku_variants: Array.isArray(initial.sku_variants)
				? initial.sku_variants.map((v) => ({ ...v }))
				: [],
			modifier_groups: initial.modifier_groups
				? initial.modifier_groups.map((g) => ({ ...g, options: g.options.map((o) => ({ ...o })) }))
				: []
		}))
	);

	// For a multi-service Superstore (e.g. Grocery + Pharmacy), THIS product's own chosen service
	// (form.service_slug) decides its field schema, not the store's whole service list — a
	// Pharmacy item inside a Grocery+Pharmacy store still needs the Drug fields, not Grocery's.
	// Single-service stores (the overwhelming majority) never see the picker, so this is a no-op
	// for them: effectiveServiceSlugs just stays the store's one service.
	let effectiveServiceSlugs = $derived.by(() =>
		serviceSlugs.length > 1 && form.service_slug ? [form.service_slug] : serviceSlugs
	);
	// Non-food verticals (Grocery/Pharmacy/Retail) don't get a forced Cuisine step or spice level —
	// driven by the shared vertical/service schema, not a hardcoded business-type check here.
	let showFoodFields = $derived(
		effectiveServiceSlugs.length === 0 ||
			getProductFormSchema(effectiveServiceSlugs).some((f) => f.key === 'cuisine_ids')
	);
	let verticalTerms = $derived(getVerticalTerminology(effectiveServiceSlugs));

	let currentStep = $state<1 | 2 | 3>(untrack(() => (initial.name ? 3 : showFoodFields ? 1 : 2)));
	let availableCuisines = $state<CuisineTag[]>([]);
	let cuisineSearch = $state('');
	let filteredCuisines = $derived.by(() => {
		const q = cuisineSearch.trim().toLowerCase();
		if (!q) return availableCuisines;
		return availableCuisines.filter(
			(c) =>
				(c.name || '').toLowerCase().includes(q) ||
				(c.name_bn || '').toLowerCase().includes(q)
		);
	});
	let cuisinesLoading = $state(true);
	let selectedCuisineIds = $state<string[]>(untrack(() => [...initialCuisineIds]));
	let imageUrlInput = $state('');
	let galleryUrls = $derived.by(() => {
		const list = Array.isArray(form.image_urls) ? form.image_urls.filter((u) => u && u.trim()) : [];
		if (list.length > 0) return list;
		return form.image_url?.trim() ? [form.image_url.trim()] : [];
	});

	function setGalleryUrls(next: string[]) {
		const clean = Array.from(new Set(next.map((u) => u.trim()).filter(Boolean)));
		form.image_urls = clean;
		form.image_url = clean[0] ?? '';
	}

	function addImageUrlFromInput() {
		const u = imageUrlInput.trim();
		if (!u) return;
		setGalleryUrls([...galleryUrls, u]);
		imageUrlInput = '';
	}

	function setCoverImage(idx: number) {
		if (idx <= 0 || idx >= galleryUrls.length) return;
		const copy = [...galleryUrls];
		const [picked] = copy.splice(idx, 1);
		setGalleryUrls([picked, ...copy]);
	}

	function removeGalleryImage(idx: number) {
		setGalleryUrls(galleryUrls.filter((_, i) => i !== idx));
	}
	let selectedCategoryIds = $state<string[]>(
		untrack(() =>
			initialCategoryIds.length > 0
				? [...initialCategoryIds]
				: initial.category_id
				? [initial.category_id]
				: []
		)
	);
	let primaryCategoryId = $state<string>(
		untrack(() => initial.category_id || initialCategoryIds[0] || '')
	);
	let catSearch = $state('');
	let categoryTree = $state<CategoryTreeItem[]>([]);
	const selectableCategories = $derived(
		categoryTree.length > 0 ? categoryTree : categories.filter((c) => c.id !== UNCATEGORIZED_ID)
	);
	let categoryPolicy = $state<MerchantCategoryPolicy>({ ...DEFAULT_MERCHANT_CATEGORY_POLICY });

	interface FlatCatOption {
		id: string;
		name: string;
		name_bn: string;
		pathLabel: string;
		depth: number;
	}

	function flattenTreeOptions(
		nodes: CategoryTreeItem[],
		depth = 0,
		parentPath = ''
	): FlatCatOption[] {
		const out: FlatCatOption[] = [];
		for (const n of nodes) {
			const display = i18n.isBangla && n.name_bn ? n.name_bn : n.name;
			const pathLabel = parentPath ? `${parentPath} › ${display}` : display;
			out.push({
				id: n.id,
				name: n.name,
				name_bn: n.name_bn || '',
				pathLabel,
				depth
			});
			if (n.children?.length) {
				out.push(...flattenTreeOptions(n.children, depth + 1, pathLabel));
			}
		}
		return out;
	}

	const allCategoryOptions = $derived.by<FlatCatOption[]>(() => {
		if (categoryTree.length > 0) {
			return flattenTreeOptions(categoryTree);
		}
		return categories
			.filter((c) => c.id !== UNCATEGORIZED_ID)
			.map((c) => ({
				id: c.id,
				name: c.name,
				name_bn: c.name_bn || '',
				pathLabel: i18n.isBangla && c.name_bn ? c.name_bn : c.name,
				depth: 0
			}));
	});

	function autoSelectDefaultCategory(tree: CategoryTreeItem[]) {
		if (initial.name || selectedCategoryIds.length > 0 || !tree.length) return;
		const flat = flattenTreeOptions(tree);
		if (flat.length === 0) return;
		const urlCat =
			typeof window !== 'undefined'
				? new URLSearchParams(window.location.search).get('category')?.trim() || ''
				: '';
		if (urlCat && flat.some((c) => c.id === urlCat)) {
			selectedCategoryIds = [urlCat];
			primaryCategoryId = urlCat;
			form.category_id = urlCat;
			return;
		}
		if (flat.length === 1) {
			selectedCategoryIds = [flat[0].id];
			primaryCategoryId = flat[0].id;
			form.category_id = flat[0].id;
		}
	}

	async function loadStoreTaxonomy(svc: string) {
		const [myRes, allRes, treeRes, polRes] = await Promise.all([
			api.get<{ cuisines: CuisineTag[]; cuisine_ids: string[] }>('/restaurants/my/cuisines'),
			api.get<CuisineTag[]>('/restaurants/cuisines'),
			fetchCategoryTree(svc),
			fetchCategoryPolicy()
		]);
		const myList = Array.isArray(myRes.data?.cuisines) ? myRes.data.cuisines : [];
		const allList = Array.isArray(allRes.data) ? allRes.data : [];
		availableCuisines = myList.length > 0 ? myList : allList;
		if (selectedCuisineIds.length === 0 && myList.length === 1 && !initial.name) {
			selectedCuisineIds = [myList[0].id];
		}
		if (treeRes) {
			categoryTree = treeRes;
			autoSelectDefaultCategory(treeRes);
		}
		categoryPolicy = polRes;
	}

	let lastStoreVersion = -1;
	$effect(() => {
		const ver = merchantStore.storeVersion;
		if (lastStoreVersion !== -1 && ver !== lastStoreVersion) {
			lastStoreVersion = ver;
			selectedCategoryIds = [];
			primaryCategoryId = '';
			form.category_id = '';
			void loadStoreTaxonomy(form.service_slug || '');
		}
	});

	let lastFetchedServiceSlug = $state<string>('__init__');
	$effect(() => {
		const svc = form.service_slug || '';
		if (lastFetchedServiceSlug !== '__init__' && svc !== lastFetchedServiceSlug) {
			lastFetchedServiceSlug = svc;
			void fetchCategoryTree(svc).then((t) => {
				if (t) {
					categoryTree = t;
					autoSelectDefaultCategory(t);
				}
			});
		}
	});

	onMount(async () => {
		try {
			lastStoreVersion = merchantStore.storeVersion;
			const initialSvc = form.service_slug || '';
			lastFetchedServiceSlug = initialSvc;
			await loadStoreTaxonomy(initialSvc);
		} catch {
			/* ignore */
		} finally {
			cuisinesLoading = false;
		}
	});

	function toggleDishCuisine(id: string) {
		if (selectedCuisineIds.includes(id)) {
			selectedCuisineIds = selectedCuisineIds.filter((x) => x !== id);
		} else {
			if (selectedCuisineIds.length >= 5) {
				toast.error(t('ui_maximum_5_cuisines_per_dish'));
				return;
			}
			selectedCuisineIds = [...selectedCuisineIds, id];
		}
	}

	function toggleDishCategory(id: string) {
		if (selectedCategoryIds.includes(id)) {
			selectedCategoryIds = selectedCategoryIds.filter((x) => x !== id);
			if (primaryCategoryId === id) {
				primaryCategoryId = selectedCategoryIds[0] || '';
			}
		} else {
			selectedCategoryIds = [...selectedCategoryIds, id];
			if (!primaryCategoryId) {
				primaryCategoryId = id;
			}
		}
		form.category_id = primaryCategoryId || selectedCategoryIds[0] || '';
	}

	function setPrimaryCategory(id: string) {
		if (!selectedCategoryIds.includes(id)) {
			selectedCategoryIds = [...selectedCategoryIds, id];
		}
		primaryCategoryId = id;
		form.category_id = id;
	}

	const filteredCategories = $derived.by(() => {
		const q = catSearch.trim().toLowerCase();
		if (!q) return allCategoryOptions;
		return allCategoryOptions.filter(
			(c) =>
				c.name.toLowerCase().includes(q) ||
				c.name_bn.toLowerCase().includes(q) ||
				c.pathLabel.toLowerCase().includes(q)
		);
	});

	let modifierGroups = $state<ModifierGroup[]>(
		untrack(() =>
			initial.modifier_groups && initial.modifier_groups.length > 0
				? initial.modifier_groups.map((g) => ({ ...g, options: g.options.map((o) => ({ ...o })) }))
				: (initial.variants || []).map((v) => ({
						name: v.name,
						is_mandatory: Boolean(v.is_required),
						selection_type: (v.max_select ?? 1) > 1 ? 'multiple' : 'single',
						min_select: v.is_required ? 1 : 0,
						max_select: Math.max(1, v.max_select ?? 1),
						options: (v.options || []).map((o) => ({
							name: o.name,
							price_delta: Number(o.price_modifier) || 0,
							is_default: Boolean(o.is_default),
							is_available: true
						}))
					}))
		)
	);

	$effect(() => {
		form.modifier_groups = modifierGroups;
	});

	async function uploadCustomThumb(event: Event, onUrl: (url: string) => void) {
		const input = event.target as HTMLInputElement;
		const file = input.files?.[0];
		if (!file) return;
		try {
			const fd = new FormData();
			fd.append('file', file);
			const res = await api.upload<{ url: string }>('/upload?folder=menu', fd);
			if (res.success && res.data?.url) {
				onUrl(res.data.url);
				toast.success(t('ui_thumbnail_uploaded'));
			} else {
				toast.error(res.error || 'Upload failed');
			}
		} catch {
			toast.error(t('ui_upload_failed'));
		} finally {
			input.value = '';
		}
	}

	function applyPizzaPreset() {
		modifierGroups = [
			{
				name: 'Size',
				is_mandatory: true,
				selection_type: 'single',
				min_select: 1,
				max_select: 1,
				options: [
					{ name: 'Small (9")', price_delta: 0, is_default: true, is_available: true },
					{ name: 'Medium (12")', price_delta: 3, is_default: false, is_available: true },
					{ name: 'Large (15")', price_delta: 6, is_default: false, is_available: true }
				]
			},
			{
				name: 'Crust',
				is_mandatory: true,
				selection_type: 'single',
				min_select: 1,
				max_select: 1,
				options: [
					{ name: 'Classic Hand-Tossed', price_delta: 0, is_default: true, is_available: true },
					{ name: 'Thin & Crispy', price_delta: 0, is_default: false, is_available: true },
					{ name: 'Cheese Burst', price_delta: 2.5, is_default: false, is_available: true }
				]
			},
			{
				name: 'Extra Toppings',
				is_mandatory: false,
				selection_type: 'multiple',
				min_select: 0,
				max_select: 4,
				options: [
					{ name: 'Extra Mozzarella Cheese', price_delta: 1.5, is_default: false, is_available: true },
					{ name: 'Pepperoni', price_delta: 2.0, is_default: false, is_available: true },
					{ name: 'Jalapenos & Olives', price_delta: 1.0, is_default: false, is_available: true },
					{ name: 'Garlic Dip', price_delta: 0.75, is_default: false, is_available: true }
				]
			}
		];
		toast.success(t('ui_pizza_customization_preset_applied'));
	}

	function applyRetailPreset() {
		modifierGroups = [
			{
				name: 'Size',
				is_mandatory: true,
				selection_type: 'single',
				min_select: 1,
				max_select: 1,
				options: [
					{ name: 'Small', price_delta: 0, is_default: true, is_available: true },
					{ name: 'Medium', price_delta: 0, is_default: false, is_available: true },
					{ name: 'Large', price_delta: 0, is_default: false, is_available: true }
				]
			},
			{
				name: 'Color',
				is_mandatory: true,
				selection_type: 'single',
				min_select: 1,
				max_select: 1,
				options: [
					{ name: 'Black', price_delta: 0, is_default: true, is_available: true },
					{ name: 'White', price_delta: 0, is_default: false, is_available: true },
					{ name: 'Navy', price_delta: 0, is_default: false, is_available: true }
				]
			}
		];
		toast.success('Size & Color modifier preset applied');
	}

	function addAddonRow() {
		form.addons = [...(form.addons || []), { name: '', price: '' }];
	}
	let uploading = $state(false);
	let refiningAI = $state(false);
	let unitGroups = $state<Array<{ id: string; name: string; name_bn?: string; units: Array<{ id: string; code: string; label: string; label_bn?: string }> }>>([]);
	const ALLERGEN_CHOICES = ['Nuts', 'Peanuts', 'Dairy', 'Gluten', 'Eggs', 'Soy', 'Shellfish', 'Sesame'];

	let activeVerticalSlug = $derived.by(() => {
		const raw = (effectiveServiceSlugs[0] || '').toLowerCase().trim().replace(/-/g, '_');
		if (!raw) return '';
		if (['food', 'restaurant', 'cloud_kitchen', 'bakery', 'cafe', 'cafe_tea', 'fast_food', 'sweet_shop'].includes(raw)) {
			return 'food';
		}
		if (['grocery', 'grocery_mart', 'supermarket', 'super_store', 'superstore', 'mart', 'convenience_store', 'corner_shop', 'pound_store'].includes(raw)) {
			return 'grocery_mart';
		}
		if (['pharmacy', 'medicine', 'healthcare'].includes(raw)) return 'pharmacy';
		return raw;
	});

	let lastUnitsKey = $state('');
	$effect(() => {
		const v = activeVerticalSlug;
		const key = `merchant-units:${v}`;
		if (key === lastUnitsKey) return;
		lastUnitsKey = key;
		const qs = v ? `?vertical=${encodeURIComponent(v)}` : '';
		api
			.get<any[]>(`/catalog/unit-groups${qs}`)
			.then((res) => {
				if (res.success && Array.isArray(res.data)) unitGroups = res.data;
			})
			.catch(() => {});
	});

	function toggleAllergen(tag: string) {
		const curr = form.allergens || [];
		form.allergens = curr.includes(tag) ? curr.filter((x) => x !== tag) : [...curr, tag];
	}

	async function handleAIRefine() {
		if (!form.name.trim()) {
			toast.error(t('md_enter_dish_name'));
			return;
		}
		refiningAI = true;
		try {
			const res = await api.post<{
				ai_description?: string;
				suggested_allergens?: string[];
				suggested_short_name?: string;
			}>('/catalog/ai-refine-description', {
				name: form.name.trim(),
				raw_description: form.description.trim(),
				dietary_tags:
					Array.isArray(form.dietary_tags) && form.dietary_tags.length > 0
						? form.dietary_tags
						: form.dietary_type
							? [form.dietary_type]
							: [],
				allergens: form.allergens || [],
				spice_level: form.spice_level || ''
			});
			if (res.success && res.data) {
				if (res.data.ai_description) form.ai_description = res.data.ai_description;
				if (!(form.short_name || '').trim() && res.data.suggested_short_name) {
					form.short_name = res.data.suggested_short_name;
				}
				if ((!form.allergens || form.allergens.length === 0) && Array.isArray(res.data.suggested_allergens) && res.data.suggested_allergens.length > 0) {
					form.allergens = res.data.suggested_allergens;
				}
				toast.success('AI description refined (no calories)');
			}
		} finally {
			refiningAI = false;
		}
	}

	// Product-level VAT% override: 'inherit' sends null (store's VAT setting applies), 'exempt'
	// sends 0, 'custom' sends the typed %. Tracked separately from form.vat_rate_override so
	// typing "0" in the custom field doesn't silently flip the mode to Exempt.
	let productVatMode = $state<'inherit' | 'exempt' | 'custom'>(
		untrack(() => (initial.vat_rate_override == null ? 'inherit' : initial.vat_rate_override === 0 ? 'exempt' : 'custom'))
	);
	let productVatCustomValue = $state<number | null>(
		untrack(() => (initial.vat_rate_override && initial.vat_rate_override !== 0 ? initial.vat_rate_override : null))
	);
	$effect(() => {
		form.vat_rate_override =
			productVatMode === 'inherit' ? null : productVatMode === 'exempt' ? 0 : productVatCustomValue ?? 0;
	});

	const inputCls = 'w-full h-10 px-3 rounded-xl border border-border text-sm bg-background focus:border-primary focus:outline-none';
	let dynamicDietaryOptions = $state<Array<{ value: string; label: string }>>([]);
	let lastDietaryVerticalKey = $state('');

	$effect(() => {
		const v = (activeVerticalSlug || '').trim().toLowerCase();
		const key = `pf-dietary:${v}`;
		if (key === lastDietaryVerticalKey) return;
		lastDietaryVerticalKey = key;
		const qs = v ? `?vertical=${encodeURIComponent(v)}` : '';
		api
			.get<Array<{ slug: string; label: string; filter_type: string; tag_value: string; is_active?: boolean }>>(`/catalog/filters${qs}`)
			.then((res) => {
				if (!res.success || !Array.isArray(res.data)) return;
				dynamicDietaryOptions = res.data
					.filter((f) => (f.filter_type || '').toLowerCase() === 'dietary' && f.is_active !== false)
					.map((f) => ({
						value: (f.tag_value || f.slug || f.label).trim().toUpperCase(),
						label: f.label || f.tag_value || f.slug
					}))
					.filter((f) => f.value !== '');
			})
			.catch(() => {});
	});

	const FALLBACK_DIETARY_OPTIONS: Array<{ value: string; label: string }> = [
		{ value: 'HALAL', label: 'Halal' },
		{ value: 'VEG', label: 'Veg' },
		{ value: 'NON_VEG', label: 'Non-Veg' },
		{ value: 'VEGAN', label: 'Vegan' },
		{ value: 'GLUTEN_FREE', label: 'Gluten-Free' },
		{ value: 'ORGANIC', label: 'Organic' },
		{ value: 'SUGAR_FREE', label: 'Sugar-Free' }
	];

	const merchantDietaryOptions = $derived.by(() => {
		const base: Array<{ value: string; label: string }> =
			dynamicDietaryOptions.length > 0
				? [...dynamicDietaryOptions]
				: [...FALLBACK_DIETARY_OPTIONS];
		const seen = new Set(base.map((o) => o.value.toUpperCase()));
		for (const raw of form.dietary_tags || []) {
			const norm = (raw || '').trim().toUpperCase();
			if (norm && !seen.has(norm)) {
				seen.add(norm);
				base.push({
					value: norm,
					label: norm.replaceAll('_', ' ').replace(/\b\w/g, (c) => c.toUpperCase())
				});
			}
		}
		return base;
	});

	function isMerchantDietarySelected(val: string): boolean {
		const norm = val.trim().toUpperCase();
		return (form.dietary_tags || []).some((t) => (t || '').trim().toUpperCase() === norm);
	}

	function toggleMerchantDietary(val: string) {
		const norm = val.trim().toUpperCase();
		const next = isMerchantDietarySelected(norm)
			? (form.dietary_tags || []).filter((t) => (t || '').trim().toUpperCase() !== norm)
			: [...(form.dietary_tags || []), norm];
		form.dietary_tags = next;
		const primary = next[0];
		if (primary === 'VEG' || primary === 'NON_VEG' || primary === 'SPICY') {
			form.dietary_type = primary;
		}
	}

	const labelCls = 'text-xs font-bold text-foreground block mb-1';
	const currCode = $derived(country.current.currency || 'BDT');
	const currSymbol = $derived(i18n.fxRates[currCode]?.symbol ?? currCode);

	let priceNum = $state<number>(Number(form.price) || 0);
	let compareNum = $state<number>(Number(form.compare_at_price) || 0);
	let costNum = $state<number>(Number(form.cost_price) || 0);
	let discountModeState = $state<ProductDiscountMode>(untrack(() => form.discount_mode || 'none'));
	let discountTiersState = $state<ProductDiscountTierMajor[]>(
		untrack(() => (Array.isArray(form.discount_tiers) ? form.discount_tiers.map((t) => ({ ...t })) : []))
	);
	let discountStartsAtState = $state<string>(untrack(() => form.discount_starts_at || ''));
	let discountEndsAtState = $state<string>(untrack(() => form.discount_ends_at || ''));
	let pricingHasError = $state(false);
	let showPricingValidation = $state(false);
	let showModifierValidation = $state(false);
	let fieldErrors = $state<FieldErrors>({});

	let commissionSummary = $state<{ label: string; scope: string } | null>(null);
	onMount(async () => {
		try {
			const res = await api.get<{
				default_rate_pct?: number;
				store_rules?: Array<{ name: string; calc_type: string; commission_pct: number; flat_amount: number }>;
			}>('/restaurants/my/commission');
			if (res.success && res.data) {
				const d = res.data;
				const storeRule = d.store_rules?.[0];
				if (storeRule) {
					const label =
						storeRule.calc_type === 'flat_amount'
							? `${currSymbol}${(storeRule.flat_amount / 100).toFixed(2)} flat`
							: storeRule.calc_type === 'tiered'
								? `Tiered (${storeRule.name})`
								: `${storeRule.commission_pct}%`;
					commissionSummary = { label, scope: storeRule.name };
				} else {
					const pct =
						d.default_rate_pct ??
						(merchantStore.merchant as { commission_rate?: number } | null)?.commission_rate ??
						15;
					commissionSummary = { label: `${pct}%`, scope: 'Store Standard Rate' };
				}
			}
		} catch {
			const pct = (merchantStore.merchant as { commission_rate?: number } | null)?.commission_rate;
			if (pct != null) {
				commissionSummary = { label: `${pct}%`, scope: 'Store Standard Rate' };
			}
		}
	});

	let lastExtPrice = Number(form.price) || 0;
	let lastExtCompare = Number(form.compare_at_price) || 0;
	let lastExtCost = Number(form.cost_price) || 0;

	// Sync external form changes (e.g. Master Catalog apply or clearForm) into numeric pricing bindings
	$effect(() => {
		const ep = Number(form.price) || 0;
		const ec = Number(form.compare_at_price) || 0;
		const ecost = Number(form.cost_price) || 0;
		if (ep !== lastExtPrice || ec !== lastExtCompare || ecost !== lastExtCost) {
			lastExtPrice = ep;
			lastExtCompare = ec;
			lastExtCost = ecost;
			priceNum = ep;
			compareNum = ec;
			costNum = ecost;
		}
	});

	// Sync numeric pricing bindings back into form payload fields
	$effect(() => {
		const p = Number(priceNum) || 0;
		const c = Number(compareNum) || 0;
		const cost = Number(costNum) || 0;
		if (p !== lastExtPrice) {
			lastExtPrice = p;
			form.price = p > 0 ? p : '';
		}
		if (c !== lastExtCompare) {
			lastExtCompare = c;
			form.compare_at_price = c > 0 ? c : '';
		}
		if (cost !== lastExtCost) {
			lastExtCost = cost;
			form.cost_price = cost > 0 ? cost : 0;
		}
	});

	$effect(() => {
		form.discount_mode = discountModeState;
		form.discount_tiers = discountTiersState;
		form.discount_starts_at = discountStartsAtState;
		form.discount_ends_at = discountEndsAtState;
	});

	const merchantLossPerItem = $derived.by(() => {
		const p = Number(priceNum) || 0;
		const c = Number(costNum) || 0;
		if (c > 0 && p > 0 && p < c) return Number((c - p).toFixed(2));
		return 0;
	});

	async function handleImageUpload(event: Event) {
		const input = event.target as HTMLInputElement;
		const files = Array.from(input.files ?? []);
		if (files.length === 0) return;

		const validFiles: File[] = [];
		for (const file of files) {
			if (file.size > 5 * 1024 * 1024) {
				toast.error(`${file.name}: ${t('p4_image_size_cannot_exceed_5mb')}`);
				continue;
			}
			validFiles.push(file);
		}
		if (validFiles.length === 0) {
			input.value = '';
			return;
		}

		try {
			uploading = true;
			const uploaded: string[] = [];
			for (const file of validFiles) {
				const formData = new FormData();
				formData.append('file', file);
				const res = await api.upload<{ url: string }>('/upload?folder=menu', formData);
				if (res.success && res.data?.url) {
					uploaded.push(res.data.url);
				} else {
					toast.error(res.error || t('p4_image_upload_failed'));
				}
			}
			if (uploaded.length > 0) {
				setGalleryUrls([...galleryUrls, ...uploaded]);
				toast.success(
					uploaded.length === 1
						? t('ui_image_uploaded_successfully_2')
						: `${uploaded.length} images uploaded`
				);
			}
		} catch {
			toast.error(t('ui_server_error_while_uploading_image'));
		} finally {
			uploading = false;
			input.value = '';
		}
	}

	function clearForm() {
		form = {
			...form,
			name: '',
			name_bn: '',
			description: '',
			price: '',
			compare_at_price: '',
			discount_reason: '',
			image_url: '',
			image_urls: [],
			prep_time_min: '',
			country_of_origin: '',
			stock_quantity: '',
			low_stock_threshold: ''
		};
		imageUrlInput = '';
		toast.info(t('ui_form_cleared'));
	}

	function submit(e: Event) {
		e.preventDefault();
		showModifierValidation = true;
		showPricingValidation = true;
		fieldErrors = {};
		const hasInvalidModifier = modifierGroups.some(
			(g) => !g.name.trim() || g.options.some((o) => !o.name.trim())
		);
		if (hasInvalidModifier) {
			currentStep = 3;
			fieldErrors = { modifier_groups: 'Please fill in all Modifier Group & Option names.' };
			toast.error(fieldErrors.modifier_groups);
			void scrollToFirstError(fieldErrors);
			return;
		}
		if (pricingHasError) {
			currentStep = 3;
			fieldErrors = {
				price: 'Please fix the pricing error (Offer price cannot exceed Regular price).'
			};
			toast.error(fieldErrors.price);
			void scrollToFirstError(fieldErrors);
			return;
		}
		if (form.is_available !== false && (!form.price || Number(form.price) <= 0)) {
			currentStep = 3;
			fieldErrors = {
				price: `Regular / Selling price must be greater than 0 for an available product (or mark it Unavailable/Draft to save at ${currSymbol}0).`
			};
			toast.error(fieldErrors.price);
			void scrollToFirstError(fieldErrors);
			return;
		}
		if (merchantLossPerItem > 0) {
			toast.warning(
				`Selling price is below Cost Price — you will lose ${formatCurrency(merchantLossPerItem, country.current)} per item.`
			);
		}
		if (primaryCategoryId) {
			form.category_id = primaryCategoryId;
		} else if (selectedCategoryIds.length > 0) {
			form.category_id = selectedCategoryIds[0];
		}
		if (form.unit) {
			const matchedUnit = unitGroups
				.flatMap((g) => g.units || [])
				.find((u) => u.code === form.unit || u.id === form.unit);
			form.unit_id = matchedUnit?.id || form.unit_id || '';
		} else {
			form.unit_id = '';
		}
		const result = buildProductPayload(form);
		if (!result.ok) {
			currentStep = 3;
			toast.error(result.error);
			return;
		}
		const payloadWithMaster = {
			...result.payload,
			...(linkedMasterProductId ? { master_product_id: linkedMasterProductId } : {}),
			...(canonicalMasterName ? { canonical_master_name: canonicalMasterName } : {})
		};
		onsubmit(payloadWithMaster, {
			cuisineIds: selectedCuisineIds,
			categoryIds: selectedCategoryIds.length > 0 ? selectedCategoryIds : (form.category_id ? [form.category_id] : []),
			primaryCategoryId: primaryCategoryId || selectedCategoryIds[0] || form.category_id || ''
		});
	}
</script>

{#if serviceSlugs.length > 1}
	<div class="mb-4 bg-background rounded-2xl border border-border/80 p-4 shadow-xs">
		<p class="text-xs font-bold text-foreground mb-0.5">Which of your services is this item for?</p>
		<p class="text-[11px] text-muted-foreground mb-2.5">
			Your store offers several services — pick the one this item belongs to so its fields match (e.g. Drug fields for Pharmacy, not Grocery).
		</p>
		<div class="flex flex-wrap gap-1.5">
			{#each serviceSlugs as slug (slug)}
				{@const active = (form.service_slug || serviceSlugs[0]) === slug}
				<button
					type="button"
					onclick={() => (form.service_slug = slug)}
					aria-pressed={active}
					class="px-2.5 py-1 rounded-lg text-[11px] font-semibold border transition-all cursor-pointer {active
						? 'bg-primary text-white border-primary'
						: 'bg-muted text-foreground/70 border-border hover:border-primary/50'}"
				>
					{SERVICE_OPTIONS.find((o) => o.id === slug)?.labelEn ?? slug}
				</button>
			{/each}
		</div>
	</div>
{/if}

<!-- 3-Step Wizard Progress Header -->
<div class="mb-6 bg-background rounded-2xl border border-border/80 p-3 sm:p-4 shadow-xs">
	<div class="grid grid-cols-3 gap-2">
		{#each [
			...(showFoodFields ? [{ step: 1, title: t('ui_lbl_1_cuisine'), icon: UtensilsCrossed }] : []),
			{ step: 2, title: t('ui_lbl_2_category'), icon: FolderTree },
			{ step: 3, title: verticalTerms.itemSingular + ' Details', icon: Layers }
		] as item}
			{@const StepIcon = item.icon}
			{@const active = currentStep === item.step}
			{@const done = currentStep > item.step}
			<button
				type="button"
				onclick={() => (currentStep = item.step as 1 | 2 | 3)}
				class="flex items-center justify-center gap-2 py-2.5 px-3 rounded-xl text-xs font-bold transition-all cursor-pointer border {active
					? 'bg-primary text-white border-primary shadow-sm shadow-primary/25'
					: done
					? 'bg-emerald-50 text-emerald-700 border-emerald-200'
					: 'bg-muted text-muted-foreground border-border hover:bg-muted'}"
			>
				<StepIcon class="w-3.5 h-3.5 shrink-0" />
				<span class="truncate">{item.title}</span>
			</button>
		{/each}
	</div>
</div>

{#if currentStep === 1 && showFoodFields}
	<div class="bg-background rounded-2xl border border-border/80 p-5 sm:p-6 space-y-5 shadow-xs">
		<div>
			<h2 class="text-base font-black text-foreground">
				{t('ui_step_1_which_cuisine_s_does_this_dish_belo')}
			</h2>
			<p class="text-xs text-muted-foreground mt-0.5">
				{t('ui_select_one_or_multiple_cuisines_up_to_5')}
			</p>
		</div>

		{#if cuisinesLoading}
			<div class="py-10 text-center text-xs text-muted-foreground">{t('ui_loading_cuisines_2')}</div>
		{:else}
			<div class="relative max-w-sm">
				<Search class="w-3.5 h-3.5 text-muted-foreground absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" />
				<input
					type="text"
					bind:value={cuisineSearch}
					placeholder="Search cuisines..."
					class="w-full h-9 pl-8 pr-8 rounded-xl border border-border bg-muted text-xs text-foreground placeholder:text-muted-foreground focus:bg-background focus:border-primary focus:outline-none"
				/>
				{#if cuisineSearch}
					<button
						type="button"
						onclick={() => (cuisineSearch = '')}
						aria-label="Clear cuisine search"
						class="absolute right-2.5 top-1/2 -translate-y-1/2 text-muted-foreground hover:text-foreground cursor-pointer"
					>
						<X class="w-3.5 h-3.5" />
					</button>
				{/if}
			</div>
			<div class="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 gap-3">
				{#each filteredCuisines as c (c.id)}
					{@const active = selectedCuisineIds.includes(c.id)}
					<button
						type="button"
						onclick={() => toggleDishCuisine(c.id)}
						class="relative flex flex-col items-center justify-center gap-2 p-4 rounded-2xl border-2 text-center transition-all cursor-pointer {active
							? 'border-primary bg-indigo-50/70 text-primary scale-[1.02] shadow-sm'
							: 'border-border bg-muted/50 text-foreground hover:border-border'}"
					>
						{#if active}
							<span class="absolute top-2 right-2 w-5 h-5 rounded-full bg-primary text-white flex items-center justify-center">
								<Check class="w-3 h-3" />
							</span>
						{/if}
						<div class="w-11 h-11 rounded-xl flex items-center justify-center overflow-hidden" style="background-color: {c.color_hex ? c.color_hex + '1F' : '#5B4DFF1A'}">
							{#if c.icon_url}
								<img
									src={mediaUrl(c.icon_url)}
									alt={c.name}
									onerror={(e) => { (e.currentTarget as HTMLImageElement).style.display = 'none'; }}
									class="w-full h-full object-cover"
								/>
							{:else}
								<Sparkles class="w-5 h-5" style="color: {c.color_hex || '#5B4DFF'}" />
							{/if}
						</div>
						<span class="text-xs font-bold">{i18n.isBangla && c.name_bn ? c.name_bn : c.name}</span>
					</button>
				{/each}
			</div>
		{/if}

		<div class="flex items-center justify-between pt-4 border-t border-border">
			<Button type="button" variant="outline" size="sm" onclick={oncancel}>{t('p4_cancel')}</Button>
			<Button type="button" size="sm" onclick={() => (currentStep = 2)} class="bg-primary hover:bg-primary/90 text-white font-bold">
				{t('next_step')}
				<ArrowRight class="w-4 h-4 ml-1.5" />
			</Button>
		</div>
	</div>
{:else if currentStep === 2}
	<div class="bg-background rounded-2xl border border-border/80 p-5 sm:p-6 space-y-5 shadow-xs">
		<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-2">
			<div>
				<h2 class="text-base font-black text-foreground">
					{t('ui_step_2_select_categories_multi_select')}
				</h2>
				<p class="text-xs text-muted-foreground mt-0.5 inline-flex items-center gap-1 flex-wrap">
					<span>Select one or more categories and mark</span>
					<Star class="w-3.5 h-3.5 text-amber-500 fill-amber-400 inline shrink-0" />
					<span>as primary</span>
				</p>
			</div>
			{#if categoryPolicy.effective_mode !== 'read_only'}
				<a href="/merchant/menu/categories/new" class="text-xs font-bold text-primary hover:underline">
					+ {categoryPolicy.can_create_root
						? t('p4_new_category')
						: t('ui_new_sub_category_2')}
				</a>
			{:else}
				<a href="/merchant/menu/categories" class="text-xs font-bold text-muted-foreground hover:text-primary hover:underline">
					Need another category? Request from Admin
				</a>
			{/if}
		</div>

		{#if selectableCategories.length === 0}
			<div class="rounded-2xl border border-amber-200 bg-amber-50/80 dark:border-amber-500/30 dark:bg-amber-950/25 p-5 flex flex-col sm:flex-row sm:items-center justify-between gap-4">
				<div class="space-y-1">
					<p class="text-sm font-bold text-amber-900 dark:text-amber-200">
						Categories for this business type haven't been configured yet — contact Admin
					</p>
					<p class="text-xs text-amber-800/80 dark:text-amber-300/80">
						{#if categoryPolicy.can_create_root && categoryPolicy.effective_mode !== 'read_only'}
							You can create your first category right now, or reach out to Admin support for help.
						{:else}
							Your store uses Admin-managed categories. Contact Admin support to configure categories for your business type.
						{/if}
					</p>
				</div>
				<div class="flex flex-wrap items-center gap-2 shrink-0">
					{#if categoryPolicy.can_create_root && categoryPolicy.effective_mode !== 'read_only'}
						<a
							href="/merchant/menu/categories/new"
							class="inline-flex h-9 items-center justify-center rounded-xl bg-indigo-600 px-3.5 text-xs font-bold text-white hover:bg-indigo-700 transition-colors"
						>
							+ Create Category
						</a>
					{/if}
					<a
						href="/merchant/support"
						class="inline-flex h-9 items-center justify-center rounded-xl border border-amber-300 bg-white px-3.5 text-xs font-bold text-amber-900 hover:bg-amber-100/60 transition-colors"
					>
						Contact Support →
					</a>
				</div>
			</div>
		{:else}
			<CategoryTreePicker
				categories={selectableCategories}
				bind:primaryId={primaryCategoryId}
				bind:selectedIds={selectedCategoryIds}
				verticalLabel={form.service_slug || effectiveServiceSlugs[0] || ''}
				onchange={(p) => {
					form.category_id = p;
				}}
			/>
		{/if}

		<div class="flex items-center justify-between pt-4 border-t border-border">
			{#if showFoodFields}
				<Button type="button" variant="outline" size="sm" onclick={() => (currentStep = 1)}>
					<ArrowLeft class="w-4 h-4 mr-1.5" /> {t('ui_back_2')}
				</Button>
			{:else}
				<span></span>
			{/if}
			<Button type="button" size="sm" onclick={() => (currentStep = 3)} class="bg-primary hover:bg-primary/90 text-white font-bold">
				{t('next_step')}
				<ArrowRight class="w-4 h-4 ml-1.5" />
			</Button>
		</div>
	</div>
{:else}
<form onsubmit={submit} class="grid grid-cols-1 lg:grid-cols-3 gap-6">
	<!-- Main details -->
	<div class="lg:col-span-2 space-y-6">
		<section class="bg-background rounded-2xl border border-border/80 p-5 space-y-4 shadow-xs">
			<h2 class="text-sm font-black text-foreground">{t('ui_basic_details')}</h2>
			<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
				<div class="md:col-span-2">
					<div class="flex flex-wrap items-center justify-between gap-2 mb-1.5">
						<label for="pf-name" class="text-xs font-bold text-foreground">
							{verticalTerms.itemSingular} Name *
						</label>
						<AiCatalogAssistButton
							entityType="product"
							currentTitle={form.name}
							currentDescription={form.description}
							currentAllergens={form.allergens || []}
							currentSpiceLevel={form.spice_level || 'none'}
							imageUrl={form.image_url}
							serviceSlug={effectiveServiceSlugs[0] || ''}
							countryCode={country.code}
							onApply={(res) => {
								form.name = res.title;
								form.description = res.description;
								if (res.suggested_allergens?.length) {
									form.allergens = res.suggested_allergens;
								}
								if (res.suggested_spice_level) {
									form.spice_level = res.suggested_spice_level;
								}
							}}
						/>
					</div>
					<input id="pf-name" bind:value={form.name} placeholder={`e.g. ${verticalTerms.itemSingular} name`} class={inputCls} />
					<UniversalSpellingGuard
						name={form.name}
						vertical={effectiveServiceSlugs[0] || ''}
						isStoreForm={true}
						onApplyCanonical={(p) => {
							form.name = p.name;
							if (p.shortName && !(form.short_name || '').trim()) form.short_name = p.shortName;
							if (p.description && !(form.description || '').trim()) form.description = p.description;
							if (p.masterProductId) linkedMasterProductId = p.masterProductId;
							canonicalMasterName = p.canonicalMasterName;
						}}
						onKeepStoreNameLinkMaster={(p) => {
							if (p.shortName && !(form.short_name || '').trim()) form.short_name = p.shortName;
							if (p.masterProductId) linkedMasterProductId = p.masterProductId;
							canonicalMasterName = p.canonicalMasterName;
						}}
					/>
				</div>
				<div>
					<span class={labelCls}>{t('p4_category')}</span>
					<div class="h-10 px-3 rounded-xl border border-border bg-muted flex items-center justify-between gap-2 text-xs">
						<span class="font-semibold text-foreground truncate">
							{allCategoryOptions.find((c) => c.id === primaryCategoryId)?.pathLabel || t('ui_uncategorized')}
							{#if selectedCategoryIds.length > 1}
								<span class="text-indigo-600 font-bold ml-1">(+{selectedCategoryIds.length - 1})</span>
							{/if}
						</span>
						<button
							type="button"
							onclick={() => (currentStep = 2)}
							class="text-[11px] font-bold text-primary hover:underline shrink-0 cursor-pointer"
						>
							Change
						</button>
					</div>
				</div>
				<div>
					<span class={labelCls}>Brand (optional)</span>
					<BrandPicker
						endpoint="/restaurants/my/brands"
						verticalSlug={activeVerticalSlug}
						bind:brandId={form.brand_id}
						bind:brandName={form.brand}
						placeholder="Select or create brand (e.g. Pran, Aarong)..."
					/>
				</div>
				<div>
					<label for="pf-sku" class={labelCls}>SKU Code</label>
					<input id="pf-sku" bind:value={form.sku} placeholder="e.g. SKU-10042" class="{inputCls} font-mono" />
				</div>
				<div>
					<label for="pf-barcode" class={labelCls}>Barcode (EAN / UPC)</label>
					<input id="pf-barcode" bind:value={form.barcode} placeholder="e.g. 8941100310123" class="{inputCls} font-mono" />
				</div>
				{#if showFoodFields}
					<div class="sm:col-span-2">
						<span class={labelCls}>
							Dietary Tags <span class="font-normal text-muted-foreground">(multi-select)</span>
						</span>
						<div class="flex flex-wrap gap-1.5">
							{#each merchantDietaryOptions as tag (tag.value)}
								{@const active = isMerchantDietarySelected(tag.value)}
								<button
									type="button"
									onclick={() => toggleMerchantDietary(tag.value)}
									aria-pressed={active}
									class="inline-flex items-center gap-1 px-2.5 py-1.5 rounded-xl text-xs font-bold border transition-all cursor-pointer {active
										? 'bg-primary text-white border-primary shadow-2xs'
										: 'bg-muted text-muted-foreground border-border hover:border-border'}"
								>
									{tag.label}
								</button>
							{/each}
						</div>
					</div>
					<div>
						<label for="pf-short-name" class={labelCls}>
							Kitchen Short Name (KOT Print)
						</label>
						<input id="pf-short-name" maxlength="60" bind:value={form.short_name} placeholder="e.g. CHK TK MOS" class={inputCls} />
					</div>
					<div>
						<label for="pf-spice" class={labelCls}>
							Spice Level
						</label>
						<div class="flex items-center gap-2">
							<Select.Root
								type="single"
								value={form.spice_level || '__none__'}
								onValueChange={(v) => {
									form.spice_level = v === '__none__' ? '' : v;
								}}
							>
								<Select.Trigger
									id="pf-spice"
									class="h-10 flex-1 rounded-xl border border-border bg-background px-3 text-xs font-medium text-foreground"
								>
									{form.spice_level === 'mild'
										? 'Mild'
										: form.spice_level === 'mild_medium'
											? 'Mild-Medium'
											: form.spice_level === 'medium'
												? 'Medium'
												: form.spice_level === 'medium_hot'
													? 'Medium-Hot'
													: form.spice_level === 'hot'
														? 'Hot'
														: form.spice_level === 'extra_hot'
															? 'Extra Hot'
															: 'None'}
								</Select.Trigger>
								<Select.Content>
									<Select.Item value="__none__" label="None">None</Select.Item>
									<Select.Item value="mild" label="Mild">Mild</Select.Item>
									<Select.Item value="mild_medium" label="Mild-Medium">Mild-Medium</Select.Item>
									<Select.Item value="medium" label="Medium">Medium</Select.Item>
									<Select.Item value="medium_hot" label="Medium-Hot">Medium-Hot</Select.Item>
									<Select.Item value="hot" label="Hot">Hot</Select.Item>
									<Select.Item value="extra_hot" label="Extra Hot">Extra Hot</Select.Item>
								</Select.Content>
							</Select.Root>
							{#if form.spice_level}
								<SpiceLevelBadge level={form.spice_level} compact />
							{/if}
						</div>
					</div>
				{/if}
				<div>
					<label for="pf-unit" class={labelCls}>
						Unit (Grouped)
					</label>
					<UnitPicker
						id="pf-unit"
						{unitGroups}
						bind:value={form.unit}
						placeholder="Select Unit (Optional)"
						onchange={(_code, matchedId) => {
							form.unit_id = matchedId || '';
						}}
					/>
				</div>
				<div>
					<label for="pf-unit-val" class={labelCls}>
						Unit Quantity (e.g. 1, 250)
					</label>
					<input
						id="pf-unit-val"
						type="number"
						min="0"
						step="any"
						inputmode="decimal"
						bind:value={form.unit_value}
						placeholder="e.g. 1"
						class="{inputCls} h-10 rounded-xl font-mono"
					/>
				</div>
			</div>

			<!-- Allergen Notes Chips (Food verticals only) -->
			{#if showFoodFields}
				<div class="space-y-1.5">
					<span class={labelCls}>
						Allergen Notes
					</span>
					<div class="flex flex-wrap gap-1.5">
						{#each ALLERGEN_CHOICES as al}
							{@const active = (form.allergens || []).includes(al)}
							<button
								type="button"
								onclick={() => toggleAllergen(al)}
								class="px-2.5 py-1 rounded-full text-xs font-bold border cursor-pointer transition-colors {active
									? 'bg-amber-100 text-amber-800 border-amber-400'
									: 'bg-muted text-muted-foreground border-border hover:border-amber-300'}"
							>
								{al}
							</button>
						{/each}
					</div>
				</div>
			{/if}

			<div>
				<label for="pf-desc" class={labelCls}>{t('p4_description')}</label>
				<textarea
					id="pf-desc"
					bind:value={form.description}
					rows="3"
					placeholder={t('ui_description_of_ingredients_and_flavor_prof')}
					class="w-full p-3 rounded-xl border border-border text-sm focus:border-primary focus:outline-none"
				></textarea>
			</div>

			<!-- AI Refined 2-3 Line Card Description (No Calories) -->
			<div class="rounded-xl border border-emerald-200 bg-emerald-50/50 p-3 space-y-2">
				<div class="flex items-center justify-between gap-2">
					<label for="pf-ai-desc" class="text-xs font-bold text-emerald-900">
						AI Refined Card Description (2-3 lines, No Calories)
					</label>
					<Button type="button" size="sm" variant="outline" disabled={refiningAI} onclick={handleAIRefine}>
						<Sparkles class="w-3.5 h-3.5 mr-1 text-emerald-600" />
						{refiningAI ? 'Refining...' : 'AI Refine'}
					</Button>
				</div>
				<textarea
					id="pf-ai-desc"
					bind:value={form.ai_description}
					rows="2"
					placeholder="Ingredients, dish heritage & dietary summary (2-3 lines)..."
					class="w-full p-2.5 rounded-xl border border-emerald-200/80 bg-background text-xs focus:border-emerald-500 focus:outline-none"
				></textarea>
			</div>

			<ProductReelField bind:videoUrl={form.video_url} bind:reelId={form.reel_id} mode="merchant" />
		</section>

		<section class="bg-background rounded-2xl border border-border/80 p-5 space-y-4 shadow-xs">
			<h2 class="text-sm font-black text-foreground dark:text-white">
				{showFoodFields ? 'Pricing, Stock & Preparation' : 'Pricing, Stock & Packaging'}
			</h2>
			<div data-field="price">
				<ProductPricingSection
					bind:basePrice={priceNum}
					bind:compareAtPrice={compareNum}
					bind:costPrice={costNum}
					bind:discountMode={discountModeState}
					bind:discountTiers={discountTiersState}
					bind:discountStartsAt={discountStartsAtState}
					bind:discountEndsAt={discountEndsAtState}
					bind:hasError={pricingHasError}
					unitLabel={form.unit || 'pcs'}
					currencySymbol={currSymbol}
					showValidation={showPricingValidation}
					requirePositive={form.is_available !== false}
				/>
				{#if fieldErrors.price}
					<p class="text-[11px] font-bold text-rose-600 mt-1.5" role="alert">{fieldErrors.price}</p>
				{/if}
			</div>
			<div class="grid grid-cols-1 md:grid-cols-3 gap-4">
				<div class="md:col-span-2">
					<label for="pf-discount-reason" class={labelCls}>{t('ui_discount_reason_optional_e_g_new_opening_b')}</label>
					<input id="pf-discount-reason" type="text" maxlength="120" bind:value={form.discount_reason} placeholder="e.g. New Opening, Black Friday" class={inputCls} />
				</div>
				<div>
					<label for="pf-stock" class={labelCls}>{t('ui_stock_quantity_units')}</label>
					<input id="pf-stock" type="number" min="0" bind:value={form.stock_quantity} placeholder="50" class="{inputCls} font-mono" />
				</div>
				<div>
					<label for="pf-low-stock" class={labelCls}>{t('ui_low_stock_warning_level')}</label>
					<input id="pf-low-stock" type="number" min="0" bind:value={form.low_stock_threshold} placeholder="5" class="{inputCls} font-mono" />
				</div>
				<div>
					<label for="pf-prep" class={labelCls}>
						{showFoodFields ? 'Kitchen Preparation Time (min)' : 'Packaging / Ready Time (min)'}
					</label>
					<input id="pf-prep" type="number" min="0" max="240" bind:value={form.prep_time_min} placeholder={showFoodFields ? '20' : '10'} class="{inputCls} font-mono" />
				</div>
				<div>
					<label for="pf-origin" class={labelCls}>{t('ui_country_of_origin_optional')}</label>
					<CountrySelect id="pf-origin" bind:value={form.country_of_origin} placeholder={t('ui_not_specified')} clearLabel={t('ui_not_specified_2')} />
				</div>
			</div>

			<!-- Product VAT Override -->
			<div class="pt-2 border-t border-border">
				<span class={labelCls}>Product VAT Override</span>
				<div class="flex flex-wrap gap-1.5">
					<button
						type="button"
						onclick={() => (productVatMode = 'inherit')}
						class="px-2.5 py-1.5 rounded-xl text-xs font-bold border transition-all cursor-pointer {productVatMode === 'inherit'
							? 'bg-primary text-white border-primary'
							: 'bg-muted text-muted-foreground border-border hover:border-border'}"
					>
						Inherit Store VAT
					</button>
					<button
						type="button"
						onclick={() => (productVatMode = 'exempt')}
						class="px-2.5 py-1.5 rounded-xl text-xs font-bold border transition-all cursor-pointer {productVatMode === 'exempt'
							? 'bg-primary text-white border-primary'
							: 'bg-muted text-muted-foreground border-border hover:border-border'}"
					>
						0% (Exempt)
					</button>
					<button
						type="button"
						onclick={() => (productVatMode = 'custom')}
						class="px-2.5 py-1.5 rounded-xl text-xs font-bold border transition-all cursor-pointer {productVatMode === 'custom'
							? 'bg-primary text-white border-primary'
							: 'bg-muted text-muted-foreground border-border hover:border-border'}"
					>
						Custom %
					</button>
				</div>
				{#if productVatMode === 'custom'}
					<input
						id="pf-vat-custom"
						type="number"
						min="0"
						max="100"
						step="0.01"
						inputmode="decimal"
						bind:value={productVatCustomValue}
						placeholder="e.g. 20"
						class="{inputCls} mt-2 font-mono max-w-[10rem]"
					/>
				{/if}
				<p class="text-[11px] text-muted-foreground mt-1.5">
					Overrides the store's VAT rate for this item only. "Inherit" falls back to the store (then country) default.
				</p>
			</div>

			<!-- Effective Platform Commission (Read-Only Summary) -->
			<div class="pt-3 border-t border-border">
				<div class="flex flex-wrap items-center justify-between gap-2.5 rounded-xl border border-border/80/80 bg-muted/80/60 px-3.5 py-2.5">
					<div class="flex items-center gap-2.5 min-w-0">
						<div class="w-8 h-8 rounded-lg bg-emerald-50 dark:bg-emerald-950/60 text-emerald-600 dark:text-emerald-400 flex items-center justify-center shrink-0">
							<BadgeDollarSign class="w-4 h-4" />
						</div>
						<div class="min-w-0">
							<div class="flex items-center gap-2 flex-wrap">
								<span class="text-xs font-bold text-foreground">Effective Platform Commission</span>
								<span class="px-2 py-0.5 rounded-full bg-emerald-100 dark:bg-emerald-950 text-emerald-700 dark:text-emerald-300 text-[11px] font-black">
									{commissionSummary?.label ?? `${(merchantStore.merchant as { commission_rate?: number } | null)?.commission_rate ?? 15}%`}
								</span>
							</div>
							<p class="text-[11px] text-muted-foreground truncate">
								{commissionSummary?.scope ?? 'Store Standard Rate'} · Category or product overrides apply automatically at checkout
							</p>
						</div>
					</div>
					<a
						href="/merchant/payouts?tab=commission"
						class="inline-flex items-center gap-1 text-xs font-bold text-primary dark:text-indigo-400 hover:underline shrink-0"
					>
						<span>Request Rate Negotiation</span>
						<ArrowUpRight class="w-3.5 h-3.5" />
					</a>
				</div>
			</div>
		</section>

		<!-- Global Shipping -->
		<section class="bg-background rounded-2xl border border-border/80 p-5 space-y-4 shadow-xs {form.is_global_shippable ? 'ring-2 ring-blue-500/30' : ''}">
			<div class="flex items-center justify-between">
				<div class="flex items-center gap-2">
					<Globe class="w-4 h-4 text-blue-600" />
					<h2 class="text-sm font-black text-foreground">{t('ui_global_shipping')}</h2>
				</div>
				<label class="relative inline-flex items-center cursor-pointer">
					<input type="checkbox" bind:checked={form.is_global_shippable} class="sr-only peer" />
					<div class="w-9 h-5 bg-muted peer-focus:outline-none rounded-full peer peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-background after:rounded-full after:h-4 after:w-4 after:transition-all peer-checked:bg-blue-600"></div>
				</label>
			</div>
			<p class="text-[11px] text-muted-foreground">
				{t('ui_enable_this_to_list_this_product_on_the_gl')}
			</p>

			{#if form.is_global_shippable}
				<div class="grid grid-cols-1 md:grid-cols-2 gap-4 pt-2 border-t border-border">
					<div>
						<label for="pf-shipping-cat" class={labelCls}>{t('ui_shipping_category_2')}</label>
						<Select.Root type="single" bind:value={form.shipping_category}>
							<Select.Trigger
								id="pf-shipping-cat"
								class="h-10 w-full rounded-xl border border-border bg-background px-3 text-xs font-medium text-foreground"
							>
								{form.shipping_category === 'frozen'
									? t('ui_frozen')
									: form.shipping_category === 'ambient'
										? t('ui_ambient')
										: form.shipping_category === 'fragile'
											? t('ui_fragile')
											: t('ui_dry_shelf_stable')}
							</Select.Trigger>
							<Select.Content>
								<Select.Item value="dry" label={t('ui_dry_shelf_stable')}>{t('ui_dry_shelf_stable')}</Select.Item>
								<Select.Item value="frozen" label={t('ui_frozen')}>{t('ui_frozen')}</Select.Item>
								<Select.Item value="ambient" label={t('ui_ambient')}>{t('ui_ambient')}</Select.Item>
								<Select.Item value="fragile" label={t('ui_fragile')}>{t('ui_fragile')}</Select.Item>
							</Select.Content>
						</Select.Root>
					</div>
					<div>
						<label for="pf-weight" class={labelCls}>{t('ui_weight_grams')}</label>
						<input id="pf-weight" type="number" min="1" bind:value={form.shipping_weight_gram} placeholder="500" class="{inputCls} font-mono" />
					</div>
					<div>
						<label for="pf-shelf" class={labelCls}>{t('ui_shelf_life_days')}</label>
						<input id="pf-shelf" type="number" min="1" bind:value={form.shelf_life_days} placeholder="90" class="{inputCls} font-mono" />
					</div>
					<div>
						<label for="pf-global-price" class={labelCls}>{t('ui_global_price_optional')}</label>
						<div class="flex gap-2">
							<input id="pf-global-price" type="number" min="0" step="0.01" bind:value={form.global_price} placeholder="12.99" class="{inputCls} font-mono flex-1" />
							<Select.Root type="single" bind:value={form.global_currency}>
								<Select.Trigger
									class="w-24 h-10 px-2.5 rounded-xl border border-border bg-background text-xs font-mono font-semibold text-foreground"
								>
									{form.global_currency || 'USD'}
								</Select.Trigger>
								<Select.Content>
									{#each ['USD', 'EUR', 'GBP', 'AED', 'SAR', 'MYR', 'SGD', 'BDT'] as cur (cur)}
										<Select.Item value={cur} label={cur}>{cur}</Select.Item>
									{/each}
								</Select.Content>
							</Select.Root>
						</div>
					</div>
				</div>
			{/if}
		</section>

		<!-- Unified Item-Level Modifier / Option Groups -->
		<section class="bg-background rounded-2xl border border-border/80 p-5 space-y-4 shadow-xs">
			<div class="flex flex-wrap items-center justify-between gap-2">
				<div class="flex items-center gap-2">
					<Layers class="w-4 h-4 text-primary" />
					<h2 class="text-sm font-black text-foreground">
						{t('ui_customizations_variants_add_ons')}
					</h2>
				</div>
				<div class="flex flex-wrap gap-1.5">
					{#if showFoodFields}
						<button
							type="button"
							onclick={applyPizzaPreset}
							class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg bg-amber-50 text-amber-800 border border-amber-200 hover:bg-amber-100 text-[11px] font-bold cursor-pointer"
						>
							<UtensilsCrossed class="w-3 h-3 shrink-0" />
							<span>{t('ui_pizza_preset')}</span>
						</button>
					{:else}
						<button
							type="button"
							onclick={applyRetailPreset}
							class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg bg-indigo-50 text-indigo-800 border border-indigo-200 hover:bg-indigo-100 text-[11px] font-bold cursor-pointer"
						>
							<Layers class="w-3 h-3 shrink-0" />
							<span>Size & Color Preset</span>
						</button>
					{/if}
					<button
						type="button"
						onclick={addAddonRow}
						class="px-2.5 py-1 rounded-lg bg-emerald-50 text-emerald-700 border border-emerald-200 hover:bg-emerald-100 text-[11px] font-bold cursor-pointer"
					>
						+ {t('ui_add_on')}
					</button>
				</div>
			</div>
			<p class="text-[11px] text-muted-foreground">
				Configure Mandatory or Optional option groups with Single or Multiple selection rules (sizes, toppings, colors, extras).
			</p>

			<ModifierGroupEditor bind:groups={modifierGroups} showValidation={showModifierValidation} />

			{#if !showFoodFields || (form.sku_variants?.length ?? 0) > 0}
				<div class="pt-3 border-t border-border">
					<SkuVariantEditor
						bind:variants={form.sku_variants}
						currencySymbol={country.current?.currency_symbol || ''}
						defaultPrice={Number(form.price) || 0}
					/>
				</div>
			{/if}

			{#if (form.addons?.length ?? 0) > 0}
				<div class="space-y-2 pt-2 border-t border-border">
					<span class="text-xs font-bold text-foreground block">{t('ui_add_ons_extra_items')}</span>
					{#each form.addons ?? [] as ad, aIdx (aIdx)}
						<div class="flex flex-wrap items-center gap-2">
							<label class="w-8 h-8 rounded-lg border border-border bg-background overflow-hidden flex items-center justify-center shrink-0 cursor-pointer hover:border-primary" title={t('ui_upload_image_3')}>
								<input type="file" accept="image/*" class="hidden" onchange={(e) => uploadCustomThumb(e, (url) => (ad.image_url = url))} />
								{#if ad.image_url}
									<img
										src={mediaUrl(ad.image_url)}
										alt={ad.name || 'Add-on'}
										onerror={(e) => { (e.currentTarget as HTMLImageElement).src = PLACEHOLDER_IMG; }}
										class="w-full h-full object-cover"
									/>
								{:else}
									<Upload class="w-3.5 h-3.5 text-muted-foreground" />
								{/if}
							</label>
							<input
								bind:value={ad.name}
								placeholder={t('ui_add_on_name_e_g_extra_cheese')}
								class="flex-1 min-w-[130px] h-8 px-2.5 rounded-lg border border-border bg-background text-xs"
							/>
							<input
								bind:value={ad.image_url}
								placeholder={t('ui_image_url_optional')}
								class="w-36 h-8 px-2 rounded-lg border border-border bg-background text-[11px]"
							/>
							<input
								type="number"
								step="0.01"
								min="0"
								bind:value={ad.price}
								placeholder="+1.50"
								class="w-20 h-8 px-2 rounded-lg border border-border bg-background text-xs font-mono"
							/>
							<button
								type="button"
								onclick={() => (form.addons = (form.addons || []).filter((_, i) => i !== aIdx))}
								class="p-1 text-rose-600 hover:bg-rose-50 rounded cursor-pointer"
							>
								<Trash2 class="w-3.5 h-3.5" />
							</button>
						</div>
					{/each}
				</div>
			{/if}
		</section>

		<SeoMetadataSection
			bind:slug={form.slug}
			bind:metaTitle={form.meta_title}
			bind:metaDescription={form.meta_description}
			bind:metaKeywords={form.meta_keywords}
			sourceName={form.name}
			sourceDescription={form.description}
			urlPrefix="/products/"
		/>
	</div>

	<!-- Multi-Image Gallery -->
	<div class="space-y-6">
		<section class="bg-background rounded-2xl border border-border/80 p-5 space-y-3 shadow-xs">
			<div class="flex items-center justify-between gap-2">
				<h2 class="text-sm font-black text-foreground">
					{showFoodFields ? 'Dish Photos' : 'Product Images'} ({galleryUrls.length})
				</h2>
				{#if galleryUrls.length > 0}
					<button
						type="button"
						onclick={() => setGalleryUrls([])}
						class="text-[11px] font-bold text-rose-600 hover:underline cursor-pointer"
					>
						Clear all
					</button>
				{/if}
			</div>

			{#if galleryUrls.length > 0}
				<div class="grid grid-cols-2 gap-2.5">
					{#each galleryUrls as url, idx (url + idx)}
						<div class="group relative aspect-square rounded-xl border border-border bg-muted overflow-hidden {idx === 0 ? 'col-span-2 aspect-[4/3]' : ''}">
							<img
								src={mediaUrl(url)}
								alt={t('ui_preview')}
								onerror={(e) => { (e.currentTarget as HTMLImageElement).src = PLACEHOLDER_IMG; }}
								class="w-full h-full object-cover"
							/>
							{#if idx === 0}
								<span class="absolute top-2 left-2 rounded-md bg-emerald-600 px-2 py-0.5 text-[10px] font-bold text-white shadow-xs">
									Cover
								</span>
							{:else}
								<button
									type="button"
									onclick={() => setCoverImage(idx)}
									class="absolute top-2 left-2 rounded-md bg-background/75 hover:bg-background px-2 py-0.5 text-[10px] font-bold text-white cursor-pointer"
								>
									Set Cover
								</button>
							{/if}
							<button
								type="button"
								onclick={() => removeGalleryImage(idx)}
								aria-label="Remove image"
								class="absolute top-2 right-2 w-6 h-6 rounded-full bg-rose-600/90 hover:bg-rose-700 text-white flex items-center justify-center shadow-xs cursor-pointer"
							>
								<X class="w-3.5 h-3.5" />
							</button>
						</div>
					{/each}
				</div>
			{:else}
				<div class="aspect-square w-full rounded-xl border border-dashed border-border bg-muted overflow-hidden flex items-center justify-center">
					<span class="text-xs text-muted-foreground">{t('ui_no_photo_uploaded')}</span>
				</div>
			{/if}

			<label
				class="flex items-center justify-center gap-1.5 h-10 rounded-xl border border-violet-200 bg-violet-50 text-primary hover:bg-violet-100 text-xs font-bold cursor-pointer transition-colors"
			>
				<input
					type="file"
					accept="image/jpeg,image/png,image/webp,image/gif"
					multiple
					class="hidden"
					disabled={uploading}
					onchange={handleImageUpload}
				/>
				{#if uploading}
					<RefreshCw class="w-3.5 h-3.5 animate-spin" />
					<span>{t('uploading')}</span>
				{:else}
					<Upload class="w-3.5 h-3.5" />
					<span>Upload Images</span>
				{/if}
			</label>

			<div>
				<label for="pf-img" class={labelCls}>{t('ui_or_photo_image_url')}</label>
				<div class="flex gap-1.5">
					<input
						id="pf-img"
						bind:value={imageUrlInput}
						onkeydown={(e) => {
							if (e.key === 'Enter') {
								e.preventDefault();
								addImageUrlFromInput();
							}
						}}
						placeholder="https://..."
						class={inputCls}
					/>
					<button
						type="button"
						onclick={addImageUrlFromInput}
						class="h-10 px-3 rounded-xl border border-border bg-muted hover:bg-muted text-xs font-bold text-foreground shrink-0 cursor-pointer"
					>
						Add
					</button>
				</div>
			</div>
		</section>
	</div>

	<!-- Actions -->
	<div class="lg:col-span-3 flex justify-between items-center gap-2 pt-4 border-t border-border/80">
		<Button type="button" variant="ghost" size="sm" onclick={clearForm} class="rounded-xl text-xs text-muted-foreground hover:text-rose-600 cursor-pointer">
			{t('ui_clear_form')}
		</Button>
		<div class="flex gap-2">
			<Button type="button" variant="outline" size="sm" onclick={() => (currentStep = 2)} class="rounded-xl text-xs cursor-pointer">
				<ArrowLeft class="w-3.5 h-3.5 mr-1" /> {t('ui_back_2')}
			</Button>
			<Button type="button" variant="outline" size="sm" onclick={oncancel} class="rounded-xl text-xs cursor-pointer">
				{t('p4_cancel')}
			</Button>
			<Button
				type="submit"
				size="sm"
				disabled={saving || uploading}
				class="rounded-xl bg-primary hover:bg-primary/90 text-white text-xs font-bold cursor-pointer"
			>
				{saving ? (t('saving')) : submitLabel}
			</Button>
		</div>
	</div>
</form>
{/if}
