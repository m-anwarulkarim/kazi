<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { api } from '$lib/api';
	import { normalizeStatus, toBackendStatus } from '$lib/utils';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Separator } from '$lib/components/ui/separator/index.js';
	import { toast } from 'svelte-sonner';
	import {
		CookingPot,
		Clock,
		CheckCircle2,
		Flame,
		Bike,
		AlertCircle,
		RotateCw,
		UtensilsCrossed,
		KeyRound,
		ShoppingBag,
		Timer,
		Check,
		PhoneCall,
		ArrowRight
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
		handover_pin: string;
		delivery_otp?: string;
		delivery_address: string;
		delivery_notes?: string;
		prep_time_minutes: number;
		created_at: string;
		items?: OrderItem[];
	}

	let orders = $state<Order[]>([]);
	let loading = $state(true);
	let refreshing = $state(false);
	let activeTab = $state<'ALL' | 'PLACED' | 'PREPARING' | 'READY_FOR_PICKUP'>('ALL');
	let merchantId = $state<string | null>(null);
	let updatingOrderId = $state<string | null>(null);
	let pollInterval: ReturnType<typeof setInterval> | null = null;

	// Derived counts
	let newOrdersCount = $derived(orders.filter((o) => o.status === 'PLACED').length);
	let preparingCount = $derived(orders.filter((o) => o.status === 'ACCEPTED_BY_RESTAURANT' || o.status === 'PREPARING').length);
	let readyCount = $derived(orders.filter((o) => o.status === 'READY_FOR_PICKUP' || o.status === 'RIDER_ASSIGNED').length);

	let filteredOrders = $derived.by(() => {
		if (activeTab === 'PLACED') return orders.filter((o) => o.status === 'PLACED');
		if (activeTab === 'PREPARING') return orders.filter((o) => o.status === 'ACCEPTED_BY_RESTAURANT' || o.status === 'PREPARING');
		if (activeTab === 'READY_FOR_PICKUP') return orders.filter((o) => o.status === 'READY_FOR_PICKUP' || o.status === 'RIDER_ASSIGNED');
		return orders;
	});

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

	async function fetchActiveOrders(silent = false) {
		if (!merchantId) return;
		if (!silent) loading = true;
		try {
			const res = await api.get<Order[]>(`/orders/restaurant/${merchantId}`);
			if (res.success && Array.isArray(res.data)) {
				orders = res.data.map((o) => ({ ...o, status: normalizeStatus(o.status) }));
			}
		} catch (e) {
			console.warn('Failed to load kitchen orders', e);
		} finally {
			if (!silent) loading = false;
			refreshing = false;
		}
	}

	async function updateOrderStatus(orderId: string, newStatus: string, successMsg: string) {
		try {
			updatingOrderId = orderId;
			const backendStatus = toBackendStatus(newStatus);
			const res = await api.put(`/orders/${orderId}/status`, {
				status: backendStatus,
				notes: `Updated by kitchen staff to ${backendStatus}`
			});

			if (res.success) {
				toast.success(successMsg);
				await fetchActiveOrders(true);
			} else {
				toast.error(res.error || 'স্ট্যাটাস পরিবর্তন ব্যর্থ হয়েছে');
			}
		} catch (e) {
			toast.error('সার্ভারে যোগাযোগ করতে সমস্যা হয়েছে');
		} finally {
			updatingOrderId = null;
		}
	}

	function getStatusBadge(status: string) {
		switch (status) {
			case 'PLACED':
				return { label: 'নতুন অর্ডার', class: 'bg-amber-100 text-amber-800 border-amber-200 animate-pulse' };
			case 'ACCEPTED_BY_RESTAURANT':
				return { label: 'কিচেনে গৃহীত', class: 'bg-blue-100 text-blue-800 border-blue-200' };
			case 'PREPARING':
				return { label: 'রান্না ও প্যাকিং চলছে', class: 'bg-purple-100 text-purple-800 border-purple-200' };
			case 'READY_FOR_PICKUP':
				return { label: 'পিকআপের জন্য প্রস্তুত', class: 'bg-emerald-100 text-emerald-800 border-emerald-200' };
			case 'RIDER_ASSIGNED':
				return { label: 'রাইডার অপেক্ষমাণ', class: 'bg-cyan-100 text-cyan-800 border-cyan-200' };
			default:
				return { label: status, class: 'bg-slate-100 text-slate-800 border-slate-200' };
		}
	}

	onMount(async () => {
		await fetchMerchantId();
		await fetchActiveOrders();
		pollInterval = setInterval(() => {
			fetchActiveOrders(true);
		}, 3000);
	});

	onDestroy(() => {
		if (pollInterval) clearInterval(pollInterval);
	});
</script>

<div class="space-y-6">
	<!-- Top Metric Summary Cards (Admin Color Scheme) -->
	<div class="grid grid-cols-1 sm:grid-cols-4 gap-5">
		<!-- New Orders -->
		<button
			type="button"
			onclick={() => (activeTab = 'PLACED')}
			class="p-6 rounded-2xl bg-white border text-left transition-all {activeTab === 'PLACED'
				? 'border-amber-400 ring-2 ring-amber-100 shadow-md'
				: 'border-slate-200/80 hover:border-amber-300 shadow-xs'}"
		>
			<div class="flex items-center justify-between">
				<span class="text-xs font-bold text-slate-500 uppercase tracking-wider">নতুন অর্ডার (Pending)</span>
				<div class="w-10 h-10 rounded-xl bg-amber-50 text-amber-600 flex items-center justify-center">
					<Clock class="w-5 h-5" />
				</div>
			</div>
			<div class="text-3xl font-black text-amber-600 font-mono mt-3 flex items-center gap-2">
				<span>{newOrdersCount}</span>
				{#if newOrdersCount > 0}
					<span class="w-2.5 h-2.5 rounded-full bg-amber-500 animate-ping"></span>
				{/if}
			</div>
			<span class="text-xs text-slate-400 mt-1 block">তাৎক্ষণিক গ্রহণ প্রয়োজন</span>
		</button>

		<!-- In Kitchen Prep -->
		<button
			type="button"
			onclick={() => (activeTab = 'PREPARING')}
			class="p-6 rounded-2xl bg-white border text-left transition-all {activeTab === 'PREPARING'
				? 'border-purple-400 ring-2 ring-purple-100 shadow-md'
				: 'border-slate-200/80 hover:border-purple-300 shadow-xs'}"
		>
			<div class="flex items-center justify-between">
				<span class="text-xs font-bold text-slate-500 uppercase tracking-wider">রান্না চলছে (Cooking)</span>
				<div class="w-10 h-10 rounded-xl bg-purple-50 text-purple-600 flex items-center justify-center">
					<UtensilsCrossed class="w-5 h-5" />
				</div>
			</div>
			<div class="text-3xl font-black text-purple-700 font-mono mt-3">{preparingCount}</div>
			<span class="text-xs text-slate-400 mt-1 block">চুলা ও কিচেন লাইনে রয়েছে</span>
		</button>

		<!-- Ready for Pickup -->
		<button
			type="button"
			onclick={() => (activeTab = 'READY_FOR_PICKUP')}
			class="p-6 rounded-2xl bg-white border text-left transition-all {activeTab === 'READY_FOR_PICKUP'
				? 'border-emerald-400 ring-2 ring-emerald-100 shadow-md'
				: 'border-slate-200/80 hover:border-emerald-300 shadow-xs'}"
		>
			<div class="flex items-center justify-between">
				<span class="text-xs font-bold text-slate-500 uppercase tracking-wider">পিকআপ প্রস্তুত (Ready)</span>
				<div class="w-10 h-10 rounded-xl bg-emerald-50 text-emerald-600 flex items-center justify-center">
					<Bike class="w-5 h-5" />
				</div>
			</div>
			<div class="text-3xl font-black text-emerald-600 font-mono mt-3">{readyCount}</div>
			<span class="text-xs text-slate-400 mt-1 block">হ্যান্ডওভার পিন দিয়ে ডেলিভারি</span>
		</button>

		<!-- All Active -->
		<button
			type="button"
			onclick={() => (activeTab = 'ALL')}
			class="p-6 rounded-2xl bg-white border text-left transition-all {activeTab === 'ALL'
				? 'border-[#5B4DFF] ring-2 ring-violet-100 shadow-md'
				: 'border-slate-200/80 hover:border-[#5B4DFF]/40 shadow-xs'}"
		>
			<div class="flex items-center justify-between">
				<span class="text-xs font-bold text-slate-500 uppercase tracking-wider">মোট সক্রিয় অর্ডার</span>
				<div class="w-10 h-10 rounded-xl bg-violet-50 text-[#5B4DFF] flex items-center justify-center">
					<ShoppingBag class="w-5 h-5" />
				</div>
			</div>
			<div class="text-3xl font-black text-[#5B4DFF] font-mono mt-3">{orders.length}</div>
			<span class="text-xs text-slate-400 mt-1 block">সবগুলো একসাথে দেখুন</span>
		</button>
	</div>

	<!-- Section Header & Controls -->
	<div class="flex flex-wrap items-center justify-between gap-4 pt-2">
		<div class="flex items-center gap-3">
			<h2 class="text-lg font-black text-slate-900 flex items-center gap-2">
				<CookingPot class="w-5 h-5 text-[#5B4DFF]" />
				<span>লাইভ কিচেন ডিসপ্লে সিস্টেম (KDS)</span>
			</h2>
			<Badge variant="outline" class="border-slate-200 text-slate-600 text-xs font-mono">
				{filteredOrders.length} টি অর্ডার দৃশ্যমান
			</Badge>
		</div>

		<Button
			variant="outline"
			size="sm"
			class="rounded-xl border-slate-200 text-slate-700 hover:bg-slate-50 h-9 gap-1.5"
			onclick={() => {
				refreshing = true;
				fetchActiveOrders(true);
			}}
			disabled={refreshing}
		>
			<RotateCw class="w-3.5 h-3.5 {refreshing ? 'animate-spin text-[#5B4DFF]' : ''}" />
			<span class="text-xs">রিফ্রেশ করুন</span>
		</Button>
	</div>

	<!-- Order Cards Grid -->
	{#if loading}
		<div class="py-24 text-center bg-white rounded-2xl border border-slate-200/80">
			<div class="w-10 h-10 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin mx-auto mb-3"></div>
			<p class="text-xs font-semibold text-slate-500">কিচেন অর্ডার লোড হচ্ছে...</p>
		</div>
	{:else if filteredOrders.length === 0}
		<div class="p-16 rounded-2xl border border-slate-200/80 bg-white text-center space-y-3 shadow-xs">
			<CookingPot class="w-12 h-12 text-slate-300 mx-auto" />
			<p class="text-base font-bold text-slate-800">এই বিভাগে কোনো সক্রিয় অর্ডার নেই</p>
			<p class="text-xs text-slate-500">নতুন গ্রাহক অর্ডার করলে স্বয়ংক্রিয়ভাবে এখানে যুক্ত হবে</p>
		</div>
	{:else}
		<div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
			{#each filteredOrders as ord (ord.id)}
				{@const isNew = ord.status === 'PLACED'}
				{@const isPrep = ord.status === 'ACCEPTED_BY_RESTAURANT' || ord.status === 'PREPARING'}
				{@const isReady = ord.status === 'READY_FOR_PICKUP' || ord.status === 'RIDER_ASSIGNED'}

				<div
					class="rounded-2xl border bg-white shadow-xs hover:shadow-md transition-all flex flex-col justify-between overflow-hidden {
						isNew
							? 'border-amber-300 ring-2 ring-amber-100'
							: isPrep
								? 'border-purple-200'
								: 'border-emerald-200'
					}"
					data-testid="merchant-order-card-{ord.id}"
				>
					<!-- Order Header -->
					<div class="p-5 border-b border-slate-100 bg-slate-50/70">
						<div class="flex items-center justify-between">
							<div class="flex items-center gap-2">
								<span class="font-mono text-sm font-black text-slate-900">#{ord.order_number}</span>
								<Badge class="{getStatusBadge(ord.status).class} text-[10px] px-2 py-0.5 font-bold">
									{getStatusBadge(ord.status).label}
								</Badge>
							</div>

							<div class="flex items-center gap-1 text-[11px] text-slate-400 font-mono">
								<Clock class="w-3 h-3" />
								<span>{new Date(ord.created_at).toLocaleTimeString('bn-BD')}</span>
							</div>
						</div>

						<!-- HANDOVER PIN BANNER (When Ready or Preparing) -->
						{#if isReady || isPrep}
							<div class="mt-3 p-3.5 rounded-xl bg-amber-50 border border-amber-200/80 flex items-center justify-between">
								<div class="flex items-center gap-2">
									<KeyRound class="w-4 h-4 text-amber-600" />
									<span class="text-xs font-bold text-amber-900">রাইডার হ্যান্ডওভার পিন (PIN):</span>
								</div>
								<span
									class="text-lg font-black font-mono tracking-wider text-amber-700 bg-white px-3 py-1 rounded-lg border border-amber-300 shadow-2xs"
									data-testid="handover-pin-{ord.id}"
								>
									{ord.handover_pin}
								</span>
							</div>
						{/if}
					</div>

					<!-- Order Items Checklist Body -->
					<div class="p-5 flex-1 space-y-4">
						<div class="space-y-2.5">
							<span class="text-[10px] font-bold text-slate-400 uppercase tracking-wider block">
								আইটেম ও রান্নার তালিকা
							</span>

							{#if ord.items && ord.items.length > 0}
								{#each ord.items as itm}
									<div class="p-3 rounded-xl bg-slate-50/80 border border-slate-100 space-y-1">
										<div class="flex items-center justify-between">
											<div class="flex items-center gap-2">
												<span class="w-6 h-6 rounded-md bg-[#5B4DFF]/10 text-[#5B4DFF] font-mono text-xs font-black flex items-center justify-center">
													{itm.quantity}x
												</span>
												<span class="text-xs font-bold text-slate-800">{itm.item_name}</span>
											</div>
											<span class="text-xs font-mono font-bold text-slate-600">৳{itm.total_price}</span>
										</div>

										{#if itm.notes}
											<div class="text-[11px] text-amber-700 italic pl-8">
												"{itm.notes}"
											</div>
										{/if}

										{#if itm.addons && itm.addons.length > 0}
											<div class="flex flex-wrap gap-1 pl-8 pt-1">
												{#each itm.addons as adn}
													<span class="text-[10px] px-2 py-0.5 rounded-md bg-white text-slate-600 border border-slate-200">
														+ {adn.addon_name} (৳{adn.price})
													</span>
												{/each}
											</div>
										{/if}
									</div>
								{/each}
							{/if}
						</div>

						{#if ord.delivery_notes}
							<div class="p-2.5 rounded-xl bg-amber-50/50 border border-amber-100 text-[11px] text-amber-800">
								<span class="font-bold">গ্রাহকের নোট:</span> "{ord.delivery_notes}"
							</div>
						{/if}
					</div>

					<!-- Card Footer Action Buttons (100% Functional Transitions) -->
					<div class="p-5 border-t border-slate-100 bg-slate-50/40">
						{#if ord.status === 'PLACED'}
							<Button
								class="w-full bg-amber-500 hover:bg-amber-600 text-slate-950 font-black rounded-xl h-11 text-xs gap-2 shadow-md shadow-amber-500/20"
								onclick={() => updateOrderStatus(ord.id, 'PREPARING', `অর্ডার #${ord.order_number} গ্রহণ করা হয়েছে এবং রান্না শুরু হয়েছে!`)}
								disabled={updatingOrderId === ord.id}
								data-testid="accept-order-btn-{ord.id}"
							>
								<CookingPot class="w-4 h-4" />
								<span>{updatingOrderId === ord.id ? 'প্রক্রিয়াধীন...' : 'অর্ডার গ্রহণ ও রান্না শুরু করুন'}</span>
							</Button>
						{:else if ord.status === 'ACCEPTED_BY_RESTAURANT' || ord.status === 'PREPARING'}
							<Button
								class="w-full bg-emerald-600 hover:bg-emerald-700 text-white font-bold rounded-xl h-11 text-xs gap-2 shadow-md shadow-emerald-600/20"
								onclick={() => updateOrderStatus(ord.id, 'READY_FOR_PICKUP', `অর্ডার #${ord.order_number} রান্না সম্পন্ন এবং পিকআপের জন্য প্রস্তুত!`)}
								disabled={updatingOrderId === ord.id}
								data-testid="ready-order-btn-{ord.id}"
							>
								<CheckCircle2 class="w-4 h-4" />
								<span>{updatingOrderId === ord.id ? 'প্রক্রিয়াধীন...' : 'রান্না সম্পন্ন (Ready for Pickup)'}</span>
							</Button>
						{:else if ord.status === 'READY_FOR_PICKUP' || ord.status === 'RIDER_ASSIGNED'}
							<div class="p-3.5 rounded-xl bg-emerald-50 border border-emerald-200 text-center">
								<p class="text-xs font-bold text-emerald-800 flex items-center justify-center gap-1.5">
									<Bike class="w-4 h-4 text-emerald-600" />
									<span>রাইডার পিকআপের অপেক্ষায়</span>
								</p>
								<p class="text-[11px] text-slate-600 mt-1">
									রাইডারকে হ্যান্ডওভার পিন (<span class="font-mono font-bold text-amber-700">{ord.handover_pin}</span>) জানিয়ে খাবার হস্তান্তর করুন
								</p>
							</div>
						{/if}
					</div>
				</div>
			{/each}
		</div>
	{/if}
</div>
