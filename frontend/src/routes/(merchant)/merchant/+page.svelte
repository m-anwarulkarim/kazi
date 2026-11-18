<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { api } from '$lib/api';
	import { normalizeStatus, toBackendStatus } from '$lib/utils';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import { t, i18n, formatNumber, formatPrice } from '$lib/i18n/index.svelte.js';
	import { printContent } from '$lib/utils/print';
	import { generateKOT } from '$lib/components/print/kot-template';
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
		ToggleLeft,
		ToggleRight,
		Power,
		Star,
		ArrowRight,
		Wallet,
		Printer,
		XCircle,
		LayoutGrid
	} from 'lucide-svelte';

	interface Restaurant {
		id: string;
		name: string;
		slug?: string;
		logo_url?: string;
		cover_image_url?: string;
		is_open: boolean;
		is_active: boolean;
		rating_avg: number;
		total_orders: number;
		address?: string;
		phone?: string;
	}

	interface MenuItem {
		id: string;
		name: string;
		price_taka: number;
		is_available: boolean;
		category?: string;
		image_url?: string;
	}

	interface MenuCategory {
		category_id: string;
		category_name: string;
		items: MenuItem[];
	}

	interface OrderItem {
		id: string;
		item_name: string;
		quantity: number;
		unit_price: number;
		total_price: number;
		notes?: string;
		addons?: Array<{ addon_name?: string; name?: string; price?: number }>;
	}

	interface Order {
		id: string;
		order_number: string;
		status: string;
		grand_total: number;
		items_total: number;
		payment_method: string;
		payment_status: string;
		driver_id?: string;
		rider_id?: string;
		created_at: string;
		items?: OrderItem[];
		handover_pin?: string;
		delivery_address?: string;
		delivery_notes?: string;
	}

	// State
	let restaurant = $state<Restaurant | null>(null);
	let menuCategories = $state<MenuCategory[]>([]);
	let orders = $state<Order[]>([]);
	let loading = $state(true);
	let menuLoading = $state(false);
	let refreshing = $state(false);
	let togglingOpen = $state(false);
	let updatingOrderId = $state<string | null>(null);
	let dispatchingOrderId = $state<string | null>(null);
	let togglingItemId = $state<string | null>(null);
	let activeTab = $state<'ALL' | 'PLACED' | 'PREPARING' | 'READY_FOR_PICKUP'>('ALL');
	let pollInterval: ReturnType<typeof setInterval> | null = null;
	let showMenuSection = $state(false);
	let soundEnabled = $state(true);
	let knownPlacedIds = new Set<string>();
	let initialOrdersLoaded = false;

	// Derived
	let activeOrders = $derived(
		orders.filter((o) => !['DELIVERED', 'CANCELLED', 'PICKED_UP'].includes(o.status))
	);
	let newOrdersCount = $derived(activeOrders.filter((o) => o.status === 'PLACED').length);
	let preparingCount = $derived(
		activeOrders.filter((o) => ['ACCEPTED_BY_RESTAURANT', 'PREPARING'].includes(o.status)).length
	);
	let readyCount = $derived(
		activeOrders.filter((o) => ['READY_FOR_PICKUP', 'RIDER_ASSIGNED'].includes(o.status)).length
	);

	let todayDeliveredOrders = $derived.by(() => {
		const today = new Date().toDateString();
		return orders.filter(
			(o) => o.status === 'DELIVERED' && new Date(o.created_at).toDateString() === today
		);
	});

	let todayRevenue = $derived(
		todayDeliveredOrders.reduce((sum, o) => sum + (o.grand_total || 0), 0)
	);

	let filteredOrders = $derived.by(() => {
		if (activeTab === 'PLACED') return activeOrders.filter((o) => o.status === 'PLACED');
		if (activeTab === 'PREPARING')
			return activeOrders.filter((o) => ['ACCEPTED_BY_RESTAURANT', 'PREPARING'].includes(o.status));
		if (activeTab === 'READY_FOR_PICKUP')
			return activeOrders.filter((o) => ['READY_FOR_PICKUP', 'RIDER_ASSIGNED'].includes(o.status));
		return activeOrders;
	});

	let allMenuItems = $derived(menuCategories.flatMap((c) => c.items));
	let unavailableCount = $derived(allMenuItems.filter((i) => !i.is_available).length);

	function playNewOrderChime() {
		if (!soundEnabled || typeof window === 'undefined') return;
		try {
			const AudioCtx =
				window.AudioContext || (window as unknown as { webkitAudioContext: typeof AudioContext }).webkitAudioContext;
			if (!AudioCtx) return;
			const ctx = new AudioCtx();
			const now = ctx.currentTime;
			[880, 1174.66].forEach((freq, idx) => {
				const osc = ctx.createOscillator();
				const gain = ctx.createGain();
				osc.type = 'sine';
				osc.frequency.setValueAtTime(freq, now + idx * 0.14);
				gain.gain.setValueAtTime(0.0001, now + idx * 0.14);
				gain.gain.exponentialRampToValueAtTime(0.14, now + idx * 0.14 + 0.02);
				gain.gain.exponentialRampToValueAtTime(0.0001, now + idx * 0.14 + 0.25);
				osc.connect(gain);
				gain.connect(ctx.destination);
				osc.start(now + idx * 0.14);
				osc.stop(now + idx * 0.14 + 0.27);
			});
		} catch {
			// Ignore browser autoplay restrictions
		}
	}

	function handleSoundEvent(e: Event) {
		const ce = e as CustomEvent<boolean>;
		if (typeof ce.detail === 'boolean') {
			soundEnabled = ce.detail;
		}
	}

	async function loadRestaurant() {
		try {
			const res = await api.get<any>('/restaurants/my');
			if (res.success && res.data) {
				const d = res.data;
				restaurant = {
					id: d.id,
					name: d.business_name || d.name || '',
					slug: d.slug,
					logo_url: d.logo_url,
					cover_image_url: d.cover_image_url || d.banner_url,
					is_open: d.is_open ?? d.status === 'active',
					is_active: d.status === 'active',
					rating_avg: Number(d.rating_avg ?? d.avg_rating ?? 0),
					total_orders: Number(d.total_orders ?? 0),
					address: d.address,
					phone: d.phone
				};
			}
		} catch {
			toast.error(i18n.isBangla ? 'রেস্তোরাঁর তথ্য লোড ব্যর্থ' : 'Failed to load restaurant profile');
		}
	}

	async function loadMenu() {
		if (!restaurant) return;
		menuLoading = true;
		try {
			// Use authenticated merchant endpoint so unavailable items remain visible for re-enabling
			const res = await api.get<any[]>('/restaurants/my/menu');
			if (res.success && Array.isArray(res.data)) {
				menuCategories = res.data.map((cat: any) => ({
					category_id: cat.id || cat.category_id,
					category_name:
						(i18n.isBangla ? cat.name_bn || cat.name : cat.name || cat.name_bn) ||
						(i18n.isBangla ? 'ক্যাটাগরি' : 'Category'),
					items: (cat.products || cat.items || []).map((p: any) => ({
						id: p.id,
						name: (i18n.isBangla ? p.name_bn || p.name : p.name || p.name_bn) || 'Item',
						// models.Product.Price is stored in paisa (100 paisa = 1 BDT)
						price_taka: Math.round(Number(p.price ?? p.base_price ?? 0) / 100),
						is_available: p.is_available ?? true,
						category: cat.name || cat.name_bn,
						image_url:
							p.image_url ||
							(Array.isArray(p.image_urls) && p.image_urls.length > 0 ? p.image_urls[0] : '') ||
							''
					}))
				}));
			}
		} catch {
			// silent
		} finally {
			menuLoading = false;
		}
	}

	async function loadOrders(silent = false) {
		if (!restaurant) return;
		if (!silent) loading = true;
		try {
			// Fetch full recent order history (includes active + today's delivered orders; amounts already in BDT)
			const res = await api.get<any[]>(`/orders/merchant/${restaurant.id}/all?limit=100`);
			if (res.success && Array.isArray(res.data)) {
				const mapped: Order[] = res.data.map((o: any) => ({
					...o,
					status: normalizeStatus(o.status),
					grand_total: Number(o.grand_total ?? 0),
					items_total: Number(o.items_total ?? 0),
					payment_method: o.payment_method || 'cod',
					payment_status: o.payment_status || 'pending',
					items: (o.items || []).map((it: any) => ({
						...it,
						item_name: it.item_name || it.product_name || (i18n.isBangla ? 'আইটেম' : 'Item'),
						unit_price: Number(it.unit_price ?? 0),
						total_price: Number(it.total_price ?? 0)
					}))
				}));

				const placedIds = mapped.filter((o) => o.status === 'PLACED').map((o) => o.id);
				if (initialOrdersLoaded) {
					const hasBrandNew = placedIds.some((id) => !knownPlacedIds.has(id));
					if (hasBrandNew) {
						playNewOrderChime();
						toast.info(
							i18n.isBangla ? 'নতুন অর্ডার এসেছে!' : 'New incoming order received!'
						);
					}
				}
				knownPlacedIds = new Set(placedIds);
				initialOrdersLoaded = true;
				orders = mapped;
			}
		} catch {
			if (!silent) {
				toast.error(i18n.isBangla ? 'অর্ডার লোড ব্যর্থ হয়েছে' : 'Failed to load orders');
			}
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
				restaurant = {
					...restaurant,
					is_open: !restaurant.is_open,
					is_active: newStatus === 'active'
				};
				toast.success(
					restaurant.is_open
						? i18n.isBangla
							? 'রেস্তোরাঁ খোলা হয়েছে — অর্ডার গ্রহণ চালু'
							: 'Restaurant opened — accepting orders'
						: i18n.isBangla
							? 'রেস্তোরাঁ বন্ধ করা হয়েছে'
							: 'Restaurant closed'
				);
			} else {
				toast.error(
					res.message ||
						res.error ||
						(i18n.isBangla ? 'স্ট্যাটাস পরিবর্তন ব্যর্থ হয়েছে' : 'Status update failed')
				);
			}
		} catch {
			toast.error(
				i18n.isBangla ? 'সার্ভারে যোগাযোগ করতে সমস্যা হয়েছে' : 'Server connection error'
			);
		} finally {
			togglingOpen = false;
		}
	}

	async function toggleItemAvailability(item: MenuItem) {
		if (!restaurant) return;
		try {
			togglingItemId = item.id;
			const nextAvail = !item.is_available;
			const res = await api.put(`/restaurants/${restaurant.id}/products/${item.id}/availability`, {
				is_available: nextAvail
			});
			if (res.success) {
				menuCategories = menuCategories.map((cat) => ({
					...cat,
					items: cat.items.map((i) => (i.id === item.id ? { ...i, is_available: nextAvail } : i))
				}));
				toast.success(
					i18n.isBangla
						? `"${item.name}" ${nextAvail ? 'চালু' : 'বন্ধ'} করা হয়েছে`
						: `"${item.name}" marked ${nextAvail ? 'available' : 'unavailable'}`
				);
			} else {
				toast.error(
					res.message ||
						res.error ||
						(i18n.isBangla ? 'আইটেম আপডেট ব্যর্থ হয়েছে' : 'Failed to update item')
				);
			}
		} catch {
			toast.error(
				i18n.isBangla ? 'সার্ভারে যোগাযোগ করতে সমস্যা হয়েছে' : 'Server connection error'
			);
		} finally {
			togglingItemId = null;
		}
	}

	async function updateOrderStatus(orderId: string, newStatus: string, msg: string, notes?: string) {
		try {
			updatingOrderId = orderId;
			const res = await api.put(`/orders/${orderId}/status`, {
				status: toBackendStatus(newStatus),
				notes: notes || `Updated by merchant`
			});
			if (res.success) {
				toast.success(msg);
				await loadOrders(true);
			} else {
				toast.error(
					res.message ||
						res.error ||
						(i18n.isBangla ? 'স্ট্যাটাস পরিবর্তন ব্যর্থ' : 'Status update failed')
				);
			}
		} catch {
			toast.error(
				i18n.isBangla ? 'সার্ভারে যোগাযোগ করতে সমস্যা হয়েছে' : 'Server connection error'
			);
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

	async function dispatchRider(ord: Order) {
		try {
			dispatchingOrderId = ord.id;
			const res = await api.post<any>(`/restaurants/my/orders/${ord.id}/dispatch-rider`, {
				auto_assign: true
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

	function selectStatTab(tab: 'PLACED' | 'PREPARING' | 'READY_FOR_PICKUP') {
		activeTab = activeTab === tab ? 'ALL' : tab;
	}

	function statusBadge(status: string) {
		const isBn = i18n.isBangla;
		const map: Record<string, { label: string; cls: string }> = {
			PLACED: {
				label: isBn ? 'নতুন অর্ডার' : 'New Order',
				cls: 'bg-amber-100 text-amber-800 border-amber-200 animate-pulse'
			},
			ACCEPTED_BY_RESTAURANT: {
				label: isBn ? 'গৃহীত' : 'Accepted',
				cls: 'bg-blue-100 text-blue-800 border-blue-200'
			},
			PREPARING: {
				label: isBn ? 'রান্না চলছে' : 'Preparing',
				cls: 'bg-purple-100 text-purple-800 border-purple-200'
			},
			READY_FOR_PICKUP: {
				label: isBn ? 'পিকআপ প্রস্তুত' : 'Ready for Pickup',
				cls: 'bg-emerald-100 text-emerald-800 border-emerald-200'
			},
			RIDER_ASSIGNED: {
				label: isBn ? 'রাইডার আসছে' : 'Rider Assigned',
				cls: 'bg-cyan-100 text-cyan-800 border-cyan-200'
			}
		};
		return map[status] ?? { label: status, cls: 'bg-slate-100 text-slate-800 border-slate-200' };
	}

	onMount(async () => {
		try {
			soundEnabled = localStorage.getItem('kazi_merchant_sound_alerts') !== '0';
		} catch {
			// ignore
		}
		window.addEventListener('merchant-sound-changed', handleSoundEvent);
		await loadRestaurant();
		await Promise.all([loadOrders(), loadMenu()]);
		pollInterval = setInterval(() => loadOrders(true), 5000);
	});

	onDestroy(() => {
		if (pollInterval) clearInterval(pollInterval);
		if (typeof window !== 'undefined') {
			window.removeEventListener('merchant-sound-changed', handleSoundEvent);
		}
	});
</script>

<div class="space-y-6">
	<!-- 1. RESTAURANT INFO CARD + OPEN/CLOSE TOGGLE -->
	{#if restaurant}
		<div class="rounded-2xl border border-slate-200/80 bg-white shadow-xs overflow-hidden">
			{#if restaurant.cover_image_url}
				<div class="h-24 w-full bg-slate-100 overflow-hidden">
					<img src={restaurant.cover_image_url} alt="cover" class="w-full h-full object-cover" />
				</div>
			{:else}
				<div class="h-16 w-full bg-gradient-to-r from-[#5B4DFF]/10 to-violet-50"></div>
			{/if}

			<div class="p-5 flex flex-col sm:flex-row sm:items-center justify-between gap-4 -mt-6 relative">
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
						<h1 class="text-base font-black text-slate-900 leading-tight">
							{restaurant.name || (i18n.isBangla ? 'মার্চেন্ট স্টোর' : 'Merchant Store')}
						</h1>
						<div class="flex items-center gap-2.5 mt-0.5 flex-wrap">
							{#if restaurant.rating_avg > 0}
								<span class="text-xs text-amber-600 font-bold flex items-center gap-0.5">
									<Star class="w-3 h-3 fill-amber-500 text-amber-500" />
									{formatNumber(restaurant.rating_avg.toFixed(1))}
								</span>
							{/if}
							{#if restaurant.total_orders > 0}
								<span class="text-[11px] text-slate-400">
									{formatNumber(restaurant.total_orders)}+ {t('orders')}
								</span>
							{/if}
							{#if restaurant.address}
								<span class="text-[11px] text-slate-400 truncate max-w-[260px]">
									· {restaurant.address}
								</span>
							{/if}
						</div>
					</div>
				</div>

				<div class="flex items-center gap-3 sm:flex-shrink-0">
					<div class="text-right hidden sm:block">
						<div class="text-xs font-bold {restaurant.is_open ? 'text-emerald-700' : 'text-slate-500'}">
							{restaurant.is_open ? t('orders_active') : t('orders_stopped')}
						</div>
						<div class="text-[11px] text-slate-400">
							{restaurant.is_open ? t('customers_ordering') : t('no_orders_coming')}
						</div>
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

	<!-- 2. STATS CARDS -->
	<div class="grid grid-cols-2 sm:grid-cols-4 gap-4">
		<button
			type="button"
			onclick={() => selectStatTab('PLACED')}
			class="p-5 rounded-2xl bg-white border text-left transition-all cursor-pointer {activeTab === 'PLACED'
				? 'border-amber-400 ring-2 ring-amber-100 shadow-md'
				: 'border-slate-200/80 hover:border-amber-300 shadow-xs'}"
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
			onclick={() => selectStatTab('PREPARING')}
			class="p-5 rounded-2xl bg-white border text-left transition-all cursor-pointer {activeTab === 'PREPARING'
				? 'border-purple-400 ring-2 ring-purple-100 shadow-md'
				: 'border-slate-200/80 hover:border-purple-300 shadow-xs'}"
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
			onclick={() => selectStatTab('READY_FOR_PICKUP')}
			class="p-5 rounded-2xl bg-white border text-left transition-all cursor-pointer {activeTab === 'READY_FOR_PICKUP'
				? 'border-emerald-400 ring-2 ring-emerald-100 shadow-md'
				: 'border-slate-200/80 hover:border-emerald-300 shadow-xs'}"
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
			<div class="text-2xl font-black text-[#5B4DFF] font-mono">
				{formatPrice(Math.round(todayRevenue))}
			</div>
			<span class="text-[11px] text-slate-400 mt-1 block">
				{t('completed_orders_count', { count: formatNumber(todayDeliveredOrders.length) })}
			</span>
		</div>
	</div>

	<!-- 3. LIVE KDS HEADER + FILTER PILLS -->
	<div class="flex flex-wrap items-center justify-between gap-3 pt-1">
		<div class="flex items-center gap-3 flex-wrap">
			<h2 class="text-base font-black text-slate-900 flex items-center gap-2">
				<CookingPot class="w-5 h-5 text-[#5B4DFF]" />
				{t('kitchen_display_system')}
			</h2>
			<Badge variant="outline" class="border-slate-200/80 text-slate-500 text-xs font-mono">
				{t('visible_orders_count', { count: formatNumber(filteredOrders.length) })}
			</Badge>
			<span class="flex items-center gap-1 text-[11px] text-emerald-600 font-semibold">
				<span class="w-1.5 h-1.5 rounded-full bg-emerald-500 animate-ping"></span>
				{t('live')}
			</span>
		</div>
		<div class="flex items-center gap-2">
			{#if activeTab !== 'ALL'}
				<Button
					variant="outline"
					size="sm"
					class="rounded-xl border-slate-200/80 h-9 gap-1.5 text-xs cursor-pointer"
					onclick={() => (activeTab = 'ALL')}
				>
					<LayoutGrid class="w-3.5 h-3.5" />
					{i18n.isBangla ? 'সব সক্রিয় অর্ডার' : 'Show All Active'}
				</Button>
			{/if}
			<Button
				variant="outline"
				size="sm"
				class="rounded-xl border-slate-200/80 h-9 gap-1.5 text-xs cursor-pointer"
				onclick={() => {
					refreshing = true;
					loadOrders(true);
				}}
				disabled={refreshing}
			>
				<RotateCw class="w-3.5 h-3.5 {refreshing ? 'animate-spin text-[#5B4DFF]' : ''}" />
				{t('refresh')}
			</Button>
		</div>
	</div>

	<!-- 4. ORDER CARDS GRID -->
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
			{#if activeTab !== 'ALL' && activeOrders.length > 0}
				<Button
					variant="outline"
					size="sm"
					class="mt-2 rounded-xl border-slate-200/80 text-xs cursor-pointer"
					onclick={() => (activeTab = 'ALL')}
				>
					{i18n.isBangla ? `সব সক্রিয় অর্ডার দেখুন (${formatNumber(activeOrders.length)})` : `View all active (${activeOrders.length})`}
				</Button>
			{/if}
		</div>
	{:else}
		<div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-5">
			{#each filteredOrders as ord (ord.id)}
				{@const badge = statusBadge(ord.status)}
				{@const isNew = ord.status === 'PLACED'}
				{@const isPrep = ['ACCEPTED_BY_RESTAURANT', 'PREPARING'].includes(ord.status)}
				{@const isReady = ['READY_FOR_PICKUP', 'RIDER_ASSIGNED'].includes(ord.status)}
				{@const hasRider = Boolean(ord.driver_id || ord.rider_id)}
				<div
					class="rounded-2xl border bg-white shadow-xs hover:shadow-md transition-all flex flex-col {isNew
						? 'border-amber-300 ring-2 ring-amber-100'
						: isPrep
							? 'border-purple-200'
							: 'border-emerald-200'}"
				>
					<!-- Header -->
					<div class="p-4 border-b border-slate-100 bg-slate-50/60">
						<div class="flex items-center justify-between gap-2">
							<div class="flex items-center gap-2 flex-wrap">
								<span class="font-mono text-sm font-black text-slate-900">#{ord.order_number}</span>
								<Badge class="{badge.cls} text-[10px] px-2 py-0.5 font-bold">{badge.label}</Badge>
							</div>
							<span class="text-[11px] text-slate-400 font-mono flex items-center gap-1 shrink-0">
								<Clock class="w-3 h-3" />
								{new Date(ord.created_at).toLocaleTimeString(i18n.isBangla ? 'bn-BD' : 'en-US', {
									hour: '2-digit',
									minute: '2-digit'
								})}
							</span>
						</div>

						<div class="mt-2 flex items-center justify-between text-xs">
							<span class="font-mono font-black text-slate-800">
								{formatPrice(Math.round(ord.grand_total))}
								<span class="text-[10px] font-semibold text-slate-400 uppercase ml-1">
									({ord.payment_method})
								</span>
							</span>
							<div class="flex items-center gap-1.5">
								{#if hasRider}
									<span class="text-[10px] font-bold text-emerald-700 bg-emerald-50 border border-emerald-200 px-2 py-0.5 rounded-full flex items-center gap-1">
										<Bike class="w-3 h-3" />
										{i18n.isBangla ? 'রাইডার যুক্ত' : 'Rider'}
									</span>
								{/if}
								<button
									type="button"
									onclick={() => printContent(generateKOT(ord, i18n.locale), `KOT #${ord.order_number}`)}
									class="p-1.5 rounded-lg border border-slate-200/80 bg-white hover:bg-amber-50 hover:border-amber-200 text-slate-500 hover:text-amber-700 transition-colors cursor-pointer"
									title={i18n.isBangla ? 'কেওটি প্রিন্ট করুন' : 'Print KOT'}
								>
									<Printer class="w-3.5 h-3.5" />
								</button>
							</div>
						</div>

						{#if (isReady || isPrep) && ord.handover_pin}
							<div class="mt-3 p-2.5 rounded-xl bg-amber-50 border border-amber-200 flex items-center justify-between">
								<div class="flex items-center gap-2">
									<KeyRound class="w-4 h-4 text-amber-600" />
									<span class="text-xs font-bold text-amber-900">{t('handover_pin')}:</span>
								</div>
								<span class="text-base font-black font-mono tracking-wider text-amber-700 bg-white px-2.5 py-0.5 rounded-lg border border-amber-300 shadow-2xs">
									{formatNumber(ord.handover_pin)}
								</span>
							</div>
						{/if}
					</div>

					<!-- Items -->
					<div class="p-4 flex-1 space-y-2">
						<span class="text-[10px] font-bold text-slate-400 uppercase tracking-wider block">
							{t('items_list')}
						</span>
						{#if ord.items?.length}
							{#each ord.items as itm}
								<div class="p-2.5 rounded-xl bg-slate-50 border border-slate-100">
									<div class="flex items-center justify-between gap-2">
										<div class="flex items-center gap-2 min-w-0">
											<span class="w-5 h-5 rounded-md bg-[#5B4DFF]/10 text-[#5B4DFF] font-mono text-[10px] font-black flex items-center justify-center shrink-0">
												{formatNumber(itm.quantity)}x
											</span>
											<span class="text-xs font-bold text-slate-800 truncate">{itm.item_name}</span>
										</div>
										<span class="text-xs font-mono font-bold text-slate-600 shrink-0">
											{formatPrice(Math.round(itm.total_price))}
										</span>
									</div>
									{#if itm.addons && itm.addons.length > 0}
										<p class="text-[10px] text-slate-500 pl-7 mt-0.5">
											+ {itm.addons.map((a) => a.addon_name || a.name).filter(Boolean).join(', ')}
										</p>
									{/if}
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
					<div class="p-4 border-t border-slate-100 bg-slate-50/40 space-y-2">
						{#if isNew}
							<div class="flex items-center gap-2">
								<Button
									class="flex-1 bg-amber-500 hover:bg-amber-600 text-slate-950 font-black rounded-xl h-10 text-xs gap-1.5 shadow-sm cursor-pointer"
									onclick={() =>
										updateOrderStatus(
											ord.id,
											'PREPARING',
											i18n.isBangla
												? `অর্ডার #${ord.order_number} গ্রহণ করা হয়েছে!`
												: `Order #${ord.order_number} accepted!`
										)}
									disabled={updatingOrderId === ord.id}
								>
									<CookingPot class="w-4 h-4" />
									{updatingOrderId === ord.id ? t('loading') : t('accept_order_start_cooking')}
								</Button>
								<Button
									variant="outline"
									size="sm"
									class="rounded-xl border-rose-200 text-rose-600 hover:bg-rose-50 h-10 px-3 text-xs font-bold cursor-pointer"
									onclick={() => rejectOrder(ord)}
									disabled={updatingOrderId === ord.id}
									title={i18n.isBangla ? 'অর্ডার বাতিল করুন' : 'Reject order'}
								>
									<XCircle class="w-4 h-4" />
								</Button>
							</div>
						{:else if isPrep}
							<Button
								class="w-full bg-emerald-600 hover:bg-emerald-700 text-white font-bold rounded-xl h-10 text-xs gap-2 shadow-sm cursor-pointer"
								onclick={() =>
									updateOrderStatus(
										ord.id,
										'READY_FOR_PICKUP',
										i18n.isBangla
											? `অর্ডার #${ord.order_number} পিকআপের জন্য প্রস্তুত!`
											: `Order #${ord.order_number} ready for pickup!`
									)}
								disabled={updatingOrderId === ord.id}
							>
								<CheckCircle2 class="w-4 h-4" />
								{updatingOrderId === ord.id ? t('loading') : t('cooking_complete_ready')}
							</Button>
						{:else if isReady}
							<div class="p-2.5 rounded-xl bg-emerald-50 border border-emerald-200 text-center">
								<p class="text-xs font-bold text-emerald-800 flex items-center justify-center gap-1.5">
									<Bike class="w-4 h-4 text-emerald-600" />
									{hasRider
										? i18n.isBangla
											? 'রাইডার পিকআপ করতে আসছে'
											: 'Rider en route for pickup'
										: t('waiting_for_rider')}
								</p>
								{#if ord.handover_pin}
									<p class="text-[11px] text-slate-600 mt-0.5">
										{t('handover_with_pin', { pin: formatNumber(ord.handover_pin) })}
									</p>
								{/if}
							</div>
						{/if}

						{#if !hasRider && (isPrep || isReady)}
							<Button
								variant="outline"
								size="sm"
								class="w-full rounded-xl border-[#5B4DFF]/30 text-[#5B4DFF] hover:bg-[#5B4DFF]/5 h-9 text-xs font-bold gap-1.5 cursor-pointer"
								disabled={dispatchingOrderId === ord.id}
								onclick={() => dispatchRider(ord)}
							>
								<Bike class="w-3.5 h-3.5" />
								{dispatchingOrderId === ord.id
									? i18n.isBangla
										? 'রাইডার খোঁজা হচ্ছে...'
										: 'Finding rider...'
									: i18n.isBangla
										? 'নিকটস্থ রাইডার ডাকুন'
										: 'Dispatch Nearby Rider'}
							</Button>
						{/if}
					</div>
				</div>
			{/each}
		</div>
	{/if}

	<!-- 5. MENU QUICK AVAILABILITY TOGGLE -->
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
					<div class="text-sm font-black text-slate-900 flex items-center gap-2">
						<span>{t('menu_item_availability')}</span>
						{#if unavailableCount > 0}
							<Badge class="bg-rose-50 text-rose-700 border border-rose-200 text-[10px]">
								{i18n.isBangla
									? `${formatNumber(unavailableCount)}টি বন্ধ`
									: `${unavailableCount} off`}
							</Badge>
						{/if}
					</div>
					<div class="text-[11px] text-slate-500">
						{t('items_toggle_subtitle', { count: formatNumber(allMenuItems.length) })}
					</div>
				</div>
			</div>
			<ArrowRight class="w-4 h-4 text-slate-400 transition-transform {showMenuSection ? 'rotate-90' : ''}" />
		</button>

		{#if showMenuSection}
			<div class="border-t border-slate-100 p-5 space-y-5">
				{#if menuLoading}
					<p class="text-xs text-slate-500 text-center py-4">{t('loading')}</p>
				{:else if menuCategories.length === 0}
					<p class="text-xs text-slate-500 text-center py-4">
						{i18n.isBangla ? 'এখনো কোনো মেনু আইটেম যোগ করা হয়নি' : 'No menu items added yet'}
					</p>
				{:else}
					{#each menuCategories as cat}
						<div class="space-y-2">
							<h3 class="text-xs font-bold text-slate-500 uppercase tracking-wider border-b border-slate-100 pb-1.5">
								{cat.category_name}
							</h3>
							<div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
								{#each cat.items as item}
									<div
										class="flex items-center justify-between p-3 rounded-xl border {item.is_available
											? 'border-slate-200/80 bg-white'
											: 'border-slate-200/50 bg-slate-50'} transition-all"
									>
										<div class="flex items-center gap-2.5 min-w-0">
											<div
												class="w-2 h-2 rounded-full shrink-0 {item.is_available
													? 'bg-emerald-500'
													: 'bg-slate-300'}"
											></div>
											<div class="min-w-0">
												<p
													class="text-xs font-bold truncate {item.is_available
														? 'text-slate-800'
														: 'text-slate-400 line-through'}"
												>
													{item.name}
												</p>
												<p class="text-[11px] text-slate-400 font-mono">
													{formatPrice(item.price_taka)}
												</p>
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
