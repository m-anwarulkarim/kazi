<script lang="ts">
	import { onMount } from 'svelte';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
	import { country } from '$lib/stores/country.svelte';
	import { api } from '$lib/api';
	import { toast } from 'svelte-sonner';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import LeafletMap, { type MapMarker, type MapCircle } from '$lib/components/map/leaflet-map.svelte';
	import {
		MapPin,
		Flame,
		Send,
		Users,
		CheckCircle2,
		Sparkles,
		Tag,
		SlidersHorizontal,
		RefreshCw,
		Loader2,
		Radio,
		Layers,
		Compass,
		Calendar,
		ArrowRight,
		Trophy,
		PartyPopper,
		Package
	} from 'lucide-svelte';

	let isBn = $derived(i18n.locale === 'bn' || i18n.isBangla);

	interface GeoEvent {
		id: string;
		title: string;
		body: string;
		latitude: number;
		longitude: number;
		radius_meters: number;
		coupon_code?: string;
		source: string;
		status: string;
		target_count: number;
		sent_count: number;
		created_at: string;
		dispatched_at?: string;
	}

	interface CrowdHotspot {
		zone_id: string;
		zone_name: string;
		latitude: number;
		longitude: number;
		active_orders: number;
		audience_count: number;
		demand_score: number;
		surge_level: string;
		recommended_msg: string;
	}

	interface OverviewData {
		stats: {
			total_events: number;
			active_today: number;
			total_sent: number;
		};
		events: GeoEvent[];
		hotspots: CrowdHotspot[];
	}

	let loading = $state(true);
	let data = $state<OverviewData | null>(null);

	// Event Form State
	let title = $state('Local Zone Special Offer!');
	let body = $state('Get fast delivery in your area! Enjoy 15% off on your next order.');
	let couponCode = $state('LOCAL15');
	let currentLat = $state(country.current.default_lat);
	let currentLng = $state(country.current.default_lng);
	let radiusMeters = $state(2500); // 2.5 km
	let locationName = $state(country.current.name || 'City Center');

	// Audience Estimation
	let estimating = $state(false);
	let estimatedUsers = $state<number>(0);
	let activeTokens = $state<number>(0);
	let sending = $state(false);
	let triggeringHotspot = $state<string | null>(null);

	// Country-agnostic Venue / Area Presets centered on active country
	const VENUE_PRESETS = $derived([
		{ nameBn: '', nameEn: 'City Center', lat: country.current.default_lat, lng: country.current.default_lng },
		{ nameBn: '', nameEn: 'North District', lat: Number((country.current.default_lat + 0.025).toFixed(4)), lng: country.current.default_lng },
		{ nameBn: '', nameEn: 'South District', lat: Number((country.current.default_lat - 0.025).toFixed(4)), lng: country.current.default_lng },
		{ nameBn: '', nameEn: 'East Business Hub', lat: country.current.default_lat, lng: Number((country.current.default_lng + 0.025).toFixed(4)) },
		{ nameBn: '', nameEn: 'West Commercial Zone', lat: country.current.default_lat, lng: Number((country.current.default_lng - 0.025).toFixed(4)) }
	]);

	function selectPreset(preset: { nameBn: string; nameEn: string; lat: number; lng: number }) {
		currentLat = preset.lat;
		currentLng = preset.lng;
		locationName = preset.nameEn;
		title = `${preset.nameEn} Special Live Offer!`;
		body = `Enjoy your favorite food delivered fast around ${preset.nameEn}!`;
		estimateAudience();
	}

	function handleMapClick(lat: number, lng: number) {
		currentLat = Number(lat.toFixed(6));
		currentLng = Number(lng.toFixed(6));
		locationName = `Custom Location (${currentLat}, ${currentLng})`;
		estimateAudience();
	}

	async function loadOverview() {
		loading = true;
		try {
			const res = await api.get<OverviewData>('/admin/geo-events/overview');
			if (res.success && res.data) {
				data = res.data;
			}
		} catch {
			toast.error(t('failed_to_load_geoevents'));
		} finally {
			loading = false;
		}
	}

	async function estimateAudience() {
		estimating = true;
		try {
			const res = await api.post<{
				estimated_users: number;
				active_devices: number;
				radius_meters: number;
			}>('/admin/geo-events/estimate', {
				latitude: currentLat,
				longitude: currentLng,
				radius_meters: radiusMeters
			});
			if (res.success && res.data) {
				estimatedUsers = res.data.estimated_users || 0;
				activeTokens = res.data.active_devices || 0;
			}
		} catch {
			// Soft fail
		} finally {
			estimating = false;
		}
	}

	async function handleDispatch(dispatchNow: boolean) {
		if (!title.trim() || !body.trim()) {
			toast.error(t('title_and_body_are_required'));
			return;
		}

		sending = true;
		try {
			const res = await api.post<{ id: string }>('/admin/geo-events', {
				title: title.trim(),
				body: body.trim(),
				latitude: currentLat,
				longitude: currentLng,
				radius_meters: radiusMeters,
				coupon_code: couponCode.trim() ? couponCode.trim().toUpperCase() : undefined,
				dispatch_now: dispatchNow,
				source: 'manual_admin'
			});

			if (res.success) {
				toast.success(
					dispatchNow
						? t('geonotification_broadcasted_to_nearby_users')
						: t('event_saved_successfully')
				);
				await loadOverview();
				await estimateAudience();
			} else {
				toast.error(res.error || (t('operation_failed')));
			}
		} catch {
			toast.error(t('server_error'));
		} finally {
			sending = false;
		}
	}

	async function handleHotspotTrigger(hotspot: CrowdHotspot) {
		triggeringHotspot = hotspot.zone_id;
		try {
			const res = await api.post('/admin/geo-events/crowd-spike-promo', {
				zone_name: hotspot.zone_name,
				latitude: hotspot.latitude,
				longitude: hotspot.longitude,
				radius_meters: 3000,
				title: `Hot Deal in ${hotspot.zone_name}!`,
				body: hotspot.recommended_msg || `Order great food with fast delivery in ${hotspot.zone_name}!`
			});
			if (res.success) {
				toast.success(res.message || (t('hotspot_push_dispatched')));
				await loadOverview();
			} else {
				toast.error(res.error || (t('failed_to_dispatch')));
			}
		} catch {
			toast.error(t('server_error'));
		} finally {
			triggeringHotspot = null;
		}
	}

	// Dynamic Map Visuals
	let mapCenter = $derived<[number, number]>([currentLat, currentLng]);

	let mapMarkers = $derived<MapMarker[]>([
		{
			id: 'active_event_pin',
			lat: currentLat,
			lng: currentLng,
			label: locationName,
			kind: 'pin',
			color: '#5B4DFF',
			popup: `<b>${locationName}</b><br/>Radius: ${(radiusMeters / 1000).toFixed(1)} km`
		},
		...(data?.hotspots ?? []).map((h) => ({
			id: `hotspot_${h.zone_id}`,
			lat: h.latitude,
			lng: h.longitude,
			label: `${h.zone_name} (Hotspot)`,
			kind: 'hot' as const,
			color: '#EF4444',
			popup: `<b>${h.zone_name}</b><br/>Active Orders: ${h.active_orders} | Score: ${h.demand_score}`
		}))
	]);

	let mapCircles = $derived<MapCircle[]>([
		{
			id: 'event_radius_circle',
			lat: currentLat,
			lng: currentLng,
			radius: radiusMeters,
			color: '#5B4DFF',
			fillColor: '#818CF8',
			fillOpacity: 0.22,
			popup: `Target Zone: ${(radiusMeters / 1000).toFixed(1)} km radius`
		}
	]);

	onMount(() => {
		loadOverview();
		estimateAudience();
	});
</script>

<div class="space-y-6">
	<!-- Summary Stats Bar -->
	<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
		<Card class="border-slate-200/80 shadow-sm bg-gradient-to-br from-white to-slate-50/50">
			<CardContent class="p-4 flex items-center justify-between">
				<div>
					<p class="text-xs font-semibold text-slate-500 uppercase tracking-wider">
						{t('total_geoevents')}
					</p>
					<p class="text-2xl font-black text-slate-900 mt-1">
						{data?.stats.total_events ?? 0}
					</p>
				</div>
				<div class="w-11 h-11 rounded-2xl bg-indigo-50 border border-indigo-100 flex items-center justify-center text-[#5B4DFF]">
					<Compass class="w-5 h-5" />
				</div>
			</CardContent>
		</Card>

		<Card class="border-slate-200/80 shadow-sm bg-gradient-to-br from-white to-slate-50/50">
			<CardContent class="p-4 flex items-center justify-between">
				<div>
					<p class="text-xs font-semibold text-slate-500 uppercase tracking-wider">
						{t('active_events_today')}
					</p>
					<p class="text-2xl font-black text-emerald-600 mt-1">
						{data?.stats.active_today ?? 0}
					</p>
				</div>
				<div class="w-11 h-11 rounded-2xl bg-emerald-50 border border-emerald-100 flex items-center justify-center text-emerald-600">
					<Radio class="w-5 h-5 animate-pulse" />
				</div>
			</CardContent>
		</Card>

		<Card class="border-slate-200/80 shadow-sm bg-gradient-to-br from-white to-slate-50/50">
			<CardContent class="p-4 flex items-center justify-between">
				<div>
					<p class="text-xs font-semibold text-slate-500 uppercase tracking-wider">
						{t('total_pushes_delivered')}
					</p>
					<p class="text-2xl font-black text-slate-900 mt-1">
						{data?.stats.total_sent ?? 0}
					</p>
				</div>
				<div class="w-11 h-11 rounded-2xl bg-violet-50 border border-violet-100 flex items-center justify-center text-violet-600">
					<Send class="w-5 h-5" />
				</div>
			</CardContent>
		</Card>

		<Card class="border-slate-200/80 shadow-sm bg-gradient-to-br from-white to-slate-50/50">
			<CardContent class="p-4 flex items-center justify-between">
				<div>
					<p class="text-xs font-semibold text-slate-500 uppercase tracking-wider">
						{t('detected_hotspots')}
					</p>
					<p class="text-2xl font-black text-rose-600 mt-1">
						{data?.hotspots.length ?? 0}
					</p>
				</div>
				<div class="w-11 h-11 rounded-2xl bg-rose-50 border border-rose-100 flex items-center justify-center text-rose-600">
					<Flame class="w-5 h-5" />
				</div>
			</CardContent>
		</Card>
	</div>

	<!-- Method 3: Live Crowd Spike / Hotspots Recommendation Carousel -->
	{#if (data?.hotspots ?? []).length > 0}
		<Card class="border-rose-200/70 bg-gradient-to-r from-rose-50/60 via-amber-50/30 to-white shadow-sm overflow-hidden">
			<CardHeader class="pb-2.5 pt-4 px-5 border-b border-rose-100/70 flex flex-row items-center justify-between">
				<div class="flex items-center gap-2">
					<span class="relative flex h-3 w-3">
						<span class="animate-ping absolute inline-flex h-full w-full rounded-full bg-rose-400 opacity-75"></span>
						<span class="relative inline-flex rounded-full h-3 w-3 bg-rose-500"></span>
					</span>
					<CardTitle class="text-sm font-black text-slate-900 flex items-center gap-2">
						<span>{t('method_3_live_crowd_spike_heatmap_hotspots')}</span>
					</CardTitle>
				</div>
				<Badge class="bg-rose-500 text-white font-extrabold text-[10px] px-2 py-0.5">
					{t('realtime_demand_spike')}
				</Badge>
			</CardHeader>
			<CardContent class="p-4">
				<div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-3.5">
					{#each data?.hotspots ?? [] as spot}
						<div class="p-3.5 rounded-xl border border-rose-200/80 bg-white/90 shadow-sm flex flex-col justify-between hover:shadow-md transition-all">
							<div>
								<div class="flex items-center justify-between gap-2 mb-1.5">
									<h4 class="font-extrabold text-sm text-slate-900 flex items-center gap-1.5">
										<MapPin class="w-4 h-4 text-rose-500 shrink-0" />
										<span class="truncate">{spot.zone_name}</span>
									</h4>
									<Badge class="text-[10px] font-bold {spot.active_orders >= 4 ? 'bg-rose-500 text-white' : 'bg-amber-100 text-amber-800'}">
										{spot.surge_level}
									</Badge>
								</div>
								<p class="text-xs text-slate-600 line-clamp-2 leading-relaxed">
									{spot.recommended_msg}
								</p>
								<div class="mt-2.5 flex items-center gap-3 text-[11px] font-semibold text-slate-500">
									<span class="inline-flex items-center gap-1"><Package class="w-3.5 h-3.5 text-slate-400 shrink-0" /> {t('active_orders')}: <strong class="text-slate-800">{spot.active_orders}</strong></span>
									<span class="inline-flex items-center gap-1"><Users class="w-3.5 h-3.5 text-slate-400 shrink-0" /> {t('target_audience')}: <strong class="text-slate-800">{spot.audience_count}</strong></span>
								</div>
							</div>
							<div class="mt-3 pt-2.5 border-t border-slate-100 flex items-center justify-between gap-2">
								<button
									type="button"
									onclick={() => {
										currentLat = spot.latitude;
										currentLng = spot.longitude;
										locationName = spot.zone_name;
										title = `${spot.zone_name} Special Offer!`;
										body = spot.recommended_msg;
										estimateAudience();
									}}
									class="text-[11px] font-bold text-[#5B4DFF] hover:underline flex items-center gap-1 cursor-pointer"
								>
									<span>{t('view_on_map')}</span>
									<ArrowRight class="w-3 h-3" />
								</button>
								<Button
									size="sm"
									disabled={triggeringHotspot === spot.zone_id}
									onclick={() => handleHotspotTrigger(spot)}
									class="h-7 px-2.5 rounded-lg text-xs font-black bg-rose-600 hover:bg-rose-700 text-white cursor-pointer gap-1"
								>
									{#if triggeringHotspot === spot.zone_id}
										<Loader2 class="w-3 h-3 animate-spin" />
									{:else}
										<Send class="w-3 h-3" />
									{/if}
									<span>{t('1click_push')}</span>
								</Button>
							</div>
						</div>
					{/each}
				</div>
			</CardContent>
		</Card>
	{/if}

	<!-- Method 1: Interactive Map & Event Creator (2-Column Studio) -->
	<div class="grid grid-cols-1 lg:grid-cols-12 gap-6">
		<!-- Left Column: Event Details & Push Configuration -->
		<div class="lg:col-span-5 space-y-4">
			<Card class="border-slate-200/80 shadow-sm">
				<CardHeader class="pb-3 border-b border-slate-100">
					<CardTitle class="text-base font-black text-slate-900 flex items-center gap-2">
						<Radio class="w-4 h-4 text-[#5B4DFF]" />
						<span>{t('method_1_geoevent_push_studio')}</span>
					</CardTitle>
					<p class="text-xs text-slate-500">
						{t('pick_a_location_and_radius_on_map_to_target_nearby')}
					</p>
				</CardHeader>

				<CardContent class="p-5 space-y-4">
					<!-- Preset Venue Quick Buttons -->
					<div>
						<label class="block text-xs font-bold text-slate-700 mb-1.5 flex items-center gap-1.5">
							<Trophy class="w-3.5 h-3.5 text-amber-500 shrink-0" />
							<span>{t('popular_venue_presets')}</span>
						</label>
						<div class="flex flex-wrap gap-1.5">
							{#each VENUE_PRESETS as p}
								<button
									type="button"
									onclick={() => selectPreset(p)}
									class="px-2.5 py-1 text-xs font-bold rounded-lg border transition-all cursor-pointer {(p.nameBn && locationName.includes(p.nameBn)) || locationName.includes(p.nameEn)
										? 'bg-[#5B4DFF] text-white border-[#5B4DFF] shadow-sm'
										: 'bg-slate-50 text-slate-700 border-slate-200 hover:bg-slate-100'}"
								>
									{isBn && p.nameBn ? p.nameBn : p.nameEn}
								</button>
							{/each}
						</div>
					</div>

					<!-- Location Name / Center Coordinates -->
					<div class="p-3 rounded-xl bg-slate-50/80 border border-slate-200 text-xs flex items-center justify-between">
						<div>
							<p class="font-extrabold text-slate-800 flex items-center gap-1.5">
								<MapPin class="w-3.5 h-3.5 text-[#5B4DFF]" />
								<span>{locationName}</span>
							</p>
							<p class="text-slate-400 text-[11px] font-mono mt-0.5">
								Lat: {currentLat.toFixed(4)}, Lng: {currentLng.toFixed(4)}
							</p>
						</div>
						<Badge class="bg-indigo-50 border border-indigo-200 text-indigo-700 text-[10px] font-mono">
							{(radiusMeters / 1000).toFixed(1)} km
						</Badge>
					</div>

					<!-- Radius Slider -->
					<div>
						<div class="flex items-center justify-between text-xs font-bold text-slate-700 mb-1.5">
							<span class="flex items-center gap-1.5">
								<SlidersHorizontal class="w-3.5 h-3.5 text-slate-400" />
								<span>{t('target_radius')}</span>
							</span>
							<span class="text-[#5B4DFF] font-black text-sm">
								{(radiusMeters / 1000).toFixed(1)} {t('km')}
							</span>
						</div>
						<input
							type="range"
							min="500"
							max="8000"
							step="250"
							bind:value={radiusMeters}
							onchange={estimateAudience}
							class="w-full accent-[#5B4DFF] cursor-pointer"
						/>
						<div class="flex justify-between text-[10px] text-slate-400 font-bold mt-1">
							<span>0.5 km</span>
							<span>2.5 km</span>
							<span>5.0 km</span>
							<span>8.0 km</span>
						</div>
					</div>

					<!-- Event Title -->
					<div>
						<label class="block text-xs font-bold text-slate-700 mb-1 flex items-center gap-1.5">
							<PartyPopper class="w-3.5 h-3.5 text-[#5B4DFF] shrink-0" />
							<span>{t('notification_title')}</span>
						</label>
						<input
							type="text"
							bind:value={title}
							placeholder={t('eg_cricket_match_food_special')}
							class="w-full text-xs font-semibold px-3 py-2.5 rounded-xl border border-slate-200 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30 focus:border-[#5B4DFF]"
						/>
					</div>

					<!-- Message Body -->
					<div>
						<label class="block text-xs font-bold text-slate-700 mb-1">
							{t('push_message_body')}
						</label>
						<textarea
							rows="3"
							bind:value={body}
							placeholder={t('the_text_that_appears_on_customer_mobile_screens')}
							class="w-full text-xs font-medium px-3 py-2 rounded-xl border border-slate-200 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30 focus:border-[#5B4DFF] resize-none"
						></textarea>
					</div>

					<!-- Coupon Code Link -->
					<div>
						<label class="block text-xs font-bold text-slate-700 mb-1 flex items-center gap-1.5">
							<Tag class="w-3.5 h-3.5 text-emerald-600" />
							<span>{t('linked_coupon_code_optional')}</span>
						</label>
						<input
							type="text"
							bind:value={couponCode}
							placeholder="LOCAL15 / SAVE20"
							class="w-full text-xs font-mono font-bold uppercase tracking-wider px-3 py-2 rounded-xl border border-slate-200 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30 focus:border-[#5B4DFF]"
						/>
					</div>

					<!-- Live Target Audience Card -->
					<div class="p-3.5 rounded-xl bg-gradient-to-r from-indigo-50/70 to-violet-50/50 border border-indigo-100 flex items-center justify-between">
						<div>
							<p class="text-[11px] font-bold text-indigo-900 uppercase tracking-wider">
								{t('estimated_target_reach')}
							</p>
							<p class="text-lg font-black text-[#5B4DFF] mt-0.5 flex items-center gap-1.5">
								<Users class="w-4 h-4" />
								{#if estimating}
									<span class="text-xs text-slate-400 font-normal">{t('calculating')}</span>
								{:else}
									<span>{estimatedUsers} {t('admin_nav_customers')}</span>
									<span class="text-xs text-slate-500 font-semibold font-mono">({activeTokens} {t('devices')})</span>
								{/if}
							</p>
						</div>
						<Button
							variant="ghost"
							size="sm"
							onclick={estimateAudience}
							disabled={estimating}
							class="h-8 w-8 p-0 rounded-lg text-indigo-700 hover:bg-indigo-100 cursor-pointer"
						>
							<RefreshCw class="w-3.5 h-3.5 {estimating ? 'animate-spin' : ''}" />
						</Button>
					</div>

					<!-- Action Buttons -->
					<div class="pt-2 flex items-center gap-2.5">
						<Button
							onclick={() => handleDispatch(true)}
							disabled={sending}
							class="flex-1 rounded-xl text-xs font-black bg-[#5B4DFF] hover:bg-[#4d3fe6] text-white cursor-pointer py-2.5 gap-1.5 shadow-sm"
						>
							{#if sending}
								<Loader2 class="w-3.5 h-3.5 animate-spin" />
								<span>{t('broadcasting')}</span>
							{:else}
								<Send class="w-3.5 h-3.5" />
								<span>{t('broadcast_push_now')}</span>
							{/if}
						</Button>

						<Button
							variant="outline"
							onclick={() => handleDispatch(false)}
							disabled={sending}
							class="rounded-xl text-xs font-bold cursor-pointer py-2.5 border-slate-200 text-slate-700 hover:bg-slate-100"
						>
							<span>{t('save_draft')}</span>
						</Button>
					</div>
				</CardContent>
			</Card>
		</div>

		<!-- Right Column: Interactive Leaflet Map Visualizer -->
		<div class="lg:col-span-7 space-y-4">
			<Card class="border-slate-200/80 shadow-sm overflow-hidden">
				<CardHeader class="pb-2.5 pt-4 px-5 border-b border-slate-100 flex flex-row items-center justify-between">
					<div>
						<CardTitle class="text-sm font-black text-slate-900 flex items-center gap-2">
							<Layers class="w-4 h-4 text-[#5B4DFF]" />
							<span>{t('interactive_geofence_map')}</span>
						</CardTitle>
						<p class="text-xs text-slate-400">
							{t('click_anywhere_on_map_to_reposition_event_center')}
						</p>
					</div>
					<Badge class="bg-indigo-50 border border-indigo-200 text-indigo-700 text-[11px] font-bold">
						{t('circle_radius')} {(radiusMeters / 1000).toFixed(1)} km
					</Badge>
				</CardHeader>

				<CardContent class="p-0">
					<LeafletMap
						center={mapCenter}
						zoom={13}
						markers={mapMarkers}
						circles={mapCircles}
						height="h-[460px]"
						onMapClick={handleMapClick}
					/>
					<div class="p-3 bg-slate-50 border-t border-slate-100 text-xs text-slate-500 flex flex-wrap items-center justify-between gap-2">
						<span class="flex items-center gap-1.5">
							<span class="w-2.5 h-2.5 rounded-full bg-[#5B4DFF]"></span>
							<span>{t('target_event_center')}</span>
						</span>
						<span class="flex items-center gap-1.5">
							<span class="w-2.5 h-2.5 rounded-full bg-rose-500"></span>
							<span>{t('detected_hotspots')}</span>
						</span>
						<span class="text-[11px] text-slate-400 font-mono">
							Lat: {currentLat.toFixed(4)}, Lng: {currentLng.toFixed(4)}
						</span>
					</div>
				</CardContent>
			</Card>
		</div>
	</div>

	<!-- Event History Log Table -->
	<Card class="border-slate-200/80 shadow-sm">
		<CardHeader class="pb-3 border-b border-slate-100 flex flex-row items-center justify-between">
			<CardTitle class="text-sm font-black text-slate-900 flex items-center gap-2">
				<Calendar class="w-4 h-4 text-[#5B4DFF]" />
				<span>{t('recent_geoevent_history')}</span>
			</CardTitle>
			<Button
				variant="outline"
				size="sm"
				onclick={loadOverview}
				disabled={loading}
				class="h-8 rounded-lg text-xs font-bold cursor-pointer gap-1"
			>
				<RefreshCw class="w-3 h-3 {loading ? 'animate-spin' : ''}" />
				<span>{t('refresh')}</span>
			</Button>
		</CardHeader>

		<CardContent class="p-0 overflow-x-auto">
			<table class="w-full text-left text-xs border-collapse">
				<thead>
					<tr class="bg-slate-50/80 border-b border-slate-200 text-slate-500 font-bold uppercase text-[10px]">
						<th class="py-3 px-4">{t('event_title')}</th>
						<th class="py-3 px-3">{t('source')}</th>
						<th class="py-3 px-3">{t('radius')}</th>
						<th class="py-3 px-3">{t('targeted')}</th>
						<th class="py-3 px-3">{t('sent_count')}</th>
						<th class="py-3 px-3">{t('coupon')}</th>
						<th class="py-3 px-3">{t('admin_col_status')}</th>
						<th class="py-3 px-4">{t('dispatched_at')}</th>
					</tr>
				</thead>
				<tbody class="divide-y divide-slate-100 font-medium text-slate-700">
					{#if (data?.events ?? []).length === 0}
						<tr>
							<td colspan="8" class="text-center py-8 text-slate-400">
								{t('no_geoevents_recorded_yet')}
							</td>
						</tr>
					{:else}
						{#each data?.events ?? [] as evt}
							<tr class="hover:bg-slate-50/60 transition-colors">
								<td class="py-3 px-4 font-bold text-slate-900 max-w-[220px] truncate">
									{evt.title}
								</td>
								<td class="py-3 px-3">
									<Badge class="text-[10px] font-bold {evt.source === 'crowd_spike_auto' ? 'bg-amber-100 text-amber-800' : 'bg-indigo-50 text-indigo-700'}">
										{evt.source === 'crowd_spike_auto' ? (t('auto_spike')) : (t('admin'))}
									</Badge>
								</td>
								<td class="py-3 px-3 font-mono">
									{(evt.radius_meters / 1000).toFixed(1)} km
								</td>
								<td class="py-3 px-3 font-semibold text-slate-800">
									{evt.target_count}
								</td>
								<td class="py-3 px-3 font-black text-emerald-600">
									{evt.sent_count}
								</td>
								<td class="py-3 px-3 font-mono text-[11px] font-bold text-slate-600">
									{evt.coupon_code || '—'}
								</td>
								<td class="py-3 px-3">
									<Badge class="text-[10px] font-extrabold {evt.status === 'completed' ? 'bg-emerald-100 text-emerald-800' : evt.status === 'active' ? 'bg-blue-100 text-blue-800' : 'bg-slate-100 text-slate-600'}">
										{evt.status}
									</Badge>
								</td>
								<td class="py-3 px-4 text-slate-400 text-[11px] whitespace-nowrap font-mono">
									{evt.dispatched_at ? new Date(evt.dispatched_at).toLocaleTimeString() : new Date(evt.created_at).toLocaleTimeString()}
								</td>
							</tr>
						{/each}
					{/if}
				</tbody>
			</table>
		</CardContent>
	</Card>
</div>
