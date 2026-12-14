<script lang="ts">
	import { onMount, onDestroy } from "svelte";
	import { api, formatApiError } from "$lib/api";
	import { normalizeStatus } from "$lib/utils";
	import { riderDuty } from "$lib/stores/rider-duty.svelte";
	import { t, i18n } from "$lib/i18n/index.svelte.js";
	import ParcelDispatchPanel from "$lib/components/rider/parcel-dispatch-panel.svelte";
	import { toast } from "svelte-sonner";
	import { showDesktopNotification } from "$lib/utils/desktop-notification";
	import { Check, MapPinOff, Navigation, Route, X } from "lucide-svelte";
	import LeafletMap, { type MapMarker, type MapRouteLeg } from "$lib/components/map/leaflet-map.svelte";
	import { notificationSound } from "$lib/utils/notification-sound";
	import { Capacitor, registerPlugin } from "@capacitor/core";
	import type { BackgroundGeolocationPlugin } from "@capacitor-community/background-geolocation";
	import type { Order, DriverProfile, EarningsSummary, DeliveryHistory, DispatchOffer } from "./_lib/types";
	import RiderHeroCard from "./_components/RiderHeroCard.svelte";
	import EarningsGrid from "./_components/EarningsGrid.svelte";
	import JobTypeSwitcher from "./_components/JobTypeSwitcher.svelte";
	import ActiveDeliveryTask from "./_components/ActiveDeliveryTask.svelte";
	import AvailableOrdersMarketplace from "./_components/AvailableOrdersMarketplace.svelte";
	import DeliveryHistoryCard from "./_components/DeliveryHistoryCard.svelte";
	import BackgroundLocationNotice from "./_components/BackgroundLocationNotice.svelte";
	import DispatchOfferModal from "./_components/DispatchOfferModal.svelte";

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
	let pendingOffer = $state<DispatchOffer | null>(null);
	let respondingOffer = $state(false);
	let chainedAlert = $state<{ count: number; orderId?: string; orderNumber?: string } | null>(null);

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
	let initialGpsLocked = $state(false);
	let lastGpsUpdateAt = $state(0); // epoch ms of last successful GPS push
	let hasWorkingZone = $state(false);
	// Set from each GPS heartbeat's response; shown as a non-blocking banner when the rider's
	// live GPS has drifted outside their admin-assigned zone/country boundary.
	let outsideAssignedZone = $state(false);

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
	let availableRidesCount = $state(0);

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
			const [activeRes, availRes] = await Promise.all([
				api.get<any>('/logistics/drivers/rides/active'),
				api.get<any[]>('/logistics/drivers/rides/available')
			]);
			if (activeRes.success && activeRes.data && activeRes.data.id) {
				activeRide = activeRes.data;
			} else {
				activeRide = null;
			}
			if (availRes.success && Array.isArray(availRes.data)) {
				availableRidesCount = availRes.data.length;
			} else {
				availableRidesCount = 0;
			}
		} catch {
			activeRide = null;
			availableRidesCount = 0;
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
				// Notify rider when new order is assigned (including chained 2nd/3rd orders via polling fallback)
				const newAssigned = activeOrders.filter(
					(o) => !prevActiveIds.has(o.id) && !['DELIVERED', 'CANCELLED'].includes(o.status)
				);
				if (newAssigned.length > 0 && silent) {
					notificationSound.playByType('new_order');
					if (prevActiveIds.size > 0) {
						chainedAlert = {
							count: newAssigned.length,
							orderId: newAssigned[0].id,
							orderNumber: newAssigned[0].order_number
						};
					}
					showDesktopNotification(
						prevActiveIds.size > 0
							? (i18n.isBangla ? 'আপনার রুটে নতুন স্টপ যুক্ত হয়েছে (+১)' : 'New Stop Added to Your Route (+1)')
							: t('new_delivery_order'),
						{ body: t('ui_new_order_s_assigned', { p0: newAssigned.length }), tag: 'rider-new-order' }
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
						t('new_nearby_order'),
						{ body: t('ui_order_s_nearby', { p0: availableOrders.length }), tag: 'rider-nearby-order' }
					);
				}
			}
		} catch (err) {
			console.error('Failed to load available orders:', err);
		}
	}

	async function fetchDispatchOffer() {
		if (!isOnline) {
			pendingOffer = null;
			return;
		}
		try {
			const res = await api.get<DispatchOffer | null>('/logistics/drivers/dispatch-offer');
			if (res.success && res.data && res.data.id) {
				if (!pendingOffer || pendingOffer.id !== res.data.id) {
					notificationSound.playByType('new_order');
				}
				pendingOffer = res.data;
			} else {
				pendingOffer = null;
			}
		} catch {
			// non-blocking offer poll
		}
	}

	async function respondToOffer(offerId: string, accept: boolean, reason = '') {
		if (respondingOffer) return;
		respondingOffer = true;
		try {
			const res = await api.post(`/logistics/drivers/dispatch-offer/${offerId}/respond`, {
				accept,
				...(reason ? { reason } : {})
			});
			if (res.success) {
				pendingOffer = null;
				if (accept) {
					toast.success(t('delivery_task_accepted'));
					await Promise.all([fetchRiderOrders(true), fetchAvailableOrders(), loadDriverProfile()]);
				} else {
					toast.info(t('ui_delivery_offer_declined'));
					await fetchDispatchOffer();
				}
			} else {
				toast.error(res.message || res.error || (t('ui_failed_to_respond_to_offer')));
				pendingOffer = null;
			}
		} catch (err: any) {
			toast.error(formatApiError(err, t('ui_offer_expired_or_failed')));
			pendingOffer = null;
		} finally {
			respondingOffer = false;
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

	// ─── Always-on duty (no manual on/off switch) ─────────────────────
	// The rider is online for as long as this app/site stays open — the
	// shared rider layout already marks them online once per session
	// (riderDuty.ensureOnline()). This page's own job is just to keep the
	// GPS heartbeat flowing, which is what keeps the backend from auto-
	// offlining them (see AutoOfflineStaleDrivers).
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

	/** Starts GPS tracking on mount. On native Android/iOS the very first
	 * time, Play policy requires showing a plain-language rationale before
	 * the OS background-location permission dialog appears. */
	function startTrackingWithNotice() {
		if (Capacitor.isNativePlatform() && !hasSeenBgLocationNotice()) {
			showBgLocationNotice = true;
			return;
		}
		startLocationTracking();
	}

	function acknowledgeBgLocationNotice() {
		markBgLocationNoticeSeen();
		showBgLocationNotice = false;
		startLocationTracking();
	}

	function declineBgLocationNotice() {
		// Treat a decline as "seen" too — the rationale was shown, we do not
		// nag on every attempt. Location tracking simply won't start.
		markBgLocationNoticeSeen();
		showBgLocationNotice = false;
	}

	async function requestToggleDuty() {
		const nextState = !isOnline;
		const ok = await riderDuty.toggle();
		if (ok) {
			if (nextState) {
				toast.success(t('ui_you_are_now_online'));
				startLocationTracking();
				await Promise.all([fetchAvailableOrders(), fetchRiderOrders(true)]);
			} else {
				toast.info(t('ui_you_are_now_offline'));
			}
		} else {
			toast.error(t('ui_failed_to_update_duty_status'));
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
					backgroundTitle: t('kazi_rider'),
					backgroundMessage: t('tracking_your_location_while_on_duty'),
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
		let lat = lastLat;
		let lng = lastLng;
		if (lat === 0 && lng === 0 && driverProfile?.base_lat && driverProfile?.base_lng) {
			lat = driverProfile.base_lat;
			lng = driverProfile.base_lng;
		}
		if (lat === 0 && lng === 0) return;
		try {
			const res = await api.post<{ inside_assigned_zone?: boolean; resolved_zone_id?: string }>(
				'/logistics/drivers/location',
				{
					latitude: lat,
					longitude: lng,
					country_id: driverProfile?.country_id || undefined,
					zone_id: driverProfile?.zone_id || undefined
				}
			);
			lastGpsUpdateAt = Date.now();
			if (res.success && res.data && typeof res.data.inside_assigned_zone === 'boolean') {
				outsideAssignedZone = !res.data.inside_assigned_zone;
			}
			// Resync rider duty state if was offline
			if (!isOnline) await riderDuty.load();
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
				toast.success(t('delivery_task_accepted'));
				selectedActiveOrderId = orderId;
				await Promise.all([fetchRiderOrders(true), fetchAvailableOrders(), loadDriverProfile()]);
			} else {
				toast.error(res.message || res.error || (t('failed_to_accept_order')));
				await fetchAvailableOrders();
			}
		} catch (err: any) {
			const msg = formatApiError(err, t('server_connection_error'));
			toast.error(msg);
			await fetchAvailableOrders();
		} finally {
			acceptingOrderId = null;
		}
	}

	async function submitHandoverVerification(orderId: string) {
		const pin = currentPin.trim();
		if (!pin || pin.length < 4) {
			toast.error(t('please_enter_a_valid_4digit_handover_pin'));
			return;
		}
		try {
			verifyingHandover = true;
			const res = await api.post('/logistics/orders/verify-handover', { order_id: orderId, pin });
			if (res.success) {
				toast.success(t('kitchen_handover_verified_head_to_customer_address'));
				currentPin = '';
				await fetchRiderOrders(true);
			} else {
				toast.error(res.message || res.error || (t('invalid_handover_pin_check_with_kitchen_staff')));
			}
		} catch (err: any) {
			const msg = formatApiError(err, t('verification_failed'));
			toast.error(msg);
		} finally {
			verifyingHandover = false;
		}
	}

	async function submitDeliveryVerification(orderId: string) {
		const isLeaveAtDoor = activeOrder?.dropoff_mode === 'leave_at_door';
		const otp = currentOtp.trim();
		if (!isLeaveAtDoor && (!otp || otp.length < 4)) {
			toast.error(t('please_enter_the_customer_4digit_otp'));
			return;
		}
		try {
			verifyingDelivery = true;
			const res = await api.post('/logistics/orders/verify-delivery', { order_id: orderId, otp: isLeaveAtDoor ? '' : otp });
			if (res.success) {
				toast.success(t('order_delivered_successfully'));
				currentOtp = '';
				selectedActiveOrderId = null;
				await Promise.all([fetchRiderOrders(true), loadEarnings(), loadDriverProfile()]);
				historyLoaded = false; // force history refresh after new delivery
				if (showHistory) await loadDeliveryHistory();
			} else {
				toast.error(res.message || res.error || (t('invalid_otp_check_with_customer')));
			}
		} catch (err: any) {
			const msg = formatApiError(err, t('delivery_confirmation_failed'));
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
					t('customer_notified_youre_on_the_way')
				);
				await fetchRiderOrders(true);
			} else {
				toast.error(
					res.message ||
						res.error ||
						(t('failed_to_update_status'))
				);
			}
		} catch (err: any) {
			const msg = formatApiError(
				err,
				t('server_connection_error')
			);
			toast.error(msg);
		} finally {
			settingOnTheWay = false;
		}
	}

	// ─── Lifecycle ───────────────────────────────────────────────────
	function handleLiveNotification(e: Event) {
		const notif = (e as CustomEvent<any>).detail;
		const nt = (notif?.type || notif?.notif_type || '').toLowerCase();
		notificationSound.playByType(nt === 'order_chained' || nt === 'driver_repositioned' ? 'new_order' : nt);

		if (nt === 'order_chained') {
			chainedAlert = {
				count: 1,
				orderId: notif?.data?.entity_id || undefined,
				orderNumber: notif?.data?.ref || undefined
			};
		}
		if (nt === 'driver_repositioned') {
			void loadDriverProfile();
			const lbl = notif?.data?.assigned_label || (i18n.isBangla ? 'নতুন স্ট্যান্ডবাই পিন' : 'new standby pin');
			toast.info(
				i18n.isBangla
					? `ডিসপ্যাচ আপনার স্ট্যান্ডবাই লোকেশন সেট করেছে: ${lbl}`
					: `Dispatch pinned your standby location: ${lbl}`
			);
		}

		fetchRiderOrders(true);
		loadParcelCounts();
		if (isOnline) {
			fetchAvailableOrders();
			fetchDispatchOffer();
		}

		if ((nt === 'parcel_assigned' || nt === 'new_dispatch_job') && activeInProgressOrders.length === 0) {
			jobTab = 'parcel';
		}
	}

	let standbyRoute = $derived.by(() => {
		const aLat = driverProfile?.assigned_lat;
		const aLng = driverProfile?.assigned_lng;
		if (typeof aLat !== 'number' || typeof aLng !== 'number' || (aLat === 0 && aLng === 0)) {
			return null;
		}
		const markers: MapMarker[] = [
			{
				id: 'standby-pin',
				lat: aLat,
				lng: aLng,
				kind: 'pin',
				color: '#6366F1',
				ringColor: '#ffffff',
				pulse: true,
				badgeText: 'PIN',
				tooltip: driverProfile?.assigned_label || (i18n.isBangla ? 'অ্যাডমিন পিন লোকেশন' : 'Admin Standby Pin')
			}
		];
		const legs: MapRouteLeg[] = [];
		if (lastLat !== 0 || lastLng !== 0) {
			markers.unshift({
				id: 'rider-standby-gps',
				lat: lastLat,
				lng: lastLng,
				kind: 'rider',
				color: '#00EB79',
				ringColor: '#ffffff',
				tooltip: i18n.isBangla ? 'আপনার লাইভ অবস্থান' : 'Your Live GPS'
			});
			legs.push({
				id: 'standby-leg',
				points: [[lastLat, lastLng], [aLat, aLng]],
				color: '#6366F1',
				label: driverProfile?.assigned_label || 'Standby Pin',
				animated: true
			});
		}
		return {
			lat: aLat,
			lng: aLng,
			label: driverProfile?.assigned_label || (i18n.isBangla ? 'স্ট্যান্ডবাই পিন' : 'Standby Location'),
			markers,
			legs
		};
	});

	onMount(async () => {
		window.addEventListener('kazi:new-notification', handleLiveNotification);
		await loadDriverProfile();
		await riderDuty.ensureOnline();
		await Promise.all([fetchRiderOrders(), loadEarnings(), loadParcelCounts(), loadWorkingZone(), loadActiveRide()]);
		startTrackingWithNotice();
		fetchAvailableOrders();
		fetchDispatchOffer();
		pollInterval = setInterval(() => {
			fetchRiderOrders(true);
			loadParcelCounts();
			loadActiveRide();
			if (isOnline) {
				fetchAvailableOrders();
				fetchDispatchOffer();
			}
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

	{#if chainedAlert}
		<div
			role="alert"
			class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 p-3.5 rounded-2xl border-2 border-indigo-400 dark:border-indigo-500 bg-indigo-50 dark:bg-indigo-950/70 text-indigo-950 dark:text-indigo-100 shadow-md"
		>
			<div class="flex items-center gap-3 min-w-0">
				<span class="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl bg-indigo-600 text-white animate-pulse">
					<Route class="w-4 h-4" />
				</span>
				<div class="min-w-0">
					<p class="text-xs sm:text-sm font-extrabold">
						{i18n.isBangla
							? `আপনার রুটে নতুন স্টপ যুক্ত হয়েছে (+${chainedAlert.count})`
							: `New Stop Added to Your Route (+${chainedAlert.count})`}
					</p>
					<p class="text-[11px] text-indigo-700 dark:text-indigo-300 truncate">
						{#if chainedAlert.orderNumber}
							{i18n.isBangla
								? `অর্ডার #${chainedAlert.orderNumber} আপনার সক্রিয় ডেলিভারি রুটে চেইন করা হয়েছে।`
								: `Order #${chainedAlert.orderNumber} has been chained onto your active route.`}
						{:else}
							{i18n.isBangla
								? 'আপডেটেড মাল্টি-স্টপ পাথ দেখতে ম্যাপ চেক করুন।'
								: 'Check your live route map for the updated multi-stop path.'}
						{/if}
					</p>
				</div>
			</div>
			<div class="flex items-center gap-2 shrink-0">
				{#if chainedAlert.orderId}
					<button
						type="button"
						onclick={() => {
							if (chainedAlert?.orderId) selectedActiveOrderId = chainedAlert.orderId;
							jobTab = 'food';
							chainedAlert = null;
						}}
						class="px-3 py-1.5 rounded-xl bg-indigo-600 hover:bg-indigo-700 text-white text-xs font-bold cursor-pointer transition-colors"
					>
						{i18n.isBangla ? 'নতুন স্টপ দেখুন →' : 'View Stop →'}
					</button>
				{/if}
				<button
					type="button"
					onclick={() => (chainedAlert = null)}
					class="p-1.5 rounded-lg hover:bg-indigo-200/60 dark:hover:bg-indigo-900/60 text-indigo-700 dark:text-indigo-300 cursor-pointer"
					aria-label="Dismiss"
				>
					<X class="w-4 h-4" />
				</button>
			</div>
		</div>
	{/if}

	{#if isOnline && outsideAssignedZone}
		<div class="flex items-start gap-2.5 p-3 rounded-xl border border-amber-300 bg-amber-50 text-amber-900">
			<MapPinOff class="w-4 h-4 shrink-0 mt-0.5" />
			<p class="text-xs font-semibold leading-snug">
				{t('rider_outside_zone_warning')}
			</p>
		</div>
	{/if}

	<BackgroundLocationNotice
		open={showBgLocationNotice}
		onAccept={acknowledgeBgLocationNotice}
		onDecline={declineBgLocationNotice}
	/>

	<DispatchOfferModal
		offer={pendingOffer}
		responding={respondingOffer}
		onRespond={respondToOffer}
	/>

	{#if earnings || isOnline}
		<EarningsGrid {driverProfile} bind:earnings />
	{/if}

	<JobTypeSwitcher {activeInProgressOrders} {availableOrders} bind:jobTab {parcelCounts} {activeRide} {availableRidesCount} />

	{#if activeRide && jobTab !== 'parcel'}
		<div class="p-4 rounded-2xl bg-indigo-50 border border-indigo-200 flex items-center justify-between gap-3 shadow-xs">
			<div class="flex items-center gap-3">
				<span class="w-3 h-3 rounded-full bg-indigo-500 animate-ping shrink-0"></span>
				<div>
					<p class="text-xs font-black text-indigo-950">
						{t('active_passenger_ride_in_progress')}
					</p>
					<p class="text-[11px] text-indigo-700">
						{activeRide.pickup_address || (t('otype_pickup'))} → {activeRide.dropoff_address || (t('destination'))}
					</p>
				</div>
			</div>
			<a
				href="/rider/rides"
				class="px-3.5 py-1.5 rounded-xl bg-indigo-600 hover:bg-indigo-700 text-white text-xs font-black shrink-0 transition-colors"
			>
				{t('manage_ride')} &rarr;
			</a>
		</div>
	{/if}

	{#if jobTab === 'parcel'}
		<ParcelDispatchPanel {isOnline} onCountChange={(c) => (parcelCounts = c)} />
	{:else}
		<ActiveDeliveryTask {activeInProgressOrders} {activeOrder} bind:currentOtp bind:currentPin {isOnline} {loading} bind:selectedActiveOrderId {settingOnTheWay} {submitDeliveryVerification} {submitHandoverVerification} {submitOnTheWay} {verifyingDelivery} {verifyingHandover} {lastLat} {lastLng} onOrderUpdated={() => fetchRiderOrders(true)} />

		{#if activeInProgressOrders.length === 0 && standbyRoute}
			<div class="rounded-3xl border border-indigo-200 dark:border-indigo-800/70 bg-card overflow-hidden shadow-xs">
				<div class="flex items-center justify-between gap-2 px-4 py-2.5 border-b border-border/70 bg-indigo-50/70 dark:bg-indigo-950/40">
					<div class="flex items-center gap-2 text-xs font-extrabold text-indigo-950 dark:text-indigo-100">
						<Navigation class="w-3.5 h-3.5 text-indigo-600 dark:text-indigo-400" />
						<span>
							{i18n.isBangla ? 'অ্যাডমিন স্ট্যান্ডবাই পিন:' : 'Admin Standby Pin:'} {standbyRoute.label}
						</span>
					</div>
					<a
						href={`https://www.google.com/maps/dir/?api=1&destination=${standbyRoute.lat},${standbyRoute.lng}`}
						target="_blank"
						rel="noopener noreferrer"
						class="text-[11px] font-bold text-indigo-600 dark:text-indigo-400 hover:underline shrink-0"
					>
						{i18n.isBangla ? 'নেভিগেট →' : 'Navigate →'}
					</a>
				</div>
				<div class="p-2">
					<LeafletMap
						markers={standbyRoute.markers}
						routeLegs={standbyRoute.legs}
						animatedRoute={true}
						live={true}
						height="h-52 sm:h-60"
						fitBounds={true}
					/>
				</div>
			</div>
		{/if}

		<AvailableOrdersMarketplace {acceptOrder} {acceptingOrderId} {availableOrders} {earnings} bind:expandedNearbyId {filteredAvailableOrders} {isOnline} bind:jobTab {loading} {nearbyCodCount} bind:nearbyFilterType bind:nearbySearchQuery {nearbyShortCount} {parcelCounts} />
	{/if}

	<div class="grid grid-cols-2 sm:grid-cols-5 gap-3">
		<a href="/rider/earnings" class="flex flex-col items-center gap-2 p-4 rounded-2xl bg-background border border-border shadow-xs hover:bg-muted hover:border-border transition-all group">
			<div class="w-9 h-9 rounded-xl bg-emerald-50 text-emerald-600 group-hover:bg-emerald-100 flex items-center justify-center transition-colors">
				<svg class="w-[18px] h-[18px]" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 12V7H5a2 2 0 0 1 0-4h14v4"/><path d="M3 5v14a2 2 0 0 0 2 2h16v-5"/><path d="M18 12a2 2 0 0 0 0 4h4v-4Z"/></svg>
			</div>
			<span class="text-[11px] font-bold text-foreground text-center">{t('earnings')}</span>
		</a>
		<a href="/rider/history" class="flex flex-col items-center gap-2 p-4 rounded-2xl bg-background border border-border shadow-xs hover:bg-muted hover:border-border transition-all group">
			<div class="w-9 h-9 rounded-xl bg-violet-50 text-primary group-hover:bg-violet-100 flex items-center justify-center transition-colors">
				<svg class="w-[18px] h-[18px]" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3 12a9 9 0 1 0 9-9 9.75 9.75 0 0 0-6.74 2.74L3 8"/><path d="M3 3v5h5"/><path d="M12 7v5l4 2"/></svg>
			</div>
			<span class="text-[11px] font-bold text-foreground text-center">{t('history')}</span>
		</a>
		<a href="/rider/shifts" class="flex flex-col items-center gap-2 p-4 rounded-2xl bg-background border border-border shadow-xs hover:bg-muted hover:border-border transition-all group">
			<div class="w-9 h-9 rounded-xl bg-amber-50 text-amber-600 group-hover:bg-amber-100 flex items-center justify-center transition-colors">
				<svg class="w-[18px] h-[18px]" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect width="18" height="18" x="3" y="4" rx="2" ry="2"/><line x1="16" x2="16" y1="2" y2="6"/><line x1="8" x2="8" y1="2" y2="6"/><line x1="3" x2="21" y1="10" y2="10"/></svg>
			</div>
			<span class="text-[11px] font-bold text-foreground text-center">{t('shifts')}</span>
		</a>
		<a href="/rider/working-zone"
			class="flex flex-col items-center gap-2 p-4 rounded-2xl border shadow-xs transition-all group
				{hasWorkingZone
					? 'bg-emerald-50 border-emerald-200/80 hover:bg-emerald-100/60 hover:border-emerald-300'
					: 'bg-background border-border hover:bg-muted hover:border-border'}"
		>
			<div class="w-9 h-9 rounded-xl flex items-center justify-center transition-colors
				{hasWorkingZone ? 'bg-emerald-100 text-emerald-600 group-hover:bg-emerald-200' : 'bg-muted text-muted-foreground group-hover:bg-slate-200'}">
				<svg class="w-[18px] h-[18px]" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><circle cx="12" cy="12" r="3"/><line x1="12" x2="12" y1="2" y2="5"/><line x1="12" x2="12" y1="19" y2="22"/><line x1="2" x2="5" y1="12" y2="12"/><line x1="19" x2="22" y1="12" y2="12"/></svg>
			</div>
			<span class="text-[11px] font-bold text-center {hasWorkingZone ? 'text-emerald-800' : 'text-foreground'}">
				{i18n.isBangla ? 'কর্ম এলাকা' : 'Working Zone'}
			</span>
		</a>
		<a href="/rider/profile" class="flex flex-col items-center gap-2 p-4 rounded-2xl bg-background border border-border shadow-xs hover:bg-muted hover:border-border transition-all group">
			<div class="w-9 h-9 rounded-xl bg-muted text-muted-foreground group-hover:bg-slate-200 flex items-center justify-center transition-colors">
				<svg class="w-[18px] h-[18px]" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="8" r="5"/><path d="M20 21a8 8 0 1 0-16 0"/></svg>
			</div>
			<span class="text-[11px] font-bold text-foreground text-center">{t('profile')}</span>
		</a>
	</div>
</div>
