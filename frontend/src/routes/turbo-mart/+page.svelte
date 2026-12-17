<script lang="ts">
	import { goto } from '$app/navigation';
	import { Zap } from 'lucide-svelte';
	import VerticalAiHero, { type VerticalPromptPill } from '$lib/components/shared/VerticalAiHero.svelte';
	import { api } from '$lib/api';
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import { country } from '$lib/stores/country.svelte';
	import { userLocation } from '$lib/stores/location.svelte';
	import LocationModal from '$lib/components/layout/location-modal.svelte';
	import RestaurantCardsGrid from '$lib/components/food/restaurant-cards-grid.svelte';
	import ScopedCatalogue from '$lib/components/home/scoped-catalogue.svelte';
	import DynamicCatalogFilterButton, {
		type CatalogFilterItem
	} from '$lib/components/shared/DynamicCatalogFilterButton.svelte';
	import SeoHead from '$lib/components/shared/SeoHead.svelte';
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
		description?: string;
		tags?: string[];
		dietary_tags?: string[];
		cuisines?: string[];
		total_orders?: number;
		order_count?: number;
		rating_count?: number;
	}

	let stores = $state<MartStore[]>([]);
	let loading = $state(true);
	let loadError = $state('');
	let showLocationModal = $state(false);
	let showingAllRegions = $state(false);
	let favoriteStoreIds = $state<Record<string, boolean>>({});
	let activeCatalogFilters = $state<string[]>([]);
	let activeCatalogFilterItems = $state<CatalogFilterItem[]>([]);
	let martSearchQuery = $state('');

	function handleMartSearch(q: string) {
		const trimmed = q.trim();
		if (trimmed) {
			void goto(`/search?q=${encodeURIComponent(trimmed)}&scope=local`);
			return;
		}
		const el = document.getElementById('turbo-mart-stores');
		if (el) el.scrollIntoView({ behavior: 'smooth', block: 'start' });
	}

	let martPrompts = $derived<VerticalPromptPill[]>([
		{
			emoji: '🥛',
			mobileLabel: i18n.isBangla ? 'দুধ ও ডেইরি' : 'Fresh Milk',
			label: i18n.isBangla ? 'তাজা দুধ ও ডেইরি' : 'Fresh milk & dairy',
			onClick: () => handleMartSearch('milk')
		},
		{
			emoji: '🥦',
			mobileLabel: i18n.isBangla ? 'সবজি' : 'Vegetables',
			label: i18n.isBangla ? 'তাজা শাকসবজি ও ফল' : 'Fresh vegetables & fruits',
			onClick: () => handleMartSearch('vegetables')
		},
		{
			emoji: '🛒',
			mobileLabel: i18n.isBangla ? 'সব স্টোর' : 'All Marts',
			label: i18n.isBangla ? 'কাছাকাছি সব সুপারশপ' : 'Browse nearby marts',
			highlight: true,
			onClick: () => handleMartSearch('')
		}
	]);

	let currentLocationName = $derived(userLocation.areaName);

	let filteredStores = $derived.by(() => {
		let out = [...stores];
		if (activeCatalogFilterItems.length > 0) {
			const tags = activeCatalogFilterItems
				.filter((f) => f.filter_type === 'dietary' || f.filter_type === 'attribute')
				.map((f) => f.tag_value.toLowerCase());
			if (tags.length > 0) {
				out = out.filter((st) => {
					const rawTags = [
						...(Array.isArray(st.tags) ? st.tags : []),
						...(Array.isArray(st.dietary_tags) ? st.dietary_tags : []),
						...(Array.isArray(st.cuisines) ? st.cuisines : [])
					].join(' ');
					const hay = `${st.business_name || ''} ${st.description || ''} ${st.full_address || ''} ${rawTags}`.toLowerCase();
					return tags.some((tg) => hay.includes(tg.replace(/_/g, ' ')) || hay.includes(tg));
				});
			}
			const sortTags = activeCatalogFilterItems
				.filter((f) => f.filter_type === 'sort')
				.map((f) => f.tag_value.toLowerCase());
			if (sortTags.some((s) => s.includes('rating') || s.includes('top'))) {
				out.sort((a, b) => (Number(b.rating_avg) || 0) - (Number(a.rating_avg) || 0));
			} else if (sortTags.some((s) => s.includes('popular') || s.includes('trending'))) {
				out.sort(
					(a, b) =>
						(Number(b.total_orders || b.order_count || b.rating_count || b.rating_avg) || 0) -
						(Number(a.total_orders || a.order_count || a.rating_count || a.rating_avg) || 0)
				);
			} else if (sortTags.some((s) => s.includes('fast') || s.includes('delivery') || s.includes('prep'))) {
				out.sort((a, b) => (Number(a.prep_time_avg) || 99) - (Number(b.prep_time_avg) || 99));
			} else if (sortTags.some((s) => s.includes('near') || s.includes('distance'))) {
				out.sort((a, b) => (Number(a.distance_km) || 999) - (Number(b.distance_km) || 999));
			}
		}
		return out;
	});

	async function loadStores(allRegions = false) {
		loading = true;
		loadError = '';
		showingAllRegions = allRegions;
		try {
			const fallbackCenter = country.defaultCenter;
			const lat = allRegions
				? fallbackCenter.lat
				: Number.isFinite(userLocation.lat)
					? userLocation.lat
					: fallbackCenter.lat;
			const lng = allRegions
				? fallbackCenter.lng
				: Number.isFinite(userLocation.lng)
					? userLocation.lng
					: fallbackCenter.lng;
			const url = `/restaurants/nearby?lat=${lat}&lng=${lng}&business_type=grocery_mart,retail&limit=20`;
			const near = await api.get<MartStore[]>(url);
			stores = Array.isArray(near?.data) ? near.data : [];
		} catch (e) {
			console.error('Failed to load grocery stores', e);
			loadError = t('ui_could_not_load_grocery_stores_check_the_se');
		} finally {
			loading = false;
		}
	}

	let lastLoadKey = '';
	$effect(() => {
		const cc = country.code || 'BD';
		const fallbackCenter = country.defaultCenter;
		const lat = Number.isFinite(userLocation.lat) ? userLocation.lat : fallbackCenter.lat;
		const lng = Number.isFinite(userLocation.lng) ? userLocation.lng : fallbackCenter.lng;
		const key = `${cc}_${lat.toFixed(3)},${lng.toFixed(3)}`;
		if (key !== lastLoadKey) {
			lastLoadKey = key;
			loadStores();
		}
	});

	function toggleFavorite(id: string) {
		favoriteStoreIds[id] = !favoriteStoreIds[id];
		if (favoriteStoreIds[id]) {
			toast.success(t('ui_added_to_favourite_stores'));
		}
	}

	function resetFilters() {
		activeCatalogFilters = [];
		activeCatalogFilterItems = [];
		loadStores();
	}

	function handleLocationChanged() {
		// LocationModal already saved the chosen place; the $effect above reloads stores.
	}
</script>

<SeoHead
	seoEntity="vertical"
	seoSlug="turbo_mart"
	fallbackTitle={t('kazi_turbo_mart_grocery_delivery')}
	fallbackDescription="Order groceries and daily essentials from stores near you with KAZI Turbo Mart."
	fallbackKeywords={['Turbo Mart', '15 min grocery delivery', 'daily essentials', 'KAZI Mart']}
/>

<div class="min-h-screen bg-slate-50 dark:bg-[#07110C] text-slate-800 dark:text-slate-100 pb-16">
	<VerticalAiHero
		badgeTitle={t('kazi_turbo_mart')}
		badgeDetail={`${filteredStores.length} ${t('mart_and_grocery')} · ${currentLocationName || country.current?.name || 'Nearby'}`}
		title={i18n.isBangla ? 'দৈনন্দিন বাজার পৌঁছে যাবে' : 'Groceries & essentials'}
		titleAccent={i18n.isBangla ? '১৫ মিনিটে' : 'in minutes'}
		subtitle={i18n.isBangla
			? 'কাছাকাছি সুপারশপ ও গ্রোসারি স্টোর থেকে তাজা পণ্য অর্ডার করুন।'
			: 'Order fresh produce, pantry staples, and daily essentials from nearby marts.'}
		accent="emerald"
		compact
		bind:query={martSearchQuery}
		placeholder={i18n.isBangla ? 'চাল, ডাল, দুধ বা গ্রোসারি খুঁজুন...' : 'Search milk, vegetables, snacks, or marts...'}
		ctaLabel={i18n.isBangla ? 'খুঁজুন' : 'Search'}
		locationLabel={currentLocationName || t('select_delivery_location')}
		onLocationClick={() => (showLocationModal = true)}
		onSearchSubmit={handleMartSearch}
		prompts={martPrompts}
	/>

	<main id="turbo-mart-stores" class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 mt-6 space-y-6">
		<div class="flex flex-wrap items-center justify-between gap-3">
			<div>
				<h2 class="text-lg sm:text-xl font-black text-slate-900 dark:text-white tracking-tight">
					{t('grocery_stores_near_you')}
				</h2>
				<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
					{#if loading}
						{t('loading')}
					{:else}
						{currentLocationName} — {filteredStores.length} {t('mart_and_grocery')}
					{/if}
				</p>
			</div>
			<DynamicCatalogFilterButton
				vertical="grocery"
				bind:selectedSlugs={activeCatalogFilters}
				onchange={(_slugs, items) => {
					activeCatalogFilterItems = items;
				}}
			/>
		</div>

		{#if !loading && stores.length === 0 && !showingAllRegions}
			<div class="flex flex-wrap items-center justify-center gap-2.5">
				<button
					type="button"
					onclick={() => (showLocationModal = true)}
					class="px-4 py-2 rounded-xl bg-emerald-500 hover:bg-emerald-600 text-slate-950 font-bold text-xs transition-colors cursor-pointer"
				>
					{t('ui_change_location_2')}
				</button>
				<button
					type="button"
					onclick={() => loadStores(true)}
					class="px-4 py-2 rounded-xl border border-slate-300 dark:border-emerald-500/30 text-slate-700 dark:text-emerald-300 hover:bg-emerald-500/10 font-bold text-xs transition-colors cursor-pointer"
				>
					{t('ui_browse_all_regions')}
				</button>
			</div>
		{/if}

		<RestaurantCardsGrid
			restaurants={filteredStores}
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
