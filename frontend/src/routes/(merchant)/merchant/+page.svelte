<script lang="ts">
	/**
	 * Merchant live dashboard. Built entirely on the shared building blocks in ./_lib and ./_components:
	 * one order store/poller (sequenced, visibility-aware, back-off), one set of order actions + dialogs,
	 * the shared merchant profile (fetched once by the layout) and `today-summary` for the money numbers.
	 */
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { resolveMerchantCoverUrl, resolveMerchantLogoUrl } from '$lib/utils/brand-media';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import * as Alert from '$lib/components/ui/alert/index.js';
	import { toast } from 'svelte-sonner';
	import { formatNumber, t} from '$lib/i18n/index.svelte.js';
	import { pickVerticalText } from '$lib/config/merchant-vertical-config';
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
		WifiOff,
		ClipboardCheck,
		Pill,
		PackageCheck
	} from 'lucide-svelte';
	import { MerchantOrderStore, OrderActions, TodaySummaryStore } from './_lib/orders.svelte';
	import { merchantStore } from './_lib/merchant.svelte';
	import VerticalIcon from '$lib/components/shared/VerticalIcon.svelte';
	import PresenceAvatars from '$lib/components/shared/PresenceAvatars.svelte';
	import { presence } from '$lib/stores/presence.svelte';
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
	const vc = $derived(merchantStore.verticalConfig);
	const isBn = $derived(i18n.isBangla);
	let isPharmacy = $derived(vc.key === 'pharmacy');
	const DashboardIcon = $derived(
		vc.orderLabels.actionIconKey === 'cooking-pot'
			? CookingPot
			: vc.orderLabels.actionIconKey === 'pill'
				? Pill
				: vc.orderLabels.actionIconKey === 'store'
					? Store
					: PackageCheck
	);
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

	$effect(() => {
		presence.setPresenceContext({
			routeKey: '/merchant',
			subTab: activeTab
		});
	});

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
						(i18n.isBangla ? cat.name_bn || cat.name : cat.name || cat.name_bn) || t('comm_type_category'),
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
					? t('store_opened_accepting_orders')
					: t('store_closed_customers_cannot_order')
			);
		} catch (e) {
			toast.error(errorText(e, t('could_not_change_store_status')));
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
				`"${item.name}" marked ${next ? 'available' : 'unavailable'}`
			);
		} catch (e) {
			toast.error(errorText(e, t('failed_to_update_item')));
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
		{@const coverSrc = resolveMerchantCoverUrl(restaurant)}
		{@const logoSrc = resolveMerchantLogoUrl(restaurant)}
		<div class="rounded-2xl border border-border/80 bg-background shadow-xs overflow-hidden">
			{#if coverSrc}
				<div class="h-24 w-full bg-muted overflow-hidden">
					<img src={coverSrc} alt="" class="w-full h-full object-cover" />
				</div>
			{:else}
				<div class="h-16 w-full bg-gradient-to-r from-primary/10 to-violet-50"></div>
			{/if}

			<div class="p-5 flex flex-col sm:flex-row sm:items-center justify-between gap-4 -mt-6 relative">
				<div class="flex items-end gap-4">
					<div class="w-16 h-16 rounded-2xl border-4 border-white shadow-md bg-background overflow-hidden shrink-0">
						{#if logoSrc}
							<img src={logoSrc} alt={restaurant.name} class="w-full h-full object-cover" />
						{:else}
							<div class="w-full h-full bg-primary/10 flex items-center justify-center">
								<Store class="w-8 h-8 text-primary" />
							</div>
						{/if}
					</div>
					<div class="pb-1 min-w-0">
						<h1 class="text-base font-black text-foreground leading-tight">
							{restaurant.name || t('merchant_store')}
						</h1>
						<div class="flex items-center gap-2.5 mt-0.5 flex-wrap">
							{#if restaurant.rating_avg > 0}
								<span class="text-xs text-amber-600 font-bold flex items-center gap-0.5">
									<Star class="w-3 h-3 fill-amber-500 text-amber-500" />
									{formatNumber(restaurant.rating_avg.toFixed(1))}
								</span>
							{/if}
							{#if restaurant.total_orders > 0}
								<span class="text-[11px] text-muted-foreground">{formatNumber(restaurant.total_orders)}+ {t('orders_count_badge')}</span>
							{/if}
							{#if restaurant.is_busy}
								<span class="text-[10px] font-bold text-amber-700 bg-amber-50 border border-amber-200 px-2 py-0.5 rounded-full inline-flex items-center gap-1">
									<Flame class="w-3 h-3" aria-hidden="true" />{t('rush_mode_15_min')}
								</span>
							{/if}
							{#if restaurant.auto_accept_orders}
								<span class="text-[10px] font-bold text-emerald-700 bg-emerald-50 border border-emerald-200 px-2 py-0.5 rounded-full inline-flex items-center gap-1">
									<Zap class="w-3 h-3" aria-hidden="true" />{t('autoaccept_on')}
								</span>
							{/if}
						</div>
					</div>
				</div>

				<div class="flex items-center gap-3 sm:flex-shrink-0">
					<div class="text-right hidden sm:block">
						<div class="text-xs font-bold {restaurant.is_open ? 'text-emerald-700' : 'text-muted-foreground'}">
							{restaurant.is_open ? t('accepting_orders') : t('orders_paused')}
						</div>
						<div class="text-[11px] text-muted-foreground">
							{restaurant.is_open ? t('customers_can_order_now') : t('no_new_orders_will_come')}
						</div>
					</div>
					<button
						type="button"
						onclick={toggleOpen}
						disabled={togglingOpen || !canToggleOpen}
						aria-pressed={restaurant.is_open}
						class="flex items-center gap-2 px-4 min-h-11 rounded-xl font-bold text-sm transition-all shadow-sm cursor-pointer disabled:opacity-60 disabled:cursor-not-allowed {restaurant.is_open
							? 'bg-emerald-500 hover:bg-emerald-600 text-white'
							: 'bg-muted hover:bg-muted-foreground/30 text-foreground'}"
					>
						<Power class="w-4 h-4" />
						{togglingOpen ? t('please_wait_1') : restaurant.is_open ? t('open') : t('closed')}
					</button>
				</div>
			</div>

			{#if !canToggleOpen}
				<Alert.Root class="mx-5 mb-5 w-auto border-amber-200 bg-amber-50 text-amber-900" role="alert">
					<AlertTriangle class="h-4 w-4" aria-hidden="true" />
					<Alert.Description class="flex flex-wrap items-center justify-between gap-3">
						<span>
							{restaurant.status === 'suspended'
								? t('your_store_is_suspended_contact_kazi_support_to_re')
								: t('your_store_is_awaiting_approval_you_can_open_it_on')}
						</span>
						{#if restaurant.status !== 'suspended'}
							<Button href="/merchant/onboarding" size="sm" class="gap-1.5">
								{'Complete verification'}
								<ArrowRight class="h-3.5 w-3.5" />
							</Button>
						{/if}
					</Alert.Description>
				</Alert.Root>
			{/if}
		</div>
	{:else if merchantStore.loading || !merchantStore.loaded}
		<div class="h-32 rounded-2xl bg-background border border-border/80 animate-pulse"></div>
	{:else}
		<div class="p-4 rounded-2xl bg-rose-50 border border-rose-200 text-sm text-rose-700 flex items-center justify-between gap-3" role="alert">
			<span class="flex items-center gap-2"><WifiOff class="w-4 h-4" />{t('could_not_load_your_store_profile')}</span>
			<Button variant="outline" class="h-10 rounded-xl cursor-pointer" onclick={() => merchantStore.load(true)}>{t('pm_retry')}</Button>
		</div>
	{/if}

	<!-- 1b. PHARMACY PRESCRIPTION VAULT QUICK CARD -->
	{#if isPharmacy}
		<div class="rounded-2xl border border-emerald-200/90 bg-gradient-to-r from-emerald-50 via-teal-50/70 to-white p-5 shadow-xs flex flex-col sm:flex-row sm:items-center justify-between gap-4">
			<div class="flex items-start sm:items-center gap-4 min-w-0">
				<div class="w-12 h-12 rounded-2xl bg-emerald-600 text-white flex items-center justify-center shrink-0 shadow-sm shadow-emerald-600/20">
					<ClipboardCheck class="w-6 h-6" />
				</div>
				<div class="min-w-0">
					<div class="flex items-center gap-2 flex-wrap">
						<h2 class="text-sm sm:text-base font-black text-foreground">
							{'Prescription Vault'}
						</h2>
						{#if restaurant?.pharmacy_code}
							<Badge class="bg-background text-emerald-700 border border-emerald-200 font-mono text-[11px] font-bold px-2.5 py-0.5">
								{'CODE'}: {restaurant.pharmacy_code}
							</Badge>
						{/if}
					</div>
					<p class="text-xs text-muted-foreground mt-0.5">
						{'Review customer prescriptions, verify dosage & dispense medicines'}
					</p>
				</div>
			</div>
			<a
				href="/merchant/prescription-vault"
				class="inline-flex items-center justify-center gap-2 px-5 h-11 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs sm:text-sm font-bold shadow-sm shadow-emerald-600/20 transition-colors shrink-0"
			>
				<ClipboardCheck class="w-4 h-4" />
				<span>{'Open Prescription Vault'}</span>
				<ArrowRight class="w-4 h-4" />
			</a>
		</div>
	{/if}

	<!-- 2. STATS -->
	<div class="grid grid-cols-2 lg:grid-cols-4 gap-4">
		<button
			type="button"
			onclick={() => selectTab('PLACED')}
			aria-pressed={activeTab === 'PLACED'}
			class="p-5 rounded-2xl bg-background border text-left transition-all cursor-pointer {activeTab === 'PLACED' ? 'border-amber-400 ring-2 ring-amber-100 shadow-md' : 'border-border/80 hover:border-amber-300 shadow-xs'}"
		>
			<div class="flex items-center justify-between mb-2">
				<span class="text-[11px] font-bold text-muted-foreground uppercase tracking-wider">{t('new_orders_2')}</span>
				<div class="flex items-center gap-1.5">
					<PresenceAvatars users={presence.othersOnTab('/merchant', 'PLACED')} size="xs" max={2} />
					<div class="w-8 h-8 rounded-xl bg-amber-50 text-amber-600 flex items-center justify-center"><Clock class="w-4 h-4" /></div>
				</div>
			</div>
			<div class="text-3xl font-black text-amber-600 font-mono flex items-center gap-2">
				{formatNumber(store.placed.length)}
				{#if store.placed.length > 0}<span class="w-2.5 h-2.5 rounded-full bg-amber-500 animate-ping"></span>{/if}
			</div>
			<span class="text-[11px] text-muted-foreground mt-1 block">{t('needs_your_action')}</span>
		</button>

		<button
			type="button"
			onclick={() => selectTab('COOKING')}
			aria-pressed={activeTab === 'COOKING'}
			class="p-5 rounded-2xl bg-background border text-left transition-all cursor-pointer {activeTab === 'COOKING' ? 'border-purple-400 ring-2 ring-purple-100 shadow-md' : 'border-border/80 hover:border-purple-300 shadow-xs'}"
		>
			<div class="flex items-center justify-between mb-2">
				<span class="text-[11px] font-bold text-muted-foreground uppercase tracking-wider">
					{pickVerticalText(merchantStore.verticalConfig.orderLabels.inProgressCardTitle, i18n.isBangla)}
				</span>
				<div class="flex items-center gap-1.5">
					<PresenceAvatars users={presence.othersOnTab('/merchant', 'COOKING')} size="xs" max={2} />
					<div class="w-8 h-8 rounded-xl bg-purple-50 text-purple-600 flex items-center justify-center">
						<VerticalIcon key={merchantStore.terminology.iconKey} class="w-4 h-4" />
					</div>
				</div>
			</div>
			<div class="text-3xl font-black text-purple-700 font-mono">{formatNumber(store.cooking.length)}</div>
			<span class="text-[11px] text-muted-foreground mt-1 block">
				{pickVerticalText(merchantStore.verticalConfig.orderLabels.inProgressSubtitle, i18n.isBangla)}
			</span>
		</button>

		<button
			type="button"
			onclick={() => selectTab('READY')}
			aria-pressed={activeTab === 'READY'}
			class="p-5 rounded-2xl bg-background border text-left transition-all cursor-pointer {activeTab === 'READY' ? 'border-emerald-400 ring-2 ring-emerald-100 shadow-md' : 'border-border/80 hover:border-emerald-300 shadow-xs'}"
		>
			<div class="flex items-center justify-between mb-2">
				<span class="text-[11px] font-bold text-muted-foreground uppercase tracking-wider">{t('ready')}</span>
				<div class="flex items-center gap-1.5">
					<PresenceAvatars users={presence.othersOnTab('/merchant', 'READY')} size="xs" max={2} />
					<div class="w-8 h-8 rounded-xl bg-emerald-50 text-emerald-600 flex items-center justify-center"><Bike class="w-4 h-4" /></div>
				</div>
			</div>
			<div class="text-3xl font-black text-emerald-600 font-mono">{formatNumber(store.ready.length)}</div>
			<span class="text-[11px] text-muted-foreground mt-1 block">{t('waiting_for_rider_or_customer')}</span>
		</button>

		{#if showMoney}
			<div class="p-5 rounded-2xl bg-background border border-border/80 shadow-xs text-left" aria-busy={today.poller.loading}>
				<div class="flex items-center justify-between mb-2">
					<span class="text-[11px] font-bold text-muted-foreground uppercase tracking-wider">{t('todays_earnings')}</span>
					<div class="w-8 h-8 rounded-xl bg-violet-50 text-primary flex items-center justify-center"><Wallet class="w-4 h-4" /></div>
				</div>
				{#if today.data}
					<div class="text-2xl font-black text-primary font-mono">{formatMoney(today.data.net_earnings_bdt)}</div>
					<span class="text-[11px] text-muted-foreground mt-1 block">
						{t('net_after_commission')} ·
						{`Gross ${formatMoney(today.data.gross_sales_bdt)}`}
					</span>
					<span class="text-[11px] text-muted-foreground block">
						{`${today.data.delivered_orders} completed`}
						{#if today.data.cancelled_orders > 0}· {`${today.data.cancelled_orders} cancelled`}{/if}
					</span>
					{#if today.poller.failed}
						<button type="button" onclick={() => today.refresh()} class="text-[11px] text-rose-600 font-bold underline mt-1 cursor-pointer">
							{t('outdated_tap_to_retry')}
						</button>
					{/if}
				{:else if today.poller.failed}
					<p class="text-xs text-rose-600 font-semibold">{t('could_not_load_todays_numbers')}</p>
					<button type="button" onclick={() => today.refresh()} class="text-[11px] font-bold underline text-primary cursor-pointer min-h-8">{t('pm_retry')}</button>
				{:else}
					<div class="h-8 w-28 bg-muted rounded-lg animate-pulse"></div>
					<div class="h-3 w-36 bg-muted rounded mt-2 animate-pulse"></div>
				{/if}
			</div>
		{:else}
			<div class="p-5 rounded-2xl bg-background border border-border/80 shadow-xs text-left">
				<div class="flex items-center justify-between mb-2">
					<span class="text-[11px] font-bold text-muted-foreground uppercase tracking-wider">{t('on_the_way_3')}</span>
					<div class="w-8 h-8 rounded-xl bg-cyan-50 text-cyan-600 flex items-center justify-center"><Bike class="w-4 h-4" /></div>
				</div>
				<div class="text-3xl font-black text-cyan-700 font-mono">{formatNumber(store.onTheWay.length)}</div>
				<span class="text-[11px] text-muted-foreground mt-1 block">{pickVerticalText(vc.orderLabels.riderHasItemsLabel, isBn)}</span>
			</div>
		{/if}
	</div>

	<!-- 3. LIVE HEADER -->
	<div class="flex flex-wrap items-center justify-between gap-3 pt-1">
		<div class="flex items-center gap-3 flex-wrap">
			<h2 class="text-base font-black text-foreground flex items-center gap-2">
				<DashboardIcon class="w-5 h-5 text-primary" />
				{pickVerticalText(vc.orderLabels.dashboardLiveHeading, isBn)}
			</h2>
			<Badge variant="outline" class="border-border/80 text-muted-foreground text-xs font-mono">
				{`${filtered.length} shown`}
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
				<Button variant="outline" class="rounded-xl border-border/80 h-10 gap-1.5 text-xs cursor-pointer" onclick={() => (activeTab = 'ALL')}>
					<LayoutGrid class="w-3.5 h-3.5" />{t('show_all_active')}
				</Button>
			{/if}
			<Button
				variant="outline"
				class="rounded-xl border-border/80 h-10 gap-1.5 text-xs cursor-pointer"
				onclick={refreshAll}
				disabled={poller.refreshing}
				aria-label={t('refresh_orders')}
			>
				<RotateCw class="w-3.5 h-3.5 {poller.refreshing ? 'animate-spin text-primary' : ''}" />
				{t('common.refresh')}
			</Button>
		</div>
	</div>

	<!-- 4. ORDER CARDS -->
	{#if poller.loading && !poller.hasLoadedOnce}
		<div class="py-20 text-center bg-background rounded-2xl border border-border/80" role="status">
			<div class="w-9 h-9 border-4 border-primary border-t-transparent rounded-full animate-spin mx-auto mb-3"></div>
			<p class="text-xs font-semibold text-muted-foreground">{t('loading_orders_4')}</p>
		</div>
	{:else if !poller.hasLoadedOnce && poller.failed}
		<div class="p-10 rounded-2xl border border-rose-200 bg-rose-50 text-center space-y-3" role="alert">
			<WifiOff class="w-9 h-9 text-rose-400 mx-auto" />
			<p class="text-sm font-bold text-rose-700">{t('could_not_load_orders')}</p>
			<p class="text-xs text-rose-600">{poller.errorMessage}</p>
			<Button class="h-11 rounded-xl cursor-pointer" onclick={() => store.refresh(true)}>{t('try_again')}</Button>
		</div>
	{:else if filtered.length === 0}
		<div class="p-14 rounded-2xl border border-border/80 bg-background text-center space-y-2 shadow-xs">
			<DashboardIcon class="w-10 h-10 text-muted-foreground mx-auto" />
			<p class="text-sm font-bold text-foreground">{t('no_orders_here_right_now')}</p>
			<p class="text-xs text-muted-foreground">{t('new_orders_appear_here_automatically')}</p>
			{#if activeTab !== 'ALL' && store.actionable.length > 0}
				<Button variant="outline" class="mt-2 rounded-xl border-border/80 text-xs h-10 cursor-pointer" onclick={() => (activeTab = 'ALL')}>
					{`View all active (${store.actionable.length})`}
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
		<section class="rounded-2xl border border-cyan-200 bg-cyan-50/50 p-4 space-y-2" aria-label={t('orders_on_the_way')}>
			<h3 class="text-xs font-black text-cyan-800 flex items-center gap-2">
				<Bike class="w-4 h-4" />{`On the way (${store.onTheWay.length})`}
			</h3>
			<ul class="grid grid-cols-1 md:grid-cols-2 gap-2">
				{#each store.onTheWay as o (o.id)}
					{@const eta = getRiderEta(o.rider_lat, o.rider_lng, o.merchant_lat, o.merchant_lng, o.rider_location_updated_at)}
					<li class="flex items-center justify-between gap-2 bg-background rounded-xl border border-cyan-100 px-3 py-2 text-xs">
						<div class="flex items-center gap-2 min-w-0">
							<span class="font-mono font-black text-foreground">#{o.order_number}</span>
							<OrderTypeChip type={o.order_type} />
						</div>
						<div class="flex items-center gap-2 shrink-0 text-muted-foreground">
							{#if eta}<span class="font-semibold">{eta.distanceText} · ~{eta.minutesText}</span>{/if}
							<span class="font-mono font-bold">{formatMoney(o.grand_total)}</span>
						</div>
					</li>
				{/each}
			</ul>
		</section>
	{/if}

	<!-- 5. MENU QUICK TOGGLE -->
	<div class="rounded-2xl border border-border/80 bg-background shadow-xs overflow-hidden">
		<button
			type="button"
			onclick={() => (showMenuSection = !showMenuSection)}
			aria-expanded={showMenuSection}
			class="w-full p-5 flex items-center justify-between hover:bg-muted/60 transition-colors cursor-pointer"
		>
			<div class="flex items-center gap-3">
				<div class="w-9 h-9 rounded-xl bg-primary/10 text-primary flex items-center justify-center"><ShoppingBag class="w-4 h-4" /></div>
				<div class="text-left">
					<div class="text-sm font-black text-foreground flex items-center gap-2">
						<span>{pickVerticalText(vc.orderLabels.stockToggleHeading, isBn)}</span>
						{#if unavailableCount > 0}
							<Badge class="bg-rose-50 text-rose-700 border border-rose-200 text-[10px]">
								{`${unavailableCount} off`}
							</Badge>
						{/if}
					</div>
					<div class="text-[11px] text-muted-foreground">
						{`${pickVerticalText(vc.orderLabels.stockToggleSubtitle, isBn)} (${allMenuItems.length} items)`}
					</div>
				</div>
			</div>
			<ArrowRight class="w-4 h-4 text-muted-foreground transition-transform {showMenuSection ? 'rotate-90' : ''}" />
		</button>

		{#if showMenuSection}
			<div class="border-t border-border p-5 space-y-5">
				{#if menuLoading}
					<p class="text-xs text-muted-foreground text-center py-4">{t('loading_1')}</p>
				{:else if menuCategories.length === 0}
					<p class="text-xs text-muted-foreground text-center py-4">{pickVerticalText(vc.orderLabels.emptyStockPlaceholder, isBn)}</p>
				{:else}
					{#each menuCategories as cat (cat.category_id)}
						<div class="space-y-2">
							<h3 class="text-xs font-bold text-muted-foreground uppercase tracking-wider border-b border-border pb-1.5">{cat.category_name}</h3>
							<div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
								{#each cat.items as item (item.id)}
									<div class="flex items-center justify-between p-3 rounded-xl border {item.is_available ? 'border-border/80 bg-background' : 'border-border/50 bg-muted'} transition-all">
										<div class="flex items-center gap-2.5 min-w-0">
											<div class="w-2 h-2 rounded-full shrink-0 {item.is_available ? 'bg-emerald-500' : 'bg-muted-foreground/30'}"></div>
											<div class="min-w-0">
												<p class="text-xs font-bold truncate {item.is_available ? 'text-foreground' : 'text-muted-foreground line-through'}">{item.name}</p>
												<p class="text-[11px] text-muted-foreground font-mono">{formatMoney(item.price_bdt)}</p>
											</div>
										</div>
										<button
											type="button"
											onclick={() => toggleItem(item)}
											disabled={togglingItemId === item.id}
											role="switch"
											aria-checked={item.is_available}
											aria-label={`${item.is_available ? 'Turn off' : 'Turn on'} ${item.name}`}
											class="shrink-0 ml-3 p-1.5 rounded-lg transition-all cursor-pointer disabled:opacity-50"
										>
											{#if item.is_available}
												<ToggleRight class="w-8 h-8 text-emerald-500" />
											{:else}
												<ToggleLeft class="w-8 h-8 text-muted-foreground" />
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
