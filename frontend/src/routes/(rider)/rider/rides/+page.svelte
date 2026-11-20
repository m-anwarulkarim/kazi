<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { api } from '$lib/api';
	import { userLocation } from '$lib/stores/location.svelte';
	import { calculateDistanceKm, formatDistanceLabel, getDeliveryEstimate } from '$lib/utils/delivery-eta';
	import LeafletMap, { type MapMarker } from '$lib/components/map/leaflet-map.svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Car,
		Bike,
		Bus,
		Crown,
		MapPin,
		Navigation,
		Clock,
		CheckCircle2,
		XCircle,
		Star,
		Loader2,
		Phone,
		History,
		Power,
		RefreshCw,
		KeyRound,
		User,
		Banknote,
		ShieldCheck
	} from 'lucide-svelte';

	interface GeoPoint {
		lat: number;
		lng: number;
	}

	interface RideTrip {
		id: string;
		status: string;
		vehicle_type: string;
		pickup_location?: GeoPoint;
		pickup_address?: string;
		dropoff_location?: GeoPoint;
		dropoff_address?: string;
		distance_meters?: number;
		duration_seconds?: number;
		total_fare: number;
		payment_method?: string;
		rating_by_driver?: number;
		rating_by_rider?: number;
		created_at: string;
		requested_at?: string;
		accepted_at?: string;
		picked_up_at?: string;
		completed_at?: string;
		rider?: {
			id?: string;
			full_name?: string;
			phone?: string;
		};
	}

	interface DriverProfile {
		id: string;
		status: string;
		vehicle_type?: string;
		vehicle_number?: string;
		rating_avg: number;
		total_deliveries: number;
	}

	let driverProfile = $state<DriverProfile | null>(null);
	let isOnline = $state(false);
	let togglingDuty = $state(false);

	let activeRide = $state<RideTrip | null>(null);
	let availableRides = $state<RideTrip[]>([]);
	let rideHistory = $state<RideTrip[]>([]);
	let completedToRate = $state<RideTrip | null>(null);

	let activeTab = $state<'queue' | 'history'>('queue');
	let vehicleFilter = $state<'all' | 'bike' | 'car' | 'premium' | 'shuttle'>('all');
	let historyFilter = $state<'all' | 'completed' | 'cancelled'>('all');
	let loading = $state(true);
	let refreshing = $state(false);
	let acceptingId = $state<string | null>(null);
	let updatingStatus = $state(false);

	let startPinInput = $state('');
	let cancelReason = $state('');
	let showCancelBox = $state(false);
	let passengerRating = $state(5);
	let submittingRating = $state(false);

	let riderPos = $state<[number, number] | null>(null);
	let geoWatchId: number | null = null;

	function pickupInfo(ride: RideTrip): { distance: string; mins: number } | null {
		const loc = ride.pickup_location;
		if (!riderPos || !loc || (loc.lat === 0 && loc.lng === 0)) return null;
		const km = calculateDistanceKm(riderPos[0], riderPos[1], loc.lat, loc.lng);
		return { distance: formatDistanceLabel(km), mins: getDeliveryEstimate({ distanceKm: km }).travelTimeMin };
	}

	onMount(() => {
		if (typeof navigator === 'undefined' || !navigator.geolocation) return;
		geoWatchId = navigator.geolocation.watchPosition(
			(pos) => {
				riderPos = [pos.coords.latitude, pos.coords.longitude];
			},
			() => {},
			{ enableHighAccuracy: true, timeout: 10000, maximumAge: 5000 }
		);
		return () => {
			if (geoWatchId !== null) navigator.geolocation.clearWatch(geoWatchId);
		};
	});

	let pollTimer: ReturnType<typeof setInterval> | null = null;
	let handleExternalDutyChange: ((e: Event) => void) | null = null;

	const VEHICLE_FILTERS: { value: 'all' | 'bike' | 'car' | 'premium' | 'shuttle'; label: string }[] = [
		{ value: 'all', label: 'সব' },
		{ value: 'bike', label: 'বাইক' },
		{ value: 'car', label: 'কার' },
		{ value: 'premium', label: 'প্রিমিয়াম' },
		{ value: 'shuttle', label: 'শাটল' }
	];

	function normalizeVehicleType(v?: string): string {
		const lower = (v || '').toLowerCase();
		if (lower === 'motorcycle' || lower === 'scooter' || lower === 'ev_bike' || lower === 'bicycle') {
			return 'bike';
		}
		if (lower === 'ev_car') {
			return 'car';
		}
		return lower;
	}

	function isVehicleMatch(rideVehicle?: string, driverVehicle?: string): boolean {
		if (!rideVehicle || !driverVehicle) return false;
		const r = rideVehicle.toLowerCase();
		const d = driverVehicle.toLowerCase();
		return r === d || normalizeVehicleType(r) === normalizeVehicleType(d);
	}

	let filteredAvailableRides = $derived(
		vehicleFilter === 'all'
			? availableRides
			: availableRides.filter((r) => (r.vehicle_type || '').toLowerCase() === vehicleFilter)
	);

	let completedCount = $derived(rideHistory.filter((t) => t.status === 'completed').length);
	let cancelledCount = $derived(rideHistory.filter((t) => t.status === 'cancelled').length);

	let filteredRideHistory = $derived(
		historyFilter === 'all'
			? rideHistory
			: rideHistory.filter((t) => t.status === historyFilter)
	);

	function openRateTrip(trip: RideTrip) {
		completedToRate = trip;
		passengerRating = 5;
		if (typeof window !== 'undefined') {
			window.scrollTo({ top: 0, behavior: 'smooth' });
		}
	}

	function formatBDT(paisa?: number): string {
		const val = Number.isFinite(paisa) ? (paisa as number) : 0;
		return '৳' + Math.round(val / 100).toLocaleString('bn-BD');
	}

	function vehicleLabel(v?: string): string {
		switch (v) {
			case 'bike':
				return 'বাইক';
			case 'car':
				return 'কার';
			case 'premium':
				return 'প্রিমিয়াম';
			case 'shuttle':
				return 'শাটল';
			default:
				return v || 'রাইড';
		}
	}

	function statusInfo(status: string): { label: string; cls: string } {
		switch (status) {
			case 'requested':
				return { label: 'নতুন রিকোয়েস্ট', cls: 'bg-amber-50 text-amber-700 border-amber-200' };
			case 'accepted':
				return { label: 'পিকআপে যাচ্ছেন', cls: 'bg-blue-50 text-blue-700 border-blue-200' };
			case 'driver_arriving':
				return { label: 'পিকআপে পৌঁছেছেন', cls: 'bg-indigo-50 text-indigo-700 border-indigo-200' };
			case 'in_progress':
				return { label: 'ট্রিপ চলছে', cls: 'bg-violet-50 text-violet-700 border-violet-200' };
			case 'completed':
				return { label: 'সম্পন্ন', cls: 'bg-emerald-50 text-emerald-700 border-emerald-200' };
			case 'cancelled':
				return { label: 'বাতিল', cls: 'bg-rose-50 text-rose-700 border-rose-200' };
			default:
				return { label: status, cls: 'bg-slate-100 text-slate-600 border-slate-200' };
		}
	}

	let activeMarkers = $derived.by<MapMarker[]>(() => {
		if (!activeRide) return [];
		const list: MapMarker[] = [];
		if (activeRide.pickup_location?.lat) {
			list.push({
				id: 'p',
				lat: activeRide.pickup_location.lat,
				lng: activeRide.pickup_location.lng,
				kind: 'restaurant',
				label: 'প্যাসেঞ্জার পিকআপ'
			});
		}
		if (activeRide.dropoff_location?.lat) {
			list.push({
				id: 'd',
				lat: activeRide.dropoff_location.lat,
				lng: activeRide.dropoff_location.lng,
				kind: 'customer',
				label: 'গন্তব্য (Drop-off)'
			});
		}
		return list;
	});

	let activePolyline = $derived.by<[number, number][]>(() => {
		if (!activeRide?.pickup_location?.lat || !activeRide?.dropoff_location?.lat) return [];
		return [
			[activeRide.pickup_location.lat, activeRide.pickup_location.lng],
			[activeRide.dropoff_location.lat, activeRide.dropoff_location.lng]
		];
	});

	async function loadProfile() {
		try {
			const res = await api.get<DriverProfile>('/logistics/drivers/profile');
			if (res.success && res.data) {
				driverProfile = res.data;
				isOnline = res.data.status === 'online' || res.data.status === 'busy';
			}
		} catch {
			// ignore
		}
	}

	async function toggleDuty() {
		togglingDuty = true;
		try {
			const nextOnline = !isOnline;
			const res = await api.post('/logistics/drivers/duty', { is_online: nextOnline });
			if (res.success) {
				isOnline = nextOnline;
				if (typeof window !== 'undefined') {
					window.dispatchEvent(
						new CustomEvent('kazi:rider-duty-changed', { detail: { is_online: nextOnline } })
					);
					window.dispatchEvent(
						new CustomEvent('rider-duty-changed', { detail: { isOnline: nextOnline } })
					);
				}
				toast.success(nextOnline ? 'আপনি এখন অনলাইন! রাইড রিকোয়েস্ট পাবেন।' : 'আপনি অফলাইন হয়েছেন');
				if (nextOnline) await loadRideData(true);
			} else {
				toast.error(res.error || 'ডিউটি স্ট্যাটাস পরিবর্তন করা যায়নি');
			}
		} finally {
			togglingDuty = false;
		}
	}

	async function loadRideData(silent = false) {
		if (!silent) refreshing = true;
		try {
			const [activeRes, availRes, histRes] = await Promise.all([
				api.get<RideTrip | null>('/logistics/drivers/rides/active'),
				api.get<RideTrip[]>('/logistics/drivers/rides/available'),
				api.get<RideTrip[]>('/logistics/drivers/rides/history?limit=20')
			]);
			if (activeRes.success) activeRide = activeRes.data ?? null;
			if (availRes.success && Array.isArray(availRes.data)) availableRides = availRes.data;
			if (histRes.success && Array.isArray(histRes.data)) rideHistory = histRes.data;
		} catch {
			if (!silent) toast.error('রাইড ডাটা লোড করা যায়নি');
		} finally {
			loading = false;
			refreshing = false;
		}
	}

	async function acceptRide(rideId: string) {
		if (!isOnline) {
			toast.error('রাইড গ্রহণ করতে প্রথমে Online হোন');
			return;
		}
		acceptingId = rideId;
		try {
			const res = await api.post<RideTrip>(`/logistics/drivers/rides/${rideId}/accept`, {});
			if (res.success && res.data) {
				activeRide = res.data;
				startPinInput = '';
				toast.success('রাইড কনফার্ম হয়েছে! প্যাসেঞ্জারের পিকআপ পয়েন্টে যান।');
				await loadRideData(true);
			} else {
				toast.error(res.error || 'রাইড গ্রহণ করা যায়নি');
				await loadRideData(true);
			}
		} finally {
			acceptingId = null;
		}
	}

	async function updateRideStatus(nextStatus: 'driver_arriving' | 'in_progress' | 'completed' | 'cancelled') {
		if (!activeRide) return;
		if (nextStatus === 'in_progress' && startPinInput.trim().length < 4) {
			toast.error('যাত্রা শুরু করতে প্যাসেঞ্জারের ৪-ডিজিট সেফটি পিন দিন');
			return;
		}
		updatingStatus = true;
		try {
			const payload: Record<string, string> = { status: nextStatus };
			if (nextStatus === 'in_progress') payload.pin = startPinInput.trim();
			if (nextStatus === 'cancelled') payload.reason = cancelReason.trim() || 'ড্রাইভার বাতিল করেছেন';

			const res = await api.put<RideTrip>(`/logistics/rides/${activeRide.id}/status`, payload);
			if (res.success) {
				if (nextStatus === 'driver_arriving') {
					activeRide = res.data || { ...activeRide, status: 'driver_arriving' };
					toast.success('প্যাসেঞ্জারকে জানানো হয়েছে যে আপনি পিকআপে পৌঁছেছেন');
				} else if (nextStatus === 'in_progress') {
					activeRide = res.data || { ...activeRide, status: 'in_progress' };
					startPinInput = '';
					toast.success('PIN ভেরিফায়েড! যাত্রা শুরু হয়েছে।');
				} else if (nextStatus === 'completed') {
					completedToRate = res.data || activeRide;
					activeRide = null;
					toast.success(`🎉 ট্রিপ সম্পন্ন! ${formatBDT(completedToRate.total_fare)} আপনার আয়ে যুক্ত হয়েছে।`);
					await Promise.all([loadProfile(), loadRideData(true)]);
				} else if (nextStatus === 'cancelled') {
					activeRide = null;
					showCancelBox = false;
					cancelReason = '';
					toast.info('রাইডটি বাতিল করা হয়েছে');
					await Promise.all([loadProfile(), loadRideData(true)]);
				}
			} else {
				toast.error(res.error || 'স্ট্যাটাস আপডেট ব্যর্থ হয়েছে');
			}
		} finally {
			updatingStatus = false;
		}
	}

	async function ratePassenger() {
		if (!completedToRate) return;
		submittingRating = true;
		try {
			const res = await api.post(`/logistics/rides/${completedToRate.id}/rate`, {
				rating: passengerRating
			});
			if (res.success) {
				toast.success('প্যাসেঞ্জারকে রেটিং দেওয়া হয়েছে!');
				completedToRate = null;
				await loadRideData(true);
			} else {
				toast.error(res.error || 'রেটিং দেওয়া যায়নি');
			}
		} finally {
			submittingRating = false;
		}
	}

	onMount(() => {
		handleExternalDutyChange = (e: Event) => {
			const detail = (e as CustomEvent<{ is_online?: boolean; isOnline?: boolean }>).detail;
			const nextVal =
				typeof detail?.is_online === 'boolean'
					? detail.is_online
					: typeof detail?.isOnline === 'boolean'
						? detail.isOnline
						: null;
			if (nextVal !== null && nextVal !== isOnline) {
				isOnline = nextVal;
				if (nextVal) loadRideData(true);
			}
		};
		window.addEventListener('kazi:rider-duty-changed', handleExternalDutyChange);
		window.addEventListener('rider-duty-changed', handleExternalDutyChange);

		(async () => {
			await loadProfile();
			await loadRideData(true);
			pollTimer = setInterval(() => {
				loadRideData(true);
			}, 5000);
		})();
	});

	onDestroy(() => {
		if (pollTimer) clearInterval(pollTimer);
		if (handleExternalDutyChange && typeof window !== 'undefined') {
			window.removeEventListener('kazi:rider-duty-changed', handleExternalDutyChange);
			window.removeEventListener('rider-duty-changed', handleExternalDutyChange);
		}
	});
</script>

<svelte:head>
	<title>ক্যাপ্টেন রাইড কনসোল | KAZI Rider</title>
</svelte:head>

<div class="max-w-5xl mx-auto px-4 py-6 space-y-6">
	<!-- Top Captain Header & Duty Switch -->
	<div class="bg-white dark:bg-slate-900 rounded-3xl border border-slate-200 dark:border-slate-800 p-5 shadow-xs flex flex-wrap items-center justify-between gap-4">
		<div class="flex items-center gap-3.5">
			<div class="w-12 h-12 rounded-2xl bg-gradient-to-br from-emerald-500 to-teal-600 text-white flex items-center justify-center shadow-md">
				<Car class="w-6 h-6" />
			</div>
			<div>
				<h1 class="text-xl sm:text-2xl font-black text-slate-900 dark:text-white tracking-tight">
					ক্যাপ্টেন রাইড কনসোল
				</h1>
				<p class="text-xs text-slate-500 flex items-center gap-2 mt-0.5">
					<span>প্যাসেঞ্জার রাইড রিকোয়েস্ট গ্রহণ, PIN ভেরিফাই ও ট্রিপ সম্পন্ন করুন</span>
					{#if driverProfile?.vehicle_number}
						<Badge variant="outline" class="text-[10px] font-mono">{driverProfile.vehicle_number}</Badge>
					{/if}
				</p>
			</div>
		</div>

		<div class="flex items-center gap-2.5">
			<Button
				variant="outline"
				size="sm"
				onclick={() => loadRideData(false)}
				disabled={refreshing}
				class="rounded-xl text-xs font-bold cursor-pointer"
			>
				<RefreshCw class="w-3.5 h-3.5 mr-1.5 {refreshing ? 'animate-spin' : ''}" /> রিফ্রেশ
			</Button>

			<Button
				onclick={toggleDuty}
				disabled={togglingDuty}
				class="rounded-xl text-xs font-black cursor-pointer px-4 {isOnline
					? 'bg-emerald-600 hover:bg-emerald-700 text-white'
					: 'bg-slate-800 hover:bg-slate-900 text-white'}"
			>
				<Power class="w-3.5 h-3.5 mr-1.5" />
				{isOnline ? 'অনলাইন (ডিউটি চালু)' : 'অফলাইন — অনলাইন হোন'}
			</Button>
		</div>
	</div>

	<!-- Post-trip Passenger Rating Prompt -->
	{#if completedToRate}
		<div class="bg-emerald-50 dark:bg-emerald-950/30 border border-emerald-200 dark:border-emerald-800 rounded-3xl p-5 flex flex-col sm:flex-row items-center justify-between gap-4">
			<div>
				<p class="text-xs font-black text-emerald-700 dark:text-emerald-400 flex items-center gap-1.5">
					<CheckCircle2 class="w-4 h-4" /> ট্রিপ সম্পন্ন! ভাড়া: {formatBDT(completedToRate.total_fare)}
				</p>
				<p class="text-sm font-bold text-slate-900 dark:text-white mt-0.5">
					প্যাসেঞ্জার {completedToRate.rider?.full_name || ''}-কে রেটিং দিন
				</p>
			</div>
			<div class="flex items-center gap-2">
				{#each [1, 2, 3, 4, 5] as star}
					<button type="button" onclick={() => (passengerRating = star)} class="p-1 cursor-pointer">
						<Star class="w-5 h-5 {star <= passengerRating ? 'fill-amber-400 text-amber-400' : 'text-slate-300'}" />
					</button>
				{/each}
				<Button size="sm" onclick={ratePassenger} disabled={submittingRating} class="rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-bold cursor-pointer">
					সাবমিট
				</Button>
				<button type="button" onclick={() => (completedToRate = null)} class="text-xs text-slate-400 cursor-pointer ml-1">
					স্কিপ
				</button>
			</div>
		</div>
	{/if}

	{#if loading}
		<div class="bg-white dark:bg-slate-900 rounded-3xl border border-slate-200 dark:border-slate-800 p-14 text-center">
			<Loader2 class="w-8 h-8 animate-spin text-emerald-500 mx-auto" />
			<p class="text-xs text-slate-500 mt-3 font-semibold">রাইড কনসোল লোড হচ্ছে...</p>
		</div>
	{:else if activeRide}
		<!-- ACTIVE TRIP EXECUTION CONSOLE -->
		<div class="grid grid-cols-1 lg:grid-cols-12 gap-5">
			<!-- Map -->
			<div class="lg:col-span-7 bg-white dark:bg-slate-900 rounded-3xl border border-slate-200 dark:border-slate-800 p-4 shadow-xs space-y-3">
				<div class="flex items-center justify-between">
					<span class="text-xs font-black text-slate-900 dark:text-white flex items-center gap-1.5">
						<Navigation class="w-4 h-4 text-emerald-600" /> লাইভ ট্রিপ রুট
					</span>
					<Badge class="text-[11px] font-bold {statusInfo(activeRide.status).cls}">
						{statusInfo(activeRide.status).label}
					</Badge>
				</div>
				<LeafletMap
					center={riderPos ?? (activeRide.pickup_location?.lat ? [activeRide.pickup_location.lat, activeRide.pickup_location.lng] : [userLocation.lat, userLocation.lng])}
					zoom={13}
					markers={activeMarkers}
					polyline={activePolyline}
					height="h-[360px]"
				/>
			</div>

			<!-- Trip Controls -->
			<div class="lg:col-span-5 bg-white dark:bg-slate-900 rounded-3xl border border-slate-200 dark:border-slate-800 p-5 shadow-xs space-y-4">
				<!-- Passenger Card -->
				<div class="p-4 rounded-2xl bg-slate-50 dark:bg-slate-800/70 border border-slate-200/70 dark:border-slate-700 flex items-center justify-between gap-3">
					<div class="flex items-center gap-3 min-w-0">
						<div class="w-11 h-11 rounded-2xl bg-emerald-100 dark:bg-emerald-900/50 text-emerald-700 dark:text-emerald-400 font-black flex items-center justify-center">
							<User class="w-5 h-5" />
						</div>
						<div class="min-w-0">
							<p class="text-sm font-black text-slate-900 dark:text-white truncate">
								{activeRide.rider?.full_name || 'KAZI প্যাসেঞ্জার'}
							</p>
							<p class="text-xs text-slate-500 font-mono">
								{activeRide.rider?.phone || 'ফোন নম্বর নেই'}
							</p>
						</div>
					</div>
					{#if activeRide.rider?.phone}
						<a
							href="tel:{activeRide.rider.phone}"
							class="inline-flex items-center gap-1.5 px-3 py-2 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-bold shrink-0"
						>
							<Phone class="w-3.5 h-3.5" /> কল করুন
						</a>
					{/if}
				</div>

				<!-- Fare & Payment -->
				<div class="grid grid-cols-2 gap-2.5">
					<div class="p-3 rounded-2xl bg-emerald-50 dark:bg-emerald-950/30 border border-emerald-200/70 dark:border-emerald-800">
						<p class="text-[10px] font-bold text-slate-500">ট্রিপ ভাড়া</p>
						<p class="text-xl font-black text-emerald-600 dark:text-emerald-400 font-mono">
							{formatBDT(activeRide.total_fare)}
						</p>
					</div>
					<div class="p-3 rounded-2xl bg-slate-50 dark:bg-slate-800/70 border border-slate-200/70 dark:border-slate-700">
						<p class="text-[10px] font-bold text-slate-500">পেমেন্ট ও যান</p>
						<p class="text-xs font-black text-slate-900 dark:text-white uppercase mt-1 flex items-center gap-1">
							<Banknote class="w-3.5 h-3.5 text-emerald-600" />
							{activeRide.payment_method || 'cash'} · {vehicleLabel(activeRide.vehicle_type)}
						</p>
					</div>
				</div>

				<!-- Route -->
				<div class="p-3.5 rounded-2xl bg-slate-50 dark:bg-slate-800/70 border border-slate-200/70 dark:border-slate-700 space-y-2.5 text-xs">
					<div class="flex items-start gap-2">
						<span class="w-2.5 h-2.5 rounded-full bg-emerald-500 mt-1 shrink-0"></span>
						<div>
							<p class="text-[10px] font-bold text-slate-500">পিকআপ</p>
							<p class="font-bold text-slate-900 dark:text-white">{activeRide.pickup_address || 'পিকআপ পয়েন্ট'}</p>
						</div>
					</div>
					<div class="flex items-start gap-2">
						<span class="w-2.5 h-2.5 rounded-full bg-rose-500 mt-1 shrink-0"></span>
						<div>
							<p class="text-[10px] font-bold text-slate-500">গন্তব্য (Drop-off)</p>
							<p class="font-bold text-slate-900 dark:text-white">{activeRide.dropoff_address || 'গন্তব্য'}</p>
						</div>
					</div>
				</div>

				<!-- Step-by-Step Driver Actions -->
				<div class="space-y-3 pt-1">
					{#if activeRide.status === 'accepted'}
						<Button
							onclick={() => updateRideStatus('driver_arriving')}
							disabled={updatingStatus}
							class="w-full h-11 rounded-2xl bg-blue-600 hover:bg-blue-700 text-white text-xs font-black cursor-pointer"
						>
							<MapPin class="w-4 h-4 mr-1.5" /> পিকআপে পৌঁছেছি (I've Arrived)
						</Button>
					{/if}

					{#if activeRide.status === 'accepted' || activeRide.status === 'driver_arriving'}
						<div class="p-3.5 rounded-2xl bg-amber-50 dark:bg-amber-950/30 border border-amber-200 dark:border-amber-800 space-y-2.5">
							<label for="driver-start-pin" class="text-[11px] font-bold text-amber-800 dark:text-amber-300 flex items-center gap-1.5">
								<KeyRound class="w-3.5 h-3.5" />
								<span>প্যাসেঞ্জারের ৪-ডিজিট স্টার্ট পিন দিন</span>
							</label>
							<div class="flex gap-2">
								<input
									id="driver-start-pin"
									bind:value={startPinInput}
									maxlength="4"
									inputmode="numeric"
									placeholder="যেমন: 4829"
									class="flex-1 h-10 px-3 rounded-xl border border-amber-300 bg-white dark:bg-slate-900 text-center font-mono font-black tracking-[0.3em] text-sm"
								/>
								<Button
									onclick={() => updateRideStatus('in_progress')}
									disabled={updatingStatus || startPinInput.trim().length < 4}
									class="h-10 px-4 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-black cursor-pointer"
								>
									যাত্রা শুরু করুন
								</Button>
							</div>
						</div>

						<!-- Cancel Option before trip starts -->
						{#if !showCancelBox}
							<Button
								variant="outline"
								onclick={() => (showCancelBox = true)}
								class="w-full h-9 rounded-xl border-rose-200 text-rose-600 hover:bg-rose-50 text-xs font-bold cursor-pointer"
							>
								<XCircle class="w-3.5 h-3.5 mr-1" /> রাইড বাতিল করুন
							</Button>
						{:else}
							<div class="p-3 rounded-xl border border-rose-200 space-y-2">
								<input
									bind:value={cancelReason}
									placeholder="বাতিলের কারণ লিখুন"
									class="w-full h-9 px-3 rounded-lg border text-xs"
								/>
								<div class="flex gap-2">
									<Button variant="outline" size="sm" onclick={() => (showCancelBox = false)} class="flex-1 text-xs cursor-pointer">ফিরুন</Button>
									<Button size="sm" onclick={() => updateRideStatus('cancelled')} disabled={updatingStatus} class="flex-1 bg-rose-600 hover:bg-rose-700 text-white text-xs cursor-pointer">নিশ্চিত বাতিল</Button>
								</div>
							</div>
						{/if}
					{/if}

					{#if activeRide.status === 'in_progress'}
						<div class="p-3 rounded-2xl bg-emerald-50 dark:bg-emerald-950/30 border border-emerald-200 text-[11px] font-bold text-emerald-700 dark:text-emerald-300 flex items-center gap-2">
							<ShieldCheck class="w-4 h-4 shrink-0" />
							<span>গন্তব্যে পৌঁছে ভাড়া ({formatBDT(activeRide.total_fare)}) বুঝে নিয়ে নিচের বাটনে চাপুন।</span>
						</div>
						<Button
							onclick={() => updateRideStatus('completed')}
							disabled={updatingStatus}
							class="w-full h-12 rounded-2xl bg-emerald-600 hover:bg-emerald-700 text-white text-sm font-black cursor-pointer shadow-md"
						>
							<CheckCircle2 class="w-5 h-5 mr-2" />
							{updatingStatus ? 'সম্পন্ন হচ্ছে...' : `ট্রিপ সম্পন্ন করুন (${formatBDT(activeRide.total_fare)})`}
						</Button>
					{/if}
				</div>
			</div>
		</div>
	{:else}
		<!-- QUEUE & HISTORY TABS -->
		<div class="flex items-center gap-2">
			<button
				type="button"
				onclick={() => (activeTab = 'queue')}
				class="px-4 py-2 rounded-xl text-xs font-black cursor-pointer transition-all {activeTab === 'queue'
					? 'bg-emerald-600 text-white shadow-sm'
					: 'bg-white dark:bg-slate-900 text-slate-600 dark:text-slate-300 border border-slate-200 dark:border-slate-800'}"
			>
				আগত রাইড রিকোয়েস্ট ({availableRides.length})
			</button>
			<button
				type="button"
				onclick={() => (activeTab = 'history')}
				class="px-4 py-2 rounded-xl text-xs font-black cursor-pointer transition-all flex items-center gap-1.5 {activeTab === 'history'
					? 'bg-emerald-600 text-white shadow-sm'
					: 'bg-white dark:bg-slate-900 text-slate-600 dark:text-slate-300 border border-slate-200 dark:border-slate-800'}"
			>
				<History class="w-3.5 h-3.5" />
				<span>রাইড হিস্ট্রি ({rideHistory.length})</span>
			</button>
		</div>

		{#if activeTab === 'queue'}
			{#if !isOnline}
				<div class="bg-amber-50 dark:bg-amber-950/30 border border-amber-200 dark:border-amber-800 rounded-3xl p-6 text-center space-y-3">
					<Power class="w-8 h-8 text-amber-600 mx-auto" />
					<h3 class="text-base font-black text-slate-900 dark:text-white">আপনি এখন অফলাইন আছেন</h3>
					<p class="text-xs text-slate-600 dark:text-slate-300">
						প্যাসেঞ্জারদের রাইড রিকোয়েস্ট গ্রহণ করতে উপরে "অনলাইন হোন" বাটনে ক্লিক করুন।
					</p>
				</div>
			{/if}

			<!-- Vehicle Type Filter Pills -->
			<div class="flex items-center gap-1.5 flex-wrap">
				{#each VEHICLE_FILTERS as vf}
					{@const count =
						vf.value === 'all'
							? availableRides.length
							: availableRides.filter((r) => (r.vehicle_type || '').toLowerCase() === vf.value).length}
					<button
						type="button"
						onclick={() => (vehicleFilter = vf.value)}
						class="px-3 py-1.5 rounded-xl text-xs font-bold cursor-pointer transition-all flex items-center gap-1.5 {vehicleFilter === vf.value
							? 'bg-slate-900 dark:bg-emerald-600 text-white shadow-2xs'
							: 'bg-white dark:bg-slate-900 text-slate-600 dark:text-slate-300 border border-slate-200 dark:border-slate-800 hover:bg-slate-50'}"
					>
						<span>{vf.label}</span>
						{#if count > 0}
							<span class="px-1.5 py-0.5 rounded-md text-[10px] font-mono {vehicleFilter === vf.value ? 'bg-white/20 text-white' : 'bg-slate-100 dark:bg-slate-800 text-slate-500'}">
								{count}
							</span>
						{/if}
					</button>
				{/each}
			</div>

			{#if availableRides.length === 0}
				<div class="bg-white dark:bg-slate-900 rounded-3xl border border-slate-200 dark:border-slate-800 p-12 text-center space-y-2">
					<Car class="w-10 h-10 text-slate-300 dark:text-slate-600 mx-auto" />
					<h3 class="text-base font-bold text-slate-800 dark:text-white">এই মুহূর্তে কোনো নতুন রাইড রিকোয়েস্ট নেই</h3>
					<p class="text-xs text-slate-500">
						কোনো কাস্টমার `/rides` থেকে রাইড বুক করার ৫ সেকেন্ডের মধ্যেই এখানে চলে আসবে।
					</p>
				</div>
			{:else if filteredAvailableRides.length === 0}
				<div class="bg-white dark:bg-slate-900 rounded-3xl border border-slate-200 dark:border-slate-800 p-10 text-center space-y-2">
					<Car class="w-9 h-9 text-slate-300 dark:text-slate-600 mx-auto" />
					<h3 class="text-sm font-bold text-slate-800 dark:text-white">এই যানের ধরনে কোনো রাইড রিকোয়েস্ট নেই</h3>
					<p class="text-xs text-slate-500">অন্য ফিল্টার বা "সব" ট্যাব নির্বাচন করে দেখুন।</p>
				</div>
			{:else}
				<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
					{#each filteredAvailableRides as ride (ride.id)}
						{@const vehicleMatches = isVehicleMatch(ride.vehicle_type, driverProfile?.vehicle_type)}
						<div class="bg-white dark:bg-slate-900 rounded-3xl border {vehicleMatches ? 'border-emerald-300 dark:border-emerald-700' : 'border-slate-200 dark:border-slate-800'} hover:border-emerald-400 p-5 shadow-xs transition-all space-y-4">
							<div class="flex items-start justify-between gap-3">
								<div>
									<div class="flex items-center gap-1.5 flex-wrap">
										<Badge class="bg-emerald-50 text-emerald-700 border-emerald-200 text-[10px] font-black uppercase">
											{vehicleLabel(ride.vehicle_type)}
										</Badge>
										<Badge variant="outline" class="text-[10px] uppercase">
											{ride.payment_method || 'cash'}
										</Badge>
										{#if vehicleMatches}
											<Badge class="bg-emerald-600 text-white border-emerald-600 text-[10px] font-bold">
												আপনার যানের সাথে মিল
											</Badge>
										{/if}
									</div>
									<p class="text-xs font-bold text-slate-700 dark:text-slate-200 mt-2 flex items-center gap-1.5">
										<User class="w-3.5 h-3.5 text-emerald-600" />
										<span>{ride.rider?.full_name || 'KAZI প্যাসেঞ্জার'}</span>
									</p>
								</div>
								<div class="text-right">
									<div class="text-2xl font-black text-emerald-600 dark:text-emerald-400 font-mono">
										{formatBDT(ride.total_fare)}
									</div>
									<p class="text-[10px] text-slate-500 flex items-center justify-end gap-1">
										<Clock class="w-3 h-3" />
										{#if ride.distance_meters}
											{(ride.distance_meters / 1000).toFixed(1)} কিমি
										{/if}
										{#if ride.duration_seconds}
											· {Math.max(4, Math.round(ride.duration_seconds / 60))} মি.
										{/if}
									</p>
								</div>
							</div>

							<div class="p-3 rounded-2xl bg-slate-50 dark:bg-slate-800/70 space-y-2 text-xs">
								<div class="flex items-start gap-2">
									<span class="w-2 h-2 rounded-full bg-emerald-500 mt-1.5 shrink-0"></span>
									<span class="font-semibold text-slate-900 dark:text-white">{ride.pickup_address || 'পিকআপ লোকেশন'}</span>
								</div>
									{#if pickupInfo(ride)}
										<div class="flex items-center gap-1.5 text-[11px] font-bold text-emerald-700 dark:text-emerald-400">
											<Navigation class="w-3 h-3" />
											পিকআপ {pickupInfo(ride)?.distance} · ~{pickupInfo(ride)?.mins} মি.
										</div>
									{/if}
								<div class="flex items-start gap-2">
									<span class="w-2 h-2 rounded-full bg-rose-500 mt-1.5 shrink-0"></span>
									<span class="font-semibold text-slate-700 dark:text-slate-300">{ride.dropoff_address || 'গন্তব্য'}</span>
								</div>
							</div>

							<Button
								onclick={() => acceptRide(ride.id)}
								disabled={!isOnline || acceptingId === ride.id}
								class="w-full h-11 rounded-2xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-black cursor-pointer"
							>
								{#if acceptingId === ride.id}
									<Loader2 class="w-4 h-4 mr-1.5 animate-spin" /> কনফার্ম হচ্ছে...
								{:else}
									<CheckCircle2 class="w-4 h-4 mr-1.5" /> রাইড গ্রহণ করুন (Accept Ride)
								{/if}
							</Button>
						</div>
					{/each}
				</div>
			{/if}
		{:else}
			<!-- Driver Ride History -->
			<div class="flex items-center gap-1.5 flex-wrap">
				<button
					type="button"
					onclick={() => (historyFilter = 'all')}
					class="px-3 py-1.5 rounded-xl text-xs font-bold cursor-pointer transition-all {historyFilter === 'all'
						? 'bg-slate-900 dark:bg-emerald-600 text-white shadow-2xs'
						: 'bg-white dark:bg-slate-900 text-slate-600 dark:text-slate-300 border border-slate-200 dark:border-slate-800 hover:bg-slate-50'}"
				>
					সব ({rideHistory.length})
				</button>
				<button
					type="button"
					onclick={() => (historyFilter = 'completed')}
					class="px-3 py-1.5 rounded-xl text-xs font-bold cursor-pointer transition-all {historyFilter === 'completed'
						? 'bg-emerald-600 text-white shadow-2xs'
						: 'bg-white dark:bg-slate-900 text-slate-600 dark:text-slate-300 border border-slate-200 dark:border-slate-800 hover:bg-slate-50'}"
				>
					সম্পন্ন ({completedCount})
				</button>
				<button
					type="button"
					onclick={() => (historyFilter = 'cancelled')}
					class="px-3 py-1.5 rounded-xl text-xs font-bold cursor-pointer transition-all {historyFilter === 'cancelled'
						? 'bg-rose-600 text-white shadow-2xs'
						: 'bg-white dark:bg-slate-900 text-slate-600 dark:text-slate-300 border border-slate-200 dark:border-slate-800 hover:bg-slate-50'}"
				>
					বাতিল ({cancelledCount})
				</button>
			</div>

			{#if rideHistory.length === 0}
				<div class="bg-white dark:bg-slate-900 rounded-3xl border border-slate-200 dark:border-slate-800 p-10 text-center text-xs text-slate-500">
					এখনো কোনো রাইড হিস্ট্রি নেই।
				</div>
			{:else if filteredRideHistory.length === 0}
				<div class="bg-white dark:bg-slate-900 rounded-3xl border border-slate-200 dark:border-slate-800 p-10 text-center text-xs text-slate-500">
					এই স্ট্যাটাসে কোনো রাইড পাওয়া যায়নি।
				</div>
			{:else}
				<div class="space-y-3">
					{#each filteredRideHistory as trip (trip.id)}
						<div class="bg-white dark:bg-slate-900 rounded-2xl border border-slate-200 dark:border-slate-800 p-4 flex items-center justify-between gap-4">
							<div class="min-w-0 space-y-1">
								<div class="flex items-center gap-2">
									<Badge class="text-[10px] font-bold {statusInfo(trip.status).cls}">{statusInfo(trip.status).label}</Badge>
									<span class="text-[11px] font-bold text-slate-500">{vehicleLabel(trip.vehicle_type)}</span>
								</div>
								<p class="text-xs font-bold text-slate-900 dark:text-white truncate">
									{trip.pickup_address || 'পিকআপ'} → {trip.dropoff_address || 'গন্তব্য'}
								</p>
								<p class="text-[11px] text-slate-500">
									প্যাসেঞ্জার: {trip.rider?.full_name || 'N/A'} · {new Date(trip.created_at).toLocaleString('bn-BD')}
								</p>
							</div>
							<div class="text-right shrink-0 flex flex-col items-end gap-1">
								<div class="text-base font-black {trip.status === 'cancelled' ? 'text-slate-400 line-through' : 'text-emerald-600'} font-mono">
									{formatBDT(trip.total_fare)}
								</div>
								{#if trip.rating_by_rider}
									<div class="text-[11px] text-amber-500 font-bold flex items-center justify-end gap-0.5">
										<Star class="w-3 h-3 fill-amber-400" /> {trip.rating_by_rider}
									</div>
								{/if}
								{#if trip.status === 'completed' && !trip.rating_by_driver}
									<button
										type="button"
										onclick={() => openRateTrip(trip)}
										class="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg bg-amber-50 hover:bg-amber-100 text-amber-700 border border-amber-200 text-[11px] font-bold transition-colors cursor-pointer"
									>
										<Star class="w-3 h-3 fill-amber-400 text-amber-500" />
										<span>রেটিং দিন</span>
									</button>
								{/if}
							</div>
						</div>
					{/each}
				</div>
			{/if}
		{/if}
	{/if}
</div>
