<script lang="ts">
	import { onMount } from "svelte";
	import { page } from "$app/state";
	import { api } from "$lib/api";
	import { t, i18n } from "$lib/i18n/index.svelte.js";
	import { toast } from "svelte-sonner";
	import { RefreshCw, AlertCircle, ArrowLeft } from "lucide-svelte";
	import { printContent } from "$lib/utils/print";
	import { generateReceipt } from "$lib/components/print/receipt-template";
	import type { OrderDetail, FleetDriverOption } from "./_lib/types";
	import { getStatusLabel } from "./_lib/order-format";
	import OrderHeaderControls from "./_components/OrderHeaderControls.svelte";
	import CancelledBanner from "./_components/CancelledBanner.svelte";
	import CustomerInfoCard from "./_components/CustomerInfoCard.svelte";
	import OrderItemsCard from "./_components/OrderItemsCard.svelte";
	import BillingCard from "./_components/BillingCard.svelte";
	import SecurityPinsCard from "./_components/SecurityPinsCard.svelte";
	import StatusTimelineCard from "./_components/StatusTimelineCard.svelte";
	import FraudRiskCard from "./_components/FraudRiskCard.svelte";
	import CallVerificationCard from "./_components/CallVerificationCard.svelte";
	import RiderAssignmentCard from "./_components/RiderAssignmentCard.svelte";
	import SteadfastCard from "./_components/SteadfastCard.svelte";
	import DeliveryTimeOversightCard from "./_components/DeliveryTimeOversightCard.svelte";
	import CancelOrderModal from "./_components/CancelOrderModal.svelte";
	import ConfirmStatusModal from "./_components/ConfirmStatusModal.svelte";
	import ConfirmRiderModal from "./_components/ConfirmRiderModal.svelte";
	import ConfirmPaymentModal from "./_components/ConfirmPaymentModal.svelte";

	let loading = $state(true);
	let updatingStatus = $state(false);
	let updatingPayment = $state(false);
	let savingNotes = $state(false);
	let bookingCourier = $state(false);
	let order = $state<OrderDetail | null>(null);
	let fleetDrivers = $state<FleetDriverOption[]>([]);
	let selectedRiderId = $state('');
	let assigningRider = $state(false);

	// Editable forms
	let callStatus = $state('PENDING');
	let staffNotes = $state('');
	let courierCOD = $state(0);
	let courierProvider = $state('steadfast');
	let courierZone = $state('inside_dhaka');

	// Cancel confirmation modal state
	let showCancelModal = $state(false);
	let cancelReason = $state('');

	// Order status confirmation modal state
	let showStatusModal = $state(false);
	let targetStatus = $state('');

	// Rider assignment confirmation modal state
	let showRiderModal = $state(false);
	let selectedRiderObj = $derived(
		fleetDrivers.find((d) => String(d.id) === String(selectedRiderId)) || null
	);

	// Payment status confirmation modal state
	let showPaymentModal = $state(false);
	let pendingPaymentStatus = $state<'paid' | 'pending'>('paid');

	const UUID_REGEX = /^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/i;
	let orderId = $derived(page.params.id);
	let isValidOrderId = $derived(Boolean(orderId && UUID_REGEX.test(orderId)));

	let ordStatus = $derived((order?.status || '').toUpperCase());
	let isLocked = $derived(
		ordStatus === 'DELIVERED' || ordStatus === 'CANCELLED' || ordStatus === 'REFUNDED'
	);
	let isPaid = $derived((order?.payment_status || '').toLowerCase() === 'paid');
	let isRefunded = $derived((order?.payment_status || '').toLowerCase() === 'refunded');

	async function loadOrderDetail(opts: { silent?: boolean } = {}) {
		if (!isValidOrderId) {
			loading = false;
			toast.error(
				i18n.isBangla ? 'অর্ডার পাওয়া যায়নি (ভুল অর্ডার আইডি)' : 'Order not found (invalid order ID)'
			);
			return;
		}
		try {
			if (!opts.silent) loading = true;
			const res = await api.get<OrderDetail>(`/admin/orders/${orderId}`);
			if (res.success && res.data) {
				const d = res.data;
				order = {
					...d,
					items_total: d.items_total ?? d.subtotal ?? 0,
					delivery_fee: d.delivery_fee ?? 0,
					platform_fee: d.platform_fee ?? d.service_fee ?? 0,
					tax_amount: d.tax_amount ?? 0,
					discount_amount: d.discount_amount ?? d.discount ?? 0,
					rider_tip: d.rider_tip ?? d.tip ?? 0,
					grand_total: d.grand_total ?? d.total_amount ?? 0,
					payment_method: d.payment_method || 'cod',
					payment_status: d.payment_status || 'pending'
				};
				callStatus = d.call_status || 'PENDING';
				staffNotes = d.staff_notes || '';
				courierCOD = order.grand_total;
				const assignedId = d.driver_id || d.driver?.id;
				if (assignedId) {
					selectedRiderId = String(assignedId);
				}
			} else if (res.error?.toLowerCase().includes('not found')) {
				order = null;
				toast.error(i18n.isBangla ? 'অর্ডার পাওয়া যায়নি' : 'Order not found');
			} else {
				toast.error(
					i18n.isBangla ? 'অর্ডার তথ্য লোড করা যায়নি' : 'Failed to load order details'
				);
			}
		} catch (err: any) {
			if (err?.status === 404) {
				order = null;
				toast.error(i18n.isBangla ? 'অর্ডার পাওয়া যায়নি' : 'Order not found');
			} else {
				toast.error(
					i18n.isBangla ? 'সার্ভারে যোগাযোগে সমস্যা হয়েছে' : 'Could not connect to server'
				);
			}
		} finally {
			if (!opts.silent) loading = false;
		}
	}

	/** API messages are "English | বাংলা" — show the half that matches the UI language. */
	function pickLang(msg?: string | null): string {
		if (!msg) return '';
		const parts = msg.split(' | ');
		if (parts.length < 2) return msg;
		return i18n.isBangla ? parts[parts.length - 1].trim() : parts[0].trim();
	}

	async function loadFleetDrivers() {
		try {
			// Light endpoint, sorted by distance to this order's pickup (nearest assignable rider first)
			const res = await api.get<{ drivers?: FleetDriverOption[] }>(
				`/admin/dispatch/drivers?entity_type=order&entity_id=${orderId}`
			);
			if (res.success && Array.isArray(res.data?.drivers)) {
				fleetDrivers = res.data.drivers;
				if (!selectedRiderId && !order?.driver_id && !order?.driver?.id) {
					const best = fleetDrivers.find((d) => d.assignable !== false && d.status === 'online');
					selectedRiderId = best?.id || '';
				}
			} else {
				console.warn('Could not load fleet drivers:', res.error);
				toast.error(
					i18n.isBangla ? 'রাইডার তালিকা লোড করা যায়নি' : 'Failed to load fleet drivers'
				);
			}
		} catch (err) {
			console.error('Failed to load fleet drivers:', err);
			toast.error(
				i18n.isBangla ? 'রাইডার তালিকা লোড করতে সমস্যা হয়েছে' : 'Error loading fleet drivers'
			);
		}
	}

	async function doAssign(forceOffline = false) {
		if (isLocked) return;
		if (!selectedRiderId) {
			toast.error(
				i18n.isBangla
					? 'অনুগ্রহ করে একজন রাইডার নির্বাচন করুন'
					: 'Please select a rider first'
			);
			return;
		}
		assigningRider = true;
		try {
			const res = await api.post<{ driver?: { full_name?: string } }>('/admin/dispatch/assign', {
				entity_type: 'order',
				entity_id: orderId,
				driver_id: selectedRiderId,
				force_offline: forceOffline || undefined,
				// stops two admins from silently overwriting each other's assignment
				expected_driver_id: order?.driver_id ?? order?.driver?.id ?? null
			});
			toast.success(
				pickLang(res.message) ||
					(i18n.isBangla ? 'রাইডার অ্যাসাইন হয়েছে!' : 'Rider assigned successfully!')
			);
			await loadOrderDetail({ silent: true });
		} catch (err: any) {
			const code = err?.code as string | undefined;
			if (code === 'driver_offline') {
				const ok = window.confirm(
					i18n.isBangla
						? 'এই রাইডার এখন অফলাইনে আছেন, তাই অর্ডারটি দেখতে নাও পারেন। তবুও অ্যাসাইন করবেন?'
						: 'This rider is offline and may not see the order. Assign anyway?'
				);
				if (ok) await doAssign(true);
			} else if (code === 'order_not_confirmed') {
				const ok = window.confirm(
					i18n.isBangla
						? 'অর্ডারটি এখনও কনফার্ম হয়নি। কনফার্ম করে রাইডার অ্যাসাইন করবেন?'
						: 'This order is not confirmed yet. Confirm it and assign the rider?'
				);
				if (ok) {
					try {
						await api.put(`/admin/orders/${orderId}/status`, { status: 'confirmed' });
						await doAssign(forceOffline);
					} catch (e: any) {
						toast.error(
							pickLang(e?.message) ||
								(i18n.isBangla ? 'অর্ডার কনফার্ম করা যায়নি' : 'Could not confirm the order')
						);
					}
				}
			} else if (code === 'assignment_conflict') {
				const who = err?.extra?.current_driver_name ? `: ${err.extra.current_driver_name}` : '';
				toast.error(
					i18n.isBangla
						? `অন্য একজন অ্যাডমিন ইতিমধ্যে রাইডার অ্যাসাইন করেছেন${who}। পেজ রিফ্রেশ হচ্ছে।`
						: `Another admin already assigned a rider${who}. Refreshing.`
				);
				await loadOrderDetail({ silent: true });
			} else {
				toast.error(
					pickLang(err?.message) ||
						(i18n.isBangla ? 'রাইডার অ্যাসাইন ব্যর্থ হয়েছে' : 'Failed to assign rider')
				);
			}
		} finally {
			assigningRider = false;
		}
	}

	function requestRiderAssign() {
		if (isLocked) return;
		if (!selectedRiderId) {
			toast.error(
				i18n.isBangla
					? 'অনুগ্রহ করে একজন রাইডার নির্বাচন করুন'
					: 'Please select a rider first'
			);
			return;
		}
		showRiderModal = true;
	}

	async function confirmRiderAssign(forceOffline = false) {
		showRiderModal = false;
		await doAssign(forceOffline);
	}

	function assignKaziRider() {
		return requestRiderAssign();
	}

	function requestStatusChange(status: string) {
		if (isLocked) return;
		targetStatus = status;
		showStatusModal = true;
	}

	async function confirmStatusChange(status: string, note?: string) {
		await updateOrderStatus(status, note);
		showStatusModal = false;
	}

	async function updateOrderStatus(newStatus: string, reasonOrNote?: string) {
		try {
			updatingStatus = true;
			const payload: Record<string, string> = { status: newStatus };
			if (newStatus.toUpperCase() === 'CANCELLED') {
				if (reasonOrNote && reasonOrNote.trim()) {
					payload.cancel_reason = reasonOrNote.trim();
				}
			} else if (reasonOrNote && reasonOrNote.trim()) {
				payload.note = reasonOrNote.trim();
			}
			const res = await api.put(`/admin/orders/${orderId}/status`, payload);
			if (res.success) {
				const label = getStatusLabel(newStatus);
				toast.success(
					i18n.isBangla
						? `অর্ডার স্ট্যাটাস পরিবর্তিত হয়েছে: ${label}`
						: `Order status updated to: ${label}`
				);
				showCancelModal = false;
				showStatusModal = false;
				cancelReason = '';
				await loadOrderDetail({ silent: true });
			} else {
				toast.error(
					res.error ||
						(i18n.isBangla
							? 'স্ট্যাটাস পরিবর্তন ব্যর্থ হয়েছে'
							: 'Failed to update order status')
				);
			}
		} catch {
			toast.error(
				i18n.isBangla
					? 'স্ট্যাটাস আপডেট করার সময় ত্রুটি হয়েছে'
					: 'Error updating order status'
			);
		} finally {
			updatingStatus = false;
		}
	}

	function togglePaymentStatus() {
		if (!order) return;
		if (isRefunded) {
			toast.error(
				i18n.isBangla
					? 'রিফান্ড করা অর্ডারের পেমেন্ট স্ট্যাটাস পরিবর্তন করা যাবে না'
					: 'Cannot change payment status of an already refunded order'
			);
			return;
		}
		pendingPaymentStatus = isPaid ? 'pending' : 'paid';
		showPaymentModal = true;
	}

	async function confirmPaymentStatus(nextStatus: string, note?: string) {
		try {
			updatingPayment = true;
			const payload: Record<string, string> = { payment_status: nextStatus };
			if (note && note.trim()) {
				payload.note = note.trim();
			}
			const res = await api.put(`/admin/orders/${orderId}/payment-status`, payload);
			if (res.success) {
				toast.success(
					nextStatus === 'paid'
						? i18n.isBangla
							? 'পেমেন্ট পরিশোধিত (Paid) হিসেবে চিহ্নিত হয়েছে'
							: 'Payment marked as Paid'
						: i18n.isBangla
							? 'পেমেন্ট অপরিশোধিত (Unpaid) হিসেবে চিহ্নিত হয়েছে'
							: 'Payment marked as Unpaid'
				);
				showPaymentModal = false;
				await loadOrderDetail({ silent: true });
			} else {
				toast.error(
					res.error ||
						(i18n.isBangla
							? 'পেমেন্ট স্ট্যাটাস আপডেট ব্যর্থ হয়েছে'
							: 'Failed to update payment status')
				);
			}
		} catch {
			toast.error(
				i18n.isBangla
					? 'পেমেন্ট স্ট্যাটাস আপডেটে সমস্যা হয়েছে'
					: 'Error updating payment status'
			);
		} finally {
			updatingPayment = false;
		}
	}

	async function saveCallVerification() {
		try {
			savingNotes = true;
			const res = await api.put(`/admin/orders/${orderId}/call-status`, {
				call_status: callStatus,
				staff_notes: staffNotes
			});
			if (res.success) {
				toast.success(
					i18n.isBangla
						? 'কল স্ট্যাটাস ও নোট সংরক্ষিত হয়েছে!'
						: 'Call status and staff notes saved!'
				);
				await loadOrderDetail({ silent: true });
			} else {
				toast.error(
					res.error ||
						(i18n.isBangla ? 'সংরক্ষণ ব্যর্থ হয়েছে' : 'Failed to save call notes')
				);
			}
		} catch {
			toast.error(
				i18n.isBangla ? 'সংরক্ষণের সময় সমস্যা হয়েছে' : 'Error saving call verification'
			);
		} finally {
			savingNotes = false;
		}
	}

	async function bookSteadfast() {
		if (isLocked) return;
		try {
			bookingCourier = true;
			const res = await api.post(`/admin/orders/${orderId}/book-courier`, {
				courier_provider: courierProvider,
				delivery_zone: courierZone,
				cod_amount: courierCOD,
				delivery_notes: order?.delivery_notes || ''
			});
			if (res.success) {
				toast.success(
					i18n.isBangla
						? `${courierProvider.toUpperCase()} 3PL কুরিয়ার সফলভাবে বুক করা হয়েছে!`
						: `${courierProvider.toUpperCase()} 3PL courier booked successfully!`
				);
				await loadOrderDetail({ silent: true });
			} else {
				toast.error(
					res.error ||
						(i18n.isBangla ? 'কুরিয়ার বুকিং ব্যর্থ হয়েছে' : 'Failed to book courier')
				);
			}
		} catch {
			toast.error(
				i18n.isBangla ? 'কুরিয়ার বুকিং করতে সমস্যা হয়েছে' : 'Error booking courier'
			);
		} finally {
			bookingCourier = false;
		}
	}

	function handlePrintReceipt() {
		if (!order) return;
		printContent(
			generateReceipt(
				{
					...order,
					items_total: order.items_total ?? 0,
					delivery_fee: order.delivery_fee ?? 0,
					platform_fee: order.platform_fee ?? order.service_fee ?? 0,
					discount_amount: order.discount_amount ?? order.discount ?? 0,
					rider_tip: order.rider_tip ?? order.tip ?? 0,
					amountsInTaka: true
				},
				{
					name: order.restaurant_name || order.merchant_name || 'KAZI',
					phone: order.restaurant_phone || order.merchant_phone || '',
					address: order.restaurant_address || order.merchant_address || ''
				}
			),
			`${t('ord_detail_btn_receipt')} #${order.order_number}`
		);
	}

	async function copyToClipboard(text: string, label: string) {
		if (!text) return;
		try {
			await navigator.clipboard.writeText(text);
			toast.success(
				i18n.isBangla ? `${label} কপি করা হয়েছে` : `${label} copied to clipboard`
			);
		} catch {
			toast.error(
				i18n.isBangla ? `${label} কপি করা যায়নি` : `Failed to copy ${label}`
			);
		}
	}

	function handleModalKeydown(e: KeyboardEvent) {
		if (e.key === 'Escape') {
			if (!updatingStatus && !assigningRider && !updatingPayment) {
				showCancelModal = false;
				showStatusModal = false;
				showRiderModal = false;
				showPaymentModal = false;
			}
		}
	}

	onMount(() => {
		loadOrderDetail();
		loadFleetDrivers();
	});

</script>

<svelte:window onkeydown={handleModalKeydown} />

<svelte:head>
	<title>{t('admin_col_order_no')} #{order?.order_number || orderId} | KAZI SuperApp Admin</title>
</svelte:head>

<div class="space-y-6 max-w-7xl mx-auto">
	<OrderHeaderControls
		bind:cancelReason
		{handlePrintReceipt}
		{isLocked}
		{ordStatus}
		{order}
		bind:showCancelModal
		{updateOrderStatus}
		{updatingStatus}
		onRequestStatusChange={requestStatusChange}
		onArchiveChanged={() => loadOrderDetail({ silent: true })}
	/>

	{#if loading}
		<div class="py-24 text-center text-slate-400">
			<RefreshCw class="w-8 h-8 animate-spin mx-auto text-[#5B4DFF] mb-3" />
			<p class="text-sm">{t('ord_detail_loading')}</p>
		</div>
	{:else if order}
		<CancelledBanner {order} />

		<!-- Main 2-Column Layout -->
		<div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
			<!-- LEFT COLUMN (65%): Customer Info, Items, Billing, Security PINs, Timeline -->
			<div class="lg:col-span-2 space-y-6">
				<CustomerInfoCard {copyToClipboard} {order} />

				<OrderItemsCard {order} />

				<BillingCard {isPaid} {isRefunded} {order} {togglePaymentStatus} {updatingPayment} />

				<SecurityPinsCard {order} />

				<StatusTimelineCard {order} />
			</div>

			<!-- RIGHT COLUMN (35%): Fraud Risk, Call Desk, In-House Rider, Steadfast 3PL -->
			<div class="space-y-6">
				<DeliveryTimeOversightCard {order} onRefresh={() => loadOrderDetail({ silent: true })} />

				<FraudRiskCard {order} />

				<CallVerificationCard bind:callStatus {saveCallVerification} {savingNotes} bind:staffNotes />

				<RiderAssignmentCard
					{assignKaziRider}
					{assigningRider}
					{copyToClipboard}
					{fleetDrivers}
					{isLocked}
					{order}
					bind:selectedRiderId
					onRequestAssignRider={requestRiderAssign}
				/>

				<SteadfastCard {bookSteadfast} {bookingCourier} {copyToClipboard} bind:courierCOD bind:courierProvider bind:courierZone {isLocked} {order} />
			</div>
		</div>
	{:else}
		<div class="py-16 text-center bg-white rounded-2xl border border-slate-200/80 shadow-xs p-8 max-w-md mx-auto space-y-4 my-8">
			<div class="w-14 h-14 rounded-2xl bg-rose-50 text-rose-500 border border-rose-200 flex items-center justify-center mx-auto shadow-xs">
				<AlertCircle class="w-7 h-7" />
			</div>
			<div>
				<h2 class="text-base font-bold text-slate-900">
					{i18n.isBangla ? 'অর্ডারটি খুঁজে পাওয়া যায়নি' : 'Order Not Found'}
				</h2>
				<p class="text-xs text-slate-500 mt-1">
					{i18n.isBangla ? 'অনুরোধকৃত অর্ডার আইডি সিস্টেমে নেই অথবা মুছে ফেলা হয়েছে।' : 'The requested order ID does not exist or has been removed.'}
				</p>
				<p class="text-[11px] font-mono text-slate-400 mt-2 bg-slate-50 py-1 px-2.5 rounded-lg inline-block">
					ID: {orderId}
				</p>
			</div>
			<div class="pt-2 flex items-center justify-center gap-3">
				<button
					type="button"
					onclick={() => loadOrderDetail()}
					class="px-4 py-2 rounded-xl border border-slate-200 text-xs font-semibold text-slate-700 hover:bg-slate-50 flex items-center gap-1.5 cursor-pointer"
				>
					<RefreshCw class="w-3.5 h-3.5" />
					<span>{i18n.isBangla ? 'আবার চেষ্টা করুন' : 'Retry'}</span>
				</button>
				<a
					href="/admin/orders"
					class="px-4 py-2 rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-semibold flex items-center gap-1.5 shadow-sm shadow-[#5B4DFF]/25 cursor-pointer"
				>
					<ArrowLeft class="w-3.5 h-3.5" />
					<span>{i18n.isBangla ? 'সব অর্ডার দেখুন' : 'All Orders'}</span>
				</a>
			</div>
		</div>
	{/if}
</div>

<CancelOrderModal bind:cancelReason bind:showCancelModal {updateOrderStatus} {updatingStatus} />

<ConfirmStatusModal
	bind:show={showStatusModal}
	{targetStatus}
	{order}
	{updatingStatus}
	onConfirm={confirmStatusChange}
	onCancel={() => (showStatusModal = false)}
/>

<ConfirmRiderModal
	bind:show={showRiderModal}
	rider={selectedRiderObj}
	{order}
	{assigningRider}
	onConfirm={confirmRiderAssign}
	onCancel={() => (showRiderModal = false)}
/>

<ConfirmPaymentModal
	bind:show={showPaymentModal}
	targetStatus={pendingPaymentStatus}
	{order}
	{updatingPayment}
	onConfirm={confirmPaymentStatus}
	onCancel={() => (showPaymentModal = false)}
/>
