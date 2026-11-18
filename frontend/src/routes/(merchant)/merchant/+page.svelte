<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { api } from '$lib/api';
	import { normalizeStatus, toBackendStatus } from '$lib/utils';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import { t, i18n, formatNumber, formatPrice } from '$lib/i18n/index.svelte.js';
	import {
		CookingPot,
		Clock,
		CheckCircle2,
		Bike,
		RotateCw,
		UtensilsCrossed,
		KeyRound,
		ShoppingBag,
		Store,
		TrendingUp,
		ToggleLeft,
		ToggleRight,
		Power,
		Star,
		ArrowRight,
		Wallet
	} from 'lucide-svelte';

	interface Restaurant {
		id: string;
		name: string;
		slug: string;
		logo_url?: string;
		cover_image_url?: string;
		is_open: boolean;
		is_active: boolean;
		avg_rating?: number;
		total_orders?: number;
		address?: string;
		phone?: string;
	}

	interface MenuItem {
		id: string;
		name: string;
		price: number;
		is_available: boolean;
		category?: string;
		image_url?: string;
	}

	interface MenuCategory {
		category_id: string;
		category_name: string;
		items: MenuItem[];
	}

	interface Order {
		id: string;
		order_number: string;
		status: string;
		total_amount: number;
		created_at: string;
		items?: Array<{
			id: string;
			item_name: string;
			quantity: number;
			unit_price: number;
			total_price: number;
			notes?: string;
		}>;
		handover_pin?: string;
		delivery_address?: string;
		delivery_notes?: string;
	}

	// State
	let restaurant = $state<Restaurant | null>(null);
	let menuCategories = $state<MenuCategory[]>([]);
	let orders = $state<Order[]>([]);
	let loading = $state(true);
	let refreshing = $state(false);
	let togglingOpen = $state(false);
	let updatingOrderId = $state<string | null>(null);
	let togglingItemId = $state<string | null>(null);
	let activeTab = $state<'ALL' | 'PLACED' | 'PREPARING' | 'READY_FOR_PICKUP'>('ALL');
	let pollInterval: ReturnType<typeof setInterval> | null = null;
	let showMenuSection = $state(false);

	// Derived
	let newOrdersCount = $derived(orders.filter((o) => o.status === 'PLACED').length);
	let preparingCount = $derived(orders.filter((o) => ['ACCEPTED_BY_RESTAURANT', 'PREPARING'].includes(o.status)).length);
	let readyCount = $derived(orders.filter((o) => ['READY_FOR_PICKUP', 'RIDER_ASSIGNED'].includes(o.status)).length);

	let todayRevenue = $derived(
		orders
			.filter((o) => o.status === 'DELIVERED')
			.reduce((sum, o) => sum + o.total_amount, 0)
	);

	let filteredOrders = $derived.by(() => {
		const active = orders.filter((o) => !['DELIVERED', 'CANCELLED'].includes(o.status));
		if (activeTab === 'PLACED') return active.filter((o) => o.status === 'PLACED');
		if (activeTab === 'PREPARING') return active.filter((o) => ['ACCEPTED_BY_RESTAURANT', 'PREPARING'].includes(o.status));
		if (activeTab === 'READY_FOR_PICKUP') return active.filter((o) => ['READY_FOR_PICKUP', 'RIDER_ASSIGNED'].includes(o.status));
		return active;
	});

	let allMenuItems = $derived(menuCategories.flatMap((c) => c.items));

	async function loadRestaurant() {
		try {
			const res = await api.get<any>('/restaurants/my');
			if (res.success && res.data) {
				restaurant = {
					...res.data,
					name: res.data.business_name || res.data.name || 'আমার রেস্তোরাঁ',
					is_open: res.data.is_open ?? (res.data.status === 'active'),
					is_active: res.data.status === 'active'
				};
			}
		} catch {
			console.warn('Failed to fetch restaurant profile');
		}
	}

	async function loadMenu() {
		if (!restaurant) return;
		try {
			const res = await api.get<any[]>(`/restaurants/${restaurant.id}/menu`);
			if (res.success && Array.isArray(res.data)) {
				menuCategories = res.data.map((cat: any) => ({
					category_id: cat.id || cat.category_id,
					category_name: cat.name || cat.name_bn || 'ক্যাটাগরি',
					items: (cat.products || cat.items || []).map((p: any) => ({
						id: p.id,
						name: p.name || p.name_bn,
						price: p.price ? (p.price > 1000 ? Math.round(p.price / 100) : p.price) : (p.base_price || 0),
						is_available: p.is_available ?? true,
						category: cat.name || cat.name_bn,
						image_url: p.image_url || (Array.isArray(p.image_urls) && p.image_urls.length > 0 ? p.image_urls[0] : '') || ''
					}))
				}));
			}
		} catch {
			console.warn('Failed to load menu');
		}
	}

	async function loadOrders(silent = false) {
		if (!restaurant) return;
		if (!silent) loading = true;
		try {
			const res = await api.get<any[]>(`/orders/restaurant/${restaurant.id}`);
			if (res.success && Array.isArray(res.data)) {
				orders = res.data.map((o: any) => ({
					...o,
					status: normalizeStatus(o.status),
					total_amount: o.grand_total || (o.total_amount ? (o.total_amount > 1000 ? Math.round(o.total_amount / 100) : o.total_amount) : 0),
					items: (o.items || []).map((it: any) => ({
						...it,
						item_name: it.item_name || it.product_name || 'আইটেম',
						unit_price: it.unit_price ? (it.unit_price > 1000 ? Math.round(it.unit_price / 100) : it.unit_price) : 0,
						total_price: it.total_price ? (it.total_price > 1000 ? Math.round(it.total_price / 100) : it.total_price) : 0
					}))
				}));
			}
		} catch {
			console.warn('Failed to load orders');
		} finally {
			if (!silent) loading = false;
			refreshing = false;
		}
	}

	async function toggleRestaurantOpen() {
		if (!restaurant) return;
		try {
			togglingOpen = true;
			const newStatus = restaurant.is_open ? 'closed' : 'active';
			const res = await api.put(`/restaurants/${restaurant.id}/status`, { status: newStatus });
			if (res.success) {
				restaurant = { ...restaurant, is_open: !restaurant.is_open, is_active: newStatus === 'active' };
				toast.success(
					restaurant.is_open
						? (i18n.isBangla ? 'রেস্তোরাঁ খোলা হয়েছে — অর্ডার গ্রহণ চালু' : 'Restaurant opened — accepting orders')
						: (i18n.isBangla ? 'রেস্তোরাঁ বন্ধ করা হয়েছে' : 'Restaurant closed')
				);
			} else {
				toast.error(res.error || (i18n.isBangla ? 'স্ট্যাটাস পরিবর্তন ব্যর্থ হয়েছে' : 'Status update failed'));
			}
		} catch {
			toast.error(i18n.isBangla ? 'সার্ভারে যোগাযোগ করতে সমস্যা হয়েছে' : 'Server connection error');
		} finally {
			togglingOpen = false;
		}
	}

	async function toggleItemAvailability(item: MenuItem) {
		if (!restaurant) return;
		try {
			togglingItemId = item.id;
			const res = await api.put(`/restaurants/${restaurant.id}/products/${item.id}/availability`, {
				is_available: !item.is_available
			});
			if (res.success) {
				menuCategories = menuCategories.map((cat) => ({
					...cat,
					items: cat.items.map((i) =>
						i.id === item.id ? { ...i, is_available: !i.is_available } : i
					)
				}));
				toast.success(
					i18n.isBangla
						? `"${item.name}" ${!item.is_available ? 'চালু' : 'বন্ধ'} করা হয়েছে`
						: `"${item.name}" marked ${!item.is_available ? 'available' : 'unavailable'}`
				);
			} else {
				toast.error(i18n.isBangla ? 'আইটেম আপডেট ব্যর্থ হয়েছে' : 'Failed to update item');
			}
		} catch {
			toast.error(i18n.isBangla ? 'সার্ভারে যোগাযোগ করতে সমস্যা হয়েছে' : 'Server connection error');
		} finally {
			togglingItemId = null;
		}
	}

	async function updateOrderStatus(orderId: string, newStatus: string, msg: string) {
		try {
			updatingOrderId = orderId;
			const res = await api.put(`/orders/${orderId}/status`, {
				status: toBackendStatus(newStatus),
				notes: `Updated by merchant`
			});
			if (res.success) {
				toast.success(msg);
				await loadOrders(true);
			} else {
				toast.error(res.error || (i18n.isBangla ? 'স্ট্যাটাস পরিবর্তন ব্যর্থ' : 'Status update failed'));
			}
		} catch {
			toast.error(i18n.isBangla ? 'সার্ভারে যোগাযোগ করতে সমস্যা হয়েছে' : 'Server connection error');
		} finally {
			updatingOrderId = null;
		}
	}

	function statusBadge(status: string) {
		const isBn = i18n.locale === 'bn';
		const map: Record<string, { label: string; cls: string }> = {
			PLACED: { label: isBn ? 'নতুন অর্ডার' : 'New Order', cls: 'bg-amber-100 text-amber-800 border-amber-200 animate-pulse' },
			ACCEPTED_BY_RESTAURANT: { label: isBn ? 'গৃহীত' : 'Accepted', cls: 'bg-blue-100 text-blue-800 border-blue-200' },
			PREPARING: { label: isBn ? 'রান্না চলছে' : 'Preparing', cls: 'bg-purple-100 text-purple-800 border-purple-200' },
			READY_FOR_PICKUP: { label: isBn ? 'পিকআপ প্রস্তুত' : 'Ready for Pickup', cls: 'bg-emerald-100 text-emerald-800 border-emerald-200' },
			RIDER_ASSIGNED: { label: isBn ? 'রাইডার আসছে' : 'Rider Assigned', cls: 'bg-cyan-100 text-cyan-800 border-cyan-200' }
		};
		return map[status] ?? { label: status, cls: 'bg-slate-100 text-slate-800 border-slate-200' };
	}

	onMount(async () => {
		await loadRestaurant();
		await Promise.all([loadOrders(), loadMenu()]);
		pollInterval = setInterval(() => loadOrders(true), 4000);
	});

	onDestroy(() => {
		if (pollInterval) clearInterval(pollInterval);
	});
</script>

<div class="space-y-6">
	<!-- ═══════════════════════════════════════════════════════ -->
	<!-- 1. RESTAURANT INFO CARD + OPEN/CLOSE TOGGLE            -->
	<!-- ═══════════════════════════════════════════════════════ -->
	{#if restaurant}
		<div class="rounded-2xl border bg-white shadow-xs overflow-hidden">
			<!-- Cover / Banner -->
			{#if restaurant.cover_image_url}
				<div class="h-24 w-full bg-slate-100 overflow-hidden">
					<img src={restaurant.cover_image_url} alt="cover" class="w-full h-full object-cover" />
				</div>
			{:else}
				<div class="h-16 w-full bg-gradient-to-r from-[#5B4DFF]/10 to-violet-50"></div>
			{/if}

			<div class="p-5 flex flex-col sm:flex-row sm:items-center justify-between gap-4 -mt-6 relative">
				<!-- Logo + Info -->
				<div class="flex items-end gap-4">
					<div class="w-16 h-16 rounded-2xl border-4 border-white shadow-md bg-white overflow-hidden shrink-0">
						{#if restaurant.logo_url}
							<img src={restaurant.logo_url} alt={restaurant.name} class="w-full h-full object-cover" />
						{:else}
							<div class="w-full h-full bg-[#5B4DFF]/10 flex items-center justify-center">
								<Store class="w-8 h-8 text-[#5B4DFF]" />
							</div>
						{/if}
					</div>
					<div class="pb-1">
						<h1 class="text-base font-black text-slate-900 leading-tight">{restaurant.name}</h1>
						<div class="flex items-center gap-2 mt-0.5">
							{#if restaurant.avg_rating}
								<span class="text-xs text-amber-600 font-bold flex items-center gap-0.5">
									<Star class="w-3 h-3 fill-amber-500 text-amber-500" />
									{formatNumber(restaurant.avg_rating.toFixed(1))}
								</span>
							{/if}
							{#if restaurant.total_orders}
								<span class="text-[11px] text-slate-400">{formatNumber(restaurant.total_orders)}+ {t('orders')}</span>
							{/if}
						</div>
					</div>
				</div>

				<!-- Open/Close Toggle -->
				<div class="flex items-center gap-3 sm:flex-shrink-0">
					<div class="text-right hidden sm:block">
						<div class="text-xs font-bold {restaurant.is_open ? 'text-emerald-700' : 'text-slate-500'}">
							{restaurant.is_open ? t('orders_active') : t('orders_stopped')}
						</div>
						<div class="text-[11px] text-slate-400">{restaurant.is_open ? t('customers_ordering') : t('no_orders_coming')}</div>
					</div>
					<button
						type="button"
						onclick={toggleRestaurantOpen}
						disabled={togglingOpen}
						class="flex items-center gap-2 px-4 py-2.5 rounded-xl font-bold text-sm transition-all shadow-sm cursor-pointer disabled:opacity-60 {restaurant.is_open
							? 'bg-emerald-500 hover:bg-emerald-600 text-white'
							: 'bg-slate-200 hover:bg-slate-300 text-slate-700'}"
					>
						<Power class="w-4 h-4" />
						{togglingOpen ? t('loading') : restaurant.is_open ? t('restaurant_open') : t('restaurant_closed')}
					</button>
				</div>
			</div>
		</div>
	{/if}

	<!-- ═══════════════════════════════════════════════════════ -->
	<!-- 2. STATS CARDS                                          -->
	<!-- ═══════════════════════════════════════════════════════ -->
	<div class="grid grid-cols-2 sm:grid-cols-4 gap-4">
		<button
			type="button"
			onclick={() => (activeTab = 'PLACED')}
			class="p-5 rounded-2xl bg-white border text-left transition-all {activeTab === 'PLACED' ? 'border-amber-400 ring-2 ring-amber-100 shadow-md' : 'border-slate-200/80 hover:border-amber-300 shadow-xs'}"
		>
			<div class="flex items-center justify-between mb-2">
				<span class="text-[11px] font-bold text-slate-500 uppercase tracking-wider">{t('new_orders')}</span>
				<div class="w-8 h-8 rounded-xl bg-amber-50 text-amber-600 flex items-center justify-center">
					<Clock class="w-4 h-4" />
				</div>
			</div>
			<div class="text-3xl font-black text-amber-600 font-mono flex items-center gap-2">
				{formatNumber(newOrdersCount)}
				{#if newOrdersCount > 0}<span class="w-2.5 h-2.5 rounded-full bg-amber-500 animate-ping"></span>{/if}
			</div>
			<span class="text-[11px] text-slate-400 mt-1 block">{t('immediate_action_req')}</span>
		</button>

		<button
			type="button"
			onclick={() => (activeTab = 'PREPARING')}
			class="p-5 rounded-2xl bg-white border text-left transition-all {activeTab === 'PREPARING' ? 'border-purple-400 ring-2 ring-purple-100 shadow-md' : 'border-slate-200/80 hover:border-purple-300 shadow-xs'}"
		>
			<div class="flex items-center justify-between mb-2">
				<span class="text-[11px] font-bold text-slate-500 uppercase tracking-wider">{t('cooking_in_progress')}</span>
				<div class="w-8 h-8 rounded-xl bg-purple-50 text-purple-600 flex items-center justify-center">
					<UtensilsCrossed class="w-4 h-4" />
				</div>
			</div>
			<div class="text-3xl font-black text-purple-700 font-mono">{formatNumber(preparingCount)}</div>
			<span class="text-[11px] text-slate-400 mt-1 block">{t('in_kitchen_queue')}</span>
		</button>

		<button
			type="button"
			onclick={() => (activeTab = 'READY_FOR_PICKUP')}
			class="p-5 rounded-2xl bg-white border text-left transition-all {activeTab === 'READY_FOR_PICKUP' ? 'border-emerald-400 ring-2 ring-emerald-100 shadow-md' : 'border-slate-200/80 hover:border-emerald-300 shadow-xs'}"
		>
			<div class="flex items-center justify-between mb-2">
				<span class="text-[11px] font-bold text-slate-500 uppercase tracking-wider">{t('pickup_ready')}</span>
				<div class="w-8 h-8 rounded-xl bg-emerald-50 text-emerald-600 flex items-center justify-center">
					<Bike class="w-4 h-4" />
				</div>
			</div>
			<div class="text-3xl font-black text-emerald-600 font-mono">{formatNumber(readyCount)}</div>
			<span class="text-[11px] text-slate-400 mt-1 block">{t('waiting_for_rider')}</span>
		</button>

		<div class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-xs text-left">
			<div class="flex items-center justify-between mb-2">
				<span class="text-[11px] font-bold text-slate-500 uppercase tracking-wider">{t('today_revenue')}</span>
				<div class="w-8 h-8 rounded-xl bg-violet-50 text-[#5B4DFF] flex items-center justify-center">
					<Wallet class="w-4 h-4" />
				</div>
			</div>
			<div class="text-2xl font-black text-[#5B4DFF] font-mono">{formatPrice(Math.round(todayRevenue / 100))}</div>
			<span class="text-[11px] text-slate-400 mt-1 block">{t('completed_orders_count', { count: formatNumber(orders.filter((o) => o.status === 'DELIVERED').length) })}</span>
		</div>
	</div>

	<!-- ═══════════════════════════════════════════════════════ -->
	<!-- 3. LIVE KDS HEADER                                      -->
	<!-- ═══════════════════════════════════════════════════════ -->
	<div class="flex flex-wrap items-center justify-between gap-3 pt-1">
		<div class="flex items-center gap-3">
			<h2 class="text-base font-black text-slate-900 flex items-center gap-2">
				<CookingPot class="w-5 h-5 text-[#5B4DFF]" />
				{t('kitchen_display_system')}
			</h2>
			<Badge variant="outline" class="border-slate-200 text-slate-500 text-xs font-mono">
				{t('visible_orders_count', { count: formatNumber(filteredOrders.length) })}
			</Badge>
			<span class="flex items-center gap-1 text-[11px] text-emerald-600 font-semibold">
				<span class="w-1.5 h-1.5 rounded-full bg-emerald-500 animate-ping"></span>
				{t('live')}
			</span>
		</div>
		<div class="flex items-center gap-2">
			<Button
				variant="outline"
				size="sm"
				class="rounded-xl border-slate-200 h-9 gap-1.5 text-xs"
				onclick={() => { refreshing = true; loadOrders(true); }}
				disabled={refreshing}
			>
				<RotateCw class="w-3.5 h-3.5 {refreshing ? 'animate-spin text-[#5B4DFF]' : ''}" />
				{t('refresh')}
			</Button>
		</div>
	</div>

	<!-- ═══════════════════════════════════════════════════════ -->
	<!-- 4. ORDER CARDS GRID                                     -->
	<!-- ═══════════════════════════════════════════════════════ -->
	{#if loading}
		<div class="py-20 text-center bg-white rounded-2xl border border-slate-200/80">
			<div class="w-9 h-9 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin mx-auto mb-3"></div>
			<p class="text-xs font-semibold text-slate-500">{t('loading')}</p>
		</div>
	{:else if filteredOrders.length === 0}
		<div class="p-14 rounded-2xl border border-slate-200/80 bg-white text-center space-y-2 shadow-xs">
			<CookingPot class="w-10 h-10 text-slate-300 mx-auto" />
			<p class="text-sm font-bold text-slate-800">{t('no_active_orders_category')}</p>
			<p class="text-xs text-slate-500">{t('new_orders_auto_show')}</p>
		</div>
	{:else}
		<div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-5">
			{#each filteredOrders as ord (ord.id)}
				{@const badge = statusBadge(ord.status)}
				{@const isNew = ord.status === 'PLACED'}
				{@const isPrep = ['ACCEPTED_BY_RESTAURANT', 'PREPARING'].includes(ord.status)}
				{@const isReady = ['READY_FOR_PICKUP', 'RIDER_ASSIGNED'].includes(ord.status)}
				<div class="rounded-2xl border bg-white shadow-xs hover:shadow-md transition-all flex flex-col {isNew ? 'border-amber-300 ring-2 ring-amber-100' : isPrep ? 'border-purple-200' : 'border-emerald-200'}">
					<!-- Header -->
					<div class="p-4 border-b border-slate-100 bg-slate-50/60">
						<div class="flex items-center justify-between">
							<div class="flex items-center gap-2">
								<span class="font-mono text-sm font-black text-slate-900">#{ord.order_number}</span>
								<Badge class="{badge.cls} text-[10px] px-2 py-0.5 font-bold">{badge.label}</Badge>
							</div>
							<span class="text-[11px] text-slate-400 font-mono flex items-center gap-1">
								<Clock class="w-3 h-3" />
								{new Date(ord.created_at).toLocaleTimeString(i18n.locale === 'bn' ? 'bn-BD' : 'en-US')}
							</span>
						</div>

						{#if (isReady || isPrep) && ord.handover_pin}
							<div class="mt-3 p-3 rounded-xl bg-amber-50 border border-amber-200 flex items-center justify-between">
								<div class="flex items-center gap-2">
									<KeyRound class="w-4 h-4 text-amber-600" />
									<span class="text-xs font-bold text-amber-900">{t('handover_pin')}:</span>
								</div>
								<span class="text-lg font-black font-mono tracking-wider text-amber-700 bg-white px-3 py-1 rounded-lg border border-amber-300 shadow-2xs">
									{formatNumber(ord.handover_pin)}
								</span>
							</div>
						{/if}
					</div>

					<!-- Items -->
					<div class="p-4 flex-1 space-y-2">
						<span class="text-[10px] font-bold text-slate-400 uppercase tracking-wider block">{t('items_list')}</span>
						{#if ord.items?.length}
							{#each ord.items as itm}
								<div class="p-2.5 rounded-xl bg-slate-50 border border-slate-100">
									<div class="flex items-center justify-between">
										<div class="flex items-center gap-2">
											<span class="w-5 h-5 rounded-md bg-[#5B4DFF]/10 text-[#5B4DFF] font-mono text-[10px] font-black flex items-center justify-center">{formatNumber(itm.quantity)}x</span>
											<span class="text-xs font-bold text-slate-800">{itm.item_name}</span>
										</div>
										<span class="text-xs font-mono font-bold text-slate-600">{formatPrice(itm.total_price)}</span>
									</div>
									{#if itm.notes}
										<p class="text-[11px] text-amber-700 italic pl-7 mt-1">"{itm.notes}"</p>
									{/if}
								</div>
							{/each}
						{/if}
						{#if ord.delivery_notes}
							<div class="p-2.5 rounded-xl bg-amber-50/60 border border-amber-100 text-[11px] text-amber-800">
								<span class="font-bold">{t('customer_notes')}:</span> "{ord.delivery_notes}"
							</div>
						{/if}
					</div>

					<!-- Actions -->
					<div class="p-4 border-t border-slate-100 bg-slate-50/40">
						{#if isNew}
							<Button
								class="w-full bg-amber-500 hover:bg-amber-600 text-slate-950 font-black rounded-xl h-11 text-xs gap-2 shadow-md shadow-amber-500/20"
								onclick={() =>
									updateOrderStatus(
										ord.id,
										'PREPARING',
										i18n.isBangla ? `অর্ডার #${ord.order_number} গ্রহণ করা হয়েছে!` : `Order #${ord.order_number} accepted!`
									)}
								disabled={updatingOrderId === ord.id}
							>
								<CookingPot class="w-4 h-4" />
								{updatingOrderId === ord.id ? t('loading') : t('accept_order_start_cooking')}
							</Button>
						{:else if isPrep}
							<Button
								class="w-full bg-emerald-600 hover:bg-emerald-700 text-white font-bold rounded-xl h-11 text-xs gap-2 shadow-md shadow-emerald-600/20"
								onclick={() =>
									updateOrderStatus(
										ord.id,
										'READY_FOR_PICKUP',
										i18n.isBangla ? `অর্ডার #${ord.order_number} পিকআপের জন্য প্রস্তুত!` : `Order #${ord.order_number} ready for pickup!`
									)}
								disabled={updatingOrderId === ord.id}
							>
								<CheckCircle2 class="w-4 h-4" />
								{updatingOrderId === ord.id ? t('loading') : t('cooking_complete_ready')}
							</Button>
						{:else if isReady}
							<div class="p-3 rounded-xl bg-emerald-50 border border-emerald-200 text-center">
								<p class="text-xs font-bold text-emerald-800 flex items-center justify-center gap-1.5">
									<Bike class="w-4 h-4 text-emerald-600" />
									{t('waiting_for_rider')}
								</p>
								{#if ord.handover_pin}
									<p class="text-[11px] text-slate-600 mt-1">{t('handover_with_pin', { pin: formatNumber(ord.handover_pin) })}</p>
								{/if}
							</div>
						{/if}
					</div>
				</div>
			{/each}
		</div>
	{/if}

	<!-- ═══════════════════════════════════════════════════════ -->
	<!-- 5. MENU QUICK AVAILABILITY TOGGLE                       -->
	<!-- ═══════════════════════════════════════════════════════ -->
	<div class="rounded-2xl border border-slate-200/80 bg-white shadow-xs overflow-hidden">
		<button
			type="button"
			onclick={() => (showMenuSection = !showMenuSection)}
			class="w-full p-5 flex items-center justify-between hover:bg-slate-50/60 transition-colors cursor-pointer"
		>
			<div class="flex items-center gap-3">
				<div class="w-9 h-9 rounded-xl bg-[#5B4DFF]/10 text-[#5B4DFF] flex items-center justify-center">
					<ShoppingBag class="w-4 h-4" />
				</div>
				<div class="text-left">
					<div class="text-sm font-black text-slate-900">{t('menu_item_availability')}</div>
					<div class="text-[11px] text-slate-500">{t('items_toggle_subtitle', { count: formatNumber(allMenuItems.length) })}</div>
				</div>
			</div>
			<ArrowRight class="w-4 h-4 text-slate-400 transition-transform {showMenuSection ? 'rotate-90' : ''}" />
		</button>

		{#if showMenuSection}
			<div class="border-t border-slate-100 p-5 space-y-5">
				{#if menuCategories.length === 0}
					<p class="text-xs text-slate-500 text-center py-4">{t('loading')}</p>
				{:else}
					{#each menuCategories as cat}
						<div class="space-y-2">
							<h3 class="text-xs font-bold text-slate-500 uppercase tracking-wider border-b border-slate-100 pb-1.5">{cat.category_name}</h3>
							<div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
								{#each cat.items as item}
									<div class="flex items-center justify-between p-3 rounded-xl border {item.is_available ? 'border-slate-200 bg-white' : 'border-slate-200/50 bg-slate-50'} transition-all">
										<div class="flex items-center gap-2.5 min-w-0">
											<div class="w-2 h-2 rounded-full shrink-0 {item.is_available ? 'bg-emerald-500' : 'bg-slate-300'}"></div>
											<div class="min-w-0">
												<p class="text-xs font-bold text-slate-800 truncate {item.is_available ? '' : 'text-slate-400'}">{item.name}</p>
												<p class="text-[11px] text-slate-400 font-mono">{formatPrice(Math.round(item.price / 100))}</p>
											</div>
										</div>
										<button
											type="button"
											onclick={() => toggleItemAvailability(item)}
											disabled={togglingItemId === item.id}
											class="shrink-0 ml-3 p-1 rounded-lg transition-all cursor-pointer disabled:opacity-50"
											title={item.is_available ? t('turn_off') : t('turn_on')}
										>
											{#if item.is_available}
												<ToggleRight class="w-7 h-7 text-emerald-500" />
											{:else}
												<ToggleLeft class="w-7 h-7 text-slate-300" />
											{/if}
										</button>
									</div>
								{/each}
							</div>
						</div>
					{/each}
				{/if}
			</div>
		{/if}
	</div>
</div>
