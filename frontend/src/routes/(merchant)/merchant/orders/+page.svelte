<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { normalizeStatus, toBackendStatus } from '$lib/utils';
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
		ArrowRight,
		ChevronDown,
		ChevronUp,
		Banknote,
		MapPin,
		CalendarDays,
		TrendingUp,
		ShoppingBag,
		Printer,
		Receipt
	} from 'lucide-svelte';
	import { printContent } from '$lib/utils/print';
	import { generateKOT } from '$lib/components/print/kot-template';
	import { generateReceipt } from '$lib/components/print/receipt-template';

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

	interface Order {
		id: string;
		order_number: string;
		customer_id: string;
		restaurant_id: string;
		rider_id?: string;
		status: string;
		items_total: number;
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

	type TabKey = 'all' | 'pending' | 'confirmed' | 'preparing' | 'ready' | 'delivered' | 'cancelled';

	let merchantId = $state<string | null>(null);
	let orders = $state<Order[]>([]);
	let loading = $state(true);
	let activeTab = $state<TabKey>('all');
	let expandedOrderId = $state<string | null>(null);
	let updatingOrderId = $state<string | null>(null);

	const TABS: { key: TabKey; label: string; backendStatus?: string }[] = [
		{ key: 'all', label: 'সকল অর্ডার' },
		{ key: 'pending', label: 'নতুন (Pending)', backendStatus: 'pending' },
		{ key: 'confirmed', label: 'কনফার্মড', backendStatus: 'confirmed' },
		{ key: 'preparing', label: 'রান্না হচ্ছে', backendStatus: 'preparing' },
		{ key: 'ready', label: 'রেডি', backendStatus: 'ready' },
		{ key: 'delivered', label: 'সম্পন্ন', backendStatus: 'delivered' },
		{ key: 'cancelled', label: 'বাতিল', backendStatus: 'cancelled' }
	];

	let filteredOrders = $derived.by(() => {
		const tab = TABS.find((t) => t.key === activeTab);
		if (!tab || !tab.backendStatus) return orders;
		const frontendStatus = normalizeStatus(tab.backendStatus);
		return orders.filter((o) => o.status === frontendStatus);
	});

	// Today's stats
	let todayOrders = $derived(() => {
		const today = new Date().toDateString();
		return orders.filter((o) => new Date(o.created_at).toDateString() === today);
	});
	let todayRevenue = $derived(() => todayOrders().reduce((sum, o) => sum + (o.grand_total || 0), 0));
	let todayPendingCount = $derived(() => todayOrders().filter((o) => o.status === 'PLACED').length);

	async function fetchMerchantId() {
		try {
			const res = await api.get<{ id: string }>('/restaurants/my');
			if (res.success && res.data) {
				merchantId = res.data.id;
			}
		} catch (e) {
			console.warn('Failed to fetch merchant profile', e);
		}
	}

	async function loadOrders(silent = false) {
		if (!merchantId) return;
		if (!silent) loading = true;
		try {
			const res = await api.get<Order[]>(`/orders/merchant/${merchantId}/all?limit=100`);
			if (res.success && Array.isArray(res.data)) {
				orders = res.data.map((o) => ({ ...o, status: normalizeStatus(o.status) }));
			}
		} catch (e) {
			if (!silent) toast.error('অর্ডার লোড করতে সমস্যা হয়েছে');
		} finally {
			loading = false;
		}
	}

	async function updateOrderStatus(orderId: string, newStatus: string, successMsg: string) {
		try {
			updatingOrderId = orderId;
			const backendStatus = toBackendStatus(newStatus);
			const res = await api.put(`/orders/${orderId}/status`, {
				status: backendStatus,
				notes: `Merchant updated to ${backendStatus}`
			});
			if (res.success) {
				toast.success(successMsg);
				await loadOrders(true);
			} else {
				toast.error(res.error || 'স্ট্যাটাস আপডেট ব্যর্থ');
			}
		} catch {
			toast.error('সার্ভার এরর');
		} finally {
			updatingOrderId = null;
		}
	}

	function toggleExpand(orderId: string) {
		expandedOrderId = expandedOrderId === orderId ? null : orderId;
	}

	function getStatusBadge(status: string) {
		switch (status) {
			case 'PLACED':
				return { label: 'নতুন', class: 'bg-amber-50 text-amber-700 border-amber-200' };
			case 'ACCEPTED_BY_RESTAURANT':
				return { label: 'কনফার্মড', class: 'bg-blue-50 text-blue-700 border-blue-200' };
			case 'PREPARING':
				return { label: 'রান্না হচ্ছে', class: 'bg-purple-50 text-purple-700 border-purple-200' };
			case 'READY_FOR_PICKUP':
				return { label: 'রেডি', class: 'bg-emerald-50 text-emerald-700 border-emerald-200' };
			case 'PICKED_UP':
				return { label: 'পিকআপ হয়েছে', class: 'bg-cyan-50 text-cyan-700 border-cyan-200' };
			case 'DELIVERED':
				return { label: 'ডেলিভারি সম্পন্ন', class: 'bg-green-50 text-green-700 border-green-200' };
			case 'CANCELLED':
				return { label: 'বাতিল', class: 'bg-rose-50 text-rose-700 border-rose-200' };
			default:
				return { label: status, class: 'bg-slate-50 text-slate-700 border-slate-200' };
		}
	}

	function formatDate(dateStr: string): string {
		try {
			const d = new Date(dateStr);
			return d.toLocaleDateString('bn-BD', {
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
		await fetchMerchantId();
		await loadOrders();
	});
</script>

<div class="space-y-6 max-w-6xl">
	<!-- Page Header -->
	<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4 pb-4 border-b border-slate-200/80">
		<div>
			<h1 class="text-xl sm:text-2xl font-black text-slate-900 tracking-tight flex items-center gap-2.5">
				<div class="w-10 h-10 rounded-xl bg-[#5B4DFF]/10 text-[#5B4DFF] flex items-center justify-center">
					<Package class="w-5 h-5" />
				</div>
				<span>অর্ডার হিস্টোরি ও ম্যানেজমেন্ট</span>
			</h1>
			<p class="text-xs text-slate-500 mt-1">
				আপনার রেস্তোরাঁর সকল অর্ডার — নতুন, চলমান ও সম্পন্ন
			</p>
		</div>

		<Button
			variant="outline"
			size="sm"
			class="rounded-xl border-slate-200 text-slate-700 hover:bg-slate-50 h-9 gap-1.5"
			onclick={() => loadOrders()}
			disabled={loading}
		>
			<RotateCw class="w-3.5 h-3.5 {loading ? 'animate-spin text-[#5B4DFF]' : ''}" />
			<span class="text-xs">রিফ্রেশ</span>
		</Button>
	</div>

	<!-- Today's Stats Cards -->
	<div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
		<div class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-xs flex items-center justify-between">
			<div>
				<div class="text-[11px] font-bold text-slate-500 uppercase tracking-wider">আজকের অর্ডার</div>
				<div class="text-2xl font-black text-slate-900 mt-1 font-mono">{todayOrders().length}</div>
			</div>
			<div class="w-10 h-10 rounded-xl bg-blue-50 text-blue-600 flex items-center justify-center">
				<ShoppingBag class="w-5 h-5" />
			</div>
		</div>

		<div class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-xs flex items-center justify-between">
			<div>
				<div class="text-[11px] font-bold text-slate-500 uppercase tracking-wider">আজকের রেভিনিউ</div>
				<div class="text-2xl font-black text-emerald-700 mt-1 font-mono">৳{todayRevenue().toLocaleString('en-US')}</div>
			</div>
			<div class="w-10 h-10 rounded-xl bg-emerald-50 text-emerald-600 flex items-center justify-center">
				<TrendingUp class="w-5 h-5" />
			</div>
		</div>

		<div class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-xs flex items-center justify-between">
			<div>
				<div class="text-[11px] font-bold text-slate-500 uppercase tracking-wider">পেন্ডিং অর্ডার</div>
				<div class="text-2xl font-black text-amber-600 mt-1 font-mono">{todayPendingCount()}</div>
				{#if todayPendingCount() > 0}
					<div class="text-[10px] text-amber-600 font-semibold mt-0.5">তাৎক্ষণিক অ্যাকশন প্রয়োজন</div>
				{/if}
			</div>
			<div class="w-10 h-10 rounded-xl bg-amber-50 text-amber-600 flex items-center justify-center">
				<Clock class="w-5 h-5" />
			</div>
		</div>
	</div>

	<!-- Filter Tabs -->
	<div class="flex items-center gap-1.5 p-1 bg-slate-100/90 rounded-2xl border border-slate-200/60 overflow-x-auto text-xs font-semibold">
		{#each TABS as tab}
			<button
				type="button"
				onclick={() => (activeTab = tab.key)}
				class="px-3.5 py-2 rounded-xl transition-all whitespace-nowrap {activeTab === tab.key
					? 'bg-white text-slate-900 font-bold shadow-2xs'
					: 'text-slate-600 hover:text-slate-900'}"
			>
				{tab.label}
			</button>
		{/each}
	</div>

	<!-- Orders List -->
	{#if loading}
		<div class="py-24 text-center bg-white rounded-2xl border border-slate-200/80">
			<div class="w-10 h-10 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin mx-auto mb-3"></div>
			<p class="text-xs font-semibold text-slate-500">অর্ডার লোড হচ্ছে...</p>
		</div>
	{:else if filteredOrders.length === 0}
		<div class="p-16 rounded-2xl border border-slate-200/80 bg-white text-center space-y-3 shadow-xs">
			<Package class="w-12 h-12 text-slate-300 mx-auto" />
			<p class="text-base font-bold text-slate-800">এই বিভাগে কোনো অর্ডার নেই</p>
		</div>
	{:else}
		<div class="space-y-4">
			{#each filteredOrders as ord (ord.id)}
				{@const badge = getStatusBadge(ord.status)}
				{@const isExpanded = expandedOrderId === ord.id}

				<div class="rounded-2xl border border-slate-200/80 bg-white shadow-xs overflow-hidden hover:shadow-md transition-all">
					<!-- Order Summary Row -->
					<button
						type="button"
						onclick={() => toggleExpand(ord.id)}
						class="w-full p-5 flex flex-col sm:flex-row sm:items-center justify-between gap-3 text-left"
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
							<span class="text-sm font-black text-slate-900 font-mono">৳{ord.grand_total}</span>
							<span class="text-[11px] font-semibold text-slate-500 uppercase">({ord.payment_method})</span>
							{#if isExpanded}
								<ChevronUp class="w-4 h-4 text-slate-400" />
							{:else}
								<ChevronDown class="w-4 h-4 text-slate-400" />
							{/if}
						</div>
					</button>

					<!-- Expanded Detail -->
					{#if isExpanded}
						<div class="border-t border-slate-100 p-5 space-y-4">
							<!-- Items -->
							<div class="space-y-2">
								<span class="text-[10px] font-bold text-slate-400 uppercase tracking-wider block">আইটেম তালিকা</span>
								{#if ord.items && ord.items.length > 0}
									{#each ord.items as itm}
										<div class="flex items-center justify-between p-3 rounded-xl bg-slate-50/80 border border-slate-100">
											<div class="flex items-center gap-2">
												<span class="w-6 h-6 rounded-md bg-[#5B4DFF]/10 text-[#5B4DFF] font-mono text-xs font-black flex items-center justify-center">{itm.quantity}x</span>
												<div>
													<span class="text-xs font-bold text-slate-800">{itm.item_name}</span>
													{#if itm.notes}
														<div class="text-[11px] text-amber-700 italic">"{itm.notes}"</div>
													{/if}
												</div>
											</div>
											<span class="text-xs font-mono font-bold text-slate-600">৳{itm.total_price}</span>
										</div>
									{/each}
								{/if}
							</div>

							<!-- Delivery & Payment Info -->
							<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
								{#if ord.delivery_address}
									<div class="p-3 rounded-xl bg-slate-50 border border-slate-100 text-xs">
										<div class="flex items-center gap-1.5 text-slate-500 font-bold mb-1">
											<MapPin class="w-3 h-3" />
											<span>ডেলিভারি ঠিকানা</span>
										</div>
										<div class="text-slate-700">{ord.delivery_address}</div>
										{#if ord.delivery_notes}
											<div class="text-[11px] text-amber-700 mt-1">নোট: {ord.delivery_notes}</div>
										{/if}
									</div>
								{/if}

								<div class="p-3 rounded-xl bg-slate-50 border border-slate-100 text-xs space-y-1.5">
									<div class="flex items-center gap-1.5 text-slate-500 font-bold">
										<Banknote class="w-3 h-3" />
										<span>পেমেন্ট তথ্য</span>
									</div>
									<div class="flex justify-between text-slate-700">
										<span>মোট</span>
										<span class="font-bold font-mono">৳{ord.grand_total}</span>
									</div>
									<div class="flex justify-between text-slate-500">
										<span>মেথড</span>
										<span class="uppercase font-semibold">{ord.payment_method}</span>
									</div>
									<div class="flex justify-between text-slate-500">
										<span>পেমেন্ট স্ট্যাটাস</span>
										<span class="font-semibold {ord.payment_status === 'paid' ? 'text-emerald-600' : 'text-amber-600'}">{ord.payment_status}</span>
									</div>
									{#if ord.handover_pin}
										<div class="flex justify-between text-slate-700">
											<span>হ্যান্ডওভার PIN</span>
											<span class="font-black font-mono text-amber-700">{ord.handover_pin}</span>
										</div>
									{/if}
								</div>
							</div>

							<!-- Print Buttons -->
							<div class="flex items-center gap-2 flex-wrap">
								<Button
									variant="outline"
									size="sm"
									class="rounded-xl border-amber-200 text-amber-700 hover:bg-amber-50 text-xs h-8 gap-1.5"
									onclick={() => printContent(generateKOT(ord), `KOT #${ord.order_number}`)}
								>
									<Printer class="w-3.5 h-3.5" />
									KOT প্রিন্ট
								</Button>
								<Button
									variant="outline"
									size="sm"
									class="rounded-xl border-emerald-200 text-emerald-700 hover:bg-emerald-50 text-xs h-8 gap-1.5"
									onclick={() => printContent(generateReceipt(ord), `রিসিট #${ord.order_number}`)}
								>
									<Receipt class="w-3.5 h-3.5" />
									রিসিট প্রিন্ট
								</Button>
							</div>

							<!-- Action Buttons (for active orders) -->
							{#if ord.status === 'PLACED'}
								<Button
									class="w-full sm:w-auto bg-amber-500 hover:bg-amber-600 text-slate-950 font-bold rounded-xl h-10 text-xs gap-2 shadow-xs"
									onclick={() => updateOrderStatus(ord.id, 'PREPARING', `অর্ডার #${ord.order_number} গ্রহণ ও রান্না শুরু!`)}
									disabled={updatingOrderId === ord.id}
								>
									<CookingPot class="w-4 h-4" />
									<span>{updatingOrderId === ord.id ? 'প্রক্রিয়াধীন...' : 'অর্ডার গ্রহণ ও রান্না শুরু'}</span>
								</Button>
							{:else if ord.status === 'ACCEPTED_BY_RESTAURANT' || ord.status === 'PREPARING'}
								<Button
									class="w-full sm:w-auto bg-emerald-600 hover:bg-emerald-700 text-white font-bold rounded-xl h-10 text-xs gap-2 shadow-xs"
									onclick={() => updateOrderStatus(ord.id, 'READY_FOR_PICKUP', `অর্ডার #${ord.order_number} রেডি!`)}
									disabled={updatingOrderId === ord.id}
								>
									<CheckCircle2 class="w-4 h-4" />
									<span>{updatingOrderId === ord.id ? 'প্রক্রিয়াধীন...' : 'রান্না সম্পন্ন (Ready)'}</span>
								</Button>
							{:else if ord.status === 'READY_FOR_PICKUP'}
								<div class="p-3 rounded-xl bg-emerald-50 border border-emerald-200 text-xs font-bold text-emerald-800 flex items-center gap-2">
									<Bike class="w-4 h-4 text-emerald-600" />
									<span>রাইডার পিকআপের অপেক্ষায় — PIN: <span class="font-mono text-amber-700">{ord.handover_pin}</span></span>
								</div>
							{:else if ord.status === 'DELIVERED'}
								<div class="p-3 rounded-xl bg-green-50 border border-green-200 text-xs font-bold text-green-800 flex items-center gap-2">
									<CheckCircle2 class="w-4 h-4 text-green-600" />
									<span>ডেলিভারি সফলভাবে সম্পন্ন</span>
								</div>
							{:else if ord.status === 'CANCELLED'}
								<div class="p-3 rounded-xl bg-rose-50 border border-rose-200 text-xs font-bold text-rose-800 flex items-center gap-2">
									<XCircle class="w-4 h-4 text-rose-600" />
									<span>এই অর্ডারটি বাতিল করা হয়েছে</span>
								</div>
							{/if}
						</div>
					{/if}
				</div>
			{/each}
		</div>
	{/if}
</div>
