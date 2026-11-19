<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import {
		Flame,
		Search,
		X,
		Star,
		Clock,
		MapPin,
		Plus,
		Store,
		Sparkles,
		TrendingUp,
		Mic,
		MicOff,
		Camera,
		ImageIcon,
		Loader,
		AlertCircle,
		ChevronRight,
		ArrowRight
	} from 'lucide-svelte';
	import { goto } from '$app/navigation';
	import { cart } from '$lib/stores/cart.svelte';
	import { toast } from 'svelte-sonner';
	import { voiceAI } from '$lib/stores/voice-ai.svelte';
	import { searchModal } from '$lib/stores/search-modal.svelte';
	import { userLocation } from '$lib/stores/location.svelte';
	import { trackBehavior } from '$lib/utils/personalization';
	import { i18n } from '$lib/i18n/index.svelte.js';

	interface RestaurantItem {
		id: string;
		business_name: string;
		name?: string; // compat
		slug?: string;
		rating_avg?: number;
		rating?: number; // compat
		distance_km?: number;
		prep_time_avg?: number;
		avg_prep_time?: number; // compat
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

	// Shape returned by GET /restaurants/search/products
	interface ApiProductHit {
		id: string;
		name: string;
		description?: string;
		price: number;
		merchant_id?: string;
		is_available?: boolean;
		image_urls?: string[];
	}

	// Shape returned by GET /restaurants/search
	interface ApiMerchantHit {
		id: string;
		business_name?: string;
		slug?: string;
		rating_avg?: number;
		banner_url?: string;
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
	let imageFileInput: HTMLInputElement | null = $state(null);

	// Voice search state
	let isListening = $state(false);
	let voiceSupported = $state(false);
	let voiceLang = $state<'bn-BD' | 'en-US'>('en-US');
	let micPermissionBlocked = $state(false);
	let recognition: any = null;

	// Image search state
	let isImageSearching = $state(false);
	let detectedFoods = $state<string[]>([]);
	let imageSearchError = $state('');

	// API search state (debounced backend search)
	let apiProducts = $state<ApiProductHit[]>([]);
	let apiMerchants = $state<ApiMerchantHit[]>([]);
	let isApiSearching = $state(false);
	let searchDebounceTimer: ReturnType<typeof setTimeout> | null = null;

	// Featured Brands with direct navigation targets
	const featuredBrands = [
		{
			id: 'sultans',
			name: "Sultan's Dine",
			query: "Sultan's Dine",
			slug: 'sultans-dine',
			href: '/brand/sultans-dine',
			keywords: ['sultan', 'সুলতান', 'কাচ্চি', 'বিরিয়ানি', 'dine'],
			logoUrl:
				'https://images.unsplash.com/photo-1589302168068-964664d93dc0?w=120&auto=format&fit=crop&q=80'
		},
		{
			id: 'kacchi',
			name: 'Kacchi Bhai',
			query: 'Kacchi Bhai',
			slug: 'kacchi-bhai',
			href: '/brand/kacchi-bhai',
			keywords: ['kacchi', 'কাচ্চি', 'ভাই', 'bhai', 'biryani'],
			logoUrl:
				'https://images.unsplash.com/photo-1563379091339-03b21ab4a4f8?w=120&auto=format&fit=crop&q=80'
		},
		{
			id: 'chillox',
			name: 'Chillox',
			query: 'Chillox',
			slug: 'chillox',
			href: '/brand/chillox',
			keywords: ['chillox', 'চিলক্স', 'burger', 'বার্গার'],
			logoUrl:
				'https://images.unsplash.com/photo-1568901346375-23c9450c58cd?w=120&auto=format&fit=crop&q=80'
		},
		{
			id: 'turbo',
			name: 'Turbo Mart',
			query: 'Turbo Mart',
			slug: 'turbo-mart',
			href: '/turbo-mart',
			keywords: ['turbo', 'টার্বো', 'mart', 'মার্ট', 'grocery', 'দুধ', 'ডিম'],
			logoUrl:
				'https://images.unsplash.com/photo-1542838132-92c53300491e?w=120&auto=format&fit=crop&q=80'
		},
		{
			id: 'pizza',
			name: 'Pizza Hut',
			query: 'Pizza Hut',
			slug: 'pizza-hut',
			href: '/brand/pizza-hut',
			keywords: ['pizza', 'পিজ্জা', 'hut', 'হাট'],
			logoUrl:
				'https://images.unsplash.com/photo-1513104890138-7c749659a591?w=120&auto=format&fit=crop&q=80'
		},
		{
			id: 'madchef',
			name: 'Madchef',
			query: 'Madchef',
			slug: 'madchef',
			href: '/brand/madchef',
			keywords: ['madchef', 'ম্যাডশেফ', 'burger', 'বার্গার'],
			logoUrl:
				'https://images.unsplash.com/photo-1550547660-d9450f859349?w=120&auto=format&fit=crop&q=80'
		},
		{
			id: 'star',
			name: 'Star Kabab',
			query: 'Star Kabab',
			slug: 'star-kabab',
			href: '/brand/star-kabab',
			keywords: ['star', 'স্টার', 'kabab', 'কাবাব'],
			logoUrl:
				'https://images.unsplash.com/photo-1555939594-58d7cb561ad1?w=120&auto=format&fit=crop&q=80'
		}
	];

	const trendingSearches = $derived(
		i18n.isBangla
			? [
					{ name: 'কাচ্চি বিরিয়ানি', query: 'Kacchi Biryani', category: 'বিরিয়ানি', icon: '🍛', count: '1.2k+ অর্ডার' },
					{ name: 'জুসি বিফ বার্গার', query: 'Beef Burger', category: 'বার্গার', icon: '🍔', count: '850+ অর্ডার' },
					{ name: 'চিকেন চিজ পিজ্জা', query: 'Chicken Pizza', category: 'পিজ্জা', icon: '🍕', count: '640+ অর্ডার' },
					{ name: 'টার্বো দুধ ও ডিম', query: 'Milk', category: '১০-মি. গ্রোসারি', icon: '⚡', count: '2.1k+ অর্ডার' },
					{ name: 'ক্রিস্পি ফ্রাইড চিকেন', query: 'Fried Chicken', category: 'চিকেন', icon: '🍗', count: '520+ অর্ডার' },
					{ name: 'শাহী মোরগ পোলাও', query: 'Morog Polao', category: 'পোলাও', icon: '🍲', count: '410+ অর্ডার' },
					{ name: 'কোল্ড কফি ও পানীয়', query: 'Coffee', category: 'পানীয়', icon: '🥤', count: '380+ অর্ডার' },
					{ name: 'টাটকা মিষ্টি ও দই', query: 'Dessert', category: 'বেকারি', icon: '🍰', count: '290+ অর্ডার' }
				]
			: [
					{ name: 'Kacchi Biryani', query: 'Kacchi Biryani', category: 'Biryani', icon: '🍛', count: '1.2k+ orders' },
					{ name: 'Juicy Beef Burger', query: 'Beef Burger', category: 'Burger', icon: '🍔', count: '850+ orders' },
					{ name: 'Chicken Cheese Pizza', query: 'Chicken Pizza', category: 'Pizza', icon: '🍕', count: '640+ orders' },
					{ name: 'Turbo Milk & Eggs', query: 'Milk', category: '10-min Grocery', icon: '⚡', count: '2.1k+ orders' },
					{ name: 'Crispy Fried Chicken', query: 'Fried Chicken', category: 'Chicken', icon: '🍗', count: '520+ orders' },
					{ name: 'Shahi Morog Polao', query: 'Morog Polao', category: 'Polao', icon: '🍲', count: '410+ orders' },
					{ name: 'Cold Coffee & Drinks', query: 'Coffee', category: 'Drinks', icon: '🥤', count: '380+ orders' },
					{ name: 'Fresh Sweets & Yogurt', query: 'Dessert', category: 'Bakery', icon: '🍰', count: '290+ orders' }
				]
	);

	// Smart fallback suggestions (shown when nothing found)
	const fallbackCategories = $derived(
		i18n.isBangla
			? [
					{ label: 'বিরিয়ানি', query: 'biryani', icon: '🍛' },
					{ label: 'বার্গার', query: 'burger', icon: '🍔' },
					{ label: 'পিজ্জা', query: 'pizza', icon: '🍕' },
					{ label: 'চিকেন', query: 'chicken', icon: '🍗' },
					{ label: 'ভর্তা-ভাজি', query: 'rice', icon: '🍚' },
					{ label: 'ডেজার্ট', query: 'dessert', icon: '🍰' }
				]
			: [
					{ label: 'Biryani', query: 'biryani', icon: '🍛' },
					{ label: 'Burger', query: 'burger', icon: '🍔' },
					{ label: 'Pizza', query: 'pizza', icon: '🍕' },
					{ label: 'Chicken', query: 'chicken', icon: '🍗' },
					{ label: 'Rice & Curry', query: 'rice', icon: '🍚' },
					{ label: 'Dessert', query: 'dessert', icon: '🍰' }
				]
	);

	// Local filter on prop data
	const filteredRestaurants = $derived.by(() => {
		if (!searchQuery.trim()) return [];
		const q = searchQuery.toLowerCase().trim();
		return restaurants.filter(
			(r) =>
				(r.business_name || r.name || '').toLowerCase().includes(q)
		);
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

	const hasResults = $derived(
		filteredRestaurants.length > 0 ||
			filteredDishes.length > 0 ||
			apiProducts.length > 0 ||
			apiMerchants.length > 0
	);

	const showNoResults = $derived(
		searchQuery.trim().length > 0 && !hasResults && !isApiSearching && !isImageSearching
	);

	onMount(() => {
		const SpeechRec =
			(window as any).SpeechRecognition || (window as any).webkitSpeechRecognition;
		voiceSupported = !!SpeechRec;
	});

	onDestroy(() => {
		if (recognition) {
			recognition.abort();
		}
		if (searchDebounceTimer) clearTimeout(searchDebounceTimer);
	});

	// Debounced API search whenever searchQuery changes
	$effect(() => {
		const q = searchQuery.trim();
		if (searchDebounceTimer) clearTimeout(searchDebounceTimer);

		if (!q) {
			apiProducts = [];
			apiMerchants = [];
			return;
		}

		searchDebounceTimer = setTimeout(() => runApiSearch(q), 350);
	});

	async function runApiSearch(q: string) {
		isApiSearching = true;
		if (q.length >= 2) {
			trackBehavior({
				event_type: 'search',
				query_text: q,
				lat: userLocation.lat,
				lng: userLocation.lng,
				area_name: userLocation.areaName
			});
		}
		try {
			const [prodRes, restRes] = await Promise.allSettled([
				fetch(`/api/v1/restaurants/search/products?q=${encodeURIComponent(q)}&limit=10`),
				fetch(`/api/v1/restaurants/search?q=${encodeURIComponent(q)}&limit=6`)
			]);

			if (prodRes.status === 'fulfilled' && prodRes.value.ok) {
				const data = await prodRes.value.json();
				const hits = data?.data?.hits ?? [];
				apiProducts = Array.isArray(hits) ? hits.slice(0, 10) : [];
			}

			if (restRes.status === 'fulfilled' && restRes.value.ok) {
				const data = await restRes.value.json();
				const hits = data?.data?.hits ?? [];
				apiMerchants = Array.isArray(hits) ? hits.slice(0, 6) : [];
			}
		} catch {
			// silently ignore — local filter results still show
		} finally {
			isApiSearching = false;
		}
	}

	// ── Voice Search ──────────────────────────────────────────────────────────
	function toggleVoiceLang() {
		voiceLang = voiceLang === 'bn-BD' ? 'en-US' : 'bn-BD';
		if (isListening) {
			stopVoice();
			setTimeout(() => startVoice(), 200);
		}
	}

	async function startVoice() {
		const SpeechRec =
			(window as any).SpeechRecognition || (window as any).webkitSpeechRecognition;
		if (!SpeechRec) {
			toast.error(i18n.isBangla ? 'আপনার ব্রাউজারে ভয়েস সার্চ সাপোর্ট করে না। Google Chrome বা Edge ব্যবহার করুন।' : 'Voice search is not supported in your browser. Please use Google Chrome or Edge.');
			return;
		}

		if (isListening) {
			stopVoice();
			return;
		}

		micPermissionBlocked = false;

		// Stop any background voice AI assistant instances to prevent device conflict
		try {
			voiceAI.stopWakeWordListening();
			voiceAI.stopListening();
		} catch {}

		// Directly request/verify mic permission within user gesture to trigger browser prompt
		if (typeof window !== 'undefined' && navigator?.mediaDevices?.getUserMedia) {
			try {
				const stream = await navigator.mediaDevices.getUserMedia({ audio: true });
				stream.getTracks().forEach((t) => t.stop());
				micPermissionBlocked = false;
			} catch (permErr: any) {
				console.warn('Microphone permission check error:', permErr);
				micPermissionBlocked = true;
				toast.error(i18n.isBangla ? 'মাইক্রোফোন অনুমতি দেওয়া হয়নি! অ্যাড্রেস বারের (i) আইকন থেকে Allow করুন।' : 'Microphone permission denied! Allow it from the address bar lock icon.', { duration: 6000 });
				return;
			}
		}

		try {
			if (recognition) {
				try {
					recognition.abort();
				} catch {}
			}

			recognition = new SpeechRec();
			recognition.lang = voiceLang;
			recognition.continuous = false;
			recognition.interimResults = true;
			recognition.maxAlternatives = 1;

			let capturedVoiceText = '';
			let hasExecutedSearch = false;

			recognition.onstart = () => {
				isListening = true;
				micPermissionBlocked = false;
			};

			recognition.onresult = (event: any) => {
				let interimTranscript = '';
				let finalTranscript = '';

				for (let i = event.resultIndex; i < event.results.length; ++i) {
					const trans = event.results[i][0]?.transcript || '';
					if (event.results[i].isFinal) {
						finalTranscript += trans;
					} else {
						interimTranscript += trans;
					}
				}

				const resultText = (finalTranscript || interimTranscript).trim();
				if (resultText) {
					searchQuery = resultText;
					capturedVoiceText = resultText;
				}

				if (finalTranscript.trim() && !hasExecutedSearch) {
					hasExecutedSearch = true;
					isListening = false;
					const spokenText = finalTranscript.trim();
					searchQuery = spokenText;
					searchModal.searchQuery = spokenText;
					if (onSelectKeyword) onSelectKeyword(spokenText);
					toast.success(i18n.isBangla ? `"${spokenText}" শুনলাম! ফলাফল দেখানো হচ্ছে...` : `Heard "${spokenText}"! Showing results...`);
					runApiSearch(spokenText);
				}
			};

			recognition.onerror = async (event: any) => {
				isListening = false;
				const err = event?.error;
				console.warn('SpeechRecognition error:', err, event);

				// If we already received speech before error or ended, run search!
				if (capturedVoiceText.trim() && !hasExecutedSearch) {
					hasExecutedSearch = true;
					runApiSearch(capturedVoiceText.trim());
					toast.success(i18n.isBangla ? `"${capturedVoiceText.trim()}" দিয়ে সার্চ করা হচ্ছে...` : `Searching for "${capturedVoiceText.trim()}"...`);
					return;
				}

				if (err === 'not-allowed' || err === 'service-not-allowed') {
					micPermissionBlocked = true;
					toast.error(i18n.isBangla ? 'মাইক্রোফোন অনুমতি দেওয়া হয়নি! অ্যাড্রেস বারের (i) আইকন থেকে Allow করুন।' : 'Microphone permission denied! Allow it from the address bar.', { duration: 6000 });
				} else if (err === 'no-speech') {
					toast.info(i18n.isBangla ? `কোনো কথা শোনা যায়নি। মাইকে আবার চাপুন (${voiceLang === 'bn-BD' ? 'বাংলা' : 'English'})।` : `No speech detected. Tap the mic again (${voiceLang === 'bn-BD' ? 'Bangla' : 'English'}).`);
				} else if (err === 'audio-capture') {
					toast.error(i18n.isBangla ? 'কোনো কার্যকর মাইক্রোফোন পাওয়া যায়নি। মাইক্রোফোন অন করুন।' : 'No working microphone found. Please enable your mic.');
				} else if (err === 'network') {
					toast.error(i18n.isBangla ? 'স্পিচ সার্ভার সংযোগে সমস্যা। ইন্টারনেট সংযোগ চেক করুন।' : 'Speech server network error. Please check your connection.');
				} else if (err !== 'aborted') {
					toast.info(i18n.isBangla ? 'ভয়েস শুনতে পাইনি। আবার মাইকে চাপুন।' : 'Could not hear your voice. Please tap the mic again.');
				}
			};

			recognition.onend = () => {
				isListening = false;
				// If user spoke and speech recognition ended before final event was fired:
				if (capturedVoiceText.trim() && !hasExecutedSearch) {
					hasExecutedSearch = true;
					const spokenText = capturedVoiceText.trim();
					searchQuery = spokenText;
					searchModal.searchQuery = spokenText;
					if (onSelectKeyword) onSelectKeyword(spokenText);
					toast.success(i18n.isBangla ? `"${spokenText}" দিয়ে খুঁজছি...` : `Searching for "${spokenText}"...`);
					runApiSearch(spokenText);
				}
			};

			recognition.start();
			isListening = true;
		} catch (err: any) {
			console.error('Failed to start speech recognition:', err);
			isListening = false;
			toast.error(i18n.isBangla ? 'ভয়েস সার্চ চালু করতে সমস্যা হয়েছে।' : 'Failed to start voice search.');
		}
	}

	function stopVoice() {
		if (recognition) {
			try {
				recognition.stop();
			} catch {}
		}
		isListening = false;
	}

	// ── Image Search ──────────────────────────────────────────────────────────
	function triggerImageUpload() {
		imageFileInput?.click();
	}

	async function handleImageUpload(e: Event) {
		const file = (e.target as HTMLInputElement).files?.[0];
		if (!file) return;

		if (!file.type.startsWith('image/')) {
			toast.error(i18n.isBangla ? 'শুধু ছবির ফাইল দিন (JPG, PNG, WEBP)' : 'Please upload an image file (JPG, PNG, WEBP)');
			return;
		}

		isImageSearching = true;
		detectedFoods = [];
		imageSearchError = '';

		try {
			const formData = new FormData();
			formData.append('image', file);

			const res = await fetch('/api/v1/restaurants/search/image', {
				method: 'POST',
				body: formData
			});

			let data: any = null;
			try {
				data = await res.json();
			} catch {
				// Non-JSON response (e.g. 502 / 504 from gateway)
			}

			if (!res.ok || !data) {
				const raw = data?.message || data?.error || '';
				if (raw.includes('{') || raw.includes('API error') || res.status >= 500) {
					imageSearchError = i18n.isBangla
						? 'AI ইমেজ বিশ্লেষণ সাময়িকভাবে ব্যস্ত। অনুগ্রহ করে আবার চেষ্টা করুন।'
						: 'AI image analysis is temporarily busy. Please try again.';
				} else {
					imageSearchError = raw || (i18n.isBangla ? 'AI বিশ্লেষণ ব্যর্থ হয়েছে' : 'AI analysis failed');
				}
				toast.error(imageSearchError);
				return;
			}

			const result = data?.data;
			detectedFoods = result?.detected_foods ?? [];

			if (detectedFoods.length > 0) {
				const queryToUse = result?.query_used || detectedFoods[0];
				searchQuery = queryToUse;
				searchModal.searchQuery = queryToUse;
				if (onSelectKeyword) onSelectKeyword(queryToUse);

				if (Array.isArray(result?.products?.hits) && result.products.hits.length > 0) {
					apiProducts = result.products.hits;
				} else {
					runApiSearch(queryToUse);
				}

				if (Array.isArray(result?.merchants?.hits) && result.merchants.hits.length > 0) {
					apiMerchants = result.merchants.hits;
				}

				toast.success(
					i18n.isBangla
						? `AI ছবি শনাক্ত করেছে: ${detectedFoods.slice(0, 3).join(', ')}`
						: `AI detected: ${detectedFoods.slice(0, 3).join(', ')}`
				);
			} else {
				imageSearchError = i18n.isBangla ? 'ছবিতে কোনো খাবার শনাক্ত করা যায়নি' : 'No food items detected in the image';
				toast.error(imageSearchError);
			}
		} catch {
			imageSearchError = i18n.isBangla ? 'সংযোগ ব্যর্থ হয়েছে' : 'Connection failed';
			toast.error(imageSearchError);
		} finally {
			isImageSearching = false;
			if (imageFileInput) imageFileInput.value = '';
		}
	}

	// ── Shared helpers & Navigation ──────────────────────────────────────────
	function handleClose() {
		isOpen = false;
		if (recognition) recognition.abort();
	}

	function handleBrandClick(brand: (typeof featuredBrands)[0]) {
		handleClose();
		if (brand.href) {
			goto(brand.href);
		} else if (brand.slug) {
			goto(`/brand/${brand.slug}`);
		} else {
			goto(`/search?q=${encodeURIComponent(brand.name)}`);
		}
	}

	function handleSearchSubmit(customQuery?: string) {
		const q = (customQuery !== undefined ? customQuery : searchQuery).trim();
		if (!q) return;

		handleClose();

		// Check if query matches a known brand
		const qLower = q.toLowerCase();
		const matchedBrand = featuredBrands.find(
			(b) =>
				b.name.toLowerCase() === qLower ||
				b.slug.toLowerCase() === qLower ||
				(b.keywords && b.keywords.some((k) => k.toLowerCase() === qLower))
		);

		if (matchedBrand) {
			goto(matchedBrand.href);
		} else {
			goto(`/search?q=${encodeURIComponent(q)}`);
		}
	}

	function handleProductClick(product: any) {
		handleClose();
		if (product.merchant_id || product.restaurantId) {
			goto(`/restaurants/${product.merchant_id || product.restaurantId}`);
		} else {
			goto(`/search?q=${encodeURIComponent(product.name)}`);
		}
	}

	function handleSelectKeyword(kw: string) {
		searchQuery = kw;
		detectedFoods = [];
		if (onSelectKeyword) onSelectKeyword(kw);
	}

	function handleAddToCart(dish: DishItem) {
		const price = dish.discountPrice > 0 ? dish.discountPrice : dish.basePrice;
		const added = cart.addItem(
			dish.restaurantId,
			dish.restaurantName,
			{ id: dish.id, name: dish.name, price },
			1,
			[]
		);
		if (added) toast.success(i18n.isBangla ? `"${dish.name}" কার্টে যোগ করা হয়েছে!` : `Added "${dish.name}" to cart!`);
	}

	function getRestaurantName(r: RestaurantItem) {
		return r.business_name || r.name || '';
	}

	function getRestaurantRating(r: RestaurantItem) {
		return r.rating_avg ?? r.rating ?? 0;
	}

	function getRestaurantPrepTime(r: RestaurantItem) {
		return r.prep_time_avg ?? r.avg_prep_time ?? 0;
	}

	function handleKeyDown(e: KeyboardEvent) {
		if (e.key === 'Escape' && isOpen) handleClose();
	}

	$effect(() => {
		if (isOpen) {
			document.body.style.overflow = 'hidden';
			setTimeout(() => {
				if (searchModal.autoStartVoice) {
					searchModal.autoStartVoice = false;
					startVoice();
				} else if (searchModal.autoTriggerImage) {
					searchModal.autoTriggerImage = false;
					triggerImageUpload();
				} else {
					inputEl?.focus();
				}
			}, 120);
		} else {
			document.body.style.overflow = '';
		}
	});
</script>

<svelte:window onkeydown={handleKeyDown} />

<!-- Hidden file input for image search -->
<input
	bind:this={imageFileInput}
	type="file"
	accept="image/*"
	class="hidden"
	onchange={handleImageUpload}
/>

{#if isOpen}
	<!-- Backdrop -->
	<div
		class="fixed inset-0 bg-slate-900/50 backdrop-blur-xs z-50 transition-opacity animate-in fade-in duration-200"
		onclick={handleClose}
		role="button"
		tabindex="0"
		onkeydown={(e) => e.key === 'Escape' && handleClose()}
	></div>

	<!-- Modal -->
	<div
		class="public-main fixed inset-x-3 sm:inset-x-auto sm:left-1/2 sm:-translate-x-1/2 top-16 sm:top-20 w-auto sm:w-[600px] max-h-[80vh] bg-white dark:bg-[#081C15] rounded-3xl shadow-2xl z-50 flex flex-col overflow-hidden animate-in zoom-in-95 fade-in duration-200 border border-slate-200/90 dark:border-white/15 ring-1 ring-slate-900/10 dark:ring-[#00EB79]/10"
	>
		<!-- ── HEADER: Search input + Voice + Image + Close ── -->
		<div class="p-3 sm:p-3.5 bg-white dark:bg-slate-900 border-b border-slate-100 dark:border-slate-800 flex items-center gap-2 shrink-0">
			<!-- Search pill -->
			<div
				class="flex-1 relative flex items-center bg-slate-100/90 hover:bg-slate-100 dark:bg-slate-800/80 dark:hover:bg-slate-800 focus-within:bg-white dark:focus-within:bg-slate-800/90 focus-within:ring-2 focus-within:ring-[#00EB79]/30 rounded-2xl border border-slate-200/80 dark:border-slate-700 transition-all px-3 py-2"
			>
				<div
					class="w-6 h-6 rounded-lg bg-gradient-to-tr from-[#072B1F] to-[#0B3D2C] border border-[#00EB79]/20 text-white flex items-center justify-center shrink-0 shadow-2xs mr-2"
				>
					<Flame class="w-3.5 h-3.5" />
				</div>

				<input
					bind:this={inputEl}
					type="text"
					bind:value={searchQuery}
					onkeydown={(e) => {
						if (e.key === 'Enter') {
							e.preventDefault();
							handleSearchSubmit();
						}
					}}
					placeholder={i18n.isBangla ? 'খাবার, রেস্তোরাঁ বা গ্রোসারি খুঁজুন...' : 'Search food, restaurants, or groceries...'}
					class="w-full bg-transparent text-xs sm:text-sm text-slate-900 dark:text-white placeholder:text-slate-400 focus:outline-none"
				/>

				{#if isApiSearching}
					<Loader class="w-3.5 h-3.5 text-slate-400 animate-spin shrink-0 ml-1" />
				{:else if searchQuery}
					<button
						type="button"
						onclick={() => {
							searchQuery = '';
							detectedFoods = [];
							inputEl?.focus();
						}}
						aria-label="Clear query"
						class="w-5 h-5 rounded-full bg-slate-200 dark:bg-slate-700 hover:bg-slate-300 dark:hover:bg-slate-600 text-slate-600 dark:text-slate-300 flex items-center justify-center text-xs shrink-0 transition-colors ml-1 cursor-pointer"
					>
						<X class="w-3 h-3" />
					</button>

					<button
						type="button"
						onclick={() => handleSearchSubmit()}
						aria-label="Search"
						title={i18n.isBangla ? 'খুঁজুন (Enter)' : 'Search (Enter)'}
						class="w-7 h-7 rounded-xl bg-[#00EB79] hover:bg-[#00d66c] text-[#081C15] flex items-center justify-center text-xs shrink-0 transition-all ml-1 cursor-pointer shadow-xs"
					>
						<Search class="w-3.5 h-3.5" />
					</button>
				{/if}
			</div>

			<!-- Voice button -->
			{#if voiceSupported}
				<button
					type="button"
					onclick={isListening ? stopVoice : startVoice}
					title={isListening ? (i18n.isBangla ? 'থামান' : 'Stop') : (i18n.isBangla ? 'ভয়েসে বলুন (যেমন: কাচ্চি)' : 'Voice search (e.g. Biryani)')}
					aria-label="Voice search"
					class={[
						'w-9 h-9 rounded-2xl flex items-center justify-center transition-all shrink-0 cursor-pointer',
						isListening
							? 'bg-red-500 text-white animate-pulse shadow-lg shadow-red-200 dark:shadow-red-950'
							: 'bg-slate-100 dark:bg-slate-800 hover:bg-violet-100 dark:hover:bg-violet-900/40 text-slate-500 dark:text-slate-400 hover:text-[#00EB79] dark:hover:text-violet-300'
					].join(' ')}
				>
					{#if isListening}
						<MicOff class="w-4 h-4" />
					{:else}
						<Mic class="w-4 h-4" />
					{/if}
				</button>
			{/if}

			<!-- Image search button -->
			<button
				type="button"
				onclick={triggerImageUpload}
				disabled={isImageSearching}
				title={i18n.isBangla ? 'ছবি দিয়ে খাবার খুঁজুন' : 'Search food by photo'}
				aria-label="Image search"
				class={[
					'w-9 h-9 rounded-2xl flex items-center justify-center transition-all shrink-0 cursor-pointer',
					isImageSearching
						? 'bg-violet-100 dark:bg-violet-900/40 text-[#00EB79] dark:text-violet-300'
						: 'bg-slate-100 dark:bg-slate-800 hover:bg-violet-100 dark:hover:bg-violet-900/40 text-slate-500 dark:text-slate-400 hover:text-[#00EB79] dark:hover:text-violet-300'
				].join(' ')}
			>
				{#if isImageSearching}
					<Loader class="w-4 h-4 animate-spin text-[#00EB79] dark:text-violet-400" />
				{:else}
					<Camera class="w-4 h-4" />
				{/if}
			</button>

			<!-- Close button -->
			<button
				type="button"
				onclick={handleClose}
				aria-label="Close search"
				class="w-9 h-9 rounded-2xl bg-slate-100 dark:bg-slate-800 hover:bg-slate-200 dark:hover:bg-slate-700 text-slate-500 dark:text-slate-400 hover:text-slate-800 dark:hover:text-white flex items-center justify-center transition-colors shrink-0 cursor-pointer"
			>
				<X class="w-4 h-4" />
			</button>
		</div>

		<!-- ── Image searching indicator ── -->
		{#if isImageSearching}
			<div class="px-4 py-2.5 bg-violet-50 dark:bg-violet-950/40 border-b border-violet-100 dark:border-violet-900/50 flex items-center gap-2 shrink-0">
				<Loader class="w-4 h-4 text-[#00EB79] dark:text-violet-400 animate-spin shrink-0" />
				<span class="text-xs text-[#00EB79] dark:text-violet-300 font-bold">
					{i18n.isBangla ? 'AI ছবি বিশ্লেষণ করছে... খাবার শনাক্ত করা হচ্ছে...' : 'AI is analyzing the image... detecting dishes...'}
				</span>
			</div>
		{/if}

		<!-- ── AI-detected foods label ── -->
		{#if detectedFoods.length > 0}
			<div class="px-4 py-2 bg-violet-50 border-b border-violet-100 flex items-center gap-2 shrink-0">
				<Sparkles class="w-3.5 h-3.5 text-[#00EB79] shrink-0" />
				<span class="text-xs text-[#00EB79] font-semibold">{i18n.isBangla ? 'AI ধরেছে:' : 'AI detected:'}</span>
				<div class="flex flex-wrap gap-1">
					{#each detectedFoods as food}
						<span class="text-[11px] bg-[#00EB79]/10 text-[#00EB79] font-bold px-2 py-0.5 rounded-full">
							{food}
						</span>
					{/each}
				</div>
			</div>
		{/if}

		<!-- ── Voice listening indicator ── -->
		{#if isListening}
			<div class="px-4 py-2.5 bg-red-50 dark:bg-red-950/40 border-b border-red-100 dark:border-red-900/50 flex items-center justify-between gap-2 shrink-0">
				<div class="flex items-center gap-2">
					<div class="w-2.5 h-2.5 rounded-full bg-red-500 animate-ping"></div>
					<span class="text-xs text-red-600 dark:text-red-400 font-bold">
						{voiceLang === 'bn-BD' ? 'শুনছি... বাংলায় বলুন' : 'Listening... Speak in English'}
					</span>
				</div>
				<div class="flex items-center gap-1.5">
					<button
						type="button"
						onclick={toggleVoiceLang}
						class="px-2.5 py-1 rounded-lg bg-white dark:bg-slate-800 text-[11px] font-bold border border-red-200 dark:border-red-800 text-slate-700 dark:text-slate-200 hover:bg-red-100 dark:hover:bg-red-900/40 transition-colors cursor-pointer shadow-2xs"
						title={i18n.isBangla ? 'ভাষা পরিবর্তন করতে ক্লিক করুন' : 'Click to switch language'}
					>
						{voiceLang === 'bn-BD' ? '🗣️ বাংলা' : '🗣️ English'}
					</button>
					<button
						type="button"
						onclick={stopVoice}
						class="px-2.5 py-1 rounded-lg bg-red-600 hover:bg-red-700 text-white text-[11px] font-bold transition-colors cursor-pointer shadow-2xs"
					>
						{i18n.isBangla ? 'থামান' : 'Stop'}
					</button>
				</div>
			</div>
		{/if}

		<!-- ── Mic Blocked Helper Banner ── -->
		{#if micPermissionBlocked}
			<div class="px-4 py-3 bg-amber-50 dark:bg-amber-950/40 border-b border-amber-200 dark:border-amber-800 text-xs text-amber-900 dark:text-amber-200 flex items-start justify-between gap-2.5 shrink-0">
				<div class="flex items-start gap-2.5">
					<span class="text-base leading-none shrink-0 mt-0.5">🔒</span>
					<div class="space-y-1.5">
						<p class="font-bold text-amber-900 dark:text-amber-100">
							{i18n.isBangla ? 'মাইক্রোফোন অনুমতি প্রয়োজন:' : 'Microphone permission required:'}
						</p>
						<ol class="list-decimal list-inside text-[11px] text-amber-800 dark:text-amber-300 space-y-0.5">
							{#if i18n.isBangla}
								<li>অ্যাড্রেস বারের শুরুতে থাকা <b>(i)</b> বা তালার আইকন থেকে <b>Microphone: Allow</b> করুন</li>
								<li>অথবা নিচের বাটনে ক্লিক করে ব্রাউজারকে সরাসরি অনুমতি দিন</li>
							{:else}
								<li>Click the <b>(i)</b> or lock icon in the address bar and set <b>Microphone: Allow</b></li>
								<li>Or click the button below to grant permission directly</li>
							{/if}
						</ol>
						<button
							type="button"
							onclick={startVoice}
							class="inline-flex items-center gap-1.5 px-3 py-1 rounded-lg bg-violet-600 hover:bg-violet-700 text-white font-bold text-xs shadow-xs transition-colors cursor-pointer"
						>
							<Mic class="w-3.5 h-3.5" />
							<span>{i18n.isBangla ? 'মাইক্রোফোন চালু করুন (Allow)' : 'Allow Microphone'}</span>
						</button>
					</div>
				</div>
				<button
					type="button"
					onclick={() => (micPermissionBlocked = false)}
					class="text-amber-600 hover:text-amber-900 font-bold text-xs p-1 cursor-pointer"
					aria-label="Close message"
				>
					✕
				</button>
			</div>
		{/if}

		<!-- ── BODY ── -->
		<div class="flex-1 overflow-y-auto overscroll-contain divide-y divide-slate-100 dark:divide-slate-800">
			<!-- Brand carousel (always visible) -->
			<div class="p-4 bg-slate-50/50 dark:bg-slate-800/40">
				<div class="text-[11px] font-bold text-slate-400 dark:text-slate-500 uppercase tracking-wider mb-2.5 flex items-center gap-1.5">
					<Sparkles class="w-3.5 h-3.5 text-[#00EB79]" />
					<span>{i18n.isBangla ? 'জনপ্রিয় ব্র্যান্ড ও রেস্তোরাঁ' : 'Popular Brands & Restaurants'}</span>
				</div>
				<div class="flex items-center gap-3 overflow-x-auto pb-1 scrollbar-none">
					{#each featuredBrands as brand (brand.id)}
						<button
							type="button"
							onclick={() => handleBrandClick(brand)}
							class="flex flex-col items-center gap-1.5 shrink-0 group focus:outline-none cursor-pointer"
						>
							<div class="w-14 h-14 sm:w-16 sm:h-16 rounded-full p-0.5 border-2 border-violet-100 dark:border-slate-700 group-hover:border-[#00EB79] transition-all overflow-hidden bg-white dark:bg-slate-800 shadow-2xs">
								<img
									src={brand.logoUrl}
									alt={brand.name}
									class="w-full h-full object-cover rounded-full group-hover:scale-105 transition-transform"
								/>
							</div>
							<span class="text-[11px] font-bold text-slate-700 dark:text-slate-300 group-hover:text-[#00EB79] dark:group-hover:text-emerald-400 transition-colors truncate max-w-[68px] text-center">
								{brand.name}
							</span>
						</button>
					{/each}
				</div>
			</div>

			{#if searchQuery.trim()}
				<!-- ── API Restaurants (Meilisearch) ── -->
				{#if apiMerchants.length > 0}
					<div class="p-4 space-y-3">
						<div class="text-xs font-bold text-slate-500 dark:text-slate-400 uppercase tracking-wider flex items-center gap-1.5">
							<Store class="w-4 h-4 text-[#00EB79]" />
							<span>{i18n.isBangla ? 'রেস্তোরাঁ' : 'Restaurants'} ({apiMerchants.length})</span>
						</div>
						<div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
							{#each apiMerchants.slice(0, 4) as r}
								<a
									href="/restaurants/{r.slug || r.id}"
									onclick={handleClose}
									class="p-2.5 rounded-2xl bg-white dark:bg-slate-800/80 border border-slate-200/80 dark:border-slate-700 hover:border-[#00EB79]/40 hover:shadow-xs transition-all flex items-center gap-3 group"
								>
									<div class="w-12 h-12 rounded-xl bg-violet-50 dark:bg-slate-700 overflow-hidden shrink-0">
										<img
											src={r.banner_url || 'https://images.unsplash.com/photo-1555396273-367ea4eb4db5?w=120&auto=format&fit=crop&q=80'}
											alt={r.business_name || ''}
											class="w-full h-full object-cover group-hover:scale-105 transition-transform"
										/>
									</div>
									<div class="min-w-0 flex-1">
										<h4 class="text-xs font-bold text-slate-900 dark:text-white truncate group-hover:text-[#00EB79] dark:group-hover:text-violet-400 transition-colors">
											{r.business_name || ''}
										</h4>
										{#if r.rating_avg}
											<div class="flex items-center gap-1 text-[10px] text-amber-600 dark:text-amber-400 font-bold mt-0.5">
												<Star class="w-3 h-3 fill-amber-500 text-amber-500" />
												{r.rating_avg.toFixed(1)}
											</div>
										{/if}
									</div>
								</a>
							{/each}
						</div>
					</div>
				{/if}

				<!-- ── Local filtered restaurants (from props, while API loads) ── -->
				{#if filteredRestaurants.length > 0 && apiMerchants.length === 0}
					<div class="p-4 space-y-3">
						<div class="text-xs font-bold text-slate-500 dark:text-slate-400 uppercase tracking-wider flex items-center gap-1.5">
							<Store class="w-4 h-4 text-[#00EB79]" />
							<span>{i18n.isBangla ? 'রেস্তোরাঁ' : 'Restaurants'} ({filteredRestaurants.length})</span>
						</div>
						<div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
							{#each filteredRestaurants.slice(0, 4) as r}
								<a
									href="/restaurants/{r.slug || r.id}"
									onclick={handleClose}
									class="p-2.5 rounded-2xl bg-white dark:bg-slate-800/80 border border-slate-200/80 dark:border-slate-700 hover:border-[#00EB79]/40 hover:shadow-xs transition-all flex items-center gap-3 group"
								>
									<div class="w-12 h-12 rounded-xl bg-violet-50 dark:bg-slate-700 overflow-hidden shrink-0">
										<img
											src={r.banner_url || 'https://images.unsplash.com/photo-1555396273-367ea4eb4db5?w=120&auto=format&fit=crop&q=80'}
											alt={getRestaurantName(r)}
											class="w-full h-full object-cover group-hover:scale-105 transition-transform"
										/>
									</div>
									<div class="min-w-0 flex-1">
										<h4 class="text-xs font-bold text-slate-900 dark:text-white truncate group-hover:text-[#00EB79] dark:group-hover:text-violet-400 transition-colors">
											{getRestaurantName(r)}
										</h4>
										<div class="flex items-center gap-2 text-[10px] text-slate-500 dark:text-slate-400 mt-0.5">
											{#if getRestaurantRating(r)}
												<span class="flex items-center text-amber-600 dark:text-amber-400 font-bold">
													<Star class="w-3 h-3 fill-amber-500 text-amber-500 mr-0.5" />
													{getRestaurantRating(r).toFixed(1)}
												</span>
												<span>•</span>
											{/if}
											{#if getRestaurantPrepTime(r)}
												<span>{getRestaurantPrepTime(r)} {i18n.isBangla ? 'মিনিট' : 'min'}</span>
											{/if}
										</div>
									</div>
								</a>
							{/each}
						</div>
					</div>
				{/if}

				<!-- ── API Products (Meilisearch) ── -->
				{#if apiProducts.length > 0}
					<div class="p-4 space-y-3">
						<div class="text-xs font-bold text-slate-500 uppercase tracking-wider flex items-center gap-1.5">
							<Sparkles class="w-4 h-4 text-emerald-600" />
							<span>
								{detectedFoods.length > 0
									? (i18n.isBangla ? 'AI-পাওয়া আইটেমস' : 'AI-Detected Items')
									: (i18n.isBangla ? 'খাবার আইটেমস' : 'Menu Items')}
								({apiProducts.length})
							</span>
						</div>
						<div class="divide-y divide-slate-100 dark:divide-slate-800">
							{#each apiProducts.slice(0, 10) as product}
								<div class="py-3 flex items-center justify-between gap-3 group">
									<button
										type="button"
										onclick={() => handleProductClick(product)}
										class="flex items-center gap-3 min-w-0 flex-1 text-left cursor-pointer group-hover:opacity-90 transition-opacity"
									>
										<div class="w-12 h-12 rounded-xl bg-slate-100 dark:bg-slate-800 overflow-hidden shrink-0 border border-slate-200/60 dark:border-slate-700 flex items-center justify-center text-xl">
											{#if product.image_urls && product.image_urls.length > 0}
												<img src={product.image_urls[0]} alt={product.name} class="w-full h-full object-cover group-hover:scale-105 transition-transform" />
											{:else}
												🍽️
											{/if}
										</div>
										<div class="min-w-0">
											<h4 class="text-xs font-bold text-slate-900 dark:text-white truncate group-hover:text-[#00EB79] dark:group-hover:text-emerald-400 transition-colors">
												{product.name}
											</h4>
											{#if product.description}
												<div class="text-[11px] text-slate-400 truncate">{product.description}</div>
											{/if}
											<div class="text-xs font-black text-slate-900 dark:text-white mt-0.5">
												৳{Math.round(product.price / 100).toLocaleString()}
											</div>
										</div>
									</button>
									<button
										type="button"
										onclick={(e) => {
											e.stopPropagation();
											handleAddToCart({
												id: product.id,
												restaurantId: product.merchant_id || '',
												restaurantName: i18n.isBangla ? 'রেস্তোরাঁ' : 'Restaurant',
												name: product.name,
												basePrice: Math.round(product.price / 100),
												discountPrice: 0,
												imageUrl: product.image_urls?.[0]
											});
										}}
										class="w-8 h-8 rounded-full bg-[#00EB79]/10 dark:bg-emerald-950/60 hover:bg-[#00EB79] text-[#00EB79] dark:text-emerald-300 hover:text-[#04110D] flex items-center justify-center transition-all shrink-0 cursor-pointer shadow-2xs"
										aria-label="Add to cart"
										title={i18n.isBangla ? 'কার্টে যোগ করুন' : 'Add to cart'}
									>
										<Plus class="w-4 h-4" />
									</button>
								</div>
							{/each}
						</div>
					</div>
				{/if}

				<!-- ── Local dish filter (from props) ── -->
				{#if filteredDishes.length > 0}
					<div class="p-4 space-y-3">
						<div class="text-xs font-bold text-slate-500 uppercase tracking-wider flex items-center gap-1.5">
							<Sparkles class="w-4 h-4 text-emerald-600" />
							<span>{i18n.isBangla ? 'খাবার' : 'Dishes'} ({filteredDishes.length})</span>
						</div>
						<div class="divide-y divide-slate-100 dark:divide-slate-800">
							{#each filteredDishes.slice(0, 8) as dish}
								<div class="py-3 flex items-center justify-between gap-3 group">
									<button
										type="button"
										onclick={() => handleProductClick(dish)}
										class="flex items-center gap-3 min-w-0 flex-1 text-left cursor-pointer group-hover:opacity-90 transition-opacity"
									>
										<div class="w-12 h-12 rounded-xl bg-slate-100 overflow-hidden shrink-0 border border-slate-200/60">
											<img
												src={dish.imageUrl ||
													'https://images.unsplash.com/photo-1546069901-ba9599a7e63c?w=120&auto=format&fit=crop&q=80'}
												alt={dish.name}
												class="w-full h-full object-cover group-hover:scale-105 transition-transform"
											/>
										</div>
										<div class="min-w-0">
											<h4 class="text-xs font-bold text-slate-900 truncate group-hover:text-[#00EB79] transition-colors">{dish.name}</h4>
											<div class="text-[11px] text-slate-400 truncate">{dish.restaurantName}</div>
											<div class="text-xs font-black text-slate-900 mt-0.5">
												৳{(dish.discountPrice > 0 ? dish.discountPrice : dish.basePrice).toLocaleString()}
												{#if dish.discountPrice > 0}
													<span class="text-[10px] text-slate-400 line-through font-normal ml-1">
														৳{dish.basePrice.toLocaleString()}
													</span>
												{/if}
											</div>
										</div>
									</button>
									<button
										type="button"
										onclick={(e) => {
											e.stopPropagation();
											handleAddToCart(dish);
										}}
										class="w-8 h-8 rounded-full bg-[#00EB79]/10 hover:bg-[#00EB79] text-[#00EB79] hover:text-[#04110D] flex items-center justify-center transition-all shrink-0 cursor-pointer"
										aria-label="Add to cart"
									>
										<Plus class="w-4 h-4" />
									</button>
								</div>
							{/each}
						</div>
					</div>
				{/if}

				{#if hasResults}
					<!-- ── View all results banner ── -->
					<div class="p-3 bg-slate-50 dark:bg-slate-800/60 border-t border-slate-100 dark:border-slate-800 flex items-center justify-between gap-3">
						<span class="text-xs text-slate-500 dark:text-slate-400 truncate">
							{i18n.isBangla ? `"${searchQuery}" এর সম্পূর্ণ মেনু ও ফলাফল` : `View full menu & results for "${searchQuery}"`}
						</span>
						<button
							type="button"
							onclick={() => handleSearchSubmit()}
							class="py-1.5 px-3 rounded-xl bg-[#00EB79] hover:bg-[#00d66c] text-[#081C15] font-black text-xs flex items-center gap-1.5 shrink-0 transition-all cursor-pointer shadow-xs"
						>
							<span>{i18n.isBangla ? 'সব ফলাফল দেখুন' : 'View All'}</span>
							<ArrowRight class="w-3.5 h-3.5" />
						</button>
					</div>
				{/if}

				<!-- ── Smart Fallback: No results ── -->
				{#if showNoResults}
					<div class="p-6 space-y-4">
						<div class="text-center space-y-2">
							<div class="w-14 h-14 rounded-2xl bg-slate-100 dark:bg-slate-800 text-slate-400 flex items-center justify-center mx-auto text-2xl">
								🔍
							</div>
							<h3 class="text-sm font-bold text-slate-800 dark:text-white">
								{i18n.isBangla ? `"${searchQuery}" এর জন্য কিছু পাওয়া যায়নি` : `No results found for "${searchQuery}"`}
							</h3>
							<p class="text-xs text-slate-400">
								{i18n.isBangla ? 'হয়তো এটি আপনার এলাকায় সরাসরি নেই। সম্পূর্ণ সার্চ পেজে দেখতে নিচের বাটনে ক্লিক করুন:' : 'It may not be available in your area. View all matches on the Search page:'}
							</p>

							<!-- Direct navigation button to Search page -->
							<div class="pt-2">
								<button
									type="button"
									onclick={() => handleSearchSubmit()}
									class="w-full py-2.5 px-4 rounded-xl bg-[#00EB79] hover:bg-[#00d66c] text-[#081C15] font-black text-xs sm:text-sm flex items-center justify-center gap-2 shadow-md shadow-[#00EB79]/20 transition-all cursor-pointer"
								>
									<Search class="w-4 h-4" />
									<span>{i18n.isBangla ? `"${searchQuery}" এর সম্পূর্ণ সার্চ পেজে যান` : `View all results for "${searchQuery}"`}</span>
									<ArrowRight class="w-4 h-4" />
								</button>
							</div>
						</div>

						<!-- Fallback category chips -->
						<div>
							<div class="text-[11px] font-bold text-slate-500 uppercase tracking-wider mb-2">
								{i18n.isBangla ? 'আপনার পছন্দ হতে পারে' : 'You might like'}
							</div>
							<div class="flex flex-wrap gap-2">
								{#each fallbackCategories as cat}
									<button
										type="button"
										onclick={() => {
											handleClose();
											goto(`/category/${cat.query}`);
										}}
										class="flex items-center gap-1.5 px-3 py-1.5 rounded-full bg-slate-100 dark:bg-slate-800 hover:bg-[#00EB79]/10 hover:text-[#00EB79] text-slate-700 dark:text-slate-300 text-xs font-semibold transition-colors cursor-pointer"
									>
										<span>{cat.icon}</span>
										<span>{cat.label}</span>
									</button>
								{/each}
							</div>
						</div>

						<!-- Tip for image/voice -->
						<div class="bg-violet-50 rounded-2xl p-3 flex items-start gap-2.5">
							<Sparkles class="w-4 h-4 text-[#00EB79] mt-0.5 shrink-0" />
							<div class="text-xs text-slate-600">
								{#if i18n.isBangla}
									<span class="font-bold text-[#00EB79]">AI টিপস:</span>
									খাবারের ছবি তুলে
									<button type="button" onclick={triggerImageUpload} class="font-bold text-[#00EB79] underline underline-offset-2">
										ক্যামেরা আইকনে
									</button>
									দিন অথবা মাইক চেপে মুখে বলুন — AI খুঁজে দেবে!
								{:else}
									<span class="font-bold text-[#00EB79]">AI Tip:</span>
									Tap the
									<button type="button" onclick={triggerImageUpload} class="font-bold text-[#00EB79] underline underline-offset-2">
										camera icon
									</button>
									to upload a dish photo or use the mic to search by voice!
								{/if}
							</div>
						</div>
					</div>
				{/if}
			{:else}
				<!-- ── Default: Trending Searches ── -->
				<div class="p-4 space-y-2.5">
					<div class="text-xs font-bold text-slate-900 dark:text-white tracking-tight flex items-center gap-1.5 pb-1">
						<TrendingUp class="w-4 h-4 text-rose-500" />
						<span>{i18n.isBangla ? 'জনপ্রিয় অনুসন্ধান' : 'Trending Searches'}</span>
					</div>
					<div class="divide-y divide-slate-100 dark:divide-slate-800">
						{#each trendingSearches as item}
							<button
								type="button"
								onclick={() => {
									handleClose();
									goto(`/search?q=${encodeURIComponent(item.query)}`);
								}}
								class="w-full py-3 flex items-center justify-between text-left hover:bg-slate-50/80 dark:hover:bg-slate-800/50 px-2 rounded-xl transition-colors group cursor-pointer"
							>
								<div class="flex items-center gap-3">
									<span class="text-xl shrink-0 group-hover:scale-110 transition-transform">
										{item.icon}
									</span>
									<div>
										<div class="text-xs sm:text-sm font-bold text-slate-800 dark:text-white group-hover:text-[#00EB79] transition-colors">
											{item.name}
										</div>
										<div class="text-[10px] text-slate-400">{item.category}</div>
									</div>
								</div>
								<span class="text-[11px] font-semibold text-slate-400 group-hover:text-[#00EB79] transition-colors">
									{item.count}
								</span>
							</button>
						{/each}
					</div>
				</div>

				<!-- AI features hint (shown on initial state) -->
				<div class="p-4 bg-gradient-to-r from-violet-50 to-indigo-50 dark:from-emerald-950/40 dark:to-teal-950/40 mx-3 mb-3 rounded-2xl border border-violet-100 dark:border-emerald-900/40">
					<div class="text-xs font-bold text-[#00EB79] mb-2 flex items-center gap-1.5">
						<Sparkles class="w-3.5 h-3.5" />
						{i18n.isBangla ? 'AI দিয়ে খুঁজুন' : 'Search with AI'}
					</div>
					<div class="grid grid-cols-2 gap-2">
						<button
							type="button"
							onclick={isListening ? stopVoice : startVoice}
							class="flex items-center gap-2 p-2.5 bg-white dark:bg-slate-900 rounded-xl border border-violet-200 dark:border-slate-700 hover:border-[#00EB79] hover:shadow-sm transition-all group"
						>
							<div class="w-7 h-7 rounded-lg bg-[#00EB79]/10 text-[#00EB79] flex items-center justify-center shrink-0">
								<Mic class="w-3.5 h-3.5" />
							</div>
							<div class="text-left">
								<div class="text-[11px] font-bold text-slate-800 dark:text-white">{i18n.isBangla ? 'ভয়েসে বলুন' : 'Voice Search'}</div>
								<div class="text-[10px] text-slate-400">{i18n.isBangla ? 'বাংলায় বলুন' : 'Speak naturally'}</div>
							</div>
						</button>
						<button
							type="button"
							onclick={triggerImageUpload}
							class="flex items-center gap-2 p-2.5 bg-white dark:bg-slate-900 rounded-xl border border-violet-200 dark:border-slate-700 hover:border-[#00EB79] hover:shadow-sm transition-all group"
						>
							<div class="w-7 h-7 rounded-lg bg-[#00EB79]/10 text-[#00EB79] flex items-center justify-center shrink-0">
								<Camera class="w-3.5 h-3.5" />
							</div>
							<div class="text-left">
								<div class="text-[11px] font-bold text-slate-800 dark:text-white">{i18n.isBangla ? 'ছবি দিয়ে খুঁজুন' : 'Photo Search'}</div>
								<div class="text-[10px] text-slate-400">{i18n.isBangla ? 'AI চিনবে' : 'AI recognition'}</div>
							</div>
						</button>
					</div>
				</div>
			{/if}
		</div>

		<!-- ── FOOTER ── -->
		<div class="p-3 bg-slate-50 dark:bg-slate-900 border-t border-slate-100 dark:border-slate-800 flex items-center justify-between text-[11px] text-slate-500 shrink-0">
			<span>{i18n.isBangla ? '২৫-৩৫ মিনিটে দ্রুততম ডেলিভারি' : 'Fast delivery in 25–35 mins'}</span>
			<button type="button" onclick={handleClose} class="font-bold text-[#00EB79] hover:underline">
				{i18n.isBangla ? 'বন্ধ করুন' : 'Close'}
			</button>
		</div>
	</div>
{/if}
