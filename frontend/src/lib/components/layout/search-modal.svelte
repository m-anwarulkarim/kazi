<script lang="ts">
	import { Flame, Search, X, Star, Clock, MapPin, Plus, Store, Sparkles, TrendingUp } from 'lucide-svelte';
	import { cart } from '$lib/stores/cart.svelte';
	import { toast } from 'svelte-sonner';

	interface RestaurantItem {
		id: string;
		name: string;
		slug?: string;
		rating?: number;
		distance_km?: number;
		avg_prep_time?: number;
		banner_url?: string;
		logo_url?: string;
	}

	interface DishItem {
		id: string;
		restaurantId: string;
		restaurantName: string;
		name: string;
		description?: string;
		basePrice: number;
		discountPrice: number;
		imageUrl?: string;
	}

	interface Props {
		isOpen: boolean;
		searchQuery?: string;
		restaurants?: RestaurantItem[];
		dishes?: DishItem[];
		onSelectKeyword?: (keyword: string) => void;
	}

	let {
		isOpen = $bindable(false),
		searchQuery = $bindable(''),
		restaurants = [],
		dishes = [],
		onSelectKeyword
	}: Props = $props();

	let inputEl: HTMLInputElement | null = $state(null);

	// Featured Brands / Restaurants (Matching Rappi-style top circles)
	const featuredBrands = [
		{
			id: 'sultans',
			name: "Sultan's Dine",
			query: 'সুলতান',
			bg: 'bg-amber-800',
			logoText: 'SD',
			logoUrl: 'https://images.unsplash.com/photo-1589302168068-964664d93dc0?w=120&auto=format&fit=crop&q=80'
		},
		{
			id: 'kacchi',
			name: 'Kacchi Bhai',
			query: 'কাচ্চি ভাই',
			bg: 'bg-red-700',
			logoText: 'KB',
			logoUrl: 'https://images.unsplash.com/photo-1563379091339-03b21ab4a4f8?w=120&auto=format&fit=crop&q=80'
		},
		{
			id: 'chillox',
			name: 'Chillox',
			query: 'চিলক্স',
			bg: 'bg-yellow-600',
			logoText: 'CX',
			logoUrl: 'https://images.unsplash.com/photo-1568901346375-23c9450c58cd?w=120&auto=format&fit=crop&q=80'
		},
		{
			id: 'turbo',
			name: 'Turbo Mart',
			query: 'টার্বো',
			bg: 'bg-slate-900',
			logoText: '⚡',
			logoUrl: 'https://images.unsplash.com/photo-1542838132-92c53300491e?w=120&auto=format&fit=crop&q=80'
		},
		{
			id: 'pizza',
			name: 'Pizza Hut',
			query: 'পিজ্জা',
			bg: 'bg-red-600',
			logoText: 'PH',
			logoUrl: 'https://images.unsplash.com/photo-1513104890138-7c749659a591?w=120&auto=format&fit=crop&q=80'
		},
		{
			id: 'madchef',
			name: 'Madchef',
			query: 'ম্যাডশেফ',
			bg: 'bg-orange-600',
			logoText: 'MC',
			logoUrl: 'https://images.unsplash.com/photo-1550547660-d9450f859349?w=120&auto=format&fit=crop&q=80'
		},
		{
			id: 'star',
			name: 'Star Kabab',
			query: 'স্টার কাবাব',
			bg: 'bg-emerald-800',
			logoText: 'SK',
			logoUrl: 'https://images.unsplash.com/photo-1555939594-58d7cb561ad1?w=120&auto=format&fit=crop&q=80'
		}
	];

	// Trending Searches (Rappi-style "Los más buscados")
	const trendingSearches = [
		{ name: 'কাচ্চি বিরিয়ানি', category: 'বিরিয়ানি', icon: '🍛', count: '1.2k+ অর্ডার' },
		{ name: 'জুসি বিফ বার্গার', category: 'বার্গার', icon: '🍔', count: '850+ অর্ডার' },
		{ name: 'চিকেন চিজ পিজ্জা', category: 'পিজ্জা', icon: '🍕', count: '640+ অর্ডার' },
		{ name: 'টার্বো দুধ ও ডিম', category: '১০-মি. গ্রোসারি', icon: '⚡', count: '2.1k+ অর্ডার' },
		{ name: 'ক্রিস্পি ফ্রাইড চিকেন', category: 'চিকেন', icon: '🍗', count: '520+ অর্ডার' },
		{ name: 'শাহী মোরগ পোলাও', category: 'পোলাও', icon: '🍲', count: '410+ অর্ডার' },
		{ name: 'কোল্ড কফি ও পানীয়', category: 'পানীয়', icon: '🥤', count: '380+ অর্ডার' },
		{ name: 'টাটকা মিষ্টি ও দই', category: 'বেকারি', icon: '🍰', count: '290+ অর্ডার' }
	];

	// Filtered live results
	const filteredRestaurants = $derived.by(() => {
		if (!searchQuery.trim()) return [];
		const q = searchQuery.toLowerCase().trim();
		return restaurants.filter((r) => r.name.toLowerCase().includes(q));
	});

	const filteredDishes = $derived.by(() => {
		if (!searchQuery.trim()) return [];
		const q = searchQuery.toLowerCase().trim();
		return dishes.filter(
			(d) =>
				d.name.toLowerCase().includes(q) ||
				(d.description && d.description.toLowerCase().includes(q)) ||
				d.restaurantName.toLowerCase().includes(q)
		);
	});

	function handleClose() {
		isOpen = false;
	}

	function handleSelectKeyword(kw: string) {
		searchQuery = kw;
		if (onSelectKeyword) {
			onSelectKeyword(kw);
		}
		// keep modal or close depending on preference; let's show filtered results in modal
	}

	function handleAddToCart(dish: DishItem) {
		const price = dish.discountPrice > 0 ? dish.discountPrice : dish.basePrice;
		const added = cart.addItem(
			dish.restaurantId,
			dish.restaurantName,
			{
				id: dish.id,
				name: dish.name,
				price: price
			},
			1,
			[]
		);

		if (added) {
			toast.success(`"${dish.name}" কার্টে যোগ করা হয়েছে!`);
		}
	}

	function handleKeyDown(e: KeyboardEvent) {
		if (e.key === 'Escape' && isOpen) {
			handleClose();
		}
	}

	$effect(() => {
		if (isOpen) {
			document.body.style.overflow = 'hidden';
			setTimeout(() => {
				inputEl?.focus();
			}, 100);
		} else {
			document.body.style.overflow = '';
		}
	});
</script>

<svelte:window onkeydown={handleKeyDown} />

{#if isOpen}
	<!-- Backdrop Overlay -->
	<div
		class="fixed inset-0 bg-slate-900/50 backdrop-blur-xs z-50 transition-opacity animate-in fade-in duration-200"
		onclick={handleClose}
		role="button"
		tabindex="0"
		onkeydown={(e) => e.key === 'Escape' && handleClose()}
	></div>

	<!-- Floating Popup Window (NOT fullscreen - genuine popup modal) -->
	<div
		class="fixed inset-x-3 sm:inset-x-auto sm:left-1/2 sm:-translate-x-1/2 top-16 sm:top-20 w-auto sm:w-[580px] max-h-[75vh] bg-white rounded-3xl shadow-2xl z-50 flex flex-col overflow-hidden animate-in zoom-in-95 fade-in duration-200 border border-slate-200/90 ring-1 ring-slate-900/10"
	>
		<!-- 1. TOP HEADER (Search Input Bar + Close Button) -->
		<div class="p-3 sm:p-3.5 bg-white border-b border-slate-100 flex items-center gap-2.5 shrink-0">
			<!-- Search Input Pill with Flame Logo / Icon -->
			<div class="flex-1 relative flex items-center bg-slate-100/90 hover:bg-slate-100 focus-within:bg-white focus-within:ring-2 focus-within:ring-[#5B4DFF]/30 rounded-2xl border border-slate-200/80 transition-all px-3 py-2">
				<!-- Rappi / Kazi Flame Emblem -->
				<div class="w-6 h-6 rounded-lg bg-gradient-to-tr from-[#5B4DFF] to-indigo-600 text-white flex items-center justify-center shrink-0 shadow-2xs mr-2">
					<Flame class="w-3.5 h-3.5" />
				</div>

				<input
					bind:this={inputEl}
					type="text"
					bind:value={searchQuery}
					placeholder="খাবার, রেস্তোরাঁ বা গ্রোসারি খুঁজুন..."
					class="w-full bg-transparent text-xs sm:text-sm text-slate-900 placeholder:text-slate-400 focus:outline-none"
				/>

				{#if searchQuery}
					<button
						type="button"
						onclick={() => {
							searchQuery = '';
							inputEl?.focus();
						}}
						aria-label="Clear query"
						class="w-5 h-5 rounded-full bg-slate-200 hover:bg-slate-300 text-slate-600 flex items-center justify-center text-xs shrink-0 transition-colors ml-1 cursor-pointer"
					>
						<X class="w-3 h-3" />
					</button>
				{/if}
			</div>

			<!-- Close Button -->
			<button
				type="button"
				onclick={handleClose}
				aria-label="Close search"
				class="w-9 h-9 rounded-2xl bg-slate-100 hover:bg-slate-200 text-slate-500 hover:text-slate-800 flex items-center justify-center transition-colors shrink-0 cursor-pointer"
			>
				<X class="w-4 h-4" />
			</button>
		</div>

		<!-- 2. SCROLLABLE BODY CONTENT -->
		<div class="flex-1 overflow-y-auto overscroll-contain divide-y divide-slate-100">
			<!-- A. Brand Carousel (Always visible at top, Rappi-style circular logos) -->
			<div class="p-4 bg-slate-50/50">
				<div class="text-[11px] font-bold text-slate-400 uppercase tracking-wider mb-2.5 flex items-center gap-1.5">
					<Sparkles class="w-3.5 h-3.5 text-[#5B4DFF]" />
					<span>জনপ্রিয় ব্র্যান্ড ও রেস্তোরাঁ</span>
				</div>
				<div class="flex items-center gap-3 overflow-x-auto pb-1 scrollbar-none">
					{#each featuredBrands as brand (brand.id)}
						<button
							type="button"
							onclick={() => handleSelectKeyword(brand.name)}
							class="flex flex-col items-center gap-1.5 shrink-0 group focus:outline-none"
						>
							<div class="w-14 h-14 sm:w-16 sm:h-16 rounded-full p-0.5 border-2 border-violet-100 group-hover:border-[#5B4DFF] transition-all overflow-hidden bg-white shadow-2xs">
								<img
									src={brand.logoUrl}
									alt={brand.name}
									class="w-full h-full object-cover rounded-full group-hover:scale-105 transition-transform"
									onerror={(e) => {
										// fallback to letter avatar if image fails
										const target = e.currentTarget as HTMLElement;
										target.style.display = 'none';
									}}
								/>
							</div>
							<span class="text-[11px] font-bold text-slate-700 group-hover:text-[#5B4DFF] transition-colors truncate max-w-[68px] text-center">
								{brand.name}
							</span>
						</button>
					{/each}
				</div>
			</div>

			<!-- B. If Searching: Live Results -->
			{#if searchQuery.trim()}
				<!-- Matching Restaurants -->
				{#if filteredRestaurants.length > 0}
					<div class="p-4 space-y-3">
						<div class="text-xs font-bold text-slate-500 uppercase tracking-wider flex items-center gap-1.5">
							<Store class="w-4 h-4 text-[#5B4DFF]" />
							<span>রেস্তোরাঁসমূহ ({filteredRestaurants.length})</span>
						</div>
						<div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
							{#each filteredRestaurants.slice(0, 4) as r}
								<a
									href="/restaurants/{r.slug || r.id}"
									onclick={handleClose}
									class="p-2.5 rounded-2xl bg-white border border-slate-200/80 hover:border-[#5B4DFF]/40 hover:shadow-xs transition-all flex items-center gap-3 group"
								>
									<div class="w-12 h-12 rounded-xl bg-violet-50 overflow-hidden shrink-0">
										<img
											src={r.banner_url || 'https://images.unsplash.com/photo-1555396273-367ea4eb4db5?w=120&auto=format&fit=crop&q=80'}
											alt={r.name}
											class="w-full h-full object-cover group-hover:scale-105 transition-transform"
										/>
									</div>
									<div class="min-w-0 flex-1">
										<h4 class="text-xs font-bold text-slate-900 truncate group-hover:text-[#5B4DFF] transition-colors">
											{r.name}
										</h4>
										<div class="flex items-center gap-2 text-[10px] text-slate-500 mt-0.5">
											{#if r.rating}
												<span class="flex items-center text-amber-600 font-bold">
													<Star class="w-3 h-3 fill-amber-500 text-amber-500 mr-0.5" />
													{r.rating.toFixed(1)}
												</span>
												<span>•</span>
											{/if}
											{#if r.avg_prep_time}
												<span>{r.avg_prep_time} মিনিট</span>
											{/if}
										</div>
									</div>
								</a>
							{/each}
						</div>
					</div>
				{/if}

				<!-- Matching Dishes -->
				{#if filteredDishes.length > 0}
					<div class="p-4 space-y-3">
						<div class="text-xs font-bold text-slate-500 uppercase tracking-wider flex items-center gap-1.5">
							<Sparkles class="w-4 h-4 text-emerald-600" />
							<span>খাবার ও আইটেমস ({filteredDishes.length})</span>
						</div>
						<div class="divide-y divide-slate-100">
							{#each filteredDishes.slice(0, 10) as dish}
								<div class="py-3 flex items-center justify-between gap-3 group">
									<div class="flex items-center gap-3 min-w-0">
										<div class="w-12 h-12 rounded-xl bg-slate-100 overflow-hidden shrink-0 border border-slate-200/60">
											<img
												src={dish.imageUrl || 'https://images.unsplash.com/photo-1546069901-ba9599a7e63c?w=120&auto=format&fit=crop&q=80'}
												alt={dish.name}
												class="w-full h-full object-cover group-hover:scale-105 transition-transform"
											/>
										</div>
										<div class="min-w-0">
											<h4 class="text-xs font-bold text-slate-900 truncate group-hover:text-[#5B4DFF] transition-colors">
												{dish.name}
											</h4>
											<div class="text-[11px] text-slate-400 truncate">
												{dish.restaurantName}
											</div>
											<div class="text-xs font-black text-slate-900 mt-0.5">
												৳{(dish.discountPrice > 0 ? dish.discountPrice : dish.basePrice).toLocaleString()}
												{#if dish.discountPrice > 0}
													<span class="text-[10px] text-slate-400 line-through font-normal ml-1">
														৳{dish.basePrice.toLocaleString()}
													</span>
												{/if}
											</div>
										</div>
									</div>

									<button
										type="button"
										onclick={() => handleAddToCart(dish)}
										class="w-8 h-8 rounded-full bg-[#5B4DFF]/10 hover:bg-[#5B4DFF] text-[#5B4DFF] hover:text-white flex items-center justify-center transition-all shrink-0"
										aria-label="Add to cart"
									>
										<Plus class="w-4 h-4" />
									</button>
								</div>
							{/each}
						</div>
					</div>
				{/if}

				<!-- No Results State -->
				{#if filteredRestaurants.length === 0 && filteredDishes.length === 0}
					<div class="p-8 text-center space-y-3">
						<div class="w-14 h-14 rounded-2xl bg-slate-100 text-slate-400 flex items-center justify-center mx-auto">
							<Search class="w-6 h-6" />
						</div>
						<h3 class="text-sm font-bold text-slate-800">
							"{searchQuery}" এর জন্য কোনো খাবার বা রেস্তোরাঁ পাওয়া যায়নি
						</h3>
						<p class="text-xs text-slate-400 max-w-sm mx-auto">
							বানান ঠিক আছে কিনা পরীক্ষা করুন অথবা নিচের জনপ্রিয় মেনু থেকে পছন্দ করুন
						</p>
					</div>
				{/if}
			{:else}
				<!-- C. When NOT Searching: Rappi "Los más buscados" (Trending Searches list) -->
				<div class="p-4 space-y-2.5">
					<div class="text-xs font-bold text-slate-900 tracking-tight flex items-center gap-1.5 pb-1">
						<TrendingUp class="w-4 h-4 text-rose-500" />
						<span>জনপ্রিয় অনুসন্ধান (Los más buscados)</span>
					</div>

					<div class="divide-y divide-slate-100">
						{#each trendingSearches as item}
							<button
								type="button"
								onclick={() => handleSelectKeyword(item.name)}
								class="w-full py-3 flex items-center justify-between text-left hover:bg-slate-50/80 px-2 rounded-xl transition-colors group"
							>
								<div class="flex items-center gap-3">
									<span class="text-xl shrink-0 group-hover:scale-110 transition-transform">
										{item.icon}
									</span>
									<div>
										<div class="text-xs sm:text-sm font-bold text-slate-800 group-hover:text-[#5B4DFF] transition-colors">
											{item.name}
										</div>
										<div class="text-[10px] text-slate-400">
											{item.category}
										</div>
									</div>
								</div>
								<span class="text-[11px] font-semibold text-slate-400 group-hover:text-[#5B4DFF] transition-colors">
									{item.count}
								</span>
							</button>
						{/each}
					</div>
				</div>
			{/if}
		</div>

		<!-- 3. FOOTER INFO -->
		<div class="p-3 bg-slate-50 border-t border-slate-100 flex items-center justify-between text-[11px] text-slate-500 shrink-0">
			<span>২৫-৩৫ মিনিটে দ্রুততম ডেলিভারি</span>
			<button
				type="button"
				onclick={handleClose}
				class="font-bold text-[#5B4DFF] hover:underline"
			>
				বন্ধ করুন
			</button>
		</div>
	</div>
{/if}
