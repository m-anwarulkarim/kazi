<script lang="ts">
	import { Globe, MapPin, Repeat, Star, Store } from 'lucide-svelte';
	import ProductImage from '$lib/components/food/product-image.svelte';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { countryFlag, countryName } from '$lib/data/countries';
	import type { HomeProduct } from './home-types';

	/** One product in a Global or Collection rail. Colours come from the active theme's tokens. */
	let { product, class: className = '' }: { product: HomeProduct; class?: string } = $props();

	const isBn = $derived(i18n.isBangla);
	const name = $derived(isBn && product.name_bn ? product.name_bn : product.name);
	// The price is in the store's currency; show it in the viewer's currency (live rates, with its symbol).
	const price = $derived(i18n.formatMinorPrice(product.price, product.currency));
	const km = $derived(
		product.distance_km == null ? '' : product.distance_km < 1 ? `${Math.round(product.distance_km * 1000)} m` : `${product.distance_km.toFixed(1)} km`
	);
</script>

<a href={`/restaurants/${product.merchant_slug || product.merchant_id}?product=${product.id}`} class="home-product {className}" data-sveltekit-preload-data="hover">
	<div class="relative">
		<ProductImage src={product.image_urls?.[0]} alt={name} ratio="4 / 3" />
		<div class="home-product-badges">
			{#if product.reason === 'reorder'}
				<span class="home-product-badge"><Repeat class="h-3 w-3" aria-hidden="true" />{isBn ? 'আবার অর্ডার' : 'Order again'}</span>
			{/if}
			{#if product.is_global}
				<span class="home-product-badge home-product-badge-dark"><Globe class="h-3 w-3" aria-hidden="true" />{isBn ? 'গ্লোবাল' : 'Global'}</span>
			{:else if product.is_local && km}
				<span class="home-product-badge home-product-badge-dark"><MapPin class="h-3 w-3" aria-hidden="true" />{km}</span>
			{/if}
		</div>
	</div>
	<div class="space-y-1 p-3.5">
		<h3 class="line-clamp-1 text-sm font-extrabold text-foreground">{name}</h3>
		<p class="flex items-center gap-1.5 text-xs text-muted-foreground"><Store class="h-3 w-3 shrink-0" aria-hidden="true" /><span class="line-clamp-1">{product.merchant_name}</span></p>
		{#if product.country_of_origin}
			<p class="text-[11px] text-muted-foreground" title={isBn ? 'উৎপত্তির দেশ' : 'Country of origin'}>{countryFlag(product.country_of_origin)} {isBn ? 'তৈরি:' : 'Made in'} {countryName(product.country_of_origin, isBn ? 'bn' : 'en')}</p>
		{/if}
		<div class="flex items-center justify-between gap-2 pt-0.5">
			<span class="text-sm font-black text-foreground">{price}</span>
			{#if product.rating_count > 0}
				<span class="inline-flex items-center gap-1 text-xs font-bold text-foreground"><Star class="h-3 w-3 fill-amber-400 text-amber-400" aria-hidden="true" />{product.rating_avg.toFixed(1)}</span>
			{/if}
		</div>
	</div>
</a>

<style>
	.home-product {
		display: block;
		overflow: hidden;
		border-radius: 1.25rem;
		color: var(--color-card-foreground);
		background: var(--glass-fill, var(--color-card));
		border: 1px solid var(--glass-line, var(--color-border));
		box-shadow: var(--glass-sheen, 0 1px 2px rgb(0 0 0 / 0.04));
		transition: transform 0.25s ease, border-color 0.25s ease, box-shadow 0.25s ease;
	}
	.home-product:hover {
		transform: translate3d(0, -3px, 0);
		border-color: color-mix(in oklab, var(--color-primary) 50%, transparent);
		box-shadow: 0 12px 28px color-mix(in oklab, var(--color-primary) 18%, transparent);
	}
	.home-product:focus-visible {
		outline: 2px solid var(--color-ring);
		outline-offset: 3px;
	}
	.home-product-badges {
		position: absolute;
		left: 0.5rem;
		top: 0.5rem;
		display: flex;
		flex-wrap: wrap;
		gap: 0.25rem;
	}
	.home-product-badge {
		display: inline-flex;
		align-items: center;
		gap: 0.25rem;
		padding: 0.1875rem 0.5rem;
		border-radius: 9999px;
		font-size: 0.625rem;
		font-weight: 800;
		color: var(--color-primary-foreground);
		background: var(--color-primary);
	}
	.home-product-badge-dark {
		color: #fff;
		background: rgb(0 0 0 / 0.65);
	}
	@media (prefers-reduced-motion: reduce) {
		.home-product,
		.home-product:hover {
			transition: none;
			transform: none;
		}
	}
</style>
