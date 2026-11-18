<script lang="ts">
	import { onMount } from 'svelte';
	import { api, type ApiResponse } from '$lib/api';
	import { t, i18n, formatNumber, formatPrice } from '$lib/i18n/index.svelte.js';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import * as Table from '$lib/components/ui/table/index.js';
	import { toast } from 'svelte-sonner';
	import {
		TrendingUp,
		Wallet,
		Store,
		Bike,
		Truck,
		RefreshCw,
		ArrowUpRight,
		Eye,
		Clock,
		CheckCircle2,
		AlertCircle,
		ShieldCheck
	} from 'lucide-svelte';

	interface OverviewData {
		total_revenue?: { value: string; label: string; change_text: string; is_positive: boolean; raw_number: number };
		platform_commission?: { value: string; label: string; change_text: string; is_positive: boolean; raw_number: number };
		active_stores?: { value: string; label: string; change_text: string; is_positive: boolean; raw_number: number };
		online_riders?: { value: string; label: string; change_text: string; is_positive: boolean; raw_number: number };
		online_drivers?: { value: string; label: string; change_text: string; is_positive: boolean; raw_number: number };
		courier_banner?: {
			provider: string;
			available_bal: number;
			today_bookings: number;
			in_transit: number;
			delivered_today: number;
			net_cod_amount: number;
			last_synced_at: string;
			api_connected?: boolean;
			mode?: string;
			active_providers?: string[];
		};
		sales_trend?: Array<{ date: string; day: string; sales: number; orders: number }>;
		status_breakdown?: Array<{ status: string; count: number; color: string }>;
		recent_orders?: Array<{
			id: number | string;
			order_number: string;
			customer_name: string;
			customer_phone: string;
			restaurant_name?: string;
			merchant_name?: string;
			grand_total?: number;
			total_amount?: number;
			payment_method: string;
			payment_status: string;
			status: string;
			call_status?: string;
			order_type: string;
			created_at: string;
		}>;
	}

	let loading = $state(true);
	let syncingCourier = $state(false);
	let data = $state<OverviewData | null>(null);

	async function loadOverview() {
		try {
			loading = true;
			const res = await api.get<OverviewData>('/admin/overview');
			if (res.success && res.data) {
				data = res.data;
			} else {
				toast.error(i18n.isBangla ? 'ওভারভিউ ডাটা লোড করতে সমস্যা হয়েছে' : 'Failed to load overview data');
			}
		} catch (err) {
			toast.error(i18n.isBangla ? 'সার্ভারে যোগাযোগ করা যায়নি' : 'Could not connect to server');
		} finally {
			loading = false;
		}
	}

	async function syncCourier() {
		try {
			syncingCourier = true;
			const res = await api.post('/admin/courier/sync', {});
			if (res.success) {
				toast.success(i18n.isBangla ? 'কুরিয়ার স্ট্যাটাস সফলভাবে সিঙ্ক হয়েছে!' : 'Courier status synced successfully!');
				await loadOverview();
			} else {
				toast.error(i18n.isBangla ? 'সিঙ্ক ব্যর্থ হয়েছে' : 'Sync failed');
			}
		} catch (err) {
			toast.error(i18n.isBangla ? 'সিঙ্ক করার সময় ত্রুটি ঘটেছে' : 'Error occurred during sync');
		} finally {
			syncingCourier = false;
		}
	}

	onMount(() => {
		loadOverview();
	});

	function getStatusBadgeClass(status?: string): string {
		switch ((status || '').toUpperCase()) {
			case 'PENDING':
			case 'PLACED':
				return 'bg-blue-50 text-blue-700 border-blue-200';
			case 'PREPARING':
				return 'bg-purple-50 text-purple-700 border-purple-200';
			case 'CONFIRMED':
			case 'READY':
			case 'READY_FOR_PICKUP':
				return 'bg-amber-50 text-amber-700 border-amber-200';
			case 'ASSIGNED':
			case 'RIDER_ASSIGNED':
				return 'bg-indigo-50 text-indigo-700 border-indigo-200';
			case 'ON_THE_WAY':
			case 'PICKED_UP':
				return 'bg-cyan-50 text-cyan-700 border-cyan-200';
			case 'DELIVERED':
				return 'bg-emerald-50 text-emerald-700 border-emerald-200';
			case 'CANCELLED':
				return 'bg-rose-50 text-rose-700 border-rose-200';
			default:
				return 'bg-slate-50 text-slate-700 border-slate-200';
		}
	}

	function localizeChangeText(text?: string, fallback?: string): string {
		const raw = text || fallback || '';
		if (i18n.locale === 'bn') return formatNumber(raw);
		return raw
			.replace(/গত সপ্তাহ/g, 'last week')
			.replace(/প্রবৃদ্ধি/g, 'growth')
			.replace(/অনবোর্ডেড/g, 'Onboarded')
			.replace(/সক্রিয়/g, 'Active')
			.replace(/[০-৯]/g, (d) => String('০১২৩৪৫৬৭৮৯'.indexOf(d)));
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

	// Calculate max sales for chart scaling
	let maxSales = $derived.by(() => {
		if (!data?.sales_trend || !Array.isArray(data.sales_trend) || data.sales_trend.length === 0) return 0;
		const max = Math.max(...data.sales_trend.map((p) => p.sales || 0));
		return max > 0 ? max * 1.15 : 0;
	});

	let totalStatusOrders = $derived.by(() => {
		if (!data?.status_breakdown || !Array.isArray(data.status_breakdown)) return 0;
		return data.status_breakdown.reduce((acc, curr) => acc + (curr.count || 0), 0);
	});
</script>

<svelte:head>
	<title>{t('admin_dashboard_title')} | KAZI SuperApp</title>
</svelte:head>

<div class="space-y-8 max-w-7xl mx-auto">
	<!-- Top Bar Greeting & Refresh -->
	<div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
		<div>
			<h1 class="text-2xl lg:text-3xl font-bold text-slate-900 tracking-tight">
				{t('admin_title_overview')}
			</h1>
			<p class="text-sm text-slate-500 mt-1">
				{t('admin_overview_subtitle')}
			</p>
		</div>
		<div class="flex items-center gap-3">
			<Button
				variant="outline"
				class="rounded-xl border-slate-200/80 bg-white hover:bg-slate-50 text-slate-700 shadow-xs h-10 px-4 flex items-center gap-2 text-xs font-medium"
				onclick={loadOverview}
				disabled={loading}
			>
				<RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin' : ''}" />
				<span>{t('admin_refresh_data')}</span>
			</Button>
			<a href="/admin/orders">
				<Button class="rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white shadow-md shadow-[#5B4DFF]/25 h-10 px-4 flex items-center gap-2 text-xs font-medium">
					<span>{t('admin_view_all_orders')}</span>
					<ArrowUpRight class="w-3.5 h-3.5" />
				</Button>
			</a>
		</div>
	</div>

	<!-- 4 Metric Top Cards -->
	<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-5">
		<!-- Card 1: Total Revenue -->
		<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white hover:shadow-md transition-shadow">
			<CardContent class="p-6">
				<div class="flex items-center justify-between">
					<span class="text-xs font-semibold text-slate-400 uppercase tracking-wider">
						{t('admin_kpi_total_gmv')}
					</span>
					<div class="w-10 h-10 rounded-xl bg-violet-50 text-[#5B4DFF] flex items-center justify-center">
						<TrendingUp class="w-5 h-5" />
					</div>
				</div>
				<div class="mt-4 flex items-baseline justify-between">
					<div class="text-2xl lg:text-3xl font-extrabold text-slate-900">
						{data?.total_revenue?.raw_number != null ? formatPrice(data.total_revenue.raw_number) : formatPrice(0)}
					</div>
					<Badge class="{data?.total_revenue?.is_positive === false ? 'bg-rose-50 text-rose-600 border-rose-200/60' : 'bg-violet-50 text-[#5B4DFF] border-violet-200/60'} font-semibold text-[11px] px-2 py-0.5">
						{localizeChangeText(data?.total_revenue?.change_text, '0%')}
					</Badge>
				</div>
				<div class="mt-3 text-xs text-slate-400">
					{t('admin_kpi_total_gmv_desc')}
				</div>
			</CardContent>
		</Card>

		<!-- Card 2: Platform Commission -->
		<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white hover:shadow-md transition-shadow">
			<CardContent class="p-6">
				<div class="flex items-center justify-between">
					<span class="text-xs font-semibold text-slate-400 uppercase tracking-wider">
						{t('admin_kpi_commission')}
					</span>
					<div class="w-10 h-10 rounded-xl bg-emerald-50 text-emerald-600 flex items-center justify-center">
						<Wallet class="w-5 h-5" />
					</div>
				</div>
				<div class="mt-4 flex items-baseline justify-between">
					<div class="text-2xl lg:text-3xl font-extrabold text-slate-900">
						{data?.platform_commission?.raw_number != null ? formatPrice(data.platform_commission.raw_number) : formatPrice(0)}
					</div>
					<Badge class="{data?.platform_commission?.is_positive === false ? 'bg-rose-50 text-rose-600 border-rose-200/60' : 'bg-emerald-50 text-emerald-700 border-emerald-200/60'} font-semibold text-[11px] px-2 py-0.5">
						{localizeChangeText(data?.platform_commission?.change_text, '0%')}
					</Badge>
				</div>
				<div class="mt-3 text-xs text-slate-400">
					{t('admin_kpi_commission_desc')}
				</div>
			</CardContent>
		</Card>

		<!-- Card 3: Active Stores -->
		<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white hover:shadow-md transition-shadow">
			<CardContent class="p-6">
				<div class="flex items-center justify-between">
					<span class="text-xs font-semibold text-slate-400 uppercase tracking-wider">
						{t('admin_kpi_active_stores')}
					</span>
					<div class="w-10 h-10 rounded-xl bg-blue-50 text-blue-600 flex items-center justify-center">
						<Store class="w-5 h-5" />
					</div>
				</div>
				<div class="mt-4 flex items-baseline justify-between">
					<div class="text-2xl lg:text-3xl font-extrabold text-slate-900">
						{data?.active_stores?.raw_number != null ? formatNumber(data.active_stores.raw_number) : formatNumber(0)}
					</div>
					<Badge class="bg-blue-50 text-blue-700 border-blue-200/60 font-semibold text-[11px] px-2 py-0.5">
						{t('admin_kpi_onboarded')}
					</Badge>
				</div>
				<div class="mt-3 text-xs text-slate-400">
					{t('admin_kpi_active_stores_desc')}
				</div>
			</CardContent>
		</Card>

		<!-- Card 4: Online Riders -->
		<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white hover:shadow-md transition-shadow">
			<CardContent class="p-6">
				<div class="flex items-center justify-between">
					<span class="text-xs font-semibold text-slate-400 uppercase tracking-wider">
						{t('admin_kpi_online_riders')}
					</span>
					<div class="w-10 h-10 rounded-xl bg-amber-50 text-amber-600 flex items-center justify-center">
						<Bike class="w-5 h-5" />
					</div>
				</div>
				<div class="mt-4 flex items-baseline justify-between">
					<div class="text-2xl lg:text-3xl font-extrabold text-slate-900">
						{(data?.online_riders || data?.online_drivers)?.raw_number != null ? formatNumber((data?.online_riders || data?.online_drivers)?.raw_number ?? 0) : formatNumber(0)}
					</div>
					<Badge class="bg-amber-50 text-amber-700 border-amber-200/60 font-semibold text-[11px] px-2 py-0.5">
						{t('admin_kpi_active')}
					</Badge>
				</div>
				<div class="mt-3 text-xs text-slate-400">
					{t('admin_kpi_online_riders_desc')}
				</div>
			</CardContent>
		</Card>
	</div>

	<!-- Modern Light 3PL Logistics Hub Banner -->
	<div class="bg-white text-slate-900 rounded-2xl p-6 lg:p-8 shadow-xs relative overflow-hidden border border-slate-200/80">
		<div class="relative z-10">
			<!-- Header of Courier Banner -->
			<div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4 pb-6 border-b border-slate-100">
				<div class="flex items-center gap-3">
					<div class="w-11 h-11 rounded-2xl bg-[#5B4DFF]/10 border border-[#5B4DFF]/20 flex items-center justify-center text-[#5B4DFF]">
						<Truck class="w-6 h-6" />
					</div>
					<div>
						<div class="flex items-center gap-2">
							<span class="text-lg font-bold text-slate-900 tracking-wide">
								{data?.courier_banner?.provider || 'Steadfast 3PL Logistics'}
							</span>
							{#if data?.courier_banner?.api_connected}
								<span class="inline-flex items-center gap-1.5 px-2 py-0.5 rounded-full text-[10px] font-semibold bg-emerald-50 text-emerald-700 border border-emerald-200">
									<span class="w-1.5 h-1.5 rounded-full bg-emerald-500 animate-pulse"></span>
									{t('admin_courier_api_active')}
								</span>
							{:else}
								<span class="inline-flex items-center gap-1.5 px-2 py-0.5 rounded-full text-[10px] font-semibold bg-amber-50 text-amber-700 border border-amber-200">
									<span class="w-1.5 h-1.5 rounded-full bg-amber-500"></span>
									{data?.courier_banner?.mode === 'not_configured'
										? (i18n.isBangla ? 'API সেট করা নেই' : 'API Not Set')
										: (i18n.isBangla ? 'Sandbox মোড' : 'Sandbox Mode')}
								</span>
							{/if}
						</div>
						<p class="text-xs text-slate-400 mt-0.5">
							{t('admin_courier_last_sync')}: {data?.courier_banner?.last_synced_at || (i18n.isBangla ? 'এখনও সিঙ্ক হয়নি' : 'Not synced yet')}
						</p>
					</div>
				</div>

				<div class="flex items-center gap-3">
					<Button
						variant="outline"
						class="bg-white hover:bg-slate-50 text-slate-700 border-slate-200 rounded-xl h-10 px-4 text-xs font-medium flex items-center gap-2"
						onclick={syncCourier}
						disabled={syncingCourier}
					>
						<RefreshCw class="w-3.5 h-3.5 {syncingCourier ? 'animate-spin' : ''}" />
						<span>{t('admin_courier_sync_btn')}</span>
					</Button>
					<a href="/admin/courier-hub">
						<Button class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl h-10 px-4 text-xs font-medium shadow-md shadow-[#5B4DFF]/25">
							<span>{t('admin_courier_hub_btn')}</span>
						</Button>
					</a>
				</div>
			</div>

			<!-- Metrics Grid Inside Courier Banner -->
			<div class="grid grid-cols-2 lg:grid-cols-5 gap-4 mt-6">
				<!-- Available Balance -->
				<div class="col-span-2 lg:col-span-1 bg-slate-50 rounded-2xl p-4 border border-slate-200/60">
					<div class="text-[11px] font-semibold text-slate-500 uppercase tracking-wider">
						{t('admin_courier_avail_bal')}
					</div>
					<div class="text-2xl font-black text-slate-900 mt-2 font-mono">
						{formatPrice(data?.courier_banner?.available_bal != null ? Number(data.courier_banner.available_bal) : 0)}
					</div>
					<div class="text-[11px] text-emerald-600 mt-1 flex items-center gap-1 font-medium">
						<CheckCircle2 class="w-3 h-3" />
						<span>{t('admin_courier_next_settlement')}</span>
					</div>
				</div>

				<!-- Today Bookings -->
				<div class="bg-slate-50 rounded-2xl p-4 border border-slate-200/60">
					<div class="text-[11px] font-semibold text-slate-500 uppercase tracking-wider">
						{t('admin_courier_today_bookings')}
					</div>
					<div class="text-2xl font-black text-blue-600 mt-2 font-mono">
						{formatNumber(data?.courier_banner?.today_bookings ?? 0)}
					</div>
					<div class="text-[11px] text-slate-400 mt-1">
						{t('admin_courier_new_consignments')}
					</div>
				</div>

				<!-- In-Transit -->
				<div class="bg-slate-50 rounded-2xl p-4 border border-slate-200/60">
					<div class="text-[11px] font-semibold text-slate-500 uppercase tracking-wider">
						{t('admin_courier_in_transit')}
					</div>
					<div class="text-2xl font-black text-amber-600 mt-2 font-mono">
						{formatNumber(data?.courier_banner?.in_transit ?? 0)}
					</div>
					<div class="text-[11px] text-slate-400 mt-1">
						{t('admin_courier_on_the_way')}
					</div>
				</div>

				<!-- Delivered Today -->
				<div class="bg-slate-50 rounded-2xl p-4 border border-slate-200/60">
					<div class="text-[11px] font-semibold text-slate-500 uppercase tracking-wider">
						{t('admin_courier_delivered_today')}
					</div>
					<div class="text-2xl font-black text-emerald-600 mt-2 font-mono">
						{formatNumber(data?.courier_banner?.delivered_today ?? 0)}
					</div>
					<div class="text-[11px] text-slate-400 mt-1">
						{t('admin_courier_today_closed')}
					</div>
				</div>

				<!-- Net COD Amount -->
				<div class="bg-slate-50 rounded-2xl p-4 border border-slate-200/60">
					<div class="text-[11px] font-semibold text-slate-500 uppercase tracking-wider">
						{t('admin_courier_net_cod')}
					</div>
					<div class="text-2xl font-black text-[#5B4DFF] mt-2 font-mono">
						{formatPrice(data?.courier_banner?.net_cod_amount != null ? Number(data.courier_banner.net_cod_amount) : 0)}
					</div>
					<div class="text-[11px] text-slate-400 mt-1">
						{t('pm_cod')}
					</div>
				</div>
			</div>
		</div>
	</div>

	<!-- Analytics Grid (Sales Trend Spline + Status Breakdown) -->
	<div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
		<!-- 7-Day Sales Trend (2 Columns) -->
		<Card class="lg:col-span-2 rounded-2xl border-slate-200/80 shadow-xs bg-white">
			<CardHeader class="p-6 border-b border-slate-100 flex flex-row items-center justify-between">
				<div>
					<CardTitle class="text-base font-bold text-slate-900">
						{t('admin_sales_trend_title')}
					</CardTitle>
					<p class="text-xs text-slate-400 mt-0.5">
						{t('admin_sales_trend_sub')}
					</p>
				</div>
				<Badge variant="outline" class="border-[#5B4DFF]/30 text-[#5B4DFF] bg-[#5B4DFF]/5 text-xs font-semibold">
					{t('admin_live_database')}
				</Badge>
			</CardHeader>
			<CardContent class="p-6">
				<!-- SVG Responsive Bar & Trend Chart -->
				<div class="h-64 w-full flex items-end gap-3 pt-6 pb-2">
					{#if data?.sales_trend && data.sales_trend.length > 0}
						{#each data.sales_trend as point}
							{@const heightPercent = maxSales > 0 && point.sales > 0 ? Math.max(6, Math.min(100, (point.sales / maxSales) * 100)) : 0}
							<div class="flex-1 flex flex-col items-center gap-2 h-full justify-end group">
								<!-- Tooltip on Hover -->
								<div class="opacity-0 group-hover:opacity-100 transition-opacity bg-slate-900 text-white text-[10px] rounded-lg py-1 px-2 pointer-events-none whitespace-nowrap shadow-md mb-1">
									{formatPrice(point.sales)} ({formatNumber(point.orders)} {t('orders_count_badge')})
								</div>
								<!-- Animated Bar -->
								{#if heightPercent > 0}
									<div
										style="height: {heightPercent}%;"
										class="w-full max-w-[42px] bg-gradient-to-t from-[#5B4DFF] to-indigo-400 rounded-t-xl transition-all duration-500 group-hover:from-indigo-600 group-hover:to-[#5B4DFF] shadow-xs"
									></div>
								{:else}
									<div class="w-full max-w-[42px] h-1 bg-slate-200 rounded-full"></div>
								{/if}
								<!-- Day Label -->
								<div class="text-center">
									<div class="text-[11px] font-semibold text-slate-700">{point.day}</div>
									<div class="text-[9px] text-slate-400">{point.date}</div>
								</div>
							</div>
						{/each}
					{:else if !loading}
						<div class="w-full h-full flex items-center justify-center text-xs text-slate-400">
							{i18n.isBangla ? 'গত ৭ দিনে কোনো বিক্রয়ের তথ্য পাওয়া যায়নি' : 'No sales recorded in the last 7 days'}
						</div>
					{/if}
				</div>
			</CardContent>
		</Card>

		<!-- Order Status Breakdown (1 Column) -->
		<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
			<CardHeader class="p-6 border-b border-slate-100">
				<CardTitle class="text-base font-bold text-slate-900">
					{t('admin_status_breakdown_title')}
				</CardTitle>
				<p class="text-xs text-slate-400 mt-0.5">
					{t('admin_status_breakdown_sub')}
				</p>
			</CardHeader>
			<CardContent class="p-6 space-y-4">
				{#if data?.status_breakdown && data.status_breakdown.length > 0}
					{#each data.status_breakdown as sb}
						{@const pct = totalStatusOrders > 0 ? Math.round((sb.count / totalStatusOrders) * 100) : 0}
						<div>
							<div class="flex items-center justify-between text-xs mb-1.5">
								<div class="flex items-center gap-2 font-medium text-slate-700">
									<span class="w-2.5 h-2.5 rounded-full" style="background-color: {sb.color}"></span>
									<span>{getStatusLabel(sb.status)}</span>
								</div>
								<div class="font-bold text-slate-900">
									{formatNumber(sb.count)} ({formatNumber(pct)}%)
								</div>
							</div>
							<div class="w-full h-2 rounded-full bg-slate-100 overflow-hidden">
								<div
									class="h-full rounded-full transition-all duration-500"
									style="width: {pct}%; background-color: {sb.color}"
								></div>
							</div>
						</div>
					{/each}
				{/if}
			</CardContent>
		</Card>
	</div>

	<!-- Recent Orders Live Table -->
	<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white overflow-hidden">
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
				<Button variant="ghost" class="text-[#5B4DFF] hover:bg-violet-50 text-xs font-semibold gap-1.5 h-9 rounded-xl">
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
									<a href="/admin/orders/{order.id}" class="text-[#5B4DFF] hover:underline flex items-center gap-1">
										<span>{order.order_number}</span>
									</a>
									<span class="text-[10px] text-slate-400 block font-normal">
										{order.created_at ? new Date(order.created_at).toLocaleTimeString(i18n.locale === 'bn' ? 'bn-BD' : 'en-US', { hour: '2-digit', minute: '2-digit' }) : ''}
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
										class="rounded-xl border-slate-200 text-slate-700 hover:text-[#5B4DFF] hover:border-[#5B4DFF] h-8 px-2.5 text-xs font-medium"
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
