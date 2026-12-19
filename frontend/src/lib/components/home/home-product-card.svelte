<script lang="ts">
	import { Globe, MapPin, Plus, Repeat, Star, Store } from 'lucide-svelte';
	import ProductImage from '$lib/components/food/product-image.svelte';
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import { countryFlag, countryName } from '$lib/data/countries';
	import { cart } from '$lib/stores/cart.svelte';
	import { cartDrawer } from '$lib/stores/cart-drawer.svelte';
	import { isFoodVertical } from '$lib/utils/food-vertical';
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

	// Quick add straight from the rail card: adds one unit, then opens the mini-cart sidebar
	// instead of navigating away, so the shopper sees it landed without losing their place.
	function quickAddToCart() {
		cart.addItem(
			product.merchant_id,
			product.merchant_name,
			{ id: product.id, name: product.name, price: product.price / 100, currency: product.currency, image: product.image_urls?.[0] || '' },
			1,
			[],
			[],
			undefined,
			undefined,
			undefined,
			isFoodVertical(product.business_type)
		);
		cartDrawer.openCart();
	}
</script>

<div class="home-product {className}">
	<a href={`/products/${product.id}`} class="home-product-link" data-sveltekit-preload-data="hover">
		<div class="relative">
			<ProductImage src={product.image_urls?.[0]} alt={name} ratio="4 / 3" />
			<div class="home-product-badges">
				{#if product.reason === 'reorder'}
					<span class="home-product-badge"><Repeat class="h-3 w-3" aria-hidden="true" />{t('ui_order_again')}</span>
				{/if}
				{#if product.is_global}
					<span class="home-product-badge home-product-badge-dark"><Globe class="h-3 w-3" aria-hidden="true" />{t('global_delivery')}</span>
				{:else if product.is_local && km}
					<span class="home-product-badge home-product-badge-dark"><MapPin class="h-3 w-3" aria-hidden="true" />{km}</span>
				{/if}
			</div>
		</div>
		<div class="space-y-1 p-3.5 pb-0">
			<h3 class="line-clamp-1 text-sm font-extrabold text-foreground">{name}</h3>
			<p class="flex items-center gap-1.5 text-xs text-muted-foreground"><Store class="h-3 w-3 shrink-0" aria-hidden="true" /><span class="line-clamp-1">{product.merchant_name}</span></p>
			{#if product.country_of_origin}
				<p class="text-[11px] text-muted-foreground" title={t('ui_country_of_origin')}>{countryFlag(product.country_of_origin)} {t('ui_made_in')} {countryName(product.country_of_origin, isBn ? 'bn' : 'en')}</p>
			{/if}
			<div class="flex items-center justify-between gap-2 pt-0.5">
				<span class="text-sm font-black text-foreground">{price}</span>
				{#if product.rating_count > 0}
					<span class="inline-flex items-center gap-1 text-xs font-bold text-foreground"><Star class="h-3 w-3 fill-amber-400 text-amber-400" aria-hidden="true" />{product.rating_avg.toFixed(1)}</span>
				{/if}
			</div>
		</div>
	</a>
	<div class="p-3.5 pt-2">
		<button
			type="button"
			onclick={quickAddToCart}
			class="home-product-add-btn"
			aria-label={`${t('ui_add_to_cart')}: ${name}`}
		>
			<Plus class="h-3.5 w-3.5" aria-hidden="true" />
			{t('ui_add_to_cart')}
		</button>
	</div>
</div>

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
	.home-product-link {
		display: block;
		color: inherit;
	}
	.home-product-link:focus-visible {
		outline: 2px solid var(--color-ring);
		outline-offset: -3px;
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
	.home-product-add-btn {
		display: flex;
		align-items: center;
		justify-content: center;
		gap: 0.25rem;
		width: fit-content;
		margin-left: auto;
		padding: 0.375rem 0.75rem;
		border-radius: 9999px;
		font-size: 0.6875rem;
		font-weight: 800;
		color: var(--color-primary-foreground);
		background: var(--color-primary);
		cursor: pointer;
		transition: transform 0.15s ease, filter 0.15s ease;
	}
	.home-product-add-btn:hover {
		filter: brightness(1.08);
	}
	.home-product-add-btn:active {
		transform: scale(0.97);
	}
	@media (prefers-reduced-motion: reduce) {
		.home-product,
		.home-product:hover {
			transition: none;
			transform: none;
		}
	}
</style>
