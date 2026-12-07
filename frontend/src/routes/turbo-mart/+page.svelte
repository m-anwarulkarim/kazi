<script lang="ts">
	import { Zap } from 'lucide-svelte';
	import { api } from '$lib/api';
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import { userLocation } from '$lib/stores/location.svelte';
	import LocationModal from '$lib/components/layout/location-modal.svelte';
	import RestaurantCardsGrid from '$lib/components/food/restaurant-cards-grid.svelte';
	import ScopedCatalogue from '$lib/components/home/scoped-catalogue.svelte';
	import { toast } from 'svelte-sonner';

	interface MartStore {
		id: string;
		slug?: string;
		business_name: string;
		full_address?: string;
		distance_km?: number;
		prep_time_avg?: number;
		location?: { lat: number; lng: number };
		status?: string;
		is_busy?: boolean;
		cover_image_url?: string;
		banner_url?: string;
		rating_avg?: number;
	}

	let stores = $state<MartStore[]>([]);
	let loading = $state(true);
	let loadError = $state('');
	let showLocationModal = $state(false);
	let showingAllRegions = $state(false);
	let favoriteStoreIds = $state<Record<string, boolean>>({});

	let currentLocationName = $derived(userLocation.areaName);

	async function loadStores(allRegions = false) {
		loading = true;
		loadError = '';
		showingAllRegions = allRegions;
		try {
			const url = allRegions
				? `/restaurants/nearby?business_type=grocery_mart&limit=20`
				: `/restaurants/nearby?lat=${userLocation.lat}&lng=${userLocation.lng}&business_type=grocery_mart&limit=20`;
			const near = await api.get<MartStore[]>(url);
			stores = Array.isArray(near?.data) ? near.data : [];
		} catch (e) {
			console.error('Failed to load grocery stores', e);
			loadError = i18n.isBangla
				? 'গ্রোসারি স্টোরের তালিকা লোড করা যায়নি। সার্ভার বা ইন্টারনেট সংযোগ চেক করে আবার চেষ্টা করুন।'
				: 'Could not load grocery stores. Check the server or your internet connection and try again.';
		} finally {
			loading = false;
		}
	}

	let lastLoadKey = '';
	$effect(() => {
		const key = `${userLocation.lat.toFixed(3)},${userLocation.lng.toFixed(3)}`;
		if (key !== lastLoadKey) {
			lastLoadKey = key;
			loadStores();
		}
	});

	function toggleFavorite(id: string) {
		favoriteStoreIds[id] = !favoriteStoreIds[id];
		if (favoriteStoreIds[id]) {
			toast.success(i18n.isBangla ? 'পছন্দের স্টোর তালিকায় যুক্ত হয়েছে!' : 'Added to favourite stores!');
		}
	}

	function resetFilters() {
		loadStores();
	}

	function handleLocationChanged() {
		// LocationModal already saved the chosen place; the $effect above reloads stores.
	}
</script>

<svelte:head>
	<title>{t('kazi_turbo_mart_grocery_delivery')}</title>
	<meta name="description" content="Order groceries and daily essentials from stores near you with KAZI Turbo Mart." />
</svelte:head>

<div class="min-h-screen bg-slate-50 dark:bg-[#07110C] text-slate-800 dark:text-slate-100 pb-16">
	<!-- Top Sticky Header -->
	<div class="sticky top-14 sm:top-16 z-20 bg-white/90 dark:bg-[#081811]/90 backdrop-blur-md border-b border-emerald-950/10 dark:border-emerald-500/15 shadow-sm">
		<div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-3.5 flex items-center justify-between gap-3">
			<div class="flex items-center gap-3">
				<a href="/" class="text-xs text-slate-500 hover:text-emerald-500 flex items-center gap-1 font-medium">
					← {t('home')}
				</a>
				<div class="h-4 w-px bg-slate-300 dark:bg-slate-700"></div>
				<div class="flex items-center gap-2">
					<div class="w-8 h-8 rounded-lg bg-emerald-500/20 text-emerald-500 flex items-center justify-center font-black text-lg">
						<Zap class="h-4 w-4" strokeWidth={2.4} aria-hidden="true" />
					</div>
					<h1 class="text-base sm:text-lg font-black tracking-tight leading-none">
						<span class="bg-gradient-to-r from-emerald-500 via-teal-400 to-green-500 bg-clip-text text-transparent">
							{t('kazi_turbo_mart')}
						</span>
					</h1>
				</div>
			</div>

			<button
				type="button"
				onclick={() => (showLocationModal = true)}
				class="flex items-center gap-1.5 text-xs sm:text-sm font-bold text-slate-800 dark:text-white hover:text-emerald-500 transition-colors"
			>
				<span class="truncate max-w-[160px]">{currentLocationName || t('select_delivery_location')}</span>
				<span class="text-slate-400">▾</span>
			</button>
		</div>
	</div>

	<main class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 mt-6 space-y-6">
		<div>
			<h2 class="text-lg sm:text-xl font-black text-slate-900 dark:text-white tracking-tight">
				{t('grocery_stores_near_you')}
			</h2>
			<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
				{#if loading}
					{t('loading')}
				{:else}
					{currentLocationName} — {stores.length} {t('mart_and_grocery')}
				{/if}
			</p>
		</div>

		{#if !loading && stores.length === 0 && !showingAllRegions}
			<div class="flex flex-wrap items-center justify-center gap-2.5">
				<button
					type="button"
					onclick={() => (showLocationModal = true)}
					class="px-4 py-2 rounded-xl bg-emerald-500 hover:bg-emerald-600 text-slate-950 font-bold text-xs transition-colors cursor-pointer"
				>
					{i18n.isBangla ? 'এলাকা পরিবর্তন করুন' : 'Change Location'}
				</button>
				<button
					type="button"
					onclick={() => loadStores(true)}
					class="px-4 py-2 rounded-xl border border-slate-300 dark:border-emerald-500/30 text-slate-700 dark:text-emerald-300 hover:bg-emerald-500/10 font-bold text-xs transition-colors cursor-pointer"
				>
					{i18n.isBangla ? 'সব এলাকার স্টোর দেখুন' : 'Browse All Regions'}
				</button>
			</div>
		{/if}

		<RestaurantCardsGrid
			restaurants={stores}
			{loading}
			isMartMode={true}
			{currentLocationName}
			{favoriteStoreIds}
			onToggleFavorite={toggleFavorite}
			onResetFilters={resetFilters}
			{loadError}
			linkBase="/turbo-mart"
		/>
	</main>

	<!-- Local -> Global -> Collection products for the mart, after the local store list -->
	<ScopedCatalogue businessType="grocery_mart" />

	<LocationModal bind:isOpen={showLocationModal} onLocationChange={handleLocationChanged} />
</div>
