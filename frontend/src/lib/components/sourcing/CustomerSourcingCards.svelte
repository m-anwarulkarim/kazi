<script lang="ts">
	import { api } from '$lib/api';
	import { cart } from '$lib/stores/cart.svelte';
	import { country } from '$lib/stores/country.svelte';
	import { toast } from 'svelte-sonner';
	import { ShieldCheck, Clock, Sparkles, ShoppingBag, Loader2, Package, Plus, Minus } from 'lucide-svelte';

	interface CustomerSourcingCard {
		candidate_key: string;
		title: string;
		brand?: string;
		image_url?: string;
		in_stock: boolean;
		badge: string;
		eta_label: string;
		total_price_minor: number;
		currency: string;
		advance_pct: number;
		advance_required_minor: number;
		balance_on_delivery_minor: number;
	}

	let {
		query = '',
		countryCode = '',
		compact = false,
		refreshKey = 0,
		onStateChange
	}: {
		query: string;
		countryCode?: string;
		compact?: boolean;
		refreshKey?: number;
		onStateChange?: (state: { loading: boolean; count: number }) => void;
	} = $props();

	function proxyImageSrc(rawUrl?: string, key?: string): string {
		if (rawUrl && rawUrl.startsWith('/api/')) return rawUrl;
		if (key && rawUrl) return `/api/v1/sourcing/image?key=${encodeURIComponent(key)}`;
		return rawUrl || '';
	}

	let loading = $state(false);
	let enabled = $state(false);
	let items = $state<CustomerSourcingCard[]>([]);
	let visibleCount = $state(4);
	let lastQueryKey = $state('');
	let timer: ReturnType<typeof setTimeout> | null = null;
	let reqSeq = 0;

	function fmtMoney(minor: number, cur?: string): string {
		const code = (cur || country.current?.currency_code || 'BDT').toUpperCase();
		const sym = code === 'GBP' ? '£' : code === 'USD' ? '$' : code === 'EUR' ? '€' : '৳';
		return `${sym}${(minor / 100).toLocaleString(undefined, { minimumFractionDigits: 0, maximumFractionDigits: 2 })}`;
	}

	function sourcingQty(candidateKey: string): number {
		return cart.sourcingItems.find((s) => s.candidate_key === candidateKey)?.quantity ?? 0;
	}

	function handleAddSourcing(item: CustomerSourcingCard) {
		cart.addSourcingItem(item, 1);
		const shortTitle = item.title.length > 44 ? `${item.title.slice(0, 42).trim()}…` : item.title;
		toast.success(`Added "${shortTitle}" to cart`);
	}

	$effect(() => {
		const q = query.trim();
		const cc = (countryCode || country.code || 'BD').toUpperCase();
		const rk = refreshKey;
		if (timer) clearTimeout(timer);
		if (q.length < 2) {
			items = [];
			visibleCount = 4;
			loading = false;
			lastQueryKey = '';
			onStateChange?.({ loading: false, count: 0 });
			return;
		}
		const key = `${cc}:${q.toLowerCase()}:${rk}`;
		if (key === lastQueryKey) return;

		onStateChange?.({ loading: true, count: items.length });
		timer = setTimeout(async () => {
			lastQueryKey = key;
			visibleCount = 4;
			const seq = ++reqSeq;
			loading = true;
			onStateChange?.({ loading: true, count: 0 });
			try {
				const res = await api.post<{ enabled: boolean; items: CustomerSourcingCard[] }>('/sourcing/search', {
					query: q,
					country_code: cc,
					max_results: compact ? 8 : 16
				});
				if (seq !== reqSeq) return;
				if (res.success && res.data) {
					enabled = Boolean(res.data.enabled);
					items = Array.isArray(res.data.items) ? res.data.items : [];
					if (items.length === 0) lastQueryKey = '';
				} else {
					enabled = false;
					items = [];
					lastQueryKey = '';
				}
			} catch {
				if (seq === reqSeq) {
					enabled = false;
					items = [];
					lastQueryKey = '';
				}
			} finally {
				if (seq === reqSeq) {
					loading = false;
					onStateChange?.({ loading: false, count: items.length });
				}
			}
		}, 450);

		return () => {
			if (timer) clearTimeout(timer);
		};
	});
</script>

{#if loading}
	<div class="{compact ? 'p-4' : 'mt-6'} space-y-3">
		<div class="flex items-center gap-2 text-xs font-semibold text-slate-500 dark:text-slate-400">
			<Loader2 class="h-4 w-4 animate-spin text-[#00EB79]" />
			<span>Searching verified partners &amp; comparing prices...</span>
		</div>
		<div class="grid grid-cols-1 {compact ? 'sm:grid-cols-2' : 'sm:grid-cols-2 lg:grid-cols-4'} gap-3">
			{#each [0, 1, 2, 3] as _}
				<div class="animate-pulse rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-3.5 space-y-3">
					<div class="flex gap-3">
						<div class="h-16 w-16 shrink-0 rounded-xl bg-slate-200 dark:bg-slate-800"></div>
						<div class="flex-1 space-y-2 py-1">
							<div class="h-3 w-20 rounded bg-slate-200 dark:bg-slate-800"></div>
							<div class="h-3.5 w-full rounded bg-slate-200 dark:bg-slate-800"></div>
							<div class="h-3 w-2/3 rounded bg-slate-200 dark:bg-slate-800"></div>
						</div>
					</div>
					<div class="flex items-center justify-between pt-2 border-t border-slate-100 dark:border-slate-800">
						<div class="h-4 w-16 rounded bg-slate-200 dark:bg-slate-800"></div>
						<div class="h-8 w-24 rounded-xl bg-slate-200 dark:bg-slate-800"></div>
					</div>
				</div>
			{/each}
		</div>
	</div>
{:else if enabled && items.length > 0}
	<section class="{compact ? 'p-4' : 'mt-6'} space-y-3">
		<div class="flex flex-wrap items-center justify-between gap-2">
			<div class="flex items-center gap-2">
				<span class="inline-flex h-7 w-7 items-center justify-center rounded-xl bg-emerald-500/15 text-emerald-600 dark:text-[#00EB79]">
					<Sparkles class="h-4 w-4" />
				</span>
				<div>
					<h3 class="text-sm font-black text-slate-900 dark:text-white">KAZI Verified Sourcing</h3>
					<p class="text-[11px] text-slate-500 dark:text-slate-400">
						All-inclusive landed price — Sourced &amp; Delivered by KAZI
					</p>
				</div>
			</div>
			<span class="inline-flex items-center gap-1 rounded-full border border-emerald-200 dark:border-emerald-800/60 bg-emerald-50 dark:bg-emerald-950/50 px-2.5 py-0.5 text-[10px] font-bold text-emerald-700 dark:text-emerald-300">
				<ShieldCheck class="h-3 w-3" />
				Verified Sourcing
			</span>
		</div>

		<div class="grid grid-cols-1 {compact ? 'sm:grid-cols-2' : 'sm:grid-cols-2 lg:grid-cols-4'} gap-3">
			{#each items.slice(0, visibleCount) as item, idx (item.candidate_key)}
				{@const isBestPrice = idx === 0 || item.badge === 'Best Price'}
				{@const qty = sourcingQty(item.candidate_key)}
				<div class="flex flex-col justify-between gap-3 rounded-2xl border {isBestPrice ? 'border-emerald-400/70 dark:border-emerald-500/60 ring-1 ring-emerald-400/20' : 'border-slate-200 dark:border-slate-800'} bg-white dark:bg-slate-900 p-3.5 shadow-2xs hover:border-[#00EB79]/50 transition-all">
					<div class="flex gap-3">
						{#if item.image_url}
							<img
								src={proxyImageSrc(item.image_url, item.candidate_key)}
								alt={item.title}
								class="h-16 w-16 shrink-0 rounded-xl border border-slate-200 dark:border-slate-700 object-cover bg-slate-50"
							/>
						{:else}
							<div class="flex h-16 w-16 shrink-0 items-center justify-center rounded-xl border border-dashed border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-300">
								<Package class="h-6 w-6" />
							</div>
						{/if}
						<div class="min-w-0 flex-1 space-y-1">
							<div class="flex flex-wrap items-center gap-1">
								<span class="inline-flex items-center gap-0.5 rounded-md px-1.5 py-0.5 text-[9px] font-bold {isBestPrice ? 'bg-emerald-600 text-white' : 'bg-emerald-50 dark:bg-emerald-950/50 text-emerald-700 dark:text-emerald-300'}">
									<ShieldCheck class="h-2.5 w-2.5" />
									{isBestPrice ? 'Best Price' : item.badge || 'Verified Sourcing'}
								</span>
								<span class="inline-flex items-center gap-0.5 rounded-md bg-slate-100 dark:bg-slate-800 px-1.5 py-0.5 text-[9px] font-bold text-slate-600 dark:text-slate-300">
									<Clock class="h-2.5 w-2.5" />
									{item.eta_label}
								</span>
							</div>
							<h4 class="text-xs font-bold text-slate-900 dark:text-white line-clamp-2">{item.title}</h4>
							{#if item.brand}
								<p class="text-[10px] text-slate-500 dark:text-slate-400 truncate">{item.brand}</p>
							{/if}
						</div>
					</div>

					<div class="flex items-end justify-between gap-2 pt-2 border-t border-slate-100 dark:border-slate-800">
						<div>
							<div class="text-sm font-black text-slate-900 dark:text-white font-mono">
								{fmtMoney(item.total_price_minor, item.currency)}
							</div>
							{#if item.advance_pct > 0}
								<div class="text-[10px] font-semibold text-emerald-700 dark:text-emerald-400">
									{item.advance_pct}% advance ({fmtMoney(item.advance_required_minor, item.currency)})
								</div>
							{/if}
						</div>
						{#if qty > 0}
							<div class="inline-flex items-center gap-1 rounded-xl border border-emerald-400/60 bg-emerald-50 dark:bg-emerald-950/60 p-0.5 shrink-0">
								<button
									type="button"
									onclick={() => cart.updateSourcingQuantity(item.candidate_key, qty - 1)}
									aria-label="Decrease quantity"
									class="h-7 w-7 rounded-lg bg-white dark:bg-slate-900 text-slate-700 dark:text-slate-200 flex items-center justify-center hover:bg-slate-100 cursor-pointer"
								>
									<Minus class="h-3.5 w-3.5" />
								</button>
								<span class="w-6 text-center text-xs font-black font-mono text-emerald-800 dark:text-emerald-200">{qty}</span>
								<button
									type="button"
									onclick={() => cart.updateSourcingQuantity(item.candidate_key, qty + 1)}
									aria-label="Increase quantity"
									class="h-7 w-7 rounded-lg bg-white dark:bg-slate-900 text-slate-700 dark:text-slate-200 flex items-center justify-center hover:bg-slate-100 cursor-pointer"
								>
									<Plus class="h-3.5 w-3.5" />
								</button>
							</div>
						{:else}
							<button
								type="button"
								onclick={() => handleAddSourcing(item)}
								class="inline-flex items-center gap-1 rounded-xl bg-[#00EB79] hover:bg-[#00d66c] px-3 py-1.5 text-[11px] font-black text-[#04110D] shadow-xs transition-colors cursor-pointer shrink-0"
							>
								<ShoppingBag class="h-3.5 w-3.5" />
								<span>Add to Cart</span>
							</button>
						{/if}
					</div>
				</div>
			{/each}
		</div>

		{#if items.length > visibleCount}
			<div class="flex justify-center pt-1">
				<button
					type="button"
					onclick={() => (visibleCount += 4)}
					class="inline-flex items-center gap-1.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 px-4 py-2 text-xs font-bold text-slate-700 dark:text-slate-200 hover:border-emerald-400 hover:text-emerald-700 dark:hover:text-emerald-300 shadow-2xs transition-colors cursor-pointer"
				>
					Load More ({items.length - visibleCount} more options)
				</button>
			</div>
		{/if}
	</section>
{/if}
