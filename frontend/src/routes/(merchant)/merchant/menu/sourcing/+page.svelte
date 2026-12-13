<script lang="ts">
	import { onMount } from 'svelte';
	import { api, ApiError } from '$lib/api';
	import { country } from '$lib/stores/country.svelte';
	import { fetchMenu, fetchMerchantId, UNCATEGORIZED_ID, type MenuCategory } from '../../_lib/menu';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { toast } from 'svelte-sonner';
	import {
		ArrowLeft,
		Globe2,
		Search,
		RefreshCw,
		Plus,
		CheckCircle2,
		AlertTriangle,
		ExternalLink,
		Package
	} from 'lucide-svelte';

	interface MerchantCandidate {
		tier: number;
		source_domain: string;
		source_url: string;
		title: string;
		brand?: string;
		image_url?: string;
		in_stock: boolean;
		confidence_score: number;
		source_cost_minor: number;
		suggested_price_minor: number;
		max_allowed_price_minor: number;
		currency: string;
	}

	let query = $state('');
	let searching = $state(false);
	let disabledReason = $state('');
	let maxMarkupPct = $state<number>(25);
	let approvalMode = $state<'auto_approve' | 'admin_review'>('admin_review');
	let currencyCode = $state('BDT');
	let searchError = $state('');
	let candidates = $state<MerchantCandidate[]>([]);
	let categories = $state<MenuCategory[]>([]);
	let importingUrl = $state<string | null>(null);
	let importedUrls = $state<Record<string, string>>({});

	// Per-card editable selling price (major units) and category
	let priceDrafts = $state<Record<string, number>>({});
	let categoryDrafts = $state<Record<string, string>>({});

	function fmtMinor(minor: number, cur?: string): string {
		const code = (cur || currencyCode || country.current?.currency_code || 'BDT').toUpperCase();
		const sym = code === 'GBP' ? '£' : code === 'USD' ? '$' : code === 'EUR' ? '€' : '৳';
		return `${sym}${(minor / 100).toFixed(2)}`;
	}

	function calcMarkupPct(srcMinor: number, sellMajor: number): number {
		const sellMinor = Math.round((Number(sellMajor) || 0) * 100);
		if (srcMinor <= 0 || sellMinor <= srcMinor) return 0;
		return ((sellMinor - srcMinor) / srcMinor) * 100;
	}

	onMount(async () => {
		try {
			const mid = await fetchMerchantId();
			if (mid) {
				const menu = await fetchMenu(mid);
				categories = (menu ?? []).filter((c) => c.id !== UNCATEGORIZED_ID);
			}
		} catch {
			// non-blocking
		}
	});

	async function handleSearch(e?: SubmitEvent) {
		e?.preventDefault();
		if (searching) return;
		if (query.trim().length < 2) {
			toast.error('Enter at least 2 characters to search external products');
			return;
		}
		searching = true;
		disabledReason = '';
		let searchErr = '';
		try {
			const res = await api.post<{
				normalized_query: string;
				currency: string;
				max_markup_pct: number;
				approval_mode: 'auto_approve' | 'admin_review';
				items: MerchantCandidate[];
			}>('/merchant/sourcing/search', {
				query: query.trim()
			});
			if (res.success && res.data) {
				maxMarkupPct = res.data.max_markup_pct ?? 25;
				approvalMode = res.data.approval_mode || 'admin_review';
				currencyCode = res.data.currency || 'BDT';
				candidates = Array.isArray(res.data.items) ? res.data.items : [];
				const nextPrices: Record<string, number> = {};
				const nextCats: Record<string, string> = {};
				for (const item of candidates) {
					const k = item.source_url || item.title;
					nextPrices[k] = Number((item.suggested_price_minor / 100).toFixed(2));
					nextCats[k] = categories[0]?.id || '';
				}
				priceDrafts = nextPrices;
				categoryDrafts = nextCats;
			} else {
				searchErr = res.message || 'Search failed';
				toast.error(searchErr);
			}
		} catch (err) {
			if (err instanceof ApiError && err.status === 403) {
				disabledReason = err.message;
				candidates = [];
			} else {
				searchErr = err instanceof ApiError ? err.message : 'External search failed';
				toast.error(searchErr);
			}
		} finally {
			searchError = searchErr;
			searching = false;
		}
	}

	async function handleImport(item: MerchantCandidate) {
		const key = item.source_url || item.title;
		if (importingUrl) return;
		const sellMajor = Number(priceDrafts[key] ?? item.suggested_price_minor / 100);
		if (!Number.isFinite(sellMajor) || sellMajor <= 0) {
			toast.error('Enter a valid selling price');
			return;
		}
		const markup = calcMarkupPct(item.source_cost_minor, sellMajor);
		if (markup > maxMarkupPct + 0.01) {
			toast.error(`Markup (${markup.toFixed(1)}%) exceeds the maximum allowed ${maxMarkupPct}%`);
			return;
		}
		importingUrl = key;
		try {
			const res = await api.post<{ product_id: string; approval_status: string }>('/merchant/sourcing/import', {
				title: item.title,
				brand: item.brand || '',
				image_url: item.image_url || '',
				category_id: categoryDrafts[key] || '',
				source_url: item.source_url,
				source_domain: item.source_domain,
				source_cost_minor: item.source_cost_minor,
				selling_price_minor: Math.round(sellMajor * 100),
				currency: item.currency,
				source_tier: item.tier
			});
			if (res.success && res.data) {
				importedUrls = { ...importedUrls, [key]: res.data.approval_status };
				toast.success(res.message || 'Product added to your store');
			} else {
				toast.error(res.message || 'Failed to import product');
			}
		} catch (err) {
			toast.error(err instanceof ApiError ? err.message : 'Failed to import product');
		} finally {
			importingUrl = null;
		}
	}
</script>

<svelte:head>
	<title>Source External Products | KAZI Merchant</title>
</svelte:head>

<div class="mx-auto max-w-6xl space-y-5 pb-12 overflow-x-hidden">
	<div class="flex flex-col gap-3 rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-4 sm:p-5 shadow-2xs">
		<div class="flex flex-wrap items-center justify-between gap-3">
			<div class="flex items-center gap-3 min-w-0">
				<a
					href="/merchant/menu"
					class="inline-flex h-9 w-9 shrink-0 items-center justify-center rounded-xl border border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-300 hover:bg-slate-50 dark:hover:bg-slate-800"
				>
					<ArrowLeft class="h-4 w-4" />
				</a>
				<div class="min-w-0">
					<h1 class="text-lg font-black text-slate-900 dark:text-white flex items-center gap-2">
						<Globe2 class="h-5 w-5 text-[#5B4DFF] shrink-0" />
						<span class="truncate">Source External Products</span>
					</h1>
					<p class="text-xs text-slate-500 dark:text-slate-400">
						Search verified external suppliers and add products directly to your store catalog.
					</p>
				</div>
			</div>

			<div class="flex flex-wrap items-center gap-2 text-[11px] font-bold">
				<Badge variant="outline">Max Markup: {maxMarkupPct}%</Badge>
				<Badge class="bg-indigo-50 text-indigo-700 border border-indigo-200 dark:bg-indigo-950/60 dark:text-indigo-300">
					{approvalMode === 'auto_approve' ? 'Auto-Publish' : 'Admin Review Required'}
				</Badge>
			</div>
		</div>

		<form onsubmit={handleSearch} class="flex flex-col gap-2 sm:flex-row pt-1">
			<div class="relative flex-1 min-w-0">
				<Search class="h-4 w-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" />
				<Input
					bind:value={query}
					placeholder="Search external products (e.g. 'Sony WH-1000XM5', 'Nescafe Gold 200g')..."
					class="pl-9 h-10"
				/>
			</div>
			<Button
				type="submit"
				disabled={searching}
				class="h-10 px-5 rounded-xl bg-[#5B4DFF] hover:bg-[#493CE8] text-white text-xs font-bold gap-1.5 shrink-0 cursor-pointer"
			>
				{#if searching}
					<RefreshCw class="h-4 w-4 animate-spin" />
					<span>Searching...</span>
				{:else}
					<Search class="h-4 w-4" />
					<span>Search Suppliers</span>
				{/if}
			</Button>
		</form>
	</div>

	{#if disabledReason}
		<div class="flex items-start gap-3 rounded-2xl border border-amber-300 bg-amber-50 dark:border-amber-800/60 dark:bg-amber-950/30 p-4 text-xs text-amber-900 dark:text-amber-200">
			<AlertTriangle class="h-5 w-5 text-amber-600 shrink-0 mt-0.5" />
			<div>
				<p class="font-black">External Product Sourcing Disabled</p>
				<p class="mt-0.5">{disabledReason}</p>
			</div>
		</div>
	{:else if searchError}
		<div class="flex items-start gap-3 rounded-2xl border border-rose-300 bg-rose-50 dark:border-rose-800/60 dark:bg-rose-950/30 p-4 text-xs text-rose-900 dark:text-rose-200" role="alert">
			<AlertTriangle class="h-5 w-5 text-rose-600 shrink-0 mt-0.5" />
			<div>
				<p class="font-black">External Product Search Failed</p>
				<p class="mt-0.5">{searchError}</p>
			</div>
		</div>
	{/if}

	<div class="grid grid-cols-1 gap-4 lg:grid-cols-2">
		{#each candidates as item (item.source_url || item.title)}
			{@const key = item.source_url || item.title}
			{@const sellMajor = priceDrafts[key] ?? Number((item.suggested_price_minor / 100).toFixed(2))}
			{@const markup = calcMarkupPct(item.source_cost_minor, sellMajor)}
			{@const overCap = markup > maxMarkupPct + 0.01}
			{@const importedState = importedUrls[key]}
			<div class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-4 space-y-3.5 shadow-2xs">
				<div class="flex gap-3">
					{#if item.image_url}
						<img
							src={item.image_url}
							alt={item.title}
							class="h-16 w-16 shrink-0 rounded-xl border border-slate-200 dark:border-slate-700 object-cover bg-slate-50"
						/>
					{:else}
						<div class="flex h-16 w-16 shrink-0 items-center justify-center rounded-xl border border-dashed border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-300">
							<Package class="h-6 w-6" />
						</div>
					{/if}
					<div class="min-w-0 flex-1 space-y-1">
						<div class="flex flex-wrap items-center gap-1.5">
							<Badge variant="outline" class="text-[10px] font-bold">TIER {item.tier}</Badge>
							<Badge variant="outline" class="text-[10px] font-mono">{item.source_domain}</Badge>
							<Badge variant="outline" class="text-[10px] font-bold">Match {item.confidence_score}%</Badge>
						</div>
						<h3 class="text-xs font-black text-slate-900 dark:text-white line-clamp-2">{item.title}</h3>
						{#if item.brand}
							<p class="text-[11px] text-slate-500">{item.brand}</p>
						{/if}
					</div>
				</div>

				<div class="grid grid-cols-1 sm:grid-cols-3 gap-2.5 rounded-xl bg-slate-50 dark:bg-slate-950/70 border border-slate-100 dark:border-slate-800 p-3 text-xs">
					<div>
						<span class="block text-[10px] font-bold text-slate-400">Source Cost</span>
						<span class="font-mono font-black text-slate-900 dark:text-white">
							{fmtMinor(item.source_cost_minor, item.currency)}
						</span>
						<span class="block text-[10px] text-slate-400">
							Max: {fmtMinor(item.max_allowed_price_minor, item.currency)}
						</span>
					</div>
					<div>
						<label for={`price-${key}`} class="block text-[10px] font-bold text-slate-500">Your Selling Price</label>
						<Input
							id={`price-${key}`}
							type="number"
							min="0"
							step="1"
							bind:value={priceDrafts[key]}
							class="h-8 text-xs font-mono mt-0.5 {overCap ? 'border-rose-500 ring-1 ring-rose-500/30' : ''}"
						/>
						<span class="block text-[10px] font-bold mt-0.5 {overCap ? 'text-rose-600' : 'text-emerald-600'}">
							Markup: {markup.toFixed(1)}% {overCap ? `(max ${maxMarkupPct}%)` : ''}
						</span>
					</div>
					<div>
						<label for={`cat-${key}`} class="block text-[10px] font-bold text-slate-500">Store Category</label>
						<select
							id={`cat-${key}`}
							bind:value={categoryDrafts[key]}
							class="h-8 w-full mt-0.5 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 px-2 text-xs font-semibold text-slate-800 dark:text-slate-100"
						>
							<option value="">Uncategorized</option>
							{#each categories as c (c.id)}
								<option value={c.id}>{c.name}</option>
							{/each}
						</select>
					</div>
				</div>

				<div class="flex flex-wrap items-center justify-between gap-2">
					{#if item.source_url}
						<a
							href={item.source_url}
							target="_blank"
							rel="noopener noreferrer"
							class="inline-flex items-center gap-1 text-[11px] font-bold text-[#5B4DFF] hover:underline"
						>
							<ExternalLink class="h-3 w-3" />
							<span>View Source</span>
						</a>
					{:else}
						<span></span>
					{/if}

					{#if importedState}
						<Badge class="bg-emerald-50 text-emerald-700 border border-emerald-200 text-[11px] font-bold gap-1">
							<CheckCircle2 class="h-3.5 w-3.5" />
							{importedState === 'approved' ? 'Published to Store' : 'Submitted for Admin Review'}
						</Badge>
					{:else}
						<Button
							type="button"
							size="sm"
							disabled={overCap || importingUrl === key}
							onclick={() => handleImport(item)}
							class="h-8 rounded-xl bg-[#5B4DFF] hover:bg-[#493CE8] text-white text-xs font-bold gap-1 cursor-pointer"
						>
							<Plus class="h-3.5 w-3.5" />
							<span>{importingUrl === key ? 'Adding...' : 'Add to My Store'}</span>
						</Button>
					{/if}
				</div>
			</div>
		{/each}
	</div>
</div>
