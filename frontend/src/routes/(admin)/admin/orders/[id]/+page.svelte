<script lang="ts">
	import { onMount } from "svelte";
	import { page } from "$app/state";
	import { api } from "$lib/api";
	import { t, i18n } from "$lib/i18n/index.svelte.js";
	import { toast } from "svelte-sonner";
	import { RefreshCw } from "lucide-svelte";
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
	import CancelOrderModal from "./_components/CancelOrderModal.svelte";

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

	function assignKaziRider() {
		return doAssign(false);
	}

	async function updateOrderStatus(newStatus: string, reason?: string) {
		try {
			updatingStatus = true;
			const payload: Record<string, string> = { status: newStatus };
			if (reason && reason.trim()) {
				payload.cancel_reason = reason.trim();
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

	async function togglePaymentStatus() {
		if (!order) return;
		if (isRefunded) {
			toast.error(
				i18n.isBangla
					? 'রিফান্ড করা অর্ডারের পেমেন্ট স্ট্যাটাস পরিবর্তন করা যাবে না'
					: 'Cannot change payment status of an already refunded order'
			);
			return;
		}
		const nextStatus = isPaid ? 'pending' : 'paid';
		const confirmMsg =
			t('ord_confirm_payment_status_change') ||
			(i18n.isBangla
				? `আপনি কি নিশ্চিতভাবে এই অর্ডারের পেমেন্ট স্ট্যাটাস "${nextStatus === 'paid' ? 'Paid' : 'Unpaid'}" করতে চান?`
				: `Are you sure you want to change payment status to "${nextStatus.toUpperCase()}"?`);
		if (typeof window !== 'undefined' && !window.confirm(confirmMsg)) {
			return;
		}
		try {
			updatingPayment = true;
			const res = await api.put(`/admin/orders/${orderId}/payment-status`, {
				payment_status: nextStatus
			});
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
		if (e.key === 'Escape' && showCancelModal && !updatingStatus) {
			showCancelModal = false;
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
	<OrderHeaderControls bind:cancelReason {handlePrintReceipt} {isLocked} {ordStatus} {order} bind:showCancelModal {updateOrderStatus} {updatingStatus} />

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
				<FraudRiskCard {order} />

				<CallVerificationCard bind:callStatus {saveCallVerification} {savingNotes} bind:staffNotes />

				<RiderAssignmentCard {assignKaziRider} {assigningRider} {copyToClipboard} {fleetDrivers} {isLocked} {order} bind:selectedRiderId />

				<SteadfastCard {bookSteadfast} {bookingCourier} {copyToClipboard} bind:courierCOD bind:courierProvider bind:courierZone {isLocked} {order} />
			</div>
		</div>
	{/if}
</div>

<CancelOrderModal bind:cancelReason bind:showCancelModal {updateOrderStatus} {updatingStatus} />
