<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { userLocation } from '$lib/stores/location.svelte';
	import { toast } from 'svelte-sonner';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import * as AlertDialog from '$lib/components/ui/alert-dialog/index.js';
	import LeafletMap, { type MapMarker, type MapCircle } from '$lib/components/map/leaflet-map.svelte';
	import {
		MapPin,
		Crosshair,
		Save,
		Trash2,
		Radio,
		AlertTriangle,
		CheckCircle2,
		Loader2,
		Clock
	} from 'lucide-svelte';

	// ── Constants ──────────────────────────────────────────────────────
	const RADIUS_OPTIONS = [
		{ label: '1 km', value: 1000 },
		{ label: '2 km', value: 2000 },
		{ label: '3 km', value: 3000 },
		{ label: '5 km', value: 5000 }
	];

	const BD_LAT_MIN = 20.5, BD_LAT_MAX = 26.7;
	const BD_LNG_MIN = 88.0, BD_LNG_MAX = 92.7;

	// ── State ──────────────────────────────────────────────────────────
	let loading = $state(true);
	let saving = $state(false);
	let deleting = $state(false);
	let gpsLoading = $state(false);
	let pickMode = $state(true);

	// ── Confirmation dialogs ───────────────────────────────────────────
	let showSaveConfirm = $state(false);
	let showModeConfirm = $state(false);
	let pendingModeTarget = $state<'live_gps' | 'working_zone' | null>(null);

	// ── Pending shift cancellations ────────────────────────────────────
	let pendingCancellationCount = $state(0);

	// ── Search state ──────────────────────────────────────────────────
	let searchQuery = $state('');
	let searchResults = $state<Array<{ display_name: string; lat: string; lon: string }>>([]);
	let searchLoading = $state(false);
	let showDropdown = $state(false);
	let searchDebounce: ReturnType<typeof setTimeout> | null = null;

	let savedZone = $state<{
		has_zone: boolean;
		lat?: number;
		lng?: number;
		radius_m?: number;
		zone_name?: string;
		set_at?: string;
		location_mode?: 'live_gps' | 'working_zone';
	} | null>(null);

	let draftLat = $state<number | null>(null);
	let draftLng = $state<number | null>(null);
	let draftRadius = $state(2000);
	let draftName = $state('');

	// ── Location mode (live GPS vs saved Working Zone) ─────────────────
	let locationMode = $state<'live_gps' | 'working_zone'>('live_gps');
	let modeSwitching = $state(false);

	const bn = $derived(i18n.isBangla);

	const hasDraft = $derived(draftLat !== null && draftLng !== null);

	const activeZoneName = $derived(
		savedZone?.zone_name || (bn ? 'সেভ করা Working Zone' : 'your Working Zone')
	);

	const mapCenter = $derived<[number, number]>(
		draftLat !== null && draftLng !== null
			? [draftLat, draftLng]
			: savedZone?.lat
				? [savedZone.lat, savedZone.lng!]
				: [userLocation.lat, userLocation.lng]
	);

	const mapMarkers = $derived<MapMarker[]>(
		draftLat !== null && draftLng !== null
			? [{ id: 'draft', lat: draftLat, lng: draftLng, kind: 'pin', label: bn ? 'Working Zone' : 'Working Zone' }]
			: savedZone?.has_zone && savedZone.lat
				? [{ id: 'saved', lat: savedZone.lat, lng: savedZone.lng!, kind: 'pin', label: savedZone.zone_name || (bn ? 'সেভ করা জোন' : 'Saved Zone') }]
				: []
	);

	const mapCircles = $derived<MapCircle[]>(
		draftLat !== null && draftLng !== null
			? [{ id: 'draft-circle', lat: draftLat, lng: draftLng, radius: draftRadius, color: '#5B4DFF', fillColor: '#5B4DFF', fillOpacity: 0.1 }]
			: savedZone?.has_zone && savedZone.lat
				? [{ id: 'saved-circle', lat: savedZone.lat, lng: savedZone.lng!, radius: savedZone.radius_m || 2000, color: '#10b981', fillColor: '#10b981', fillOpacity: 0.1 }]
				: []
	);

	// ── Helpers ────────────────────────────────────────────────────────
	function isInsideBangladesh(lat: number, lng: number): boolean {
		return lat >= BD_LAT_MIN && lat <= BD_LAT_MAX && lng >= BD_LNG_MIN && lng <= BD_LNG_MAX;
	}

	function formatDate(iso?: string): string {
		if (!iso) return '';
		return new Date(iso).toLocaleDateString(bn ? 'bn-BD' : 'en-US', {
			day: 'numeric', month: 'short', year: 'numeric', hour: '2-digit', minute: '2-digit'
		});
	}

	function radiusLabel(m: number): string {
		return m >= 1000 ? `${m / 1000} km` : `${m} m`;
	}

	// ── Load saved zone ────────────────────────────────────────────────
	async function loadZone() {
		loading = true;
		try {
			const res = await api.get<typeof savedZone>('/logistics/drivers/me/working-zone');
			if (res.success && res.data) {
				savedZone = res.data;
				locationMode = res.data.location_mode || 'live_gps';
				if (res.data.has_zone && res.data.lat) {
					draftLat = res.data.lat;
					draftLng = res.data.lng!;
					draftRadius = res.data.radius_m || 2000;
					draftName = res.data.zone_name || '';
				}
			}
		} catch {
			// no zone set yet is fine
		} finally {
			loading = false;
		}
	}

	// ── Use GPS ────────────────────────────────────────────────────────
	function useGPS() {
		if (!navigator.geolocation) {
			toast.error(bn ? 'এই ডিভাইসে GPS সাপোর্ট নেই' : 'GPS not available on this device');
			return;
		}
		gpsLoading = true;
		navigator.geolocation.getCurrentPosition(
			(pos) => {
				const lat = pos.coords.latitude;
				const lng = pos.coords.longitude;
				if (!isInsideBangladesh(lat, lng)) {
					toast.error(bn ? 'লোকেশন বাংলাদেশের বাইরে' : 'Location is outside Bangladesh');
					gpsLoading = false;
					return;
				}
				draftLat = lat;
				draftLng = lng;
				pickMode = false;
				reverseGeocode(lat, lng);
				gpsLoading = false;
				toast.success(bn ? 'বর্তমান GPS লোকেশন সেট হয়েছে' : 'Current GPS location set');
			},
			(err) => {
				gpsLoading = false;
				toast.error(
					err.code === 1
						? (bn ? 'লোকেশন পারমিশন দেওয়া হয়নি' : 'Location permission denied')
						: (bn ? 'GPS লোকেশন পাওয়া যায়নি' : 'Could not get GPS location')
				);
			},
			{ enableHighAccuracy: true, timeout: 10000 }
		);
	}

	// ── Reverse geocode ────────────────────────────────────────────────
	async function reverseGeocode(lat: number, lng: number) {
		try {
			const r = await fetch(
				`https://nominatim.openstreetmap.org/reverse?lat=${lat}&lon=${lng}&format=json&accept-language=${bn ? 'bn' : 'en'}`,
				{ headers: { 'Accept-Language': bn ? 'bn' : 'en' } }
			);
			const data = await r.json();
			const addr = data?.address;
			if (addr) {
				draftName = [
					addr.suburb || addr.neighbourhood || addr.village,
					addr.city || addr.town || addr.county
				].filter(Boolean).join(', ').slice(0, 80);
			}
		} catch {
			// non-critical
		}
	}

	// ── Map click ─────────────────────────────────────────────────────
	function handleMapClick(lat: number, lng: number) {
		if (!pickMode) return;
		if (!isInsideBangladesh(lat, lng)) {
			toast.error(bn ? 'লোকেশন বাংলাদেশের বাইরে' : 'Location is outside Bangladesh');
			return;
		}
		draftLat = lat;
		draftLng = lng;
		reverseGeocode(lat, lng);
	}

	// ── Save ───────────────────────────────────────────────────────────
	async function saveZone() {
		if (!hasDraft) return;
		if (!isInsideBangladesh(draftLat!, draftLng!)) {
			toast.error(bn ? 'লোকেশন বাংলাদেশের বাইরে' : 'Location outside Bangladesh');
			return;
		}
		saving = true;
		try {
			const res = await api.put('/logistics/drivers/me/working-zone', {
				lat: draftLat,
				lng: draftLng,
				radius_m: draftRadius,
				zone_name: draftName.trim() || undefined
			});
			if (res.success) {
				toast.success(bn ? 'Working Zone সংরক্ষিত হয়েছে ✓' : 'Working Zone saved ✓');
				await loadZone();
				pickMode = false;
			} else {
				toast.error(res.error || res.message || (bn ? 'সংরক্ষণ ব্যর্থ' : 'Save failed'));
			}
		} catch {
			toast.error(bn ? 'সার্ভার ত্রুটি' : 'Server error');
		} finally {
			saving = false;
		}
	}

	// ── Delete ─────────────────────────────────────────────────────────
	async function clearZone() {
		if (!savedZone?.has_zone) return;
		const wasWorkingZoneMode = locationMode === 'working_zone';
		deleting = true;
		try {
			const res = await api.delete('/logistics/drivers/me/working-zone');
			if (res.success) {
				savedZone = { has_zone: false };
				draftLat = null;
				draftLng = null;
				draftName = '';
				draftRadius = 2000;
				if (wasWorkingZoneMode) {
					// The zone matching was using no longer exists — fall back to live GPS
					// automatically rather than leaving the rider matched against nothing.
					await setLocationMode(
						'live_gps',
						bn
							? 'Working Zone মুছে ফেলায় লাইভ GPS-এ ফিরিয়ে আনা হয়েছে'
							: 'Working Zone deleted — switched back to Live GPS'
					);
				} else {
					toast.success(bn ? 'Working Zone মুছে ফেলা হয়েছে' : 'Working Zone cleared');
				}
			} else {
				toast.error(res.error || (bn ? 'মোছা ব্যর্থ' : 'Delete failed'));
			}
		} catch {
			toast.error(bn ? 'সার্ভার ত্রুটি' : 'Server error');
		} finally {
			deleting = false;
		}
	}

	// ── Location mode switch ───────────────────────────────────────────
	async function setLocationMode(mode: 'live_gps' | 'working_zone', customSuccessMsg?: string) {
		if (mode === locationMode) return;
		if (mode === 'working_zone' && !savedZone?.has_zone) {
			toast.error(bn ? 'আগে একটা Working Zone সেভ করুন' : 'Save a Working Zone first');
			return;
		}
		modeSwitching = true;
		try {
			const res = await api.put<{
				has_zone: boolean;
				lat?: number;
				lng?: number;
				radius_m?: number;
				zone_name?: string;
				set_at?: string;
				location_mode?: 'live_gps' | 'working_zone';
			}>('/logistics/drivers/me/location-mode', { mode });
			if (res.success && res.data) {
				locationMode = res.data.location_mode || mode;
				toast.success(
					customSuccessMsg ||
						(mode === 'working_zone'
							? (bn ? 'সেভ করা লোকেশন থেকে অর্ডার আসবে ✓' : 'Orders will now match your saved location ✓')
							: (bn ? 'লাইভ GPS চালু হয়েছে ✓' : 'Live GPS enabled ✓'))
				);
			} else {
				toast.error(res.error || res.message || (bn ? 'মোড পরিবর্তন ব্যর্থ' : 'Failed to switch mode'));
			}
		} catch {
			toast.error(bn ? 'সার্ভার ত্রুটি' : 'Server error');
		} finally {
			modeSwitching = false;
		}
	}

	// ── Location search ───────────────────────────────────────────────
	function onSearchInput() {
		if (searchDebounce) clearTimeout(searchDebounce);
		const q = searchQuery.trim();
		if (q.length < 2) { searchResults = []; showDropdown = false; return; }
		searchDebounce = setTimeout(() => searchLocation(q), 350);
	}

	async function searchLocation(q: string) {
		searchLoading = true;
		showDropdown = false;
		try {
			const url = `https://nominatim.openstreetmap.org/search?q=${encodeURIComponent(q)}&format=json&countrycodes=bd&limit=5&accept-language=${bn ? 'bn' : 'en'}`;
			const r = await fetch(url, { headers: { 'Accept-Language': bn ? 'bn' : 'en' } });
			const data = await r.json();
			searchResults = Array.isArray(data) ? data : [];
			showDropdown = searchResults.length > 0;
		} catch {
			searchResults = [];
		} finally {
			searchLoading = false;
		}
	}

	function pickSearchResult(result: { display_name: string; lat: string; lon: string }) {
		const lat = parseFloat(result.lat);
		const lng = parseFloat(result.lon);
		if (!isInsideBangladesh(lat, lng)) {
			toast.error(bn ? 'লোকেশন বাংলাদেশের বাইরে' : 'Location is outside Bangladesh');
			return;
		}
		draftLat = lat;
		draftLng = lng;
		// shorten display name to city/area only
		const parts = result.display_name.split(',');
		draftName = parts.slice(0, 2).join(',').trim().slice(0, 80);
		searchQuery = draftName;
		showDropdown = false;
		pickMode = false;
	}

	// ── Load pending shift cancellations ──────────────────────────────
	async function loadPendingCancellations() {
		try {
			const res = await api.get<{ slots: Array<{ is_booked: boolean; booking_status?: string }> }>(
				'/logistics/drivers/shifts'
			);
			if (res.success && res.data?.slots) {
				pendingCancellationCount = res.data.slots.filter(
					(s) => s.is_booked && s.booking_status === 'cancellation_requested'
				).length;
			}
		} catch {
			// non-critical
		}
	}

	onMount(() => {
		loadZone();
		loadPendingCancellations();
	});
</script>

<svelte:head>
	<title>{bn ? 'Working Zone' : 'Working Zone'} | KAZI Rider</title>
</svelte:head>

<div class="max-w-2xl mx-auto space-y-5">

	<!-- Page Header -->
	<div class="flex items-start justify-between">
		<div>
			<h1 class="text-xl font-extrabold text-slate-900 tracking-tight">
				{bn ? 'Working Zone সেট করুন' : 'Set Working Zone'}
			</h1>
			<p class="text-sm text-slate-500 mt-0.5">
				{bn
					? 'GPS দুর্বল হলে এই zone থেকে dispatch হবে'
					: 'Dispatch uses this zone when GPS is unavailable'}
			</p>
		</div>
		{#if !loading}
			{#if savedZone?.has_zone}
				<Badge class="bg-emerald-50 text-emerald-700 border-emerald-200 font-bold text-xs px-2.5 py-1">
					<CheckCircle2 class="w-3 h-3 mr-1" />
					{bn ? 'Zone সেট আছে' : 'Zone Active'}
				</Badge>
			{:else}
				<Badge class="bg-slate-100 text-slate-500 border-slate-200 font-bold text-xs px-2.5 py-1">
					{bn ? 'Zone নেই' : 'No Zone'}
				</Badge>
			{/if}
		{/if}
	</div>

	<!-- Pending shift cancellation notice -->
	{#if pendingCancellationCount > 0}
		<a
			href="/rider/shifts"
			class="flex items-center gap-3 bg-amber-50 border border-amber-300 rounded-2xl p-3.5 hover:bg-amber-100 transition-colors"
		>
			<div class="w-8 h-8 rounded-xl bg-amber-100 flex items-center justify-center shrink-0">
				<Clock class="w-4 h-4 text-amber-600" />
			</div>
			<div class="flex-1 min-w-0">
				<p class="text-sm font-bold text-amber-900">
					{bn
						? `${pendingCancellationCount}টি শিফট বাতিলের অনুরোধ অপেক্ষমাণ`
						: `${pendingCancellationCount} shift cancellation request${pendingCancellationCount > 1 ? 's' : ''} pending`}
				</p>
				<p class="text-xs text-amber-700 mt-0.5">
					{bn ? 'অ্যাডমিন পর্যালোচনা করছেন — Shifts পেজে দেখুন' : 'Admin is reviewing — tap to view in Shifts'}
				</p>
			</div>
			<span class="text-amber-500 text-xs font-bold shrink-0">→</span>
		</a>
	{/if}

	<!-- Loading -->
	{#if loading}
		<div class="bg-white border border-slate-200/80 rounded-2xl p-8 flex items-center justify-center">
			<Loader2 class="w-6 h-6 animate-spin text-[#5B4DFF]" />
		</div>
	{:else}

		<!-- Location Mode Switch -->
		<div class="bg-white border border-slate-200/80 rounded-2xl p-4 space-y-3">
			<p class="text-xs font-bold text-slate-600 uppercase tracking-wide">
				{bn ? 'অর্ডার কীভাবে ম্যাচ হবে' : 'How your orders are matched'}
			</p>
			<div class="grid grid-cols-2 gap-1.5 p-1.5 bg-slate-100 rounded-2xl">
				<button
					type="button"
					onclick={() => { if (locationMode !== 'live_gps') { pendingModeTarget = 'live_gps'; showModeConfirm = true; } }}
					disabled={modeSwitching || locationMode === 'live_gps'}
					class="flex flex-col items-center gap-1 py-3 px-2 rounded-xl transition-all disabled:opacity-60 {locationMode ===
					'live_gps'
						? 'bg-white shadow-sm shadow-slate-200/80 text-[#5B4DFF]'
						: 'text-slate-500 hover:text-slate-700'}"
				>
					<Crosshair class="w-5 h-5" />
					<span class="text-sm font-bold">{bn ? '📍 লাইভ GPS' : 'Live GPS'}</span>
					<span class="text-[11px] font-medium opacity-70 text-center leading-tight">
						{bn ? 'ফোনের বর্তমান লোকেশন' : "Your phone's current location"}
					</span>
				</button>
				<button
					type="button"
					onclick={() => { if (locationMode !== 'working_zone' && savedZone?.has_zone) { pendingModeTarget = 'working_zone'; showModeConfirm = true; } }}
					disabled={modeSwitching || !savedZone?.has_zone || locationMode === 'working_zone'}
					class="flex flex-col items-center gap-1 py-3 px-2 rounded-xl transition-all disabled:opacity-60 {locationMode ===
					'working_zone'
						? 'bg-white shadow-sm shadow-slate-200/80 text-[#5B4DFF]'
						: !savedZone?.has_zone
							? 'text-slate-300 cursor-not-allowed'
							: 'text-slate-500 hover:text-slate-700'}"
				>
					<MapPin class="w-5 h-5" />
					<span class="text-sm font-bold">{bn ? '🗺️ সেভ করা লোকেশন' : 'Saved Location'}</span>
					<span class="text-[11px] font-medium opacity-70 text-center leading-tight">
						{bn ? 'Working Zone থেকে' : 'From your Working Zone'}
					</span>
				</button>
			</div>

			{#if !savedZone?.has_zone}
				<p class="text-[11px] text-amber-600 font-semibold flex items-center gap-1.5">
					<AlertTriangle class="w-3.5 h-3.5 shrink-0" />
					{bn ? 'আগে নিচে থেকে একটা Working Zone সেভ করুন' : 'Save a Working Zone below first'}
				</p>
			{/if}

			{#if modeSwitching}
				<div class="flex items-center gap-1.5 text-xs text-slate-400 font-medium">
					<Loader2 class="w-3.5 h-3.5 animate-spin" />
					{bn ? 'পরিবর্তন হচ্ছে...' : 'Switching...'}
				</div>
			{/if}
		</div>

		<!-- Current mode status banner -->
		{#if locationMode === 'working_zone'}
			<div class="bg-[#ECEAFE] border border-[#5B4DFF]/20 rounded-2xl p-3.5 flex items-start gap-2.5">
				<MapPin class="w-4 h-4 text-[#5B4DFF] shrink-0 mt-0.5" />
				<p class="text-[#4a3ee8] text-xs font-semibold leading-relaxed">
					{bn
						? `📍 আপনি এখন সেভ করা '${activeZoneName}' থেকে অর্ডার পাচ্ছেন — আপনার লাইভ অবস্থান উপেক্ষা করা হচ্ছে।`
						: `📍 You're currently matched by your saved '${activeZoneName}' — your live location is being ignored.`}
				</p>
			</div>
		{:else}
			<div class="bg-blue-50 border border-blue-200/80 rounded-2xl p-3.5 flex items-start gap-2.5">
				<CheckCircle2 class="w-4 h-4 text-blue-500 shrink-0 mt-0.5" />
				<p class="text-blue-800 text-xs font-semibold leading-relaxed">
					{bn
						? '✅ আপনি এখন লাইভ GPS থেকে অর্ডার পাচ্ছেন — আপনার ফোনের বর্তমান অবস্থান অনুযায়ী।'
						: "✅ You're currently matched by Live GPS — based on your phone's current location."}
				</p>
			</div>
		{/if}

		<!-- Saved Zone Info Card -->
		{#if savedZone?.has_zone && savedZone.lat}
			<div class="bg-emerald-50 border border-emerald-200/80 rounded-2xl p-4 flex items-start gap-3">
				<div class="w-9 h-9 rounded-xl bg-emerald-100 flex items-center justify-center shrink-0">
					<CheckCircle2 class="w-5 h-5 text-emerald-600" />
				</div>
				<div class="flex-1 min-w-0">
					<p class="font-bold text-emerald-900 text-sm">
						{savedZone.zone_name || (bn ? 'সেভ করা Working Zone' : 'Saved Working Zone')}
					</p>
					<p class="text-emerald-700 text-xs mt-0.5">
						{radiusLabel(savedZone.radius_m || 2000)} {bn ? 'ব্যাসার্ধ' : 'radius'}
						· {savedZone.lat.toFixed(4)}, {savedZone.lng?.toFixed(4)}
					</p>
					{#if savedZone.set_at}
						<p class="text-emerald-600 text-[11px] mt-0.5">{bn ? 'সেট করা হয়েছে' : 'Set on'}: {formatDate(savedZone.set_at)}</p>
					{/if}
				</div>
			</div>
		{:else}
			<div class="bg-amber-50 border border-amber-200/80 rounded-2xl p-4 flex items-start gap-3">
				<AlertTriangle class="w-5 h-5 text-amber-500 shrink-0 mt-0.5" />
				<p class="text-amber-800 text-sm">
					{bn
						? 'কোনো Working Zone সেট নেই। GPS দুর্বল হলে আপনাকে dispatch থেকে miss হতে পারে।'
						: 'No Working Zone set. You may miss dispatch opportunities when GPS is unavailable.'}
				</p>
			</div>
		{/if}

		<!-- Map -->
		<div class="bg-white border border-slate-200/80 rounded-2xl overflow-hidden">
			<div class="px-4 pt-4 pb-2 flex items-center justify-between">
				<p class="text-xs font-bold text-slate-600 uppercase tracking-wider">
					{bn ? 'লোকেশন' : 'Location'}
					{#if pickMode}
						<span class="ml-2 text-[#5B4DFF] font-semibold normal-case">
							— {bn ? 'ম্যাপে ট্যাপ করুন' : 'Tap on map to pick'}
						</span>
					{/if}
				</p>
				<button
					type="button"
					onclick={() => { pickMode = !pickMode; }}
					class="text-xs font-bold px-3 py-1.5 rounded-lg transition-colors {pickMode ? 'bg-[#5B4DFF] text-white' : 'bg-slate-100 text-slate-600 hover:bg-slate-200'}"
				>
					<MapPin class="w-3.5 h-3.5 inline mr-1" />
					{bn ? 'ম্যাপ থেকে বেছে নিন' : 'Pick from map'}
				</button>
			</div>
			<LeafletMap
				center={mapCenter}
				zoom={14}
				markers={mapMarkers}
				circles={mapCircles}
				fitBounds={false}
				height="h-72"
				onMapClick={handleMapClick}
			/>
		</div>

		<!-- Controls -->
		<div class="bg-white border border-slate-200/80 rounded-2xl p-4 space-y-4">

			<!-- Location search box -->
			<div class="relative">
				<label class="text-xs font-bold text-slate-600 uppercase tracking-wide block mb-2">
					{bn ? 'এলাকা খুঁজুন' : 'Search Location'}
				</label>
				<div class="relative">
					<input
						type="text"
						bind:value={searchQuery}
						oninput={onSearchInput}
						onblur={() => setTimeout(() => { showDropdown = false; }, 200)}
						placeholder={bn ? 'যেমন: ডোমার, নীলফামারী...' : 'e.g. Domar, Nilphamari...'}
						class="w-full pl-9 pr-3.5 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-sm font-medium text-slate-800 placeholder-slate-400 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30 focus:border-[#5B4DFF]"
					/>
					<MapPin class="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-slate-400 pointer-events-none" />
					{#if searchLoading}
						<Loader2 class="absolute right-3 top-1/2 -translate-y-1/2 w-4 h-4 animate-spin text-[#5B4DFF]" />
					{/if}
				</div>
				{#if showDropdown && searchResults.length > 0}
					<ul class="absolute z-50 left-0 right-0 mt-1 bg-white border border-slate-200 rounded-xl shadow-lg overflow-hidden">
						{#each searchResults as result}
							<li>
								<button
									type="button"
									class="w-full text-left px-3.5 py-2.5 text-sm text-slate-700 hover:bg-[#5B4DFF]/5 hover:text-[#5B4DFF] font-medium transition-colors border-b border-slate-100 last:border-0"
									onmousedown={() => pickSearchResult(result)}
								>
									<MapPin class="inline w-3.5 h-3.5 mr-1.5 text-slate-400" />
									{result.display_name}
								</button>
							</li>
						{/each}
					</ul>
				{/if}
			</div>

			<div class="flex items-center gap-2 text-xs text-slate-400">
				<div class="flex-1 h-px bg-slate-100"></div>
				<span>{bn ? 'অথবা' : 'or'}</span>
				<div class="flex-1 h-px bg-slate-100"></div>
			</div>

			<!-- GPS button -->
			<Button
				variant="outline"
				class="w-full justify-start gap-2 font-semibold rounded-xl border-slate-200"
				onclick={useGPS}
				disabled={gpsLoading}
			>
				{#if gpsLoading}
					<Loader2 class="w-4 h-4 animate-spin" />
				{:else}
					<Crosshair class="w-4 h-4 text-[#5B4DFF]" />
				{/if}
				{bn ? 'বর্তমান GPS লোকেশন ব্যবহার করুন' : 'Use my current GPS location'}
			</Button>

			<!-- Radius picker -->
			<div>
				<label class="text-xs font-bold text-slate-600 uppercase tracking-wide block mb-2">
					{bn ? 'কাজের ব্যাসার্ধ (Radius)' : 'Working Radius'}
				</label>
				<div class="grid grid-cols-4 gap-2">
					{#each RADIUS_OPTIONS as opt}
						<button
							type="button"
							onclick={() => (draftRadius = opt.value)}
							class="py-2 rounded-xl text-sm font-bold border transition-all {draftRadius === opt.value
								? 'bg-[#5B4DFF] text-white border-[#5B4DFF] shadow-sm shadow-[#5B4DFF]/20'
								: 'bg-slate-50 text-slate-600 border-slate-200 hover:border-[#5B4DFF]/40'}"
						>
							{opt.label}
						</button>
					{/each}
				</div>
			</div>

			<!-- Zone name -->
			<div>
				<label class="text-xs font-bold text-slate-600 uppercase tracking-wide block mb-2" for="zone-name">
					{bn ? 'এলাকার নাম (সার্চ থেকে auto-fill হবে)' : 'Zone Name (auto-filled from search)'}
				</label>
				<input
					id="zone-name"
					type="text"
					bind:value={draftName}
					placeholder={bn ? 'সার্চ করলে নাম চলে আসবে...' : 'Auto-filled when you search or tap the map...'}
					maxlength="80"
					class="w-full px-3.5 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-sm font-medium text-slate-800 placeholder-slate-400 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30 focus:border-[#5B4DFF]"
				/>
			</div>

			<!-- Draft coords display -->
			{#if hasDraft}
				<div class="flex items-center gap-2 px-3 py-2 bg-slate-50 rounded-xl border border-slate-200/80">
					<Radio class="w-4 h-4 text-[#5B4DFF] shrink-0" />
					<span class="text-xs font-mono text-slate-600">
						{draftLat?.toFixed(5)}, {draftLng?.toFixed(5)}
					</span>
					<span class="ml-auto text-xs font-bold text-slate-500">{radiusLabel(draftRadius)}</span>
				</div>
			{/if}
		</div>

		<!-- Action buttons -->
		<div class="flex gap-3">
			<Button
				class="flex-1 bg-[#5B4DFF] hover:bg-[#4a3ee8] text-white font-bold rounded-xl shadow-sm shadow-[#5B4DFF]/20"
				onclick={() => { if (hasDraft) showSaveConfirm = true; }}
				disabled={!hasDraft || saving}
			>
				{#if saving}
					<Loader2 class="w-4 h-4 mr-2 animate-spin" />
				{:else}
					<Save class="w-4 h-4 mr-2" />
				{/if}
				{bn ? 'Working Zone সংরক্ষণ করুন' : 'Save Working Zone'}
			</Button>

			{#if savedZone?.has_zone}
				<Button
					variant="outline"
					class="border-rose-200 text-rose-600 hover:bg-rose-50 font-bold rounded-xl px-4"
					onclick={clearZone}
					disabled={deleting}
				>
					{#if deleting}
						<Loader2 class="w-4 h-4 animate-spin" />
					{:else}
						<Trash2 class="w-4 h-4" />
					{/if}
				</Button>
			{/if}
		</div>

		<!-- Explainer card -->
		<div class="bg-slate-50 border border-slate-200/80 rounded-2xl p-4 space-y-2">
			<p class="text-xs font-bold text-slate-700">
				{bn ? 'এটা কীভাবে কাজ করে?' : 'How does this work?'}
			</p>
			<ul class="space-y-1.5 text-xs text-slate-600">
				<li class="flex items-start gap-2">
					<span class="w-5 h-5 rounded-full bg-emerald-100 text-emerald-700 font-bold text-[10px] flex items-center justify-center shrink-0 mt-0.5">1</span>
					{bn ? 'GPS সিগন্যাল ভালো থাকলে আপনার real GPS location ব্যবহার হবে।' : 'When GPS is strong, your real-time GPS location is used for dispatch.'}
				</li>
				<li class="flex items-start gap-2">
					<span class="w-5 h-5 rounded-full bg-amber-100 text-amber-700 font-bold text-[10px] flex items-center justify-center shrink-0 mt-0.5">2</span>
					{bn ? 'GPS দুর্বল বা 5 মিনিটের বেশি আপডেট না হলে আপনার সেট করা zone ব্যবহার হবে।' : 'If GPS is stale (>5 min), the system falls back to your saved Working Zone.'}
				</li>
				<li class="flex items-start gap-2">
					<span class="w-5 h-5 rounded-full bg-[#ECEAFE] text-[#5B4DFF] font-bold text-[10px] flex items-center justify-center shrink-0 mt-0.5">3</span>
					{bn ? 'Zone set না থাকলে শুধু real-time GPS কাজ করবে।' : 'Without a Zone, only real-time GPS is used — no fallback.'}
				</li>
			</ul>
		</div>

	{/if}
</div>

<!-- Save zone confirmation dialog -->
<AlertDialog.Root bind:open={showSaveConfirm}>
	<AlertDialog.Content>
		<AlertDialog.Header>
			<AlertDialog.Title>
				{bn ? 'Working Zone সংরক্ষণ করবেন?' : 'Save Working Zone?'}
			</AlertDialog.Title>
			<AlertDialog.Description>
				{#if savedZone?.has_zone}
					{bn
						? 'আপনার আগের Working Zone পরিবর্তন হয়ে যাবে এবং নতুন লোকেশন থেকে অর্ডার dispatch হবে।'
						: 'Your previous Working Zone will be replaced. Orders will dispatch from the new location.'}
				{:else}
					{bn
						? 'এই লোকেশনটি আপনার Working Zone হিসেবে সংরক্ষিত হবে।'
						: 'This location will be saved as your Working Zone.'}
				{/if}
			</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer>
			<AlertDialog.Cancel onclick={() => (showSaveConfirm = false)}>
				{bn ? 'বাতিল' : 'Cancel'}
			</AlertDialog.Cancel>
			<AlertDialog.Action
				onclick={() => {
					showSaveConfirm = false;
					saveZone();
				}}
			>
				{bn ? 'হ্যাঁ, সংরক্ষণ করুন' : 'Yes, save'}
			</AlertDialog.Action>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>

<!-- Mode switch confirmation dialog -->
<AlertDialog.Root bind:open={showModeConfirm}>
	<AlertDialog.Content>
		<AlertDialog.Header>
			<AlertDialog.Title>
				{#if pendingModeTarget === 'working_zone'}
					{bn ? 'সেভ করা লোকেশনে যাবেন?' : 'Switch to Saved Location?'}
				{:else}
					{bn ? 'লাইভ GPS-এ ফিরবেন?' : 'Switch to Live GPS?'}
				{/if}
			</AlertDialog.Title>
			<AlertDialog.Description>
				{#if pendingModeTarget === 'working_zone'}
					{bn
						? `আপনার লাইভ GPS উপেক্ষা করা হবে এবং সেভ করা '${activeZoneName}' থেকে অর্ডার আসবে।`
						: `Your live GPS will be ignored. Orders will match from your saved '${activeZoneName}'.`}
				{:else}
					{bn
						? 'আপনার ফোনের বর্তমান অবস্থান অনুযায়ী অর্ডার dispatch হবে।'
						: "Orders will dispatch based on your phone's current GPS location."}
				{/if}
			</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer>
			<AlertDialog.Cancel onclick={() => (showModeConfirm = false)}>
				{bn ? 'বাতিল' : 'Cancel'}
			</AlertDialog.Cancel>
			<AlertDialog.Action
				onclick={() => {
					showModeConfirm = false;
					if (pendingModeTarget) setLocationMode(pendingModeTarget);
					pendingModeTarget = null;
				}}
			>
				{bn ? 'হ্যাঁ, পরিবর্তন করুন' : 'Yes, switch'}
			</AlertDialog.Action>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>
