<script lang="ts">
	import type { Snippet } from 'svelte';
	import { api } from '$lib/api';
	import { formatPrice } from '$lib/i18n/index.svelte.js';
	import ProductImageGallery from '$lib/components/shared/ProductImageGallery.svelte';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import {
		ExternalLink,
		CheckCircle2,
		Globe2,
		Clock,
		Truck,
		SlidersHorizontal,
		ScanSearch,
		Star
	} from 'lucide-svelte';

	export interface AdminXRaySnapshot {
		title?: string;
		brand?: string;
		description?: string;
		specs?: string[];
		image_url?: string;
		image_urls?: string[];
		tier?: number;
		source_name?: string;
		source_domain?: string;
		source_url?: string;
		origin_country?: string;
		delivery_method?: string;
		eta_label?: string;
		currency?: string;
		source_currency?: string;
		raw_source_price_minor?: number;
		fx_rate_applied?: number;
		source_cost_minor?: number;
		commission_minor?: number;
		delivery_charge_minor?: number;
		total_price_minor?: number;
		notes?: string;
	}

	interface AdminDetailResponse {
		candidate_key: string;
		title: string;
		brand?: string;
		description?: string;
		specs?: string[];
		image_urls?: string[];
		rating?: number;
		review_count?: number;
		in_stock: boolean;
		origin_country?: string;
		delivery_method?: string;
		eta_label?: string;
		currency: string;
		item_price_minor: number;
		delivery_charge_minor: number;
		total_price_minor: number;
		enriched?: boolean;
		xray?: {
			tier?: number;
			source_name?: string;
			source_domain?: string;
			source_url?: string;
			raw_image_urls?: string[];
			raw_description?: string;
			pricing?: {
				raw_source_price_minor?: number;
				raw_source_shipping_minor?: number;
				source_currency?: string;
				target_currency?: string;
				fx_rate_applied?: number;
				source_cost_minor?: number;
				commission_minor?: number;
				inbound_shipping_minor?: number;
				last_mile_fee_minor?: number;
				delivery_charge_minor?: number;
				total_price_minor?: number;
			};
		};
	}

	let {
		candidateKey = '',
		snapshot = {},
		onEditQuote,
		actions
	}: {
		candidateKey?: string;
		snapshot?: AdminXRaySnapshot;
		onEditQuote?: () => void;
		actions?: Snippet;
	} = $props();

	let loading = $state(false);
	let detail = $state<AdminDetailResponse | null>(null);
	let reqSeq = 0;

	function fmtMoney(minor: number | undefined, cur?: string): string {
		return formatPrice((minor || 0) / 100, (cur || 'USD').toUpperCase());
	}

	$effect(() => {
		const key = (candidateKey || '').trim();
		detail = null;
		if (!key) {
			loading = false;
			return;
		}
		const seq = ++reqSeq;
		loading = true;
		api
			.get<AdminDetailResponse>(`/sourcing/item-details?key=${encodeURIComponent(key)}&view=admin`)
			.then((res) => {
				if (seq !== reqSeq) return;
				if (res.success && res.data) {
					detail = res.data;
				}
			})
			.catch(() => {
				// Graceful fallback to snapshot
			})
			.finally(() => {
				if (seq === reqSeq) loading = false;
			});
	});

	const images = $derived.by(() => {
		const list =
			detail?.image_urls && detail.image_urls.length > 0
				? detail.image_urls
				: detail?.xray?.raw_image_urls && detail.xray.raw_image_urls.length > 0
					? detail.xray.raw_image_urls
					: snapshot.image_urls && snapshot.image_urls.length > 0
						? snapshot.image_urls
						: snapshot.image_url
							? [snapshot.image_url]
							: [];
		return list.filter(Boolean);
	});

	const title = $derived(detail?.title || snapshot.title || '');
	const brand = $derived(detail?.brand || snapshot.brand || '');
	const description = $derived(detail?.xray?.raw_description || detail?.description || snapshot.description || '');
	const specs = $derived(
		Array.isArray(detail?.specs) && detail.specs.length > 0
			? detail.specs.filter(Boolean)
			: Array.isArray(snapshot.specs)
				? snapshot.specs.filter(Boolean)
				: []
	);
	const tier = $derived(detail?.xray?.tier ?? snapshot.tier);
	const sourceDomain = $derived(detail?.xray?.source_domain || snapshot.source_domain || '');
	const sourceName = $derived(detail?.xray?.source_name || snapshot.source_name || '');
	const sourceUrl = $derived(detail?.xray?.source_url || snapshot.source_url || '');
	const originCountry = $derived(detail?.origin_country || snapshot.origin_country || '');
	const etaLabel = $derived(detail?.eta_label || snapshot.eta_label || '');
	const targetCurrency = $derived(
		(detail?.xray?.pricing?.target_currency || detail?.currency || snapshot.currency || 'USD').toUpperCase()
	);
	const sourceCurrency = $derived(
		(detail?.xray?.pricing?.source_currency || snapshot.source_currency || targetCurrency).toUpperCase()
	);
	const rawSourceMinor = $derived(
		detail?.xray?.pricing?.raw_source_price_minor ?? snapshot.raw_source_price_minor
	);
	const fxRate = $derived(detail?.xray?.pricing?.fx_rate_applied ?? snapshot.fx_rate_applied);
	const sourceCostMinor = $derived(detail?.xray?.pricing?.source_cost_minor ?? snapshot.source_cost_minor);
	const commissionMinor = $derived(detail?.xray?.pricing?.commission_minor ?? snapshot.commission_minor);
	const deliveryMinor = $derived(
		detail?.xray?.pricing?.delivery_charge_minor ??
			detail?.delivery_charge_minor ??
			snapshot.delivery_charge_minor ??
			((detail?.xray?.pricing?.inbound_shipping_minor || 0) +
				(detail?.xray?.pricing?.last_mile_fee_minor || 0))
	);
	const totalMinor = $derived(
		detail?.xray?.pricing?.total_price_minor ?? detail?.total_price_minor ?? snapshot.total_price_minor
	);
</script>

<div class="rounded-2xl border border-indigo-200/80 dark:border-indigo-900/60 bg-slate-50/90 dark:bg-slate-950/70 p-4 space-y-4">
	<div class="flex flex-wrap items-center justify-between gap-2 border-b border-slate-200/80 dark:border-slate-800 pb-2.5">
		<div class="flex flex-wrap items-center gap-1.5">
			<span class="inline-flex items-center gap-1 text-xs font-black text-indigo-700 dark:text-indigo-300">
				<ScanSearch class="h-4 w-4" />
				Admin X-Ray Inspection
			</span>
			{#if tier}
				<Badge variant="outline" class="text-[10px] font-bold">TIER {tier}</Badge>
			{/if}
			{#if sourceDomain}
				<Badge variant="outline" class="text-[10px] font-mono">{sourceDomain}</Badge>
			{/if}
			{#if sourceName}
				<Badge variant="outline" class="text-[10px] font-semibold">{sourceName}</Badge>
			{/if}
			{#if detail?.rating && detail.rating > 0}
				<Badge class="bg-amber-50 text-amber-700 border border-amber-200 dark:bg-amber-950/50 dark:text-amber-300 text-[10px] font-bold gap-0.5">
					<Star class="h-2.5 w-2.5 fill-amber-400 text-amber-400" />
					{detail.rating.toFixed(1)}{detail.review_count ? ` (${detail.review_count})` : ''}
				</Badge>
			{/if}
		</div>

		<div class="flex flex-wrap items-center gap-2">
			{#if sourceUrl}
				<a
					href={sourceUrl}
					target="_blank"
					rel="noopener noreferrer"
					class="inline-flex items-center gap-1 rounded-lg bg-white dark:bg-slate-900 border border-indigo-200 dark:border-indigo-800 px-2.5 py-1 text-[11px] font-bold text-[#5B4DFF] hover:bg-indigo-50 dark:hover:bg-indigo-950/50 transition-colors"
				>
					<span>Open Source ↗</span>
					<ExternalLink class="h-3 w-3" />
				</a>
			{/if}
			{#if onEditQuote}
				<Button
					type="button"
					size="sm"
					variant="outline"
					onclick={onEditQuote}
					class="h-7 rounded-lg border-indigo-200 text-[#5B4DFF] hover:bg-indigo-50 text-[11px] font-bold gap-1 cursor-pointer"
				>
					<SlidersHorizontal class="h-3 w-3" />
					<span>Edit Quote</span>
				</Button>
			{/if}
			{#if actions}
				{@render actions()}
			{/if}
		</div>
	</div>

	<div class="grid grid-cols-1 lg:grid-cols-12 gap-4">
		<!-- Gallery -->
		<div class="lg:col-span-5">
			<ProductImageGallery
				images={images}
				alt={title || 'Product'}
				heightClass="h-48 sm:h-56"
				showThumbnails={true}
			/>
		</div>

		<!-- Details & Pricing X-Ray -->
		<div class="lg:col-span-7 space-y-3 min-w-0">
			<div>
				<h4 class="text-sm font-black text-slate-900 dark:text-white leading-snug">{title}</h4>
				<div class="mt-1 flex flex-wrap items-center gap-1.5 text-[11px] text-slate-500">
					{#if brand}<span class="font-semibold text-slate-700 dark:text-slate-300">{brand}</span>{/if}
					{#if originCountry}
						<span class="inline-flex items-center gap-0.5 rounded bg-indigo-50 dark:bg-indigo-950/60 px-1.5 py-0.5 text-[10px] font-bold text-indigo-700 dark:text-indigo-300">
							<Globe2 class="h-2.5 w-2.5" /> Origin: {originCountry}
						</span>
					{/if}
					{#if etaLabel}
						<span class="inline-flex items-center gap-0.5 rounded bg-slate-200/70 dark:bg-slate-800 px-1.5 py-0.5 text-[10px] font-bold text-slate-600 dark:text-slate-300">
							<Clock class="h-2.5 w-2.5" /> {etaLabel}
						</span>
					{/if}
				</div>
			</div>

			<!-- Raw Financial & FX Breakdown -->
			<div class="grid grid-cols-2 sm:grid-cols-3 gap-2 rounded-xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-3 text-[11px]">
				<div>
					<span class="block text-[10px] font-bold text-slate-400">Raw Source Cost</span>
					<span class="font-mono font-bold text-slate-900 dark:text-white">
						{rawSourceMinor != null ? fmtMoney(rawSourceMinor, sourceCurrency) : sourceCostMinor != null ? fmtMoney(sourceCostMinor, targetCurrency) : '—'}
					</span>
				</div>
				<div>
					<span class="block text-[10px] font-bold text-slate-400">FX Rate Applied</span>
					<span class="font-mono font-bold text-slate-800 dark:text-slate-200">
						{fxRate != null && fxRate > 0 ? `1 ${sourceCurrency} = ${Number(fxRate).toFixed(4)} ${targetCurrency}` : `${sourceCurrency} → ${targetCurrency}`}
					</span>
				</div>
				<div>
					<span class="block text-[10px] font-bold text-slate-400">Converted Cost</span>
					<span class="font-mono font-bold text-slate-900 dark:text-white">
						{sourceCostMinor != null ? fmtMoney(sourceCostMinor, targetCurrency) : '—'}
					</span>
				</div>
				<div>
					<span class="block text-[10px] font-bold text-slate-400">Commission</span>
					<span class="font-mono font-bold text-emerald-700 dark:text-emerald-400">
						{commissionMinor != null ? fmtMoney(commissionMinor, targetCurrency) : '—'}
					</span>
				</div>
				<div>
					<span class="block text-[10px] font-bold text-slate-400">Delivery</span>
					{#if deliveryMinor === 0}
						<span class="inline-flex items-center gap-0.5 font-bold text-emerald-600 dark:text-emerald-400">
							<Truck class="h-3 w-3" /> Free Delivery
						</span>
					{:else}
						<span class="font-mono font-bold text-slate-800 dark:text-slate-200">
							{fmtMoney(deliveryMinor, targetCurrency)}
						</span>
					{/if}
				</div>
				<div>
					<span class="block text-[10px] font-bold text-slate-400">Total Landed</span>
					<span class="font-mono font-black text-[#5B4DFF]">
						{totalMinor != null ? fmtMoney(totalMinor, targetCurrency) : '—'}
					</span>
				</div>
			</div>

			{#if loading}
				<div class="space-y-2 animate-pulse">
					<div class="h-3 w-36 rounded bg-slate-200 dark:bg-slate-800"></div>
					<div class="h-3 w-full rounded bg-slate-200 dark:bg-slate-800"></div>
					<div class="h-3 w-4/5 rounded bg-slate-200 dark:bg-slate-800"></div>
				</div>
			{:else}
				{#if description}
					<div class="space-y-1">
						<span class="block text-[10px] font-bold uppercase text-slate-400">Scraped Description</span>
						<p class="text-xs leading-relaxed text-slate-700 dark:text-slate-300 whitespace-pre-line max-h-40 overflow-y-auto">
							{description}
						</p>
					</div>
				{/if}

				{#if specs.length > 0}
					<div class="space-y-1">
						<span class="block text-[10px] font-bold uppercase text-slate-400">Specifications ({specs.length})</span>
						<ul class="grid grid-cols-1 sm:grid-cols-2 gap-1.5">
							{#each specs as spec, idx (idx)}
								<li class="flex items-start gap-1.5 rounded-lg bg-white dark:bg-slate-900 border border-slate-200/70 dark:border-slate-800 px-2.5 py-1.5 text-[11px] text-slate-700 dark:text-slate-200">
									<CheckCircle2 class="h-3 w-3 text-emerald-500 shrink-0 mt-0.5" />
									<span>{spec}</span>
								</li>
							{/each}
						</ul>
					</div>
				{/if}

				{#if snapshot.notes}
					<div class="rounded-xl bg-amber-50/70 dark:bg-amber-950/30 border border-amber-200/80 dark:border-amber-800/60 px-3 py-2 text-xs text-amber-900 dark:text-amber-200">
						<span class="font-bold">Requester Notes:</span> {snapshot.notes}
					</div>
				{/if}
			{/if}
		</div>
	</div>
</div>
