<script lang="ts">
	import { onMount } from 'svelte';
	import { i18n } from '$lib/i18n/index.svelte.js';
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
		ArrowRight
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
	let title = $state('🏏 মিরপুর শের-ই-বাংলা স্টেডিয়াম স্পেশাল অফার!');
	let body = $state('স্টেডিয়ামের আশেপাশে ৩০ মিনিটে গরম খাবার ডেলিভারি নিন! ম্যাচ চলাকালীন স্পেশাল ১৫% ছাড়ে খাবার উপভোগ করুন।');
	let couponCode = $state('MATCH15');
	let currentLat = $state(23.8069);
	let currentLng = $state(90.3637);
	let radiusMeters = $state(2500); // 2.5 km
	let locationName = $state('মিরপুর স্টেডিয়াম (Mirpur Stadium)');

	// Audience Estimation
	let estimating = $state(false);
	let estimatedUsers = $state<number>(0);
	let activeTokens = $state<number>(0);
	let sending = $state(false);
	let triggeringHotspot = $state<string | null>(null);

	// Popular Dhaka Venue Presets
	const VENUE_PRESETS = [
		{ nameBn: 'মিরপুর স্টেডিয়াম', nameEn: 'Mirpur Stadium', lat: 23.8069, lng: 90.3637 },
		{ nameBn: 'আইসিসিবি বসুন্ধরা', nameEn: 'ICCB Bashundhara', lat: 23.8223, lng: 90.4497 },
		{ nameBn: 'রবীন্দ্র সরোবর ধানমন্ডি', nameEn: 'Rabindra Sarobar, Dhanmondi', lat: 23.7486, lng: 90.3758 },
		{ nameBn: 'টিএসসি ও ঢাকা বিশ্ববিদ্যালয়', nameEn: 'TSC, Dhaka University', lat: 23.7335, lng: 90.3956 },
		{ nameBn: 'হাতিরঝিল অ্যাম্ফিথিয়েটার', nameEn: 'Hatirjheel', lat: 23.7719, lng: 90.4132 },
		{ nameBn: 'উত্তরা রবীন্দ্র সরণি', nameEn: 'Uttara Sector 3 & 7', lat: 23.8712, lng: 90.3986 }
	];

	function selectPreset(preset: (typeof VENUE_PRESETS)[0]) {
		currentLat = preset.lat;
		currentLng = preset.lng;
		locationName = isBn ? preset.nameBn : preset.nameEn;
		title = `🎉 ${preset.nameBn} স্পেশাল লাইভ অফার!`;
		body = `${preset.nameBn}-এর আশেপাশে দ্রুততম সময়ে আপনার পছন্দের খাবার উপভোগ করুন!`;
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
			toast.error(isBn ? 'জিও-ইভেন্ট তথ্য লোড ব্যর্থ' : 'Failed to load geo-events');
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
			toast.error(isBn ? 'অনুগ্রহ করে শিরোনাম ও বার্তা লিখুন' : 'Title and body are required');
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
						? isBn
							? '🚀 ইভেন্ট নোটিফিকেশন আশেপাশের গ্রাহকদের পাঠানো হয়েছে!'
							: 'Geo-notification broadcasted to nearby users!'
						: isBn
							? 'ইভেন্ট সফলভাবে সংরক্ষিত হয়েছে'
							: 'Event saved successfully'
				);
				await loadOverview();
				await estimateAudience();
			} else {
				toast.error(res.error || (isBn ? 'অপারেশন ব্যর্থ হয়েছে' : 'Operation failed'));
			}
		} catch {
			toast.error(isBn ? 'সার্ভার সংযোগে ত্রুটি' : 'Server error');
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
				title: `🔥 ${hotspot.zone_name} এলাকায় হট ডিল!`,
				body: hotspot.recommended_msg || `${hotspot.zone_name} এলাকায় চমৎকার খাবার দ্রুত ডেলিভারিতে অর্ডার করুন!`
			});
			if (res.success) {
				toast.success(res.message || (isBn ? 'হটস্পট পুশ নোটিফিকেশন পাঠানো হয়েছে!' : 'Hotspot push dispatched!'));
				await loadOverview();
			} else {
				toast.error(res.error || (isBn ? 'ব্যর্থ হয়েছে' : 'Failed to dispatch'));
			}
		} catch {
			toast.error(isBn ? 'সার্ভার ত্রুটি' : 'Server error');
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
			popup: `<b>${locationName}</b><br/>ব্যাসার্ধ: ${(radiusMeters / 1000).toFixed(1)} কিমি`
		},
		...(data?.hotspots ?? []).map((h) => ({
			id: `hotspot_${h.zone_id}`,
			lat: h.latitude,
			lng: h.longitude,
			label: `🔥 ${h.zone_name}`,
			kind: 'hot' as const,
			color: '#EF4444',
			popup: `<b>${h.zone_name}</b><br/>সক্রিয় অর্ডার: ${h.active_orders} | স্কোর: ${h.demand_score}`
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
			popup: `টার্গেট জোন: ${(radiusMeters / 1000).toFixed(1)} কিমি রেডিয়াস`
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
						{isBn ? 'মোট জিও ইভেন্ট' : 'Total Geo-Events'}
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
						{isBn ? 'আজকের সক্রিয় ইভেন্ট' : 'Active Events Today'}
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
						{isBn ? 'মোট পাঠানো পুশ নোটিফিকেশন' : 'Total Pushes Delivered'}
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
						{isBn ? 'লাইভ ক্রাউড হটস্পট' : 'Detected Hotspots'}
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
						<span>{isBn ? 'উপায় ৩: লাইভ ক্রাউড স্পাইক ও হিটম্যাপ হটস্পট (Automated Crowd Spike Alerts)' : 'Method 3: Live Crowd Spike & Heatmap Hotspots'}</span>
					</CardTitle>
				</div>
				<Badge class="bg-rose-500 text-white font-extrabold text-[10px] px-2 py-0.5">
					{isBn ? 'রিয়েল-টাইম ডিমান্ড অ্যালার্ট' : 'Real-time Demand Spike'}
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
									<span>📦 {isBn ? 'সক্রিয় অর্ডার' : 'Active Orders'}: <strong class="text-slate-800">{spot.active_orders}</strong></span>
									<span>👥 {isBn ? 'টার্গেট গ্রাহক' : 'Target Audience'}: <strong class="text-slate-800">{spot.audience_count}</strong></span>
								</div>
							</div>
							<div class="mt-3 pt-2.5 border-t border-slate-100 flex items-center justify-between gap-2">
								<button
									type="button"
									onclick={() => {
										currentLat = spot.latitude;
										currentLng = spot.longitude;
										locationName = spot.zone_name;
										title = `🔥 ${spot.zone_name} স্পেশাল অফার!`;
										body = spot.recommended_msg;
										estimateAudience();
									}}
									class="text-[11px] font-bold text-[#5B4DFF] hover:underline flex items-center gap-1 cursor-pointer"
								>
									<span>{isBn ? 'ম্যাপে দেখুন' : 'View on Map'}</span>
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
									<span>{isBn ? '১-ক্লিকে পুশ' : '1-Click Push'}</span>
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
						<span>{isBn ? 'উপায় ১: জিও-ইভেন্ট ক্রিয়েটর ও পুশ স্টুডিও' : 'Method 1: Geo-Event Push Studio'}</span>
					</CardTitle>
					<p class="text-xs text-slate-500">
						{isBn ? 'ম্যাপে ক্লিক করে বা ভেন্যু সিলেক্ট করে নির্দিষ্ট রেডিয়াসের মানুষদের টার্গেট করুন' : 'Pick a location and radius on map to target nearby customers'}
					</p>
				</CardHeader>

				<CardContent class="p-5 space-y-4">
					<!-- Preset Venue Quick Buttons -->
					<div>
						<label class="block text-xs font-bold text-slate-700 mb-1.5">
							{isBn ? 'জনপ্রিয় ভেন্যুসমূহ (Quick Presets):' : 'Popular Venue Presets:'}
						</label>
						<div class="flex flex-wrap gap-1.5">
							{#each VENUE_PRESETS as p}
								<button
									type="button"
									onclick={() => selectPreset(p)}
									class="px-2.5 py-1 text-xs font-bold rounded-lg border transition-all cursor-pointer {locationName.includes(p.nameBn) || locationName.includes(p.nameEn)
										? 'bg-[#5B4DFF] text-white border-[#5B4DFF] shadow-sm'
										: 'bg-slate-50 text-slate-700 border-slate-200 hover:bg-slate-100'}"
								>
									{isBn ? p.nameBn : p.nameEn}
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
								<span>{isBn ? 'টার্গেট রেডিয়াস (Radius in Km)' : 'Target Radius'}</span>
							</span>
							<span class="text-[#5B4DFF] font-black text-sm">
								{(radiusMeters / 1000).toFixed(1)} {isBn ? 'কি.মি.' : 'km'}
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
						<label class="block text-xs font-bold text-slate-700 mb-1">
							{isBn ? 'ইভেন্টের নাম / নোটিফিকেশন টাইটেল' : 'Notification Title'}
						</label>
						<input
							type="text"
							bind:value={title}
							placeholder={isBn ? 'যেমন: মিরপুর ক্রিকেট ম্যাচ স্পেশাল!' : 'e.g. Cricket Match Food Special!'}
							class="w-full text-xs font-semibold px-3 py-2.5 rounded-xl border border-slate-200 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30 focus:border-[#5B4DFF]"
						/>
					</div>

					<!-- Message Body -->
					<div>
						<label class="block text-xs font-bold text-slate-700 mb-1">
							{isBn ? 'পুশ নোটিফিকেশন বার্তা (Body)' : 'Push Message Body'}
						</label>
						<textarea
							rows="3"
							bind:value={body}
							placeholder={isBn ? 'গ্রাহকের স্ক্রিনে যে মেসেজটি ভেসে উঠবে...' : 'The text that appears on customer mobile screens...'}
							class="w-full text-xs font-medium px-3 py-2 rounded-xl border border-slate-200 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30 focus:border-[#5B4DFF] resize-none"
						></textarea>
					</div>

					<!-- Coupon Code Link -->
					<div>
						<label class="block text-xs font-bold text-slate-700 mb-1 flex items-center gap-1.5">
							<Tag class="w-3.5 h-3.5 text-emerald-600" />
							<span>{isBn ? 'যুক্ত কুপন কোড (ঐচ্ছিক)' : 'Linked Coupon Code (Optional)'}</span>
						</label>
						<input
							type="text"
							bind:value={couponCode}
							placeholder="MATCH15 / BOISHAKH20"
							class="w-full text-xs font-mono font-bold uppercase tracking-wider px-3 py-2 rounded-xl border border-slate-200 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30 focus:border-[#5B4DFF]"
						/>
					</div>

					<!-- Live Target Audience Card -->
					<div class="p-3.5 rounded-xl bg-gradient-to-r from-indigo-50/70 to-violet-50/50 border border-indigo-100 flex items-center justify-between">
						<div>
							<p class="text-[11px] font-bold text-indigo-900 uppercase tracking-wider">
								{isBn ? 'সম্ভাব্য টার্গেট অডিয়েন্স' : 'Estimated Target Reach'}
							</p>
							<p class="text-lg font-black text-[#5B4DFF] mt-0.5 flex items-center gap-1.5">
								<Users class="w-4 h-4" />
								{#if estimating}
									<span class="text-xs text-slate-400 font-normal">{isBn ? 'হিসাব হচ্ছে...' : 'Calculating...'}</span>
								{:else}
									<span>{estimatedUsers} {isBn ? 'জন গ্রাহক' : 'Customers'}</span>
									<span class="text-xs text-slate-500 font-semibold font-mono">({activeTokens} {isBn ? 'ডিভাইস' : 'devices'})</span>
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
								<span>{isBn ? 'পাঠানো হচ্ছে...' : 'Broadcasting...'}</span>
							{:else}
								<Send class="w-3.5 h-3.5" />
								<span>{isBn ? '🚀 এখনই পুশ পাঠান (Send Now)' : '🚀 Broadcast Push Now'}</span>
							{/if}
						</Button>

						<Button
							variant="outline"
							onclick={() => handleDispatch(false)}
							disabled={sending}
							class="rounded-xl text-xs font-bold cursor-pointer py-2.5 border-slate-200 text-slate-700 hover:bg-slate-100"
						>
							<span>{isBn ? 'সেভ করুন' : 'Save Draft'}</span>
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
							<span>{isBn ? 'ইন্টারেক্টিভ জিও-ফেন্স ম্যাপ' : 'Interactive Geofence Map'}</span>
						</CardTitle>
						<p class="text-xs text-slate-400">
							{isBn ? 'ম্যাপের যেকোনো জায়গায় ক্লিক করে ইভেন্টের স্থান নির্ধারণ করুন' : 'Click anywhere on map to reposition event center'}
						</p>
					</div>
					<Badge class="bg-indigo-50 border border-indigo-200 text-indigo-700 text-[11px] font-bold">
						{isBn ? 'সার্কেল ব্যাসার্ধ:' : 'Circle Radius:'} {(radiusMeters / 1000).toFixed(1)} km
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
							<span>{isBn ? 'টার্গেট ইভেন্ট কেন্দ্র ও সার্কেল' : 'Target Event Center'}</span>
						</span>
						<span class="flex items-center gap-1.5">
							<span class="w-2.5 h-2.5 rounded-full bg-rose-500"></span>
							<span>{isBn ? 'লাইভ ক্রাউড হটস্পট' : 'Detected Hotspots'}</span>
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
				<span>{isBn ? 'সাম্প্রতিক প্রেরিত জিও-ইভেন্ট হিস্ট্রি' : 'Recent Geo-Event History'}</span>
			</CardTitle>
			<Button
				variant="outline"
				size="sm"
				onclick={loadOverview}
				disabled={loading}
				class="h-8 rounded-lg text-xs font-bold cursor-pointer gap-1"
			>
				<RefreshCw class="w-3 h-3 {loading ? 'animate-spin' : ''}" />
				<span>{isBn ? 'রিফ্রেশ' : 'Refresh'}</span>
			</Button>
		</CardHeader>

		<CardContent class="p-0 overflow-x-auto">
			<table class="w-full text-left text-xs border-collapse">
				<thead>
					<tr class="bg-slate-50/80 border-b border-slate-200 text-slate-500 font-bold uppercase text-[10px]">
						<th class="py-3 px-4">{isBn ? 'ইভেন্ট শিরোনাম' : 'Event Title'}</th>
						<th class="py-3 px-3">{isBn ? 'সোর্স' : 'Source'}</th>
						<th class="py-3 px-3">{isBn ? 'রেডিয়াস' : 'Radius'}</th>
						<th class="py-3 px-3">{isBn ? 'টার্গেট ইউজার' : 'Targeted'}</th>
						<th class="py-3 px-3">{isBn ? 'সফল ডেলিভারি' : 'Sent Count'}</th>
						<th class="py-3 px-3">{isBn ? 'কুপন' : 'Coupon'}</th>
						<th class="py-3 px-3">{isBn ? 'স্ট্যাটাস' : 'Status'}</th>
						<th class="py-3 px-4">{isBn ? 'সময়' : 'Dispatched At'}</th>
					</tr>
				</thead>
				<tbody class="divide-y divide-slate-100 font-medium text-slate-700">
					{#if (data?.events ?? []).length === 0}
						<tr>
							<td colspan="8" class="text-center py-8 text-slate-400">
								{isBn ? 'কোনো জিও-ইভেন্ট রেকর্ড পাওয়া যায়নি' : 'No geo-events recorded yet'}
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
										{evt.source === 'crowd_spike_auto' ? (isBn ? '🔥 অটো স্পাইক' : 'Auto Spike') : (isBn ? 'ম্যানুয়াল অ্যাডমিন' : 'Admin')}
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
