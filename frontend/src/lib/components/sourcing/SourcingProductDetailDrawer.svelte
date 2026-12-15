<script lang="ts">
	import { fade, fly } from 'svelte/transition';
	import { api } from '$lib/api';
	import { cart } from '$lib/stores/cart.svelte';
	import { country } from '$lib/stores/country.svelte';
	import { formatPrice } from '$lib/i18n/index.svelte.js';
	import ProductImageGallery from '$lib/components/shared/ProductImageGallery.svelte';
	import { toast } from 'svelte-sonner';
	import {
		X,
		ShieldCheck,
		Star,
		Globe2,
		Clock,
		Truck,
		ShoppingBag,
		Plus,
		Minus,
		CheckCircle2,
		Sparkles,
		Info
	} from 'lucide-svelte';

	export interface SourcingCardPreview {
		candidate_key: string;
		title: string;
		brand?: string;
		image_url?: string;
		in_stock: boolean;
		badge: string;
		eta_label: string;
		item_price_minor?: number;
		delivery_charge_minor?: number;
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

	interface CustomerItemDetail {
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
		advance_mode?: 'full_payment' | 'advance' | 'admin_quote';
		advance_pct?: number;
		advance_required_minor?: number;
		balance_on_delivery_minor?: number;
		requires_admin_quote?: boolean;
		enriched?: boolean;
	}

	let {
		item = null,
		onClose
	}: {
		item: SourcingCardPreview | null;
		onClose: () => void;
	} = $props();

	let loading = $state(false);
	let detail = $state<CustomerItemDetail | null>(null);
	let qty = $state(1);
	let reqSeq = 0;

	function fmtMoney(minor: number, cur?: string): string {
		return formatPrice(minor / 100, cur || country.current?.currency_code || 'BDT');
	}

	function proxyFallback(rawUrl?: string, key?: string): string {
		if (rawUrl && rawUrl.startsWith('/api/')) return rawUrl;
		if (key && rawUrl) return `/api/v1/sourcing/image?key=${encodeURIComponent(key)}&idx=0`;
		return rawUrl || '';
	}

	const galleryImages = $derived.by(() => {
		if (!item) return [];
		if (detail?.image_urls && detail.image_urls.length > 0) {
			return detail.image_urls;
		}
		const fb = proxyFallback(item.image_url, item.candidate_key);
		return fb ? [fb] : [];
	});

	const title = $derived(detail?.title || item?.title || '');
	const brand = $derived(detail?.brand || item?.brand || '');
	const currency = $derived(detail?.currency || item?.currency || country.current?.currency_code || 'BDT');
	const itemPriceMinor = $derived(
		(detail?.item_price_minor ?? item?.item_price_minor ?? 0) > 0
			? (detail?.item_price_minor ?? item?.item_price_minor ?? 0)
			: (detail?.total_price_minor ?? item?.total_price_minor ?? 0)
	);
	const deliveryMinor = $derived(detail?.delivery_charge_minor ?? item?.delivery_charge_minor);
	const totalMinor = $derived(detail?.total_price_minor ?? item?.total_price_minor ?? 0);
	const advancePct = $derived(detail?.advance_pct ?? item?.advance_pct ?? 0);
	const advanceMode = $derived(detail?.advance_mode ?? item?.advance_mode);
	const requiresAdminQuote = $derived(Boolean(detail?.requires_admin_quote ?? item?.requires_admin_quote));
	const advanceRequiredMinor = $derived(detail?.advance_required_minor ?? item?.advance_required_minor ?? 0);
	const balanceMinor = $derived(detail?.balance_on_delivery_minor ?? item?.balance_on_delivery_minor ?? 0);
	const originCountry = $derived(detail?.origin_country || item?.origin_country || '');
	const etaLabel = $derived(detail?.eta_label || item?.eta_label || '');
	const specs = $derived(Array.isArray(detail?.specs) ? detail.specs.filter(Boolean) : []);
	const inCartQty = $derived(
		item ? (cart.sourcingItems.find((s) => s.candidate_key === item.candidate_key)?.quantity ?? 0) : 0
	);

	$effect(() => {
		const current = item;
		if (!current) {
			detail = null;
			loading = false;
			qty = 1;
			return;
		}
		qty = 1;
		detail = null;
		const seq = ++reqSeq;
		loading = true;
		api
			.get<CustomerItemDetail>(
				`/sourcing/item-details?key=${encodeURIComponent(current.candidate_key)}&view=customer`
			)
			.then((res) => {
				if (seq !== reqSeq) return;
				if (res.success && res.data) {
					detail = res.data;
				}
			})
			.catch(() => {
				// Graceful fallback to preview card data
			})
			.finally(() => {
				if (seq === reqSeq) loading = false;
			});
	});

	function handleKeydown(e: KeyboardEvent) {
		if (e.key === 'Escape' && item) {
			onClose();
		}
	}

	function handleAddToCart() {
		if (!item) return;
		const merged: SourcingCardPreview = {
			...item,
			title,
			brand: brand || item.brand,
			image_url: galleryImages[0] || item.image_url,
			item_price_minor: itemPriceMinor,
			delivery_charge_minor: deliveryMinor,
			total_price_minor: totalMinor,
			currency,
			advance_pct: advancePct,
			advance_mode: advanceMode,
			requires_admin_quote: requiresAdminQuote,
			advance_required_minor: advanceRequiredMinor,
			balance_on_delivery_minor: balanceMinor,
			origin_country: originCountry || item.origin_country,
			eta_label: etaLabel || item.eta_label
		};
		cart.addSourcingItem(merged, qty);
		const shortTitle = title.length > 44 ? `${title.slice(0, 42).trim()}…` : title;
		toast.success(`Added ${qty} × "${shortTitle}" to cart`);
		onClose();
	}
</script>

<svelte:window onkeydown={handleKeydown} />

{#if item}
	<div
		class="fixed inset-0 z-[70] flex justify-end bg-slate-950/65 backdrop-blur-xs"
		transition:fade={{ duration: 150 }}
		onclick={onClose}
		role="presentation"
	>
		<aside
			class="relative flex h-full w-full max-w-lg flex-col bg-white dark:bg-slate-950 shadow-2xl border-l border-slate-200 dark:border-slate-800 overflow-hidden"
			transition:fly={{ x: 420, duration: 220 }}
			onclick={(e) => e.stopPropagation()}
			role="dialog"
			aria-modal="true"
			aria-label="Product details"
		>
			<!-- Sticky Header -->
			<div class="flex items-center justify-between gap-3 border-b border-slate-100 dark:border-slate-800 px-4 sm:px-5 py-3.5 shrink-0 bg-white/95 dark:bg-slate-950/95 backdrop-blur-md">
				<div class="flex items-center gap-2 min-w-0">
					<span class="inline-flex h-7 w-7 shrink-0 items-center justify-center rounded-xl bg-emerald-500/15 text-emerald-600 dark:text-[#00EB79]">
						<Sparkles class="h-4 w-4" />
					</span>
					<div class="min-w-0">
						<p class="text-xs font-black text-slate-900 dark:text-white truncate">KAZI Verified Sourcing</p>
						<p class="text-[10px] font-semibold text-slate-500 dark:text-slate-400">Sourced, Inspected &amp; Delivered by KAZI</p>
					</div>
				</div>
				<button
					type="button"
					onclick={onClose}
					aria-label="Close product details"
					class="h-9 w-9 shrink-0 rounded-xl bg-slate-100 dark:bg-slate-800 hover:bg-slate-200 dark:hover:bg-slate-700 text-slate-600 dark:text-slate-300 flex items-center justify-center cursor-pointer transition-colors"
				>
					<X class="h-4 w-4" />
				</button>
			</div>

			<!-- Scrollable Body -->
			<div class="flex-1 overflow-y-auto px-4 sm:px-5 py-4 space-y-5">
				<ProductImageGallery
					images={galleryImages}
					alt={title}
					heightClass="h-60 sm:h-72"
					showThumbnails={true}
				/>

				<!-- Pills & Full Untruncated Title -->
				<div class="space-y-2.5">
					<div class="flex flex-wrap items-center gap-1.5">
						<span class="inline-flex items-center gap-1 rounded-full bg-emerald-50 dark:bg-emerald-950/60 border border-emerald-200 dark:border-emerald-800 px-2.5 py-0.5 text-[10px] font-bold text-emerald-700 dark:text-emerald-300">
							<ShieldCheck class="h-3 w-3" />
							{item.badge || 'Verified Sourcing'}
						</span>
						{#if brand}
							<span class="inline-flex items-center rounded-full bg-slate-100 dark:bg-slate-800 px-2.5 py-0.5 text-[10px] font-bold text-slate-700 dark:text-slate-200">
								{brand}
							</span>
						{/if}
						{#if detail?.rating && detail.rating > 0}
							<span class="inline-flex items-center gap-1 rounded-full bg-amber-50 dark:bg-amber-950/50 border border-amber-200 dark:border-amber-800 px-2.5 py-0.5 text-[10px] font-bold text-amber-700 dark:text-amber-300">
								<Star class="h-3 w-3 fill-amber-400 text-amber-400" />
								{detail.rating.toFixed(1)}
								{#if detail.review_count && detail.review_count > 0}
									<span class="opacity-75">({detail.review_count})</span>
								{/if}
							</span>
						{/if}
					</div>

					<h2 class="text-base sm:text-lg font-black text-slate-900 dark:text-white leading-snug">
						{title}
					</h2>
				</div>

				<!-- Pricing, Delivery & Advance Breakdown -->
				<div class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-slate-50/80 dark:bg-slate-900/70 p-4 space-y-3">
					<div class="flex flex-wrap items-baseline justify-between gap-2">
						<div>
							<p class="text-[10px] font-bold uppercase tracking-wider text-slate-500 dark:text-slate-400">Item Price</p>
							<p class="text-xl font-black font-mono text-slate-900 dark:text-white">
								{fmtMoney(itemPriceMinor, currency)}
							</p>
						</div>
						<div class="text-right">
							{#if deliveryMinor === 0}
								<span class="inline-flex items-center gap-1 rounded-lg bg-emerald-100 dark:bg-emerald-950/70 border border-emerald-200 dark:border-emerald-800 px-2.5 py-1 text-[11px] font-black text-emerald-700 dark:text-emerald-300">
									<Truck class="h-3.5 w-3.5" />
									Free Delivery
								</span>
							{:else if (deliveryMinor ?? 0) > 0}
								<p class="text-[10px] font-bold uppercase tracking-wider text-slate-500 dark:text-slate-400">Delivery</p>
								<p class="text-sm font-black font-mono text-slate-800 dark:text-slate-200">
									+ {fmtMoney(deliveryMinor!, currency)}
								</p>
							{/if}
						</div>
					</div>

					<div class="flex flex-wrap items-center gap-2 pt-2 border-t border-slate-200/70 dark:border-slate-800 text-[11px]">
						{#if originCountry}
							<span class="inline-flex items-center gap-1 rounded-lg bg-indigo-50 dark:bg-indigo-950/50 px-2 py-1 font-bold text-indigo-700 dark:text-indigo-300">
								<Globe2 class="h-3 w-3" />
								Origin: {originCountry}
							</span>
						{/if}
						{#if etaLabel}
							<span class="inline-flex items-center gap-1 rounded-lg bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700 px-2 py-1 font-bold text-slate-700 dark:text-slate-200">
								<Clock class="h-3 w-3 text-slate-400" />
								ETA: {etaLabel}
							</span>
						{/if}
						{#if item.gap_sharing_applied && (item.gap_discount_minor ?? 0) > 0}
							<span class="inline-flex items-center gap-1 rounded-lg bg-emerald-600/10 px-2 py-1 font-bold text-emerald-700 dark:text-emerald-300">
								Saved {fmtMoney(item.gap_discount_minor!, currency)}
							</span>
						{/if}
					</div>

					<div class="rounded-xl bg-white dark:bg-slate-950 border border-slate-200/70 dark:border-slate-800 p-3 text-xs space-y-1.5">
						<div class="flex items-center justify-between">
							<span class="text-slate-500 dark:text-slate-400 font-semibold">Total Landed (× {qty})</span>
							<span class="font-mono font-black text-slate-900 dark:text-white">{fmtMoney(totalMinor * qty, currency)}</span>
						</div>
						{#if requiresAdminQuote || advanceMode === 'admin_quote'}
							<div class="flex items-center gap-1.5 text-[11px] font-bold text-amber-700 dark:text-amber-300 pt-1">
								<Info class="h-3.5 w-3.5 shrink-0" />
								<span>Final quote confirmed by KAZI Concierge before dispatch</span>
							</div>
						{:else if advanceMode === 'full_payment' || advancePct >= 100}
							<div class="flex items-center justify-between text-[11px]">
								<span class="text-indigo-600 dark:text-indigo-400 font-bold">Payment Mode</span>
								<span class="font-bold text-indigo-700 dark:text-indigo-300">100% Full Payment</span>
							</div>
						{:else if advancePct > 0}
							<div class="flex items-center justify-between text-[11px]">
								<span class="text-emerald-700 dark:text-emerald-400 font-bold">{advancePct}% Advance Now</span>
								<span class="font-mono font-bold text-emerald-700 dark:text-emerald-400">{fmtMoney(advanceRequiredMinor * qty, currency)}</span>
							</div>
							<div class="flex items-center justify-between text-[11px]">
								<span class="text-slate-500 dark:text-slate-400">Balance on Delivery</span>
								<span class="font-mono font-bold text-slate-700 dark:text-slate-200">{fmtMoney(balanceMinor * qty, currency)}</span>
							</div>
						{/if}
					</div>
				</div>

				<!-- Description & Specs (Shimmer Skeleton while loading) -->
				{#if loading}
					<div class="space-y-3 animate-pulse">
						<div class="h-3.5 w-32 rounded bg-slate-200 dark:bg-slate-800"></div>
						<div class="space-y-2">
							<div class="h-3 w-full rounded bg-slate-200 dark:bg-slate-800"></div>
							<div class="h-3 w-5/6 rounded bg-slate-200 dark:bg-slate-800"></div>
							<div class="h-3 w-2/3 rounded bg-slate-200 dark:bg-slate-800"></div>
						</div>
						<div class="h-3.5 w-28 rounded bg-slate-200 dark:bg-slate-800 pt-2"></div>
						<div class="grid grid-cols-1 gap-2">
							<div class="h-8 w-full rounded-xl bg-slate-200 dark:bg-slate-800"></div>
							<div class="h-8 w-full rounded-xl bg-slate-200 dark:bg-slate-800"></div>
						</div>
					</div>
				{:else}
					{#if detail?.description}
						<div class="space-y-1.5">
							<h3 class="text-xs font-black uppercase tracking-wider text-slate-500 dark:text-slate-400">About This Product</h3>
							<p class="text-xs sm:text-[13px] leading-relaxed text-slate-700 dark:text-slate-300 whitespace-pre-line">
								{detail.description}
							</p>
						</div>
					{/if}

					{#if specs.length > 0}
						<div class="space-y-2">
							<h3 class="text-xs font-black uppercase tracking-wider text-slate-500 dark:text-slate-400">Key Specifications</h3>
							<ul class="space-y-1.5">
								{#each specs as spec, idx (idx)}
									<li class="flex items-start gap-2 rounded-xl bg-slate-50 dark:bg-slate-900 border border-slate-100 dark:border-slate-800 px-3 py-2 text-xs text-slate-700 dark:text-slate-200">
										<CheckCircle2 class="h-3.5 w-3.5 text-emerald-500 shrink-0 mt-0.5" />
										<span>{spec}</span>
									</li>
								{/each}
							</ul>
						</div>
					{/if}
				{/if}
			</div>

			<!-- Sticky Footer: Qty Stepper + Add to Cart -->
			<div class="border-t border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-950 px-4 sm:px-5 py-3.5 shrink-0">
				{#if inCartQty > 0}
					<p class="text-[11px] font-bold text-emerald-700 dark:text-emerald-400 mb-2">
						Currently {inCartQty} in your cart
					</p>
				{/if}
				<div class="flex items-center gap-3">
					<div class="inline-flex items-center gap-1 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-900 p-1 shrink-0">
						<button
							type="button"
							onclick={() => (qty = Math.max(1, qty - 1))}
							aria-label="Decrease quantity"
							class="h-9 w-9 rounded-lg bg-white dark:bg-slate-800 text-slate-700 dark:text-slate-200 flex items-center justify-center hover:bg-slate-100 dark:hover:bg-slate-700 cursor-pointer"
						>
							<Minus class="h-4 w-4" />
						</button>
						<span class="w-8 text-center text-sm font-black font-mono text-slate-900 dark:text-white">{qty}</span>
						<button
							type="button"
							onclick={() => (qty = Math.min(20, qty + 1))}
							aria-label="Increase quantity"
							class="h-9 w-9 rounded-lg bg-white dark:bg-slate-800 text-slate-700 dark:text-slate-200 flex items-center justify-center hover:bg-slate-100 dark:hover:bg-slate-700 cursor-pointer"
						>
							<Plus class="h-4 w-4" />
						</button>
					</div>

					<button
						type="button"
						onclick={handleAddToCart}
						class="flex-1 h-11 rounded-xl bg-[#00EB79] hover:bg-[#00d66c] text-[#04110D] font-black text-xs sm:text-sm inline-flex items-center justify-center gap-2 shadow-md shadow-[#00EB79]/25 transition-colors cursor-pointer"
					>
						<ShoppingBag class="h-4 w-4" />
						<span>Add to Cart · {fmtMoney(totalMinor * qty, currency)}</span>
					</button>
				</div>
			</div>
		</aside>
	</div>
{/if}
