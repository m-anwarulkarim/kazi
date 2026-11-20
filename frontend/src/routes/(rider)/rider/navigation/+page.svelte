<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { api } from '$lib/api';
	import { normalizeStatus } from '$lib/utils';
	import { userLocation } from '$lib/stores/location.svelte';
	import { calculateDistanceKm, formatDistanceLabel, getDeliveryEstimate } from '$lib/utils/delivery-eta';
	import { i18n, formatNumber } from '$lib/i18n/index.svelte.js';
	import LeafletMap, { type MapMarker } from '$lib/components/map/leaflet-map.svelte';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Navigation,
		MapPin,
		Camera,
		ExternalLink,
		RefreshCw,
		Sparkles,
		CheckCircle2,
		Bike,
		Flame,
		UtensilsCrossed,
		Package,
		Compass,
		Loader2
	} from 'lucide-svelte';

	interface GeoPoint {
		lat: number;
		lng: number;
	}

	interface ActiveOrder {
		id: string;
		order_number: string;
		status: string;
		delivery_address?: string;
		delivery_location?: GeoPoint | null;
		merchant?: {
			business_name?: string;
			full_address?: string;
			location?: GeoPoint | null;
		};
		delivery_photo_url?: string;
	}

	interface ActiveParcel {
		id: string;
		tracking_code: string;
		status: string;
		sender_name: string;
		pickup_address: string;
		pickup_lat?: number;
		pickup_lng?: number;
		receiver_name: string;
		dropoff_address: string;
		dropoff_lat?: number;
		dropoff_lng?: number;
	}

	interface NavJob {
		kind: 'order' | 'parcel';
		id: string;
		code: string;
		status: string;
		isPickedUp: boolean;
		pickupLabel: string;
		pickupAddress: string;
		pickupCoord: [number, number] | null;
		dropLabel: string;
		dropAddress: string;
		dropCoord: [number, number] | null;
		deliveryPhotoUrl?: string;
	}

	interface ETARes {
		estimated_minutes: number;
		distance_km: number;
		road_distance_km: number;
		traffic_level?: string;
		traffic_label?: string;
		traffic_label_bn?: string;
		arrival_time: string;
		optimal_route_hint?: string;
		optimal_route_hint_bn?: string;
	}

	interface RouteAdviceRes {
		best_zone?: string;
		headline?: string;
		advice?: string;
		tips?: string[];
		peak_window?: string;
		estimated_gain?: string;
		model_used?: string;
	}

	let loading = $state(true);
	let gpsPos = $state<[number, number] | null>(null);
	let jobs = $state<NavJob[]>([]);
	let selectedJobKey = $state<string | null>(null);
	let eta = $state<ETARes | null>(null);
	let loadingAdvice = $state(false);
	let routeAdvice = $state<RouteAdviceRes | null>(null);
	let uploadingPhoto = $state(false);
	let fileInputEl = $state<HTMLInputElement | null>(null);
	let geoWatchId: number | null = null;
	let etaTimer: ReturnType<typeof setInterval> | null = null;

	function validCoord(lat?: number | null, lng?: number | null): [number, number] | null {
		if (typeof lat !== 'number' || typeof lng !== 'number') return null;
		if (!Number.isFinite(lat) || !Number.isFinite(lng)) return null;
		if (lat === 0 && lng === 0) return null;
		return [lat, lng];
	}

	let activeJob = $derived<NavJob | null>(
		(selectedJobKey ? jobs.find((j) => `${j.kind}:${j.id}` === selectedJobKey) : null) ??
			jobs[0] ??
			null
	);

	let nextStopCoord = $derived<[number, number] | null>(
		activeJob
			? activeJob.isPickedUp
				? activeJob.dropCoord
				: activeJob.pickupCoord || activeJob.dropCoord
			: null
	);

	let mapCenter = $derived<[number, number]>(
		gpsPos ||
			nextStopCoord ||
			activeJob?.pickupCoord ||
			activeJob?.dropCoord || [userLocation.lat, userLocation.lng]
	);

	let nowTick = $state(Date.now());

	let liveEta = $derived.by(() => {
		if (!gpsPos || !nextStopCoord) return null;
		const straight = calculateDistanceKm(gpsPos[0], gpsPos[1], nextStopCoord[0], nextStopCoord[1]);
		const ratio = eta && eta.distance_km > 0 && eta.road_distance_km > 0 ? eta.road_distance_km / eta.distance_km : 1.3;
		const roadKm = Math.round(straight * ratio * 10) / 10;
		const minutes =
			eta && eta.road_distance_km > 0 && eta.estimated_minutes > 0
				? Math.max(1, Math.ceil((eta.estimated_minutes * roadKm) / eta.road_distance_km))
				: getDeliveryEstimate({ distanceKm: roadKm }).travelTimeMin;
		const arrival = new Date(nowTick + minutes * 60000).toLocaleTimeString(i18n.isBangla ? 'bn-BD' : 'en-US', {
			hour: '2-digit',
			minute: '2-digit'
		});
		return { roadKm, minutes, arrival, distanceText: formatDistanceLabel(roadKm) };
	});

	let markers = $derived<MapMarker[]>([
		...(gpsPos
			? [
					{
						id: 'me',
						lat: gpsPos[0],
						lng: gpsPos[1],
						kind: 'rider' as const,
						label: i18n.isBangla ? 'আপনার অবস্থান' : 'Your Location'
					}
				]
			: []),
		...(activeJob?.pickupCoord
			? [
					{
						id: 'pickup',
						lat: activeJob.pickupCoord[0],
						lng: activeJob.pickupCoord[1],
						kind: 'restaurant' as const,
						label: activeJob.pickupLabel,
						popup: activeJob.pickupAddress || activeJob.pickupLabel
					}
				]
			: []),
		...(activeJob?.dropCoord
			? [
					{
						id: 'drop',
						lat: activeJob.dropCoord[0],
						lng: activeJob.dropCoord[1],
						kind: 'customer' as const,
						label: activeJob.dropLabel,
						popup: activeJob.dropAddress || activeJob.dropLabel
					}
				]
			: [])
	]);

	let routeLine = $derived<[number, number][]>(
		(() => {
			if (!activeJob) return [];
			const pts: [number, number][] = [];
			if (gpsPos) pts.push(gpsPos);
			if (!activeJob.isPickedUp && activeJob.pickupCoord) pts.push(activeJob.pickupCoord);
			if (activeJob.dropCoord) pts.push(activeJob.dropCoord);
			return pts.length >= 2 ? pts : [];
		})()
	);

	function trafficText(res: ETARes): string {
		if (i18n.isBangla) {
			if (res.traffic_label_bn) return res.traffic_label_bn;
			if (res.traffic_level === 'heavy') return 'তীব্র যানজট';
			if (res.traffic_level === 'moderate') return 'মাঝারি ট্রাফিক';
			return 'স্বাভাবিক ট্রাফিক';
		}
		if (res.traffic_label) return res.traffic_label;
		if (res.traffic_level === 'heavy') return 'Heavy Traffic';
		if (res.traffic_level === 'moderate') return 'Moderate Traffic';
		return 'Smooth Traffic';
	}

	function routeHintText(res: ETARes): string {
		if (i18n.isBangla) return res.optimal_route_hint_bn || res.optimal_route_hint || '';
		return res.optimal_route_hint || '';
	}

	async function refreshETA(job: NavJob | null) {
		if (!job) {
			eta = null;
			return;
		}
		const target = job.isPickedUp ? job.dropCoord : job.pickupCoord || job.dropCoord;
		const origin = gpsPos || (!job.isPickedUp ? null : job.pickupCoord) || job.pickupCoord;
		if (!origin || !target || (origin[0] === target[0] && origin[1] === target[1])) {
			// Fall back to pickup -> dropoff distance if rider GPS is not locked yet
			if (job.pickupCoord && job.dropCoord) {
				try {
					const etaRes = await api.get<ETARes>(
						`/logistics/eta?from_lat=${job.pickupCoord[0]}&from_lng=${job.pickupCoord[1]}&to_lat=${job.dropCoord[0]}&to_lng=${job.dropCoord[1]}`
					);
					eta = etaRes.success && etaRes.data ? etaRes.data : null;
				} catch {
					eta = null;
				}
			} else {
				eta = null;
			}
			return;
		}
		try {
			const etaRes = await api.get<ETARes>(
				`/logistics/eta?from_lat=${origin[0]}&from_lng=${origin[1]}&to_lat=${target[0]}&to_lng=${target[1]}`
			);
			eta = etaRes.success && etaRes.data ? etaRes.data : null;
		} catch {
			eta = null;
		}
	}

	async function loadNavigation() {
		loading = true;
		try {
			const [orderRes, parcelRes] = await Promise.all([
				api.get<ActiveOrder[]>('/logistics/drivers/orders'),
				api.get<ActiveParcel[]>('/verticals/drivers/parcels/active')
			]);

			const nextJobs: NavJob[] = [];

			if (orderRes.success && Array.isArray(orderRes.data)) {
				for (const o of orderRes.data) {
					const norm = normalizeStatus(o.status);
					if (norm === 'DELIVERED' || norm === 'CANCELLED') continue;
					nextJobs.push({
						kind: 'order',
						id: o.id,
						code: o.order_number,
						status: norm,
						isPickedUp: norm === 'PICKED_UP',
						pickupLabel: o.merchant?.business_name || (i18n.isBangla ? 'রেস্তোরাঁ পিকআপ' : 'Restaurant Pickup'),
						pickupAddress: o.merchant?.full_address || '',
						pickupCoord: validCoord(o.merchant?.location?.lat, o.merchant?.location?.lng),
						dropLabel: i18n.isBangla ? 'কাস্টমার ড্রপ-অফ' : 'Customer Drop-off',
						dropAddress: o.delivery_address || '',
						dropCoord: validCoord(o.delivery_location?.lat, o.delivery_location?.lng),
						deliveryPhotoUrl: o.delivery_photo_url
					});
				}
			}

			if (parcelRes.success && Array.isArray(parcelRes.data)) {
				for (const p of parcelRes.data) {
					nextJobs.push({
						kind: 'parcel',
						id: p.id,
						code: p.tracking_code,
						status: p.status,
						isPickedUp: p.status === 'picked_up' || p.status === 'in_transit',
						pickupLabel: p.sender_name || (i18n.isBangla ? 'পার্সেল পিকআপ' : 'Parcel Pickup'),
						pickupAddress: p.pickup_address || '',
						pickupCoord: validCoord(p.pickup_lat, p.pickup_lng),
						dropLabel: p.receiver_name || (i18n.isBangla ? 'প্রাপকের ঠিকানা' : 'Recipient Drop-off'),
						dropAddress: p.dropoff_address || '',
						dropCoord: validCoord(p.dropoff_lat, p.dropoff_lng)
					});
				}
			}

			jobs = nextJobs;
			const current =
				(selectedJobKey ? nextJobs.find((j) => `${j.kind}:${j.id}` === selectedJobKey) : null) ??
				nextJobs[0] ??
				null;
			await refreshETA(current);
		} catch {
			toast.error(i18n.isBangla ? 'নেভিগেশন তথ্য লোড করা যায়নি' : 'Failed to load navigation data');
		} finally {
			loading = false;
		}
	}

	async function selectJob(job: NavJob) {
		selectedJobKey = `${job.kind}:${job.id}`;
		routeAdvice = null;
		await refreshETA(job);
	}

	async function fetchAIRouteAdvice() {
		if (!activeJob) {
			toast.info(
				i18n.isBangla
					? 'রুট পরামর্শ পেতে প্রথমে একটি সক্রিয় অর্ডার গ্রহণ করুন'
					: 'Accept an active delivery first to get tailored route advice'
			);
			return;
		}
		loadingAdvice = true;
		try {
			const res = await api.post<RouteAdviceRes>('/ai/rider/route-advice', {
				lat: gpsPos?.[0] || activeJob.pickupCoord?.[0] || 0,
				lng: gpsPos?.[1] || activeJob.pickupCoord?.[1] || 0,
				pickup_address: activeJob.pickupAddress || activeJob.pickupLabel,
				active_address: activeJob.isPickedUp ? activeJob.dropAddress : activeJob.pickupAddress || activeJob.dropAddress,
				distance_km: eta?.road_distance_km || 0,
				estimated_minutes: eta?.estimated_minutes || 0,
				traffic_level: eta?.traffic_level || 'low',
				language: i18n.isBangla ? 'bn' : 'en'
			});
			if (res.success && res.data) {
				routeAdvice = res.data;
			} else {
				toast.error(res.message || res.error || (i18n.isBangla ? 'এআই রুট পরামর্শ লোড করা যায়নি' : 'Failed to load AI route advice'));
			}
		} catch {
			toast.error(i18n.isBangla ? 'এআই রুট পরামর্শ লোড করা যায়নি' : 'Failed to load AI route advice');
		} finally {
			loadingAdvice = false;
		}
	}

	async function handleDeliveryProofUpload(e: Event) {
		const input = e.target as HTMLInputElement;
		const file = input.files?.[0];
		if (!file || !activeJob || activeJob.kind !== 'order') return;
		uploadingPhoto = true;
		try {
			const fd = new FormData();
			fd.append('file', file);
			const upRes = await api.upload<{ url: string }>('/upload?folder=deliveries', fd);
			if (!upRes.success || !upRes.data?.url) {
				toast.error(upRes.message || upRes.error || (i18n.isBangla ? 'ফটো আপলোড ব্যর্থ হয়েছে' : 'Photo upload failed'));
				return;
			}
			const saveRes = await api.post(`/orders/${activeJob.id}/photo`, { photo_url: upRes.data.url });
			if (saveRes.success) {
				jobs = jobs.map((j) =>
					j.kind === 'order' && j.id === activeJob!.id
						? { ...j, deliveryPhotoUrl: upRes.data!.url }
						: j
				);
				toast.success(i18n.isBangla ? 'ডেলিভারি প্রুফ ফটো সফলভাবে সংরক্ষিত হয়েছে!' : 'Delivery proof photo saved!');
			} else {
				toast.error(saveRes.message || saveRes.error || (i18n.isBangla ? 'প্রুফ সংরক্ষণ ব্যর্থ হয়েছে' : 'Failed to save delivery proof'));
			}
		} catch {
			toast.error(i18n.isBangla ? 'ফটো আপলোড করা যায়নি' : 'Photo upload failed');
		} finally {
			uploadingPhoto = false;
			input.value = '';
		}
	}

	function openExternalMaps(dest: [number, number] | null, fallbackAddress?: string) {
		const originParam = gpsPos ? `&origin=${gpsPos[0]},${gpsPos[1]}` : '';
		if (dest) {
			window.open(`https://www.google.com/maps/dir/?api=1${originParam}&destination=${dest[0]},${dest[1]}`, '_blank');
		} else if (fallbackAddress) {
			window.open(`https://www.google.com/maps/dir/?api=1${originParam}&destination=${encodeURIComponent(fallbackAddress)}`, '_blank');
		}
	}

	onMount(() => {
		let initialFetched = false;
		if (typeof navigator !== 'undefined' && navigator.geolocation) {
			navigator.geolocation.getCurrentPosition(
				(pos) => {
					gpsPos = [pos.coords.latitude, pos.coords.longitude];
					if (!initialFetched) {
						initialFetched = true;
						loadNavigation();
					}
				},
				() => {
					if (!initialFetched) {
						initialFetched = true;
						loadNavigation();
					}
				},
				{ enableHighAccuracy: true, timeout: 8000, maximumAge: 10000 }
			);
			geoWatchId = navigator.geolocation.watchPosition(
				(pos) => {
					gpsPos = [pos.coords.latitude, pos.coords.longitude];
				},
				() => {},
				{ enableHighAccuracy: true, maximumAge: 5000 }
			);
		} else {
			loadNavigation();
		}
		etaTimer = setInterval(() => (nowTick = Date.now()), 30000);
	});

	onDestroy(() => {
		if (etaTimer) clearInterval(etaTimer);
		if (geoWatchId !== null && typeof navigator !== 'undefined' && navigator.geolocation) {
			navigator.geolocation.clearWatch(geoWatchId);
		}
	});
</script>

<svelte:head>
	<title>{i18n.isBangla ? 'লাইভ নেভিগেশন' : 'Live Navigation'} | KAZI Rider</title>
</svelte:head>

<div class="space-y-5 max-w-5xl mx-auto">
	<!-- Header -->
	<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
		<div>
			<h1 class="text-2xl font-black text-slate-900 flex items-center gap-2">
				<Navigation class="w-6 h-6 text-emerald-600" />
				<span>{i18n.isBangla ? 'লাইভ নেভিগেশন ও রুট গাইড' : 'Live Navigation & Route Guide'}</span>
			</h1>
			<p class="text-xs text-slate-500 mt-1">
				{i18n.isBangla
					? 'পিকআপ থেকে ড্রপ-অফ পর্যন্ত রিয়েল-টাইম রুট, ট্রাফিক সময় এবং ডেলিভারি প্রুফ'
					: 'Real-time pickup to drop-off routing, live traffic ETA & delivery proof'}
			</p>
		</div>
		<div class="flex items-center gap-2 flex-wrap">
			{#if gpsPos}
				<Badge class="bg-emerald-50 text-emerald-700 border-emerald-200 text-[11px] font-bold">
					<Compass class="w-3.5 h-3.5 mr-1" />
					{i18n.isBangla ? 'GPS সক্রিয়' : 'Live GPS'}
				</Badge>
			{/if}
			{#if activeJob}
				<Button
					variant="outline"
					size="sm"
					onclick={fetchAIRouteAdvice}
					disabled={loadingAdvice}
					class="rounded-xl text-xs font-bold border-slate-200/80 cursor-pointer"
				>
					{#if loadingAdvice}
						<Loader2 class="w-3.5 h-3.5 mr-1.5 animate-spin text-violet-600" />
					{:else}
						<Sparkles class="w-3.5 h-3.5 mr-1.5 text-violet-600" />
					{/if}
					{i18n.isBangla ? 'এআই রুট টিপস' : 'AI Route Tips'}
				</Button>
			{/if}
			<Button
				variant="outline"
				size="sm"
				onclick={loadNavigation}
				disabled={loading}
				class="rounded-xl text-xs font-bold border-slate-200/80 cursor-pointer"
			>
				<RefreshCw class="w-3.5 h-3.5 mr-1.5 {loading ? 'animate-spin' : ''}" />
				{i18n.isBangla ? 'রিফ্রেশ' : 'Refresh'}
			</Button>
		</div>
	</div>

	<!-- Multi-job switcher if rider has >1 active order/parcel -->
	{#if jobs.length > 1}
		<div class="flex items-center gap-2 flex-wrap">
			<span class="text-xs font-bold text-slate-500">
				{i18n.isBangla ? 'সক্রিয় ডেলিভারি নির্বাচন করুন:' : 'Select Active Delivery:'}
			</span>
			{#each jobs as job}
				{@const key = `${job.kind}:${job.id}`}
				{@const selected = activeJob && `${activeJob.kind}:${activeJob.id}` === key}
				<button
					type="button"
					onclick={() => selectJob(job)}
					class="px-3 py-1.5 rounded-full text-xs font-bold inline-flex items-center gap-1.5 transition-all cursor-pointer {selected
						? 'bg-[#5B4DFF] text-white shadow-xs'
						: 'bg-white border border-slate-200/80 text-slate-700 hover:bg-slate-50'}"
				>
					{#if job.kind === 'parcel'}
						<Package class="w-3.5 h-3.5" />
					{:else}
						<UtensilsCrossed class="w-3.5 h-3.5" />
					{/if}
					<span class="font-mono">#{job.code}</span>
				</button>
			{/each}
		</div>
	{/if}

	{#if loading}
		<Card class="rounded-3xl border-slate-200/80 shadow-xs bg-white">
			<CardContent class="py-16 text-center space-y-2">
				<Loader2 class="w-7 h-7 animate-spin text-[#5B4DFF] mx-auto" />
				<p class="text-xs font-semibold text-slate-500">
					{i18n.isBangla ? 'সক্রিয় রুট লোড হচ্ছে...' : 'Loading active route...'}
				</p>
			</CardContent>
		</Card>
	{:else if !activeJob}
		<!-- Honest Empty State (Zero Demo Route) -->
		<Card class="rounded-3xl border-slate-200/80 shadow-xs bg-white">
			<CardContent class="p-8 text-center space-y-4">
				<div class="w-14 h-14 rounded-2xl bg-slate-100 text-slate-400 flex items-center justify-center mx-auto">
					<Bike class="w-7 h-7" />
				</div>
				<div class="space-y-1">
					<h2 class="text-base font-black text-slate-900">
						{i18n.isBangla ? 'নেভিগেট করার জন্য কোনো সক্রিয় ডেলিভারি নেই' : 'No Active Delivery to Navigate'}
					</h2>
					<p class="text-xs text-slate-500 max-w-md mx-auto">
						{i18n.isBangla
							? 'কোনো ফুড বা পার্সেল অর্ডার গ্রহণ করলেই এখানে পিকআপ থেকে কাস্টমারের ঠিকানা পর্যন্ত লাইভ ম্যাপ ও ইটিএ দেখাবে।'
							: 'Accept a food or parcel delivery from Active Runs to unlock live turn-by-turn routing, traffic ETA, and delivery proof upload.'}
					</p>
				</div>
				<div class="flex items-center justify-center gap-2.5 pt-1 flex-wrap">
					<a
						href="/rider"
						class="inline-flex items-center gap-1.5 px-4 py-2 rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-bold shadow-xs transition-colors"
					>
						<Bike class="w-3.5 h-3.5" />
						{i18n.isBangla ? 'অর্ডার গ্রহণ করুন' : 'Go to Active Runs'}
					</a>
					<a
						href="/rider/heatmap"
						class="inline-flex items-center gap-1.5 px-4 py-2 rounded-xl bg-white border border-slate-200/80 hover:bg-slate-50 text-slate-700 text-xs font-bold transition-colors"
					>
						<Flame class="w-3.5 h-3.5 text-rose-500" />
						{i18n.isBangla ? 'ডিমান্ড হিটম্যাপ দেখুন' : 'View Demand Heatmap'}
					</a>
				</div>
			</CardContent>
		</Card>

		{#if gpsPos}
			<Card class="rounded-3xl border-slate-200/80 overflow-hidden shadow-xs bg-white">
				<CardContent class="p-3">
					<LeafletMap center={gpsPos} zoom={14} {markers} height="h-[340px]" fitBounds={false} />
				</CardContent>
			</Card>
		{/if}
	{:else}
		<!-- Live ETA Cards -->
		{#if eta}
			<div class="grid grid-cols-2 sm:grid-cols-4 gap-3">
				<Card class="rounded-2xl border-emerald-200 bg-emerald-50/40">
					<CardContent class="p-3.5">
						<p class="text-[11px] text-emerald-700 font-semibold">{i18n.isBangla ? 'সম্ভাব্য সময়' : 'Estimated ETA'}</p>
						<p class="text-xl font-black text-emerald-800 font-mono">
							{formatNumber(liveEta?.minutes ?? eta.estimated_minutes)} {i18n.isBangla ? 'মিনিট' : 'min'}
						</p>
					</CardContent>
				</Card>
				<Card class="rounded-2xl border-slate-200/80 bg-white">
					<CardContent class="p-3.5">
						<p class="text-[11px] text-slate-500 font-semibold">{i18n.isBangla ? 'রুট দূরত্ব' : 'Route Distance'}</p>
						<p class="text-xl font-black text-slate-900 font-mono">
							{liveEta ? liveEta.distanceText : `${formatNumber((eta.road_distance_km ?? 0).toFixed(1))} ${i18n.isBangla ? 'কিমি' : 'km'}`}
						</p>
					</CardContent>
				</Card>
				<Card class="rounded-2xl border-slate-200/80 bg-white">
					<CardContent class="p-3.5">
						<p class="text-[11px] text-slate-500 font-semibold">{i18n.isBangla ? 'ট্রাফিক অবস্থা' : 'Traffic Status'}</p>
						<p class="text-sm font-black text-amber-600 mt-1">{trafficText(eta)}</p>
					</CardContent>
				</Card>
				<Card class="rounded-2xl border-slate-200/80 bg-white">
					<CardContent class="p-3.5">
						<p class="text-[11px] text-slate-500 font-semibold">{i18n.isBangla ? 'পৌঁছানোর সময়' : 'Arrival Time'}</p>
						<p class="text-lg font-black text-violet-700 font-mono">{liveEta?.arrival ?? eta.arrival_time}</p>
					</CardContent>
				</Card>
			</div>
		{/if}

		<!-- AI Route Advice Panel -->
		{#if routeAdvice}
			<div class="p-4 rounded-2xl bg-violet-50/80 border border-violet-200 text-xs text-violet-950 space-y-2">
				<div class="flex items-start gap-2.5">
					<Sparkles class="w-4 h-4 text-violet-600 shrink-0 mt-0.5" />
					<div class="space-y-1">
						<p class="font-bold text-violet-900">
							{routeAdvice.headline || routeAdvice.advice}
						</p>
						{#if routeAdvice.tips && routeAdvice.tips.length > 0}
							<ul class="space-y-0.5 text-violet-800 list-disc pl-4">
								{#each routeAdvice.tips as tip}
									<li>{tip}</li>
								{/each}
							</ul>
						{/if}
						{#if routeAdvice.peak_window}
							<p class="text-[11px] text-violet-600 font-semibold pt-0.5">
								{i18n.isBangla ? 'পিক উইন্ডো:' : 'Peak Window:'} {routeAdvice.peak_window}
							</p>
						{/if}
					</div>
				</div>
			</div>
		{/if}

		<!-- Live Route Map -->
		<Card class="rounded-3xl border-slate-200/80 overflow-hidden shadow-xs bg-white">
			<CardContent class="p-3">
				<LeafletMap
					center={mapCenter}
					zoom={14}
					{markers}
					polyline={routeLine}
					height="h-[400px]"
					fitBounds={markers.length >= 2}
				/>
			</CardContent>
		</Card>

		<!-- Active Stop Details & Actions -->
		<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
			<CardContent class="p-5 space-y-4">
				<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
					<div class="space-y-1.5">
						<div class="flex items-center gap-2 flex-wrap">
							<Badge class="bg-emerald-100 text-emerald-700 border-emerald-200 font-bold">
								{activeJob.kind === 'parcel'
									? i18n.isBangla ? `পার্সেল #${activeJob.code}` : `Parcel #${activeJob.code}`
									: i18n.isBangla ? `অর্ডার #${activeJob.code}` : `Order #${activeJob.code}`}
							</Badge>
							<Badge class={activeJob.isPickedUp ? 'bg-indigo-50 text-indigo-700 border-indigo-200 font-bold' : 'bg-amber-50 text-amber-700 border-amber-200 font-bold'}>
								{activeJob.isPickedUp
									? i18n.isBangla ? 'ডেলিভারি পর্যায়' : 'Drop-off Phase'
									: i18n.isBangla ? 'পিকআপ পর্যায়' : 'Pickup Phase'}
							</Badge>
							{#if activeJob.deliveryPhotoUrl}
								<Badge class="bg-violet-100 text-violet-700 border-violet-200 font-bold">
									<CheckCircle2 class="w-3 h-3 mr-1" /> {i18n.isBangla ? 'প্রুফ যুক্ত' : 'Proof Attached'}
								</Badge>
							{/if}
						</div>

						<div class="space-y-1 pt-1">
							<p class="text-xs font-semibold text-slate-600 flex items-center gap-1.5">
								<UtensilsCrossed class="w-3.5 h-3.5 text-[#5B4DFF] shrink-0" />
								<span>
									<b>{i18n.isBangla ? 'পিকআপ:' : 'Pickup:'}</b> {activeJob.pickupLabel}{activeJob.pickupAddress ? ` — ${activeJob.pickupAddress}` : ''}
								</span>
							</p>
							<p class="text-sm font-bold text-slate-900 flex items-center gap-1.5">
								<MapPin class="w-4 h-4 text-emerald-600 shrink-0" />
								<span>
									{activeJob.dropAddress || (i18n.isBangla ? 'ঠিকানা নির্ধারিত নয়' : 'Address not specified')}
								</span>
							</p>
						</div>

						{#if eta && routeHintText(eta)}
							<p class="text-xs text-slate-500">{routeHintText(eta)}</p>
						{/if}
					</div>

					<div class="flex items-center gap-2 flex-wrap shrink-0">
						<input
							bind:this={fileInputEl}
							type="file"
							accept="image/*"
							class="hidden"
							onchange={handleDeliveryProofUpload}
						/>
						{#if activeJob.kind === 'order'}
							<Button
								variant="outline"
								size="sm"
								disabled={uploadingPhoto}
								onclick={() => fileInputEl?.click()}
								class="rounded-xl text-xs font-bold border-slate-200/80 cursor-pointer"
							>
								<Camera class="w-3.5 h-3.5 mr-1.5" />
								{uploadingPhoto
									? i18n.isBangla ? 'আপলোড হচ্ছে...' : 'Uploading...'
									: i18n.isBangla ? 'ডেলিভারি প্রুফ ছবি' : 'Delivery Proof Photo'}
							</Button>
						{/if}
						{#if !activeJob.isPickedUp && (activeJob.pickupCoord || activeJob.pickupAddress)}
							<Button
								size="sm"
								variant="outline"
								onclick={() => openExternalMaps(activeJob!.pickupCoord, activeJob!.pickupAddress)}
								class="rounded-xl border-amber-300 text-amber-800 hover:bg-amber-50 text-xs font-bold cursor-pointer"
							>
								<ExternalLink class="w-3.5 h-3.5 mr-1.5" />
								{i18n.isBangla ? 'পিকআপ ম্যাপ' : 'Pickup Map'}
							</Button>
						{/if}
						<Button
							size="sm"
							onclick={() => openExternalMaps(activeJob!.dropCoord, activeJob!.dropAddress)}
							class="rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-bold cursor-pointer"
						>
							<ExternalLink class="w-3.5 h-3.5 mr-1.5" />
							{i18n.isBangla ? 'গুগল ম্যাপস খুলুন' : 'Open Google Maps'}
						</Button>
					</div>
				</div>

				{#if activeJob.deliveryPhotoUrl}
					<div class="pt-3 border-t border-slate-100 flex items-center gap-3">
						<img
							src={activeJob.deliveryPhotoUrl}
							alt={i18n.isBangla ? 'ডেলিভারি প্রুফ' : 'Delivery proof'}
							class="w-16 h-16 rounded-xl object-cover border border-slate-200/80"
						/>
						<div class="text-xs">
							<p class="font-bold text-slate-800">{i18n.isBangla ? 'সংরক্ষিত ডেলিভারি প্রুফ ফটো' : 'Saved Delivery Proof Photo'}</p>
							<a
								href={activeJob.deliveryPhotoUrl}
								target="_blank"
								rel="noopener noreferrer"
								class="text-[11px] font-semibold text-[#5B4DFF] hover:underline"
							>
								{i18n.isBangla ? 'পূর্ণ ছবি দেখুন' : 'View full image'}
							</a>
						</div>
					</div>
				{/if}
			</CardContent>
		</Card>
	{/if}
</div>
