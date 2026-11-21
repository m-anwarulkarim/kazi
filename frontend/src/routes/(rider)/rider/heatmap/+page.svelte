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
		Compass,
		TrendingUp,
		Clock,
		Star,
		Filter,
		ArrowUpDown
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

	const AUTO_REFRESH_SEC = 60;

	let loading = $state(true);
	let zones = $state<HeatmapPoint[]>([]);
	let gpsPos = $state<[number, number] | null>(null);
	let selectedZone = $state<HeatmapPoint | null>(null);
	let countdown = $state(AUTO_REFRESH_SEC);
	let lastUpdated = $state<Date | null>(null);
	let sortBy = $state<'demand' | 'distance'>('demand');
	let filterLevel = $state<'all' | 'high' | 'medium'>('all');

	let refreshTimer: ReturnType<typeof setInterval> | null = null;
	let countdownTimer: ReturnType<typeof setInterval> | null = null;

	// ── Derived ──────────────────────────────────────────────────────────────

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

	let bestZone = $derived(
		zones.length === 0
			? null
			: [...zones].sort((a, b) => {
					const sA = (a.demand_score || 0) * (a.surge_multiplier || 1);
					const sB = (b.demand_score || 0) * (b.surge_multiplier || 1);
					return sB - sA;
				})[0]
	);

	let displayZones = $derived(
		(() => {
			let list = filterLevel === 'all' ? zones : zones.filter((z) => z.demand_level === filterLevel);
			return [...list].sort((a, b) => {
				if (sortBy === 'distance' && a.distance_km != null && b.distance_km != null) {
					return a.distance_km - b.distance_km;
				}
				return (b.demand_score || 0) - (a.demand_score || 0);
			});
		})()
	);

	let lastUpdatedLabel = $derived(
		lastUpdated
			? i18n.isBangla
				? `${Math.floor((Date.now() - lastUpdated.getTime()) / 1000)} সেকেন্ড আগে`
				: `${Math.floor((Date.now() - lastUpdated.getTime()) / 1000)}s ago`
			: ''
	);

	// ── Helpers ───────────────────────────────────────────────────────────────

	function zoneAction(z: HeatmapPoint): string {
		if (i18n.isBangla) return z.recommended_action_bn || z.recommended_action || 'জোন পর্যবেক্ষণ করুন';
		return z.recommended_action || 'Monitor zone demand';
	}

	function demandColor(level?: string): { bg: string; text: string; border: string; bar: string } {
		if (level === 'high') return { bg: 'bg-rose-50', text: 'text-rose-700', border: 'border-rose-200', bar: 'bg-rose-500' };
		if (level === 'medium') return { bg: 'bg-amber-50', text: 'text-amber-700', border: 'border-amber-200', bar: 'bg-amber-400' };
		return { bg: 'bg-emerald-50', text: 'text-emerald-700', border: 'border-emerald-200', bar: 'bg-emerald-500' };
	}

	function demandLabel(level?: string): string {
		const bn = i18n.isBangla;
		if (level === 'high') return bn ? 'উচ্চ' : 'High';
		if (level === 'medium') return bn ? 'মাঝারি' : 'Med';
		return bn ? 'স্বাভাবিক' : 'Normal';
	}

	function demandBarWidth(score: number): string {
		return `${Math.min(100, Math.max(5, Math.round(score)))}%`;
	}

	function estEarnings(z: HeatmapPoint): string {
		const base = 40;
		const surge = z.surge_multiplier ?? 1;
		return `৳${Math.round(base * surge)}–${Math.round(base * surge * 1.6)}`;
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
				popup: `<div style="font-size:12px;min-width:160px;">
					<div style="font-weight:700;margin-bottom:4px;">${z.zone_name || 'Zone'}</div>
					<div>${i18n.isBangla ? 'সার্জ' : 'Surge'}: <b>${(z.surge_multiplier ?? 1).toFixed(2)}x</b></div>
					<div>${i18n.isBangla ? 'অর্ডার' : 'Orders'}: ${z.active_orders} · ${i18n.isBangla ? 'রাইডার' : 'Riders'}: ${z.active_drivers}</div>
					<div>${i18n.isBangla ? 'অপেক্ষা' : 'Wait'}: ~${z.estimated_wait_min || 5} ${i18n.isBangla ? 'মি.' : 'min'}</div>
				</div>`
			};
		})
	);

	let markers = $derived<MapMarker[]>([
		...(gpsPos
			? [{ id: 'me', lat: gpsPos[0], lng: gpsPos[1], kind: 'rider' as const, label: i18n.isBangla ? 'আপনি' : 'You', popup: i18n.isBangla ? '<b>আপনার অবস্থান</b>' : '<b>Your position</b>' }]
			: []),
		...zones
			.filter((z) => z.demand_level === 'high' || z.active_orders > 0 || (z.surge_multiplier ?? 1) > 1.0)
			.map((z, i) => ({
				id: `hot-${z.zone_id || i}`,
				lat: z.lat,
				lng: z.lng,
				kind: (z.demand_level === 'high' || (z.surge_multiplier ?? 1) > 1.0 ? 'hot' : 'pin') as 'hot' | 'pin',
				label: `${z.zone_name || 'Zone'} (${(z.surge_multiplier ?? 1).toFixed(1)}x)`,
				popup: `<b>${z.zone_name || (i18n.isBangla ? 'ডেলিভারি জোন' : 'Zone')}</b><br/>${zoneAction(z)}`
			}))
	]);

	// ── Data loading ──────────────────────────────────────────────────────────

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
				lastUpdated = new Date();
				if (zones.length === 0) selectedZone = null;
			} else {
				toast.error(res.message || res.error || (i18n.isBangla ? 'হিটম্যাপ লোড ব্যর্থ' : 'Failed to load heatmap'));
			}
		} catch {
			toast.error(i18n.isBangla ? 'হিটম্যাপ লোড করতে সমস্যা হয়েছে' : 'Failed to load demand heatmap');
		} finally {
			loading = false;
		}
	}

	function startAutoRefresh() {
		countdown = AUTO_REFRESH_SEC;
		refreshTimer = setInterval(() => {
			loadHeatmap();
			countdown = AUTO_REFRESH_SEC;
		}, AUTO_REFRESH_SEC * 1000);
		countdownTimer = setInterval(() => {
			countdown = Math.max(0, countdown - 1);
		}, 1000);
	}

	function openGoogleMaps(lat: number, lng: number) {
		const originParam = gpsPos ? `&origin=${gpsPos[0]},${gpsPos[1]}` : '';
		window.open(`https://www.google.com/maps/dir/?api=1${originParam}&destination=${lat},${lng}`, '_blank');
	}

	let geoWatchId: number | null = null;
	let heatmapLoaded = false;

	onMount(() => {
		if (typeof navigator !== 'undefined' && navigator.geolocation) {
			geoWatchId = navigator.geolocation.watchPosition(
				(pos) => {
					gpsPos = [pos.coords.latitude, pos.coords.longitude];
					if (!heatmapLoaded) { heatmapLoaded = true; loadHeatmap(); }
				},
				() => { if (!heatmapLoaded) { heatmapLoaded = true; loadHeatmap(); } },
				{ enableHighAccuracy: true, timeout: 8000, maximumAge: 10000 }
			);
		} else {
			loadHeatmap();
		}
		startAutoRefresh();
	});

	onDestroy(() => {
		if (geoWatchId !== null && typeof navigator !== 'undefined') navigator.geolocation.clearWatch(geoWatchId);
		if (refreshTimer) clearInterval(refreshTimer);
		if (countdownTimer) clearInterval(countdownTimer);
	});
</script>

<svelte:head>
	<title>{i18n.isBangla ? 'লাইভ ডিমান্ড হিটম্যাপ' : 'AI Demand Heatmap'} | KAZI Rider</title>
</svelte:head>

<div class="space-y-4 max-w-5xl mx-auto">

	<!-- ── Header ── -->
	<div class="flex items-center justify-between gap-2">
		<div>
			<h1 class="text-lg font-black text-slate-900 flex items-center gap-2">
				<Flame class="w-5 h-5 text-rose-500" />
				{i18n.isBangla ? 'লাইভ ডিমান্ড হিটম্যাপ' : 'Live Demand Heatmap'}
			</h1>
			<p class="text-[11px] text-slate-400 mt-0.5">
				{i18n.isBangla ? 'রিয়েল-টাইম অর্ডার ঘনত্ব ও সার্জ জোন' : 'Real-time order density & surge zones'}
			</p>
		</div>
		<div class="flex items-center gap-2 shrink-0">
			{#if gpsPos}
				<span class="text-[10px] font-bold text-emerald-600 bg-emerald-50 border border-emerald-200 rounded-full px-2 py-0.5 flex items-center gap-1">
					<Compass class="w-3 h-3" /> GPS
				</span>
			{/if}
			<span class="text-[10px] font-mono text-slate-500 bg-slate-100 rounded-full px-2 py-0.5 flex items-center gap-1">
				<Clock class="w-3 h-3" /> {countdown}s
			</span>
			<Button
				variant="outline"
				size="sm"
				onclick={loadHeatmap}
				disabled={loading}
				class="rounded-xl text-xs font-bold border-slate-200 h-7 px-2.5 cursor-pointer"
			>
				<RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin' : ''}" />
			</Button>
		</div>
	</div>

	<!-- ── Stats strip ── -->
	<div class="grid grid-cols-4 gap-2">
		{#each [
			{ label: i18n.isBangla ? 'জোন' : 'Zones', val: formatNumber(zones.length), Icon: MapPin, color: 'text-violet-600' },
			{ label: i18n.isBangla ? 'অর্ডার' : 'Orders', val: formatNumber(totalLiveOrders), Icon: Package, color: 'text-rose-500' },
			{ label: i18n.isBangla ? 'রাইডার' : 'Riders', val: formatNumber(totalOnlineDrivers), Icon: Users, color: 'text-emerald-600' },
			{ label: i18n.isBangla ? 'পিক সার্জ' : 'Peak Surge', val: `${peakSurge.toFixed(1)}x`, Icon: Zap, color: 'text-amber-500' }
		] as s}
			<div class="bg-white border border-slate-200/80 rounded-xl p-2.5 flex items-center gap-2 shadow-xs">
				<svelte:component this={s.Icon} class="w-4 h-4 {s.color} shrink-0" />
				<div>
					<div class="text-[9px] text-slate-400 font-bold uppercase leading-none">{s.label}</div>
					<div class="text-sm font-black text-slate-900 font-mono leading-tight">{s.val}</div>
				</div>
			</div>
		{/each}
	</div>

	<!-- ── Best Pick banner ── -->
	{#if bestZone && !loading}
		<div class="relative bg-gradient-to-r from-violet-600 to-indigo-600 rounded-2xl p-3.5 text-white overflow-hidden">
			<div class="absolute inset-0 opacity-10 bg-[radial-gradient(circle_at_70%_50%,white,transparent)]"></div>
			<div class="relative flex items-center justify-between gap-3">
				<div class="min-w-0">
					<div class="flex items-center gap-1.5 mb-0.5">
						<Star class="w-3.5 h-3.5 text-yellow-300 fill-yellow-300" />
						<span class="text-[10px] font-bold text-violet-200 uppercase tracking-wide">
							{i18n.isBangla ? 'AI সুপারিশ — এখনই যান' : 'AI Pick — Go Now'}
						</span>
					</div>
					<div class="font-black text-sm truncate">{bestZone.zone_name || (i18n.isBangla ? 'সেরা জোন' : 'Best Zone')}</div>
					<div class="flex items-center gap-2 mt-1 flex-wrap">
						<span class="text-[11px] text-violet-200 flex items-center gap-1">
							<Zap class="w-3 h-3 text-yellow-300" />
							{(bestZone.surge_multiplier ?? 1).toFixed(1)}x
						</span>
						<span class="text-[11px] text-violet-200">·</span>
						<span class="text-[11px] text-violet-200 flex items-center gap-1">
							<Package class="w-3 h-3" />
							{bestZone.active_orders} {i18n.isBangla ? 'অর্ডার' : 'orders'}
						</span>
						{#if bestZone.distance_km != null}
							<span class="text-[11px] text-violet-200">·</span>
							<span class="text-[11px] text-violet-200">
								{bestZone.distance_km.toFixed(1)}{i18n.isBangla ? 'কিমি' : 'km'}
							</span>
						{/if}
						<span class="text-[11px] font-bold text-yellow-300 ml-1">
							{i18n.isBangla ? 'আনু.' : 'Est.'} {estEarnings(bestZone)}/{i18n.isBangla ? 'অর্ডার' : 'order'}
						</span>
					</div>
				</div>
				<Button
					size="sm"
					onclick={() => openGoogleMaps(bestZone!.lat, bestZone!.lng)}
					class="bg-white/20 hover:bg-white/30 text-white border border-white/30 rounded-xl text-xs font-bold shrink-0 h-9 px-3 cursor-pointer"
				>
					<Navigation class="w-3.5 h-3.5 mr-1" />
					{i18n.isBangla ? 'যান' : 'Go'}
				</Button>
			</div>
		</div>
	{/if}

	<!-- ── Map ── -->
	<div class="relative rounded-2xl overflow-hidden border border-slate-200/80 shadow-xs">
		<LeafletMap
			center={mapCenter}
			zoom={selectedZone ? 14 : 11}
			{markers}
			{circles}
			height="h-[340px]"
			fitBounds={!selectedZone && zones.length > 0}
		/>
		<!-- Map legend overlay -->
		<div class="absolute bottom-3 left-3 bg-white/90 backdrop-blur-sm rounded-xl px-2.5 py-1.5 border border-slate-200/60 shadow-sm flex items-center gap-3 text-[10px] font-bold text-slate-600">
			<span class="flex items-center gap-1">
				<span class="w-2.5 h-2.5 rounded-full bg-rose-500 opacity-80 inline-block"></span>
				{i18n.isBangla ? 'উচ্চ' : 'High'}
			</span>
			<span class="flex items-center gap-1">
				<span class="w-2.5 h-2.5 rounded-full bg-amber-400 opacity-80 inline-block"></span>
				{i18n.isBangla ? 'মাঝারি' : 'Med'}
			</span>
			<span class="flex items-center gap-1">
				<span class="w-2.5 h-2.5 rounded-full bg-emerald-500 opacity-80 inline-block"></span>
				{i18n.isBangla ? 'স্বাভাবিক' : 'Low'}
			</span>
		</div>
		{#if lastUpdated}
			<div class="absolute bottom-3 right-3 bg-white/90 backdrop-blur-sm rounded-xl px-2 py-1 border border-slate-200/60 shadow-sm text-[9px] text-slate-400 font-mono">
				{lastUpdatedLabel}
			</div>
		{/if}
	</div>

	<!-- ── Filter / Sort ── -->
	{#if !loading && zones.length > 0}
		<div class="flex items-center gap-2 flex-wrap">
			<span class="text-[10px] font-bold text-slate-400 flex items-center gap-1 uppercase">
				<Filter class="w-3 h-3" />
			</span>
			{#each [
				{ val: 'all', label: i18n.isBangla ? 'সব' : 'All' },
				{ val: 'high', label: i18n.isBangla ? 'উচ্চ' : 'High' },
				{ val: 'medium', label: i18n.isBangla ? 'মাঝারি' : 'Med' }
			] as f}
				<button
					onclick={() => (filterLevel = f.val as typeof filterLevel)}
					class="text-[11px] font-bold px-2.5 py-1 rounded-full border transition-all cursor-pointer
						{filterLevel === f.val
							? 'bg-violet-600 text-white border-violet-600'
							: 'bg-white text-slate-600 border-slate-200 hover:border-violet-300'}"
				>
					{f.label}
				</button>
			{/each}
			<div class="ml-auto flex items-center gap-1">
				<button
					onclick={() => (sortBy = sortBy === 'demand' ? 'distance' : 'demand')}
					class="text-[11px] font-bold text-slate-500 hover:text-violet-600 cursor-pointer transition-colors flex items-center gap-1"
				>
					<ArrowUpDown class="w-3 h-3" />
					{sortBy === 'demand'
						? (i18n.isBangla ? 'চাহিদা অনুযায়ী' : 'By Demand')
						: (i18n.isBangla ? 'দূরত্ব অনুযায়ী' : 'By Distance')}
				</button>
			</div>
		</div>
	{/if}

	<!-- ── Zone cards ── -->
	{#if loading}
		<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3">
			{#each [1, 2, 3] as _}
				<div class="h-36 rounded-2xl bg-white border border-slate-200/80 animate-pulse"></div>
			{/each}
		</div>
	{:else if zones.length === 0}
		<div class="bg-white border border-slate-200/80 rounded-2xl p-8 text-center">
			<Flame class="w-8 h-8 text-slate-200 mx-auto mb-2" />
			<p class="text-sm font-bold text-slate-700">
				{i18n.isBangla ? 'কোনো সক্রিয় জোন নেই' : 'No Active Zones'}
			</p>
			<p class="text-xs text-slate-400 mt-1">
				{i18n.isBangla ? 'ডেটা আসলে এখানে দেখা যাবে' : 'Zones will appear as demand builds'}
			</p>
		</div>
	{:else if displayZones.length === 0}
		<div class="bg-white border border-slate-200/80 rounded-2xl p-6 text-center">
			<p class="text-sm text-slate-500">
				{i18n.isBangla ? 'এই ফিল্টারে কোনো জোন নেই' : 'No zones match this filter'}
			</p>
		</div>
	{:else}
		<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3">
			{#each displayZones as zone}
				{@const c = demandColor(zone.demand_level)}
				{@const isHigh = zone.demand_level === 'high'}
				{@const isSelected = selectedZone?.zone_id === zone.zone_id && selectedZone?.zone_name === zone.zone_name}
				{@const isBest = bestZone?.zone_name === zone.zone_name && bestZone?.lat === zone.lat}
				<div
					role="button"
					tabindex="0"
					onclick={() => (selectedZone = isSelected ? null : zone)}
					onkeydown={(e) => e.key === 'Enter' && (selectedZone = isSelected ? null : zone)}
					class="relative bg-white border rounded-2xl p-3.5 cursor-pointer transition-all space-y-2.5
						{isSelected ? 'border-violet-500 ring-2 ring-violet-500/15 bg-violet-50/20' : 'border-slate-200/80 hover:border-violet-300'}
						{isHigh ? 'demand-pulse' : ''}"
				>
					<!-- Best badge -->
					{#if isBest}
						<span class="absolute -top-1.5 -right-1.5 bg-violet-600 text-white text-[9px] font-black rounded-full px-1.5 py-0.5 flex items-center gap-0.5 shadow">
							<Star class="w-2.5 h-2.5 fill-white" />
							{i18n.isBangla ? 'সেরা' : 'Best'}
						</span>
					{/if}

					<!-- Zone name + surge -->
					<div class="flex items-start justify-between gap-2">
						<div class="min-w-0">
							<h3 class="font-bold text-sm text-slate-900 flex items-center gap-1.5">
								<MapPin class="w-3.5 h-3.5 {isHigh ? 'text-rose-500' : 'text-slate-400'} shrink-0" />
								<span class="truncate">{zone.zone_name || (i18n.isBangla ? 'ডেলিভারি জোন' : 'Zone')}</span>
							</h3>
							<p class="text-[10px] text-slate-400 mt-0.5 line-clamp-1">{zoneAction(zone)}</p>
						</div>
						<div class="flex flex-col items-end gap-1 shrink-0">
							<span class="text-[11px] font-black px-2 py-0.5 rounded-full border flex items-center gap-0.5
								{(zone.surge_multiplier ?? 1) > 1.0 ? 'bg-rose-50 text-rose-600 border-rose-200' : 'bg-slate-50 text-slate-500 border-slate-200'}">
								<Zap class="w-3 h-3" />{(zone.surge_multiplier ?? 1).toFixed(1)}x
							</span>
							<span class="text-[9px] font-bold {c.text} {c.bg} border {c.border} rounded-full px-1.5 py-0.5">
								{demandLabel(zone.demand_level)}
							</span>
						</div>
					</div>

					<!-- Demand bar -->
					<div>
						<div class="flex justify-between text-[9px] text-slate-400 mb-1">
							<span>{i18n.isBangla ? 'চাহিদা মাত্রা' : 'Demand'}</span>
							<span class="font-mono font-bold text-slate-600">{Math.min(100, Math.round(zone.demand_score))}%</span>
						</div>
						<div class="h-1.5 bg-slate-100 rounded-full overflow-hidden">
							<div class="h-full {c.bar} rounded-full transition-all" style="width: {demandBarWidth(zone.demand_score)}"></div>
						</div>
					</div>

					<!-- Stats row -->
					<div class="grid grid-cols-3 gap-1.5 text-center bg-slate-50 rounded-xl p-2 border border-slate-100">
						<div>
							<div class="text-[9px] text-slate-400">{i18n.isBangla ? 'অর্ডার' : 'Orders'}</div>
							<div class="text-xs font-black text-slate-900 font-mono">{formatNumber(zone.active_orders)}</div>
						</div>
						<div>
							<div class="text-[9px] text-slate-400">{i18n.isBangla ? 'রাইডার' : 'Riders'}</div>
							<div class="text-xs font-black text-slate-900 font-mono">{formatNumber(zone.active_drivers)}</div>
						</div>
						<div>
							<div class="text-[9px] text-slate-400">
								{gpsPos && zone.distance_km != null
									? (i18n.isBangla ? 'দূরত্ব' : 'Dist.')
									: (i18n.isBangla ? 'অপেক্ষা' : 'Wait')}
							</div>
							<div class="text-xs font-black text-emerald-600 font-mono">
								{#if gpsPos && zone.distance_km != null}
									{zone.distance_km.toFixed(1)}{i18n.isBangla ? 'কিমি' : 'km'}
								{:else}
									~{zone.estimated_wait_min || 5}{i18n.isBangla ? 'মি' : 'm'}
								{/if}
							</div>
						</div>
					</div>

					<!-- Est earnings + navigate -->
					<div class="flex items-center justify-between gap-2">
						<span class="text-[10px] font-bold text-slate-500 flex items-center gap-1">
							<TrendingUp class="w-3 h-3 text-emerald-500" />
							<span class="text-emerald-600">{estEarnings(zone)}</span>
							<span class="text-slate-400">/{i18n.isBangla ? 'অর্ডার' : 'order'}</span>
						</span>
						<Button
							size="sm"
							onclick={(e: MouseEvent) => { e.stopPropagation(); openGoogleMaps(zone.lat, zone.lng); }}
							class="h-7 px-2.5 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-[11px] font-bold cursor-pointer"
						>
							<Navigation class="w-3 h-3 mr-1" />
							{i18n.isBangla ? 'নেভিগেট' : 'Go'}
						</Button>
					</div>
				</div>
			{/each}
		</div>
	{/if}
</div>

<style>
	.demand-pulse {
		animation: demandGlow 2.5s ease-in-out infinite;
	}
	@keyframes demandGlow {
		0%, 100% { box-shadow: 0 0 0 0 rgba(239, 68, 68, 0); }
		50% { box-shadow: 0 0 0 4px rgba(239, 68, 68, 0.12); }
	}
</style>
