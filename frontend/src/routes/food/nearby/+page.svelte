<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { syncUrl } from '$lib/utils/sync-url';
	import { ArrowLeft, MapPin, Search } from 'lucide-svelte';
	import { api } from '$lib/api';
	import RestaurantCardsGrid from '$lib/components/food/restaurant-cards-grid.svelte';
	import LocationModal from '$lib/components/layout/location-modal.svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { NativeSelect, NativeSelectOption } from '$lib/components/ui/native-select/index.js';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { userLocation } from '$lib/stores/location.svelte';
	import type { RestaurantNearby } from '../_lib/types';

	const tr = (bn: string, en: string) => (i18n.isBangla ? bn : en);
	const SORTS = ['distance', 'rating', 'time'] as const;

	let search = $state(page.url.searchParams.get('q') ?? '');
	let sort = $state<string>(SORTS.find((s) => s === page.url.searchParams.get('sort')) ?? 'distance');
	let stores = $state<RestaurantNearby[]>([]);
	let loading = $state(true);
	let loadError = $state('');
	let attempt = $state(0);
	let showLocation = $state(false);
	let favorites = $state<Record<string, boolean>>({});
	let mounted = $state(false);
	onMount(() => {
		mounted = true;
	});

	let seq = 0;
	$effect(() => {
		const lat = userLocation.lat;
		const lng = userLocation.lng;
		void attempt;
		const mine = ++seq;
		loading = true;
		loadError = '';
		api
			.get<RestaurantNearby[]>(`/restaurants/nearby?lat=${lat}&lng=${lng}&business_type=food`)
			.then((res) => {
				if (mine !== seq) return;
				stores = res.success && Array.isArray(res.data) ? res.data : [];
			})
			.catch(() => {
				if (mine === seq) loadError = tr('দোকানের তালিকা আনা যায়নি', 'Could not load nearby stores');
			})
			.finally(() => {
				if (mine === seq) loading = false;
			});
	});

	const shown = $derived.by(() => {
		const q = search.trim().toLowerCase();
		const list = q ? stores.filter((s) => `${s.business_name} ${s.description ?? ''}`.toLowerCase().includes(q)) : [...stores];
		if (sort === 'rating') return list.sort((a, b) => b.rating_avg - a.rating_avg);
		if (sort === 'time') return list.sort((a, b) => (a.prep_time_avg ?? 999) - (b.prep_time_avg ?? 999));
		return list.sort((a, b) => a.distance_km - b.distance_km);
	});

	$effect(() => {
		const params = new URLSearchParams();
		if (search.trim()) params.set('q', search.trim());
		if (sort !== 'distance') params.set('sort', sort);
		if (!mounted) return;
		syncUrl(`/food/nearby${params.size ? `?${params}` : ''}`);
	});
</script>

<svelte:head><title>{tr('কাছের দোকান', 'Stores near you')} | KAZI</title></svelte:head>

<div class="mx-auto max-w-7xl space-y-5 px-4 py-6 sm:px-6 lg:px-8">
	<div class="flex flex-wrap items-center gap-3">
		<Button variant="outline" size="sm" href="/food"><ArrowLeft />{tr('ফুডে ফিরুন', 'Back to food')}</Button>
		<Button variant="ghost" size="sm" onclick={() => (showLocation = true)}>
			<MapPin />{userLocation.areaName || tr('লোকেশন দিন', 'Set location')}
		</Button>
		<div class="relative ml-auto w-full sm:w-72">
			<Search class="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
			<Input type="search" class="pl-9" bind:value={search} placeholder={tr('দোকান খুঁজুন', 'Search stores')} aria-label={tr('খুঁজুন', 'Search')} />
		</div>
		<NativeSelect bind:value={sort} aria-label={tr('সাজান', 'Sort')}>
			<NativeSelectOption value="distance">{tr('কাছের আগে', 'Nearest first')}</NativeSelectOption>
			<NativeSelectOption value="rating">{tr('সেরা রেটিং', 'Top rated')}</NativeSelectOption>
			<NativeSelectOption value="time">{tr('দ্রুত তৈরি হয়', 'Fastest to prepare')}</NativeSelectOption>
		</NativeSelect>
	</div>

	<RestaurantCardsGrid
		restaurants={shown}
		{loading}
		{loadError}
		isMartMode={false}
		currentLocationName={userLocation.areaName}
		favoriteStoreIds={favorites}
		onToggleFavorite={(id) => (favorites[id] = !favorites[id])}
		onResetFilters={() => (search = '')}
		onRetry={() => attempt++}
	/>
</div>

<LocationModal bind:isOpen={showLocation} onLocationChange={() => {}} />
