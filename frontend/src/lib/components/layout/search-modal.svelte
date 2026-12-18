<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
	import { onMount, onDestroy } from "svelte";
	import { Search, Sparkles } from "lucide-svelte";
	import { goto } from "$app/navigation";
	import { cart } from "$lib/stores/cart.svelte";
	import { isFoodVertical } from "$lib/utils/food-vertical";
	import { toast } from "svelte-sonner";
	import { voiceAI } from "$lib/stores/voice-ai.svelte";
	import CameraOrFilePicker from "$lib/components/shared/CameraOrFilePicker.svelte";
	import { startSpeech, isSpeechSupported, needsAppUpdateForSpeech, speechErrorMessage, type SpeechSession } from "$lib/utils/speech";
	import { searchModal } from "$lib/stores/search-modal.svelte";
	import { userLocation } from "$lib/stores/location.svelte";
	import { trackBehavior } from "$lib/utils/personalization";
	import { i18n } from "$lib/i18n/index.svelte.js";
	import type { RestaurantItem, DishItem, ApiProductHit, ApiMerchantHit, TrendingDish, PopularMerchant } from "./search/types";
	import SearchHeader from "./search/SearchHeader.svelte";
	import SearchStatusBanners from "./search/SearchStatusBanners.svelte";
	import BrandCarousel from "./search/BrandCarousel.svelte";
	import SearchTopNavButton from "./search/SearchTopNavButton.svelte";
	import RestaurantResults from "./search/RestaurantResults.svelte";
	import DishResults from "./search/DishResults.svelte";
	import ViewAllBanner from "./search/ViewAllBanner.svelte";
	import NoResultsFallback from "./search/NoResultsFallback.svelte";
	import CustomerSourcingCards from "$lib/components/sourcing/CustomerSourcingCards.svelte";
	import DefaultTrending from "./search/DefaultTrending.svelte";
	import AiFeaturesHint from "./search/AiFeaturesHint.svelte";
	import { resizeImageFile } from "$lib/utils/image-resize";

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
	let cameraPickerOpen = $state(false);

	// Voice search state
	let isListening = $state(false);
	let isTranscribingVoice = $state(false);
	let voiceAudioLevel = $state(0);
	let micSilentWarning = $state(false);
	let voiceSupported = $state(false);
	let voiceLang = $state<'bn-BD' | 'en-US'>('en-US');
	let voiceLangManual = false;
	let micPermissionBlocked = $state(false);
	let recognition: SpeechSession | null = null;
	let silenceCheckTimer: ReturnType<typeof setTimeout> | null = null;
	let maxObservedLevel = 0;

	// Image search state
	let isImageSearching = $state(false);
	let detectedFoods = $state<string[]>([]);
	let imageSearchError = $state('');
	let imagePreviewUrl = $state<string | null>(null);
	let isDraggingImage = $state(false);
	let dragDepth = 0;

	// API search state (debounced backend search)
	let apiProducts = $state<ApiProductHit[]>([]);
	let apiMerchants = $state<ApiMerchantHit[]>([]);
	let isApiSearching = $state(false);
	let searchDebounceTimer: ReturnType<typeof setTimeout> | null = null;
	let skipNextDebounce = false;

	// Real "trending" data: most-ordered dishes and stores near the customer (no hardcoded lists).
	let trendingDishes = $state<TrendingDish[]>([]);
	let popularMerchants = $state<PopularMerchant[]>([]);
	let trendingDays = $state(30);
	let trendingLoading = $state(false);
	let trendingError = $state('');
	let trendingKey = '';

	async function loadTrending(force = false) {
		const key = `${userLocation.lat.toFixed(3)},${userLocation.lng.toFixed(3)}`;
		if (!force && key === trendingKey && !trendingError) return;
		trendingKey = key;
		trendingLoading = true;
		trendingError = '';
		try {
			const res = await fetch(
				`/api/v1/restaurants/search/trending?lat=${userLocation.lat}&lng=${userLocation.lng}&limit=8`
			);
			const data = await res.json().catch(() => null);
			if (!res.ok || !data?.success) {
				throw new Error(data?.message || `HTTP ${res.status}`);
			}
			trendingDishes = Array.isArray(data.data?.dishes) ? data.data.dishes : [];
			popularMerchants = Array.isArray(data.data?.merchants) ? data.data.merchants : [];
			trendingDays = data.data?.days || 30;
		} catch (err) {
			console.warn('Trending load failed', err);
			trendingDishes = [];
			popularMerchants = [];
			trendingError = t('could_not_load_trending_data_check_the_server_or_y');
		} finally {
			trendingLoading = false;
		}
	}

	// Suggestions shown when a search finds nothing: real dish names ordered nearby.
	const fallbackCategories = $derived(
		trendingDishes.slice(0, 6).map((d) => ({
			label: i18n.isBangla && d.name_bn ? d.name_bn : d.name,
			query: d.name,
		}))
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

	let sourcingLoading = $state(false);
	let sourcingCount = $state(0);

	const hasResults = $derived(
		filteredRestaurants.length > 0 ||
			filteredDishes.length > 0 ||
			apiProducts.length > 0 ||
			apiMerchants.length > 0
	);

	const shouldMountSourcing = $derived(
		searchQuery.trim().length >= 2 && !hasResults && !isApiSearching && !isImageSearching
	);

	const showNoResults = $derived(
		searchQuery.trim().length > 0 && !hasResults && !isApiSearching && !isImageSearching && !sourcingLoading && sourcingCount === 0
	);

	onMount(() => {
		// In the APK the native plugin is used; show the mic there too so an outdated
		// APK can tell the customer to update instead of hiding the button.
		voiceSupported = isSpeechSupported() || needsAppUpdateForSpeech();
		// Listen in the language the app is shown in, so Bangla speech is not forced through English.
		voiceLang = i18n.isBangla ? 'bn-BD' : 'en-US';
		searchModal.registerImageTrigger(triggerImageUpload);
		searchModal.registerVoiceTrigger(startVoice);
	});

	/** Speech results often end with "." or "।", which then matches nothing. */
	function cleanSpoken(text: string): string {
		return text.trim().replace(/^[\s.,!?;:।"'`]+|[\s.,!?;:।"'`]+$/g, '').replace(/\s+/g, ' ');
	}

	onDestroy(() => {
		if (silenceCheckTimer) clearTimeout(silenceCheckTimer);
		recognition?.stop(true);
		searchModal.registerImageTrigger(null);
		searchModal.registerVoiceTrigger(null);
		if (searchDebounceTimer) clearTimeout(searchDebounceTimer);
	});

	// Debounced API search whenever searchQuery changes
	$effect(() => {
		const q = searchQuery.trim();
		if (searchDebounceTimer) clearTimeout(searchDebounceTimer);

		if (skipNextDebounce) {
			skipNextDebounce = false;
			return;
		}

		if (!q) {
			apiProducts = [];
			apiMerchants = [];
			return;
		}

		searchDebounceTimer = setTimeout(() => runApiSearch(q), 350);
	});

	let searchNonce = $state(0);

	async function runApiSearch(q: string) {
		searchNonce += 1;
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
				fetch(`/api/v1/restaurants/search/products?q=${encodeURIComponent(q)}&limit=10&lat=${userLocation.lat}&lng=${userLocation.lng}`),
				fetch(`/api/v1/restaurants/search?q=${encodeURIComponent(q)}&limit=6&lat=${userLocation.lat}&lng=${userLocation.lng}`)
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

	$effect(() => {
		if (!voiceLangManual) {
			voiceLang = i18n.isBangla ? 'bn-BD' : 'en-US';
		}
	});

	// Voice Search
	function toggleVoiceLang() {
		voiceLangManual = true;
		voiceLang = voiceLang === 'bn-BD' ? 'en-US' : 'bn-BD';
		if (isListening) {
			stopVoice();
			setTimeout(() => startVoice(), 200);
		}
	}

	async function startVoice() {
		if (isListening) {
			stopVoice();
			return;
		}
		micPermissionBlocked = false;
		isTranscribingVoice = false;
		voiceAudioLevel = 0;
		micSilentWarning = false;
		maxObservedLevel = 0;
		if (silenceCheckTimer) {
			clearTimeout(silenceCheckTimer);
			silenceCheckTimer = null;
		}

		// Stop the background voice assistant ONLY if it is actively using the mic or speaker,
		// otherwise start immediately to preserve the browser's synchronous user activation.
		const assistantWasListening = voiceAI.isWakeListening || voiceAI.isListening;
		try {
			voiceAI.stopSpeaking();
			voiceAI.stopWakeWordListening();
			voiceAI.stopListening();
		} catch {}
		recognition?.stop(true);
		if (assistantWasListening) {
			await new Promise((resolve) => setTimeout(resolve, 250));
		}

		isListening = true;
		silenceCheckTimer = setTimeout(() => {
			if (isListening && !isTranscribingVoice && maxObservedLevel < 0.08 && !searchQuery.trim()) {
				micSilentWarning = true;
			}
		}, 2800);

		recognition = await startSpeech({
			lang: voiceLang,
			onStatus: (status) => {
				isTranscribingVoice = status === 'transcribing';
				if (isTranscribingVoice) {
					micSilentWarning = false;
					if (silenceCheckTimer) {
						clearTimeout(silenceCheckTimer);
						silenceCheckTimer = null;
					}
				}
			},
			onAudioLevel: (level) => {
				voiceAudioLevel = level;
				if (level > maxObservedLevel) maxObservedLevel = level;
				if (level >= 0.08) {
					micSilentWarning = false;
				}
			},
			onPartial: (text) => {
				micSilentWarning = false;
				searchQuery = text;
				searchModal.searchQuery = text;
			},
			onFinal: (spokenText) => {
				if (silenceCheckTimer) {
					clearTimeout(silenceCheckTimer);
					silenceCheckTimer = null;
				}
				isListening = false;
				isTranscribingVoice = false;
				voiceAudioLevel = 0;
				micSilentWarning = false;
				if (searchDebounceTimer) clearTimeout(searchDebounceTimer);
				skipNextDebounce = true;
				searchQuery = spokenText;
				searchModal.searchQuery = spokenText;
				if (onSelectKeyword) onSelectKeyword(spokenText);
				runApiSearch(spokenText);
				toast.success(
					t('ui_heard_showing_results', { p0: spokenText })
				);
			},
			onError: (code, detail) => {
				if (silenceCheckTimer) {
					clearTimeout(silenceCheckTimer);
					silenceCheckTimer = null;
				}
				isListening = false;
				isTranscribingVoice = false;
				voiceAudioLevel = 0;
				micSilentWarning = false;
				if (code === 'permission-denied') micPermissionBlocked = true;
				const msg = speechErrorMessage(code, i18n.isBangla, detail);
				if (code === 'no-speech') toast.info(msg);
				else toast.error(msg, { duration: 6000 });
			},
			onEnd: () => {
				if (silenceCheckTimer) {
					clearTimeout(silenceCheckTimer);
					silenceCheckTimer = null;
				}
				isListening = false;
				isTranscribingVoice = false;
				voiceAudioLevel = 0;
				micSilentWarning = false;
				recognition = null;
			}
		});
	}

	function stopVoice() {
		if (isTranscribingVoice) {
			recognition?.stop(true);
			isListening = false;
			isTranscribingVoice = false;
			return;
		}
		recognition?.stop(false);
	}

	// ── Image Search (Upload, Copy-Paste Ctrl+V, Drag & Drop) ────────────────
	function triggerImageUpload() {
		cameraPickerOpen = true;
	}

	function clearImagePreview() {
		if (imagePreviewUrl) {
			URL.revokeObjectURL(imagePreviewUrl);
			imagePreviewUrl = null;
		}
		detectedFoods = [];
		imageSearchError = '';
	}

	async function processImageFile(file: File) {
		if (!file.type.startsWith('image/')) {
			toast.error(t('please_upload_an_image_file_jpg_png_webp'));
			return;
		}
		if (isImageSearching) return;

		if (imagePreviewUrl) {
			URL.revokeObjectURL(imagePreviewUrl);
		}
		imagePreviewUrl = URL.createObjectURL(file);
		isImageSearching = true;
		detectedFoods = [];
		imageSearchError = '';

		try {
			const resized = await resizeImageFile(file);
			const formData = new FormData();
			formData.append('image', resized);

			const res = await fetch(
				`/api/v1/restaurants/search/image?lat=${userLocation.lat}&lng=${userLocation.lng}`,
				{
					method: 'POST',
					body: formData
				}
			);

			let data: any = null;
			try {
				data = await res.json();
			} catch {
				// Non-JSON response (e.g. 502 / 504 from gateway)
			}

			if (!res.ok || !data) {
				const raw = data?.message || data?.error || '';
				if (raw.includes('{') || raw.includes('API error') || res.status >= 500) {
					imageSearchError = t('ai_image_analysis_is_temporarily_busy_please_try_a');
				} else {
					imageSearchError = raw || (t('ai_analysis_failed'));
				}
				toast.error(imageSearchError);
				return;
			}

			const result = data?.data;
			const detectedList: string[] = Array.isArray(result?.detected_items) && result.detected_items.length > 0
				? result.detected_items
				: (result?.detected_foods ?? []);
			detectedFoods = result?.is_fallback ? [] : detectedList;

			if (detectedFoods.length > 0) {
				const queryToUse = result?.query_used || detectedFoods[0];
				const prodHits = Array.isArray(result?.products?.hits) ? result.products.hits : [];
				const merchHits = Array.isArray(result?.merchants?.hits) ? result.merchants.hits : [];

				if (prodHits.length > 0 || merchHits.length > 0) {
					// Preserve aggregated multi-keyword hits without immediately overwriting them via debounce
					skipNextDebounce = true;
					apiProducts = prodHits;
					apiMerchants = merchHits;
				}
				searchQuery = queryToUse;
				searchModal.searchQuery = queryToUse;
				if (onSelectKeyword) onSelectKeyword(queryToUse);
				if (prodHits.length === 0 && merchHits.length === 0) {
					apiProducts = [];
					apiMerchants = [];
					// Route seamlessly to universal /search so KAZI Verified Sourcing finds non-food/external items
					searchModal.close();
					goto(`/search?q=${encodeURIComponent(queryToUse)}`);
				}

				toast.success(
					`AI identified: ${detectedFoods.slice(0, 3).join(', ')}`
				);
			} else {
				imageSearchError = i18n.isBangla
					? 'পণ্যটি স্পষ্টভাবে চেনা যায়নি — আরও পরিষ্কার ছবি তুলে চেষ্টা করুন'
					: 'Could not identify the product or item — try a clearer photo';
				toast.error(imageSearchError);
			}
		} catch {
			imageSearchError = t('ai_analysis_failed');
			toast.error(imageSearchError);
		} finally {
			isImageSearching = false;
			if (imageFileInput) imageFileInput.value = '';
		}
	}

	async function handleImageUpload(e: Event) {
		const file = (e.target as HTMLInputElement).files?.[0];
		if (!file) return;
		await processImageFile(file);
	}

	function extractImageFromClipboard(e: ClipboardEvent): File | null {
		const dt = e.clipboardData;
		if (!dt) return null;
		if (dt.items && dt.items.length > 0) {
			for (const item of Array.from(dt.items)) {
				if (item.kind === 'file' && item.type.startsWith('image/')) {
					const f = item.getAsFile();
					if (f) return f;
				}
			}
		}
		if (dt.files && dt.files.length > 0) {
			for (const f of Array.from(dt.files)) {
				if (f.type.startsWith('image/')) return f;
			}
		}
		return null;
	}

	function handlePaste(e: ClipboardEvent) {
		if (!isOpen) return;
		const imgFile = extractImageFromClipboard(e);
		if (!imgFile) return;
		e.preventDefault();
		void processImageFile(imgFile);
	}

	function handleDragEnter(e: DragEvent) {
		if (!e.dataTransfer?.types?.includes('Files')) return;
		e.preventDefault();
		dragDepth += 1;
		isDraggingImage = true;
	}

	function handleDragOver(e: DragEvent) {
		if (!e.dataTransfer?.types?.includes('Files')) return;
		e.preventDefault();
		isDraggingImage = true;
	}

	function handleDragLeave(e: DragEvent) {
		if (!e.dataTransfer?.types?.includes('Files')) return;
		e.preventDefault();
		dragDepth = Math.max(0, dragDepth - 1);
		if (dragDepth === 0) isDraggingImage = false;
	}

	function handleDrop(e: DragEvent) {
		e.preventDefault();
		dragDepth = 0;
		isDraggingImage = false;
		const file = e.dataTransfer?.files?.[0];
		if (file && file.type.startsWith('image/')) {
			void processImageFile(file);
		} else if (file) {
			toast.error(t('please_upload_an_image_file_jpg_png_webp'));
		}
	}

	// ── Shared helpers & Navigation ──────────────────────────────────────────
	function resetModalState() {
		searchQuery = '';
		searchModal.searchQuery = '';
		apiProducts = [];
		apiMerchants = [];
		detectedFoods = [];
		imagePreviewUrl = null;
		imageSearchError = '';
		sourcingLoading = false;
		sourcingCount = 0;
		if (searchDebounceTimer) {
			clearTimeout(searchDebounceTimer);
			searchDebounceTimer = null;
		}
	}

	function handleClose() {
		isOpen = false;
		if (silenceCheckTimer) {
			clearTimeout(silenceCheckTimer);
			silenceCheckTimer = null;
		}
		recognition?.stop(true);
		resetModalState();
	}

	function handleBrandClick(m: PopularMerchant) {
		handleClose();
		goto(`/restaurants/${m.slug || m.id}`);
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

		goto(`/search?q=${encodeURIComponent(q)}`);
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
			{ id: dish.id, name: dish.name, price, image: dish.imageUrl },
			1,
			[],
			[],
			undefined,
			undefined,
			undefined,
			isFoodVertical((dish as any).businessType || (dish as any).business_type || 'restaurant')
		);
		if (added) toast.success(t('ui_added_to_cart', { p0: dish.name }));
	}

	let selectedSearchItems = $state<Record<string, DishItem>>({});
	const selectedIds = $derived(
		Object.fromEntries(Object.keys(selectedSearchItems).map((k) => [k, true]))
	);
	const selectedItemsList = $derived(Object.values(selectedSearchItems));
	const selectedTotal = $derived(
		selectedItemsList.reduce(
			(sum, item) => sum + (item.discountPrice > 0 ? item.discountPrice : item.basePrice),
			0
		)
	);

	function toggleSelectItem(item: DishItem) {
		if (selectedSearchItems[item.id]) {
			const next = { ...selectedSearchItems };
			delete next[item.id];
			selectedSearchItems = next;
		} else {
			selectedSearchItems = { ...selectedSearchItems, [item.id]: item };
		}
	}

	function handleBulkAddToCart(orderNow = false) {
		if (selectedItemsList.length === 0) return;
		let addedCount = 0;
		for (const item of selectedItemsList) {
			const price = item.discountPrice > 0 ? item.discountPrice : item.basePrice;
			const added = cart.addItem(
				item.restaurantId,
				item.restaurantName,
				{ id: item.id, name: item.name, price, image: item.imageUrl },
				1,
				[],
				[],
				undefined,
				undefined,
				undefined,
				isFoodVertical((item as any).businessType || (item as any).business_type || 'restaurant')
			);
			if (added) addedCount++;
		}
		if (addedCount > 0) {
			toast.success(
				t('ui_added_items_to_cart', { p0: addedCount })
			);
		}
		selectedSearchItems = {};
		if (orderNow) {
			handleClose();
			goto('/checkout');
		}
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
		const pending = searchModal.pendingImageFile;
		if (isOpen && pending) {
			searchModal.pendingImageFile = null;
			void processImageFile(pending);
		}
	});

	$effect(() => {
		if (isOpen) {
			document.body.style.overflow = 'hidden';
			loadTrending();
			setTimeout(() => {
				if (searchModal.pendingImageFile) {
					const file = searchModal.pendingImageFile;
					searchModal.pendingImageFile = null;
					void processImageFile(file);
				} else if (searchModal.autoStartVoice) {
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

<svelte:window onkeydown={handleKeyDown} onpaste={handlePaste} />

<!-- Live Camera vs Browse Files Picker -->
<CameraOrFilePicker
	bind:open={cameraPickerOpen}
	onSelectFile={(file) => processImageFile(file)}
/>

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
		role="dialog"
		aria-modal="true"
		aria-label="Search"
		ondragenter={handleDragEnter}
		ondragover={handleDragOver}
		ondragleave={handleDragLeave}
		ondrop={handleDrop}
		class="public-main fixed inset-x-3 sm:inset-x-auto sm:left-1/2 sm:-translate-x-1/2 top-14 sm:top-16 w-auto sm:w-[660px] max-h-[82vh] bg-white dark:bg-[#071913] rounded-3xl shadow-2xl shadow-black/25 z-50 flex flex-col overflow-hidden animate-in zoom-in-95 fade-in duration-200 border border-slate-200/90 dark:border-white/15 ring-1 ring-slate-900/10 dark:ring-[#00EB79]/15"
	>
		{#if isDraggingImage}
			<div class="absolute inset-0 z-40 bg-[#071913]/90 backdrop-blur-sm flex flex-col items-center justify-center gap-3 p-6 border-2 border-dashed border-[#00EB79] rounded-3xl pointer-events-none animate-in fade-in duration-150">
				<div class="w-14 h-14 rounded-2xl bg-[#00EB79]/15 border border-[#00EB79]/40 flex items-center justify-center text-[#00EB79]">
					<Sparkles class="w-7 h-7 animate-pulse" />
				</div>
				<p class="text-base font-black text-white">
					{t('ui_drop_image_here_for_ai_visual_search')}
				</p>
				<p class="text-xs text-slate-300">
					{t('ui_supports_food_photos_screenshots_jpg_png_w')}
				</p>
			</div>
		{/if}

		<SearchHeader
			bind:detectedFoods
			{handleClose}
			{handleSearchSubmit}
			bind:inputEl
			{isApiSearching}
			{isImageSearching}
			{isListening}
			{restaurants}
			bind:searchQuery
			{startVoice}
			{stopVoice}
			{triggerImageUpload}
			{voiceSupported}
			{imagePreviewUrl}
			onClearImage={clearImagePreview}
		/>
		<SearchStatusBanners
			{detectedFoods}
			{dishes}
			{isImageSearching}
			{isListening}
			{isTranscribingVoice}
			{voiceAudioLevel}
			{micSilentWarning}
			{searchQuery}
			bind:micPermissionBlocked
			{startVoice}
			{stopVoice}
			{toggleVoiceLang}
			{imagePreviewUrl}
			onClearImage={clearImagePreview}
			onSelectDetectedFood={(food) => {
				searchQuery = food;
				searchModal.searchQuery = food;
				runApiSearch(food);
			}}
			{voiceLang}
		/>

		<!-- ── BODY ── -->
		<div class="flex-1 overflow-y-auto overscroll-contain divide-y divide-slate-100 dark:divide-slate-800">
			{#if searchQuery.trim()}
				{#if hasResults}
					<SearchTopNavButton {handleSearchSubmit} {searchQuery} />
				{/if}

				<RestaurantResults {apiMerchants} {filteredRestaurants} {getRestaurantName} {getRestaurantPrepTime} {getRestaurantRating} {handleRestaurantClick} />

				<DishResults {apiProducts} {detectedFoods} {filteredDishes} {handleAddToCart} {handleProductClick} {selectedIds} onToggleSelect={toggleSelectItem} />

				<ViewAllBanner {handleSearchSubmit} {hasResults} {searchQuery} />

				{#if shouldMountSourcing}
					<CustomerSourcingCards
						query={searchQuery}
						compact={true}
						refreshKey={searchNonce}
						onStateChange={(st) => {
							sourcingLoading = st.loading;
							sourcingCount = st.count;
						}}
					/>
				{/if}

				<NoResultsFallback {fallbackCategories} {handleClose} {handleSearchSubmit} {searchQuery} {showNoResults} {triggerImageUpload} {dishes} {trendingDishes} {handleAddToCart} />
			{:else}
				<BrandCarousel merchants={popularMerchants} loading={trendingLoading} {handleBrandClick} />

				<DefaultTrending {handleClose} dishes={trendingDishes} loading={trendingLoading} error={trendingError} days={trendingDays} onRetry={() => loadTrending(true)} />

				<AiFeaturesHint {isListening} {recognition} {startVoice} {stopVoice} {triggerImageUpload} />
			{/if}
		</div>

		<!-- ── FLOATING MULTI-SELECT ORDER BAR ── -->
		{#if selectedItemsList.length > 0}
			<div class="px-4 py-2.5 bg-[#04110D] text-white border-t border-emerald-500/30 flex items-center justify-between gap-3 shrink-0 shadow-lg">
				<div class="min-w-0">
					<div class="text-xs font-bold text-white truncate">
						{selectedItemsList.length} {`item${selectedItemsList.length > 1 ? 's' : ''} selected`}
						<span class="text-[#00EB79] font-black ml-1">— {i18n.formatPrice(selectedTotal)}</span>
					</div>
				</div>
				<div class="flex items-center gap-2 shrink-0">
					<button
						type="button"
						onclick={() => handleBulkAddToCart(false)}
						class="px-3 py-1.5 rounded-lg bg-white/10 hover:bg-white/20 text-white text-xs font-bold transition-colors cursor-pointer"
					>
						{t('add_to_cart')}
					</button>
					<button
						type="button"
						onclick={() => handleBulkAddToCart(true)}
						class="px-3 py-1.5 rounded-lg bg-[#00EB79] hover:bg-[#00d66c] text-[#04110D] text-xs font-black transition-colors cursor-pointer"
					>
						{t('ui_order_now')}
					</button>
				</div>
			</div>
		{/if}

		<!-- ── INLINE CHECKOUT BAR WHEN CART HAS ITEMS ── -->
		{#if cart.totalCount > 0}
			<div class="px-4 py-2.5 bg-[#071913] text-white border-t border-emerald-500/30 flex items-center justify-between gap-3 shrink-0">
				<div class="min-w-0">
					<span class="text-xs font-bold text-white">{cart.totalCount} {cart.totalCount === 1 ? 'item' : 'items'} in cart</span>
					{#if cart.sourcingItems.length > 0 && cart.items.length === 0}
						<span class="ml-1.5 text-[11px] font-semibold text-emerald-300">· Verified Sourcing</span>
					{/if}
				</div>
				<a
					href={cart.sourcingItems.length > 0 && cart.items.length === 0 ? '/sourcing/checkout' : '/cart'}
					onclick={() => handleClose()}
					class="inline-flex items-center gap-1.5 rounded-xl bg-[#00EB79] hover:bg-[#00d66c] px-3.5 py-1.5 text-xs font-black text-[#04110D] shrink-0 transition-colors"
				>
					<span>Checkout →</span>
				</a>
			</div>
		{/if}

		<!-- ── FOOTER ── -->
		<div class="p-3 bg-slate-50 dark:bg-slate-900 border-t border-slate-100 dark:border-slate-800 flex items-center justify-between text-[11px] text-slate-500 shrink-0">
			<span class="truncate">{t('delivering_to')}: <span class="font-semibold text-slate-700 dark:text-slate-300">{userLocation.areaName}</span></span>
			<button type="button" onclick={handleClose} class="font-bold text-[#00EB79] hover:underline">
				{t('close')}
			</button>
		</div>
	</div>
{/if}
