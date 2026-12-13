<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { api } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { cart, type CartAddon, type CartItemModifier } from '$lib/stores/cart.svelte';
	import { callStore } from '$lib/stores/call.svelte';
	import { floatingSlot } from '$lib/actions/floating-slot';
	import { pixel } from '$lib/utils/pixel';
	import { normalizeStatus } from '$lib/utils';
	import { ws } from '$lib/stores/ws.svelte';
	import { i18n, formatPrice, t} from '$lib/i18n/index.svelte.js';
	import { calculateDistanceKm, formatEtaLabel, formatDistanceLabel } from '$lib/utils/delivery-eta';
	import { userLocation } from '$lib/stores/location.svelte';
	import { country } from '$lib/stores/country.svelte';
	import { getCountryPlaceholders } from '$lib/utils/country-placeholders';
	import LeafletMap, { type MapMarker } from '$lib/components/map/leaflet-map.svelte';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Separator } from '$lib/components/ui/separator/index.js';
	import * as Table from '$lib/components/ui/table/index.js';
	import { toast } from 'svelte-sonner';
	import { showDesktopNotification } from '$lib/utils/desktop-notification';
	import DealSubstitutionModal from './DealSubstitutionModal.svelte';
	import Phase3PostOrderControls from './Phase3PostOrderControls.svelte';
	import OrderLiveChatDrawer from '$lib/components/orders/OrderLiveChatDrawer.svelte';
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
		ScanLine,
		Receipt,
		Zap,
		ShieldCheck,
		Lock,
		Headphones,
		Store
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
		estimated_delivery_min?: number;
		estimated_delivery_max?: number;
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
		currency?: string;
		country_code?: string;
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
	let showLiveMap = $state(false);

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
	let reordering = $state(false);
	let isOrderDelivered = $derived(
		Boolean(order && ['DELIVERED', 'COMPLETED'].includes(String(order.status).toUpperCase()))
	);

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

	const isRiderConfirmed = $derived(
		Boolean(order && (order.rider || order.rider_id))
	);

	let canCancel = $derived(
		order && !isRiderConfirmed ? ['PLACED', 'ACCEPTED_BY_RESTAURANT'].includes(order.status) : false
	);

	let isNewOrder = $derived(page.url.searchParams.get('new') === '1');

	// Delivery Security QR & OTP (Tap to reveal code like Ride)
	// Only unlocked once the rider is actually heading to the customer —
	// showing it earlier (e.g. right after order placement) lets anyone
	// with the order link see the delivery OTP before a rider even exists.
	const OTP_UNLOCK_STATUSES = ['PICKED_UP', 'ON_THE_WAY', 'ARRIVED'];
	let qrCanvas = $state<HTMLCanvasElement | null>(null);
	let showOtpCode = $state(false);
	let otpCopied = $state(false);
	let otpUnlocked = $derived(order ? OTP_UNLOCK_STATUSES.includes(order.status) : false);

	function copyOtp() {
		if (!order?.delivery_otp) return;
		navigator.clipboard.writeText(order.delivery_otp).then(() => {
			otpCopied = true;
			toast.success(t('ui_otp_copied_to_clipboard'));
			setTimeout(() => {
				otpCopied = false;
			}, 2000);
		}).catch(() => {
			toast.error('Failed to copy');
		});
	}

	$effect(() => {
		const otp = order?.delivery_otp;
		if (otp && qrCanvas && otpUnlocked) {
			QRCode.toCanvas(qrCanvas, `KAZI-PIN:${otp}`, {
				width: 150,
				margin: 1,
				color: { dark: '#04110D', light: '#ffffff' },
				errorCorrectionLevel: 'H'
			}).catch((err) => {
				console.error('Failed to generate order QR code:', err);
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
				const tipFmt = formatPrice(amount, order.currency || country.currencyCode);
				toast.success(
					t('ui_added_tip_for_your_rider_thank_you', { p0: tipFmt })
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

	async function handleReorder() {
		if (!order) return;
		reordering = true;
		try {
			const res = await api.post<{
				restaurant_id: string;
				merchant_name?: string;
				items?: Array<{
					id: string;
					product_id?: string;
					item_name: string;
					quantity: number;
					unit_price: number;
					addons?: any[];
					selected_addons?: any[];
					modifiers?: any[];
				}>;
			}>(`/orders/${order.id}/reorder`, {});
			if (res.success && res.data && res.data.items && res.data.items.length > 0) {
				cart.clear();
				const restId = res.data.restaurant_id || order.restaurant_id || '';
				const restName = res.data.merchant_name || restaurant?.name || order.merchant_name || t('restaurant');
				for (const itm of res.data.items) {
					const rawAddons =
						Array.isArray(itm.addons) && itm.addons.length > 0
							? itm.addons
							: Array.isArray(itm.selected_addons) && itm.selected_addons.length > 0
								? itm.selected_addons
								: [];
					const normalizedAddons: CartAddon[] = rawAddons
						.map((a: any) => ({
							id: String(a.id || a.addon_id || a.option_id || a.addon_name || a.name || ''),
							name: String(a.name || a.addon_name || a.option_name || ''),
							price: Number(a.price ?? a.unit_price ?? 0),
							...(a.quantity != null ? { quantity: Number(a.quantity) } : {})
						}))
						.filter((a: CartAddon) => a.name);

					const rawModifiers = Array.isArray(itm.modifiers) ? itm.modifiers : [];
					const normalizedModifiers: CartItemModifier[] = rawModifiers
						.filter((m: any) => m && typeof m === 'object' && Array.isArray(m.options))
						.map((m: any) => ({
							group_id: String(m.group_id || m.id || ''),
							group_name: String(m.group_name || m.name || ''),
							option_ids: Array.isArray(m.option_ids)
								? m.option_ids.map(String)
								: m.options.map((o: any) => String(o.id || '')),
							options: m.options.map((o: any) => ({
								id: String(o.id || ''),
								name: String(o.name || o.option_name || ''),
								price: Number(o.price ?? 0)
							}))
						}));

					if (normalizedAddons.length === 0 && rawModifiers.length > 0 && normalizedModifiers.length === 0) {
						for (const m of rawModifiers) {
							if (m && (m.name || m.addon_name || m.option_name)) {
								normalizedAddons.push({
									id: String(m.id || m.option_id || m.name || ''),
									name: String(m.name || m.addon_name || m.option_name || ''),
									price: Number(m.price ?? 0),
									...(m.quantity != null ? { quantity: Number(m.quantity) } : {})
								});
							}
						}
					}

					cart.addItem(
						restId,
						restName,
						{ id: itm.product_id || itm.id, name: itm.item_name, price: itm.unit_price },
						itm.quantity,
						normalizedAddons,
						normalizedModifiers
					);
				}
				toast.success(t('all_items_from_your_previous_order_added_to_cart'));
				await goto('/cart');
			} else {
				toast.error(t('could_not_add_items_from_this_order_to_cart'));
			}
		} catch {
			toast.error(t('failed_to_reorder'));
		} finally {
			reordering = false;
		}
	}

	const STATUS_STEPS = $derived([
		{ key: 'PLACED', title: 'Order Placed', desc: 'Your order has been received', icon: Clock },
		{ key: 'ACCEPTED_BY_RESTAURANT', title: 'Accepted', desc: 'Restaurant kitchen confirmed', icon: CookingPot },
		{ key: 'PREPARING', title: 'Preparing', desc: 'Cooking & packing your meal', icon: UtensilsCrossed },
		{ key: 'RIDER_ASSIGNED', title: 'Rider Ready', desc: 'Delivery partner assigned', icon: Bike },
		{ key: 'PICKED_UP', title: 'On the Way', desc: 'Rider is heading to you', icon: Bike },
		{ key: 'DELIVERED', title: 'Delivered', desc: 'Order delivered safely', icon: CheckCircle2 }
	]);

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

				// If customer was redirected back from an online payment gateway (bKash, SSLCommerz)
				if (typeof window !== 'undefined') {
					const params = page.url.searchParams;
					const isSuccessPayment =
						params.get('payment') === 'success' ||
						params.get('status') === 'success' ||
						params.get('paid') === 'true';
					const storageKey = `kazi_tracked_purchase_${order.id}`;
					if (isSuccessPayment && !sessionStorage.getItem(storageKey)) {
						sessionStorage.setItem(storageKey, '1');
						pixel.trackPurchase({
							orderId: order.id,
							orderNumber: order.order_number,
							total: (order.grand_total || 0) / 100,
							items: (order.items || []).map((i) => ({
								id: i.id,
								name: i.item_name,
								price: (i.unit_price || 0) / 100,
								quantity: i.quantity || 1
							})),
							email: auth.user?.email || undefined,
							phone: auth.user?.phone || undefined
						});
					}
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

	// Customer SOS state
	let showSosModal = $state(false);
	let triggeringSos = $state(false);
	let sosTriggered = $state(false);
	let sosEmergencyNumbers = $state<{ police: string; next_of_kin: string; control_center: string }>({
		police: '999',
		next_of_kin: (auth.user as any)?.next_of_kin_phone || '',
		control_center: getCountryPlaceholders(country.code, country.current).supportHotline.display
	});

	async function triggerCustomerSos() {
		if (!order) return;
		triggeringSos = true;
		try {
			const res = await api.post<{
				sos?: any;
				emergency_numbers?: { police: string; next_of_kin: string; control_center: string };
			}>(`/orders/${order.id}/sos`, {
				order_id: order.id,
				latitude: userLocation.lat || 0,
				longitude: userLocation.lng || 0,
				sos_type: 'emergency'
			});
			if (res.success) {
				sosTriggered = true;
				if (res.data?.emergency_numbers) {
					sosEmergencyNumbers = res.data.emergency_numbers;
				}
				toast.success('SOS alert sent to Control Center & Next of Kin');
			} else {
				toast.error(res.error || 'Failed to send SOS alert');
			}
		} catch {
			toast.error('Failed to send SOS alert');
		} finally {
			triggeringSos = false;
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
				toast.info(t('ui_order_status_updated', { p0: newStatus }));
		showDesktopNotification(
			t('ui_order_update', { p0: newStatus }),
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

	// Mid-Order Dynamic Dispatch (Delivery Address Change)
	let showChangeAddressModal = $state(false);
	let newAddress = $state('');
	let newLat = $state(country.current.default_lat);
	let newLng = $state(country.current.default_lng);
	let pinConfirmed = $state(false);
	let changingAddress = $state(false);

	let addressDeltaKm = $derived.by(() => {
		if (!order?.delivery_lat || !order?.delivery_lng) return 0;
		return calculateDistanceKm(order.delivery_lat, order.delivery_lng, newLat, newLng);
	});
	let addressExtraMinutes = $derived(addressDeltaKm >= 0.05 ? Math.ceil(addressDeltaKm * 3) : 0);
	let addressExtraCharge = $derived(
		addressDeltaKm >= 0.05 ? Math.round(addressDeltaKm * 15) + addressExtraMinutes * 2 : 0
	);
	let addressNewEta = $derived(
		(order?.estimated_delivery_min ? order.estimated_delivery_min + 2 : 30) + addressExtraMinutes
	);

	function openChangeAddressModal() {
		newAddress = order?.delivery_address || '';
		newLat = order?.delivery_lat || country.current.default_lat;
		newLng = order?.delivery_lng || country.current.default_lng;
		pinConfirmed = false;
		showChangeAddressModal = true;
	}

	async function submitChangeAddress() {
		if (!order || !newAddress.trim() || !pinConfirmed) return;
		changingAddress = true;
		try {
			const res = await api.post<{
				new_address: string;
				new_lat: number;
				new_lng: number;
				new_delivery_fee: number;
				new_total_amount: number;
				estimated_delivery_min?: number;
				estimated_delivery_max?: number;
			}>(`/orders/${order.id}/change-address`, {
				new_address: newAddress.trim(),
				new_lat: newLat,
				new_lng: newLng,
				pin_confirmed: true
			});
			if (!res.success || !res.data) throw new Error(res.error || res.message);
			const changed = res.data;
			order = {
				...order,
				delivery_address: changed.new_address,
				delivery_lat: changed.new_lat,
				delivery_lng: changed.new_lng,
				delivery_fee: changed.new_delivery_fee,
				grand_total: changed.new_total_amount,
				estimated_delivery_min: changed.estimated_delivery_min ?? order.estimated_delivery_min,
				estimated_delivery_max: changed.estimated_delivery_max ?? order.estimated_delivery_max
			};
			showChangeAddressModal = false;
			toast.success('Delivery address updated! Driver and merchant have been notified.');
		} catch (e: unknown) {
			const msg = e instanceof Error ? e.message : 'Failed to update delivery address';
			toast.error(msg);
		} finally {
			changingAddress = false;
		}
	}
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
				<a href="/orders/{orderId}/invoice" target="_blank" rel="noopener noreferrer">
					<Button variant="outline" size="sm" class="rounded-xl border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-300 hover:bg-slate-50 dark:bg-slate-800 h-9 gap-1.5 hover:border-emerald-500 hover:text-emerald-600">
						<Receipt class="w-3.5 h-3.5 text-emerald-600 dark:text-emerald-400" />
						<span class="text-xs font-semibold">{t('view_invoice')}</span>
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

		{#if isNewOrder && order}
			<div class="p-6 rounded-3xl bg-linear-to-r from-emerald-600 via-[#00EB79] to-teal-500 text-[#04110D] shadow-xl space-y-3 animate-in fade-in zoom-in-95 duration-500 relative overflow-hidden">
				<div class="flex items-center justify-between gap-4 flex-wrap relative z-10">
					<div class="flex items-center gap-3.5">
						<div class="w-12 h-12 rounded-2xl bg-white text-[#04110D] flex items-center justify-center font-black shadow-md shrink-0">
							<Sparkles class="w-6 h-6 text-emerald-600" />
						</div>
						<div>
							<h2 class="text-xl sm:text-2xl font-black tracking-tight">
								{t('ui_thank_you_your_order_is_placed')}
							</h2>
							<p class="text-xs font-semibold text-emerald-950/80">
								{t('ui_order_is_confirmed_track_live_kitchen_prep', { p0: order.order_number })}
							</p>
						</div>
					</div>
					<div class="flex items-center gap-2">
						<Badge class="bg-white/90 text-emerald-900 border-none font-black text-xs px-3 py-1 shadow-xs">
							{t('ui_live_tracking_active')}
						</Badge>
					</div>
				</div>
			</div>
		{/if}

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
				<div class="p-4 sm:p-5 rounded-3xl bg-linear-to-r from-purple-600 via-indigo-600 to-[#5B4DFF] text-white flex flex-col sm:flex-row items-start sm:items-center justify-between gap-4 shadow-xl shadow-purple-500/20 border border-purple-300/30">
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
								{`Special discount deal proposed for '${originalMissingItem?.item_name || 'missing item'}'.`}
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

			<!-- THANK YOU & ORDER CONFIRMED CELEBRATION HERO -->
			<div class="relative overflow-hidden rounded-3xl bg-linear-to-r from-emerald-600 via-teal-700 to-[#00EB79] text-white p-6 sm:p-7 shadow-xl shadow-emerald-900/20 border border-emerald-400/30 animate-in fade-in zoom-in-95 duration-300">
				<!-- Ambient Glow Accents -->
				<div class="absolute -right-8 -top-8 w-40 h-40 bg-white/10 rounded-full blur-2xl pointer-events-none"></div>
				<div class="absolute right-12 bottom-0 w-24 h-24 bg-emerald-400/20 rounded-full blur-xl pointer-events-none"></div>

				<div class="relative z-10 flex flex-col md:flex-row items-start md:items-center justify-between gap-6">
					<div class="space-y-2">
						<div class="inline-flex items-center gap-2 px-3 py-1 rounded-full bg-white/20 text-white text-xs font-black backdrop-blur-md border border-white/20">
							<Sparkles class="w-3.5 h-3.5 text-amber-300 animate-pulse" />
							<span>{t('ui_order_placed_successfully_2')}</span>
						</div>
						<h2 class="text-2xl sm:text-3xl font-black tracking-tight text-white">
							{t('ui_thank_you_your_meal_is_being_prepared')}
						</h2>
						<p class="text-xs sm:text-sm text-emerald-50 max-w-xl leading-relaxed">
							{t('ui_your_order_has_been_transmitted_to_the_kit')}
						</p>
					</div>

					<!-- Big Live ETA & Kitchen Status -->
					<div class="bg-black/25 backdrop-blur-md rounded-2xl p-4 border border-white/20 flex flex-col items-center md:items-end text-center md:text-right shrink-0 w-full md:w-auto shadow-inner">
						<span class="text-[10px] font-bold uppercase tracking-wider text-emerald-200">
							{t('ui_estimated_delivery_time')}
						</span>
						<p class="text-2xl font-black text-white font-mono flex items-center gap-1.5 mt-0.5">
							<Clock class="w-5 h-5 text-amber-300" />
							<span>{liveEta ? formatEtaLabel(liveEta.min, liveEta.max, true) : `~${order.prep_time_minutes || 25} ${t('mins_98')}`}</span>
						</p>
						<div class="flex items-center gap-2 mt-2 pt-2 border-t border-white/10 text-[10px] text-emerald-100 font-bold">
							<span class="w-2 h-2 rounded-full bg-[#00EB79] animate-ping"></span>
							<span>{t('ui_live_kitchen_sync_active')}</span>
						</div>
					</div>
				</div>

				<!-- 3 Trust Guarantees -->
				<div class="grid grid-cols-3 gap-2.5 mt-5 pt-5 border-t border-white/15 text-[11px]">
					<div class="flex items-center gap-2">
						<span class="w-6 h-6 rounded-lg bg-white/20 flex items-center justify-center shrink-0"><UtensilsCrossed class="w-3.5 h-3.5 text-white" /></span>
						<span class="font-bold text-white truncate">{t('ui_lbl_100_fresh_hot')}</span>
					</div>
					<div class="flex items-center gap-2">
						<span class="w-6 h-6 rounded-lg bg-white/20 flex items-center justify-center shrink-0"><Zap class="w-3.5 h-3.5 text-white" /></span>
						<span class="font-bold text-white truncate">{t('ui_on_time_guarantee')}</span>
					</div>
					<div class="flex items-center gap-2">
						<span class="w-6 h-6 rounded-lg bg-white/20 flex items-center justify-center shrink-0"><ShieldCheck class="w-3.5 h-3.5 text-white" /></span>
						<span class="font-bold text-white truncate">{t('ui_hygiene_verified')}</span>
					</div>
				</div>
			</div>

			<Card class="rounded-2xl border-slate-200/80 shadow-sm bg-white dark:bg-slate-900 overflow-hidden">
				<div class="bg-linear-to-r from-violet-600 to-indigo-700 px-6 py-5 text-white">
					<div class="flex flex-wrap items-center justify-between gap-4">
						<div>
							<div class="flex items-center gap-2">
								<span class="text-xs font-semibold text-white/80 uppercase tracking-wider">
									{t('order_number')}
								</span>
								<Badge class="bg-white/20 hover:bg-white/30 text-white font-mono text-xs border-0">
									#{order.order_number}
								</Badge>
							</div>
							<h2 class="text-xl sm:text-2xl font-black mt-1">
								{restaurant?.name || order.merchant_name || (t('restaurant_is_preparing_your_order'))}
							</h2>
							<p class="text-xs text-white/85 flex items-center gap-1.5 mt-1">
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
								<p class="text-[11px] text-white/80">
									{formatDistanceLabel(liveEta.distanceKm)}
									{t('minv_badge_low')}
								</p>
							{/if}
							{#if Number(order.eta_extra_minutes) > 0}
								<p class="text-[11px] font-bold text-amber-300 mt-1">
									{t('ui_store_is_busy_about_min', { p0: order.eta_extra_minutes })}
								</p>
							{/if}
							{#if Number(order.eta_extended_minutes) > 0}
								<p class="text-[11px] font-bold text-sky-300 mt-1 inline-flex items-center justify-end gap-1">
									<Clock class="w-3.5 h-3.5 shrink-0" />
									<span>{t('ui_delivery_time_extended_by_min', { p0: order.eta_extended_minutes })}</span>
								</p>
								{#if order.eta_extension_reason}
									<p class="text-[10px] text-sky-200/70 mt-0.5">
										{t('reason')} {order.eta_extension_reason}
									</p>
								{/if}
							{/if}
							<p class="text-xs text-white/80 mt-2">
								{t('ui_est_prep_time_min', { p0: order.prep_time_minutes || 25 })}
							</p>
						</div>
					</div>
				</div>

				<!-- Contextual Free Live Call Strip (Module 1 & Module 2: Support, Store & Masked Rider Call) -->
				<div class="flex flex-wrap items-center justify-between gap-3 border-b border-slate-200/80 dark:border-slate-800 bg-slate-50/90 dark:bg-slate-900/70 px-5 py-3.5 sm:px-6">
					<div class="flex items-center gap-2 text-xs font-bold text-slate-700 dark:text-slate-200">
						<span class="w-2 h-2 rounded-full bg-[#00EB79] animate-pulse"></span>
						<span>
							{t('ui_free_in_app_hd_call_order_context_auto_att')}
						</span>
					</div>
					<div class="flex flex-wrap items-center gap-2">
						{#if auth.isLoggedIn}
							<OrderLiveChatDrawer orderId={order.id} orderNumber={order.order_number} roleHint="customer" />
						{:else}
							<a
								href="/auth/login?redirect={encodeURIComponent(`/orders/track/${order.id}`)}"
								class="inline-flex items-center gap-1.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 px-3 py-1.5 text-xs font-bold text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-700"
							>
								<span>Sign in to chat with rider/store</span>
							</a>
						{/if}
						{#if callStore.policy.master_enabled && callStore.policy.allow_customer_to_support}
						<button
							type="button"
							onclick={() =>
								callStore.startCall({
									caller_name: auth.user?.full_name || 'Customer',
									caller_phone: auth.user?.phone || '',
									caller_role: 'customer',
									target_type: 'admin',
									target_name: 'KAZI Support',
									order_id: order!.id,
									order_ref: order!.order_number,
									topic: `Order #${order!.order_number} (${order!.status})`
								})}
							disabled={callStore.callState !== 'idle'}
							class="inline-flex h-9 items-center gap-1.5 rounded-xl bg-[#04110D] hover:bg-slate-800 text-[#00EB79] border border-[#00EB79]/40 px-3.5 text-xs font-black shadow-xs cursor-pointer disabled:opacity-50 transition-colors"
						>
							<Headphones class="w-3.5 h-3.5" />
							<span>{t('ui_call_support')}</span>
						</button>
						{/if}

						{#if order.restaurant_id && callStore.policy.master_enabled && callStore.policy.allow_customer_to_merchant_order}
							<button
								type="button"
								onclick={() =>
									callStore.startCall({
										caller_name: auth.user?.full_name || 'Customer',
										caller_phone: auth.user?.phone || '',
										caller_role: 'customer',
										target_type: 'merchant',
										target_merchant_id: order!.restaurant_id,
										target_name: restaurant?.name || order!.merchant_name || 'Store',
										order_id: order!.id,
										order_ref: order!.order_number,
										topic: `Order #${order!.order_number} · Store Call`
									})}
								disabled={callStore.callState !== 'idle'}
								class="inline-flex h-9 items-center gap-1.5 rounded-xl bg-violet-600 hover:bg-violet-700 text-white px-3.5 text-xs font-bold shadow-xs cursor-pointer disabled:opacity-50 transition-colors"
							>
								<Store class="w-3.5 h-3.5" />
								<span>{t('ui_call_store')}</span>
							</button>
						{/if}

						{#if order.rider && order.rider_id && callStore.policy.master_enabled && callStore.policy.allow_customer_rider_calls && !['DELIVERED', 'CANCELLED', 'REJECTED', 'FAILED'].includes(order.status)}
							<button
								type="button"
								onclick={() =>
									callStore.startCall({
										caller_name: auth.user?.full_name || 'Customer',
										caller_phone: auth.user?.phone || '',
										caller_role: 'customer',
										target_type: 'rider',
										target_driver_id: order!.rider_id,
										target_name: order!.rider?.name || 'KAZI Rider',
										order_id: order!.id,
										order_ref: order!.order_number,
										topic: `Order #${order!.order_number} · Customer Call`
									})}
								disabled={callStore.callState !== 'idle'}
								class="inline-flex h-9 items-center gap-1.5 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white px-3.5 text-xs font-bold shadow-xs cursor-pointer disabled:opacity-50 transition-colors"
							>
								<Bike class="w-3.5 h-3.5" />
								<span>{t('ui_free_call_rider')}</span>
							</button>
						{/if}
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
						<div class="flex items-center gap-2 shrink-0">
							{#if order.rider_id && !['DELIVERED', 'CANCELLED', 'REJECTED', 'FAILED'].includes(order.status)}
								<button
									type="button"
									onclick={() =>
										callStore.startCall({
											caller_name: auth.user?.full_name || 'Customer',
											caller_phone: auth.user?.phone || '',
											caller_role: 'customer',
											target_type: 'rider',
											target_driver_id: order!.rider_id,
											target_name: order!.rider?.name || 'KAZI Rider',
											order_id: order!.id,
											order_ref: order!.order_number,
											topic: `Order #${order!.order_number} · Customer Call`
										})}
									disabled={callStore.callState !== 'idle'}
									class="inline-flex h-10 shrink-0 items-center gap-2 rounded-xl bg-emerald-600 px-4 text-xs font-black text-white shadow-sm hover:bg-emerald-700 cursor-pointer disabled:opacity-50"
								>
									<Phone class="h-4 w-4" aria-hidden="true" />
									{t('ui_free_call_masked')}
								</button>
							{/if}
							{#if order.rider.phone}
								<a
									href="tel:{order.rider.phone}"
									class="inline-flex h-10 shrink-0 items-center gap-1.5 rounded-xl border border-emerald-300 bg-white px-3 text-xs font-bold text-emerald-800 shadow-2xs hover:bg-emerald-50"
									aria-label={(t('call_your_rider')) + order.rider.name}
								>
									<Phone class="h-3.5 w-3.5" aria-hidden="true" />
									SIM
								</a>
							{/if}
						</div>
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

				<!-- Safety Delivery Security QR — Tap to reveal OTP code (Matches Ride style) -->
				{#if otpUnlocked}
					<div class="p-6 bg-amber-50/80 dark:bg-amber-950/20 border-b border-amber-200/80 dark:border-amber-900/40">
						<div class="flex flex-col sm:flex-row items-center justify-between gap-6">
							<div class="flex items-start gap-4">
								<div class="w-12 h-12 rounded-2xl bg-amber-500 text-white flex items-center justify-center shrink-0 shadow-md shadow-amber-500/20 mt-0.5">
									<ScanLine class="w-6 h-6" />
								</div>
								<div class="space-y-1">
									<div class="flex items-center gap-2 flex-wrap">
										<h3 class="text-sm font-bold text-amber-950 dark:text-amber-100 uppercase tracking-wide">
											{t('customer_delivery_security_otp')}
										</h3>
										<span class="px-2 py-0.5 text-[10px] font-bold bg-amber-200 dark:bg-amber-900/60 text-amber-900 dark:text-amber-200 rounded-full">
											{t('required')}
										</span>
									</div>
									<p class="text-xs text-amber-900/90 dark:text-amber-200/80 leading-relaxed max-w-md">
										{t('ui_let_the_rider_scan_the_qr_code_or_tap_the_')}
									</p>
									<p class="text-[11px] text-amber-700/80 dark:text-amber-300/70 font-medium">
										{showOtpCode
											? (t('ui_otp_code_revealed_tap_qr_to_hide'))
											: (t('ui_tap_qr_code_to_reveal_otp'))}
									</p>
								</div>
							</div>

							<!-- QR Canvas — tap to reveal OTP code -->
							<div class="flex flex-col items-center shrink-0">
								<button
									type="button"
									class="rounded-2xl overflow-hidden shadow-md border-2 border-amber-300 dark:border-amber-800/60 bg-white cursor-pointer transition-transform active:scale-95 relative group"
									onclick={() => (showOtpCode = !showOtpCode)}
									title={showOtpCode ? (t('ui_tap_to_hide_code')) : (t('tap_to_reveal_code'))}
									aria-label="Toggle OTP reveal"
								>
									<canvas
										bind:this={qrCanvas}
										class="block"
										style="width:150px;height:150px;"
									></canvas>
									{#if !showOtpCode}
										<div class="absolute inset-0 bg-slate-900/10 group-hover:bg-slate-900/20 transition-colors flex items-end justify-center pb-2 pointer-events-none">
											<span class="bg-amber-950/85 text-amber-100 text-[10px] font-bold px-2.5 py-0.5 rounded-full backdrop-blur-xs flex items-center gap-1 shadow-sm">
												<KeyRound class="w-3 h-3 text-amber-300" />
												{t('tap_to_reveal_code')}
											</span>
										</div>
									{/if}
								</button>

								<!-- Revealed OTP Code -->
								{#if showOtpCode && order.delivery_otp}
									<div class="flex items-center gap-2 mt-2 bg-white dark:bg-slate-900 px-4 py-2 rounded-xl border-2 border-amber-400 shadow-sm animate-in fade-in zoom-in-95 duration-150">
										<span class="text-xs font-semibold text-slate-500 uppercase">OTP:</span>
										<span class="font-mono font-black text-2xl tracking-[0.25em] text-amber-600 dark:text-amber-400" data-testid="delivery-otp-display">
											{order.delivery_otp}
										</span>
										<button
											type="button"
											onclick={copyOtp}
											class="w-8 h-8 rounded-lg bg-amber-100 hover:bg-amber-200 dark:bg-amber-900/40 text-amber-800 dark:text-amber-300 flex items-center justify-center cursor-pointer transition-colors shrink-0 ml-1"
											title="Copy OTP"
											aria-label="Copy OTP"
										>
											{#if otpCopied}
												<Check class="w-4 h-4 text-emerald-600" />
											{:else}
												<Copy class="w-4 h-4" />
											{/if}
										</button>
									</div>
								{/if}
							</div>
						</div>
					</div>
				{:else}
					<div class="p-6 bg-slate-50/80 dark:bg-slate-900/40 border-b border-slate-200/80 dark:border-slate-800" data-testid="otp-locked">
						<div class="flex items-start gap-4">
							<div class="w-12 h-12 rounded-2xl bg-slate-300 dark:bg-slate-700 text-slate-600 dark:text-slate-300 flex items-center justify-center shrink-0 mt-0.5">
								<Lock class="w-6 h-6" />
							</div>
							<div class="space-y-1">
								<h3 class="text-sm font-bold text-slate-600 dark:text-slate-300 uppercase tracking-wide">
									{t('customer_delivery_security_otp')}
								</h3>
								<p class="text-xs text-slate-500 dark:text-slate-400 leading-relaxed max-w-md">
									{t('ui_the_delivery_qr_code_and_otp_will_appear_h')}
								</p>
							</div>
						</div>
					</div>
				{/if}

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

			{#if isOrderDelivered}
				<Card class="rounded-2xl border-emerald-200 dark:border-emerald-800/60 bg-emerald-50/70 dark:bg-emerald-950/20 shadow-sm">
					<CardContent class="p-5 flex flex-col sm:flex-row sm:items-center justify-between gap-4">
						<div class="flex items-center gap-3">
							<div class="w-10 h-10 rounded-xl bg-emerald-500/15 text-emerald-600 dark:text-[#00EB79] flex items-center justify-center shrink-0">
								<CheckCircle2 class="w-5 h-5" />
							</div>
							<div>
								<h3 class="text-sm font-black text-slate-900 dark:text-white">
									Order Delivered
								</h3>
								<p class="text-xs text-slate-600 dark:text-slate-400">
									Enjoyed your order? Reorder in 1 tap or share a quick review.
								</p>
							</div>
						</div>
						<div class="flex flex-wrap items-center gap-2 shrink-0">
							<Button
								size="sm"
								disabled={reordering}
								onclick={handleReorder}
								class="h-9 px-4 rounded-xl bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] text-xs font-black gap-1.5 cursor-pointer"
							>
								<RotateCw class="w-3.5 h-3.5 {reordering ? 'animate-spin' : ''}" />
								<span>{t('reorder')}</span>
							</Button>
							<a href="/reviews?order_id={order.id}">
								<Button
									size="sm"
									variant="outline"
									class="h-9 px-4 rounded-xl border-amber-300 dark:border-amber-700 text-amber-700 dark:text-amber-300 hover:bg-amber-50 dark:hover:bg-amber-950/40 text-xs font-bold gap-1.5 cursor-pointer"
								>
									<Star class="w-3.5 h-3.5" />
									<span>Leave a Review</span>
								</Button>
							</a>
						</div>
					</CardContent>
				</Card>
			{/if}

			<Phase3PostOrderControls
				orderId={order.id}
				orderStatus={order.status}
				deliveryAddress={order.delivery_address}
				onUpdated={() => fetchOrderDetails(true)}
			/>

			<Card class="rounded-2xl border-slate-200/80 shadow-sm bg-white dark:bg-slate-900 overflow-hidden">
				<CardHeader class="pb-3 border-b border-slate-100 dark:border-slate-800">
					<CardTitle class="text-base font-bold text-slate-900 dark:text-white flex items-center justify-between flex-wrap gap-2">
						<div class="flex items-center gap-2">
							<MapPin class="w-4 h-4 text-[#00EB79]" />
							<span>{t('delivery_route_live_tracking')}</span>
						</div>
						<div class="flex items-center gap-2">
							<Button
								variant="outline"
								size="sm"
								class="rounded-xl h-8 px-3 text-xs font-bold gap-1.5 cursor-pointer border-slate-200 dark:border-slate-700 hover:border-emerald-500"
								onclick={() => (showLiveMap = !showLiveMap)}
							>
								<MapPin class="w-3.5 h-3.5 text-[#00EB79]" />
								<span>{showLiveMap ? (t('hide_map')) : (t('ui_view_route_map'))}</span>
							</Button>
							<Badge variant="outline" class="text-xs text-emerald-700 border-emerald-300 bg-emerald-50">
								<span class="w-2 h-2 rounded-full bg-emerald-500 mr-1.5 animate-ping"></span>
								{t('gps_connected')}
							</Badge>
						</div>
					</CardTitle>
				</CardHeader>
				<CardContent class="p-4 sm:p-6 space-y-4">
					{#if showLiveMap}
						<div class="transition-all duration-300 pb-2">
							<LeafletMap
								center={mapCenter}
								zoom={14}
								live={true}
								markers={trackingMarkers}
								polyline={trackingPolyline}
								height="h-72 sm:h-80"
								fitBounds={true}
							/>
						</div>
					{/if}

					<div class="grid grid-cols-1 sm:grid-cols-2 gap-4 {showLiveMap ? 'mt-4 pt-4 border-t border-slate-100 dark:border-slate-800' : ''}">
						<div class="flex items-start gap-3">
							<div class="w-8 h-8 rounded-lg bg-violet-50 text-[#00EB79] flex items-center justify-center shrink-0">
								<MapPin class="w-4 h-4" />
							</div>
							<div>
								<p class="text-xs font-bold text-slate-800 dark:text-slate-200">
									{t('delivery_address')}
								</p>
								<p class="text-xs text-slate-600 dark:text-slate-400 mt-0.5">{order.delivery_address}</p>
								{#if auth.isLoggedIn && order.order_type === 'delivery' && !['delivered', 'cancelled', 'refunded'].includes(normalizeStatus(order.status))}
									<button
										type="button"
										onclick={openChangeAddressModal}
										class="mt-1.5 inline-flex items-center gap-1 text-[11px] font-semibold text-emerald-600 hover:text-emerald-700 dark:text-emerald-400 underline underline-offset-2"
									>
										Change Delivery Address
									</button>
								{/if}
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
										? (t('ui_kazi_express_rider', { p0: order.rider_id.slice(0, 6) }))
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
								{#each ((order.currency || country.currencyCode) === 'BDT' ? [20, 50, 100] : [1, 2, 5]) as amt}
									<button
										type="button"
										disabled={tipping}
										onclick={() => handleAddTip(amt)}
										class="px-2.5 py-1 rounded-lg text-xs font-bold border border-violet-200 bg-violet-50 hover:bg-violet-100 text-[#00EB79] transition-colors cursor-pointer"
									>
										+{formatPrice(amt, order.currency || country.currencyCode)}
									</button>
								{/each}
								{#if order.tip_amount && order.tip_amount > 0}
									<span class="text-xs font-semibold text-emerald-600">
										({t('total_tip')} {formatPrice(order.tip_amount, order.currency || country.currencyCode)})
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
						{:else if order.rider_id || order.rider}
							<div class="flex items-center gap-2 p-2 px-3 rounded-xl bg-amber-50 dark:bg-amber-950/30 border border-amber-200 dark:border-amber-900/40 text-[11px] text-amber-800 dark:text-amber-300">
								<Lock class="w-3.5 h-3.5 text-amber-600 shrink-0" />
								<span>{t('ui_rider_confirmed_direct_cancellation_is_dis')}</span>
							</div>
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
					<CardTitle class="text-base font-bold text-slate-900 dark:text-white flex items-center justify-between flex-wrap gap-2">
						<div class="flex items-center gap-2">
							<span>{t('order_items_invoice_summary')}</span>
							<span class="text-xs font-mono font-bold text-slate-500 bg-slate-100 dark:bg-slate-800 px-2 py-0.5 rounded-lg border border-slate-200 dark:border-slate-700">
								{(order as any).invoice_number || `INV-KZ-${order.order_number}`}
							</span>
						</div>
						<div class="flex items-center gap-2">
							<a href="/orders/{orderId}/invoice" target="_blank" rel="noopener noreferrer">
								<Button size="sm" variant="outline" class="h-7 px-2 text-xs gap-1 border-emerald-300 text-emerald-700 dark:border-emerald-700 dark:text-emerald-300 hover:bg-emerald-50 dark:hover:bg-emerald-950/40">
									<Receipt class="w-3.5 h-3.5" />
									<span>{t('ui_invoice_pdf')}</span>
								</Button>
							</a>
							<Badge variant="outline" class="text-xs font-mono">
								{t('payment_13')} {order.payment_method} ({order.payment_status})
							</Badge>
						</div>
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
															+ {addon.addon_name} ({formatPrice(addon.price, order.currency || country.currencyCode)})
														</span>
													{/each}
												</div>
											{/if}
										</Table.TableCell>
										<Table.TableCell class="text-xs text-center font-mono py-3.5">
											{item.quantity}
										</Table.TableCell>
										<Table.TableCell class="text-xs text-right font-mono py-3.5">
											{formatPrice(item.unit_price, order.currency || country.currencyCode)}
										</Table.TableCell>
										<Table.TableCell class="text-xs text-right font-bold font-mono py-3.5 text-slate-900 dark:text-white">
											{formatPrice(item.total_price, order.currency || country.currencyCode)}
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
							<span class="font-mono">{formatPrice(order.items_total, order.currency || country.currencyCode)}</span>
						</div>
						<div class="flex justify-between text-xs text-slate-600 dark:text-slate-400">
							<span>{t('delivery_fee_label')}</span>
							<span class="font-mono">{order.delivery_fee === 0 ? (t('co_free')) : formatPrice(order.delivery_fee, order.currency || country.currencyCode)}</span>
						</div>
						<div class="flex justify-between text-xs text-slate-600 dark:text-slate-400">
							<span>{t('platform_fee_150')}</span>
							<span class="font-mono">{formatPrice(order.platform_fee, order.currency || country.currencyCode)}</span>
						</div>
						{#if order.discount_amount > 0}
							<div class="flex justify-between text-xs text-emerald-600 font-bold">
								<span>{t('ui_coupon_discount', { p0: order.coupon_code })}</span>
								<span class="font-mono">-{formatPrice(order.discount_amount, order.currency || country.currencyCode)}</span>
							</div>
						{/if}
						<Separator class="my-2 bg-slate-200 dark:bg-slate-700" />
						<div class="flex justify-between text-sm font-black text-slate-900 dark:text-white">
							<span>{t('grand_total_151')}</span>
							<span class="font-mono text-base text-[#00EB79]">{formatPrice(order.grand_total, order.currency || country.currencyCode)}</span>
						</div>
						{#if (order.currency || country.currencyCode) !== 'BDT' && order.payment_status !== 'paid' && order.status !== 'CANCELLED'}
							<div class="pt-3">
								<a href="/pay/{order.id}" class="inline-flex w-full items-center justify-center py-2.5 px-4 rounded-xl bg-slate-900 text-white text-xs font-bold hover:opacity-90">
									Complete Card / Apple Pay / Google Pay Payment →
								</a>
							</div>
						{/if}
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

			{#if showChangeAddressModal}
				<div class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4">
					<div class="w-full max-w-lg rounded-2xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 shadow-xl p-5 space-y-4">
						<div class="flex items-center justify-between">
							<h3 class="text-base font-bold text-slate-900 dark:text-white flex items-center gap-2">
								<MapPin class="w-4 h-4 text-emerald-500" />
								Change Delivery Address
							</h3>
							<button
								type="button"
								onclick={() => (showChangeAddressModal = false)}
								class="text-xs text-slate-500 hover:text-slate-800 dark:hover:text-slate-200"
							>
								Close
							</button>
						</div>

						<div class="space-y-1.5">
							<label for="new-delivery-address" class="text-xs font-semibold text-slate-700 dark:text-slate-300">
								New Delivery Address
							</label>
							<input
								id="new-delivery-address"
								type="text"
								bind:value={newAddress}
								placeholder="Enter new street address, house/flat..."
								class="w-full rounded-lg border border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-800 px-3 py-2 text-sm text-slate-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-emerald-500"
							/>
						</div>

						<div class="space-y-1.5">
							<p class="text-xs font-semibold text-slate-700 dark:text-slate-300">
								Tap on map to drop pin ({newLat.toFixed(5)}, {newLng.toFixed(5)})
							</p>
							<div class="h-48 w-full rounded-xl overflow-hidden border border-slate-200 dark:border-slate-700">
								<LeafletMap
									center={[newLat, newLng]}
									zoom={15}
									markers={[{ id: 'new-pin', lat: newLat, lng: newLng, popup: 'New Dropoff Pin' }]}
									onMapClick={(lat: number, lng: number) => {
										newLat = lat;
										newLng = lng;
									}}
								/>
							</div>
						</div>

						<div class="rounded-xl bg-slate-50 dark:bg-slate-800/70 border border-slate-200 dark:border-slate-700 p-3 grid grid-cols-3 gap-2 text-center">
							<div>
								<p class="text-[11px] text-slate-500">Distance Delta</p>
								<p class="text-xs font-bold text-slate-900 dark:text-white">{addressDeltaKm.toFixed(2)} km</p>
							</div>
							<div>
								<p class="text-[11px] text-slate-500">Extra Charge</p>
								<p class="text-xs font-bold text-amber-600 dark:text-amber-400">+{formatPrice(addressExtraCharge)}</p>
							</div>
							<div>
								<p class="text-[11px] text-slate-500">New ETA</p>
								<p class="text-xs font-bold text-emerald-600 dark:text-emerald-400">~{addressNewEta} min (+{addressExtraMinutes}m)</p>
							</div>
						</div>

						<label class="flex items-center gap-2 text-xs text-slate-700 dark:text-slate-300 cursor-pointer">
							<input type="checkbox" bind:checked={pinConfirmed} class="rounded border-slate-300 text-emerald-600 focus:ring-emerald-500" />
							<span>I confirm the map pin location and extra charge</span>
						</label>

						<div class="flex justify-end gap-2 pt-1">
							<Button variant="outline" size="sm" onclick={() => (showChangeAddressModal = false)}>
								Cancel
							</Button>
							<Button
								size="sm"
								disabled={changingAddress || !newAddress.trim() || !pinConfirmed}
								onclick={submitChangeAddress}
							>
								{changingAddress ? 'Updating...' : 'Confirm Address Change'}
							</Button>
						</div>
					</div>
				</div>
			{/if}

			<!-- Customer SOS Floating Button -->
			<button
				type="button"
				onclick={() => (showSosModal = true)}
				use:floatingSlot={{ order: 20 }}
				class="relative flex items-center gap-2 rounded-full bg-red-600 hover:bg-red-700 text-white px-4 py-3 text-xs font-black shadow-lg shadow-red-600/30 transition-transform active:scale-95 cursor-pointer"
				aria-label="Emergency SOS"
			>
				<AlertCircle class="w-4 h-4" />
				<span>SOS</span>
			</button>

			<!-- Customer SOS Modal -->
			{#if showSosModal}
				<div class="fixed inset-0 z-50 flex items-center justify-center bg-black/60 backdrop-blur-xs p-4">
					<div class="w-full max-w-md rounded-2xl bg-white dark:bg-slate-900 border border-red-200 dark:border-red-900/50 p-5 shadow-2xl space-y-4">
						<div class="flex items-center justify-between">
							<div class="flex items-center gap-2 text-red-600">
								<AlertCircle class="w-5 h-5" />
								<h3 class="text-base font-black">Emergency SOS</h3>
							</div>
							<button
								type="button"
								onclick={() => (showSosModal = false)}
								class="text-xs font-bold text-slate-500 hover:text-slate-700 dark:hover:text-slate-300 cursor-pointer"
							>
								Close
							</button>
						</div>

						<p class="text-xs text-slate-600 dark:text-slate-400">
							{#if sosTriggered}
								Your SOS alert has been sent. You can also call any of the emergency numbers below directly:
							{:else}
								Trigger an SOS alert for Order #{order?.order_number || order?.id?.slice(0, 8)} or call an emergency contact directly:
							{/if}
						</p>

						<div class="space-y-2">
							<a
								href={`tel:${sosEmergencyNumbers.police}`}
								class="flex items-center justify-between rounded-xl border border-slate-200 dark:border-slate-700 px-3.5 py-2.5 text-xs hover:bg-slate-50 dark:hover:bg-slate-800"
							>
								<span class="font-bold text-slate-800 dark:text-slate-200">Police (National Emergency)</span>
								<span class="font-mono font-bold text-red-600">{sosEmergencyNumbers.police}</span>
							</a>
							<a
								href={`tel:${sosEmergencyNumbers.control_center}`}
								class="flex items-center justify-between rounded-xl border border-slate-200 dark:border-slate-700 px-3.5 py-2.5 text-xs hover:bg-slate-50 dark:hover:bg-slate-800"
							>
								<span class="font-bold text-slate-800 dark:text-slate-200">Kazi Control Center</span>
								<span class="font-mono font-bold text-red-600">{sosEmergencyNumbers.control_center}</span>
							</a>
							<div class="flex items-center justify-between rounded-xl border border-slate-200 dark:border-slate-700 px-3.5 py-2.5 text-xs">
								<span class="font-bold text-slate-800 dark:text-slate-200">Next of Kin</span>
								{#if sosEmergencyNumbers.next_of_kin}
									<a href={`tel:${sosEmergencyNumbers.next_of_kin}`} class="font-mono font-bold text-red-600 hover:underline">
										{sosEmergencyNumbers.next_of_kin}
									</a>
								{:else}
									<span class="text-slate-400">Not set in profile</span>
								{/if}
							</div>
						</div>

						<div class="flex justify-end gap-2 pt-2">
							<Button variant="outline" size="sm" onclick={() => (showSosModal = false)}>
								Cancel
							</Button>
							<Button
								size="sm"
								disabled={triggeringSos || sosTriggered}
								onclick={triggerCustomerSos}
								class="bg-red-600 hover:bg-red-700 text-white font-bold"
							>
								{#if triggeringSos}
									Sending SOS...
								{:else if sosTriggered}
									SOS Sent
								{:else}
									Trigger SOS Alert
								{/if}
							</Button>
						</div>
					</div>
				</div>
			{/if}
		{/if}
	</div>
</div>
