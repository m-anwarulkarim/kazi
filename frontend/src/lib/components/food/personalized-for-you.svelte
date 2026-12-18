<script lang="ts">
	import ProductImage from '$lib/components/food/product-image.svelte';
	import { PLACEHOLDER_IMG } from '$lib/utils/placeholder';
	import { userLocation } from '$lib/stores/location.svelte';
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { cart } from '$lib/stores/cart.svelte';
	import { i18n, formatPrice, t} from '$lib/i18n/index.svelte.js';
	import { getPersonalizationSessionKey, trackBehavior } from '$lib/utils/personalization';
	import { toast } from 'svelte-sonner';
	import {
		Sparkles,
		ChevronLeft,
		ChevronRight,
		Plus,
		SlidersHorizontal,
		Check,
		Clock,
		Search,
		Loader2,
		MapPin, Bell,
		CloudSun,
		CloudRain,
		Sun,
		Snowflake,
		ChefHat,
		Sandwich,
		Pizza,
		Beef,
		Drumstick,
		Soup,
		UtensilsCrossed,
		Salad,
		CakeSlice,
		Coffee,
		Flame,
		Croissant,
		type Icon as IconType
	} from 'lucide-svelte';
	import { getDeliveryEstimate } from '$lib/utils/delivery-eta';

	// Standard icons in place of the emoji that the backend still sends for
	// taste-catalog chips (opt.emoji) and the live-weather badge
	// (liveWeather.emoji) — the icon is chosen from the stable `key` /
	// `condition` field, never from the emoji string itself.
	const CUISINE_ICONS: Record<string, typeof IconType> = {
		biryani: ChefHat,
		burger: Sandwich,
		pizza: Pizza,
		kebab: Beef,
		chicken: Drumstick,
		deshi: Soup,
		asian: UtensilsCrossed,
		healthy: Salad,
		sweets: CakeSlice,
		coffee: Coffee,
		spicy: Flame,
		breakfast: Croissant
	};

	const WEATHER_ICONS: Record<string, typeof IconType> = {
		pleasant: CloudSun,
		rain: CloudRain,
		hot: Sun,
		cold: Snowflake
	};

	interface TasteOption {
		key: string;
		label_bn: string;
		label_en: string;
		emoji: string;
	}

	interface RecommendedDish {
		id: string;
		merchant_id: string;
		name: string;
		name_bn?: string;
		description?: string;
		price: number;
		compare_at_price?: number;
		/** currency of price (the store's own) */
		currency?: string;
		image_url?: string;
		restaurant_name: string;
		restaurant_slug?: string;
		rating_avg?: number;
		prep_time_avg?: number;
		distance_km?: number;
		match_score: number;
		match_reason: string;
		match_reason_en?: string;
		match_reason_bn?: string;
		match_badge: string;
		match_badge_en?: string;
		match_badge_bn?: string;
	}

	interface Props {
		lat?: number;
		lng?: number;
		areaName?: string;
		refreshKey?: number;
	}

	let { lat = userLocation.lat, lng = userLocation.lng, areaName = '', refreshKey = 0 }: Props = $props();

	let isBn = $derived(i18n.locale === 'bn');
	let loading = $state(true);
	let savingPrefs = $state(false);
	let showTastePicker = $state(false);

	let catalog = $state<TasteOption[]>([]);
	let preferredCuisines = $state<string[]>([]);
	let topSearchTerms = $state<string[]>([]);
	let mealContext = $state<{ slot: string; label_bn: string; label_en: string }>({
		slot: 'lunch',
		label_bn: '',
		label_en: 'For You'
	});
	let isPersonalized = $state(false);
	let dishes = $state<RecommendedDish[]>([]);
	let sliderRef = $state<HTMLDivElement | null>(null);
	let liveWeather = $state<{
		temperature_c: number;
		condition: string;
		emoji: string;
		summary_bn: string;
		summary_en: string;
	} | null>(null);
	let smartNotifOptIn = $state(true);

	async function loadLiveContext() {
		try {
			const res = await api.get<any>(`/personalization/context?lat=${lat}&lng=${lng}`);
			if (res.success && res.data?.weather) {
				liveWeather = res.data.weather;
			}
		} catch {
			// ignore
		}
	}

	async function toggleSmartNotifOptIn() {
		if (!auth.isLoggedIn) return;
		const next = !smartNotifOptIn;
		smartNotifOptIn = next;
		const res = await api.put('/personalization/preferences', {
			preferred_cuisines: preferredCuisines,
			smart_notif_opt_in: next,
			lat,
			lng,
			area_name: areaName
		});
		if (res.success) {
			toast.success(
				next
					? t('smart_weather_meal_alerts_enabled')
					: t('smart_weather_meal_alerts_paused')
			);
		}
	}

	function normalizeSearchTerms(raw: unknown): string[] {
		if (!Array.isArray(raw)) return [];
		return raw
			.map((item) => {
				if (typeof item === 'string') return item.trim();
				if (item && typeof item === 'object') {
					const obj = item as Record<string, unknown>;
					const candidate = obj.term ?? obj.query ?? obj.name ?? obj.label;
					return typeof candidate === 'string' ? candidate.trim() : '';
				}
				return '';
			})
			.filter(Boolean);
	}

	async function loadCatalogAndPrefs() {
		try {
			if (auth.isLoggedIn) {
				const res = await api.get<any>('/personalization/preferences');
				if (res.success && res.data) {
					preferredCuisines = Array.isArray(res.data.preferred_cuisines)
						? res.data.preferred_cuisines
						: [];
					topSearchTerms = normalizeSearchTerms(res.data.top_search_terms);
					if (typeof res.data.smart_notif_opt_in === 'boolean') {
						smartNotifOptIn = res.data.smart_notif_opt_in;
					}
					if (Array.isArray(res.data.catalog)) catalog = res.data.catalog;
				}
			} else {
				const res = await api.get<any>('/personalization/catalog');
				if (res.success && res.data && Array.isArray(res.data.options)) {
					catalog = res.data.options;
				}
			}
		} catch {
			// ignore
		}
	}

	async function loadFeed() {
		loading = true;
		try {
			const sid = encodeURIComponent(getPersonalizationSessionKey());
			const res = await api.get<any>(
				`/personalization/feed?lat=${lat}&lng=${lng}&limit=10&session_key=${sid}&lang=${encodeURIComponent(i18n.locale)}`
			);
			if (res.success && res.data) {
				isPersonalized = Boolean(res.data.personalized);
				if (res.data.meal_context) mealContext = res.data.meal_context;
				if (res.data.active_signals) {
					if (Array.isArray(res.data.active_signals.top_search_terms)) {
						topSearchTerms = normalizeSearchTerms(res.data.active_signals.top_search_terms);
					}
					if (Array.isArray(res.data.active_signals.preferred_cuisines)) {
						preferredCuisines = res.data.active_signals.preferred_cuisines;
					}
				}
				dishes = Array.isArray(res.data.recommended_dishes) ? res.data.recommended_dishes : [];
			}
		} catch {
			// ignore
		} finally {
			loading = false;
		}
	}

	async function toggleTaste(key: string) {
		const exists = preferredCuisines.includes(key);
		const next = exists
			? preferredCuisines.filter((k) => k !== key)
			: [...preferredCuisines, key];
		preferredCuisines = next;

		if (auth.isLoggedIn) {
			savingPrefs = true;
			try {
				const res = await api.put('/personalization/preferences', {
					preferred_cuisines: next,
					lat,
					lng,
					area_name: areaName
				});
				if (res.success) {
					toast.success(
						t('your_food_tastes_have_been_updated')
					);
				}
			} finally {
				savingPrefs = false;
			}
		} else {
			await trackBehavior({
				event_type: 'cuisine_click',
				cuisine_tag: key,
				lat,
				lng,
				area_name: areaName
			});
		}
		await loadFeed();
	}

	function handleQuickAdd(d: RecommendedDish) {
		const added = cart.addItem(
			d.merchant_id,
			d.restaurant_name,
			{ id: d.id, name: d.name, price: d.price, image: d.image_url, currency: d.currency },
			1,
			[],
			[],
			undefined,
			undefined,
			undefined,
			true
		);
		if (added) {
			trackBehavior({
				event_type: 'add_to_cart',
				query_text: d.name,
				merchant_id: d.merchant_id,
				product_id: d.id,
				lat,
				lng,
				area_name: areaName
			});
			toast.success(`"${d.name}" added to cart!`);
		}
	}

	function slide(dir: 'left' | 'right') {
		if (!sliderRef) return;
		const step = Math.max(sliderRef.clientWidth * 0.72, 300);
		sliderRef.scrollBy({ left: dir === 'right' ? step : -step, behavior: 'smooth' });
	}

	let hasMounted = false;

	onMount(async () => {
		await Promise.all([loadCatalogAndPrefs(), loadFeed(), loadLiveContext()]);
		hasMounted = true;
	});

	// Refetch whenever the user's location changes (not just on search tracking) so this
	// section doesn't keep showing dishes/distances from wherever they were before.
	$effect(() => {
		const _rk = refreshKey;
		const _lat = lat;
		const _lng = lng;
		if (!hasMounted) return;
		loadFeed();
	});
</script>

{#if dishes.length > 0 || catalog.length > 0}
	<section class="space-y-4">
		<!-- Header Row -->
		<div class="flex flex-wrap items-center justify-between gap-3">
			<div class="space-y-1">
				<div class="flex items-center gap-2 flex-wrap">
					<span
						class="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full bg-[#00EB79]/15 text-emerald-700 dark:text-[#00EB79] text-[11px] font-extrabold border border-[#00EB79]/30"
					>
						<Sparkles class="w-3 h-3" />
						<span>{isBn ? mealContext.label_bn : mealContext.label_en}</span>
					</span>
					{#if liveWeather}
						{@const WeatherIcon = WEATHER_ICONS[liveWeather.condition] ?? CloudSun}
						<span
							class="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full bg-sky-50 dark:bg-sky-500/15 text-sky-700 dark:text-sky-300 text-[11px] font-bold border border-sky-200/80 dark:border-sky-400/25"
						>
							<WeatherIcon class="w-3 h-3" />
							<span>{isBn ? liveWeather.summary_bn : liveWeather.summary_en}</span>
						</span>
					{/if}
					{#if topSearchTerms.length > 0}
						{@const compactTerms = topSearchTerms
							.map((term) => {
								const cleaned = String(term ?? '').replace(/\s+/g, ' ').trim();
								if (!cleaned) return '';
								const words = cleaned.split(' ').slice(0, 3).join(' ');
								return words.length > 24 ? `${words.slice(0, 23).trim()}…` : words;
							})
							.filter(Boolean)
							.slice(0, 2)}
						{#if compactTerms.length > 0}
							<span
								class="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full bg-slate-100 dark:bg-white/10 text-slate-600 dark:text-[#9dc2b5] text-[11px] font-semibold max-w-[240px]"
								title={topSearchTerms.slice(0, 2).join(', ')}
							>
								<Search class="w-3 h-3 text-[#00EB79] shrink-0" />
								<span class="truncate">
									{t('based_on')}
									{compactTerms.join(', ')}
								</span>
							</span>
						{/if}
					{/if}
				</div>
				<h2 class="text-xl sm:text-2xl font-black tracking-tight text-slate-900 dark:text-white">
					{isPersonalized
						? t('picked_for_your_taste_searches')
						: t('recommended_for_you_2')}
				</h2>
			</div>

			<div class="flex items-center gap-2">
				<button
					type="button"
					onclick={() => (showTastePicker = !showTastePicker)}
					class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-xl border text-xs font-bold transition-all cursor-pointer {showTastePicker
						? 'bg-[#00EB79] text-[#04110D] border-[#00EB79]'
						: 'bg-white dark:bg-[#091d16] border-slate-200 dark:border-white/15 text-slate-700 dark:text-white hover:border-[#00EB79]'}"
				>
					<SlidersHorizontal class="w-3.5 h-3.5" />
					<span>{t('tune_my_tastes')}</span>
					{#if preferredCuisines.length > 0}
						<span class="px-1.5 py-0.2 rounded-full bg-black/15 text-[10px] font-black">
							{preferredCuisines.length}
						</span>
					{/if}
				</button>

				<button
					type="button"
					onclick={() => slide('left')}
					aria-label="Previous"
					class="w-8 h-8 rounded-lg bg-slate-100 hover:bg-slate-200 dark:bg-white/10 dark:hover:bg-white/20 text-slate-700 dark:text-white flex items-center justify-center cursor-pointer"
				>
					<ChevronLeft class="w-4 h-4" />
				</button>
				<button
					type="button"
					onclick={() => slide('right')}
					aria-label="Next"
					class="w-8 h-8 rounded-lg bg-slate-100 hover:bg-slate-200 dark:bg-white/10 dark:hover:bg-white/20 text-slate-700 dark:text-white flex items-center justify-center cursor-pointer"
				>
					<ChevronRight class="w-4 h-4" />
				</button>
			</div>
		</div>

		<!-- Interactive Food Taste Chips Selector (always toggleable; shown by default if no prefs set yet) -->
		{#if showTastePicker || (!loading && !isPersonalized && catalog.length > 0)}
			<div
				class="p-4 rounded-2xl bg-white dark:bg-[#091d16] border border-slate-200/80 dark:border-white/10 space-y-2.5 shadow-2xs"
			>
				<div class="flex items-center justify-between gap-2">
					<p class="text-xs font-bold text-slate-700 dark:text-[#c8e3d9]">
						{t('pick_your_favourite_food_styles_to_personalize_you')}
					</p>
					{#if savingPrefs}
						<span class="inline-flex items-center gap-1 text-[11px] font-bold text-[#00EB79]">
							<Loader2 class="w-3 h-3 animate-spin" /> Saving...
						</span>
					{/if}
				</div>
				<div class="flex flex-wrap gap-2">
					{#each catalog as opt}
						{@const active = preferredCuisines.includes(opt.key)}
						{@const CuisineIcon = CUISINE_ICONS[opt.key] ?? UtensilsCrossed}
						<button
							type="button"
							onclick={() => toggleTaste(opt.key)}
							class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-full text-xs font-bold border transition-all cursor-pointer {active
								? 'bg-[#00EB79] text-[#04110D] border-[#00EB79] shadow-xs'
								: 'bg-slate-50 dark:bg-[#0b221a] border-slate-200 dark:border-white/12 text-slate-700 dark:text-slate-200 hover:border-[#00EB79]/60'}"
						>
							<CuisineIcon class="w-3.5 h-3.5" />
							<span>{isBn ? opt.label_bn : opt.label_en}</span>
							{#if active}
								<Check class="w-3.5 h-3.5 stroke-[3]" />
							{/if}
						</button>
					{/each}
				</div>
				{#if auth.isLoggedIn}
					<div class="pt-2 border-t border-slate-100 dark:border-white/10 flex items-center justify-between gap-2 flex-wrap">
						<span class="text-[11px] font-semibold text-slate-500 dark:text-[#8fb8a8]">
							<Bell class="h-3.5 w-3.5 shrink-0" strokeWidth={2} aria-hidden="true" />{t('smart_weather_mealtime_notifications_for_your_favo')}
						</span>
						<button
							type="button"
							onclick={toggleSmartNotifOptIn}
							class="px-3 py-1 rounded-full text-[11px] font-extrabold border cursor-pointer transition-all {smartNotifOptIn
								? 'bg-emerald-50 dark:bg-[#00EB79]/15 text-emerald-700 dark:text-[#00EB79] border-[#00EB79]/50'
								: 'bg-slate-100 dark:bg-white/10 text-slate-500 border-slate-200 dark:border-white/10'}"
						>
							{smartNotifOptIn ? (t('enabled')) : t('mads_status_paused')}
						</button>
					</div>
				{/if}
			</div>
		{/if}

		<!-- Personalized Dish Cards Carousel -->
		{#if loading && dishes.length === 0}
			<div class="flex gap-4 overflow-hidden">
				{#each [1, 2, 3, 4] as _}
					<div class="w-[260px] h-64 rounded-2xl bg-slate-200/70 dark:bg-white/5 animate-pulse shrink-0"></div>
				{/each}
			</div>
		{:else if dishes.length > 0}
			<div
				bind:this={sliderRef}
				class="flex gap-4 overflow-x-auto no-scrollbar scrollbar-none pb-2 scroll-smooth"
			>
				{#each dishes as dish}
					{@const est = getDeliveryEstimate({ distanceKm: dish.distance_km, prepTimeMin: dish.prep_time_avg })}
					<div
						class="group w-[250px] sm:w-[270px] flex-shrink-0 rounded-2xl bg-white dark:bg-[#091d16] border border-slate-200/80 dark:border-white/10 overflow-hidden shadow-2xs hover:shadow-md transition-all flex flex-col"
					>
						<a
							href="/restaurants/{dish.restaurant_slug || dish.merchant_id}"
							onclick={() =>
								trackBehavior({
									event_type: 'view_item',
									query_text: dish.name,
									merchant_id: dish.merchant_id,
									product_id: dish.id,
									lat,
									lng,
									area_name: areaName
								})}
							class="relative block h-36 w-full overflow-hidden bg-slate-100 dark:bg-[#04110D]"
						>
							<ProductImage fill src={dish.image_url} alt={dish.name} class="group-hover:scale-105 transition-transform duration-500" />
							<span
								class="absolute top-2.5 left-2.5 inline-flex items-center gap-1 px-2.5 py-1 rounded-full bg-white/95 dark:bg-[#04110D]/80 backdrop-blur-md text-slate-900 dark:text-[#00EB79] text-[10px] font-extrabold border border-slate-200/80 dark:border-[#00EB79]/35 shadow-xs"
							>
								<Sparkles class="h-3 w-3 shrink-0 text-[#5B4DFF] dark:text-[#00EB79]" strokeWidth={2.2} aria-hidden="true" />{isBn ? (dish.match_badge_bn || dish.match_badge) : (dish.match_badge_en || dish.match_badge)}
							</span>
						</a>

						<div class="p-3.5 flex-1 flex flex-col justify-between gap-2.5">
							<div class="space-y-1">
								<p class="text-[11px] font-bold text-emerald-700 dark:text-[#00EB79] truncate">
									{isBn ? (dish.match_reason_bn || dish.match_reason) : (dish.match_reason_en || dish.match_reason)}
								</p>
								<a
									href="/restaurants/{dish.restaurant_slug || dish.merchant_id}"
									class="block text-sm font-extrabold text-slate-900 dark:text-white truncate hover:text-[#00EB79]"
								>
									{isBn && dish.name_bn ? dish.name_bn : dish.name}
								</a>
								<p class="text-[11px] text-slate-500 dark:text-[#8fb8a8] truncate flex items-center gap-1.5 flex-wrap">
									<span class="truncate max-w-[120px] font-medium">{dish.restaurant_name}</span>
									<span class="inline-flex items-center gap-0.5 text-emerald-700 dark:text-[#00EB79] font-bold">
										<Clock class="w-3 h-3 shrink-0" />
										<span>{est.etaShortText}</span>
									</span>
									{#if est.distanceKm >= 0}
										<span>·</span>
										<span class="inline-flex items-center gap-0.5">
											<MapPin class="w-3 h-3 shrink-0 text-slate-400" />
											<span>{est.distanceText}</span>
										</span>
									{/if}
								</p>
							</div>

							<div class="flex items-center justify-between pt-2 border-t border-slate-100 dark:border-white/10">
								<span class="text-sm font-black text-slate-900 dark:text-white font-mono">
									{formatPrice(dish.price, dish.currency)}
								</span>
								<button
									type="button"
									onclick={() => handleQuickAdd(dish)}
									class="inline-flex items-center gap-1 px-3 py-1.5 rounded-xl bg-[#00EB79] hover:bg-[#00d16b] text-[#04110D] text-xs font-black transition-colors cursor-pointer"
								>
									<Plus class="w-3.5 h-3.5 stroke-[2.6]" />
									<span>{t('add')}</span>
								</button>
							</div>
						</div>
					</div>
				{/each}
			</div>
		{/if}
	</section>
{/if}
