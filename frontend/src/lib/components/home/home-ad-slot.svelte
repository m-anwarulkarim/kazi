<script lang="ts">
	import { api } from '$lib/api';
	import SponsoredBannerAds from '$lib/components/ads/sponsored-banner-ads.svelte';
	import SponsoredFeaturedRow from '$lib/components/ads/sponsored-featured-row.svelte';
	import { country } from '$lib/stores/country.svelte';
	import { userLocation } from '$lib/stores/location.svelte';

	/**
	 * A homepage ad slot. Ads come from the one ad system (admin and merchant campaigns alike) and are
	 * already filtered by country, city, schedule and frequency cap on the server. A slot with no ad takes no space.
	 */
	let { placement = 'banner', limit = 3 }: { placement?: 'banner' | 'featured'; limit?: number } = $props();

	// eslint-disable-next-line @typescript-eslint/no-explicit-any
	let ads = $state<any[]>([]);
	let root = $state<HTMLElement | null>(null);
	let visible = $state(false);
	let seq = 0;

	$effect(() => {
		if (!root || visible) return;
		if (typeof IntersectionObserver === 'undefined') {
			visible = true;
			return;
		}
		const io = new IntersectionObserver(
			(e) => {
				if (e.some((x) => x.isIntersecting)) {
					visible = true;
					io.disconnect();
				}
			},
			{ rootMargin: '300px 0px' }
		);
		io.observe(root);
		return () => io.disconnect();
	});

	$effect(() => {
		if (!visible) return;
		const mine = ++seq;
		const params = new URLSearchParams({
			type: placement,
			limit: String(limit),
			country: (country.code || 'BD').toUpperCase(),
			city: userLocation.areaName || '',
			device: 'web'
		});
		if (Number.isFinite(userLocation.lat) && Number.isFinite(userLocation.lng)) {
			params.set('lat', String(userLocation.lat));
			params.set('lng', String(userLocation.lng));
		}
		api
			.get<unknown[]>(`/ads/active?${params}`)
			.then((res) => {
				if (mine === seq) ads = Array.isArray(res.data) ? res.data : [];
			})
			.catch(() => {
				if (mine === seq) ads = [];
			});
	});
</script>

<div bind:this={root} class="mx-auto max-w-7xl px-0 sm:px-2 lg:px-4">
	{#if ads.length > 0}
		{#if placement === 'featured'}
			<SponsoredFeaturedRow {ads} />
		{:else}
			<SponsoredBannerAds {ads} />
		{/if}
	{/if}
</div>
