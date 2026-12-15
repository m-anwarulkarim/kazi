<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { country } from '$lib/stores/country.svelte';
	import { getCountryPlaceholders } from '$lib/utils/country-placeholders';
	import {
		createMapBaseLayer,
		getSavedMapStyle,
		type MapStyleKey
	} from '$lib/utils/vps-map';
	import MapStyleSwitcher from './MapStyleSwitcher.svelte';
	import AddressSearch, { type AddressSuggestion } from '$lib/components/shared/address-search.svelte';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import { MapPin, Search, Crosshair, Loader2 } from 'lucide-svelte';

	interface Props {
		address?: string;
		postcode?: string;
		city?: string;
		lat?: number | null;
		lng?: number | null;
		countryCode?: string;
		compact?: boolean;
		showAddressInput?: boolean;
		showCityPostcode?: boolean;
		addressPlaceholder?: string;
		oncountrychange?: (code: string) => void;
	}

	let {
		address = $bindable(''),
		postcode = $bindable(''),
		city = $bindable(''),
		lat = $bindable<number | null>(null),
		lng = $bindable<number | null>(null),
		countryCode = '',
		compact = false,
		showAddressInput = true,
		showCityPostcode = true,
		addressPlaceholder = 'Street address, house, road, area...',
		oncountrychange
	}: Props = $props();

	let mapContainer = $state<HTMLDivElement | null>(null);
	let mapStyle = $state<MapStyleKey>(getSavedMapStyle('hybrid'));
	let searching = $state(false);
	let locating = $state(false);
	let reverseLoading = $state(false);
	let latInput = $state('');
	let lngInput = $state('');

	let LRef: any = null;
	let mapInstance: any = null;
	let baseLayer: any = null;
	let marker: any = null;
	let layerGen = 0;

	const effectiveCountry = $derived((countryCode || country.code || 'BD').toUpperCase());

	function fallbackCenter(): [number, number] {
		const defLat = country.current?.default_lat;
		const defLng = country.current?.default_lng;
		if (typeof defLat === 'number' && typeof defLng === 'number' && Number.isFinite(defLat) && Number.isFinite(defLng)) {
			return [defLat, defLng];
		}
		if (effectiveCountry === 'GB') return [51.5074, -0.1278];
		if (effectiveCountry === 'US') return [40.7128, -74.006];
		return [23.8103, 90.4125];
	}

	function hasValidCoords(la: number | null | undefined, lo: number | null | undefined): boolean {
		return (
			la != null &&
			lo != null &&
			typeof la === 'number' &&
			typeof lo === 'number' &&
			Number.isFinite(la) &&
			Number.isFinite(lo) &&
			la >= -90 &&
			la <= 90 &&
			lo >= -180 &&
			lo <= 180
		);
	}

	$effect(() => {
		latInput = hasValidCoords(lat, lng) ? Number(lat).toFixed(6) : '';
		lngInput = hasValidCoords(lat, lng) ? Number(lng).toFixed(6) : '';
	});

	async function applyBaseLayer(style: MapStyleKey) {
		if (!LRef || !mapInstance) return;
		const gen = ++layerGen;
		const nextLayer = await createMapBaseLayer(LRef, style, { countryCode: effectiveCountry });
		if (gen !== layerGen || !mapInstance) return;
		if (baseLayer) {
			try {
				mapInstance.removeLayer(baseLayer);
			} catch {}
		}
		baseLayer = nextLayer;
		if (typeof baseLayer?.on === 'function' && (style === 'hybrid' || style === 'satellite')) {
			let errorCount = 0;
			let fellBack = false;
			baseLayer.on('tileerror', () => {
				errorCount += 1;
				if (!fellBack && errorCount >= 3 && mapInstance && LRef) {
					fellBack = true;
					try {
						mapInstance.removeLayer(baseLayer);
					} catch {}
					baseLayer = LRef.tileLayer('https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png', {
						maxZoom: 19,
						attribution: '&copy; OpenStreetMap contributors'
					});
					baseLayer.addTo(mapInstance);
				}
			});
		}
		baseLayer.addTo(mapInstance);
	}

	function createCustomPinIcon() {
		return LRef.divIcon({
			className: 'kazi-map-pin-icon',
			html: `<div style="position:relative;width:30px;height:40px;filter:drop-shadow(0 3px 6px rgba(15,23,42,0.35));">
				<svg viewBox="0 0 30 40" width="30" height="40" fill="none" xmlns="http://www.w3.org/2000/svg">
					<path d="M15 1C7.268 1 1 7.268 1 15c0 9.75 12.1 22.35 13.3 23.58a1 1 0 0 0 1.4 0C16.9 37.35 29 24.75 29 15 29 7.268 22.732 1 15 1Z" fill="#5B4DFF" stroke="#FFFFFF" stroke-width="2"/>
					<circle cx="15" cy="14.5" r="5" fill="#FFFFFF"/>
				</svg>
			</div>`,
			iconSize: [30, 40],
			iconAnchor: [15, 40],
			popupAnchor: [0, -36]
		});
	}

	function placeOrMoveMarker(newLat: number, newLng: number, panMap = true) {
		if (!LRef || !mapInstance) return;
		if (!marker) {
			marker = LRef.marker([newLat, newLng], {
				draggable: true,
				icon: createCustomPinIcon()
			}).addTo(mapInstance);
			marker.on('dragend', () => {
				const pos = marker.getLatLng();
				lat = Number(pos.lat.toFixed(6));
				lng = Number(pos.lng.toFixed(6));
				// Preserve already-entered street address when fine-tuning the pin (e.g. back entrance).
				// Only auto-fill via reverse geocode when the address field is empty.
				if (!address.trim()) {
					void reverseGeocode(lat, lng);
				}
			});
		} else {
			marker.setLatLng([newLat, newLng]);
		}
		if (panMap) {
			const targetZoom = Math.max(mapInstance.getZoom() || 15, 16);
			mapInstance.setView([newLat, newLng], targetZoom, { animate: true });
		}
	}

	async function reverseGeocode(la: number, lo: number) {
		reverseLoading = true;
		try {
			const res = await api.get<{
				address?: string;
				full_address?: string;
				display_name?: string;
				postcode?: string;
				postal_code?: string;
				city?: string;
				town?: string;
				village?: string;
				country_code?: string;
			}>(`/logistics/geocode/reverse?lat=${encodeURIComponent(la)}&lng=${encodeURIComponent(lo)}`);
			const d = res.data;
			if (res.success && d) {
				const resolvedAddr = d.full_address || d.address || d.display_name || '';
				if (resolvedAddr) address = resolvedAddr;
				const resolvedPostcode = d.postcode || d.postal_code || '';
				if (resolvedPostcode) postcode = resolvedPostcode.toUpperCase();
				const resolvedCity = d.city || d.town || d.village || '';
				if (resolvedCity) city = resolvedCity;
				if (d.country_code && oncountrychange) {
					oncountrychange(String(d.country_code).toUpperCase());
				}
			}
		} catch {
			// Reverse geocode is best-effort
		} finally {
			reverseLoading = false;
		}
	}

	function handleAutocompleteSelect(place: AddressSuggestion) {
		address = place.display_name;
		if (place.city) city = place.city;
		if (place.postcode) postcode = place.postcode.toUpperCase();
		if (place.country_code && oncountrychange) {
			oncountrychange(String(place.country_code).toUpperCase());
		}
		if (hasValidCoords(place.lat, place.lng)) {
			lat = Number(place.lat.toFixed(6));
			lng = Number(place.lng.toFixed(6));
			placeOrMoveMarker(lat, lng, true);
		}
	}

	async function lookupAddress() {
		const pc = postcode.trim();
		const q = [address.trim(), city.trim(), pc].filter(Boolean).join(', ');
		if (!q) {
			toast.error('Enter an address, city, or postcode first');
			return;
		}
		searching = true;
		try {
			if (pc) {
				const pcRes = await api.get<{
					results?: { lat: number; lng: number; postcode?: string; admin_district?: string; city?: string }[];
				}>(`/geo/postcode/search?q=${encodeURIComponent(pc)}`);
				const first = pcRes.data?.results?.[0];
				if (first && first.lat != null && first.lng != null) {
					lat = Number(Number(first.lat).toFixed(6));
					lng = Number(Number(first.lng).toFixed(6));
					if (first.postcode) postcode = first.postcode.toUpperCase();
					if (!city.trim() && (first.city || first.admin_district)) {
						city = first.city || first.admin_district || '';
					}
					placeOrMoveMarker(lat, lng, true);
					toast.success(`Matched postcode ${postcode}`);
					return;
				}
			}

			const geoRes = await api.get<AddressSuggestion[]>(
				`/logistics/geocode?q=${encodeURIComponent(q)}&country=${encodeURIComponent(effectiveCountry)}`
			);
			const hit = Array.isArray(geoRes.data) ? geoRes.data[0] : null;
			if (hit && hit.lat != null && hit.lng != null) {
				handleAutocompleteSelect(hit);
				toast.success(`Location pinned (${Number(hit.lat).toFixed(4)}, ${Number(hit.lng).toFixed(4)})`);
			} else {
				toast.info('Location not found — click directly on the map to drop a pin.');
			}
		} catch {
			toast.info('Lookup unavailable — click directly on the map to drop a pin.');
		} finally {
			searching = false;
		}
	}

	function detectCurrentGps() {
		if (typeof navigator === 'undefined' || !navigator.geolocation) {
			toast.error('Browser GPS is not available');
			return;
		}
		locating = true;
		navigator.geolocation.getCurrentPosition(
			(pos) => {
				lat = Number(pos.coords.latitude.toFixed(6));
				lng = Number(pos.coords.longitude.toFixed(6));
				placeOrMoveMarker(lat, lng, true);
				void reverseGeocode(lat, lng);
				locating = false;
				toast.success('GPS location detected');
			},
			() => {
				locating = false;
				toast.error('Unable to access GPS location');
			},
			{ enableHighAccuracy: true, timeout: 10000 }
		);
	}

	function applyManualCoords() {
		const la = parseFloat(latInput);
		const lo = parseFloat(lngInput);
		if (hasValidCoords(la, lo)) {
			lat = Number(la.toFixed(6));
			lng = Number(lo.toFixed(6));
			placeOrMoveMarker(lat, lng, true);
		}
	}

	// Sync external prop changes (e.g. when switching which entity is edited in a modal)
	$effect(() => {
		if (mapInstance && hasValidCoords(lat, lng)) {
			placeOrMoveMarker(lat as number, lng as number, true);
		}
	});

	onMount(() => {
		let cancelled = false;
		let resizeObserver: ResizeObserver | null = null;
		(async () => {
			if (!mapContainer) return;
			const L = (await import('leaflet')).default;
			await import('leaflet/dist/leaflet.css');
			if (cancelled || !mapContainer) return;
			LRef = L;

			const initialCenter: [number, number] = hasValidCoords(lat, lng)
				? [lat as number, lng as number]
				: fallbackCenter();
			const initialZoom = hasValidCoords(lat, lng) ? 16 : 12;

			mapInstance = L.map(mapContainer, {
				center: initialCenter,
				zoom: initialZoom,
				zoomControl: true
			});

			await applyBaseLayer(mapStyle);

			if (hasValidCoords(lat, lng)) {
				placeOrMoveMarker(lat as number, lng as number, false);
			}

			mapInstance.on('click', (e: any) => {
				const newLat = Number(e.latlng.lat.toFixed(6));
				const newLng = Number(e.latlng.lng.toFixed(6));
				lat = newLat;
				lng = newLng;
				placeOrMoveMarker(newLat, newLng, false);
				if (!address.trim()) {
					void reverseGeocode(newLat, newLng);
				}
			});

			const syncSize = () => {
				try {
					mapInstance?.invalidateSize({ animate: false });
				} catch {}
			};
			setTimeout(syncSize, 150);
			setTimeout(syncSize, 350);

			if (typeof ResizeObserver !== 'undefined' && mapContainer) {
				resizeObserver = new ResizeObserver(() => {
					syncSize();
				});
				resizeObserver.observe(mapContainer);
			}
		})();

		return () => {
			cancelled = true;
			try {
				resizeObserver?.disconnect();
			} catch {}
			resizeObserver = null;
			try {
				mapInstance?.remove();
			} catch {}
			mapInstance = null;
			marker = null;
			baseLayer = null;
		};
	});
</script>

<div class="space-y-3">
	{#if showAddressInput}
		<div class="space-y-2">
			<div class="flex items-center justify-between gap-2 flex-wrap">
				<span class="inline-flex items-center gap-1.5 text-xs font-bold text-slate-700 dark:text-slate-200">
					<MapPin class="w-3.5 h-3.5 text-emerald-600" />
					Address & Map Pin
					{#if reverseLoading}
						<Loader2 class="w-3 h-3 animate-spin text-emerald-600" />
					{/if}
				</span>
				<div class="flex items-center gap-1.5">
					<Button
						type="button"
						variant="outline"
						size="sm"
						disabled={searching}
						onclick={lookupAddress}
						class="h-7 px-2.5 rounded-lg text-[11px] font-bold gap-1 cursor-pointer"
					>
						{#if searching}
							<Loader2 class="w-3 h-3 animate-spin" />
						{:else}
							<Search class="w-3 h-3" />
						{/if}
						Find on Map
					</Button>
					<Button
						type="button"
						variant="outline"
						size="sm"
						disabled={locating}
						onclick={detectCurrentGps}
						class="h-7 px-2.5 rounded-lg text-[11px] font-bold gap-1 text-emerald-700 border-emerald-200 hover:bg-emerald-50 cursor-pointer"
					>
						{#if locating}
							<Loader2 class="w-3 h-3 animate-spin" />
						{:else}
							<Crosshair class="w-3 h-3" />
						{/if}
						Use GPS
					</Button>
				</div>
			</div>

			<AddressSearch
				bind:value={address}
				countryCode={effectiveCountry}
				biasLat={hasValidCoords(lat, lng) ? (lat as number) : undefined}
				biasLng={hasValidCoords(lat, lng) ? (lng as number) : undefined}
				placeholder={addressPlaceholder}
				onselect={handleAutocompleteSelect}
				inputClass="w-full h-9 pl-8 pr-8 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-900 dark:text-white text-xs"
			/>
		</div>
	{/if}

	{#if showCityPostcode}
		<div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
			<div>
				<span class="block text-[11px] font-bold text-slate-600 dark:text-slate-300 mb-1">City / Town</span>
				<Input
					type="text"
					bind:value={city}
					placeholder={`e.g. ${getCountryPlaceholders(countryCode || country.code, country.current).city}`}
					class="h-9 text-xs bg-white dark:bg-slate-900"
				/>
			</div>
			<div>
				<span class="block text-[11px] font-bold text-slate-600 dark:text-slate-300 mb-1">{country.current.config.postcode_label ?? 'Postcode / ZIP'}</span>
				<Input
					type="text"
					bind:value={postcode}
					placeholder={`e.g. ${getCountryPlaceholders(countryCode || country.code, country.current).postcode}`}
					class="h-9 text-xs font-mono uppercase bg-white dark:bg-slate-900"
				/>
			</div>
		</div>
	{/if}

	<!-- Interactive Map Canvas -->
	<div class="relative rounded-2xl overflow-hidden border border-slate-200 dark:border-slate-700 {compact ? 'h-48' : 'h-60'}">
		<div bind:this={mapContainer} class="w-full h-full z-0"></div>
		<div class="absolute bottom-2.5 left-2.5 z-[500] max-w-[calc(100%-1.25rem)]">
			<MapStyleSwitcher bind:value={mapStyle} onchange={applyBaseLayer} compact />
		</div>
		<div class="absolute top-2.5 right-2.5 z-[500] px-2.5 py-1 rounded-lg bg-white/90 dark:bg-slate-900/90 backdrop-blur-xs border border-slate-200/80 dark:border-slate-700 text-[10px] font-semibold text-slate-600 dark:text-slate-300 shadow-xs pointer-events-none">
			Click map or drag pin to set exact location
		</div>
	</div>

	<!-- Manual Lat / Lng Readout + Optional Pin Reverse-Geocode -->
	<div class="space-y-2">
		<div class="grid grid-cols-2 gap-2.5">
			<div>
				<span class="block text-[10px] font-semibold text-slate-500 mb-1">Latitude</span>
				<Input
					type="text"
					bind:value={latInput}
					onblur={applyManualCoords}
					placeholder={`e.g. ${getCountryPlaceholders(countryCode || country.code, country.current).lat}`}
					class="h-8 text-xs font-mono bg-white dark:bg-slate-900"
				/>
			</div>
			<div>
				<span class="block text-[10px] font-semibold text-slate-500 mb-1">Longitude</span>
				<Input
					type="text"
					bind:value={lngInput}
					onblur={applyManualCoords}
					placeholder={`e.g. ${getCountryPlaceholders(countryCode || country.code, country.current).lng}`}
					class="h-8 text-xs font-mono bg-white dark:bg-slate-900"
				/>
			</div>
		</div>
		{#if hasValidCoords(lat, lng)}
			<div class="flex items-center justify-between gap-2 flex-wrap">
				<span class="text-[10px] text-slate-400">
					Dragging the pin updates coordinates only (keeps your address intact).
				</span>
				<Button
					type="button"
					variant="outline"
					size="sm"
					disabled={reverseLoading}
					onclick={() => void reverseGeocode(lat as number, lng as number)}
					class="h-7 px-2.5 rounded-lg text-[11px] font-bold gap-1 text-slate-600 dark:text-slate-300 border-slate-200 dark:border-slate-700 hover:bg-slate-50 dark:hover:bg-slate-800 cursor-pointer"
					title="Replace the address text with the reverse-geocoded address at the current pin"
				>
					{#if reverseLoading}
						<Loader2 class="w-3 h-3 animate-spin" />
					{:else}
						<MapPin class="w-3 h-3" />
					{/if}
					Refresh address from pin
				</Button>
			</div>
		{/if}
	</div>
</div>
