<script lang="ts">
	import { onMount, tick, untrack } from 'svelte';
	import {
		MapPin,
		Search,
		X,
		Navigation,
		Plus,
		Check,
		ArrowLeft,
		Home,
		Briefcase,
		Compass,
		Loader2,
		ZoomIn,
		ZoomOut
	} from 'lucide-svelte';
	import { userLocation, POPULAR_HUBS, type SavedAddress } from '$lib/stores/location.svelte';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { toast } from 'svelte-sonner';

	interface Props {
		isOpen: boolean;
		onLocationChange?: (address: string, lat: number, lng: number) => void;
	}

	let { isOpen = $bindable(false), onLocationChange }: Props = $props();

	// View Modes: 'list' (Image 1) or 'map' (Image 2)
	let currentView = $state<'list' | 'map'>('map');

	// Map State
	let mapContainer: HTMLDivElement | null = $state(null);
	let mapInstance: any = null;
	let leafletModule: any = null;

	let currentCenterLat = $state(userLocation.lat);
	let currentCenterLng = $state(userLocation.lng);
	let displayAddress = $state(userLocation.address);
	let searchAddressQuery = $state('');
	let isGeocoding = $state(false);
	let isLocating = $state(false);
	let isMapMoving = $state(false);

	// Address search autocomplete suggestions
	let suggestions = $state<Array<{ display_name: string; lat: number; lon: number }>>([]);
	let isSearching = $state(false);
	let searchDebounceTimer: any = null;
	let moveDebounceTimer: any = null;

	function handleClose() {
		isOpen = false;
		currentView = 'map';
	}

	function handleKeyDown(e: KeyboardEvent) {
		if (e.key === 'Escape' && isOpen) {
			handleClose();
		}
	}

	// Switch to Map View (from Image 1 "+ Add New Address" or direct edit)
	async function openMapView(initLat?: number, initLng?: number, initialAddr?: string) {
		currentView = 'map';
		if (initLat && initLng) {
			currentCenterLat = initLat;
			currentCenterLng = initLng;
		} else {
			currentCenterLat = userLocation.lat;
			currentCenterLng = userLocation.lng;
		}

		if (initialAddr) {
			displayAddress = initialAddr;
			searchAddressQuery = initialAddr;
		} else {
			displayAddress = userLocation.address;
			searchAddressQuery = userLocation.address;
		}

		await tick();
		initLeafletMap();
	}

	// Initialize Leaflet Map
	async function initLeafletMap() {
		if (typeof window === 'undefined') return;

		// Dynamically import Leaflet
		if (!leafletModule) {
			try {
				leafletModule = await import('leaflet');
				await import('leaflet/dist/leaflet.css');
			} catch (e) {
				console.error('Failed to load leaflet', e);
				return;
			}
		}

		const L = leafletModule.default || leafletModule;

		if (!mapContainer) return;

		if (mapInstance) {
			mapInstance.remove();
			mapInstance = null;
		}

		// Create Leaflet Map instance
		mapInstance = L.map(mapContainer, {
			center: [currentCenterLat, currentCenterLng],
			zoom: 16,
			zoomControl: false,
			attributionControl: false
		});

		// Google Maps style roadmap tiles with multi-subdomain load balancing (matching Image 2)
		L.tileLayer('https://{s}.google.com/vt/lyrs=m&x={x}&y={y}&z={z}', {
			maxZoom: 20,
			subdomains: ['mt0', 'mt1', 'mt2', 'mt3']
		}).addTo(mapInstance);

		// Trigger size invalidation so all tiles render completely
		setTimeout(() => {
			if (mapInstance) mapInstance.invalidateSize();
		}, 100);
		setTimeout(() => {
			if (mapInstance) mapInstance.invalidateSize();
		}, 350);

		// Listen to map drag/move
		mapInstance.on('movestart', () => {
			isMapMoving = true;
		});

		mapInstance.on('move', () => {
			isMapMoving = true;
		});

		mapInstance.on('moveend', () => {
			isMapMoving = false;
			const center = mapInstance.getCenter();
			currentCenterLat = center.lat;
			currentCenterLng = center.lng;

			// Debounce reverse geocoding
			if (moveDebounceTimer) clearTimeout(moveDebounceTimer);
			moveDebounceTimer = setTimeout(() => {
				fetchReverseGeocode(center.lat, center.lng);
			}, 400);
		});

		// Initial geocode if address not yet set
		if (!displayAddress || displayAddress === 'ধানমন্ডি, ঢাকা' || displayAddress === 'Dhanmondi, Dhaka') {
			fetchReverseGeocode(currentCenterLat, currentCenterLng);
		}
	}

	// Reverse Geocode coordinates to address
	async function fetchReverseGeocode(lat: number, lng: number) {
		isGeocoding = true;
		try {
			const res = await userLocation.reverseGeocode(lat, lng);
			if (res.address) {
				displayAddress = res.address;
				searchAddressQuery = res.address;
			}
			return res;
		} catch (err) {
			console.error('Reverse geocode error:', err);
			return null;
		} finally {
			isGeocoding = false;
		}
	}

	// Browser GPS Locate Me
	function handleLocateMe() {
		if (typeof navigator === 'undefined' || !navigator.geolocation) {
			toast.error(i18n.isBangla ? 'আপনার ব্রাউজারে জিপিএস সুবিধা উপলব্ধ নেই।' : 'GPS is not supported in your browser.');
			return;
		}

		isLocating = true;
		toast.info(i18n.isBangla ? 'আপনার বর্তমান অবস্থান শনাক্ত করা হচ্ছে...' : 'Detecting your current location...');

		userLocation.startAutoLocation(
			(loc) => {
				isLocating = false;
				currentCenterLat = loc.lat;
				currentCenterLng = loc.lng;
				displayAddress = loc.address;
				searchAddressQuery = loc.address;
				if (mapInstance) {
					mapInstance.flyTo([loc.lat, loc.lng], 16, { duration: 1.0 });
				} else {
					openMapView(loc.lat, loc.lng, loc.address);
				}
				toast.success(i18n.isBangla ? `বর্তমান অবস্থান পাওয়া গেছে: ${loc.area}` : `Current location detected: ${loc.area}`);
			},
			(err) => {
				isLocating = false;
				console.warn('Geolocation error:', err);
				toast.error(i18n.isBangla ? 'লাইভ লোকেশন পাওয়া যায়নি। ম্যাপে আপনার লোকেশন নির্বাচন করুন।' : 'Could not get live location. Please select your location on the map.');
			}
		);
	}

	// Handle Address Typing / Search Auto-complete
	function handleAddressInput(e: Event) {
		const q = (e.target as HTMLInputElement).value;
		searchAddressQuery = q;

		if (searchDebounceTimer) clearTimeout(searchDebounceTimer);

		if (!q || q.trim().length < 3) {
			suggestions = [];
			isSearching = false;
			return;
		}

		isSearching = true;
		searchDebounceTimer = setTimeout(async () => {
			try {
				const encoded = encodeURIComponent(q + ', Bangladesh');
				const res = await fetch(
					`https://nominatim.openstreetmap.org/search?format=json&q=${encoded}&countrycodes=bd&limit=5&addressdetails=1`,
					{ headers: { 'Accept-Language': i18n.isBangla ? 'bn,en;q=0.8' : 'en,bn;q=0.8' } }
				);
				if (res.ok) {
					const data = await res.json();
					suggestions = data.map((item: any) => ({
						display_name: item.display_name,
						lat: parseFloat(item.lat),
						lon: parseFloat(item.lon)
					}));
				}
			} catch (err) {
				console.warn('Search geocode error', err);
			} finally {
				isSearching = false;
			}
		}, 350);
	}

	// Select a suggested address
	function selectSuggestion(item: { display_name: string; lat: number; lon: number }) {
		searchAddressQuery = item.display_name;
		displayAddress = item.display_name;
		currentCenterLat = item.lat;
		currentCenterLng = item.lon;
		suggestions = [];

		if (mapInstance) {
			mapInstance.flyTo([item.lat, item.lon], 17, { duration: 1.2 });
		}
	}

	// Zoom Controls
	function zoomIn() {
		if (mapInstance) mapInstance.zoomIn();
	}

	function zoomOut() {
		if (mapInstance) mapInstance.zoomOut();
	}

	// Confirm & Select Location ("FIND RESTAURANTS")
	function confirmLocation() {
		const finalAddress = displayAddress || searchAddressQuery || 'Dhanmondi, Dhaka';
		const area = userLocation.extractAreaFromAddress(finalAddress);

		userLocation.setLocation(finalAddress, currentCenterLat, currentCenterLng, area);

		if (onLocationChange) {
			onLocationChange(finalAddress, currentCenterLat, currentCenterLng);
		}

		toast.success(i18n.isBangla ? `লোকেশন "${area}" সফলভাবে নির্ধারণ করা হয়েছে!` : `Location set to "${area}"!`);
		handleClose();
	}

	// Quick Select Saved / Hub Address
	function selectSavedAddress(addr: SavedAddress) {
		userLocation.setLocation(addr.address, addr.lat, addr.lng, addr.areaName);
		if (onLocationChange) {
			onLocationChange(addr.address, addr.lat, addr.lng);
		}
		toast.success(i18n.isBangla ? `ডেলিভারি লোকেশন "${addr.areaName}" সেট করা হয়েছে!` : `Delivery location set to "${addr.areaName}"!`);
		handleClose();
	}

	// Quick Select Hub
	function selectHub(hub: { name: string; lat: number; lng: number }) {
		const fullAddress = hub.name.includes('Dhaka') || hub.name.includes('Nilphamari') || hub.name.includes('Rangpur') || hub.name.includes('ঢাকা')
			? hub.name
			: `${hub.name}, Bangladesh`;
		userLocation.setLocation(fullAddress, hub.lat, hub.lng, hub.name);
		if (onLocationChange) {
			onLocationChange(fullAddress, hub.lat, hub.lng);
		}
		toast.success(i18n.isBangla ? `ডেলিভারি লোকেশন "${hub.name}" সেট করা হয়েছে!` : `Delivery location set to "${hub.name}"!`);
		handleClose();
	}

	$effect(() => {
		if (isOpen) {
			document.body.style.overflow = 'hidden';
			untrack(() => {
				openMapView();
				handleLocateMe();
			});
		} else {
			document.body.style.overflow = '';
			untrack(() => {
				if (mapInstance) {
					mapInstance.remove();
					mapInstance = null;
				}
			});
		}
	});
</script>

<svelte:window onkeydown={handleKeyDown} />

{#if isOpen}
	<!-- Dark Blurred Backdrop Overlay -->
	<div
		class="fixed inset-0 bg-slate-900/50 backdrop-blur-xs z-50 transition-opacity animate-in fade-in duration-200"
		onclick={handleClose}
		role="button"
		tabindex="0"
		onkeydown={(e) => e.key === 'Escape' && handleClose()}
	></div>

	<!-- Floating Modal Card Dialog (NOT Fullscreen) -->
	<div
		class="public-main fixed inset-x-3 sm:inset-x-auto sm:left-1/2 sm:-translate-x-1/2 top-14 sm:top-18 w-auto sm:w-[540px] max-h-[82vh] bg-white dark:bg-[#081C15] rounded-3xl shadow-2xl z-50 flex flex-col overflow-hidden animate-in zoom-in-95 fade-in duration-200 border border-slate-200 dark:border-white/15 ring-1 ring-slate-900/10 dark:ring-[#00EB79]/10"
		role="dialog"
		aria-modal="true"
	>
		<!-- ========================================================= -->
		<!-- SCREEN 1: ADDRESS LIST & "+ Add New Address" (IMAGE 1)   -->
		<!-- ========================================================= -->
		{#if currentView === 'list'}
			<!-- Modal Header -->
			<div class="p-4 sm:p-5 pb-3 bg-white dark:bg-slate-900 border-b border-slate-100 dark:border-slate-800 flex items-start justify-between">
				<div class="pr-6">
					<h2 class="text-lg sm:text-xl font-bold text-slate-900 dark:text-white tracking-tight flex items-center gap-2">
						<MapPin class="w-5 h-5 text-[#00EB79] shrink-0" />
						<span>What’s your exact...</span>
					</h2>
					<p class="text-xs text-slate-500 dark:text-slate-400 dark:text-slate-500 mt-1 leading-relaxed">
						Providing your location enables more accurate search and delivery ETA, seamless order...
					</p>
				</div>
				<!-- Close Button -->
				<button
					type="button"
					onclick={handleClose}
					aria-label="Close"
					class="w-8 h-8 rounded-full bg-slate-100 dark:bg-slate-800 hover:bg-slate-200 text-slate-500 dark:text-slate-400 dark:text-slate-500 hover:text-slate-800 flex items-center justify-center transition-colors cursor-pointer shrink-0"
				>
					<X class="w-4 h-4" />
				</button>
			</div>

			<!-- Modal Body (Scrollable) -->
			<div class="p-4 sm:p-5 space-y-4 overflow-y-auto max-h-[calc(82vh-120px)]">
				<!-- 1. Add New Address Button (Matching Image 1) -->
				<button
					type="button"
					onclick={() => openMapView()}
					class="w-full py-3 px-4 rounded-2xl border-2 border-dashed border-[#00EB79]/30 hover:border-[#00EB79] bg-[#00EB79]/5 hover:bg-[#00EB79]/10 text-[#00EB79] font-bold text-sm sm:text-base flex items-center justify-center gap-2 transition-all cursor-pointer shadow-2xs group"
				>
					<div class="w-7 h-7 rounded-full bg-[#00EB79] text-[#04110D] flex items-center justify-center shadow-xs group-hover:scale-110 transition-transform">
						<Plus class="w-4 h-4" />
					</div>
					<span>+ Add New Address</span>
				</button>

				<!-- 2. Locate Me Quick GPS Button -->
				<button
					type="button"
					onclick={() => {
						openMapView();
						handleLocateMe();
					}}
					class="w-full p-3 rounded-2xl bg-slate-50 dark:bg-slate-800 hover:bg-slate-100 dark:bg-slate-800 border border-slate-200 dark:border-slate-700/80 text-left flex items-center justify-between gap-3 transition-colors cursor-pointer"
				>
					<div class="flex items-center gap-3">
						<div class="w-9 h-9 rounded-xl bg-violet-100 text-[#00EB79] flex items-center justify-center shrink-0">
							<Navigation class="w-4 h-4 {isLocating ? 'animate-spin' : ''}" />
						</div>
						<div>
							<div class="text-xs sm:text-sm font-bold text-slate-900 dark:text-white">
								{i18n.isBangla ? 'বর্তমান অবস্থান ব্যবহার করুন (GPS)' : 'Use Current Location (GPS)'}
							</div>
							<div class="text-[11px] text-slate-500 dark:text-slate-400 dark:text-slate-500">
								{i18n.isBangla ? 'আপনার বর্তমান ডিভাইস লোকেশন স্বয়ংক্রিয়ভাবে শনাক্ত হবে' : 'Automatically detect your current device location'}
							</div>
						</div>
					</div>
					<span class="text-xs font-bold text-[#00EB79]">{i18n.isBangla ? 'ব্যবহার করুন' : 'Use'} &rarr;</span>
				</button>

				<!-- 3. Saved Addresses Section -->
				{#if userLocation.savedAddresses.length > 0}
					<div class="space-y-2 pt-1">
						<div class="text-[11px] font-bold text-slate-400 dark:text-slate-500 uppercase tracking-wider px-1">
							{i18n.isBangla ? 'সংরক্ষিত ঠিকানা' : 'Saved Addresses'}
						</div>
						{#each userLocation.savedAddresses as addr}
							<div
								role="button"
								tabindex="0"
								onclick={() => selectSavedAddress(addr)}
								onkeydown={(e) => e.key === 'Enter' && selectSavedAddress(addr)}
								class="w-full p-3 rounded-2xl border transition-all text-left flex items-center justify-between gap-3 cursor-pointer {userLocation.address === addr.address ? 'bg-[#00EB79]/5 border-[#00EB79] ring-1 ring-[#00EB79]/20' : 'bg-white dark:bg-slate-900 hover:bg-slate-50 dark:bg-slate-800 border-slate-200 dark:border-slate-700/80'}"
							>
								<div class="flex items-center gap-3 min-w-0">
									<div class="w-8 h-8 rounded-xl bg-slate-100 dark:bg-slate-800 flex items-center justify-center text-slate-600 dark:text-slate-400 dark:text-slate-500 shrink-0">
										{#if addr.label === 'Home'}
											<Home class="w-4 h-4 text-[#00EB79]" />
										{:else if addr.label === 'Work'}
											<Briefcase class="w-4 h-4 text-[#00EB79]" />
										{:else}
											<MapPin class="w-4 h-4 text-slate-600 dark:text-slate-400 dark:text-slate-500" />
										{/if}
									</div>
									<div class="min-w-0">
										<div class="text-xs font-bold text-slate-900 dark:text-white flex items-center gap-1.5">
											<span>{addr.label}</span>
											{#if userLocation.address === addr.address}
												<span class="text-[10px] bg-[#00EB79] text-[#04110D] px-1.5 py-0.2 rounded-full font-semibold">{i18n.isBangla ? 'বর্তমান' : 'Current'}</span>
											{/if}
										</div>
										<div class="text-[11px] text-slate-500 dark:text-slate-400 dark:text-slate-500 truncate">{addr.address}</div>
									</div>
								</div>
								<button
									type="button"
									onclick={(e) => {
										e.stopPropagation();
										openMapView(addr.lat, addr.lng, addr.address);
									}}
									class="text-[11px] text-slate-400 dark:text-slate-500 hover:text-slate-700 dark:text-slate-300 font-semibold px-2 py-1 rounded-lg hover:bg-slate-100 dark:bg-slate-800 shrink-0"
								>
									{i18n.isBangla ? 'এডিট' : 'Edit'}
								</button>
							</div>
						{/each}
					</div>
				{/if}

				<!-- 4. Popular Hubs Section -->
				<div class="space-y-2 pt-1">
					<div class="text-[11px] font-bold text-slate-400 dark:text-slate-500 uppercase tracking-wider px-1">
						{i18n.isBangla ? 'জনপ্রিয় ডেলিভারি এলাকা' : 'Popular Delivery Hubs'}
					</div>
					<div class="grid grid-cols-2 gap-2">
						{#each POPULAR_HUBS as hub}
							<button
								type="button"
								onclick={() => selectHub(hub)}
								class="p-2.5 rounded-xl border text-left flex items-center justify-between text-xs font-bold transition-all cursor-pointer {userLocation.areaName === hub.name ? 'bg-[#00EB79] text-[#04110D] border-[#00EB79]' : 'bg-slate-50 dark:bg-slate-800 hover:bg-slate-100 dark:bg-slate-800 text-slate-700 dark:text-slate-300 border-slate-200 dark:border-slate-700/80'}"
							>
								<span class="truncate">{hub.name}</span>
								{#if userLocation.areaName === hub.name}
									<Check class="w-3.5 h-3.5 shrink-0" />
								{/if}
							</button>
						{/each}
					</div>
				</div>
			</div>
		{/if}

		<!-- ========================================================= -->
		<!-- SCREEN 2: INTERACTIVE MAP & REALTIME ADDRESS (IMAGE 2)   -->
		<!-- ========================================================= -->
		{#if currentView === 'map'}
			<!-- Map Header -->
			<div class="p-3 sm:p-4 pb-2 bg-white dark:bg-slate-900 border-b border-slate-100 dark:border-slate-800 flex items-start justify-between shrink-0">
				<div class="flex items-start gap-2.5 pr-2">
					<button
						type="button"
						onclick={() => (currentView = 'list')}
						class="mt-0.5 w-7 h-7 rounded-lg hover:bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-400 dark:text-slate-500 flex items-center justify-center transition-colors cursor-pointer"
						aria-label="Back to list"
					>
						<ArrowLeft class="w-4 h-4" />
					</button>
					<div>
						<h2 class="text-base sm:text-lg font-bold text-slate-900 dark:text-white tracking-tight flex items-center gap-1.5">
							<MapPin class="w-4 h-4 text-[#00EB79] shrink-0" />
							<span>What’s your exact...</span>
						</h2>
						<p class="text-[11px] text-slate-500 dark:text-slate-400 dark:text-slate-500 leading-tight">
							Providing your location enables more accurate searc...
						</p>
					</div>
				</div>
				<!-- Close Button -->
				<button
					type="button"
					onclick={handleClose}
					aria-label="Close"
					class="w-7 h-7 rounded-full bg-slate-100 dark:bg-slate-800 hover:bg-slate-200 text-slate-500 dark:text-slate-400 dark:text-slate-500 hover:text-slate-800 flex items-center justify-center transition-colors cursor-pointer shrink-0"
				>
					<X class="w-4 h-4" />
				</button>
			</div>

			<!-- Search / Address Input Bar (Matching Image 2) -->
			<div class="p-3 bg-white dark:bg-slate-900 border-b border-slate-100 dark:border-slate-800 relative shrink-0">
				<div class="relative flex items-center bg-white dark:bg-slate-900 rounded-2xl border border-slate-300 focus-within:border-[#00EB79] focus-within:ring-2 focus-within:ring-[#00EB79]/20 px-3 py-2 shadow-xs transition-all">
					<input
						type="text"
						value={searchAddressQuery}
						oninput={handleAddressInput}
						placeholder={i18n.isBangla ? 'আপনার ঠিকানা লিখুন...' : 'Enter your address...'}
						class="w-full bg-transparent text-xs sm:text-sm text-slate-900 dark:text-white placeholder:text-slate-400 dark:text-slate-500 focus:outline-none pr-2"
					/>

					{#if isSearching}
						<Loader2 class="w-4 h-4 text-slate-400 dark:text-slate-500 animate-spin mr-2 shrink-0" />
					{/if}

					<!-- "Locate me" Button (Matching Image 2) -->
					<button
						type="button"
						onclick={handleLocateMe}
						class="flex items-center gap-1.5 text-xs font-bold text-slate-800 hover:text-[#00EB79] py-1 px-2.5 rounded-xl hover:bg-slate-100 dark:bg-slate-800 transition-colors shrink-0 cursor-pointer border-l border-slate-200 dark:border-slate-700"
					>
						<Compass class="w-4 h-4 text-slate-700 dark:text-slate-300 {isLocating ? 'animate-spin' : ''}" />
						<span class="whitespace-nowrap">{i18n.isBangla ? 'আমাকে খুঁজুন' : 'Locate me'}</span>
					</button>
				</div>

				<!-- Quick Location Chips (1-click jump for northern & key hubs) -->
				<div class="flex items-center gap-1.5 overflow-x-auto no-scrollbar scrollbar-none pt-2 pb-0.5">
					<span class="text-[10px] text-slate-400 font-bold uppercase tracking-wider shrink-0">
						{i18n.isBangla ? 'দ্রুত হাব:' : 'Quick Hubs:'}
					</span>
					{#each [
						{ name: 'Domar (Nilphamari)', nameBn: 'ডোমার (নীলফামারী)', lat: 26.1044, lng: 88.8354 },
						{ name: 'Nilphamari Sadar', nameBn: 'নীলফামারী সদর', lat: 25.9318, lng: 88.8475 },
						{ name: 'Debiganj', nameBn: 'দেবীগঞ্জ', lat: 26.1214, lng: 88.7591 },
						{ name: 'Saidpur', nameBn: 'সৈয়দপুর', lat: 25.7787, lng: 88.8974 },
						{ name: 'Rangpur', nameBn: 'রংপুর', lat: 25.7439, lng: 89.2752 },
						{ name: 'Dhanmondi', nameBn: 'ধানমন্ডি', lat: 23.7461, lng: 90.3742 },
						{ name: 'Gulshan', nameBn: 'গুলশান', lat: 23.7942, lng: 90.4045 }
					] as chip}
						<button
							type="button"
							onclick={() => {
								currentCenterLat = chip.lat;
								currentCenterLng = chip.lng;
								if (mapInstance) {
									mapInstance.flyTo([chip.lat, chip.lng], 16, { duration: 0.8 });
								}
								fetchReverseGeocode(chip.lat, chip.lng);
							}}
							class="px-2.5 py-0.5 rounded-full text-[11px] font-bold border transition-all shrink-0 cursor-pointer {Math.abs(currentCenterLat - chip.lat) < 0.05 && Math.abs(currentCenterLng - chip.lng) < 0.05 ? 'bg-[#00EB79] text-[#04110D] border-[#00EB79]' : 'bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300 border-slate-200 dark:border-slate-700 hover:bg-slate-200 dark:hover:bg-slate-700'}"
						>
							📍 {i18n.isBangla ? chip.nameBn : chip.name}
						</button>
					{/each}
				</div>

				<!-- Suggestions Dropdown -->
				{#if suggestions.length > 0}
					<div class="absolute left-3 right-3 top-14 bg-white dark:bg-slate-900 rounded-2xl shadow-xl border border-slate-200 dark:border-slate-700 overflow-hidden z-30 max-h-48 overflow-y-auto">
						{#each suggestions as item}
							<button
								type="button"
								onclick={() => selectSuggestion(item)}
								class="w-full px-3.5 py-2.5 text-left text-xs hover:bg-slate-50 dark:bg-slate-800 border-b border-slate-100 dark:border-slate-800 last:border-b-0 flex items-start gap-2 text-slate-700 dark:text-slate-300 transition-colors"
							>
								<MapPin class="w-3.5 h-3.5 text-[#00EB79] mt-0.5 shrink-0" />
								<span class="line-clamp-2">{item.display_name}</span>
							</button>
						{/each}
					</div>
				{/if}
			</div>

			<!-- Live Map Container with Centered Delivery Pin -->
			<div class="relative w-full h-[340px] sm:h-[380px] bg-slate-100 dark:bg-slate-800 overflow-hidden">
				<!-- Leaflet Map Mount Point -->
				<div bind:this={mapContainer} class="w-full h-full" style="width: 100%; height: 100%;"></div>

				<!-- Centered Pin & "We'll deliver here" Tooltip (Matching Image 2) -->
				<div class="absolute inset-0 pointer-events-none flex items-center justify-center z-[1000] -translate-y-4">
					<div class="flex flex-col items-center animate-in fade-in zoom-in-95 duration-150">
						<!-- Tooltip Callout Badge -->
						<div class="bg-[#244f77] text-white text-[11px] sm:text-xs font-bold px-3 py-1.5 rounded-lg shadow-lg flex items-center gap-1.5 whitespace-nowrap {isMapMoving ? 'opacity-70 scale-95' : 'opacity-100 scale-100'} transition-all">
							{#if isGeocoding}
								<Loader2 class="w-3 h-3 animate-spin text-white" />
								<span>{i18n.isBangla ? 'ঠিকানা খোঁজা হচ্ছে...' : 'Finding address...'}</span>
							{:else}
								<span>{i18n.isBangla ? 'এখানে ডেলিভারি করা হবে' : "We'll deliver here"}</span>
							{/if}
						</div>

						<!-- Pointer Arrow -->
						<div class="w-0 h-0 border-x-6 border-x-transparent border-t-6 border-t-[#244f77]"></div>

						<!-- Pin Marker Icon -->
						<div class="relative -mt-0.5 {isMapMoving ? '-translate-y-1' : ''} transition-transform">
							<div class="w-7 h-7 rounded-full bg-gradient-to-tr from-[#00EB79] to-rose-400 text-white flex items-center justify-center shadow-md border-2 border-white">
								<MapPin class="w-4 h-4 fill-white text-white" />
							</div>
							<div class="w-2 h-1 bg-slate-900/40 rounded-full mx-auto blur-[1px] mt-0.5"></div>
						</div>
					</div>
				</div>

				<!-- Floating Map Controls (Zoom + / - & Locate button, Matching Image 2) -->
				<div class="absolute bottom-4 right-4 z-[1000] flex flex-col gap-2">
					<!-- Locate GPS Target Button -->
					<button
						type="button"
						onclick={handleLocateMe}
						aria-label="Locate me"
						class="w-9 h-9 rounded-xl bg-white dark:bg-slate-900 shadow-md border border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-300 hover:text-[#00EB79] hover:bg-slate-50 dark:bg-slate-800 flex items-center justify-center transition-all cursor-pointer"
					>
						<Compass class="w-4 h-4 {isLocating ? 'animate-spin' : ''}" />
					</button>

					<!-- Zoom Buttons Box -->
					<div class="bg-white dark:bg-slate-900 rounded-xl shadow-md border border-slate-200 dark:border-slate-700 flex flex-col overflow-hidden">
						<button
							type="button"
							onclick={zoomIn}
							aria-label="Zoom in"
							class="w-9 h-9 flex items-center justify-center text-slate-700 dark:text-slate-300 hover:bg-slate-100 dark:bg-slate-800 border-b border-slate-100 dark:border-slate-800 transition-colors cursor-pointer text-sm font-bold"
						>
							<ZoomIn class="w-4 h-4" />
						</button>
						<button
							type="button"
							onclick={zoomOut}
							aria-label="Zoom out"
							class="w-9 h-9 flex items-center justify-center text-slate-700 dark:text-slate-300 hover:bg-slate-100 dark:bg-slate-800 transition-colors cursor-pointer text-sm font-bold"
						>
							<ZoomOut class="w-4 h-4" />
						</button>
					</div>
				</div>

				<!-- Real-time Address Pill at Map Bottom -->
				<div class="absolute bottom-3 left-3 right-16 z-[1000] pointer-events-none">
					<div class="bg-white dark:bg-slate-900/95 backdrop-blur-md px-3 py-1.5 rounded-xl border border-slate-200 dark:border-slate-700/90 shadow-md text-slate-800 text-[11px] font-semibold truncate flex items-center gap-1.5">
						<MapPin class="w-3 h-3 text-[#00EB79] shrink-0" />
						<span class="truncate">{displayAddress || (i18n.isBangla ? 'অবস্থান নির্বাচন করা হচ্ছে...' : 'Selecting location...')}</span>
					</div>
				</div>
			</div>

			<!-- Bottom Action Button: "FIND RESTAURANTS" (Matching Image 2) -->
			<div class="p-3 sm:p-4 bg-white dark:bg-slate-900 border-t border-slate-100 dark:border-slate-800 shrink-0">
				<button
					type="button"
					onclick={confirmLocation}
					class="w-full py-3.5 px-4 rounded-xl bg-[#00EB79] hover:bg-[#c9125f] active:bg-[#b50e54] text-[#04110D] font-bold text-sm sm:text-base uppercase tracking-wider transition-all duration-150 cursor-pointer shadow-md hover:shadow-lg flex items-center justify-center gap-2"
				>
					<span>FIND RESTAURANTS</span>
				</button>
			</div>
		{/if}
	</div>
{/if}
