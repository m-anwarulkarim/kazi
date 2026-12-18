<script lang="ts">
	import { page } from '$app/state';
	import { api } from '$lib/api';
	import { userLocation } from '$lib/stores/location.svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import HomeProductCard from '$lib/components/home/home-product-card.svelte';
	import type { HomeProduct } from '$lib/components/home/home-types';
	import ProductDetailMedia from './_components/ProductDetailMedia.svelte';
	import ProductMerchantCard, { type ProductMerchantInfo } from './_components/ProductMerchantCard.svelte';
	import ProductOrderPanel from './_components/ProductOrderPanel.svelte';
	import ProductDetailTabs from '$lib/components/product/ProductDetailTabs.svelte';
	import { ArrowLeft, ArrowRight, Loader2, PackageX } from 'lucide-svelte';

	interface DetailPayload {
		is_food_item?: boolean;
		product: any;
		merchant: ProductMerchantInfo;
		modifier_groups: any[];
		variants: any[];
		addons: any[];
		more_from_store: HomeProduct[];
		similar_products: HomeProduct[];
	}

	let loading = $state(true);
	let notFound = $state(false);
	let detail = $state<DetailPayload | null>(null);
	let lastLoadedId = $state('');

	async function loadProduct(id: string) {
		if (!id) return;
		loading = true;
		notFound = false;
		try {
			const params = new URLSearchParams();
			if (userLocation.lat && userLocation.lng) {
				params.set('lat', String(userLocation.lat));
				params.set('lng', String(userLocation.lng));
			}
			const qs = params.toString() ? `?${params.toString()}` : '';
			const res = await api.get<DetailPayload>(`/products/${encodeURIComponent(id)}${qs}`);
			if (res.success && res.data?.product) {
				detail = res.data;
			} else {
				detail = null;
				notFound = true;
			}
		} catch {
			detail = null;
			notFound = true;
		} finally {
			loading = false;
		}
	}

	$effect(() => {
		const id = page.params.id || '';
		if (id && id !== lastLoadedId) {
			lastLoadedId = id;
			void loadProduct(id);
		}
	});
</script>

<svelte:head>
	<title>{detail?.product?.name ? `${detail.product.name} | KAZI` : 'Product Details | KAZI'}</title>
</svelte:head>

<div class="mx-auto max-w-6xl px-4 sm:px-6 lg:px-8 py-6 sm:py-8 space-y-8">
	<div class="flex flex-wrap items-center justify-between gap-2">
		{#if detail?.merchant}
			<Button
				variant="outline"
				size="sm"
				href={`/restaurants/${detail.merchant.slug || detail.merchant.id}`}
				class="h-9 rounded-xl text-xs font-bold gap-1.5"
			>
				<ArrowLeft class="h-3.5 w-3.5" />
				<span>Back to {detail.merchant.name}</span>
			</Button>
		{:else}
			<Button variant="outline" size="sm" href="/" class="h-9 rounded-xl text-xs font-bold gap-1.5">
				<ArrowLeft class="h-3.5 w-3.5" />
				<span>Back to Home</span>
			</Button>
		{/if}
	</div>

	{#if loading}
		<div class="flex flex-col items-center justify-center py-24 gap-3 text-sm text-slate-500">
			<Loader2 class="h-7 w-7 animate-spin text-[#5845eb]" />
			<span>Loading product details...</span>
		</div>
	{:else if notFound || !detail}
		<div class="rounded-2xl border border-dashed border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-900 p-12 text-center space-y-3">
			<PackageX class="h-10 w-10 text-slate-400 mx-auto" />
			<h2 class="text-lg font-black text-slate-900 dark:text-white">Product Not Available</h2>
			<p class="text-xs text-slate-500">This item may have been removed or is currently unavailable.</p>
			<Button href="/" class="rounded-xl bg-[#5845eb] hover:bg-[#4937d6] text-white text-xs font-bold">
				Browse Homepage
			</Button>
		</div>
	{:else}
		<!-- Main 2-Column Product Detail Grid -->
		<div class="grid grid-cols-1 lg:grid-cols-12 gap-6 lg:gap-8 items-start">
			<div class="lg:col-span-5">
				<ProductDetailMedia
					images={detail.product.image_urls || []}
					alt={detail.product.name}
					videoUrl={detail.product.video_url || ''}
					reelId={detail.product.reel_id || null}
				/>
			</div>

			<div class="lg:col-span-7 space-y-5">
				<ProductOrderPanel
					product={detail.product}
					merchant={detail.merchant}
					isFood={Boolean(detail.is_food_item)}
					modifierGroups={detail.modifier_groups || []}
					variants={detail.variants || []}
					addons={detail.addons || []}
				/>

				<ProductMerchantCard merchant={detail.merchant} />
			</div>
		</div>

		<!-- Structured Product Details Tabs -->
		<ProductDetailTabs product={detail.product} merchant={detail.merchant} />

		<!-- More from this Store -->
		{#if (detail.more_from_store || []).length > 0}
			<section class="space-y-3 pt-4 border-t border-slate-200/80 dark:border-slate-800">
				<div class="flex items-center justify-between gap-2">
					<h2 class="text-lg font-black text-slate-900 dark:text-white">
						More from {detail.merchant.name}
					</h2>
					<Button
						variant="ghost"
						size="sm"
						href={`/restaurants/${detail.merchant.slug || detail.merchant.id}`}
						class="text-xs font-bold text-[#5845eb] gap-1"
					>
						<span>View Full Store Menu</span>
						<ArrowRight class="h-3.5 w-3.5" />
					</Button>
				</div>
				<div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-6 gap-3">
					{#each detail.more_from_store as item (item.id)}
						<HomeProductCard product={item} />
					{/each}
				</div>
			</section>
		{/if}

		<!-- Recommended Similar Products (strictly hidden on cooked restaurant food pages) -->
		{#if !detail.is_food_item && (detail.similar_products || []).length > 0}
			<section class="space-y-3 pt-4 border-t border-slate-200/80 dark:border-slate-800">
				<h2 class="text-lg font-black text-slate-900 dark:text-white">
					Recommended Similar Products
				</h2>
				<div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-6 gap-3">
					{#each detail.similar_products as item (item.id)}
						<HomeProductCard product={item} />
					{/each}
				</div>
			</section>
		{/if}
	{/if}
</div>
