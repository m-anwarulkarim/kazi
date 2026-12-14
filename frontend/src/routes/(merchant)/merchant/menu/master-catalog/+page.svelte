<script lang="ts">
	import { onMount } from 'svelte';
	import { t } from '$lib/i18n/index.svelte.js';
	import {
		ArrowLeft,
		Search,
		Package,
		Plus,
		CheckCircle2,
		Barcode,
		Tag,
		X,
		Loader2,
		Globe2
	} from 'lucide-svelte';
	import { api } from '$lib/api';
	import { mediaUrl } from '$lib/utils/media-url';
	import { country } from '$lib/stores/country.svelte';
	import { formatPrice } from '$lib/i18n/index.svelte.js';
	import { toast } from 'svelte-sonner';
	import { merchantStore } from '../../_lib/merchant.svelte';

	interface MasterCatalogItem {
		id: string;
		master_category_id?: string | null;
		category_name?: string;
		vertical: string;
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
		already_added: boolean;
	}

	let items = $state<MasterCatalogItem[]>([]);
	let loading = $state(true);
	let search = $state('');

	// Adopt drawer state
	let adoptTarget = $state<MasterCatalogItem | null>(null);
	let adoptPrice = $state('');
	let adoptStock = $state('20');
	let adoptAvailable = $state(true);
	let adopting = $state(false);

	const storeCurrency = $derived(
		(merchantStore.merchant as unknown as { currency?: string })?.currency || country.current.currency
	);

	const storeVerticalLabel = $derived.by(() => {
		const bt = ((merchantStore.merchant as unknown as { business_type?: string })?.business_type || '').toLowerCase();
		if (['restaurant', 'cafe', 'cafe_tea', 'bakery', 'cloud_kitchen', 'food', 'dessert', 'sweet_shop'].includes(bt)) {
			return 'Food & Dining';
		}
		if (['pharmacy', 'medical', 'healthcare', 'medicine'].includes(bt)) {
			return 'Pharmacy';
		}
		if (['grocery', 'supermarket', 'super_store', 'mart', 'grocery_mart', 'dark_store'].includes(bt)) {
			return 'Grocery & Mart';
		}
		if (['convenience', 'convenience_store', 'retail', 'retail_shop'].includes(bt)) {
			return 'Retail & Convenience';
		}
		if (['fashion', 'apparel'].includes(bt)) return 'Fashion';
		if (['electronics', 'gadgets'].includes(bt)) return 'Electronics';
		return merchantStore.terminology?.portalTitle || 'Your Store Vertical';
	});

	async function loadCatalog() {
		loading = true;
		try {
			const qs = search.trim() ? `?search=${encodeURIComponent(search.trim())}` : '';
			const res = await api.get<MasterCatalogItem[]>(`/restaurants/my/master-catalog${qs}`);
			items = Array.isArray(res.data) ? res.data : [];
		} catch (err: unknown) {
			toast.error((err as Error)?.message || 'Failed to load Master Catalog');
		} finally {
			loading = false;
		}
	}

	onMount(() => {
		void loadCatalog();
	});

	function openAdoptDrawer(item: MasterCatalogItem) {
		adoptTarget = item;
		adoptPrice = item.default_price ? (item.default_price / 100).toFixed(2) : '';
		adoptStock = '20';
		adoptAvailable = true;
	}

	async function confirmAdopt() {
		if (!adoptTarget) return;
		const parsedPrice = Number.parseFloat(adoptPrice);
		if (Number.isNaN(parsedPrice) || parsedPrice < 0) {
			toast.error(t('md_enter_valid_price'));
			return;
		}
		adopting = true;
		try {
			await api.post('/restaurants/my/master-catalog/adopt', {
				master_product_id: adoptTarget.id,
				price: parsedPrice,
				stock_quantity: Math.max(0, Number.parseInt(adoptStock, 10) || 0),
				is_available: adoptAvailable
			});
			toast.success(`"${adoptTarget.name}" added to your store!`);
			items = items.map((it) => (it.id === adoptTarget?.id ? { ...it, already_added: true } : it));
			adoptTarget = null;
		} catch (err: unknown) {
			toast.error((err as Error)?.message || 'Failed to add product to store');
		} finally {
			adopting = false;
		}
	}
</script>

<svelte:head>
	<title>Pick from Master Catalog | KAZI Merchant</title>
</svelte:head>

<div class="mx-auto max-w-6xl space-y-6 pb-12">
	<!-- Header -->
	<div class="flex flex-wrap items-center justify-between gap-3">
		<div class="flex items-center gap-3 min-w-0">
			<a
				href="/merchant/menu"
				class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl border border-border bg-background text-foreground hover:bg-muted"
			>
				<ArrowLeft class="h-4 w-4" />
			</a>
			<div class="min-w-0">
				<h1 class="flex flex-wrap items-center gap-2 text-lg font-bold text-foreground sm:text-xl">
					<Globe2 class="h-5 w-5 text-emerald-600" />
					<span>Pick from Global Master Catalog</span>
					<span class="inline-flex items-center rounded-full border border-emerald-200 bg-emerald-50 px-2.5 py-0.5 text-[11px] font-semibold text-emerald-700">
						Filtered for: {storeVerticalLabel}
					</span>
				</h1>
				<p class="text-xs text-muted-foreground">
					Add pre-configured products to {merchantStore.merchant?.name || 'your store'} in one click — you control your own price &amp; stock.
				</p>
			</div>
		</div>
	</div>

	<!-- Search bar -->
	<div class="flex items-center gap-2 rounded-2xl border border-border bg-background p-3 shadow-xs">
		<div class="relative flex-1">
			<Search class="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
			<input
				type="text"
				bind:value={search}
				onkeydown={(e) => e.key === 'Enter' && loadCatalog()}
				placeholder="Search by product name, brand, SKU, or barcode..."
				class="w-full rounded-xl border border-border py-2 pl-9 pr-3 text-sm focus:border-emerald-500 focus:outline-none"
			/>
		</div>
		<button
			type="button"
			onclick={() => loadCatalog()}
			class="rounded-xl bg-background px-4 py-2 text-sm font-semibold text-white hover:bg-muted"
		>
			Search
		</button>
	</div>

	<!-- Grid -->
	{#if loading}
		<div class="flex items-center justify-center rounded-2xl border border-border bg-background py-16">
			<Loader2 class="h-6 w-6 animate-spin text-emerald-600" />
		</div>
	{:else if items.length === 0}
		<div class="rounded-2xl border border-dashed border-border bg-background py-16 text-center">
			<Package class="mx-auto h-10 w-10 text-muted-foreground" />
			<p class="mt-3 text-sm font-semibold text-foreground">No master catalog products available yet</p>
			<p class="mt-1 text-xs text-muted-foreground">You can still add custom items directly from your store menu.</p>
		</div>
	{:else}
		<div class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
			{#each items as item (item.id)}
				<div class="flex flex-col justify-between rounded-2xl border border-border bg-background p-4 shadow-2xs transition hover:border-emerald-200">
					<div class="flex items-start gap-3">
						{#if item.images?.[0]}
							<img
								src={mediaUrl(item.images[0])}
								alt={item.name}
								class="h-16 w-16 shrink-0 rounded-xl border border-border object-cover"
							/>
						{:else}
							<div class="flex h-16 w-16 shrink-0 items-center justify-center rounded-xl bg-muted text-muted-foreground">
								<Package class="h-6 w-6" />
							</div>
						{/if}
						<div class="min-w-0 flex-1">
							<p class="line-clamp-2 text-sm font-bold text-foreground">{item.name}</p>
							{#if item.brand}
								<p class="text-xs font-medium text-muted-foreground">{item.brand}</p>
							{/if}
							{#if item.category_name}
								<span class="mt-1 inline-block rounded-md bg-muted px-2 py-0.5 text-[11px] font-medium text-muted-foreground">
									{item.category_name}
								</span>
							{/if}
						</div>
					</div>

					<div class="mt-3 flex flex-wrap items-center gap-2 text-[11px] text-muted-foreground">
						{#if item.sku}
							<span class="inline-flex items-center gap-1 rounded bg-muted px-1.5 py-0.5"><Tag class="h-3 w-3" /> {item.sku}</span>
						{/if}
						{#if item.barcode}
							<span class="inline-flex items-center gap-1 rounded bg-muted px-1.5 py-0.5 font-mono"><Barcode class="h-3 w-3" /> {item.barcode}</span>
						{/if}
					</div>

					<div class="mt-4 flex items-center justify-between border-t border-border pt-3">
						<div>
							<p class="text-[11px] text-muted-foreground">Suggested</p>
							<p class="text-sm font-bold text-foreground">{formatPrice(item.default_price / 100, storeCurrency)}</p>
						</div>
						{#if item.already_added}
							<span class="inline-flex items-center gap-1 rounded-xl bg-emerald-50 px-3 py-1.5 text-xs font-semibold text-emerald-700">
								<CheckCircle2 class="h-3.5 w-3.5" />
								Added
							</span>
						{:else}
							<button
								type="button"
								onclick={() => openAdoptDrawer(item)}
								class="inline-flex items-center gap-1.5 rounded-xl bg-emerald-600 px-3.5 py-2 text-xs font-semibold text-white hover:bg-emerald-700"
							>
								<Plus class="h-3.5 w-3.5" />
								Add to My Store
							</button>
						{/if}
					</div>
				</div>
			{/each}
		</div>
	{/if}
</div>

<!-- 1-Click Add to My Store Drawer -->
{#if adoptTarget}
	<div class="fixed inset-0 z-50 flex justify-end bg-background/50 backdrop-blur-xs">
		<div class="flex h-full w-full max-w-md flex-col bg-background shadow-2xl">
			<div class="flex items-center justify-between border-b border-border px-5 py-4">
				<h2 class="text-base font-bold text-foreground">Add to My Store</h2>
				<button type="button" onclick={() => (adoptTarget = null)} class="rounded-lg p-1 text-muted-foreground hover:bg-muted">
					<X class="h-5 w-5" />
				</button>
			</div>

			<div class="flex-1 space-y-4 overflow-y-auto p-5">
				<div class="flex items-center gap-3 rounded-xl border border-border bg-muted p-3">
					{#if adoptTarget.images?.[0]}
						<img src={mediaUrl(adoptTarget.images[0])} alt={adoptTarget.name} class="h-14 w-14 rounded-lg object-cover" />
					{:else}
						<div class="flex h-14 w-14 items-center justify-center rounded-lg bg-background text-muted-foreground">
							<Package class="h-6 w-6" />
						</div>
					{/if}
					<div class="min-w-0">
						<p class="font-bold text-foreground">{adoptTarget.name}</p>
						{#if adoptTarget.brand}
							<p class="text-xs text-muted-foreground">{adoptTarget.brand}</p>
						{/if}
					</div>
				</div>

				<div>
					<label class="mb-1 block text-xs font-semibold text-foreground">
						Your Selling Price ({storeCurrency}) *
					</label>
					<input
						type="number"
						step="0.01"
						min="0"
						bind:value={adoptPrice}
						class="w-full rounded-xl border border-border px-3 py-2.5 text-sm font-semibold focus:border-emerald-500 focus:outline-none"
					/>
				</div>

				<div>
					<label class="mb-1 block text-xs font-semibold text-foreground">Initial Stock Quantity *</label>
					<input
						type="number"
						min="0"
						bind:value={adoptStock}
						class="w-full rounded-xl border border-border px-3 py-2.5 text-sm focus:border-emerald-500 focus:outline-none"
					/>
				</div>

				<label class="flex cursor-pointer items-center gap-2 rounded-xl border border-border p-3 text-sm font-medium text-foreground">
					<input type="checkbox" bind:checked={adoptAvailable} class="h-4 w-4 rounded border-border text-emerald-600" />
					Immediately available for customers to order
				</label>
			</div>

			<div class="flex items-center justify-end gap-2 border-t border-border bg-muted px-5 py-4">
				<button
					type="button"
					onclick={() => (adoptTarget = null)}
					class="rounded-xl border border-border bg-background px-4 py-2 text-sm font-medium text-foreground hover:bg-muted"
				>
					Cancel
				</button>
				<button
					type="button"
					onclick={confirmAdopt}
					disabled={adopting}
					class="inline-flex items-center gap-2 rounded-xl bg-emerald-600 px-5 py-2 text-sm font-semibold text-white hover:bg-emerald-700 disabled:opacity-50"
				>
					{#if adopting}<Loader2 class="h-4 w-4 animate-spin" />{/if}
					Add to Store
				</button>
			</div>
		</div>
	</div>
{/if}
