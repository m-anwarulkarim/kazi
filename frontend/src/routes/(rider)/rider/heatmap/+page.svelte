<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { userLocation } from '$lib/stores/location.svelte';
	import { api } from '$lib/api';
	import { i18n, formatNumber } from '$lib/i18n/index.svelte.js';
	import LeafletMap, {
		type MapCircle,
		type MapMarker
	} from '$lib/components/map/leaflet-map.svelte';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Flame,
		Navigation,
		RefreshCw,
		Zap,
		MapPin,
		Users,
		Package,
		Compass
	} from 'lucide-svelte';

	interface HeatmapPoint {
		zone_id?: string;
		lat: number;
		lng: number;
		zone_name?: string;
		demand_score: number;
		demand_level?: string;
		active_orders: number;
		active_drivers: number;
		surge_multiplier: number;
		is_surge_active?: boolean;
		distance_km?: number;
		estimated_wait_min?: number;
		recommended_action?: string;
		recommended_action_bn?: string;
	}

	let loading = $state(true);
	let zones = $state<HeatmapPoint[]>([]);
	let gpsPos = $state<[number, number] | null>(null);
	let selectedZone = $state<HeatmapPoint | null>(null);

	let mapCenter = $derived<[number, number]>(
		selectedZone
			? [selectedZone.lat, selectedZone.lng]
			: gpsPos
				? gpsPos
				: zones.length > 0
					? [zones[0].lat, zones[0].lng]
					: [userLocation.lat, userLocation.lng]
	);

	let totalLiveOrders = $derived(zones.reduce((acc, z) => acc + (z.active_orders || 0), 0));
	let totalOnlineDrivers = $derived(zones.reduce((acc, z) => acc + (z.active_drivers || 0), 0));
	let peakSurge = $derived(
		zones.reduce((max, z) => Math.max(max, z.surge_multiplier || 1.0), 1.0)
	);

	function zoneAction(z: HeatmapPoint): string {
		if (i18n.isBangla) {
			return z.recommended_action_bn || z.recommended_action || 'জোনের চাহিদা পর্যবেক্ষণ করুন';
		}
		return z.recommended_action || 'Monitor zone demand';
	}

	function demandBadge(level?: string): { text: string; cls: string } {
		const bn = i18n.isBangla;
		if (level === 'high') {
			return { text: bn ? 'উচ্চ চাহিদা' : 'High Demand', cls: 'bg-rose-50 text-rose-700 border-rose-200' };
		}
		if (level === 'medium') {
			return { text: bn ? 'মাঝারি চাহিদা' : 'Moderate', cls: 'bg-amber-50 text-amber-700 border-amber-200' };
		}
		return { text: bn ? 'স্বাভাবিক' : 'Normal', cls: 'bg-emerald-50 text-emerald-700 border-emerald-200' };
	}

	let circles = $derived<MapCircle[]>(
		zones.map((z, i) => {
			const isHigh = z.demand_level === 'high';
			const isMed = z.demand_level === 'medium';
			const isSelected = selectedZone?.zone_name === z.zone_name && selectedZone?.lat === z.lat;
			const color = isHigh ? '#EF4444' : isMed ? '#F59E0B' : '#10B981';
			return {
				id: `zone-${z.zone_id || i}`,
				lat: z.lat,
				lng: z.lng,
				radius: isHigh ? 950 : isMed ? 700 : 500,
				color: isSelected ? '#5B4DFF' : color,
				fillColor: color,
				fillOpacity: isSelected ? 0.42 : isHigh ? 0.34 : 0.22,
				popup: `<div style="font-size:12px;min-width:170px;">
					<div style="font-weight:700;">${z.zone_name || (i18n.isBangla ? 'জোন' : 'Zone')}</div>
					<div>${i18n.isBangla ? 'সার্জ' : 'Surge'}: <b>${(z.surge_multiplier ?? 1).toFixed(2)}x</b></div>
					<div>${i18n.isBangla ? 'সক্রিয় অর্ডার' : 'Live Orders'}: ${z.active_orders} | ${i18n.isBangla ? 'রাইডার' : 'Riders'}: ${z.active_drivers}</div>
					<div>${i18n.isBangla ? 'সম্ভাব্য অপেক্ষা' : 'Est. Wait'}: ~${z.estimated_wait_min || 5} ${i18n.isBangla ? 'মি.' : 'min'}</div>
				</div>`
			};
		})
	);

	let markers = $derived<MapMarker[]>([
		...(gpsPos
			? [
					{
						id: 'me',
						lat: gpsPos[0],
						lng: gpsPos[1],
						kind: 'rider' as const,
						label: i18n.isBangla ? 'আপনি' : 'You',
						popup: i18n.isBangla ? '<b>আপনার বর্তমান অবস্থান</b>' : '<b>Your live GPS position</b>'
					}
				]
			: []),
		...zones
			.filter((z) => z.demand_level === 'high' || z.active_orders > 0 || (z.surge_multiplier ?? 1) > 1.0)
			.map((z, i) => ({
				id: `hot-${z.zone_id || i}`,
				lat: z.lat,
				lng: z.lng,
				kind: (z.demand_level === 'high' || (z.surge_multiplier ?? 1) > 1.0 ? 'hot' : 'pin') as 'hot' | 'pin',
				label: `${z.zone_name || 'Zone'} (${(z.surge_multiplier ?? 1).toFixed(1)}x)`,
				popup: `<b>${z.zone_name || (i18n.isBangla ? 'ডেলিভারি জোন' : 'Delivery Zone')}</b><br/>${zoneAction(z)}`
			}))
	]);

	async function loadHeatmap() {
		loading = true;
		try {
			const query = gpsPos
				? `/logistics/drivers/heatmap?lat=${gpsPos[0]}&lng=${gpsPos[1]}`
				: `/logistics/drivers/heatmap`;
			const res = await api.get<HeatmapPoint[]>(query);
			if (res.success && Array.isArray(res.data)) {
				zones = [...res.data].sort((a, b) => {
					if (b.demand_score !== a.demand_score) return b.demand_score - a.demand_score;
					return (b.active_orders || 0) - (a.active_orders || 0);
				});
				if (zones.length === 0) {
					selectedZone = null;
				}
			} else {
				toast.error(res.message || res.error || (i18n.isBangla ? 'হিটম্যাপ লোড ব্যর্থ হয়েছে' : 'Failed to load heatmap'));
			}
		} catch {
			toast.error(
				i18n.isBangla
					? 'ডিমান্ড হিটম্যাপ লোড করতে সমস্যা হয়েছে'
					: 'Failed to load demand heatmap'
			);
		} finally {
			loading = false;
		}
	}

	function openGoogleMaps(lat: number, lng: number) {
		const originParam = gpsPos ? `&origin=${gpsPos[0]},${gpsPos[1]}` : '';
		window.open(
			`https://www.google.com/maps/dir/?api=1${originParam}&destination=${lat},${lng}`,
			'_blank'
		);
	}

	let geoWatchId: number | null = null;
	let heatmapLoaded = false;

	onMount(() => {
		if (typeof navigator !== 'undefined' && navigator.geolocation) {
			geoWatchId = navigator.geolocation.watchPosition(
				(pos) => {
					gpsPos = [pos.coords.latitude, pos.coords.longitude];
					if (!heatmapLoaded) {
						heatmapLoaded = true;
						loadHeatmap();
					}
				},
				() => {
					if (!heatmapLoaded) {
						heatmapLoaded = true;
						loadHeatmap();
					}
				},
				{ enableHighAccuracy: true, timeout: 8000, maximumAge: 10000 }
			);
		} else {
			loadHeatmap();
		}
	});

	onDestroy(() => {
		if (geoWatchId !== null && typeof navigator !== 'undefined' && navigator.geolocation) {
			navigator.geolocation.clearWatch(geoWatchId);
		}
	});
</script>

<svelte:head>
	<title>{i18n.isBangla ? 'এআই ডিমান্ড হিটম্যাপ' : 'AI Demand Heatmap'} | KAZI Rider</title>
</svelte:head>

<div class="space-y-6 max-w-6xl mx-auto">
	<!-- Header -->
	<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
		<div>
			<h1 class="text-2xl font-black text-slate-900 flex items-center gap-2">
				<Flame class="w-6 h-6 text-rose-500" />
				<span>{i18n.isBangla ? 'লাইভ ডিমান্ড হিটম্যাপ ও সার্জ জোন' : 'Live Demand Heatmap & Surge Zones'}</span>
			</h1>
			<p class="text-xs text-slate-500 mt-1">
				{i18n.isBangla
					? 'সক্রিয় ডেলিভারি জোন, লাইভ অর্ডার ঘনত্ব ও রিয়েল-টাইম সার্জ মাল্টিপ্লায়ার দেখুন'
					: 'Real-time order density, online riders, and active surge multipliers across delivery zones'}
			</p>
		</div>
		<div class="flex items-center gap-2">
			{#if gpsPos}
				<Badge class="bg-emerald-50 text-emerald-700 border-emerald-200 text-[11px] font-bold">
					<Compass class="w-3.5 h-3.5 mr-1" />
					{i18n.isBangla ? 'GPS সংযুক্ত' : 'GPS Locked'}
				</Badge>
			{/if}
			<Button
				variant="outline"
				size="sm"
				onclick={loadHeatmap}
				disabled={loading}
				class="rounded-xl text-xs font-bold border-slate-200/80 cursor-pointer"
			>
				<RefreshCw class="w-3.5 h-3.5 mr-1.5 {loading ? 'animate-spin' : ''}" />
				{i18n.isBangla ? 'রিফ্রেশ করুন' : 'Refresh'}
			</Button>
		</div>
	</div>

	<!-- Live Telemetry Summary Strip -->
	<div class="grid grid-cols-2 sm:grid-cols-4 gap-3">
		<Card class="rounded-2xl border-slate-200/80 shadow-xs">
			<CardContent class="p-4">
				<div class="flex items-center justify-between text-[11px] font-bold text-slate-400 uppercase">
					<span>{i18n.isBangla ? 'সক্রিয় জোন' : 'Active Zones'}</span>
					<MapPin class="w-3.5 h-3.5 text-[#5B4DFF]" />
				</div>
				<div class="text-xl font-black text-slate-900 font-mono mt-1">{formatNumber(zones.length)}</div>
			</CardContent>
		</Card>
		<Card class="rounded-2xl border-slate-200/80 shadow-xs">
			<CardContent class="p-4">
				<div class="flex items-center justify-between text-[11px] font-bold text-slate-400 uppercase">
					<span>{i18n.isBangla ? 'লাইভ অর্ডার' : 'Live Orders'}</span>
					<Package class="w-3.5 h-3.5 text-rose-500" />
				</div>
				<div class="text-xl font-black text-rose-600 font-mono mt-1">{formatNumber(totalLiveOrders)}</div>
			</CardContent>
		</Card>
		<Card class="rounded-2xl border-slate-200/80 shadow-xs">
			<CardContent class="p-4">
				<div class="flex items-center justify-between text-[11px] font-bold text-slate-400 uppercase">
					<span>{i18n.isBangla ? 'সক্রিয় রাইডার' : 'Active Riders'}</span>
					<Users class="w-3.5 h-3.5 text-emerald-600" />
				</div>
				<div class="text-xl font-black text-emerald-600 font-mono mt-1">{formatNumber(totalOnlineDrivers)}</div>
			</CardContent>
		</Card>
		<Card class="rounded-2xl border-slate-200/80 shadow-xs">
			<CardContent class="p-4">
				<div class="flex items-center justify-between text-[11px] font-bold text-slate-400 uppercase">
					<span>{i18n.isBangla ? 'সর্বোচ্চ সার্জ' : 'Peak Surge'}</span>
					<Zap class="w-3.5 h-3.5 text-amber-500" />
				</div>
				<div class="text-xl font-black text-amber-600 font-mono mt-1">{peakSurge.toFixed(2)}x</div>
			</CardContent>
		</Card>
	</div>

	<!-- Map -->
	<Card class="rounded-3xl border-slate-200/80 overflow-hidden shadow-xs">
		<CardContent class="p-3">
			<LeafletMap
				center={mapCenter}
				zoom={selectedZone ? 14 : 11}
				{markers}
				{circles}
				height="h-[420px]"
				fitBounds={!selectedZone && zones.length > 0}
			/>
		</CardContent>
	</Card>

	<!-- Zone Cards -->
	{#if loading}
		<div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
			{#each [1, 2, 3] as _}
				<div class="h-44 rounded-2xl bg-white border border-slate-200/80 animate-pulse p-4"></div>
			{/each}
		</div>
	{:else if zones.length === 0}
		<Card class="rounded-3xl border-slate-200/80 shadow-xs">
			<CardContent class="p-10 text-center space-y-2">
				<Flame class="w-9 h-9 text-slate-300 mx-auto" />
				<h3 class="text-sm font-bold text-slate-800">
					{i18n.isBangla ? 'কোনো সক্রিয় ডেলিভারি জোন পাওয়া যায়নি' : 'No Active Delivery Zones Found'}
				</h3>
				<p class="text-xs text-slate-500 max-w-md mx-auto">
					{i18n.isBangla
						? 'অ্যাডমিন প্যানেলে জোন সক্রিয় করা হলে এখানে লাইভ ডিমান্ড ডেটা দেখা যাবে।'
						: 'Live demand hotspots will appear here automatically once delivery zones are active.'}
				</p>
			</CardContent>
		</Card>
	{:else}
		<div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
			{#each zones as zone}
				{@const badge = demandBadge(zone.demand_level)}
				{@const isSelected = selectedZone?.zone_id === zone.zone_id && selectedZone?.zone_name === zone.zone_name}
				<Card
					class="rounded-2xl border transition-all cursor-pointer {isSelected
						? 'border-[#5B4DFF] ring-2 ring-[#5B4DFF]/15 bg-violet-50/20'
						: 'border-slate-200/80 hover:border-violet-300 bg-white'}"
					onclick={() => (selectedZone = isSelected ? null : zone)}
				>
					<CardContent class="p-4 space-y-3">
						<div class="flex items-start justify-between gap-2">
							<div class="min-w-0">
								<h3 class="font-bold text-sm text-slate-900 flex items-center gap-1.5">
									<MapPin class="w-4 h-4 text-rose-500 shrink-0" />
									<span class="truncate">{zone.zone_name || (i18n.isBangla ? 'ডেলিভারি জোন' : 'Delivery Zone')}</span>
								</h3>
								<p class="text-[11px] text-slate-500 mt-0.5 line-clamp-2">{zoneAction(zone)}</p>
							</div>
							<div class="flex flex-col items-end gap-1 shrink-0">
								<Badge
									class={(zone.surge_multiplier ?? 1) > 1.0
										? 'bg-rose-100 text-rose-700 border-rose-200 font-bold'
										: 'bg-slate-100 text-slate-700 border-slate-200 font-bold'}
								>
									<Zap class="w-3 h-3 mr-0.5" />
									{(zone.surge_multiplier ?? 1).toFixed(2)}x
								</Badge>
								<Badge class="text-[10px] font-bold {badge.cls}">{badge.text}</Badge>
							</div>
						</div>

						<div class="grid grid-cols-3 gap-2 text-center bg-slate-50 rounded-xl p-2 border border-slate-100">
							<div>
								<div class="text-[10px] text-slate-500">
									{i18n.isBangla ? 'সক্রিয় অর্ডার' : 'Live Orders'}
								</div>
								<div class="text-xs font-black text-slate-900 font-mono">
									{formatNumber(zone.active_orders)}
								</div>
							</div>
							<div>
								<div class="text-[10px] text-slate-500">
									{i18n.isBangla ? 'রাইডার' : 'Riders'}
								</div>
								<div class="text-xs font-black text-slate-900 font-mono">
									{formatNumber(zone.active_drivers)}
								</div>
							</div>
							<div>
								<div class="text-[10px] text-slate-500">
									{gpsPos && zone.distance_km != null
										? i18n.isBangla ? 'দূরত্ব' : 'Distance'
										: i18n.isBangla ? 'অপেক্ষা' : 'Est. Wait'}
								</div>
								<div class="text-xs font-black text-emerald-600 font-mono">
									{#if gpsPos && zone.distance_km != null}
										{formatNumber(zone.distance_km.toFixed(1))} {i18n.isBangla ? 'কিমি' : 'km'}
									{:else}
										~{formatNumber(zone.estimated_wait_min || 5)} {i18n.isBangla ? 'মি.' : 'min'}
									{/if}
								</div>
							</div>
						</div>

						<Button
							size="sm"
							onclick={(e: MouseEvent) => {
								e.stopPropagation();
								openGoogleMaps(zone.lat, zone.lng);
							}}
							class="w-full rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-bold cursor-pointer"
						>
							<Navigation class="w-3.5 h-3.5 mr-1.5" />
							{i18n.isBangla ? 'এই জোনে নেভিগেট করুন' : 'Navigate to Zone'}
						</Button>
					</CardContent>
				</Card>
			{/each}
		</div>
	{/if}
</div>
