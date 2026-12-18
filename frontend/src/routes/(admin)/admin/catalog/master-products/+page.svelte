<script lang="ts">
	import { onMount } from 'svelte';
	import { verticalsTree } from '$lib/stores/verticals-tree.svelte';
	import { i18n } from '$lib/i18n/index.svelte';
	import { goto } from '$app/navigation';
	import {
		Package,
		Plus,
		Search,
		Edit2,
		Trash2,
		Store,
		X,
		Check,
		Barcode,
		Tag,
		Loader2,
		Globe2,
		ExternalLink,
		Unlink
	} from 'lucide-svelte';
	import { api } from '$lib/api';
	import SpellingModeCard from '$lib/components/catalog/SpellingModeCard.svelte';
	import UniversalSpellingGuard from '$lib/components/catalog/UniversalSpellingGuard.svelte';
	import { mediaUrl } from '$lib/utils/media-url';
	import { auth } from '$lib/stores/auth.svelte';
	import { country } from '$lib/stores/country.svelte';
	import { formatPrice } from '$lib/i18n/index.svelte.js';
	import { toast } from 'svelte-sonner';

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
		assigned_merchant_ids?: string[];
		assigned_store_names?: string[];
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

	let VERTICALS = $derived.by(() => [
		{ value: 'all', label: 'All Verticals' },
		...verticalsTree
			.options({ legacyMasterSlug: true, lang: i18n.isBangla ? 'bn' : 'en' })
			.map((o) => ({ value: o.id, label: o.label }))
	]);

	let items = $state<MasterProduct[]>([]);
	let loading = $state(true);
	let search = $state('');
	let searchInputEl = $state<HTMLInputElement | null>(null);
	let verticalFilter = $state('all');

	let stores = $state<StoreSummary[]>([]);
	let storesLoaded = $state(false);

	// Bulk selection state
	let selectedMasterIds = $state<string[]>([]);
	let bulkAssignMode = $state(false);

	// Assign to Stores modal state
	let showAssignModal = $state(false);
	let assignTarget = $state<MasterProduct | null>(null);
	let assignSearch = $state('');
	let assignMatchingVerticalOnly = $state(true);
	let selectedMerchantIds = $state<string[]>([]);
	let assignOverridePrice = $state('');
	let assignInitialStock = $state('20');
	let assigning = $state(false);

	// Assigned Stores viewer/unassign modal state
	let showStoresModal = $state(false);
	let storesModalItem = $state<MasterProduct | null>(null);
	let unassigningMerchantId = $state<string | null>(null);

	let searchDebounceTimer: ReturnType<typeof setTimeout> | null = null;
	let loadSeq = 0;

	const CURRENCY_SYMBOLS: Record<string, string> = {
		GBP: '£',
		USD: '$',
		EUR: '€',
		BDT: '৳',
		INR: '₹',
		CAD: 'CA$',
		AUD: 'A$',
		AED: 'AED ',
		SAR: 'SAR ',
		PKR: 'Rs '
	};

	function currencySymbolFor(code?: string | null): string {
		const c = (code || '').trim().toUpperCase();
		if (c && CURRENCY_SYMBOLS[c]) return CURRENCY_SYMBOLS[c];
		if (c) return `${c} `;
		return country.current?.currency_symbol || '';
	}

	function formatMasterPrice(minorUnits: number, currencyCode?: string | null): string {
		const major = (minorUnits || 0) / 100;
		const c = (currencyCode || '').trim().toUpperCase();
		if (c) {
			const sym = currencySymbolFor(c);
			return `${sym}${major.toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`;
		}
		return formatPrice(major);
	}

	const canCreate = $derived(auth.hasPermission('catalog.create'));
	const canEdit = $derived(auth.hasPermission('catalog.edit'));
	const canDelete = $derived(auth.hasPermission('catalog.delete'));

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

	const selectedMasterVerticals = $derived.by(() => {
		const set = new Set<string>();
		for (const id of selectedMasterIds) {
			const it = items.find((x) => x.id === id);
			if (it?.vertical) set.add(mapStoreSlugToVertical(it.vertical));
		}
		return Array.from(set);
	});

	const allVisibleSelected = $derived(
		items.length > 0 && items.every((it) => selectedMasterIds.includes(it.id))
	);

	function toggleMasterSelect(id: string) {
		if (selectedMasterIds.includes(id)) {
			selectedMasterIds = selectedMasterIds.filter((x) => x !== id);
		} else {
			selectedMasterIds = [...selectedMasterIds, id];
		}
	}

	function toggleSelectAllMaster() {
		if (allVisibleSelected) {
			selectedMasterIds = [];
		} else {
			selectedMasterIds = items.map((it) => it.id);
		}
	}

	const filteredStores = $derived.by(() => {
		const q = assignSearch.trim().toLowerCase();
		const targetVerticals = bulkAssignMode
			? selectedMasterVerticals
			: assignTarget?.vertical
				? [mapStoreSlugToVertical(assignTarget.vertical)]
				: [];
		return stores.filter((s) => {
			if (assignMatchingVerticalOnly && targetVerticals.length > 0) {
				const matchesAny = targetVerticals.some((tv) => storeMatchesMasterVertical(s, tv));
				if (!matchesAny) return false;
			}
			if (!q) return true;
			return (
				s.business_name.toLowerCase().includes(q) ||
				(s.business_type || '').toLowerCase().includes(q) ||
				(s.city_name || '').toLowerCase().includes(q)
			);
		});
	});

	const alreadyAssignedSet = $derived(
		new Set(
			!bulkAssignMode && assignTarget?.assigned_merchant_ids
				? assignTarget.assigned_merchant_ids
				: []
		)
	);

	const assignableFilteredStores = $derived(
		filteredStores.filter((s) => !alreadyAssignedSet.has(s.id))
	);

	function scheduleSearchLoad() {
		if (searchDebounceTimer) clearTimeout(searchDebounceTimer);
		searchDebounceTimer = setTimeout(() => {
			void loadMasterProducts();
		}, 250);
	}

	function clearSearch() {
		search = '';
		if (searchDebounceTimer) clearTimeout(searchDebounceTimer);
		void loadMasterProducts();
		searchInputEl?.focus();
	}

	async function loadMasterProducts() {
		const seq = ++loadSeq;
		loading = true;
		try {
			const params = new URLSearchParams();
			if (search.trim()) params.set('search', search.trim());
			if (verticalFilter !== 'all') params.set('vertical', verticalFilter);
			const qs = params.toString() ? `?${params.toString()}` : '';
			const res = await api.get<MasterProduct[]>(`/admin/catalog/master-products${qs}`);
			if (seq !== loadSeq) return;
			items = Array.isArray(res.data) ? res.data : [];
			if (storesModalItem) {
				const refreshed = items.find((it) => it.id === storesModalItem?.id) ?? null;
				storesModalItem = refreshed;
				if (!refreshed) showStoresModal = false;
			}
		} catch (e: unknown) {
			if (seq !== loadSeq) return;
			toast.error((e as Error)?.message || 'Failed to load master catalog');
		} finally {
			if (seq === loadSeq) loading = false;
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
		void verticalsTree.load();
		void goto('/admin/catalog/products?tab=unassigned', { replaceState: true });
	});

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
		bulkAssignMode = false;
		assignTarget = item;
		assignSearch = '';
		assignMatchingVerticalOnly = true;
		selectedMerchantIds = [];
		assignOverridePrice = item.default_price ? (item.default_price / 100).toFixed(2) : '';
		assignInitialStock = '20';
		showAssignModal = true;
		await ensureStoresLoaded();
	}

	async function openBulkAssignModal() {
		if (selectedMasterIds.length === 0) return;
		bulkAssignMode = true;
		assignTarget = null;
		assignSearch = '';
		assignMatchingVerticalOnly = selectedMasterVerticals.length === 1;
		selectedMerchantIds = [];
		assignOverridePrice = '';
		assignInitialStock = '20';
		showAssignModal = true;
		await ensureStoresLoaded();
	}

	function openStoresModal(item: MasterProduct) {
		storesModalItem = item;
		showStoresModal = true;
	}

	async function unassignStore(item: MasterProduct, merchantId: string, storeName: string) {
		if (!confirm(`Remove "${item.name}" from "${storeName}"? The store's copy will be archived.`)) {
			return;
		}
		unassigningMerchantId = merchantId;
		try {
			await api.delete(`/admin/catalog/master-products/${item.id}/stores/${merchantId}`);
			toast.success(`Unassigned from ${storeName}`);
			await loadMasterProducts();
		} catch (err: unknown) {
			toast.error((err as Error)?.message || 'Failed to unassign store');
		} finally {
			unassigningMerchantId = null;
		}
	}

	function toggleMerchantSelection(id: string) {
		if (alreadyAssignedSet.has(id)) return;
		if (selectedMerchantIds.includes(id)) {
			selectedMerchantIds = selectedMerchantIds.filter((m) => m !== id);
		} else {
			selectedMerchantIds = [...selectedMerchantIds, id];
		}
	}

	function selectAllFilteredStores() {
		const ids = assignableFilteredStores.map((s) => s.id);
		const allSelected = ids.length > 0 && ids.every((id) => selectedMerchantIds.includes(id));
		if (allSelected) {
			selectedMerchantIds = selectedMerchantIds.filter((id) => !ids.includes(id));
		} else {
			selectedMerchantIds = Array.from(new Set([...selectedMerchantIds, ...ids]));
		}
	}

	async function submitAssignToStores() {
		const targetIds = selectedMerchantIds.filter((id) => !alreadyAssignedSet.has(id));
		if (targetIds.length === 0) {
			toast.info('Select at least one unassigned store');
			return;
		}
		if (!bulkAssignMode && !assignTarget) return;
		assigning = true;
		try {
			const stockNum = Number.parseInt(assignInitialStock, 10);
			if (bulkAssignMode) {
				const res = await api.post<{ assigned_count: number; skipped_count: number; product_count: number }>(
					'/admin/catalog/master-products/bulk-assign',
					{
						master_product_ids: selectedMasterIds,
						merchant_ids: targetIds,
						initial_stock: !Number.isNaN(stockNum) ? stockNum : 20
					}
				);
				const assigned = res.data?.assigned_count ?? 0;
				const skipped = res.data?.skipped_count ?? 0;
				if (assigned === 0 && skipped > 0) {
					toast.info(`All ${skipped} selected store product(s) were already assigned.`);
				} else {
					toast.success(
						`Bulk assigned ${assigned} store product(s)${skipped > 0 ? ` (${skipped} already existed)` : ''}`
					);
				}
				selectedMasterIds = [];
			} else if (assignTarget) {
				const overridePriceNum = assignOverridePrice.trim() ? Number.parseFloat(assignOverridePrice) : null;
				const res = await api.post<{ assigned_count: number; skipped_count: number }>(
					`/admin/catalog/master-products/${assignTarget.id}/assign`,
					{
						merchant_ids: targetIds,
						override_price: overridePriceNum !== null && !Number.isNaN(overridePriceNum) ? overridePriceNum : undefined,
						initial_stock: !Number.isNaN(stockNum) ? stockNum : 20
					}
				);
				const assigned = res.data?.assigned_count ?? 0;
				const skipped = res.data?.skipped_count ?? 0;
				if (assigned === 0 && skipped > 0) {
					toast.info(`Already assigned to all ${skipped} selected store(s).`);
				} else {
					toast.success(`Assigned to ${assigned} store(s)${skipped > 0 ? ` (${skipped} already had it)` : ''}`);
				}
			}
			showAssignModal = false;
			await loadMasterProducts();
		} catch (err: unknown) {
			toast.error((err as Error)?.message || 'Failed to assign master product(s)');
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
			<a
				href="/admin/catalog/master-products/create"
				class="inline-flex items-center gap-2 rounded-xl bg-emerald-600 px-4 py-2.5 text-sm font-semibold text-white shadow-sm hover:bg-emerald-700"
			>
				<Plus class="h-4 w-4" />
				New Master Product
			</a>
		{/if}
	</div>

	<!-- Universal AI Spelling Guard Policy (Admin Control) -->
	<SpellingModeCard />
	{#if search.trim().length >= 3}
		<UniversalSpellingGuard
			name={search}
			vertical={verticalFilter === 'all' ? '' : verticalFilter}
			onApplyCanonical={(payload) => {
				search = payload.name;
				void loadMasterProducts();
			}}
		/>
	{/if}

	<!-- Filters -->
	<div class="flex flex-wrap items-center gap-3 rounded-2xl border border-slate-200 bg-white p-4 shadow-sm">
		<div class="relative min-w-[220px] flex-1">
			<Search class="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-slate-400" />
			<input
				type="text"
				bind:this={searchInputEl}
				bind:value={search}
				oninput={scheduleSearchLoad}
				onkeydown={(e) => e.key === 'Enter' && loadMasterProducts()}
				placeholder="Search by product name, brand, SKU, or barcode..."
				class="w-full rounded-xl border border-slate-200 py-2 pl-9 pr-9 text-sm focus:border-emerald-500 focus:outline-none"
			/>
			{#if search}
				<button
					type="button"
					onclick={clearSearch}
					aria-label="Clear search"
					class="absolute right-2.5 top-1/2 -translate-y-1/2 rounded-md p-0.5 text-slate-400 hover:bg-slate-100 hover:text-slate-600 cursor-pointer"
				>
					<X class="h-3.5 w-3.5" />
				</button>
			{/if}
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
		{#if canEdit && selectedMasterIds.length > 0}
			<div class="sticky top-16 z-20 flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-emerald-200 bg-emerald-50/95 px-4 py-3 shadow-sm backdrop-blur-xs">
				<div class="flex items-center gap-2 text-xs font-bold text-emerald-900">
					<Check class="h-4 w-4 text-emerald-600" />
					<span>{selectedMasterIds.length} master product{selectedMasterIds.length === 1 ? '' : 's'} selected</span>
				</div>
				<div class="flex items-center gap-2">
					<button
						type="button"
						onclick={() => (selectedMasterIds = [])}
						class="rounded-xl border border-slate-200 bg-white px-3 py-1.5 text-xs font-semibold text-slate-600 hover:bg-slate-50 cursor-pointer"
					>
						Clear
					</button>
					<button
						type="button"
						onclick={openBulkAssignModal}
						class="inline-flex items-center gap-1.5 rounded-xl bg-emerald-600 px-3.5 py-1.5 text-xs font-bold text-white shadow-xs hover:bg-emerald-700 cursor-pointer"
					>
						<Store class="h-3.5 w-3.5" />
						Bulk Assign to Store(s)
					</button>
				</div>
			</div>
		{/if}

		<div class="overflow-x-auto rounded-2xl border border-slate-200 bg-white shadow-sm">
			<table class="min-w-full divide-y divide-slate-200 text-sm">
				<thead class="bg-slate-50 text-left text-xs font-semibold uppercase tracking-wide text-slate-500">
					<tr>
						{#if canEdit}
							<th class="w-10 px-3 py-3">
								<input
									type="checkbox"
									checked={allVisibleSelected}
									onchange={toggleSelectAllMaster}
									aria-label="Select all master products"
									class="h-4 w-4 rounded border-slate-300 text-emerald-600 focus:ring-emerald-500 cursor-pointer"
								/>
							</th>
						{/if}
						<th class="px-3 py-3">Product</th>
						<th class="px-3 py-3">Vertical &amp; Category</th>
						<th class="px-3 py-3">SKU / Barcode</th>
						<th class="px-3 py-3">Suggested Price</th>
						<th class="px-3 py-3">Assigned Stores</th>
						<th class="px-3 py-3 text-right whitespace-nowrap">Actions</th>
					</tr>
				</thead>
				<tbody class="divide-y divide-slate-100">
					{#each items as item (item.id)}
						<tr class="hover:bg-slate-50/70 {selectedMasterIds.includes(item.id) ? 'bg-emerald-50/40' : ''}">
							{#if canEdit}
								<td class="px-3 py-3">
									<input
										type="checkbox"
										checked={selectedMasterIds.includes(item.id)}
										onchange={() => toggleMasterSelect(item.id)}
										aria-label={`Select ${item.name}`}
										class="h-4 w-4 rounded border-slate-300 text-emerald-600 focus:ring-emerald-500 cursor-pointer"
									/>
								</td>
							{/if}
							<td class="px-3 py-3">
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
									<div class="min-w-0 max-w-[200px] xl:max-w-[260px]">
										<p class="truncate font-semibold text-slate-900">{item.name}</p>
										{#if item.brand}
											<p class="truncate text-xs text-slate-500">{item.brand}</p>
										{/if}
									</div>
								</div>
							</td>
							<td class="px-3 py-3">
								<span class="inline-flex rounded-full bg-slate-100 px-2.5 py-0.5 text-xs font-medium text-slate-700">
									{verticalBadgeLabel(item.vertical)}
								</span>
								{#if item.category_name}
									<p class="mt-1 text-xs text-slate-500">{item.category_name}</p>
								{/if}
							</td>
							<td class="px-3 py-3 text-xs text-slate-600">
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
							<td class="px-3 py-3 font-semibold text-slate-900">
								{formatMasterPrice(item.default_price, item.currency)}
								{#if item.unit}
									<span class="block text-xs font-normal text-slate-500">
										{item.unit_value ? `${item.unit_value} ` : ''}{item.unit}
									</span>
								{/if}
							</td>
							<td class="px-3 py-3">
								<button
									type="button"
									onclick={() => openStoresModal(item)}
									class="inline-flex items-center gap-1 rounded-full px-2.5 py-0.5 text-xs font-semibold transition-colors cursor-pointer {item.assigned_store_count > 0
										? 'bg-emerald-50 text-emerald-700 hover:bg-emerald-100 border border-emerald-200/70'
										: 'bg-slate-100 text-slate-500 hover:bg-slate-200/80'}"
									title="View assigned stores"
								>
									<Store class="h-3 w-3" />
									{item.assigned_store_count} store{item.assigned_store_count === 1 ? '' : 's'}
								</button>
							</td>
							<td class="px-3 py-3 text-right whitespace-nowrap">
								<div class="inline-flex items-center gap-1.5 whitespace-nowrap">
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

<!-- Assign to Stores Modal -->
{#if showAssignModal && (assignTarget || bulkAssignMode)}
	<div class="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/50 p-4 backdrop-blur-xs">
		<div class="flex max-h-[90vh] w-full max-w-xl flex-col overflow-hidden rounded-2xl bg-white shadow-2xl">
			<div class="flex items-center justify-between border-b border-slate-200 px-5 py-4">
				<div>
					<h2 class="text-base font-bold text-slate-900">
						{bulkAssignMode ? `Bulk Assign ${selectedMasterIds.length} Master Products` : 'Assign to Stores'}
					</h2>
					<p class="text-xs text-slate-500">
						{#if bulkAssignMode}
							Clone {selectedMasterIds.length} selected product(s) to selected stores (existing copies are skipped safely).
						{:else if assignTarget}
							Clone "{assignTarget.name}" to selected stores (already-assigned stores are skipped safely).
						{/if}
					</p>
				</div>
				<button type="button" onclick={() => (showAssignModal = false)} class="rounded-lg p-1 text-slate-400 hover:bg-slate-100">
					<X class="h-5 w-5" />
				</button>
			</div>

			<div class="flex-1 space-y-4 overflow-y-auto p-5">
				<div class="grid {bulkAssignMode ? 'grid-cols-1' : 'grid-cols-2'} gap-3">
					{#if !bulkAssignMode}
						<div>
							<label class="mb-1 block text-xs font-semibold text-slate-700" for="assign-override-price">
								Override Price ({currencySymbolFor(assignTarget?.currency).trim() || assignTarget?.currency || country.current?.currency_symbol || ''})
							</label>
							<input
								id="assign-override-price"
								type="number"
								step="0.01"
								min="0"
								bind:value={assignOverridePrice}
								placeholder="Leave blank for default"
								class="w-full rounded-xl border border-slate-200 px-3 py-2 text-sm focus:border-emerald-500 focus:outline-none"
							/>
						</div>
					{/if}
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
						disabled={assignableFilteredStores.length === 0}
						class="rounded-xl border border-slate-200 bg-slate-50 px-3 py-2 text-xs font-semibold text-slate-700 hover:bg-slate-100 disabled:opacity-50"
					>
						Toggle All ({assignableFilteredStores.length})
					</button>
				</div>

				<label class="inline-flex items-center gap-2 text-xs font-semibold text-slate-700 cursor-pointer select-none">
					<input
						type="checkbox"
						bind:checked={assignMatchingVerticalOnly}
						class="h-4 w-4 rounded border-slate-300 text-emerald-600 focus:ring-emerald-500"
					/>
					<span>
						Matching vertical only ({bulkAssignMode
							? selectedMasterVerticals.map(verticalBadgeLabel).join(', ') || 'All'
							: verticalBadgeLabel(assignTarget?.vertical || '')})
					</span>
				</label>

				<div class="max-h-64 divide-y divide-slate-100 overflow-y-auto rounded-xl border border-slate-200">
					{#each filteredStores as s (s.id)}
						{@const isAssigned = alreadyAssignedSet.has(s.id)}
						{@const checked = !isAssigned && selectedMerchantIds.includes(s.id)}
						<button
							type="button"
							disabled={isAssigned}
							onclick={() => toggleMerchantSelection(s.id)}
							class="flex w-full items-center justify-between px-3.5 py-2.5 text-left transition-colors {isAssigned
								? 'bg-emerald-50/40 cursor-not-allowed opacity-80'
								: 'hover:bg-slate-50 cursor-pointer'}"
						>
							<div class="min-w-0 pr-2">
								<div class="flex items-center gap-2">
									<p class="truncate text-sm font-medium text-slate-900">{s.business_name}</p>
									{#if isAssigned}
										<span class="inline-flex shrink-0 items-center gap-1 rounded-full bg-emerald-100 px-2 py-0.5 text-[10px] font-bold text-emerald-800">
											<Check class="h-2.5 w-2.5" />
											Already Assigned
										</span>
									{/if}
								</div>
								<p class="text-xs text-slate-500">{s.business_type || 'store'}{s.city_name ? ` · ${s.city_name}` : ''}</p>
							</div>
							{#if !isAssigned}
								<div
									class="flex h-5 w-5 shrink-0 items-center justify-center rounded border {checked
										? 'border-emerald-600 bg-emerald-600 text-white'
										: 'border-slate-300 bg-white'}"
								>
									{#if checked}<Check class="h-3.5 w-3.5" />{/if}
								</div>
							{/if}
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

<!-- Assigned Stores Viewer & Unassign Modal -->
{#if showStoresModal && storesModalItem}
	{@const assignedIds = storesModalItem.assigned_merchant_ids ?? []}
	{@const assignedNames = storesModalItem.assigned_store_names ?? []}
	<div class="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/50 p-4 backdrop-blur-xs">
		<div class="flex max-h-[85vh] w-full max-w-lg flex-col overflow-hidden rounded-2xl bg-white shadow-2xl">
			<div class="flex items-center justify-between border-b border-slate-200 px-5 py-4">
				<div class="min-w-0 pr-3">
					<h2 class="truncate text-base font-bold text-slate-900">Assigned Stores</h2>
					<p class="truncate text-xs text-slate-500">{storesModalItem.name}</p>
				</div>
				<button
					type="button"
					onclick={() => (showStoresModal = false)}
					class="rounded-lg p-1 text-slate-400 hover:bg-slate-100 cursor-pointer"
				>
					<X class="h-5 w-5" />
				</button>
			</div>

			<div class="flex-1 overflow-y-auto p-5">
				{#if assignedIds.length === 0}
					<div class="rounded-xl border border-dashed border-slate-200 py-10 text-center">
						<Store class="mx-auto h-8 w-8 text-slate-300" />
						<p class="mt-2 text-sm font-semibold text-slate-700">Not assigned to any store yet</p>
						<p class="mt-0.5 text-xs text-slate-500">Click "Assign More Stores" below to clone this product into active stores.</p>
					</div>
				{:else}
					<div class="divide-y divide-slate-100 rounded-xl border border-slate-200">
						{#each assignedIds as mid, idx (mid)}
							{@const storeName = assignedNames[idx] || 'Store'}
							<div class="flex items-center justify-between gap-3 px-3.5 py-2.5">
								<div class="flex min-w-0 items-center gap-2.5">
									<div class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-emerald-50 text-emerald-700">
										<Store class="h-4 w-4" />
									</div>
									<p class="truncate text-sm font-semibold text-slate-900">{storeName}</p>
								</div>
								<div class="flex shrink-0 items-center gap-1.5">
									<a
										href="/admin/catalog/products?merchant_id={mid}"
										class="inline-flex items-center gap-1 rounded-lg border border-slate-200 bg-white px-2.5 py-1.5 text-xs font-semibold text-slate-700 hover:bg-slate-50"
									>
										<span>Products</span>
										<ExternalLink class="h-3 w-3" />
									</a>
									{#if canEdit}
										<button
											type="button"
											disabled={unassigningMerchantId === mid}
											onclick={() => storesModalItem && unassignStore(storesModalItem, mid, storeName)}
											class="inline-flex items-center gap-1 rounded-lg border border-rose-200 bg-rose-50 px-2.5 py-1.5 text-xs font-semibold text-rose-700 hover:bg-rose-100 disabled:opacity-50 cursor-pointer"
										>
											{#if unassigningMerchantId === mid}
												<Loader2 class="h-3 w-3 animate-spin" />
											{:else}
												<Unlink class="h-3 w-3" />
											{/if}
											<span>Unassign</span>
										</button>
									{/if}
								</div>
							</div>
						{/each}
					</div>
				{/if}
			</div>

			<div class="flex items-center justify-between border-t border-slate-200 bg-slate-50 px-5 py-3.5">
				<span class="text-xs font-semibold text-slate-600">{assignedIds.length} store(s) assigned</span>
				<div class="flex items-center gap-2">
					<button
						type="button"
						onclick={() => (showStoresModal = false)}
						class="rounded-xl border border-slate-200 bg-white px-3.5 py-2 text-xs font-semibold text-slate-700 hover:bg-slate-100 cursor-pointer"
					>
						Close
					</button>
					{#if canEdit}
						<button
							type="button"
							onclick={() => {
								const target = storesModalItem;
								showStoresModal = false;
								if (target) void openAssignModal(target);
							}}
							class="inline-flex items-center gap-1.5 rounded-xl bg-emerald-600 px-3.5 py-2 text-xs font-semibold text-white hover:bg-emerald-700 cursor-pointer"
						>
							<Plus class="h-3.5 w-3.5" />
							Assign More Stores
						</button>
					{/if}
				</div>
			</div>
		</div>
	</div>
{/if}
