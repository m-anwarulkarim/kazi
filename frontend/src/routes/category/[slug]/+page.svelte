<script lang="ts">
	import { PLACEHOLDER_IMG } from '$lib/utils/placeholder';
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { cart } from '$lib/stores/cart.svelte';
	import { userLocation } from '$lib/stores/location.svelte';
	import { country as countryStore } from '$lib/stores/country.svelte';
	import { getDeliveryEstimate } from '$lib/utils/delivery-eta';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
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
		CheckCircle2,
		Sparkles,
		Flame,
		ShieldCheck,
		UtensilsCrossed,
		MapPin,
		Tag
	} from 'lucide-svelte';

	interface CategoryMeta {
		title: string;
		titleBn: string;
		subtitle: string;
		keywords: string[];
		bannerImage: string;
		gradient: string;
	}

	const categoryDirectory: Record<string, CategoryMeta> = {
		biryani: {
			title: 'Biryani & Polao Collection', titleBn: 'কাচ্চি ও বিরিয়ানি',
			subtitle: 'Best Basmati & Chinigura kacchi, Shahi chicken polao and Dhaka tehari in the city',
			keywords: ['biryani', 'কাচ্চি', 'বিরিয়ানি', 'পোলাও', 'তেহারি', 'kacchi', 'polao'],
			bannerImage: 'https://images.unsplash.com/photo-1563379091339-03b21ab4a4f8?w=1200&auto=format&fit=crop&q=80',
			gradient: 'from-amber-950 via-orange-950 to-slate-900'
		},
		pizza: {
			title: 'Oven Fresh Pizzas & Pastas', titleBn: 'Pizza & Pasta',
			subtitle: 'চিজি ক্রাস্ট, ইতালিয়ান সস ও সুস্বাদু টপিংয়ে ভরপুর ওভেন-ফ্রেশ হট পিজ্জা',
			keywords: ['pizza', 'পিজ্জা', 'পাস্তা', 'ক্রাস্ট', 'cheese', 'চিজ'],
			bannerImage: 'https://images.unsplash.com/photo-1513104890138-7c749659a591?w=1200&auto=format&fit=crop&q=80',
			gradient: 'from-rose-950 via-red-950 to-slate-900'
		},
		burger: {
			title: 'Gourmet Burgers & Sides', titleBn: 'Juicy Burgers & Fries',
			subtitle: 'A top collection of smoky grilled beef patty, cheese-blast and crispy chicken burgers',
			keywords: ['burger', 'বার্গার', 'প্যা', 'চিলক্স', 'chillox', 'beef', 'বিফ'],
			bannerImage: 'https://images.unsplash.com/photo-1568901346375-23c9450c58cd?w=1200&auto=format&fit=crop&q=80',
			gradient: 'from-amber-950 via-slate-950 to-indigo-950'
		},
		chicken: {
			title: 'Crispy Fried Chicken & Wings', titleBn: 'ফ্রাইড চিকেন ও উইংস',
			subtitle: 'ক্রাঞ্চি ক্রিস্পি ফ্রাইড চিকেন, নাগা উইংস, চিকেন স্ট্রিপস ও পপকর্ন চিকেন',
			keywords: ['chicken', 'চিকেন', 'উইংস', 'ফ্রাই', 'kfc', 'bfc', 'cp', 'নাগা'],
			bannerImage: 'https://images.unsplash.com/photo-1626082927389-6cd097cdc6ec?w=1200&auto=format&fit=crop&q=80',
			gradient: 'from-red-950 via-amber-950 to-slate-900'
		},
		dessert: {
			title: 'Cakes, Pastries & Desserts', titleBn: 'কেক ও ডেজার্ট',
			subtitle: 'তাজা বেকারি কেক, রেড ভেলভেট পেস্ট্রি, চকোলেট মাডপাই ও সুস্বাদু পুডিং',
			keywords: ['dessert', 'cake', 'কেক', 'মিষ্', 'ডেজার্ট', 'পেস্ট্রি', 'sweet'],
			bannerImage: 'https://images.unsplash.com/photo-1578985545062-69928b1d9587?w=1200&auto=format&fit=crop&q=80',
			gradient: 'from-pink-950 via-rose-950 to-slate-900'
		},
		rice: {
			title: 'Fried Rice & Rice Bowls', titleBn: 'রাইস ডিশেস ও কম্বো',
			subtitle: 'চাইনিজ এগ ফ্রাইড রাইস, বাসমতি চালের স্পেশাল ডিশ ও কম্বো প্ল্যাটস',
			keywords: ['rice', 'রাইস', 'পোলাও', 'ভাত', 'চাল'],
			bannerImage: 'https://images.unsplash.com/photo-1512058564366-18510be2db19?w=1200&auto=format&fit=crop&q=80',
			gradient: 'from-amber-950 via-yellow-950 to-slate-900'
		},
		rezala: {
			title: 'Shahi Rezala & Rich Curries', titleBn: 'শাহী রেজালা ও কারি',
			subtitle: 'খাঁ গাওয়া ঘি ও শাহী বাটা মসলায় রান্না সুস্বাদু খাসির রেজালা ও বিফ ভুনা',
			keywords: ['rezala', 'রেজালা', 'কারি', 'মাংস', 'খাসি', 'মাটন', 'বিফ'],
			bannerImage: 'https://images.unsplash.com/photo-1546833999-b9f581a1996d?w=1200&auto=format&fit=crop&q=80',
			gradient: 'from-amber-950 via-red-950 to-slate-900'
		},
		chinese: {
			title: 'Chinese, Thai & Soups', titleBn: 'চাইনিজ ও থাই স্যুপ',
			subtitle: 'হট অ্যান্ড সাওয়ার থাই স্যুপ, সিচুয়ান চিকেন ও প্রন সিজলিং',
			keywords: ['chinese', 'চাইনিজ', 'স্যুপ', 'থাই', 'চাওমিন', 'সিচুয়ান'],
			bannerImage: 'https://images.unsplash.com/photo-1555949258-eb67b1ef0ceb?w=1200&auto=format&fit=crop&q=80',
			gradient: 'from-indigo-950 via-slate-950 to-violet-950'
		},
		shawarma: {
			title: 'Shawarma, Rolls & Momos', titleBn: 'শর্মা ও রোলস',
			subtitle: 'অ্যারাবিক চিকেন শর্মা, স্পাইসি কাঠি রোল ও স্মড মোমো প্ল্যাটস',
			keywords: ['shawarma', 'শর্মা', 'রোল', 'মোমো', 'মম'],
			bannerImage: 'https://images.unsplash.com/photo-1626700051175-6818013e1d4f?w=1200&auto=format&fit=crop&q=80',
			gradient: 'from-orange-950 via-amber-950 to-slate-900'
		},
		beverage: {
			title: 'Coffee, Shakes & Drinks', titleBn: 'কফি, শেক ও জুস',
			subtitle: 'কোল্ড ব্রু কফি, ওরিও মিল্কশেক ও তাজা রিফ্রেশিং ফ্রুট জুস',
			keywords: ['beverage', 'drinks', 'coffee', 'কফি', 'জুস', 'শেক', 'পানীয়', 'চা'],
			bannerImage: 'https://images.unsplash.com/photo-1517256064527-09c73fc73e38?w=1200&auto=format&fit=crop&q=80',
			gradient: 'from-cyan-950 via-blue-950 to-slate-900'
		},
		khichuri: {
			title: 'Khichuri & Bhuna Meat', titleBn: 'খিচুড়ি ও ভুনা মাংস',
			subtitle: 'বৃষ্র দিনের স্পেশাল ভুনা খিচুড়ি, মুগ ডালের খিচুড়ি ও ইলিশ ফ্রাই',
			keywords: ['khichuri', 'খিচুড়ি', 'ভুনা', 'মাংস'],
			bannerImage: 'https://images.unsplash.com/photo-1589302168068-964664d93dc0?w=1200&auto=format&fit=crop&q=80',
			gradient: 'from-yellow-950 via-amber-950 to-slate-900'
		},
		sweets: {
			title: 'Fresh Sweets & Doi', titleBn: 'টাটকা মিষ্ ও দই',
			subtitle: 'বগুড়ার স্পেশাল দই, রসমালাই, চমচম ও খাঁ ছানার মিষ্',
			keywords: ['sweets', 'মিষ্', 'দই', 'রসমালাই', 'সন্দেশ'],
			bannerImage: 'https://images.unsplash.com/photo-1509440159596-0249088772ff?w=1200&auto=format&fit=crop&q=80',
			gradient: 'from-rose-950 via-amber-950 to-slate-900'
		}
	};

	interface CategoryProduct {
		/** currency of the prices (the store's own) */
		currency?: string;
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
		distanceKm?: number;
		merchantLat?: number;
		merchantLng?: number;
		merchantAddress?: string;
	}

	let loading = $state(true);
	let allDishes = $state<CategoryProduct[]>([]);
	let searchQuery = $state('');
	let sortBy = $state<'serial' | 'price_asc' | 'price_desc' | 'rating'>('serial');
	let filterFoodType = $state<'ALL' | 'HALAL' | 'VEG'>('ALL');

	// Below this many local (30–45 min delivery) dishes, we backfill the page
	// with globally-shippable packaged/frozen products (3–5 day delivery) so the
	// category never looks empty. They are rendered in a clearly separate,
	// dashed-border section — never mixed into the local grid — because the
	// delivery-time promise is completely different.
	const LOCAL_SCARCITY_THRESHOLD = 8;
	interface GlobalFallbackProduct {
		id: string;
		name: string;
		merchantName: string;
		merchantSlug: string;
		imageUrl: string;
		price: number;
		currency?: string;
		shippingCategory: string;
		estimatedDays: number | null;
	}
	let globalFallback = $state<GlobalFallbackProduct[]>([]);
	let globalLoading = $state(false);

	let slug = $derived(page.params.slug || 'biryani');
	let meta = $derived(
		categoryDirectory[slug] || {
			title: slug.charAt(0).toUpperCase() + slug.slice(1),
			titleBn: `${slug} কালেকশন`,
			subtitle: 'এই ক্যাটাগরির সেরা Food ও রেস্তোরাঁসমূহ',
			keywords: [slug.toLowerCase()],
			bannerImage: 'https://images.unsplash.com/photo-1555396273-367ea4eb4db5?w=1200&auto=format&fit=crop&q=80',
			gradient: 'from-violet-950 via-indigo-950 to-slate-900'
		}
	);

	function toBengaliNum(num: number): string {
		const bengaliDigits = ['০', '১', '২', '৩', '৪', '৫', '৬', '৭', '৮', '৯'];
		return String(num)
			.split('')
			.map((d) => bengaliDigits[Number(d)] ?? d)
			.join('');
	}

	async function loadCategoryDishes() {
		try {
			loading = true;
			const lat = userLocation.lat;
			const lng = userLocation.lng;
			const restRes = await api.get<any[]>(`/restaurants/nearby?lat=${lat}&lng=${lng}`);
			const dishes: CategoryProduct[] = [];

			if (restRes.success && restRes.data) {
				const keywords = meta.keywords;
				const menuPromises = restRes.data.map((r) =>
					api
						.get<any[]>(`/restaurants/${r.id}/menu`)
						.then((mRes) => {
							if (mRes.success && mRes.data) {
								mRes.data.forEach((cat) => {
									const items = cat.products || cat.items || [];
									items.forEach((it: any) => {
										const searchStr = `${it.name} ${it.description || ''} ${cat.name || ''}`.toLowerCase();
										const matches = keywords.some((kw) => searchStr.includes(kw.toLowerCase()));
										if (matches) {
											// price is the selling price in poisha; compare_at_price (if higher) is the old price.
											const sell = (it.price || 0) / 100;
											const old = it.compare_at_price && it.compare_at_price > it.price ? it.compare_at_price / 100 : 0;
											const basePrice = old || sell;
											const discountPrice = old ? sell : 0;
											dishes.push({
												id: it.id,
												currency: it.currency,
												restaurantId: r.id,
												restaurantName: r.business_name || r.name,
												name: it.name,
												description: it.description || '',
												basePrice,
												discountPrice,
												imageUrl:
													(it.image_urls && it.image_urls[0]) ||
													it.image_url ||
													PLACEHOLDER_IMG,
												foodType: it.food_type || '',
												spicyLevel: it.spicy_level || '',
												rating: r.rating_avg || 0,
												prepTime: r.prep_time_avg || r.avg_prep_time || 20,
												distanceKm: r.distance_km,
												merchantLat: r.location?.lat,
												merchantLng: r.location?.lng,
												merchantAddress: r.full_address
											});
										}
									});
								});
							}
						})
						.catch(() => {})
				);
				await Promise.all(menuPromises);
			}

			allDishes = dishes;
			if (dishes.length < LOCAL_SCARCITY_THRESHOLD) {
				loadGlobalFallback();
			}
		} catch {
			toast.error(t('p4_toast_d294fbe8'));
		} finally {
			loading = false;
		}
	}

	async function loadGlobalFallback() {
		globalLoading = true;
		try {
			const q = meta.keywords[0] || slug;
			const customerCountry = countryStore.code || 'BD';
			const res = await api.get<any[]>(
				`/restaurants/global-products?q=${encodeURIComponent(q)}&customer_country=${customerCountry}&limit=12`
			);
			if (res.success && res.data) {
				globalFallback = res.data.map((p) => ({
					id: p.id,
					name: p.name_bn || p.name,
					merchantName: p.merchant_name,
					merchantSlug: p.merchant_slug,
					imageUrl: (p.image_urls && p.image_urls[0]) || PLACEHOLDER_IMG,
					price: (p.global_price > 0 ? p.global_price : (p.price ?? 0)) / 100,
					currency: p.global_price > 0 ? (p.global_currency || p.currency) : p.currency,
					shippingCategory: p.shipping_category || 'ambient',
					// shelf_life_days is how long the product keeps, not how long shipping
					// takes — only estimated_days (set when a destination country is known)
					// means delivery time, so we never substitute shelf life for it.
					estimatedDays: p.estimated_days ?? null
				}));
			}
		} catch {
			// non-blocking — the local grid (or empty state) still works without this
		} finally {
			globalLoading = false;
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
		if (filterFoodType !== 'ALL') {
			list = list.filter((d) => d.foodType === filterFoodType);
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
		// 'serial' keeps original featured ranking

		return list;
	});

	let uniqueRestaurantsCount = $derived.by(() => {
		const set = new Set(processedDishes.map((d) => d.restaurantId));
		return set.size;
	});

	function handleAddToCart(dish: CategoryProduct) {
		const price = dish.discountPrice > 0 ? dish.discountPrice : dish.basePrice;
		const added = cart.addItem(
			dish.restaurantId,
			dish.restaurantName,
			{ id: dish.id, name: dish.name, price, image: dish.imageUrl, currency: dish.currency },
			1,
			[]
		);

		if (added) {
			toast.success(`"${dish.name}" সফলভাবে কার্টে যোগ করা হয়েছে!`);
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
		loadCategoryDishes();
	});
</script>

<svelte:head>
	<title>{meta.title} | সিরিয়াল প্রোডাক্ট তালিকা | KAZI SuperApp</title>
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
					<h1 class="text-xl sm:text-2xl font-black text-slate-900 dark:text-white tracking-tight">
						{meta.title}
					</h1>
					<Badge class="bg-violet-50 text-[#00EB79] border-violet-200 text-[11px] font-bold">
						{meta.titleBn}
					</Badge>
				</div>
				<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5 flex items-center gap-1.5">
					<MapPin class="w-3.5 h-3.5 text-rose-500" />
					<span>ডেলিভারি এরিয়া: ধানমন্ডি ও আশেপাশের জোন</span>
				</p>
			</div>
		</div>

		<!-- Direct Link to Cart if items present -->
		{#if cart.totalCount > 0}
			<a href="/cart">
				<Button class="bg-[#00EB79] hover:bg-indigo-600 text-[#04110D] rounded-xl text-xs font-bold h-10 px-4 shadow-sm flex items-center gap-2">
					<ShoppingBag class="w-4 h-4" />
					<span>কার্ট ({toBengaliNum(cart.totalCount)})</span>
				</Button>
			</a>
		{/if}
	</div>

	<!-- Category Hero Banner with Statistics -->
	<div class="bg-gradient-to-r {meta.gradient} text-white rounded-3xl p-6 sm:p-8 shadow-xl border border-slate-800 relative overflow-hidden">
		<!-- Subtle ambient glow -->
		<div class="absolute -right-20 -bottom-20 w-80 h-80 rounded-full bg-white dark:bg-slate-900/5 blur-3xl pointer-events-none"></div>

		<div class="relative z-10 flex flex-col md:flex-row md:items-center justify-between gap-6">
			<div class="space-y-3 max-w-2xl">
				<div class="inline-flex items-center gap-2 px-3 py-1 rounded-full bg-white dark:bg-slate-900/10 backdrop-blur-md text-amber-300 text-xs font-bold border border-white/15">
					<Sparkles class="w-3.5 h-3.5 text-amber-400" />
					<span>সিরিয়াল অনুযায়ী সাজানো সকল প্রোডাক্ট তালিকা</span>
				</div>

				<h2 class="text-2xl sm:text-3xl font-black leading-tight text-white">
					{meta.title}
				</h2>

				<p class="text-xs sm:text-sm text-slate-300 leading-relaxed">
					{meta.subtitle}
				</p>

				<div class="flex flex-wrap items-center gap-3 pt-1 text-xs">
					<div class="px-3 py-1.5 rounded-xl bg-white dark:bg-slate-900/10 backdrop-blur-md font-bold text-slate-200 border border-white/10 flex items-center gap-1.5">
						<UtensilsCrossed class="w-3.5 h-3.5 text-amber-400" />
						<span>মোট {toBengaliNum(processedDishes.length)}  প্রোডাক্ট</span>
					</div>
					<div class="px-3 py-1.5 rounded-xl bg-white dark:bg-slate-900/10 backdrop-blur-md font-bold text-slate-200 border border-white/10 flex items-center gap-1.5">
						<ShieldCheck class="w-3.5 h-3.5 text-emerald-400" />
						<span>{toBengaliNum(uniqueRestaurantsCount)}  বিশ্বস্ত রেস্তোরাঁ</span>
					</div>
				</div>
			</div>

			<!-- Image Preview Thumbnail -->
			<div class="hidden md:block shrink-0">
				<div class="w-48 h-36 rounded-2xl overflow-hidden border border-white/20 shadow-2xl relative group">
					<img
						src={meta.bannerImage}
						alt={meta.title}
						class="w-full h-full object-cover group-hover:scale-105 transition-transform duration-500"
					/>
					<div class="absolute inset-0 bg-gradient-to-t from-slate-950/80 via-transparent to-transparent"></div>
				</div>
			</div>
		</div>
	</div>

	<!-- Controls Bar: Search & Sorting Filters -->
	<div class="bg-white dark:bg-slate-900 rounded-2xl p-4 border border-slate-200/80 shadow-2xs space-y-3">
		<div class="flex flex-col md:flex-row md:items-center justify-between gap-3">
			<!-- In-Category Search -->
			<div class="relative flex-1 max-w-md">
				<Search class="absolute left-3.5 top-1/2 -translate-y-1/2 w-4 h-4 text-slate-400 dark:text-slate-500" />
				<input
					type="text"
					bind:value={searchQuery}
					placeholder="{meta.title}-এর মধ্যে খুঁজুন (Food বা রেস্তোরাঁ)..."
					class="w-full pl-10 pr-4 py-2 text-xs rounded-xl border border-slate-200 dark:border-slate-700 focus:outline-none focus:border-[#00EB79] focus:ring-2 focus:ring-[#00EB79]/20 transition-all text-slate-900 dark:text-white bg-slate-50/50 dark:bg-slate-800"
				/>
			</div>

			<!-- Sorting Tabs -->
			<div class="flex items-center gap-1.5 overflow-x-auto no-scrollbar">
				<span class="text-[11px] font-bold text-slate-400 dark:text-slate-500 shrink-0 mr-1 flex items-center gap-1">
					<SlidersHorizontal class="w-3 h-3" />
					<span>সর্ং:</span>
				</span>

				<button
					onclick={() => (sortBy = 'serial')}
					class="px-3 py-1.5 rounded-xl text-xs font-bold transition-all whitespace-nowrap cursor-pointer border {sortBy === 'serial'
						? 'bg-[#00EB79] text-[#04110D] border-[#00EB79] shadow-xs'
						: 'bg-slate-50 dark:bg-slate-800 text-slate-700 dark:text-slate-300 border-slate-200 dark:border-slate-700 hover:bg-slate-100 dark:hover:bg-slate-700'}"
				>
					সিরিয়াল অনুযায়ী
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
					সেরা রেং
				</button>
			</div>
		</div>
	</div>

	<!-- Serial Product Cards Grid -->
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

				<div class="rounded-2xl border border-slate-200/80 bg-white dark:bg-slate-900 hover:border-[#00EB79]/40 hover:shadow-md transition-all duration-200 overflow-hidden flex flex-col justify-between group">
					<!-- Top Image Container with Serial Badge -->
					<div>
						<div class="relative aspect-4/3 overflow-hidden bg-slate-100 dark:bg-slate-800">
							<img
								src={dish.imageUrl}
								alt={dish.name}
								class="w-full h-full object-cover group-hover:scale-105 transition-transform duration-300"
							/>
							<div class="absolute inset-0 bg-gradient-to-t from-slate-950/60 via-transparent to-transparent"></div>

							<!-- Prominent Serial Number Badge (#১, #২, #৩...) -->
							<div class="absolute top-2.5 left-2.5 z-10">
								<div class="px-2.5 py-1 rounded-xl bg-slate-950/85 backdrop-blur-md text-amber-400 border border-amber-400/40 text-xs font-black tracking-wide shadow-md flex items-center gap-1">
									<span class="text-[10px] text-amber-300/80">#</span>
									<span>{toBengaliNum(idx + 1)}</span>
								</div>
							</div>

							<!-- Distance & ETA Badges on Top Right -->
							<div class="absolute top-2.5 right-2.5 z-10 flex items-center gap-1.5">
								<div class="px-2 py-0.5 rounded-lg bg-slate-950/80 backdrop-blur-md text-cyan-300 text-[10px] font-bold border border-cyan-400/30 flex items-center gap-1">
									<MapPin class="w-3 h-3" />
									<span>{dishEta.distanceText}</span>
								</div>
								<div class="px-2 py-0.5 rounded-lg bg-slate-950/80 backdrop-blur-md text-emerald-400 text-[10px] font-bold border border-emerald-400/30 flex items-center gap-1">
									<Clock class="w-3 h-3" />
									<span>{dishEta.etaShortText}</span>
								</div>
							</div>

							<!-- Restaurant Name Overlay at Bottom of Image -->
							<div class="absolute bottom-2.5 inset-x-2.5 text-white flex items-center justify-between">
								<a
									href="/restaurants/{dish.restaurantId}"
									class="text-[11px] font-bold text-white/95 hover:text-amber-300 transition-colors truncate flex items-center gap-1 bg-black/40 backdrop-blur-xs px-2 py-0.5 rounded-md"
								>
									<span>{dish.restaurantName}</span>
									<span class="text-amber-300">→</span>
								</a>

								<div class="flex items-center gap-1 bg-black/40 backdrop-blur-xs px-1.5 py-0.5 rounded-md text-[10px] font-bold text-amber-400 shrink-0">
									{#if dish.rating > 0}
										<Star class="w-3 h-3 fill-amber-400 text-amber-400" />
										<span>{dish.rating.toFixed(1)}</span>
									{:else}
										<span class="text-emerald-300">{t('new_3')}</span>
									{/if}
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
								<span class="text-base font-black text-slate-900 dark:text-white">{i18n.formatPrice(finalPrice, dish.currency)}</span>
								{#if dish.discountPrice > 0}
									<span class="text-xs text-slate-400 dark:text-slate-500 line-through">{i18n.formatPrice(dish.basePrice, dish.currency)}</span>
								{/if}
							</div>
							<span class="text-[10px] text-emerald-600 font-semibold block">তাজা ডেলিভারি</span>
						</div>

						<!-- Quick Add Button or Quantity Stepper -->
						<div>
							{#if cartQty > 0}
								<div class="flex items-center gap-1.5 bg-violet-50 border border-violet-200 p-1 rounded-xl">
									<button
										type="button"
										onclick={() => updateCartQuantity(dish.id, -1)}
										class="w-6 h-6 rounded-lg bg-white dark:bg-slate-900 flex items-center justify-center text-[#00EB79] hover:bg-violet-100 transition-colors shadow-2xs font-bold cursor-pointer"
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
										title="বাড়ান"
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
		<div class="py-20 text-center bg-white dark:bg-slate-900 rounded-3xl border border-slate-200/80 p-8 space-y-4">
			<UtensilsCrossed class="w-12 h-12 text-slate-300 mx-auto" />
			<div class="space-y-1">
				<h3 class="text-base font-bold text-slate-800">কোনো Food পাওয়া যায়নি</h3>
				<p class="text-xs text-slate-500 dark:text-slate-400">আপনার সার্চ বা ফিল্টার পরিবর্তন করে পুনরায় চেষ্টা করুন।</p>
			</div>
			<Button
				variant="outline"
				onclick={() => {
					searchQuery = '';
					filterFoodType = 'ALL';
					sortBy = 'serial';
				}}
				class="text-xs rounded-xl"
			>
				সকল ফিল্টার ক্লিয়ার করুন
			</Button>
		</div>
	{/if}

	<!-- Global Shipping fallback: only when this category is thin locally.
	     Always a visually separate, dashed-border section — never mixed into
	     the grid above — because delivery time here is days, not minutes. -->
	{#if globalLoading}
		<div class="py-6 text-center">
			<div class="w-6 h-6 border-2 border-sky-400 border-t-transparent rounded-full animate-spin mx-auto"></div>
		</div>
	{:else if globalFallback.length > 0}
		<div class="space-y-3 pt-2">
			<div class="flex items-center gap-2 flex-wrap">
				<span class="text-sm font-black text-slate-800 dark:text-white">🚢 এখানেও পাওয়া যায় — শিপিং ৩–৫ দিন</span>
				<Badge class="bg-sky-50 dark:bg-sky-950/40 text-sky-700 dark:text-sky-300 border-sky-200 dark:border-sky-800 text-[10px] font-bold">
					Global Shipping
				</Badge>
			</div>
			<p class="text-[11px] text-slate-500 dark:text-slate-400">
				কাছাকাছি {meta.title}-এর দোকান কম পাওয়া গেছে, তাই প্যাকেটজাত/ফ্রোজেন বিকল্পও দেখানো হলো — এগুলো দিনের মধ্যে শিপ হয়, মিনিটে ডেলিভারি হয় না।
			</p>
			<div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-4 gap-4">
				{#each globalFallback as item (item.id)}
					<a
						href="/restaurants/{item.merchantSlug}"
						class="rounded-2xl border-2 border-dashed border-sky-200 dark:border-sky-900 bg-sky-50/40 dark:bg-sky-950/10 hover:border-sky-400 transition-colors overflow-hidden flex flex-col"
					>
						<div class="relative aspect-4/3 overflow-hidden bg-slate-100 dark:bg-slate-800">
							<img src={item.imageUrl} alt={item.name} class="w-full h-full object-cover" />
							<div class="absolute top-2 left-2 px-2 py-0.5 rounded-full bg-slate-950/80 text-sky-300 text-[9px] font-black uppercase tracking-wide border border-sky-400/30">
								{item.shippingCategory}
							</div>
						</div>
						<div class="p-3 space-y-1.5 flex-1 flex flex-col">
							<h4 class="text-xs font-bold text-slate-900 dark:text-white line-clamp-2 leading-snug">{item.name}</h4>
							<p class="text-[10px] text-slate-500 dark:text-slate-400 truncate">{item.merchantName}</p>
							<div class="mt-auto flex items-center justify-between pt-1">
								<span class="text-sm font-black text-slate-900 dark:text-white">{i18n.formatPrice(item.price, item.currency)}</span>
								<span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-md bg-sky-100 dark:bg-sky-900/40 text-sky-700 dark:text-sky-300 text-[10px] font-bold">
									🚢 {item.estimatedDays ? `${toBengaliNum(item.estimatedDays)} দিন` : 'শিপিং'}
								</span>
							</div>
						</div>
					</a>
				{/each}
			</div>
		</div>
	{/if}
</div>
