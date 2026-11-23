<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { cart } from '$lib/stores/cart.svelte';
	import { userLocation } from '$lib/stores/location.svelte';
	import { getDeliveryEstimate } from '$lib/utils/delivery-eta';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import {
		ArrowLeft,
		Search,
		Star,
		Clock,
		Plus,
		Minus,
		ShoppingBag,
		SlidersHorizontal,
		Sparkles,
		Flame,
		ShieldCheck,
		UtensilsCrossed,
		MapPin,
		Tag,
		Award,
		ChevronRight
	} from 'lucide-svelte';

	import { PLACEHOLDER_IMG } from '$lib/utils/placeholder';

	// A "brand" is the set of real merchants whose slug or name matches the URL slug
	// (e.g. /brand/kacchi-bhai -> every "Kacchi Bhai ..." outlet). Nothing here is hardcoded.
	interface BrandOutlet {
		id: string;
		business_name: string;
		slug: string;
		logo_url?: string;
		cover_image_url?: string;
		description?: string;
		rating_avg: number;
		rating_count: number;
		prep_time_avg?: number;
		distance_km?: number;
		full_address?: string;
		location?: { lat: number; lng: number };
	}

	interface BrandProduct {
		id: string;
		restaurantId: string;
		restaurantName: string;
		name: string;
		description: string;
		basePrice: number;
		discountPrice: number;
		imageUrl: string;
		foodType: string;
		spicyLevel: string;
		rating: number;
		prepTime: number;
		isSpecial?: boolean;
		distanceKm?: number;
		merchantLat?: number;
		merchantLng?: number;
		merchantAddress?: string;
	}

	let loading = $state(true);
	let loadError = $state('');
	let outlets = $state<BrandOutlet[]>([]);
	let allDishes = $state<BrandProduct[]>([]);
	let searchQuery = $state('');
	let sortBy = $state<'serial' | 'price_asc' | 'price_desc' | 'rating'>('serial');
	let filterFoodType = $state<'ALL' | 'HALAL' | 'VEG' | 'SPECIAL'>('ALL');

	let slug = $derived((page.params.slug || '').toLowerCase());
	let slugWords = $derived(slug.split('-').filter((w) => w.length > 1));

	function brandNameOf(name: string): string {
		// "Kacchi Bhai - Dhanmondi" -> "Kacchi Bhai"
		return name.split(/\s+[-–|(]\s*/)[0].trim();
	}

	let meta = $derived.by(() => {
		const first = outlets[0];
		const totalReviews = outlets.reduce((s, o) => s + (o.rating_count || 0), 0);
		const weighted = outlets.reduce((s, o) => s + (o.rating_avg || 0) * (o.rating_count || 0), 0);
		const fallbackTitle = slugWords.map((w) => w.charAt(0).toUpperCase() + w.slice(1)).join(' ');
		return {
			title: first ? brandNameOf(first.business_name) : fallbackTitle,
			titleEn: first ? brandNameOf(first.business_name) : fallbackTitle,
			subtitle: first?.description || '',
			logoUrl: first?.logo_url || '',
			bannerImage: first?.cover_image_url || first?.logo_url || PLACEHOLDER_IMG,
			rating: totalReviews > 0 ? Math.round((weighted / totalReviews) * 10) / 10 : 0,
			reviewsCount: totalReviews,
			outlets: outlets.length
		};
	});

	function toBengaliNum(num: number): string {
		const bengaliDigits = ['০', '১', '২', '৩', '৪', '৫', '৬', '৭', '৮', '৯'];
		return String(num)
			.split('')
			.map((d) => bengaliDigits[Number(d)] ?? d)
			.join('');
	}

	function matchesBrand(o: BrandOutlet): boolean {
		const s = (o.slug || '').toLowerCase();
		const n = (o.business_name || '').toLowerCase().replace(/['’]/g, '');
		return s === slug || s.startsWith(slug + '-') || slugWords.every((w) => n.includes(w));
	}

	async function loadBrandDishes() {
		loading = true;
		loadError = '';
		outlets = [];
		allDishes = [];
		try {
			const q = slugWords.join(' ');
			const res = await api.get<{ hits: BrandOutlet[] }>(
				`/restaurants/search?q=${encodeURIComponent(q)}&limit=30&lat=${userLocation.lat}&lng=${userLocation.lng}`
			);
			const hits = Array.isArray(res?.data?.hits) ? res.data.hits : [];
			outlets = hits.filter(matchesBrand);

			const dishes: BrandProduct[] = [];
			await Promise.all(
				outlets.map((r) =>
					api
						.get<any[]>(`/restaurants/${r.id}/menu`)
						.then((mRes) => {
							if (!mRes.success || !Array.isArray(mRes.data)) return;
							for (const cat of mRes.data) {
								for (const it of cat.products || cat.items || []) {
									if (it.is_available === false) continue;
									const sell = Math.round((it.price || 0) / 100);
									const old =
										it.compare_at_price && it.compare_at_price > it.price ? Math.round(it.compare_at_price / 100) : 0;
									dishes.push({
										id: it.id,
										restaurantId: r.id,
										restaurantName: r.business_name,
										name: it.name,
										description: it.description || '',
										basePrice: old || sell,
										discountPrice: old ? sell : 0,
										imageUrl: (it.image_urls && it.image_urls[0]) || it.image_url || PLACEHOLDER_IMG,
										foodType: it.food_type || '',
										spicyLevel: it.spicy_level || '',
										rating: r.rating_avg || 0,
										prepTime: r.prep_time_avg || 20,
										isSpecial: !!old,
										distanceKm: r.distance_km,
										merchantLat: r.location?.lat,
										merchantLng: r.location?.lng,
										merchantAddress: r.full_address
									});
								}
							}
						})
						.catch(() => {})
				)
			);
			allDishes = dishes;
		} catch (err) {
			console.error('Failed to load brand:', err);
			loadError = t('could_not_load_this_brand_check_the_server_or_your');
		} finally {
			loading = false;
		}
	}

	// Filtered & Sorted Dishes
	let processedDishes = $derived.by(() => {
		let list = [...allDishes];

		// Filter by search query
		if (searchQuery.trim()) {
			const q = searchQuery.toLowerCase();
			list = list.filter(
				(d) =>
					d.name.toLowerCase().includes(q) ||
					d.description.toLowerCase().includes(q) ||
					d.restaurantName.toLowerCase().includes(q)
			);
		}

		// Filter by food type
		if (filterFoodType === 'HALAL') {
			list = list.filter((d) => d.foodType === 'HALAL');
		} else if (filterFoodType === 'VEG') {
			list = list.filter((d) => d.foodType === 'VEG');
		} else if (filterFoodType === 'SPECIAL') {
			list = list.filter((d) => d.isSpecial || d.discountPrice > 0);
		}

		// Sorting
		if (sortBy === 'price_asc') {
			list.sort((a, b) => {
				const pa = a.discountPrice > 0 ? a.discountPrice : a.basePrice;
				const pb = b.discountPrice > 0 ? b.discountPrice : b.basePrice;
				return pa - pb;
			});
		} else if (sortBy === 'price_desc') {
			list.sort((a, b) => {
				const pa = a.discountPrice > 0 ? a.discountPrice : a.basePrice;
				const pb = b.discountPrice > 0 ? b.discountPrice : b.basePrice;
				return pb - pa;
			});
		} else if (sortBy === 'rating') {
			list.sort((a, b) => b.rating - a.rating);
		}

		return list;
	});

	let uniqueOutletsCount = $derived.by(() => {
		const set = new Set(processedDishes.map((d) => d.restaurantId));
		return Math.max(set.size, 1);
	});

	function handleAddToCart(dish: BrandProduct) {
		const price = dish.discountPrice > 0 ? dish.discountPrice : dish.basePrice;
		const added = cart.addItem(
			dish.restaurantId,
			dish.restaurantName,
			{ id: dish.id, name: dish.name, price },
			1,
			[]
		);

		if (added) {
			toast.success(`"${dish.name}" সফলভাবে কার্টে যোগ করা হয়েছে!`);
		}
	}

	function getCartItemQuantity(dishId: string): number {
		const item = cart.items.find((i) => i.menuItemId === dishId);
		return item ? item.quantity : 0;
	}

	function updateCartQuantity(dishId: string, delta: number) {
		const item = cart.items.find((i) => i.menuItemId === dishId);
		if (item) {
			cart.updateQuantity(item.id, delta);
		}
	}

	onMount(() => {
		loadBrandDishes();
	});

	// Reactively reload if route slug changes
	$effect(() => {
		if (slug) {
			loadBrandDishes();
		}
	});
</script>

<svelte:head>
	<title>{meta.title} | KAZI SuperApp</title>
</svelte:head>

<div class="space-y-6 pb-36 max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 pt-5">
	<!-- Top Navigation Header -->
	<div class="flex items-center justify-between gap-4">
		<div class="flex items-center gap-3">
			<a href="/">
				<Button
					variant="outline"
					size="icon"
					class="rounded-xl border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-300 hover:text-slate-900 h-10 w-10 cursor-pointer shadow-2xs"
				>
					<ArrowLeft class="w-4 h-4" />
				</Button>
			</a>
			<div>
				<div class="flex items-center gap-2">
					<h1 class="text-xl sm:text-2xl font-black text-slate-900 dark:text-white tracking-tight flex items-center gap-2">
						<span>{meta.title}</span>
					</h1>
					<Badge class="bg-violet-50 text-[#00EB79] border-violet-200 text-[11px] font-bold">
						{meta.titleEn}
					</Badge>
				</div>
				<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5 flex items-center gap-1.5">
					<MapPin class="w-3.5 h-3.5 text-rose-500" />
					<span>ডেলিভারি লোকেশন: {userLocation.areaName || 'আপনার এলাকা'}</span>
				</p>
			</div>
		</div>

		<!-- Direct Link to Cart if items present -->
		{#if cart.totalCount > 0}
			<a href="/cart">
				<Button class="bg-[#00EB79] hover:bg-indigo-600 text-[#04110D] rounded-xl text-xs font-bold h-10 px-4 shadow-sm flex items-center gap-2 cursor-pointer">
					<ShoppingBag class="w-4 h-4" />
					<span>কার্ট ({toBengaliNum(cart.totalCount)})</span>
				</Button>
			</a>
		{/if}
	</div>

	<!-- Brand Hero (real outlets only) -->
	{#if !loading && outlets.length === 0}
		<div class="py-16 text-center bg-white dark:bg-slate-900 rounded-3xl border border-slate-200/80 dark:border-slate-800 p-8 space-y-3">
			<UtensilsCrossed class="w-12 h-12 text-slate-300 dark:text-slate-600 mx-auto" />
			<h2 class="text-base font-bold text-slate-800 dark:text-slate-200">
				{loadError ||
					(i18n.isBangla
						? `"${meta.title}" নামে কোনো রেস্তোরাঁ প্ল্যাটফর্মে নেই`
						: `No restaurant named "${meta.title}" is on the platform`)}
			</h2>
			{#if !loadError}
				<p class="text-xs text-slate-500 dark:text-slate-400">
					{t('try_searching_with_another_name')}
				</p>
			{/if}
			<a href="/search?q={encodeURIComponent(meta.title)}" class="inline-block text-xs font-bold text-[#00EB79] hover:underline">
				{t('search_instead')}
			</a>
		</div>
	{:else}
		<div class="bg-gradient-to-r from-slate-900 via-slate-800 to-slate-900 text-white rounded-3xl p-6 sm:p-8 shadow-xl border border-slate-800 relative overflow-hidden">
			<div class="relative z-10 flex flex-col md:flex-row md:items-center justify-between gap-6">
				<div class="space-y-3 max-w-2xl">
					<div class="flex items-center gap-3">
						<div class="w-14 h-14 rounded-2xl overflow-hidden bg-white/10 border border-white/20 flex items-center justify-center shrink-0">
							{#if meta.logoUrl}
								<img src={meta.logoUrl} alt={meta.title} class="w-full h-full object-cover" />
							{:else}
								<span class="text-lg font-black">{meta.title.slice(0, 2).toUpperCase()}</span>
							{/if}
						</div>
						<h2 class="text-2xl sm:text-3xl font-black tracking-tight">{meta.title}</h2>
					</div>
					{#if meta.subtitle}
						<p class="text-sm text-slate-300 leading-relaxed">{meta.subtitle}</p>
					{/if}
					<div class="flex flex-wrap items-center gap-2.5 pt-1 text-xs">
						<div class="px-3 py-1.5 rounded-xl bg-white/10 font-bold text-slate-200 border border-white/10 flex items-center gap-1.5">
							<MapPin class="w-3.5 h-3.5 text-rose-400" />
							<span>{i18n.isBangla ? `${toBengaliNum(meta.outlets)} টি আউটলেট` : `${meta.outlets} outlet${meta.outlets === 1 ? '' : 's'}`}</span>
						</div>
						<div class="px-3 py-1.5 rounded-xl bg-white/10 font-bold text-slate-200 border border-white/10 flex items-center gap-1.5">
							<UtensilsCrossed class="w-3.5 h-3.5 text-amber-400" />
							<span>{i18n.isBangla ? `মোট ${toBengaliNum(processedDishes.length)} টি আইটেম` : `${processedDishes.length} items`}</span>
						</div>
						<div class="px-3 py-1.5 rounded-xl bg-white/10 font-bold text-slate-200 border border-white/10 flex items-center gap-1.5">
							<Star class="w-3.5 h-3.5 text-amber-400 fill-amber-400" />
							{#if meta.reviewsCount > 0}
								<span>{meta.rating} ({meta.reviewsCount})</span>
							{:else}
								<span>{t('no_reviews_yet')}</span>
							{/if}
						</div>
					</div>
				</div>
				<div class="hidden md:block shrink-0">
					<div class="w-52 h-40 rounded-2xl overflow-hidden border border-white/20 shadow-2xl">
						<img src={meta.bannerImage} alt={meta.title} class="w-full h-full object-cover" />
					</div>
				</div>
			</div>
		</div>
	{/if}

	<!-- Controls Bar: Search & Sorting Filters -->
	<div class="bg-white dark:bg-slate-900 rounded-2xl p-4 border border-slate-200/80 dark:border-slate-800 shadow-2xs space-y-3">
		<div class="flex flex-col md:flex-row md:items-center justify-between gap-3">
			<!-- In-Brand Search -->
			<div class="relative flex-1 max-w-md">
				<Search class="absolute left-3.5 top-1/2 -translate-y-1/2 w-4 h-4 text-slate-400 dark:text-slate-500" />
				<input
					type="text"
					bind:value={searchQuery}
					placeholder="{meta.title}-এর খাবার বা আইটেম খুঁজুন..."
					class="w-full pl-10 pr-4 py-2 text-xs rounded-xl border border-slate-200 dark:border-slate-700 focus:outline-none focus:border-[#00EB79] focus:ring-2 focus:ring-[#00EB79]/20 transition-all text-slate-900 dark:text-white bg-slate-50/50 dark:bg-slate-800"
				/>
			</div>

			<!-- Sorting Tabs -->
			<div class="flex items-center gap-1.5 overflow-x-auto no-scrollbar">
				<span class="text-[11px] font-bold text-slate-400 dark:text-slate-500 shrink-0 mr-1 flex items-center gap-1">
					<SlidersHorizontal class="w-3 h-3" />
					<span>সর্টিং:</span>
				</span>

				<button
					onclick={() => (sortBy = 'serial')}
					class="px-3 py-1.5 rounded-xl text-xs font-bold transition-all whitespace-nowrap cursor-pointer border {sortBy === 'serial'
						? 'bg-[#00EB79] text-[#04110D] border-[#00EB79] shadow-xs'
						: 'bg-slate-50 dark:bg-slate-800 text-slate-700 dark:text-slate-300 border-slate-200 dark:border-slate-700 hover:bg-slate-100 dark:hover:bg-slate-700'}"
				>
					সিরিয়াল অনুযায়ী
				</button>

				<button
					onclick={() => (sortBy = 'price_asc')}
					class="px-3 py-1.5 rounded-xl text-xs font-bold transition-all whitespace-nowrap cursor-pointer border {sortBy === 'price_asc'
						? 'bg-[#00EB79] text-[#04110D] border-[#00EB79] shadow-xs'
						: 'bg-slate-50 dark:bg-slate-800 text-slate-700 dark:text-slate-300 border-slate-200 dark:border-slate-700 hover:bg-slate-100 dark:hover:bg-slate-700'}"
				>
					দাম: কম থেকে বেশি
				</button>

				<button
					onclick={() => (sortBy = 'price_desc')}
					class="px-3 py-1.5 rounded-xl text-xs font-bold transition-all whitespace-nowrap cursor-pointer border {sortBy === 'price_desc'
						? 'bg-[#00EB79] text-[#04110D] border-[#00EB79] shadow-xs'
						: 'bg-slate-50 dark:bg-slate-800 text-slate-700 dark:text-slate-300 border-slate-200 dark:border-slate-700 hover:bg-slate-100 dark:hover:bg-slate-700'}"
				>
					দাম: বেশি থেকে কম
				</button>

				<button
					onclick={() => (sortBy = 'rating')}
					class="px-3 py-1.5 rounded-xl text-xs font-bold transition-all whitespace-nowrap cursor-pointer border {sortBy === 'rating'
						? 'bg-[#00EB79] text-[#04110D] border-[#00EB79] shadow-xs'
						: 'bg-slate-50 dark:bg-slate-800 text-slate-700 dark:text-slate-300 border-slate-200 dark:border-slate-700 hover:bg-slate-100 dark:hover:bg-slate-700'}"
				>
					সেরা রেটিং
				</button>
			</div>
		</div>

		<!-- Secondary Category Filter Badges -->
		<div class="flex items-center gap-2 pt-1 border-t border-slate-100 dark:border-slate-800 overflow-x-auto no-scrollbar">
			<span class="text-[11px] font-bold text-slate-400 dark:text-slate-500 shrink-0">ফিল্টার:</span>
			<button
				onclick={() => (filterFoodType = 'ALL')}
				class="px-2.5 py-1 rounded-lg text-[11px] font-bold cursor-pointer transition-all {filterFoodType === 'ALL'
					? 'bg-slate-900 text-white dark:bg-white dark:text-slate-900'
					: 'bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-400 hover:bg-slate-200'}"
			>
				সকল আইটেম
			</button>
			<button
				onclick={() => (filterFoodType = 'SPECIAL')}
				class="px-2.5 py-1 rounded-lg text-[11px] font-bold cursor-pointer transition-all {filterFoodType === 'SPECIAL'
					? 'bg-amber-500 text-white'
					: 'bg-amber-50 dark:bg-amber-950/30 text-amber-700 dark:text-amber-400 border border-amber-200 dark:border-amber-800 hover:bg-amber-100'}"
			>
				স্পেশাল অফার
			</button>
			<button
				onclick={() => (filterFoodType = 'HALAL')}
				class="px-2.5 py-1 rounded-lg text-[11px] font-bold cursor-pointer transition-all {filterFoodType === 'HALAL'
					? 'bg-emerald-600 text-white'
					: 'bg-emerald-50 dark:bg-emerald-950/30 text-emerald-700 dark:text-emerald-400 border border-emerald-200 dark:border-emerald-800 hover:bg-emerald-100'}"
			>
				১০০% হালাল
			</button>
			<button
				onclick={() => (filterFoodType = 'VEG')}
				class="px-2.5 py-1 rounded-lg text-[11px] font-bold cursor-pointer transition-all {filterFoodType === 'VEG'
					? 'bg-emerald-600 text-white'
					: 'bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-400 hover:bg-slate-200'}"
			>
				ভেজ ও সাইডস
			</button>
		</div>
	</div>

	<!-- Product Cards Grid -->
	{#if loading}
		<div class="py-24 text-center space-y-3">
			<div class="w-8 h-8 border-3 border-[#00EB79] border-t-transparent rounded-full animate-spin mx-auto"></div>
			<p class="text-xs text-slate-500 dark:text-slate-400 font-medium">{meta.title}-এর প্রোডাক্টসমূহ লোড হচ্ছে...</p>
		</div>
	{:else if processedDishes.length > 0}
		<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-5">
			{#each processedDishes as dish, idx}
				{@const finalPrice = dish.discountPrice > 0 ? dish.discountPrice : dish.basePrice}
				{@const cartQty = getCartItemQuantity(dish.id)}
				{@const dishEta = getDeliveryEstimate({
					distanceKm: dish.distanceKm,
					merchantLat: dish.merchantLat,
					merchantLng: dish.merchantLng,
					userLat: userLocation.lat,
					userLng: userLocation.lng,
					prepTimeMin: dish.prepTime
				})}

				<div class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 hover:border-[#00EB79]/40 hover:shadow-md transition-all duration-200 overflow-hidden flex flex-col justify-between group">
					<!-- Top Image Container with Serial & Offer Badges -->
					<div>
						<div class="relative aspect-4/3 overflow-hidden bg-slate-100 dark:bg-slate-800">
							<img
								src={dish.imageUrl}
								alt={dish.name}
								class="w-full h-full object-cover group-hover:scale-105 transition-transform duration-300"
							/>
							<div class="absolute inset-0 bg-gradient-to-t from-slate-950/65 via-transparent to-transparent"></div>

							<!-- Serial Badge (#১, #২, ...) -->
							<div class="absolute top-2.5 left-2.5 z-10">
								<div class="px-2.5 py-1 rounded-xl bg-slate-950/85 backdrop-blur-md text-amber-400 border border-amber-400/40 text-xs font-black tracking-wide shadow-md flex items-center gap-1">
									<span class="text-[10px] text-amber-300/80">#</span>
									<span>{toBengaliNum(idx + 1)}</span>
								</div>
							</div>

							<!-- Badges on Top Right -->
							<div class="absolute top-2.5 right-2.5 z-10 flex items-center gap-1.5">
								{#if dish.discountPrice > 0}
									<div class="px-2 py-0.5 rounded-lg bg-rose-600 text-white text-[10px] font-bold shadow-xs">
										ছাড়
									</div>
								{/if}
								<div class="px-2 py-0.5 rounded-lg bg-slate-950/80 backdrop-blur-md text-cyan-300 text-[10px] font-bold border border-cyan-400/30 flex items-center gap-1">
									<MapPin class="w-3 h-3" />
									<span>{dishEta.distanceText}</span>
								</div>
								<div class="px-2 py-0.5 rounded-lg bg-slate-950/80 backdrop-blur-md text-emerald-400 text-[10px] font-bold border border-emerald-400/30 flex items-center gap-1">
									<Clock class="w-3 h-3" />
									<span>{dishEta.etaShortText}</span>
								</div>
							</div>

							<!-- Outlet & Rating Overlay at Bottom of Image -->
							<div class="absolute bottom-2.5 inset-x-2.5 text-white flex items-center justify-between">
								<a
									href="/restaurants/{dish.restaurantId}"
									class="text-[11px] font-bold text-white/95 hover:text-amber-300 transition-colors truncate flex items-center gap-1 bg-black/50 backdrop-blur-xs px-2 py-0.5 rounded-md"
								>
									<span>{dish.restaurantName}</span>
									<span class="text-amber-300">→</span>
								</a>

								<div class="flex items-center gap-1 bg-black/50 backdrop-blur-xs px-1.5 py-0.5 rounded-md text-[10px] font-bold text-amber-400 shrink-0">
									<Star class="w-3 h-3 fill-amber-400 text-amber-400" />
									<span>{dish.rating}</span>
								</div>
							</div>
						</div>

						<!-- Content Details -->
						<div class="p-3.5 space-y-2">
							<div class="flex items-start justify-between gap-2">
								<h3 class="font-bold text-sm text-slate-900 dark:text-white group-hover:text-[#00EB79] transition-colors leading-snug line-clamp-1">
									{dish.name}
								</h3>
							</div>

							<p class="text-[11px] text-slate-500 dark:text-slate-400 line-clamp-2 leading-relaxed">
								{dish.description}
							</p>
							<div class="flex flex-wrap items-center gap-1.5 pt-1">
								<span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-md bg-cyan-50 dark:bg-cyan-950/40 text-cyan-700 dark:text-cyan-300 text-[10px] font-bold">
									<MapPin class="w-3 h-3 shrink-0" />
									{dishEta.distanceText} {t('away')}
								</span>
								<span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-md bg-emerald-50 dark:bg-emerald-950/40 text-emerald-700 dark:text-emerald-300 text-[10px] font-bold">
									<Clock class="w-3 h-3 shrink-0" />
									{dishEta.etaText}
								</span>
							</div>
						</div>
					</div>

					<!-- Bottom Pricing & Add to Cart Controls -->
					<div class="p-3.5 pt-0 border-t border-slate-100 dark:border-slate-800/80 mt-2 flex items-center justify-between gap-3">
						<div>
							<div class="flex items-baseline gap-1.5">
								<span class="text-base font-black text-slate-900 dark:text-white">৳{toBengaliNum(finalPrice)}</span>
								{#if dish.discountPrice > 0}
									<span class="text-xs text-slate-400 dark:text-slate-500 line-through">৳{toBengaliNum(dish.basePrice)}</span>
								{/if}
							</div>
							<span class="text-[10px] text-emerald-600 font-semibold block">তাজা ডেলিভারি</span>
						</div>

						<!-- Quick Add Button or Quantity Stepper -->
						<div>
							{#if cartQty > 0}
								<div class="flex items-center gap-1.5 bg-violet-50 dark:bg-violet-950/40 border border-violet-200 dark:border-violet-700/60 p-1 rounded-xl">
									<button
										type="button"
										onclick={() => updateCartQuantity(dish.id, -1)}
										class="w-6 h-6 rounded-lg bg-white dark:bg-slate-800 flex items-center justify-center text-[#00EB79] hover:bg-violet-100 transition-colors shadow-2xs font-bold cursor-pointer"
										title="কমান"
									>
										<Minus class="w-3 h-3" />
									</button>
									<span class="w-5 text-center text-xs font-black text-[#00EB79]">
										{toBengaliNum(cartQty)}
									</span>
									<button
										type="button"
										onclick={() => updateCartQuantity(dish.id, 1)}
										class="w-6 h-6 rounded-lg bg-[#00EB79] flex items-center justify-center text-[#04110D] hover:bg-indigo-600 transition-colors shadow-2xs font-bold cursor-pointer"
										title="বাড়ান"
									>
										<Plus class="w-3 h-3" />
									</button>
								</div>
							{:else}
								<Button
									onclick={() => handleAddToCart(dish)}
									class="bg-[#00EB79] hover:bg-indigo-600 text-[#04110D] rounded-xl text-xs font-bold h-8 px-3.5 shadow-xs flex items-center gap-1.5 cursor-pointer active:scale-95 transition-all"
								>
									<Plus class="w-3.5 h-3.5" />
									<span>কার্টে যোগ</span>
								</Button>
							{/if}
						</div>
					</div>
				</div>
			{/each}
		</div>
	{:else}
		<div class="py-20 text-center bg-white dark:bg-slate-900 rounded-3xl border border-slate-200/80 dark:border-slate-800 p-8 space-y-4">
			<UtensilsCrossed class="w-12 h-12 text-slate-300 dark:text-slate-600 mx-auto" />
			<div class="space-y-1">
				<h3 class="text-base font-bold text-slate-800 dark:text-slate-200">কোনো খাবার পাওয়া যায়নি</h3>
				<p class="text-xs text-slate-500 dark:text-slate-400">আপনার সার্চ বা ফিল্টার পরিবর্তন করে পুনরায় চেষ্টা করুন।</p>
			</div>
			<Button
				variant="outline"
				onclick={() => {
					searchQuery = '';
					filterFoodType = 'ALL';
					sortBy = 'serial';
				}}
				class="text-xs rounded-xl cursor-pointer"
			>
				সকল ফিল্টার ক্লিয়ার করুন
			</Button>
		</div>
	{/if}

	<!-- Floating Bottom Cart Bar (when cart has items) -->
	{#if cart.totalCount > 0}
		<div class="fixed bottom-20 lg:bottom-6 inset-x-4 max-w-2xl mx-auto z-40 animate-in fade-in slide-in-from-bottom-4 duration-200">
			<div class="bg-[#0F172A] text-white p-4 rounded-2xl shadow-2xl flex items-center justify-between border border-slate-700 gap-4">
				<div class="flex items-center gap-3">
					<div class="w-10 h-10 rounded-xl bg-[#00EB79] flex items-center justify-center text-[#04110D] font-bold shrink-0">
						<ShoppingBag class="w-5 h-5" />
					</div>
					<div>
						<div class="text-xs text-slate-400">
							{toBengaliNum(cart.totalCount)} টি আইটেম ({cart.restaurantName || 'রেস্তোরাঁ'})
						</div>
						<div class="text-base font-black text-white">
							৳{toBengaliNum(cart.itemsTotal)}
						</div>
					</div>
				</div>

				<a href="/cart">
					<Button class="bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] rounded-xl text-xs font-bold h-10 px-5 shadow-lg shadow-[#00EB79]/30 cursor-pointer">
						<span>কার্ট দেখুন ও অর্ডার করুন →</span>
					</Button>
				</a>
			</div>
		</div>
	{/if}
</div>
