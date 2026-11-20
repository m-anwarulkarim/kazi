<script lang="ts">
	import { onMount, onDestroy } from "svelte";
	import { api } from "$lib/api";
	import { normalizeStatus } from "$lib/utils";
	import { t, i18n } from "$lib/i18n/index.svelte.js";
	import ParcelDispatchPanel from "$lib/components/rider/parcel-dispatch-panel.svelte";
	import { toast } from "svelte-sonner";
	import { Check } from "lucide-svelte";
	import type { Order, DriverProfile, EarningsSummary, DeliveryHistory } from "./_lib/types";
	import RiderHeroCard from "./_components/RiderHeroCard.svelte";
	import EarningsGrid from "./_components/EarningsGrid.svelte";
	import JobTypeSwitcher from "./_components/JobTypeSwitcher.svelte";
	import ActiveDeliveryTask from "./_components/ActiveDeliveryTask.svelte";
	import AvailableOrdersMarketplace from "./_components/AvailableOrdersMarketplace.svelte";
	import DeliveryHistoryCard from "./_components/DeliveryHistoryCard.svelte";

	// ─── State ───────────────────────────────────────────────────────
	let driverProfile = $state<DriverProfile | null>(null);
	let isOnline = $state(false);
	let togglingDuty = $state(false);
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

	let lastLat = $state(0);
	let lastLng = $state(0);
	let initialGpsLocked = false;

	let currentPin = $state('');
	let currentOtp = $state('');
	let verifyingHandover = $state(false);
	let verifyingDelivery = $state(false);

	let jobTab = $state<'food' | 'parcel'>('food');
	let parcelCounts = $state({ active: 0, available: 0 });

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
		try {
			const res = await api.get<DriverProfile>('/logistics/drivers/profile');
			if (res.success && res.data) {
				driverProfile = res.data;
				isOnline = res.data.status === 'online' || res.data.status === 'busy';
			}
		} catch {
			console.warn('Failed to load driver profile');
		}
	}

	async function loadEarnings() {
		try {
			const res = await api.get<EarningsSummary>('/logistics/drivers/earnings');
			if (res.success && res.data) earnings = res.data;
		} catch {
			console.warn('Failed to load earnings');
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

	// Rider's own active/assigned orders
	async function fetchRiderOrders(silent = false) {
		if (!silent) loading = true;
		try {
			const res = await api.get<Order[]>('/logistics/drivers/orders');
			if (res.success && Array.isArray(res.data)) {
				activeOrders = res.data.map((o) => ({
					...o,
					status: normalizeStatus(o.status),
					grand_total: o.grand_total ?? o.total_amount ?? 0,
					delivery_address: o.delivery_address ?? ''
				}));
			}
		} catch {
			console.warn('Failed to load rider orders');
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
				availableOrders = res.data.map((o) => ({
					...o,
					status: normalizeStatus(o.status),
					grand_total: o.grand_total ?? o.total_amount ?? 0,
					delivery_address: o.delivery_address ?? ''
				}));
			}
		} catch {
			console.warn('Failed to load available orders');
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
		} catch {
			console.warn('Failed to load delivery history');
		} finally {
			loadingHistory = false;
		}
	}

	// ─── Duty toggle ─────────────────────────────────────────────────
	async function toggleDuty() {
		try {
			togglingDuty = true;
			const nextState = !isOnline;
			const res = await api.post('/logistics/drivers/duty', { is_online: nextState });
			if (res.success) {
				isOnline = nextState;
				if (typeof window !== 'undefined') {
					window.dispatchEvent(
						new CustomEvent('rider-duty-changed', { detail: { isOnline: nextState } })
					);
				}
				if (nextState) {
					toast.success(i18n.isBangla ? 'আপনি এখন অনলাইন — নতুন অর্ডার পাবেন' : 'You are now online — receiving new orders');
					startLocationTracking();
					fetchAvailableOrders();
				} else {
					toast.info(i18n.isBangla ? 'আপনি এখন অফলাইন' : 'You are now offline');
					stopLocationTracking();
					availableOrders = [];
				}
			} else {
				toast.error(res.message || res.error || (i18n.isBangla ? 'ডিউটি স্ট্যাটাস পরিবর্তন ব্যর্থ' : 'Failed to change duty status'));
			}
		} catch {
			toast.error(i18n.isBangla ? 'ডিউটি স্ট্যাটাস পরিবর্তন ব্যর্থ' : 'Failed to change duty status');
		} finally {
			togglingDuty = false;
		}
	}

	// ─── GPS tracking ────────────────────────────────────────────────
	function startLocationTracking() {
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
		if (geoWatchId !== null) {
			navigator.geolocation.clearWatch(geoWatchId);
			geoWatchId = null;
		}
		if (locationInterval) {
			clearInterval(locationInterval);
			locationInterval = null;
		}
	}

	async function sendLocation() {
		if (lastLat === 0 && lastLng === 0) return;
		try {
			await api.post('/logistics/drivers/location', { latitude: lastLat, longitude: lastLng });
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
		} catch {
			toast.error(i18n.isBangla ? 'সার্ভারে যোগাযোগ করতে সমস্যা হয়েছে' : 'Server connection error');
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
		} catch {
			toast.error(i18n.isBangla ? 'ভেরিফিকেশন সম্পন্ন করা সম্ভব হয়নি' : 'Verification failed');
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
		} catch {
			toast.error(i18n.isBangla ? 'ডেলিভারি কনফার্মেশন ব্যর্থ হয়েছে' : 'Delivery confirmation failed');
		} finally {
			verifyingDelivery = false;
		}
	}

	// ─── Lifecycle ───────────────────────────────────────────────────
	function playChime() {
		try {
			const ctx = new (window.AudioContext || (window as any).webkitAudioContext)();
			const osc = ctx.createOscillator();
			const gain = ctx.createGain();
			osc.connect(gain);
			gain.connect(ctx.destination);
			osc.frequency.setValueAtTime(587.33, ctx.currentTime); // D5
			osc.frequency.setValueAtTime(880, ctx.currentTime + 0.1); // A5
			gain.gain.setValueAtTime(0.2, ctx.currentTime);
			gain.gain.exponentialRampToValueAtTime(0.001, ctx.currentTime + 0.4);
			osc.start();
			osc.stop(ctx.currentTime + 0.4);
		} catch {
			// user gesture policy
		}
	}

	function handleLiveNotification(e: Event) {
		const notif = (e as CustomEvent<any>).detail;
		playChime();
		fetchRiderOrders(true);
		loadParcelCounts();
		if (isOnline) fetchAvailableOrders();

		const t = (notif?.type || notif?.notif_type || '').toLowerCase();
		if ((t === 'parcel_assigned' || t === 'new_dispatch_job') && activeInProgressOrders.length === 0) {
			jobTab = 'parcel';
		}
	}

	function handleExternalDutyChange(e: Event) {
		const detail = (e as CustomEvent<{ isOnline: boolean }>).detail;
		if (!detail || typeof detail.isOnline !== 'boolean') return;
		if (detail.isOnline === isOnline) return;
		isOnline = detail.isOnline;
		if (isOnline) {
			startLocationTracking();
			fetchAvailableOrders();
		} else {
			stopLocationTracking();
			availableOrders = [];
		}
	}

	onMount(async () => {
		window.addEventListener('rider-duty-changed', handleExternalDutyChange);
		window.addEventListener('kazi:new-notification', handleLiveNotification);
		await loadDriverProfile();
		await Promise.all([fetchRiderOrders(), loadEarnings(), loadParcelCounts()]);
		if (isOnline) {
			startLocationTracking();
			fetchAvailableOrders();
		}
		pollInterval = setInterval(() => {
			fetchRiderOrders(true);
			loadParcelCounts();
			if (isOnline) fetchAvailableOrders();
		}, 6000);
	});

	onDestroy(() => {
		if (typeof window !== 'undefined') {
			window.removeEventListener('rider-duty-changed', handleExternalDutyChange);
			window.removeEventListener('kazi:new-notification', handleLiveNotification);
		}
		if (pollInterval) clearInterval(pollInterval);
		stopLocationTracking();
	});
</script>

<div class="space-y-6 max-w-5xl">
	<RiderHeroCard {driverProfile} {isOnline} {loading} {toggleDuty} {togglingDuty} />

	<EarningsGrid {driverProfile} bind:earnings />

	<JobTypeSwitcher {activeInProgressOrders} {availableOrders} bind:jobTab {parcelCounts} />

	{#if jobTab === 'parcel'}
		<ParcelDispatchPanel {isOnline} onCountChange={(c) => (parcelCounts = c)} />
	{:else}
	<ActiveDeliveryTask {activeInProgressOrders} {activeOrder} bind:currentOtp bind:currentPin {isOnline} {loading} bind:selectedActiveOrderId {submitDeliveryVerification} {submitHandoverVerification} {verifyingDelivery} {verifyingHandover} />

	<AvailableOrdersMarketplace {acceptOrder} {acceptingOrderId} {availableOrders} {earnings} bind:expandedNearbyId {filteredAvailableOrders} {isOnline} bind:jobTab {loading} {nearbyCodCount} bind:nearbyFilterType bind:nearbySearchQuery {nearbyShortCount} {parcelCounts} />
	{/if}

	<DeliveryHistoryCard {deliveryHistory} {historyLoaded} {loadDeliveryHistory} {loading} {loadingHistory} bind:showHistory />
</div>
