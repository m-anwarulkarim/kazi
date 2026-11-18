<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { api } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { normalizeStatus } from '$lib/utils';
	import { t, i18n, formatNumber, formatPrice } from '$lib/i18n/index.svelte.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import ParcelDispatchPanel from '$lib/components/rider/parcel-dispatch-panel.svelte';
	import { toast } from 'svelte-sonner';
	import {
		Bike,
		MapPin,
		KeyRound,
		ShieldCheck,
		CheckCircle2,
		RotateCw,
		UtensilsCrossed,
		ArrowRight,
		Package,
		Check,
		Star,
		Power,
		Wallet,
		Clock,
		History,
		ChevronDown,
		Trophy,
		TrendingUp
	} from 'lucide-svelte';

	interface OrderItem {
		id: string;
		item_name?: string;
		product_name?: string;
		quantity: number;
		unit_price: number;
		total_price: number;
	}

	interface Order {
		id: string;
		order_number: string;
		customer_id?: string;
		restaurant_id?: string;
		merchant_id?: string;
		merchant?: {
			id?: string;
			business_name?: string;
			address?: string;
		};
		rider_id?: string;
		status: string;
		items_total?: number;
		grand_total: number;
		total_amount?: number;
		payment_method: string;
		payment_status?: string;
		handover_pin?: string;
		delivery_otp?: string;
		metadata?: {
			handover_pin?: string;
			delivery_otp?: string;
		};
		delivery_address: string;
		delivery_note?: string;
		delivery_notes?: string;
		created_at: string;
		items?: OrderItem[];
		distance_km?: number;
	}

	interface DriverProfile {
		id: string;
		status: string;
		rating_avg: number;
		total_deliveries: number;
		total_earnings: number;
		vehicle_type?: string;
		name?: string;
	}

	interface EarningsSummary {
		today_earnings: number;
		today_deliveries: number;
		today_tips: number;
		week_earnings: number;
		week_deliveries: number;
	}

	interface DeliveryHistory {
		id: string;
		order_number: string;
		delivery_address: string;
		grand_total: number;
		total_amount?: number;
		created_at: string;
		delivered_at?: string;
		status: string;
		tip_amount?: number;
	}

	// ─── State ───────────────────────────────────────────────────────
	let driverProfile = $state<DriverProfile | null>(null);
	let isOnline = $state(false);
	let togglingDuty = $state(false);
	let earnings = $state<EarningsSummary | null>(null);

	let activeOrders = $state<Order[]>([]);       // rider's assigned/in-progress orders
	let availableOrders = $state<Order[]>([]);    // marketplace — nearby unassigned
	let deliveryHistory = $state<DeliveryHistory[]>([]);

	let loading = $state(true);
	let refreshing = $state(false);
	let loadingHistory = $state(false);
	let showHistory = $state(false);
	let historyLoaded = $state(false);

	let pollInterval: ReturnType<typeof setInterval> | null = null;
	let geoWatchId: number | null = null;
	let locationInterval: ReturnType<typeof setInterval> | null = null;

	let lastLat = $state(0);
	let lastLng = $state(0);

	let currentPin = $state('');
	let currentOtp = $state('');
	let verifyingHandover = $state(false);
	let verifyingDelivery = $state(false);

	let jobTab = $state<'food' | 'parcel'>('food');
	let parcelCounts = $state({ active: 0, available: 0 });

	// ─── Derived ─────────────────────────────────────────────────────
	let activeOrder = $derived(
		activeOrders.find((o) =>
			['PREPARING', 'RIDER_ASSIGNED', 'PICKED_UP', 'READY_FOR_PICKUP'].includes(o.status)
		) ?? null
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
			const lat = lastLat || 23.7461;
			const lng = lastLng || 90.3742;
			const res = await api.get<Order[]>(
				`/logistics/drivers/available-orders?lat=${lat}&lng=${lng}&radius_km=10`
			);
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
		try {
			const res = await api.post(`/logistics/drivers/orders/${orderId}/accept`, {});
			if (res.success) {
				toast.success(i18n.isBangla ? 'ডেলিভারি টাস্ক সফলভাবে গ্রহণ করা হয়েছে!' : 'Delivery task accepted!');
				await Promise.all([fetchRiderOrders(true), fetchAvailableOrders()]);
			} else {
				toast.error(res.error || (i18n.isBangla ? 'অর্ডার গ্রহণ ব্যর্থ হয়েছে' : 'Failed to accept order'));
			}
		} catch {
			toast.error(i18n.isBangla ? 'সার্ভারে যোগাযোগ করতে সমস্যা হয়েছে' : 'Server connection error');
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
				toast.error(res.error || (i18n.isBangla ? 'ভুল হ্যান্ডওভার পিন! কিচেন কর্মীদের পিন চেক করুন' : 'Invalid handover PIN! Check with kitchen staff'));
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
				await Promise.all([fetchRiderOrders(true), loadEarnings()]);
				historyLoaded = false; // force history refresh after new delivery
			} else {
				toast.error(res.error || (i18n.isBangla ? 'ভুল ওটিপি কোড! গ্রাহকের স্ক্রিন থেকে ওটিপি চেক করুন' : 'Invalid OTP! Check with customer'));
			}
		} catch {
			toast.error(i18n.isBangla ? 'ডেলিভারি কনফার্মেশন ব্যর্থ হয়েছে' : 'Delivery confirmation failed');
		} finally {
			verifyingDelivery = false;
		}
	}

	// ─── Lifecycle ───────────────────────────────────────────────────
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
		await loadDriverProfile();
		await Promise.all([fetchRiderOrders(), loadEarnings()]);
		if (isOnline) {
			startLocationTracking();
			fetchAvailableOrders();
		}
		pollInterval = setInterval(() => {
			fetchRiderOrders(true);
			if (isOnline) fetchAvailableOrders();
		}, 5000);
	});

	onDestroy(() => {
		if (typeof window !== 'undefined') {
			window.removeEventListener('rider-duty-changed', handleExternalDutyChange);
		}
		if (pollInterval) clearInterval(pollInterval);
		stopLocationTracking();
	});
</script>

<div class="space-y-6 max-w-5xl">
	<!-- ═══════════════════════════════════════════════════════════════ -->
	<!-- 1. RIDER HERO CARD — profile + online/offline toggle           -->
	<!-- ═══════════════════════════════════════════════════════════════ -->
	<div class="rounded-2xl border overflow-hidden {isOnline ? 'border-emerald-200 bg-emerald-50/40' : 'border-slate-200/80 bg-white'} shadow-xs transition-all">
		<div class="p-5 flex flex-col sm:flex-row sm:items-center justify-between gap-4">
			<!-- Profile info -->
			<div class="flex items-center gap-4">
				<div class="w-14 h-14 rounded-2xl {isOnline ? 'bg-emerald-500' : 'bg-slate-200'} flex items-center justify-center shrink-0 transition-colors shadow-sm">
					<Bike class="w-7 h-7 {isOnline ? 'text-white' : 'text-slate-500'}" />
				</div>
				<div>
					<div class="flex items-center gap-2">
						<h1 class="text-sm font-black text-slate-900">{auth.user?.full_name || driverProfile?.name || t('rider_dashboard')}</h1>
						{#if (driverProfile?.rating_avg ?? 0) >= 4.8}
							<span class="text-[10px] font-bold bg-amber-100 text-amber-700 border border-amber-200 px-1.5 py-0.5 rounded-full inline-flex items-center gap-0.5">
								<Trophy class="w-2.5 h-2.5" /> {t('top_rider')}
							</span>
						{/if}
					</div>
					<div class="flex items-center gap-2 mt-0.5 flex-wrap">
						{#if driverProfile?.vehicle_type}
							<span class="text-[11px] text-slate-500 capitalize">{driverProfile.vehicle_type}</span>
							<span class="text-slate-300">·</span>
						{/if}
						<span class="text-[11px] text-slate-500">{t('total_completed_deliveries', { count: formatNumber(driverProfile?.total_deliveries ?? 0) })}</span>
						{#if driverProfile?.rating_avg}
							<span class="text-slate-300">·</span>
							<span class="text-[11px] text-amber-600 font-bold flex items-center gap-0.5">
								<Star class="w-2.5 h-2.5 fill-amber-500 text-amber-500" />
								{formatNumber(driverProfile.rating_avg.toFixed(1))} {t('rating')}
							</span>
						{/if}
					</div>
					<div class="mt-1.5">
						<span class="text-[11px] font-semibold {isOnline ? 'text-emerald-700' : 'text-slate-400'}">
							{isOnline ? t('online_gps_active') : t('offline_requests_paused')}
						</span>
					</div>
				</div>
			</div>

			<!-- Toggle -->
			<div class="flex items-center gap-3 sm:flex-shrink-0">
				<div class="text-right hidden sm:block">
					<div class="text-xs font-bold {isOnline ? 'text-emerald-700' : 'text-slate-500'}">
						{isOnline ? t('orders_active') : t('orders_stopped')}
					</div>
					<div class="text-[11px] text-slate-400">{isOnline ? t('duty_online_msg') : t('duty_offline_msg')}</div>
				</div>
				<button
					type="button"
					onclick={toggleDuty}
					disabled={togglingDuty}
					class="flex items-center gap-2 px-4 py-2.5 rounded-xl font-bold text-sm transition-all shadow-sm cursor-pointer disabled:opacity-60 {isOnline
						? 'bg-emerald-500 hover:bg-emerald-600 text-white'
						: 'bg-slate-200 hover:bg-slate-300 text-slate-700'}"
				>
					<Power class="w-4 h-4" />
					{togglingDuty ? t('loading') : isOnline ? t('online') : t('offline')}
				</button>
			</div>
		</div>
	</div>

	<!-- ═══════════════════════════════════════════════════════════════ -->
	<!-- 2. EARNINGS & STATS GRID                                        -->
	<!-- ═══════════════════════════════════════════════════════════════ -->
	<div class="grid grid-cols-2 sm:grid-cols-4 gap-4">
		<!-- Today earnings -->
		<div class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-xs">
			<div class="flex items-center justify-between mb-2">
				<span class="text-[11px] font-bold text-slate-400 uppercase tracking-wider">{t('today_revenue')}</span>
				<div class="w-7 h-7 rounded-lg bg-emerald-50 text-emerald-600 flex items-center justify-center">
					<Wallet class="w-3.5 h-3.5" />
				</div>
			</div>
			<div class="text-2xl font-black text-slate-900 font-mono">{formatPrice(earnings ? Math.round(earnings.today_earnings / 100) : 0)}</div>
			<div class="text-[11px] font-medium text-emerald-600 mt-1 flex items-center gap-1">
				<CheckCircle2 class="w-3 h-3" />
				<span>{t('completed_orders_count', { count: formatNumber(earnings?.today_deliveries ?? 0) })}</span>
			</div>
		</div>

		<!-- Tips -->
		<div class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-xs">
			<div class="flex items-center justify-between mb-2">
				<span class="text-[11px] font-bold text-slate-400 uppercase tracking-wider">{t('today_tips')}</span>
				<div class="w-7 h-7 rounded-lg bg-violet-50 text-[#5B4DFF] flex items-center justify-center">
					<TrendingUp class="w-3.5 h-3.5" />
				</div>
			</div>
			<div class="text-2xl font-black text-[#5B4DFF] font-mono">{formatPrice(earnings ? Math.round(earnings.today_tips / 100) : 0)}</div>
			<div class="text-[11px] text-slate-500 mt-1">{t('tips_100_percent')}</div>
		</div>

		<!-- This week -->
		<div class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-xs">
			<div class="flex items-center justify-between mb-2">
				<span class="text-[11px] font-bold text-slate-400 uppercase tracking-wider">{t('this_week')}</span>
				<div class="w-7 h-7 rounded-lg bg-amber-50 text-amber-600 flex items-center justify-center">
					<Clock class="w-3.5 h-3.5" />
				</div>
			</div>
			<div class="text-2xl font-black text-amber-600 font-mono">{formatPrice(earnings ? Math.round(earnings.week_earnings / 100) : 0)}</div>
			<div class="text-[11px] text-slate-500 mt-1">{t('weekly_trips_count', { count: formatNumber(earnings?.week_deliveries ?? 0) })}</div>
		</div>

		<!-- Rating + total -->
		<div class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-xs">
			<div class="flex items-center justify-between mb-2">
				<span class="text-[11px] font-bold text-slate-400 uppercase tracking-wider">{t('service_rating')}</span>
				<div class="w-7 h-7 rounded-lg bg-amber-50 text-amber-500 flex items-center justify-center">
					<Star class="w-3.5 h-3.5 fill-amber-400" />
				</div>
			</div>
			<div class="text-2xl font-black text-amber-500 font-mono flex items-center gap-1">
				{formatNumber(driverProfile?.rating_avg?.toFixed(1) ?? '0.0')}
				<Star class="w-4 h-4 fill-amber-400 text-amber-400" />
			</div>
			<div class="text-[11px] text-slate-500 mt-1">
				{(driverProfile?.rating_avg ?? 0) >= 4.8 ? t('top_performer') : `${t('total')}: ${formatNumber(driverProfile?.total_deliveries ?? 0)}`}
			</div>
		</div>
	</div>

	<!-- ═══════════════════════════════════════════════════════════════ -->
	<!-- 2.5 JOB TYPE SWITCHER (Food Delivery vs Parcel / Express Pickup) -->
	<!-- ═══════════════════════════════════════════════════════════════ -->
	<div class="flex items-center gap-2 flex-wrap">
		<button
			type="button"
			onclick={() => (jobTab = 'food')}
			class="px-4 py-2.5 rounded-2xl text-xs font-black flex items-center gap-2 transition-all cursor-pointer {jobTab === 'food'
				? 'bg-[#5B4DFF] text-white shadow-sm'
				: 'bg-white text-slate-700 border border-slate-200/80 hover:bg-slate-50'}"
		>
			<UtensilsCrossed class="w-4 h-4" />
			<span>{i18n.isBangla ? 'ফুড ও স্টোর অর্ডার' : 'Food & Store Orders'} ({formatNumber(availableOrders.length + (activeOrder ? 1 : 0))})</span>
		</button>
		<button
			type="button"
			onclick={() => (jobTab = 'parcel')}
			class="px-4 py-2.5 rounded-2xl text-xs font-black flex items-center gap-2 transition-all cursor-pointer {jobTab === 'parcel'
				? 'bg-emerald-600 text-white shadow-sm'
				: 'bg-white text-slate-700 border border-slate-200/80 hover:bg-slate-50'}"
		>
			<Package class="w-4 h-4" />
			<span>{i18n.isBangla ? 'পার্সেল ও এক্সপ্রেস পিকআপ' : 'Parcel & Express Pickup'} ({formatNumber(parcelCounts.active + parcelCounts.available)})</span>
		</button>
	</div>

	{#if jobTab === 'parcel'}
		<ParcelDispatchPanel {isOnline} onCountChange={(c) => (parcelCounts = c)} />
	{:else}
	<!-- ═══════════════════════════════════════════════════════════════ -->
	<!-- 3. ACTIVE DELIVERY TASK HERO CARD                               -->
	<!-- ═══════════════════════════════════════════════════════════════ -->
	{#if loading}
		<div class="py-16 text-center bg-white rounded-2xl border border-slate-200/80">
			<div class="w-8 h-8 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin mx-auto mb-3"></div>
			<p class="text-xs font-semibold text-slate-500">{t('loading')}</p>
		</div>
	{:else if activeOrder}
		{@const isPickedUp = activeOrder.status === 'PICKED_UP'}
		{@const orderTotal = activeOrder.grand_total ?? activeOrder.total_amount ?? 0}
		<div class="rounded-3xl border {isPickedUp ? 'border-emerald-200/90 bg-emerald-50/30' : 'border-amber-200/90 bg-amber-50/20'} p-6 space-y-5 shadow-xs transition-all">
			<!-- Header -->
			<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 pb-4 border-b {isPickedUp ? 'border-emerald-200' : 'border-amber-200'}">
				<div class="flex items-center gap-2.5">
					<span class="w-3 h-3 rounded-full {isPickedUp ? 'bg-emerald-500' : 'bg-amber-500'} animate-ping shrink-0"></span>
					<div>
						<h2 class="font-extrabold text-sm text-slate-900">
							{isPickedUp ? t('delivery_phase_customer') : t('pickup_phase_restaurant')}
						</h2>
						<p class="text-xs text-slate-500 mt-0.5">
							{isPickedUp ? t('confirm_with_customer_otp') : t('confirm_with_kitchen_pin')}
						</p>
					</div>
				</div>
				<Badge class="font-mono text-xs font-bold bg-white text-slate-800 border-slate-200 px-3 py-1.5 shadow-2xs self-start sm:self-auto shrink-0">
					# {activeOrder.order_number}
				</Badge>
			</div>

			<!-- Details grid -->
			<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
				<!-- Pickup info -->
				<div class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-2xs space-y-3">
					<div class="flex items-center justify-between">
						<div class="flex items-center gap-2 text-xs font-bold text-slate-900">
							<div class="w-7 h-7 rounded-lg bg-[#5B4DFF]/10 text-[#5B4DFF] flex items-center justify-center">
								<UtensilsCrossed class="w-3.5 h-3.5" />
							</div>
							{t('restaurant_pickup')}
						</div>
						{#if isPickedUp}
							<Badge class="bg-emerald-100 text-emerald-800 border-emerald-200 text-[10px] font-bold inline-flex items-center gap-1">
								<Check class="w-3 h-3" /> {t('collected')}
							</Badge>
						{:else}
							<Badge class="bg-amber-100 text-amber-800 border-amber-200 text-[10px] font-bold">{t('ready')}</Badge>
						{/if}
					</div>
					{#if activeOrder.merchant?.business_name}
						<div class="text-xs font-bold text-slate-800">
							{activeOrder.merchant.business_name}
							{#if activeOrder.merchant.address}
								<p class="text-[11px] font-normal text-slate-500 mt-0.5">{activeOrder.merchant.address}</p>
							{/if}
						</div>
					{/if}
					{#if activeOrder.items?.length}
						<div class="pt-3 border-t border-slate-100 space-y-1.5">
							<span class="text-[10px] font-bold text-slate-400 uppercase tracking-wider block">{t('items_list')}</span>
							{#each activeOrder.items as itm}
								<div class="flex items-center justify-between text-xs font-medium text-slate-700">
									<span>• {itm.product_name || itm.item_name || (i18n.isBangla ? 'আইটেম' : 'Item')}</span>
									<span class="font-mono font-bold text-slate-500">× {formatNumber(itm.quantity)}</span>
								</div>
							{/each}
						</div>
					{/if}
				</div>

				<!-- Delivery address -->
				<div class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-2xs space-y-3">
					<div class="flex items-center justify-between">
						<div class="flex items-center gap-2 text-xs font-bold text-slate-900">
							<div class="w-7 h-7 rounded-lg bg-emerald-50 text-emerald-600 flex items-center justify-center">
								<MapPin class="w-3.5 h-3.5" />
							</div>
							{t('customer_address')}
						</div>
						<span class="text-xs font-mono font-bold text-slate-900 bg-slate-50 px-2 py-0.5 rounded-lg border border-slate-200/60">
							{formatPrice(Math.round(orderTotal / 100))} ({activeOrder.payment_method === 'cod' ? t('cod_tag') : t('paid')})
						</span>
					</div>
					<p class="text-xs font-bold text-slate-800 leading-snug">{activeOrder.delivery_address}</p>
					{#if activeOrder.delivery_note || activeOrder.delivery_notes}
						<div class="p-2.5 rounded-xl bg-amber-50/80 border border-amber-100 text-[11px] text-amber-900 font-medium">
							<span class="font-bold">{t('customer_notes')}:</span> "{activeOrder.delivery_note ?? activeOrder.delivery_notes}"
						</div>
					{/if}
				</div>
			</div>

			<!-- Step 1: Handover PIN -->
			{#if !isPickedUp}
				<div class="p-5 rounded-2xl bg-white border border-amber-200/90 shadow-xs space-y-3">
					<div class="flex items-center gap-2 text-xs font-bold text-amber-900">
						<KeyRound class="w-4 h-4 text-amber-600" />
						{t('step_1_handover_pin')}
					</div>
					<p class="text-xs text-slate-600 leading-relaxed">
						{t('enter_handover_pin_desc')}
					</p>
					<div class="flex flex-col sm:flex-row items-stretch sm:items-center gap-3 pt-1">
						<Input
							bind:value={currentPin}
							placeholder="e.g. 4821"
							maxlength={4}
							class="h-12 max-w-xs rounded-xl bg-slate-50 border-amber-200 font-mono text-center text-xl tracking-widest font-black text-amber-900 placeholder:text-slate-400 focus-visible:ring-amber-500"
						/>
						<Button
							class="h-12 px-6 rounded-xl bg-amber-500 hover:bg-amber-600 text-slate-950 font-black text-xs shadow-sm shadow-amber-500/20 shrink-0"
							onclick={() => submitHandoverVerification(activeOrder!.id)}
							disabled={verifyingHandover}
						>
							{verifyingHandover ? t('loading') : t('confirm_handover_btn')}
						</Button>
					</div>
				</div>
			{/if}

			<!-- Step 2: Delivery OTP -->
			{#if isPickedUp}
				<div class="p-5 rounded-2xl bg-white border border-emerald-200/90 shadow-xs space-y-3">
					<div class="flex items-center gap-2 text-xs font-bold text-emerald-900">
						<ShieldCheck class="w-4 h-4 text-emerald-600" />
						{t('step_2_delivery_otp')}
					</div>
					<p class="text-xs text-slate-600 leading-relaxed">
						{t('enter_delivery_otp_desc')}
					</p>
					<div class="flex flex-col sm:flex-row items-stretch sm:items-center gap-3 pt-1">
						<Input
							bind:value={currentOtp}
							placeholder="e.g. 9104"
							maxlength={4}
							class="h-12 max-w-xs rounded-xl bg-slate-50 border-emerald-300 font-mono text-center text-xl tracking-widest font-black text-emerald-900 placeholder:text-slate-400 focus-visible:ring-emerald-500"
						/>
						<Button
							class="h-12 px-6 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white font-black text-xs shadow-sm shadow-emerald-600/20 shrink-0"
							onclick={() => submitDeliveryVerification(activeOrder!.id)}
							disabled={verifyingDelivery}
						>
							{verifyingDelivery ? t('loading') : t('complete_delivery_btn')}
						</Button>
					</div>
				</div>
			{/if}
		</div>
	{:else}
		<!-- No active order placeholder -->
		<div class="p-10 rounded-3xl bg-white border border-slate-200/80 text-center space-y-3 shadow-xs">
			<div class="w-14 h-14 rounded-2xl bg-slate-100 text-slate-400 flex items-center justify-center mx-auto">
				<Bike class="w-7 h-7" />
			</div>
			<h3 class="text-sm font-bold text-slate-900">{t('no_active_delivery')}</h3>
			<p class="text-xs text-slate-500 max-w-md mx-auto">
				{isOnline ? t('no_active_delivery_desc') : t('go_online_prompt')}
			</p>
		</div>
	{/if}

	<!-- ═══════════════════════════════════════════════════════════════ -->
	<!-- 4. AVAILABLE ORDERS MARKETPLACE                                 -->
	<!-- ═══════════════════════════════════════════════════════════════ -->
	{#if isOnline}
		<div class="space-y-4">
			<div class="flex items-center justify-between">
				<h2 class="text-sm font-black text-slate-900 flex items-center gap-2">
					<Package class="w-4 h-4 text-[#5B4DFF]" />
					{t('nearby_delivery_opportunities')}
					{#if availableOrders.length > 0}
						<Badge class="bg-[#5B4DFF]/10 text-[#5B4DFF] border-[#5B4DFF]/20 text-[10px] font-bold">{formatNumber(availableOrders.length)}</Badge>
					{/if}
				</h2>
				<span class="text-[11px] text-slate-400">{t('within_radius', { radius: formatNumber(10) })}</span>
			</div>

			{#if availableOrders.length === 0}
				<div class="p-8 rounded-2xl bg-white border border-slate-200/80 text-center shadow-xs">
					<Package class="w-8 h-8 text-slate-300 mx-auto mb-2" />
					<p class="text-xs font-semibold text-slate-500">{t('no_pending_orders_nearby')}</p>
					<p class="text-[11px] text-slate-400 mt-1">{t('new_orders_auto_show')}</p>
				</div>
			{:else}
				<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
					{#each availableOrders as job (job.id)}
						{@const jobTotal = job.grand_total ?? job.total_amount ?? 0}
						<div class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-xs hover:border-[#5B4DFF]/30 hover:shadow-md transition-all flex flex-col gap-3">
							<div class="flex items-center justify-between">
								<span class="font-mono text-xs font-bold text-slate-900">#{job.order_number}</span>
								<div class="flex items-center gap-2">
									{#if job.distance_km}
										<span class="text-[10px] font-bold text-slate-500 bg-slate-100 px-2 py-0.5 rounded-full">{formatNumber(job.distance_km.toFixed(1))} {i18n.locale === 'bn' ? 'কিমি' : 'km'}</span>
									{/if}
									<Badge class="bg-emerald-50 text-emerald-700 border-emerald-200 text-[10px] font-bold">{t('ready')}</Badge>
								</div>
							</div>

							<div class="text-xs text-slate-600 flex items-start gap-1.5">
								<MapPin class="w-3.5 h-3.5 text-slate-400 shrink-0 mt-0.5" />
								<span class="line-clamp-2 leading-snug">{job.delivery_address}</span>
							</div>

							<div class="flex items-center justify-between pt-1 border-t border-slate-100">
								<div class="text-xs font-mono font-bold text-slate-700">
									{t('total')}: <span class="text-emerald-600">{formatPrice(Math.round(jobTotal / 100))}</span>
									{#if job.payment_method === 'cod'}
										<span class="text-[10px] ml-1 text-orange-600 font-bold">({t('cod_tag')})</span>
									{/if}
								</div>
								<Button
									class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white font-bold rounded-xl text-xs h-9 px-4 gap-1.5 shadow-sm shadow-[#5B4DFF]/20"
									onclick={() => acceptOrder(job.id)}
								>
									{t('accept_job')}
									<ArrowRight class="w-3.5 h-3.5" />
								</Button>
							</div>
						</div>
					{/each}
				</div>
			{/if}
		</div>
	{/if}
	{/if}

	<!-- ═══════════════════════════════════════════════════════════════ -->
	<!-- 5. DELIVERY HISTORY                                             -->
	<!-- ═══════════════════════════════════════════════════════════════ -->
	<div class="rounded-2xl border border-slate-200/80 bg-white shadow-xs overflow-hidden">
		<button
			type="button"
			onclick={async () => {
				showHistory = !showHistory;
				if (showHistory && !historyLoaded) await loadDeliveryHistory();
			}}
			class="w-full p-5 flex items-center justify-between hover:bg-slate-50/60 transition-colors cursor-pointer"
		>
			<div class="flex items-center gap-3">
				<div class="w-9 h-9 rounded-xl bg-slate-100 text-slate-600 flex items-center justify-center">
					<History class="w-4 h-4" />
				</div>
				<div class="text-left">
					<div class="text-sm font-black text-slate-900">{t('delivery_history')}</div>
					<div class="text-[11px] text-slate-500">{t('view_completed_deliveries')}</div>
				</div>
			</div>
			<ChevronDown class="w-4 h-4 text-slate-400 transition-transform {showHistory ? 'rotate-180' : ''}" />
		</button>

		{#if showHistory}
			<div class="border-t border-slate-100">
				{#if loadingHistory}
					<div class="py-10 text-center">
						<div class="w-6 h-6 border-2 border-[#5B4DFF] border-t-transparent rounded-full animate-spin mx-auto mb-2"></div>
						<p class="text-xs text-slate-500">{t('loading')}</p>
					</div>
				{:else if deliveryHistory.length === 0}
					<div class="py-10 text-center space-y-2">
						<History class="w-8 h-8 text-slate-300 mx-auto" />
						<p class="text-xs font-semibold text-slate-500">{t('no_deliveries_yet')}</p>
					</div>
				{:else}
					<div class="divide-y divide-slate-100">
						{#each deliveryHistory as hist}
							{@const histTotal = hist.grand_total ?? hist.total_amount ?? 0}
							<div class="p-4 flex items-center justify-between gap-3 hover:bg-slate-50/60 transition-colors">
								<div class="flex items-center gap-3 min-w-0">
									<div class="w-8 h-8 rounded-xl bg-emerald-50 text-emerald-600 flex items-center justify-center shrink-0">
										<CheckCircle2 class="w-4 h-4" />
									</div>
									<div class="min-w-0">
										<div class="flex items-center gap-2">
											<span class="text-xs font-mono font-bold text-slate-900">#{hist.order_number}</span>
											<span class="text-[10px] text-slate-400 font-mono">
												{new Date(hist.delivered_at ?? hist.created_at).toLocaleDateString(i18n.locale === 'bn' ? 'bn-BD' : 'en-US')}
											</span>
										</div>
										<p class="text-[11px] text-slate-500 truncate mt-0.5">{hist.delivery_address}</p>
									</div>
								</div>
								<div class="text-right shrink-0">
									<div class="text-xs font-mono font-bold text-slate-800">{formatPrice(Math.round(histTotal / 100))}</div>
									{#if hist.tip_amount && hist.tip_amount > 0}
										<div class="text-[10px] text-[#5B4DFF] font-bold">{t('trip_tip', { amount: formatPrice(Math.round(hist.tip_amount / 100)) })}</div>
									{/if}
								</div>
							</div>
						{/each}
					</div>
				{/if}
			</div>
		{/if}
	</div>
</div>
