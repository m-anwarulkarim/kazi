<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n, formatNumber, t } from '$lib/i18n/index.svelte.js';
	import { userLocation } from '$lib/stores/location.svelte';
	import { country } from '$lib/stores/country.svelte';
	import { getCountryPlaceholders } from '$lib/utils/country-placeholders';
	import { isValidCoordinate } from '$lib/utils/geo';
	import { toast } from 'svelte-sonner';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import * as AlertDialog from '$lib/components/ui/alert-dialog/index.js';
	import LeafletMap, {
		type MapMarker,
		type MapCircle,
		type MapPolygon
	} from '$lib/components/map/leaflet-map.svelte';
	import RiderAssignedZoneCard, {
		type AssignedZone,
		type ReturnPoint,
		type ExcludedArea,
		type ZoneRoad,
		type ZoneStats
	} from './RiderAssignedZoneCard.svelte';
	import {
		MapPin,
		Crosshair,
		Save,
		Trash2,
		Radio,
		AlertTriangle,
		CheckCircle2,
		Loader2,
		Clock,
		Pill,
		Compass,
		Search,
		Navigation,
		Store,
		Bike,
		Info,
		X
	} from 'lucide-svelte';

	// ── State ──────────────────────────────────────────────────────────
	let loading = $state(true);
	let overviewLoading = $state(true);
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

	// ── Saved Working Zone state ──────────────────────────────────────
	let savedZone = $state<{
		has_zone: boolean;
		lat?: number;
		lng?: number;
		radius_m?: number;
		zone_name?: string;
		set_at?: string;
		location_mode?: 'live_gps' | 'working_zone';
		is_pharmacy_24_7?: boolean;
	} | null>(null);

	// ── Admin-Assigned Zone Overview state ────────────────────────────
	let assignedZone = $state<AssignedZone | null>(null);
	let assignedRP = $state<ReturnPoint | null>(null);
	let zoneReturnPoints = $state<ReturnPoint[]>([]);
	let excludedAreas = $state<ExcludedArea[]>([]);
	let zoneRoads = $state<ZoneRoad[]>([]);
	let zoneStats = $state<ZoneStats | null>(null);

	let draftLat = $state<number | null>(null);
	let draftLng = $state<number | null>(null);
	let draftRadius = $state(2000);
	let draftName = $state('');
	let manualFocus = $state<[number, number] | null>(null);

	// ── Location mode (live GPS vs saved Working Zone) ─────────────────
	let locationMode = $state<'live_gps' | 'working_zone'>('live_gps');
	let modeSwitching = $state(false);
	let isPharmacy247 = $state(false);
	let pharmacy247Saving = $state(false);

	const bn = $derived(i18n.isBangla);
	const hasDraft = $derived(draftLat !== null && draftLng !== null);
	const activeZoneName = $derived(savedZone?.zone_name || t('your_working_zone'));

	// Parse GeoJSON polygon from admin-assigned zone so the rider sees their real boundary on the map
	function parseGeoJSONPolygon(raw?: string): [number, number][] {
		if (!raw) return [];
		try {
			const g = JSON.parse(raw);
			const ring =
				g?.type === 'Polygon'
					? g.coordinates?.[0]
					: g?.type === 'MultiPolygon'
						? g.coordinates?.[0]?.[0]
						: null;
			if (!Array.isArray(ring)) return [];
			return ring
				.map((pt: any) =>
					Array.isArray(pt) && pt.length >= 2 && Number.isFinite(pt[1]) && Number.isFinite(pt[0])
						? ([Number(pt[1]), Number(pt[0])] as [number, number])
						: null
				)
				.filter((p: [number, number] | null): p is [number, number] => p !== null);
		} catch {
			return [];
		}
	}

	const mapPolygons = $derived.by<MapPolygon[]>(() => {
		if (!assignedZone?.boundary_geojson) return [];
		const pts = parseGeoJSONPolygon(assignedZone.boundary_geojson);
		if (pts.length < 3) return [];
		return [
			{
				id: `assigned-zone-${assignedZone.id}`,
				points: pts,
				color: '#10B981',
				fillColor: '#10B981',
				fillOpacity: 0.16,
				popup: `${assignedZone.name} · ${assignedZone.city_name}`
			}
		];
	});

	const mapCenter = $derived<[number, number]>(
		manualFocus
			? manualFocus
			: draftLat !== null && draftLng !== null
				? [draftLat, draftLng]
				: savedZone?.lat
					? [savedZone.lat, savedZone.lng!]
					: assignedZone?.lat
						? [assignedZone.lat, assignedZone.lng]
						: [userLocation.lat, userLocation.lng]
	);

	const mapMarkers = $derived.by<MapMarker[]>(() => {
		const out: MapMarker[] = [];
		// Return Points / Staging Hubs in the rider's zone
		for (const rp of zoneReturnPoints) {
			if (Number.isFinite(rp.lat) && Number.isFinite(rp.lng)) {
				out.push({
					id: `rp-${rp.id}`,
					lat: rp.lat,
					lng: rp.lng,
					kind: 'rider',
					color: rp.is_assigned ? '#F59E0B' : '#6366F1',
					label: bn && rp.name_bn ? rp.name_bn : rp.name,
					popup: rp.is_assigned
						? `Your Return Point: ${rp.name}`
						: rp.name
				});
			}
		}
		// Working Zone Pin (draggable!)
		if (draftLat !== null && draftLng !== null) {
			out.push({
				id: 'draft',
				lat: draftLat,
				lng: draftLng,
				kind: 'pin',
				color: '#10B981',
				draggable: true,
				label: draftName || ('Working Zone')
			});
		} else if (savedZone?.has_zone && savedZone.lat) {
			out.push({
				id: 'saved',
				lat: savedZone.lat,
				lng: savedZone.lng!,
				kind: 'pin',
				color: '#10B981',
				draggable: true,
				label: savedZone.zone_name || ('Saved Zone')
			});
		}
		return out;
	});

	const mapCircles = $derived<MapCircle[]>([]);

	// ── Helpers ────────────────────────────────────────────────────────
	function formatDate(iso?: string): string {
		if (!iso) return '';
		return new Date(iso).toLocaleDateString(bn ? 'bn-BD' : 'en-US', {
			day: 'numeric',
			month: 'short',
			year: 'numeric',
			hour: '2-digit',
			minute: '2-digit'
		});
	}

	// ── Load saved zone + assigned zone overview ──────────────────────
	async function loadZone() {
		loading = true;
		try {
			const res = await api.get<typeof savedZone>('/logistics/drivers/me/working-zone');
			if (res.success && res.data) {
				savedZone = res.data;
				locationMode = res.data.location_mode || 'live_gps';
				isPharmacy247 = Boolean(res.data.is_pharmacy_24_7);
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

	async function loadZoneOverview() {
		overviewLoading = true;
		try {
			const res = await api.get<any>('/logistics/drivers/me/zone-overview');
			if (res.success && res.data) {
				assignedZone = res.data.assigned_zone || null;
				assignedRP = res.data.assigned_return_point || null;
				zoneReturnPoints = Array.isArray(res.data.zone_return_points)
					? res.data.zone_return_points
					: [];
				excludedAreas = Array.isArray(res.data.excluded_areas) ? res.data.excluded_areas : [];
				zoneRoads = Array.isArray(res.data.zone_roads) ? res.data.zone_roads : [];
				zoneStats = res.data.zone_stats || null;
			}
		} catch {
			// non-blocking
		} finally {
			overviewLoading = false;
		}
	}

	// ── Use GPS ────────────────────────────────────────────────────────
	function useGPS() {
		if (!navigator.geolocation) {
			toast.error('GPS not available on this device');
			return;
		}
		gpsLoading = true;
		navigator.geolocation.getCurrentPosition(
			(pos) => {
				const lat = pos.coords.latitude;
				const lng = pos.coords.longitude;
				if (!isValidCoordinate(lat, lng)) {
					toast.error('Please select valid map coordinates');
					gpsLoading = false;
					return;
				}
				manualFocus = null;
				draftLat = lat;
				draftLng = lng;
				pickMode = false;
				reverseGeocode(lat, lng);
				gpsLoading = false;
				toast.success('Current GPS location set');
			},
			(err) => {
				gpsLoading = false;
				toast.error(
					err.code === 1
						? 'Location permission denied'
						: 'Could not get GPS location'
				);
			},
			{ enableHighAccuracy: true, timeout: 10000 }
		);
	}

	// ── Reverse geocode (via backend proxy) ────────────────────────────
	async function reverseGeocode(lat: number, lng: number) {
		try {
			const res = await api.get<{ address?: string; suburb?: string; city?: string }>(
				`/logistics/geocode/reverse?lat=${encodeURIComponent(lat)}&lng=${encodeURIComponent(lng)}`
			);
			const d = res.data;
			if (res.success && d) {
				draftName = ([d.suburb, d.city].filter(Boolean).join(', ') || d.address || '').slice(0, 80);
			}
		} catch {
			// non-critical
		}
	}

	// ── Map click & pin drag ──────────────────────────────────────────
	function handleMapClick(lat: number, lng: number) {
		if (!pickMode) return;
		if (!isValidCoordinate(lat, lng)) {
			toast.error('Please select valid map coordinates');
			return;
		}
		manualFocus = null;
		draftLat = lat;
		draftLng = lng;
		reverseGeocode(lat, lng);
	}

	function handleMarkerDragEnd(id: string, lat: number, lng: number) {
		if (id !== 'draft' && id !== 'saved') return;
		if (!isValidCoordinate(lat, lng)) return;
		manualFocus = null;
		draftLat = lat;
		draftLng = lng;
		reverseGeocode(lat, lng);
	}

	// ── Save ───────────────────────────────────────────────────────────
	async function saveZone() {
		if (!hasDraft) return;
		if (!isValidCoordinate(draftLat!, draftLng!)) {
			toast.error('Please select valid map coordinates');
			return;
		}
		saving = true;
		try {
			const res = await api.put('/logistics/drivers/me/working-zone', {
				lat: draftLat,
				lng: draftLng,
				radius_m: draftRadius,
				zone_name: draftName.trim() || undefined,
				is_pharmacy_24_7: isPharmacy247
			});
			if (res.success) {
				toast.success('Working Zone saved');
				await loadZone();
				pickMode = false;
			} else {
				toast.error(res.error || res.message || ('Save failed'));
			}
		} catch {
			toast.error('Server error');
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
					await setLocationMode(
						'live_gps',
						'Working Zone deleted — switched back to Live GPS'
					);
				} else {
					toast.success('Working Zone cleared');
				}
			} else {
				toast.error(res.error || ('Delete failed'));
			}
		} catch {
			toast.error('Server error');
		} finally {
			deleting = false;
		}
	}

	// ── Location mode switch ───────────────────────────────────────────
	async function setLocationMode(mode: 'live_gps' | 'working_zone', customSuccessMsg?: string) {
		if (mode === locationMode) return;
		if (mode === 'working_zone' && !savedZone?.has_zone) {
			toast.error('Save a Working Zone first');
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
							? 'Orders will now match your saved location'
							: 'Live GPS enabled')
				);
			} else {
				toast.error(res.error || res.message || ('Failed to switch mode'));
			}
		} catch {
			toast.error('Server error');
		} finally {
			modeSwitching = false;
		}
	}

	// ── 24/7 Pharmacy Delivery Zone toggle ─────────────────────────────
	async function togglePharmacy247() {
		if (pharmacy247Saving) return;
		const next = !isPharmacy247;
		pharmacy247Saving = true;
		try {
			const res = await api.put<typeof savedZone>('/logistics/drivers/me/pharmacy-24-7', {
				is_pharmacy_24_7: next
			});
			if (res.success) {
				isPharmacy247 = res.data ? Boolean(res.data.is_pharmacy_24_7) : next;
				if (savedZone) {
					savedZone = { ...savedZone, is_pharmacy_24_7: isPharmacy247 };
				}
				toast.success(
					isPharmacy247
						? '24/7 Pharmacy Delivery Zone enabled'
						: '24/7 Pharmacy Delivery Zone disabled'
				);
			} else {
				toast.error(res.error || res.message || 'Failed to update Pharmacy 24/7 mode');
			}
		} catch {
			toast.error('Server error');
		} finally {
			pharmacy247Saving = false;
		}
	}

	// ── Location search ───────────────────────────────────────────────
	function onSearchInput() {
		if (searchDebounce) clearTimeout(searchDebounce);
		const q = searchQuery.trim();
		if (q.length < 2) {
			searchResults = [];
			showDropdown = false;
			return;
		}
		searchDebounce = setTimeout(() => searchLocation(q), 350);
	}

	async function searchLocation(q: string) {
		searchLoading = true;
		showDropdown = false;
		try {
			const url = `https://nominatim.openstreetmap.org/search?q=${encodeURIComponent(q)}&format=json&limit=5&accept-language=${bn ? 'bn' : 'en'}`;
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
		if (!isValidCoordinate(lat, lng)) {
			toast.error('Please select valid map coordinates');
			return;
		}
		manualFocus = null;
		draftLat = lat;
		draftLng = lng;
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
		void Promise.all([loadZone(), loadZoneOverview(), loadPendingCancellations()]);
	});
</script>

<svelte:head>
	<title>{'Working Zone'} | KAZI Rider</title>
</svelte:head>

<div class="max-w-6xl mx-auto space-y-5 pb-12">
	<!-- Hero / Header Card (Matches KAZI Rider Portal Design System) -->
	<div class="rounded-2xl border border-border bg-card shadow-sm p-4 sm:p-5 flex flex-col sm:flex-row sm:items-center justify-between gap-4">
		<div class="flex items-start sm:items-center gap-3.5 min-w-0">
			<div class="w-11 h-11 rounded-2xl bg-emerald-500/15 text-emerald-600 dark:text-[#00EB79] flex items-center justify-center shrink-0">
				<Compass class="w-6 h-6" />
			</div>
			<div class="min-w-0">
				<div class="flex items-center gap-2 flex-wrap">
					<h1 class="text-lg sm:text-xl font-black text-foreground tracking-tight">
						{'Working Zone & Dispatch Area'}
					</h1>
					{#if !loading}
						{#if locationMode === 'working_zone' && savedZone?.has_zone}
							<Badge class="bg-indigo-500/15 text-indigo-600 dark:text-indigo-300 border-indigo-500/30 font-bold text-[11px]">
								<MapPin class="w-3 h-3 mr-1" />
								{'Saved Zone Active'}
							</Badge>
						{:else if savedZone?.has_zone}
							<Badge class="bg-emerald-500/15 text-emerald-700 dark:text-[#00EB79] border-emerald-500/30 font-bold text-[11px]">
								<CheckCircle2 class="w-3 h-3 mr-1" />
								{'Live GPS + Backup Zone'}
							</Badge>
						{:else}
							<Badge variant="outline" class="text-muted-foreground font-bold text-[11px]">
								{'No Backup Zone'}
							</Badge>
						{/if}
					{/if}
				</div>
				<p class="text-xs sm:text-sm text-muted-foreground mt-0.5">
					{'Pin or drag your preferred dispatch area on the HD map and control how orders match you'}
				</p>
			</div>
		</div>

		<!-- Quick Live Zone KPI Pills -->
		<div class="flex items-center gap-2 flex-wrap shrink-0">
			{#if assignedZone}
				<div class="px-3 py-1.5 rounded-xl bg-muted/60 border border-border/80 text-xs">
					<span class="text-muted-foreground">{'Zone:'}</span>
					<strong class="ml-1 text-foreground">{assignedZone.name}</strong>
				</div>
			{/if}
			{#if zoneStats}
				<div class="px-3 py-1.5 rounded-xl bg-muted/60 border border-border/80 text-xs inline-flex items-center gap-1.5">
					<Store class="w-3.5 h-3.5 text-indigo-500" />
					<strong class="text-foreground">{formatNumber(zoneStats.stores_count)}</strong>
					<span class="text-muted-foreground hidden sm:inline">{'stores'}</span>
				</div>
				<div class="px-3 py-1.5 rounded-xl bg-muted/60 border border-border/80 text-xs inline-flex items-center gap-1.5">
					<Bike class="w-3.5 h-3.5 text-emerald-500" />
					<strong class="text-foreground">{formatNumber(zoneStats.online_riders_count)}</strong>
					<span class="text-muted-foreground hidden sm:inline">{'online'}</span>
				</div>
			{/if}
		</div>
	</div>

	<!-- Pending shift cancellation notice -->
	{#if pendingCancellationCount > 0}
		<a
			href="/rider/shifts"
			class="flex items-center gap-3 rounded-2xl border border-amber-500/40 bg-amber-500/10 p-3.5 hover:bg-amber-500/15 transition-colors"
		>
			<div class="w-9 h-9 rounded-xl bg-amber-500/20 flex items-center justify-center shrink-0">
				<Clock class="w-4 h-4 text-amber-600 dark:text-amber-400" />
			</div>
			<div class="flex-1 min-w-0">
				<p class="text-sm font-bold text-foreground">
					{`${pendingCancellationCount} shift cancellation request${pendingCancellationCount > 1 ? 's' : ''} pending`}
				</p>
				<p class="text-xs text-muted-foreground mt-0.5">
					{'Admin is reviewing — tap to view in Shifts'}
				</p>
			</div>
			<span class="text-amber-600 dark:text-amber-400 text-xs font-bold shrink-0">→</span>
		</a>
	{/if}

	{#if loading}
		<div class="grid grid-cols-1 lg:grid-cols-12 gap-5">
			<div class="lg:col-span-7 h-[460px] rounded-2xl bg-card border border-border animate-pulse"></div>
			<div class="lg:col-span-5 space-y-4">
				<div class="h-40 rounded-2xl bg-card border border-border animate-pulse"></div>
				<div class="h-32 rounded-2xl bg-card border border-border animate-pulse"></div>
				<div class="h-48 rounded-2xl bg-card border border-border animate-pulse"></div>
			</div>
		</div>
	{:else}
		<!-- Main 2-Column Responsive Workspace -->
		<div class="grid grid-cols-1 lg:grid-cols-12 gap-5 items-start">
			<!-- LEFT COLUMN (7 cols): Interactive HD Map + Admin-Assigned Zone Details -->
			<div class="lg:col-span-7 space-y-5">
				<!-- Interactive Map Card -->
				<div class="rounded-2xl border border-border bg-card shadow-sm overflow-hidden">
					<!-- Map Toolbar: Search + GPS + Pick Mode -->
					<div class="p-3.5 border-b border-border/70 flex flex-col sm:flex-row sm:items-center gap-2.5">
						<div class="relative flex-1">
							<Search class="w-4 h-4 text-muted-foreground absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" />
							<input
								type="text"
								bind:value={searchQuery}
								oninput={onSearchInput}
								onblur={() => setTimeout(() => { showDropdown = false; }, 200)}
								placeholder={'Search area, bazaar or road...'}
								class="w-full h-9 pl-9 pr-8 rounded-xl border border-border bg-background text-xs sm:text-sm font-medium text-foreground placeholder:text-muted-foreground focus:outline-none focus:ring-2 focus:ring-emerald-500/35 focus:border-emerald-500"
							/>
							{#if searchLoading}
								<Loader2 class="w-4 h-4 animate-spin text-emerald-500 absolute right-2.5 top-1/2 -translate-y-1/2" />
							{:else if searchQuery}
								<button
									type="button"
									onclick={() => { searchQuery = ''; searchResults = []; showDropdown = false; }}
									class="absolute right-2.5 top-1/2 -translate-y-1/2 text-muted-foreground hover:text-foreground cursor-pointer"
									aria-label="Clear search"
								>
									<X class="w-3.5 h-3.5" />
								</button>
							{/if}

							{#if showDropdown && searchResults.length > 0}
								<ul class="absolute z-[500] left-0 right-0 mt-1 bg-popover border border-border rounded-xl shadow-xl overflow-hidden">
									{#each searchResults as result}
										<li>
											<button
												type="button"
												class="w-full text-left px-3.5 py-2.5 text-xs sm:text-sm text-popover-foreground hover:bg-emerald-500/10 hover:text-emerald-600 dark:hover:text-[#00EB79] font-medium transition-colors border-b border-border/60 last:border-0 cursor-pointer flex items-start gap-2"
												onmousedown={() => pickSearchResult(result)}
											>
												<MapPin class="w-3.5 h-3.5 mt-0.5 shrink-0 text-emerald-500" />
												<span class="line-clamp-2">{result.display_name}</span>
											</button>
										</li>
									{/each}
								</ul>
							{/if}
						</div>

						<div class="flex items-center gap-2 shrink-0">
							<Button
								size="sm"
								variant="outline"
								onclick={useGPS}
								disabled={gpsLoading}
								class="h-9 px-3 rounded-xl text-xs font-bold cursor-pointer gap-1.5"
							>
								{#if gpsLoading}
									<Loader2 class="w-3.5 h-3.5 animate-spin" />
								{:else}
									<Crosshair class="w-3.5 h-3.5 text-emerald-600 dark:text-[#00EB79]" />
								{/if}
								<span>{'My GPS'}</span>
							</Button>

							<button
								type="button"
								onclick={() => { pickMode = !pickMode; }}
								class="h-9 px-3 rounded-xl text-xs font-bold transition-colors cursor-pointer inline-flex items-center gap-1.5 border {pickMode
									? 'bg-emerald-600 border-emerald-600 text-white shadow-xs'
									: 'bg-background border-border text-muted-foreground hover:text-foreground'}"
							>
								<MapPin class="w-3.5 h-3.5" />
								<span>{pickMode ? ('Tap Map') : ('Pick Pin')}</span>
							</button>
						</div>
					</div>

					<!-- HD Leaflet Map -->
					<div class="relative">
						<LeafletMap
							center={mapCenter}
							zoom={14}
							markers={mapMarkers}
							circles={mapCircles}
							polygons={mapPolygons}
							fitBounds={false}
							height="h-[360px] sm:h-[430px]"
							onMapClick={handleMapClick}
							onMarkerDragEnd={handleMarkerDragEnd}
						/>
						{#if pickMode}
							<div class="pointer-events-none absolute top-3 left-1/2 -translate-x-1/2 z-[450] px-3 py-1 rounded-full bg-slate-900/85 text-white text-[11px] font-bold shadow-md backdrop-blur-sm whitespace-nowrap">
								{'Tap anywhere on map or drag the green pin'}
							</div>
						{/if}
					</div>

					<!-- Map Legend Footer -->
					<div class="px-4 py-2.5 bg-muted/40 border-t border-border/70 flex flex-wrap items-center justify-between gap-2 text-[11px] text-muted-foreground">
						<div class="flex items-center gap-3 flex-wrap">
							<span class="inline-flex items-center gap-1.5">
								<span class="w-2.5 h-2.5 rounded-full bg-emerald-500"></span>
								{'Working Zone Pin'}
							</span>
							{#if zoneReturnPoints.length > 0}
								<span class="inline-flex items-center gap-1.5">
									<span class="w-2.5 h-2.5 rounded-full bg-amber-500"></span>
									{'Return Hub Points'}
								</span>
							{/if}
							{#if mapPolygons.length > 0}
								<span class="inline-flex items-center gap-1.5">
									<span class="w-2.5 h-2.5 rounded-sm border border-emerald-500 bg-emerald-500/20"></span>
									{'Assigned Boundary'}
								</span>
							{/if}
						</div>
						{#if hasDraft}
							<span class="font-mono text-[11px] text-foreground font-semibold">
								{draftLat?.toFixed(5)}, {draftLng?.toFixed(5)}
							</span>
						{/if}
					</div>
				</div>

				<!-- Admin-Assigned Zone, Return Points, Roads & Excluded Areas -->
				<RiderAssignedZoneCard
					loading={overviewLoading}
					{assignedZone}
					{assignedRP}
					{zoneReturnPoints}
					{excludedAreas}
					{zoneRoads}
					{zoneStats}
					onFocusPoint={(lat, lng) => {
						manualFocus = [lat, lng];
					}}
				/>
			</div>

			<!-- RIGHT COLUMN (5 cols): Dispatch Mode, Pharmacy 24/7, Zone Form & Guide -->
			<div class="lg:col-span-5 space-y-4">
				<!-- 1. Dispatch Matching Mode Card -->
				<div class="rounded-2xl border border-border bg-card shadow-sm p-4 space-y-3">
					<div class="flex items-center justify-between gap-2">
						<p class="text-xs font-bold text-muted-foreground uppercase tracking-wider">
							{'Order Matching Mode'}
						</p>
						{#if modeSwitching}
							<span class="inline-flex items-center gap-1 text-[11px] text-emerald-600 dark:text-[#00EB79] font-semibold">
								<Loader2 class="w-3 h-3 animate-spin" />
								{'Switching...'}
							</span>
						{/if}
					</div>

					<div class="grid grid-cols-2 gap-1.5 p-1 bg-muted rounded-xl">
						<button
							type="button"
							onclick={() => {
								if (locationMode !== 'live_gps') {
									pendingModeTarget = 'live_gps';
									showModeConfirm = true;
								}
							}}
							disabled={modeSwitching || locationMode === 'live_gps'}
							class="flex flex-col items-center gap-1 py-3 px-2 rounded-lg transition-all cursor-pointer disabled:cursor-default {locationMode ===
							'live_gps'
								? 'bg-card shadow-sm text-emerald-600 dark:text-[#00EB79] ring-1 ring-emerald-500/30'
								: 'text-muted-foreground hover:text-foreground'}"
						>
							<Crosshair class="w-5 h-5" />
							<span class="text-xs sm:text-sm font-bold">{'Live GPS'}</span>
							<span class="text-[10px] opacity-75 text-center leading-tight">
								{"Phone's live location"}
							</span>
						</button>

						<button
							type="button"
							onclick={() => {
								if (locationMode !== 'working_zone' && savedZone?.has_zone) {
									pendingModeTarget = 'working_zone';
									showModeConfirm = true;
								}
							}}
							disabled={modeSwitching || !savedZone?.has_zone || locationMode === 'working_zone'}
							class="flex flex-col items-center gap-1 py-3 px-2 rounded-lg transition-all cursor-pointer disabled:cursor-not-allowed {locationMode ===
							'working_zone'
								? 'bg-card shadow-sm text-indigo-600 dark:text-indigo-400 ring-1 ring-indigo-500/30'
								: !savedZone?.has_zone
									? 'text-muted-foreground/40'
									: 'text-muted-foreground hover:text-foreground'}"
						>
							<MapPin class="w-5 h-5" />
							<span class="text-xs sm:text-sm font-bold">{'Saved Zone'}</span>
							<span class="text-[10px] opacity-75 text-center leading-tight">
								{'From pinned zone'}
							</span>
						</button>
					</div>

					<!-- Compact Active Mode Description -->
					{#if locationMode === 'working_zone' && savedZone?.has_zone}
						<div class="rounded-xl bg-indigo-500/10 border border-indigo-500/20 px-3 py-2 flex items-start gap-2 text-xs text-indigo-700 dark:text-indigo-300 font-medium">
							<MapPin class="w-3.5 h-3.5 shrink-0 mt-0.5" />
							<span>
								{`Matching orders from '${activeZoneName}' (live GPS ignored).`}
							</span>
						</div>
					{:else if !savedZone?.has_zone}
						<div class="rounded-xl bg-amber-500/10 border border-amber-500/25 px-3 py-2 flex items-start gap-2 text-xs text-amber-700 dark:text-amber-300 font-medium">
							<AlertTriangle class="w-3.5 h-3.5 shrink-0 mt-0.5" />
							<span>
								{'Save a Working Zone below so you never miss orders when GPS drops.'}
							</span>
						</div>
					{:else}
						<div class="rounded-xl bg-emerald-500/10 border border-emerald-500/20 px-3 py-2 flex items-start gap-2 text-xs text-emerald-700 dark:text-emerald-300 font-medium">
							<CheckCircle2 class="w-3.5 h-3.5 shrink-0 mt-0.5" />
							<span>
								{`Live GPS active — '${activeZoneName}' acts as automatic backup.`}
							</span>
						</div>
					{/if}
				</div>

				<!-- 2. 24/7 Pharmacy Delivery Zone Switch -->
				<div class="rounded-2xl border bg-card shadow-sm p-4 flex items-center justify-between gap-4 transition-all {isPharmacy247 ? 'border-emerald-500/40 ring-1 ring-emerald-500/25' : 'border-border'}">
					<div class="flex items-start gap-3 min-w-0">
						<div class="w-10 h-10 rounded-xl flex items-center justify-center shrink-0 {isPharmacy247 ? 'bg-emerald-500/15 text-emerald-600 dark:text-[#00EB79]' : 'bg-muted text-muted-foreground'}">
							<Pill class="w-5 h-5" />
						</div>
						<div class="min-w-0">
							<div class="flex items-center gap-2 flex-wrap">
								<p class="text-sm font-bold text-foreground">
									{'24/7 Pharmacy Delivery'}
								</p>
								{#if isPharmacy247}
									<Badge class="bg-emerald-500/15 text-emerald-700 dark:text-[#00EB79] border-emerald-500/30 text-[10px] font-bold px-2 py-0">
										{'Active'}
									</Badge>
								{/if}
							</div>
							<p class="text-xs text-muted-foreground mt-0.5 leading-relaxed">
								{'Receive urgent 24/7 medicine & pharmacy delivery requests in your zone'}
							</p>
						</div>
					</div>
					<button
						type="button"
						role="switch"
						aria-checked={isPharmacy247}
						aria-label="Toggle 24/7 Pharmacy Delivery Zone"
						disabled={pharmacy247Saving}
						onclick={togglePharmacy247}
						class="relative inline-flex h-6 w-11 shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 focus:outline-none disabled:opacity-50 {isPharmacy247 ? 'bg-emerald-500' : 'bg-muted-foreground/30'}"
					>
						<span
							class="pointer-events-none inline-block h-5 w-5 transform rounded-full bg-background shadow transition duration-200 {isPharmacy247 ? 'translate-x-5' : 'translate-x-0'}"
						></span>
					</button>
				</div>

				<!-- 3. Working Zone Details & Save Card -->
				<div class="rounded-2xl border border-border bg-card shadow-sm p-4 space-y-3.5">
					<div class="flex items-center justify-between gap-2">
						<p class="text-xs font-bold text-muted-foreground uppercase tracking-wider">
							{'Working Zone Details'}
						</p>
						{#if savedZone?.set_at}
							<span class="text-[11px] text-muted-foreground">
								{'Updated:'} {formatDate(savedZone.set_at)}
							</span>
						{/if}
					</div>

					<div>
						<label class="text-xs font-semibold text-foreground block mb-1.5" for="zone-name">
							{'Zone Name (auto-filled from search or map)'}
						</label>
						<input
							id="zone-name"
							type="text"
							bind:value={draftName}
							placeholder={`e.g. ${getCountryPlaceholders(country.code, country.current).area}...`}
							maxlength="80"
							class="w-full h-10 px-3.5 rounded-xl border border-border bg-background text-sm font-medium text-foreground placeholder:text-muted-foreground focus:outline-none focus:ring-2 focus:ring-emerald-500/35 focus:border-emerald-500"
						/>
					</div>

					{#if hasDraft}
						<div class="flex items-center justify-between gap-2 px-3 py-2 rounded-xl bg-muted/50 border border-border/70">
							<div class="flex items-center gap-2 min-w-0">
								<Radio class="w-4 h-4 text-emerald-500 shrink-0" />
								<span class="text-xs font-mono text-foreground truncate">
									{draftLat?.toFixed(5)}, {draftLng?.toFixed(5)}
								</span>
							</div>
							<a
								href={`https://www.google.com/maps?q=${draftLat},${draftLng}`}
								target="_blank"
								rel="noopener noreferrer"
								class="inline-flex items-center gap-1 text-[11px] font-bold text-emerald-600 dark:text-[#00EB79] hover:underline shrink-0"
							>
								<Navigation class="w-3 h-3" />
								{'Maps'}
							</a>
						</div>
					{/if}

					<!-- Primary & Clear Action Buttons -->
					<div class="flex items-center gap-2.5 pt-1">
						<Button
							class="flex-1 h-10 bg-emerald-600 hover:bg-emerald-700 text-white font-bold rounded-xl shadow-xs cursor-pointer"
							onclick={() => {
								if (hasDraft) showSaveConfirm = true;
							}}
							disabled={!hasDraft || saving}
						>
							{#if saving}
								<Loader2 class="w-4 h-4 mr-2 animate-spin" />
							{:else}
								<Save class="w-4 h-4 mr-2" />
							{/if}
							{'Save Working Zone'}
						</Button>

						{#if savedZone?.has_zone}
							<Button
								variant="outline"
								class="h-10 border-rose-500/40 text-rose-600 dark:text-rose-400 hover:bg-rose-500/10 font-bold rounded-xl px-3.5 cursor-pointer"
								onclick={clearZone}
								disabled={deleting}
								title={'Clear Zone'}
							>
								{#if deleting}
									<Loader2 class="w-4 h-4 animate-spin" />
								{:else}
									<Trash2 class="w-4 h-4" />
								{/if}
							</Button>
						{/if}
					</div>
				</div>

				<!-- 4. Compact 3-Step Guide -->
				<div class="rounded-2xl border border-border/80 bg-muted/35 p-4 space-y-2.5">
					<p class="text-xs font-bold text-foreground flex items-center gap-1.5">
						<Info class="w-3.5 h-3.5 text-emerald-500" />
						{'How dispatch matching works'}
					</p>
					<ul class="space-y-2 text-xs text-muted-foreground">
						<li class="flex items-start gap-2.5">
							<span class="w-5 h-5 rounded-full bg-emerald-500/15 text-emerald-600 dark:text-[#00EB79] font-bold text-[10px] flex items-center justify-center shrink-0 mt-0.5">1</span>
							<span>
								{'When GPS is strong, your real-time location is used for nearest order dispatch.'}
							</span>
						</li>
						<li class="flex items-start gap-2.5">
							<span class="w-5 h-5 rounded-full bg-amber-500/15 text-amber-600 dark:text-amber-400 font-bold text-[10px] flex items-center justify-center shrink-0 mt-0.5">2</span>
							<span>
								{'If GPS is stale (>5 min), dispatch automatically falls back to your saved Working Zone.'}
							</span>
						</li>
						<li class="flex items-start gap-2.5">
							<span class="w-5 h-5 rounded-full bg-indigo-500/15 text-indigo-600 dark:text-indigo-400 font-bold text-[10px] flex items-center justify-center shrink-0 mt-0.5">3</span>
							<span>
								{'Drag the green pin or search any area to update your zone anytime.'}
							</span>
						</li>
					</ul>
				</div>
			</div>
		</div>
	{/if}
</div>

<!-- Save zone confirmation dialog -->
<AlertDialog.Root bind:open={showSaveConfirm}>
	<AlertDialog.Content>
		<AlertDialog.Header>
			<AlertDialog.Title>
				{'Save Working Zone?'}
			</AlertDialog.Title>
			<AlertDialog.Description>
				{#if savedZone?.has_zone}
					{'Your previous Working Zone will be replaced. Orders will dispatch from the new location.'}
				{:else}
					{'This location will be saved as your Working Zone.'}
				{/if}
			</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer>
			<AlertDialog.Cancel onclick={() => (showSaveConfirm = false)}>
				{'Cancel'}
			</AlertDialog.Cancel>
			<AlertDialog.Action
				onclick={() => {
					showSaveConfirm = false;
					saveZone();
				}}
			>
				{'Yes, save'}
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
					{'Switch to Saved Zone?'}
				{:else}
					{'Switch to Live GPS?'}
				{/if}
			</AlertDialog.Title>
			<AlertDialog.Description>
				{#if pendingModeTarget === 'working_zone'}
					{`Your live GPS will be ignored. Orders will match from your saved '${activeZoneName}'.`}
				{:else}
					{"Orders will dispatch based on your phone's current GPS location."}
				{/if}
			</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer>
			<AlertDialog.Cancel onclick={() => (showModeConfirm = false)}>
				{'Cancel'}
			</AlertDialog.Cancel>
			<AlertDialog.Action
				onclick={() => {
					showModeConfirm = false;
					if (pendingModeTarget) setLocationMode(pendingModeTarget);
					pendingModeTarget = null;
				}}
			>
				{'Yes, switch'}
			</AlertDialog.Action>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>
