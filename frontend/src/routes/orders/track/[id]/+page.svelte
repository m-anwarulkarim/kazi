<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { page } from '$app/state';
	import { api } from '$lib/api';
	import { normalizeStatus } from '$lib/utils';
	import { ws } from '$lib/stores/ws.svelte';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
	import { calculateDistanceKm, formatEtaLabel, formatDistanceLabel } from '$lib/utils/delivery-eta';
	import { userLocation } from '$lib/stores/location.svelte';
	import LeafletMap, { type MapMarker } from '$lib/components/map/leaflet-map.svelte';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Separator } from '$lib/components/ui/separator/index.js';
	import * as Table from '$lib/components/ui/table/index.js';
	import { toast } from 'svelte-sonner';
	import { showDesktopNotification } from '$lib/utils/desktop-notification';
	import DealSubstitutionModal from './DealSubstitutionModal.svelte';
	import QRCode from 'qrcode';
	import {
		CheckCircle2,
		Clock,
		CookingPot,
		Bike,
		Phone,
		Star,
		KeyRound,
		MapPin,
		RotateCw,
		ArrowLeft,
		Sparkles,
		AlertCircle,
		UtensilsCrossed,
		QrCode,
		Copy,
		Check,
		Maximize2,
		X
	} from 'lucide-svelte';

	interface OrderItemAddon {
		id: string;
		addon_name: string;
		price: number;
	}

	interface OrderItem {
		id: string;
		item_name: string;
		quantity: number;
		unit_price: number;
		total_price: number;
		notes?: string;
		addons?: OrderItemAddon[];
	}

	interface StatusLog {
		id: string;
		new_status: string;
		notes: string;
		created_at: string;
	}

	interface OrderData {
		id: string;
		order_number: string;
		customer_id: string;
		restaurant_id?: string;
		rider_id?: string;
		/** Who is delivering (name and vehicle; the phone only for signed-in viewers). */
		rider?: { name: string; phone?: string; vehicle_type?: string; vehicle_number?: string; rating_avg?: number };
		zone_id: string;
		order_type: string;
		status: string;
		items_total: number;
		delivery_fee: number;
		platform_fee: number;
		coupon_code?: string;
		discount_amount: number;
		grand_total: number;
		payment_method: string;
		payment_status: string;
		transaction_id?: string;
		delivery_otp: string;
		handover_pin?: string;
		delivery_address: string;
		delivery_lat?: number;
		delivery_lng?: number;
		delivery_notes?: string;
		delivery_photo_url?: string;
		cancel_reason?: string;
		merchant_name?: string;
		merchant_lat?: number;
		merchant_lng?: number;
		tip_amount?: number;
		prep_time_minutes: number;
		/** 15 while the merchant is in busy ("rush") mode, else 0 */
		eta_extra_minutes?: number;
		/** Rider/admin extended time in minutes */
		eta_extended_minutes?: number;
		/** Reason for the ETA extension */
		eta_extension_reason?: string;
		is_priority_delivery: boolean;
		created_at: string;
		items?: OrderItem[];
		substitutions?: any[];
		status_logs?: StatusLog[];
	}

	interface RestaurantInfo {
		id: string;
		name: string;
		address_line?: string;
		avg_prep_time?: number;
	}

	let orderId = $derived(page.params.id);
	let order = $state<OrderData | null>(null);
	let restaurant = $state<RestaurantInfo | null>(null);
	let loading = $state(true);
	let refreshing = $state(false);
	let error = $state<string | null>(null);

	let pollInterval: ReturnType<typeof setInterval> | null = null;
	let riderLocation = $state<{ lat: number; lng: number } | null>(null);

	// A delivery order that is being prepared but has no rider yet: tell the customer what is going on.
	let searchingRider = $derived(
		Boolean(order) &&
			!order!.rider &&
			order!.order_type !== 'pickup' &&
			['confirmed', 'accepted_by_restaurant', 'preparing', 'ready'].includes(String(order!.status).toLowerCase())
	);
	let unsubStatus: (() => void) | null = null;
	let unsubLocation: (() => void) | null = null;
	let unsubDeal: (() => void) | null = null;
	let cancelling = $state(false);
	let tipping = $state(false);

	let dealModalOpen = $state(false);
	const pendingSubstitution = $derived(
		(order?.substitutions || []).find((s: any) => s.status === 'pending_customer')
	);
	const originalMissingItem = $derived(
		pendingSubstitution && order?.items
			? order.items.find((it) => it.id === pendingSubstitution.original_item_id)
			: null
	);

	let restCoord = $derived<[number, number] | null>(
		order?.merchant_lat && order?.merchant_lng ? [order.merchant_lat, order.merchant_lng] : null
	);
	let destCoord = $derived<[number, number] | null>(
		order?.delivery_lat && order?.delivery_lng ? [order.delivery_lat, order.delivery_lng] : null
	);

	let nowTick = $state(Date.now());
	let etaTimer: ReturnType<typeof setInterval> | null = null;

	// Live ETA from real coordinates only; null when data is missing or order is finished
	let liveEta = $derived.by(() => {
		if (!order) return null;
		const st = order.status;
		if (['DELIVERED', 'CANCELLED', 'REJECTED', 'FAILED'].includes(st)) return null;
		const hasDest = !!order.delivery_lat && !!order.delivery_lng;
		const hasMerch = !!order.merchant_lat && !!order.merchant_lng;
		const hasRider = !!riderLocation && (riderLocation.lat !== 0 || riderLocation.lng !== 0);
		if (!hasDest) return null;
		const minPerKm = 3.2;
		let remainingKm = 0;
		let prepLeft = 0;
		if (st === 'PICKED_UP' || st === 'ARRIVED' || st === 'ON_THE_WAY') {
			const fromLat = hasRider ? riderLocation!.lat : order.merchant_lat;
			const fromLng = hasRider ? riderLocation!.lng : order.merchant_lng;
			if (!fromLat || !fromLng) return null;
			remainingKm = calculateDistanceKm(fromLat, fromLng, order.delivery_lat!, order.delivery_lng!);
		} else {
			if (!hasMerch) return null;
			const elapsedMin = (nowTick - new Date(order.created_at).getTime()) / 60000;
			prepLeft = Math.max(0, Math.round((order.prep_time_minutes || 25) - elapsedMin));
			remainingKm = calculateDistanceKm(order.merchant_lat!, order.merchant_lng!, order.delivery_lat!, order.delivery_lng!);
			if (hasRider && ['RIDER_ASSIGNED', 'READY'].includes(st)) {
				remainingKm += calculateDistanceKm(riderLocation!.lat, riderLocation!.lng, order.merchant_lat!, order.merchant_lng!);
			}
		}
		// busy merchant: +eta_extra_minutes, only while the food is not yet with the rider
		const busyExtra = st === 'PICKED_UP' || st === 'ARRIVED' || st === 'ON_THE_WAY' ? 0 : Math.max(0, Number(order.eta_extra_minutes) || 0);
		// rider/admin extended time — always applies
		const extendedExtra = Math.max(0, Number(order.eta_extended_minutes) || 0);
		const minutes = Math.max(2, prepLeft + busyExtra + extendedExtra + Math.round(remainingKm * minPerKm));
		return { min: minutes, max: minutes + 5, distanceKm: remainingKm };
	});

	let liveRiderCoord = $derived<[number, number] | null>(
		riderLocation && (riderLocation.lat !== 0 || riderLocation.lng !== 0)
			? [riderLocation.lat, riderLocation.lng]
			: order && restCoord && destCoord && ['RIDER_ASSIGNED', 'PICKED_UP', 'ON_THE_WAY', 'ARRIVED'].includes(order.status)
				? [
						restCoord[0] + (destCoord[0] - restCoord[0]) * (order.status === 'RIDER_ASSIGNED' ? 0.15 : 0.6),
						restCoord[1] + (destCoord[1] - restCoord[1]) * (order.status === 'RIDER_ASSIGNED' ? 0.15 : 0.6)
					]
				: null
	);

	let trackingMarkers = $derived<MapMarker[]>(
		order
			? [
						...(restCoord ? [
					{
						id: 'restaurant',
						lat: restCoord[0],
						lng: restCoord[1],
						kind: 'restaurant' as const,
						label: restaurant?.name || order.merchant_name || (t('restaurant')),
						popup: `<b>${restaurant?.name || order.merchant_name || (t('pickup_point'))}</b>`
					}
						] : []),
						...(destCoord ? [
					{
						id: 'customer',
						lat: destCoord[0],
						lng: destCoord[1],
						kind: 'customer' as const,
						label: t('your_address'),
						popup: `<b>${t('delivery_address')}</b><br/>${order.delivery_address}`
					}
						] : []),
					...(liveRiderCoord
						? [
								{
									id: 'rider',
									lat: liveRiderCoord[0],
									lng: liveRiderCoord[1],
									kind: 'rider' as const,
									label: t('rider_live'),
									popup: t('bkazi_express_riderbbrlive_gps_location')
								}
							]
						: [])
				]
			: []
	);

	let trackingPolyline = $derived<[number, number][]>(
		[restCoord, liveRiderCoord, destCoord].filter((c): c is [number, number] => c !== null)
	);

	let mapCenter = $derived<[number, number]>(
		liveRiderCoord || restCoord || destCoord || [userLocation.lat, userLocation.lng]
	);

	let canCancel = $derived(
		order ? ['PLACED', 'ACCEPTED_BY_RESTAURANT'].includes(order.status) : false
	);

	// Delivery Security QR & OTP
	let qrCanvas = $state<HTMLCanvasElement | null>(null);
	let qrModalCanvas = $state<HTMLCanvasElement | null>(null);
	let showQrModal = $state(false);
	let otpCopied = $state(false);

	function copyOtp() {
		if (!order?.delivery_otp) return;
		navigator.clipboard.writeText(order.delivery_otp).then(() => {
			otpCopied = true;
			toast.success(i18n.isBangla ? 'OTP কোড কপি করা হয়েছে!' : 'OTP copied to clipboard!');
			setTimeout(() => {
				otpCopied = false;
			}, 2000);
		}).catch(() => {
			toast.error('Failed to copy');
		});
	}

	$effect(() => {
		const otp = order?.delivery_otp;
		if (otp && qrCanvas) {
			QRCode.toCanvas(qrCanvas, `KAZI-PIN:${otp}`, {
				width: 140,
				margin: 1,
				color: { dark: '#04110D', light: '#ffffff' },
				errorCorrectionLevel: 'H'
			}).catch((err) => {
				console.error('Failed to generate order QR code:', err);
			});
		}
	});

	$effect(() => {
		const otp = order?.delivery_otp;
		if (showQrModal && otp && qrModalCanvas) {
			QRCode.toCanvas(qrModalCanvas, `KAZI-PIN:${otp}`, {
				width: 260,
				margin: 2,
				color: { dark: '#04110D', light: '#ffffff' },
				errorCorrectionLevel: 'H'
			}).catch((err) => {
				console.error('Failed to generate modal QR code:', err);
			});
		}
	});

	async function handleCancelOrder() {
		if (!order || !canCancel) return;
		const msg = t('are_you_sure_you_want_to_cancel_this_order');
		if (!confirm(msg)) return;
		cancelling = true;
		try {
			const res = await api.put(`/orders/${order.id}/cancel`, {
				reason: t('cancelled_by_customer')
			});
			if (res.success) {
				toast.success(t('order_cancelled_successfully'));
				fetchOrderDetails(true);
			} else {
				toast.error(res.error || (t('could_not_cancel_order')));
			}
		} catch (e: any) {
			toast.error(e?.message || (t('failed_to_cancel_order')));
		} finally {
			cancelling = false;
		}
	}

	async function handleAddTip(amount: number) {
		if (!order) return;
		tipping = true;
		try {
			const res = await api.post<OrderData>(`/orders/${order.id}/tip`, { tip: amount });
			if (res.success) {
				toast.success(
					i18n.isBangla
						? `রাইডারকে ৳${amount} টিপস যুক্ত করা হয়েছে! ধন্যবাদ`
						: `Added ৳${amount} tip for your rider! Thank you`
				);
				fetchOrderDetails(true);
			} else {
				toast.error(res.error || (t('could_not_add_tip')));
			}
		} catch (e: any) {
			toast.error(e?.message || (t('failed_to_add_tip')));
		} finally {
			tipping = false;
		}
	}

	const STATUS_STEPS = $derived(
		i18n.isBangla
			? [
					{ key: 'PLACED', title: 'অর্ডার প্লেসড', desc: 'অর্ডার সফলভাবে সিস্টেমে রেকর্ড হয়েছে', icon: Clock },
					{ key: 'ACCEPTED_BY_RESTAURANT', title: 'অর্ডার গৃহীত', desc: 'রেস্তোরাঁ কিচেন অর্ডার গ্রহণ করেছে', icon: CookingPot },
					{ key: 'PREPARING', title: 'রান্না চলছে', desc: 'খাবার রান্না ও প্যাকেজিং হচ্ছে', icon: UtensilsCrossed },
					{ key: 'RIDER_ASSIGNED', title: 'রাইডার প্রস্তুত', desc: 'ডেলিভারি পার্টনার প্রস্তুত', icon: Bike },
					{ key: 'PICKED_UP', title: 'অন দ্য ওয়ে', desc: 'রাইডার আপনার ঠিকানার পথে', icon: Bike },
					{ key: 'DELIVERED', title: 'ডেলিভারি সম্পন্ন', desc: 'অর্ডার সফলভাবে পৌঁছে দেওয়া হয়েছে', icon: CheckCircle2 }
				]
			: [
					{ key: 'PLACED', title: 'Order Placed', desc: 'Your order has been received', icon: Clock },
					{ key: 'ACCEPTED_BY_RESTAURANT', title: 'Accepted', desc: 'Restaurant kitchen confirmed', icon: CookingPot },
					{ key: 'PREPARING', title: 'Preparing', desc: 'Cooking & packing your meal', icon: UtensilsCrossed },
					{ key: 'RIDER_ASSIGNED', title: 'Rider Ready', desc: 'Delivery partner assigned', icon: Bike },
					{ key: 'PICKED_UP', title: 'On the Way', desc: 'Rider is heading to you', icon: Bike },
					{ key: 'DELIVERED', title: 'Delivered', desc: 'Order delivered safely', icon: CheckCircle2 }
				]
	);

	function getStepStatus(stepKey: string, currentStatus: string) {
		const orderFlow = ['PLACED', 'ACCEPTED_BY_RESTAURANT', 'PREPARING', 'RIDER_ASSIGNED', 'PICKED_UP', 'DELIVERED'];
		let currentIndex = orderFlow.indexOf(currentStatus);
		if (currentStatus === 'READY_FOR_PICKUP') currentIndex = 3;
		if (currentStatus === 'ON_THE_WAY' || currentStatus === 'ARRIVED') currentIndex = 4;
		const stepIndex = orderFlow.indexOf(stepKey);

		if (currentStatus === 'CANCELLED') return 'cancelled';
		if (stepIndex < currentIndex) return 'completed';
		if (stepIndex === currentIndex) return 'current';
		return 'pending';
	}

	function getStatusBadge(status: string) {
		const bn = i18n.isBangla;
		switch (status) {
			case 'PLACED':
				return { label: t('order_placed'), class: 'bg-amber-100 text-amber-800 border-amber-200' };
			case 'ACCEPTED_BY_RESTAURANT':
				return { label: t('accepted'), class: 'bg-blue-100 text-blue-800 border-blue-200' };
			case 'PREPARING':
				return { label: t('status_preparing'), class: 'bg-purple-100 text-purple-800 border-purple-200 animate-pulse' };
			case 'READY_FOR_PICKUP':
				return { label: t('status_ready'), class: 'bg-indigo-100 text-indigo-800 border-indigo-200' };
			case 'RIDER_ASSIGNED':
				return { label: t('status_rider_assigned'), class: 'bg-cyan-100 text-cyan-800 border-cyan-200' };
			case 'PICKED_UP':
			case 'ON_THE_WAY':
			case 'ARRIVED':
				return { label: t('on_the_way_26'), class: 'bg-emerald-100 text-emerald-800 border-emerald-200 animate-bounce' };
			case 'DELIVERED':
				return { label: t('status_delivered'), class: 'bg-green-100 text-green-800 border-green-200' };
			case 'CANCELLED':
				return { label: t('status_cancelled'), class: 'bg-rose-100 text-rose-800 border-rose-200' };
			default:
				return { label: status, class: 'bg-slate-100 dark:bg-slate-800 text-slate-800 border-slate-200 dark:border-slate-700' };
		}
	}

	async function fetchOrderDetails(silent = false) {
		if (!silent) loading = true;
		error = null;
		try {
			const res = await api.get<OrderData>(`/orders/${orderId}`);
			if (res.success && res.data) {
				res.data.status = normalizeStatus(res.data.status);
				order = res.data;
				if (order.restaurant_id && !restaurant) {
					fetchRestaurant(order.restaurant_id);
				}
				if (pendingSubstitution && !dealModalOpen) {
					dealModalOpen = true;
				}
			} else {
				error = res.error || (t('could_not_load_order_details'));
			}
		} catch {
			error = t('server_connection_error');
		} finally {
			if (!silent) loading = false;
			refreshing = false;
		}
	}

	async function fetchRestaurant(restId: string) {
		try {
			const res = await api.get<RestaurantInfo>(`/restaurants/${restId}`);
			if (res.success && res.data) {
				restaurant = res.data;
			}
		} catch (e) {
			console.warn('Restaurant load error', e);
		}
	}

	function initWebSocket() {
		ws.connect(orderId);
		unsubStatus = ws.on('STATUS_CHANGE', (msg) => {
			const newStatus = msg.status ? normalizeStatus(msg.status) : '';
			if (order && newStatus) order.status = newStatus;
			fetchOrderDetails(true);
			if (newStatus) {
				toast.info(i18n.isBangla ? `অর্ডার স্ট্যাটাস আপডেট: ${newStatus}` : `Order status updated: ${newStatus}`);
		showDesktopNotification(
			i18n.isBangla ? `অর্ডার আপডেট: ${newStatus}` : `Order update: ${newStatus}`,
			{ body: t('your_order_status_has_been_updated'), tag: `order-status-${order?.id ?? 'unknown'}` }
		);
			}
		});
		unsubLocation = ws.on('LOCATION_UPDATE', (msg) => {
			if (msg.driver_lat != null && msg.driver_lng != null) {
				riderLocation = { lat: msg.driver_lat, lng: msg.driver_lng };
			}
		});
		unsubDeal = ws.on('SUBSTITUTION_PROPOSED', () => {
			fetchOrderDetails(true);
			dealModalOpen = true;
			showDesktopNotification(
				t('merchant_offered_a_special_deal'),
				{ body: t('a_tempting_substitute_deal_was_offered_check_your'), tag: `deal-${orderId}` }
			);
		});
	}

	onMount(() => {
		etaTimer = setInterval(() => (nowTick = Date.now()), 30000);
		fetchOrderDetails();
		initWebSocket();
		pollInterval = setInterval(() => {
			if (!ws.connected) fetchOrderDetails(true);
		}, 30000);
	});

	onDestroy(() => {
		ws.disconnect();
		unsubStatus?.();
		unsubLocation?.();
		unsubDeal?.();
		if (pollInterval) clearInterval(pollInterval);
		if (etaTimer) clearInterval(etaTimer);
	});
</script>

<svelte:head>
	<title>{t('live_order_tracking')} | #{order?.order_number || orderId} | KAZI</title>
</svelte:head>

<div class="min-h-screen bg-[#04110D] dark:bg-slate-950 py-8 px-4 sm:px-6 lg:px-8">
	<div class="max-w-4xl mx-auto space-y-6">
		<div class="flex items-center justify-between">
			<div class="flex items-center gap-3">
				<a href="/">
					<Button variant="outline" size="icon" class="rounded-xl border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-300 hover:text-slate-900 dark:text-white h-10 w-10">
						<ArrowLeft class="w-4 h-4" />
					</Button>
				</a>
				<div>
					<h1 class="text-xl sm:text-2xl font-black text-slate-900 dark:text-white tracking-tight flex items-center gap-2">
						<span>{t('live_order_tracking')}</span>
						{#if order?.is_priority_delivery}
							<Badge class="bg-amber-500 text-white font-bold text-[10px] px-2 py-0.5 rounded-full flex items-center gap-1">
								<Sparkles class="w-3 h-3" />
								<span>{t('turbo_delivery')}</span>
							</Badge>
						{/if}
					</h1>
					<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
						{t('realtime_kitchen_updates_live_gps_tracking')}
					</p>
				</div>
			</div>

			<div class="flex items-center gap-2">
			{#if order}
				<a href="/orders/{orderId}/invoice">
					<Button variant="outline" size="sm" class="rounded-xl border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-300 hover:bg-slate-50 dark:bg-slate-800 h-9 gap-1.5">
						<span class="text-xs">{t('view_invoice')}</span>
					</Button>
				</a>
			{/if}
			<Button
				variant="outline"
				size="sm"
				class="rounded-xl border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-300 hover:bg-slate-50 dark:bg-slate-800 h-9 gap-1.5"
				onclick={() => {
					refreshing = true;
					fetchOrderDetails(true);
				}}
				disabled={refreshing}
			>
				<RotateCw class="w-3.5 h-3.5 {refreshing ? 'animate-spin text-[#00EB79]' : ''}" />
				<span class="text-xs">{t('refresh')}</span>
			</Button>
			</div>
		</div>

		{#if loading}
			<Card class="rounded-2xl border-slate-200/80 shadow-sm p-12 text-center bg-white dark:bg-slate-900">
				<div class="flex flex-col items-center justify-center space-y-3">
					<div class="w-10 h-10 border-4 border-[#00EB79] border-t-transparent rounded-full animate-spin"></div>
					<p class="text-sm font-semibold text-slate-700 dark:text-slate-300">
						{t('loading_live_order_tracking')}
					</p>
					<p class="text-xs text-slate-400">
						{t('please_wait_a_moment')}
					</p>
				</div>
			</Card>
		{:else if error}
			<Card class="rounded-2xl border-rose-200 shadow-sm p-8 text-center bg-rose-50/50">
				<div class="flex flex-col items-center justify-center space-y-3">
					<AlertCircle class="w-10 h-10 text-rose-500" />
					<p class="text-base font-bold text-rose-800">{error}</p>
					<p class="text-xs text-slate-600 max-w-md">
						{t('order_details_could_not_be_found_or_you_are_not_si')}
					</p>
					<div class="flex items-center gap-3 pt-2">
						<a href="/cart">
							<Button class="bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] rounded-xl text-xs h-9">
								{t('back_to_cart')}
							</Button>
						</a>
						<a href="/">
							<Button variant="outline" class="rounded-xl text-xs h-9">
								{t('home')}
							</Button>
						</a>
					</div>
				</div>
			</Card>
		{:else if order}
			{#if pendingSubstitution}
				<div class="p-4 sm:p-5 rounded-3xl bg-gradient-to-r from-purple-600 via-indigo-600 to-[#5B4DFF] text-white flex flex-col sm:flex-row items-start sm:items-center justify-between gap-4 shadow-xl shadow-purple-500/20 border border-purple-300/30">
					<div class="flex items-center gap-3.5">
						<div class="w-12 h-12 rounded-2xl bg-white/20 backdrop-blur-md flex items-center justify-center text-amber-300 shrink-0 shadow-inner">
							<Sparkles class="w-6 h-6 animate-pulse" />
						</div>
						<div>
							<div class="flex items-center gap-2">
								<h3 class="text-base font-black tracking-tight">
									{t('merchant_offered_a_special_deal_148')}
								</h3>
								<span class="px-2 py-0.5 rounded-full text-[10px] font-black bg-amber-400 text-slate-950 uppercase tracking-wider">
									{t('5m_offer')}
								</span>
							</div>
							<p class="text-xs text-purple-100 mt-0.5">
								{i18n.isBangla
									? `অনুপস্থিত '${originalMissingItem?.item_name || 'আইটেম'}' এর বদলে আকর্ষণীয় ছাড়ে '${pendingSubstitution.proposed_product_name}' অফার করা হয়েছে।`
									: `Special discount deal proposed for '${originalMissingItem?.item_name || 'missing item'}'.`}
							</p>
						</div>
					</div>
					<Button
						class="bg-white hover:bg-slate-100 text-purple-700 hover:text-purple-800 font-black text-xs px-5 h-10 rounded-xl shadow-sm shrink-0 cursor-pointer self-stretch sm:self-auto"
						onclick={() => (dealModalOpen = true)}
					>
						<Sparkles class="w-4 h-4 mr-1 text-purple-600" />
						{t('view_pick_deal')}
					</Button>
				</div>
			{/if}

			<Card class="rounded-2xl border-slate-200/80 shadow-sm bg-white dark:bg-slate-900 overflow-hidden">
				<div class="bg-gradient-to-r from-violet-600 to-indigo-700 px-6 py-5 text-white">
					<div class="flex flex-wrap items-center justify-between gap-4">
						<div>
							<div class="flex items-center gap-2">
								<span class="text-xs font-semibold text-violet-200 uppercase tracking-wider">
									{t('order_number')}
								</span>
								<Badge class="bg-white/20 hover:bg-white/30 text-white font-mono text-xs border-0">
									#{order.order_number}
								</Badge>
							</div>
							<h2 class="text-xl sm:text-2xl font-black mt-1">
								{restaurant?.name || order.merchant_name || (t('restaurant_is_preparing_your_order'))}
							</h2>
							<p class="text-xs text-violet-100 flex items-center gap-1.5 mt-1">
								<MapPin class="w-3.5 h-3.5" />
								<span>{order.delivery_address}</span>
							</p>
						</div>

						<div class="text-right">
							<Badge class="{getStatusBadge(order.status).class} text-xs px-3 py-1 font-bold">
								{getStatusBadge(order.status).label}
							</Badge>
							{#if liveEta}
								<p class="text-sm font-black text-white mt-2 flex items-center justify-end gap-1.5">
									<Clock class="w-4 h-4" />
									{formatEtaLabel(liveEta.min, liveEta.max, true)}
								</p>
								<p class="text-[11px] text-violet-200">
									{formatDistanceLabel(liveEta.distanceKm)}
									{t('minv_badge_low')}
								</p>
							{/if}
							{#if Number(order.eta_extra_minutes) > 0}
								<p class="text-[11px] font-bold text-amber-300 mt-1">
									{i18n.isBangla ? `দোকান ব্যস্ত — প্রায় +${order.eta_extra_minutes} মিনিট বেশি` : `Store is busy — about +${order.eta_extra_minutes} min`}
								</p>
							{/if}
							{#if Number(order.eta_extended_minutes) > 0}
								<p class="text-[11px] font-bold text-sky-300 mt-1">
									⏱️ {i18n.isBangla
										? `ডেলিভারি সময় +${order.eta_extended_minutes} মিনিট বর্ধিত করা হয়েছে`
										: `Delivery time extended by +${order.eta_extended_minutes} min`}
								</p>
								{#if order.eta_extension_reason}
									<p class="text-[10px] text-sky-200/70 mt-0.5">
										{t('reason')} {order.eta_extension_reason}
									</p>
								{/if}
							{/if}
							<p class="text-xs text-violet-200 mt-2">
								{i18n.isBangla
									? `আনুমানিক প্রস্তুতি: ~${order.prep_time_minutes || 25} মিনিট`
									: `Est. prep time: ~${order.prep_time_minutes || 25} min`}
							</p>
						</div>
					</div>
				</div>

				{#if order.rider}
					<div class="flex flex-wrap items-center justify-between gap-3 border-b border-emerald-200/80 bg-emerald-50/70 p-5 sm:px-6" data-testid="rider-card">
						<div class="flex min-w-0 items-center gap-3.5">
							<span class="flex h-12 w-12 shrink-0 items-center justify-center rounded-2xl bg-emerald-500 text-white shadow-md">
								<Bike class="h-6 w-6" aria-hidden="true" />
							</span>
							<div class="min-w-0">
								<p class="text-[11px] font-bold uppercase tracking-wider text-emerald-700">
									{t('your_rider')}
								</p>
								<p class="truncate text-base font-black text-slate-900">{order.rider.name}</p>
								<p class="flex flex-wrap items-center gap-x-2 text-xs text-slate-600">
									{#if order.rider.vehicle_type || order.rider.vehicle_number}
										<span class="capitalize">{[order.rider.vehicle_type, order.rider.vehicle_number].filter(Boolean).join(' · ')}</span>
									{/if}
									{#if order.rider.rating_avg}
										<span class="inline-flex items-center gap-0.5 font-semibold text-amber-600">
											<Star class="h-3 w-3 fill-current" aria-hidden="true" />{order.rider.rating_avg.toFixed(1)}
										</span>
									{/if}
								</p>
							</div>
						</div>
						{#if order.rider.phone}
							<a
								href="tel:{order.rider.phone}"
								class="inline-flex h-10 shrink-0 items-center gap-2 rounded-xl bg-emerald-600 px-4 text-xs font-bold text-white shadow-sm hover:bg-emerald-700 focus:outline-none focus-visible:ring-2 focus-visible:ring-emerald-400"
								aria-label={(t('call_your_rider')) + order.rider.name}
							>
								<Phone class="h-4 w-4" aria-hidden="true" />
								{t('call')}
							</a>
						{/if}
					</div>
				{:else if searchingRider}
					<div class="flex items-start gap-3 border-b border-sky-200/80 bg-sky-50/70 p-5 sm:px-6" role="status" aria-live="polite" data-testid="searching-rider">
						<span class="mt-0.5 flex h-9 w-9 shrink-0 items-center justify-center rounded-xl bg-sky-100 text-sky-600">
							<Bike class="h-5 w-5 animate-pulse" aria-hidden="true" />
						</span>
						<div>
							<p class="text-sm font-bold text-sky-950">{t('we_are_finding_a_rider_for_you')}</p>
							<p class="mt-0.5 text-xs leading-relaxed text-sky-800">
								{t('as_soon_as_a_rider_is_confirmed_you_will_see_their')}
							</p>
						</div>
					</div>
				{/if}

				<div class="p-5 sm:p-6 bg-gradient-to-br from-amber-50/90 via-amber-100/40 to-orange-50/70 border-b border-amber-200/90 dark:from-amber-950/30 dark:via-amber-900/10 dark:to-orange-950/20 dark:border-amber-900/40">
					<div class="flex flex-col lg:flex-row items-stretch lg:items-center justify-between gap-5">
						<div class="flex items-start gap-3.5">
							<div class="w-12 h-12 rounded-2xl bg-amber-500 text-white flex items-center justify-center shrink-0 shadow-md shadow-amber-500/20 mt-0.5">
								<KeyRound class="w-6 h-6" />
							</div>
							<div class="space-y-1.5">
								<div class="flex items-center gap-2 flex-wrap">
									<h3 class="text-sm font-black text-amber-950 dark:text-amber-100 uppercase tracking-wide">
										{t('customer_delivery_security_otp')}
									</h3>
									<span class="px-2 py-0.5 text-[10px] font-black bg-amber-200 dark:bg-amber-900/60 text-amber-900 dark:text-amber-200 rounded-full uppercase tracking-wider">
										{t('required')}
									</span>
									<span class="inline-flex items-center gap-1 px-2 py-0.5 text-[10px] font-bold bg-emerald-100 dark:bg-emerald-950 text-emerald-800 dark:text-emerald-300 rounded-full border border-emerald-300/60">
										<QrCode class="w-3 h-3 text-emerald-600 dark:text-emerald-400" />
										<span>{i18n.isBangla ? 'QR কোড স্ক্যান' : 'QR Scan Ready'}</span>
									</span>
								</div>
								<p class="text-xs text-amber-900/90 dark:text-amber-200/80 leading-relaxed max-w-lg">
									{i18n.isBangla
										? 'রাইডার পৌঁছালে এই QR কোডটি স্ক্যান করান অথবা ৪-সংখ্যার ওটিপি কোডটি বলুন। এটি যাচাই ছাড়া খাবার হস্তান্তর নিশ্চিত হবে না।'
										: 'Share this 4-digit OTP or let your rider scan the QR code upon delivery to verify and complete the handover.'}
								</p>
								<div class="flex items-center gap-2 pt-1 flex-wrap">
									<button
										type="button"
										onclick={copyOtp}
										class="inline-flex items-center gap-1.5 px-3 py-1.5 text-xs font-bold rounded-xl bg-amber-200/80 hover:bg-amber-300/90 text-amber-950 transition-colors border border-amber-300 cursor-pointer shadow-xs active:scale-95"
										title="Copy OTP"
									>
										{#if otpCopied}
											<Check class="w-3.5 h-3.5 text-emerald-700" />
											<span class="text-emerald-800">{i18n.isBangla ? 'কপি হয়েছে!' : 'Copied!'}</span>
										{:else}
											<Copy class="w-3.5 h-3.5 text-amber-800" />
											<span>{i18n.isBangla ? 'OTP কপি করুন' : 'Copy OTP'}</span>
										{/if}
									</button>
									<button
										type="button"
										onclick={() => (showQrModal = true)}
										class="inline-flex items-center gap-1.5 px-3 py-1.5 text-xs font-bold rounded-xl bg-white dark:bg-slate-800 hover:bg-slate-50 dark:hover:bg-slate-700 text-slate-800 dark:text-slate-100 transition-colors border border-amber-300/80 dark:border-slate-700 cursor-pointer shadow-xs active:scale-95"
									>
										<Maximize2 class="w-3.5 h-3.5 text-amber-600 dark:text-amber-400" />
										<span>{i18n.isBangla ? 'QR বড় করে দেখান' : 'Full Screen QR'}</span>
									</button>
								</div>
							</div>
						</div>

						<!-- QR Code + OTP Interactive Display Card -->
						<div class="flex items-center gap-3.5 bg-white dark:bg-slate-900 p-3 sm:p-4 rounded-2xl border-2 border-amber-400/90 shadow-md shadow-amber-500/10 shrink-0 self-start lg:self-auto">
							<!-- Scannable QR Code Canvas -->
							<button
								type="button"
								onclick={() => (showQrModal = true)}
								class="group relative bg-white p-1.5 rounded-xl border border-slate-200/90 hover:border-amber-500 transition-all cursor-pointer shadow-xs shrink-0"
								title={i18n.isBangla ? 'QR বড় করে দেখতে ক্লিক করুন' : 'Click to enlarge QR'}
							>
								<canvas bind:this={qrCanvas} class="w-[84px] h-[84px] rounded-lg block"></canvas>
								<div class="absolute inset-0 bg-slate-950/60 rounded-xl opacity-0 group-hover:opacity-100 transition-opacity flex flex-col items-center justify-center text-white text-[10px] font-black gap-1">
									<Maximize2 class="w-4 h-4 text-amber-300" />
									<span>{i18n.isBangla ? 'বড় করুন' : 'Zoom'}</span>
								</div>
							</button>

							<!-- OTP Numeric Display -->
							<div class="flex flex-col justify-center pr-1 sm:pr-3 min-w-[120px]">
								<div class="flex items-center gap-1.5 text-[11px] font-black uppercase tracking-wider text-slate-500 dark:text-slate-400">
									<QrCode class="w-3.5 h-3.5 text-amber-500" />
									<span>OTP Code</span>
								</div>
								<span
									class="text-3xl sm:text-4xl font-black font-mono tracking-widest text-amber-600 dark:text-amber-400 mt-0.5"
									data-testid="delivery-otp-display"
								>
									{order.delivery_otp || '----'}
								</span>
								<span class="text-[10px] text-slate-400 dark:text-slate-500 font-semibold mt-0.5">
									{i18n.isBangla ? 'স্ক্যান বা ওটিপি প্রদান করুন' : 'Scan QR or tell OTP'}
								</span>
							</div>
						</div>
					</div>
				</div>

				<div class="p-6">
					<h3 class="text-xs font-bold text-slate-500 uppercase tracking-wider mb-6">
						{t('live_delivery_progress')}
					</h3>

					<div class="relative">
						<div class="grid grid-cols-2 md:grid-cols-6 gap-4">
							{#each STATUS_STEPS as step}
								{@const stepState = getStepStatus(step.key, order.status)}
								{@const StepIcon = step.icon}
								<div class="flex flex-col items-center text-center space-y-2 relative">
									<div
										class="w-12 h-12 rounded-2xl flex items-center justify-center transition-all duration-300 {
											stepState === 'completed'
												? 'bg-emerald-500 text-white shadow-md shadow-emerald-500/20'
												: stepState === 'current'
													? 'bg-[#00EB79] text-[#04110D] shadow-lg shadow-violet-500/30 scale-105 ring-4 ring-violet-100'
													: 'bg-slate-100 dark:bg-slate-800 text-slate-400 border border-slate-200 dark:border-slate-700'
										}"
									>
										{#if stepState === 'completed'}
											<CheckCircle2 class="w-6 h-6" />
										{:else}
											<StepIcon class="w-5 h-5 {stepState === 'current' ? 'animate-pulse' : ''}" />
										{/if}
									</div>

									<div>
										<p
											class="text-xs font-bold {
												stepState === 'current'
													? 'text-[#00EB79]'
													: stepState === 'completed'
														? 'text-emerald-700'
														: 'text-slate-500'
											}"
										>
											{step.title}
										</p>
										<p class="text-[10px] text-slate-400 mt-0.5 leading-tight line-clamp-2">
											{step.desc}
										</p>
									</div>
								</div>
							{/each}
						</div>
					</div>
				</div>
			</Card>

			<Card class="rounded-2xl border-slate-200/80 shadow-sm bg-white dark:bg-slate-900 overflow-hidden">
				<CardHeader class="pb-3 border-b border-slate-100 dark:border-slate-800">
					<CardTitle class="text-base font-bold text-slate-900 dark:text-white flex items-center justify-between">
						<div class="flex items-center gap-2">
							<MapPin class="w-4 h-4 text-[#00EB79]" />
							<span>{t('delivery_route_live_tracking')}</span>
						</div>
						<Badge variant="outline" class="text-xs text-emerald-700 border-emerald-300 bg-emerald-50">
							<span class="w-2 h-2 rounded-full bg-emerald-500 mr-1.5 animate-ping"></span>
							{t('gps_connected')}
						</Badge>
					</CardTitle>
				</CardHeader>
				<CardContent class="p-4 sm:p-6">
					<LeafletMap
						center={mapCenter}
						zoom={14}
						markers={trackingMarkers}
						polyline={trackingPolyline}
						height="h-72 sm:h-80"
						fitBounds={true}
					/>

					<div class="grid grid-cols-1 sm:grid-cols-2 gap-4 mt-4 pt-4 border-t border-slate-100 dark:border-slate-800">
						<div class="flex items-start gap-3">
							<div class="w-8 h-8 rounded-lg bg-violet-50 text-[#00EB79] flex items-center justify-center shrink-0">
								<MapPin class="w-4 h-4" />
							</div>
							<div>
								<p class="text-xs font-bold text-slate-800 dark:text-slate-200">
									{t('delivery_address')}
								</p>
								<p class="text-xs text-slate-600 dark:text-slate-400 mt-0.5">{order.delivery_address}</p>
								{#if order.delivery_notes}
									<p class="text-[11px] text-amber-700 dark:text-amber-400 italic mt-0.5">
										{t('note')} "{order.delivery_notes}"
									</p>
								{/if}
							</div>
						</div>

						<div class="flex items-start gap-3">
							<div class="w-8 h-8 rounded-lg bg-emerald-50 text-emerald-600 flex items-center justify-center shrink-0">
								<Bike class="w-4 h-4" />
							</div>
							<div class="flex-1">
								<p class="text-xs font-bold text-slate-800 dark:text-slate-200">
									{t('delivery_partner')}
								</p>
								<p class="text-xs text-slate-600 dark:text-slate-400 mt-0.5">
									{order.rider_id
										? (i18n.isBangla ? `কাজী এক্সপ্রেস রাইডার (#${order.rider_id.slice(0, 6)})` : `KAZI Express Rider (#${order.rider_id.slice(0, 6)})`)
										: (t('searching_for_nearby_rider'))}
								</p>
								{#if riderLocation}
									<p class="text-[10px] font-mono text-emerald-600 mt-0.5">
										{t('live_gps_149')} {riderLocation.lat.toFixed(4)}, {riderLocation.lng.toFixed(4)}
									</p>
								{/if}
							</div>
						</div>
					</div>

					<div class="mt-4 pt-4 border-t border-slate-100 dark:border-slate-800 flex flex-wrap items-center justify-between gap-3">
						{#if order.status !== 'CANCELLED'}
							<div class="flex items-center gap-2 flex-wrap">
								<span class="text-xs font-bold text-slate-700 dark:text-slate-300">
									{t('tip_rider')}
								</span>
								{#each [20, 50, 100] as amt}
									<button
										type="button"
										disabled={tipping}
										onclick={() => handleAddTip(amt)}
										class="px-2.5 py-1 rounded-lg text-xs font-bold border border-violet-200 bg-violet-50 hover:bg-violet-100 text-[#00EB79] transition-colors cursor-pointer"
									>
										+৳{amt}
									</button>
								{/each}
								{#if order.tip_amount && order.tip_amount > 0}
									<span class="text-xs font-semibold text-emerald-600">
										({t('total_tip')} ৳{order.tip_amount})
									</span>
								{/if}
							</div>
						{/if}

						{#if canCancel}
							<Button
								variant="outline"
								size="sm"
								disabled={cancelling}
								onclick={handleCancelOrder}
								class="rounded-xl text-xs font-bold text-rose-600 border-rose-200 hover:bg-rose-50 cursor-pointer"
							>
								{cancelling
									? (t('cancelling'))
									: (t('ord_detail_btn_cancel'))}
							</Button>
						{/if}
					</div>

					{#if order.delivery_photo_url}
						<div class="mt-4 pt-4 border-t border-slate-100 dark:border-slate-800">
							<p class="text-xs font-bold text-emerald-700 mb-2">
								{t('delivery_proof_photo')}
							</p>
							<img src={order.delivery_photo_url} alt="Delivery proof" class="w-48 h-32 object-cover rounded-xl border border-slate-200" />
						</div>
					{/if}
				</CardContent>
			</Card>

			<Card class="rounded-2xl border-slate-200/80 shadow-sm bg-white dark:bg-slate-900 overflow-hidden">
				<CardHeader class="pb-3 border-b border-slate-100 dark:border-slate-800">
					<CardTitle class="text-base font-bold text-slate-900 dark:text-white flex items-center justify-between">
						<span>{t('order_items_invoice_summary')}</span>
						<Badge variant="outline" class="text-xs font-mono">
							{t('payment_13')} {order.payment_method} ({order.payment_status})
						</Badge>
					</CardTitle>
				</CardHeader>
				<CardContent class="p-0">
					<Table.Root>
						<Table.TableHeader>
							<Table.TableRow class="bg-slate-50/70 hover:bg-slate-50/70">
								<Table.TableHead class="text-xs font-bold text-slate-700 dark:text-slate-300">{t('item')}</Table.TableHead>
								<Table.TableHead class="text-xs font-bold text-slate-700 dark:text-slate-300 text-center">{t('ord_detail_col_qty')}</Table.TableHead>
								<Table.TableHead class="text-xs font-bold text-slate-700 dark:text-slate-300 text-right">{t('price')}</Table.TableHead>
								<Table.TableHead class="text-xs font-bold text-slate-700 dark:text-slate-300 text-right">{t('total')}</Table.TableHead>
							</Table.TableRow>
						</Table.TableHeader>
						<Table.TableBody>
							{#if order.items && order.items.length > 0}
								{#each order.items as item}
									<Table.TableRow>
										<Table.TableCell class="py-3.5">
											<p class="text-xs font-bold text-slate-900 dark:text-white">{item.item_name}</p>
											{#if item.notes}
												<p class="text-[11px] text-slate-500 italic mt-0.5">"{item.notes}"</p>
											{/if}
											{#if item.addons && item.addons.length > 0}
												<div class="flex flex-wrap gap-1 mt-1">
													{#each item.addons as addon}
														<span class="text-[10px] bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-400 px-1.5 py-0.5 rounded">
															+ {addon.addon_name} (৳{addon.price})
														</span>
													{/each}
												</div>
											{/if}
										</Table.TableCell>
										<Table.TableCell class="text-xs text-center font-mono py-3.5">
											{item.quantity}
										</Table.TableCell>
										<Table.TableCell class="text-xs text-right font-mono py-3.5">
											৳{item.unit_price}
										</Table.TableCell>
										<Table.TableCell class="text-xs text-right font-bold font-mono py-3.5 text-slate-900 dark:text-white">
											৳{item.total_price}
										</Table.TableCell>
									</Table.TableRow>
								{/each}
							{:else}
								<Table.TableRow>
									<Table.TableCell colspan={4} class="text-center py-6 text-xs text-slate-400">
										{t('no_item_details_available')}
									</Table.TableCell>
								</Table.TableRow>
							{/if}
						</Table.TableBody>
					</Table.Root>

					<div class="p-6 bg-slate-50/70 dark:bg-slate-800/40 border-t border-slate-100 dark:border-slate-800 space-y-2">
						<div class="flex justify-between text-xs text-slate-600 dark:text-slate-400">
							<span>{t('items_subtotal')}</span>
							<span class="font-mono">৳{order.items_total}</span>
						</div>
						<div class="flex justify-between text-xs text-slate-600 dark:text-slate-400">
							<span>{t('delivery_fee_label')}</span>
							<span class="font-mono">{order.delivery_fee === 0 ? (t('co_free')) : `৳${order.delivery_fee}`}</span>
						</div>
						<div class="flex justify-between text-xs text-slate-600 dark:text-slate-400">
							<span>{t('platform_fee_150')}</span>
							<span class="font-mono">৳{order.platform_fee}</span>
						</div>
						{#if order.discount_amount > 0}
							<div class="flex justify-between text-xs text-emerald-600 font-bold">
								<span>{i18n.isBangla ? `কুপন ডিসকাউন্ট (${order.coupon_code}):` : `Coupon Discount (${order.coupon_code}):`}</span>
								<span class="font-mono">-৳{order.discount_amount}</span>
							</div>
						{/if}
						<Separator class="my-2 bg-slate-200 dark:bg-slate-700" />
						<div class="flex justify-between text-sm font-black text-slate-900 dark:text-white">
							<span>{t('grand_total_151')}</span>
							<span class="font-mono text-base text-[#00EB79]">৳{order.grand_total}</span>
						</div>
					</div>
				</CardContent>
			</Card>

			{#if order.status_logs && order.status_logs.length > 0}
				<Card class="rounded-2xl border-slate-200/80 shadow-sm bg-white dark:bg-slate-900 overflow-hidden">
					<CardHeader class="pb-3 border-b border-slate-100 dark:border-slate-800">
						<CardTitle class="text-sm font-bold text-slate-900 dark:text-white flex items-center gap-2">
							<Clock class="w-4 h-4 text-slate-500" />
							<span>{t('order_activity_timeline')}</span>
						</CardTitle>
					</CardHeader>
					<CardContent class="p-6">
						<div class="space-y-4">
							{#each order.status_logs as log}
								<div class="flex items-start gap-3">
									<div class="w-2 h-2 rounded-full bg-[#00EB79] mt-1.5 shrink-0"></div>
									<div class="flex-1">
										<div class="flex items-center justify-between">
											<span class="text-xs font-bold text-slate-800 dark:text-white">{log.new_status}</span>
											<span class="text-[10px] text-slate-400 font-mono">
												{new Date(log.created_at).toLocaleTimeString(i18n.isBangla ? 'bn-BD' : 'en-US')}
											</span>
										</div>
										<p class="text-xs text-slate-600 dark:text-slate-400 mt-0.5">{log.notes}</p>
									</div>
								</div>
							{/each}
						</div>
					</CardContent>
				</Card>
			{/if}

			{#if pendingSubstitution}
				<DealSubstitutionModal
					bind:open={dealModalOpen}
					orderId={orderId || ''}
					restaurantId={order?.restaurant_id || ''}
					substitution={pendingSubstitution}
					originalItemName={originalMissingItem?.item_name}
					onActionCompleted={() => fetchOrderDetails(true)}
					onCancelWholeOrder={canCancel ? handleCancelOrder : undefined}
				/>
			{/if}

			<!-- Enlarged QR Code Modal -->
			{#if showQrModal}
				<div
					class="fixed inset-0 z-50 bg-slate-950/70 backdrop-blur-xs flex items-center justify-center p-4"
					onclick={(e) => { if (e.target === e.currentTarget) showQrModal = false; }}
					onkeydown={(e) => { if (e.key === 'Escape') showQrModal = false; }}
					role="dialog"
					aria-modal="true"
					tabindex="-1"
				>
					<div class="bg-white dark:bg-slate-900 rounded-3xl p-6 sm:p-7 max-w-sm w-full text-center shadow-2xl border border-slate-200 dark:border-slate-800 space-y-4 animate-in fade-in zoom-in-95 duration-150">
						<div class="flex items-center justify-between">
							<div class="flex items-center gap-2">
								<QrCode class="w-5 h-5 text-amber-500" />
								<h3 class="font-black text-slate-900 dark:text-white text-base">
									{i18n.isBangla ? 'ডেলিভারি ভেরিফিকেশন QR' : 'Delivery Security QR'}
								</h3>
							</div>
							<button
								type="button"
								onclick={() => (showQrModal = false)}
								class="w-8 h-8 rounded-full bg-slate-100 hover:bg-slate-200 dark:bg-slate-800 dark:hover:bg-slate-700 flex items-center justify-center text-slate-500 cursor-pointer"
							>
								<X class="w-4 h-4" />
							</button>
						</div>

						<p class="text-xs text-slate-600 dark:text-slate-400">
							{i18n.isBangla
								? 'রাইডারকে এই QR কোডটি সরাসরি স্ক্যান করতে বলুন অথবা নিচে দেওয়া ৪-সংখ্যার ওটিপি কোডটি বলুন।'
								: 'Hold this QR code up for your rider to scan, or share the 4-digit OTP below.'}
						</p>

						<div class="p-3 bg-white rounded-2xl shadow-sm border border-slate-200 inline-block mx-auto">
							<canvas bind:this={qrModalCanvas} class="w-[200px] h-[200px] mx-auto rounded-lg block"></canvas>
						</div>

						<div class="bg-amber-50 dark:bg-amber-950/30 p-3 rounded-2xl border border-amber-200 dark:border-amber-800/50 flex items-center justify-between">
							<div class="text-left">
								<p class="text-[10px] uppercase font-bold text-amber-700 dark:text-amber-400">Delivery Security OTP</p>
								<p class="text-2xl font-black font-mono tracking-widest text-amber-600 dark:text-amber-400">
									{order.delivery_otp || '----'}
								</p>
							</div>
							<button
								type="button"
								onclick={copyOtp}
								class="px-3 py-1.5 rounded-xl bg-amber-500 hover:bg-amber-600 text-white font-bold text-xs flex items-center gap-1.5 shadow-sm cursor-pointer"
							>
								{#if otpCopied}
									<Check class="w-3.5 h-3.5" />
									<span>{i18n.isBangla ? 'কপি হয়েছে' : 'Copied'}</span>
								{:else}
									<Copy class="w-3.5 h-3.5" />
									<span>{i18n.isBangla ? 'কপি' : 'Copy'}</span>
								{/if}
							</button>
						</div>

						<Button
							variant="outline"
							class="w-full rounded-xl text-xs font-bold"
							onclick={() => (showQrModal = false)}
						>
							{i18n.isBangla ? 'বন্ধ করুন' : 'Close'}
						</Button>
					</div>
				</div>
			{/if}
		{/if}
	</div>
</div>
