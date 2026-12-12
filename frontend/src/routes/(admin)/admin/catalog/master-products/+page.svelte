<script lang="ts">
	import { onMount } from 'svelte';
	import {
		Package,
		Plus,
		Search,
		Edit2,
		Trash2,
		Store,
		Upload,
		X,
		Check,
		Barcode,
		Tag,
		Loader2,
		Globe2
	} from 'lucide-svelte';
	import { api } from '$lib/api';
	import { mediaUrl } from '$lib/utils/media-url';
	import { auth } from '$lib/stores/auth.svelte';
	import { country } from '$lib/stores/country.svelte';
	import { formatPrice } from '$lib/i18n/index.svelte.js';
	import { toast } from 'svelte-sonner';
	import CategoryTreePicker, { type CategoryTreeNode } from '$lib/components/shared/CategoryTreePicker.svelte';
	import AiCatalogAssistButton from '$lib/components/shared/AiCatalogAssistButton.svelte';

	interface MasterProduct {
		id: string;
		master_category_id?: string | null;
		category_name?: string;
		vertical: string;
		service_slug?: string | null;
		name: string;
		name_bn?: string | null;
		brand?: string | null;
		sku?: string | null;
		barcode?: string | null;
		description?: string | null;
		images?: string[];
		default_price: number;
		currency?: string;
		unit?: string | null;
		unit_value?: number | null;
		is_active: boolean;
		assigned_store_count: number;
		created_at: string;
	}

	interface StoreSummary {
		id: string;
		business_name: string;
		business_type?: string;
		service_slugs?: string[];
		status?: string;
		city_name?: string;
	}

	const VERTICALS = [
		{ value: 'all', label: 'All Verticals' },
		{ value: 'food', label: 'Food & Dining' },
		{ value: 'grocery_mart', label: 'Grocery & Mart' },
		{ value: 'pharmacy', label: 'Pharmacy' },
		{ value: 'retail', label: 'Retail & Convenience' },
		{ value: 'fashion', label: 'Fashion' },
		{ value: 'electronics', label: 'Electronics' }
	];

	let items = $state<MasterProduct[]>([]);
	let loading = $state(true);
	let search = $state('');
	let verticalFilter = $state('all');

	let globalCategories = $state<CategoryTreeNode[]>([]);
	let stores = $state<StoreSummary[]>([]);
	let storesLoaded = $state(false);

	// Create/Edit modal state
	let showFormModal = $state(false);
	let editingId = $state<string | null>(null);
	let saving = $state(false);
	let uploadingImage = $state(false);

	let formName = $state('');
	let formBrand = $state('');
	let formVertical = $state('grocery_mart');
	let formSku = $state('');
	let formBarcode = $state('');
	let formDefaultPrice = $state('');
	let formUnit = $state('');
	let formUnitValue = $state('');
	let formDescription = $state('');
	let formImageUrl = $state('');
	let formIsActive = $state(true);
	let formCategoryIds = $state<string[]>([]);
	let formPrimaryCategoryId = $state('');

	// Assign to Stores modal state
	let showAssignModal = $state(false);
	let assignTarget = $state<MasterProduct | null>(null);
	let assignSearch = $state('');
	let assignMatchingVerticalOnly = $state(true);
	let selectedMerchantIds = $state<string[]>([]);
	let assignOverridePrice = $state('');
	let assignInitialStock = $state('20');
	let assigning = $state(false);

	const canCreate = $derived(auth.hasPermission('catalog.create'));
	const canEdit = $derived(auth.hasPermission('catalog.edit'));
	const canDelete = $derived(auth.hasPermission('catalog.delete'));

	const filteredGlobalCategories = $derived.by(() => {
		const v = formVertical.toLowerCase();
		const matched = globalCategories.filter((c) => {
			const cv = (c.vertical || '').toLowerCase();
			if (!cv) return true;
			if (v === 'grocery_mart') return cv === 'grocery_mart' || cv === 'grocery' || cv === 'mart' || cv === 'retail';
			if (v === 'retail') return cv === 'retail' || cv === 'grocery_mart' || cv === 'convenience';
			return cv === v;
		});
		return matched.length > 0 ? matched : globalCategories;
	});

	function mapStoreSlugToVertical(raw: string): string {
		const s = (raw || '').trim().toLowerCase();
		if (['restaurant', 'cafe', 'cafe_tea', 'bakery', 'cloud_kitchen', 'food', 'dessert', 'sweet_shop', 'fast_food', 'coffee'].includes(s)) return 'food';
		if (['pharmacy', 'medical', 'healthcare', 'medicine'].includes(s)) return 'pharmacy';
		if (['grocery', 'supermarket', 'super_store', 'superstore', 'mart', 'grocery_mart', 'fresh_market', 'meat_fish', 'dark_store'].includes(s)) return 'grocery_mart';
		if (['convenience', 'convenience_store', 'corner_shop', 'retail', 'retail_shop', 'lifestyle', 'pet_shop', 'flowers_gifts'].includes(s)) return 'retail';
		if (['fashion', 'apparel', 'clothing'].includes(s)) return 'fashion';
		if (['electronics', 'gadgets', 'tech'].includes(s)) return 'electronics';
		return s;
	}

	function storeMatchesMasterVertical(s: StoreSummary, targetVertical: string): boolean {
		const tv = mapStoreSlugToVertical(targetVertical);
		if (!tv || tv === 'all') return true;
		const slugs = [
			...(s.service_slugs || []),
			...(s.business_type ? [s.business_type] : [])
		];
		return slugs.some((sl) => mapStoreSlugToVertical(sl) === tv);
	}

	const filteredStores = $derived.by(() => {
		const q = assignSearch.trim().toLowerCase();
		const targetVertical = assignTarget?.vertical || '';
		return stores.filter((s) => {
			if (assignMatchingVerticalOnly && targetVertical && !storeMatchesMasterVertical(s, targetVertical)) {
				return false;
			}
			if (!q) return true;
			return (
				s.business_name.toLowerCase().includes(q) ||
				(s.business_type || '').toLowerCase().includes(q) ||
				(s.city_name || '').toLowerCase().includes(q)
			);
		});
	});

	async function loadMasterProducts() {
		loading = true;
		try {
			const params = new URLSearchParams();
			if (search.trim()) params.set('search', search.trim());
			if (verticalFilter !== 'all') params.set('vertical', verticalFilter);
			const qs = params.toString() ? `?${params.toString()}` : '';
			const res = await api.get<MasterProduct[]>(`/admin/catalog/master-products${qs}`);
			items = Array.isArray(res.data) ? res.data : [];
		} catch (e: unknown) {
			toast.error((e as Error)?.message || 'Failed to load master catalog');
		} finally {
			loading = false;
		}
	}

	async function loadGlobalCategories() {
		try {
			const res = await api.get<CategoryTreeNode[]>('/admin/catalog/global-categories');
			globalCategories = Array.isArray(res.data) ? res.data : [];
		} catch {
			globalCategories = [];
		}
	}

	async function ensureStoresLoaded() {
		if (storesLoaded) return;
		try {
			const res = await api.get<{ stores?: StoreSummary[]; merchants?: StoreSummary[] } | StoreSummary[]>('/admin/stores?limit=250');
			const raw = res.data;
			stores = Array.isArray(raw)
				? raw
				: Array.isArray(raw?.stores)
					? raw.stores
					: Array.isArray(raw?.merchants)
						? raw.merchants
						: [];
			storesLoaded = true;
		} catch {
			stores = [];
		}
	}

	onMount(() => {
		void loadMasterProducts();
		void loadGlobalCategories();
	});

	function openCreateModal() {
		editingId = null;
		formName = '';
		formBrand = '';
		formVertical = verticalFilter === 'all' ? 'grocery_mart' : verticalFilter;
		formSku = '';
		formBarcode = '';
		formDefaultPrice = '';
		formUnit = '';
		formUnitValue = '';
		formDescription = '';
		formImageUrl = '';
		formIsActive = true;
		formCategoryIds = [];
		formPrimaryCategoryId = '';
		showFormModal = true;
	}

	function openEditModal(item: MasterProduct) {
		editingId = item.id;
		formName = item.name || '';
		formBrand = item.brand || '';
		formVertical = item.vertical || 'grocery_mart';
		formSku = item.sku || '';
		formBarcode = item.barcode || '';
		formDefaultPrice = item.default_price ? (item.default_price / 100).toFixed(2) : '';
		formUnit = item.unit || '';
		formUnitValue = item.unit_value ? String(item.unit_value) : '';
		formDescription = item.description || '';
		formImageUrl = item.images?.[0] || '';
		formIsActive = item.is_active;
		formPrimaryCategoryId = item.master_category_id || '';
		formCategoryIds = item.master_category_id ? [item.master_category_id] : [];
		showFormModal = true;
	}

	async function handleImageUpload(e: Event) {
		const input = e.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		if (!file) return;
		uploadingImage = true;
		try {
			const fd = new FormData();
			fd.append('file', file);
			const res = await api.upload<{ url: string }>('/upload?folder=products', fd);
			if (res.data?.url) {
				formImageUrl = res.data.url;
				toast.success('Image uploaded');
			}
		} catch (err: unknown) {
			toast.error((err as Error)?.message || 'Image upload failed');
		} finally {
			uploadingImage = false;
			input.value = '';
		}
	}

	async function saveMasterProduct() {
		if (formName.trim().length < 1) {
			toast.error('Product name must be at least 2 characters');
			return;
		}
		saving = true;
		try {
			const parsedPrice = Number.parseFloat(formDefaultPrice) || 0;
			const parsedUnitVal = formUnitValue.trim() ? Number.parseFloat(formUnitValue) : null;
			const payload = {
				name: formName.trim(),
				brand: formBrand.trim(),
				vertical: formVertical,
				master_category_id: formPrimaryCategoryId || null,
				sku: formSku.trim(),
				barcode: formBarcode.trim(),
				default_price: parsedPrice,
				currency: country.current?.currency_code || 'BDT',
				unit: formUnit.trim(),
				unit_value: parsedUnitVal && !Number.isNaN(parsedUnitVal) ? parsedUnitVal : null,
				description: formDescription.trim(),
				image_url: formImageUrl.trim(),
				images: formImageUrl.trim() ? [formImageUrl.trim()] : [],
				is_active: formIsActive
			};
			if (editingId) {
				await api.put(`/admin/catalog/master-products/${editingId}`, payload);
				toast.success('Master product updated');
			} else {
				await api.post('/admin/catalog/master-products', payload);
				toast.success('Master product created');
			}
			showFormModal = false;
			await loadMasterProducts();
		} catch (err: unknown) {
			toast.error((err as Error)?.message || 'Failed to save master product');
		} finally {
			saving = false;
		}
	}

	async function deleteMasterProduct(item: MasterProduct) {
		if (!confirm(`Delete "${item.name}" from the Global Master Catalog? Existing store products will keep working.`)) {
			return;
		}
		try {
			await api.delete(`/admin/catalog/master-products/${item.id}`);
			toast.success('Master product deleted');
			await loadMasterProducts();
		} catch (err: unknown) {
			toast.error((err as Error)?.message || 'Failed to delete master product');
		}
	}

	async function openAssignModal(item: MasterProduct) {
		assignTarget = item;
		assignSearch = '';
		assignMatchingVerticalOnly = true;
		selectedMerchantIds = [];
		assignOverridePrice = item.default_price ? (item.default_price / 100).toFixed(2) : '';
		assignInitialStock = '20';
		showAssignModal = true;
		await ensureStoresLoaded();
	}

	function toggleMerchantSelection(id: string) {
		if (selectedMerchantIds.includes(id)) {
			selectedMerchantIds = selectedMerchantIds.filter((m) => m !== id);
		} else {
			selectedMerchantIds = [...selectedMerchantIds, id];
		}
	}

	function selectAllFilteredStores() {
		const ids = filteredStores.map((s) => s.id);
		const allSelected = ids.length > 0 && ids.every((id) => selectedMerchantIds.includes(id));
		if (allSelected) {
			selectedMerchantIds = selectedMerchantIds.filter((id) => !ids.includes(id));
		} else {
			selectedMerchantIds = Array.from(new Set([...selectedMerchantIds, ...ids]));
		}
	}

	async function submitAssignToStores() {
		if (!assignTarget || selectedMerchantIds.length === 0) {
			toast.error('Select at least one store');
			return;
		}
		assigning = true;
		try {
			const overridePriceNum = assignOverridePrice.trim() ? Number.parseFloat(assignOverridePrice) : null;
			const stockNum = Number.parseInt(assignInitialStock, 10);
			const res = await api.post<{ assigned_count: number; skipped_count: number }>(
				`/admin/catalog/master-products/${assignTarget.id}/assign`,
				{
					merchant_ids: selectedMerchantIds,
					override_price: overridePriceNum !== null && !Number.isNaN(overridePriceNum) ? overridePriceNum : undefined,
					initial_stock: !Number.isNaN(stockNum) ? stockNum : 20
				}
			);
			const assigned = res.data?.assigned_count ?? 0;
			const skipped = res.data?.skipped_count ?? 0;
			toast.success(`Assigned to ${assigned} store(s)${skipped > 0 ? ` (${skipped} already had it)` : ''}`);
			showAssignModal = false;
			await loadMasterProducts();
		} catch (err: unknown) {
			toast.error((err as Error)?.message || 'Failed to assign master product');
		} finally {
			assigning = false;
		}
	}

	function verticalBadgeLabel(v: string): string {
		const found = VERTICALS.find((item) => item.value === v);
		return found ? found.label : v;
	}
</script>

<svelte:head>
	<title>Global Master Catalog | KAZI Admin</title>
</svelte:head>

<div class="space-y-6">
	<!-- Header -->
	<div class="flex flex-wrap items-center justify-between gap-4">
		<div class="min-w-0">
			<div class="flex items-center gap-2">
				<Globe2 class="h-5 w-5 text-emerald-600" />
				<h1 class="text-xl font-bold text-slate-900">Global Master Catalog</h1>
			</div>
			<p class="mt-0.5 text-sm text-slate-500">
				Create store-independent master products and clone them to one or multiple stores with per-store price &amp; stock.
			</p>
		</div>
		{#if canCreate}
			<button
				type="button"
				onclick={openCreateModal}
				class="inline-flex items-center gap-2 rounded-xl bg-emerald-600 px-4 py-2.5 text-sm font-semibold text-white shadow-sm hover:bg-emerald-700"
			>
				<Plus class="h-4 w-4" />
				New Master Product
			</button>
		{/if}
	</div>

	<!-- Filters -->
	<div class="flex flex-wrap items-center gap-3 rounded-2xl border border-slate-200 bg-white p-4 shadow-sm">
		<div class="relative min-w-[220px] flex-1">
			<Search class="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-slate-400" />
			<input
				type="text"
				bind:value={search}
				onkeydown={(e) => e.key === 'Enter' && loadMasterProducts()}
				placeholder="Search by product name, brand, SKU, or barcode..."
				class="w-full rounded-xl border border-slate-200 py-2 pl-9 pr-3 text-sm focus:border-emerald-500 focus:outline-none"
			/>
		</div>
		<select
			bind:value={verticalFilter}
			onchange={() => loadMasterProducts()}
			class="rounded-xl border border-slate-200 bg-white px-3 py-2 text-sm text-slate-700 focus:border-emerald-500 focus:outline-none"
		>
			{#each VERTICALS as v}
				<option value={v.value}>{v.label}</option>
			{/each}
		</select>
		<button
			type="button"
			onclick={() => loadMasterProducts()}
			class="rounded-xl border border-slate-200 bg-slate-50 px-4 py-2 text-sm font-medium text-slate-700 hover:bg-slate-100"
		>
			Filter
		</button>
	</div>

	<!-- List -->
	{#if loading}
		<div class="flex items-center justify-center rounded-2xl border border-slate-200 bg-white py-16">
			<Loader2 class="h-6 w-6 animate-spin text-emerald-600" />
		</div>
	{:else if items.length === 0}
		<div class="rounded-2xl border border-dashed border-slate-300 bg-white py-16 text-center">
			<Package class="mx-auto h-10 w-10 text-slate-300" />
			<p class="mt-3 text-sm font-semibold text-slate-700">No master products found</p>
			<p class="mt-1 text-xs text-slate-500">Create a global product template once, then assign it to stores or let merchants adopt it.</p>
		</div>
	{:else}
		<div class="overflow-x-auto rounded-2xl border border-slate-200 bg-white shadow-sm">
			<table class="min-w-full divide-y divide-slate-200 text-sm">
				<thead class="bg-slate-50 text-left text-xs font-semibold uppercase tracking-wide text-slate-500">
					<tr>
						<th class="px-4 py-3">Product</th>
						<th class="px-4 py-3">Vertical &amp; Category</th>
						<th class="px-4 py-3">SKU / Barcode</th>
						<th class="px-4 py-3">Suggested Price</th>
						<th class="px-4 py-3">Assigned Stores</th>
						<th class="px-4 py-3 text-right">Actions</th>
					</tr>
				</thead>
				<tbody class="divide-y divide-slate-100">
					{#each items as item (item.id)}
						<tr class="hover:bg-slate-50/70">
							<td class="px-4 py-3">
								<div class="flex items-center gap-3">
									{#if item.images?.[0]}
										<img
											src={mediaUrl(item.images[0])}
											alt={item.name}
											class="h-11 w-11 shrink-0 rounded-lg border border-slate-200 object-cover"
										/>
									{:else}
										<div class="flex h-11 w-11 shrink-0 items-center justify-center rounded-lg bg-slate-100 text-slate-400">
											<Package class="h-5 w-5" />
										</div>
									{/if}
									<div class="min-w-0">
										<p class="truncate font-semibold text-slate-900">{item.name}</p>
										{#if item.brand}
											<p class="text-xs text-slate-500">{item.brand}</p>
										{/if}
									</div>
								</div>
							</td>
							<td class="px-4 py-3">
								<span class="inline-flex rounded-full bg-slate-100 px-2.5 py-0.5 text-xs font-medium text-slate-700">
									{verticalBadgeLabel(item.vertical)}
								</span>
								{#if item.category_name}
									<p class="mt-1 text-xs text-slate-500">{item.category_name}</p>
								{/if}
							</td>
							<td class="px-4 py-3 text-xs text-slate-600">
								{#if item.sku}
									<div class="flex items-center gap-1"><Tag class="h-3 w-3 text-slate-400" /> {item.sku}</div>
								{/if}
								{#if item.barcode}
									<div class="mt-0.5 flex items-center gap-1 font-mono"><Barcode class="h-3 w-3 text-slate-400" /> {item.barcode}</div>
								{/if}
								{#if !item.sku && !item.barcode}
									<span class="text-slate-400">—</span>
								{/if}
							</td>
							<td class="px-4 py-3 font-semibold text-slate-900">
								{formatPrice(item.default_price / 100)}
								{#if item.unit}
									<span class="block text-xs font-normal text-slate-500">
										{item.unit_value ? `${item.unit_value} ` : ''}{item.unit}
									</span>
								{/if}
							</td>
							<td class="px-4 py-3">
								<span class="inline-flex items-center gap-1 rounded-full bg-emerald-50 px-2.5 py-0.5 text-xs font-semibold text-emerald-700">
									<Store class="h-3 w-3" />
									{item.assigned_store_count} store{item.assigned_store_count === 1 ? '' : 's'}
								</span>
							</td>
							<td class="px-4 py-3 text-right">
								<div class="inline-flex items-center gap-1.5">
									{#if canEdit}
										<button
											type="button"
											onclick={() => openAssignModal(item)}
											class="inline-flex items-center gap-1 rounded-lg border border-emerald-200 bg-emerald-50 px-2.5 py-1.5 text-xs font-semibold text-emerald-700 hover:bg-emerald-100"
										>
											<Store class="h-3.5 w-3.5" />
											Assign Stores
										</button>
										<a
											href="/admin/catalog/master-products/{item.id}/edit"
											class="rounded-lg border border-slate-200 p-1.5 text-slate-600 hover:bg-slate-100 inline-flex items-center justify-center"
											title="Edit Master Product"
										>
											<Edit2 class="h-3.5 w-3.5" />
										</a>
									{/if}
									{#if canDelete}
										<button
											type="button"
											onclick={() => deleteMasterProduct(item)}
											class="rounded-lg border border-rose-200 p-1.5 text-rose-600 hover:bg-rose-50"
											title="Delete"
										>
											<Trash2 class="h-3.5 w-3.5" />
										</button>
									{/if}
								</div>
							</td>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>
	{/if}
</div>

<!-- Create / Edit Master Product Modal -->
{#if showFormModal}
	<div class="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/50 p-4 backdrop-blur-xs">
		<div class="flex max-h-[92vh] w-full max-w-2xl flex-col overflow-hidden rounded-2xl bg-white shadow-2xl">
			<div class="flex items-center justify-between border-b border-slate-200 px-5 py-4">
				<h2 class="text-base font-bold text-slate-900">
					{editingId ? 'Edit Master Product' : 'New Global Master Product'}
				</h2>
				<button type="button" onclick={() => (showFormModal = false)} class="rounded-lg p-1 text-slate-400 hover:bg-slate-100">
					<X class="h-5 w-5" />
				</button>
			</div>

			<div class="flex-1 space-y-4 overflow-y-auto p-5">
				<div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
					<div class="sm:col-span-2">
						<div class="mb-1.5 flex flex-wrap items-center justify-between gap-2">
							<label class="block text-xs font-semibold text-slate-700" for="mp-name">Product Name *</label>
							<AiCatalogAssistButton
								entityType="product"
								currentTitle={formName}
								currentDescription={formDescription}
								imageUrl={formImageUrl}
								serviceSlug={formVertical}
								countryCode={country.code}
								onApply={(res) => {
									if (res.title) formName = res.title;
									if (res.description) formDescription = res.description;
								}}
							/>
						</div>
						<input
							id="mp-name"
							type="text"
							bind:value={formName}
							placeholder="e.g. Fresh Milk 1L"
							class="w-full rounded-xl border border-slate-200 px-3 py-2 text-sm focus:border-emerald-500 focus:outline-none"
						/>
					</div>
					<div class="sm:col-span-2">
						<label class="mb-1 block text-xs font-semibold text-slate-700" for="mp-brand">Brand</label>
						<input
							id="mp-brand"
							type="text"
							bind:value={formBrand}
							placeholder="e.g. Aarong, Unilever, Square"
							class="w-full rounded-xl border border-slate-200 px-3 py-2 text-sm focus:border-emerald-500 focus:outline-none"
						/>
					</div>
				</div>

				<div class="grid grid-cols-1 gap-4 sm:grid-cols-3">
					<div>
						<label class="mb-1 block text-xs font-semibold text-slate-700">Vertical *</label>
						<select
							bind:value={formVertical}
							class="w-full rounded-xl border border-slate-200 bg-white px-3 py-2 text-sm focus:border-emerald-500 focus:outline-none"
						>
							{#each VERTICALS.filter((v) => v.value !== 'all') as v}
								<option value={v.value}>{v.label}</option>
							{/each}
						</select>
					</div>
					<div>
						<label class="mb-1 block text-xs font-semibold text-slate-700">
							Default Price ({country.current?.currency_symbol || ''})
						</label>
						<input
							type="number"
							step="0.01"
							min="0"
							bind:value={formDefaultPrice}
							placeholder="0.00"
							class="w-full rounded-xl border border-slate-200 px-3 py-2 text-sm focus:border-emerald-500 focus:outline-none"
						/>
					</div>
					<div class="grid grid-cols-2 gap-2">
						<div>
							<label class="mb-1 block text-xs font-semibold text-slate-700">Unit Value</label>
							<input
								type="number"
								step="any"
								min="0"
								bind:value={formUnitValue}
								placeholder="500"
								class="w-full rounded-xl border border-slate-200 px-2.5 py-2 text-sm focus:border-emerald-500 focus:outline-none"
							/>
						</div>
						<div>
							<label class="mb-1 block text-xs font-semibold text-slate-700">Unit</label>
							<input
								type="text"
								bind:value={formUnit}
								placeholder="ml / g / pcs"
								class="w-full rounded-xl border border-slate-200 px-2.5 py-2 text-sm focus:border-emerald-500 focus:outline-none"
							/>
						</div>
					</div>
				</div>

				<div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
					<div>
						<label class="mb-1 block text-xs font-semibold text-slate-700">SKU</label>
						<input
							type="text"
							bind:value={formSku}
							placeholder="e.g. MILK-1L-001"
							class="w-full rounded-xl border border-slate-200 px-3 py-2 text-sm focus:border-emerald-500 focus:outline-none"
						/>
					</div>
					<div>
						<label class="mb-1 block text-xs font-semibold text-slate-700">Barcode (EAN / UPC)</label>
						<input
							type="text"
							bind:value={formBarcode}
							placeholder="e.g. 8941100123456"
							class="w-full rounded-xl border border-slate-200 px-3 py-2 font-mono text-sm focus:border-emerald-500 focus:outline-none"
						/>
					</div>
				</div>

				<!-- Master Category Tree Picker -->
				<div>
					<label class="mb-1.5 block text-xs font-semibold text-slate-700">Master Category</label>
					<CategoryTreePicker
						categories={filteredGlobalCategories}
						multi={false}
						bind:selectedIds={formCategoryIds}
						bind:primaryId={formPrimaryCategoryId}
						verticalLabel={verticalBadgeLabel(formVertical)}
						emptyText="No global categories found for this vertical."
					/>
				</div>

				<!-- Real Image Upload -->
				<div>
					<label class="mb-1.5 block text-xs font-semibold text-slate-700">Product Image</label>
					<div class="flex items-center gap-4 rounded-xl border border-dashed border-slate-300 p-3">
						{#if formImageUrl}
							<img
								src={mediaUrl(formImageUrl)}
								alt="Preview"
								class="h-16 w-16 rounded-lg border border-slate-200 object-cover"
							/>
						{:else}
							<div class="flex h-16 w-16 items-center justify-center rounded-lg bg-slate-100 text-slate-400">
								<Package class="h-6 w-6" />
							</div>
						{/if}
						<div class="flex-1">
							<label class="inline-flex cursor-pointer items-center gap-2 rounded-lg border border-slate-200 bg-white px-3 py-1.5 text-xs font-semibold text-slate-700 hover:bg-slate-50">
								{#if uploadingImage}
									<Loader2 class="h-3.5 w-3.5 animate-spin" /> Uploading...
								{:else}
									<Upload class="h-3.5 w-3.5" /> {formImageUrl ? 'Replace Image' : 'Upload Image'}
								{/if}
								<input type="file" accept="image/*" class="hidden" onchange={handleImageUpload} disabled={uploadingImage} />
							</label>
							{#if formImageUrl}
								<button
									type="button"
									onclick={() => (formImageUrl = '')}
									class="ml-2 text-xs text-rose-600 hover:underline"
								>
									Remove
								</button>
							{/if}
						</div>
					</div>
				</div>

				<div>
					<label class="mb-1 block text-xs font-semibold text-slate-700">Description</label>
					<textarea
						rows="3"
						bind:value={formDescription}
						placeholder="Standard product details shown when stores adopt this item..."
						class="w-full rounded-xl border border-slate-200 px-3 py-2 text-sm focus:border-emerald-500 focus:outline-none"
					></textarea>
				</div>

				<label class="inline-flex items-center gap-2 text-sm font-medium text-slate-700">
					<input type="checkbox" bind:checked={formIsActive} class="h-4 w-4 rounded border-slate-300 text-emerald-600" />
					Active in Master Catalog (visible for merchants to adopt)
				</label>
			</div>

			<div class="flex items-center justify-end gap-2 border-t border-slate-200 bg-slate-50 px-5 py-3.5">
				<button
					type="button"
					onclick={() => (showFormModal = false)}
					class="rounded-xl border border-slate-200 bg-white px-4 py-2 text-sm font-medium text-slate-700 hover:bg-slate-100"
				>
					Cancel
				</button>
				<button
					type="button"
					onclick={saveMasterProduct}
					disabled={saving}
					class="inline-flex items-center gap-2 rounded-xl bg-emerald-600 px-4 py-2 text-sm font-semibold text-white hover:bg-emerald-700 disabled:opacity-50"
				>
					{#if saving}<Loader2 class="h-4 w-4 animate-spin" />{/if}
					{editingId ? 'Save Changes' : 'Create Master Product'}
				</button>
			</div>
		</div>
	</div>
{/if}

<!-- Assign to Stores Modal -->
{#if showAssignModal && assignTarget}
	<div class="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/50 p-4 backdrop-blur-xs">
		<div class="flex max-h-[90vh] w-full max-w-xl flex-col overflow-hidden rounded-2xl bg-white shadow-2xl">
			<div class="flex items-center justify-between border-b border-slate-200 px-5 py-4">
				<div>
					<h2 class="text-base font-bold text-slate-900">Assign to Stores</h2>
					<p class="text-xs text-slate-500">Clone "{assignTarget.name}" to selected stores (already-assigned stores are skipped safely).</p>
				</div>
				<button type="button" onclick={() => (showAssignModal = false)} class="rounded-lg p-1 text-slate-400 hover:bg-slate-100">
					<X class="h-5 w-5" />
				</button>
			</div>

			<div class="flex-1 space-y-4 overflow-y-auto p-5">
				<div class="grid grid-cols-2 gap-3">
					<div>
						<label class="mb-1 block text-xs font-semibold text-slate-700">
							Override Price ({country.current?.currency_symbol || ''})
						</label>
						<input
							type="number"
							step="0.01"
							min="0"
							bind:value={assignOverridePrice}
							placeholder="Leave blank for default"
							class="w-full rounded-xl border border-slate-200 px-3 py-2 text-sm focus:border-emerald-500 focus:outline-none"
						/>
					</div>
					<div>
						<label class="mb-1 block text-xs font-semibold text-slate-700">Initial Stock Qty</label>
						<input
							type="number"
							min="0"
							bind:value={assignInitialStock}
							class="w-full rounded-xl border border-slate-200 px-3 py-2 text-sm focus:border-emerald-500 focus:outline-none"
						/>
					</div>
				</div>

				<div class="flex items-center gap-2">
					<div class="relative flex-1">
						<Search class="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-slate-400" />
						<input
							type="text"
							bind:value={assignSearch}
							placeholder="Search stores..."
							class="w-full rounded-xl border border-slate-200 py-2 pl-9 pr-3 text-sm focus:border-emerald-500 focus:outline-none"
						/>
					</div>
					<button
						type="button"
						onclick={selectAllFilteredStores}
						class="rounded-xl border border-slate-200 bg-slate-50 px-3 py-2 text-xs font-semibold text-slate-700 hover:bg-slate-100"
					>
						Toggle All ({filteredStores.length})
					</button>
				</div>

				<label class="inline-flex items-center gap-2 text-xs font-semibold text-slate-700 cursor-pointer select-none">
					<input
						type="checkbox"
						bind:checked={assignMatchingVerticalOnly}
						class="h-4 w-4 rounded border-slate-300 text-emerald-600 focus:ring-emerald-500"
					/>
					<span>Matching vertical only ({verticalBadgeLabel(assignTarget.vertical)})</span>
				</label>

				<div class="max-h-64 divide-y divide-slate-100 overflow-y-auto rounded-xl border border-slate-200">
					{#each filteredStores as s (s.id)}
						{@const checked = selectedMerchantIds.includes(s.id)}
						<button
							type="button"
							onclick={() => toggleMerchantSelection(s.id)}
							class="flex w-full items-center justify-between px-3.5 py-2.5 text-left hover:bg-slate-50"
						>
							<div class="min-w-0">
								<p class="truncate text-sm font-medium text-slate-900">{s.business_name}</p>
								<p class="text-xs text-slate-500">{s.business_type || 'store'}{s.city_name ? ` · ${s.city_name}` : ''}</p>
							</div>
							<div
								class="flex h-5 w-5 shrink-0 items-center justify-center rounded border {checked
									? 'border-emerald-600 bg-emerald-600 text-white'
									: 'border-slate-300 bg-white'}"
							>
								{#if checked}<Check class="h-3.5 w-3.5" />{/if}
							</div>
						</button>
					{:else}
						<p class="py-8 text-center text-xs text-slate-400">No stores match your filter.</p>
					{/each}
				</div>
			</div>

			<div class="flex items-center justify-between border-t border-slate-200 bg-slate-50 px-5 py-3.5">
				<span class="text-xs font-semibold text-slate-600">{selectedMerchantIds.length} store(s) selected</span>
				<div class="flex items-center gap-2">
					<button
						type="button"
						onclick={() => (showAssignModal = false)}
						class="rounded-xl border border-slate-200 bg-white px-4 py-2 text-sm font-medium text-slate-700 hover:bg-slate-100"
					>
						Cancel
					</button>
					<button
						type="button"
						onclick={submitAssignToStores}
						disabled={assigning || selectedMerchantIds.length === 0}
						class="inline-flex items-center gap-2 rounded-xl bg-emerald-600 px-4 py-2 text-sm font-semibold text-white hover:bg-emerald-700 disabled:opacity-50"
					>
						{#if assigning}<Loader2 class="h-4 w-4 animate-spin" />{/if}
						Assign Selected
					</button>
				</div>
			</div>
		</div>
	</div>
{/if}
