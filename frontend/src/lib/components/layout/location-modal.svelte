<script lang="ts">
	import { onMount, onDestroy, tick, untrack } from 'svelte';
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
		ZoomOut,
		Clock,
		Bookmark,
		Trash2
	} from 'lucide-svelte';
	import { userLocation, type SavedAddress, type RecentAddress, type PlaceSuggestion } from '$lib/stores/location.svelte';
	import { auth } from '$lib/stores/auth.svelte';
	import { country } from '$lib/stores/country.svelte';
	import {
		createMapBaseLayer,
		getSavedMapStyle,
		MAP_STYLE_CHANGE_EVENT,
		type MapStyleKey
	} from '$lib/utils/vps-map';
	import MapStyleSwitcher from '$lib/components/map/MapStyleSwitcher.svelte';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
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
	let mapBaseLayer: any = null;
	let baseLayerGen = 0;
	let mapStyle = $state<MapStyleKey>(getSavedMapStyle('hybrid'));

	async function applyLocationMapStyle(style: MapStyleKey) {
		if (!leafletModule || !mapInstance) return;
		const gen = ++baseLayerGen;
		const nextLayer = await createMapBaseLayer(leafletModule, style, {
			countryCode: country.code,
			lang: i18n.isBangla ? 'bn' : 'en'
		});
		if (gen !== baseLayerGen || !mapInstance || !nextLayer) return;
		if (mapBaseLayer) {
			try {
				mapInstance.removeLayer(mapBaseLayer);
			} catch {
				// ignore
			}
		}
		mapBaseLayer = nextLayer;
		mapBaseLayer.addTo(mapInstance);
		if (typeof mapBaseLayer.bringToBack === 'function') {
			mapBaseLayer.bringToBack();
		}
	}

	function handleExternalStyleChange(ev: Event) {
		const next = (ev as CustomEvent<MapStyleKey>).detail;
		if (!next || next === mapStyle) return;
		mapStyle = next;
		void applyLocationMapStyle(next);
	}

	onMount(() => {
		window.addEventListener(MAP_STYLE_CHANGE_EVENT, handleExternalStyleChange);
	});

	onDestroy(() => {
		if (typeof window !== 'undefined') {
			window.removeEventListener(MAP_STYLE_CHANGE_EVENT, handleExternalStyleChange);
		}
	});

	let currentCenterLat = $state(userLocation.lat);
	let currentCenterLng = $state(userLocation.lng);
	let displayAddress = $state(userLocation.address);
	let searchAddressQuery = $state('');
	let isGeocoding = $state(false);
	let isLocating = $state(false);
	let isMapMoving = $state(false);

	// Address search autocomplete suggestions
	let suggestions = $state<PlaceSuggestion[]>([]);
	let isSearching = $state(false);
	let searchError = $state('');
	let searchedOnce = $state(false);
	let searchAbort: AbortController | null = null;
	// Area name of the place picked from the suggestions (kept when the map settles there).
	let selectedArea = $state('');
	// Skip the reverse lookup after flying to a picked place, so its clean name stays.
	let skipNextReverse = false;
	let searchDebounceTimer: any = null;
	let moveDebounceTimer: any = null;
	/** True while the user is actively typing a search query (between first keystroke and results arriving). */
	let userIsTypingSearch = $state(false);
	/** Optional quick-save label selected before confirming a pinned/searched address. */
	let saveAsLabel = $state<'' | 'Home' | 'Work' | 'Other'>('');

	function handleClose() {
		isOpen = false;
		currentView = 'map';
		saveAsLabel = '';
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

		// Apply unified base layer (defaults to crisp Hybrid satellite + street labels)
		mapStyle = getSavedMapStyle('hybrid');
		mapBaseLayer = null;
		await applyLocationMapStyle(mapStyle);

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
			if (skipNextReverse) {
				skipNextReverse = false;
				return;
			}
			moveDebounceTimer = setTimeout(() => {
				selectedArea = '';
				fetchReverseGeocode(center.lat, center.lng);
			}, 400);
		});

		// Initial lookup when no real place is known yet
		if (!userLocation.locationDetected || !displayAddress) {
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
				// Only update the search input if user is NOT actively typing/searching
				if (!userIsTypingSearch) {
					searchAddressQuery = res.address;
				}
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
			toast.error(t('gps_is_not_supported_in_your_browser'));
			return;
		}

		isLocating = true;
		toast.info(t('detecting_your_current_location'));

		userLocation.startAutoLocation(
			(loc) => {
				isLocating = false;
				currentCenterLat = loc.lat;
				currentCenterLng = loc.lng;
				displayAddress = loc.address;
				searchAddressQuery = loc.address;
				selectedArea = loc.area;
				skipNextReverse = true;
				if (mapInstance) {
					mapInstance.flyTo([loc.lat, loc.lng], 16, { duration: 1.0 });
				} else {
					openMapView(loc.lat, loc.lng, loc.address);
				}
				toast.success(t('ui_current_location_detected', { p0: loc.area }));
			},
			(err) => {
				isLocating = false;
				console.warn('Geolocation error:', err);
				const denied = (err as GeolocationPositionError)?.code === 1;
				toast.error(
					denied
						? t('location_permission_is_off_allow_it_in_your_browse')
						: t('could_not_get_your_live_location_search_your_area')
				);
			},
			{ apply: false }
		);
	}

	// Handle Address Typing / Search Auto-complete
	function handleAddressInput(e: Event) {
		const q = (e.target as HTMLInputElement).value;
		searchAddressQuery = q;
		searchError = '';
		userIsTypingSearch = true;

		if (searchDebounceTimer) clearTimeout(searchDebounceTimer);
		searchAbort?.abort();

		if (!q || q.trim().length < 2) {
			suggestions = [];
			isSearching = false;
			searchedOnce = false;
			userIsTypingSearch = false;
			return;
		}

		isSearching = true;
		searchDebounceTimer = setTimeout(async () => {
			searchDebounceTimer = null;
			const controller = new AbortController();
			searchAbort = controller;
			try {
				const found = await userLocation.searchPlaces(q, { bangla: i18n.isBangla, signal: controller.signal });
				if (controller.signal.aborted) return;
				suggestions = found;
				searchedOnce = true;
			} catch (err: any) {
				if (err?.name === 'AbortError' || controller.signal.aborted) return;
				console.warn('Place search error', err);
				suggestions = [];
				searchError = t('cannot_reach_the_location_service_check_your_inter');
			} finally {
				if (!controller.signal.aborted) isSearching = false;
			}
		}, 300);
	}

	// Select a suggested address
	function selectSuggestion(item: PlaceSuggestion) {
		searchAddressQuery = item.address;
		displayAddress = item.address;
		selectedArea = item.area;
		currentCenterLat = item.lat;
		currentCenterLng = item.lng;
		suggestions = [];
		searchedOnce = false;
		userIsTypingSearch = false;

		if (mapInstance) {
			skipNextReverse = true;
			mapInstance.flyTo([item.lat, item.lng], 17, { duration: 1.2 });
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
	async function confirmLocation() {
		const finalAddress =
			searchAddressQuery.trim() || displayAddress || `${currentCenterLat.toFixed(5)}, ${currentCenterLng.toFixed(5)}`;
		const area = selectedArea || userLocation.extractAreaFromAddress(finalAddress);

		// Extract country from reverse geocode for flag display
		const geo = await userLocation.reverseGeocode(currentCenterLat, currentCenterLng);
		userLocation.setLocation(finalAddress, currentCenterLat, currentCenterLng, area, true, geo.countryCode, geo.countryName);

		if (saveAsLabel) {
			userLocation.addSavedAddress({
				label: saveAsLabel,
				address: finalAddress,
				areaName: area,
				lat: currentCenterLat,
				lng: currentCenterLng,
				countryCode: geo.countryCode,
				countryName: geo.countryName
			});
			saveAsLabel = '';
		}

		if (onLocationChange) {
			onLocationChange(finalAddress, currentCenterLat, currentCenterLng);
		}

		toast.success(t('ui_location_set_to', { p0: area }));
		handleClose();
	}

	// Quick Select Saved / Hub Address
	function selectSavedAddress(addr: SavedAddress) {
		userLocation.setLocation(addr.address, addr.lat, addr.lng, addr.areaName, true, addr.countryCode, addr.countryName);
		if (onLocationChange) {
			onLocationChange(addr.address, addr.lat, addr.lng);
		}
		toast.success(t('ui_delivery_location_set_to', { p0: addr.areaName }));
		handleClose();
	}

	// Quick Select Recent Address
	function selectRecentAddress(addr: RecentAddress) {
		userLocation.setLocation(addr.address, addr.lat, addr.lng, addr.areaName, true, addr.countryCode, addr.countryName);
		if (onLocationChange) {
			onLocationChange(addr.address, addr.lat, addr.lng);
		}
		toast.success(t('ui_delivery_location_set_to', { p0: addr.areaName }));
		handleClose();
	}

	$effect(() => {
		if (isOpen) {
			document.body.style.overflow = 'hidden';
			untrack(() => {
				selectedArea = '';
				openMapView();
				if (auth.isLoggedIn) userLocation.loadServerAddresses();
				// Only look up GPS when no place is known yet; never override a chosen place.
				if (!userLocation.locationDetected) handleLocateMe();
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
								{t('use_current_location_gps')}
							</div>
							<div class="text-[11px] text-slate-500 dark:text-slate-400 dark:text-slate-500">
								{t('automatically_detect_your_current_device_location')}
							</div>
						</div>
					</div>
					<span class="text-xs font-bold text-[#00EB79]">{t('use')} &rarr;</span>
				</button>

				<!-- 3. Saved Addresses Section -->
				{#if userLocation.savedAddresses.length > 0}
					<div class="space-y-2 pt-1">
						<div class="text-[11px] font-bold text-slate-400 dark:text-slate-500 uppercase tracking-wider px-1">
							{t('saved_addresses')}
						</div>
						{#each userLocation.savedAddresses as addr (addr.id)}
							<div
								role="button"
								tabindex="0"
								onclick={() => selectSavedAddress(addr)}
								onkeydown={(e) => e.key === 'Enter' && selectSavedAddress(addr)}
								class="w-full p-3 rounded-2xl border transition-all text-left flex items-center justify-between gap-3 cursor-pointer {userLocation.address === addr.address ? 'bg-[#00EB79]/5 border-[#00EB79] ring-1 ring-[#00EB79]/20' : 'bg-white dark:bg-slate-900 hover:bg-slate-50 dark:bg-slate-800 border-slate-200 dark:border-slate-700/80'}"
							>
								<div class="flex items-center gap-3 min-w-0">
									<div class="w-8 h-8 rounded-xl bg-slate-100 dark:bg-slate-800 flex items-center justify-center text-slate-600 dark:text-slate-400 shrink-0">
										{#if addr.label === 'Home'}
											<Home class="w-4 h-4 text-[#00EB79]" />
										{:else if addr.label === 'Work'}
											<Briefcase class="w-4 h-4 text-[#00EB79]" />
										{:else}
											<MapPin class="w-4 h-4 text-slate-600 dark:text-slate-400" />
										{/if}
									</div>
									<div class="min-w-0">
										<div class="text-xs font-bold text-slate-900 dark:text-white flex items-center gap-1.5">
											<span>{addr.label}</span>
											{#if userLocation.address === addr.address}
												<span class="text-[10px] bg-[#00EB79] text-[#04110D] px-1.5 py-0.2 rounded-full font-semibold">{t('current')}</span>
											{/if}
										</div>
										<div class="text-[11px] text-slate-500 dark:text-slate-400 truncate">{addr.address}</div>
									</div>
								</div>
								<div class="flex items-center gap-1 shrink-0">
									<button
										type="button"
										onclick={(e) => {
											e.stopPropagation();
											openMapView(addr.lat, addr.lng, addr.address);
										}}
										class="text-[11px] text-slate-400 hover:text-slate-700 dark:text-slate-300 font-semibold px-2 py-1 rounded-lg hover:bg-slate-100 dark:hover:bg-slate-800 cursor-pointer"
									>
										{t('edit')}
									</button>
									{#if !addr.id.startsWith('srv_')}
										<button
											type="button"
											onclick={(e) => {
												e.stopPropagation();
												userLocation.deleteSavedAddress(addr.id);
											}}
											aria-label="Delete saved address"
											class="p-1.5 rounded-lg text-slate-400 hover:text-rose-500 hover:bg-rose-50 dark:hover:bg-rose-950/40 cursor-pointer"
										>
											<Trash2 class="w-3.5 h-3.5" />
										</button>
									{/if}
								</div>
							</div>
						{/each}
					</div>
				{/if}

				<!-- 4. Recent Addresses Section (up to 5) -->
				{#if userLocation.recentAddresses.length > 0}
					<div class="space-y-2 pt-1">
						<div class="flex items-center justify-between px-1">
							<span class="text-[11px] font-bold text-slate-400 dark:text-slate-500 uppercase tracking-wider">
								{t('ui_recent_addresses')}
							</span>
							<button
								type="button"
								onclick={() => userLocation.clearRecentAddresses()}
								class="text-[11px] font-semibold text-slate-400 hover:text-rose-500 transition-colors cursor-pointer"
							>
								{t('ui_clear_2')}
							</button>
						</div>
						{#each userLocation.recentAddresses as rec (rec.address + rec.lat + rec.lng)}
							<button
								type="button"
								onclick={() => selectRecentAddress(rec)}
								class="w-full p-3 rounded-2xl border transition-all text-left flex items-center gap-3 cursor-pointer {userLocation.address === rec.address ? 'bg-[#00EB79]/5 border-[#00EB79] ring-1 ring-[#00EB79]/20' : 'bg-white dark:bg-slate-900 hover:bg-slate-50 dark:hover:bg-slate-800 border-slate-200 dark:border-slate-700/80'}"
							>
								<div class="w-8 h-8 rounded-xl bg-slate-100 dark:bg-slate-800 flex items-center justify-center text-slate-500 dark:text-slate-400 shrink-0">
									<Clock class="w-4 h-4" />
								</div>
								<div class="min-w-0 flex-1">
									<div class="text-xs font-bold text-slate-900 dark:text-white truncate">{rec.areaName || rec.address}</div>
									<div class="text-[11px] text-slate-500 dark:text-slate-400 truncate">{rec.address}</div>
								</div>
							</button>
						{/each}
					</div>
				{/if}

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
			<div class="p-3 bg-white dark:bg-slate-900 border-b border-slate-100 dark:border-slate-800 relative shrink-0 z-[1100]">
				<div class="relative flex items-center bg-white dark:bg-slate-900 rounded-2xl border border-slate-300 focus-within:border-[#00EB79] focus-within:ring-2 focus-within:ring-[#00EB79]/20 px-3 py-2 shadow-xs transition-all">
					<input
						type="text"
						value={searchAddressQuery}
						oninput={handleAddressInput}
						placeholder={t('enter_your_address')}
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
						<span class="whitespace-nowrap">{t('locate_me')}</span>
					</button>
				</div>

				<!-- Suggestions Dropdown -->
				{#if suggestions.length > 0}
					<div class="absolute left-3 right-3 top-14 bg-white dark:bg-slate-900 rounded-2xl shadow-xl border border-slate-200 dark:border-slate-700 overflow-hidden z-30 max-h-64 overflow-y-auto">
						{#each suggestions as item (item.lat + ',' + item.lng + item.title)}
							<button
								type="button"
								onclick={() => selectSuggestion(item)}
								class="w-full px-3.5 py-2.5 text-left hover:bg-slate-50 dark:hover:bg-slate-800 border-b border-slate-100 dark:border-slate-800 last:border-b-0 flex items-start gap-2.5 transition-colors cursor-pointer"
							>
								<MapPin class="w-4 h-4 text-[#00EB79] mt-0.5 shrink-0" />
								<span class="min-w-0">
									<span class="block text-xs font-bold text-slate-900 dark:text-white truncate">{item.title}</span>
									{#if item.subtitle}
										<span class="block text-[11px] text-slate-500 dark:text-slate-400 truncate">{item.subtitle}</span>
									{/if}
								</span>
							</button>
						{/each}
					</div>
				{:else if searchError}
					<div class="absolute left-3 right-3 top-14 bg-rose-50 dark:bg-rose-950/60 text-rose-700 dark:text-rose-300 rounded-2xl border border-rose-200 dark:border-rose-800 px-3.5 py-2.5 text-xs font-semibold z-30">
						{searchError}
					</div>
				{:else if searchedOnce && !isSearching && searchAddressQuery.trim().length >= 2}
					<div class="absolute left-3 right-3 top-14 bg-white dark:bg-slate-900 text-slate-600 dark:text-slate-300 rounded-2xl border border-slate-200 dark:border-slate-700 px-3.5 py-2.5 text-xs z-30">
						{t('ui_no_place_found_for_try_a_nearby_market_or_', { p0: searchAddressQuery.trim() })}
					</div>
				{/if}
				<!-- Quick-pick Saved & Recent Address Chips (1-click access from map view) -->
				{#if userLocation.savedAddresses.length > 0 || userLocation.recentAddresses.length > 0}
					<div class="mt-2 flex items-center gap-1.5 overflow-x-auto no-scrollbar pb-0.5">
						{#each userLocation.savedAddresses as addr (addr.id)}
							<button
								type="button"
								onclick={() => selectSavedAddress(addr)}
								title={addr.address}
								class="inline-flex items-center gap-1 px-2.5 py-1 rounded-full text-[11px] font-bold border shrink-0 transition-colors cursor-pointer {userLocation.address === addr.address
									? 'bg-[#00EB79]/15 border-[#00EB79] text-emerald-700 dark:text-[#00EB79]'
									: 'bg-slate-50 dark:bg-slate-800 border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-200 hover:border-[#00EB79]'}"
							>
								{#if addr.label === 'Home'}
									<Home class="w-3 h-3 text-[#00EB79]" />
								{:else if addr.label === 'Work'}
									<Briefcase class="w-3 h-3 text-[#00EB79]" />
								{:else}
									<Bookmark class="w-3 h-3 text-[#00EB79]" />
								{/if}
								<span>{addr.label}</span>
							</button>
						{/each}
						{#each userLocation.recentAddresses.slice(0, 5) as rec (rec.address + rec.lat + rec.lng)}
							<button
								type="button"
								onclick={() => selectRecentAddress(rec)}
								title={rec.address}
								class="inline-flex items-center gap-1 px-2.5 py-1 rounded-full text-[11px] font-semibold border shrink-0 max-w-[170px] transition-colors cursor-pointer {userLocation.address === rec.address
									? 'bg-[#00EB79]/15 border-[#00EB79] text-emerald-700 dark:text-[#00EB79]'
									: 'bg-white dark:bg-slate-900 border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-300 hover:border-[#00EB79]'}"
							>
								<Clock class="w-3 h-3 text-slate-400 shrink-0" />
								<span class="truncate">{rec.address}</span>
							</button>
						{/each}
					</div>
				{/if}
			</div>

			<!-- Live Map Container with Centered Delivery Pin -->
			<div class="relative w-full h-[340px] sm:h-[380px] bg-slate-100 dark:bg-slate-800 overflow-hidden">
				<!-- Leaflet Map Mount Point -->
				<div bind:this={mapContainer} class="w-full h-full" style="width: 100%; height: 100%;"></div>

				<!-- Top-Left Map Style Switcher (Map | Hybrid | Satellite | Dark) -->
				<div class="pointer-events-none absolute top-3 left-3 z-[1000]">
					<MapStyleSwitcher bind:value={mapStyle} compact={true} onchange={(s) => void applyLocationMapStyle(s)} />
				</div>

				<!-- Centered Pin & "We'll deliver here" Tooltip (Matching Image 2) -->
				<div class="absolute inset-0 pointer-events-none flex items-center justify-center z-[1000] -translate-y-4">
					<div class="flex flex-col items-center animate-in fade-in zoom-in-95 duration-150">
						<!-- Tooltip Callout Badge -->
						<div class="bg-[#244f77] text-white text-[11px] sm:text-xs font-bold px-3 py-1.5 rounded-lg shadow-lg flex items-center gap-1.5 whitespace-nowrap {isMapMoving ? 'opacity-70 scale-95' : 'opacity-100 scale-100'} transition-all">
							{#if isGeocoding}
								<Loader2 class="w-3 h-3 animate-spin text-white" />
								<span>{t('finding_address')}</span>
							{:else}
								<span>{t('well_deliver_here')}</span>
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
						<span class="truncate">{displayAddress || (t('selecting_location'))}</span>
					</div>
				</div>
			</div>

			<!-- Bottom Action Bar: Quick Save + "FIND RESTAURANTS" -->
			<div class="p-3 sm:p-4 bg-white dark:bg-slate-900 border-t border-slate-100 dark:border-slate-800 shrink-0 space-y-2.5">
				<div class="flex items-center justify-between gap-2 flex-wrap">
					<span class="text-[11px] font-bold text-slate-500 dark:text-slate-400 flex items-center gap-1">
						<Bookmark class="w-3.5 h-3.5 text-[#00EB79]" />
						{t('ui_save_as')}
					</span>
					<div class="flex items-center gap-1.5">
						{#each (['Home', 'Work', 'Other'] as const) as lbl}
							<button
								type="button"
								onclick={() => (saveAsLabel = saveAsLabel === lbl ? '' : lbl)}
								class="inline-flex items-center gap-1 px-2.5 py-1 rounded-full text-[11px] font-bold border transition-all cursor-pointer {saveAsLabel === lbl
									? 'bg-[#00EB79] border-[#00EB79] text-[#04110D]'
									: 'bg-slate-50 dark:bg-slate-800 border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-300 hover:border-[#00EB79]'}"
							>
								{#if lbl === 'Home'}
									<Home class="w-3 h-3" />
								{:else if lbl === 'Work'}
									<Briefcase class="w-3 h-3" />
								{:else}
									<MapPin class="w-3 h-3" />
								{/if}
								<span>{lbl}</span>
							</button>
						{/each}
					</div>
				</div>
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
