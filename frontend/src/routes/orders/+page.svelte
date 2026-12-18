<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { normalizeStatus } from '$lib/utils';
	import { auth } from '$lib/stores/auth.svelte';
	import { cart, type CartAddon, type CartItemModifier } from '$lib/stores/cart.svelte';
	import { isFoodVertical } from '$lib/utils/food-vertical';
	import { country } from '$lib/stores/country.svelte';
	import { getCountryPlaceholders } from '$lib/utils/country-placeholders';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
	import { removeCurrentPushToken } from '$lib/utils/push-notifications';
	import { Card } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import {
		ShoppingBag,
		ArrowRight,
		Clock,
		MapPin,
		RotateCw,
		ArrowLeft,
		AlertCircle,
		User,
		Lock,
		Phone,
		Search,
		LogOut,
		PackageCheck,
		Sparkles,
		CheckCircle2,
		Truck,
		ShieldCheck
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
		addons?: OrderItemAddon[];
	}

	interface Order {
		id: string;
		order_number: string;
		status: string;
		items_total: number;
		grand_total: number;
		payment_method: string;
		payment_status: string;
		delivery_address: string;
		created_at: string;
		items?: OrderItem[];
	}

	interface ConciergeOrder {
		id: string;
		order_code: string;
		title: string;
		brand?: string;
		image_url?: string;
		quantity: number;
		total_price_minor: number;
		advance_required_minor: number;
		advance_paid_minor: number;
		balance_on_delivery_minor: number;
		currency: string;
		payment_method: string;
		delivery_address: string;
		status: string;
		rider_name?: string;
		rider_phone?: string;
		created_at: string;
		updated_at: string;
		delivered_at?: string | null;
	}

	let orders = $state<Order[]>([]);
	let conciergeOrders = $state<ConciergeOrder[]>([]);
	let loading = $state(false);
	let error = $state<string | null>(null);

	type StatusTab = 'ALL' | 'ACTIVE' | 'DELIVERED' | 'CANCELLED' | 'SOURCING';
	let selectedTab = $state<StatusTab>('ALL');

	const CONCIERGE_STEPS = [
		{ key: 'quoted', label: 'Quoted' },
		{ key: 'advance_paid', label: 'Advance Paid' },
		{ key: 'purchased_from_source', label: 'Purchased' },
		{ key: 'arrived_at_hub', label: 'At KAZI Hub' },
		{ key: 'out_for_delivery', label: 'Out for Delivery' },
		{ key: 'delivered', label: 'Delivered' }
	] as const;

	function conciergeStepIndex(status: string): number {
		const idx = CONCIERGE_STEPS.findIndex((s) => s.key === status);
		return idx >= 0 ? idx : 0;
	}

	function conciergeStatusMeta(status: string): { label: string; cls: string } {
		switch (status) {
			case 'quoted':
				return { label: 'Quoted (Advance Pending)', cls: 'bg-amber-100 dark:bg-amber-900/30 text-amber-800 dark:text-amber-300 border-amber-200 dark:border-amber-800' };
			case 'advance_paid':
				return { label: 'Advance Paid', cls: 'bg-sky-100 dark:bg-sky-900/30 text-sky-800 dark:text-sky-300 border-sky-200 dark:border-sky-800' };
			case 'purchased_from_source':
				return { label: 'Purchased by KAZI', cls: 'bg-indigo-100 dark:bg-indigo-900/30 text-indigo-800 dark:text-indigo-300 border-indigo-200 dark:border-indigo-800' };
			case 'arrived_at_hub':
				return { label: 'Arrived at KAZI Hub', cls: 'bg-purple-100 dark:bg-purple-900/30 text-purple-800 dark:text-purple-300 border-purple-200 dark:border-purple-800' };
			case 'out_for_delivery':
				return { label: 'Out for Delivery', cls: 'bg-emerald-100 dark:bg-emerald-900/30 text-emerald-800 dark:text-emerald-300 border-emerald-200 dark:border-emerald-800' };
			case 'delivered':
				return { label: 'Delivered', cls: 'bg-green-100 dark:bg-green-900/30 text-green-800 dark:text-green-300 border-green-200 dark:border-green-800' };
			case 'cancelled':
				return { label: 'Cancelled', cls: 'bg-rose-100 dark:bg-rose-900/30 text-rose-800 dark:text-rose-300 border-rose-200 dark:border-rose-800' };
			case 'refunded':
				return { label: 'Refunded', cls: 'bg-slate-100 dark:bg-slate-800 text-slate-700 dark:text-slate-300 border-slate-200 dark:border-slate-700' };
			default:
				return { label: status, cls: 'bg-slate-100 dark:bg-slate-800 text-slate-700 dark:text-slate-300 border-slate-200 dark:border-slate-700' };
		}
	}

	function formatConciergeMoney(minor: number, currency: string): string {
		const major = (Number(minor || 0) / 100).toLocaleString(undefined, {
			minimumFractionDigits: 0,
			maximumFractionDigits: 2
		});
		const c = (currency || 'BDT').toUpperCase();
		if (c === 'BDT') return `৳${major}`;
		if (c === 'GBP') return `£${major}`;
		if (c === 'USD') return `$${major}`;
		return `${c} ${major}`;
	}

	let guestOrderInput = $state('');
	let loginPhone = $state('');
	let loginPassword = $state('');
	let isLoggingIn = $state(false);
	let reorderingId = $state<string | null>(null);

	async function handleReorder(ord: Order) {
		reorderingId = ord.id;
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
			}>(`/orders/${ord.id}/reorder`, {});
			if (res.success && res.data && res.data.items && res.data.items.length > 0) {
				cart.clear();
				const restId = res.data.restaurant_id;
				const restName = res.data.merchant_name || (t('restaurant'));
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
						normalizedModifiers,
						undefined,
						undefined,
						undefined,
						isFoodVertical((ord as any).business_type || (ord as any).merchant_business_type || (ord as any).vertical)
					);
				}
				toast.success(t('all_items_from_your_previous_order_added_to_cart'));
				goto('/cart');
			} else {
				toast.error(t('could_not_add_items_from_this_order_to_cart'));
			}
		} catch {
			toast.error(t('failed_to_reorder'));
		} finally {
			reorderingId = null;
		}
	}

	function getStatusBadge(status: string) {
		const bn = i18n.isBangla;
		switch (status) {
			case 'PLACED':
				return { label: t('order_placed'), class: 'bg-amber-100 dark:bg-amber-900/30 text-amber-800 dark:text-amber-300 border-amber-200 dark:border-amber-800' };
			case 'ACCEPTED_BY_RESTAURANT':
				return { label: t('accepted'), class: 'bg-blue-100 dark:bg-blue-900/30 text-blue-800 dark:text-blue-300 border-blue-200 dark:border-blue-800' };
			case 'PREPARING':
				return { label: t('status_preparing'), class: 'bg-purple-100 dark:bg-purple-900/30 text-purple-800 dark:text-purple-300 border-purple-200 dark:border-purple-800 animate-pulse' };
			case 'READY_FOR_PICKUP':
				return { label: t('status_ready'), class: 'bg-indigo-100 dark:bg-indigo-900/30 text-indigo-800 dark:text-indigo-300 border-indigo-200 dark:border-indigo-800' };
			case 'RIDER_ASSIGNED':
				return { label: t('status_rider_assigned'), class: 'bg-cyan-100 dark:bg-cyan-900/30 text-cyan-800 dark:text-cyan-300 border-cyan-200 dark:border-cyan-800' };
			case 'PICKED_UP':
				return { label: t('on_the_way_26'), class: 'bg-emerald-100 dark:bg-emerald-900/30 text-emerald-800 dark:text-emerald-300 border-emerald-200 dark:border-emerald-800' };
			case 'DELIVERED':
				return { label: t('status_delivered'), class: 'bg-green-100 dark:bg-green-900/30 text-green-800 dark:text-green-300 border-green-200 dark:border-green-800' };
			case 'CANCELLED':
				return { label: t('status_cancelled'), class: 'bg-rose-100 dark:bg-rose-900/30 text-rose-800 dark:text-rose-300 border-rose-200 dark:border-rose-800' };
			default:
				return { label: status, class: 'bg-slate-100 dark:bg-slate-800 text-slate-800 border-slate-200 dark:border-slate-700' };
		}
	}

	async function fetchConciergeOrders() {
		if (!auth.isLoggedIn) {
			conciergeOrders = [];
			return;
		}
		try {
			const res = await api.get<{ items?: ConciergeOrder[] }>('/sourcing/orders/my');
			if (res.success && res.data && Array.isArray(res.data.items)) {
				conciergeOrders = res.data.items;
			}
		} catch {
			// non-fatal
		}
	}

	async function fetchOrders(showToast = false) {
		if (!auth.isLoggedIn) {
			loading = false;
			return;
		}

		loading = true;
		error = null;
		try {
			const [res] = await Promise.all([
				api.get<Order[]>('/orders/customer'),
				fetchConciergeOrders()
			]);
			if (res.success && Array.isArray(res.data)) {
				orders = res.data.map((o) => ({ ...o, status: normalizeStatus(o.status) }));
				if (showToast) {
					toast.success(t('orders_refreshed'));
				}
			} else {
				if (res.error?.toLowerCase().includes('unauthorized') || res.message?.toLowerCase().includes('authorization')) {
					auth.logout();
				} else {
					error = res.error || res.message || (t('failed_to_load_order_history'));
				}
			}
		} catch {
			error = t('server_connection_error');
		} finally {
			loading = false;
		}
	}

	async function handleLogin() {
		if (!loginPhone.trim() || !loginPassword.trim()) {
			toast.error(t('please_enter_your_phone_number_and_password'));
			return;
		}

		isLoggingIn = true;
		try {
			const res = await auth.login(loginPhone.trim(), loginPassword.trim());
			if (res.success) {
				toast.success(t('signed_in_successfully'));
				await fetchOrders();
			} else {
				toast.error(res.error || (t('sign_in_failed')));
			}
		} catch (err: any) {
			toast.error(err.message || (t('sign_in_server_error')));
		} finally {
			isLoggingIn = false;
		}
	}

	function handleLogout() {
		removeCurrentPushToken().catch(() => {});
		auth.logout();
		orders = [];
		conciergeOrders = [];
		toast.info(t('signed_out_successfully'));
	}

	function handleTrackGuestOrder(e: SubmitEvent) {
		e.preventDefault();
		const trimmed = guestOrderInput.trim().replace(/^#/, '');
		if (!trimmed) {
			toast.error(t('please_enter_an_order_number_or_id'));
			return;
		}
		goto(`/orders/track/${encodeURIComponent(trimmed)}`);
	}

	const activeStatuses = ['PLACED', 'ACCEPTED_BY_RESTAURANT', 'PREPARING', 'READY_FOR_PICKUP', 'RIDER_ASSIGNED', 'PICKED_UP'];

	const filteredOrders = $derived.by(() => {
		if (selectedTab === 'ACTIVE') return orders.filter((o) => activeStatuses.includes(o.status));
		if (selectedTab === 'DELIVERED') return orders.filter((o) => o.status === 'DELIVERED');
		if (selectedTab === 'CANCELLED') return orders.filter((o) => o.status === 'CANCELLED');
		return orders;
	});

	const activeCount = $derived(orders.filter((o) => activeStatuses.includes(o.status)).length);
	const deliveredCount = $derived(orders.filter((o) => o.status === 'DELIVERED').length);
	const cancelledCount = $derived(orders.filter((o) => o.status === 'CANCELLED').length);

	onMount(() => {
		if (typeof window !== 'undefined') {
			const tabParam = new URLSearchParams(window.location.search).get('tab');
			if (tabParam === 'sourcing') {
				selectedTab = 'SOURCING';
			}
		}
		if (auth.isLoggedIn) {
			fetchOrders();
		} else {
			loading = false;
		}
	});
</script>

<svelte:head>
	<title>{t('my_orders')} | KAZI SuperApp</title>
</svelte:head>

<div class="min-h-screen bg-[#04110D] dark:bg-slate-950 py-8 pb-28 px-4 sm:px-6 lg:px-8">
	<div class="max-w-4xl mx-auto space-y-6">
		<!-- Header -->
		<div class="flex items-center justify-between">
			<div class="flex items-center gap-3">
				<a href="/">
					<Button variant="outline" size="icon" class="rounded-xl border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-300 hover:text-slate-900 dark:text-white h-10 w-10">
						<ArrowLeft class="w-4 h-4" />
					</Button>
				</a>
				<div>
					<h1 class="text-xl sm:text-2xl font-black text-slate-900 dark:text-white tracking-tight flex items-center gap-2">
						<ShoppingBag class="w-6 h-6 text-[#00EB79]" />
						<span>{t('my_orders')}</span>
					</h1>
					<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
						{t('view_your_active_and_past_orders_with_live_trackin')}
					</p>
				</div>
			</div>

			{#if auth.isLoggedIn}
				<div class="flex items-center gap-2">
					<Button
						variant="outline"
						size="sm"
						class="rounded-xl border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-300 hover:bg-slate-50 dark:bg-slate-800 h-9 gap-1.5"
						onclick={() => fetchOrders(true)}
						disabled={loading}
					>
						<RotateCw class="w-3.5 h-3.5 {loading ? 'animate-spin text-[#00EB79]' : ''}" />
						<span class="text-xs hidden sm:inline">{t('refresh')}</span>
					</Button>
					<a href="/dine-in">
						<Button variant="outline" size="sm" class="rounded-xl h-9 text-xs font-bold cursor-pointer">
							{t('ui_dine_in_returns')}
						</Button>
					</a>
					<Button
						variant="outline"
						size="sm"
						class="rounded-xl border-rose-200 text-rose-600 hover:bg-rose-50 h-9 gap-1.5"
						onclick={handleLogout}
					>
						<LogOut class="w-3.5 h-3.5" />
						<span class="text-xs hidden sm:inline">{t('sign_out')}</span>
					</Button>
				</div>
			{/if}
		</div>

		{#if loading}
			<Card class="rounded-2xl border-slate-200/80 shadow-sm p-12 text-center bg-white dark:bg-slate-900">
				<div class="flex flex-col items-center justify-center space-y-3">
					<div class="w-10 h-10 border-4 border-[#00EB79] border-t-transparent rounded-full animate-spin"></div>
					<p class="text-sm font-semibold text-slate-700 dark:text-slate-300">
						{t('loading_orders')}
					</p>
				</div>
			</Card>
		{:else if !auth.isLoggedIn}
			<div class="grid grid-cols-1 md:grid-cols-12 gap-6">
				<div class="md:col-span-7 bg-white dark:bg-slate-900 rounded-3xl p-6 sm:p-8 border border-slate-200/80 shadow-xs space-y-5">
					<div class="flex items-center gap-3">
						<div class="w-12 h-12 rounded-2xl bg-violet-50 text-[#00EB79] flex items-center justify-center border border-violet-100 shadow-2xs shrink-0">
							<User class="w-6 h-6" />
						</div>
						<div>
							<h2 class="text-lg font-black text-slate-900 dark:text-white tracking-tight">
								{t('sign_in_to_view_your_orders')}
							</h2>
							<p class="text-xs text-slate-500 dark:text-slate-400">
								{t('enter_your_phone_number_and_password_to_access_ord')}
							</p>
						</div>
					</div>

					<form onsubmit={(e) => { e.preventDefault(); handleLogin(); }} class="space-y-4 pt-2">
						<div>
							<label for="order-phone" class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">
								{t('phone')}
							</label>
							<div class="relative">
								<Phone class="w-4 h-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" />
								<input
									id="order-phone"
									type="text"
									bind:value={loginPhone}
									placeholder={getCountryPlaceholders(country.code, country.current).phone}
									class="w-full pl-9 pr-3 py-2.5 bg-slate-50 dark:bg-slate-800 border border-slate-200/80 rounded-xl text-xs sm:text-sm text-slate-800 dark:text-white focus:outline-none focus:ring-1 focus:ring-[#00EB79]"
								/>
							</div>
						</div>

						<div>
							<label for="order-pass" class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">
								{t('password')}
							</label>
							<div class="relative">
								<Lock class="w-4 h-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" />
								<input
									id="order-pass"
									type="password"
									bind:value={loginPassword}
									placeholder={t('enter_password')}
									class="w-full pl-9 pr-3 py-2.5 bg-slate-50 dark:bg-slate-800 border border-slate-200/80 rounded-xl text-xs sm:text-sm text-slate-800 dark:text-white focus:outline-none focus:ring-1 focus:ring-[#00EB79]"
								/>
							</div>
						</div>

						<Button
							type="submit"
							disabled={isLoggingIn}
							class="w-full bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] rounded-xl h-11 text-xs sm:text-sm font-bold shadow-md shadow-[#00EB79]/25 gap-2"
						>
							{#if isLoggingIn}
								<RotateCw class="w-4 h-4 animate-spin" />
								<span>{t('signing_in')}</span>
							{:else}
								<span>{t('sign_in_view_orders')}</span>
								<ArrowRight class="w-4 h-4" />
							{/if}
						</Button>
					</form>
				</div>

				<div class="md:col-span-5 bg-gradient-to-br from-slate-900 to-indigo-950 text-white rounded-3xl p-6 sm:p-7 shadow-md flex flex-col justify-between space-y-6">
					<div class="space-y-3">
						<div class="w-10 h-10 rounded-xl bg-white/10 backdrop-blur-md flex items-center justify-center border border-white/10">
							<Search class="w-5 h-5 text-indigo-300" />
						</div>
						<div>
							<h3 class="text-base font-black tracking-tight">
								{t('track_order_without_signing_in')}
							</h3>
							<p class="text-xs text-slate-300 mt-1">
								{t('enter_your_order_number_from_sms_or_notifications')}
							</p>
						</div>
					</div>

					<form onsubmit={handleTrackGuestOrder} class="space-y-3">
						<div>
							<label for="guest-order-no" class="block text-[11px] font-semibold text-slate-300 mb-1">
								{t('order_number_or_id')}
							</label>
							<input
								id="guest-order-no"
								type="text"
								bind:value={guestOrderInput}
								placeholder={t('eg_ord20261115001')}
								class="w-full px-3.5 py-2.5 bg-white/10 border border-white/20 rounded-xl text-xs text-white placeholder-slate-400 focus:outline-none focus:ring-1 focus:ring-violet-400"
							/>
						</div>

						<Button
							type="submit"
							class="w-full bg-white dark:bg-slate-900 hover:bg-slate-100 dark:bg-slate-800 text-slate-900 dark:text-white rounded-xl h-10 text-xs font-bold gap-1.5 shadow-sm"
						>
							<span>{t('track_order')}</span>
							<ArrowRight class="w-3.5 h-3.5" />
						</Button>
					</form>

					<div class="text-[11px] text-slate-400 flex items-center gap-1.5 pt-2 border-t border-white/10">
						<PackageCheck class="w-4 h-4 text-emerald-400 shrink-0" />
						<span>{t('track_live_rider_gps_location_delivery_otp')}</span>
					</div>
				</div>
			</div>
		{:else if error}
			<Card class="rounded-2xl border-rose-200 shadow-sm p-8 text-center bg-rose-50/50">
				<div class="flex flex-col items-center justify-center space-y-3">
					<AlertCircle class="w-10 h-10 text-rose-500" />
					<p class="text-base font-bold text-rose-800">{error}</p>
					<Button
						onclick={() => fetchOrders()}
						class="bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] rounded-xl text-xs h-9 gap-1.5"
					>
						<RotateCw class="w-3.5 h-3.5" />
						<span>{t('try_again_95')}</span>
					</Button>
				</div>
			</Card>
		{:else}
			<div class="bg-white dark:bg-slate-900 rounded-2xl p-4 sm:p-5 border border-slate-200/80 shadow-xs flex flex-wrap items-center justify-between gap-4">
				<div class="flex items-center gap-3">
					<div class="w-11 h-11 rounded-xl bg-gradient-to-br from-[#072B1F] to-[#0B3D2C] border border-[#00EB79]/20 text-white font-black text-lg flex items-center justify-center shadow-xs">
						<span>{auth.user?.full_name?.charAt(0) || 'A'}</span>
					</div>
					<div>
						<div class="flex items-center gap-2">
							<span class="text-sm font-bold text-slate-900 dark:text-white">{auth.user?.full_name || 'Asif Ahmed'}</span>
							<Badge class="bg-emerald-100 text-emerald-800 border-emerald-200 text-[10px] px-1.5 py-0">
								{t('verified_customer')}
							</Badge>
						</div>
						<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5 flex items-center gap-1">
							<Phone class="w-3 h-3 text-slate-400" />
							<span>{auth.user?.phone || '—'}</span>
						</p>
					</div>
				</div>

				<div class="flex items-center gap-3">
					<div class="text-right">
						<span class="text-[11px] text-slate-400">{t('ord_detail_total_orders')}</span>
						<p class="text-sm font-black text-[#00EB79]">
							{t('ui_orders', { p0: orders.length })}
						</p>
					</div>
				</div>
			</div>

			<div class="flex items-center gap-2 overflow-x-auto pb-1 pr-14 sm:pr-0 text-xs font-semibold">
				<button
					type="button"
					onclick={() => (selectedTab = 'ALL')}
					class="px-4 py-2 rounded-xl transition-all cursor-pointer shrink-0 {selectedTab === 'ALL' ? 'bg-[#00EB79] text-[#04110D] shadow-xs font-bold' : 'bg-white dark:bg-slate-900 border border-slate-200/80 text-slate-600 dark:text-slate-400 hover:bg-slate-50 dark:bg-slate-800'}"
				>
					{t('ui_all_orders_2', { p0: orders.length })}
				</button>
				<button
					type="button"
					onclick={() => (selectedTab = 'ACTIVE')}
					class="px-4 py-2 rounded-xl transition-all cursor-pointer shrink-0 {selectedTab === 'ACTIVE' ? 'bg-[#00EB79] text-[#04110D] shadow-xs font-bold' : 'bg-white dark:bg-slate-900 border border-slate-200/80 text-slate-600 dark:text-slate-400 hover:bg-slate-50 dark:bg-slate-800'}"
				>
					{t('ui_active_3', { p0: activeCount })}
				</button>
				<button
					type="button"
					onclick={() => (selectedTab = 'DELIVERED')}
					class="px-4 py-2 rounded-xl transition-all cursor-pointer shrink-0 {selectedTab === 'DELIVERED' ? 'bg-[#00EB79] text-[#04110D] shadow-xs font-bold' : 'bg-white dark:bg-slate-900 border border-slate-200/80 text-slate-600 dark:text-slate-400 hover:bg-slate-50 dark:bg-slate-800'}"
				>
					{t('ui_delivered', { p0: deliveredCount })}
				</button>
				<button
					type="button"
					onclick={() => (selectedTab = 'CANCELLED')}
					class="px-4 py-2 rounded-xl transition-all cursor-pointer shrink-0 {selectedTab === 'CANCELLED' ? 'bg-[#00EB79] text-[#04110D] shadow-xs font-bold' : 'bg-white dark:bg-slate-900 border border-slate-200/80 text-slate-600 dark:text-slate-400 hover:bg-slate-50 dark:bg-slate-800'}"
				>
					{t('ui_cancelled_2', { p0: cancelledCount })}
				</button>
				<button
					type="button"
					onclick={() => (selectedTab = 'SOURCING')}
					class="px-4 py-2 rounded-xl transition-all cursor-pointer shrink-0 inline-flex items-center gap-1.5 {selectedTab === 'SOURCING' ? 'bg-[#00EB79] text-[#04110D] shadow-xs font-bold' : 'bg-white dark:bg-slate-900 border border-slate-200/80 dark:border-slate-700 text-slate-600 dark:text-slate-400 hover:bg-slate-50 dark:hover:bg-slate-800'}"
				>
					<Sparkles class="w-3.5 h-3.5" />
					<span>Concierge Sourcing ({conciergeOrders.length})</span>
				</button>
			</div>

			{#if selectedTab === 'SOURCING'}
				{#if conciergeOrders.length === 0}
					<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 shadow-sm p-10 text-center bg-white dark:bg-slate-900">
						<div class="flex flex-col items-center justify-center space-y-3">
							<Sparkles class="w-11 h-11 text-emerald-500/70" />
							<p class="text-base font-bold text-slate-800 dark:text-white">No Concierge Sourcing orders yet</p>
							<p class="text-xs text-slate-500 dark:text-slate-400 max-w-sm">
								Search for any product on KAZI — if it isn't in local stores yet, our Concierge team sources, inspects, and delivers it to your door.
							</p>
							<a href="/search">
								<Button class="bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] rounded-xl text-xs h-9 mt-2 font-bold">
									Search Products
								</Button>
							</a>
						</div>
					</Card>
				{:else}
					<div class="space-y-4">
						{#each conciergeOrders as co (co.id)}
							{@const meta = conciergeStatusMeta(co.status)}
							{@const isTerminalBad = co.status === 'cancelled' || co.status === 'refunded'}
							{@const stepIdx = conciergeStepIndex(co.status)}
							<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 shadow-sm bg-white dark:bg-slate-900 overflow-hidden">
								<div class="p-4 sm:p-6 space-y-4">
									<div class="flex flex-wrap items-start justify-between gap-3 pb-3.5 border-b border-slate-100 dark:border-slate-800">
										<div class="flex items-start gap-3 min-w-0">
											{#if co.image_url}
												<img
													src={co.image_url}
													alt={co.title}
													class="w-14 h-14 rounded-xl object-cover border border-slate-200 dark:border-slate-700 shrink-0"
												/>
											{:else}
												<div class="w-14 h-14 rounded-xl bg-emerald-50 dark:bg-emerald-900/30 border border-emerald-200 dark:border-emerald-800 flex items-center justify-center shrink-0">
													<Sparkles class="w-6 h-6 text-emerald-600 dark:text-emerald-400" />
												</div>
											{/if}
											<div class="min-w-0">
												<div class="flex flex-wrap items-center gap-2">
													<span class="text-xs font-black font-mono text-slate-900 dark:text-white">#{co.order_code}</span>
													<Badge class="{meta.cls} text-[10px] px-2 py-0.5 font-bold">{meta.label}</Badge>
													<Badge class="bg-emerald-50 dark:bg-emerald-950/50 text-emerald-700 dark:text-emerald-300 border-emerald-200 dark:border-emerald-800 text-[10px] px-2 py-0.5 font-semibold inline-flex items-center gap-1">
														<ShieldCheck class="w-3 h-3" />
														Verified Sourcing
													</Badge>
												</div>
												<h3 class="text-sm font-bold text-slate-900 dark:text-white mt-1 line-clamp-2">
													{co.title || 'Concierge Sourced Item'}
												</h3>
												<p class="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5 flex flex-wrap items-center gap-2">
													{#if co.brand}
														<span class="font-medium text-slate-700 dark:text-slate-300">{co.brand}</span>
														<span>•</span>
													{/if}
													<span>Qty: {co.quantity}</span>
													<span>•</span>
													<span class="inline-flex items-center gap-1">
														<Clock class="w-3 h-3" />
														{new Date(co.created_at).toLocaleString(i18n.isBangla ? 'bn-BD' : 'en-US')}
													</span>
												</p>
											</div>
										</div>

										<div class="text-left sm:text-right shrink-0">
											<div class="text-base font-black text-slate-900 dark:text-white">
												{formatConciergeMoney(co.total_price_minor, co.currency)}
											</div>
											<div class="text-[11px] text-emerald-600 dark:text-emerald-400 font-semibold">
												Advance paid: {formatConciergeMoney(co.advance_paid_minor, co.currency)}
											</div>
											<div class="text-[11px] text-slate-500 dark:text-slate-400">
												Balance on delivery: {formatConciergeMoney(co.balance_on_delivery_minor, co.currency)}
											</div>
										</div>
									</div>

									<!-- 6-Step Visual Status Timeline -->
									{#if isTerminalBad}
										<div class="rounded-xl bg-rose-50 dark:bg-rose-950/30 border border-rose-200 dark:border-rose-800/60 px-3.5 py-2.5 text-xs text-rose-700 dark:text-rose-300 flex items-center gap-2">
											<AlertCircle class="w-4 h-4 shrink-0" />
											<span>
												{co.status === 'refunded'
													? 'This concierge order was refunded to your KAZI Wallet.'
													: 'This concierge order has been cancelled.'}
											</span>
										</div>
									{:else}
										<div class="grid grid-cols-2 sm:grid-cols-6 gap-2 pt-1">
											{#each CONCIERGE_STEPS as step, idx (step.key)}
												{@const reached = idx <= stepIdx}
												{@const current = idx === stepIdx}
												<div class="flex items-center sm:flex-col sm:items-center gap-2 sm:gap-1.5 text-left sm:text-center">
													<div
														class="w-6 h-6 rounded-full flex items-center justify-center text-[10px] font-bold shrink-0 transition-colors {reached
															? 'bg-[#00EB79] text-[#04110D]'
															: 'bg-slate-100 dark:bg-slate-800 text-slate-400 dark:text-slate-500'} {current ? 'ring-4 ring-[#00EB79]/25' : ''}"
													>
														{#if reached}
															<CheckCircle2 class="w-3.5 h-3.5" />
														{:else}
															{idx + 1}
														{/if}
													</div>
													<span class="text-[10px] leading-tight {reached ? 'font-bold text-slate-900 dark:text-white' : 'text-slate-400 dark:text-slate-500'}">
														{step.label}
													</span>
												</div>
											{/each}
										</div>
									{/if}

									<!-- Delivery & Rider Footer -->
									<div class="flex flex-wrap items-center justify-between gap-2 pt-3 border-t border-slate-100 dark:border-slate-800 text-xs text-slate-500 dark:text-slate-400">
										<div class="flex items-center gap-1.5 min-w-0">
											<MapPin class="w-3.5 h-3.5 text-emerald-500 shrink-0" />
											<span class="truncate">{co.delivery_address}</span>
										</div>
										{#if co.rider_name}
											<div class="inline-flex items-center gap-1.5 text-emerald-700 dark:text-emerald-300 font-semibold bg-emerald-50 dark:bg-emerald-950/40 px-2.5 py-1 rounded-lg">
												<Truck class="w-3.5 h-3.5 shrink-0" />
												<span>Rider: {co.rider_name}{co.rider_phone ? ` (${co.rider_phone})` : ''}</span>
											</div>
										{/if}
									</div>
								</div>
							</Card>
						{/each}
					</div>
				{/if}
			{:else if filteredOrders.length === 0}
				<Card class="rounded-2xl border-slate-200/80 shadow-sm p-12 text-center bg-white dark:bg-slate-900">
					<div class="flex flex-col items-center justify-center space-y-3">
						<ShoppingBag class="w-12 h-12 text-slate-300" />
						<p class="text-base font-bold text-slate-800 dark:text-white">
							{selectedTab === 'ALL'
								? (t('no_orders_yet'))
								: (t('no_orders_found_in_this_category'))}
						</p>
						<p class="text-xs text-slate-500 dark:text-slate-400 max-w-sm">
							{t('order_delicious_food_from_your_favorite_restaurant')}
						</p>
						<a href="/">
							<Button class="bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] rounded-xl text-xs h-9 mt-2">
								{t('browse_menu')}
							</Button>
						</a>
					</div>
				</Card>
			{:else}
				<div class="space-y-4">
					{#each filteredOrders as ord}
						<Card class="rounded-2xl border-slate-200/80 shadow-sm bg-white dark:bg-slate-900 overflow-hidden hover:border-violet-300 transition-all">
							<div class="p-5 sm:p-6">
								<div class="flex flex-wrap items-center justify-between gap-3 pb-4 border-b border-slate-100 dark:border-slate-800">
									<div>
										<div class="flex items-center gap-2">
											<span class="text-sm font-black text-slate-900 dark:text-white font-mono">#{ord.order_number}</span>
											<Badge class="{getStatusBadge(ord.status).class} text-[10px] px-2 py-0.5 font-bold">
												{getStatusBadge(ord.status).label}
											</Badge>
										</div>
										<p class="text-xs text-slate-400 mt-1 flex items-center gap-1">
											<Clock class="w-3 h-3" />
											<span>{new Date(ord.created_at).toLocaleString(i18n.isBangla ? 'bn-BD' : 'en-US')}</span>
										</p>
									</div>

									<div class="flex items-center gap-3">
										<div class="text-right">
											<span class="text-xs text-slate-400">{t('total')}</span>
											<p class="text-base font-black text-[#00EB79] font-mono">{i18n.formatPrice(ord.grand_total)}</p>
										</div>

										<Button
											variant="outline"
											size="sm"
											disabled={reorderingId === ord.id}
											onclick={() => handleReorder(ord)}
											class="rounded-xl text-xs h-9 border-violet-200 text-[#00EB79] hover:bg-violet-50 font-bold cursor-pointer"
										>
											<RotateCw class="w-3.5 h-3.5 mr-1 {reorderingId === ord.id ? 'animate-spin' : ''}" />
											{t('reorder')}
										</Button>

										<a href="/orders/track/{ord.id}">
											<Button class="bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] rounded-xl text-xs h-9 gap-1.5 shadow-xs">
												<span>{t('track')}</span>
												<ArrowRight class="w-3.5 h-3.5" />
											</Button>
										</a>
									</div>
								</div>

								<div class="pt-4 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
									<div class="space-y-1">
										{#if ord.items && ord.items.length > 0}
											{#each ord.items.slice(0, 2) as itm}
												<p class="text-xs text-slate-700 dark:text-slate-300 flex items-center gap-1.5">
													<span class="w-1.5 h-1.5 rounded-full bg-violet-400"></span>
													<span class="font-medium">{itm.item_name}</span>
													<span class="text-slate-400">× {itm.quantity}</span>
												</p>
											{/each}
											{#if ord.items.length > 2}
												<p class="text-[11px] text-slate-400 italic">
													{t('ui_more_items', { p0: ord.items.length - 2 })}
												</p>
											{/if}
										{:else}
											<p class="text-xs text-slate-500 italic">{t('order_item_details')}</p>
										{/if}
									</div>

									<div class="text-xs text-slate-500 flex items-center gap-1">
										<MapPin class="w-3.5 h-3.5 text-[#00EB79] shrink-0" />
										<span class="truncate max-w-xs">{ord.delivery_address || country.current.name || 'Delivery address'}</span>
									</div>
								</div>
							</div>
						</Card>
					{/each}
				</div>
			{/if}
		{/if}
	</div>
</div>
