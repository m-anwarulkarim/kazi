<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { toast } from 'svelte-sonner';
	import { Users, Eye, ShoppingBag, TrendingUp, Radio, Clock, LogOut, Layers } from 'lucide-svelte';
	import { api } from '$lib/api';
	import { i18n, t, formatNumber } from '$lib/i18n/index.svelte.js';
	import { toCsvText, downloadText } from '$lib/utils/csv';
	import '$lib/components/admin/viz/viz.css';
	import GlassPanel from '$lib/components/admin/viz/glass-panel.svelte';
	import StatTile from '$lib/components/admin/viz/stat-tile.svelte';
	import DonutChart from '$lib/components/admin/viz/donut-chart.svelte';
	import AreaChart from '$lib/components/admin/viz/area-chart.svelte';
	import BreakdownList, { type BarRow } from '$lib/components/admin/visitors/breakdown-list.svelte';
	import LiveNow from '$lib/components/admin/visitors/live-now.svelte';
	import VisitorsFunnel from '$lib/components/admin/visitors/visitors-funnel.svelte';
	import VisitorsFilterBar from '$lib/components/admin/visitors/visitors-filter-bar.svelte';
	import VisitorsTable from '$lib/components/admin/visitors/visitors-table.svelte';
	import BlockIpDialog from '$lib/components/admin/visitors/block-ip-dialog.svelte';
	import { VisitorsState, filtersFromUrl, DEFAULT_FILTERS } from '$lib/components/admin/visitors/visitors-state.svelte';
	import { delta, funnelSteps, biggestDrop, formatDuration, DEVICE_COLORS, SOURCE_PALETTE } from '$lib/components/admin/visitors/visitors-metrics';
	import { relativeTime } from '$lib/components/admin/activity/activity-format';
	import type { VisitorEvent } from '$lib/components/admin/visitors/visitors-types';
	import SearchToolbar from '$lib/components/shared/SearchToolbar.svelte';

	const vs = new VisitorsState(filtersFromUrl(new URLSearchParams(page.url.search)), (sp) => {
		const qs = sp.toString();
		void goto(qs ? `?${qs}` : page.url.pathname, { replace: true, reset: false });
	});

	onMount(() => vs.start());

	const s = $derived(vs.stats);
	const ready = $derived(vs.statsLoaded);
	const trend = $derived(s.trend ?? []);
	const hourly = $derived(trend.length > 1 && new Date(trend[1].ts).getTime() - new Date(trend[0].ts).getTime() <= 3_600_000);

	const points = $derived(
		trend.map((p) => {
			const d = new Date(p.ts);
			return {
				label: new Intl.DateTimeFormat(i18n.locale, hourly ? { hour: '2-digit', minute: '2-digit' } : { day: 'numeric', month: 'short' }).format(d),
				sub: hourly ? new Intl.DateTimeFormat(i18n.locale, { day: 'numeric', month: 'short' }).format(d) : undefined,
				value: p.pageviews,
				secondary: p.sessions
			};
		})
	);

	const steps = $derived(funnelSteps(s));
	const worst = $derived(biggestDrop(steps));
	const stepName = (k: string) => t(`vis_step_${k}`);

	const deviceSegments = $derived([
		{ key: 'desktop', label: t('desktop'), value: s.device_breakdown.desktop, color: DEVICE_COLORS.desktop },
		{ key: 'mobile', label: t('mobile'), value: s.device_breakdown.mobile, color: DEVICE_COLORS.mobile },
		{ key: 'tablet', label: t('tablet'), value: s.device_breakdown.tablet, color: DEVICE_COLORS.tablet }
	]);
	const deviceTotal = $derived(deviceSegments.reduce((a, x) => a + x.value, 0));

	const share = (list: { name: string; count: number; percentage: number }[] | undefined): BarRow[] =>
		(list ?? []).map((x) => ({ key: x.name, label: x.name, value: x.count, pct: x.percentage }));
	const sourceRows = $derived<BarRow[]>(
		s.traffic_sources.map((x, i) => ({ key: x.name, label: x.name, value: x.count, pct: x.percentage, color: SOURCE_PALETTE[i % SOURCE_PALETTE.length] }))
	);
	const geoRows = $derived<BarRow[]>(s.geo_locations.map((g) => ({ key: g.name, label: g.name, sub: g.country, value: g.visitors, pct: g.percentage })));
	const entryTotal = $derived((s.entry_pages ?? []).reduce((a, x) => a + x.sessions, 0));
	const entryRows = $derived<BarRow[]>((s.entry_pages ?? []).map((e) => ({ key: e.path, label: e.path, value: e.sessions, pct: entryTotal ? (e.sessions / entryTotal) * 100 : 0 })));
	const maxViews = $derived(Math.max(1, ...s.popular_pages.map((p) => p.views)));
	const pageRows = $derived<BarRow[]>(s.popular_pages.map((p) => ({ key: p.path, label: p.name || p.path, sub: p.path, value: p.views, pct: (p.views / maxViews) * 100 })));

	const prev = $derived(s.previous);
	const seriesOf = (pick: 'pageviews' | 'sessions') => trend.map((p) => p[pick]);

	// IP block / unblock (confirm dialog, reason required for block)
	let dialogOpen = $state(false);
	let target = $state<VisitorEvent | null>(null);
	let busyIp = $state<string | null>(null);

	function askToggle(v: VisitorEvent) {
		target = v;
		dialogOpen = true;
	}

	async function confirmToggle(reason: string) {
		const v = target;
		if (!v || busyIp) return;
		busyIp = v.ip_address;
		try {
			if (v.is_blocked) {
				const res = await api.delete(`/admin/security/blocked-ips/by-ip?ip=${encodeURIComponent(v.ip_address)}`);
				if (!res.success) return void toast.error(res.message || t('failed_to_unblock_ip'));
				toast.success(t('vis_unblocked_ok', { ip: v.ip_address }));
			} else {
				const res = await api.post('/admin/security/blocked-ips', { ip_address: v.ip_address, block_type: 'Manual', reason });
				if (!res.success) return void toast.error(res.message || t('failed_to_block_ip'));
				toast.success(t('vis_blocked_ok', { ip: v.ip_address }));
			}
			dialogOpen = false;
			await vs.loadEvents({ silent: true });
		} catch {
			toast.error(t('could_not_connect_to_server'));
		} finally {
			busyIp = null;
		}
	}

	let exporting = $state(false);
	async function exportCsv() {
		if (exporting) return;
		exporting = true;
		try {
			const rows = await vs.fetchForExport();
			if (rows.length === 0) return void toast.error(t('no_visitor_logs_recorded_yet'));
			const header = [t('time'), t('page_event'), t('ip_address'), t('device_browser'), t('location'), t('source')];
			const body = rows.map((r) => [r.created_at, r.path_url, r.ip_address, `${r.device_type} ${r.browser} ${r.os}`.trim(), r.location, r.traffic_source]);
			downloadText(`visitors-${vs.filters.range}.csv`, toCsvText(header, body));
		} catch {
			toast.error(t('vis_export_failed'));
		} finally {
			exporting = false;
		}
	}

	const sourceOptions = $derived(s.traffic_sources.map((x) => x.name));
	const busy = $derived(vs.eventsLoading);

	let searchQuery = $state('');
	const filteredEvents = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		if (!q) return vs.events;
		return vs.events.filter(
			(ev) =>
				(ev.id ?? '').toLowerCase().includes(q) ||
				(ev.path_url ?? '').toLowerCase().includes(q) ||
				(ev.path_name ?? '').toLowerCase().includes(q) ||
				(ev.ip_address ?? '').toLowerCase().includes(q) ||
				(ev.browser ?? '').toLowerCase().includes(q) ||
				(ev.os ?? '').toLowerCase().includes(q) ||
				(ev.device_type ?? '').toLowerCase().includes(q) ||
				(ev.location ?? '').toLowerCase().includes(q) ||
				(ev.traffic_source ?? '').toLowerCase().includes(q) ||
				(ev.is_blocked ? 'blocked' : 'active').includes(q)
		);
	});
</script>

<svelte:head><title>{t('visitor_traffic_analytics')}</title></svelte:head>

<div class="space-y-5 p-4 sm:p-6">
	<header class="flex flex-wrap items-end justify-between gap-3">
		<div>
			<h1 class="flex items-center gap-2 text-2xl font-extrabold text-slate-900">
				{t('visitor_traffic_analytics')}
				<span class="kz-live-dot" aria-hidden="true"></span>
			</h1>
			<p class="mt-1 text-sm text-slate-500">{t('realtime_storefront_visitor_sessions_conversion_fu')}</p>
		</div>
		{#if vs.lastUpdated}
			<p class="text-xs text-slate-500">{t('vis_updated', { time: relativeTime(vs.lastUpdated.toISOString()) })}</p>
		{/if}
	</header>

	<VisitorsFilterBar
		filters={vs.filters}
		sources={sourceOptions}
		{busy}
		{exporting}
		hasActive={vs.hasActiveFilters}
		onChange={(p) => vs.set(p)}
		onSearch={(v) => vs.setSearch(v)}
		onReset={() => vs.set({ search: DEFAULT_FILTERS.search, device: '', source: '', blocked: '' })}
		onRefresh={() => vs.refresh()}
		onExport={exportCsv}
	/>

	{#if vs.statsFailed && !ready}
		<p class="rounded-2xl border border-rose-200 bg-rose-50 p-4 text-sm text-rose-700">{t('failed_to_load_visitor_analytics')}</p>
	{/if}

	<section class="grid grid-cols-2 gap-3 sm:gap-4 xl:grid-cols-5" aria-label={t('vis_kpis')}>
		<StatTile label={t('live_online_5m')} value={formatNumber(s.live_online_count)} icon={Radio} tone="emerald" hint={t('distinct_human_sessions_in_the_last_5_min')} loading={!ready} />
		<StatTile label={t('unique_visitors')} value={formatNumber(s.unique_visitors_count)} icon={Users} tone="violet" delta={delta(s.unique_visitors_count, prev?.unique_visitors)} series={seriesOf('sessions')} loading={!ready} />
		<StatTile label={t('total_pageviews')} value={formatNumber(s.pageviews_count)} icon={Eye} tone="cyan" delta={delta(s.pageviews_count, prev?.pageviews)} series={seriesOf('pageviews')} loading={!ready} />
		<StatTile label={t('orders_placed')} value={formatNumber(s.orders_placed ?? 0)} icon={ShoppingBag} tone="amber" delta={delta(s.orders_placed ?? 0, prev?.orders)} loading={!ready} />
		<StatTile label={t('conversion_rate')} value={`${formatNumber(s.conversion_rate_pct)}%`} icon={TrendingUp} tone="fuchsia" delta={delta(s.conversion_rate_pct, prev?.conversion_rate_pct)} loading={!ready} />
	</section>

	<div class="grid gap-4 xl:grid-cols-3">
		<GlassPanel class="xl:col-span-2" title={t('vis_trend')} subtitle={hourly ? t('vis_trend_hourly') : t('vis_trend_daily')}>
			{#if !ready}
				<div class="kz-skel h-60 rounded-xl"></div>
			{:else}
				<div class="mb-2 flex items-center gap-4 text-[11px] text-slate-600">
					<span class="inline-flex items-center gap-1.5"><i class="h-2 w-2 rounded-full" style="background: var(--kz-accent, #5b4dff)"></i>{t('page_views')}</span>
					<span class="inline-flex items-center gap-1.5"><i class="h-2 w-2 rounded-full" style="background: var(--kz-accent-2, #06b6d4)"></i>{t('sessions')}</span>
				</div>
				<AreaChart {points} formatValue={(n) => formatNumber(n)} formatSecondary={(n) => formatNumber(n)} emptyText={t('no_pageviews_recorded_yet')} />
			{/if}
		</GlassPanel>

		<GlassPanel title={t('vis_live_now')} subtitle={t('distinct_human_sessions_in_the_last_5_min')}>
			<LiveNow visitors={s.live_now ?? []} />
		</GlassPanel>
	</div>

	<div class="grid gap-4 lg:grid-cols-3">
		<GlassPanel class="lg:col-span-2" title={t('ecommerce_conversion_funnel')} subtitle={t('real_shopper_journey_from_pageview_to_completed_or')}>
			{#if !ready}
				<div class="kz-skel h-56 rounded-xl"></div>
			{:else}
				<VisitorsFunnel {steps} />
				{#if worst}
					<p class="mt-4 rounded-xl border border-amber-200 bg-amber-50 p-3 text-xs text-amber-800">
						{t('vis_biggest_drop', { step: stepName(worst.key), pct: formatNumber(Math.round(worst.drop ?? 0)) })}
					</p>
				{/if}
			{/if}
		</GlassPanel>

		<GlassPanel title={t('vis_engagement')}>
			<dl class="space-y-4">
				<div class="flex items-center gap-3">
					<span class="kz-tile-icon kz-tone-violet grid h-10 w-10 place-items-center rounded-2xl text-white"><Clock class="h-5 w-5" /></span>
					<div><dt class="text-[11px] uppercase tracking-wider text-slate-500">{t('vis_avg_session')}</dt><dd class="text-xl font-extrabold tabular-nums text-slate-900">{formatDuration(s.engagement?.avg_session_sec ?? 0)}</dd></div>
				</div>
				<div class="flex items-center gap-3">
					<span class="kz-tile-icon kz-tone-rose grid h-10 w-10 place-items-center rounded-2xl text-white"><LogOut class="h-5 w-5" /></span>
					<div><dt class="text-[11px] uppercase tracking-wider text-slate-500">{t('vis_bounce')}</dt><dd class="text-xl font-extrabold tabular-nums text-slate-900">{formatNumber(s.engagement?.bounce_pct ?? 0)}%</dd></div>
				</div>
				<div class="flex items-center gap-3">
					<span class="kz-tile-icon kz-tone-cyan grid h-10 w-10 place-items-center rounded-2xl text-white"><Layers class="h-5 w-5" /></span>
					<div><dt class="text-[11px] uppercase tracking-wider text-slate-500">{t('vis_pages_per_session')}</dt><dd class="text-xl font-extrabold tabular-nums text-slate-900">{formatNumber(s.engagement?.pages_per_session ?? 0)}</dd></div>
				</div>
			</dl>
		</GlassPanel>
	</div>

	<div class="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
		<GlassPanel title={t('device_browser_analytics')} subtitle={t('ratio_of_mobile_vs_desktop_users')}>
			<div class="flex flex-col items-center gap-4 sm:flex-row">
				<DonutChart segments={deviceSegments} centerValue={formatNumber(deviceTotal)} centerLabel={t('sessions')} />
				<ul class="w-full space-y-2 text-xs">
					{#each deviceSegments as d (d.key)}
						<li class="flex items-center justify-between gap-2"><span class="inline-flex items-center gap-2 font-semibold text-slate-700"><i class="h-2.5 w-2.5 rounded-full" style="background: {d.color}"></i>{d.label}</span><b class="tabular-nums text-slate-900">{formatNumber(d.value)}</b></li>
					{/each}
				</ul>
			</div>
		</GlassPanel>
		<GlassPanel title={t('vis_browsers')}><BreakdownList rows={share(s.browsers)} emptyText={t('no_visitor_locations_recorded_yet')} loading={!ready} /></GlassPanel>
		<GlassPanel title={t('vis_os')}><BreakdownList rows={share(s.os_list)} emptyText={t('no_visitor_locations_recorded_yet')} loading={!ready} /></GlassPanel>
		<GlassPanel title={t('traffic_sources_referrers')} subtitle={t('where_visitors_are_entering_your_store_from')}><BreakdownList rows={sourceRows} emptyText={t('no_traffic_sources_recorded_yet')} loading={!ready} /></GlassPanel>
		<GlassPanel title={t('visitor_locations')}><BreakdownList rows={geoRows} emptyText={t('no_visitor_locations_recorded_yet')} loading={!ready} /></GlassPanel>
		<GlassPanel title={t('vis_entry_pages')}><BreakdownList rows={entryRows} emptyText={t('no_pageviews_recorded_yet')} loading={!ready} /></GlassPanel>
	</div>

	<GlassPanel title={t('popular_pages')}><BreakdownList rows={pageRows} emptyText={t('no_pageviews_recorded_yet')} loading={!ready} /></GlassPanel>

	<GlassPanel title={t('realtime_visitor_logs')} bodyClass="p-0">
		<div class="border-b border-slate-200/70 p-3 sm:px-5">
			<SearchToolbar
				bind:value={searchQuery}
				placeholder="Search visitor logs by IP, page, device, browser, location, or source..."
				compact
				resultCount={filteredEvents.length}
				totalCount={vs.events.length}
			/>
		</div>
		{#if !vs.eventsLoading && filteredEvents.length === 0 && searchQuery.trim().length > 0}
			<div class="p-10 text-center space-y-2">
				<p class="text-sm font-semibold text-slate-700">No matching visitor logs found</p>
				<p class="text-xs text-slate-500">Try a different search term or clear your search.</p>
				<button
					type="button"
					onclick={() => (searchQuery = '')}
					class="mt-1 inline-flex h-8 cursor-pointer items-center rounded-xl border border-slate-200 bg-white px-3.5 text-xs font-semibold text-slate-700 hover:bg-slate-50"
				>
					Clear search
				</button>
			</div>
		{:else}
			<VisitorsTable
				rows={filteredEvents}
				total={vs.total}
				loading={vs.eventsLoading}
				failed={vs.eventsFailed}
				hasMore={vs.hasMore}
				loadingMore={vs.loadingMore}
				{busyIp}
				onToggleBlock={askToggle}
				onLoadMore={() => vs.loadMore()}
				onRetry={() => vs.loadEvents()}
			/>
		{/if}
	</GlassPanel>
</div>

<BlockIpDialog bind:open={dialogOpen} ip={target?.ip_address ?? ''} unblock={!!target?.is_blocked} busy={!!busyIp} onConfirm={confirmToggle} />
