<script lang="ts">
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { country } from '$lib/stores/country.svelte';
	import { ShieldCheck, Clock, Sparkles, ShoppingBag, Loader2, Package } from 'lucide-svelte';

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
		compact = false
	}: {
		query: string;
		countryCode?: string;
		compact?: boolean;
	} = $props();

	function proxyImageSrc(rawUrl?: string, key?: string): string {
		if (rawUrl && rawUrl.startsWith('/api/')) return rawUrl;
		if (key && rawUrl) return `/api/v1/sourcing/image?key=${encodeURIComponent(key)}`;
		return rawUrl || '';
	}

	let loading = $state(false);
	let enabled = $state(false);
	let items = $state<CustomerSourcingCard[]>([]);
	let lastQueryKey = $state('');
	let timer: ReturnType<typeof setTimeout> | null = null;
	let reqSeq = 0;

	function fmtMoney(minor: number, cur?: string): string {
		const code = (cur || country.current?.currency_code || 'BDT').toUpperCase();
		const sym = code === 'GBP' ? '£' : code === 'USD' ? '$' : code === 'EUR' ? '€' : '৳';
		return `${sym}${(minor / 100).toLocaleString(undefined, { minimumFractionDigits: 0, maximumFractionDigits: 2 })}`;
	}

	function handleConciergeRequest(item: CustomerSourcingCard) {
		try {
			sessionStorage.setItem('kazi_concierge_draft', JSON.stringify(item));
		} catch {
			// ignore storage errors
		}
		void goto('/sourcing/checkout');
	}

	$effect(() => {
		const q = query.trim();
		const cc = (countryCode || country.code || 'BD').toUpperCase();
		if (timer) clearTimeout(timer);
		if (q.length < 2) {
			items = [];
			loading = false;
			lastQueryKey = '';
			return;
		}
		const key = `${cc}:${q.toLowerCase()}`;
		if (key === lastQueryKey) return;

		timer = setTimeout(async () => {
			lastQueryKey = key;
			const seq = ++reqSeq;
			loading = true;
			try {
				const res = await api.post<{ enabled: boolean; items: CustomerSourcingCard[] }>('/sourcing/search', {
					query: q,
					country_code: cc,
					max_results: compact ? 4 : 6
				});
				if (seq !== reqSeq) return;
				if (res.success && res.data) {
					enabled = Boolean(res.data.enabled);
					items = Array.isArray(res.data.items) ? res.data.items : [];
				} else {
					enabled = false;
					items = [];
				}
			} catch {
				if (seq === reqSeq) {
					enabled = false;
					items = [];
				}
			} finally {
				if (seq === reqSeq) loading = false;
			}
		}, 450);

		return () => {
			if (timer) clearTimeout(timer);
		};
	});
</script>

{#if loading}
	<div class="{compact ? 'px-4 py-4' : 'mt-6'} flex items-center gap-2 text-xs font-semibold text-slate-500 dark:text-slate-400">
		<Loader2 class="h-4 w-4 animate-spin text-[#00EB79]" />
		<span>Checking KAZI Verified Sourcing partners...</span>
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
						All-inclusive landed price — sourced & delivered by KAZI Concierge
					</p>
				</div>
			</div>
			<span class="inline-flex items-center gap-1 rounded-full border border-emerald-200 dark:border-emerald-800/60 bg-emerald-50 dark:bg-emerald-950/50 px-2.5 py-0.5 text-[10px] font-bold text-emerald-700 dark:text-emerald-300">
				<ShieldCheck class="h-3 w-3" />
				Verified Sourcing
			</span>
		</div>

		<div class="grid grid-cols-1 {compact ? 'sm:grid-cols-2' : 'sm:grid-cols-2 lg:grid-cols-3'} gap-3">
			{#each items as item (item.candidate_key)}
				<div class="flex flex-col justify-between gap-3 rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-3.5 shadow-2xs hover:border-[#00EB79]/50 transition-all">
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
								<span class="inline-flex items-center gap-0.5 rounded-md bg-emerald-50 dark:bg-emerald-950/50 px-1.5 py-0.5 text-[9px] font-bold text-emerald-700 dark:text-emerald-300">
									<ShieldCheck class="h-2.5 w-2.5" />
									{item.badge || 'Verified Sourcing'}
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
						<button
							type="button"
							onclick={() => handleConciergeRequest(item)}
							class="inline-flex items-center gap-1 rounded-xl bg-[#00EB79] hover:bg-[#00d66c] px-3 py-1.5 text-[11px] font-black text-[#04110D] shadow-xs transition-colors cursor-pointer shrink-0"
						>
							<ShoppingBag class="h-3.5 w-3.5" />
							<span>Request Order</span>
						</button>
					</div>
				</div>
			{/each}
		</div>
	</section>
{/if}
