<script lang="ts">
	import { api } from '$lib/api';
	import { cart } from '$lib/stores/cart.svelte';
	import { country } from '$lib/stores/country.svelte';
	import { formatPrice } from '$lib/i18n/index.svelte.js';
	import { toast } from 'svelte-sonner';
	import { ShieldCheck, Clock, Sparkles, ShoppingBag, Loader2, Package, Plus, Minus, Globe2, Truck, AlertTriangle, Eye } from 'lucide-svelte';
	import SourcingProductDetailDrawer from './SourcingProductDetailDrawer.svelte';

	interface CustomerSourcingCard {
		candidate_key: string;
		title: string;
		brand?: string;
		image_url?: string;
		in_stock: boolean;
		badge: string;
		eta_label: string;
		item_price_minor?: number;
		delivery_charge_minor?: number;
		delivery_price_unconfirmed?: boolean;
		origin_country?: string;
		delivery_method?: string;
		total_price_minor: number;
		currency: string;
		advance_pct: number;
		advance_mode?: 'full_payment' | 'advance' | 'admin_quote';
		requires_admin_quote?: boolean;
		gap_sharing_applied?: boolean;
		gap_discount_minor?: number;
		advance_required_minor: number;
		balance_on_delivery_minor: number;
	}

	let {
		query = '',
		countryCode = '',
		compact = false,
		refreshKey = 0,
		extraItems = [],
		onStateChange
	}: {
		query: string;
		countryCode?: string;
		compact?: boolean;
		refreshKey?: number;
		extraItems?: CustomerSourcingCard[];
		onStateChange?: (state: { loading: boolean; count: number }) => void;
	} = $props();

	function proxyImageSrc(rawUrl?: string, key?: string): string {
		if (rawUrl && rawUrl.startsWith('/api/')) return rawUrl;
		if (key && rawUrl) return `/api/v1/sourcing/image?key=${encodeURIComponent(key)}`;
		return rawUrl || '';
	}

	let loading = $state(false);
	let enabled = $state(false);
	let deliveryUnavailable = $state(false);
	let undeliverableCount = $state(0);
	let items = $state<CustomerSourcingCard[]>([]);
	const displayItems = $derived.by(() => {
		if (!extraItems.length) return items;
		const seen = new Set(items.map((x) => x.candidate_key || x.title.toLowerCase()));
		return [...items, ...extraItems.filter((x) => !seen.has(x.candidate_key || x.title.toLowerCase()))];
	});
	let selectedItem = $state<CustomerSourcingCard | null>(null);
	let visibleCount = $state(4);
	let lastQueryKey = $state('');
	let timer: ReturnType<typeof setTimeout> | null = null;
	let reqSeq = 0;

	function fmtMoney(minor: number, cur?: string): string {
		return formatPrice(minor / 100, cur || country.current?.currency_code || 'BDT');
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
			deliveryUnavailable = false;
			undeliverableCount = 0;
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
			deliveryUnavailable = false;
			undeliverableCount = 0;
			onStateChange?.({ loading: true, count: 0 });
			try {
				const res = await api.post<{
					enabled: boolean;
					delivery_unavailable?: boolean;
					undeliverable_count?: number;
					items: CustomerSourcingCard[];
				}>('/sourcing/search', {
					query: q,
					country_code: cc,
					max_results: compact ? 8 : 16
				});
				if (seq !== reqSeq) return;
				if (res.success && res.data) {
					enabled = Boolean(res.data.enabled);
					deliveryUnavailable = Boolean(res.data.delivery_unavailable);
					undeliverableCount = Number(res.data.undeliverable_count ?? 0);
					items = Array.isArray(res.data.items) ? res.data.items : [];
					if (items.length === 0 && !deliveryUnavailable) lastQueryKey = '';
				} else {
					enabled = false;
					deliveryUnavailable = false;
					undeliverableCount = 0;
					items = [];
					lastQueryKey = '';
				}
			} catch {
				if (seq === reqSeq) {
					enabled = false;
					deliveryUnavailable = false;
					undeliverableCount = 0;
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
{:else if enabled && deliveryUnavailable && items.length === 0}
	<section class="{compact ? 'p-4' : 'mt-6'}">
		<div class="flex items-start gap-3 rounded-2xl border border-amber-300 dark:border-amber-800/70 bg-amber-50 dark:bg-amber-950/30 p-4 text-xs text-amber-900 dark:text-amber-200 shadow-2xs">
			<AlertTriangle class="h-5 w-5 text-amber-600 dark:text-amber-400 shrink-0 mt-0.5" />
			<div class="space-y-1">
				<p class="font-black text-sm">We're currently unable to deliver this item to your area — please try later</p>
				<p class="text-[11px] text-amber-800/80 dark:text-amber-300/80">
					{#if undeliverableCount > 0}
						We found {undeliverableCount} external listing{undeliverableCount === 1 ? '' : 's'}, but delivery to your selected area is not available right now.
					{:else}
						Delivery to your selected area is currently unavailable for matching external suppliers.
					{/if}
				</p>
			</div>
		</div>
	</section>
{:else if (enabled || displayItems.length > 0) && displayItems.length > 0}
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
			{#each displayItems.slice(0, visibleCount) as item, idx (item.candidate_key || item.title)}
				{@const isBestPrice = idx === 0 || item.badge === 'Best Price'}
				{@const qty = sourcingQty(item.candidate_key)}
				<div class="flex flex-col justify-between gap-3 rounded-2xl border {isBestPrice ? 'border-emerald-400/70 dark:border-emerald-500/60 ring-1 ring-emerald-400/20' : 'border-slate-200 dark:border-slate-800'} bg-white dark:bg-slate-900 p-3.5 shadow-2xs hover:border-[#00EB79]/50 transition-all">
					<div class="flex gap-3">
						<button
							type="button"
							onclick={() => (selectedItem = item)}
							class="shrink-0 rounded-xl focus:outline-none focus:ring-2 focus:ring-[#00EB79] cursor-pointer"
							aria-label={`View details for ${item.title}`}
						>
							{#if item.image_url}
								<img
									src={proxyImageSrc(item.image_url, item.candidate_key)}
									alt={item.title}
									class="h-16 w-16 rounded-xl border border-slate-200 dark:border-slate-700 object-cover bg-slate-50 hover:opacity-90 transition-opacity"
								/>
							{:else}
								<div class="flex h-16 w-16 items-center justify-center rounded-xl border border-dashed border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-300">
									<Package class="h-6 w-6" />
								</div>
							{/if}
						</button>
						<div class="min-w-0 flex-1 space-y-1">
							<div class="flex flex-wrap items-center gap-1">
								<span class="inline-flex items-center gap-0.5 rounded-md px-1.5 py-0.5 text-[9px] font-bold {isBestPrice ? 'bg-emerald-600 text-white' : 'bg-emerald-50 dark:bg-emerald-950/50 text-emerald-700 dark:text-emerald-300'}">
									<ShieldCheck class="h-2.5 w-2.5" />
									{isBestPrice ? 'Best Price' : item.badge || 'Verified Sourcing'}
								</span>
								{#if item.origin_country}
									<span class="inline-flex items-center gap-0.5 rounded-md bg-indigo-50 dark:bg-indigo-950/50 px-1.5 py-0.5 text-[9px] font-bold text-indigo-700 dark:text-indigo-300">
										<Globe2 class="h-2.5 w-2.5" />
										Origin: {item.origin_country}
									</span>
								{/if}
								{#if item.eta_label}
									<span class="inline-flex items-center gap-0.5 rounded-md bg-slate-100 dark:bg-slate-800 px-1.5 py-0.5 text-[9px] font-bold text-slate-600 dark:text-slate-300">
										<Clock class="h-2.5 w-2.5" />
										{item.eta_label}
									</span>
								{/if}
							</div>
							<button
								type="button"
								onclick={() => (selectedItem = item)}
								class="block text-left text-xs font-bold text-slate-900 dark:text-white line-clamp-2 hover:text-emerald-600 dark:hover:text-[#00EB79] transition-colors cursor-pointer"
							>
								{item.title}
							</button>
							{#if item.brand}
								<p class="text-[10px] text-slate-500 dark:text-slate-400 truncate">{item.brand}</p>
							{/if}
						</div>
					</div>

					<div class="flex items-end justify-between gap-2 pt-2 border-t border-slate-100 dark:border-slate-800">
						<div class="space-y-1 min-w-0">
							<div class="flex flex-wrap items-baseline gap-1.5">
								<span class="text-sm font-black text-slate-900 dark:text-white font-mono">
									{fmtMoney(item.item_price_minor != null && item.item_price_minor > 0 ? item.item_price_minor : item.total_price_minor, item.currency)}
								</span>
								{#if item.delivery_price_unconfirmed}
									<span class="inline-flex items-center gap-0.5 rounded-md bg-amber-100 dark:bg-amber-950/70 border border-amber-300 dark:border-amber-700 px-1.5 py-0.5 text-[9px] font-bold text-amber-800 dark:text-amber-300">
										<Truck class="h-2.5 w-2.5" /> Shipping confirmed on quote
									</span>
								{:else if item.delivery_charge_minor === 0}
									<span class="inline-flex items-center gap-0.5 rounded-md bg-emerald-100 dark:bg-emerald-950/70 border border-emerald-200 dark:border-emerald-800 px-1.5 py-0.5 text-[9px] font-black text-emerald-700 dark:text-emerald-300">
										<Truck class="h-2.5 w-2.5" /> Free Delivery
									</span>
								{:else if (item.delivery_charge_minor ?? 0) > 0}
									<span class="text-[10px] font-semibold text-slate-500 dark:text-slate-400 font-mono">
										+ Delivery: {fmtMoney(item.delivery_charge_minor!, item.currency)}
									</span>
								{/if}
							</div>
							<div class="flex flex-wrap items-center gap-1">
								{#if item.requires_admin_quote || item.advance_mode === 'admin_quote'}
									<span class="inline-flex items-center rounded-md bg-amber-50 dark:bg-amber-950/60 border border-amber-200 dark:border-amber-800 px-1.5 py-0.5 text-[9px] font-bold text-amber-800 dark:text-amber-300">
										Admin Quote
									</span>
								{:else if item.advance_mode === 'full_payment' || item.advance_pct >= 100}
									<span class="inline-flex items-center rounded-md bg-indigo-50 dark:bg-indigo-950/60 border border-indigo-200 dark:border-indigo-800 px-1.5 py-0.5 text-[9px] font-bold text-indigo-700 dark:text-indigo-300">
										100% Full Payment
									</span>
								{:else if item.advance_pct > 0}
									<span class="inline-flex items-center rounded-md bg-emerald-50 dark:bg-emerald-950/50 px-1.5 py-0.5 text-[9px] font-bold text-emerald-700 dark:text-emerald-400">
										{item.advance_pct}% Advance ({fmtMoney(item.advance_required_minor, item.currency)})
									</span>
								{/if}
								{#if item.gap_sharing_applied && (item.gap_discount_minor ?? 0) > 0}
									<span class="inline-flex items-center rounded-md bg-emerald-600/10 px-1.5 py-0.5 text-[9px] font-bold text-emerald-700 dark:text-emerald-300">
										Saved {fmtMoney(item.gap_discount_minor!, item.currency)}
									</span>
								{/if}
							</div>
						</div>
						<div class="flex flex-col items-end gap-1.5 shrink-0">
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
							<button
								type="button"
								onclick={() => (selectedItem = item)}
								class="inline-flex items-center gap-1 text-[10px] font-bold text-slate-500 dark:text-slate-400 hover:text-emerald-600 dark:hover:text-[#00EB79] transition-colors cursor-pointer"
							>
								<Eye class="h-3 w-3" />
								<span>View Details</span>
							</button>
						</div>
					</div>
				</div>
			{/each}
		</div>

		{#if displayItems.length > visibleCount}
			<div class="flex justify-center pt-1">
				<button
					type="button"
					onclick={() => (visibleCount += 4)}
					class="inline-flex items-center gap-1.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 px-4 py-2 text-xs font-bold text-slate-700 dark:text-slate-200 hover:border-emerald-400 hover:text-emerald-700 dark:hover:text-emerald-300 shadow-2xs transition-colors cursor-pointer"
				>
					Load More ({displayItems.length - visibleCount} more options)
				</button>
			</div>
		{/if}
	</section>
{/if}

<SourcingProductDetailDrawer item={selectedItem} onClose={() => (selectedItem = null)} />
