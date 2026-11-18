<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { api } from '$lib/api';
	import { t, i18n, formatNumber, formatPrice } from '$lib/i18n/index.svelte.js';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Textarea } from '$lib/components/ui/textarea/index.js';
	import * as Table from '$lib/components/ui/table/index.js';
	import { toast } from 'svelte-sonner';
	import {
		ArrowLeft,
		ShoppingBag,
		User,
		Phone,
		Mail,
		MapPin,
		Clock,
		KeyRound,
		ShieldCheck,
		AlertTriangle,
		CheckCircle2,
		XCircle,
		PhoneCall,
		Truck,
		Printer,
		FileText,
		RefreshCw,
		Copy,
		ExternalLink,
		Star,
		Receipt,
		Bike,
		UserCheck,
		Lock,
		Tag,
		History,
		CreditCard,
		X
	} from 'lucide-svelte';
	import { printContent } from '$lib/utils/print';
	import { generateKOT } from '$lib/components/print/kot-template';
	import { generateReceipt } from '$lib/components/print/receipt-template';

	interface AssignedDriver {
		id: string;
		full_name?: string;
		phone?: string;
		vehicle_type?: string;
		vehicle_number?: string;
		status?: string;
		rating_avg?: number;
	}

	interface StatusHistoryEntry {
		id: string | number;
		status: string;
		changed_by_role?: string;
		note?: string;
		created_at: string;
	}

	interface OrderDetail {
		id: string | number;
		order_number: string;
		status: string;
		order_type?: string;
		call_status?: string;
		staff_notes?: string;
		handover_pin?: string;
		delivery_otp?: string;
		items_total: number;
		subtotal?: number;
		delivery_fee?: number;
		platform_fee?: number;
		service_fee?: number;
		tax_amount?: number;
		discount_amount?: number;
		discount?: number;
		promo_code?: string;
		rider_tip?: number;
		tip?: number;
		grand_total: number;
		total_amount?: number;
		payment_method: string;
		payment_status: string;
		delivery_address?: string;
		delivery_notes?: string;
		cancel_reason?: string;
		cancelled_by?: string;
		driver_id?: string | null;
		driver?: AssignedDriver | null;
		status_history?: StatusHistoryEntry[];
		created_at: string;
		customer?: {
			total_orders?: number;
			return_count?: number;
			return_rate?: number;
			risk_level?: string;
			risk_color?: string;
			is_vip?: boolean;
			visitor_ip?: string;
			user_agent?: string;
		};
		customer_name?: string;
		customer_phone?: string;
		customer_email?: string;
		restaurant_name?: string;
		merchant_name?: string;
		restaurant_phone?: string;
		merchant_phone?: string;
		restaurant_address?: string;
		merchant_address?: string;
		items: Array<{
			id: string | number;
			item_name: string;
			quantity: number;
			unit_price: number;
			subtotal: number;
			addons_text?: string;
		}>;
		consignment?: {
			id: string | number;
			order_id: string | number;
			courier_name: string;
			consignment_id: string;
			tracking_code: string;
			courier_status: string;
			cod_amount: number;
			courier_charge: number;
			created_at: string;
		};
	}

	interface FleetDriverOption {
		id: string;
		status: string;
		full_name?: string;
		phone?: string;
		vehicle_type?: string;
		vehicle_number?: string;
		rating_avg?: number;
		user?: { full_name?: string; phone?: string };
	}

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

	let orderId = $derived(page.params.id);

	let ordStatus = $derived((order?.status || '').toUpperCase());
	let isLocked = $derived(
		ordStatus === 'DELIVERED' || ordStatus === 'CANCELLED' || ordStatus === 'REFUNDED'
	);
	let isPaid = $derived((order?.payment_status || '').toLowerCase() === 'paid');
	let isRefunded = $derived((order?.payment_status || '').toLowerCase() === 'refunded');

	async function loadOrderDetail() {
		try {
			loading = true;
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
			} else {
				toast.error(
					i18n.isBangla ? 'অর্ডার তথ্য লোড করা যায়নি' : 'Failed to load order details'
				);
			}
		} catch {
			toast.error(
				i18n.isBangla ? 'সার্ভারে যোগাযোগে সমস্যা হয়েছে' : 'Could not connect to server'
			);
		} finally {
			loading = false;
		}
	}

	async function loadFleetDrivers() {
		try {
			const res = await api.get<{ drivers?: FleetDriverOption[] }>('/admin/dispatch/overview');
			if (res.success && Array.isArray(res.data?.drivers)) {
				fleetDrivers = res.data.drivers;
				if (!selectedRiderId && !order?.driver_id && !order?.driver?.id) {
					const online = fleetDrivers.find((d) => d.status === 'online');
					selectedRiderId = online?.id || fleetDrivers[0]?.id || '';
				}
			}
		} catch {
			// ignore
		}
	}

	async function assignKaziRider() {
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
			const res = await api.post('/admin/dispatch/assign', {
				entity_type: 'order',
				entity_id: orderId,
				driver_id: selectedRiderId
			});
			if (res.success) {
				toast.success(
					res.message ||
						(i18n.isBangla
							? 'নিজস্ব KAZI রাইডার অ্যাসাইন হয়েছে!'
							: 'KAZI rider assigned successfully!')
				);
				await loadOrderDetail();
			} else {
				toast.error(
					res.error ||
						(i18n.isBangla ? 'রাইডার অ্যাসাইন ব্যর্থ হয়েছে' : 'Failed to assign rider')
				);
			}
		} finally {
			assigningRider = false;
		}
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
				await loadOrderDetail();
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
		const nextStatus = isPaid ? 'pending' : 'paid';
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
				await loadOrderDetail();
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
				await loadOrderDetail();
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
				await loadOrderDetail();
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

	function copyToClipboard(text: string, label: string) {
		if (!text) return;
		navigator.clipboard.writeText(text);
		toast.success(
			i18n.isBangla ? `${label} কপি করা হয়েছে: ${text}` : `${label} copied: ${text}`
		);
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

	function formatDateTime(iso: string): string {
		if (!iso) return '';
		try {
			return new Date(iso).toLocaleString(i18n.locale === 'bn' ? 'bn-BD' : 'en-US', {
				day: 'numeric',
				month: 'short',
				year: 'numeric',
				hour: '2-digit',
				minute: '2-digit'
			});
		} catch {
			return iso;
		}
	}

	function getStatusBadgeClass(status: string): string {
		const s = (status || '').toUpperCase();
		switch (s) {
			case 'PENDING':
			case 'PLACED':
				return 'bg-blue-50 text-blue-700 border-blue-200';
			case 'CONFIRMED':
			case 'ACCEPTED_BY_RESTAURANT':
				return 'bg-indigo-50 text-indigo-700 border-indigo-200';
			case 'PREPARING':
				return 'bg-purple-50 text-purple-700 border-purple-200';
			case 'READY':
			case 'READY_FOR_PICKUP':
				return 'bg-amber-50 text-amber-700 border-amber-200';
			case 'RIDER_ASSIGNED':
			case 'ASSIGNED':
				return 'bg-indigo-50 text-indigo-700 border-indigo-200';
			case 'PICKED_UP':
			case 'ON_THE_WAY':
				return 'bg-cyan-50 text-cyan-700 border-cyan-200';
			case 'DELIVERED':
				return 'bg-emerald-50 text-emerald-700 border-emerald-200';
			case 'CANCELLED':
			case 'REFUNDED':
				return 'bg-rose-50 text-rose-700 border-rose-200';
			default:
				return 'bg-slate-50 text-slate-700 border-slate-200';
		}
	}

	function getTimelineDotClass(status: string): string {
		const s = (status || '').toUpperCase();
		switch (s) {
			case 'DELIVERED':
				return 'bg-emerald-500 ring-emerald-100';
			case 'CANCELLED':
			case 'REFUNDED':
				return 'bg-rose-500 ring-rose-100';
			case 'PICKED_UP':
			case 'ON_THE_WAY':
				return 'bg-cyan-500 ring-cyan-100';
			case 'READY':
			case 'READY_FOR_PICKUP':
				return 'bg-amber-500 ring-amber-100';
			case 'PREPARING':
				return 'bg-purple-500 ring-purple-100';
			default:
				return 'bg-[#5B4DFF] ring-[#5B4DFF]/20';
		}
	}

	function getStatusLabel(status: string): string {
		const s = (status || '').toUpperCase();
		switch (s) {
			case 'PENDING':
			case 'PLACED':
				return t('status_placed');
			case 'CONFIRMED':
			case 'ACCEPTED_BY_RESTAURANT':
				return t('status_confirmed');
			case 'PREPARING':
				return t('status_preparing');
			case 'READY':
			case 'READY_FOR_PICKUP':
				return t('status_ready');
			case 'RIDER_ASSIGNED':
			case 'ASSIGNED':
				return t('status_rider_assigned');
			case 'PICKED_UP':
				return t('status_picked_up');
			case 'ON_THE_WAY':
				return t('status_on_the_way');
			case 'DELIVERED':
				return t('status_delivered');
			case 'CANCELLED':
				return t('status_cancelled');
			case 'REFUNDED':
				return t('status_refunded');
			default:
				return status;
		}
	}

	function getPaymentMethodLabel(pm: string): string {
		const m = (pm || '').toLowerCase();
		switch (m) {
			case 'bkash':
				return t('pm_bkash');
			case 'nagad':
				return t('pm_nagad');
			case 'rocket':
				return t('pm_rocket');
			case 'card':
				return t('pm_card');
			case 'wallet':
				return t('pm_wallet');
			case 'cod':
			case 'cash':
				return t('pm_cod');
			default:
				return pm ? pm.toUpperCase() : t('pm_cod');
		}
	}

	function getOrderTypeLabel(orderType?: string): string {
		const ot = (orderType || '').toLowerCase();
		switch (ot) {
			case 'delivery':
				return t('otype_delivery');
			case 'pickup':
				return t('otype_pickup');
			case 'dine_in':
				return t('otype_dine_in');
			case 'mart':
			case 'grocery':
				return t('otype_mart');
			default:
				return orderType || t('otype_delivery');
		}
	}
</script>

<svelte:window onkeydown={handleModalKeydown} />

<svelte:head>
	<title>{t('admin_col_order_no')} #{order?.order_number || orderId} | KAZI SuperApp Admin</title>
</svelte:head>

<div class="space-y-6 max-w-7xl mx-auto">
	<!-- Top Navigation & Action Controls -->
	<div
		class="flex flex-col lg:flex-row lg:items-center lg:justify-between gap-4 pb-4 border-b border-slate-200/80"
	>
		<div class="flex items-center gap-3">
			<a href="/admin/orders">
				<Button
					variant="outline"
					size="icon"
					class="rounded-xl border-slate-200 text-slate-700 hover:text-slate-900 h-10 w-10"
				>
					<ArrowLeft class="w-4 h-4" />
				</Button>
			</a>
			<div>
				<div class="flex flex-wrap items-center gap-2">
					<h1 class="text-xl lg:text-2xl font-bold text-slate-900 tracking-tight">
						{order?.order_number || t('ord_detail_loading')}
					</h1>
					{#if order}
						<span
							class="inline-block px-3 py-0.5 rounded-full text-xs font-semibold border {getStatusBadgeClass(order.status)}"
						>
							{getStatusLabel(order.status)}
						</span>
						{#if order.order_type}
							<Badge
								variant="outline"
								class="border-slate-200 text-slate-600 text-[11px] font-medium"
							>
								{getOrderTypeLabel(order.order_type)}
							</Badge>
						{/if}
					{/if}
				</div>
				<p class="text-xs text-slate-400 mt-0.5 flex items-center gap-1.5">
					<Clock class="w-3.5 h-3.5" />
					<span>{order ? formatDateTime(order.created_at) : ''}</span>
				</p>
			</div>
		</div>

		<!-- Status Quick Action Buttons -->
		{#if order}
			<div class="flex flex-wrap items-center gap-2">
				{#if ordStatus === 'PENDING' || ordStatus === 'PLACED'}
					<Button
						class="bg-blue-600 hover:bg-blue-700 text-white rounded-xl text-xs h-9 px-3.5 shadow-sm"
						onclick={() => updateOrderStatus('CONFIRMED')}
						disabled={updatingStatus}
					>
						{t('ord_detail_btn_accept')}
					</Button>
				{:else if ordStatus === 'CONFIRMED' || ordStatus === 'ACCEPTED_BY_RESTAURANT'}
					<Button
						class="bg-purple-600 hover:bg-purple-700 text-white rounded-xl text-xs h-9 px-3.5 shadow-sm"
						onclick={() => updateOrderStatus('PREPARING')}
						disabled={updatingStatus}
					>
						{t('ord_detail_btn_preparing')}
					</Button>
					{#if order.driver_id || order.driver?.id}
						<Button
							class="bg-indigo-600 hover:bg-indigo-700 text-white rounded-xl text-xs h-9 px-3.5 shadow-sm"
							onclick={() => updateOrderStatus('PICKED_UP')}
							disabled={updatingStatus}
						>
							{t('ord_detail_btn_pickup')}
						</Button>
					{/if}
				{:else if ordStatus === 'PREPARING'}
					<Button
						class="bg-amber-600 hover:bg-amber-700 text-white rounded-xl text-xs h-9 px-3.5 shadow-sm"
						onclick={() => updateOrderStatus('READY_FOR_PICKUP')}
						disabled={updatingStatus}
					>
						{t('ord_detail_btn_ready')}
					</Button>
				{:else if ordStatus === 'READY' || ordStatus === 'READY_FOR_PICKUP' || ordStatus === 'RIDER_ASSIGNED' || ordStatus === 'ASSIGNED'}
					<Button
						class="bg-indigo-600 hover:bg-indigo-700 text-white rounded-xl text-xs h-9 px-3.5 shadow-sm"
						onclick={() => updateOrderStatus('PICKED_UP')}
						disabled={updatingStatus}
					>
						{t('ord_detail_btn_pickup')}
					</Button>
				{:else if ordStatus === 'PICKED_UP' || ordStatus === 'ON_THE_WAY'}
					<Button
						class="bg-emerald-600 hover:bg-emerald-700 text-white rounded-xl text-xs h-9 px-3.5 shadow-sm"
						onclick={() => updateOrderStatus('DELIVERED')}
						disabled={updatingStatus}
					>
						{t('ord_detail_btn_delivered')}
					</Button>
				{/if}

				{#if !isLocked}
					<Button
						variant="outline"
						class="border-rose-200 text-rose-600 hover:bg-rose-50 rounded-xl text-xs h-9 px-3.5"
						onclick={() => {
							cancelReason = '';
							showCancelModal = true;
						}}
						disabled={updatingStatus}
					>
						<XCircle class="w-3.5 h-3.5 mr-1.5" />
						<span>{t('ord_detail_btn_cancel')}</span>
					</Button>
				{/if}

				<Button
					variant="outline"
					class="border-amber-200 text-amber-700 hover:bg-amber-50 rounded-xl text-xs h-9 px-3"
					onclick={() =>
						order && printContent(generateKOT(order), `KOT #${order.order_number}`)}
				>
					<Printer class="w-3.5 h-3.5 mr-1.5" />
					<span>{t('ord_detail_btn_kot')}</span>
				</Button>
				<Button
					variant="outline"
					class="border-emerald-200 text-emerald-700 hover:bg-emerald-50 rounded-xl text-xs h-9 px-3"
					onclick={handlePrintReceipt}
				>
					<Receipt class="w-3.5 h-3.5 mr-1.5" />
					<span>{t('ord_detail_btn_receipt')}</span>
				</Button>
			</div>
		{/if}
	</div>

	{#if loading}
		<div class="py-24 text-center text-slate-400">
			<RefreshCw class="w-8 h-8 animate-spin mx-auto text-[#5B4DFF] mb-3" />
			<p class="text-sm">{t('ord_detail_loading')}</p>
		</div>
	{:else if order}
		<!-- Cancelled Reason Alert Banner -->
		{#if order.cancel_reason}
			<div
				class="p-4 rounded-2xl bg-rose-50 border border-rose-200 text-rose-800 flex items-start gap-3"
			>
				<XCircle class="w-5 h-5 text-rose-600 shrink-0 mt-0.5" />
				<div class="text-xs space-y-0.5">
					<div class="font-bold text-rose-900">
						{t('ord_detail_cancelled_reason')}
						{#if order.cancelled_by}
							<span class="font-normal text-rose-600 ml-1">({order.cancelled_by})</span>
						{/if}
					</div>
					<p class="text-rose-700">{order.cancel_reason}</p>
				</div>
			</div>
		{/if}

		<!-- Main 2-Column Layout -->
		<div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
			<!-- LEFT COLUMN (65%): Customer Info, Items, Billing, Security PINs, Timeline -->
			<div class="lg:col-span-2 space-y-6">
				<!-- 1. Customer & Delivery Information Card -->
				<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
					<CardHeader
						class="p-6 border-b border-slate-100 flex flex-row items-center justify-between"
					>
						<CardTitle class="text-sm font-bold text-slate-900 flex items-center gap-2">
							<User class="w-4 h-4 text-[#5B4DFF]" />
							<span>{t('ord_detail_customer_delivery')}</span>
						</CardTitle>
						{#if order.customer?.is_vip}
							<Badge
								class="bg-amber-500 text-white border-0 text-[10px] font-bold px-2.5 py-0.5 inline-flex items-center gap-1"
							>
								<Star class="w-3 h-3 fill-white" />
								<span>{t('admin_vip_customer')}</span>
							</Badge>
						{/if}
					</CardHeader>
					<CardContent class="p-6 grid grid-cols-1 md:grid-cols-2 gap-6">
						<div>
							<div class="text-[11px] font-semibold text-slate-400 uppercase tracking-wider">
								{t('ord_detail_customer_contact')}
							</div>
							<div class="mt-2 text-base font-bold text-slate-900">
								{order.customer_name}
							</div>
							<div class="mt-1 text-xs text-slate-600 flex items-center gap-1.5">
								<Phone class="w-3.5 h-3.5 text-slate-400" />
								<span>{order.customer_phone}</span>
								<button
									type="button"
									onclick={() =>
										copyToClipboard(
											order?.customer_phone || '',
											t('ord_detail_customer_contact')
										)}
									class="text-[#5B4DFF] hover:underline text-[11px] ml-1 font-medium"
								>
									{t('ord_detail_copy')}
								</button>
							</div>
							{#if order.customer_email}
								<div class="mt-1 text-xs text-slate-500 flex items-center gap-1.5">
									<Mail class="w-3.5 h-3.5 text-slate-400" />
									<span>{order.customer_email}</span>
								</div>
							{/if}
						</div>

						<div>
							<div class="text-[11px] font-semibold text-slate-400 uppercase tracking-wider">
								{t('ord_detail_delivery_address')}
							</div>
							<div class="mt-2 text-xs font-semibold text-slate-800 flex items-start gap-1.5">
								<MapPin class="w-4 h-4 text-rose-500 shrink-0 mt-0.5" />
								<span>{order.delivery_address || '—'}</span>
							</div>
							{#if order.delivery_notes}
								<div
									class="mt-2.5 p-2.5 rounded-xl bg-amber-50 border border-amber-200/60 text-amber-800 text-xs"
								>
									<span class="font-bold">{t('ord_detail_delivery_notes')}:</span>
									{order.delivery_notes}
								</div>
							{/if}
						</div>
					</CardContent>
				</Card>

				<!-- 2. Ordered Items Table Card -->
				<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white overflow-hidden">
					<CardHeader
						class="p-6 border-b border-slate-100 flex flex-row items-center justify-between"
					>
						<div>
							<CardTitle class="text-sm font-bold text-slate-900 flex items-center gap-2">
								<ShoppingBag class="w-4 h-4 text-[#5B4DFF]" />
								<span>{t('ord_detail_ordered_items')}</span>
							</CardTitle>
							<p class="text-xs text-slate-400 mt-0.5">
								{t('ord_detail_restaurant_merchant')}:
								{order.restaurant_name || order.merchant_name || 'KAZI'}
							</p>
						</div>
						<Badge variant="outline" class="border-slate-200 text-slate-600 text-xs font-semibold">
							{t('ord_detail_items_count', { count: order.items?.length || 0 })}
						</Badge>
					</CardHeader>
					<div class="overflow-x-auto">
						<Table.Root>
							<Table.Header class="bg-slate-50/70 border-b border-slate-100">
								<Table.Row>
									<Table.Head class="font-bold text-slate-700 text-xs">
										{t('ord_detail_col_item')}
									</Table.Head>
									<Table.Head class="font-bold text-slate-700 text-xs text-center">
										{t('ord_detail_col_qty')}
									</Table.Head>
									<Table.Head class="font-bold text-slate-700 text-xs text-right">
										{t('ord_detail_col_unit_price')}
									</Table.Head>
									<Table.Head class="font-bold text-slate-700 text-xs text-right">
										{t('ord_detail_col_total')}
									</Table.Head>
								</Table.Row>
							</Table.Header>
							<Table.Body>
								{#each order.items || [] as item}
									<Table.Row class="hover:bg-slate-50/50">
										<Table.Cell class="text-xs">
											<div class="font-bold text-slate-900">{item.item_name}</div>
											{#if item.addons_text}
												<div class="text-[11px] text-[#5B4DFF] mt-0.5">
													+ {item.addons_text}
												</div>
											{/if}
										</Table.Cell>
										<Table.Cell class="text-xs text-center font-bold text-slate-800">
											{formatNumber(item.quantity)}×
										</Table.Cell>
										<Table.Cell class="text-xs text-right text-slate-600">
											{formatPrice(item.unit_price)}
										</Table.Cell>
										<Table.Cell class="text-xs text-right font-extrabold text-slate-900">
											{formatPrice(item.subtotal)}
										</Table.Cell>
									</Table.Row>
								{/each}
							</Table.Body>
						</Table.Root>
					</div>
				</Card>

				<!-- 3. Billing & Pricing Breakdown Card -->
				<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
					<CardHeader
						class="p-6 border-b border-slate-100 flex flex-row items-center justify-between gap-2"
					>
						<CardTitle class="text-sm font-bold text-slate-900 flex items-center gap-2">
							<FileText class="w-4 h-4 text-[#5B4DFF]" />
							<span>{t('ord_detail_billing_title')}</span>
						</CardTitle>

						<Button
							variant="outline"
							size="sm"
							class="rounded-xl text-xs h-8 px-3 font-semibold flex items-center gap-1.5 {isPaid
								? 'border-amber-200 text-amber-700 hover:bg-amber-50'
								: 'border-emerald-200 text-emerald-700 hover:bg-emerald-50'}"
							onclick={togglePaymentStatus}
							disabled={updatingPayment}
						>
							<CreditCard class="w-3.5 h-3.5" />
							<span>{isPaid ? t('ord_detail_mark_unpaid') : t('ord_detail_mark_paid')}</span>
						</Button>
					</CardHeader>
					<CardContent class="p-6 space-y-3">
						<div class="flex items-center justify-between text-xs text-slate-600">
							<span>{t('ord_detail_items_total')}:</span>
							<span class="font-semibold text-slate-800">{formatPrice(order.items_total)}</span>
						</div>
						<div class="flex items-center justify-between text-xs text-slate-600">
							<span>{t('ord_detail_delivery_fee')}:</span>
							<span class="font-semibold text-slate-800">
								{formatPrice(order.delivery_fee ?? 0)}
							</span>
						</div>
						<div class="flex items-center justify-between text-xs text-slate-600">
							<span>{t('ord_detail_platform_fee')}:</span>
							<span class="font-semibold text-slate-800">
								{formatPrice(order.platform_fee ?? order.service_fee ?? 0)}
							</span>
						</div>
						{#if (order.tax_amount ?? 0) > 0}
							<div class="flex items-center justify-between text-xs text-slate-600">
								<span>{t('ord_detail_tax')}:</span>
								<span class="font-semibold text-slate-800">
									{formatPrice(order.tax_amount ?? 0)}
								</span>
							</div>
						{/if}
						{#if (order.discount_amount ?? 0) > 0}
							<div class="flex items-center justify-between text-xs text-emerald-600">
								<span class="flex items-center gap-1.5">
									<span>{t('ord_detail_coupon_discount')}:</span>
									{#if order.promo_code}
										<span
											class="inline-flex items-center gap-1 px-1.5 py-0.5 rounded-md bg-emerald-50 border border-emerald-200 text-[10px] font-bold text-emerald-700 font-mono"
										>
											<Tag class="w-2.5 h-2.5" />
											{order.promo_code}
										</span>
									{/if}
								</span>
								<span class="font-bold">- {formatPrice(order.discount_amount ?? 0)}</span>
							</div>
						{/if}
						{#if (order.rider_tip ?? 0) > 0}
							<div class="flex items-center justify-between text-xs text-slate-600">
								<span>{t('ord_detail_rider_tip')}:</span>
								<span class="font-semibold text-slate-800">
									{formatPrice(order.rider_tip ?? 0)}
								</span>
							</div>
						{/if}

						<div class="pt-3 border-t border-slate-200 flex items-center justify-between">
							<div>
								<div class="text-base font-extrabold text-slate-900">
									{t('ord_detail_grand_total')}
								</div>
								<div class="text-[11px] text-slate-500 mt-0.5">
									{t('ord_detail_payment_mode')}:
									<span class="font-semibold text-slate-700">
										{getPaymentMethodLabel(order.payment_method)}
									</span>
								</div>
							</div>
							<div class="text-right">
								<div class="text-2xl font-black text-[#5B4DFF]">
									{formatPrice(order.grand_total)}
								</div>
								<span
									class="inline-block mt-0.5 text-xs font-bold {isPaid
										? 'text-emerald-600'
										: isRefunded
											? 'text-rose-600'
											: 'text-amber-600'}"
								>
									{isPaid
										? t('paid')
										: isRefunded
											? t('status_refunded')
											: t('admin_unpaid')}
								</span>
							</div>
						</div>
					</CardContent>
				</Card>

				<!-- 4. Security Verification PINs Card (Handover PIN & Delivery OTP) -->
				<Card
					class="rounded-2xl shadow-xs bg-gradient-to-r from-violet-50 to-indigo-50 border-violet-100"
				>
					<CardContent class="p-6 grid grid-cols-1 sm:grid-cols-2 gap-6">
						<!-- Handover PIN -->
						<div class="bg-white p-4 rounded-xl border border-violet-200/60 shadow-2xs">
							<div class="flex items-center gap-2 text-xs font-semibold text-slate-500">
								<KeyRound class="w-4 h-4 text-[#5B4DFF]" />
								<span>{t('ord_detail_handover_pin')}</span>
							</div>
							<div class="mt-2 text-3xl font-black tracking-widest text-[#5B4DFF] font-mono">
								{order.handover_pin || '----'}
							</div>
							<p class="text-[10px] text-slate-400 mt-1">
								{t('ord_detail_handover_pin_desc')}
							</p>
						</div>

						<!-- Delivery OTP -->
						<div class="bg-white p-4 rounded-xl border border-emerald-200/60 shadow-2xs">
							<div class="flex items-center gap-2 text-xs font-semibold text-slate-500">
								<ShieldCheck class="w-4 h-4 text-emerald-600" />
								<span>{t('ord_detail_delivery_otp')}</span>
							</div>
							<div class="mt-2 text-3xl font-black tracking-widest text-emerald-600 font-mono">
								{order.delivery_otp || '----'}
							</div>
							<p class="text-[10px] text-slate-400 mt-1">
								{t('ord_detail_delivery_otp_desc')}
							</p>
						</div>
					</CardContent>
				</Card>

				<!-- 5. Order Status Timeline Card -->
				<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
					<CardHeader class="p-6 border-b border-slate-100">
						<CardTitle class="text-sm font-bold text-slate-900 flex items-center gap-2">
							<History class="w-4 h-4 text-[#5B4DFF]" />
							<span>{t('ord_detail_timeline_title')}</span>
						</CardTitle>
					</CardHeader>
					<CardContent class="p-6">
						{#if order.status_history && order.status_history.length > 0}
							<ol class="relative border-l-2 border-slate-100 ml-2.5 space-y-5">
								{#each order.status_history as step (step.id)}
									<li class="pl-5 relative">
										<span
											class="absolute -left-[9px] top-1 w-4 h-4 rounded-full ring-4 {getTimelineDotClass(step.status)}"
										></span>
										<div class="flex flex-wrap items-center justify-between gap-2">
											<div class="flex flex-wrap items-center gap-2">
												<span
													class="inline-block px-2.5 py-0.5 rounded-full text-[11px] font-semibold border {getStatusBadgeClass(step.status)}"
												>
													{getStatusLabel(step.status)}
												</span>
												{#if step.changed_by_role}
													<span
														class="text-[10px] font-semibold uppercase tracking-wide px-1.5 py-0.5 rounded bg-slate-100 text-slate-500"
													>
														{step.changed_by_role}
													</span>
												{/if}
											</div>
											<span class="text-[11px] text-slate-400">
												{formatDateTime(step.created_at)}
											</span>
										</div>
										{#if step.note}
											<p class="mt-1.5 text-xs text-slate-600 bg-slate-50 rounded-lg px-3 py-1.5 border border-slate-100">
												{step.note}
											</p>
										{/if}
									</li>
								{/each}
							</ol>
						{:else}
							<div class="text-center py-6 text-xs text-slate-400">
								{t('ord_detail_timeline_empty')}
							</div>
						{/if}
					</CardContent>
				</Card>
			</div>

			<!-- RIGHT COLUMN (35%): Fraud Risk, Call Desk, In-House Rider, Steadfast 3PL -->
			<div class="space-y-6">
				<!-- 1. SmartPOS Fraud Risk Assessment -->
				<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
					<CardHeader
						class="p-6 border-b border-slate-100 flex flex-row items-center justify-between"
					>
						<CardTitle class="text-sm font-bold text-slate-900 flex items-center gap-2">
							<AlertTriangle class="w-4 h-4 text-amber-500" />
							<span>{t('ord_detail_fraud_title')}</span>
						</CardTitle>
						<Badge
							class="text-[11px] font-bold px-2 py-0.5 border"
							style="background-color: {order.customer?.risk_color || '#10B981'}15; color: {order.customer?.risk_color || '#10B981'}; border-color: {order.customer?.risk_color || '#10B981'}40;"
						>
							{order.customer?.risk_level || 'LOW'} RISK
						</Badge>
					</CardHeader>
					<CardContent class="p-6 space-y-4">
						<div class="grid grid-cols-2 gap-3 text-center">
							<div class="p-3 rounded-xl bg-slate-50 border border-slate-100">
								<div class="text-[10px] font-semibold text-slate-400 uppercase">
									{t('ord_detail_total_orders')}
								</div>
								<div class="text-lg font-bold text-slate-900 mt-1">
									{formatNumber(order.customer?.total_orders ?? 0)}
								</div>
							</div>
							<div class="p-3 rounded-xl bg-slate-50 border border-slate-100">
								<div class="text-[10px] font-semibold text-slate-400 uppercase">
									{t('ord_detail_returns_cancels')}
								</div>
								<div class="text-lg font-bold text-rose-600 mt-1">
									{formatNumber(order.customer?.return_count ?? 0)}
								</div>
							</div>
						</div>

						<div class="space-y-1.5 text-xs text-slate-600">
							<div class="flex items-center justify-between">
								<span>{t('ord_detail_return_rate')}:</span>
								<span
									class="font-bold {(order.customer?.return_rate ?? 0) > 20
										? 'text-rose-600'
										: 'text-emerald-600'}"
								>
									{formatNumber((order.customer?.return_rate ?? 0).toFixed(1))}%
								</span>
							</div>
							{#if order.customer?.visitor_ip}
								<div class="flex items-center justify-between">
									<span>{t('ord_detail_visitor_ip')}:</span>
									<span class="font-mono text-[11px] text-slate-700">
										{order.customer.visitor_ip}
									</span>
								</div>
							{/if}
						</div>
					</CardContent>
				</Card>

				<!-- 2. Staff Call Verification Desk -->
				<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
					<CardHeader class="p-6 border-b border-slate-100">
						<CardTitle class="text-sm font-bold text-slate-900 flex items-center gap-2">
							<PhoneCall class="w-4 h-4 text-[#5B4DFF]" />
							<span>{t('ord_detail_call_desk_title')}</span>
						</CardTitle>
						<p class="text-xs text-slate-400 mt-0.5">
							{t('ord_detail_call_desk_sub')}
						</p>
					</CardHeader>
					<CardContent class="p-6 space-y-4">
						<div>
							<label
								for="call-status-select"
								class="text-xs font-semibold text-slate-700 block mb-1.5"
							>
								{t('ord_detail_select_call_status')}
							</label>
							<select
								id="call-status-select"
								bind:value={callStatus}
								class="w-full h-10 px-3 rounded-xl bg-slate-50 border border-slate-200 text-xs font-medium focus:ring-2 focus:ring-[#5B4DFF] focus:outline-none"
							>
								<option value="PENDING">{t('admin_call_pending')}</option>
								<option value="CONFIRMED_BY_PHONE">{t('admin_call_confirmed')}</option>
								<option value="BUSY">{t('admin_call_busy')}</option>
								<option value="NO_RESPONSE">{t('admin_call_no_resp')}</option>
								<option value="CANCELLED_BY_CUSTOMER">
									{t('ord_call_cancelled_by_customer')}
								</option>
							</select>
						</div>

						<div>
							<label
								for="staff-notes-input"
								class="text-xs font-semibold text-slate-700 block mb-1.5"
							>
								{t('ord_detail_staff_notes')}
							</label>
							<Textarea
								id="staff-notes-input"
								bind:value={staffNotes}
								placeholder={t('ord_detail_staff_notes_ph')}
								class="min-h-24 text-xs rounded-xl border-slate-200 bg-slate-50 focus-visible:ring-[#5B4DFF]"
							/>
						</div>

						<Button
							class="w-full bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl text-xs h-10 font-medium shadow-sm"
							onclick={saveCallVerification}
							disabled={savingNotes}
						>
							<CheckCircle2 class="w-3.5 h-3.5 mr-1.5" />
							<span>{t('ord_detail_save_call_btn')}</span>
						</Button>
					</CardContent>
				</Card>

				<!-- 3. In-House KAZI Rider Assignment Card -->
				<Card class="rounded-2xl border-emerald-200/80 shadow-xs bg-white text-slate-900">
					<CardHeader class="p-5 border-b border-slate-100">
						<CardTitle class="text-sm font-bold text-slate-900 flex items-center justify-between gap-2">
							<span class="flex items-center gap-2">
								<Bike class="w-4 h-4 text-emerald-600" />
								<span>{t('ord_detail_rider_title')}</span>
							</span>
							<a
								href="/admin/dispatch"
								class="text-[11px] font-bold text-[#5B4DFF] hover:underline whitespace-nowrap"
							>
								{t('ord_detail_dispatch_board')} →
							</a>
						</CardTitle>
						<p class="text-xs text-slate-500 mt-0.5">
							{t('ord_detail_rider_sub')}
						</p>
					</CardHeader>
					<CardContent class="p-5 space-y-3.5">
						{#if order.driver}
							<!-- Assigned Rider Summary Card -->
							<div
								class="p-3.5 rounded-xl bg-emerald-50/80 border border-emerald-200 space-y-2"
							>
								<div class="flex items-center justify-between gap-2">
									<span
										class="text-[11px] font-bold text-emerald-800 uppercase tracking-wide flex items-center gap-1.5"
									>
										<UserCheck class="w-3.5 h-3.5 text-emerald-600" />
										<span>{t('ord_detail_assigned_rider')}</span>
									</span>
									<a
										href="/admin/fleet/live-map"
										class="text-[11px] font-bold text-emerald-700 hover:text-emerald-900 hover:underline flex items-center gap-1"
									>
										<span>{t('ord_detail_live_map')}</span>
										<ExternalLink class="w-3 h-3" />
									</a>
								</div>

								<div class="flex items-center justify-between gap-2">
									<div class="font-bold text-sm text-slate-900">
										{order.driver.full_name || 'KAZI Rider'}
									</div>
									{#if order.driver.rating_avg}
										<span
											class="inline-flex items-center gap-0.5 text-[11px] font-bold text-amber-600 bg-white px-2 py-0.5 rounded-full border border-amber-200"
										>
											<Star class="w-3 h-3 fill-amber-500 text-amber-500" />
											{formatNumber(Number(order.driver.rating_avg).toFixed(1))}
										</span>
									{/if}
								</div>

								{#if order.driver.phone}
									<div class="text-xs text-slate-600 flex items-center gap-1.5">
										<Phone class="w-3.5 h-3.5 text-emerald-600" />
										<span>{order.driver.phone}</span>
										<button
											type="button"
											onclick={() =>
												copyToClipboard(
													order?.driver?.phone || '',
													t('ord_detail_assigned_rider')
												)}
											class="text-[#5B4DFF] hover:underline text-[11px] font-medium ml-1"
										>
											{t('ord_detail_copy')}
										</button>
									</div>
								{/if}

								{#if order.driver.vehicle_type || order.driver.vehicle_number}
									<div class="text-[11px] text-slate-500 flex items-center gap-1.5">
										<Bike class="w-3.5 h-3.5 text-slate-400" />
										<span class="capitalize">{order.driver.vehicle_type || 'bike'}</span>
										{#if order.driver.vehicle_number}
											<span>·</span>
											<span class="font-mono font-semibold text-slate-700">
												{order.driver.vehicle_number}
											</span>
										{/if}
									</div>
								{/if}
							</div>
						{/if}

						{#if isLocked}
							<div
								class="p-3.5 rounded-xl bg-slate-50 border border-slate-200 text-slate-600 text-xs flex items-start gap-2.5"
							>
								<Lock class="w-4 h-4 text-slate-400 shrink-0 mt-0.5" />
								<span>{t('ord_detail_locked_notice')}</span>
							</div>
						{:else}
							<select
								bind:value={selectedRiderId}
								aria-label={t('ord_detail_select_rider')}
								class="w-full h-10 px-3 rounded-xl border border-slate-200 bg-slate-50 text-xs font-medium text-slate-800 focus:ring-2 focus:ring-emerald-500 focus:outline-none"
							>
								<option value="">{t('ord_detail_select_rider')}</option>
								{#each fleetDrivers as drv}
									<option value={drv.id}>
										{drv.status === 'online' ? '🟢' : drv.status === 'busy' ? '🟡' : '⚪'}
										{drv.full_name || drv.user?.full_name || 'KAZI Rider'}
										({drv.vehicle_type || 'bike'}{drv.vehicle_number
											? ' · ' + drv.vehicle_number
											: ''}) ★{formatNumber(Number(drv.rating_avg || 5).toFixed(1))}
									</option>
								{/each}
							</select>
							<Button
								class="w-full bg-emerald-600 hover:bg-emerald-700 text-white rounded-xl text-xs h-10 font-bold cursor-pointer"
								onclick={assignKaziRider}
								disabled={assigningRider || !selectedRiderId}
							>
								<UserCheck class="w-4 h-4 mr-1.5" />
								<span>
									{assigningRider
										? t('ord_detail_assigning')
										: t('ord_detail_assign_rider_btn')}
								</span>
							</Button>
						{/if}
					</CardContent>
				</Card>

				<!-- 4. Steadfast 3PL Logistics Booking Card -->
				<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white text-slate-900">
					<CardHeader class="p-6 border-b border-slate-100">
						<CardTitle class="text-sm font-bold text-slate-900 flex items-center gap-2">
							<Truck class="w-4 h-4 text-[#5B4DFF]" />
							<span>{t('ord_detail_courier_title')}</span>
						</CardTitle>
						<p class="text-xs text-slate-500 mt-0.5">
							{t('ord_detail_courier_sub')}
						</p>
					</CardHeader>
					<CardContent class="p-6 space-y-4">
						{#if order.consignment}
							<!-- Consignment Booked Status -->
							<div class="p-4 rounded-xl bg-slate-50 border border-slate-200/60 space-y-3">
								<div class="flex items-center justify-between">
									<span class="text-xs font-semibold text-emerald-700 flex items-center gap-1.5">
										<CheckCircle2 class="w-4 h-4 text-emerald-600" />
										<span>{t('ord_detail_courier_active')}</span>
									</span>
									<Badge class="bg-[#5B4DFF] text-white text-[10px]">
										{order.consignment.courier_status}
									</Badge>
								</div>
								<div class="space-y-1.5 text-xs">
									<div class="flex items-center justify-between">
										<span class="text-slate-500">{t('ord_detail_tracking_code')}:</span>
										<button
											type="button"
											onclick={() =>
												copyToClipboard(
													order?.consignment?.tracking_code || '',
													t('ord_detail_tracking_code')
												)}
											class="font-mono font-bold text-slate-900 hover:text-[#5B4DFF] flex items-center gap-1"
										>
											<span>{order.consignment.tracking_code}</span>
											<Copy class="w-3 h-3 text-slate-400" />
										</button>
									</div>
									<div class="flex items-center justify-between">
										<span class="text-slate-500">{t('ord_detail_consignment_id')}:</span>
										<span class="font-mono text-slate-700">
											{order.consignment.consignment_id}
										</span>
									</div>
									<div class="flex items-center justify-between">
										<span class="text-slate-500">{t('ord_detail_cod_amount')}:</span>
										<span class="font-bold text-emerald-700">
											{formatPrice(Math.round((order.consignment.cod_amount || 0) / 100))}
										</span>
									</div>
								</div>
								<div class="pt-2 border-t border-slate-200/60 flex items-center justify-between">
									<a
										href="/admin/courier-hub"
										class="text-[11px] text-[#5B4DFF] hover:underline font-semibold flex items-center gap-1"
									>
										<span>{t('ord_detail_view_courier_hub')}</span>
										<ExternalLink class="w-3 h-3" />
									</a>
									<span class="text-[10px] text-slate-400 uppercase font-semibold">
										{order.consignment.courier_name || 'Steadfast'} 3PL
									</span>
								</div>
							</div>
						{:else if isLocked}
							<div
								class="p-3.5 rounded-xl bg-slate-50 border border-slate-200 text-slate-600 text-xs flex items-start gap-2.5"
							>
								<Lock class="w-4 h-4 text-slate-400 shrink-0 mt-0.5" />
								<span>{t('ord_detail_locked_notice')}</span>
							</div>
						{:else}
							<!-- Booking Form -->
							<div class="grid grid-cols-2 gap-2.5">
								<div>
									<label
										for="courier-provider-select"
										class="text-xs text-slate-700 block mb-1 font-medium"
									>
										{i18n.isBangla ? 'কুরিয়ার পার্টনার' : 'Courier Partner'}
									</label>
									<select
										id="courier-provider-select"
										bind:value={courierProvider}
										class="w-full h-10 px-2.5 bg-slate-50 border border-slate-200 text-slate-900 rounded-xl text-xs font-medium"
									>
										<option value="steadfast">Steadfast 3PL</option>
										<option value="pathao">Pathao Courier</option>
										<option value="redx">RedX Logistics</option>
									</select>
								</div>
								<div>
									<label
										for="courier-zone-select"
										class="text-xs text-slate-700 block mb-1 font-medium"
									>
										{i18n.isBangla ? 'ডেলিভারি জোন' : 'Delivery Zone'}
									</label>
									<select
										id="courier-zone-select"
										bind:value={courierZone}
										class="w-full h-10 px-2.5 bg-slate-50 border border-slate-200 text-slate-900 rounded-xl text-xs font-medium"
									>
										<option value="inside_dhaka">{i18n.isBangla ? 'ঢাকার ভেতরে' : 'Inside Dhaka'}</option>
										<option value="outside_dhaka">{i18n.isBangla ? 'ঢাকার বাইরে' : 'Outside Dhaka'}</option>
									</select>
								</div>
							</div>
							<div>
								<label
									for="courier-cod-input"
									class="text-xs text-slate-700 block mb-1 font-medium"
								>
									{t('ord_detail_cod_input_label')}
								</label>
								<Input
									id="courier-cod-input"
									type="number"
									bind:value={courierCOD}
									class="bg-slate-50 border-slate-200 text-slate-900 rounded-xl text-xs h-10"
								/>
							</div>

							<Button
								class="w-full bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl text-xs h-10 font-medium shadow-md shadow-[#5B4DFF]/25"
								onclick={bookSteadfast}
								disabled={bookingCourier}
							>
								<Truck class="w-3.5 h-3.5 mr-1.5 {bookingCourier ? 'animate-bounce' : ''}" />
								<span>{t('ord_detail_book_steadfast_btn')}</span>
							</Button>
						{/if}
					</CardContent>
				</Card>
			</div>
		</div>
	{/if}
</div>

<!-- Cancel Confirmation Modal -->
{#if showCancelModal}
	<div
		class="fixed inset-0 z-50 bg-slate-900/50 backdrop-blur-xs flex items-center justify-center p-4"
		role="dialog"
		aria-modal="true"
		aria-labelledby="cancel-modal-title"
	>
		<div class="bg-white rounded-2xl border border-slate-200 shadow-2xl max-w-md w-full overflow-hidden">
			<div class="px-6 py-4 border-b border-slate-100 flex items-center justify-between">
				<h2
					id="cancel-modal-title"
					class="text-sm font-bold text-slate-900 flex items-center gap-2"
				>
					<XCircle class="w-4 h-4 text-rose-600" />
					<span>{t('ord_detail_cancel_modal_title')}</span>
				</h2>
				<button
					type="button"
					onclick={() => (showCancelModal = false)}
					disabled={updatingStatus}
					class="text-slate-400 hover:text-slate-600 p-1 rounded-lg"
				>
					<X class="w-4 h-4" />
				</button>
			</div>

			<div class="p-6 space-y-4">
				<div>
					<label
						for="cancel-reason-input"
						class="text-xs font-semibold text-slate-700 block mb-1.5"
					>
						{t('ord_detail_cancel_reason_label')}
					</label>
					<Textarea
						id="cancel-reason-input"
						bind:value={cancelReason}
						placeholder={t('ord_detail_cancel_reason_ph')}
						class="min-h-24 text-xs rounded-xl border-slate-200 bg-slate-50 focus-visible:ring-rose-500"
					/>
				</div>

				<div class="flex items-center justify-end gap-2 pt-2">
					<Button
						variant="outline"
						class="rounded-xl border-slate-200 text-xs h-9 px-4"
						onclick={() => (showCancelModal = false)}
						disabled={updatingStatus}
					>
						{t('cancel')}
					</Button>
					<Button
						class="bg-rose-600 hover:bg-rose-700 text-white rounded-xl text-xs h-9 px-4 font-semibold"
						onclick={() => updateOrderStatus('CANCELLED', cancelReason)}
						disabled={updatingStatus}
					>
						{t('ord_detail_confirm_cancel')}
					</Button>
				</div>
			</div>
		</div>
	</div>
{/if}
