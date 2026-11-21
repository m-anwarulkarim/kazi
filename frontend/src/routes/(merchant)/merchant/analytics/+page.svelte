<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { toast } from 'svelte-sonner';
	import { i18n, formatNumber } from '$lib/i18n/index.svelte.js';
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

	function paisa(amount?: number | null): string {
		const bdt = Math.round(Number(amount || 0) / 100);
		return '৳' + formatNumber(bdt);
	}

	function paisaNumber(amount?: number | null): string {
		return (Number(amount || 0) / 100).toFixed(2);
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
				i18n.isBangla
					? 'অ্যানালিটিক্স লোড করতে সমস্যা হয়েছে'
					: 'Failed to load analytics data'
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
				i18n.isBangla
					? 'ডাউনলোড করার মতো ডাটা নেই'
					: 'No data available to download'
			);
			return;
		}

		const rows: string[][] = [];
		const todayStr = new Date().toISOString().slice(0, 10);

		rows.push(['KAZI Merchant Analytics Report', `Period: Last ${chartDays} days`, `Exported: ${todayStr}`]);
		rows.push([]);
		rows.push(['=== KPI SUMMARY ===']);
		rows.push(['Metric', 'Value']);
		rows.push(['Today Delivered Orders', String(summary.today_orders)]);
		rows.push(['Today Revenue (BDT)', paisaNumber(summary.today_revenue)]);
		rows.push([`Last ${chartDays} Days Orders`, String(summary.period_orders)]);
		rows.push([`Last ${chartDays} Days Revenue (BDT)`, paisaNumber(summary.period_revenue)]);
		rows.push([`Last ${chartDays} Days Avg Order (BDT)`, paisaNumber(summary.period_avg_order)]);
		rows.push([`Last ${chartDays} Days Cancelled`, String(summary.period_cancelled)]);
		rows.push(['This Week Orders', String(summary.week_orders)]);
		rows.push(['This Week Revenue (BDT)', paisaNumber(summary.week_revenue)]);
		rows.push(['This Month Orders', String(summary.month_orders)]);
		rows.push(['This Month Revenue (BDT)', paisaNumber(summary.month_revenue)]);
		rows.push(['Lifetime Delivered Orders', String(summary.total_orders)]);
		rows.push(['Lifetime Revenue (BDT)', paisaNumber(summary.total_revenue)]);
		rows.push(['Avg Order Value (BDT)', paisaNumber(summary.overall_avg_order || summary.today_avg_order)]);
		rows.push(['Completion Rate (%)', Number(summary.completion_rate || 0).toFixed(1)]);
		rows.push(['Cancellation Rate (%)', Number(summary.cancellation_rate || 0).toFixed(1)]);
		rows.push(['Active Orders', String(summary.active_orders)]);
		rows.push(['Total Cancelled Orders', String(summary.cancelled_orders)]);
		rows.push(['Avg Prep Time (min)', Number(summary.avg_prep_time || 0).toFixed(1)]);
		rows.push(['Repeat Customer (%)', Number(summary.repeat_customer_pct || 0).toFixed(1)]);
		rows.push(['Repeat / Unique Customers', `${summary.repeat_customers} / ${summary.unique_customers}`]);

		rows.push([]);
		rows.push(['=== DAILY REVENUE CHART ===']);
		rows.push(['Date', 'Orders', 'Revenue (BDT)']);
		for (const pt of revenueChart) {
			rows.push([pt.date, String(pt.orders), paisaNumber(pt.revenue)]);
		}

		rows.push([]);
		rows.push(['=== TOP SELLING ITEMS ===']);
		rows.push(['Rank', 'Product Name', 'Quantity Sold', 'Revenue (BDT)']);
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
			i18n.isBangla
				? 'CSV রিপোর্ট ডাউনলোড শুরু হয়েছে!'
				: 'CSV report download started!'
		);
	}

	onMount(loadAll);

	let maxRevenue = $derived(Math.max(...revenueChart.map((r) => r.revenue), 1));
	let maxPeakOrders = $derived(Math.max(...peakHours.map((h) => h.order_count), 1));
	let avgOrderVal = $derived(summary ? summary.overall_avg_order || summary.today_avg_order : 0);
</script>

<div class="space-y-6">
	<!-- Header -->
	<div class="flex flex-wrap items-center justify-between gap-4 pb-4 border-b border-slate-200/80">
		<div>
			<h1 class="text-xl sm:text-2xl font-black text-slate-900 tracking-tight flex items-center gap-2">
				<BarChart3 class="w-6 h-6 text-[#5B4DFF]" />
				<span>{i18n.isBangla ? 'অ্যানালিটিক্স ও সেলস রিপোর্ট' : 'Analytics & Sales Report'}</span>
			</h1>
			<p class="text-xs text-slate-500 mt-0.5">
				{i18n.isBangla
					? 'বিক্রি, ডেলিভার্ড রেভিনিউ, কাস্টমার রিটেনশন ও কিচেন পারফরম্যান্স ড্যাশবোর্ড'
					: 'Sales, delivered revenue, customer retention & kitchen performance dashboard'}
			</p>
		</div>

		<div class="flex items-center gap-2 flex-wrap">
			<select
				bind:value={chartDays}
				onchange={() => loadAll()}
				class="h-9 text-xs px-3 rounded-xl border border-slate-200 bg-white font-bold text-slate-700 cursor-pointer"
			>
				<option value={7}>{i18n.isBangla ? 'গত ৭ দিন' : 'Last 7 Days'}</option>
				<option value={30}>{i18n.isBangla ? 'গত ৩০ দিন' : 'Last 30 Days'}</option>
				<option value={90}>{i18n.isBangla ? 'গত ৯০ দিন' : 'Last 90 Days'}</option>
			</select>

			<Button
				variant="outline"
				size="sm"
				onclick={downloadCsvReport}
				disabled={loading || !summary}
				class="rounded-xl border-slate-200 text-slate-700 hover:bg-slate-50 h-9 gap-1.5 text-xs font-bold cursor-pointer"
			>
				<Download class="w-3.5 h-3.5 text-[#5B4DFF]" />
				<span>{i18n.isBangla ? 'CSV রিপোর্ট ডাউনলোড' : 'Download CSV'}</span>
			</Button>

			<Button
				variant="outline"
				size="sm"
				onclick={loadAll}
				disabled={loading}
				class="rounded-xl border-slate-200 text-slate-700 hover:bg-slate-50 h-9 gap-1.5 text-xs font-bold cursor-pointer"
			>
				<RotateCw class="w-3.5 h-3.5 {loading ? 'animate-spin text-[#5B4DFF]' : ''}" />
				<span>{i18n.isBangla ? 'রিফ্রেশ' : 'Refresh'}</span>
			</Button>
		</div>
	</div>

	{#if loading}
		<div class="flex flex-col items-center justify-center py-24 bg-white rounded-2xl border border-slate-200/80">
			<div class="w-9 h-9 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin mb-3"></div>
			<p class="text-xs font-semibold text-slate-500">
				{i18n.isBangla ? 'অ্যানালিটিক্স ডাটা লোড হচ্ছে...' : 'Loading analytics data...'}
			</p>
		</div>
	{:else if !summary}
		<div class="p-16 rounded-2xl border border-slate-200/80 bg-white text-center space-y-3">
			<BarChart3 class="w-12 h-12 text-slate-300 mx-auto" />
			<p class="text-base font-bold text-slate-800">
				{i18n.isBangla ? 'অ্যানালিটিক্স ডাটা পাওয়া যায়নি' : 'No analytics data found'}
			</p>
			<Button variant="outline" size="sm" onclick={loadAll} class="rounded-xl text-xs cursor-pointer">
				{i18n.isBangla ? 'পুনরায় চেষ্টা করুন' : 'Try Again'}
			</Button>
		</div>
	{:else}
		<!-- Top 4 KPI Cards -->
		<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
			<!-- 1. Today -->
			<div class="bg-white rounded-2xl border border-slate-200/80 p-5 space-y-2.5 shadow-xs">
				<div class="flex items-center justify-between">
					<span class="text-xs font-bold text-slate-500">
						{i18n.isBangla ? 'আজকের ডেলিভারি ও রেভিনিউ' : "Today's Delivery & Revenue"}
					</span>
					<div class="w-9 h-9 rounded-xl bg-blue-50 text-blue-600 flex items-center justify-center">
						<ShoppingCart class="w-4 h-4" />
					</div>
				</div>
				<p class="text-2xl font-black text-slate-900 font-mono">{paisa(summary.today_revenue)}</p>
				<div class="flex items-center justify-between text-[11px]">
					<Badge class="bg-blue-50 text-blue-700 border-blue-200 text-[10px] font-bold">
						{formatNumber(summary.today_orders)} {i18n.isBangla ? 'টি ডেলিভার্ড' : 'Delivered'}
					</Badge>
					<span class="text-slate-400 font-mono">
						{i18n.isBangla ? 'গড়' : 'Avg'} {paisa(summary.today_avg_order)}
					</span>
				</div>
			</div>

			<!-- 2. Selected Period -->
			<div class="bg-white rounded-2xl border border-violet-200/80 p-5 space-y-2.5 shadow-xs">
				<div class="flex items-center justify-between">
					<span class="text-xs font-bold text-[#5B4DFF]">
						{i18n.isBangla ? 'নির্বাচিত সময়ের রেভিনিউ' : 'Period Revenue'}
					</span>
					<div class="w-9 h-9 rounded-xl bg-violet-50 text-[#5B4DFF] flex items-center justify-center">
						<Calendar class="w-4 h-4" />
					</div>
				</div>
				<p class="text-2xl font-black text-slate-900 font-mono">{paisa(summary.period_revenue)}</p>
				<div class="flex items-center justify-between text-[11px]">
					<Badge class="bg-violet-50 text-[#5B4DFF] border-violet-200 text-[10px] font-bold">
						{i18n.isBangla ? `গত ${formatNumber(chartDays)} দিন` : `Last ${chartDays} Days`}
					</Badge>
					<span class="text-slate-600 font-bold">
						{formatNumber(summary.period_orders)} {i18n.isBangla ? 'টি অর্ডার' : 'orders'}
					</span>
				</div>
			</div>

			<!-- 3. Monthly -->
			<div class="bg-white rounded-2xl border border-slate-200/80 p-5 space-y-2.5 shadow-xs">
				<div class="flex items-center justify-between">
					<span class="text-xs font-bold text-slate-500">
						{i18n.isBangla ? 'মাসিক ডেলিভার্ড রেভিনিউ' : 'Monthly Delivered Revenue'}
					</span>
					<div class="w-9 h-9 rounded-xl bg-emerald-50 text-emerald-600 flex items-center justify-center">
						<TrendingUp class="w-4 h-4" />
					</div>
				</div>
				<p class="text-2xl font-black text-slate-900 font-mono">{paisa(summary.month_revenue)}</p>
				<div class="flex items-center justify-between text-[11px]">
					<Badge class="bg-emerald-50 text-emerald-700 border-emerald-200 text-[10px] font-bold">
						{i18n.isBangla ? 'এই মাস' : 'This Month'}
					</Badge>
					<span class="text-slate-600 font-bold">
						{formatNumber(summary.month_orders)} {i18n.isBangla ? 'টি অর্ডার' : 'orders'}
					</span>
				</div>
			</div>

			<!-- 4. Lifetime Total -->
			<div class="bg-white rounded-2xl border border-slate-200/80 p-5 space-y-2.5 shadow-xs">
				<div class="flex items-center justify-between">
					<span class="text-xs font-bold text-slate-500">
						{i18n.isBangla ? 'সর্বমোট ডেলিভার্ড রেভিনিউ' : 'Lifetime Delivered Revenue'}
					</span>
					<div class="w-9 h-9 rounded-xl bg-amber-50 text-amber-600 flex items-center justify-center">
						<Award class="w-4 h-4" />
					</div>
				</div>
				<p class="text-2xl font-black text-slate-900 font-mono">{paisa(summary.total_revenue)}</p>
				<div class="flex items-center justify-between text-[11px]">
					<Badge class="bg-amber-50 text-amber-700 border-amber-200 text-[10px] font-bold">
						{i18n.isBangla ? 'লাইফটাইম' : 'Lifetime'}
					</Badge>
					<span class="text-slate-600 font-bold">
						{formatNumber(summary.total_orders)} {i18n.isBangla ? 'টি অর্ডার' : 'orders'}
					</span>
				</div>
			</div>
		</div>

		<!-- Secondary Operations Strip (6 Cards: 2x3 / 3x2) -->
		<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3.5">
			<!-- Avg Order Value -->
			<div class="bg-white rounded-2xl border border-slate-200/80 p-4 flex items-center justify-between gap-3">
				<div>
					<p class="text-[11px] font-bold text-slate-500">
						{i18n.isBangla ? 'গড় অর্ডার ভ্যালু' : 'Avg Order Value'}
					</p>
					<p class="text-xl font-black text-slate-900 font-mono mt-0.5">{paisa(avgOrderVal)}</p>
					<p class="text-[11px] text-slate-400 mt-0.5">
						{i18n.isBangla
							? `গত ${formatNumber(chartDays)} দিন গড়:`
							: `Last ${chartDays} days avg:`} {paisa(summary.period_avg_order)}
					</p>
				</div>
				<div class="w-10 h-10 rounded-xl bg-indigo-50 text-indigo-600 flex items-center justify-center shrink-0">
					<Wallet class="w-5 h-5" />
				</div>
			</div>

			<!-- Completion Rate + Active/Cancelled -->
			<div class="bg-white rounded-2xl border border-slate-200/80 p-4 flex items-center justify-between gap-3">
				<div>
					<p class="text-[11px] font-bold text-slate-500">
						{i18n.isBangla ? 'সফল ডেলিভারি হার' : 'Completion Rate'}
					</p>
					<p class="text-xl font-black text-emerald-600 font-mono mt-0.5">
						{fmtPct(summary.completion_rate)}
					</p>
					<p class="text-[11px] text-slate-500 mt-0.5">
						{i18n.isBangla ? 'সক্রিয়:' : 'Active:'} <b class="text-slate-700">{formatNumber(summary.active_orders)}</b> · {i18n.isBangla ? 'বাতিল:' : 'Cancelled:'}
						<b class="text-rose-600">{formatNumber(summary.cancelled_orders)}</b>
					</p>
				</div>
				<div class="w-10 h-10 rounded-xl bg-emerald-50 text-emerald-600 flex items-center justify-center shrink-0">
					<CheckCircle2 class="w-5 h-5" />
				</div>
			</div>

			<!-- Avg Prep Time -->
			<div class="bg-white rounded-2xl border border-slate-200/80 p-4 flex items-center justify-between gap-3">
				<div>
					<p class="text-[11px] font-bold text-slate-500">
						{i18n.isBangla ? 'গড় প্রস্তুতি সময়' : 'Avg Prep Time'}
					</p>
					<p class="text-xl font-black text-slate-900 font-mono mt-0.5">
						{formatNumber(Number(summary.avg_prep_time || 0).toFixed(1))} {i18n.isBangla ? 'মিনিট' : 'mins'}
					</p>
					<p class="text-[11px] text-slate-400 mt-0.5">
						{i18n.isBangla ? 'কিচেন ডিসপ্যাচ স্পিড' : 'Kitchen dispatch speed'}
					</p>
				</div>
				<div class="w-10 h-10 rounded-xl bg-amber-50 text-amber-600 flex items-center justify-center shrink-0">
					<Clock class="w-5 h-5" />
				</div>
			</div>

			<!-- Repeat Customers -->
			<div class="bg-white rounded-2xl border border-slate-200/80 p-4 flex items-center justify-between gap-3">
				<div>
					<p class="text-[11px] font-bold text-slate-500">
						{i18n.isBangla ? 'রিপিট কাস্টমার' : 'Repeat Customers'}
					</p>
					<p class="text-xl font-black text-[#5B4DFF] font-mono mt-0.5">
						{fmtPct(summary.repeat_customer_pct)}
					</p>
					<p class="text-[11px] text-slate-500 mt-0.5">
						{formatNumber(summary.repeat_customers)} / {formatNumber(summary.unique_customers)} {i18n.isBangla ? 'জন কাস্টমার' : 'customers'}
					</p>
				</div>
				<div class="w-10 h-10 rounded-xl bg-violet-50 text-[#5B4DFF] flex items-center justify-center shrink-0">
					<Users class="w-5 h-5" />
				</div>
			</div>

			<!-- Weekly Delivered -->
			<div class="bg-white rounded-2xl border border-slate-200/80 p-4 flex items-center justify-between gap-3">
				<div>
					<p class="text-[11px] font-bold text-slate-500">
						{i18n.isBangla ? 'এই সপ্তাহের রেভিনিউ' : 'This Week Revenue'}
					</p>
					<p class="text-xl font-black text-slate-900 font-mono mt-0.5">{paisa(summary.week_revenue)}</p>
					<p class="text-[11px] text-slate-500 mt-0.5">
						{formatNumber(summary.week_orders)} {i18n.isBangla ? 'টি ডেলিভার্ড অর্ডার' : 'delivered orders'}
					</p>
				</div>
				<div class="w-10 h-10 rounded-xl bg-sky-50 text-sky-600 flex items-center justify-center shrink-0">
					<TrendingUp class="w-5 h-5" />
				</div>
			</div>

			<!-- Cancellation Rate -->
			<div class="bg-white rounded-2xl border border-slate-200/80 p-4 flex items-center justify-between gap-3">
				<div>
					<p class="text-[11px] font-bold text-slate-500">
						{i18n.isBangla ? 'অর্ডার বাতিল হার' : 'Cancellation Rate'}
					</p>
					<p class="text-xl font-black text-rose-600 font-mono mt-0.5">
						{fmtPct(summary.cancellation_rate)}
					</p>
					<p class="text-[11px] text-slate-500 mt-0.5">
						{i18n.isBangla
							? `গত ${formatNumber(chartDays)} দিনে ${formatNumber(summary.period_cancelled)} টি বাতিল`
							: `${summary.period_cancelled} cancelled in last ${chartDays} days`}
					</p>
				</div>
				<div class="w-10 h-10 rounded-xl bg-rose-50 text-rose-600 flex items-center justify-center shrink-0">
					<XCircle class="w-5 h-5" />
				</div>
			</div>
		</div>

		<!-- Revenue Chart (Bar) -->
		<div class="bg-white rounded-2xl border border-slate-200/80 p-5 shadow-xs">
			<div class="flex items-center justify-between gap-2 mb-4">
				<div>
					<h3 class="text-sm font-black text-slate-900">
						{i18n.isBangla ? 'দৈনিক রেভিনিউ চার্ট' : 'Daily Revenue Chart'}
					</h3>
					<p class="text-[11px] text-slate-400">
						{i18n.isBangla
							? `গত ${formatNumber(chartDays)} দিনের ডেলিভার্ড অর্ডার ও আয়`
							: `Delivered orders & earnings for last ${chartDays} days`}
					</p>
				</div>
				<Badge class="bg-slate-100 text-slate-600 border-slate-200 text-[10px] font-mono">
					{formatNumber(revenueChart.length)} {i18n.isBangla ? 'দিন' : 'Days'}
				</Badge>
			</div>

			{#if revenueChart.length === 0}
				<div class="py-12 px-4 rounded-xl border border-dashed border-slate-200 bg-slate-50/50 text-center space-y-2">
					<BarChart3 class="w-9 h-9 text-slate-300 mx-auto" />
					<p class="text-xs font-bold text-slate-600">
						{i18n.isBangla
							? `গত ${formatNumber(chartDays)} দিনে কোনো ডেলিভার্ড রেভিনিউ রেকর্ড নেই`
							: `No delivered revenue recorded in the last ${chartDays} days`}
					</p>
					<p class="text-[11px] text-slate-400">
						{i18n.isBangla
							? 'অর্ডার ডেলিভারি সম্পন্ন হলে এখানে দৈনিক গ্রাফ দেখা যাবে'
							: 'Daily trends will appear here once orders are delivered'}
					</p>
				</div>
			{:else}
				<div class="flex items-end gap-2 h-52 overflow-x-auto pb-1">
					{#each revenueChart as point (point.date)}
						{@const pct = Math.max(Math.round((point.revenue / maxRevenue) * 100), 6)}
						<div
							class="flex flex-col items-center justify-end gap-1 min-w-[40px] flex-1 h-full group"
							title="{point.date}: {paisa(point.revenue)} ({formatNumber(point.orders)} {i18n.isBangla ? 'অর্ডার' : 'orders'})"
						>
							<span class="text-[9px] text-slate-500 font-mono whitespace-nowrap">
								{paisa(point.revenue)}
							</span>
							<div class="w-full flex-1 flex items-end">
								<div
									class="w-full bg-gradient-to-t from-[#5B4DFF] to-indigo-400 group-hover:from-[#4838F5] group-hover:to-violet-400 rounded-t-md transition-all"
									style="height: {pct}%"
								></div>
							</div>
							<span class="text-[9px] text-slate-500 font-mono">{point.date.slice(5)}</span>
							<span class="text-[8px] text-slate-400">{formatNumber(point.orders)}{i18n.isBangla ? 'টি' : ''}</span>
						</div>
					{/each}
				</div>
			{/if}
		</div>

		<!-- Top Items & Peak Hours -->
		<div class="grid grid-cols-1 lg:grid-cols-2 gap-4">
			<!-- Top Selling Items -->
			<div class="bg-white rounded-2xl border border-slate-200/80 p-5 shadow-xs">
				<div class="flex items-center justify-between mb-3">
					<h3 class="text-sm font-black text-slate-900 flex items-center gap-1.5">
						<Flame class="w-4 h-4 text-amber-500" />
						<span>{i18n.isBangla ? 'টপ সেলিং আইটেম' : 'Top Selling Items'}</span>
					</h3>
					<span class="text-[11px] text-slate-400">
						{i18n.isBangla ? `গত ${formatNumber(chartDays)} দিন` : `Last ${chartDays} days`}
					</span>
				</div>

				{#if topItems.length === 0}
					<div class="py-10 px-4 rounded-xl border border-dashed border-slate-200 bg-slate-50/50 text-center space-y-2">
						<ShoppingCart class="w-8 h-8 text-slate-300 mx-auto" />
						<p class="text-xs font-bold text-slate-600">
							{i18n.isBangla ? 'এই সময়ে কোনো টপ আইটেম ডাটা নেই' : 'No top items data for this period'}
						</p>
						<p class="text-[11px] text-slate-400">
							{i18n.isBangla
								? 'বিক্রি শুরু হলে সবচেয়ে জনপ্রিয় ডিশগুলো এখানে তালিকাভুক্ত হবে'
								: 'Popular dishes will be listed here as sales occur'}
						</p>
					</div>
				{:else}
					<div class="divide-y divide-slate-100">
						{#each topItems.slice(0, 10) as item, i (item.product_id || i)}
							<div class="flex items-center justify-between py-2.5 gap-3">
								<div class="flex items-center gap-2.5 min-w-0">
									<span
										class="w-6 h-6 rounded-full bg-[#5B4DFF]/10 text-[#5B4DFF] text-[10px] font-black flex items-center justify-center shrink-0 font-mono"
									>
										{formatNumber(i + 1)}
									</span>
									<span class="text-xs font-bold text-slate-800 truncate">{item.product_name}</span>
								</div>
								<div class="text-right shrink-0">
									<span class="text-xs font-black text-slate-900 font-mono">{formatNumber(item.quantity)}x</span>
									<span class="text-[11px] text-slate-500 font-mono ml-2">{paisa(item.revenue)}</span>
								</div>
							</div>
						{/each}
					</div>
				{/if}
			</div>

			<!-- Peak Hours -->
			<div class="bg-white rounded-2xl border border-slate-200/80 p-5 shadow-xs">
				<div class="flex items-center justify-between mb-3">
					<h3 class="text-sm font-black text-slate-900 flex items-center gap-1.5">
						<Clock class="w-4 h-4 text-[#5B4DFF]" />
						<span>{i18n.isBangla ? 'পিক আওয়ার (ব্যস্ততম সময়)' : 'Peak Hours'}</span>
					</h3>
					<span class="text-[11px] text-slate-400">
						{i18n.isBangla ? `গত ${formatNumber(chartDays)} দিন` : `Last ${chartDays} days`}
					</span>
				</div>

				{#if peakHours.length === 0}
					<div class="py-10 px-4 rounded-xl border border-dashed border-slate-200 bg-slate-50/50 text-center space-y-2">
						<Clock class="w-8 h-8 text-slate-300 mx-auto" />
						<p class="text-xs font-bold text-slate-600">
							{i18n.isBangla ? 'পিক আওয়ারের কোনো ডাটা এখনো পাওয়া যায়নি' : 'No peak hours data available yet'}
						</p>
						<p class="text-[11px] text-slate-400">
							{i18n.isBangla
								? 'অর্ডার আসতে থাকলে কোন সময় সবচেয়ে বেশি চাপ থাকে তা এখানে দেখাবে'
								: 'Peak order volumes by hour will appear as orders come in'}
						</p>
					</div>
				{:else}
					<div class="space-y-2">
						{#each peakHours as ph (ph.hour)}
							{@const pct = Math.max(Math.round((ph.order_count / maxPeakOrders) * 100), 4)}
							<div class="flex items-center gap-2.5">
								<span class="text-[11px] text-slate-500 w-11 font-mono shrink-0">
									{formatNumber(String(ph.hour).padStart(2, '0'))}:00
								</span>
								<div class="flex-1 h-5 bg-slate-100 rounded-full overflow-hidden">
									<div
										class="h-full bg-gradient-to-r from-[#5B4DFF] to-indigo-400 rounded-full transition-all"
										style="width: {pct}%"
									></div>
								</div>
								<span class="text-[11px] font-bold text-slate-700 w-8 text-right font-mono shrink-0">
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