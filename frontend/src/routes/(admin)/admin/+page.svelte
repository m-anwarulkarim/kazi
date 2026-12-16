<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { t, i18n, formatNumber, formatPrice } from '$lib/i18n/index.svelte.js';
	import { country } from '$lib/stores/country.svelte';
	import { getGreetingKeyForTimezone, formatTimeInCountryTz } from '$lib/utils/country-time';
	import { Card, CardHeader, CardTitle } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import * as Table from '$lib/components/ui/table/index.js';
	import { toast } from 'svelte-sonner';
	import { TrendingUp, Wallet, Store, Bike, Truck, RefreshCw, ArrowUpRight, Eye, Clock, CircleCheck, TriangleAlert, ShoppingBag, Receipt } from 'lucide-svelte';
	import '$lib/components/admin/viz/viz.css';
	import { DashboardData } from '$lib/components/admin/dashboard/dashboard-data.svelte';
	import { todayStats } from '$lib/components/admin/dashboard/dashboard-metrics';
	import GlassPanel from '$lib/components/admin/viz/glass-panel.svelte';
	import StatTile from '$lib/components/admin/viz/stat-tile.svelte';
	import AreaChart from '$lib/components/admin/viz/area-chart.svelte';
	import ActionCenter from '$lib/components/admin/dashboard/action-center.svelte';
	import LiveMap from '$lib/components/admin/dashboard/live-map.svelte';
	import OrdersPipeline from '$lib/components/admin/dashboard/orders-pipeline.svelte';
	import InsightsPanel from '$lib/components/admin/dashboard/insights-panel.svelte';
	import SystemHealth from '$lib/components/admin/dashboard/system-health.svelte';
	import QuickActions from '$lib/components/admin/dashboard/quick-actions.svelte';
	import AdminWatchlistPanel from '$lib/components/admin/dashboard/AdminWatchlistPanel.svelte';

	const dash = new DashboardData();
	const data = $derived(dash.overview);
	let syncingCourier = $state(false);
	let lastCountryCode = $state('');

	onMount(() => {
		lastCountryCode = `${country.code || ''}:${country.isGlobalView ? 'ALL' : ''}`;
		return dash.start();
	});

	$effect(() => {
		const activeKey = `${country.code || ''}:${country.isGlobalView ? 'ALL' : ''}`;
		if (!lastCountryCode) {
			lastCountryCode = activeKey;
			return;
		}
		if (activeKey !== lastCountryCode) {
			lastCountryCode = activeKey;
			void dash.refresh();
		}
	});

	async function syncCourier() {
		try {
			syncingCourier = true;
			const res = await api.post('/admin/courier/sync', {});
			if (res.success) {
				toast.success(t('courier_status_synced_successfully'));
				await dash.refresh();
			} else {
				toast.error(t('sync_failed'));
			}
		} catch {
			toast.error(t('error_occurred_during_sync'));
		} finally {
			syncingCourier = false;
		}
	}

	const today = $derived(todayStats(data?.sales_trend));
	const bnDigit = (c: string) => String(c.charCodeAt(0) - 0x09e6);
	/** Pulls the signed percentage out of the server's change text; language-independent. */
	function parseDelta(text: string | undefined, positive: boolean | undefined) {
		const m = (text ?? '').replace(/[\u09E6-\u09EF]/g, bnDigit).match(/[+-]?\d+(?:\.\d+)?\s*%/);
		if (!m) return null;
		const raw = m[0].replace(/\s/g, '');
		const signed = /^[+-]/.test(raw) ? raw : `${positive === false ? '-' : '+'}${raw}`;
		return { text: signed, positive: !signed.startsWith('-') };
	}
	const salesSeries = $derived(today.salesSeries);
	const activeTz = $derived(country.isGlobalView ? undefined : country.current?.timezone);
	const greetKey = $derived(getGreetingKeyForTimezone(activeTz));
	const updatedText = $derived(
		dash.lastUpdated ? formatTimeInCountryTz(dash.lastUpdated, i18n.locale === 'bn' ? 'bn-BD' : 'en-US', activeTz) : ''
	);
	const chartPoints = $derived((data?.sales_trend ?? []).map((p) => ({ label: p.day, sub: p.date, value: p.sales || 0, secondary: p.orders || 0 })));
	const kpiLoading = $derived(dash.loading && !data);

	function getStatusBadgeClass(status?: string): string {
		switch ((status || '').toUpperCase()) {
			case 'PENDING':
			case 'PLACED':
				return 'bg-blue-50 dark:bg-blue-950/40 text-blue-700 dark:text-blue-400 border-blue-200 dark:border-blue-800';
			case 'PREPARING':
				return 'bg-purple-50 dark:bg-purple-950/40 text-purple-700 dark:text-purple-400 border-purple-200 dark:border-purple-800';
			case 'CONFIRMED':
			case 'READY':
			case 'READY_FOR_PICKUP':
				return 'bg-amber-50 dark:bg-amber-950/40 text-amber-700 dark:text-amber-400 border-amber-200 dark:border-amber-800';
			case 'ASSIGNED':
			case 'RIDER_ASSIGNED':
				return 'bg-indigo-50 dark:bg-indigo-950/40 text-indigo-700 dark:text-indigo-400 border-indigo-200 dark:border-indigo-800';
			case 'ON_THE_WAY':
			case 'PICKED_UP':
				return 'bg-cyan-50 dark:bg-cyan-950/40 text-cyan-700 dark:text-cyan-400 border-cyan-200 dark:border-cyan-800';
			case 'DELIVERED':
				return 'bg-emerald-50 dark:bg-emerald-950/40 text-emerald-700 dark:text-emerald-400 border-emerald-200 dark:border-emerald-800';
			case 'CANCELLED':
				return 'bg-rose-50 dark:bg-rose-950/40 text-rose-700 dark:text-rose-400 border-rose-200 dark:border-rose-800';
			default:
				return 'bg-slate-50 dark:bg-slate-950/40 text-slate-700 dark:text-slate-400 border-slate-200 dark:border-slate-800';
		}
	}

	function getStatusLabel(status?: string): string {
		switch ((status || '').toUpperCase()) {
			case 'PENDING':
			case 'PLACED':
				return t('status_placed');
			case 'PREPARING':
				return t('status_preparing');
			case 'CONFIRMED':
				return t('status_confirmed');
			case 'READY':
			case 'READY_FOR_PICKUP':
				return t('status_ready');
			case 'ASSIGNED':
			case 'RIDER_ASSIGNED':
				return t('status_rider_assigned');
			case 'ON_THE_WAY':
			case 'PICKED_UP':
				return t('status_on_the_way');
			case 'DELIVERED':
				return t('status_delivered');
			case 'CANCELLED':
				return t('status_cancelled');
			default:
				return status || '';
		}
	}

	function getPaymentMethodLabel(method?: string): string {
		switch ((method || '').toUpperCase()) {
			case 'BKASH':
				return t('pm_bkash');
			case 'NAGAD':
				return t('pm_nagad');
			case 'ROCKET':
				return t('pm_rocket');
			case 'CARD':
				return t('pm_card');
			case 'WALLET':
				return t('pm_wallet');
			case 'COD':
			case 'CASH':
			default:
				return t('pm_cod');
		}
	}

	function getOrderTypeLabel(type?: string): string {
		switch ((type || '').toUpperCase()) {
			case 'DELIVERY':
				return t('otype_delivery');
			case 'PICKUP':
				return t('otype_pickup');
			case 'DINE_IN':
				return t('otype_dine_in');
			case 'GROCERY_MART':
			case 'MART':
				return t('otype_mart');
			default:
				return type || t('otype_delivery');
		}
	}

</script>

<svelte:head>
	<title>{t('admin_dashboard_title')} | KAZI SuperApp</title>
</svelte:head>

<div class="kz-dash space-y-5 lg:space-y-6 pb-8">
	<!-- Header -->
	<div class="flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
		<div class="min-w-0">
			<p class="text-xs font-semibold uppercase tracking-wider text-slate-500">{t(greetKey)}</p>
			<h1 class="text-2xl lg:text-3xl font-bold text-slate-900 tracking-tight">{t('admin_title_overview')}</h1>
			<p class="mt-1 flex items-center gap-2 text-sm text-slate-500">
				<span class="kz-live-dot" aria-hidden="true"></span>
				<span>{t('admin_overview_subtitle')}</span>
				{#if updatedText}<span class="text-xs text-slate-400">· {t('dash_updated')} {updatedText}</span>{/if}
			</p>
		</div>
		<div class="flex flex-wrap items-center gap-2">
			<Button variant="outline" onclick={() => dash.refresh()} disabled={dash.refreshing || dash.loading} class="h-10 rounded-xl border-slate-200 text-slate-700 gap-2 text-sm font-medium">
				<RefreshCw class="w-4 h-4 {dash.refreshing || dash.loading ? 'animate-spin' : ''}" />
				<span>{t('admin_refresh_data')}</span>
			</Button>
			<a href="/admin/orders">
				<Button class="h-10 rounded-xl bg-primary hover:bg-primary/90 text-primary-foreground gap-2 text-sm font-semibold shadow-sm">
					<ShoppingBag class="w-4 h-4" /><span>{t('admin_view_all_orders')}</span>
				</Button>
			</a>
		</div>
	</div>

	{#if dash.overviewFailed && !data}
		<div class="flex items-center justify-between gap-3 rounded-2xl border border-rose-200 bg-rose-50 p-4 text-sm text-rose-700" role="alert">
			<span class="flex items-center gap-2"><TriangleAlert class="w-4 h-4" />{t('failed_to_load_overview_data')}</span>
			<Button variant="outline" size="sm" onclick={() => dash.refresh()} class="rounded-lg">{t('dash_retry')}</Button>
		</div>
	{:else if dash.partialFailure}
		<div class="flex items-center gap-2 rounded-xl border border-amber-200 bg-amber-50 px-3 py-2 text-xs text-amber-800" role="status">
			<TriangleAlert class="w-3.5 h-3.5" />{t('dash_partial')}
		</div>
	{/if}

	<!-- KPIs -->
	<div class="grid grid-cols-2 xl:grid-cols-4 gap-3 sm:gap-4">
		<StatTile label={t('admin_kpi_total_gmv')} value={data?.total_revenue ? formatPrice(data.total_revenue.raw_number ?? 0) : '—'} icon={Wallet} tone="violet" loading={kpiLoading}
			delta={parseDelta(data?.total_revenue?.change_text, data?.total_revenue?.is_positive)} hint={t('admin_kpi_total_gmv_desc')} series={salesSeries} />
		<StatTile label={t('admin_kpi_commission')} value={data?.platform_commission ? formatPrice(data.platform_commission.raw_number ?? 0) : '—'} icon={TrendingUp} tone="emerald" loading={kpiLoading}
			delta={parseDelta(data?.platform_commission?.change_text, data?.platform_commission?.is_positive)} hint={t('admin_kpi_commission_desc')} />
		<StatTile label={t('admin_kpi_active_stores')} value={data?.active_stores ? formatNumber(data.active_stores.raw_number ?? 0) : '—'} icon={Store} tone="amber" loading={kpiLoading}
			hint={t('admin_kpi_active_stores_desc')} href="/admin/stores" />
		<StatTile label={t('admin_kpi_online_riders')} value={(data?.online_riders ?? data?.online_drivers) ? formatNumber((data?.online_riders ?? data?.online_drivers)!.raw_number ?? 0) : '—'} icon={Bike} tone="cyan" loading={kpiLoading}
			hint={t('admin_kpi_online_riders_desc')} href="/admin/fleet" />
	</div>

	<!-- Trend + Action Center -->
	<div class="grid grid-cols-1 xl:grid-cols-3 gap-4 lg:gap-6">
		<GlassPanel class="xl:col-span-2" title={t('admin_sales_trend_title')} subtitle={t('admin_sales_trend_sub')}>
			{#snippet actions()}
				<Badge variant="outline" class="border-primary/30 text-primary bg-primary/5 text-xs font-semibold">{t('admin_live_database')}</Badge>
			{/snippet}
			<div class="mb-4 grid grid-cols-2 sm:grid-cols-3 gap-3">
				<div class="min-w-0"><div class="text-[10px] sm:text-[11px] uppercase tracking-wider text-slate-500 font-semibold truncate">{t('dash_stat_today_sales')}</div><div class="mt-0.5 text-base sm:text-lg font-extrabold tabular-nums text-slate-900 truncate">{formatPrice(today.sales)}</div></div>
				<div class="min-w-0"><div class="text-[10px] sm:text-[11px] uppercase tracking-wider text-slate-500 font-semibold truncate">{t('dash_stat_today_orders')}</div><div class="mt-0.5 text-base sm:text-lg font-extrabold tabular-nums text-slate-900 truncate">{formatNumber(today.orders)}</div></div>
				<div class="min-w-0 col-span-2 sm:col-span-1"><div class="text-[10px] sm:text-[11px] uppercase tracking-wider text-slate-500 font-semibold truncate">{t('dash_stat_aov')}</div><div class="mt-0.5 text-base sm:text-lg font-extrabold tabular-nums text-slate-900 truncate">{formatPrice(today.aov)}</div></div>
			</div>
			<AreaChart points={chartPoints} formatValue={(n) => formatPrice(n)} formatSecondary={(n) => `${formatNumber(n)} ${t('orders_count_badge')}`} emptyText={t('no_sales_recorded_in_the_last_7_days')} />
		</GlassPanel>
		<ActionCenter counts={dash.actions} loading={dash.loading} />
	</div>

	<SystemHealth courier={data?.courier_banner} security={dash.security} visitors={dash.visitorsNow} />

	<!-- Pipeline + Map -->
	<div class="grid grid-cols-1 xl:grid-cols-2 gap-4 lg:gap-6">
		<OrdersPipeline breakdown={data?.status_breakdown} />
		<LiveMap drivers={dash.fleet} loaded={dash.fleetLoaded} />
	</div>

	<!-- Courier -->
	<GlassPanel title={data?.courier_banner?.provider || t('admin_courier_hub_btn')} subtitle={`${t('admin_courier_last_sync')}: ${data?.courier_banner?.last_synced_at || t('not_synced_yet')}`}>
		{#snippet actions()}
			<Button variant="outline" size="sm" onclick={syncCourier} disabled={syncingCourier} class="h-8 rounded-lg text-xs gap-1.5">
				<RefreshCw class="w-3.5 h-3.5 {syncingCourier ? 'animate-spin' : ''}" />{t('admin_courier_sync_btn')}
			</Button>
			<a href="/admin/courier-hub"><Button size="sm" class="h-8 rounded-lg text-xs bg-primary hover:bg-primary/90 text-primary-foreground">{t('admin_courier_hub_btn')}</Button></a>
		{/snippet}
		<div class="grid grid-cols-2 lg:grid-cols-5 gap-3">
			{#each [
				{ k: 'admin_courier_avail_bal', v: formatPrice(Number(data?.courier_banner?.available_bal ?? 0)), s: 'admin_courier_next_settlement', c: 'text-slate-900', i: Wallet },
				{ k: 'admin_courier_today_bookings', v: formatNumber(data?.courier_banner?.today_bookings ?? 0), s: 'admin_courier_new_consignments', c: 'text-blue-600', i: Receipt },
				{ k: 'admin_courier_in_transit', v: formatNumber(data?.courier_banner?.in_transit ?? 0), s: 'admin_courier_on_the_way', c: 'text-amber-600', i: Truck },
				{ k: 'admin_courier_delivered_today', v: formatNumber(data?.courier_banner?.delivered_today ?? 0), s: 'admin_courier_today_closed', c: 'text-emerald-600', i: CircleCheck },
				{ k: 'admin_courier_net_cod', v: formatPrice(Number(data?.courier_banner?.net_cod_amount ?? 0)), s: 'pm_cod', c: 'text-primary', i: Clock }
			] as m (m.k)}
				<div class="rounded-2xl border border-slate-200/60 bg-slate-50 p-4">
					<div class="text-[11px] font-semibold uppercase tracking-wider text-slate-500">{t(m.k)}</div>
					<div class="mt-2 text-xl font-black tabular-nums {m.c}">{m.v}</div>
					<div class="mt-1 text-[11px] text-slate-500">{t(m.s)}</div>
				</div>
			{/each}
		</div>
	</GlassPanel>

	<AdminWatchlistPanel />

	<div class="grid grid-cols-1 xl:grid-cols-3 gap-4 lg:gap-6">
		<div class="xl:col-span-2"><QuickActions /></div>
		<InsightsPanel orders={data?.recent_orders} />
	</div>

	<!-- Recent Orders Live Table -->
	<Card class="kz-panel rounded-2xl border-slate-200/80 shadow-xs bg-white overflow-hidden">
		<CardHeader class="p-6 border-b border-slate-100 flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
			<div>
				<CardTitle class="text-base font-bold text-slate-900">
					{t('admin_recent_orders_title')}
				</CardTitle>
				<p class="text-xs text-slate-400 mt-0.5">
					{t('admin_recent_orders_sub')}
				</p>
			</div>
			<a href="/admin/orders">
				<Button variant="ghost" class="text-primary hover:bg-primary/5 text-xs font-semibold gap-1.5 h-9 rounded-xl">
					<span>{t('admin_open_pipeline')}</span>
					<ArrowUpRight class="w-4 h-4" />
				</Button>
			</a>
		</CardHeader>
		<div class="overflow-x-auto">
			<Table.Root>
				<Table.Header class="bg-slate-50/70 border-b border-slate-100">
					<Table.Row>
						<Table.Head class="font-bold text-slate-600 text-xs">{t('admin_col_order_no')}</Table.Head>
						<Table.Head class="font-bold text-slate-600 text-xs">{t('admin_col_customer')}</Table.Head>
						<Table.Head class="font-bold text-slate-600 text-xs">{t('admin_col_store_type')}</Table.Head>
						<Table.Head class="font-bold text-slate-600 text-xs">{t('admin_col_total_amount')}</Table.Head>
						<Table.Head class="font-bold text-slate-600 text-xs">{t('admin_col_payment')}</Table.Head>
						<Table.Head class="font-bold text-slate-600 text-xs">{t('admin_col_order_status')}</Table.Head>
						<Table.Head class="font-bold text-slate-600 text-xs text-right">{t('admin_col_action')}</Table.Head>
					</Table.Row>
				</Table.Header>
				<Table.Body>
					{#if data?.recent_orders && data.recent_orders.length > 0}
						{#each data.recent_orders as order}
							<Table.Row class="hover:bg-slate-50/50 transition-colors">
								<!-- Order Number -->
								<Table.Cell class="font-bold text-slate-900 text-xs">
									<a href="/admin/orders/{order.id}" class="text-primary hover:underline flex items-center gap-1">
										<span>{order.order_number}</span>
									</a>
									<span class="text-[10px] text-slate-400 block font-normal">
										{order.created_at ? formatTimeInCountryTz(order.created_at, i18n.locale === 'bn' ? 'bn-BD' : 'en-US', activeTz) : ''}
									</span>
								</Table.Cell>

								<!-- Customer -->
								<Table.Cell class="text-xs">
									<div class="font-semibold text-slate-800">{order.customer_name}</div>
									<div class="text-[10px] text-slate-400">{order.customer_phone}</div>
								</Table.Cell>

								<!-- Restaurant -->
								<Table.Cell class="text-xs text-slate-700">
									<div class="font-medium">{order.restaurant_name || order.merchant_name || t('restaurants')}</div>
									<Badge variant="outline" class="text-[9px] px-1.5 py-0 mt-0.5 border-slate-200 text-slate-500">
										{getOrderTypeLabel(order.order_type)}
									</Badge>
								</Table.Cell>

								<!-- Total -->
								<Table.Cell class="font-extrabold text-slate-900 text-xs">
									{formatPrice(order.grand_total ?? order.total_amount ?? 0)}
								</Table.Cell>

								<!-- Payment -->
								<Table.Cell class="text-xs">
									<span class="inline-flex items-center gap-1 font-medium text-slate-700">
										{getPaymentMethodLabel(order.payment_method)}
									</span>
									<span class="text-[10px] block font-semibold {(order.payment_status || '').toLowerCase() === 'paid' ? 'text-emerald-600' : 'text-amber-600'}">
										{(order.payment_status || '').toLowerCase() === 'paid' ? t('paid') : t('admin_unpaid')}
									</span>
								</Table.Cell>

								<!-- Status -->
								<Table.Cell>
									<span class="inline-block px-2.5 py-1 rounded-full text-[11px] font-semibold border {getStatusBadgeClass(order.status)}">
										{getStatusLabel(order.status)}
									</span>
								</Table.Cell>

								<!-- Action (100% No-Popup full page link) -->
								<Table.Cell class="text-right">
									<Button
										href="/admin/orders/{order.id}"
										variant="outline"
										size="sm"
										class="rounded-xl border-border text-muted-foreground hover:text-primary hover:border-primary h-8 px-2.5 text-xs font-medium"
									>
										<Eye class="w-3.5 h-3.5 mr-1" />
										<span>{t('admin_details')}</span>
									</Button>
								</Table.Cell>
							</Table.Row>
						{/each}
					{:else}
						<Table.Row>
							<Table.Cell colspan={7} class="text-center py-8 text-slate-400 text-xs">
								{t('admin_no_recent_orders')}
							</Table.Cell>
						</Table.Row>
					{/if}
				</Table.Body>
			</Table.Root>
		</div>
	</Card>
</div>
