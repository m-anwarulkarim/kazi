<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import SeoHead from '$lib/components/shared/SeoHead.svelte';
	import {
		Zap,
		X,
		Mic,
		Camera,
		Search,
		Sparkles,
		Flame,
		Tag,
		Store,
		PackageOpen,
		PartyPopper,
		ShoppingCart,
		ShoppingBag,
		Milk,
		Carrot,
		Croissant,
		CupSoda,
		Cookie,
		CookingPot,
		Bath,
		SprayCan
	} from 'lucide-svelte';
	import { page } from '$app/state';
	import { searchModal } from '$lib/stores/search-modal.svelte';
	import { imageFromClipboard } from '$lib/utils/clipboard-image';
	import VoiceGuidePopover from '$lib/components/shared/voice-guide-popover.svelte';
	import StoreVoucherNudge from '$lib/components/shared/StoreVoucherNudge.svelte';
	import ProductImageGallery from '$lib/components/shared/ProductImageGallery.svelte';
	import StoreReelsStrip from '$lib/components/shared/StoreReelsStrip.svelte';
	import {
		formatTierCompactBadge,
		formatTierRewardLabel,
		isTierScheduleActive,
		normalizeDiscountTiers,
		type ProductDiscountMode
	} from '$lib/utils/product-tiers';
	import { mediaUrl } from '$lib/utils/media-url';
	import { resolveMerchantCoverUrl, resolveMerchantLogoUrl } from '$lib/utils/brand-media';
	import { cart } from '$lib/stores/cart.svelte';
	import { api } from '$lib/api';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
	import { TURBO_CATEGORIES, type TurboProduct, type TurboCategory } from './_lib/products-data';
	import { userLocation } from '$lib/stores/location.svelte';
	import { country } from '$lib/stores/country.svelte';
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
	let quickViewProduct = $state<TurboProduct | null>(null);

	// AI Search & Voice Ordering State
	let isListening = $state(false);
	let aiOrderModal = $state<AiOrderResult | null>(null);
	let voiceSession: SpeechSession | null = null;
	let aiProcessing = $state(false);

	interface MartStore {
		id: string;
		slug?: string;
		business_name: string;
		business_type?: string;
		full_address?: string;
		distance_km?: number;
		prep_time_avg?: number;
		location?: { lat: number; lng: number };
		status?: string;
		is_busy?: boolean;
		cover_image_url?: string;
		cover_image?: string;
		banner_url?: string;
		logo_url?: string;
		logo?: string;
	}
	let store = $state<MartStore | null>(null);
	let coverError = $state(false);
	let logoError = $state(false);
	let storeCoverSrc = $derived(resolveMerchantCoverUrl(store));
	let storeLogoSrc = $derived(resolveMerchantLogoUrl(store));
	$effect(() => {
		void store?.id;
		void storeCoverSrc;
		coverError = false;
	});
	$effect(() => {
		void store?.id;
		void storeLogoSrc;
		logoError = false;
	});
	/** the store's own currency (from its products); every price below is shown in the viewer's currency */
	let menuCurrency = $state('');
	const money = (amount: number) => i18n.formatPrice(amount, menuCurrency || (store as { currency?: string } | null)?.currency || country.current.currency);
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
		icon: any;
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
		const fallbackMeta: Record<string, { icon: any; color: string }> = {
			dairy: { icon: Milk, color: 'bg-blue-500/10 text-blue-600' },
			produce: { icon: Carrot, color: 'bg-green-500/10 text-green-600' },
			bakery: { icon: Croissant, color: 'bg-amber-500/10 text-amber-600' },
			drinks: { icon: CupSoda, color: 'bg-cyan-500/10 text-cyan-600' },
			snacks: { icon: Cookie, color: 'bg-orange-500/10 text-orange-600' },
			cooking: { icon: CookingPot, color: 'bg-yellow-500/10 text-yellow-700' },
			personal: { icon: Bath, color: 'bg-pink-500/10 text-pink-600' },
			cleaning: { icon: SprayCan, color: 'bg-purple-500/10 text-purple-600' },
			other: { icon: ShoppingBag, color: 'bg-slate-500/10 text-slate-600' }
		};
		const cats: LiveCategory[] = [
			{ key: 'all', name: 'All Products', nameBn: '', icon: Zap, color: 'bg-emerald-500/10 text-emerald-600', count: liveProducts.length }
		];
		for (const [key, val] of catMap) {
			const meta = fallbackMeta[key] || { icon: Tag, color: 'bg-slate-500/10 text-slate-600' };
			cats.push({ key, name: val.name, nameBn: val.nameBn, icon: meta.icon, color: meta.color, count: val.count });
		}
		return cats;
	});

	let dynamicAiSuggestions = $derived.by(() => {
		if (!liveProducts || liveProducts.length === 0) return [];
		return liveProducts.slice(0, 4).map((p) => ({
			promptText: `I want to order 1x ${p.name || p.nameBn}`,
			label: i18n.isBangla ? p.nameBn || p.name : p.name || p.nameBn,
			item: p
		}));
	});

	function categoryKeyFor(name: string): string {
		const c = (name || '').toLowerCase();
		if (/(milk|dairy|egg)/.test(c)) return 'dairy';
		if (/(veg|fruit|produce|fresh)/.test(c)) return 'produce';
		if (/(bake|bread|bakery)/.test(c)) return 'bakery';
		if (/(drink|beverage|juice|water)/.test(c)) return 'drinks';
		if (/(snack|chips|biscuit|chocolate)/.test(c)) return 'snacks';
		if (/(rice|oil|dal|lentil|spice|flour|cook)/.test(c)) return 'cooking';
		if (/(personal|care|soap|shampoo|tooth)/.test(c)) return 'personal';
		if (/(clean|detergent|home)/.test(c)) return 'cleaning';
		return 'other';
	}

	let categorySeoMap = $state<
		Record<string, { meta_title?: string; meta_description?: string; meta_keywords?: string[]; icon_url?: string }>
	>({});

	async function loadStoreMenu(storeId: string) {
		loadingLive = true;
		liveProducts = [];
		categorySeoMap = {};
		selectedCategory = 'all';
		try {
			const res = await api.get<any[]>(`/restaurants/${storeId}/menu`);
			const dbList: TurboProduct[] = [];
			const nextCatSeo: Record<
				string,
				{ meta_title?: string; meta_description?: string; meta_keywords?: string[]; icon_url?: string }
			> = {};
			for (const cat of Array.isArray(res?.data) ? res.data : []) {
				const topCatKey = categoryKeyFor(cat.name || '');
				if (
					!nextCatSeo[topCatKey] &&
					(cat.meta_title || cat.meta_description || (Array.isArray(cat.meta_keywords) && cat.meta_keywords.length > 0) || cat.icon_url)
				) {
					nextCatSeo[topCatKey] = {
						meta_title: cat.meta_title || '',
						meta_description: cat.meta_description || '',
						meta_keywords: Array.isArray(cat.meta_keywords) ? cat.meta_keywords : [],
						icon_url: cat.icon_url || ''
					};
				}
				for (const p of Array.isArray(cat.products) ? cat.products : []) {
					if (p.currency && !menuCurrency) menuCurrency = String(p.currency).toUpperCase();
					const price = (p.price || 0) / 100;
					const old = p.compare_at_price && p.compare_at_price > p.price ? p.compare_at_price / 100 : price;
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
						image: mediaUrl((Array.isArray(p.image_urls) && p.image_urls[0]) || p.image_url || '') || PLACEHOLDER_IMG,
						images: Array.isArray(p.image_urls) && p.image_urls.length > 0
							? p.image_urls.filter(Boolean)
							: p.image_url
								? [p.image_url]
								: [],
						inStock: p.is_available !== false,
						rating: 0,
						isFeatured: !!p.is_featured,
						discountMode: (p.discount_mode as ProductDiscountMode) || undefined,
						discountTiers: normalizeDiscountTiers(p.discount_mode, p.discount_tiers).tiers,
						discountStartsAt: p.discount_starts_at || null,
						discountEndsAt: p.discount_ends_at || null,
						...(p.meta_title ? { meta_title: p.meta_title } : {}),
						...(p.meta_description ? { meta_description: p.meta_description } : {}),
						...(Array.isArray(p.meta_keywords) && p.meta_keywords.length > 0 ? { meta_keywords: p.meta_keywords } : {})
					} as TurboProduct);
				}
			}
			liveProducts = dbList;
			categorySeoMap = nextCatSeo;
		} catch (e) {
			console.error('Failed to load store menu', e);
		} finally {
			loadingLive = false;
		}
	}

	/** Resolves the store from the route param (id or slug), the same way /restaurants/[id] does. */
	async function resolveStore() {
		loadingLive = true;
		storeError = '';
		liveProducts = [];
		store = null;
		try {
			const res = await api.get<MartStore>(`/restaurants/${page.params.id}`);
			if (!res?.success || !res.data) {
				storeError = t('ui_this_store_could_not_be_found');
				return;
			}
			store = res.data;
			await loadStoreMenu(store.id);
		} catch (e) {
			console.error('Failed to load grocery store', e);
			storeError = t('could_not_load_the_store_check_the_server_or_your');
		} finally {
			loadingLive = false;
		}
	}

	onMount(() => {
		resolveStore();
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
						price: it.product.price,
						currency: menuCurrency || undefined
					},
					it.quantity
				);
			}
			showToast(
				t('ui_kazi_ai_added_items_to_cart', { p0: parsed.items.length })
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
		// abort()/stop() don't release the OS mic handle instantly; wait briefly before
		// starting a new recognition session, or it can get zero audio ("no-speech").
		await new Promise((resolve) => setTimeout(resolve, 250));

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

	function handleAddToCart(product: TurboProduct, quantity = 1) {
		if (!store) return;
		const itemName = i18n.isBangla ? product.nameBn : product.name;

		const ok = cart.addItem(
			store.id,
			storeName,
			{
				id: product.id,
				name: itemName,
				price: product.price,
				image: product.image,
				currency: menuCurrency || undefined,
				unit: product.unit || undefined,
				discount_mode: product.discountMode,
				discount_tiers: product.discountTiers,
				discount_starts_at: product.discountStartsAt ?? null,
				discount_ends_at: product.discountEndsAt ?? null
			},
			Math.max(1, quantity)
		);

		if (ok) {
			showToast(
				t('ui_added_to_cart_5', { p0: itemName })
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
	let seoMeta = $derived.by(() => {
		const fallbackStore = storeName || t('kazi_turbo_mart');
		const suffix = t('kazi_turbo_mart_grocery_delivery');
		const qv: any = quickViewProduct;
		const activeCat =
			selectedCategory !== 'all'
				? liveCategories.find((c) => c.key === selectedCategory)
				: null;
		const activeCatSeo = selectedCategory !== 'all' ? categorySeoMap[selectedCategory] : null;
		const storeAny: any = store;

		const title =
			(qv?.meta_title && String(qv.meta_title).trim()) ||
			(quickViewProduct ? `${quickViewProduct.name} — ${fallbackStore} | ${suffix}` : '') ||
			(activeCatSeo?.meta_title && String(activeCatSeo.meta_title).trim()) ||
			(activeCat ? `${activeCat.name} — ${fallbackStore} | ${suffix}` : '') ||
			(storeAny?.meta_title && String(storeAny.meta_title).trim()) ||
			`${fallbackStore} | ${suffix}`;

		const description =
			(qv?.meta_description && String(qv.meta_description).trim()) ||
			(quickViewProduct
				? `Buy ${quickViewProduct.name} from ${fallbackStore} with fast delivery on KAZI Turbo Mart.`
				: '') ||
			(activeCatSeo?.meta_description && String(activeCatSeo.meta_description).trim()) ||
			(storeAny?.meta_description && String(storeAny.meta_description).trim()) ||
			(store?.full_address
				? `Order groceries and daily essentials from ${fallbackStore} (${store.full_address}) with KAZI Turbo Mart.`
				: 'Order groceries and daily essentials from stores near you with KAZI Turbo Mart.');

		const rawKw =
			(Array.isArray(qv?.meta_keywords) && qv.meta_keywords.length > 0 ? qv.meta_keywords : null) ||
			(Array.isArray(activeCatSeo?.meta_keywords) && activeCatSeo.meta_keywords.length > 0
				? activeCatSeo.meta_keywords
				: null) ||
			(Array.isArray(storeAny?.meta_keywords) && storeAny.meta_keywords.length > 0
				? storeAny.meta_keywords
				: null) ||
			[fallbackStore, activeCat?.name, quickViewProduct?.name, 'grocery delivery'].filter(Boolean);

		const keywords = rawKw.map((k: any) => String(k).trim()).filter(Boolean).join(', ');
		const image =
			(qv?.images && qv.images[0]) ||
			qv?.image ||
			activeCatSeo?.icon_url ||
			storeAny?.cover_image_url ||
			storeAny?.logo_url ||
			'';
		return { title, description, keywords, image };
	});
</script>

<SeoHead
	title={seoMeta.title}
	description={seoMeta.description}
	keywords={seoMeta.keywords}
	image={seoMeta.image}
	type={quickViewProduct ? 'product' : 'website'}
/>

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
	<div class="sticky top-14 sm:top-16 z-20 bg-white/90 dark:bg-[#081811]/90 backdrop-blur-md border-b border-emerald-950/10 dark:border-emerald-500/15 shadow-sm transition-all">
		<div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-3.5 flex flex-col md:flex-row md:items-center justify-between gap-3">
			<!-- Title & Live ETA Badge -->
			<div class="flex items-center gap-3">
				<a href="/turbo-mart" class="text-xs text-slate-500 hover:text-emerald-500 flex items-center gap-1 font-medium">
					← {t('other_stores')}
				</a>
				<div class="h-4 w-px bg-slate-300 dark:bg-slate-700"></div>
				<div class="flex items-center gap-2">
					{#if storeLogoSrc && !logoError}
						<img
							src={storeLogoSrc}
							alt={storeName || 'Store logo'}
							class="w-9 h-9 rounded-xl object-cover border border-slate-200 dark:border-emerald-500/30 bg-white shadow-xs shrink-0"
							onerror={() => (logoError = true)}
						/>
					{:else}
						<div class="w-8 h-8 rounded-lg bg-emerald-500/20 text-emerald-500 flex items-center justify-center font-black text-lg">
							<Zap class="h-4 w-4" strokeWidth={2.4} aria-hidden="true" />
						</div>
					{/if}
					<div>
						<h1 class="text-base sm:text-lg font-black tracking-tight flex items-center gap-2 leading-none">
							<span class="bg-gradient-to-r from-emerald-500 via-teal-400 to-green-500 bg-clip-text text-transparent">
								{storeName || t('kazi_turbo_mart')}
							</span>
							{#if storeEta}<span class="inline-flex items-center px-2 py-0.5 rounded-full text-[10px] font-bold uppercase tracking-wider bg-emerald-500/15 text-emerald-600 dark:text-emerald-400 border border-emerald-500/30">{storeEta.etaShortText}</span>{/if}
						</h1>
						{#if store?.full_address}
							<p class="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5 flex items-center gap-1">
								<span class="w-1.5 h-1.5 rounded-full bg-emerald-500 animate-pulse"></span>
								<span class="truncate max-w-[220px]">{store.full_address}</span>
							</p>
						{/if}
					</div>
				</div>
			</div>

			<!-- Search Bar & AI Voice + Photo Ordering Engine -->
			<div
				class="relative flex-1 max-w-lg"
				ondragover={(e) => {
					if (e.dataTransfer?.types?.includes('Files')) e.preventDefault();
				}}
				ondrop={(e) => {
					const file = Array.from(e.dataTransfer?.files ?? []).find((f) => f.type.startsWith('image/'));
					if (!file) return;
					e.preventDefault();
					searchModal.openWithImageFile(file);
				}}
			>
				<div class="relative flex items-center">
					<input
						type="text"
						bind:value={searchQuery}
						onkeydown={handleSearchKeydown}
						onpaste={(e) => {
							const file = imageFromClipboard(e);
							if (!file) return;
							e.preventDefault();
							searchModal.openWithImageFile(file);
						}}
						placeholder={t('search_or_say_order_2_milk_1_bread')}
						class="w-full pl-9 pr-32 py-2 sm:py-2.5 rounded-xl text-xs sm:text-sm bg-slate-100 dark:bg-emerald-950/30 border border-slate-200 dark:border-emerald-500/20 focus:outline-none focus:ring-2 focus:ring-purple-500 text-slate-800 dark:text-slate-100 placeholder-slate-400 transition"
					/>
					<Search class="absolute left-3 top-2.5 sm:top-3 h-4 w-4 text-slate-400" strokeWidth={2} aria-hidden="true" />

					<!-- Right Action Buttons (Photo + Voice Mic with Guide Popover + AI Order Trigger) -->
					<div class="absolute right-1.5 top-1.5 flex items-center gap-1">
						{#if searchQuery}
							<button
								onclick={() => (searchQuery = '')}
								class="text-xs text-slate-400 hover:text-slate-600 dark:hover:text-slate-200 px-1"
								title="Clear"
							>
								<X class="h-3.5 w-3.5" strokeWidth={2.4} aria-hidden="true" />
							</button>
						{/if}

						<!-- Photo / Visual Search -->
						<button
							type="button"
							onclick={() => searchModal.openWithImage()}
							title={t('search_image')}
							aria-label={t('search_image')}
							class="w-7 h-7 rounded-lg flex items-center justify-center text-xs transition bg-slate-200 dark:bg-emerald-900/40 text-slate-600 dark:text-slate-300 hover:bg-slate-300 dark:hover:bg-emerald-800/60 cursor-pointer"
						>
							<Camera class="h-3.5 w-3.5" strokeWidth={2} aria-hidden="true" />
						</button>

						<!-- Voice Microphone with Hover/Focus Guide -->
						<div class="relative inline-flex group/mic">
							<button
								onclick={startVoiceRecognition}
								aria-label={t('voice_order')}
								class="w-7 h-7 rounded-lg flex items-center justify-center text-xs transition cursor-pointer {isListening
									? 'bg-red-500 text-white animate-pulse'
									: 'bg-slate-200 dark:bg-emerald-900/40 text-slate-600 dark:text-slate-300 hover:bg-slate-300 dark:hover:bg-emerald-800/60'}"
							>
								<Mic class="h-3.5 w-3.5" strokeWidth={2} aria-hidden="true" />
							</button>
							<div class="{isListening ? 'block' : 'hidden group-hover/mic:block group-focus-within/mic:block'}">
								<VoiceGuidePopover align="right" />
							</div>
						</div>

						<!-- AI Order Trigger Pill -->
						<button
							onclick={() => triggerAiOrder(searchQuery || 'I want to order')}
							title={t('kazi_ai_autoorder')}
							class="px-2.5 py-1 rounded-lg bg-gradient-to-r from-purple-600 via-indigo-600 to-emerald-600 hover:from-purple-500 hover:to-emerald-500 text-white font-bold text-[11px] flex items-center gap-1 shadow-sm transition active:scale-95"
						>
							<Sparkles class="h-3.5 w-3.5" strokeWidth={2.2} aria-hidden="true" />
							<span class="hidden sm:inline font-black">{t('ai_order')}</span>
						</button>
					</div>
				</div>

				<!-- AI Suggestion Quick Chips -->
				{#if dynamicAiSuggestions.length > 0}
					<div class="flex items-center gap-1.5 text-[10px] text-slate-400 mt-1 px-1 overflow-x-auto whitespace-nowrap scrollbar-none">
						<span class="font-bold text-purple-500 flex items-center gap-1"><Sparkles class="h-3 w-3" strokeWidth={2.2} aria-hidden="true" />AI:</span>
						{#each dynamicAiSuggestions.slice(0, 3) as sug, idx}
							{#if idx > 0}<span>•</span>{/if}
							<button
								onclick={() => handleQuickAiOrder(sug.promptText)}
								class="hover:text-emerald-500 underline decoration-dotted transition"
							>
								"{sug.label}"
							</button>
						{/each}
					</div>
				{/if}
			</div>

			<!-- Quick Cart Trigger button (Desktop) -->
			{#if cart.totalCount > 0}
				<a
					href="/cart"
					class="hidden md:flex items-center gap-2 bg-emerald-600 hover:bg-emerald-500 text-white font-bold text-xs px-3.5 py-2 rounded-xl shadow-sm transition"
				>
					<span class="flex items-center gap-1.5"><ShoppingCart class="h-3.5 w-3.5" strokeWidth={2.2} aria-hidden="true" />{cart.totalCount} {t('admin_unit_pcs')}</span>
					<span>•</span>
					<span>{money(cart.itemsTotal)}</span>
				</a>
			{/if}
		</div>
	</div>

	<main class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 mt-5 space-y-6">
		{#if store && storeCoverSrc && !coverError}
			<section class="relative h-36 sm:h-52 w-full rounded-2xl sm:rounded-3xl overflow-hidden border border-slate-200/70 dark:border-emerald-500/20 bg-slate-900 shadow-sm">
				<img
					src={storeCoverSrc}
					alt={storeName || 'Store cover'}
					class="w-full h-full object-cover"
					onerror={() => (coverError = true)}
				/>
				<div class="absolute inset-0 bg-gradient-to-t from-slate-950/80 via-slate-950/20 to-transparent"></div>
				<div class="absolute bottom-3.5 left-4 right-4 flex items-end justify-between gap-3">
					<div class="flex items-center gap-3 min-w-0">
						{#if storeLogoSrc && !logoError}
							<img
								src={storeLogoSrc}
								alt={storeName}
								class="w-12 h-12 sm:w-14 sm:h-14 rounded-2xl object-cover border-2 border-white/90 shadow-lg bg-white shrink-0"
								onerror={() => (logoError = true)}
							/>
						{/if}
						<div class="min-w-0 text-white">
							<h2 class="text-lg sm:text-2xl font-black tracking-tight truncate drop-shadow-sm">{storeName}</h2>
							{#if store.full_address}
								<p class="text-xs text-white/85 truncate">{store.full_address}</p>
							{/if}
						</div>
					</div>
				</div>
			</section>
		{/if}
		<StoreVoucherNudge verticalSlug="grocery" merchantId={page.params.id ?? ''} />
		{#if loadingLive && !store}
			<div class="h-28 rounded-2xl bg-slate-200 dark:bg-emerald-950/30 animate-pulse"></div>
		{:else if storeError}
			<div class="rounded-2xl border border-amber-200 dark:border-amber-800 bg-amber-50 dark:bg-amber-950/30 p-6 text-center space-y-1">
				<div class="flex justify-center text-amber-600 dark:text-amber-300"><Store class="h-8 w-8" strokeWidth={1.6} aria-hidden="true" /></div>
				<h2 class="text-sm sm:text-base font-bold text-amber-800 dark:text-amber-200">{storeError}</h2>
				<a href="/turbo-mart" class="text-xs text-emerald-600 dark:text-emerald-400 font-semibold hover:underline">
					{t('other_stores')}
				</a>
			</div>
		{:else if store}
			<!-- Empty products state -->
			{#if !loadingLive && liveProducts.length === 0}
				<div class="rounded-2xl border border-slate-200 dark:border-emerald-500/20 bg-white dark:bg-[#0c1f17] p-8 text-center space-y-2">
					<div class="flex justify-center text-slate-400"><PackageOpen class="h-10 w-10" strokeWidth={1.5} aria-hidden="true" /></div>
					<h3 class="text-sm font-bold text-slate-700 dark:text-slate-200">
						{t('no_products_added_to_this_store_yet')}
					</h3>
					<p class="text-xs text-slate-500 dark:text-slate-400">
						{t('the_store_owner_will_add_products_soon_try_another')}
					</p>
					<a href="/turbo-mart" class="text-xs text-emerald-600 dark:text-emerald-400 font-medium hover:underline">
						↑ {t('other_stores')}
					</a>
				</div>
			{/if}
		{/if}

		<!-- Categories Horizontal Rail -->
		{#if store}
		<div class="space-y-2">
			<div class="flex items-center justify-between">
				<h3 class="text-sm font-bold uppercase tracking-wider text-slate-500 dark:text-slate-400 flex items-center gap-1.5">
					<Tag class="h-3.5 w-3.5" strokeWidth={2.2} aria-hidden="true" />
					<span>{t('categories')}</span>
				</h3>
				<span class="text-xs text-slate-400">
					{liveCategories.length - 1} {t('categories_available')}
				</span>
			</div>

			<div class="flex items-center gap-2 overflow-x-auto pb-2 scrollbar-thin scrollbar-thumb-emerald-500/20">
				{#each liveCategories as cat}
					{@const CatIcon = cat.icon}
					<button
						onclick={() => (selectedCategory = cat.key)}
						class="flex items-center gap-2 px-3.5 py-2 rounded-xl text-xs sm:text-sm font-semibold whitespace-nowrap transition-all border {selectedCategory === cat.key
							? 'bg-emerald-600 text-white border-emerald-600 shadow-sm shadow-emerald-500/30'
							: 'bg-white dark:bg-[#0c1f17] text-slate-700 dark:text-slate-300 border-slate-200 dark:border-emerald-500/15 hover:border-emerald-500/40'}"
					>
						<CatIcon class="h-4 w-4 shrink-0" strokeWidth={1.9} aria-hidden="true" />
						<span>{i18n.isBangla ? cat.nameBn : cat.name}</span>
						<span class="text-[10px] px-1.5 py-0.5 rounded-full opacity-80 {selectedCategory === cat.key ? 'bg-white/20 text-white' : 'bg-slate-100 dark:bg-emerald-950/60 text-slate-500 dark:text-slate-400'}">
							{cat.count}
						</span>
					</button>
				{/each}
			</div>
		</div>

		<!-- Storefront Per-Store Reels Strip -->
		{#if store?.id}
			<StoreReelsStrip
				merchantId={store.id}
				storeName={store.business_name || 'Store'}
				fromPath={page.url.pathname}
			/>
		{/if}

		<!-- Today's Super Savers Strip (Flash Deals) -->
		{#if selectedCategory === 'all' && !searchQuery}
			<div class="p-4 sm:p-5 rounded-2xl bg-gradient-to-r from-emerald-900/40 via-teal-900/30 to-slate-900/40 border border-emerald-500/30 space-y-3">
				<div class="flex items-center justify-between">
					<div class="flex items-center gap-2">
						<span class="w-7 h-7 rounded-lg bg-orange-500/20 text-orange-400 flex items-center justify-center font-bold text-sm">
							<Flame class="h-4 w-4" strokeWidth={2} aria-hidden="true" />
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
									-{money(p.originalPrice - p.price)}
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
										<span class="text-xs sm:text-sm font-black text-emerald-600 dark:text-emerald-400">{money(p.price)}</span>
										<span class="text-[10px] text-slate-400 line-through ml-1">{money(p.originalPrice)}</span>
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
					<Flame class="h-3.5 w-3.5" strokeWidth={2.2} aria-hidden="true" />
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
				<div class="flex justify-center text-slate-400"><ShoppingCart class="h-10 w-10" strokeWidth={1.5} aria-hidden="true" /></div>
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
						<button
							type="button"
							onclick={() => goto(`/products/${product.id}`)}
							class="relative overflow-hidden rounded-xl bg-slate-100 dark:bg-emerald-950/40 aspect-square w-full text-left cursor-pointer"
							aria-label={`View ${product.name}`}
						>
							<img
								src={product.image}
								alt={product.name}
								class="w-full h-full object-cover group-hover:scale-105 transition-transform duration-300"
								loading="lazy"
							/>

							<!-- Speed Pill -->
							<span class="absolute top-2 left-2 bg-emerald-950/80 backdrop-blur-md text-emerald-300 border border-emerald-400/30 text-[9px] font-bold px-2 py-0.5 rounded-full flex items-center gap-0.5 shadow">
								<Zap class="h-3 w-3" strokeWidth={2.5} aria-hidden="true" />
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

							<!-- Multi-photo count badge -->
							{#if (product.images?.length ?? 0) > 1}
								<span class="absolute bottom-1.5 right-2 bg-slate-950/80 text-white text-[9px] font-black px-1.5 py-0.5 rounded-md backdrop-blur-xs">
									+{product.images!.length - 1}
								</span>
							{/if}
						</button>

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
								{#if (product.discountMode === 'tiered_quantity' || product.discountMode === 'tiered_amount') && product.discountTiers?.length && isTierScheduleActive(product.discountStartsAt, product.discountEndsAt)}
									<div class="mt-1">
										<span class="inline-flex items-center gap-1 rounded-md bg-indigo-50 dark:bg-indigo-950/50 border border-indigo-200/80 dark:border-indigo-700/60 px-1.5 py-0.5 text-[10px] font-bold text-indigo-700 dark:text-indigo-300">
											<Tag class="w-2.5 h-2.5 shrink-0" />
											{formatTierCompactBadge(
												product.discountMode,
												product.discountTiers,
												(m) => money(m),
												product.unit || 'ea'
											)}
										</span>
									</div>
								{/if}
							</div>

							<!-- Price and Action -->
							<div class="pt-2 border-t border-slate-100 dark:border-emerald-500/10 flex items-center justify-between">
								<div>
									<div class="flex items-baseline gap-1">
										<span class="text-sm sm:text-base font-black text-emerald-600 dark:text-emerald-400">
											{money(product.price)}
										</span>
										{#if discount > 0}
											<span class="text-[11px] text-slate-400 line-through">
												{money(product.originalPrice)}
											</span>
										{/if}
									</div>
									{#if discount > 0}
										<span class="text-[9px] text-emerald-600 dark:text-emerald-400 font-bold block">
											{t('ui_save', { p0: money(discount) })}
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
		{/if}

	</main>

	<!-- Sticky Bottom Floating Mini-Cart Strip -->
	{#if cart.items.length > 0}
		<div class="fixed bottom-4 left-0 right-0 z-40 px-4 sm:px-6">
			<div class="max-w-3xl mx-auto bg-gradient-to-r from-emerald-900 via-emerald-800 to-teal-900 text-white rounded-2xl p-3.5 sm:p-4 shadow-2xl border border-emerald-400/40 flex items-center justify-between gap-4 backdrop-blur-md">
				<div class="flex items-center gap-3">
					<div class="w-10 h-10 rounded-xl bg-emerald-500/30 flex items-center justify-center text-xl font-black">
						<ShoppingCart class="h-5 w-5" strokeWidth={2} aria-hidden="true" />
					</div>
					<div>
						<div class="flex items-center gap-2">
							<span class="text-sm sm:text-base font-black">
								{cart.totalCount} {t('items')}
							</span>
							<span class="text-xs text-emerald-300 font-bold">•</span>
							<span class="text-sm sm:text-base font-black text-emerald-300">
								{money(cart.itemsTotal)}
							</span>
						</div>
						<p class="text-[11px] text-emerald-200/90 flex items-center gap-1 font-medium">
							{#if storeEta}<Zap class="h-3 w-3 shrink-0" strokeWidth={2.4} aria-hidden="true" /><span>{t('ui_estimated_delivery', { p0: storeEta.etaShortText })}</span>{/if}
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
							<Sparkles class="h-[18px] w-[18px]" strokeWidth={2} aria-hidden="true" />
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
						<X class="h-3.5 w-3.5" strokeWidth={2.4} aria-hidden="true" />
					</button>
				</div>

				<!-- Content -->
				{#if aiOrderModal.items.length > 0}
					<div class="space-y-3">
						<div class="p-3 rounded-xl bg-purple-500/10 border border-purple-500/20 text-xs text-purple-700 dark:text-purple-300 font-medium flex items-center gap-2">
							<PartyPopper class="h-3.5 w-3.5 shrink-0" strokeWidth={2} aria-hidden="true" />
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
											<p class="text-[10px] text-slate-400">{it.product.unit || '1 pack'}</p>
										</div>
									</div>
									<div class="text-right">
										<span class="text-xs font-black text-emerald-600 dark:text-emerald-400">
											{it.quantity}x • {money(it.product.price * it.quantity)}
										</span>
										<span class="text-[9px] text-slate-400 block">{money(it.product.price)}/pc</span>
									</div>
								</div>
							{/each}
						</div>

						<!-- Pricing Summary -->
						<div class="pt-2 border-t border-slate-100 dark:border-emerald-500/10 flex items-center justify-between text-xs">
							<span class="text-slate-500 dark:text-slate-400">{t('items_total')}</span>
							<span class="font-black text-slate-800 dark:text-slate-200">{money(aiOrderModal.totalAmount)}</span>
						</div>
						<div class="flex items-center justify-between text-xs">
							<span class="text-slate-500 dark:text-slate-400">{t('express_delivery')}</span>
							<span class="font-black text-emerald-600 dark:text-emerald-400">{money(30)}</span>
						</div>
						<div class="flex items-center justify-between text-sm font-black pt-1 border-t border-dashed border-slate-200 dark:border-emerald-500/20">
							<span>{t('total_payable_178')}</span>
							<span class="text-emerald-500 text-base">{money(aiOrderModal.totalAmount + 30)}</span>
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
							{i18n.isBangla ? aiOrderModal.summaryBn : (aiOrderModal.summaryEn || aiOrderModal.summaryBn)}
						</p>
						{#if dynamicAiSuggestions.length > 0}
							<div class="space-y-1.5">
								<span class="text-[11px] font-bold text-slate-400 uppercase tracking-wider block">
									{t('oneclick_quick_orders')}
								</span>
								<div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
									{#each dynamicAiSuggestions as sug}
										<button
											onclick={() => handleQuickAiOrder(sug.promptText)}
											class="p-2.5 rounded-xl bg-slate-50 dark:bg-[#071911] border border-slate-200 dark:border-emerald-500/20 text-left hover:border-emerald-500 transition text-xs font-bold flex items-center gap-2.5 group cursor-pointer"
										>
											{#if sug.item.image}
												<img src={sug.item.image} alt={sug.label} class="w-8 h-8 rounded-lg object-cover bg-slate-100 dark:bg-slate-800 shrink-0" />
											{:else}
												<span class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-slate-100 dark:bg-slate-800 text-slate-400"><ShoppingBag class="h-4 w-4" strokeWidth={1.9} aria-hidden="true" /></span>
											{/if}
											<div class="min-w-0 flex-1">
												<span class="block text-slate-800 dark:text-slate-200 truncate group-hover:text-emerald-500 transition">{sug.label}</span>
												<span class="text-[10px] text-emerald-600 dark:text-emerald-400 font-bold">{money(sug.item.price)}</span>
											</div>
										</button>
									{/each}
								</div>
							</div>
						{:else}
							<p class="text-xs text-slate-500 dark:text-slate-400 italic">
								{t('ui_browse_items_from_the_store_menu_or_speak_')}
							</p>
						{/if}
					</div>
				{/if}
			</div>
		</div>
	{/if}

	{#if quickViewProduct}
		{@const qv = quickViewProduct}
		<div
			class="fixed inset-0 z-[110] bg-slate-950/65 backdrop-blur-xs flex items-end sm:items-center justify-center p-0 sm:p-4"
			role="dialog"
			aria-modal="true"
			tabindex="-1"
			onclick={() => (quickViewProduct = null)}
			onkeydown={(e) => { if (e.key === 'Escape') quickViewProduct = null; }}
		>
			<div
				class="bg-white dark:bg-[#0b1f16] rounded-t-3xl sm:rounded-3xl max-w-md w-full max-h-[90vh] overflow-hidden shadow-2xl border border-slate-200 dark:border-emerald-500/20 flex flex-col"
				onclick={(e) => e.stopPropagation()}
				role="document"
			>
				<div class="relative shrink-0">
					<ProductImageGallery
						images={qv.images && qv.images.length > 0 ? qv.images : [qv.image]}
						alt={qv.name}
						heightClass="h-56 sm:h-64"
						roundedClass="rounded-none"
						showThumbnails={(qv.images?.length ?? 0) > 1}
						reelId={(qv as any).reel_id ?? null}
						videoUrl={(qv as any).video_url ?? ''}
						merchantId={store?.id ?? ''}
						fromPath={page.url.pathname}
					/>
					<button
						type="button"
						onclick={() => (quickViewProduct = null)}
						class="absolute top-3 right-3 z-10 w-8 h-8 rounded-full bg-slate-950/70 text-white flex items-center justify-center hover:bg-slate-950 cursor-pointer"
						aria-label="Close"
					>
						<X class="w-4 h-4" />
					</button>
				</div>
				<div class="p-4 sm:p-5 space-y-3 overflow-y-auto">
					<div>
						<span class="text-[11px] font-bold text-emerald-600 dark:text-emerald-400">
							{i18n.isBangla ? qv.categoryNameBn : qv.categoryName}
						</span>
						<h3 class="text-base sm:text-lg font-black text-slate-900 dark:text-white leading-snug mt-0.5">
							{i18n.isBangla ? qv.nameBn : qv.name}
						</h3>
						{#if qv.unit}
							<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">{i18n.isBangla ? qv.unitBn : qv.unit}</p>
						{/if}
					</div>
					{#if (qv.discountMode === 'tiered_quantity' || qv.discountMode === 'tiered_amount') && qv.discountTiers?.length && isTierScheduleActive(qv.discountStartsAt, qv.discountEndsAt)}
						{@const qvUnit = qv.unit || 'pcs'}
						<div class="rounded-2xl border border-indigo-200/80 dark:border-indigo-800/70 bg-indigo-50/70 dark:bg-indigo-950/30 p-3 space-y-2">
							<div class="flex items-center justify-between gap-2">
								<span class="text-xs font-extrabold text-indigo-900 dark:text-indigo-200 flex items-center gap-1.5">
									<Sparkles class="w-3.5 h-3.5 text-indigo-600 dark:text-indigo-400" />
									{qv.discountMode === 'tiered_quantity' ? 'Buy More, Save More' : 'Spend More, Save More'}
								</span>
								<span class="text-[10px] font-semibold text-indigo-600 dark:text-indigo-300">Tap to add</span>
							</div>
							<div class="grid grid-cols-1 sm:grid-cols-2 gap-1.5">
								{#each qv.discountTiers as tier}
									{@const addQty =
										qv.discountMode === 'tiered_quantity'
											? Math.max(1, tier.min_value)
											: qv.price > 0
												? Math.max(1, Math.ceil(tier.min_value / Math.round(qv.price * 100)))
												: 1}
									<button
										type="button"
										onclick={() => {
											handleAddToCart(qv, addQty);
											quickViewProduct = null;
										}}
										class="flex items-center justify-between gap-2 rounded-xl border border-indigo-200/70 dark:border-indigo-800/60 bg-white dark:bg-slate-900 px-2.5 py-2 text-left text-xs hover:border-indigo-400 cursor-pointer transition-colors"
									>
										<span class="font-bold text-slate-800 dark:text-slate-100">
											{qv.discountMode === 'tiered_quantity'
												? `${tier.min_value}+ ${qvUnit}`
												: `${money(tier.min_value / 100)}+`}
										</span>
										<span class="text-[11px] font-extrabold text-indigo-700 dark:text-indigo-300">
											{formatTierRewardLabel(tier, (m) => money(m), qvUnit)}
										</span>
									</button>
								{/each}
							</div>
						</div>
					{/if}
					<div class="flex items-center justify-between gap-3 pt-2 border-t border-slate-100 dark:border-emerald-500/15">
						<div>
							<span class="text-lg font-black text-emerald-600 dark:text-[#00EB79]">{money(qv.price)}</span>
							{#if qv.originalPrice > qv.price}
								<span class="ml-1.5 text-xs text-slate-400 line-through">{money(qv.originalPrice)}</span>
							{/if}
						</div>
						<button
							type="button"
							onclick={() => {
								handleAddToCart(qv);
								quickViewProduct = null;
							}}
							class="inline-flex items-center gap-1.5 px-4 py-2.5 rounded-xl bg-[#00EB79] hover:bg-[#00d66c] text-[#04110D] text-xs font-black shadow-md shadow-[#00EB79]/25 cursor-pointer"
						>
							<ShoppingCart class="w-3.5 h-3.5" />
							<span>{t('add_to_cart')}</span>
						</button>
					</div>
				</div>
			</div>
		</div>
	{/if}
</div>
