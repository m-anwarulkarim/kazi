<script lang="ts">
	import { MapPin, Repeat, Sparkles, Star, Store } from 'lucide-svelte';
	import ProductImage from '$lib/components/food/product-image.svelte';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import type { HomeStore } from './home-types';

	/** One store in a homepage rail. Surface, border and accent come from the active theme's tokens. */
	let { store, class: className = '' }: { store: HomeStore; class?: string } = $props();

	const isBn = $derived(i18n.isBangla);
	const typeLabel = $derived(isBn ? store.type_label_bn || store.type_label_en : store.type_label_en);
	const km = $derived(
		store.distance_km == null ? '' : store.distance_km < 1 ? `${Math.round(store.distance_km * 1000)} m` : `${store.distance_km.toFixed(1)} km`
	);
	const reasonLabel = $derived(
		store.reason === 'reorder' ? (isBn ? 'আবার অর্ডার' : 'Order again') : store.reason === 'your_type' ? (isBn ? 'আপনার জন্য' : 'For you') : ''
	);
</script>

<a href={`/restaurants/${store.slug}`} class="home-store {className}" data-sveltekit-preload-data="hover">
	<div class="home-store-media">
		<ProductImage src={store.cover_url || store.logo_url} alt="" ratio="16 / 10" />
		{#if reasonLabel}
			<span class="home-store-chip">
				{#if store.reason === 'reorder'}<Repeat class="h-3 w-3" aria-hidden="true" />{:else}<Sparkles class="h-3 w-3" aria-hidden="true" />{/if}
				{reasonLabel}
			</span>
		{/if}
		{#if store.logo_url}
			<img src={store.logo_url} alt="" width="40" height="40" loading="lazy" decoding="async" class="home-store-logo" />
		{/if}
	</div>
	<div class="space-y-1 p-3.5">
		<h3 class="line-clamp-1 text-sm font-extrabold text-foreground">{store.name}</h3>
		<p class="flex items-center gap-1.5 text-xs text-muted-foreground">
			<Store class="h-3 w-3 shrink-0" aria-hidden="true" /><span class="line-clamp-1">{typeLabel}</span>
		</p>
		<div class="flex items-center gap-3 pt-0.5 text-xs">
			{#if store.rating_count > 0}
				<span class="inline-flex items-center gap-1 font-bold text-foreground"><Star class="h-3 w-3 fill-amber-400 text-amber-400" aria-hidden="true" />{store.rating_avg.toFixed(1)}</span>
			{/if}
			{#if km}
				<span class="inline-flex items-center gap-1 text-muted-foreground"><MapPin class="h-3 w-3" aria-hidden="true" />{km}</span>
			{/if}
		</div>
	</div>
</a>

<style>
	.home-store {
		display: block;
		overflow: hidden;
		border-radius: 1.25rem;
		color: var(--color-card-foreground);
		background: var(--glass-fill, var(--color-card));
		border: 1px solid var(--glass-line, var(--color-border));
		box-shadow: var(--glass-sheen, 0 1px 2px rgb(0 0 0 / 0.04));
		transition: transform 0.25s ease, border-color 0.25s ease, box-shadow 0.25s ease;
	}
	.home-store:hover {
		transform: translate3d(0, -3px, 0);
		border-color: color-mix(in oklab, var(--color-primary) 50%, transparent);
		box-shadow: 0 12px 28px color-mix(in oklab, var(--color-primary) 18%, transparent);
	}
	.home-store:focus-visible {
		outline: 2px solid var(--color-ring);
		outline-offset: 3px;
	}
	.home-store-media {
		position: relative;
	}
	.home-store-chip {
		position: absolute;
		left: 0.625rem;
		top: 0.625rem;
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
	.home-store-logo {
		position: absolute;
		right: 0.625rem;
		bottom: -1.25rem;
		width: 2.5rem;
		height: 2.5rem;
		border-radius: 0.75rem;
		object-fit: cover;
		background: var(--color-card);
		border: 2px solid var(--color-card);
		box-shadow: 0 2px 8px rgb(0 0 0 / 0.18);
	}
	@media (prefers-reduced-motion: reduce) {
		.home-store,
		.home-store:hover {
			transition: none;
			transform: none;
		}
	}
</style>
