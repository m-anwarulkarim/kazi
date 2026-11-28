<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { toast } from 'svelte-sonner';
	import { BarChart3, CheckCircle2, Phone, RotateCcw, ShoppingBag, Truck, XCircle } from 'lucide-svelte';
	import { auth } from '$lib/stores/auth.svelte';
	import { t, formatNumber, formatPrice } from '$lib/i18n/index.svelte.js';
	import '$lib/components/admin/viz/viz.css';
	import GlassPanel from '$lib/components/admin/viz/glass-panel.svelte';
	import StatTile from '$lib/components/admin/viz/stat-tile.svelte';
	import DonutChart from '$lib/components/admin/viz/donut-chart.svelte';
	import ActivityHero from '$lib/components/admin/activity/activity-hero.svelte';
	import FilterBar from '$lib/components/admin/activity/filter-bar.svelte';
	import TrendChart from '$lib/components/admin/activity/trend-chart.svelte';
	import HourHeatmap from '$lib/components/admin/activity/hour-heatmap.svelte';
	import OrderFunnel from '$lib/components/admin/activity/order-funnel.svelte';
	import ActivityFeed from '$lib/components/admin/activity/activity-feed.svelte';
	import Leaderboard from '$lib/components/admin/activity/leaderboard.svelte';
	import { ActivityState, filtersFromUrl } from '$lib/components/admin/activity/activity-state.svelte';
	import { delta, entityColor, funnel, series, toCsv } from '$lib/components/admin/activity/activity-metrics';
	import { absoluteTime, typeLabel } from '$lib/components/admin/activity/activity-format';
	import type { Scope } from '$lib/components/admin/activity/activity-types';

	const activityState = new ActivityState(filtersFromUrl(page.url.searchParams), (sp) => {
		const qs = sp.toString();
		void goto(qs ? `?${qs}` : page.url.pathname, { replaceState: true, keepFocus: true, noScroll: true });
	});

	onMount(() => activityState.start());

	const data = $derived(activityState.data);
	const s = $derived(activityState.summary);
	const prev = $derived(data?.previous ?? null);
	const timeline = $derived(data?.timeline ?? []);
	const mine = $derived(activityState.filters.scope === 'my');
	const firstLoad = $derived(activityState.loading && !data);

	const profileName = $derived(auth.user?.full_name?.trim() || t('admin'));
	const profileContact = $derived(auth.user?.email || auth.user?.phone || '');
	const profileRole = $derived((auth.user?.role || 'admin').replace(/_/g, ' ').toUpperCase());
	const rate = $derived(s.orders_created > 0 ? Math.min(100, (s.orders_delivered / s.orders_created) * 100) : null);
	const createdLabel = $derived(mine ? t('act_orders_handled') : t('created'));

	const typeCounts = $derived(Object.fromEntries((data?.by_type ?? []).map((x) => [x.type, x.count])));
	const donut = $derived((data?.by_type ?? []).map((x) => ({ key: x.type, label: typeLabel(x.type), value: x.count, color: entityColor(x.type) })));
	const donutTotal = $derived(donut.reduce((n, x) => n + x.value, 0));

	let exporting = $state(false);
	async function exportCsv() {
		exporting = true;
		try {
			const rows = await activityState.fetchForExport();
			if (rows.length === 0) {
				toast.info(t('no_activity_logs_recorded'));
				return;
			}
			const url = URL.createObjectURL(new Blob([toCsv(rows)], { type: 'text/csv;charset=utf-8' }));
			const a = document.createElement('a');
			a.href = url;
			a.download = `activity-${new Date().toISOString().slice(0, 10)}.csv`;
			a.click();
			URL.revokeObjectURL(url);
			toast.success(t('act_export_done'));
		} catch {
			toast.error(t('failed_to_load_activity_data'));
		} finally {
			exporting = false;
		}
	}
</script>

<svelte:head>
	<title>{t('activity_performance')} | KAZI Admin</title>
</svelte:head>

<div class="kz-dash mx-auto max-w-7xl space-y-5 pb-8 lg:space-y-6">
	<ActivityHero
		name={profileName}
		role={profileRole}
		contact={profileContact}
		scope={activityState.filters.scope}
		onScope={(v: Scope) => activityState.set({ scope: v })}
		{rate}
		rateLabel={t('act_fulfilment')}
	/>

	<FilterBar
		filters={activityState.filters}
		{typeCounts}
		actors={data?.actors ?? []}
		loading={activityState.loading}
		{exporting}
		hasActive={activityState.hasActiveFilters}
		onChange={(patch) => activityState.set(patch)}
		onSearch={(v) => activityState.setSearch(v)}
		onReset={() => activityState.set({ type: '', actor: '', search: '' })}
		onRefresh={() => activityState.load()}
		onExport={exportCsv}
	/>

	{#if activityState.failed && data}
		<div class="rounded-xl border border-amber-200 bg-amber-50 px-3 py-2 text-xs text-amber-800" role="status">{t('dash_partial')}</div>
	{/if}

	<!-- KPIs: each shows change vs the previous period of the same length -->
	<div class="grid grid-cols-2 gap-3 sm:grid-cols-3 sm:gap-4 xl:grid-cols-6">
		<StatTile label={createdLabel} value={formatNumber(s.orders_created)} icon={ShoppingBag} tone="blue" loading={firstLoad}
			delta={delta(s.orders_created, prev?.orders_created)} hint={t('in_selected_range')} series={series(timeline, 'orders')} />
		<StatTile label={t('status_confirmed')} value={formatNumber(s.orders_confirmed)} icon={CheckCircle2} tone="violet" loading={firstLoad}
			delta={delta(s.orders_confirmed, prev?.orders_confirmed)} hint={t('active_completed')} />
		<StatTile label={t('delivered')} value={formatNumber(s.orders_delivered)} icon={Truck} tone="emerald" loading={firstLoad}
			delta={delta(s.orders_delivered, prev?.orders_delivered)} hint={t('completed_deliveries')} />
		<StatTile label={t('cancelled')} value={formatNumber(s.orders_cancelled)} icon={XCircle} tone="rose" loading={firstLoad}
			delta={delta(s.orders_cancelled, prev?.orders_cancelled, true)} hint={t('cancelled_orders')} />
		<StatTile label={t('status_refunded')} value={formatNumber(s.orders_returned)} icon={RotateCcw} tone="amber" loading={firstLoad}
			delta={delta(s.orders_returned, prev?.orders_returned, true)} hint={t('returned_refunded')} />
		<StatTile label={t('calls_verified')} value={formatNumber(s.calls_verified)} icon={Phone} tone="fuchsia" loading={firstLoad}
			delta={delta(s.calls_verified, prev?.calls_verified)} hint={t('logged_call_checks')} />
	</div>

	<!-- Leaderboard: admin/moderator order confirmation ranking -->
	<Leaderboard />

	<div class="grid grid-cols-1 gap-4 xl:grid-cols-3 lg:gap-6">
		<GlassPanel class="xl:col-span-2" title={t('act_trend_title')} subtitle={data?.from ? `${absoluteTime(data.from)} → ${absoluteTime(data.to ?? '')}` : t('act_trend_sub')}>
			{#snippet actions()}
				<span class="hidden rounded-xl bg-emerald-50 px-3 py-1.5 text-xs font-semibold text-emerald-700 sm:inline-flex sm:items-center sm:gap-2">
					<BarChart3 class="h-3.5 w-3.5" />{t('act_revenue')}
					<b class="tabular-nums">{formatPrice(s.total_revenue)}</b>
				</span>
			{/snippet}
			{#if firstLoad}
				<div class="kz-skel h-[260px] w-full"></div>
			{:else}
				<TrendChart points={timeline} activitiesLabel={t('act_activities')} ordersLabel={t('act_orders')} revenueLabel={t('act_revenue')}
					formatMoney={(n) => formatPrice(n)} formatNumber={(n) => formatNumber(n)} emptyText={t('no_timeline_data_available')} />
			{/if}
		</GlassPanel>

		<GlassPanel title={t('act_funnel_title')} subtitle={t('act_funnel_sub')}>
			{#if firstLoad}
				<div class="kz-skel h-40 w-full"></div>
			{:else}
				<OrderFunnel steps={funnel(s)} {createdLabel} />
			{/if}
		</GlassPanel>
	</div>

	<div class="grid grid-cols-1 gap-4 xl:grid-cols-3 lg:gap-6">
		<GlassPanel class="xl:col-span-2" title={t('act_heatmap_title')} subtitle={t('act_heatmap_sub')}>
			{#if firstLoad}
				<div class="kz-skel h-40 w-full"></div>
			{:else}
				<HourHeatmap grid={data?.heatmap} format={(n) => formatNumber(n)} emptyText={t('act_no_data')} unit={t('act_activities').toLowerCase()} />
			{/if}
		</GlassPanel>

		<GlassPanel title={t('act_mix_title')} subtitle={t('act_mix_sub')}>
			{#if firstLoad}
				<div class="kz-skel h-40 w-full"></div>
			{:else if donutTotal === 0}
				<div class="grid h-40 place-items-center text-xs text-slate-500">{t('act_no_data')}</div>
			{:else}
				<div class="flex flex-col items-center gap-5 sm:flex-row xl:flex-col 2xl:flex-row">
					<DonutChart segments={donut} size={132} thickness={15} centerValue={formatNumber(donutTotal)} centerLabel={t('dash_total')} />
					<ul class="w-full flex-1 space-y-1.5 text-xs">
						{#each donut as d (d.key)}
							<li class="flex items-center justify-between gap-2">
								<span class="inline-flex items-center gap-2 text-slate-700"><span class="h-2.5 w-2.5 rounded-full" style="background: {d.color}"></span>{d.label}</span>
								<b class="tabular-nums text-slate-900">{formatNumber(Math.round((d.value / donutTotal) * 100))}%</b>
							</li>
						{/each}
					</ul>
				</div>
			{/if}
		</GlassPanel>
	</div>

	<ActivityFeed
		items={activityState.feed}
		total={data?.total ?? 0}
		title={mine ? t('my_activity_feed') : t('admin_operations_activity_feed')}
		loading={activityState.loading}
		failed={activityState.failed}
		hasMore={activityState.hasMore}
		loadingMore={activityState.loadingMore}
		onMore={() => activityState.loadMore()}
		onRetry={() => activityState.load()}
	/>
</div>
