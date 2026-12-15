<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { mediaUrl } from '$lib/utils/media-url';
	import { toast } from 'svelte-sonner';
	import {
		ArrowLeft,
		CheckSquare,
		Globe,
		Layers,
		Loader2,
		MapPin,
		Package,
		Save,
		Square,
		Store,
		Tag
	} from 'lucide-svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import * as Select from '$lib/components/ui/select/index.js';
	import SearchToolbar from '$lib/components/shared/SearchToolbar.svelte';

	type TabId = 'products' | 'master' | 'stores';
	type FilterMode = 'all' | 'assigned' | 'unassigned';

	interface BrandMeta {
		id: string;
		name: string;
		slug: string;
		logo_url?: string | null;
		is_global?: boolean;
		country_code?: string | null;
		country_name?: string | null;
		product_count: number;
		master_product_count?: number;
		store_count?: number;
	}

	interface ProductRow {
		id: string;
		name: string;
		sku?: string | null;
		image_url?: string | null;
		merchant_id: string;
		merchant_name: string;
		brand_id?: string | null;
		brand_name?: string | null;
		assigned: boolean;
	}

	interface MasterRow {
		id: string;
		name: string;
		vertical: string;
		sku?: string | null;
		image_url?: string | null;
		brand_id?: string | null;
		brand_name?: string | null;
		assigned: boolean;
	}

	interface StoreRow {
		id: string;
		business_name: string;
		business_type?: string | null;
		logo_url?: string | null;
		city_name?: string | null;
		brand_id?: string | null;
		brand_name?: string | null;
		assigned: boolean;
	}

	let brandId = $derived(page.params.id || '');
	let activeTab = $state<TabId>('products');
	let filterMode = $state<FilterMode>('all');
	let searchQuery = $state('');
	let storeFilter = $state('all');
	let loading = $state(true);
	let saving = $state(false);
	let logoFailed = $state(false);

	let brand = $state<BrandMeta | null>(null);
	let products = $state<ProductRow[]>([]);
	let masterProducts = $state<MasterRow[]>([]);
	let stores = $state<StoreRow[]>([]);

	// Track checked states by ID (initialized from `assigned` flags)
	let prodChecked = $state<Record<string, boolean>>({});
	let prodInitial = $state<Record<string, boolean>>({});
	let masterChecked = $state<Record<string, boolean>>({});
	let masterInitial = $state<Record<string, boolean>>({});
	let storeChecked = $state<Record<string, boolean>>({});
	let storeInitial = $state<Record<string, boolean>>({});

	let storeFilterOptions = $derived.by(() => {
		const map = new Map<string, string>();
		for (const p of products) {
			if (p.merchant_id && p.merchant_name) map.set(p.merchant_id, p.merchant_name);
		}
		return Array.from(map.entries())
			.map(([id, name]) => ({ id, name }))
			.sort((a, b) => a.name.localeCompare(b.name));
	});

	let selectedStoreLabel = $derived.by(() => {
		if (storeFilter === 'all') return 'All Stores';
		return storeFilterOptions.find((s) => s.id === storeFilter)?.name || 'All Stores';
	});

	let visibleProducts = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		return products.filter((p) => {
			if (storeFilter !== 'all' && p.merchant_id !== storeFilter) return false;
			const isAss = !!prodChecked[p.id];
			if (filterMode === 'assigned' && !isAss) return false;
			if (filterMode === 'unassigned' && isAss) return false;
			if (q && !p.name.toLowerCase().includes(q) && !(p.sku || '').toLowerCase().includes(q) && !p.merchant_name.toLowerCase().includes(q)) {
				return false;
			}
			return true;
		});
	});

	let visibleMaster = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		return masterProducts.filter((m) => {
			const isAss = !!masterChecked[m.id];
			if (filterMode === 'assigned' && !isAss) return false;
			if (filterMode === 'unassigned' && isAss) return false;
			if (q && !m.name.toLowerCase().includes(q) && !(m.sku || '').toLowerCase().includes(q)) return false;
			return true;
		});
	});

	let visibleStores = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		return stores.filter((s) => {
			const isAss = !!storeChecked[s.id];
			if (filterMode === 'assigned' && !isAss) return false;
			if (filterMode === 'unassigned' && isAss) return false;
			if (q && !s.business_name.toLowerCase().includes(q) && !(s.city_name || '').toLowerCase().includes(q)) return false;
			return true;
		});
	});

	let pendingChangesCount = $derived.by(() => {
		let diff = 0;
		for (const p of products) if (!!prodChecked[p.id] !== !!prodInitial[p.id]) diff++;
		for (const m of masterProducts) if (!!masterChecked[m.id] !== !!masterInitial[m.id]) diff++;
		for (const s of stores) if (!!storeChecked[s.id] !== !!storeInitial[s.id]) diff++;
		return diff;
	});

	async function loadAssignments() {
		if (!brandId) return;
		loading = true;
		try {
			const res = await api.get<{
				brand: BrandMeta;
				products: ProductRow[];
				master_products: MasterRow[];
				stores: StoreRow[];
			}>(`/admin/catalog/brands/${brandId}/assignments`);
			if (!res.success || !res.data) {
				toast.error(res.message || 'Brand not found');
				goto('/admin/catalog/brands');
				return;
			}
			brand = res.data.brand;
			products = res.data.products || [];
			masterProducts = res.data.master_products || [];
			stores = res.data.stores || [];

			const pInit: Record<string, boolean> = {};
			for (const p of products) pInit[p.id] = !!p.assigned;
			prodInitial = { ...pInit };
			prodChecked = { ...pInit };

			const mInit: Record<string, boolean> = {};
			for (const m of masterProducts) mInit[m.id] = !!m.assigned;
			masterInitial = { ...mInit };
			masterChecked = { ...mInit };

			const sInit: Record<string, boolean> = {};
			for (const s of stores) sInit[s.id] = !!s.assigned;
			storeInitial = { ...sInit };
			storeChecked = { ...sInit };
		} catch {
			toast.error('Failed to load brand assignments');
		} finally {
			loading = false;
		}
	}

	function toggleAllVisible(selectAll: boolean) {
		if (activeTab === 'products') {
			const next = { ...prodChecked };
			for (const p of visibleProducts) next[p.id] = selectAll;
			prodChecked = next;
		} else if (activeTab === 'master') {
			const next = { ...masterChecked };
			for (const m of visibleMaster) next[m.id] = selectAll;
			masterChecked = next;
		} else {
			const next = { ...storeChecked };
			for (const s of visibleStores) next[s.id] = selectAll;
			storeChecked = next;
		}
	}

	async function saveAssignments() {
		if (!brandId || saving) return;
		const product_ids: string[] = [];
		const unlink_product_ids: string[] = [];
		for (const p of products) {
			if (!!prodChecked[p.id] && !prodInitial[p.id]) product_ids.push(p.id);
			if (!prodChecked[p.id] && !!prodInitial[p.id]) unlink_product_ids.push(p.id);
		}
		const master_product_ids: string[] = [];
		const unlink_master_product_ids: string[] = [];
		for (const m of masterProducts) {
			if (!!masterChecked[m.id] && !masterInitial[m.id]) master_product_ids.push(m.id);
			if (!masterChecked[m.id] && !!masterInitial[m.id]) unlink_master_product_ids.push(m.id);
		}
		const merchant_ids: string[] = [];
		const unlink_merchant_ids: string[] = [];
		for (const s of stores) {
			if (!!storeChecked[s.id] && !storeInitial[s.id]) merchant_ids.push(s.id);
			if (!storeChecked[s.id] && !!storeInitial[s.id]) unlink_merchant_ids.push(s.id);
		}
		if (
			product_ids.length +
				unlink_product_ids.length +
				master_product_ids.length +
				unlink_master_product_ids.length +
				merchant_ids.length +
				unlink_merchant_ids.length ===
			0
		) {
			toast.info('No changes to save');
			return;
		}

		saving = true;
		try {
			const res = await api.post(`/admin/catalog/brands/${brandId}/assign`, {
				product_ids,
				unlink_product_ids,
				master_product_ids,
				unlink_master_product_ids,
				merchant_ids,
				unlink_merchant_ids
			});
			if (res.success) {
				toast.success(`Updated assignments for "${brand?.name || 'Brand'}"`);
				await loadAssignments();
			} else {
				toast.error(res.message || 'Failed to save assignments');
			}
		} catch (err: any) {
			toast.error(err?.message || 'Failed to save assignments');
		} finally {
			saving = false;
		}
	}

	onMount(() => {
		const tabParam = page.url.searchParams.get('tab');
		if (tabParam === 'master' || tabParam === 'stores') activeTab = tabParam;
		void loadAssignments();
	});
</script>

<svelte:head>
	<title>{brand ? `Assign ${brand.name}` : 'Assign Brand'} | KAZI SuperApp Admin</title>
</svelte:head>

<div class="space-y-6 pb-20">
	<!-- Top Bar -->
	<div class="flex flex-wrap items-center justify-between gap-3">
		<div class="flex items-center gap-3 min-w-0">
			<a
				href="/admin/catalog/brands"
				class="inline-flex h-9 items-center gap-1.5 rounded-xl border border-slate-200 bg-white px-3 text-xs font-semibold text-slate-700 hover:bg-slate-50 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-200 shrink-0"
			>
				<ArrowLeft class="h-3.5 w-3.5" />
				Brands
			</a>
			{#if brand}
				<div class="flex items-center gap-3 min-w-0">
					<div class="flex h-11 w-11 items-center justify-center overflow-hidden rounded-xl border border-slate-200 bg-slate-50 dark:border-slate-700 dark:bg-slate-800 shrink-0">
						{#if brand.logo_url && !logoFailed}
							<img
								src={mediaUrl(brand.logo_url)}
								alt={brand.name}
								onerror={() => (logoFailed = true)}
								class="h-full w-full object-contain p-1"
							/>
						{:else}
							<Tag class="h-5 w-5 text-[#5B4DFF]" />
						{/if}
					</div>
					<div class="min-w-0">
						<h1 class="text-lg font-extrabold text-slate-900 dark:text-white truncate">
							Bulk Assign — {brand.name}
						</h1>
						<div class="flex items-center gap-2 text-xs text-slate-500">
							{#if brand.is_global !== false}
								<span class="inline-flex items-center gap-1 text-indigo-600 dark:text-indigo-400 font-semibold">
									<Globe class="h-3 w-3" /> Global Brand
								</span>
							{:else}
								<span class="inline-flex items-center gap-1 text-sky-600 dark:text-sky-400 font-semibold">
									<MapPin class="h-3 w-3" /> {brand.country_name || brand.country_code || 'Local'}
								</span>
							{/if}
							<span>•</span>
							<span>Check items to assign or uncheck to unlink</span>
						</div>
					</div>
				</div>
			{/if}
		</div>

		<Button
			type="button"
			disabled={saving || pendingChangesCount === 0}
			onclick={saveAssignments}
			class="h-10 rounded-xl bg-[#5B4DFF] px-5 text-xs font-bold text-white hover:bg-[#4838F5] cursor-pointer disabled:opacity-50"
		>
			{#if saving}
				<Loader2 class="mr-1.5 h-4 w-4 animate-spin" />
				Saving...
			{:else}
				<Save class="mr-1.5 h-4 w-4" />
				Save Assignments {pendingChangesCount > 0 ? `(${pendingChangesCount})` : ''}
			{/if}
		</Button>
	</div>

	{#if loading}
		<div class="flex items-center justify-center py-24 text-slate-400">
			<Loader2 class="h-7 w-7 animate-spin text-[#5B4DFF]" />
		</div>
	{:else}
		<!-- Tabs + Filter Toolbar -->
		<div class="space-y-3 rounded-2xl border border-slate-200/80 bg-white p-4 dark:border-slate-800 dark:bg-slate-900">
			<div class="flex flex-wrap items-center justify-between gap-2 border-b border-slate-100 pb-3 dark:border-slate-800">
				<div class="flex flex-wrap items-center gap-1.5">
					<button
						type="button"
						onclick={() => (activeTab = 'products')}
						class="inline-flex items-center gap-1.5 rounded-xl px-3.5 py-2 text-xs font-bold transition-all cursor-pointer {activeTab === 'products'
							? 'bg-[#5B4DFF] text-white'
							: 'bg-slate-100 text-slate-600 hover:bg-slate-200/80 dark:bg-slate-800 dark:text-slate-300'}"
					>
						<Package class="h-3.5 w-3.5" />
						Store Products ({products.filter((p) => prodChecked[p.id]).length}/{products.length})
					</button>
					<button
						type="button"
						onclick={() => (activeTab = 'master')}
						class="inline-flex items-center gap-1.5 rounded-xl px-3.5 py-2 text-xs font-bold transition-all cursor-pointer {activeTab === 'master'
							? 'bg-[#5B4DFF] text-white'
							: 'bg-slate-100 text-slate-600 hover:bg-slate-200/80 dark:bg-slate-800 dark:text-slate-300'}"
					>
						<Layers class="h-3.5 w-3.5" />
						Master Products ({masterProducts.filter((m) => masterChecked[m.id]).length}/{masterProducts.length})
					</button>
					<button
						type="button"
						onclick={() => (activeTab = 'stores')}
						class="inline-flex items-center gap-1.5 rounded-xl px-3.5 py-2 text-xs font-bold transition-all cursor-pointer {activeTab === 'stores'
							? 'bg-[#5B4DFF] text-white'
							: 'bg-slate-100 text-slate-600 hover:bg-slate-200/80 dark:bg-slate-800 dark:text-slate-300'}"
					>
						<Store class="h-3.5 w-3.5" />
						Stores ({stores.filter((s) => storeChecked[s.id]).length}/{stores.length})
					</button>
				</div>

				<div class="flex items-center gap-1.5">
					<button
						type="button"
						onclick={() => toggleAllVisible(true)}
						class="inline-flex h-8 items-center gap-1 rounded-lg border border-slate-200 bg-white px-2.5 text-[11px] font-bold text-slate-700 hover:border-[#5B4DFF] hover:text-[#5B4DFF] dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 cursor-pointer"
					>
						<CheckSquare class="h-3.5 w-3.5" /> Select Visible
					</button>
					<button
						type="button"
						onclick={() => toggleAllVisible(false)}
						class="inline-flex h-8 items-center gap-1 rounded-lg border border-slate-200 bg-white px-2.5 text-[11px] font-bold text-slate-600 hover:border-rose-300 hover:text-rose-600 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-300 cursor-pointer"
					>
						<Square class="h-3.5 w-3.5" /> Unselect Visible
					</button>
				</div>
			</div>

			<div class="flex flex-wrap items-center gap-3">
				<div class="flex-1 min-w-[220px]">
					<SearchToolbar bind:value={searchQuery} placeholder="Search by name, SKU, store, or city..." />
				</div>
				{#if activeTab === 'products' && storeFilterOptions.length > 0}
					<div class="w-52">
						<Select.Root type="single" value={storeFilter} onValueChange={(v) => (storeFilter = v || 'all')}>
							<Select.Trigger class="h-9 w-full rounded-xl text-xs">{selectedStoreLabel}</Select.Trigger>
							<Select.Content>
								<Select.Item value="all" label="All Stores">All Stores</Select.Item>
								{#each storeFilterOptions as s (s.id)}
									<Select.Item value={s.id} label={s.name}>{s.name}</Select.Item>
								{/each}
							</Select.Content>
						</Select.Root>
					</div>
				{/if}
				<div class="flex items-center gap-1">
					{#each [{ id: 'all', label: 'All' }, { id: 'assigned', label: 'Assigned' }, { id: 'unassigned', label: 'Unassigned' }] as pill (pill.id)}
						<button
							type="button"
							onclick={() => (filterMode = pill.id as FilterMode)}
							class="rounded-full px-3 py-1 text-xs font-bold cursor-pointer transition-colors {filterMode === pill.id
								? 'bg-slate-900 text-white dark:bg-white dark:text-slate-900'
								: 'bg-slate-100 text-slate-600 hover:bg-slate-200 dark:bg-slate-800 dark:text-slate-300'}"
						>
							{pill.label}
						</button>
					{/each}
				</div>
			</div>
		</div>

		<!-- List -->
		<div class="overflow-hidden rounded-2xl border border-slate-200/90 bg-white dark:border-slate-800 dark:bg-slate-900 divide-y divide-slate-100 dark:divide-slate-800">
			{#if activeTab === 'products'}
				{#if visibleProducts.length === 0}
					<p class="py-14 text-center text-xs text-slate-400">No store products match your filters.</p>
				{:else}
					{#each visibleProducts as p (p.id)}
						{@const checked = !!prodChecked[p.id]}
						<label class="flex items-center justify-between gap-3 px-4 py-3 hover:bg-slate-50/70 dark:hover:bg-slate-800/40 cursor-pointer">
							<span class="flex items-center gap-3 min-w-0">
								<input type="checkbox" checked={checked} onchange={() => (prodChecked = { ...prodChecked, [p.id]: !checked })} class="h-4 w-4 rounded border-slate-300 text-[#5B4DFF] focus:ring-[#5B4DFF]" />
								{#if p.image_url}
									<img src={mediaUrl(p.image_url)} alt={p.name} class="h-9 w-9 rounded-lg object-cover border border-slate-200 dark:border-slate-700 shrink-0" />
								{:else}
									<div class="h-9 w-9 rounded-lg bg-slate-100 dark:bg-slate-800 flex items-center justify-center shrink-0"><Package class="h-4 w-4 text-slate-400" /></div>
								{/if}
								<span class="min-w-0">
									<span class="block text-xs font-bold text-slate-900 dark:text-white truncate">{p.name}</span>
									<span class="block text-[11px] text-slate-500 truncate">{p.merchant_name}{p.sku ? ` • SKU: ${p.sku}` : ''}</span>
								</span>
							</span>
							{#if p.brand_name && p.brand_id !== brandId}
								<span class="rounded-full bg-amber-50 dark:bg-amber-950/50 border border-amber-200 dark:border-amber-800 px-2 py-0.5 text-[10px] font-semibold text-amber-700 dark:text-amber-300 shrink-0">
									Currently: {p.brand_name}
								</span>
							{/if}
						</label>
					{/each}
				{/if}
			{:else if activeTab === 'master'}
				{#if visibleMaster.length === 0}
					<p class="py-14 text-center text-xs text-slate-400">No master products match your filters.</p>
				{:else}
					{#each visibleMaster as m (m.id)}
						{@const checked = !!masterChecked[m.id]}
						<label class="flex items-center justify-between gap-3 px-4 py-3 hover:bg-slate-50/70 dark:hover:bg-slate-800/40 cursor-pointer">
							<span class="flex items-center gap-3 min-w-0">
								<input type="checkbox" checked={checked} onchange={() => (masterChecked = { ...masterChecked, [m.id]: !checked })} class="h-4 w-4 rounded border-slate-300 text-[#5B4DFF] focus:ring-[#5B4DFF]" />
								{#if m.image_url}
									<img src={mediaUrl(m.image_url)} alt={m.name} class="h-9 w-9 rounded-lg object-cover border border-slate-200 dark:border-slate-700 shrink-0" />
								{:else}
									<div class="h-9 w-9 rounded-lg bg-slate-100 dark:bg-slate-800 flex items-center justify-center shrink-0"><Layers class="h-4 w-4 text-slate-400" /></div>
								{/if}
								<span class="min-w-0">
									<span class="block text-xs font-bold text-slate-900 dark:text-white truncate">{m.name}</span>
									<span class="block text-[11px] text-slate-500 truncate">{m.vertical}{m.sku ? ` • SKU: ${m.sku}` : ''}</span>
								</span>
							</span>
							{#if m.brand_name && m.brand_id !== brandId}
								<span class="rounded-full bg-amber-50 dark:bg-amber-950/50 border border-amber-200 dark:border-amber-800 px-2 py-0.5 text-[10px] font-semibold text-amber-700 dark:text-amber-300 shrink-0">
									Currently: {m.brand_name}
								</span>
							{/if}
						</label>
					{/each}
				{/if}
			{:else if visibleStores.length === 0}
				<p class="py-14 text-center text-xs text-slate-400">No stores match your filters.</p>
			{:else}
				{#each visibleStores as s (s.id)}
					{@const checked = !!storeChecked[s.id]}
					<label class="flex items-center justify-between gap-3 px-4 py-3 hover:bg-slate-50/70 dark:hover:bg-slate-800/40 cursor-pointer">
						<span class="flex items-center gap-3 min-w-0">
							<input type="checkbox" checked={checked} onchange={() => (storeChecked = { ...storeChecked, [s.id]: !checked })} class="h-4 w-4 rounded border-slate-300 text-[#5B4DFF] focus:ring-[#5B4DFF]" />
							{#if s.logo_url}
								<img src={mediaUrl(s.logo_url)} alt={s.business_name} class="h-9 w-9 rounded-lg object-cover border border-slate-200 dark:border-slate-700 shrink-0" />
							{:else}
								<div class="h-9 w-9 rounded-lg bg-slate-100 dark:bg-slate-800 flex items-center justify-center shrink-0"><Store class="h-4 w-4 text-slate-400" /></div>
							{/if}
							<span class="min-w-0">
								<span class="block text-xs font-bold text-slate-900 dark:text-white truncate">{s.business_name}</span>
								<span class="block text-[11px] text-slate-500 truncate">{s.business_type || 'Store'}{s.city_name ? ` • ${s.city_name}` : ''}</span>
							</span>
						</span>
						{#if s.brand_name && s.brand_id !== brandId}
							<span class="rounded-full bg-amber-50 dark:bg-amber-950/50 border border-amber-200 dark:border-amber-800 px-2 py-0.5 text-[10px] font-semibold text-amber-700 dark:text-amber-300 shrink-0">
								Currently: {s.brand_name}
							</span>
						{/if}
					</label>
				{/each}
			{/if}
		</div>
	{/if}
</div>
