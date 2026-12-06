<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { api } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { callStore } from '$lib/stores/call.svelte';
	import { userLocation } from '$lib/stores/location.svelte';
	import { initPushNotifications } from '$lib/utils/push-notifications';
	import { calculateDistanceKm, formatDistanceLabel, getDeliveryEstimate } from '$lib/utils/delivery-eta';
	import { t, i18n, formatNumber, formatPrice } from '$lib/i18n/index.svelte.js';
	import LeafletMap, { type MapMarker } from '$lib/components/map/leaflet-map.svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { toast } from 'svelte-sonner';
	import { showDesktopNotification } from '$lib/utils/desktop-notification';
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
		ShieldCheck,
		ScanLine,
		AlertTriangle,
		X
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

	// QR Scanner State
	let showQrScanner = $state(false);
	let scannerVideo: HTMLVideoElement | null = null;
	let scannerStream: MediaStream | null = null;
	let scanInterval: ReturnType<typeof setInterval> | null = null;
	let scanCanvas: HTMLCanvasElement | null = null;

	function openQrScanner() {
		showQrScanner = true;
		startCamera();
	}

	function closeQrScanner() {
		showQrScanner = false;
		stopCamera();
	}

	async function startCamera() {
		try {
			const stream = await navigator.mediaDevices.getUserMedia({
				video: { facingMode: 'environment', width: { ideal: 640 }, height: { ideal: 480 } }
			});
			scannerStream = stream;
			// Wait for DOM to render
			await new Promise((r) => setTimeout(r, 100));
			if (scannerVideo) {
				scannerVideo.srcObject = stream;
				await scannerVideo.play();
				startScanning();
			}
		} catch (err) {
			console.error('Camera access error:', err);
			toast.error(
				t('camera_access_denied_grant_camera_permission_or_en')
			);
			closeQrScanner();
		}
	}

	function stopCamera() {
		if (scanInterval) {
			clearInterval(scanInterval);
			scanInterval = null;
		}
		if (scannerStream) {
			scannerStream.getTracks().forEach((t) => t.stop());
			scannerStream = null;
		}
		if (scannerVideo) {
			scannerVideo.srcObject = null;
		}
	}

	function startScanning() {
		if (!scannerVideo || !scanCanvas) return;
		const ctx = scanCanvas.getContext('2d', { willReadFrequently: true });
		if (!ctx) return;

		// Use BarcodeDetector if available (Chrome, Edge, Android WebView)
		const hasBarcodeDetector = typeof (window as any).BarcodeDetector !== 'undefined';
		let detector: any = null;
		if (hasBarcodeDetector) {
			try {
				detector = new (window as any).BarcodeDetector({ formats: ['qr_code'] });
			} catch {
				detector = null;
			}
		}

		scanInterval = setInterval(async () => {
			if (!scannerVideo || scannerVideo.readyState < 2 || !scanCanvas) return;

			scanCanvas.width = scannerVideo.videoWidth || 640;
			scanCanvas.height = scannerVideo.videoHeight || 480;
			ctx.drawImage(scannerVideo, 0, 0, scanCanvas.width, scanCanvas.height);

			if (detector) {
				try {
					const barcodes = await detector.detect(scanCanvas);
					for (const barcode of barcodes) {
						const val = (barcode.rawValue || '').trim();
						let pin = '';
						if (val.startsWith('KAZI-PIN:')) {
							pin = val.replace('KAZI-PIN:', '').trim();
						} else if (val.startsWith('KAZI-OTP:')) {
							pin = val.replace('KAZI-OTP:', '').trim();
						} else if (/^\d{4}$/.test(val)) {
							pin = val;
						}
						if (pin.length === 4) {
							handleScannedPin(pin);
							return;
						}
					}
				} catch {}
			} else {
				// Fallback: try using jsQR if BarcodeDetector is unavailable
				// Since we can't install new packages (network off), just show a toast
				// advising manual PIN entry. BarcodeDetector works on Android/Chrome.
				if (scanInterval) {
					clearInterval(scanInterval);
					scanInterval = null;
				}
				toast.info(
					t('qr_scanner_not_supported_in_this_browser_enter_pin')
				);
				closeQrScanner();
			}
		}, 300);
	}

	function handleScannedPin(pin: string) {
		startPinInput = pin;
		toast.success(
			i18n.isBangla
				? `QR কোড স্ক্যান সফল! পিন: ${pin}`
				: `QR scanned successfully! PIN: ${pin}`
		);
		closeQrScanner();
		// Auto-submit after a short delay
		setTimeout(() => {
			if (activeRide) {
				updateRideStatus('in_progress');
			}
		}, 500);
	}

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
	let handleIncomingNotif: ((e: Event) => void) | null = null;

	let vehicleFilters = $derived([
		{ value: 'all' as const, label: t('ref_tab_all') },
		{ value: 'bike' as const, label: t('bike') },
		{ value: 'car' as const, label: t('car') },
		{ value: 'premium' as const, label: t('premium') },
		{ value: 'shuttle' as const, label: t('shuttle') }
	]);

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
		return formatPrice(Math.round(val / 100));
	}

	function vehicleLabel(v?: string): string {
		const bn = i18n.isBangla;
		switch (v) {
			case 'bike':
				return t('bike');
			case 'car':
				return t('car');
			case 'premium':
				return t('premium');
			case 'shuttle':
				return t('shuttle');
			default:
				return v || (t('ride'));
		}
	}

	function statusInfo(status: string): { label: string; cls: string } {
		const bn = i18n.isBangla;
		switch (status) {
			case 'requested':
				return { label: t('new_request'), cls: 'bg-amber-50 text-amber-700 border-amber-200' };
			case 'accepted':
				return { label: t('going_to_pickup'), cls: 'bg-blue-50 text-blue-700 border-blue-200' };
			case 'driver_arriving':
				return { label: t('arrived_at_pickup'), cls: 'bg-indigo-50 text-indigo-700 border-indigo-200' };
			case 'in_progress':
				return { label: t('trip_in_progress'), cls: 'bg-violet-50 text-violet-700 border-violet-200' };
			case 'completed':
				return { label: t('mads_status_completed'), cls: 'bg-emerald-50 text-emerald-700 border-emerald-200' };
			case 'cancelled':
				return { label: t('status_cancelled'), cls: 'bg-rose-50 text-rose-700 border-rose-200' };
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
				label: t('passenger_pickup')
			});
		}
		if (activeRide.dropoff_location?.lat) {
			list.push({
				id: 'd',
				lat: activeRide.dropoff_location.lat,
				lng: activeRide.dropoff_location.lng,
				kind: 'customer',
				label: t('destination_dropoff')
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

	// No manual on/off switch any more — the rider is online for as long as
	// the app/site stays open (the shared rider layout marks them online
	// once per session via riderDuty.ensureOnline(), and the backend auto-
	// offlines them once the GPS heartbeat goes stale). Tapping this button
	// now just explains that instead of letting the rider go offline.
	function toggleDuty() {
		toast.info(
			i18n.isBangla
				? 'অ্যাপ/ওয়েবসাইট খোলা থাকলে আপনি সবসময় অটোমেটিক্যালি অনলাইন থাকবেন।'
				: "You're online automatically whenever the app/site is open."
		);
	}

	async function loadRideData(silent = false) {
		if (!silent) refreshing = true;
		try {
			const [activeRes, availRes, histRes] = await Promise.all([
				api.get<RideTrip | null>('/logistics/drivers/rides/active'),
				api.get<RideTrip[]>('/logistics/drivers/rides/available'),
				api.get<RideTrip[]>('/logistics/drivers/rides/history?limit=20')
			]);
					const prevRideStatus = activeRide?.status ?? null;
			const prevAvailCount = availableRides.length;
			if (activeRes.success) activeRide = activeRes.data ?? null;
			if (availRes.success && Array.isArray(availRes.data)) availableRides = availRes.data;
			if (histRes.success && Array.isArray(histRes.data)) rideHistory = histRes.data;
			// Notify rider of ride status changes or new available rides
			if (silent) {
				const titles: Record<string, string> = {
					accepted: t('ride_confirmed'),
					driver_arriving: t('passenger_arriving'),
					in_progress: t('trip_started'),
					completed: t('trip_completed'),
					cancelled: t('ride_cancelled'),
				};
				if (activeRide?.status && activeRide.status !== prevRideStatus) {
					showDesktopNotification(
						titles[activeRide.status] ?? (t('ride_update')),
						{ body: i18n.isBangla ? `স্ট্যাটাস: ${activeRide.status}` : `Status: ${activeRide.status}`, tag: `ride-${activeRide.id}` }
					);
				} else if (availableRides.length > prevAvailCount) {
					showDesktopNotification(
						t('new_ride_request'),
						{ body: i18n.isBangla ? `${availableRides.length}টি রাইড পাওয়া যাচ্ছে` : `${availableRides.length} ride(s) available`, tag: 'rider-new-ride' }
					);
				}
			}
		} catch {
			if (!silent) toast.error(t('could_not_load_ride_data'));
		} finally {
			loading = false;
			refreshing = false;
		}
	}

	async function acceptRide(rideId: string) {
		if (!isOnline) {
			toast.error(t('please_go_online_first_to_accept_rides'));
			return;
		}
		acceptingId = rideId;
		try {
			const res = await api.post<RideTrip>(`/logistics/drivers/rides/${rideId}/accept`, {});
			if (res.success && res.data) {
				activeRide = res.data;
				startPinInput = '';
				toast.success(
					t('ride_confirmed_head_to_the_passenger_pickup_point')
				);
				await loadRideData(true);
			} else {
				toast.error(res.error || (t('failed_to_accept_ride')));
				await loadRideData(true);
			}
		} finally {
			acceptingId = null;
		}
	}

	async function updateRideStatus(nextStatus: 'driver_arriving' | 'in_progress' | 'completed' | 'cancelled') {
		if (!activeRide) return;
		if (nextStatus === 'in_progress' && startPinInput.trim().length < 4) {
			toast.error(
				t('enter_passenger_4digit_safety_pin_to_start_trip')
			);
			return;
		}
		updatingStatus = true;
		try {
			const payload: Record<string, string> = { status: nextStatus };
			if (nextStatus === 'in_progress') payload.pin = startPinInput.trim();
			if (nextStatus === 'cancelled') {
				payload.reason = cancelReason.trim() || (t('cancelled_by_driver'));
			}

			const res = await api.put<RideTrip>(`/logistics/rides/${activeRide.id}/status`, payload);
			if (res.success) {
				if (nextStatus === 'driver_arriving') {
					activeRide = res.data || { ...activeRide, status: 'driver_arriving' };
					toast.success(
						t('passenger_notified_that_youve_arrived_at_pickup')
					);
				} else if (nextStatus === 'in_progress') {
					activeRide = res.data || { ...activeRide, status: 'in_progress' };
					startPinInput = '';
					toast.success(t('pin_verified_trip_has_started'));
				} else if (nextStatus === 'completed') {
					completedToRate = res.data || activeRide;
					activeRide = null;
					toast.success(
						i18n.isBangla
							? `ট্রিপ সম্পন্ন! ${formatBDT(completedToRate.total_fare)} আপনার আয়ে যুক্ত হয়েছে।`
							: `Trip completed! ${formatBDT(completedToRate.total_fare)} added to your earnings.`
					);
					await Promise.all([loadProfile(), loadRideData(true)]);
				} else if (nextStatus === 'cancelled') {
					activeRide = null;
					showCancelBox = false;
					cancelReason = '';
					toast.info(t('ride_has_been_cancelled'));
					await Promise.all([loadProfile(), loadRideData(true)]);
				}
			} else {
				toast.error(res.error || (t('status_update_failed')));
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
				toast.success(t('rating_submitted_for_passenger'));
				completedToRate = null;
				await loadRideData(true);
			} else {
				toast.error(res.error || (t('could_not_submit_rating')));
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

		handleIncomingNotif = (e: Event) => {
			const detail = (e as CustomEvent<any>).detail;
			const type = (detail?.type || detail?.notif_type || '').toLowerCase();
			if (
				type === 'ride_requested' ||
				type === 'ride_opportunity' ||
				type === 'job_opportunity' ||
				detail?.data?.entity_type === 'ride'
			) {
				loadRideData(true);
			}
		};
		window.addEventListener('kazi:new-notification', handleIncomingNotif);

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
		stopCamera();
		if (typeof window !== 'undefined') {
			if (handleExternalDutyChange) {
				window.removeEventListener('kazi:rider-duty-changed', handleExternalDutyChange);
				window.removeEventListener('rider-duty-changed', handleExternalDutyChange);
			}
			if (handleIncomingNotif) {
				window.removeEventListener('kazi:new-notification', handleIncomingNotif);
			}
		}
	});
</script>

<svelte:head>
	<title>{t('captain_ride_console')} | KAZI Rider</title>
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
					{t('captain_ride_console')}
				</h1>
				<p class="text-xs text-slate-500 flex items-center gap-2 mt-0.5">
					<span>
						{t('accept_passenger_ride_requests_verify_pin_and_comp')}
					</span>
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
				<RefreshCw class="w-3.5 h-3.5 mr-1.5 {refreshing ? 'animate-spin' : ''}" />
				{t('refresh')}
			</Button>

			<Button
				onclick={toggleDuty}
				disabled={togglingDuty}
				class="rounded-xl text-xs font-black cursor-pointer px-4 {isOnline
					? 'bg-emerald-600 hover:bg-emerald-700 text-white'
					: 'bg-slate-800 hover:bg-slate-900 text-white'}"
			>
				<Power class="w-3.5 h-3.5 mr-1.5" />
				{isOnline
					? (t('online_duty_on'))
					: (t('offline_go_online'))}
			</Button>
		</div>
	</div>

	<!-- Post-trip Passenger Rating Prompt -->
	{#if completedToRate}
		<div class="bg-emerald-50 dark:bg-emerald-950/30 border border-emerald-200 dark:border-emerald-800 rounded-3xl p-5 flex flex-col sm:flex-row items-center justify-between gap-4">
			<div>
				<p class="text-xs font-black text-emerald-700 dark:text-emerald-400 flex items-center gap-1.5">
					<CheckCircle2 class="w-4 h-4" />
					{i18n.isBangla
						? `ট্রিপ সম্পন্ন! ভাড়া: ${formatBDT(completedToRate.total_fare)}`
						: `Trip Completed! Fare: ${formatBDT(completedToRate.total_fare)}`}
				</p>
				<p class="text-sm font-bold text-slate-900 dark:text-white mt-0.5">
					{i18n.isBangla
						? `প্যাসেঞ্জার ${completedToRate.rider?.full_name || ''}-কে রেটিং দিন`
						: `Rate passenger ${completedToRate.rider?.full_name || ''}`}
				</p>
			</div>
			<div class="flex items-center gap-2">
				{#each [1, 2, 3, 4, 5] as star}
					<button type="button" onclick={() => (passengerRating = star)} class="p-1 cursor-pointer">
						<Star class="w-5 h-5 {star <= passengerRating ? 'fill-amber-400 text-amber-400' : 'text-slate-300'}" />
					</button>
				{/each}
				<Button size="sm" onclick={ratePassenger} disabled={submittingRating} class="rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-bold cursor-pointer">
					{t('submit')}
				</Button>
				<button type="button" onclick={() => (completedToRate = null)} class="text-xs text-slate-400 cursor-pointer ml-1">
					{t('skip')}
				</button>
			</div>
		</div>
	{/if}

	{#if loading}
		<div class="bg-white dark:bg-slate-900 rounded-3xl border border-slate-200 dark:border-slate-800 p-14 text-center">
			<Loader2 class="w-8 h-8 animate-spin text-emerald-500 mx-auto" />
			<p class="text-xs text-slate-500 mt-3 font-semibold">
				{t('loading_ride_console')}
			</p>
		</div>
	{:else if activeRide}
		<!-- ACTIVE TRIP EXECUTION CONSOLE -->
		<div class="grid grid-cols-1 lg:grid-cols-12 gap-5">
			<!-- Map -->
			<div class="lg:col-span-7 bg-white dark:bg-slate-900 rounded-3xl border border-slate-200 dark:border-slate-800 p-4 shadow-xs space-y-3">
				<div class="flex items-center justify-between">
					<span class="text-xs font-black text-slate-900 dark:text-white flex items-center gap-1.5">
						<Navigation class="w-4 h-4 text-emerald-600" />
						{t('live_trip_route')}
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
								{activeRide.rider?.full_name || (t('kazi_passenger'))}
							</p>
							<p class="text-xs text-slate-500 font-mono">
								{activeRide.rider?.phone || (t('no_phone_number'))}
							</p>
						</div>
					</div>
					<div class="flex items-center gap-1.5 shrink-0">
						{#if callStore.policy.master_enabled && callStore.policy.allow_customer_rider_calls && !['completed', 'cancelled'].includes(activeRide.status)}
							<button
								type="button"
								onclick={() =>
									callStore.startCall({
										caller_name: auth.user?.full_name || 'KAZI Captain',
										caller_phone: auth.user?.phone || '',
										caller_role: 'rider',
										target_type: 'customer',
										target_user_id: activeRide!.rider?.id,
										target_name: activeRide!.rider?.full_name || 'Passenger',
										ride_id: activeRide!.id,
										topic: 'Captain Ride Call (Masked)'
									})}
								disabled={callStore.callState !== 'idle'}
								class="inline-flex items-center gap-1.5 px-3 py-2 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-black cursor-pointer disabled:opacity-50"
							>
								<Phone class="w-3.5 h-3.5" />
								{i18n.isBangla ? 'ফ্রি কল (মাস্কড)' : 'Free Call'}
							</button>
						{/if}
						{#if activeRide.rider?.phone}
							<a
								href="tel:{activeRide.rider.phone}"
								class="inline-flex items-center gap-1 px-2.5 py-2 rounded-xl border border-slate-200 bg-white hover:bg-slate-50 text-slate-700 text-xs font-bold"
							>
								<Phone class="w-3 h-3" />
								SIM
							</a>
						{/if}
					</div>
				</div>

				<!-- Fare & Payment -->
				<div class="grid grid-cols-2 gap-2.5">
					<div class="p-3 rounded-2xl bg-emerald-50 dark:bg-emerald-950/30 border border-emerald-200/70 dark:border-emerald-800">
						<p class="text-[10px] font-bold text-slate-500">{t('trip_fare')}</p>
						<p class="text-xl font-black text-emerald-600 dark:text-emerald-400 font-mono">
							{formatBDT(activeRide.total_fare)}
						</p>
					</div>
					<div class="p-3 rounded-2xl bg-slate-50 dark:bg-slate-800/70 border border-slate-200/70 dark:border-slate-700">
						<p class="text-[10px] font-bold text-slate-500">{t('payment_vehicle')}</p>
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
							<p class="text-[10px] font-bold text-slate-500">{t('otype_pickup')}</p>
							<p class="font-bold text-slate-900 dark:text-white">
								{activeRide.pickup_address || (t('pickup_point'))}
							</p>
						</div>
					</div>
					<div class="flex items-start gap-2">
						<span class="w-2.5 h-2.5 rounded-full bg-rose-500 mt-1 shrink-0"></span>
						<div>
							<p class="text-[10px] font-bold text-slate-500">{t('destination_dropoff')}</p>
							<p class="font-bold text-slate-900 dark:text-white">
								{activeRide.dropoff_address || (t('destination'))}
							</p>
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
							<MapPin class="w-4 h-4 mr-1.5" />
							{i18n.isBangla ? 'পিকআপে পৌঁছেছি (I\'ve Arrived)' : "I've Arrived at Pickup"}
						</Button>
					{/if}

					{#if activeRide.status === 'accepted' || activeRide.status === 'driver_arriving'}
						<div class="p-3.5 rounded-2xl bg-amber-50 dark:bg-amber-950/30 border border-amber-200 dark:border-amber-800 space-y-2.5">
							<label for="driver-start-pin" class="text-[11px] font-bold text-amber-800 dark:text-amber-300 flex items-center gap-1.5">
								<KeyRound class="w-3.5 h-3.5" />
								<span>{t('enter_passenger_4digit_start_pin')}</span>
							</label>
							<div class="flex gap-2">
								<input
									id="driver-start-pin"
									bind:value={startPinInput}
									maxlength="4"
									inputmode="numeric"
									placeholder={t('eg_4829')}
									class="flex-1 h-10 px-3 rounded-xl border border-amber-300 bg-white dark:bg-slate-900 text-center font-mono font-black tracking-[0.3em] text-sm"
								/>
								<Button
									onclick={() => updateRideStatus('in_progress')}
									disabled={updatingStatus || startPinInput.trim().length < 4}
									class="h-10 px-4 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-black cursor-pointer"
								>
									{t('start_trip_138')}
								</Button>
							</div>
							<!-- QR Scan Button -->
							<button
								type="button"
								onclick={openQrScanner}
								class="w-full flex items-center justify-center gap-2 h-10 rounded-xl border-2 border-dashed border-emerald-300 dark:border-emerald-700 bg-emerald-50/50 dark:bg-emerald-950/20 hover:bg-emerald-100 dark:hover:bg-emerald-950/40 text-emerald-700 dark:text-emerald-400 text-xs font-bold cursor-pointer transition-colors"
							>
								<ScanLine class="w-4 h-4" />
								{t('scan_qr_code')}
							</button>
						</div>

						<!-- Cancel Option before trip starts -->
						{#if !showCancelBox}
							<Button
								variant="outline"
								onclick={() => (showCancelBox = true)}
								class="w-full h-9 rounded-xl border-rose-200 text-rose-600 hover:bg-rose-50 text-xs font-bold cursor-pointer"
							>
								<XCircle class="w-3.5 h-3.5 mr-1" />
								{t('cancel_ride')}
							</Button>
						{:else}
							<div class="p-3 rounded-xl border border-rose-200 space-y-2">
								<input
									bind:value={cancelReason}
									placeholder={t('enter_cancellation_reason')}
									class="w-full h-9 px-3 rounded-lg border text-xs"
								/>
								<div class="flex gap-2">
									<Button variant="outline" size="sm" onclick={() => (showCancelBox = false)} class="flex-1 text-xs cursor-pointer">
										{t('back')}
									</Button>
									<Button size="sm" onclick={() => updateRideStatus('cancelled')} disabled={updatingStatus} class="flex-1 bg-rose-600 hover:bg-rose-700 text-white text-xs cursor-pointer">
										{t('confirm_cancel')}
									</Button>
								</div>
							</div>
						{/if}
					{/if}

					{#if activeRide.status === 'in_progress'}
						<div class="p-3 rounded-2xl bg-emerald-50 dark:bg-emerald-950/30 border border-emerald-200 text-[11px] font-bold text-emerald-700 dark:text-emerald-300 flex items-center gap-2">
							<ShieldCheck class="w-4 h-4 shrink-0" />
							<span>
								{i18n.isBangla
									? `গন্তব্যে পৌঁছে ভাড়া (${formatBDT(activeRide.total_fare)}) বুঝে নিয়ে নিচের বাটনে চাপুন।`
									: `Collect fare (${formatBDT(activeRide.total_fare)}) at destination and tap the button below.`}
							</span>
						</div>
						<Button
							onclick={() => updateRideStatus('completed')}
							disabled={updatingStatus}
							class="w-full h-12 rounded-2xl bg-emerald-600 hover:bg-emerald-700 text-white text-sm font-black cursor-pointer shadow-md"
						>
							<CheckCircle2 class="w-5 h-5 mr-2" />
							{updatingStatus
								? (t('completing'))
								: (i18n.isBangla ? `ট্রিপ সম্পন্ন করুন (${formatBDT(activeRide.total_fare)})` : `Complete Trip (${formatBDT(activeRide.total_fare)})`)}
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
				{t('incoming_ride_requests')} ({formatNumber(availableRides.length)})
			</button>
			<button
				type="button"
				onclick={() => (activeTab = 'history')}
				class="px-4 py-2 rounded-xl text-xs font-black cursor-pointer transition-all flex items-center gap-1.5 {activeTab === 'history'
					? 'bg-emerald-600 text-white shadow-sm'
					: 'bg-white dark:bg-slate-900 text-slate-600 dark:text-slate-300 border border-slate-200 dark:border-slate-800'}"
			>
				<History class="w-3.5 h-3.5" />
				<span>{t('ride_history')} ({formatNumber(rideHistory.length)})</span>
			</button>
		</div>

		{#if activeTab === 'queue'}
			{#if !isOnline}
				<div class="bg-amber-50 dark:bg-amber-950/30 border border-amber-200 dark:border-amber-800 rounded-3xl p-6 text-center space-y-3">
					<Power class="w-8 h-8 text-amber-600 mx-auto" />
					<h3 class="text-base font-black text-slate-900 dark:text-white">
						{t('you_are_currently_offline')}
					</h3>
					<p class="text-xs text-slate-600 dark:text-slate-300">
						{t('click_the_go_online_button_above_to_accept_ride_re')}
					</p>
				</div>
			{/if}

			<!-- Vehicle Type Filter Pills -->
			<div class="flex items-center gap-1.5 flex-wrap">
				{#each vehicleFilters as vf}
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
								{formatNumber(count)}
							</span>
						{/if}
					</button>
				{/each}
			</div>

			{#if availableRides.length === 0}
				<div class="bg-white dark:bg-slate-900 rounded-3xl border border-slate-200 dark:border-slate-800 p-12 text-center space-y-2">
					<Car class="w-10 h-10 text-slate-300 dark:text-slate-600 mx-auto" />
					<h3 class="text-base font-bold text-slate-800 dark:text-white">
						{t('no_new_ride_requests_right_now')}
					</h3>
					<p class="text-xs leading-relaxed text-slate-500">
						{t('no_worries_new_requests_will_appear_here_automatic')}
					</p>
				</div>
			{:else if filteredAvailableRides.length === 0}
				<div class="bg-white dark:bg-slate-900 rounded-3xl border border-slate-200 dark:border-slate-800 p-10 text-center space-y-2">
					<Car class="w-9 h-9 text-slate-300 dark:text-slate-600 mx-auto" />
					<h3 class="text-sm font-bold text-slate-800 dark:text-white">
						{t('no_ride_requests_for_this_vehicle_type')}
					</h3>
					<p class="text-xs text-slate-500">
						{t('try_selecting_another_filter_or_the_all_tab')}
					</p>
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
												{t('matches_your_vehicle')}
											</Badge>
										{/if}
									</div>
									<p class="text-xs font-bold text-slate-700 dark:text-slate-200 mt-2 flex items-center gap-1.5">
										<User class="w-3.5 h-3.5 text-emerald-600" />
										<span>{ride.rider?.full_name || (t('kazi_passenger'))}</span>
									</p>
								</div>
								<div class="text-right">
									<div class="text-2xl font-black text-emerald-600 dark:text-emerald-400 font-mono">
										{formatBDT(ride.total_fare)}
									</div>
									<p class="text-[10px] text-slate-500 flex items-center justify-end gap-1">
										<Clock class="w-3 h-3" />
										{#if ride.distance_meters}
											{formatNumber((ride.distance_meters / 1000).toFixed(1))} {t('km')}
										{/if}
										{#if ride.duration_seconds}
											· {formatNumber(Math.max(4, Math.round(ride.duration_seconds / 60)))} {t('min')}
										{/if}
									</p>
								</div>
							</div>

							<div class="p-3 rounded-2xl bg-slate-50 dark:bg-slate-800/70 space-y-2 text-xs">
								<div class="flex items-start gap-2">
									<span class="w-2 h-2 rounded-full bg-emerald-500 mt-1.5 shrink-0"></span>
									<span class="font-semibold text-slate-900 dark:text-white">
										{ride.pickup_address || (t('pickup_location'))}
									</span>
								</div>
								{#if pickupInfo(ride)}
									<div class="flex items-center gap-1.5 text-[11px] font-bold text-emerald-700 dark:text-emerald-400">
										<Navigation class="w-3 h-3" />
										{t('otype_pickup')}
										{pickupInfo(ride)?.distance} · ~{formatNumber(pickupInfo(ride)?.mins ?? 0)} {t('min')}
									</div>
								{/if}
								<div class="flex items-start gap-2">
									<span class="w-2 h-2 rounded-full bg-rose-500 mt-1.5 shrink-0"></span>
									<span class="font-semibold text-slate-700 dark:text-slate-300">
										{ride.dropoff_address || (t('destination'))}
									</span>
								</div>
							</div>

							{#if !isVehicleMatch(ride.vehicle_type, driverProfile?.vehicle_type)}
								<div class="px-3 py-2 rounded-xl bg-amber-50 dark:bg-amber-950/40 border border-amber-200 dark:border-amber-900 text-amber-800 dark:text-amber-300 text-[11px] font-medium flex items-center gap-1.5">
									<AlertTriangle class="w-4 h-4 text-amber-600 dark:text-amber-400 shrink-0" />
									<span>{i18n.isBangla ? `এই রাইডের জন্য ${vehicleLabel(ride.vehicle_type)} প্রয়োজন (আপনার নিবন্ধিত বাহন: ${vehicleLabel(driverProfile?.vehicle_type)})` : `Requires ${vehicleLabel(ride.vehicle_type)} (Your vehicle: ${vehicleLabel(driverProfile?.vehicle_type)})`}</span>
								</div>
								<Button
									disabled={true}
									class="w-full h-11 rounded-2xl bg-slate-200 dark:bg-slate-800 text-slate-400 text-xs font-bold cursor-not-allowed"
								>
									{i18n.isBangla ? 'বাহনের ধরন মেলেনি' : 'Vehicle mismatch'}
								</Button>
							{:else}
								<Button
									onclick={() => acceptRide(ride.id)}
									disabled={!isOnline || acceptingId === ride.id}
									class="w-full h-11 rounded-2xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-black cursor-pointer"
								>
									{#if acceptingId === ride.id}
										<Loader2 class="w-4 h-4 mr-1.5 animate-spin" />
										{t('confirming')}
									{:else}
										<CheckCircle2 class="w-4 h-4 mr-1.5" />
										{t('accept_ride')}
									{/if}
								</Button>
							{/if}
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
					{t('ref_tab_all')} ({formatNumber(rideHistory.length)})
				</button>
				<button
					type="button"
					onclick={() => (historyFilter = 'completed')}
					class="px-3 py-1.5 rounded-xl text-xs font-bold cursor-pointer transition-all {historyFilter === 'completed'
						? 'bg-emerald-600 text-white shadow-2xs'
						: 'bg-white dark:bg-slate-900 text-slate-600 dark:text-slate-300 border border-slate-200 dark:border-slate-800 hover:bg-slate-50'}"
				>
					{t('ref_tab_completed')} ({formatNumber(completedCount)})
				</button>
				<button
					type="button"
					onclick={() => (historyFilter = 'cancelled')}
					class="px-3 py-1.5 rounded-xl text-xs font-bold cursor-pointer transition-all {historyFilter === 'cancelled'
						? 'bg-rose-600 text-white shadow-2xs'
						: 'bg-white dark:bg-slate-900 text-slate-600 dark:text-slate-300 border border-slate-200 dark:border-slate-800 hover:bg-slate-50'}"
				>
					{t('cancelled')} ({formatNumber(cancelledCount)})
				</button>
			</div>

			{#if rideHistory.length === 0}
				<div class="bg-white dark:bg-slate-900 rounded-3xl border border-slate-200 dark:border-slate-800 p-10 text-center text-xs text-slate-500">
					{t('no_ride_history_yet')}
				</div>
			{:else if filteredRideHistory.length === 0}
				<div class="bg-white dark:bg-slate-900 rounded-3xl border border-slate-200 dark:border-slate-800 p-10 text-center text-xs text-slate-500">
					{t('no_rides_found_for_this_status')}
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
									{trip.pickup_address || (t('otype_pickup'))} → {trip.dropoff_address || (t('destination'))}
								</p>
								<p class="text-[11px] text-slate-500">
									{t('passenger')}: {trip.rider?.full_name || 'N/A'} · {new Date(trip.created_at).toLocaleString(i18n.isBangla ? 'bn-BD' : 'en-US')}
								</p>
							</div>
							<div class="text-right shrink-0 flex flex-col items-end gap-1">
								<div class="text-base font-black {trip.status === 'cancelled' ? 'text-slate-400 line-through' : 'text-emerald-600'} font-mono">
									{formatBDT(trip.total_fare)}
								</div>
								{#if trip.rating_by_rider}
									<div class="text-[11px] text-amber-500 font-bold flex items-center justify-end gap-0.5">
										<Star class="w-3 h-3 fill-amber-400" /> {formatNumber(trip.rating_by_rider)}
									</div>
								{/if}
								{#if trip.status === 'completed' && !trip.rating_by_driver}
									<button
										type="button"
										onclick={() => openRateTrip(trip)}
										class="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg bg-amber-50 hover:bg-amber-100 text-amber-700 border border-amber-200 text-[11px] font-bold transition-colors cursor-pointer"
									>
										<Star class="w-3 h-3 fill-amber-400 text-amber-500" />
										<span>{t('rate')}</span>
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

<!-- QR Scanner Modal -->
{#if showQrScanner}
	<div class="fixed inset-0 z-50 bg-black/90 flex flex-col items-center justify-center p-4">
		<!-- Header -->
		<div class="w-full max-w-sm flex items-center justify-between mb-4">
			<div class="flex items-center gap-2 text-white">
				<ScanLine class="w-5 h-5 text-emerald-400" />
				<span class="text-sm font-black">
					{t('scan_qr_code')}
				</span>
			</div>
			<button
				type="button"
				onclick={closeQrScanner}
				class="w-9 h-9 rounded-full bg-white/10 hover:bg-white/20 text-white flex items-center justify-center cursor-pointer transition-colors"
			>
				<X class="w-5 h-5" />
			</button>
		</div>

		<!-- Camera viewfinder -->
		<div class="relative w-full max-w-sm aspect-square rounded-3xl overflow-hidden border-2 border-emerald-500/50 shadow-2xl">
			<video
				bind:this={scannerVideo}
				class="w-full h-full object-cover"
				playsinline
				muted
				autoplay
			></video>
			<!-- Scan overlay frame -->
			<div class="absolute inset-0 pointer-events-none">
				<!-- Corner brackets -->
				<div class="absolute top-6 left-6 w-12 h-12 border-t-3 border-l-3 border-emerald-400 rounded-tl-xl"></div>
				<div class="absolute top-6 right-6 w-12 h-12 border-t-3 border-r-3 border-emerald-400 rounded-tr-xl"></div>
				<div class="absolute bottom-6 left-6 w-12 h-12 border-b-3 border-l-3 border-emerald-400 rounded-bl-xl"></div>
				<div class="absolute bottom-6 right-6 w-12 h-12 border-b-3 border-r-3 border-emerald-400 rounded-br-xl"></div>
				<!-- Scan line animation -->
				<div class="absolute left-8 right-8 h-0.5 bg-emerald-400/70 animate-scan-line"></div>
			</div>
		</div>

		<!-- Hidden canvas for frame capture -->
		<canvas bind:this={scanCanvas} class="hidden"></canvas>

		<!-- Instructions -->
		<p class="text-white/70 text-xs text-center mt-4 max-w-xs leading-relaxed">
			{t('hold_the_passengers_qr_code_in_front_of_the_camera_it_will_scan_automatically')}
		</p>

		<!-- Manual PIN fallback -->
		<button
			type="button"
			onclick={closeQrScanner}
			class="mt-4 text-emerald-400 text-xs font-bold underline underline-offset-2 cursor-pointer"
		>
			{t('enter_pin_manually_instead')}
		</button>
	</div>
{/if}

<style>
	@keyframes scan-line {
		0%, 100% { top: 10%; }
		50% { top: 85%; }
	}
	:global(.animate-scan-line) {
		animation: scan-line 2.5s ease-in-out infinite;
	}
</style>
