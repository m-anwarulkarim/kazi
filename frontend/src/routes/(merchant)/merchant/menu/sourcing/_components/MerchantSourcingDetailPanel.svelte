<script lang="ts">
	import { fade, fly } from 'svelte/transition';
	import { goto } from '$app/navigation';
	import { api, ApiError } from '$lib/api';
	import { country } from '$lib/stores/country.svelte';
	import { formatPrice } from '$lib/i18n/index.svelte.js';
	import ProductImageGallery from '$lib/components/shared/ProductImageGallery.svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { toast } from 'svelte-sonner';
	import {
		X,
		ShieldCheck,
		Star,
		Globe2,
		Clock,
		Truck,
		CheckCircle2,
		PackagePlus,
		ShoppingCart,
		FileSpreadsheet,
		Loader2,
		Sparkles
	} from 'lucide-svelte';

	export interface MerchantCandidatePreview {
		candidate_key?: string;
		tier: number;
		title: string;
		brand?: string;
		image_url?: string;
		in_stock: boolean;
		confidence_score: number;
		source_cost_minor: number;
		delivery_charge_minor?: number;
		origin_country?: string;
		delivery_method?: string;
		eta_label?: string;
		suggested_price_minor: number;
		max_allowed_price_minor: number;
		currency: string;
	}

	interface MerchantItemDetail {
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
	}

	let {
		item = null,
		maxMarkupPct = 25,
		onClose
	}: {
		item: MerchantCandidatePreview | null;
		maxMarkupPct?: number;
		onClose: () => void;
	} = $props();

	type ActionTab = 'inventory' | 'stock' | 'bulk';

	let loading = $state(false);
	let detail = $state<MerchantItemDetail | null>(null);
	let activeAction = $state<ActionTab>('inventory');
	let reqSeq = 0;

	// Action 1: Add to Inventory draft price
	let retailPriceMajor = $state<number>(0);
	let rehosting = $state(false);

	// Action 2: Purchase Stock form
	let stockQty = $state<number>(5);
	let stockAddress = $state('');
	let stockNotes = $state('');
	let submittingStock = $state(false);
	let stockOrderResult = $state<{ order_number: string; status: string } | null>(null);

	// Action 3: Bulk Quote form
	let bulkQty = $state<number>(50);
	let targetUnitMajor = $state<string>('');
	let bulkNotes = $state('');
	let submittingBulk = $state(false);
	let bulkQuoteResult = $state<{ order_number: string; status: string } | null>(null);

	function fmtMinor(minor: number, cur?: string): string {
		return formatPrice(minor / 100, cur || item?.currency || country.current?.currency_code || 'USD');
	}

	function proxyFallback(rawUrl?: string, key?: string): string {
		if (rawUrl && rawUrl.startsWith('/api/')) return rawUrl;
		if (key && rawUrl) return `/api/v1/sourcing/image?key=${encodeURIComponent(key)}&idx=0`;
		return rawUrl || '';
	}

	const candidateKey = $derived(detail?.candidate_key || item?.candidate_key || '');
	const title = $derived(detail?.title || item?.title || '');
	const brand = $derived(detail?.brand || item?.brand || '');
	const currency = $derived(detail?.currency || item?.currency || country.current?.currency_code || 'USD');
	const costMinor = $derived(
		item?.source_cost_minor && item.source_cost_minor > 0
			? item.source_cost_minor
			: detail?.item_price_minor || 0
	);
	const deliveryMinor = $derived(detail?.delivery_charge_minor ?? item?.delivery_charge_minor ?? 0);
	const landedMinor = $derived(costMinor + deliveryMinor);
	const originCountry = $derived(detail?.origin_country || item?.origin_country || '');
	const etaLabel = $derived(detail?.eta_label || item?.eta_label || '');
	const specs = $derived(Array.isArray(detail?.specs) ? detail.specs.filter(Boolean) : []);

	const galleryImages = $derived.by(() => {
		if (!item) return [];
		if (detail?.image_urls && detail.image_urls.length > 0) return detail.image_urls;
		const fb = proxyFallback(item.image_url, item.candidate_key);
		return fb ? [fb] : [];
	});

	const profitMinor = $derived(Math.round((Number(retailPriceMajor) || 0) * 100) - landedMinor);
	const marginPct = $derived.by(() => {
		const sellMinor = Math.round((Number(retailPriceMajor) || 0) * 100);
		if (sellMinor <= 0 || landedMinor <= 0) return 0;
		return ((sellMinor - landedMinor) / sellMinor) * 100;
	});
	const markupPct = $derived.by(() => {
		const sellMinor = Math.round((Number(retailPriceMajor) || 0) * 100);
		if (costMinor <= 0 || sellMinor <= costMinor) return 0;
		return ((sellMinor - costMinor) / costMinor) * 100;
	});

	$effect(() => {
		const current = item;
		if (!current) {
			detail = null;
			loading = false;
			return;
		}
		activeAction = 'inventory';
		retailPriceMajor = Number(((current.suggested_price_minor || current.source_cost_minor) / 100).toFixed(2));
		stockQty = 5;
		stockAddress = '';
		stockNotes = '';
		stockOrderResult = null;
		bulkQty = 50;
		targetUnitMajor = Number(((current.source_cost_minor * 0.85) / 100).toFixed(2)).toString();
		bulkNotes = '';
		bulkQuoteResult = null;
		detail = null;

		if (!current.candidate_key) {
			loading = false;
			return;
		}
		const seq = ++reqSeq;
		loading = true;
		api
			.get<MerchantItemDetail>(
				`/sourcing/item-details?key=${encodeURIComponent(current.candidate_key)}&view=merchant`
			)
			.then((res) => {
				if (seq !== reqSeq) return;
				if (res.success && res.data) {
					detail = res.data;
				}
			})
			.catch(() => {
				// Graceful fallback to preview
			})
			.finally(() => {
				if (seq === reqSeq) loading = false;
			});
	});

	async function handleAddToInventory() {
		if (!item || rehosting) return;
		rehosting = true;
		try {
			let permanentImages: string[] = [];
			if (candidateKey) {
				const rehostRes = await api.post<{ image_urls: string[] }>('/merchant/sourcing/rehost-images', {
					candidate_key: candidateKey
				});
				if (rehostRes.success && Array.isArray(rehostRes.data?.image_urls)) {
					permanentImages = rehostRes.data.image_urls.filter(Boolean);
				}
			}
			const fullDescription = [
				detail?.description || '',
				specs.length > 0 ? `\n\nKey Specifications:\n${specs.map((s) => `• ${s}`).join('\n')}` : ''
			]
				.join('')
				.trim();
			const draft = {
				title,
				description: fullDescription,
				brand: brand || '',
				image_urls: permanentImages.length > 0 ? permanentImages : galleryImages,
				cost_price: Number((landedMinor / 100).toFixed(2)),
				price: Number(retailPriceMajor) > 0 ? Number(retailPriceMajor) : Number((item.suggested_price_minor / 100).toFixed(2)),
				meta_title: title.slice(0, 60),
				meta_description: (detail?.description || title).slice(0, 155),
				candidate_key: candidateKey
			};
			if (typeof sessionStorage !== 'undefined') {
				sessionStorage.setItem('kazi_sourcing_product_draft', JSON.stringify(draft));
			}
			toast.success('Product details & photos prepared — opening product editor');
			onClose();
			await goto('/merchant/menu/new?from=sourcing');
		} catch (err) {
			toast.error(err instanceof ApiError ? err.message : 'Failed to prepare product draft');
		} finally {
			rehosting = false;
		}
	}

	async function handlePurchaseStock(e: SubmitEvent) {
		e.preventDefault();
		if (!candidateKey || submittingStock) return;
		if (!Number.isFinite(stockQty) || stockQty < 1) {
			toast.error('Enter a valid stock quantity');
			return;
		}
		submittingStock = true;
		try {
			const res = await api.post<{ order_id: string; order_number: string; status: string }>(
				'/merchant/sourcing/purchase-stock',
				{
					candidate_key: candidateKey,
					quantity: Math.round(stockQty),
					delivery_address: stockAddress.trim(),
					notes: stockNotes.trim()
				}
			);
			if (res.success && res.data) {
				stockOrderResult = { order_number: res.data.order_number, status: res.data.status };
				toast.success(`Stock order ${res.data.order_number} submitted`);
			} else {
				toast.error(res.message || 'Failed to place stock order');
			}
		} catch (err) {
			toast.error(err instanceof ApiError ? err.message : 'Failed to place stock order');
		} finally {
			submittingStock = false;
		}
	}

	async function handleBulkQuote(e: SubmitEvent) {
		e.preventDefault();
		if (!candidateKey || submittingBulk) return;
		if (!Number.isFinite(bulkQty) || bulkQty < 2) {
			toast.error('Enter a valid bulk quantity');
			return;
		}
		const targetNum = Number(targetUnitMajor);
		if (!Number.isFinite(targetNum) || targetNum <= 0) {
			toast.error('Enter a valid target unit price');
			return;
		}
		submittingBulk = true;
		try {
			const res = await api.post<{ order_id: string; order_number: string; status: string }>(
				'/merchant/sourcing/bulk-quote',
				{
					candidate_key: candidateKey,
					quantity: Math.round(bulkQty),
					target_unit_price_minor: Math.round(targetNum * 100),
					notes: bulkNotes.trim()
				}
			);
			if (res.success && res.data) {
				bulkQuoteResult = { order_number: res.data.order_number, status: res.data.status };
				toast.success(`Bulk quote request ${res.data.order_number} sent to KAZI Admin`);
			} else {
				toast.error(res.message || 'Failed to request bulk quote');
			}
		} catch (err) {
			toast.error(err instanceof ApiError ? err.message : 'Failed to request bulk quote');
		} finally {
			submittingBulk = false;
		}
	}
</script>

<svelte:window onkeydown={(e) => e.key === 'Escape' && item && onClose()} />

{#if item}
	<div
		class="fixed inset-0 z-[70] flex justify-end bg-slate-950/65 backdrop-blur-xs"
		transition:fade={{ duration: 150 }}
		onclick={onClose}
		role="presentation"
	>
		<aside
			class="relative flex h-full w-full max-w-xl flex-col bg-background shadow-2xl border-l border-border overflow-hidden"
			transition:fly={{ x: 480, duration: 220 }}
			onclick={(e) => e.stopPropagation()}
			role="dialog"
			aria-modal="true"
			aria-label="Sourcing product inspection and B2B actions"
		>
			<div class="flex items-center justify-between gap-3 border-b border-border px-4 sm:px-5 py-3.5 shrink-0">
				<div class="flex items-center gap-2 min-w-0">
					<span class="inline-flex h-7 w-7 shrink-0 items-center justify-center rounded-xl bg-primary/15 text-primary">
						<Sparkles class="h-4 w-4" />
					</span>
					<div class="min-w-0">
						<p class="text-xs font-black text-foreground truncate">KAZI Verified B2B Sourcing</p>
						<p class="text-[10px] text-muted-foreground">Inspect details, add to inventory, or order wholesale stock</p>
					</div>
				</div>
				<button
					type="button"
					onclick={onClose}
					aria-label="Close panel"
					class="h-9 w-9 shrink-0 rounded-xl bg-muted hover:bg-muted/80 text-muted-foreground flex items-center justify-center cursor-pointer"
				>
					<X class="h-4 w-4" />
				</button>
			</div>

			<div class="flex-1 overflow-y-auto px-4 sm:px-5 py-4 space-y-5">
				<ProductImageGallery images={galleryImages} alt={title} heightClass="h-56 sm:h-64" showThumbnails={true} />

				<div class="space-y-2">
					<div class="flex flex-wrap items-center gap-1.5">
						<span class="inline-flex items-center gap-1 rounded-full bg-emerald-50 dark:bg-emerald-950/60 border border-emerald-200 dark:border-emerald-800 px-2.5 py-0.5 text-[10px] font-bold text-emerald-700 dark:text-emerald-300">
							<ShieldCheck class="h-3 w-3" /> KAZI Verified Sourcing
						</span>
						{#if brand}
							<span class="inline-flex items-center rounded-full bg-muted px-2.5 py-0.5 text-[10px] font-bold text-foreground">{brand}</span>
						{/if}
						{#if originCountry}
							<span class="inline-flex items-center gap-1 rounded-full bg-indigo-50 dark:bg-indigo-950/60 px-2.5 py-0.5 text-[10px] font-bold text-indigo-700 dark:text-indigo-300">
								<Globe2 class="h-3 w-3" /> Origin: {originCountry}
							</span>
						{/if}
						{#if etaLabel}
							<span class="inline-flex items-center gap-1 rounded-full bg-muted px-2.5 py-0.5 text-[10px] font-bold text-muted-foreground">
								<Clock class="h-3 w-3" /> {etaLabel}
							</span>
						{/if}
						{#if detail?.rating && detail.rating > 0}
							<span class="inline-flex items-center gap-1 rounded-full bg-amber-50 dark:bg-amber-950/50 px-2.5 py-0.5 text-[10px] font-bold text-amber-700 dark:text-amber-300">
								<Star class="h-3 w-3 fill-amber-400 text-amber-400" /> {detail.rating.toFixed(1)}
								{#if detail.review_count}({detail.review_count}){/if}
							</span>
						{/if}
					</div>
					<h2 class="text-base font-black text-foreground leading-snug">{title}</h2>
				</div>

				<!-- Landed Cost & Margin Preview -->
				<div class="grid grid-cols-3 gap-2.5 rounded-2xl border border-border bg-muted/50 p-3.5 text-xs">
					<div>
						<span class="block text-[10px] font-bold text-muted-foreground">KAZI Cost</span>
						<span class="font-mono font-black text-foreground">{fmtMinor(costMinor, currency)}</span>
					</div>
					<div>
						<span class="block text-[10px] font-bold text-muted-foreground">Delivery</span>
						{#if deliveryMinor === 0}
							<span class="inline-flex items-center gap-0.5 text-[10px] font-black text-emerald-600 dark:text-emerald-400">
								<Truck class="h-3 w-3" /> Free Delivery
							</span>
						{:else}
							<span class="font-mono font-bold text-foreground">{fmtMinor(deliveryMinor, currency)}</span>
						{/if}
					</div>
					<div>
						<span class="block text-[10px] font-bold text-muted-foreground">Total Landed</span>
						<span class="font-mono font-black text-primary">{fmtMinor(landedMinor, currency)}</span>
					</div>
				</div>

				<!-- 3-Action Switcher -->
				<div class="space-y-3">
					<div class="grid grid-cols-3 gap-1.5 rounded-xl bg-muted p-1">
						<button
							type="button"
							onclick={() => (activeAction = 'inventory')}
							class="flex items-center justify-center gap-1 rounded-lg px-2 py-2 text-[11px] font-bold transition-colors cursor-pointer {activeAction === 'inventory'
								? 'bg-background text-primary shadow-2xs'
								: 'text-muted-foreground hover:text-foreground'}"
						>
							<PackagePlus class="h-3.5 w-3.5 shrink-0" />
							<span class="truncate">Add to Inventory</span>
						</button>
						<button
							type="button"
							onclick={() => (activeAction = 'stock')}
							class="flex items-center justify-center gap-1 rounded-lg px-2 py-2 text-[11px] font-bold transition-colors cursor-pointer {activeAction === 'stock'
								? 'bg-background text-primary shadow-2xs'
								: 'text-muted-foreground hover:text-foreground'}"
						>
							<ShoppingCart class="h-3.5 w-3.5 shrink-0" />
							<span class="truncate">Purchase Stock</span>
						</button>
						<button
							type="button"
							onclick={() => (activeAction = 'bulk')}
							class="flex items-center justify-center gap-1 rounded-lg px-2 py-2 text-[11px] font-bold transition-colors cursor-pointer {activeAction === 'bulk'
								? 'bg-background text-primary shadow-2xs'
								: 'text-muted-foreground hover:text-foreground'}"
						>
							<FileSpreadsheet class="h-3.5 w-3.5 shrink-0" />
							<span class="truncate">Bulk Quote</span>
						</button>
					</div>

					{#if activeAction === 'inventory'}
						<div class="rounded-2xl border border-border bg-card p-4 space-y-3">
							<div class="flex flex-wrap items-end gap-3">
								<div class="flex-1 min-w-[140px] space-y-1">
									<label for="m-retail-price" class="block text-[10px] font-bold uppercase text-muted-foreground">
										Your Retail Price ({currency})
									</label>
									<Input id="m-retail-price" type="number" min="0" step="0.01" bind:value={retailPriceMajor} class="h-9 font-mono text-xs" />
								</div>
								<div class="rounded-xl bg-muted/70 px-3 py-2 text-right text-[11px]">
									<span class="block text-muted-foreground">Est. Profit / Margin</span>
									<span class="font-mono font-black {profitMinor >= 0 ? 'text-emerald-600 dark:text-emerald-400' : 'text-rose-600'}">
										{fmtMinor(profitMinor, currency)} ({marginPct.toFixed(1)}%)
									</span>
								</div>
							</div>
							{#if markupPct > maxMarkupPct + 0.01}
								<p class="text-[11px] font-semibold text-amber-600 dark:text-amber-400">
									Markup is {markupPct.toFixed(1)}% (policy guideline: {maxMarkupPct}%). You can adjust pricing in the full product form.
								</p>
							{/if}
							<Button
								type="button"
								disabled={rehosting}
								onclick={handleAddToInventory}
								class="w-full h-10 rounded-xl bg-primary hover:bg-[#493CE8] text-white text-xs font-bold gap-1.5 cursor-pointer"
							>
								{#if rehosting}
									<Loader2 class="h-4 w-4 animate-spin" />
									<span>Re-hosting Photos &amp; Preparing Draft...</span>
								{:else}
									<PackagePlus class="h-4 w-4" />
									<span>Add to My Inventory (Full Editor)</span>
								{/if}
							</Button>
						</div>
					{:else if activeAction === 'stock'}
						<form onsubmit={handlePurchaseStock} class="rounded-2xl border border-border bg-card p-4 space-y-3">
							{#if stockOrderResult}
								<div class="rounded-xl border border-emerald-200 dark:border-emerald-800 bg-emerald-50 dark:bg-emerald-950/40 p-3 text-xs text-emerald-800 dark:text-emerald-200 flex items-center gap-2">
									<CheckCircle2 class="h-4 w-4 shrink-0" />
									<span>Stock Order <strong>{stockOrderResult.order_number}</strong> created ({stockOrderResult.status}).</span>
								</div>
							{/if}
							<div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
								<div class="space-y-1">
									<label for="m-stock-qty" class="block text-[10px] font-bold uppercase text-muted-foreground">Quantity (Units)</label>
									<Input id="m-stock-qty" type="number" min="1" step="1" bind:value={stockQty} class="h-9 font-mono text-xs" required />
								</div>
								<div class="rounded-xl bg-muted/70 px-3 py-2 text-right text-[11px]">
									<span class="block text-muted-foreground">Est. Stock Total</span>
									<span class="font-mono font-black text-foreground">{fmtMinor(landedMinor * Math.max(1, stockQty || 1), currency)}</span>
								</div>
							</div>
							<div class="space-y-1">
								<label for="m-stock-addr" class="block text-[10px] font-bold uppercase text-muted-foreground">Store Delivery Address</label>
								<Input id="m-stock-addr" type="text" bind:value={stockAddress} placeholder="Leave blank to use your store address" class="h-9 text-xs" />
							</div>
							<div class="space-y-1">
								<label for="m-stock-notes" class="block text-[10px] font-bold uppercase text-muted-foreground">Delivery Notes</label>
								<Input id="m-stock-notes" type="text" bind:value={stockNotes} placeholder="Preferred delivery window or packaging instructions" class="h-9 text-xs" />
							</div>
							<Button type="submit" disabled={submittingStock || !candidateKey} class="w-full h-10 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-bold gap-1.5 cursor-pointer">
								{#if submittingStock}
									<Loader2 class="h-4 w-4 animate-spin" />
									<span>Submitting Stock Order...</span>
								{:else}
									<ShoppingCart class="h-4 w-4" />
									<span>Purchase Stock for My Store</span>
								{/if}
							</Button>
						</form>
					{:else}
						<form onsubmit={handleBulkQuote} class="rounded-2xl border border-border bg-card p-4 space-y-3">
							{#if bulkQuoteResult}
								<div class="rounded-xl border border-emerald-200 dark:border-emerald-800 bg-emerald-50 dark:bg-emerald-950/40 p-3 text-xs text-emerald-800 dark:text-emerald-200 flex items-center gap-2">
									<CheckCircle2 class="h-4 w-4 shrink-0" />
									<span>Bulk Quote <strong>{bulkQuoteResult.order_number}</strong> requested ({bulkQuoteResult.status}).</span>
								</div>
							{/if}
							<div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
								<div class="space-y-1">
									<label for="m-bulk-qty" class="block text-[10px] font-bold uppercase text-muted-foreground">Bulk Quantity</label>
									<Input id="m-bulk-qty" type="number" min="2" step="1" bind:value={bulkQty} class="h-9 font-mono text-xs" required />
								</div>
								<div class="space-y-1">
									<label for="m-bulk-target" class="block text-[10px] font-bold uppercase text-muted-foreground">Target Unit Price ({currency})</label>
									<Input id="m-bulk-target" type="number" min="0" step="0.01" bind:value={targetUnitMajor} placeholder={`e.g. ${(costMinor / 100).toFixed(2)}`} class="h-9 font-mono text-xs" required />
								</div>
							</div>
							<div class="space-y-1">
								<label for="m-bulk-notes" class="block text-[10px] font-bold uppercase text-muted-foreground">Wholesale Requirements / Notes</label>
								<Input id="m-bulk-notes" type="text" bind:value={bulkNotes} placeholder="Target delivery timeline, packaging, or recurring volume" class="h-9 text-xs" />
							</div>
							<Button type="submit" disabled={submittingBulk || !candidateKey} class="w-full h-10 rounded-xl bg-indigo-600 hover:bg-indigo-700 text-white text-xs font-bold gap-1.5 cursor-pointer">
								{#if submittingBulk}
									<Loader2 class="h-4 w-4 animate-spin" />
									<span>Sending Bulk Quote Request...</span>
								{:else}
									<FileSpreadsheet class="h-4 w-4" />
									<span>Request Bulk Quote from KAZI</span>
								{/if}
							</Button>
						</form>
					{/if}
				</div>

				<!-- Description & Specs -->
				{#if loading}
					<div class="space-y-2.5 animate-pulse">
						<div class="h-3.5 w-32 rounded bg-muted"></div>
						<div class="h-3 w-full rounded bg-muted"></div>
						<div class="h-3 w-5/6 rounded bg-muted"></div>
						<div class="h-8 w-full rounded-xl bg-muted"></div>
					</div>
				{:else}
					{#if detail?.description}
						<div class="space-y-1.5">
							<h3 class="text-xs font-black uppercase tracking-wider text-muted-foreground">Product Description</h3>
							<p class="text-xs leading-relaxed text-foreground/85 whitespace-pre-line">{detail.description}</p>
						</div>
					{/if}
					{#if specs.length > 0}
						<div class="space-y-1.5">
							<h3 class="text-xs font-black uppercase tracking-wider text-muted-foreground">Specifications</h3>
							<ul class="space-y-1.5">
								{#each specs as spec, idx (idx)}
									<li class="flex items-start gap-2 rounded-xl bg-muted/50 border border-border/60 px-3 py-2 text-xs text-foreground">
										<CheckCircle2 class="h-3.5 w-3.5 text-emerald-500 shrink-0 mt-0.5" />
										<span>{spec}</span>
									</li>
								{/each}
							</ul>
						</div>
					{/if}
				{/if}
			</div>
		</aside>
	</div>
{/if}
