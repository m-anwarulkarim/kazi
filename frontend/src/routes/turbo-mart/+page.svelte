<script lang="ts">
	import { onMount } from 'svelte';
	import { cart } from '$lib/stores/cart.svelte';
	import { api } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import {
		TURBO_CATEGORIES,
		TURBO_BANNERS,
		TURBO_PRODUCTS,
		type TurboProduct,
		type TurboCategory
	} from './_lib/products-data';
	import { parseAiOrder, hasOrderIntent, type AiOrderResult } from './_lib/ai-order';

	// State
	let selectedCategory = $state('all');
	let searchQuery = $state('');
	let sortBy = $state<'popular' | 'price_asc' | 'price_desc' | 'discount'>('popular');
	let onlyDeals = $state(false);
	let activeBannerIdx = $state(0);
	let bannerTimer: ReturnType<typeof setInterval> | null = null;
	let toastMessage = $state<string | null>(null);
	let toastTimer: ReturnType<typeof setTimeout> | null = null;
	let liveProducts = $state<TurboProduct[]>([]);
	let loadingLive = $state(true);

	// AI Search & Voice Ordering State
	let isListening = $state(false);
	let aiOrderModal = $state<AiOrderResult | null>(null);
	let recognition: any = null;
	let aiProcessing = $state(false);

	// Dark store metadata
	const DARK_STORE_ID = '38252fd8-a189-4c36-851d-7251b9c74ad4';
	const DARK_STORE_NAME_EN = 'KAZI Turbo Mart (Central Dark Store #04)';
	const DARK_STORE_NAME_BN = 'কাজী টার্বো মার্ট (সেন্ট্রাল ডার্ক স্টোর #০৪)';

	const STORE_HUBS = [
		{ name: 'KAZI Central Dark Store #04', area: 'Plot 5, Satmasjid Road, Dhanmondi', eta: '15 min', status: 'Active' },
		{ name: 'Shwapno Express Partner Hub', area: 'Gulshan / Banani Hub', eta: '18 min', status: 'Active' },
		{ name: 'Agora Quick-Commerce Pod', area: 'Uttara Sector 7 Hub', eta: '20 min', status: 'Active' }
	];

	// Banner Auto-cycle & Live DB Product Sync
	onMount(async () => {
		bannerTimer = setInterval(() => {
			activeBannerIdx = (activeBannerIdx + 1) % TURBO_BANNERS.length;
		}, 4500);

		// Fetch live dark store products from database API
		try {
			const res = await api.get<any[]>(`/restaurants/${DARK_STORE_ID}/menu`);
			if (res.success && Array.isArray(res.data) && res.data.length > 0) {
				const dbList: TurboProduct[] = [];
				for (const cat of res.data) {
					if (Array.isArray(cat.products)) {
						for (const p of cat.products) {
							const price = typeof p.price === 'number' ? (p.price > 1000 ? p.price / 100 : p.price) : 95;
							const origPrice =
								p.compare_at_price && p.compare_at_price > 0
									? p.compare_at_price > 1000
										? p.compare_at_price / 100
										: p.compare_at_price
									: price + 10;

							let catKey = 'dairy';
							const cName = (cat.name || '').toLowerCase();
							if (cName.includes('cook') || cName.includes('oil') || cName.includes('rice')) catKey = 'cooking';
							else if (cName.includes('produce') || cName.includes('veg') || cName.includes('fruit')) catKey = 'produce';
							else if (cName.includes('bake') || cName.includes('snack') || cName.includes('bread')) catKey = 'bakery';
							else if (cName.includes('drink') || cName.includes('beverage')) catKey = 'drinks';

							dbList.push({
								id: p.id,
								name: p.name,
								nameBn: p.name_bn || p.name,
								brand: 'KAZI Dark Store',
								category: catKey,
								categoryName: cat.name,
								categoryNameBn: cat.name_bn || cat.name,
								price: Math.round(price),
								originalPrice: Math.round(origPrice),
								unit: p.unit || '1 Pack',
								unitBn: p.unit || '১ প্যাকেট',
								image:
									Array.isArray(p.image_urls) && p.image_urls[0]
										? p.image_urls[0]
										: p.image_url || 'https://images.unsplash.com/photo-1542838132-92c53300491e?w=500',
								inStock: p.is_available !== false,
								rating: 4.9,
								isFeatured: true
							});
						}
					}
				}
				if (dbList.length > 0) {
					const dbNames = new Set(dbList.map((x) => x.name.toLowerCase()));
					const extraCurated = TURBO_PRODUCTS.filter((x) => !dbNames.has(x.name.toLowerCase()));
					liveProducts = [...dbList, ...extraCurated];
				}
			}
		} catch (e) {
			console.error('Failed to load real dark store products', e);
		} finally {
			loadingLive = false;
		}

		return () => {
			if (bannerTimer) clearInterval(bannerTimer);
			if (toastTimer) clearTimeout(toastTimer);
		};
	});

	function showToast(msg: string) {
		toastMessage = msg;
		if (toastTimer) clearTimeout(toastTimer);
		toastTimer = setTimeout(() => {
			toastMessage = null;
		}, 2500);
	}

	// AI Search & Voice Ordering Handlers
	function triggerAiOrder(query: string) {
		if (!query.trim()) return;
		aiProcessing = true;
		const parsed = parseAiOrder(query, activeCatalog);
		aiOrderModal = parsed;
		aiProcessing = false;

		if (parsed.items.length > 0) {
			const storeName = i18n.isBangla ? DARK_STORE_NAME_BN : DARK_STORE_NAME_EN;
			for (const it of parsed.items) {
				cart.addItem(
					DARK_STORE_ID,
					storeName,
					{
						id: it.product.id,
						name: i18n.isBangla ? it.product.nameBn : it.product.name,
						price: it.product.price
					},
					it.quantity
				);
			}
			showToast(
				i18n.isBangla
					? `✨ কাজী AI ${parsed.items.length}টি পণ্য কার্টে যোগ করেছে!`
					: `✨ KAZI AI added ${parsed.items.length} items to cart!`
			);
		}
	}

	function startVoiceRecognition() {
		if (typeof window === 'undefined') return;
		const SpeechRec = (window as any).SpeechRecognition || (window as any).webkitSpeechRecognition;
		if (!SpeechRec) {
			showToast(i18n.isBangla ? 'আপনার ব্রাউজারে ভয়েস সাপোর্ট নেই' : 'Voice recognition not supported');
			return;
		}

		if (isListening && recognition) {
			recognition.stop();
			isListening = false;
			return;
		}

		try {
			recognition = new SpeechRec();
			recognition.lang = i18n.isBangla ? 'bn-BD' : 'en-US';
			recognition.interimResults = false;
			recognition.maxAlternatives = 1;

			recognition.onstart = () => {
				isListening = true;
				showToast(i18n.isBangla ? '🎙️ শুনছি... কী অর্ডার করতে চান বলুন' : '🎙️ Listening... Tell me what to order');
			};

			recognition.onresult = (event: any) => {
				const transcript = event.results[0][0].transcript;
				searchQuery = transcript;
				isListening = false;
				triggerAiOrder(transcript);
			};

			recognition.onerror = () => {
				isListening = false;
			};

			recognition.onend = () => {
				isListening = false;
			};

			recognition.start();
		} catch {
			isListening = false;
		}
	}

	function handleSearchKeydown(e: KeyboardEvent) {
		if (e.key === 'Enter') {
			if (hasOrderIntent(searchQuery)) {
				triggerAiOrder(searchQuery);
			}
		}
	}

	function handleQuickAiOrder(text: string) {
		searchQuery = text;
		triggerAiOrder(text);
	}

	// Filter & Sort Products
	let activeCatalog = $derived(liveProducts.length > 0 ? liveProducts : TURBO_PRODUCTS);

	let filteredProducts = $derived(() => {
		let list = activeCatalog;

		// Category filter
		if (selectedCategory !== 'all') {
			list = list.filter((p) => p.category === selectedCategory);
		}

		// Search filter
		if (searchQuery.trim()) {
			const q = searchQuery.toLowerCase().trim();
			list = list.filter(
				(p) =>
					p.name.toLowerCase().includes(q) ||
					p.nameBn.includes(q) ||
					p.brand.toLowerCase().includes(q) ||
					p.categoryName.toLowerCase().includes(q) ||
					p.categoryNameBn.includes(q)
			);
		}

		// Deals filter
		if (onlyDeals) {
			list = list.filter((p) => p.originalPrice > p.price);
		}

		// Sort
		const sorted = [...list];
		if (sortBy === 'price_asc') {
			sorted.sort((a, b) => a.price - b.price);
		} else if (sortBy === 'price_desc') {
			sorted.sort((a, b) => b.price - a.price);
		} else if (sortBy === 'discount') {
			sorted.sort((a, b) => (b.originalPrice - b.price) - (a.originalPrice - a.price));
		} else {
			// popular / featured
			sorted.sort((a, b) => (b.isFeatured ? 1 : 0) - (a.isFeatured ? 1 : 0) || b.rating - a.rating);
		}

		return sorted;
	});

	// Super saver deals (discount >= 15 tk)
	let superDeals = $derived(activeCatalog.filter((p) => p.originalPrice - p.price >= 15).slice(0, 8));

	// Cart Helpers
	function getProductQty(productId: string): number {
		const found = cart.items.find((item) => item.menuItemId === productId);
		return found ? found.quantity : 0;
	}

	function handleAddToCart(product: TurboProduct) {
		const storeName = i18n.isBangla ? DARK_STORE_NAME_BN : DARK_STORE_NAME_EN;
		const itemName = i18n.isBangla ? product.nameBn : product.name;

		const ok = cart.addItem(
			DARK_STORE_ID,
			storeName,
			{
				id: product.id,
				name: itemName,
				price: product.price
			},
			1
		);

		if (ok) {
			showToast(
				i18n.isBangla
					? `✅ "${itemName}" কার্টে যোগ হয়েছে!`
					: `✅ Added "${itemName}" to cart!`
			);
		}
	}

	function handleIncrease(product: TurboProduct) {
		const item = cart.items.find((i) => i.menuItemId === product.id);
		if (item) {
			cart.updateQuantity(item.id, 1);
		} else {
			handleAddToCart(product);
		}
	}

	function handleDecrease(product: TurboProduct) {
		const item = cart.items.find((i) => i.menuItemId === product.id);
		if (item) {
			cart.updateQuantity(item.id, -1);
		}
	}

	function getCategoryCount(catKey: string): number {
		if (catKey === 'all') return activeCatalog.length;
		return activeCatalog.filter((p) => p.category === catKey).length;
	}
</script>

<svelte:head>
	<title>{i18n.isBangla ? 'কাজী টার্বো মার্ট — ১৫ মিনিটে গ্রোসারি ডেলিভারি' : 'KAZI Turbo Mart — 15 Min Grocery Express'}</title>
	<meta
		name="description"
		content="Fastest 15–20 minutes grocery, milk, fresh produce & daily dark store delivery in Dhaka with KAZI Turbo Mart."
	/>
</svelte:head>

<!-- Toast Notification -->
{#if toastMessage}
	<div
		class="fixed top-20 right-6 z-50 bg-emerald-600 text-white font-medium text-sm px-4 py-2.5 rounded-xl shadow-2xl flex items-center gap-2 border border-emerald-400/30 animate-bounce"
	>
		<span>{toastMessage}</span>
	</div>
{/if}

<div class="min-h-screen bg-slate-50 dark:bg-[#07110C] text-slate-800 dark:text-slate-100 pb-32">
	<!-- Top Sticky Hero / Dark Store Guarantee Bar -->
	<div class="sticky top-0 z-30 bg-white/90 dark:bg-[#081811]/90 backdrop-blur-md border-b border-emerald-950/10 dark:border-emerald-500/15 shadow-sm transition-all">
		<div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-3.5 flex flex-col md:flex-row md:items-center justify-between gap-3">
			<!-- Title & Live ETA Badge -->
			<div class="flex items-center gap-3">
				<a href="/" class="text-xs text-slate-500 hover:text-emerald-500 flex items-center gap-1 font-medium">
					← {i18n.isBangla ? 'হোম' : 'Home'}
				</a>
				<div class="h-4 w-px bg-slate-300 dark:bg-slate-700"></div>
				<div class="flex items-center gap-2">
					<div class="w-8 h-8 rounded-lg bg-emerald-500/20 text-emerald-500 flex items-center justify-center font-black text-lg">
						⚡
					</div>
					<div>
						<h1 class="text-base sm:text-lg font-black tracking-tight flex items-center gap-2 leading-none">
							<span class="bg-gradient-to-r from-emerald-500 via-teal-400 to-green-500 bg-clip-text text-transparent">
								{i18n.isBangla ? 'কাজী টার্বো মার্ট' : 'KAZI Turbo Mart'}
							</span>
							<span class="inline-flex items-center px-2 py-0.5 rounded-full text-[10px] font-bold uppercase tracking-wider bg-emerald-500/15 text-emerald-600 dark:text-emerald-400 border border-emerald-500/30">
								{i18n.isBangla ? '১৫-২০ মি. গ্যারান্টি' : '15–20 Mins Delivery'}
							</span>
						</h1>
						<p class="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5 flex items-center gap-1">
							<span class="w-1.5 h-1.5 rounded-full bg-emerald-500 animate-pulse"></span>
							<span>{i18n.isBangla ? 'নিকটস্থ ডার্ক স্টোর: হাব #০৪ (সক্রিয়)' : 'Nearest Micro-Hub: Hub #04 (Live)'}</span>
						</p>
					</div>
				</div>
			</div>

			<!-- Search Bar & AI Voice Ordering Engine -->
			<div class="relative flex-1 max-w-lg">
				<div class="relative flex items-center">
					<input
						type="text"
						bind:value={searchQuery}
						onkeydown={handleSearchKeydown}
						placeholder={i18n.isBangla ? '🔍 খুঁজুন বা বলুন "২টা দুধ ও ডিম অর্ডার করতে চাই"...' : '🔍 Search or say "Order 2 milk & 1 bread"...'}
						class="w-full pl-9 pr-24 py-2 sm:py-2.5 rounded-xl text-xs sm:text-sm bg-slate-100 dark:bg-emerald-950/30 border border-slate-200 dark:border-emerald-500/20 focus:outline-none focus:ring-2 focus:ring-purple-500 text-slate-800 dark:text-slate-100 placeholder-slate-400 transition"
					/>
					<span class="absolute left-3 top-2.5 sm:top-3 text-slate-400 text-xs">🔍</span>

					<!-- Right Action Buttons (Voice Mic + AI Order Trigger) -->
					<div class="absolute right-1.5 top-1.5 flex items-center gap-1">
						{#if searchQuery}
							<button
								onclick={() => (searchQuery = '')}
								class="text-xs text-slate-400 hover:text-slate-600 dark:hover:text-slate-200 px-1"
								title="Clear"
							>
								✕
							</button>
						{/if}

						<!-- Voice Microphone -->
						<button
							onclick={startVoiceRecognition}
							title={i18n.isBangla ? 'ভয়েস দিয়ে বলুন কী অর্ডার করবেন' : 'Voice Order'}
							class="w-7 h-7 rounded-lg flex items-center justify-center text-xs transition {isListening
								? 'bg-red-500 text-white animate-pulse'
								: 'bg-slate-200 dark:bg-emerald-900/40 text-slate-600 dark:text-slate-300 hover:bg-slate-300 dark:hover:bg-emerald-800/60'}"
						>
							{isListening ? '🔴' : '🎙️'}
						</button>

						<!-- AI Order Trigger Pill -->
						<button
							onclick={() => triggerAiOrder(searchQuery || 'অর্ডার করতে চাই')}
							title={i18n.isBangla ? 'কাজী AI অটো-অর্ডার' : 'KAZI AI Auto-Order'}
							class="px-2.5 py-1 rounded-lg bg-gradient-to-r from-purple-600 via-indigo-600 to-emerald-600 hover:from-purple-500 hover:to-emerald-500 text-white font-bold text-[11px] flex items-center gap-1 shadow-sm transition active:scale-95"
						>
							<span>✨</span>
							<span class="hidden sm:inline font-black">{i18n.isBangla ? 'AI অর্ডার' : 'AI Order'}</span>
						</button>
					</div>
				</div>

				<!-- AI Suggestion Quick Chips -->
				<div class="flex items-center gap-1.5 text-[10px] text-slate-400 mt-1 px-1 overflow-x-auto whitespace-nowrap scrollbar-none">
					<span class="font-bold text-purple-500 flex items-center gap-0.5">✨ AI:</span>
					<button
						onclick={() => handleQuickAiOrder('২ প্যাকেট দুধ আর ১ ডজন ডিম অর্ডার করতে চাই')}
						class="hover:text-emerald-500 underline decoration-dotted transition"
					>
						"{i18n.isBangla ? '২টি দুধ ও ডিম অর্ডার করো' : 'Order 2 Milk & Eggs'}"
					</button>
					<span>•</span>
					<button
						onclick={() => handleQuickAiOrder('১ লিটার তেল এবং ১টি ব্রেড পাঠিয়ে দাও')}
						class="hover:text-emerald-500 underline decoration-dotted transition"
					>
						"{i18n.isBangla ? '১ লিটার তেল ও ব্রেড' : '1L Oil & Bread'}"
					</button>
					<span>•</span>
					<button
						onclick={() => handleQuickAiOrder('১ কেজি তাজা টমেটো কিনবো')}
						class="hover:text-emerald-500 underline decoration-dotted transition"
					>
						"{i18n.isBangla ? '১ কেজি টমেটো' : '1kg Tomato'}"
					</button>
				</div>
			</div>

			<!-- Quick Cart Trigger button (Desktop) -->
			{#if cart.items.length > 0}
				<a
					href="/cart"
					class="hidden md:flex items-center gap-2 bg-emerald-600 hover:bg-emerald-500 text-white font-bold text-xs px-3.5 py-2 rounded-xl shadow-sm transition"
				>
					<span>🛒 {cart.totalCount} {i18n.isBangla ? 'টি' : 'items'}</span>
					<span>•</span>
					<span>৳{cart.itemsTotal}</span>
				</a>
			{/if}
		</div>
	</div>

	<main class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 mt-5 space-y-6">
		<!-- Hero Banner Carousel -->
		<div class="relative rounded-2xl overflow-hidden shadow-md border border-emerald-500/20 bg-slate-900 text-white min-h-[160px] sm:min-h-[190px] flex items-center">
			{#each TURBO_BANNERS as b, idx}
				<div
					class="absolute inset-0 bg-gradient-to-r {b.bg} transition-opacity duration-700 flex items-center justify-between p-6 sm:p-8"
					class:opacity-100={activeBannerIdx === idx}
					class:opacity-0={activeBannerIdx !== idx}
					class:pointer-events-none={activeBannerIdx !== idx}
				>
					<div class="max-w-xl space-y-2 z-10">
						<span class="inline-block px-2.5 py-0.5 rounded-full text-[11px] font-bold uppercase tracking-wider bg-white/20 backdrop-blur-sm text-emerald-300 border border-white/20">
							{i18n.isBangla ? b.tagBn : b.tag}
						</span>
						<h2 class="text-lg sm:text-2xl font-black tracking-tight leading-snug">
							{i18n.isBangla ? b.titleBn : b.title}
						</h2>
						<p class="text-xs sm:text-sm text-slate-200 font-normal">
							{i18n.isBangla ? b.subtitleBn : b.subtitle}
						</p>
					</div>

					<!-- Visual Badge -->
					<div class="hidden sm:flex flex-col items-center justify-center w-28 h-28 rounded-2xl bg-white/10 backdrop-blur-md border border-white/20 p-2 text-center">
						<span class="text-2xl">⚡</span>
						<span class="text-xs font-black text-emerald-300 uppercase mt-1">15-20 Min</span>
						<span class="text-[10px] text-slate-300">Doorstep Delivery</span>
					</div>
				</div>
			{/each}

			<!-- Dot indicators -->
			<div class="absolute bottom-3 left-6 sm:left-8 flex items-center gap-1.5 z-20">
				{#each TURBO_BANNERS as _, idx}
					<button
						onclick={() => (activeBannerIdx = idx)}
						class="h-1.5 rounded-full transition-all duration-300 {activeBannerIdx === idx ? 'w-6 bg-emerald-400' : 'w-2 bg-white/40'}"
						aria-label="Slide {idx + 1}"
					></button>
				{/each}
			</div>
		</div>

		<!-- Categories Horizontal Rail -->
		<div class="space-y-2">
			<div class="flex items-center justify-between">
				<h3 class="text-sm font-bold uppercase tracking-wider text-slate-500 dark:text-slate-400 flex items-center gap-1.5">
					<span>🏷️</span>
					<span>{i18n.isBangla ? 'ক্যাটাগরি সমূহ' : 'Categories'}</span>
				</h3>
				<span class="text-xs text-slate-400">
					{TURBO_CATEGORIES.length - 1} {i18n.isBangla ? 'টি বিভাগ' : 'Categories available'}
				</span>
			</div>

			<div class="flex items-center gap-2 overflow-x-auto pb-2 scrollbar-thin scrollbar-thumb-emerald-500/20">
				{#each TURBO_CATEGORIES as cat}
					<button
						onclick={() => (selectedCategory = cat.key)}
						class="flex items-center gap-2 px-3.5 py-2 rounded-xl text-xs sm:text-sm font-semibold whitespace-nowrap transition-all border {selectedCategory === cat.key
							? 'bg-emerald-600 text-white border-emerald-600 shadow-sm shadow-emerald-500/30'
							: 'bg-white dark:bg-[#0c1f17] text-slate-700 dark:text-slate-300 border-slate-200 dark:border-emerald-500/15 hover:border-emerald-500/40'}"
					>
						<span class="text-base">{cat.icon}</span>
						<span>{i18n.isBangla ? cat.nameBn : cat.name}</span>
						<span class="text-[10px] px-1.5 py-0.5 rounded-full opacity-80 {selectedCategory === cat.key ? 'bg-white/20 text-white' : 'bg-slate-100 dark:bg-emerald-950/60 text-slate-500 dark:text-slate-400'}">
							{getCategoryCount(cat.key)}
						</span>
					</button>
				{/each}
			</div>
		</div>

		<!-- Today's Super Savers Strip (Flash Deals) -->
		{#if selectedCategory === 'all' && !searchQuery}
			<div class="p-4 sm:p-5 rounded-2xl bg-gradient-to-r from-emerald-900/40 via-teal-900/30 to-slate-900/40 border border-emerald-500/30 space-y-3">
				<div class="flex items-center justify-between">
					<div class="flex items-center gap-2">
						<span class="w-7 h-7 rounded-lg bg-orange-500/20 text-orange-400 flex items-center justify-center font-bold text-sm">
							🔥
						</span>
						<div>
							<h3 class="text-sm sm:text-base font-black text-slate-900 dark:text-white flex items-center gap-2">
								<span>{i18n.isBangla ? 'আজকের সুপার সেভার ডিল' : "Today's Super Savers"}</span>
								<span class="text-[10px] bg-orange-500 text-white px-2 py-0.5 rounded-full font-bold">
									{i18n.isBangla ? 'সর্বোচ্চ ছাড়' : 'Max Savings'}
								</span>
							</h3>
							<p class="text-xs text-slate-500 dark:text-slate-400">
								{i18n.isBangla ? 'সীমিত সময়ের জন্য বিশেষ মূল্য ছাড়!' : 'Limited quantity flash discounts on daily staples!'}
							</p>
						</div>
					</div>
					<button
						onclick={() => (onlyDeals = !onlyDeals)}
						class="text-xs font-semibold px-3 py-1.5 rounded-lg border {onlyDeals ? 'bg-orange-500 text-white border-orange-500' : 'bg-white/10 text-orange-400 border-orange-500/30 hover:bg-orange-500/10'} transition"
					>
						{onlyDeals ? (i18n.isBangla ? 'সব দেখান' : 'Show All') : (i18n.isBangla ? 'সব ডিল ফিল্টার' : 'Filter All Deals')}
					</button>
				</div>

				<div class="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 gap-3">
					{#each superDeals as p}
						{@const qty = getProductQty(p.id)}
						<div class="bg-white dark:bg-[#0c1f17] rounded-xl p-2.5 border border-slate-200 dark:border-emerald-500/20 flex flex-col justify-between hover:shadow-md transition">
							<div class="relative">
								<img
									src={p.image}
									alt={p.name}
									class="w-full h-24 sm:h-28 object-cover rounded-lg"
									loading="lazy"
								/>
								<span class="absolute top-1 left-1 bg-red-600 text-white text-[9px] font-black px-1.5 py-0.5 rounded shadow">
									-৳{p.originalPrice - p.price}
								</span>
							</div>
							<div class="mt-2 flex-1 flex flex-col justify-between">
								<div>
									<span class="text-[10px] text-slate-400 block truncate">{p.brand}</span>
									<h4 class="text-xs font-bold text-slate-800 dark:text-slate-200 line-clamp-2 leading-tight">
										{i18n.isBangla ? p.nameBn : p.name}
									</h4>
									<span class="text-[10px] text-slate-500 dark:text-slate-400">{i18n.isBangla ? p.unitBn : p.unit}</span>
								</div>
								<div class="mt-2 flex items-center justify-between">
									<div>
										<span class="text-xs sm:text-sm font-black text-emerald-600 dark:text-emerald-400">৳{p.price}</span>
										<span class="text-[10px] text-slate-400 line-through ml-1">৳{p.originalPrice}</span>
									</div>

									{#if qty === 0}
										<button
											onclick={() => handleAddToCart(p)}
											class="px-2.5 py-1 bg-emerald-600 hover:bg-emerald-500 text-white text-xs font-bold rounded-lg shadow-sm"
										>
											+ {i18n.isBangla ? 'যোগ' : 'Add'}
										</button>
									{:else}
										<div class="flex items-center gap-1.5 bg-emerald-950/80 border border-emerald-500/40 text-white rounded-lg px-1.5 py-0.5 text-xs font-bold">
											<button onclick={() => handleDecrease(p)} class="text-emerald-300 hover:text-white px-1">−</button>
											<span class="w-4 text-center">{qty}</span>
											<button onclick={() => handleIncrease(p)} class="text-emerald-300 hover:text-white px-1">+</button>
										</div>
									{/if}
								</div>
							</div>
						</div>
					{/each}
				</div>
			</div>
		{/if}

		<!-- Filter & Sort Header Bar -->
		<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 pt-2 border-t border-slate-200 dark:border-emerald-500/15">
			<div class="flex items-center gap-2">
				<span class="text-xs font-bold text-slate-500 dark:text-slate-400">
					{i18n.isBangla ? 'মোট পণ্য:' : 'Showing:'}
				</span>
				<span class="text-xs font-black text-emerald-600 dark:text-emerald-400">
					{filteredProducts().length} {i18n.isBangla ? 'টি পাওয়া গেছে' : 'items'}
				</span>
				{#if searchQuery}
					<span class="text-xs text-slate-400">
						"{searchQuery}"
					</span>
				{/if}
			</div>

			<div class="flex items-center gap-2 flex-wrap">
				<!-- Deals Toggle -->
				<button
					onclick={() => (onlyDeals = !onlyDeals)}
					class="text-xs px-3 py-1.5 rounded-lg border font-medium flex items-center gap-1.5 transition {onlyDeals
						? 'bg-emerald-600 text-white border-emerald-600'
						: 'bg-white dark:bg-[#0c1f17] text-slate-700 dark:text-slate-300 border-slate-200 dark:border-emerald-500/20'}"
				>
					<span>🔥</span>
					<span>{i18n.isBangla ? 'শুধু ডিসকাউন্ট' : 'Only Discounts'}</span>
				</button>

				<!-- Sort Dropdown -->
				<select
					bind:value={sortBy}
					class="text-xs px-3 py-1.5 rounded-lg bg-white dark:bg-[#0c1f17] text-slate-700 dark:text-slate-300 border border-slate-200 dark:border-emerald-500/20 focus:outline-none focus:ring-1 focus:ring-emerald-500 font-medium"
				>
					<option value="popular">{i18n.isBangla ? 'জনপ্রিয়তা অনুযায়ী' : 'Most Popular'}</option>
					<option value="discount">{i18n.isBangla ? 'সর্বোচ্চ ছাড়' : 'Highest Discount'}</option>
					<option value="price_asc">{i18n.isBangla ? 'কম দাম থেকে বেশি' : 'Price: Low to High'}</option>
					<option value="price_desc">{i18n.isBangla ? 'বেশি দাম থেকে কম' : 'Price: High to Low'}</option>
				</select>
			</div>
		</div>

		<!-- Product Catalog Grid -->
		{#if filteredProducts().length === 0}
			<div class="text-center py-16 px-4 bg-white dark:bg-[#0c1f17] rounded-2xl border border-dashed border-slate-300 dark:border-emerald-500/20 space-y-3">
				<div class="text-4xl">🛒</div>
				<h4 class="text-base font-bold text-slate-700 dark:text-slate-200">
					{i18n.isBangla ? 'কোনো পণ্য খুঁজে পাওয়া যায়নি' : 'No products matched your search'}
				</h4>
				<p class="text-xs text-slate-400 max-w-sm mx-auto">
					{i18n.isBangla
						? 'অনুগ্রহ করে অন্য কোনো কি-ওয়ার্ড দিয়ে খুঁজুন অথবা ক্যাটাগরি পরিবর্তন করুন।'
						: 'Try searching with a different keyword or reset the category filter.'}
				</p>
				<button
					onclick={() => {
						searchQuery = '';
						selectedCategory = 'all';
						onlyDeals = false;
					}}
					class="text-xs font-semibold px-4 py-2 bg-emerald-600 text-white rounded-xl hover:bg-emerald-500"
				>
					{i18n.isBangla ? 'সব পণ্য দেখুন' : 'View All Products'}
				</button>
			</div>
		{:else}
			<div class="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 gap-3 sm:gap-4">
				{#each filteredProducts() as product (product.id)}
					{@const qty = getProductQty(product.id)}
					{@const discount = product.originalPrice - product.price}

					<div class="group bg-white dark:bg-[#0b1f16] rounded-2xl p-3 border border-slate-200/90 dark:border-emerald-500/20 shadow-xs hover:shadow-lg hover:border-emerald-500/40 transition-all flex flex-col justify-between">
						<!-- Product Visual -->
						<div class="relative overflow-hidden rounded-xl bg-slate-100 dark:bg-emerald-950/40 aspect-square">
							<img
								src={product.image}
								alt={product.name}
								class="w-full h-full object-cover group-hover:scale-105 transition-transform duration-300"
								loading="lazy"
							/>

							<!-- Speed Pill -->
							<span class="absolute top-2 left-2 bg-emerald-950/80 backdrop-blur-md text-emerald-300 border border-emerald-400/30 text-[9px] font-bold px-2 py-0.5 rounded-full flex items-center gap-0.5 shadow">
								<span>⚡</span>
								<span>15m</span>
							</span>

							<!-- Discount Badge -->
							{#if discount > 0}
								<span class="absolute top-2 right-2 bg-red-600 text-white text-[9px] font-black px-2 py-0.5 rounded-full shadow">
									{Math.round((discount / product.originalPrice) * 100)}% {i18n.isBangla ? 'ছাড়' : 'OFF'}
								</span>
							{/if}

							<!-- Category Tag -->
							<span class="absolute bottom-1.5 left-2 text-[9px] font-semibold text-slate-600 dark:text-slate-300 bg-white/80 dark:bg-black/60 backdrop-blur-sm px-1.5 py-0.2 rounded">
								{i18n.isBangla ? product.categoryNameBn : product.categoryName}
							</span>
						</div>

						<!-- Details -->
						<div class="mt-2.5 flex-1 flex flex-col justify-between space-y-2">
							<div>
								<div class="flex items-center justify-between text-[11px] text-slate-400">
									<span class="font-medium truncate">{product.brand}</span>
									<span class="text-amber-500 font-bold flex items-center gap-0.5">
										★ {product.rating}
									</span>
								</div>

								<h4 class="text-xs sm:text-sm font-bold text-slate-900 dark:text-slate-100 line-clamp-2 mt-0.5 leading-snug">
									{i18n.isBangla ? product.nameBn : product.name}
								</h4>

								<span class="inline-block text-[11px] text-slate-500 dark:text-slate-400 font-medium mt-0.5">
									{i18n.isBangla ? product.unitBn : product.unit}
								</span>
							</div>

							<!-- Price and Action -->
							<div class="pt-2 border-t border-slate-100 dark:border-emerald-500/10 flex items-center justify-between">
								<div>
									<div class="flex items-baseline gap-1">
										<span class="text-sm sm:text-base font-black text-emerald-600 dark:text-emerald-400">
											৳{product.price}
										</span>
										{#if discount > 0}
											<span class="text-[11px] text-slate-400 line-through">
												৳{product.originalPrice}
											</span>
										{/if}
									</div>
									{#if discount > 0}
										<span class="text-[9px] text-emerald-600 dark:text-emerald-400 font-bold block">
											{i18n.isBangla ? `সাশ্রয় ৳${discount}` : `Save ৳${discount}`}
										</span>
									{/if}
								</div>

								<!-- Stepper or Add button -->
								{#if qty === 0}
									<button
										onclick={() => handleAddToCart(product)}
										class="px-3 py-1.5 bg-emerald-600 hover:bg-emerald-500 text-white text-xs font-bold rounded-xl shadow-sm transition active:scale-95 flex items-center gap-1"
									>
										<span>+</span>
										<span>{i18n.isBangla ? 'যোগ' : 'ADD'}</span>
									</button>
								{:else}
									<div class="flex items-center gap-1.5 bg-emerald-950/80 border border-emerald-500/40 text-white rounded-xl px-2 py-1 text-xs font-bold shadow-sm">
										<button
											onclick={() => handleDecrease(product)}
											class="text-emerald-300 hover:text-white px-1 text-sm font-black transition"
											aria-label="Decrease quantity"
										>
											−
										</button>
										<span class="w-4 text-center font-black">{qty}</span>
										<button
											onclick={() => handleIncrease(product)}
											class="text-emerald-300 hover:text-white px-1 text-sm font-black transition"
											aria-label="Increase quantity"
										>
											+
										</button>
									</div>
								{/if}
							</div>
						</div>
					</div>
				{/each}
			</div>
		{/if}

		<!-- Micro-Fulfillment & Partner Dark Stores Information -->
		<div class="mt-12 p-6 rounded-2xl bg-white dark:bg-[#0a1b13] border border-slate-200 dark:border-emerald-500/20 shadow-xs space-y-4">
			<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-2">
				<div>
					<h3 class="text-sm sm:text-base font-black text-slate-900 dark:text-white flex items-center gap-2">
						<span>🏬</span>
						<span>{i18n.isBangla ? 'আমাদের এক্সপ্রেস ডার্ক স্টোর ও পার্টনার নেটওয়ার্ক' : 'Express Dark Store & Supermarket Network'}</span>
					</h3>
					<p class="text-xs text-slate-500 dark:text-slate-400">
						{i18n.isBangla
							? 'আপনার এলাকার নিকটতম মাইক্রো-ফুলফিলমেন্ট হাব থেকে ডেলিভারি পার্টনার ১৫-২০ মিনিটে পণ্য পৌঁছে দেয়।'
							: 'Orders are picked and packed in 3 minutes from your local micro-hub for 15–20m delivery.'}
					</p>
				</div>
				<span class="inline-flex items-center gap-1.5 text-xs text-emerald-600 dark:text-emerald-400 font-bold bg-emerald-500/10 px-3 py-1 rounded-full border border-emerald-500/20 self-start">
					<span class="w-2 h-2 rounded-full bg-emerald-500 animate-ping"></span>
					{i18n.isBangla ? 'সকল হাব খোলা আছে' : 'All Hubs Operational'}
				</span>
			</div>

			<div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
				{#each STORE_HUBS as hub}
					<div class="p-3.5 rounded-xl bg-slate-50 dark:bg-emerald-950/20 border border-slate-200 dark:border-emerald-500/15 flex items-center justify-between">
						<div>
							<h4 class="text-xs font-bold text-slate-800 dark:text-slate-200">{hub.name}</h4>
							<p class="text-[11px] text-slate-500 dark:text-slate-400">{hub.area}</p>
						</div>
						<div class="text-right">
							<span class="text-xs font-black text-emerald-600 dark:text-emerald-400 block">⚡ {hub.eta}</span>
							<span class="text-[10px] text-slate-400">{hub.status}</span>
						</div>
					</div>
				{/each}
			</div>

			<!-- Assurance Badges -->
			<div class="pt-4 border-t border-slate-100 dark:border-emerald-500/10 grid grid-cols-2 sm:grid-cols-4 gap-3 text-center">
				<div class="p-2">
					<span class="text-xl">⏱️</span>
					<h5 class="text-xs font-bold text-slate-800 dark:text-slate-200 mt-1">{i18n.isBangla ? '১৫-২০ মিনিট' : '15–20 Mins'}</h5>
					<p class="text-[10px] text-slate-400">{i18n.isBangla ? 'দ্রুততম ডেলিভারি' : 'Express SLA'}</p>
				</div>
				<div class="p-2">
					<span class="text-xl">🛡️</span>
					<h5 class="text-xs font-bold text-slate-800 dark:text-slate-200 mt-1">{i18n.isBangla ? '১০০% টাটকা' : '100% Fresh'}</h5>
					<p class="text-[10px] text-slate-400">{i18n.isBangla ? 'খামার থেকে সংগ্রহ' : 'Quality Guaranteed'}</p>
				</div>
				<div class="p-2">
					<span class="text-xl">💰</span>
					<h5 class="text-xs font-bold text-slate-800 dark:text-slate-200 mt-1">{i18n.isBangla ? 'ন্যায্য মূল্য' : 'Best Prices'}</h5>
					<p class="text-[10px] text-slate-400">{i18n.isBangla ? 'সরাসরি ডিলার রেট' : 'Direct Wholesale Rates'}</p>
				</div>
				<div class="p-2">
					<span class="text-xl">🔄</span>
					<h5 class="text-xs font-bold text-slate-800 dark:text-slate-200 mt-1">{i18n.isBangla ? 'সহজ রিটার্ন' : 'Easy Return'}</h5>
					<p class="text-[10px] text-slate-400">{i18n.isBangla ? 'দরজায় ইনস্ট্যান্ট রিফান্ড' : 'Instant at Doorstep'}</p>
				</div>
			</div>
		</div>
	</main>

	<!-- Sticky Bottom Floating Mini-Cart Strip -->
	{#if cart.items.length > 0}
		<div class="fixed bottom-4 left-0 right-0 z-40 px-4 sm:px-6">
			<div class="max-w-3xl mx-auto bg-gradient-to-r from-emerald-900 via-emerald-800 to-teal-900 text-white rounded-2xl p-3.5 sm:p-4 shadow-2xl border border-emerald-400/40 flex items-center justify-between gap-4 backdrop-blur-md">
				<div class="flex items-center gap-3">
					<div class="w-10 h-10 rounded-xl bg-emerald-500/30 flex items-center justify-center text-xl font-black">
						🛒
					</div>
					<div>
						<div class="flex items-center gap-2">
							<span class="text-sm sm:text-base font-black">
								{cart.totalCount} {i18n.isBangla ? 'টি আইটেম' : 'Items'}
							</span>
							<span class="text-xs text-emerald-300 font-bold">•</span>
							<span class="text-sm sm:text-base font-black text-emerald-300">
								৳{cart.itemsTotal}
							</span>
						</div>
						<p class="text-[11px] text-emerald-200/90 flex items-center gap-1 font-medium">
							<span>⚡ {i18n.isBangla ? '১৫–২০ মিনিটে ডেলিভারি নিশ্চিত' : '15–20 mins express delivery guarantee'}</span>
						</p>
					</div>
				</div>

				<div class="flex items-center gap-2">
					<a
						href="/cart"
						class="px-4 sm:px-6 py-2.5 bg-white text-emerald-900 hover:bg-emerald-50 font-black text-xs sm:text-sm rounded-xl shadow-md transition active:scale-95 flex items-center gap-2 whitespace-nowrap"
					>
						<span>{i18n.isBangla ? 'কার্ট ও চেকআউট' : 'View Cart & Pay'}</span>
						<span>→</span>
					</a>
				</div>
			</div>
		</div>
	{/if}

	<!-- Interactive AI Order Assistant Modal -->
	{#if aiOrderModal}
		<div class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/60 backdrop-blur-sm animate-fade-in">
			<div class="bg-white dark:bg-[#0c1f17] text-slate-800 dark:text-slate-100 rounded-3xl p-5 sm:p-6 max-w-lg w-full border border-purple-500/30 shadow-2xl space-y-4">
				<!-- Header -->
				<div class="flex items-center justify-between border-b border-slate-100 dark:border-emerald-500/15 pb-3">
					<div class="flex items-center gap-2.5">
						<div class="w-9 h-9 rounded-xl bg-gradient-to-tr from-purple-600 to-indigo-600 flex items-center justify-center text-white text-lg shadow-md shadow-purple-500/20">
							✨
						</div>
						<div>
							<h3 class="text-sm sm:text-base font-black flex items-center gap-2">
								<span class="bg-gradient-to-r from-purple-500 via-indigo-400 to-emerald-400 bg-clip-text text-transparent">
									{i18n.isBangla ? 'কাজী AI অর্ডার অ্যাসিস্ট্যান্ট' : 'KAZI AI Conversational Order'}
								</span>
								<span class="text-[9px] bg-purple-500/20 text-purple-600 dark:text-purple-300 px-2 py-0.5 rounded-full font-bold border border-purple-500/30">
									15-20m Express
								</span>
							</h3>
							<p class="text-[11px] text-slate-500 dark:text-slate-400">
								{i18n.isBangla ? 'আপনার কণ্ঠ ও টেক্সট নির্দেশ বুঝে সরাসরি কার্টে তৈরি করা হয়েছে' : 'Parsed from your voice/text instruction'}
							</p>
						</div>
					</div>
					<button
						onclick={() => (aiOrderModal = null)}
						class="w-7 h-7 rounded-full bg-slate-100 dark:bg-slate-800 hover:bg-slate-200 text-slate-500 flex items-center justify-center text-xs font-bold"
					>
						✕
					</button>
				</div>

				<!-- Content -->
				{#if aiOrderModal.items.length > 0}
					<div class="space-y-3">
						<div class="p-3 rounded-xl bg-purple-500/10 border border-purple-500/20 text-xs text-purple-700 dark:text-purple-300 font-medium flex items-center gap-2">
							<span>🎉</span>
							<span>{i18n.isBangla ? 'দারুণ! আপনার কাঙ্ক্ষিত পণ্যগুলো স্বয়ংক্রিয়ভাবে কার্টে যোগ হয়েছে:' : 'Success! The following items are added to your cart:'}</span>
						</div>

						<div class="space-y-2 max-h-52 overflow-y-auto pr-1">
							{#each aiOrderModal.items as it}
								<div class="flex items-center justify-between p-2.5 rounded-xl bg-slate-50 dark:bg-[#071911] border border-slate-200/80 dark:border-emerald-500/15">
									<div class="flex items-center gap-2.5">
										<img src={it.product.image} alt={it.product.name} class="w-10 h-10 rounded-lg object-cover" />
										<div>
											<h4 class="text-xs font-bold text-slate-800 dark:text-slate-100">
												{i18n.isBangla ? it.product.nameBn : it.product.name}
											</h4>
											<p class="text-[10px] text-slate-400">{it.product.unit || '১ প্যাকেট'}</p>
										</div>
									</div>
									<div class="text-right">
										<span class="text-xs font-black text-emerald-600 dark:text-emerald-400">
											{it.quantity}x • ৳{it.product.price * it.quantity}
										</span>
										<span class="text-[9px] text-slate-400 block">৳{it.product.price}/টি</span>
									</div>
								</div>
							{/each}
						</div>

						<!-- Pricing Summary -->
						<div class="pt-2 border-t border-slate-100 dark:border-emerald-500/10 flex items-center justify-between text-xs">
							<span class="text-slate-500 dark:text-slate-400">{i18n.isBangla ? 'পণ্য মূল্য:' : 'Items Total:'}</span>
							<span class="font-black text-slate-800 dark:text-slate-200">৳{aiOrderModal.totalAmount}</span>
						</div>
						<div class="flex items-center justify-between text-xs">
							<span class="text-slate-500 dark:text-slate-400">{i18n.isBangla ? 'এক্সপ্রেস ডেলিভারি চার্জ:' : 'Express Delivery:'}</span>
							<span class="font-black text-emerald-600 dark:text-emerald-400">৳30</span>
						</div>
						<div class="flex items-center justify-between text-sm font-black pt-1 border-t border-dashed border-slate-200 dark:border-emerald-500/20">
							<span>{i18n.isBangla ? 'সর্বমোট পরিশোধযোগ্য:' : 'Total Payable:'}</span>
							<span class="text-emerald-500 text-base">৳{aiOrderModal.totalAmount + 30}</span>
						</div>

						<!-- Actions -->
						<div class="flex items-center gap-2 pt-2">
							<a
								href="/cart"
								class="flex-1 py-3 px-4 rounded-xl bg-gradient-to-r from-emerald-600 to-teal-600 hover:from-emerald-500 hover:to-teal-500 text-white font-black text-xs sm:text-sm text-center shadow-lg shadow-emerald-500/20 transition active:scale-98 flex items-center justify-center gap-2"
							>
								<span>{i18n.isBangla ? 'সরাসরি চেকআউট ও পেমেন্ট করুন →' : 'Proceed to Checkout & Pay →'}</span>
							</a>
							<button
								onclick={() => (aiOrderModal = null)}
								class="py-3 px-4 rounded-xl border border-slate-200 dark:border-emerald-500/20 text-xs font-bold text-slate-600 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-emerald-950/30 transition"
							>
								{i18n.isBangla ? 'আরও কিনুন' : 'Keep Browsing'}
							</button>
						</div>
					</div>
				{:else}
					<!-- Clarification / Suggestions -->
					<div class="space-y-3">
						<p class="text-xs text-slate-600 dark:text-slate-300">
							{aiOrderModal.summaryBn}
						</p>
						<div class="space-y-1.5">
							<span class="text-[11px] font-bold text-slate-400 uppercase tracking-wider block">
								{i18n.isBangla ? 'এক ক্লিকে অর্ডার করুন:' : 'One-Click Quick Orders:'}
							</span>
							<div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
								<button
									onclick={() => handleQuickAiOrder('২ প্যাকেট দুধ আর ১ ডজন ডিম অর্ডার করতে চাই')}
									class="p-2.5 rounded-xl bg-slate-50 dark:bg-[#071911] border border-slate-200 dark:border-emerald-500/20 text-left hover:border-purple-500 transition text-xs font-bold flex items-center gap-2"
								>
									<span>🥛</span>
									<div>
										<span class="block text-slate-800 dark:text-slate-200">২টি দুধ ও ১ ডজন ডিম</span>
										<span class="text-[10px] text-emerald-500 font-semibold">৳৩৫০ • ১৫ মিনিট</span>
									</div>
								</button>

								<button
									onclick={() => handleQuickAiOrder('১ লিটার সয়াবিন তেল এবং ১টি ফ্যামিলি ব্রেড')}
									class="p-2.5 rounded-xl bg-slate-50 dark:bg-[#071911] border border-slate-200 dark:border-emerald-500/20 text-left hover:border-purple-500 transition text-xs font-bold flex items-center gap-2"
								>
									<span>🛢️</span>
									<div>
										<span class="block text-slate-800 dark:text-slate-200">১ লিটার তেল ও ১টি ব্রেড</span>
										<span class="text-[10px] text-emerald-500 font-semibold">৳২৪০ • ১৫ মিনিট</span>
									</div>
								</button>

								<button
									onclick={() => handleQuickAiOrder('১ কেজি তাজা টমেটো এবং ১ ডজন ডিম')}
									class="p-2.5 rounded-xl bg-slate-50 dark:bg-[#071911] border border-slate-200 dark:border-emerald-500/20 text-left hover:border-purple-500 transition text-xs font-bold flex items-center gap-2"
								>
									<span>🍅</span>
									<div>
										<span class="block text-slate-800 dark:text-slate-200">১ কেজি টমেটো ও ডিম</span>
										<span class="text-[10px] text-emerald-500 font-semibold">৳২৪০ • ১৫ মিনিট</span>
									</div>
								</button>

								<button
									onclick={() => handleQuickAiOrder('১টি ফ্যামিলি ব্রেড এবং ১টি দুধ')}
									class="p-2.5 rounded-xl bg-slate-50 dark:bg-[#071911] border border-slate-200 dark:border-emerald-500/20 text-left hover:border-purple-500 transition text-xs font-bold flex items-center gap-2"
								>
									<span>🍞</span>
									<div>
										<span class="block text-slate-800 dark:text-slate-200">ব্রেড ও তরল দুধ</span>
										<span class="text-[10px] text-emerald-500 font-semibold">৳১৫০ • ১৫ মিনিট</span>
									</div>
								</button>
							</div>
						</div>
					</div>
				{/if}
			</div>
		</div>
	{/if}
</div>
