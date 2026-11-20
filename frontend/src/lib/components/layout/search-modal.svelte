<script lang="ts">
	import { onMount, onDestroy } from "svelte";
	import { Search } from "lucide-svelte";
	import { goto } from "$app/navigation";
	import { cart } from "$lib/stores/cart.svelte";
	import { toast } from "svelte-sonner";
	import { voiceAI } from "$lib/stores/voice-ai.svelte";
	import { searchModal } from "$lib/stores/search-modal.svelte";
	import { userLocation } from "$lib/stores/location.svelte";
	import { trackBehavior } from "$lib/utils/personalization";
	import { i18n } from "$lib/i18n/index.svelte.js";
	import type { RestaurantItem, DishItem, ApiProductHit, ApiMerchantHit } from "./search/types";
	import { featuredBrands } from "./search/featured-brands";
	import SearchHeader from "./search/SearchHeader.svelte";
	import SearchStatusBanners from "./search/SearchStatusBanners.svelte";
	import BrandCarousel from "./search/BrandCarousel.svelte";
	import SearchTopNavButton from "./search/SearchTopNavButton.svelte";
	import MatchedBrands from "./search/MatchedBrands.svelte";
	import RestaurantResults from "./search/RestaurantResults.svelte";
	import DishResults from "./search/DishResults.svelte";
	import ViewAllBanner from "./search/ViewAllBanner.svelte";
	import NoResultsFallback from "./search/NoResultsFallback.svelte";
	import DefaultTrending from "./search/DefaultTrending.svelte";
	import AiFeaturesHint from "./search/AiFeaturesHint.svelte";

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
	const filteredBrands = $derived.by(() => {
		if (!searchQuery.trim()) return [];
		const q = searchQuery.toLowerCase().trim();
		const qNoApos = q.replace(/['’]/g, '');
		return featuredBrands.filter((b) => {
			const bName = b.name.toLowerCase();
			const bNameNoApos = bName.replace(/['’]/g, '');
			const bSlug = b.slug.toLowerCase();
			return (
				bName.includes(q) ||
				bNameNoApos.includes(qNoApos) ||
				bSlug.includes(q) ||
				(b.keywords && b.keywords.some((k) => k.toLowerCase().includes(q) || q.includes(k.toLowerCase())))
			);
		});
	});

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
		filteredBrands.length > 0 ||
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

	function handleRestaurantClick(r: any) {
		handleClose();
		const target = r.slug || r.id;
		goto(`/restaurants/${target}`);
	}

	function handleSearchSubmit(customQuery?: string) {
		const q = (customQuery !== undefined ? customQuery : searchQuery).trim();
		if (!q) return;

		handleClose();

		// Check if query matches a known brand
		const qClean = q.toLowerCase().replace(/['’]/g, '');
		const matchedBrand = featuredBrands.find((b) => {
			const bNameClean = b.name.toLowerCase().replace(/['’]/g, '');
			const bSlugClean = b.slug.toLowerCase().replace(/['’]/g, '');
			return (
				bNameClean === qClean ||
				bSlugClean === qClean ||
				bNameClean.includes(qClean) ||
				qClean.includes(bNameClean) ||
				(b.keywords &&
					b.keywords.some((k) => {
						const kClean = k.toLowerCase().replace(/['’]/g, '');
						return kClean === qClean || kClean.includes(qClean) || qClean.includes(kClean);
					}))
			);
		});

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
		handleSearchSubmit(kw);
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
		<SearchHeader bind:detectedFoods {handleClose} {handleSearchSubmit} bind:inputEl {isApiSearching} {isImageSearching} {isListening} {restaurants} bind:searchQuery {startVoice} {stopVoice} {triggerImageUpload} {voiceSupported} />
		<SearchStatusBanners {detectedFoods} {dishes} {isImageSearching} {isListening} bind:micPermissionBlocked {startVoice} {stopVoice} {toggleVoiceLang} {voiceLang} />

		<!-- ── BODY ── -->
		<div class="flex-1 overflow-y-auto overscroll-contain divide-y divide-slate-100 dark:divide-slate-800">
			<BrandCarousel {handleBrandClick} />

			{#if searchQuery.trim()}
				<SearchTopNavButton {handleSearchSubmit} {searchQuery} />

				<MatchedBrands {filteredBrands} {handleBrandClick} />

				<RestaurantResults {apiMerchants} {filteredRestaurants} {getRestaurantName} {getRestaurantPrepTime} {getRestaurantRating} {handleRestaurantClick} />

				<DishResults {apiProducts} {detectedFoods} {filteredDishes} {handleAddToCart} {handleProductClick} />

				<ViewAllBanner {handleSearchSubmit} {hasResults} {searchQuery} />

				<NoResultsFallback {fallbackCategories} {handleClose} {handleSearchSubmit} {searchQuery} {showNoResults} {triggerImageUpload} />
			{:else}
				<DefaultTrending {handleClose} {trendingSearches} />

				<AiFeaturesHint {isListening} {recognition} {startVoice} {stopVoice} {triggerImageUpload} />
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
