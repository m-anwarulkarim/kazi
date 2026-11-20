<script lang="ts">
	/**
	 * Merchant live dashboard. Built entirely on the shared building blocks in ./_lib and ./_components:
	 * one order store/poller (sequenced, visibility-aware, back-off), one set of order actions + dialogs,
	 * the shared merchant profile (fetched once by the layout) and `today-summary` for the money numbers.
	 */
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import { formatNumber } from '$lib/i18n/index.svelte.js';
	import {
		CookingPot,
		Clock,
		Bike,
		RotateCw,
		UtensilsCrossed,
		ShoppingBag,
		Store,
		ToggleLeft,
		ToggleRight,
		Power,
		Star,
		ArrowRight,
		Wallet,
		LayoutGrid,
		AlertTriangle,
		Zap,
		Flame,
		WifiOff
	} from 'lucide-svelte';
	import { MerchantOrderStore, OrderActions, TodaySummaryStore } from './_lib/orders.svelte';
	import { merchantStore } from './_lib/merchant.svelte';
	import { sound } from './_lib/sound.svelte';
	import { errorText, formatMoney, toNum, tr } from './_lib/format';
	import OrderCard from './_components/OrderCard.svelte';
	import OrderDialogs from './_components/OrderDialogs.svelte';
	import LiveIndicator from './_components/LiveIndicator.svelte';
	import OrderTypeChip from './_components/OrderTypeChip.svelte';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { getRiderEta } from '$lib/utils/rider-eta';

	interface MenuItem {
		id: string;
		name: string;
		price_bdt: number;
		is_available: boolean;
	}
	interface MenuCategory {
		category_id: string;
		category_name: string;
		items: MenuItem[];
	}

	const store = new MerchantOrderStore({ limit: 100, intervalMs: 8000 });
	const actions = new OrderActions(store);
	const today = new TodaySummaryStore(30000);
	const poller = store.poller;

	let restaurant = $derived(merchantStore.profile);
	let menuCategories = $state<MenuCategory[]>([]);
	let menuLoading = $state(false);
	let togglingOpen = $state(false);
	let togglingItemId = $state<string | null>(null);
	let activeTab = $state<'ALL' | 'PLACED' | 'COOKING' | 'READY'>('ALL');
	let showMenuSection = $state(false);

	const showMoney = $derived(merchantStore.canAccess('today_summary') && !today.forbidden);
	const canToggleOpen = $derived(restaurant?.status === 'active' || restaurant?.status === 'closed');

	const filtered = $derived.by(() => {
		if (activeTab === 'PLACED') return store.placed;
		if (activeTab === 'COOKING') return store.cooking;
		if (activeTab === 'READY') return store.ready;
		return store.actionable;
	});
	const allMenuItems = $derived(menuCategories.flatMap((c) => c.items));
	const unavailableCount = $derived(allMenuItems.filter((i) => !i.is_available).length);

	function selectTab(tab: 'PLACED' | 'COOKING' | 'READY') {
		activeTab = activeTab === tab ? 'ALL' : tab;
	}

	async function loadMenu() {
		if (!restaurant) return;
		menuLoading = true;
		try {
			// authenticated merchant endpoint: unavailable items stay visible so they can be re-enabled
			// eslint-disable-next-line @typescript-eslint/no-explicit-any
			const res = await api.get<any[]>('/restaurants/my/menu');
			if (res.success && Array.isArray(res.data)) {
				menuCategories = res.data.map((cat) => ({
					category_id: cat.id || cat.category_id,
					category_name:
						(i18n.isBangla ? cat.name_bn || cat.name : cat.name || cat.name_bn) || tr('Category', 'ক্যাটাগরি'),
					// eslint-disable-next-line @typescript-eslint/no-explicit-any
					items: (cat.products || cat.items || []).map((p: any) => ({
						id: p.id,
						name: (i18n.isBangla ? p.name_bn || p.name : p.name || p.name_bn) || 'Item',
						// products.price is stored in paisa
						price_bdt: toNum(p.price ?? p.base_price) / 100,
						is_available: p.is_available ?? true
					}))
				}));
			}
		} catch {
			/* menu quick-toggle is optional; the full menu page reports errors */
		} finally {
			menuLoading = false;
		}
	}

	async function toggleOpen() {
		if (!restaurant || togglingOpen || !canToggleOpen) return;
		togglingOpen = true;
		try {
			const next = restaurant.is_open ? 'closed' : 'active';
			await api.put(`/restaurants/${restaurant.id}/status`, { status: next });
			merchantStore.patch({ is_open: next === 'active', status: next });
			toast.success(
				next === 'active'
					? tr('Store opened — accepting orders', 'রেস্তোরাঁ খোলা হয়েছে — অর্ডার গ্রহণ চালু')
					: tr('Store closed — customers cannot order', 'রেস্তোরাঁ বন্ধ — গ্রাহক অর্ডার করতে পারবে না')
			);
		} catch (e) {
			toast.error(errorText(e, tr('Could not change store status', 'স্ট্যাটাস পরিবর্তন ব্যর্থ হয়েছে')));
		} finally {
			togglingOpen = false;
		}
	}

	async function toggleItem(item: MenuItem) {
		if (!restaurant || togglingItemId) return;
		togglingItemId = item.id;
		const next = !item.is_available;
		try {
			await api.put(`/restaurants/${restaurant.id}/products/${item.id}/availability`, { is_available: next });
			menuCategories = menuCategories.map((cat) => ({
				...cat,
				items: cat.items.map((i) => (i.id === item.id ? { ...i, is_available: next } : i))
			}));
			toast.success(
				tr(`"${item.name}" marked ${next ? 'available' : 'unavailable'}`, `"${item.name}" ${next ? 'চালু' : 'বন্ধ'} করা হয়েছে`)
			);
		} catch (e) {
			toast.error(errorText(e, tr('Failed to update item', 'আইটেম আপডেট ব্যর্থ হয়েছে')));
		} finally {
			togglingItemId = null;
		}
	}

	function refreshAll() {
		void store.refresh(true);
		if (showMoney) void today.refresh();
	}

	onMount(() => {
		const releaseSound = sound.retain();
		let disposed = false;
		void (async () => {
			const p = await merchantStore.ready();
			if (disposed || !p) return;
			store.start(p.id);
			if (merchantStore.canAccess('today_summary')) today.start();
			void loadMenu();
		})();
		return () => {
			disposed = true;
			store.stop();
			today.stop();
			releaseSound();
		};
	});
</script>

<div class="space-y-6">
	<!-- 1. STORE CARD + OPEN/CLOSE -->
	{#if restaurant}
		<div class="rounded-2xl border border-slate-200/80 bg-white shadow-xs overflow-hidden">
			{#if restaurant.cover_image_url}
				<div class="h-24 w-full bg-slate-100 overflow-hidden">
					<img src={restaurant.cover_image_url} alt="" class="w-full h-full object-cover" />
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
					<div class="pb-1 min-w-0">
						<h1 class="text-base font-black text-slate-900 leading-tight">
							{restaurant.name || tr('Merchant Store', 'মার্চেন্ট স্টোর')}
						</h1>
						<div class="flex items-center gap-2.5 mt-0.5 flex-wrap">
							{#if restaurant.rating_avg > 0}
								<span class="text-xs text-amber-600 font-bold flex items-center gap-0.5">
									<Star class="w-3 h-3 fill-amber-500 text-amber-500" />
									{formatNumber(restaurant.rating_avg.toFixed(1))}
								</span>
							{/if}
							{#if restaurant.total_orders > 0}
								<span class="text-[11px] text-slate-400">{formatNumber(restaurant.total_orders)}+ {tr('orders', 'অর্ডার')}</span>
							{/if}
							{#if restaurant.is_busy}
								<span class="text-[10px] font-bold text-amber-700 bg-amber-50 border border-amber-200 px-2 py-0.5 rounded-full inline-flex items-center gap-1">
									<Flame class="w-3 h-3" aria-hidden="true" />{tr('Rush mode: +15 min', 'রাশ মোড: +১৫ মিনিট')}
								</span>
							{/if}
							{#if restaurant.auto_accept_orders}
								<span class="text-[10px] font-bold text-emerald-700 bg-emerald-50 border border-emerald-200 px-2 py-0.5 rounded-full inline-flex items-center gap-1">
									<Zap class="w-3 h-3" aria-hidden="true" />{tr('Auto-accept on', 'অটো-অ্যাকসেপ্ট চালু')}
								</span>
							{/if}
						</div>
					</div>
				</div>

				<div class="flex items-center gap-3 sm:flex-shrink-0">
					<div class="text-right hidden sm:block">
						<div class="text-xs font-bold {restaurant.is_open ? 'text-emerald-700' : 'text-slate-500'}">
							{restaurant.is_open ? tr('Accepting orders', 'অর্ডার গ্রহণ চালু') : tr('Orders paused', 'অর্ডার বন্ধ')}
						</div>
						<div class="text-[11px] text-slate-400">
							{restaurant.is_open ? tr('Customers can order now', 'গ্রাহকরা এখন অর্ডার করতে পারছেন') : tr('No new orders will come', 'নতুন অর্ডার আসবে না')}
						</div>
					</div>
					<button
						type="button"
						onclick={toggleOpen}
						disabled={togglingOpen || !canToggleOpen}
						aria-pressed={restaurant.is_open}
						class="flex items-center gap-2 px-4 min-h-11 rounded-xl font-bold text-sm transition-all shadow-sm cursor-pointer disabled:opacity-60 disabled:cursor-not-allowed {restaurant.is_open
							? 'bg-emerald-500 hover:bg-emerald-600 text-white'
							: 'bg-slate-200 hover:bg-slate-300 text-slate-700'}"
					>
						<Power class="w-4 h-4" />
						{togglingOpen ? tr('Please wait…', 'অপেক্ষা করুন…') : restaurant.is_open ? tr('Open', 'খোলা') : tr('Closed', 'বন্ধ')}
					</button>
				</div>
			</div>

			{#if !canToggleOpen}
				<div class="mx-5 mb-5 p-3 rounded-xl bg-amber-50 border border-amber-200 text-xs text-amber-800 flex items-start gap-2" role="alert">
					<AlertTriangle class="w-4 h-4 shrink-0 mt-0.5" aria-hidden="true" />
					{restaurant.status === 'suspended'
						? tr('Your store is suspended. Contact KAZI support to reopen it.', 'আপনার স্টোর সাময়িকভাবে স্থগিত। চালু করতে KAZI সাপোর্টে যোগাযোগ করুন।')
						: tr('Your store is awaiting approval. You can open it once it is approved.', 'আপনার স্টোর অনুমোদনের অপেক্ষায় আছে। অনুমোদনের পর চালু করতে পারবেন।')}
				</div>
			{/if}
		</div>
	{:else if merchantStore.loading || !merchantStore.loaded}
		<div class="h-32 rounded-2xl bg-white border border-slate-200/80 animate-pulse"></div>
	{:else}
		<div class="p-4 rounded-2xl bg-rose-50 border border-rose-200 text-sm text-rose-700 flex items-center justify-between gap-3" role="alert">
			<span class="flex items-center gap-2"><WifiOff class="w-4 h-4" />{tr('Could not load your store profile.', 'স্টোরের তথ্য লোড করা যায়নি।')}</span>
			<Button variant="outline" class="h-10 rounded-xl cursor-pointer" onclick={() => merchantStore.load(true)}>{tr('Retry', 'আবার চেষ্টা')}</Button>
		</div>
	{/if}

	<!-- 2. STATS -->
	<div class="grid grid-cols-2 lg:grid-cols-4 gap-4">
		<button
			type="button"
			onclick={() => selectTab('PLACED')}
			aria-pressed={activeTab === 'PLACED'}
			class="p-5 rounded-2xl bg-white border text-left transition-all cursor-pointer {activeTab === 'PLACED' ? 'border-amber-400 ring-2 ring-amber-100 shadow-md' : 'border-slate-200/80 hover:border-amber-300 shadow-xs'}"
		>
			<div class="flex items-center justify-between mb-2">
				<span class="text-[11px] font-bold text-slate-500 uppercase tracking-wider">{tr('New orders', 'নতুন অর্ডার')}</span>
				<div class="w-8 h-8 rounded-xl bg-amber-50 text-amber-600 flex items-center justify-center"><Clock class="w-4 h-4" /></div>
			</div>
			<div class="text-3xl font-black text-amber-600 font-mono flex items-center gap-2">
				{formatNumber(store.placed.length)}
				{#if store.placed.length > 0}<span class="w-2.5 h-2.5 rounded-full bg-amber-500 animate-ping"></span>{/if}
			</div>
			<span class="text-[11px] text-slate-400 mt-1 block">{tr('Needs your action', 'আপনার সিদ্ধান্ত দরকার')}</span>
		</button>

		<button
			type="button"
			onclick={() => selectTab('COOKING')}
			aria-pressed={activeTab === 'COOKING'}
			class="p-5 rounded-2xl bg-white border text-left transition-all cursor-pointer {activeTab === 'COOKING' ? 'border-purple-400 ring-2 ring-purple-100 shadow-md' : 'border-slate-200/80 hover:border-purple-300 shadow-xs'}"
		>
			<div class="flex items-center justify-between mb-2">
				<span class="text-[11px] font-bold text-slate-500 uppercase tracking-wider">{tr('In the kitchen', 'কিচেনে')}</span>
				<div class="w-8 h-8 rounded-xl bg-purple-50 text-purple-600 flex items-center justify-center"><UtensilsCrossed class="w-4 h-4" /></div>
			</div>
			<div class="text-3xl font-black text-purple-700 font-mono">{formatNumber(store.cooking.length)}</div>
			<span class="text-[11px] text-slate-400 mt-1 block">{tr('Accepted and cooking', 'গৃহীত ও রান্না চলছে')}</span>
		</button>

		<button
			type="button"
			onclick={() => selectTab('READY')}
			aria-pressed={activeTab === 'READY'}
			class="p-5 rounded-2xl bg-white border text-left transition-all cursor-pointer {activeTab === 'READY' ? 'border-emerald-400 ring-2 ring-emerald-100 shadow-md' : 'border-slate-200/80 hover:border-emerald-300 shadow-xs'}"
		>
			<div class="flex items-center justify-between mb-2">
				<span class="text-[11px] font-bold text-slate-500 uppercase tracking-wider">{tr('Ready', 'প্রস্তুত')}</span>
				<div class="w-8 h-8 rounded-xl bg-emerald-50 text-emerald-600 flex items-center justify-center"><Bike class="w-4 h-4" /></div>
			</div>
			<div class="text-3xl font-black text-emerald-600 font-mono">{formatNumber(store.ready.length)}</div>
			<span class="text-[11px] text-slate-400 mt-1 block">{tr('Waiting for rider or customer', 'রাইডার বা গ্রাহকের অপেক্ষায়')}</span>
		</button>

		{#if showMoney}
			<div class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-xs text-left" aria-busy={today.poller.loading}>
				<div class="flex items-center justify-between mb-2">
					<span class="text-[11px] font-bold text-slate-500 uppercase tracking-wider">{tr("Today's earnings", 'আজকের আয়')}</span>
					<div class="w-8 h-8 rounded-xl bg-violet-50 text-[#5B4DFF] flex items-center justify-center"><Wallet class="w-4 h-4" /></div>
				</div>
				{#if today.data}
					<div class="text-2xl font-black text-[#5B4DFF] font-mono">{formatMoney(today.data.net_earnings_bdt)}</div>
					<span class="text-[11px] text-slate-500 mt-1 block">
						{tr('Net after commission', 'কমিশন বাদে নিট')} ·
						{tr(`Gross ${formatMoney(today.data.gross_sales_bdt)}`, `মোট বিক্রি ${formatMoney(today.data.gross_sales_bdt)}`)}
					</span>
					<span class="text-[11px] text-slate-400 block">
						{tr(`${today.data.delivered_orders} completed`, `${formatNumber(today.data.delivered_orders)}টি সম্পন্ন`)}
						{#if today.data.cancelled_orders > 0}· {tr(`${today.data.cancelled_orders} cancelled`, `${formatNumber(today.data.cancelled_orders)}টি বাতিল`)}{/if}
					</span>
					{#if today.poller.failed}
						<button type="button" onclick={() => today.refresh()} class="text-[11px] text-rose-600 font-bold underline mt-1 cursor-pointer">
							{tr('Outdated — tap to retry', 'পুরনো তথ্য — আবার চেষ্টা করুন')}
						</button>
					{/if}
				{:else if today.poller.failed}
					<p class="text-xs text-rose-600 font-semibold">{tr("Could not load today's numbers", 'আজকের হিসাব লোড হয়নি')}</p>
					<button type="button" onclick={() => today.refresh()} class="text-[11px] font-bold underline text-[#5B4DFF] cursor-pointer min-h-8">{tr('Retry', 'আবার চেষ্টা')}</button>
				{:else}
					<div class="h-8 w-28 bg-slate-100 rounded-lg animate-pulse"></div>
					<div class="h-3 w-36 bg-slate-100 rounded mt-2 animate-pulse"></div>
				{/if}
			</div>
		{:else}
			<div class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-xs text-left">
				<div class="flex items-center justify-between mb-2">
					<span class="text-[11px] font-bold text-slate-500 uppercase tracking-wider">{tr('On the way', 'পথে আছে')}</span>
					<div class="w-8 h-8 rounded-xl bg-cyan-50 text-cyan-600 flex items-center justify-center"><Bike class="w-4 h-4" /></div>
				</div>
				<div class="text-3xl font-black text-cyan-700 font-mono">{formatNumber(store.onTheWay.length)}</div>
				<span class="text-[11px] text-slate-400 mt-1 block">{tr('Rider has the food', 'রাইডার অর্ডার নিয়েছে')}</span>
			</div>
		{/if}
	</div>

	<!-- 3. LIVE HEADER -->
	<div class="flex flex-wrap items-center justify-between gap-3 pt-1">
		<div class="flex items-center gap-3 flex-wrap">
			<h2 class="text-base font-black text-slate-900 flex items-center gap-2">
				<CookingPot class="w-5 h-5 text-[#5B4DFF]" />
				{tr('Kitchen display', 'কিচেন ডিসপ্লে')}
			</h2>
			<Badge variant="outline" class="border-slate-200/80 text-slate-500 text-xs font-mono">
				{tr(`${filtered.length} shown`, `${formatNumber(filtered.length)}টি দেখানো হচ্ছে`)}
			</Badge>
			<LiveIndicator
				failed={poller.failed}
				hidden={poller.hidden}
				paused={poller.paused}
				lastUpdated={poller.lastUpdated}
				errorMessage={poller.errorMessage}
				onretry={() => store.refresh(true)}
			/>
		</div>
		<div class="flex items-center gap-2">
			{#if activeTab !== 'ALL'}
				<Button variant="outline" class="rounded-xl border-slate-200/80 h-10 gap-1.5 text-xs cursor-pointer" onclick={() => (activeTab = 'ALL')}>
					<LayoutGrid class="w-3.5 h-3.5" />{tr('Show all active', 'সব সক্রিয় অর্ডার')}
				</Button>
			{/if}
			<Button
				variant="outline"
				class="rounded-xl border-slate-200/80 h-10 gap-1.5 text-xs cursor-pointer"
				onclick={refreshAll}
				disabled={poller.refreshing}
				aria-label={tr('Refresh orders', 'অর্ডার রিফ্রেশ করুন')}
			>
				<RotateCw class="w-3.5 h-3.5 {poller.refreshing ? 'animate-spin text-[#5B4DFF]' : ''}" />
				{tr('Refresh', 'রিফ্রেশ')}
			</Button>
		</div>
	</div>

	<!-- 4. ORDER CARDS -->
	{#if poller.loading && !poller.hasLoadedOnce}
		<div class="py-20 text-center bg-white rounded-2xl border border-slate-200/80" role="status">
			<div class="w-9 h-9 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin mx-auto mb-3"></div>
			<p class="text-xs font-semibold text-slate-500">{tr('Loading orders…', 'অর্ডার লোড হচ্ছে…')}</p>
		</div>
	{:else if !poller.hasLoadedOnce && poller.failed}
		<div class="p-10 rounded-2xl border border-rose-200 bg-rose-50 text-center space-y-3" role="alert">
			<WifiOff class="w-9 h-9 text-rose-400 mx-auto" />
			<p class="text-sm font-bold text-rose-700">{tr('Could not load orders', 'অর্ডার লোড করা যায়নি')}</p>
			<p class="text-xs text-rose-600">{poller.errorMessage}</p>
			<Button class="h-11 rounded-xl cursor-pointer" onclick={() => store.refresh(true)}>{tr('Try again', 'আবার চেষ্টা করুন')}</Button>
		</div>
	{:else if filtered.length === 0}
		<div class="p-14 rounded-2xl border border-slate-200/80 bg-white text-center space-y-2 shadow-xs">
			<CookingPot class="w-10 h-10 text-slate-300 mx-auto" />
			<p class="text-sm font-bold text-slate-800">{tr('No orders here right now', 'এই মুহূর্তে কোনো অর্ডার নেই')}</p>
			<p class="text-xs text-slate-500">{tr('New orders appear here automatically.', 'নতুন অর্ডার নিজে থেকেই এখানে দেখা যাবে।')}</p>
			{#if activeTab !== 'ALL' && store.actionable.length > 0}
				<Button variant="outline" class="mt-2 rounded-xl border-slate-200/80 text-xs h-10 cursor-pointer" onclick={() => (activeTab = 'ALL')}>
					{tr(`View all active (${store.actionable.length})`, `সব সক্রিয় অর্ডার দেখুন (${formatNumber(store.actionable.length)})`)}
				</Button>
			{/if}
		</div>
	{:else}
		<div class="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-5">
			{#each filtered as ord (ord.id)}
				<OrderCard order={ord} {actions} />
			{/each}
		</div>
	{/if}

	<!-- 4b. ON THE WAY (watch only) -->
	{#if store.onTheWay.length > 0}
		<section class="rounded-2xl border border-cyan-200 bg-cyan-50/50 p-4 space-y-2" aria-label={tr('Orders on the way', 'পথে থাকা অর্ডার')}>
			<h3 class="text-xs font-black text-cyan-800 flex items-center gap-2">
				<Bike class="w-4 h-4" />{tr(`On the way (${store.onTheWay.length})`, `পথে আছে (${formatNumber(store.onTheWay.length)})`)}
			</h3>
			<ul class="grid grid-cols-1 md:grid-cols-2 gap-2">
				{#each store.onTheWay as o (o.id)}
					{@const eta = getRiderEta(o.rider_lat, o.rider_lng, o.merchant_lat, o.merchant_lng, o.rider_location_updated_at)}
					<li class="flex items-center justify-between gap-2 bg-white rounded-xl border border-cyan-100 px-3 py-2 text-xs">
						<div class="flex items-center gap-2 min-w-0">
							<span class="font-mono font-black text-slate-900">#{o.order_number}</span>
							<OrderTypeChip type={o.order_type} />
						</div>
						<div class="flex items-center gap-2 shrink-0 text-slate-600">
							{#if eta}<span class="font-semibold">{eta.distanceText} · ~{eta.minutesText}</span>{/if}
							<span class="font-mono font-bold">{formatMoney(o.grand_total)}</span>
						</div>
					</li>
				{/each}
			</ul>
		</section>
	{/if}

	<!-- 5. MENU QUICK TOGGLE -->
	<div class="rounded-2xl border border-slate-200/80 bg-white shadow-xs overflow-hidden">
		<button
			type="button"
			onclick={() => (showMenuSection = !showMenuSection)}
			aria-expanded={showMenuSection}
			class="w-full p-5 flex items-center justify-between hover:bg-slate-50/60 transition-colors cursor-pointer"
		>
			<div class="flex items-center gap-3">
				<div class="w-9 h-9 rounded-xl bg-[#5B4DFF]/10 text-[#5B4DFF] flex items-center justify-center"><ShoppingBag class="w-4 h-4" /></div>
				<div class="text-left">
					<div class="text-sm font-black text-slate-900 flex items-center gap-2">
						<span>{tr('Menu item availability', 'মেনু আইটেমের লভ্যতা')}</span>
						{#if unavailableCount > 0}
							<Badge class="bg-rose-50 text-rose-700 border border-rose-200 text-[10px]">
								{tr(`${unavailableCount} off`, `${formatNumber(unavailableCount)}টি বন্ধ`)}
							</Badge>
						{/if}
					</div>
					<div class="text-[11px] text-slate-500">
						{tr(`Switch items on/off quickly (${allMenuItems.length} items)`, `দ্রুত আইটেম চালু/বন্ধ করুন (${formatNumber(allMenuItems.length)}টি)`)}
					</div>
				</div>
			</div>
			<ArrowRight class="w-4 h-4 text-slate-400 transition-transform {showMenuSection ? 'rotate-90' : ''}" />
		</button>

		{#if showMenuSection}
			<div class="border-t border-slate-100 p-5 space-y-5">
				{#if menuLoading}
					<p class="text-xs text-slate-500 text-center py-4">{tr('Loading…', 'লোড হচ্ছে…')}</p>
				{:else if menuCategories.length === 0}
					<p class="text-xs text-slate-500 text-center py-4">{tr('No menu items added yet', 'এখনো কোনো মেনু আইটেম যোগ করা হয়নি')}</p>
				{:else}
					{#each menuCategories as cat (cat.category_id)}
						<div class="space-y-2">
							<h3 class="text-xs font-bold text-slate-500 uppercase tracking-wider border-b border-slate-100 pb-1.5">{cat.category_name}</h3>
							<div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
								{#each cat.items as item (item.id)}
									<div class="flex items-center justify-between p-3 rounded-xl border {item.is_available ? 'border-slate-200/80 bg-white' : 'border-slate-200/50 bg-slate-50'} transition-all">
										<div class="flex items-center gap-2.5 min-w-0">
											<div class="w-2 h-2 rounded-full shrink-0 {item.is_available ? 'bg-emerald-500' : 'bg-slate-300'}"></div>
											<div class="min-w-0">
												<p class="text-xs font-bold truncate {item.is_available ? 'text-slate-800' : 'text-slate-400 line-through'}">{item.name}</p>
												<p class="text-[11px] text-slate-400 font-mono">{formatMoney(item.price_bdt)}</p>
											</div>
										</div>
										<button
											type="button"
											onclick={() => toggleItem(item)}
											disabled={togglingItemId === item.id}
											role="switch"
											aria-checked={item.is_available}
											aria-label={tr(`${item.is_available ? 'Turn off' : 'Turn on'} ${item.name}`, `${item.name} ${item.is_available ? 'বন্ধ করুন' : 'চালু করুন'}`)}
											class="shrink-0 ml-3 p-1.5 rounded-lg transition-all cursor-pointer disabled:opacity-50"
										>
											{#if item.is_available}
												<ToggleRight class="w-8 h-8 text-emerald-500" />
											{:else}
												<ToggleLeft class="w-8 h-8 text-slate-300" />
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

<OrderDialogs {actions} />
