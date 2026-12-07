<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { syncUrl } from '$lib/utils/sync-url';
	import { ArrowLeft, MapPin, Search, Clock, Map as MapIcon, LayoutGrid, Star } from 'lucide-svelte';
	import { api } from '$lib/api';
	import RestaurantCardsGrid from '$lib/components/food/restaurant-cards-grid.svelte';
	import LocationModal from '$lib/components/layout/location-modal.svelte';
	import LeafletMap, { type MapMarker } from '$lib/components/map/leaflet-map.svelte';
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
	let openOnly = $state(page.url.searchParams.get('open') === '1');
	let viewMode = $state<'list' | 'map'>(page.url.searchParams.get('view') === 'map' ? 'map' : 'list');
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

	function isStoreOpen(s: RestaurantNearby): boolean {
		if (typeof s.is_open === 'boolean') return s.is_open;
		return (s.status ?? 'active').toLowerCase() === 'active';
	}

	function escapeHtml(text: string): string {
		return text
			.replace(/&/g, '&amp;')
			.replace(/</g, '&lt;')
			.replace(/>/g, '&gt;')
			.replace(/"/g, '&quot;');
	}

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
		let list = q
			? stores.filter((s) => `${s.business_name} ${s.description ?? ''}`.toLowerCase().includes(q))
			: [...stores];
		if (openOnly) {
			list = list.filter((s) => isStoreOpen(s));
		}
		if (sort === 'rating') return list.sort((a, b) => b.rating_avg - a.rating_avg);
		if (sort === 'time') return list.sort((a, b) => (a.prep_time_avg ?? 999) - (b.prep_time_avg ?? 999));
		return list.sort((a, b) => a.distance_km - b.distance_km);
	});

	const mapMarkers = $derived.by<MapMarker[]>(() => {
		const markers: MapMarker[] = [];
		if (Number.isFinite(userLocation.lat) && Number.isFinite(userLocation.lng)) {
			markers.push({
				id: 'me',
				lat: userLocation.lat,
				lng: userLocation.lng,
				kind: 'customer',
				label: tr('আপনি', 'You'),
				popup: `<strong>${escapeHtml(userLocation.areaName || tr('আপনার লোকেশন', 'Your location'))}</strong>`
			});
		}
		for (const s of shown) {
			const lat = s.location?.lat;
			const lng = s.location?.lng;
			if (typeof lat !== 'number' || typeof lng !== 'number' || !Number.isFinite(lat) || !Number.isFinite(lng)) {
				continue;
			}
			const open = isStoreOpen(s);
			const href = `/restaurants/${encodeURIComponent(s.slug || s.id)}`;
			const statusBadge = open
				? `<span style="color:#059669;font-weight:700;">${tr('খোলা', 'Open')}</span>`
				: `<span style="color:#dc2626;font-weight:700;">${tr('বন্ধ', 'Closed')}</span>`;
			markers.push({
				id: s.id,
				lat,
				lng,
				kind: 'restaurant',
				color: open ? '#10b981' : '#64748b',
				label: s.business_name,
				popup: `<div style="min-width:170px;font-family:inherit;">
					<div style="font-weight:700;font-size:13px;margin-bottom:2px;">${escapeHtml(s.business_name)}</div>
					<div style="font-size:11px;color:#475569;margin-bottom:6px;">
						${statusBadge} • ${s.distance_km.toFixed(1)} km • ${tr('রেটিং', 'Rating')} ${Number(s.rating_avg || 0).toFixed(1)}
					</div>
					<a href="${href}" style="display:inline-block;background:#059669;color:#fff;font-size:11px;font-weight:700;padding:4px 10px;border-radius:8px;text-decoration:none;">
						${tr('মেনু দেখুন', 'View menu')}
					</a>
				</div>`
			});
		}
		return markers;
	});

	$effect(() => {
		const params = new URLSearchParams();
		if (search.trim()) params.set('q', search.trim());
		if (sort !== 'distance') params.set('sort', sort);
		if (openOnly) params.set('open', '1');
		if (viewMode === 'map') params.set('view', 'map');
		if (!mounted) return;
		syncUrl(`/food/nearby${params.size ? `?${params}` : ''}`);
	});
</script>

<svelte:head><title>{tr('কাছের দোকান', 'Stores near you')} | KAZI</title></svelte:head>

<div class="mx-auto max-w-7xl space-y-5 px-4 py-6 sm:px-6 lg:px-8">
	<div class="flex flex-wrap items-center gap-2.5">
		<Button variant="outline" size="sm" href="/food"><ArrowLeft />{tr('ফুডে ফিরুন', 'Back to food')}</Button>
		<Button variant="ghost" size="sm" onclick={() => (showLocation = true)}>
			<MapPin />{userLocation.areaName || tr('লোকেশন দিন', 'Set location')}
		</Button>

		<div class="relative ml-auto w-full sm:w-64">
			<Search class="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
			<Input type="search" class="pl-9" bind:value={search} placeholder={tr('দোকান খুঁজুন', 'Search stores')} aria-label={tr('খুঁজুন', 'Search')} />
		</div>

		<Button
			variant={openOnly ? 'default' : 'outline'}
			size="sm"
			aria-pressed={openOnly}
			onclick={() => (openOnly = !openOnly)}
		>
			<Clock class="size-3.5" />
			{tr('এখন খোলা', 'Open now')}
		</Button>

		<NativeSelect bind:value={sort} aria-label={tr('সাজান', 'Sort')}>
			<NativeSelectOption value="distance">{tr('কাছের আগে', 'Nearest first')}</NativeSelectOption>
			<NativeSelectOption value="rating">{tr('সেরা রেটিং', 'Top rated')}</NativeSelectOption>
			<NativeSelectOption value="time">{tr('দ্রুত তৈরি হয়', 'Fastest to prepare')}</NativeSelectOption>
		</NativeSelect>

		<!-- List / Map View Switcher -->
		<div class="inline-flex rounded-xl border border-border bg-muted/40 p-0.5">
			<button
				type="button"
				onclick={() => (viewMode = 'list')}
				class="inline-flex items-center gap-1.5 rounded-lg px-2.5 py-1.5 text-xs font-semibold transition {viewMode === 'list'
					? 'bg-background text-foreground shadow-xs'
					: 'text-muted-foreground hover:text-foreground'}"
			>
				<LayoutGrid class="size-3.5" />
				{tr('তালিকা', 'List')}
			</button>
			<button
				type="button"
				onclick={() => (viewMode = 'map')}
				class="inline-flex items-center gap-1.5 rounded-lg px-2.5 py-1.5 text-xs font-semibold transition {viewMode === 'map'
					? 'bg-background text-foreground shadow-xs'
					: 'text-muted-foreground hover:text-foreground'}"
			>
				<MapIcon class="size-3.5" />
				{tr('ম্যাপ', 'Map')}
			</button>
		</div>
	</div>

	{#if viewMode === 'map'}
		<div class="grid gap-4 lg:grid-cols-12">
			<div class="overflow-hidden rounded-2xl border border-border lg:col-span-8">
				<LeafletMap
					center={[userLocation.lat, userLocation.lng]}
					zoom={14}
					markers={mapMarkers}
					fitBounds={mapMarkers.length > 1}
					height="h-[520px]"
				/>
			</div>
			<div class="flex max-h-[520px] flex-col overflow-hidden rounded-2xl border border-border bg-card lg:col-span-4">
				<div class="border-b border-border px-4 py-3 text-xs font-bold text-muted-foreground">
					{tr(`ম্যাপে ${shown.length}টি দোকান`, `${shown.length} nearby stores`)}
				</div>
				<div class="flex-1 divide-y divide-border overflow-y-auto">
					{#if shown.length === 0}
						<p class="p-6 text-center text-xs text-muted-foreground">
							{tr('কোনো দোকান পাওয়া যায়নি', 'No matching stores found')}
						</p>
					{:else}
						{#each shown as s (s.id)}
							{@const open = isStoreOpen(s)}
							<a
								href="/restaurants/{encodeURIComponent(s.slug || s.id)}"
								class="flex items-center justify-between gap-3 px-4 py-3 transition hover:bg-muted/50"
							>
								<div class="min-w-0">
									<p class="truncate text-sm font-semibold text-foreground">{s.business_name}</p>
									<p class="mt-0.5 flex items-center gap-2 text-xs text-muted-foreground">
										<span class={open ? 'font-semibold text-emerald-600 dark:text-emerald-400' : 'font-semibold text-rose-600 dark:text-rose-400'}>
											{open ? tr('খোলা', 'Open') : tr('বন্ধ', 'Closed')}
										</span>
										<span>• {s.distance_km.toFixed(1)} km</span>
										<span class="inline-flex items-center gap-0.5">
											<Star class="size-3 fill-amber-400 text-amber-400" />
											{Number(s.rating_avg || 0).toFixed(1)}
										</span>
									</p>
								</div>
								<span class="shrink-0 text-xs font-semibold text-primary">
									{tr('দেখুন', 'Open')}
								</span>
							</a>
						{/each}
					{/if}
				</div>
			</div>
		</div>
	{:else}
		<RestaurantCardsGrid
			restaurants={shown}
			{loading}
			{loadError}
			isMartMode={false}
			currentLocationName={userLocation.areaName}
			favoriteStoreIds={favorites}
			onToggleFavorite={(id) => (favorites[id] = !favorites[id])}
			onResetFilters={() => {
				search = '';
				openOnly = false;
			}}
			onRetry={() => attempt++}
		/>
	{/if}
</div>

<LocationModal bind:isOpen={showLocation} onLocationChange={() => {}} />
