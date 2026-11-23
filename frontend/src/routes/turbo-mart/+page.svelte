<script lang="ts">
	import { onMount } from 'svelte';
	import { cart } from '$lib/stores/cart.svelte';
	import { api } from '$lib/api';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
	import { TURBO_CATEGORIES, type TurboProduct, type TurboCategory } from './_lib/products-data';
	import { userLocation } from '$lib/stores/location.svelte';
	import { getDeliveryEstimate } from '$lib/utils/delivery-eta';
	import { PLACEHOLDER_IMG } from '$lib/utils/placeholder';
	import { startSpeech, speechErrorMessage, type SpeechSession } from '$lib/utils/speech';
	import { voiceAI } from '$lib/stores/voice-ai.svelte';
	import { parseAiOrder, hasOrderIntent, type AiOrderResult } from './_lib/ai-order';

	// State
	let selectedCategory = $state('all');
	let searchQuery = $state('');
	let sortBy = $state<'popular' | 'price_asc' | 'price_desc' | 'discount'>('popular');
	let onlyDeals = $state(false);
	let toastMessage = $state<string | null>(null);
	let toastTimer: ReturnType<typeof setTimeout> | null = null;
	let liveProducts = $state<TurboProduct[]>([]);
	let loadingLive = $state(true);

	// AI Search & Voice Ordering State
	let isListening = $state(false);
	let aiOrderModal = $state<AiOrderResult | null>(null);
	let voiceSession: SpeechSession | null = null;
	let aiProcessing = $state(false);

	// The store is the nearest real grocery / dark store that delivers to the customer.
	interface MartStore {
		id: string;
		business_name: string;
		full_address?: string;
		distance_km?: number;
		prep_time_avg?: number;
		location?: { lat: number; lng: number };
		status?: string;
		is_busy?: boolean;
	}
	let nearbyStores = $state<MartStore[]>([]);
	let store = $state<MartStore | null>(null);
	let storeError = $state('');
	let storeName = $derived(store?.business_name || '');
	let storeEta = $derived(
		store
			? getDeliveryEstimate({
					distanceKm: store.distance_km,
					merchantLat: store.location?.lat,
					merchantLng: store.location?.lng,
					userLat: userLocation.lat,
					userLng: userLocation.lng,
					prepTimeMin: store.prep_time_avg || 10
				})
			: null
	);

	// Real categories derived from the loaded menu
	interface LiveCategory {
		key: string;
		name: string;
		nameBn: string;
		icon: string;
		color: string;
		count: number;
	}
	let liveCategories = $derived.by<LiveCategory[]>(() => {
		const catMap = new Map<string, { name: string; nameBn: string; count: number }>();
		for (const p of liveProducts) {
			const existing = catMap.get(p.category);
			if (existing) {
				existing.count++;
			} else {
				catMap.set(p.category, { name: p.categoryName, nameBn: p.categoryNameBn, count: 1 });
			}
		}
		const fallbackMeta: Record<string, { icon: string; color: string }> = {
			dairy: { icon: '🥛', color: 'bg-blue-500/10 text-blue-600' },
			produce: { icon: '🥬', color: 'bg-green-500/10 text-green-600' },
			bakery: { icon: '🍞', color: 'bg-amber-500/10 text-amber-600' },
			drinks: { icon: '🧃', color: 'bg-cyan-500/10 text-cyan-600' },
			snacks: { icon: '🍪', color: 'bg-orange-500/10 text-orange-600' },
			cooking: { icon: '🍚', color: 'bg-yellow-500/10 text-yellow-700' },
			personal: { icon: '🧴', color: 'bg-pink-500/10 text-pink-600' },
			cleaning: { icon: '🧹', color: 'bg-purple-500/10 text-purple-600' },
			other: { icon: '🛍️', color: 'bg-slate-500/10 text-slate-600' }
		};
		const cats: LiveCategory[] = [
			{ key: 'all', name: 'All Products', nameBn: 'সব পণ্য', icon: '⚡', color: 'bg-emerald-500/10 text-emerald-600', count: liveProducts.length }
		];
		for (const [key, val] of catMap) {
			const meta = fallbackMeta[key] || { icon: '🏷️', color: 'bg-slate-500/10 text-slate-600' };
			cats.push({ key, name: val.name, nameBn: val.nameBn, icon: meta.icon, color: meta.color, count: val.count });
		}
		return cats;
	});

	function selectStore(s: MartStore) {
		store = s;
		loadStoreMenu(s.id);
	}

	function categoryKeyFor(name: string): string {
		const c = (name || '').toLowerCase();
		if (/(milk|dairy|egg|দুধ|ডিম|ডেইরি)/.test(c)) return 'dairy';
		if (/(veg|fruit|produce|fresh|সবজি|ফল)/.test(c)) return 'produce';
		if (/(bake|bread|bakery|বেকারি|রুটি)/.test(c)) return 'bakery';
		if (/(drink|beverage|juice|water|পানীয়|জুস)/.test(c)) return 'drinks';
		if (/(snack|chips|biscuit|chocolate|স্ন্যাকস|বিস্কুট)/.test(c)) return 'snacks';
		if (/(rice|oil|dal|lentil|spice|flour|cook|চাল|তেল|ডাল|মসলা|আটা)/.test(c)) return 'cooking';
		if (/(personal|care|soap|shampoo|tooth|সাবান|শ্যাম্পু)/.test(c)) return 'personal';
		if (/(clean|detergent|home|ডিটারজেন্ট|ক্লিন)/.test(c)) return 'cleaning';
		return 'other';
	}

	async function loadStoreMenu(storeId: string) {
		loadingLive = true;
		liveProducts = [];
		selectedCategory = 'all';
		try {
			const res = await api.get<any[]>(`/restaurants/${storeId}/menu`);
			const dbList: TurboProduct[] = [];
			for (const cat of Array.isArray(res?.data) ? res.data : []) {
				for (const p of Array.isArray(cat.products) ? cat.products : []) {
					const price = Math.round((p.price || 0) / 100);
					const old = p.compare_at_price && p.compare_at_price > p.price ? Math.round(p.compare_at_price / 100) : price;
					const catKey = categoryKeyFor(`${cat.name || ''} ${p.name || ''}`);
					dbList.push({
						id: p.id,
						name: p.name,
						nameBn: p.name_bn || p.name,
						brand: store?.business_name || '',
						category: catKey,
						categoryName: cat.name || '',
						categoryNameBn: cat.name_bn || cat.name || '',
						price,
						originalPrice: old,
						unit: p.unit || '',
						unitBn: p.unit || '',
						image: (Array.isArray(p.image_urls) && p.image_urls[0]) || p.image_url || PLACEHOLDER_IMG,
						inStock: p.is_available !== false,
						rating: 0,
						isFeatured: !!p.is_featured
					});
				}
			}
			liveProducts = dbList;
		} catch (e) {
			console.error('Failed to load store menu', e);
		} finally {
			loadingLive = false;
		}
	}

	async function loadStore() {
		loadingLive = true;
		storeError = '';
		liveProducts = [];
		nearbyStores = [];
		try {
			const near = await api.get<MartStore[]>(
				`/restaurants/nearby?lat=${userLocation.lat}&lng=${userLocation.lng}&radius_km=10&business_type=grocery_mart&limit=10`
			);
			let list = Array.isArray(near?.data) ? near.data : [];
			if (list.length === 0) {
				// Fallback: broaden search radius for wider area
				const broad = await api.get<MartStore[]>(
					`/restaurants/nearby?lat=${userLocation.lat}&lng=${userLocation.lng}&radius_km=50&business_type=grocery_mart&limit=10`
				);
				list = Array.isArray(broad?.data) ? broad.data : [];
			}
			if (list.length === 0) {
				// Fallback 2: get any active grocery merchant
				const anyMart = await api.get<any[]>('/restaurants?business_type=grocery_mart&limit=10');
				if (Array.isArray(anyMart?.data) && anyMart.data.length > 0) {
					list = anyMart.data.map((m: any) => ({
						id: m.id,
						business_name: m.business_name || m.name,
						full_address: m.full_address,
						distance_km: 2.0,
						prep_time_avg: m.prep_time_avg || 10,
						location: m.location,
						status: m.status,
						is_busy: m.is_busy
					}));
				}
			}
			nearbyStores = list;
			const openStores = list.filter((s) => s.status !== 'closed');
			store = openStores[0] || null;
			if (!store) {
				if (list.length > 0) {
					// All stores closed
					storeError = i18n.isBangla
						? `${userLocation.areaName || 'আপনার এলাকা'}-এ সব গ্রোসারি স্টোর বন্ধ। পরে আবার চেষ্টা করুন।`
						: `All grocery stores near ${userLocation.areaName || 'your area'} are closed. Try again later.`;
				} else {
					storeError = i18n.isBangla
						? `${userLocation.areaName || 'আপনার এলাকা'}-এ এখনো কোনো গ্রোসারি স্টোর ডেলিভারি দিচ্ছে না।`
						: `No grocery store delivers to ${userLocation.areaName || 'your area'} yet.`;
				}
				return;
			}
			await loadStoreMenu(store.id);
		} catch (e) {
			console.error('Failed to load grocery store', e);
			storeError = t('could_not_load_the_store_check_the_server_or_your');
		} finally {
			loadingLive = false;
		}
	}

	let lastStoreKey = '';
	$effect(() => {
		const key = `${userLocation.lat.toFixed(3)},${userLocation.lng.toFixed(3)}`;
		if (key !== lastStoreKey) {
			lastStoreKey = key;
			loadStore();
		}
	});

	onMount(() => {
		return () => {
			if (toastTimer) clearTimeout(toastTimer);
			voiceSession?.stop();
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
			if (!store) return;
			for (const it of parsed.items) {
				cart.addItem(
					store.id,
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

	async function startVoiceRecognition() {
		if (typeof window === 'undefined') return;
		if (isListening) {
			voiceSession?.stop();
			isListening = false;
			return;
		}

		// Prevent background AI assistant from conflicting over the mic
		try {
			voiceAI.stopWakeWordListening();
			voiceAI.stopListening();
		} catch {}

		isListening = true;
		showToast(t('listening_tell_me_what_to_order'));
		voiceSession = await startSpeech({
			lang: i18n.isBangla ? 'bn-BD' : 'en-US',
			onPartial: (text) => {
				searchQuery = text;
			},
			onFinal: (text) => {
				isListening = false;
				searchQuery = text;
				triggerAiOrder(text);
			},
			onError: (code, detail) => {
				isListening = false;
				showToast(speechErrorMessage(code, i18n.isBangla, detail));
			},
			onEnd: () => {
				isListening = false;
				voiceSession = null;
			}
		});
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
	let activeCatalog = $derived(liveProducts);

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
			sorted.sort((a, b) => (b.isFeatured ? 1 : 0) - (a.isFeatured ? 1 : 0));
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
		if (!store) return;
		const itemName = i18n.isBangla ? product.nameBn : product.name;

		const ok = cart.addItem(
			store.id,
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

	function getStoreEta(s: MartStore) {
		return getDeliveryEstimate({
			distanceKm: s.distance_km,
			merchantLat: s.location?.lat,
			merchantLng: s.location?.lng,
			userLat: userLocation.lat,
			userLng: userLocation.lng,
			prepTimeMin: s.prep_time_avg || 10
		});
	}
</script>

<svelte:head>
	<title>{t('kazi_turbo_mart_grocery_delivery')}</title>
	<meta name="description" content="Order groceries and daily essentials from stores near you with KAZI Turbo Mart." />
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
					← {t('home')}
				</a>
				<div class="h-4 w-px bg-slate-300 dark:bg-slate-700"></div>
				<div class="flex items-center gap-2">
					<div class="w-8 h-8 rounded-lg bg-emerald-500/20 text-emerald-500 flex items-center justify-center font-black text-lg">
						⚡
					</div>
					<div>
						<h1 class="text-base sm:text-lg font-black tracking-tight flex items-center gap-2 leading-none">
							<span class="bg-gradient-to-r from-emerald-500 via-teal-400 to-green-500 bg-clip-text text-transparent">
								{t('kazi_turbo_mart')}
							</span>
							{#if storeEta}<span class="inline-flex items-center px-2 py-0.5 rounded-full text-[10px] font-bold uppercase tracking-wider bg-emerald-500/15 text-emerald-600 dark:text-emerald-400 border border-emerald-500/30">{storeEta.etaShortText}</span>{/if}
						</h1>
						<p class="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5 flex items-center gap-1">
							<span class="w-1.5 h-1.5 rounded-full bg-emerald-500 animate-pulse"></span>
							<span>{store ? store.business_name : storeError ? (t('no_store_in_this_area')) : (t('finding_a_store'))}</span>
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
						placeholder={t('search_or_say_order_2_milk_1_bread')}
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
							title={t('voice_order')}
							class="w-7 h-7 rounded-lg flex items-center justify-center text-xs transition {isListening
								? 'bg-red-500 text-white animate-pulse'
								: 'bg-slate-200 dark:bg-emerald-900/40 text-slate-600 dark:text-slate-300 hover:bg-slate-300 dark:hover:bg-emerald-800/60'}"
						>
							{isListening ? '🔴' : '🎙️'}
						</button>

						<!-- AI Order Trigger Pill -->
						<button
							onclick={() => triggerAiOrder(searchQuery || 'অর্ডার করতে চাই')}
							title={t('kazi_ai_autoorder')}
							class="px-2.5 py-1 rounded-lg bg-gradient-to-r from-purple-600 via-indigo-600 to-emerald-600 hover:from-purple-500 hover:to-emerald-500 text-white font-bold text-[11px] flex items-center gap-1 shadow-sm transition active:scale-95"
						>
							<span>✨</span>
							<span class="hidden sm:inline font-black">{t('ai_order')}</span>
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
						"{t('order_2_milk_eggs')}"
					</button>
					<span>•</span>
					<button
						onclick={() => handleQuickAiOrder('১ লিটার তেল এবং ১টি ব্রেড পাঠিয়ে দাও')}
						class="hover:text-emerald-500 underline decoration-dotted transition"
					>
						"{t('1l_oil_bread')}"
					</button>
					<span>•</span>
					<button
						onclick={() => handleQuickAiOrder('১ কেজি তাজা টমেটো কিনবো')}
						class="hover:text-emerald-500 underline decoration-dotted transition"
					>
						"{t('1kg_tomato')}"
					</button>
				</div>
			</div>

			<!-- Quick Cart Trigger button (Desktop) -->
			{#if cart.items.length > 0}
				<a
					href="/cart"
					class="hidden md:flex items-center gap-2 bg-emerald-600 hover:bg-emerald-500 text-white font-bold text-xs px-3.5 py-2 rounded-xl shadow-sm transition"
				>
					<span>🛒 {cart.totalCount} {t('admin_unit_pcs')}</span>
					<span>•</span>
					<span>৳{cart.itemsTotal}</span>
				</a>
			{/if}
		</div>
	</div>

	<main class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 mt-5 space-y-6">
		<!-- Store that serves this location (real data) -->
		{#if loadingLive}
			<div class="h-28 rounded-2xl bg-slate-200 dark:bg-emerald-950/30 animate-pulse"></div>
		{:else if storeError}
			<div class="rounded-2xl border border-amber-200 dark:border-amber-800 bg-amber-50 dark:bg-amber-950/30 p-6 text-center space-y-1">
				<div class="text-3xl">🏬</div>
				<h2 class="text-sm sm:text-base font-bold text-amber-800 dark:text-amber-200">{storeError}</h2>
				<p class="text-xs text-amber-700/80 dark:text-amber-300/80">
					{t('try_another_delivery_location')}
				</p>
			</div>
		{:else if store}
			<!-- Active store card -->
			<div class="rounded-2xl bg-gradient-to-r from-emerald-900 via-teal-900 to-slate-900 text-white p-5 sm:p-6 flex items-center justify-between gap-4 shadow-md">
				<div class="space-y-1 min-w-0">
					<span class="inline-block px-2.5 py-0.5 rounded-full text-[11px] font-bold bg-white/15 text-emerald-300">
						{t('your_nearest_store')}
					</span>
					<h2 class="text-lg sm:text-2xl font-black tracking-tight truncate">{store.business_name}</h2>
					{#if store.full_address}
						<p class="text-xs text-slate-200 truncate">{store.full_address}</p>
					{/if}
					{#if store.is_busy}
						<span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-[10px] font-bold bg-orange-500/20 text-orange-300 border border-orange-500/30">
							🔥 {t('busy_may_take_longer')}
						</span>
					{/if}
				</div>
				{#if storeEta}
					<div class="shrink-0 text-center rounded-2xl bg-white/10 border border-white/20 px-4 py-3">
						<div class="text-sm sm:text-base font-black text-emerald-300">{storeEta.etaShortText}</div>
						<div class="text-[10px] text-slate-300">{storeEta.distanceText}</div>
					</div>
				{/if}
			</div>

			<!-- Nearby store selector row (if more than 1 store) -->
			{#if nearbyStores.length > 1}
				<div class="flex items-center gap-2 overflow-x-auto pb-1 scrollbar-thin scrollbar-thumb-emerald-500/20">
					<span class="text-xs font-bold text-slate-500 dark:text-slate-400 whitespace-nowrap shrink-0">
						{t('other_stores')}
					</span>
					{#each nearbyStores as s}
						{@const eta = getStoreEta(s)}
						{@const isClosed = s.status === 'closed'}
						<button
							onclick={() => !isClosed && selectStore(s)}
							disabled={isClosed}
							class="flex items-center gap-2 px-3 py-2 rounded-xl text-xs font-semibold whitespace-nowrap transition-all border {store?.id === s.id
								? 'bg-emerald-600 text-white border-emerald-600 shadow-sm'
								: isClosed
									? 'bg-slate-100 dark:bg-slate-800/50 text-slate-400 border-slate-200 dark:border-slate-700 cursor-not-allowed opacity-60'
									: 'bg-white dark:bg-[#0c1f17] text-slate-700 dark:text-slate-300 border-slate-200 dark:border-emerald-500/15 hover:border-emerald-500/40'}"
						>
							<span class="truncate max-w-[120px]">{s.business_name}</span>
							{#if isClosed}
								<span class="text-[10px] px-1.5 py-0.5 rounded-full bg-red-500/15 text-red-400">
									{t('closed')}
								</span>
							{:else if s.is_busy}
								<span class="text-[10px] px-1.5 py-0.5 rounded-full bg-orange-500/15 text-orange-500">🔥</span>
							{/if}
							{#if eta && !isClosed}
								<span class="text-[10px] px-1.5 py-0.5 rounded-full {store?.id === s.id ? 'bg-white/20' : 'bg-slate-100 dark:bg-emerald-950/60'} text-slate-500 dark:text-slate-400">
									{eta.etaShortText}
								</span>
							{/if}
						</button>
					{/each}
				</div>
			{/if}

			<!-- Empty products state -->
			{#if !loadingLive && liveProducts.length === 0}
				<div class="rounded-2xl border border-slate-200 dark:border-emerald-500/20 bg-white dark:bg-[#0c1f17] p-8 text-center space-y-2">
					<div class="text-4xl">📦</div>
					<h3 class="text-sm font-bold text-slate-700 dark:text-slate-200">
						{t('no_products_added_to_this_store_yet')}
					</h3>
					<p class="text-xs text-slate-500 dark:text-slate-400">
						{t('the_store_owner_will_add_products_soon_try_another')}
					</p>
					{#if nearbyStores.length > 1}
						<p class="text-xs text-emerald-600 dark:text-emerald-400 font-medium">
							↑ {t('select_another_store_above')}
						</p>
					{/if}
				</div>
			{/if}
		{/if}

		<!-- Categories Horizontal Rail -->
		<div class="space-y-2">
			<div class="flex items-center justify-between">
				<h3 class="text-sm font-bold uppercase tracking-wider text-slate-500 dark:text-slate-400 flex items-center gap-1.5">
					<span>🏷️</span>
					<span>{t('categories')}</span>
				</h3>
				<span class="text-xs text-slate-400">
					{liveCategories.length - 1} {t('categories_available')}
				</span>
			</div>

			<div class="flex items-center gap-2 overflow-x-auto pb-2 scrollbar-thin scrollbar-thumb-emerald-500/20">
				{#each liveCategories as cat}
					<button
						onclick={() => (selectedCategory = cat.key)}
						class="flex items-center gap-2 px-3.5 py-2 rounded-xl text-xs sm:text-sm font-semibold whitespace-nowrap transition-all border {selectedCategory === cat.key
							? 'bg-emerald-600 text-white border-emerald-600 shadow-sm shadow-emerald-500/30'
							: 'bg-white dark:bg-[#0c1f17] text-slate-700 dark:text-slate-300 border-slate-200 dark:border-emerald-500/15 hover:border-emerald-500/40'}"
					>
						<span class="text-base">{cat.icon}</span>
						<span>{i18n.isBangla ? cat.nameBn : cat.name}</span>
						<span class="text-[10px] px-1.5 py-0.5 rounded-full opacity-80 {selectedCategory === cat.key ? 'bg-white/20 text-white' : 'bg-slate-100 dark:bg-emerald-950/60 text-slate-500 dark:text-slate-400'}">
							{cat.count}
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
								<span>{t('todays_super_savers')}</span>
								<span class="text-[10px] bg-orange-500 text-white px-2 py-0.5 rounded-full font-bold">
									{t('max_savings')}
								</span>
							</h3>
							<p class="text-xs text-slate-500 dark:text-slate-400">
								{t('limited_quantity_flash_discounts_on_daily_staples')}
							</p>
						</div>
					</div>
					<button
						onclick={() => (onlyDeals = !onlyDeals)}
						class="text-xs font-semibold px-3 py-1.5 rounded-lg border {onlyDeals ? 'bg-orange-500 text-white border-orange-500' : 'bg-white/10 text-orange-400 border-orange-500/30 hover:bg-orange-500/10'} transition"
					>
						{onlyDeals ? (t('show_all')) : (t('filter_all_deals'))}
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
											+ {t('add')}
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
					{t('showing_176')}
				</span>
				<span class="text-xs font-black text-emerald-600 dark:text-emerald-400">
					{filteredProducts().length} {t('admin_unit_pcs')}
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
					<span>{t('only_discounts')}</span>
				</button>

				<!-- Sort Dropdown -->
				<select
					bind:value={sortBy}
					class="text-xs px-3 py-1.5 rounded-lg bg-white dark:bg-[#0c1f17] text-slate-700 dark:text-slate-300 border border-slate-200 dark:border-emerald-500/20 focus:outline-none focus:ring-1 focus:ring-emerald-500 font-medium"
				>
					<option value="popular">{t('most_popular')}</option>
					<option value="discount">{t('highest_discount')}</option>
					<option value="price_asc">{t('price_low_to_high')}</option>
					<option value="price_desc">{t('price_high_to_low')}</option>
				</select>
			</div>
		</div>

		<!-- Product Catalog Grid -->
		{#if filteredProducts().length === 0}
			<div class="text-center py-16 px-4 bg-white dark:bg-[#0c1f17] rounded-2xl border border-dashed border-slate-300 dark:border-emerald-500/20 space-y-3">
				<div class="text-4xl">🛒</div>
				<h4 class="text-base font-bold text-slate-700 dark:text-slate-200">
					{t('no_products_matched_your_search')}
				</h4>
				<p class="text-xs text-slate-400 max-w-sm mx-auto">
					{t('try_searching_with_a_different_keyword_or_reset_th')}
				</p>
				<button
					onclick={() => {
						searchQuery = '';
						selectedCategory = 'all';
						onlyDeals = false;
					}}
					class="text-xs font-semibold px-4 py-2 bg-emerald-600 text-white rounded-xl hover:bg-emerald-500"
				>
					{t('view_all_products')}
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
									{Math.round((discount / product.originalPrice) * 100)}% {t('off')}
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
										<span>{t('add_177')}</span>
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
								{cart.totalCount} {t('items')}
							</span>
							<span class="text-xs text-emerald-300 font-bold">•</span>
							<span class="text-sm sm:text-base font-black text-emerald-300">
								৳{cart.itemsTotal}
							</span>
						</div>
						<p class="text-[11px] text-emerald-200/90 flex items-center gap-1 font-medium">
							{#if storeEta}<span>⚡ {i18n.isBangla ? `আনুমানিক ডেলিভারি ${storeEta.etaShortText}` : `Estimated delivery ${storeEta.etaShortText}`}</span>{/if}
						</p>
					</div>
				</div>

				<div class="flex items-center gap-2">
					<a
						href="/cart"
						class="px-4 sm:px-6 py-2.5 bg-white text-emerald-900 hover:bg-emerald-50 font-black text-xs sm:text-sm rounded-xl shadow-md transition active:scale-95 flex items-center gap-2 whitespace-nowrap"
					>
						<span>{t('view_cart_pay')}</span>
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
									{t('kazi_ai_conversational_order')}
								</span>
								
							</h3>
							<p class="text-[11px] text-slate-500 dark:text-slate-400">
								{t('parsed_from_your_voicetext_instruction')}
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
							<span>{t('success_the_following_items_are_added_to_your_cart')}</span>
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
							<span class="text-slate-500 dark:text-slate-400">{t('items_total')}</span>
							<span class="font-black text-slate-800 dark:text-slate-200">৳{aiOrderModal.totalAmount}</span>
						</div>
						<div class="flex items-center justify-between text-xs">
							<span class="text-slate-500 dark:text-slate-400">{t('express_delivery')}</span>
							<span class="font-black text-emerald-600 dark:text-emerald-400">৳30</span>
						</div>
						<div class="flex items-center justify-between text-sm font-black pt-1 border-t border-dashed border-slate-200 dark:border-emerald-500/20">
							<span>{t('total_payable_178')}</span>
							<span class="text-emerald-500 text-base">৳{aiOrderModal.totalAmount + 30}</span>
						</div>

						<!-- Actions -->
						<div class="flex items-center gap-2 pt-2">
							<a
								href="/cart"
								class="flex-1 py-3 px-4 rounded-xl bg-gradient-to-r from-emerald-600 to-teal-600 hover:from-emerald-500 hover:to-teal-500 text-white font-black text-xs sm:text-sm text-center shadow-lg shadow-emerald-500/20 transition active:scale-98 flex items-center justify-center gap-2"
							>
								<span>{t('proceed_to_checkout_pay')}</span>
							</a>
							<button
								onclick={() => (aiOrderModal = null)}
								class="py-3 px-4 rounded-xl border border-slate-200 dark:border-emerald-500/20 text-xs font-bold text-slate-600 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-emerald-950/30 transition"
							>
								{t('keep_browsing')}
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
								{t('oneclick_quick_orders')}
							</span>
							<div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
								<button
									onclick={() => handleQuickAiOrder('২ প্যাকেট দুধ আর ১ ডজন ডিম অর্ডার করতে চাই')}
									class="p-2.5 rounded-xl bg-slate-50 dark:bg-[#071911] border border-slate-200 dark:border-emerald-500/20 text-left hover:border-purple-500 transition text-xs font-bold flex items-center gap-2"
								>
									<span>🥛</span>
									<div>
										<span class="block text-slate-800 dark:text-slate-200">২টি দুধ ও ১ ডজন ডিম</span>
									</div>
								</button>

								<button
									onclick={() => handleQuickAiOrder('১ লিটার সয়াবিন তেল এবং ১টি ফ্যামিলি ব্রেড')}
									class="p-2.5 rounded-xl bg-slate-50 dark:bg-[#071911] border border-slate-200 dark:border-emerald-500/20 text-left hover:border-purple-500 transition text-xs font-bold flex items-center gap-2"
								>
									<span>🛢️</span>
									<div>
										<span class="block text-slate-800 dark:text-slate-200">১ লিটার তেল ও ১টি ব্রেড</span>
									</div>
								</button>

								<button
									onclick={() => handleQuickAiOrder('১ কেজি তাজা টমেটো এবং ১ ডজন ডিম')}
									class="p-2.5 rounded-xl bg-slate-50 dark:bg-[#071911] border border-slate-200 dark:border-emerald-500/20 text-left hover:border-purple-500 transition text-xs font-bold flex items-center gap-2"
								>
									<span>🍅</span>
									<div>
										<span class="block text-slate-800 dark:text-slate-200">১ কেজি টমেটো ও ডিম</span>
									</div>
								</button>

								<button
									onclick={() => handleQuickAiOrder('১টি ফ্যামিলি ব্রেড এবং ১টি দুধ')}
									class="p-2.5 rounded-xl bg-slate-50 dark:bg-[#071911] border border-slate-200 dark:border-emerald-500/20 text-left hover:border-purple-500 transition text-xs font-bold flex items-center gap-2"
								>
									<span>🍞</span>
									<div>
										<span class="block text-slate-800 dark:text-slate-200">ব্রেড ও তরল দুধ</span>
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
