<script lang="ts">
	import { userLocation } from '$lib/stores/location.svelte';
	import { onMount, onDestroy, tick } from 'svelte';
	import { api } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Flame,
		Navigation,
		RotateCw,
		Clock,
		TrendingUp,
		MapPin,
		Sparkles,
		Gauge,
		Users,
		Package,
		ExternalLink
	} from 'lucide-svelte';

	export interface HeatmapZone {
		lat: number;
		lng: number;
		zone_name?: string;
		demand_score: number;
		demand_level?: 'high' | 'medium' | 'low';
		active_orders: number;
		active_drivers: number;
		surge_multiplier: number;
		distance_km?: number;
		estimated_wait_min?: number;
		recommended_action?: string;
	}

	export interface DynamicETA {
		estimated_minutes: number;
		distance_km: number;
		road_distance_km: number;
		surge_multiplier: number;
		traffic_factor: number;
		traffic_level: 'low' | 'moderate' | 'heavy';
		traffic_label_bn: string;
		arrival_time: string;
		optimal_route_hint: string;
	}

	interface RiderAdvice {
		best_zone: string;
		headline: string;
		tips: string[];
		peak_window: string;
		estimated_gain: string;
	}

	interface Props {
		riderLat?: number;
		riderLng?: number;
		vehicleType?: string;
		compact?: boolean;
	}

	let {
		riderLat = 0,
		riderLng = 0,
		vehicleType = 'motorcycle',
		compact = false
	}: Props = $props();

	let effectiveLat = $derived(riderLat && riderLat !== 0 ? riderLat : userLocation.lat);
	let effectiveLng = $derived(riderLng && riderLng !== 0 ? riderLng : userLocation.lng);

	let zones = $state<HeatmapZone[]>([]);
	let loading = $state(true);
	let refreshing = $state(false);
	let selectedZone = $state<HeatmapZone | null>(null);
	let zoneEta = $state<DynamicETA | null>(null);
	let loadingEta = $state(false);
	let aiAdvice = $state<RiderAdvice | null>(null);

	let mapContainer = $state<HTMLDivElement | null>(null);
	let mapInstance: any = null;
	let leafletMod: any = null;
	let layerGroup: any = null;
	let refreshTimer: ReturnType<typeof setInterval> | null = null;

	function zoneColor(level?: string, surge?: number): string {
		if (level === 'high' || (surge ?? 1) >= 1.4) return '#ef4444';
		if (level === 'medium' || (surge ?? 1) >= 1.15) return '#f59e0b';
		return '#10b981';
	}

	function demandBadgeClass(level?: string): string {
		if (level === 'high') return 'bg-rose-100 text-rose-700 border-rose-200';
		if (level === 'medium') return 'bg-amber-100 text-amber-700 border-amber-200';
		return 'bg-emerald-100 text-emerald-700 border-emerald-200';
	}

	function demandLabel(level?: string): string {
		if (i18n.isBangla) {
			if (level === 'high') return 'অতি উচ্চ চাপ';
			if (level === 'medium') return 'মাঝারি চাপ';
			return 'স্বাভাবিক';
		}
		if (level === 'high') return 'High Demand';
		if (level === 'medium') return 'Moderate';
		return 'Normal';
	}

	function trafficBadgeClass(level?: string): string {
		if (level === 'heavy') return 'bg-rose-100 text-rose-700 border-rose-200';
		if (level === 'moderate') return 'bg-amber-100 text-amber-700 border-amber-200';
		return 'bg-emerald-100 text-emerald-700 border-emerald-200';
	}

	function trafficLabel(eta: DynamicETA): string {
		if (i18n.isBangla && eta.traffic_label_bn) return eta.traffic_label_bn;
		if (eta.traffic_level === 'heavy') return 'Heavy Traffic';
		if (eta.traffic_level === 'moderate') return 'Moderate Traffic';
		return 'Smooth Traffic';
	}

	async function loadHeatmap(silent = false) {
		try {
			if (!silent) loading = true;
			else refreshing = true;

			const res = await api.get<HeatmapZone[]>(
				`/logistics/drivers/heatmap?lat=${effectiveLat}&lng=${effectiveLng}`
			);
			if (res.success && Array.isArray(res.data)) {
				zones = [...res.data].sort((a, b) => b.demand_score - a.demand_score);
				if (zones.length > 0 && !selectedZone) {
					await selectZone(zones[0], false);
				}
				renderHeatmapMarkers();
				fetchAIAdvice();
			}
		} catch {
			if (!silent) toast.error(i18n.isBangla ? 'ডিমান্ড হিটম্যাপ লোড করতে সমস্যা হয়েছে' : 'Failed to load demand heatmap');
		} finally {
			loading = false;
			refreshing = false;
		}
	}

	async function fetchAIAdvice() {
		if (zones.length === 0) return;
		try {
			const res = await api.post<RiderAdvice>('/ai/rider/route-advice', {
				lat: effectiveLat,
				lng: effectiveLng,
				vehicle_type: vehicleType,
				zones: zones.slice(0, 6).map((z) => ({
					zone_name: z.zone_name || 'Dhaka Zone',
					lat: z.lat,
					lng: z.lng,
					demand_score: z.demand_score,
					active_orders: z.active_orders,
					active_drivers: z.active_drivers,
					surge_multiplier: z.surge_multiplier,
					distance_km: z.distance_km || 0
				}))
			});
			if (res.success && res.data) {
				aiAdvice = res.data;
			}
		} catch {
			// silent
		}
	}

	async function selectZone(zone: HeatmapZone, panMap = true) {
		selectedZone = zone;
		if (panMap && mapInstance) {
			mapInstance.flyTo([zone.lat, zone.lng], 14, { duration: 0.7 });
		}
		loadingEta = true;
		try {
			const res = await api.get<DynamicETA>(
				`/logistics/eta?from_lat=${effectiveLat}&from_lng=${effectiveLng}&to_lat=${zone.lat}&to_lng=${zone.lng}`
			);
			if (res.success && res.data) {
				zoneEta = res.data;
			}
		} catch {
			zoneEta = null;
		} finally {
			loadingEta = false;
		}
	}

	async function initMap() {
		if (typeof window === 'undefined' || !mapContainer) return;
		if (!leafletMod) {
			try {
				leafletMod = await import('leaflet');
				await import('leaflet/dist/leaflet.css');
			} catch (e) {
				console.error('Leaflet load failed', e);
				return;
			}
		}

		const L = leafletMod.default || leafletMod;
		if (mapInstance) {
			mapInstance.remove();
			mapInstance = null;
		}

		mapInstance = L.map(mapContainer, {
			center: [effectiveLat, effectiveLng],
			zoom: 12,
			zoomControl: true,
			attributionControl: false
		});

		L.tileLayer('https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png', {
			maxZoom: 19
		}).addTo(mapInstance);

		layerGroup = L.layerGroup().addTo(mapInstance);
		setTimeout(() => mapInstance?.invalidateSize(), 150);
		renderHeatmapMarkers();
	}

	function renderHeatmapMarkers() {
		if (!mapInstance || !leafletMod || !layerGroup) return;
		const L = leafletMod.default || leafletMod;
		layerGroup.clearLayers();

		L.circleMarker([effectiveLat, effectiveLng], {
			radius: 8,
			fillColor: '#5B4DFF',
			color: '#ffffff',
			weight: 3,
			fillOpacity: 1
		})
			.bindTooltip(i18n.isBangla ? 'আপনার বর্তমান অবস্থান' : 'Your current location', { direction: 'top' })
			.addTo(layerGroup);

		for (const z of zones) {
			const color = zoneColor(z.demand_level, z.surge_multiplier);
			const radiusMeters = Math.max(450, Math.min(1100, z.demand_score * 10));

			const circle = L.circle([z.lat, z.lng], {
				radius: radiusMeters,
				color,
				weight: 2,
				fillColor: color,
				fillOpacity: z.demand_level === 'high' ? 0.36 : 0.24
			});

			circle.bindTooltip(
				`<div style="font-family:sans-serif;font-size:11px;line-height:1.4">
					<strong>${z.zone_name || (i18n.isBangla ? 'হটস্পট' : 'Hotspot')}</strong><br/>
					${i18n.isBangla ? 'অর্ডার' : 'Orders'}: ${z.active_orders} · ${i18n.isBangla ? 'সার্জ' : 'Surge'}: ${z.surge_multiplier.toFixed(1)}x
				</div>`,
				{ sticky: true }
			);

			circle.on('click', () => selectZone(z, true));
			circle.addTo(layerGroup);
		}
	}

	function openGoogleMapsNav(lat: number, lng: number) {
		const url = `https://www.google.com/maps/dir/?api=1&origin=${effectiveLat},${effectiveLng}&destination=${lat},${lng}&travelmode=driving`;
		window.open(url, '_blank', 'noopener,noreferrer');
	}

	onMount(async () => {
		await tick();
		await initMap();
		await loadHeatmap(false);
		refreshTimer = setInterval(() => loadHeatmap(true), 60000);
	});

	onDestroy(() => {
		if (refreshTimer) clearInterval(refreshTimer);
		if (mapInstance) {
			mapInstance.remove();
			mapInstance = null;
		}
	});
</script>

<div class="rounded-3xl bg-white border border-slate-200/80 shadow-xs overflow-hidden">
	<div class="p-5 border-b border-slate-100 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
		<div class="flex items-center gap-3">
			<div class="w-10 h-10 rounded-2xl bg-gradient-to-br from-rose-500 to-amber-500 text-white flex items-center justify-center shadow-sm">
				<Flame class="w-5 h-5" />
			</div>
			<div>
				<div class="flex items-center gap-2">
					<h2 class="text-sm sm:text-base font-black text-slate-900">
						{i18n.isBangla ? 'এআই ডিমান্ড হিটম্যাপ ও স্মার্ট সময়' : 'AI Demand Heatmap & Smart ETA'}
					</h2>
					<Badge class="bg-rose-50 text-rose-700 border-rose-200 text-[10px] font-bold">
						{i18n.isBangla ? 'লাইভ' : 'Live'}
					</Badge>
				</div>
				<p class="text-[11px] text-slate-500">
					{i18n.isBangla ? 'বেশি অর্ডার ও সার্জ বোনাস এলাকা দেখে দ্রুত পজিশন নিন' : 'Find high-demand zones with surge bonuses and navigate fast'}
				</p>
			</div>
		</div>

		<div class="flex items-center gap-2">
			<div class="hidden md:flex items-center gap-2 text-[10px] font-semibold text-slate-500 mr-2">
				<span class="inline-flex items-center gap-1"><span class="w-2.5 h-2.5 rounded-full bg-rose-500"></span> {i18n.isBangla ? 'উচ্চ সার্জ' : 'High Surge'}</span>
				<span class="inline-flex items-center gap-1"><span class="w-2.5 h-2.5 rounded-full bg-amber-500"></span> {i18n.isBangla ? 'মাঝারি' : 'Moderate'}</span>
				<span class="inline-flex items-center gap-1"><span class="w-2.5 h-2.5 rounded-full bg-emerald-500"></span> {i18n.isBangla ? 'স্বাভাবিক' : 'Normal'}</span>
			</div>
			<Button
				variant="outline"
				size="sm"
				class="rounded-xl h-8 px-3 text-xs gap-1.5 border-slate-200/80"
				onclick={() => loadHeatmap(true)}
				disabled={refreshing}
			>
				<RotateCw class="w-3.5 h-3.5 {refreshing ? 'animate-spin text-[#5B4DFF]' : ''}" />
				<span>{i18n.isBangla ? 'রিফ্রেশ' : 'Refresh'}</span>
			</Button>
		</div>
	</div>

	{#if aiAdvice}
		<div class="mx-5 mt-4 p-4 rounded-2xl bg-gradient-to-r from-[#5B4DFF]/10 via-violet-50 to-amber-50/60 border border-violet-200/70 space-y-2">
			<div class="flex flex-wrap items-center justify-between gap-2">
				<div class="flex items-center gap-2 text-xs font-black text-[#5B4DFF]">
					<Sparkles class="w-4 h-4" />
					<span>{i18n.isBangla ? 'কাজী এআই রাইডার কোচ' : 'KAZI AI Rider Coach'}</span>
				</div>
				<div class="flex items-center gap-2">
					<Badge class="bg-white text-slate-700 border-slate-200 text-[10px] font-bold">
						{aiAdvice.peak_window}
					</Badge>
					<Badge class="bg-emerald-100 text-emerald-800 border-emerald-200 text-[10px] font-bold">
						{aiAdvice.estimated_gain}
					</Badge>
				</div>
			</div>
			<p class="text-xs sm:text-sm font-bold text-slate-900">{aiAdvice.headline}</p>
			{#if aiAdvice.tips?.length && !compact}
				<div class="flex flex-wrap gap-x-4 gap-y-1 pt-0.5">
					{#each aiAdvice.tips as tip}
						<span class="text-[11px] text-slate-600">• {tip}</span>
					{/each}
				</div>
			{/if}
		</div>
	{/if}

	<div class="p-5 grid grid-cols-1 lg:grid-cols-5 gap-4">
		<div class="lg:col-span-3 relative rounded-2xl overflow-hidden border border-slate-200/80 bg-slate-100 {compact ? 'h-64' : 'h-80 sm:h-96'}">
			<div bind:this={mapContainer} class="w-full h-full z-0"></div>
			{#if loading}
				<div class="absolute inset-0 bg-white/80 flex items-center justify-center z-10">
					<div class="text-center space-y-2">
						<div class="w-7 h-7 border-3 border-[#5B4DFF] border-t-transparent rounded-full animate-spin mx-auto"></div>
						<p class="text-[11px] font-bold text-slate-600">
							{i18n.isBangla ? 'হিটম্যাপ জোন লোড হচ্ছে...' : 'Loading heatmap zones...'}
						</p>
					</div>
				</div>
			{/if}
		</div>

		<div class="lg:col-span-2 flex flex-col justify-between gap-3">
			{#if selectedZone}
				<div class="p-4 rounded-2xl bg-slate-50 border border-slate-200/80 space-y-3">
					<div class="flex items-start justify-between gap-2">
						<div>
							<div class="flex items-center gap-1.5 text-[10px] font-bold uppercase tracking-wider text-slate-400">
								<MapPin class="w-3 h-3 text-rose-500" />
								<span>{i18n.isBangla ? 'নির্বাচিত হটস্পট' : 'Selected Hotspot'}</span>
							</div>
							<h3 class="text-sm font-black text-slate-900 mt-0.5">
								{selectedZone.zone_name || (i18n.isBangla ? 'ডিমান্ড জোন' : 'Demand Zone')}
							</h3>
						</div>
						<Badge class="{demandBadgeClass(selectedZone.demand_level)} border text-[10px] font-bold shrink-0">
							{selectedZone.surge_multiplier.toFixed(1)}x {i18n.isBangla ? 'সার্জ' : 'Surge'}
						</Badge>
					</div>

					<div class="grid grid-cols-3 gap-2">
						<div class="p-2.5 rounded-xl bg-white border border-slate-200/70 text-center">
							<Package class="w-3.5 h-3.5 text-[#5B4DFF] mx-auto mb-1" />
							<div class="text-sm font-black font-mono text-slate-900">{selectedZone.active_orders}</div>
							<div class="text-[10px] text-slate-400">{i18n.isBangla ? 'সক্রিয় অর্ডার' : 'Active Orders'}</div>
						</div>
						<div class="p-2.5 rounded-xl bg-white border border-slate-200/70 text-center">
							<Users class="w-3.5 h-3.5 text-emerald-600 mx-auto mb-1" />
							<div class="text-sm font-black font-mono text-slate-900">{selectedZone.active_drivers}</div>
							<div class="text-[10px] text-slate-400">{i18n.isBangla ? 'রাইডার' : 'Riders'}</div>
						</div>
						<div class="p-2.5 rounded-xl bg-white border border-slate-200/70 text-center">
							<TrendingUp class="w-3.5 h-3.5 text-rose-500 mx-auto mb-1" />
							<div class="text-sm font-black font-mono text-slate-900">{Math.round(selectedZone.demand_score)}</div>
							<div class="text-[10px] text-slate-400">{i18n.isBangla ? 'ডিমান্ড স্কোর' : 'Demand Score'}</div>
						</div>
					</div>

					<div class="p-3 rounded-xl bg-white border border-violet-200/70 space-y-2">
						<div class="flex items-center justify-between">
							<span class="text-[11px] font-bold text-[#5B4DFF] flex items-center gap-1">
								<Clock class="w-3.5 h-3.5" />
								{i18n.isBangla ? 'স্মার্ট রুট ও ডায়নামিক ইটিএ' : 'Smart Route & Dynamic ETA'}
							</span>
							{#if zoneEta}
								<Badge class="{trafficBadgeClass(zoneEta.traffic_level)} border text-[10px] font-bold">
									{trafficLabel(zoneEta)}
								</Badge>
							{/if}
						</div>

						{#if loadingEta}
							<div class="text-xs text-slate-400 py-1">
								{i18n.isBangla ? 'রিয়েল-টাইম সময় হিসাব হচ্ছে...' : 'Calculating real-time ETA...'}
							</div>
						{:else if zoneEta}
							<div class="flex items-baseline justify-between">
								<div>
									<span class="text-xl font-black font-mono text-slate-900">
										{zoneEta.estimated_minutes} {i18n.isBangla ? 'মিনিট' : 'min'}
									</span>
									<span class="text-[11px] text-slate-500 ml-1.5">
										({zoneEta.road_distance_km.toFixed(1)} {i18n.isBangla ? 'কিমি রাস্তা' : 'km road'})
									</span>
								</div>
								<span class="text-[11px] font-bold text-emerald-700 font-mono">
									{i18n.isBangla ? 'পৌঁছাবেন' : 'ETA'} ~{zoneEta.arrival_time}
								</span>
							</div>
							<p class="text-[11px] text-slate-600 leading-snug flex items-start gap-1.5">
								<Gauge class="w-3.5 h-3.5 text-amber-500 shrink-0 mt-0.5" />
								<span>{zoneEta.optimal_route_hint}</span>
							</p>
						{/if}
					</div>

					{#if selectedZone.recommended_action}
						<p class="text-[11px] font-semibold text-rose-700 bg-rose-50 border border-rose-100 rounded-xl px-3 py-2">
							🔥 {selectedZone.recommended_action}
						</p>
					{/if}

					<Button
						class="w-full h-10 rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white font-bold text-xs gap-2 shadow-sm shadow-[#5B4DFF]/20"
						onclick={() => selectedZone && openGoogleMapsNav(selectedZone.lat, selectedZone.lng)}
					>
						<Navigation class="w-3.5 h-3.5" />
						<span>{i18n.isBangla ? 'এই হটস্পটে নেভিগেট করুন' : 'Navigate to Hotspot'}</span>
						<ExternalLink class="w-3 h-3 opacity-80" />
					</Button>
				</div>
			{/if}

			<div class="space-y-1.5 max-h-40 overflow-y-auto pr-1">
				{#each zones.slice(0, compact ? 4 : 8) as z}
					<button
						type="button"
						onclick={() => selectZone(z, true)}
						class="w-full p-2.5 rounded-xl border text-left flex items-center justify-between gap-2 transition-all cursor-pointer {
							selectedZone?.zone_name === z.zone_name
								? 'border-[#5B4DFF] bg-violet-50/70'
								: 'border-slate-200/80 bg-white hover:bg-slate-50'
						}"
					>
						<div class="min-w-0">
							<div class="text-xs font-bold text-slate-900 truncate">{z.zone_name}</div>
							<div class="text-[10px] text-slate-500">
								{z.active_orders} {i18n.isBangla ? 'অর্ডার' : 'orders'} · {z.distance_km ? `${z.distance_km.toFixed(1)} ${i18n.isBangla ? 'কিমি' : 'km'}` : demandLabel(z.demand_level)}
							</div>
						</div>
						<Badge class="{demandBadgeClass(z.demand_level)} border text-[10px] font-mono font-bold shrink-0">
							{z.surge_multiplier.toFixed(1)}x
						</Badge>
					</button>
				{/each}
			</div>
		</div>
	</div>
</div>
