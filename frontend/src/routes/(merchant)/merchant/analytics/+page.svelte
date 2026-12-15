<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { toast } from 'svelte-sonner';
	import { i18n, formatNumber, t} from '$lib/i18n/index.svelte.js';
	import { country } from '$lib/stores/country.svelte';
	import { merchantStore } from '../_lib/merchant.svelte';
	import { pickVerticalText } from '$lib/config/merchant-vertical-config';
	import FilterDropdown from '$lib/components/admin/FilterDropdown.svelte';
	import {
		BarChart3,
		TrendingUp,
		ShoppingCart,
		Clock,
		Users,
		CheckCircle2,
		XCircle,
		Download,
		RotateCw,
		Calendar,
		Award,
		Wallet,
		Flame
	} from 'lucide-svelte';

	interface AnalyticsSummary {
		today_orders: number;
		today_revenue: number;
		today_avg_order: number;
		week_orders: number;
		week_revenue: number;
		month_orders: number;
		month_revenue: number;
		total_orders: number;
		total_revenue: number;
		overall_avg_order: number;
		avg_prep_time: number;
		repeat_customer_pct: number;
		unique_customers: number;
		repeat_customers: number;
		active_orders: number;
		cancelled_orders: number;
		completion_rate: number;
		cancellation_rate: number;
		period_days: number;
		period_orders: number;
		period_revenue: number;
		period_avg_order: number;
		period_cancelled: number;
	}

	interface TopItem {
		product_id: string;
		product_name: string;
		quantity: number;
		revenue: number; // paisa
	}

	interface RevenuePoint {
		date: string;
		revenue: number; // paisa
		orders: number;
	}

	interface PeakHour {
		hour: number;
		order_count: number;
	}

	let loading = $state(true);
	let summary = $state<AnalyticsSummary | null>(null);
	let topItems = $state<TopItem[]>([]);
	let revenueChart = $state<RevenuePoint[]>([]);
	let peakHours = $state<PeakHour[]>([]);
	let chartDays = $state(30);

	function minorFactor(): number {
		return country.current.config?.minor_units_per_major ?? 100;
	}

	function activeCurrency(): string {
		return (country.currencyCode || i18n.currency || 'USD').toUpperCase();
	}

	function paisa(amount?: number | null): string {
		const major = Number(amount || 0) / minorFactor();
		return i18n.formatPrice(major, activeCurrency());
	}

	function paisaNumber(amount?: number | null): string {
		return (Number(amount || 0) / minorFactor()).toFixed(2);
	}

	function fmtPct(val?: number | null): string {
		return formatNumber(Number(val || 0).toFixed(1)) + '%';
	}

	async function loadAll() {
		loading = true;
		try {
			const [sRes, tRes, rRes, pRes] = await Promise.all([
				api.get<AnalyticsSummary>(`/restaurants/my/analytics?days=${chartDays}`),
				api.get<TopItem[]>(`/restaurants/my/analytics/top-items?days=${chartDays}`),
				api.get<RevenuePoint[]>(`/restaurants/my/analytics/revenue-chart?days=${chartDays}`),
				api.get<PeakHour[]>(`/restaurants/my/analytics/peak-hours?days=${chartDays}`)
			]);
			if (sRes.success && sRes.data) summary = sRes.data;
			if (tRes.success) topItems = Array.isArray(tRes.data) ? tRes.data : [];
			if (rRes.success) revenueChart = Array.isArray(rRes.data) ? rRes.data : [];
			if (pRes.success) peakHours = Array.isArray(pRes.data) ? pRes.data : [];
		} catch {
			toast.error(
				t('failed_to_load_analytics_data')
			);
		} finally {
			loading = false;
		}
	}

	function escapeCsv(val: unknown): string {
		const str = String(val ?? '');
		if (/[",\n\r]/.test(str)) {
			return '"' + str.replace(/"/g, '""') + '"';
		}
		return str;
	}

	function downloadCsvReport() {
		if (!summary) {
			toast.error(
				t('no_data_available_to_download')
			);
			return;
		}

		const rows: string[][] = [];
		const todayStr = new Date().toISOString().slice(0, 10);
		const cur = activeCurrency();

		rows.push(['KAZI Merchant Analytics Report', `Period: Last ${chartDays} days`, `Exported: ${todayStr}`]);
		rows.push([]);
		rows.push(['=== KPI SUMMARY ===']);
		rows.push(['Metric', 'Value']);
		rows.push(['Today Delivered Orders', String(summary.today_orders)]);
		rows.push([`Today Revenue (${cur})`, paisaNumber(summary.today_revenue)]);
		rows.push([`Last ${chartDays} Days Orders`, String(summary.period_orders)]);
		rows.push([`Last ${chartDays} Days Revenue (${cur})`, paisaNumber(summary.period_revenue)]);
		rows.push([`Last ${chartDays} Days Avg Order (${cur})`, paisaNumber(summary.period_avg_order)]);
		rows.push([`Last ${chartDays} Days Cancelled`, String(summary.period_cancelled)]);
		rows.push(['This Week Orders', String(summary.week_orders)]);
		rows.push([`This Week Revenue (${cur})`, paisaNumber(summary.week_revenue)]);
		rows.push(['This Month Orders', String(summary.month_orders)]);
		rows.push([`This Month Revenue (${cur})`, paisaNumber(summary.month_revenue)]);
		rows.push(['Lifetime Delivered Orders', String(summary.total_orders)]);
		rows.push([`Lifetime Revenue (${cur})`, paisaNumber(summary.total_revenue)]);
		rows.push([`Avg Order Value (${cur})`, paisaNumber(summary.overall_avg_order || summary.today_avg_order)]);
		rows.push(['Completion Rate (%)', Number(summary.completion_rate || 0).toFixed(1)]);
		rows.push(['Cancellation Rate (%)', Number(summary.cancellation_rate || 0).toFixed(1)]);
		rows.push(['Active Orders', String(summary.active_orders)]);
		rows.push(['Total Cancelled Orders', String(summary.cancelled_orders)]);
		rows.push([pickVerticalText(merchantStore.verticalConfig.orderLabels.prepTimeMetric, i18n.isBangla), Number(summary.avg_prep_time || 0).toFixed(1)]);
		rows.push(['Repeat Customer (%)', Number(summary.repeat_customer_pct || 0).toFixed(1)]);
		rows.push(['Repeat / Unique Customers', `${summary.repeat_customers} / ${summary.unique_customers}`]);

		rows.push([]);
		rows.push(['=== DAILY REVENUE CHART ===']);
		rows.push(['Date', 'Orders', `Revenue (${cur})`]);
		for (const pt of revenueChart) {
			rows.push([pt.date, String(pt.orders), paisaNumber(pt.revenue)]);
		}

		rows.push([]);
		rows.push(['=== TOP SELLING ITEMS ===']);
		rows.push(['Rank', 'Product Name', 'Quantity Sold', `Revenue (${cur})`]);
		topItems.forEach((item, idx) => {
			rows.push([String(idx + 1), item.product_name, String(item.quantity), paisaNumber(item.revenue)]);
		});

		const csvContent = '\uFEFF' + rows.map((r) => r.map(escapeCsv).join(',')).join('\r\n');
		const blob = new Blob([csvContent], { type: 'text/csv;charset=utf-8;' });
		const url = URL.createObjectURL(blob);
		const a = document.createElement('a');
		a.href = url;
		a.download = `kazi-merchant-analytics-${chartDays}d-${todayStr}.csv`;
		document.body.appendChild(a);
		a.click();
		document.body.removeChild(a);
		URL.revokeObjectURL(url);
		toast.success(
			t('csv_report_download_started')
		);
	}

	onMount(loadAll);

	let maxRevenue = $derived(Math.max(...revenueChart.map((r) => r.revenue), 1));
	let maxPeakOrders = $derived(Math.max(...peakHours.map((h) => h.order_count), 1));
	let avgOrderVal = $derived(summary ? summary.overall_avg_order || summary.today_avg_order : 0);
</script>

<div class="space-y-6">
	<!-- Header -->
	<div class="flex flex-wrap items-center justify-between gap-4 pb-4 border-b border-border/80">
		<div>
			<h1 class="text-xl sm:text-2xl font-black text-foreground tracking-tight flex items-center gap-2">
				<BarChart3 class="w-6 h-6 text-primary" />
				<span>{t('analytics_sales_report')}</span>
			</h1>
			<p class="text-xs text-muted-foreground mt-0.5">
				{t('sales_delivered_revenue_customer_retention_kitchen')}
			</p>
		</div>

		<div class="flex items-center gap-2 flex-wrap">
			<FilterDropdown
				value={String(chartDays)}
				options={[
					{ value: '7', label: t('last_7_days') },
					{ value: '30', label: t('last_30_days') },
					{ value: '90', label: t('last_90_days') }
				]}
				showAllOption={false}
				searchable={false}
				icon={Calendar}
				widthClass="w-40"
				menuWidthClass="w-48"
				onchange={(val) => {
					chartDays = Number(val) || 30;
					void loadAll();
				}}
			/>

			<Button
				variant="outline"
				size="sm"
				onclick={downloadCsvReport}
				disabled={loading || !summary}
				class="rounded-xl border-border text-foreground hover:bg-muted h-9 gap-1.5 text-xs font-bold cursor-pointer"
			>
				<Download class="w-3.5 h-3.5 text-primary" />
				<span>{t('download_csv')}</span>
			</Button>

			<Button
				variant="outline"
				size="sm"
				onclick={loadAll}
				disabled={loading}
				class="rounded-xl border-border text-foreground hover:bg-muted h-9 gap-1.5 text-xs font-bold cursor-pointer"
			>
				<RotateCw class="w-3.5 h-3.5 {loading ? 'animate-spin text-primary' : ''}" />
				<span>{t('refresh')}</span>
			</Button>
		</div>
	</div>

	{#if loading}
		<div class="flex flex-col items-center justify-center py-24 bg-background rounded-2xl border border-border/80">
			<div class="w-9 h-9 border-4 border-primary border-t-transparent rounded-full animate-spin mb-3"></div>
			<p class="text-xs font-semibold text-muted-foreground">
				{t('loading_analytics_data')}
			</p>
		</div>
	{:else if !summary}
		<div class="p-16 rounded-2xl border border-border/80 bg-background text-center space-y-3">
			<BarChart3 class="w-12 h-12 text-muted-foreground mx-auto" />
			<p class="text-base font-bold text-foreground">
				{t('no_analytics_data_found')}
			</p>
			<Button variant="outline" size="sm" onclick={loadAll} class="rounded-xl text-xs cursor-pointer">
				{t('try_again_95')}
			</Button>
		</div>
	{:else}
		<!-- Top 4 KPI Cards -->
		<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
			<!-- 1. Today -->
			<div class="bg-background rounded-2xl border border-border/80 p-5 space-y-2.5 shadow-xs">
				<div class="flex items-center justify-between">
					<span class="text-xs font-bold text-muted-foreground">
						{t('todays_delivery_revenue')}
					</span>
					<div class="w-9 h-9 rounded-xl bg-blue-50 text-blue-600 flex items-center justify-center">
						<ShoppingCart class="w-4 h-4" />
					</div>
				</div>
				<p class="text-2xl font-black text-foreground font-mono">{paisa(summary.today_revenue)}</p>
				<div class="flex items-center justify-between text-[11px]">
					<Badge class="bg-blue-50 text-blue-700 border-blue-200 text-[10px] font-bold">
						{formatNumber(summary.today_orders)} {t('delivered')}
					</Badge>
					<span class="text-muted-foreground font-mono">
						{t('avg')} {paisa(summary.today_avg_order)}
					</span>
				</div>
			</div>

			<!-- 2. Selected Period -->
			<div class="bg-background rounded-2xl border border-violet-200/80 p-5 space-y-2.5 shadow-xs">
				<div class="flex items-center justify-between">
					<span class="text-xs font-bold text-primary">
						{t('period_revenue')}
					</span>
					<div class="w-9 h-9 rounded-xl bg-violet-50 text-primary flex items-center justify-center">
						<Calendar class="w-4 h-4" />
					</div>
				</div>
				<p class="text-2xl font-black text-foreground font-mono">{paisa(summary.period_revenue)}</p>
				<div class="flex items-center justify-between text-[11px]">
					<Badge class="bg-violet-50 text-primary border-violet-200 text-[10px] font-bold">
						{t('ui_last_days', { p0: chartDays })}
					</Badge>
					<span class="text-muted-foreground font-bold">
						{formatNumber(summary.period_orders)} {t('orders_count_badge')}
					</span>
				</div>
			</div>

			<!-- 3. Monthly -->
			<div class="bg-background rounded-2xl border border-border/80 p-5 space-y-2.5 shadow-xs">
				<div class="flex items-center justify-between">
					<span class="text-xs font-bold text-muted-foreground">
						{t('monthly_delivered_revenue')}
					</span>
					<div class="w-9 h-9 rounded-xl bg-emerald-50 text-emerald-600 flex items-center justify-center">
						<TrendingUp class="w-4 h-4" />
					</div>
				</div>
				<p class="text-2xl font-black text-foreground font-mono">{paisa(summary.month_revenue)}</p>
				<div class="flex items-center justify-between text-[11px]">
					<Badge class="bg-emerald-50 text-emerald-700 border-emerald-200 text-[10px] font-bold">
						{t('this_month')}
					</Badge>
					<span class="text-muted-foreground font-bold">
						{formatNumber(summary.month_orders)} {t('orders_count_badge')}
					</span>
				</div>
			</div>

			<!-- 4. Lifetime Total -->
			<div class="bg-background rounded-2xl border border-border/80 p-5 space-y-2.5 shadow-xs">
				<div class="flex items-center justify-between">
					<span class="text-xs font-bold text-muted-foreground">
						{t('lifetime_delivered_revenue')}
					</span>
					<div class="w-9 h-9 rounded-xl bg-amber-50 text-amber-600 flex items-center justify-center">
						<Award class="w-4 h-4" />
					</div>
				</div>
				<p class="text-2xl font-black text-foreground font-mono">{paisa(summary.total_revenue)}</p>
				<div class="flex items-center justify-between text-[11px]">
					<Badge class="bg-amber-50 text-amber-700 border-amber-200 text-[10px] font-bold">
						{t('lifetime')}
					</Badge>
					<span class="text-muted-foreground font-bold">
						{formatNumber(summary.total_orders)} {t('orders_count_badge')}
					</span>
				</div>
			</div>
		</div>

		<!-- Secondary Operations Strip (6 Cards: 2x3 / 3x2) -->
		<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3.5">
			<!-- Avg Order Value -->
			<div class="bg-background rounded-2xl border border-border/80 p-4 flex items-center justify-between gap-3">
				<div>
					<p class="text-[11px] font-bold text-muted-foreground">
						{t('mcop_metric_aov')}
					</p>
					<p class="text-xl font-black text-foreground font-mono mt-0.5">{paisa(avgOrderVal)}</p>
					<p class="text-[11px] text-muted-foreground mt-0.5">
						{t('ui_last_days_avg', { p0: chartDays })} {paisa(summary.period_avg_order)}
					</p>
				</div>
				<div class="w-10 h-10 rounded-xl bg-indigo-50 text-indigo-600 flex items-center justify-center shrink-0">
					<Wallet class="w-5 h-5" />
				</div>
			</div>

			<!-- Completion Rate + Active/Cancelled -->
			<div class="bg-background rounded-2xl border border-border/80 p-4 flex items-center justify-between gap-3">
				<div>
					<p class="text-[11px] font-bold text-muted-foreground">
						{t('completion_rate')}
					</p>
					<p class="text-xl font-black text-emerald-600 font-mono mt-0.5">
						{fmtPct(summary.completion_rate)}
					</p>
					<p class="text-[11px] text-muted-foreground mt-0.5">
						{t('active_96')} <b class="text-foreground">{formatNumber(summary.active_orders)}</b> · {t('cancelled_97')}
						<b class="text-rose-600">{formatNumber(summary.cancelled_orders)}</b>
					</p>
				</div>
				<div class="w-10 h-10 rounded-xl bg-emerald-50 text-emerald-600 flex items-center justify-center shrink-0">
					<CheckCircle2 class="w-5 h-5" />
				</div>
			</div>

			<!-- Avg Prep Time -->
			<div class="bg-background rounded-2xl border border-border/80 p-4 flex items-center justify-between gap-3">
				<div>
					<p class="text-[11px] font-bold text-muted-foreground">
						{pickVerticalText(merchantStore.verticalConfig.orderLabels.prepTimeMetric, i18n.isBangla)}
					</p>
					<p class="text-xl font-black text-foreground font-mono mt-0.5">
						{formatNumber(Number(summary.avg_prep_time || 0).toFixed(1))} {t('mins_98')}
					</p>
					<p class="text-[11px] text-muted-foreground mt-0.5">
						{pickVerticalText(merchantStore.verticalConfig.orderLabels.dispatchSpeedLabel, i18n.isBangla)}
					</p>
				</div>
				<div class="w-10 h-10 rounded-xl bg-amber-50 text-amber-600 flex items-center justify-center shrink-0">
					<Clock class="w-5 h-5" />
				</div>
			</div>

			<!-- Repeat Customers -->
			<div class="bg-background rounded-2xl border border-border/80 p-4 flex items-center justify-between gap-3">
				<div>
					<p class="text-[11px] font-bold text-muted-foreground">
						{t('repeat_customers')}
					</p>
					<p class="text-xl font-black text-primary font-mono mt-0.5">
						{fmtPct(summary.repeat_customer_pct)}
					</p>
					<p class="text-[11px] text-muted-foreground mt-0.5">
						{formatNumber(summary.repeat_customers)} / {formatNumber(summary.unique_customers)} {t('customers')}
					</p>
				</div>
				<div class="w-10 h-10 rounded-xl bg-violet-50 text-primary flex items-center justify-center shrink-0">
					<Users class="w-5 h-5" />
				</div>
			</div>

			<!-- Weekly Delivered -->
			<div class="bg-background rounded-2xl border border-border/80 p-4 flex items-center justify-between gap-3">
				<div>
					<p class="text-[11px] font-bold text-muted-foreground">
						{t('this_week_revenue')}
					</p>
					<p class="text-xl font-black text-foreground font-mono mt-0.5">{paisa(summary.week_revenue)}</p>
					<p class="text-[11px] text-muted-foreground mt-0.5">
						{formatNumber(summary.week_orders)} {t('delivered_orders')}
					</p>
				</div>
				<div class="w-10 h-10 rounded-xl bg-sky-50 text-sky-600 flex items-center justify-center shrink-0">
					<TrendingUp class="w-5 h-5" />
				</div>
			</div>

			<!-- Cancellation Rate -->
			<div class="bg-background rounded-2xl border border-border/80 p-4 flex items-center justify-between gap-3">
				<div>
					<p class="text-[11px] font-bold text-muted-foreground">
						{t('cancellation_rate')}
					</p>
					<p class="text-xl font-black text-rose-600 font-mono mt-0.5">
						{fmtPct(summary.cancellation_rate)}
					</p>
					<p class="text-[11px] text-muted-foreground mt-0.5">
						{t('ui_cancelled_in_last_days', { p0: chartDays, p1: summary.period_cancelled })}
					</p>
				</div>
				<div class="w-10 h-10 rounded-xl bg-rose-50 text-rose-600 flex items-center justify-center shrink-0">
					<XCircle class="w-5 h-5" />
				</div>
			</div>
		</div>

		<!-- Revenue Chart (Bar) -->
		<div class="bg-background rounded-2xl border border-border/80 p-5 shadow-xs">
			<div class="flex items-center justify-between gap-2 mb-4">
				<div>
					<h3 class="text-sm font-black text-foreground">
						{t('daily_revenue_chart')}
					</h3>
					<p class="text-[11px] text-muted-foreground">
						{t('ui_delivered_orders_earnings_for_last_days', { p0: chartDays })}
					</p>
				</div>
				<Badge class="bg-muted text-muted-foreground border-border text-[10px] font-mono">
					{formatNumber(revenueChart.length)} {t('days_99')}
				</Badge>
			</div>

			{#if revenueChart.length === 0}
				<div class="py-12 px-4 rounded-xl border border-dashed border-border bg-muted/50 text-center space-y-2">
					<BarChart3 class="w-9 h-9 text-muted-foreground mx-auto" />
					<p class="text-xs font-bold text-muted-foreground">
						{t('ui_no_delivered_revenue_recorded_in_the_last_', { p0: chartDays })}
					</p>
					<p class="text-[11px] text-muted-foreground">
						{t('daily_trends_will_appear_here_once_orders_are_deli')}
					</p>
				</div>
			{:else}
				<div class="flex items-end gap-2 h-52 overflow-x-auto pb-1">
					{#each revenueChart as point (point.date)}
						{@const pct = Math.max(Math.round((point.revenue / maxRevenue) * 100), 6)}
						<div
							class="flex flex-col items-center justify-end gap-1 min-w-[40px] flex-1 h-full group"
							title="{point.date}: {paisa(point.revenue)} ({formatNumber(point.orders)} {t('orders_count_badge')})"
						>
							<span class="text-[9px] text-muted-foreground font-mono whitespace-nowrap">
								{paisa(point.revenue)}
							</span>
							<div class="w-full flex-1 flex items-end">
								<div
									class="w-full bg-gradient-to-t from-primary to-indigo-400 group-hover:from-[#4838F5] group-hover:to-violet-400 rounded-t-md transition-all"
									style="height: {pct}%"
								></div>
							</div>
							<span class="text-[9px] text-muted-foreground font-mono">{point.date.slice(5)}</span>
							<span class="text-[8px] text-muted-foreground">{formatNumber(point.orders)}{''}</span>
						</div>
					{/each}
				</div>
			{/if}
		</div>

		<!-- Top Items & Peak Hours -->
		<div class="grid grid-cols-1 lg:grid-cols-2 gap-4">
			<!-- Top Selling Items -->
			<div class="bg-background rounded-2xl border border-border/80 p-5 shadow-xs">
				<div class="flex items-center justify-between mb-3">
					<h3 class="text-sm font-black text-foreground flex items-center gap-1.5">
						<Flame class="w-4 h-4 text-amber-500" />
						<span>{t('top_selling_items')}</span>
					</h3>
					<span class="text-[11px] text-muted-foreground">
						{t('ui_last_days_2', { p0: chartDays })}
					</span>
				</div>

				{#if topItems.length === 0}
					<div class="py-10 px-4 rounded-xl border border-dashed border-border bg-muted/50 text-center space-y-2">
						<ShoppingCart class="w-8 h-8 text-muted-foreground mx-auto" />
						<p class="text-xs font-bold text-muted-foreground">
							{t('no_top_items_data_for_this_period')}
						</p>
						<p class="text-[11px] text-muted-foreground">
							{t('popular_dishes_will_be_listed_here_as_sales_occur')}
						</p>
					</div>
				{:else}
					<div class="divide-y divide-border">
						{#each topItems.slice(0, 10) as item, i (item.product_id || i)}
							<div class="flex items-center justify-between py-2.5 gap-3">
								<div class="flex items-center gap-2.5 min-w-0">
									<span
										class="w-6 h-6 rounded-full bg-primary/10 text-primary text-[10px] font-black flex items-center justify-center shrink-0 font-mono"
									>
										{formatNumber(i + 1)}
									</span>
									<span class="text-xs font-bold text-foreground truncate">{item.product_name}</span>
								</div>
								<div class="text-right shrink-0">
									<span class="text-xs font-black text-foreground font-mono">{formatNumber(item.quantity)}x</span>
									<span class="text-[11px] text-muted-foreground font-mono ml-2">{paisa(item.revenue)}</span>
								</div>
							</div>
						{/each}
					</div>
				{/if}
			</div>

			<!-- Peak Hours -->
			<div class="bg-background rounded-2xl border border-border/80 p-5 shadow-xs">
				<div class="flex items-center justify-between mb-3">
					<h3 class="text-sm font-black text-foreground flex items-center gap-1.5">
						<Clock class="w-4 h-4 text-primary" />
						<span>{t('peak_hours')}</span>
					</h3>
					<span class="text-[11px] text-muted-foreground">
						{t('ui_last_days_2', { p0: chartDays })}
					</span>
				</div>

				{#if peakHours.length === 0}
					<div class="py-10 px-4 rounded-xl border border-dashed border-border bg-muted/50 text-center space-y-2">
						<Clock class="w-8 h-8 text-muted-foreground mx-auto" />
						<p class="text-xs font-bold text-muted-foreground">
							{t('no_peak_hours_data_available_yet')}
						</p>
						<p class="text-[11px] text-muted-foreground">
							{t('peak_order_volumes_by_hour_will_appear_as_orders_c')}
						</p>
					</div>
				{:else}
					<div class="space-y-2">
						{#each peakHours as ph (ph.hour)}
							{@const pct = Math.max(Math.round((ph.order_count / maxPeakOrders) * 100), 4)}
							<div class="flex items-center gap-2.5">
								<span class="text-[11px] text-muted-foreground w-11 font-mono shrink-0">
									{formatNumber(String(ph.hour).padStart(2, '0'))}:00
								</span>
								<div class="flex-1 h-5 bg-muted rounded-full overflow-hidden">
									<div
										class="h-full bg-gradient-to-r from-primary to-indigo-400 rounded-full transition-all"
										style="width: {pct}%"
									></div>
								</div>
								<span class="text-[11px] font-bold text-foreground w-8 text-right font-mono shrink-0">
									{formatNumber(ph.order_count)}
								</span>
							</div>
						{/each}
					</div>
				{/if}
			</div>
		</div>
	{/if}
</div>