<script lang="ts">
	import { onMount, onDestroy } from "svelte";
	import { api, formatApiError } from "$lib/api";
	import { normalizeStatus } from "$lib/utils";
	import { riderDuty } from "$lib/stores/rider-duty.svelte";
	import { t, i18n } from "$lib/i18n/index.svelte.js";
	import ParcelDispatchPanel from "$lib/components/rider/parcel-dispatch-panel.svelte";
	import { toast } from "svelte-sonner";
	import { showDesktopNotification } from "$lib/utils/desktop-notification";
	import { Check } from "lucide-svelte";
	import { notificationSound } from "$lib/utils/notification-sound";
	import { Capacitor, registerPlugin } from "@capacitor/core";
	import type { BackgroundGeolocationPlugin } from "@capacitor-community/background-geolocation";
	import type { Order, DriverProfile, EarningsSummary, DeliveryHistory } from "./_lib/types";
	import RiderHeroCard from "./_components/RiderHeroCard.svelte";
	import EarningsGrid from "./_components/EarningsGrid.svelte";
	import JobTypeSwitcher from "./_components/JobTypeSwitcher.svelte";
	import ActiveDeliveryTask from "./_components/ActiveDeliveryTask.svelte";
	import AvailableOrdersMarketplace from "./_components/AvailableOrdersMarketplace.svelte";
	import DeliveryHistoryCard from "./_components/DeliveryHistoryCard.svelte";
	import BackgroundLocationNotice from "./_components/BackgroundLocationNotice.svelte";

	// Native background geolocation (Android/iOS shell only). Registered lazily
	// and only ever invoked when Capacitor.isNativePlatform() is true — in a
	// plain browser/PWA this plugin has no web implementation and would throw.
	const BackgroundGeolocation = Capacitor.isNativePlatform()
		? registerPlugin<BackgroundGeolocationPlugin>('BackgroundGeolocation')
		: null;

	const BG_LOCATION_NOTICE_SEEN_KEY = 'kazi-bg-location-notice-seen';

	// ─── State ───────────────────────────────────────────────────────
	let driverProfile = $derived(riderDuty.profile as DriverProfile | null);
	let isOnline = $derived(riderDuty.isOnline);
	let togglingDuty = $derived(riderDuty.toggling);
	let earnings = $state<EarningsSummary | null>(null);

	let activeOrders = $state<Order[]>([]);       // rider's assigned/in-progress orders
	let selectedActiveOrderId = $state<string | null>(null);
	let availableOrders = $state<Order[]>([]);    // marketplace — nearby unassigned
	let deliveryHistory = $state<DeliveryHistory[]>([]);

	// Nearby delivery opportunities line-table state
	let nearbySearchQuery = $state('');
	let nearbyFilterType = $state<'all' | 'cod' | 'short'>('all');
	let expandedNearbyId = $state<string | null>(null);


	const nearbyCodCount = $derived(availableOrders.filter((o) => o.payment_method === 'cod').length);
	const nearbyShortCount = $derived(availableOrders.filter((o) => (o.distance_km ?? 99) <= 3).length);

	const filteredAvailableOrders = $derived.by(() => {
		let list = availableOrders;
		if (nearbyFilterType === 'cod') {
			list = list.filter((o) => o.payment_method === 'cod');
		} else if (nearbyFilterType === 'short') {
			list = list.filter((o) => (o.distance_km ?? 99) <= 3);
		}
		const q = nearbySearchQuery.trim().toLowerCase();
		if (q) {
			list = list.filter(
				(o) =>
					(o.order_number || '').toLowerCase().includes(q) ||
					(o.merchant?.business_name || '').toLowerCase().includes(q) ||
					(o.delivery_address || '').toLowerCase().includes(q) ||
					(o.merchant?.full_address || o.merchant?.address || '').toLowerCase().includes(q)
			);
		}
		return list;
	});

	let loading = $state(true);
	let refreshing = $state(false);
	let loadingHistory = $state(false);
	let showHistory = $state(false);
	let historyLoaded = $state(false);
	let acceptingOrderId = $state<string | null>(null);

	let pollInterval: ReturnType<typeof setInterval> | null = null;
	let geoWatchId: number | null = null;
	let locationInterval: ReturnType<typeof setInterval> | null = null;
	let bgWatcherId: string | null = null;
	let showBgLocationNotice = $state(false);

	let lastLat = $state(0);
	let lastLng = $state(0);
	let initialGpsLocked = false;
	let lastGpsUpdateAt = $state(0); // epoch ms of last successful GPS push
	let hasWorkingZone = $state(false);

	const GPS_FRESH_MS = 10 * 60 * 1000; // 10 min — matches backend dispatchCoreFreshLocation

	const locationSource = $derived.by((): 'gps_live' | 'gps_stale_zone' | 'gps_stale_no_zone' | 'unknown' => {
		if (!isOnline) return 'unknown';
		if (lastGpsUpdateAt > 0 && Date.now() - lastGpsUpdateAt < GPS_FRESH_MS) return 'gps_live';
		if (hasWorkingZone) return 'gps_stale_zone';
		if (lastGpsUpdateAt > 0) return 'gps_stale_no_zone';
		return 'unknown';
	});

	let currentPin = $state('');
	let currentOtp = $state('');
	let verifyingHandover = $state(false);
	let verifyingDelivery = $state(false);
	let settingOnTheWay = $state(false);

	let jobTab = $state<'food' | 'parcel'>('food');
	let parcelCounts = $state({ active: 0, available: 0 });
	let activeRide = $state<any | null>(null);

	// ─── Derived ─────────────────────────────────────────────────────
	let activeInProgressOrders = $derived(
		activeOrders.filter((o) =>
			!['DELIVERED', 'CANCELLED'].includes(o.status)
		)
	);

	let activeOrder = $derived(
		(selectedActiveOrderId
			? activeInProgressOrders.find((o) => o.id === selectedActiveOrderId)
			: null) ??
			activeInProgressOrders[0] ??
			null
	);


	// ─── API calls ───────────────────────────────────────────────────
	async function loadDriverProfile() {
		await riderDuty.load();
	}

	async function loadEarnings() {
		try {
			const res = await api.get<EarningsSummary>('/logistics/drivers/earnings');
			if (res.success && res.data) earnings = res.data;
		} catch (err) {
			console.error('Failed to load earnings:', err);
		}
	}

	async function loadParcelCounts() {
		try {
			const [actRes, avRes] = await Promise.all([
				api.get<unknown[]>('/verticals/drivers/parcels/active'),
				api.get<unknown[]>('/verticals/drivers/parcels/available')
			]);
			parcelCounts = {
				active: actRes.success && Array.isArray(actRes.data) ? actRes.data.length : 0,
				available: avRes.success && Array.isArray(avRes.data) ? avRes.data.length : 0
			};
		} catch {
			// non-blocking badge count
		}
	}

	async function loadActiveRide() {
		try {
			const res = await api.get<any>('/logistics/drivers/rides/active');
			if (res.success && res.data && res.data.id) {
				activeRide = res.data;
			} else {
				activeRide = null;
			}
		} catch {
			activeRide = null;
		}
	}

	// Rider's own active/assigned orders
	async function fetchRiderOrders(silent = false) {
		if (!silent) loading = true;
		try {
			const res = await api.get<Order[]>('/logistics/drivers/orders');
			if (res.success && Array.isArray(res.data)) {
				const prevActiveIds = new Set(activeOrders.map((o) => o.id));
				activeOrders = res.data.map((o) => ({
					...o,
					status: normalizeStatus(o.status),
					grand_total: o.grand_total ?? o.total_amount ?? 0,
					delivery_address: o.delivery_address ?? ''
				}));
				// Notify rider when new order is assigned
				const newAssigned = activeOrders.filter(
					(o) => !prevActiveIds.has(o.id) && !['DELIVERED', 'CANCELLED'].includes(o.status)
				);
				if (newAssigned.length > 0 && silent) {
					showDesktopNotification(
						i18n.isBangla ? 'নতুন ডেলিভারি অর্ডার! 📦' : 'New delivery order! 📦',
						{ body: i18n.isBangla ? `${newAssigned.length}টি নতুন অর্ডার এসেছে` : `${newAssigned.length} new order(s) assigned`, tag: 'rider-new-order' }
					);
				}
			}
		} catch (err) {
			console.error('Failed to load rider orders:', err);
		} finally {
			if (!silent) loading = false;
			refreshing = false;
		}
	}

	// Nearby available orders marketplace (not yet assigned to any rider)
	async function fetchAvailableOrders() {
		if (!isOnline) {
			availableOrders = [];
			return;
		}
		try {
			const query =
				lastLat !== 0 && lastLng !== 0
					? `/logistics/drivers/available-orders?lat=${lastLat}&lng=${lastLng}&radius_km=10`
					: `/logistics/drivers/available-orders`;
			const res = await api.get<Order[]>(query);
			if (res.success && Array.isArray(res.data)) {
				const prevAvailCount = availableOrders.length;
				availableOrders = res.data.map((o) => ({
					...o,
					status: normalizeStatus(o.status),
					grand_total: o.grand_total ?? o.total_amount ?? 0,
					delivery_address: o.delivery_address ?? ''
				}));
				// Notify rider when new nearby orders appear
				if (availableOrders.length > prevAvailCount) {
					showDesktopNotification(
						i18n.isBangla ? 'কাছাকাছি নতুন অর্ডার! 🛵' : 'New nearby order! 🛵',
						{ body: i18n.isBangla ? `${availableOrders.length}টি অর্ডার কাছাকাছি আছে` : `${availableOrders.length} order(s) nearby`, tag: 'rider-nearby-order' }
					);
				}
			}
		} catch (err) {
			console.error('Failed to load available orders:', err);
		}
	}

	async function loadDeliveryHistory() {
		if (historyLoaded) return;
		try {
			loadingHistory = true;
			const res = await api.get<DeliveryHistory[]>('/logistics/drivers/deliveries?limit=20');
			if (res.success && Array.isArray(res.data)) {
				deliveryHistory = res.data;
				historyLoaded = true;
			}
		} catch (err) {
			console.error('Failed to load delivery history:', err);
		} finally {
			loadingHistory = false;
		}
	}

	// ─── Duty toggle ─────────────────────────────────────────────────
	function hasSeenBgLocationNotice(): boolean {
		try {
			return localStorage.getItem(BG_LOCATION_NOTICE_SEEN_KEY) === 'true';
		} catch {
			return false;
		}
	}

	function markBgLocationNoticeSeen() {
		try {
			localStorage.setItem(BG_LOCATION_NOTICE_SEEN_KEY, 'true');
		} catch {}
	}

	/** Entry point wired to the duty toggle button. On native Android/iOS the
	 * very first time a rider ever goes on-duty, Play policy requires showing
	 * a plain-language rationale before the OS background-location permission
	 * dialog appears — so we intercept here instead of toggling immediately. */
	function requestToggleDuty() {
		if (Capacitor.isNativePlatform() && !isOnline && !hasSeenBgLocationNotice()) {
			showBgLocationNotice = true;
			return;
		}
		toggleDuty();
	}

	function acknowledgeBgLocationNotice() {
		markBgLocationNoticeSeen();
		showBgLocationNotice = false;
		toggleDuty();
	}

	function declineBgLocationNotice() {
		// Treat a decline as "seen" too — the rationale was shown, we do not
		// nag on every attempt. The rider simply isn't going on-duty right now.
		markBgLocationNoticeSeen();
		showBgLocationNotice = false;
	}

	async function toggleDuty() {
		const nextState = await riderDuty.toggle();
		if (nextState === true) {
					toast.success(i18n.isBangla ? 'আপনি এখন অনলাইন — নতুন অর্ডার পাবেন' : 'You are now online — receiving new orders');
					startLocationTracking();
					fetchAvailableOrders();
		} else if (nextState === false) {
					toast.info(i18n.isBangla ? 'আপনি এখন অফলাইন' : 'You are now offline');
					stopLocationTracking();
					availableOrders = [];
		} else {
			toast.error(i18n.isBangla ? 'ডিউটি স্ট্যাটাস পরিবর্তন ব্যর্থ' : 'Failed to change duty status');
		}
	}

	// ─── GPS tracking ────────────────────────────────────────────────
	function startLocationTracking() {
		// Native shell: use the background-geolocation plugin so tracking
		// survives the app being backgrounded / screen-locked. The web
		// watchPosition() path below is never used on native to avoid sending
		// duplicate/conflicting location pings.
		if (Capacitor.isNativePlatform() && BackgroundGeolocation) {
			startNativeLocationTracking();
			return;
		}

		if (!navigator.geolocation) return;
		geoWatchId = navigator.geolocation.watchPosition(
			(pos) => {
				lastLat = pos.coords.latitude;
				lastLng = pos.coords.longitude;
				if (!initialGpsLocked) {
					initialGpsLocked = true;
					sendLocation();
					fetchAvailableOrders();
				}
			},
			() => {},
			{ enableHighAccuracy: true, maximumAge: 5000 }
		);
		sendLocation();
		locationInterval = setInterval(sendLocation, 10000);
	}

	function stopLocationTracking() {
		if (Capacitor.isNativePlatform() && BackgroundGeolocation) {
			stopNativeLocationTracking();
			return;
		}

		if (geoWatchId !== null) {
			navigator.geolocation.clearWatch(geoWatchId);
			geoWatchId = null;
		}
		if (locationInterval) {
			clearInterval(locationInterval);
			locationInterval = null;
		}
	}

	async function startNativeLocationTracking() {
		if (!BackgroundGeolocation || bgWatcherId !== null) return;
		try {
			bgWatcherId = await BackgroundGeolocation.addWatcher(
				{
					backgroundTitle: i18n.isBangla ? 'কাজী রাইডার' : 'KAZI Rider',
					backgroundMessage: i18n.isBangla
						? 'ডিউটিতে থাকাকালীন লোকেশন ট্র্যাক করা হচ্ছে'
						: 'Tracking your location while on duty',
					requestPermissions: true,
					stale: false,
					distanceFilter: 25
				},
				(location, error) => {
					if (error || !location) {
						if (error) console.error('Background geolocation error:', error);
						return;
					}
					lastLat = location.latitude;
					lastLng = location.longitude;
					if (!initialGpsLocked) {
						initialGpsLocked = true;
						fetchAvailableOrders();
					}
					sendLocation();
				}
			);
		} catch (err) {
			console.error('Failed to start background geolocation:', err);
		}
		// Safety net: keep pinging on the existing cadence even if the rider is
		// stationary and the watcher's distanceFilter never re-fires, so the
		// backend's freshness window (GPS_FRESH_MS) doesn't lapse unnecessarily.
		if (!locationInterval) locationInterval = setInterval(sendLocation, 10000);
	}

	async function stopNativeLocationTracking() {
		if (locationInterval) {
			clearInterval(locationInterval);
			locationInterval = null;
		}
		if (!BackgroundGeolocation || bgWatcherId === null) return;
		const id = bgWatcherId;
		bgWatcherId = null;
		try {
			await BackgroundGeolocation.removeWatcher({ id });
		} catch (err) {
			console.error('Failed to stop background geolocation:', err);
		}
	}

	async function sendLocation() {
		if (lastLat === 0 && lastLng === 0) return;
		try {
			await api.post('/logistics/drivers/location', { latitude: lastLat, longitude: lastLng });
			lastGpsUpdateAt = Date.now();
		} catch {}
	}

	async function loadWorkingZone() {
		try {
			const res = await api.get<{ has_zone: boolean }>('/logistics/drivers/me/working-zone');
			if (res.success && res.data) hasWorkingZone = res.data.has_zone;
		} catch {}
	}

	// ─── Order actions ───────────────────────────────────────────────
	async function acceptOrder(orderId: string) {
		if (acceptingOrderId) return;
		acceptingOrderId = orderId;
		try {
			const res = await api.post(`/logistics/drivers/orders/${orderId}/accept`, {});
			if (res.success) {
				toast.success(i18n.isBangla ? 'ডেলিভারি টাস্ক সফলভাবে গ্রহণ করা হয়েছে!' : 'Delivery task accepted!');
				selectedActiveOrderId = orderId;
				await Promise.all([fetchRiderOrders(true), fetchAvailableOrders(), loadDriverProfile()]);
			} else {
				toast.error(res.message || res.error || (i18n.isBangla ? 'অর্ডার গ্রহণ ব্যর্থ হয়েছে' : 'Failed to accept order'));
				await fetchAvailableOrders();
			}
		} catch (err: any) {
			const msg = formatApiError(err, i18n.isBangla ? 'সার্ভারে যোগাযোগ করতে সমস্যা হয়েছে' : 'Server connection error');
			toast.error(msg);
			await fetchAvailableOrders();
		} finally {
			acceptingOrderId = null;
		}
	}

	async function submitHandoverVerification(orderId: string) {
		const pin = currentPin.trim();
		if (!pin || pin.length < 4) {
			toast.error(i18n.isBangla ? 'সঠিক ৪-ডিজিট হ্যান্ডওভার পিন লিখুন' : 'Please enter a valid 4-digit handover PIN');
			return;
		}
		try {
			verifyingHandover = true;
			const res = await api.post('/logistics/orders/verify-handover', { order_id: orderId, pin });
			if (res.success) {
				toast.success(i18n.isBangla ? 'কিচেন হ্যান্ডওভার সম্পন্ন! গ্রাহকের ঠিকানায় রওনা দিন' : 'Kitchen handover verified! Head to customer address');
				currentPin = '';
				await fetchRiderOrders(true);
			} else {
				toast.error(res.message || res.error || (i18n.isBangla ? 'ভুল হ্যান্ডওভার পিন! কিচেন কর্মীদের পিন চেক করুন' : 'Invalid handover PIN! Check with kitchen staff'));
			}
		} catch (err: any) {
			const msg = formatApiError(err, i18n.isBangla ? 'ভেরিফিকেশন সম্পন্ন করা সম্ভব হয়নি' : 'Verification failed');
			toast.error(msg);
		} finally {
			verifyingHandover = false;
		}
	}

	async function submitDeliveryVerification(orderId: string) {
		const otp = currentOtp.trim();
		if (!otp || otp.length < 4) {
			toast.error(i18n.isBangla ? 'গ্রাহকের দেওয়া ৪-ডিজিট ওটিপি কোড লিখুন' : 'Please enter the customer 4-digit OTP');
			return;
		}
		try {
			verifyingDelivery = true;
			const res = await api.post('/logistics/orders/verify-delivery', { order_id: orderId, otp });
			if (res.success) {
				toast.success(i18n.isBangla ? 'অভিনন্দন! অর্ডার ডেলিভারি সফলভাবে সম্পন্ন হয়েছে' : 'Order delivered successfully!');
				currentOtp = '';
				selectedActiveOrderId = null;
				await Promise.all([fetchRiderOrders(true), loadEarnings(), loadDriverProfile()]);
				historyLoaded = false; // force history refresh after new delivery
				if (showHistory) await loadDeliveryHistory();
			} else {
				toast.error(res.message || res.error || (i18n.isBangla ? 'ভুল ওটিপি কোড! গ্রাহকের স্ক্রিন থেকে ওটিপি চেক করুন' : 'Invalid OTP! Check with customer'));
			}
		} catch (err: any) {
			const msg = formatApiError(err, i18n.isBangla ? 'ডেলিভারি কনফার্মেশন ব্যর্থ হয়েছে' : 'Delivery confirmation failed');
			toast.error(msg);
		} finally {
			verifyingDelivery = false;
		}
	}

	async function submitOnTheWay(orderId: string) {
		if (settingOnTheWay) return;
		try {
			settingOnTheWay = true;
			const res = await api.put(`/orders/${orderId}/status`, { status: 'on_the_way' });
			if (res.success) {
				toast.success(
					i18n.isBangla
						? 'গ্রাহককে জানানো হয়েছে, আপনি রওনা দিয়েছেন'
						: "Customer notified you're on the way"
				);
				await fetchRiderOrders(true);
			} else {
				toast.error(
					res.message ||
						res.error ||
						(i18n.isBangla ? 'স্ট্যাটাস আপডেট ব্যর্থ হয়েছে' : 'Failed to update status')
				);
			}
		} catch (err: any) {
			const msg = formatApiError(
				err,
				i18n.isBangla ? 'সার্ভারে যোগাযোগ করতে সমস্যা হয়েছে' : 'Server connection error'
			);
			toast.error(msg);
		} finally {
			settingOnTheWay = false;
		}
	}

	// ─── Lifecycle ───────────────────────────────────────────────────
	function handleLiveNotification(e: Event) {
		const notif = (e as CustomEvent<any>).detail;
		const t = (notif?.type || notif?.notif_type || '').toLowerCase();
		notificationSound.playByType(t);
		fetchRiderOrders(true);
		loadParcelCounts();
		if (isOnline) fetchAvailableOrders();

		if ((t === 'parcel_assigned' || t === 'new_dispatch_job') && activeInProgressOrders.length === 0) {
			jobTab = 'parcel';
		}
	}

	onMount(async () => {
		window.addEventListener('kazi:new-notification', handleLiveNotification);
		await loadDriverProfile();
		await Promise.all([fetchRiderOrders(), loadEarnings(), loadParcelCounts(), loadWorkingZone(), loadActiveRide()]);
		if (isOnline) {
			startLocationTracking();
			fetchAvailableOrders();
		}
		pollInterval = setInterval(() => {
			fetchRiderOrders(true);
			loadParcelCounts();
			loadActiveRide();
			if (isOnline) fetchAvailableOrders();
		}, 6000);
	});

	onDestroy(() => {
		if (typeof window !== 'undefined') {
			window.removeEventListener('kazi:new-notification', handleLiveNotification);
		}
		if (pollInterval) clearInterval(pollInterval);
		stopLocationTracking();
	});
</script>

<div class="space-y-4 max-w-5xl">
	<RiderHeroCard {driverProfile} {isOnline} {loading} toggleDuty={requestToggleDuty} {togglingDuty} {earnings} {locationSource} />

	<BackgroundLocationNotice
		open={showBgLocationNotice}
		onAccept={acknowledgeBgLocationNotice}
		onDecline={declineBgLocationNotice}
	/>

	{#if earnings || isOnline}
		<EarningsGrid {driverProfile} bind:earnings />
	{/if}

	<JobTypeSwitcher {activeInProgressOrders} {availableOrders} bind:jobTab {parcelCounts} {activeRide} />

	{#if activeRide && jobTab !== 'parcel'}
		<div class="p-4 rounded-2xl bg-indigo-50 border border-indigo-200 flex items-center justify-between gap-3 shadow-xs">
			<div class="flex items-center gap-3">
				<span class="w-3 h-3 rounded-full bg-indigo-500 animate-ping shrink-0"></span>
				<div>
					<p class="text-xs font-black text-indigo-950">
						{i18n.isBangla ? 'আপনার একটি যাত্রী রাইড চলমান রয়েছে' : 'Active passenger ride in progress'}
					</p>
					<p class="text-[11px] text-indigo-700">
						{activeRide.pickup_address || (i18n.isBangla ? 'পিকআপ স্থান' : 'Pickup')} → {activeRide.dropoff_address || (i18n.isBangla ? 'গন্তব্য' : 'Destination')}
					</p>
				</div>
			</div>
			<a
				href="/rider/rides"
				class="px-3.5 py-1.5 rounded-xl bg-indigo-600 hover:bg-indigo-700 text-white text-xs font-black shrink-0 transition-colors"
			>
				{i18n.isBangla ? 'যাত্রায় যান' : 'Manage Ride'} &rarr;
			</a>
		</div>
	{/if}

	{#if jobTab === 'parcel'}
		<ParcelDispatchPanel {isOnline} onCountChange={(c) => (parcelCounts = c)} />
	{:else}
		<ActiveDeliveryTask {activeInProgressOrders} {activeOrder} bind:currentOtp bind:currentPin {isOnline} {loading} bind:selectedActiveOrderId {settingOnTheWay} {submitDeliveryVerification} {submitHandoverVerification} {submitOnTheWay} {verifyingDelivery} {verifyingHandover} />

		<AvailableOrdersMarketplace {acceptOrder} {acceptingOrderId} {availableOrders} {earnings} bind:expandedNearbyId {filteredAvailableOrders} {isOnline} bind:jobTab {loading} {nearbyCodCount} bind:nearbyFilterType bind:nearbySearchQuery {nearbyShortCount} {parcelCounts} />
	{/if}

	<div class="grid grid-cols-2 sm:grid-cols-5 gap-3">
		<a href="/rider/earnings" class="flex flex-col items-center gap-2 p-4 rounded-2xl bg-white border border-slate-200/80 shadow-xs hover:bg-slate-50 hover:border-slate-300 transition-all group">
			<div class="w-9 h-9 rounded-xl bg-emerald-50 text-emerald-600 group-hover:bg-emerald-100 flex items-center justify-center transition-colors">
				<svg class="w-[18px] h-[18px]" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 12V7H5a2 2 0 0 1 0-4h14v4"/><path d="M3 5v14a2 2 0 0 0 2 2h16v-5"/><path d="M18 12a2 2 0 0 0 0 4h4v-4Z"/></svg>
			</div>
			<span class="text-[11px] font-bold text-slate-700 text-center">{i18n.isBangla ? 'আয়ের বিবরণ' : 'Earnings'}</span>
		</a>
		<a href="/rider/history" class="flex flex-col items-center gap-2 p-4 rounded-2xl bg-white border border-slate-200/80 shadow-xs hover:bg-slate-50 hover:border-slate-300 transition-all group">
			<div class="w-9 h-9 rounded-xl bg-violet-50 text-[#5B4DFF] group-hover:bg-violet-100 flex items-center justify-center transition-colors">
				<svg class="w-[18px] h-[18px]" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3 12a9 9 0 1 0 9-9 9.75 9.75 0 0 0-6.74 2.74L3 8"/><path d="M3 3v5h5"/><path d="M12 7v5l4 2"/></svg>
			</div>
			<span class="text-[11px] font-bold text-slate-700 text-center">{i18n.isBangla ? 'ডেলিভারি ইতিহাস' : 'History'}</span>
		</a>
		<a href="/rider/shifts" class="flex flex-col items-center gap-2 p-4 rounded-2xl bg-white border border-slate-200/80 shadow-xs hover:bg-slate-50 hover:border-slate-300 transition-all group">
			<div class="w-9 h-9 rounded-xl bg-amber-50 text-amber-600 group-hover:bg-amber-100 flex items-center justify-center transition-colors">
				<svg class="w-[18px] h-[18px]" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect width="18" height="18" x="3" y="4" rx="2" ry="2"/><line x1="16" x2="16" y1="2" y2="6"/><line x1="8" x2="8" y1="2" y2="6"/><line x1="3" x2="21" y1="10" y2="10"/></svg>
			</div>
			<span class="text-[11px] font-bold text-slate-700 text-center">{i18n.isBangla ? 'শিফট বুকিং' : 'Shifts'}</span>
		</a>
		<a href="/rider/working-zone"
			class="flex flex-col items-center gap-2 p-4 rounded-2xl border shadow-xs transition-all group
				{hasWorkingZone
					? 'bg-emerald-50 border-emerald-200/80 hover:bg-emerald-100/60 hover:border-emerald-300'
					: 'bg-white border-slate-200/80 hover:bg-slate-50 hover:border-slate-300'}"
		>
			<div class="w-9 h-9 rounded-xl flex items-center justify-center transition-colors
				{hasWorkingZone ? 'bg-emerald-100 text-emerald-600 group-hover:bg-emerald-200' : 'bg-slate-100 text-slate-500 group-hover:bg-slate-200'}">
				<svg class="w-[18px] h-[18px]" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><circle cx="12" cy="12" r="3"/><line x1="12" x2="12" y1="2" y2="5"/><line x1="12" x2="12" y1="19" y2="22"/><line x1="2" x2="5" y1="12" y2="12"/><line x1="19" x2="22" y1="12" y2="12"/></svg>
			</div>
			<span class="text-[11px] font-bold text-center {hasWorkingZone ? 'text-emerald-800' : 'text-slate-700'}">
				{i18n.isBangla ? 'Working Zone' : 'Working Zone'}
			</span>
		</a>
		<a href="/rider/profile" class="flex flex-col items-center gap-2 p-4 rounded-2xl bg-white border border-slate-200/80 shadow-xs hover:bg-slate-50 hover:border-slate-300 transition-all group">
			<div class="w-9 h-9 rounded-xl bg-slate-100 text-slate-600 group-hover:bg-slate-200 flex items-center justify-center transition-colors">
				<svg class="w-[18px] h-[18px]" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="8" r="5"/><path d="M20 21a8 8 0 1 0-16 0"/></svg>
			</div>
			<span class="text-[11px] font-bold text-slate-700 text-center">{i18n.isBangla ? 'প্রোফাইল' : 'Profile'}</span>
		</a>
	</div>
</div>
