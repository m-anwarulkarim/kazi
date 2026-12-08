<script lang="ts">
	import { PLACEHOLDER_IMG } from '$lib/utils/placeholder';
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { userLocation } from '$lib/stores/location.svelte';
	import { getDeliveryEstimate } from '$lib/utils/delivery-eta';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Heart,
		Star,
		Clock,
		MapPin,
		ArrowLeft,
		Trash2,
		Store,
		Loader2,
		LogIn
	} from 'lucide-svelte';
	import type { Merchant } from '$lib/types';

	interface Favorite {
		id: string;
		merchant_id: string;
		merchant?: Merchant;
		created_at: string;
	}

	let favorites = $state<Favorite[]>([]);
	let loading = $state(true);
	let removing = $state<string | null>(null);

	async function fetchFavorites() {
		loading = true;
		try {
			const res = await api.get<Favorite[]>('/restaurants/favorites');
			if (res.success && res.data) {
				favorites = res.data;
			}
		} catch {
			toast.error(t('p4_toast_c74c2cb4'));
		} finally {
			loading = false;
		}
	}

	async function removeFavorite(id: string) {
		removing = id;
		try {
			await api.delete(`/restaurants/${id}/favorite`);
			favorites = favorites.filter((f) => f.id !== id);
			toast.success(t('p4_toast_b73aee79'));
		} catch {
			toast.error(t('p4_toast_6220d0c1'));
		} finally {
			removing = null;
		}
	}

	onMount(() => {
		if (auth.user) fetchFavorites();
		else loading = false;
	});
</script>

<svelte:head>
	<title>My Favorite Restaurants | KAZI SuperApp</title>
</svelte:head>

<div class="min-h-screen bg-[#04110D] dark:bg-slate-950 py-6 px-4 sm:px-6 lg:px-8">
	<div class="max-w-5xl mx-auto space-y-6">
		<!-- Header -->
		<div class="flex items-center gap-3">
			<a href="/">
				<Button variant="outline" size="icon" class="rounded-xl border-slate-200 dark:border-slate-700 h-10 w-10">
					<ArrowLeft class="w-4 h-4" />
				</Button>
			</a>
			<div>
				<h1 class="text-xl font-black text-slate-900 dark:text-white tracking-tight flex items-center gap-2">
					<Heart class="w-5 h-5 text-rose-500 fill-rose-500" />
					My Favorites
				</h1>
				<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">Your favorite restaurants</p>
			</div>
		</div>

		{#if !auth.user}
			<!-- Not logged in -->
			<div class="bg-white dark:bg-slate-900 rounded-3xl border border-slate-200 dark:border-slate-800 p-12 text-center space-y-4">
				<LogIn class="w-12 h-12 text-slate-300 dark:text-slate-600 mx-auto" />
				<h3 class="font-bold text-slate-700 dark:text-slate-300">Log in to view favorites</h3>
				<p class="text-xs text-slate-400">Save and quickly access your favorite restaurants</p>
				<a href="/profile">
					<Button class="bg-[#00EB79] hover:bg-indigo-700 text-[#04110D] rounded-xl px-6 text-sm font-bold mt-2">
						Log In
					</Button>
				</a>
			</div>
		{:else if loading}
			<div class="py-20 text-center">
				<Loader2 class="w-8 h-8 text-[#00EB79] animate-spin mx-auto" />
				<p class="text-sm text-slate-500 mt-3">Loading favorites...</p>
			</div>
		{:else if favorites.length === 0}
			<div class="bg-white dark:bg-slate-900 rounded-3xl border border-slate-200 dark:border-slate-800 p-12 text-center space-y-4">
				<Heart class="w-14 h-14 text-slate-200 dark:text-slate-700 mx-auto" />
				<h3 class="font-bold text-slate-700 dark:text-slate-300 text-lg">No favorites yet</h3>
				<p class="text-xs text-slate-400 max-w-sm mx-auto">
					Tap the heart icon on a restaurant page to add it to your favorites for faster ordering later.
				</p>
				<a href="/">
					<Button class="bg-[#00EB79] hover:bg-indigo-700 text-[#04110D] rounded-xl px-6 text-sm font-bold mt-2">
						Explore Restaurants
					</Button>
				</a>
			</div>
		{:else}
			<p class="text-sm text-slate-500 dark:text-slate-400">{favorites.length} favorite {favorites.length === 1 ? 'restaurant' : 'restaurants'}</p>
			<div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-5">
				{#each favorites as fav}
					{@const m = fav.merchant as any}
					{@const favEta = getDeliveryEstimate({
						distanceKm: m?.distance_km,
						merchantLat: m?.location?.lat ?? m?.latitude,
						merchantLng: m?.location?.lng ?? m?.longitude,
						userLat: userLocation.lat,
						userLng: userLocation.lng,
						prepTimeMin: m?.prep_time_avg || 25
					})}
					<div class="bg-white dark:bg-slate-900 rounded-2xl border border-slate-200 dark:border-slate-800 overflow-hidden hover:shadow-md hover:border-[#00EB79]/40 transition-all group relative">
						<a href="/restaurants/{fav.merchant_id}">
							<div class="relative h-36 bg-slate-100 dark:bg-slate-800 overflow-hidden">
								<img
									src={m?.cover_image_url || PLACEHOLDER_IMG}
									alt={m?.business_name || 'Restaurant'}
									class="w-full h-full object-cover group-hover:scale-105 transition-transform duration-300"
								/>
								<div class="absolute bottom-2 left-2 flex items-center gap-1.5">
									<span class="px-2 py-0.5 rounded-full bg-slate-950/75 text-cyan-300 text-[10px] font-bold backdrop-blur-sm flex items-center gap-1">
										<MapPin class="w-3 h-3" />
										{favEta.distanceText}
									</span>
									<span class="px-2 py-0.5 rounded-full bg-slate-950/75 text-emerald-300 text-[10px] font-bold backdrop-blur-sm flex items-center gap-1">
										<Clock class="w-3 h-3" />
										{favEta.etaShortText}
									</span>
								</div>
							</div>
							<div class="p-4 space-y-2">
								<div class="flex items-start justify-between gap-2">
									<h3 class="font-bold text-sm text-slate-900 dark:text-white group-hover:text-[#00EB79] transition-colors">
										{m?.business_name || 'Restaurant'}
									</h3>
									{#if m?.rating_avg}
										<div class="flex items-center gap-1 px-2 py-0.5 rounded-lg bg-amber-50 dark:bg-amber-900/30 text-amber-700 dark:text-amber-400 border border-amber-200 dark:border-amber-700 text-xs font-bold shrink-0">
											<Star class="w-3 h-3 fill-amber-400 text-amber-400" />
											<span>{m.rating_avg.toFixed(1)}</span>
										</div>
									{/if}
								</div>
								<div class="flex flex-wrap items-center gap-1.5">
									<span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-md bg-cyan-50 dark:bg-cyan-950/40 text-cyan-700 dark:text-cyan-300 text-[10px] font-bold">
										<MapPin class="w-3 h-3 shrink-0" />
										{favEta.distanceText} {t('away')}
									</span>
									<span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-md bg-emerald-50 dark:bg-emerald-950/40 text-emerald-700 dark:text-emerald-300 text-[10px] font-bold">
										<Clock class="w-3 h-3 shrink-0" />
										{favEta.etaText}
									</span>
								</div>
								{#if m?.full_address}
									<p class="text-[11px] text-slate-400 flex items-center gap-1">
										<MapPin class="w-3 h-3 shrink-0" />
										<span class="truncate">{m.full_address}</span>
									</p>
								{/if}
							</div>
						</a>
						<!-- Remove Button -->
						<button
							onclick={() => removeFavorite(fav.id)}
							disabled={removing === fav.id}
							class="absolute top-3 right-3 w-8 h-8 rounded-full bg-white/90 dark:bg-slate-800/90 backdrop-blur border border-slate-200 dark:border-slate-700 flex items-center justify-center hover:bg-rose-50 dark:hover:bg-rose-900/30 hover:border-rose-300 transition-all cursor-pointer group/btn"
						>
							{#if removing === fav.id}
								<Loader2 class="w-3.5 h-3.5 text-slate-400 animate-spin" />
							{:else}
								<Trash2 class="w-3.5 h-3.5 text-slate-400 group-hover/btn:text-rose-500" />
							{/if}
						</button>
					</div>
				{/each}
			</div>
		{/if}
	</div>
</div>
