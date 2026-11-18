<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { api } from '$lib/api';
	import { normalizeStatus, toBackendStatus } from '$lib/utils';
	import { i18n, formatNumber, formatPrice } from '$lib/i18n/index.svelte.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Package,
		Clock,
		CheckCircle2,
		XCircle,
		Bike,
		CookingPot,
		RotateCw,
		ChevronDown,
		ChevronUp,
		Banknote,
		MapPin,
		CalendarDays,
		TrendingUp,
		ShoppingBag,
		Printer,
		Receipt,
		Search,
		X
	} from 'lucide-svelte';
	import { printContent } from '$lib/utils/print';
	import { generateKOT } from '$lib/components/print/kot-template';
	import { generateReceipt } from '$lib/components/print/receipt-template';

	interface OrderItemAddon {
		id?: string;
		addon_name?: string;
		name?: string;
		price?: number;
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

	interface Order {
		id: string;
		order_number: string;
		customer_id: string;
		restaurant_id: string;
		rider_id?: string;
		driver_id?: string;
		status: string;
		items_total: number;
		delivery_fee?: number;
		platform_fee?: number;
		discount_amount?: number;
		tip_amount?: number;
		grand_total: number;
		payment_method: string;
		payment_status: string;
		handover_pin: string;
		delivery_otp?: string;
		delivery_address: string;
		delivery_notes?: string;
		prep_time_minutes: number;
		created_at: string;
		items?: OrderItem[];
	}

	interface MerchantProfile {
		id: string;
		name: string;
		phone?: string;
		address?: string;
	}

	type TabKey =
		| 'all'
		| 'pending'
		| 'confirmed'
		| 'preparing'
		| 'ready'
		| 'picked_up'
		| 'delivered'
		| 'cancelled';

	let merchant = $state<MerchantProfile | null>(null);
	let orders = $state<Order[]>([]);
	let loading = $state(true);
	let refreshing = $state(false);
	let activeTab = $state<TabKey>('all');
	let searchQuery = $state('');
	let expandedOrderId = $state<string | null>(null);
	let updatingOrderId = $state<string | null>(null);
	let dispatchingOrderId = $state<string | null>(null);
	let pollTimer: ReturnType<typeof setInterval> | null = null;

	const TABS = $derived<{ key: TabKey; label: string; backendStatus?: string }[]>(
		i18n.isBangla
			? [
					{ key: 'all', label: 'সকল অর্ডার' },
					{ key: 'pending', label: 'নতুন', backendStatus: 'pending' },
					{ key: 'confirmed', label: 'কনফার্মড', backendStatus: 'confirmed' },
					{ key: 'preparing', label: 'রান্না হচ্ছে', backendStatus: 'preparing' },
					{ key: 'ready', label: 'রেডি', backendStatus: 'ready' },
					{ key: 'picked_up', label: 'পিকআপ হয়েছে', backendStatus: 'picked_up' },
					{ key: 'delivered', label: 'সম্পন্ন', backendStatus: 'delivered' },
					{ key: 'cancelled', label: 'বাতিল', backendStatus: 'cancelled' }
				]
			: [
					{ key: 'all', label: 'All Orders' },
					{ key: 'pending', label: 'New', backendStatus: 'pending' },
					{ key: 'confirmed', label: 'Confirmed', backendStatus: 'confirmed' },
					{ key: 'preparing', label: 'Preparing', backendStatus: 'preparing' },
					{ key: 'ready', label: 'Ready', backendStatus: 'ready' },
					{ key: 'picked_up', label: 'Picked Up', backendStatus: 'picked_up' },
					{ key: 'delivered', label: 'Delivered', backendStatus: 'delivered' },
					{ key: 'cancelled', label: 'Cancelled', backendStatus: 'cancelled' }
				]
	);

	function tabCount(tabKey: TabKey, backendStatus?: string): number {
		if (tabKey === 'all' || !backendStatus) return orders.length;
		const normalized = normalizeStatus(backendStatus);
		return orders.filter((o) => o.status === normalized).length;
	}

	let filteredOrders = $derived.by(() => {
		const tab = TABS.find((t) => t.key === activeTab);
		let list = orders;
		if (tab && tab.backendStatus) {
			const frontendStatus = normalizeStatus(tab.backendStatus);
			list = list.filter((o) => o.status === frontendStatus);
		}
		const q = searchQuery.trim().toLowerCase();
		if (q) {
			list = list.filter((o) => {
				const numMatch = (o.order_number || '').toLowerCase().includes(q);
				const addrMatch = (o.delivery_address || '').toLowerCase().includes(q);
				const itemMatch = (o.items || []).some((it) =>
					(it.item_name || '').toLowerCase().includes(q)
				);
				return numMatch || addrMatch || itemMatch;
			});
		}
		return list;
	});

	let todayOrders = $derived.by(() => {
		const today = new Date().toDateString();
		return orders.filter((o) => new Date(o.created_at).toDateString() === today);
	});
	// Exclude CANCELLED orders so cancelled tickets never inflate today's revenue
	let todayValidOrders = $derived(todayOrders.filter((o) => o.status !== 'CANCELLED'));
	let todayRevenue = $derived(
		todayValidOrders.reduce((sum, o) => sum + Number(o.grand_total || 0), 0)
	);
	let todayPendingCount = $derived(
		orders.filter((o) => o.status === 'PLACED').length
	);

	async function fetchMerchantProfile() {
		try {
			const res = await api.get<any>('/restaurants/my');
			if (res.success && res.data) {
				merchant = {
					id: res.data.id,
					name: res.data.business_name || res.data.name || 'KAZI Merchant',
					phone: res.data.phone || '',
					address: res.data.address || ''
				};
			}
		} catch (e) {
			console.warn('Failed to fetch merchant profile', e);
		}
	}

	async function loadOrders(silent = false) {
		if (!merchant?.id) return;
		if (!silent) loading = true;
		else refreshing = true;
		try {
			const res = await api.get<Order[]>(`/orders/merchant/${merchant.id}/all?limit=100`);
			if (res.success && Array.isArray(res.data)) {
				orders = res.data.map((o) => ({
					...o,
					status: normalizeStatus(o.status),
					grand_total: Number(o.grand_total ?? 0),
					items_total: Number(o.items_total ?? 0),
					delivery_fee: Number(o.delivery_fee ?? 0),
					platform_fee: Number(o.platform_fee ?? 0),
					discount_amount: Number(o.discount_amount ?? 0),
					tip_amount: Number(o.tip_amount ?? 0)
				}));
			} else if (!silent) {
				toast.error(
					res.message ||
						res.error ||
						(i18n.isBangla ? 'অর্ডার লোড করতে সমস্যা হয়েছে' : 'Failed to load orders')
				);
			}
		} catch {
			if (!silent) {
				toast.error(i18n.isBangla ? 'অর্ডার লোড করতে সমস্যা হয়েছে' : 'Failed to load orders');
			}
		} finally {
			loading = false;
			refreshing = false;
		}
	}

	async function updateOrderStatus(
		orderId: string,
		newStatus: string,
		successMsg: string,
		notes?: string
	) {
		try {
			updatingOrderId = orderId;
			const backendStatus = toBackendStatus(newStatus);
			const res = await api.put(`/orders/${orderId}/status`, {
				status: backendStatus,
				notes: notes || `Merchant updated to ${backendStatus}`
			});
			if (res.success) {
				toast.success(successMsg);
				await loadOrders(true);
			} else {
				toast.error(
					res.message ||
						res.error ||
						(i18n.isBangla ? 'স্ট্যাটাস আপডেট ব্যর্থ' : 'Status update failed')
				);
			}
		} catch {
			toast.error(i18n.isBangla ? 'সার্ভার এরর' : 'Server error');
		} finally {
			updatingOrderId = null;
		}
	}

	async function rejectOrder(ord: Order) {
		const promptMsg = i18n.isBangla
			? `অর্ডার #${ord.order_number} বাতিল করতে চান? কারণ লিখুন (ঐচ্ছিক):`
			: `Cancel Order #${ord.order_number}? Enter reason (optional):`;
		const reason = window.prompt(promptMsg, i18n.isBangla ? 'আইটেম স্টকে নেই' : 'Item out of stock');
		if (reason === null) return;
		await updateOrderStatus(
			ord.id,
			'CANCELLED',
			i18n.isBangla
				? `অর্ডার #${ord.order_number} বাতিল করা হয়েছে`
				: `Order #${ord.order_number} cancelled`,
			reason.trim() || 'Rejected by merchant'
		);
	}

	async function dispatchRiderForOrder(ord: Order, autoAssign = true) {
		try {
			dispatchingOrderId = ord.id;
			const res = await api.post<any>(`/restaurants/my/orders/${ord.id}/dispatch-rider`, {
				auto_assign: autoAssign
			});
			if (res.success) {
				toast.success(
					res.message ||
						(i18n.isBangla
							? `অর্ডার #${ord.order_number}-এর জন্য রাইডার ডাকা হয়েছে!`
							: `Rider dispatched for Order #${ord.order_number}!`)
				);
				await loadOrders(true);
			} else {
				toast.error(
					res.message ||
						res.error ||
						(i18n.isBangla ? 'রাইডার ডিসপ্যাচ ব্যর্থ হয়েছে' : 'Rider dispatch failed')
				);
			}
		} catch {
			toast.error(
				i18n.isBangla ? 'রাইডার ডাকার সময় সার্ভার ত্রুটি' : 'Server error dispatching rider'
			);
		} finally {
			dispatchingOrderId = null;
		}
	}

	function handlePrintKOT(ord: Order) {
		printContent(generateKOT(ord, i18n.locale), `KOT #${ord.order_number}`);
	}

	function handlePrintReceipt(ord: Order) {
		printContent(
			generateReceipt(
				{ ...ord, amountsInTaka: true },
				merchant
					? { name: merchant.name, phone: merchant.phone, address: merchant.address }
					: undefined,
				i18n.locale
			),
			`Receipt #${ord.order_number}`
		);
	}

	function toggleExpand(orderId: string) {
		expandedOrderId = expandedOrderId === orderId ? null : orderId;
	}

	function getStatusBadge(status: string) {
		const bn = i18n.isBangla;
		switch (status) {
			case 'PLACED':
				return { label: bn ? 'নতুন' : 'New', class: 'bg-amber-50 text-amber-700 border-amber-200' };
			case 'ACCEPTED_BY_RESTAURANT':
				return { label: bn ? 'কনফার্মড' : 'Confirmed', class: 'bg-blue-50 text-blue-700 border-blue-200' };
			case 'PREPARING':
				return { label: bn ? 'রান্না হচ্ছে' : 'Preparing', class: 'bg-purple-50 text-purple-700 border-purple-200' };
			case 'READY_FOR_PICKUP':
				return { label: bn ? 'রেডি' : 'Ready', class: 'bg-emerald-50 text-emerald-700 border-emerald-200' };
			case 'PICKED_UP':
				return { label: bn ? 'পিকআপ হয়েছে' : 'Picked Up', class: 'bg-cyan-50 text-cyan-700 border-cyan-200' };
			case 'DELIVERED':
				return { label: bn ? 'ডেলিভারি সম্পন্ন' : 'Delivered', class: 'bg-green-50 text-green-700 border-green-200' };
			case 'CANCELLED':
				return { label: bn ? 'বাতিল' : 'Cancelled', class: 'bg-rose-50 text-rose-700 border-rose-200' };
			default:
				return { label: status, class: 'bg-slate-50 text-slate-700 border-slate-200' };
		}
	}

	function formatDate(dateStr: string): string {
		try {
			const d = new Date(dateStr);
			return d.toLocaleDateString(i18n.isBangla ? 'bn-BD' : 'en-US', {
				day: 'numeric',
				month: 'short',
				hour: '2-digit',
				minute: '2-digit'
			});
		} catch {
			return dateStr;
		}
	}

	onMount(async () => {
		await fetchMerchantProfile();
		await loadOrders();
		pollTimer = setInterval(() => loadOrders(true), 15000);
	});

	onDestroy(() => {
		if (pollTimer) clearInterval(pollTimer);
	});
</script>

<div class="space-y-6 max-w-6xl">
	<!-- Header -->
	<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4 pb-4 border-b border-slate-200/80">
		<div>
			<h1 class="text-xl sm:text-2xl font-black text-slate-900 tracking-tight flex items-center gap-2.5">
				<div class="w-10 h-10 rounded-xl bg-[#5B4DFF]/10 text-[#5B4DFF] flex items-center justify-center">
					<Package class="w-5 h-5" />
				</div>
				<span>{i18n.isBangla ? 'অর্ডার হিস্টোরি ও ম্যানেজমেন্ট' : 'Order History & Management'}</span>
			</h1>
			<p class="text-xs text-slate-500 mt-1">
				{i18n.isBangla
					? 'আপনার রেস্তোরাঁর সকল অর্ডার — নতুন, চলমান ও সম্পন্ন'
					: 'Manage all incoming, active, and completed restaurant orders'}
			</p>
		</div>

		<Button
			variant="outline"
			size="sm"
			class="rounded-xl border-slate-200/80 text-slate-700 hover:bg-slate-50 h-9 gap-1.5 cursor-pointer"
			onclick={() => loadOrders(true)}
			disabled={loading || refreshing}
		>
			<RotateCw class="w-3.5 h-3.5 {loading || refreshing ? 'animate-spin text-[#5B4DFF]' : ''}" />
			<span class="text-xs">{i18n.isBangla ? 'রিফ্রেশ' : 'Refresh'}</span>
		</Button>
	</div>

	<!-- Summary KPIs -->
	<div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
		<div class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-xs flex items-center justify-between">
			<div>
				<div class="text-[11px] font-bold text-slate-500 uppercase tracking-wider">
					{i18n.isBangla ? 'আজকের অর্ডার' : "Today's Orders"}
				</div>
				<div class="text-2xl font-black text-slate-900 mt-1 font-mono">
					{formatNumber(todayValidOrders.length)}
				</div>
				{#if todayOrders.length > todayValidOrders.length}
					<div class="text-[10px] text-slate-400 mt-0.5">
						{i18n.isBangla
							? `${formatNumber(todayOrders.length - todayValidOrders.length)}টি বাতিল বাদে`
							: `Excl. ${todayOrders.length - todayValidOrders.length} cancelled`}
					</div>
				{/if}
			</div>
			<div class="w-10 h-10 rounded-xl bg-blue-50 text-blue-600 flex items-center justify-center">
				<ShoppingBag class="w-5 h-5" />
			</div>
		</div>

		<div class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-xs flex items-center justify-between">
			<div>
				<div class="text-[11px] font-bold text-slate-500 uppercase tracking-wider">
					{i18n.isBangla ? 'আজকের রেভিনিউ' : "Today's Revenue"}
				</div>
				<div class="text-2xl font-black text-emerald-700 mt-1 font-mono">
					{formatPrice(Math.round(todayRevenue))}
				</div>
				<div class="text-[10px] text-slate-400 mt-0.5">
					{i18n.isBangla ? 'বাতিল অর্ডার বাদে' : 'Excludes cancelled orders'}
				</div>
			</div>
			<div class="w-10 h-10 rounded-xl bg-emerald-50 text-emerald-600 flex items-center justify-center">
				<TrendingUp class="w-5 h-5" />
			</div>
		</div>

		<div class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-xs flex items-center justify-between">
			<div>
				<div class="text-[11px] font-bold text-slate-500 uppercase tracking-wider">
					{i18n.isBangla ? 'পেন্ডিং অর্ডার' : 'Pending Orders'}
				</div>
				<div class="text-2xl font-black text-amber-600 mt-1 font-mono">
					{formatNumber(todayPendingCount)}
				</div>
				{#if todayPendingCount > 0}
					<div class="text-[10px] text-amber-600 font-semibold mt-0.5">
						{i18n.isBangla ? 'তাৎক্ষণিক অ্যাকশন প্রয়োজন' : 'Immediate action needed'}
					</div>
				{/if}
			</div>
			<div class="w-10 h-10 rounded-xl bg-amber-50 text-amber-600 flex items-center justify-center">
				<Clock class="w-5 h-5" />
			</div>
		</div>
	</div>

	<!-- Search + Tabs -->
	<div class="flex flex-col sm:flex-row sm:items-center gap-3">
		<div class="relative flex-1 sm:max-w-xs">
			<Search class="w-4 h-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" />
			<input
				type="text"
				bind:value={searchQuery}
				placeholder={i18n.isBangla ? 'অর্ডার #, ঠিকানা বা আইটেম খুঁজুন...' : 'Search order #, address, or item...'}
				class="w-full pl-9 pr-8 py-2 text-xs bg-white border border-slate-200/80 rounded-xl focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/20 focus:border-[#5B4DFF]"
			/>
			{#if searchQuery}
				<button
					type="button"
					onclick={() => (searchQuery = '')}
					class="absolute right-2.5 top-1/2 -translate-y-1/2 text-slate-400 hover:text-slate-600 cursor-pointer"
				>
					<X class="w-3.5 h-3.5" />
				</button>
			{/if}
		</div>

		<div class="flex items-center gap-1.5 p-1 bg-slate-100/90 rounded-2xl border border-slate-200/60 overflow-x-auto text-xs font-semibold flex-1">
			{#each TABS as tab}
				{@const count = tabCount(tab.key, tab.backendStatus)}
				<button
					type="button"
					onclick={() => (activeTab = tab.key)}
					class="px-3 py-1.5 rounded-xl transition-all whitespace-nowrap cursor-pointer flex items-center gap-1.5 {activeTab ===
					tab.key
						? 'bg-white text-slate-900 font-bold shadow-2xs'
						: 'text-slate-600 hover:text-slate-900'}"
				>
					<span>{tab.label}</span>
					<span
						class="text-[10px] font-mono px-1.5 py-0.2 rounded-md {activeTab === tab.key
							? 'bg-[#5B4DFF]/10 text-[#5B4DFF]'
							: 'bg-slate-200/70 text-slate-500'}"
					>
						{formatNumber(count)}
					</span>
				</button>
			{/each}
		</div>
	</div>

	<!-- Orders List -->
	{#if loading}
		<div class="py-24 text-center bg-white rounded-2xl border border-slate-200/80">
			<div class="w-10 h-10 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin mx-auto mb-3"></div>
			<p class="text-xs font-semibold text-slate-500">
				{i18n.isBangla ? 'অর্ডার লোড হচ্ছে...' : 'Loading orders...'}
			</p>
		</div>
	{:else if filteredOrders.length === 0}
		<div class="p-16 rounded-2xl border border-slate-200/80 bg-white text-center space-y-3 shadow-xs">
			<Package class="w-12 h-12 text-slate-300 mx-auto" />
			<p class="text-base font-bold text-slate-800">
				{searchQuery
					? i18n.isBangla
						? 'সার্চের সাথে মিলে এমন কোনো অর্ডার নেই'
						: 'No orders match your search'
					: i18n.isBangla
						? 'এই বিভাগে কোনো অর্ডার নেই'
						: 'No orders in this tab'}
			</p>
		</div>
	{:else}
		<div class="space-y-4">
			{#each filteredOrders as ord (ord.id)}
				{@const badge = getStatusBadge(ord.status)}
				{@const isExpanded = expandedOrderId === ord.id}

				<div class="rounded-2xl border border-slate-200/80 bg-white shadow-xs overflow-hidden hover:shadow-md transition-all">
					<button
						type="button"
						onclick={() => toggleExpand(ord.id)}
						class="w-full p-5 flex flex-col sm:flex-row sm:items-center justify-between gap-3 text-left cursor-pointer"
					>
						<div class="flex items-center gap-3 flex-wrap">
							<span class="font-mono text-sm font-black text-slate-900">#{ord.order_number}</span>
							<Badge class="{badge.class} text-[10px] px-2 py-0.5 font-bold border">{badge.label}</Badge>
							<span class="text-[11px] text-slate-400 font-mono flex items-center gap-1">
								<CalendarDays class="w-3 h-3" />
								{formatDate(ord.created_at)}
							</span>
						</div>

						<div class="flex items-center gap-4">
							<span class="text-sm font-black text-slate-900 font-mono">
								{formatPrice(Math.round(ord.grand_total))}
							</span>
							<span class="text-[11px] font-semibold text-slate-500 uppercase">({ord.payment_method})</span>
							{#if isExpanded}
								<ChevronUp class="w-4 h-4 text-slate-400" />
							{:else}
								<ChevronDown class="w-4 h-4 text-slate-400" />
							{/if}
						</div>
					</button>

					{#if isExpanded}
						<div class="border-t border-slate-100 p-5 space-y-4">
							<!-- Items -->
							<div class="space-y-2">
								<span class="text-[10px] font-bold text-slate-400 uppercase tracking-wider block">
									{i18n.isBangla ? 'আইটেম তালিকা' : 'Order Items'}
								</span>
								{#if ord.items && ord.items.length > 0}
									{#each ord.items as itm}
										<div class="flex items-center justify-between p-3 rounded-xl bg-slate-50/80 border border-slate-100">
											<div class="flex items-center gap-2">
												<span class="w-6 h-6 rounded-md bg-[#5B4DFF]/10 text-[#5B4DFF] font-mono text-xs font-black flex items-center justify-center">
													{formatNumber(itm.quantity)}x
												</span>
												<div>
													<span class="text-xs font-bold text-slate-800">{itm.item_name}</span>
													{#if itm.addons && itm.addons.length > 0}
														<div class="text-[11px] text-slate-500">
															+ {itm.addons.map((a) => a.addon_name || a.name).filter(Boolean).join(', ')}
														</div>
													{/if}
													{#if itm.notes}
														<div class="text-[11px] text-amber-700 italic">"{itm.notes}"</div>
													{/if}
												</div>
											</div>
											<span class="text-xs font-mono font-bold text-slate-600">
												{formatPrice(Math.round(itm.total_price))}
											</span>
										</div>
									{/each}
								{/if}
							</div>

							<!-- Address + Payment -->
							<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
								{#if ord.delivery_address}
									<div class="p-3 rounded-xl bg-slate-50 border border-slate-100 text-xs">
										<div class="flex items-center gap-1.5 text-slate-500 font-bold mb-1">
											<MapPin class="w-3 h-3" />
											<span>{i18n.isBangla ? 'ডেলিভারি ঠিকানা' : 'Delivery Address'}</span>
										</div>
										<div class="text-slate-700">{ord.delivery_address}</div>
										{#if ord.delivery_notes}
											<div class="text-[11px] text-amber-700 mt-1">
												{i18n.isBangla ? 'নোট:' : 'Note:'} {ord.delivery_notes}
											</div>
										{/if}
									</div>
								{/if}

								<div class="p-3 rounded-xl bg-slate-50 border border-slate-100 text-xs space-y-1.5">
									<div class="flex items-center gap-1.5 text-slate-500 font-bold">
										<Banknote class="w-3 h-3" />
										<span>{i18n.isBangla ? 'পেমেন্ট তথ্য' : 'Payment Details'}</span>
									</div>
									<div class="flex justify-between text-slate-600">
										<span>{i18n.isBangla ? 'আইটেম মোট' : 'Subtotal'}</span>
										<span class="font-mono">{formatPrice(Math.round(ord.items_total))}</span>
									</div>
									{#if (ord.delivery_fee ?? 0) > 0}
										<div class="flex justify-between text-slate-600">
											<span>{i18n.isBangla ? 'ডেলিভারি ফি' : 'Delivery Fee'}</span>
											<span class="font-mono">{formatPrice(Math.round(ord.delivery_fee || 0))}</span>
										</div>
									{/if}
									{#if (ord.discount_amount ?? 0) > 0}
										<div class="flex justify-between text-emerald-700">
											<span>{i18n.isBangla ? 'ডিসকাউন্ট' : 'Discount'}</span>
											<span class="font-mono">-{formatPrice(Math.round(ord.discount_amount || 0))}</span>
										</div>
									{/if}
									<div class="flex justify-between text-slate-800 border-t border-slate-200/70 pt-1">
										<span class="font-bold">{i18n.isBangla ? 'সর্বমোট' : 'Total'}</span>
										<span class="font-bold font-mono">{formatPrice(Math.round(ord.grand_total))}</span>
									</div>
									<div class="flex justify-between text-slate-500">
										<span>{i18n.isBangla ? 'মেথড' : 'Method'}</span>
										<span class="uppercase font-semibold">{ord.payment_method}</span>
									</div>
									<div class="flex justify-between text-slate-500">
										<span>{i18n.isBangla ? 'পেমেন্ট স্ট্যাটাস' : 'Payment Status'}</span>
										<span class="font-semibold uppercase {ord.payment_status === 'paid' ? 'text-emerald-600' : 'text-amber-600'}">
											{ord.payment_status}
										</span>
									</div>
									{#if ord.handover_pin}
										<div class="flex justify-between text-slate-700">
											<span>{i18n.isBangla ? 'হ্যান্ডওভার পিন' : 'Handover PIN'}</span>
											<span class="font-black font-mono text-amber-700">{formatNumber(ord.handover_pin)}</span>
										</div>
									{/if}
								</div>
							</div>

							<!-- Print & Rider Dispatch Actions -->
							<div class="flex items-center gap-2 flex-wrap">
								<Button
									variant="outline"
									size="sm"
									class="rounded-xl border-amber-200 text-amber-700 hover:bg-amber-50 text-xs h-8 gap-1.5 cursor-pointer"
									onclick={() => handlePrintKOT(ord)}
								>
									<Printer class="w-3.5 h-3.5" />
									{i18n.isBangla ? 'কেওটি প্রিন্ট' : 'Print KOT'}
								</Button>
								<Button
									variant="outline"
									size="sm"
									class="rounded-xl border-emerald-200 text-emerald-700 hover:bg-emerald-50 text-xs h-8 gap-1.5 cursor-pointer"
									onclick={() => handlePrintReceipt(ord)}
								>
									<Receipt class="w-3.5 h-3.5" />
									{i18n.isBangla ? 'রিসিট প্রিন্ট' : 'Print Receipt'}
								</Button>
								{#if ['PLACED', 'ACCEPTED_BY_RESTAURANT', 'PREPARING', 'READY_FOR_PICKUP'].includes(ord.status) && !ord.rider_id && !ord.driver_id}
									<Button
										size="sm"
										class="rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs h-8 gap-1.5 cursor-pointer"
										disabled={dispatchingOrderId === ord.id}
										onclick={() => dispatchRiderForOrder(ord, true)}
									>
										<Bike class="w-3.5 h-3.5" />
										{dispatchingOrderId === ord.id
											? i18n.isBangla
												? 'রাইডার খোঁজা হচ্ছে...'
												: 'Finding rider...'
											: i18n.isBangla
												? 'রাইডার ডাকুন'
												: 'Dispatch Rider'}
									</Button>
								{:else if ord.rider_id || ord.driver_id}
									<Badge class="bg-emerald-50 text-emerald-700 border-emerald-200 text-[11px] font-bold h-8 px-2.5 flex items-center gap-1">
										<Bike class="w-3.5 h-3.5" />
										{i18n.isBangla ? 'রাইডার অ্যাসাইনড' : 'Rider Assigned'}
									</Badge>
								{/if}
							</div>

							<!-- Status Lifecycle Actions -->
							{#if ord.status === 'PLACED'}
								<div class="flex items-center gap-2 flex-wrap">
									<Button
										class="w-full sm:w-auto bg-amber-500 hover:bg-amber-600 text-slate-950 font-bold rounded-xl h-10 text-xs gap-2 shadow-xs cursor-pointer"
										onclick={() =>
											updateOrderStatus(
												ord.id,
												'PREPARING',
												i18n.isBangla
													? `অর্ডার #${ord.order_number} গ্রহণ ও রান্না শুরু!`
													: `Order #${ord.order_number} accepted & cooking started!`
											)}
										disabled={updatingOrderId === ord.id}
									>
										<CookingPot class="w-4 h-4" />
										<span>
											{updatingOrderId === ord.id
												? i18n.isBangla
													? 'প্রক্রিয়াধীন...'
													: 'Processing...'
												: i18n.isBangla
													? 'অর্ডার গ্রহণ ও রান্না শুরু'
													: 'Accept & Start Cooking'}
										</span>
									</Button>
									<Button
										variant="outline"
										class="w-full sm:w-auto rounded-xl border-rose-200 text-rose-600 hover:bg-rose-50 h-10 text-xs font-bold gap-1.5 cursor-pointer"
										onclick={() => rejectOrder(ord)}
										disabled={updatingOrderId === ord.id}
									>
										<XCircle class="w-4 h-4" />
										{i18n.isBangla ? 'বাতিল করুন' : 'Reject Order'}
									</Button>
								</div>
							{:else if ord.status === 'ACCEPTED_BY_RESTAURANT' || ord.status === 'PREPARING'}
								<Button
									class="w-full sm:w-auto bg-emerald-600 hover:bg-emerald-700 text-white font-bold rounded-xl h-10 text-xs gap-2 shadow-xs cursor-pointer"
									onclick={() =>
										updateOrderStatus(
											ord.id,
											'READY_FOR_PICKUP',
											i18n.isBangla
												? `অর্ডার #${ord.order_number} রেডি!`
												: `Order #${ord.order_number} marked ready!`
										)}
									disabled={updatingOrderId === ord.id}
								>
									<CheckCircle2 class="w-4 h-4" />
									<span>
										{updatingOrderId === ord.id
											? i18n.isBangla
												? 'প্রক্রিয়াধীন...'
												: 'Processing...'
											: i18n.isBangla
												? 'রান্না সম্পন্ন'
												: 'Mark Ready'}
									</span>
								</Button>
							{:else if ord.status === 'READY_FOR_PICKUP'}
								<div class="p-3 rounded-xl bg-emerald-50 border border-emerald-200 text-xs font-bold text-emerald-800 flex items-center gap-2">
									<Bike class="w-4 h-4 text-emerald-600" />
									<span>
										{i18n.isBangla ? 'রাইডার পিকআপের অপেক্ষায় — পিন:' : 'Awaiting rider pickup — PIN:'}
										<span class="font-mono text-amber-700 ml-1">{formatNumber(ord.handover_pin)}</span>
									</span>
								</div>
							{:else if ord.status === 'PICKED_UP'}
								<div class="p-3 rounded-xl bg-cyan-50 border border-cyan-200 text-xs font-bold text-cyan-800 flex items-center gap-2">
									<Bike class="w-4 h-4 text-cyan-600" />
									<span>
										{i18n.isBangla ? 'রাইডার অর্ডার নিয়ে গ্রাহকের পথে আছেন' : 'Picked up — rider is delivering to customer'}
									</span>
								</div>
							{:else if ord.status === 'DELIVERED'}
								<div class="p-3 rounded-xl bg-green-50 border border-green-200 text-xs font-bold text-green-800 flex items-center gap-2">
									<CheckCircle2 class="w-4 h-4 text-green-600" />
									<span>{i18n.isBangla ? 'ডেলিভারি সফলভাবে সম্পন্ন' : 'Delivered successfully'}</span>
								</div>
							{:else if ord.status === 'CANCELLED'}
								<div class="p-3 rounded-xl bg-rose-50 border border-rose-200 text-xs font-bold text-rose-800 flex items-center gap-2">
									<XCircle class="w-4 h-4 text-rose-600" />
									<span>{i18n.isBangla ? 'এই অর্ডারটি বাতিল করা হয়েছে' : 'This order was cancelled'}</span>
								</div>
							{/if}
						</div>
					{/if}
				</div>
			{/each}
		</div>
	{/if}
</div>
