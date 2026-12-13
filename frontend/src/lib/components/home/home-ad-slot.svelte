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
	let { placement = 'banner', limit }: { placement?: 'banner' | 'featured'; limit?: number } = $props();
	const effectiveLimit = $derived(limit ?? (placement === 'banner' ? 4 : 3));

	// eslint-disable-next-line @typescript-eslint/no-explicit-any
	let ads = $state<any[]>([]);
	let root = $state<HTMLElement | null>(null);
	let visible = $state(false);
	let seq = 0;
	let lastCountry = '';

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
		const curCountry = (country.code || 'BD').toUpperCase();
		const countryChanged = lastCountry !== '' && lastCountry !== curCountry;
		lastCountry = curCountry;
		const params = new URLSearchParams({
			type: placement,
			limit: String(effectiveLimit),
			country: curCountry,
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
				if (mine !== seq) return;
				const next = Array.isArray(res.data) ? res.data : [];
				// Stale-while-revalidate: skip identical re-assignments so banners never flicker
				const prevSig = ads.map((a) => `${a?.id ?? ''}:${a?.media_url ?? ''}:${a?.headline ?? ''}`).join('|');
				const nextSig = next.map((a: any) => `${a?.id ?? ''}:${a?.media_url ?? ''}:${a?.headline ?? ''}`).join('|');
				if (prevSig !== nextSig) {
					ads = next;
				}
			})
			.catch(() => {
				// Keep existing ads on transient network error unless the user explicitly switched country
				if (mine === seq && countryChanged) ads = [];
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
