<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { api, ApiError } from '$lib/api';
	import { formatPrice } from '$lib/i18n/index.svelte.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import * as Select from '$lib/components/ui/select/index.js';
	import SupplierProductDetailDrawer from './_components/SupplierProductDetailDrawer.svelte';
	import { toast } from 'svelte-sonner';
	import {
		ArrowLeft,
		Globe2,
		Search,
		Package,
		Plus,
		CheckCircle2,
		ExternalLink,
		Loader2,
		RefreshCw,
		Store,
		Layers,
		AlertTriangle,
		Eye,
		Images
	} from 'lucide-svelte';

	interface BrowsedItem {
		title: string;
		description: string;
		price_minor: number;
		currency: string;
		image_url: string;
		image_urls?: string[];
		specs?: string[];
		product_url: string;
		sku: string;
		brand: string;
		in_stock: boolean;
	}

	interface SupplierInfo {
		id: string;
		domain: string;
		display_name: string;
		country_code: string;
		status: string;
	}

	interface StoreOpt {
		id: string;
		business_name: string;
		country_code?: string;
	}

	const supplierId = $derived(page.params.id ?? '');

	let supplier = $state<SupplierInfo | null>(null);
	let strategy = $state('');
	let items = $state<BrowsedItem[]>([]);
	let currentPage = $state(1);
	let batchLimit = $state(10);
	let hasMore = $state(false);
	let searchQ = $state('');
	let loading = $state(true);
	let loadingMore = $state(false);

	// Save destination: Master Catalog vs Specific Store
	let destination = $state<'master' | 'store'>('master');
	let stores = $state<StoreOpt[]>([]);
	let selectedStoreId = $state('');

	// Per-card editable drafts & saved status
	let priceDrafts = $state<Record<string, string>>({});
	let titleDrafts = $state<Record<string, string>>({});
	let descDrafts = $state<Record<string, string>>({});
	let savingKey = $state<string | null>(null);
	let savedMap = $state<Record<string, { destination: string; id: string }>>({});
	let activeDetail = $state<{ item: BrowsedItem; idx: number; key: string } | null>(null);

	function itemKey(it: BrowsedItem, idx: number): string {
		return it.product_url || `${it.title}-${idx}`;
	}

	function strategyLabel(s: string): string {
		if (s === 'shopify_json') return 'Shopify Direct Feed (Free)';
		if (s === 'woocommerce_api') return 'WooCommerce Store API (Free)';
		if (s === 'searxng_discovery') return 'Web Discovery (Free)';
		return 'No Feed Detected';
	}

	async function loadStores() {
		try {
			const res = await api.get<any>('/admin/stores?limit=200');
			const list = Array.isArray(res.data?.stores)
				? res.data.stores
				: Array.isArray(res.data?.items)
					? res.data.items
					: Array.isArray(res.data)
						? res.data
						: [];
			stores = list.map((s: any) => ({
				id: String(s.id),
				business_name: String(s.business_name || s.name || 'Unnamed Store'),
				country_code: s.country_code || ''
			}));
			if (!selectedStoreId && stores.length > 0) {
				selectedStoreId = stores[0].id;
			}
		} catch {
			// non-blocking
		}
	}

	async function fetchPage(targetPage: number, append = false) {
		if (!supplierId) return;
		if (append) loadingMore = true;
		else loading = true;
		try {
			const params = new URLSearchParams({
				page: String(targetPage),
				limit: String(batchLimit)
			});
			if (searchQ.trim()) params.set('q', searchQ.trim());
			const res = await api.get<{
				supplier: SupplierInfo;
				strategy: string;
				page: number;
				has_more: boolean;
				items: BrowsedItem[];
			}>(`/admin/sourcing/suppliers/${supplierId}/products?${params.toString()}`);

			if (res.success && res.data) {
				supplier = res.data.supplier;
				strategy = res.data.strategy || '';
				hasMore = Boolean(res.data.has_more);
				currentPage = res.data.page || targetPage;
				const incoming = Array.isArray(res.data.items) ? res.data.items : [];
				const nextList = append ? [...items, ...incoming] : incoming;
				items = nextList;

				const nextPrices = { ...priceDrafts };
				const nextTitles = { ...titleDrafts };
				const nextDescs = { ...descDrafts };
				nextList.forEach((it, idx) => {
					const k = itemKey(it, idx);
					if (!(k in nextPrices)) nextPrices[k] = it.price_minor > 0 ? (it.price_minor / 100).toFixed(2) : '';
					if (!(k in nextTitles)) nextTitles[k] = it.title;
					if (!(k in nextDescs)) nextDescs[k] = it.description || '';
				});
				priceDrafts = nextPrices;
				titleDrafts = nextTitles;
				descDrafts = nextDescs;
			} else {
				toast.error(res.message || 'Could not load products from supplier');
			}
		} catch (err) {
			toast.error(err instanceof ApiError ? err.message : 'Could not load products');
		} finally {
			loading = false;
			loadingMore = false;
		}
	}

	async function saveProduct(it: BrowsedItem, idx: number) {
		const k = itemKey(it, idx);
		if (savingKey) return;
		if (destination === 'store' && !selectedStoreId) {
			toast.error('Please select a target store first');
			return;
		}
		const cleanTitle = (titleDrafts[k] ?? it.title).trim();
		if (!cleanTitle) {
			toast.error('Product title is required');
			return;
		}
		const majorVal = Number(priceDrafts[k] || '0');
		const priceMinor = Number.isFinite(majorVal) && majorVal > 0 ? Math.round(majorVal * 100) : it.price_minor;

		savingKey = k;
		try {
			const res = await api.post<{ id: string; destination: string }>('/admin/sourcing/suppliers/import-product', {
				destination,
				merchant_id: destination === 'store' ? selectedStoreId : '',
				title: cleanTitle,
				description: descDrafts[k] ?? it.description,
				price_minor: priceMinor,
				currency: it.currency || 'GBP',
				image_url: it.image_url,
				image_urls: it.image_urls ?? (it.image_url ? [it.image_url] : []),
				source_domain: supplier?.domain || '',
				source_url: it.product_url,
				sku: it.sku,
				brand: it.brand
			});
			if (res.success && res.data) {
				savedMap = { ...savedMap, [k]: { destination: res.data.destination, id: res.data.id } };
				toast.success(
					destination === 'master'
						? `"${cleanTitle}" saved to Master Catalog`
						: `"${cleanTitle}" saved to Store`
				);
			} else {
				toast.error(res.message || 'Could not save product');
			}
		} catch (err) {
			toast.error(err instanceof ApiError ? err.message : 'Could not save product');
		} finally {
			savingKey = null;
		}
	}

	onMount(() => {
		void loadStores();
		void fetchPage(1, false);
	});
</script>

<svelte:head>
	<title>{supplier?.domain || 'Supplier'} Product Browser | KAZI Admin</title>
</svelte:head>

<div class="mx-auto max-w-7xl space-y-5 pb-12">
	<!-- Header -->
	<div class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-4 sm:p-5 space-y-4 shadow-2xs">
		<div class="flex flex-wrap items-center justify-between gap-3">
			<div class="flex items-center gap-3 min-w-0">
				<a
					href="/admin/sourcing"
					class="inline-flex h-9 w-9 shrink-0 items-center justify-center rounded-xl border border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-800"
				>
					<ArrowLeft class="h-4 w-4" />
				</a>
				<div class="min-w-0">
					<div class="flex flex-wrap items-center gap-2">
						<Globe2 class="h-5 w-5 text-[#5B4DFF] shrink-0" />
						<h1 class="text-lg font-black text-slate-900 dark:text-white truncate">
							{supplier?.domain || 'Supplier Product Browser'}
						</h1>
						{#if supplier?.country_code}
							<Badge variant="outline" class="text-[10px] font-black">{supplier.country_code}</Badge>
						{/if}
						{#if strategy}
							<Badge class="bg-emerald-50 text-emerald-700 border border-emerald-200 dark:bg-emerald-950/60 dark:text-emerald-300 text-[10px]">
								{strategyLabel(strategy)}
							</Badge>
						{/if}
					</div>
					<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
						Browse live products 5–10 at a time and save your chosen items directly to Master Catalog or any Store (0 AI API cost).
					</p>
				</div>
			</div>

			<div class="flex items-center gap-1.5">
				<span class="text-[11px] font-bold text-slate-500">Per load:</span>
				{#each [5, 10, 20] as n}
					<button
						type="button"
						onclick={() => {
							batchLimit = n;
							void fetchPage(1, false);
						}}
						class="rounded-lg border px-2.5 py-1 text-xs font-bold cursor-pointer {batchLimit === n
							? 'border-[#5B4DFF] bg-[#5B4DFF] text-white'
							: 'border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-300'}"
					>
						{n}
					</button>
				{/each}
			</div>
		</div>

		<!-- Search & Save Destination Controls -->
		<div class="grid grid-cols-1 lg:grid-cols-12 gap-3 border-t border-slate-100 dark:border-slate-800 pt-3">
			<form
				onsubmit={(e) => {
					e.preventDefault();
					void fetchPage(1, false);
				}}
				class="lg:col-span-5 flex items-center gap-2"
			>
				<div class="relative flex-1">
					<Search class="h-4 w-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" />
					<Input bind:value={searchQ} placeholder="Optional keyword filter (e.g. seed, kettle)..." class="h-9 pl-9 text-xs" />
				</div>
				<Button type="submit" size="sm" disabled={loading} class="h-9 rounded-xl bg-[#5B4DFF] hover:bg-[#493CE8] text-white text-xs font-bold cursor-pointer">
					{#if loading}
						<Loader2 class="h-3.5 w-3.5 animate-spin" />
					{:else}
						Load
					{/if}
				</Button>
			</form>

			<div class="lg:col-span-7 flex flex-wrap items-center justify-end gap-2">
				<span class="text-[11px] font-extrabold uppercase tracking-wider text-slate-400">Save To:</span>
				<div class="inline-flex rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 p-0.5">
					<button
						type="button"
						onclick={() => (destination = 'master')}
						class="rounded-lg px-3 py-1.5 text-xs font-bold inline-flex items-center gap-1.5 cursor-pointer {destination === 'master'
							? 'bg-[#5B4DFF] text-white'
							: 'text-slate-600 dark:text-slate-300'}"
					>
						<Layers class="h-3.5 w-3.5" /> Master Catalog
					</button>
					<button
						type="button"
						onclick={() => (destination = 'store')}
						class="rounded-lg px-3 py-1.5 text-xs font-bold inline-flex items-center gap-1.5 cursor-pointer {destination === 'store'
							? 'bg-[#5B4DFF] text-white'
							: 'text-slate-600 dark:text-slate-300'}"
					>
						<Store class="h-3.5 w-3.5" /> Specific Store
					</button>
				</div>

				{#if destination === 'store'}
					<Select.Root type="single" value={selectedStoreId} onValueChange={(v) => (selectedStoreId = v)}>
						<Select.Trigger class="h-9 min-w-[200px] max-w-xs rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 px-3 text-xs font-semibold">
							{stores.find((s) => s.id === selectedStoreId)?.business_name || 'Select Store...'}
						</Select.Trigger>
						<Select.Content>
							{#each stores as st (st.id)}
								<Select.Item value={st.id} label={st.business_name}>{st.business_name}</Select.Item>
							{/each}
						</Select.Content>
					</Select.Root>
				{/if}
			</div>
		</div>
	</div>

	<!-- Product Grid -->
	{#if loading}
		<div class="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-12 text-center space-y-2">
			<Loader2 class="h-7 w-7 animate-spin text-[#5B4DFF] mx-auto" />
			<p class="text-sm font-bold text-slate-700 dark:text-slate-200">Fetching live products from {supplier?.domain || 'supplier'}...</p>
		</div>
	{:else if items.length === 0}
		<div class="rounded-2xl border border-dashed border-amber-300 dark:border-amber-800 bg-amber-50/40 dark:bg-amber-950/20 p-10 text-center space-y-2">
			<AlertTriangle class="h-7 w-7 text-amber-600 mx-auto" />
			<p class="text-sm font-black text-slate-900 dark:text-white">No products returned for this page/filter</p>
			<p class="text-xs text-slate-600 dark:text-slate-400 max-w-md mx-auto">
				Try typing a product keyword in the filter box above (e.g. a category or item name) or check whether the website blocks automated product feeds.
			</p>
		</div>
	{:else}
		<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-4">
			{#each items as it, idx (itemKey(it, idx))}
				{@const k = itemKey(it, idx)}
				{@const saved = savedMap[k]}
				<div class="flex flex-col rounded-2xl border border-slate-200/90 dark:border-slate-800 bg-white dark:bg-slate-900 overflow-hidden shadow-2xs">
					<div class="relative aspect-[4/3] bg-slate-100 dark:bg-slate-950 flex items-center justify-center overflow-hidden">
						<button
							type="button"
							onclick={() => (activeDetail = { item: it, idx, key: k })}
							class="h-full w-full flex items-center justify-center cursor-pointer"
							title="View full product details & all images"
						>
							{#if it.image_url}
								<img src={it.image_url} alt={it.title} class="h-full w-full object-contain p-2" loading="lazy" />
							{:else}
								<Package class="h-10 w-10 text-slate-300 dark:text-slate-700" />
							{/if}
						</button>
						<Badge class="absolute top-2 left-2 text-[10px] {it.in_stock ? 'bg-emerald-600 text-white' : 'bg-slate-600 text-white'}">
							{it.in_stock ? 'In Stock' : 'Out of Stock'}
						</Badge>
						{#if (it.image_urls?.length ?? 0) > 1}
							<Badge class="absolute bottom-2 left-2 text-[10px] bg-slate-900/80 text-white gap-1">
								<Images class="h-3 w-3" /> {it.image_urls?.length} photos
							</Badge>
						{/if}
						{#if it.product_url}
							<a
								href={it.product_url}
								target="_blank"
								rel="noopener noreferrer"
								title="Open original page"
								class="absolute top-2 right-2 inline-flex h-7 w-7 items-center justify-center rounded-lg bg-white/90 dark:bg-slate-900/90 text-slate-600 hover:text-[#5B4DFF] shadow-xs"
							>
								<ExternalLink class="h-3.5 w-3.5" />
							</a>
						{/if}
					</div>

					<div class="flex flex-1 flex-col p-3.5 space-y-2.5">
						<Input
							value={titleDrafts[k] ?? it.title}
							oninput={(e) => (titleDrafts = { ...titleDrafts, [k]: (e.currentTarget as HTMLInputElement).value })}
							class="h-8 text-xs font-bold"
						/>
						{#if it.description}
							<p class="text-[11px] text-slate-500 dark:text-slate-400 line-clamp-2">{it.description}</p>
						{/if}

						<div class="flex items-center gap-2 pt-1 mt-auto">
							<div class="flex items-center gap-1 flex-1">
								<span class="text-[11px] font-black text-slate-500">{it.currency}</span>
								<Input
									type="number"
									step="0.01"
									min="0"
									value={priceDrafts[k] ?? ''}
									oninput={(e) => (priceDrafts = { ...priceDrafts, [k]: (e.currentTarget as HTMLInputElement).value })}
									placeholder="Price"
									class="h-8 text-xs font-bold"
								/>
							</div>

							<Button
								type="button"
								size="sm"
								variant="outline"
								onclick={() => (activeDetail = { item: it, idx, key: k })}
								title="View all photos & details"
								class="h-8 px-2 rounded-xl text-xs font-bold gap-1 shrink-0 cursor-pointer"
							>
								<Eye class="h-3.5 w-3.5" />
							</Button>

							{#if saved}
								<Badge class="bg-emerald-50 text-emerald-700 border border-emerald-200 dark:bg-emerald-950/60 dark:text-emerald-300 h-8 px-2.5 text-xs font-bold gap-1">
									<CheckCircle2 class="h-3.5 w-3.5" /> Saved
								</Badge>
							{:else}
								<Button
									type="button"
									size="sm"
									disabled={savingKey === k}
									onclick={() => saveProduct(it, idx)}
									class="h-8 rounded-xl bg-[#5B4DFF] hover:bg-[#493CE8] text-white text-xs font-bold gap-1 shrink-0 cursor-pointer"
								>
									{#if savingKey === k}
										<Loader2 class="h-3.5 w-3.5 animate-spin" />
									{:else}
										<Plus class="h-3.5 w-3.5" /> Save
									{/if}
								</Button>
							{/if}
						</div>
					</div>
				</div>
			{/each}
		</div>

		{#if hasMore}
			<div class="flex justify-center pt-2">
				<Button
					type="button"
					variant="outline"
					disabled={loadingMore}
					onclick={() => fetchPage(currentPage + 1, true)}
					class="h-10 px-6 rounded-xl text-xs font-bold gap-2 cursor-pointer"
				>
					{#if loadingMore}
						<Loader2 class="h-4 w-4 animate-spin" /> Loading...
					{:else}
						<RefreshCw class="h-4 w-4" /> Load Next {batchLimit} Products
					{/if}
				</Button>
			</div>
		{/if}
	{/if}
</div>

<SupplierProductDetailDrawer
	item={activeDetail?.item ?? null}
	titleValue={activeDetail ? (titleDrafts[activeDetail.key] ?? activeDetail.item.title) : ''}
	priceValue={activeDetail ? (priceDrafts[activeDetail.key] ?? '') : ''}
	descValue={activeDetail ? (descDrafts[activeDetail.key] ?? activeDetail.item.description ?? '') : ''}
	saving={Boolean(activeDetail && savingKey === activeDetail.key)}
	saved={Boolean(activeDetail && savedMap[activeDetail.key])}
	destinationLabel={destination === 'master'
		? 'Master Catalog'
		: (stores.find((s) => s.id === selectedStoreId)?.business_name || 'Selected Store')}
	onTitleChange={(v) => {
		if (activeDetail) titleDrafts = { ...titleDrafts, [activeDetail.key]: v };
	}}
	onPriceChange={(v) => {
		if (activeDetail) priceDrafts = { ...priceDrafts, [activeDetail.key]: v };
	}}
	onDescChange={(v) => {
		if (activeDetail) descDrafts = { ...descDrafts, [activeDetail.key]: v };
	}}
	onSave={() => {
		if (activeDetail) void saveProduct(activeDetail.item, activeDetail.idx);
	}}
	onClose={() => (activeDetail = null)}
/>
