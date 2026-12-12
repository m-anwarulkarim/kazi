<script lang="ts">
	import { t, i18n } from '$lib/i18n/index.svelte.js';
	import { country } from '$lib/stores/country.svelte';
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { api } from '$lib/api';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Textarea } from '$lib/components/ui/textarea/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import { toast } from 'svelte-sonner';
	import ModifierGroupEditor, { type ModifierGroup } from '$lib/components/shared/ModifierGroupEditor.svelte';
	import SkuVariantEditor, { type SkuVariantRow } from '$lib/components/shared/SkuVariantEditor.svelte';
	import CategoryTreePicker from '$lib/components/shared/CategoryTreePicker.svelte';
	import BrandPicker from '$lib/components/shared/BrandPicker.svelte';
	import ImageUploadField from '$lib/components/admin/category-tree/image-upload-field.svelte';
	import AiCatalogAssistButton from '$lib/components/shared/AiCatalogAssistButton.svelte';
	import FoodAttributesSection from '$lib/components/shared/FoodAttributesSection.svelte';
	import ProductPricingSection from '$lib/components/shared/ProductPricingSection.svelte';
	import { formatCurrency } from '$lib/utils/formatters';
	import { fieldErrorClass, mapApiErrorToField, scrollToFirstError, type FieldErrors } from '$lib/utils/form-errors';
	import { getProductFormSchema } from '$lib/config/vertical-form-schemas';
	import { resolveLocalized } from '$lib/utils/localized-field';
	import {
		ArrowLeft,
		Package,
		DollarSign,
		Boxes,
		Tags,
		Save,
		CheckCircle2,
		AlertCircle,
		Sparkles,
		Layers
	} from 'lucide-svelte';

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
		name: string;
		name_bn?: string;
		parent_id?: string | null;
		merchant_id?: string;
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
		slug?: string;
		vertical_slug?: string;
		units?: UnitItem[];
	}

	let saving = $state(false);
	let loading = $state(true);

	let stores = $state<StoreItem[]>([]);
	let categories = $state<CategoryItem[]>([]);
	let globalCategories = $state<CategoryItem[]>([]);
	let unitGroups = $state<UnitGroup[]>([]);

	// Form values
	let name = $state('');
	let merchantId = $state<string>('');
	let isMasterMode = $derived(!merchantId);
	let lastWasMaster = $state(true);
	let categoryId = $state<string>('');
	let selectedCategoryIds = $state<string[]>([]);
	let description = $state('');
	let imageUrl = $state('');
	let unit = $state('');
	let unitValue = $state<number>(0);
	let customUnit = $state('');
	let basePrice = $state<number>(0);
	let compareAtPrice = $state<number>(0);
	let costPrice = $state<number>(0);
	let sku = $state('');
	let barcode = $state('');
	let brand = $state('');
	let brandId = $state<string | null>(null);
	let prepTimeMin = $state<number>(15);
	let stockQuantity = $state<number>(50);
	let trackStock = $state(false);
	let isAvailable = $state(true);
	let isFeatured = $state(false);
	let foodType = $state('HALAL');
	let dietaryTags = $state<string[]>(['HALAL']);
	let spiceLevel = $state<string>('none');
	let allergens = $state<string[]>([]);
	let allCuisines = $state<{ id: string; name: string; name_bn?: string }[]>([]);
	let selectedCuisineIds = $state<string[]>([]);
	let sortOrder = $state<number>(0);

	function toggleCuisine(id: string) {
		if (selectedCuisineIds.includes(id)) {
			selectedCuisineIds = selectedCuisineIds.filter((c) => c !== id);
		} else if (selectedCuisineIds.length < 5) {
			selectedCuisineIds = [...selectedCuisineIds, id];
		} else {
			toast.error('Maximum 5 cuisines per dish');
		}
	}
	let modifierGroups = $state<ModifierGroup[]>([]);
	let skuVariants = $state<SkuVariantRow[]>([]);
	let showValidation = $state(false);
	let fieldErrors = $state<FieldErrors>({});

	let selectedStoreSchema = $derived.by(() => {
		const store = stores.find((s) => s.id === merchantId);
		const slugs = store?.service_slugs?.length
			? store.service_slugs
			: store?.business_type
				? [store.business_type]
				: [];
		return getProductFormSchema(slugs);
	});
	let showFoodFields = $derived(
		selectedStoreSchema.some((f) => f.key === 'dietary_tags' || f.key === 'spice_level' || f.key === 'cuisine_ids')
	);

	async function loadDependencies() {
		try {
			loading = true;
			const [storeRes, catRes, globalCatRes] = await Promise.all([
				api.get<StoreItem[]>('/admin/stores'),
				api.get<CategoryItem[]>('/admin/catalog/categories'),
				api.get<CategoryItem[]>('/admin/catalog/global-categories').catch(() => ({ success: false, data: [] as CategoryItem[] }))
			]);

			if (storeRes.success && storeRes.data) {
				stores = storeRes.data;
				const paramMerchantId = page.url.searchParams.get('merchant_id')?.trim() || '';
				if (paramMerchantId && stores.some((s) => s.id === paramMerchantId)) {
					merchantId = paramMerchantId;
					lastWasMaster = false;
				} else {
					merchantId = '';
					lastWasMaster = true;
				}
			}
			if (catRes.success && catRes.data) {
				categories = catRes.data;
			}
			if (globalCatRes.success && Array.isArray(globalCatRes.data)) {
				globalCategories = globalCatRes.data;
			}
			api
				.get<UnitGroup[]>('/catalog/unit-groups')
				.then((uRes) => {
					if (uRes.success && Array.isArray(uRes.data)) {
						unitGroups = uRes.data;
					}
				})
				.catch(() => {});
			api
				.get<{ id: string; name: string; name_bn?: string }[]>('/admin/cuisines')
				.then((cRes) => {
					if (cRes.success && Array.isArray(cRes.data)) {
						allCuisines = cRes.data;
					}
				})
				.catch(() => {});
		} catch (err) {
			toast.error(t('p4_toast_ae409ecc'));
		} finally {
			loading = false;
		}
	}

	let availableCategories = $derived.by(() => {
		if (isMasterMode) return globalCategories;
		return categories.filter((c) => !c.merchant_id || c.merchant_id === merchantId);
	});

	let selectedStoreCurrency = $derived.by(() => {
		const store = stores.find((s) => s.id === merchantId);
		return (
			store?.currency ||
			store?.country?.currency ||
			store?.country?.currency_code ||
			i18n.currency ||
			country.current.currency
		).toUpperCase();
	});

	let selectedCurrencySymbol = $derived(
		i18n.fxRates[selectedStoreCurrency]?.symbol ?? selectedStoreCurrency
	);

	async function handleSubmit(e: Event) {
		e.preventDefault();
		showValidation = true;
		const errs: FieldErrors = {};
		if (!name.trim()) {
			errs.name = 'Product name is required.';
		}
		if (Number(basePrice) < 0) {
			errs.base_price = 'Price cannot be negative.';
		}
		if (!isMasterMode) {
			const hasInvalidModifier = modifierGroups.some(
				(g) => !g.name.trim() || g.options.some((o) => !o.name.trim())
			);
			if (hasInvalidModifier) {
				errs.modifier_groups = 'Please fill in all Modifier Group and Option names.';
			}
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

		try {
			saving = true;
			const resolvedUnit = (unit === '__custom__' ? customUnit : unit).trim();

			if (isMasterMode) {
				const masterPayload = {
					name: name.trim(),
					description: description.trim() || undefined,
					image_url: imageUrl.trim() || undefined,
					default_price: Math.max(0, Number(basePrice) || 0),
					currency: selectedStoreCurrency,
					unit: resolvedUnit || undefined,
					unit_value: Number(unitValue) > 0 ? Number(unitValue) : undefined,
					brand: brand.trim() || undefined,
					sku: sku.trim() || undefined,
					barcode: barcode.trim() || undefined,
					dietary_tags: dietaryTags,
					allergens,
					is_active: Boolean(isAvailable),
					master_category_id: categoryId || undefined
				};
				const res = await api.post<{ id?: string }>('/admin/catalog/master-products', masterPayload);
				if (res.success) {
					toast.success('Product saved to Master Catalog');
					goto('/admin/catalog/master-products');
				} else {
					const msg = res.error || res.message || 'Failed to save master product';
					const mapped = mapApiErrorToField(msg, {
						name: /name/i,
						base_price: /price/i
					});
					if (mapped) {
						fieldErrors = { [mapped.field]: mapped.message };
						void scrollToFirstError(fieldErrors);
					}
					toast.error(msg);
				}
				return;
			}

			const matchedUnitObj = unitGroups
				.flatMap((g) => g.units || [])
				.find((u) => u.code === resolvedUnit || u.label === resolvedUnit);
			const payload = {
				merchant_id: merchantId,
				category_id: categoryId ? categoryId : undefined,
				category_ids: selectedCategoryIds.length > 0 ? selectedCategoryIds : undefined,
				name: name.trim(),
				description: description.trim() || undefined,
				image_url: imageUrl.trim() || undefined,
				unit: resolvedUnit || undefined,
				unit_id: matchedUnitObj?.id || undefined,
				unit_value: Number(unitValue) > 0 ? Number(unitValue) : undefined,
				base_price: Math.max(0, Number(basePrice) || 0),
				compare_at_price: Number(compareAtPrice) || 0,
				cost_price: Number(costPrice) || 0,
				currency: selectedStoreCurrency,
				sku: sku.trim() || undefined,
				barcode: barcode.trim() || undefined,
				brand: brand.trim() || undefined,
				brand_id: brandId || undefined,
				prep_time_min: Number(prepTimeMin) > 0 ? Number(prepTimeMin) : undefined,
				stock_quantity: trackStock ? Number(stockQuantity) : null,
				track_stock: Boolean(trackStock),
				is_available: Boolean(isAvailable),
				is_featured: Boolean(isFeatured),
				dietary_tags: showFoodFields ? dietaryTags : [],
				spice_level: showFoodFields && spiceLevel !== 'none' ? spiceLevel : undefined,
				allergens: showFoodFields ? allergens : [],
				sort_order: Number(sortOrder) || 0,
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

			const res = await api.post<{ id?: string }>('/admin/catalog/products', payload);
			if (res.success) {
				const createdId = res.data?.id;
				if (createdId && showFoodFields && selectedCuisineIds.length > 0) {
					try {
						const cuiRes = await api.put(`/admin/catalog/products/${createdId}/cuisines`, {
							cuisine_ids: selectedCuisineIds
						});
						if (!cuiRes.success) {
							toast.warning('Product created, but cuisine tags could not be saved.');
						}
					} catch {
						toast.warning('Product created, but cuisine tags could not be saved.');
					}
				}
				toast.success(t('p4_toast_895c49b5'));
				goto('/admin/catalog/products');
			} else {
				const msg = res.error || res.message || 'Failed to save product';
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
			}
		} catch (err: any) {
			const msg = err?.message || t('p4_toast_76fee99d');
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
		loadDependencies();
	});
</script>

<svelte:head>
	<title>Add Product | KAZI SuperApp Admin</title>
</svelte:head>

<div class="space-y-6 max-w-5xl mx-auto pb-12">
	<!-- Page Header -->
	<div class="flex items-center justify-between pb-4 border-b border-slate-200">
		<div class="flex items-center gap-3">
			<a href="/admin/catalog/products">
				<Button variant="outline" size="icon" class="rounded-xl border-slate-200 text-slate-700 hover:text-slate-900 h-10 w-10 cursor-pointer shadow-2xs">
					<ArrowLeft class="w-4 h-4" />
				</Button>
			</a>
			<div>
				<h1 class="text-xl lg:text-2xl font-black text-slate-900 tracking-tight flex items-center gap-2">
					<Package class="w-6 h-6 text-[#5B4DFF]" />
					<span>Add Product</span>
				</h1>
				<p class="text-xs text-slate-400 mt-0.5 font-medium">
					Configure food or grocery item details, pricing, and inventory
				</p>
			</div>
		</div>

		<Badge variant="outline" class="border-[#5B4DFF]/30 text-[#5B4DFF] bg-[#5B4DFF]/5 text-xs font-bold px-3 py-1">
			Catalog Creator
		</Badge>
	</div>

	<!-- Form Layout (2 Columns) -->
	<form onsubmit={handleSubmit} class="grid grid-cols-1 lg:grid-cols-3 gap-6">
		<!-- Left Column: General Info & Pricing (2 Cols) -->
		<div class="lg:col-span-2 space-y-6">
			<!-- General Info Card -->
			<Card class="rounded-2xl border-slate-200/90 shadow-2xs bg-white">
				<CardHeader class="p-5 sm:p-6 border-b border-slate-100">
					<CardTitle class="text-sm font-bold text-slate-900 flex items-center gap-2">
						<Package class="w-4 h-4 text-[#5B4DFF]" />
						<span>General Details</span>
					</CardTitle>
				</CardHeader>
				<CardContent class="p-5 sm:p-6 space-y-4">
					<div data-field="name">
						<div class="flex flex-wrap items-center justify-between gap-2 mb-1.5">
							<label for="product-name" class="text-xs font-bold text-slate-700">
								Product Name *
							</label>
							<AiCatalogAssistButton
								entityType="product"
								currentTitle={name}
								currentDescription={description}
								currentTags={dietaryTags}
								currentAllergens={allergens}
								currentSpiceLevel={spiceLevel}
								imageUrl={imageUrl}
								serviceSlug={stores.find((s) => s.id === merchantId)?.business_type || ''}
								countryCode={country.code}
								onApply={(res) => {
									name = res.title;
									description = res.description;
									if (res.suggested_allergens?.length) {
										allergens = res.suggested_allergens;
									}
									if (res.suggested_spice_level) {
										spiceLevel = res.suggested_spice_level;
									}
								}}
							/>
						</div>
						<Input
							id="product-name"
							bind:value={name}
							oninput={() => (fieldErrors = { ...fieldErrors, name: '' })}
							placeholder="e.g. Basmati Mutton Kacchi Biryani"
							class="h-10 rounded-xl bg-slate-50 border-slate-200 text-xs font-semibold focus-visible:ring-[#5B4DFF] {fieldErrorClass(Boolean(fieldErrors.name))}"
							required
						/>
						{#if fieldErrors.name}
							<p class="mt-1 text-xs font-medium text-red-600">{fieldErrors.name}</p>
						{/if}
					</div>

					<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
						<div class="min-w-0" data-field="merchant_id">
							<label for="restaurant-select" class="text-xs font-bold text-slate-700 block mb-1.5">
								Restaurant / Store (optional)
							</label>
							<select
								id="restaurant-select"
								bind:value={merchantId}
								onchange={() => {
									fieldErrors = { ...fieldErrors, merchant_id: '' };
									const nowMaster = !merchantId;
									if (nowMaster !== lastWasMaster) {
										categoryId = '';
										selectedCategoryIds = [];
										lastWasMaster = nowMaster;
									}
								}}
								class="w-full h-10 px-3 rounded-xl bg-slate-50 border border-slate-200 text-xs font-semibold text-slate-800 focus:ring-2 focus:ring-[#5B4DFF] focus:outline-none {fieldErrorClass(Boolean(fieldErrors.merchant_id))}"
							>
								<option value="">No Store — Save to Master Catalog (Assign Later)</option>
								{#each stores as store}
									<option value={store.id}>{store.business_name}</option>
								{/each}
							</select>
							{#if fieldErrors.merchant_id}
								<p class="mt-1 text-xs font-medium text-red-600">{fieldErrors.merchant_id}</p>
							{/if}
							{#if isMasterMode}
								<div class="mt-2 inline-flex items-center gap-1.5 rounded-lg border border-indigo-200 bg-indigo-50/80 px-2.5 py-1.5 text-[11px] font-semibold text-indigo-700">
									<Layers class="w-3.5 h-3.5 shrink-0" />
									<span>Saving to Master Catalog — assign to one or more merchants anytime</span>
								</div>
							{/if}
						</div>

						<div>
							<span class="text-xs font-bold text-slate-700 block mb-1.5">
								Brand (optional)
							</span>
							<BrandPicker
								endpoint="/admin/catalog/brands"
								bind:brandId={brandId}
								bind:brandName={brand}
								placeholder="Select or create brand..."
							/>
						</div>
					</div>

					<div class="space-y-1.5">
						<span class="text-xs font-bold text-slate-700 block">
							Categories (Parent → Child → Sub-Child)
						</span>
						<CategoryTreePicker
							categories={availableCategories}
							bind:primaryId={categoryId}
							bind:selectedIds={selectedCategoryIds}
							verticalLabel={stores.find((s) => s.id === merchantId)?.business_type || ''}
						/>
					</div>

					<div>
						<label for="product-description" class="text-xs font-bold text-slate-700 block mb-1.5">
							Description
						</label>
						<Textarea
							id="product-description"
							bind:value={description}
							rows={3}
							placeholder="Enter ingredients, preparation style, portion size, and highlights..."
							class="rounded-xl bg-slate-50 border-slate-200 text-xs focus-visible:ring-[#5B4DFF]"
						/>
					</div>

					<div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
						<div class="sm:col-span-2">
							<ImageUploadField
								id="product-image"
								label="Product Image"
								bind:value={imageUrl}
								folder="products"
							/>
						</div>

						<div class="min-w-0">
							<label for="product-unit" class="text-xs font-bold text-slate-700 block mb-1.5">
								Unit (Grouped)
							</label>
							<div class="grid grid-cols-[76px_minmax(0,1fr)] items-center gap-2">
								<Input
									id="product-unit-value"
									type="number"
									min="0"
									step="any"
									bind:value={unitValue}
									placeholder="Qty"
									class="h-10 w-full min-w-0 rounded-xl bg-slate-50 border-slate-200 text-xs font-semibold focus-visible:ring-[#5B4DFF]"
								/>
								<select
									id="product-unit"
									bind:value={unit}
									class="h-10 w-full min-w-0 px-2.5 rounded-xl bg-slate-50 border border-slate-200 text-xs font-semibold text-slate-800 focus:ring-2 focus:ring-[#5B4DFF] focus:outline-none"
								>
									<option value="">Select Unit</option>
									{#each unitGroups as g (g.id)}
										<optgroup label={resolveLocalized(g, 'name', i18n.currentLocale) || g.name}>
											{#each g.units || [] as u (u.id || u.code)}
												<option value={u.code}>{resolveLocalized(u, 'label', i18n.currentLocale) || u.label}</option>
											{/each}
										</optgroup>
									{/each}
									<option value="__custom__">Custom unit...</option>
								</select>
							</div>
							{#if unit === '__custom__'}
								<Input
									id="product-custom-unit"
									bind:value={customUnit}
									placeholder="e.g. 1 pack / 500g"
									class="mt-2 h-9 rounded-xl bg-slate-50 border-slate-200 text-xs focus-visible:ring-[#5B4DFF]"
								/>
							{/if}
						</div>
					</div>
				</CardContent>
			</Card>

			<!-- Pricing Card -->
			<Card class="rounded-2xl border-slate-200/90 shadow-2xs bg-white">
				<CardHeader class="p-5 sm:p-6 border-b border-slate-100">
					<CardTitle class="text-sm font-bold text-slate-900 flex items-center gap-2">
						<DollarSign class="w-4 h-4 text-[#5B4DFF]" />
						<span>Pricing ({selectedStoreCurrency})</span>
					</CardTitle>
				</CardHeader>
				<CardContent class="p-5 sm:p-6">
					<ProductPricingSection
						bind:basePrice
						bind:compareAtPrice
						bind:costPrice
						currencySymbol={selectedCurrencySymbol}
						{showValidation}
					/>
				</CardContent>
			</Card>

			{#if !isMasterMode}
				<!-- Modifier / Option Groups Card -->
				<Card class="rounded-2xl border-slate-200/90 shadow-2xs bg-white">
					<CardHeader class="p-5 sm:p-6 border-b border-slate-100">
						<CardTitle class="text-sm font-bold text-slate-900 flex items-center gap-2">
							<Tags class="w-4 h-4 text-[#5B4DFF]" />
							<span>Modifier & Option Groups ({modifierGroups.length})</span>
						</CardTitle>
					</CardHeader>
					<CardContent class="p-5 sm:p-6">
						<ModifierGroupEditor bind:groups={modifierGroups} {showValidation} />
					</CardContent>
				</Card>

				<!-- Retail SKU Variants Card -->
				<SkuVariantEditor
					bind:variants={skuVariants}
					currencySymbol={selectedCurrencySymbol}
					defaultPrice={Number(basePrice) || 0}
				/>
			{/if}
		</div>

		<!-- Right Column: Inventory & Attributes (1 Col) -->
		<div class="space-y-6">
			<!-- Inventory & Stock Control Card -->
			<Card class="rounded-2xl border-slate-200/90 shadow-2xs bg-white">
				<CardHeader class="p-5 sm:p-6 border-b border-slate-100">
					<CardTitle class="text-sm font-bold text-slate-900 flex items-center gap-2">
						<Boxes class="w-4 h-4 text-[#5B4DFF]" />
						<span>Inventory & Stock Control</span>
					</CardTitle>
				</CardHeader>
				<CardContent class="p-5 sm:p-6 space-y-4">
					<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
						<div>
							<label for="product-sku" class="text-xs font-bold text-slate-700 block mb-1.5">
								SKU Code
							</label>
							<Input
								id="product-sku"
								bind:value={sku}
								placeholder="e.g. KB-KACHI-01"
								class="h-10 rounded-xl bg-slate-50 border-slate-200 font-mono text-xs focus-visible:ring-[#5B4DFF]"
							/>
						</div>
						<div>
							<label for="product-barcode" class="text-xs font-bold text-slate-700 block mb-1.5">
								Barcode (EAN / UPC)
							</label>
							<Input
								id="product-barcode"
								bind:value={barcode}
								placeholder="e.g. 8941100310123"
								class="h-10 rounded-xl bg-slate-50 border-slate-200 font-mono text-xs focus-visible:ring-[#5B4DFF]"
							/>
						</div>
					</div>

					{#if !isMasterMode}
						<div>
							<label for="product-prep-time" class="text-xs font-bold text-slate-700 block mb-1.5">
								{showFoodFields ? 'Kitchen Preparation Time (min)' : 'Packaging / Ready Time (min)'}
							</label>
							<Input
								id="product-prep-time"
								type="number"
								min="0"
								max="240"
								bind:value={prepTimeMin}
								placeholder={showFoodFields ? '20' : '10'}
								class="h-10 rounded-xl bg-slate-50 border-slate-200 font-mono text-xs focus-visible:ring-[#5B4DFF]"
							/>
						</div>
					{/if}

					<div class="pt-2 border-t border-slate-100 space-y-3">
						{#if !isMasterMode}
							<div class="flex items-center justify-between">
								<div>
									<div class="text-xs font-bold text-slate-800">Enable Stock Tracking</div>
									<div class="text-[10px] text-slate-400">Automatically deduct stock on each order</div>
								</div>
								<Switch bind:checked={trackStock} />
							</div>

							{#if trackStock}
								<div>
									<label for="stock-qty" class="text-xs font-bold text-slate-700 block mb-1">
										Current Stock Quantity
									</label>
									<Input
										id="stock-qty"
										type="number"
										bind:value={stockQuantity}
										class="h-10 rounded-xl bg-slate-50 border-slate-200 text-xs font-bold"
									/>
								</div>
							{/if}
						{/if}

						<div class="{isMasterMode ? '' : 'pt-2 border-t border-slate-100'} flex items-center justify-between">
							<div>
								<div class="text-xs font-bold text-slate-800">{isMasterMode ? 'Active in Master Catalog' : 'Active for Customers'}</div>
								<div class="text-[10px] text-slate-400">{isMasterMode ? 'Ready to assign to merchant stores' : 'In-stock live status'}</div>
							</div>
							<Switch bind:checked={isAvailable} />
						</div>

						{#if !isMasterMode}
							<div class="pt-2 border-t border-slate-100 flex items-center justify-between">
								<div>
									<div class="text-xs font-bold text-slate-800">Mark as Featured Product</div>
									<div class="text-[10px] text-slate-400">Highlighted at the top of the homepage</div>
								</div>
								<Switch bind:checked={isFeatured} />
							</div>
						{/if}
					</div>
				</CardContent>
			</Card>

			<!-- Attributes Card -->
			<Card class="rounded-2xl border-slate-200/90 shadow-2xs bg-white">
				<CardHeader class="p-5 sm:p-6 border-b border-slate-100">
					<CardTitle class="text-sm font-bold text-slate-900 flex items-center gap-2">
						<Tags class="w-4 h-4 text-[#5B4DFF]" />
						<span>Attributes & Preferences</span>
					</CardTitle>
				</CardHeader>
				<CardContent class="p-5 sm:p-6 space-y-4">
					{#if isMasterMode || showFoodFields}
						<FoodAttributesSection
							bind:spiceLevel
							bind:dietaryTags
							bind:allergens
							showSpiceAndAllergens={true}
						/>
						{#if !isMasterMode && allCuisines.length > 0}
							<div class="pt-2 border-t border-slate-100">
								<p class="text-[11px] font-bold uppercase tracking-wider text-slate-500 mb-2">
									Cuisines (max 5)
								</p>
								<div class="flex flex-wrap gap-1.5">
									{#each allCuisines as cui (cui.id)}
										{@const active = selectedCuisineIds.includes(cui.id)}
										<button
											type="button"
											onclick={() => toggleCuisine(cui.id)}
											class="px-2.5 py-1 rounded-lg text-[11px] font-bold border transition-colors cursor-pointer {active
												? 'bg-[#5B4DFF] text-white border-[#5B4DFF]'
												: 'bg-slate-50 text-slate-700 border-slate-200 hover:border-[#5B4DFF]/50'}"
										>
											{cui.name}
										</button>
									{/each}
								</div>
							</div>
						{/if}
					{/if}

					{#if !isMasterMode}
						<div>
							<label for="sort-order" class="text-xs font-bold text-slate-700 block mb-1.5">
								Sort Order
							</label>
							<Input
								id="sort-order"
								type="number"
								bind:value={sortOrder}
								placeholder="0"
								class="h-10 rounded-xl bg-slate-50 border-slate-200 text-xs"
							/>
						</div>
					{/if}
				</CardContent>
			</Card>

			<!-- Submit Button Card -->
			<Button
				type="submit"
				class="w-full bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl h-12 text-xs font-bold shadow-sm shadow-[#5B4DFF]/30 flex items-center justify-center gap-2 cursor-pointer transition-all active:scale-95"
				disabled={saving}
			>
				<Save class="w-4 h-4" />
				<span>{saving ? 'Saving product...' : isMasterMode ? 'Save to Master Catalog' : 'Save Product'}</span>
			</Button>
		</div>
	</form>
</div>
