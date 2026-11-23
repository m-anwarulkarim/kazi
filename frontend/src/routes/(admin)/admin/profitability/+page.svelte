<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n, formatNumber, formatPrice, t} from '$lib/i18n/index.svelte.js';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import {
		TrendingUp,
		RefreshCw,
		DollarSign,
		Truck,
		ShoppingBag,
		ArrowDownRight,
		ArrowUpRight,
		BarChart3,
		Wallet
	} from 'lucide-svelte';

	interface ProfitabilityDayPoint {
		date: string;
		gmv: number;
		net_revenue: number;
		orders: number;
	}

	interface ProfitabilitySummary {
		total_gmv: number;
		total_commission: number;
		total_service_fees: number;
		total_delivery_fees: number;
		total_discounts: number;
		total_payouts: number;
		pending_payouts: number;
		merchant_gross_payable: number;
		total_refunds: number;
		net_revenue: number;
		avg_order_value: number;
		order_count: number;
		contribution_margin_pct: number;
		daily_trend?: ProfitabilityDayPoint[];
	}

	let summary = $state<ProfitabilitySummary | null>(null);
	let loading = $state(true);
	let days = $state(30);

	async function loadSummary() {
		loading = true;
		try {
			const res = await api.get<ProfitabilitySummary>(`/admin/profitability?days=${days}`);
			if (res.success && res.data) {
				summary = res.data;
			} else {
				summary = null;
				toast.error(res.message || (t('failed_to_load_profitability_data')));
			}
		} catch {
			toast.error(t('could_not_connect_to_server'));
		} finally {
			loading = false;
		}
	}

	function formatPaisa(paisa?: number): string {
		const bdt = (paisa || 0) / 100;
		return formatPrice(bdt);
	}

	let maxTrendGMV = $derived.by(() => {
		const arr = summary?.daily_trend || [];
		if (!arr.length) return 0;
		return Math.max(...arr.map((p) => p.gmv || 0), 0);
	});

	onMount(loadSummary);
</script>

<svelte:head>
	<title>{t('profitability_unit_economics')} | KAZI Admin</title>
</svelte:head>

<div class="space-y-6 max-w-7xl mx-auto">
	<!-- Header -->
	<div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
		<div class="flex items-center gap-3">
			<div class="w-10 h-10 rounded-xl bg-emerald-50 border border-emerald-200/70 flex items-center justify-center text-emerald-600">
				<BarChart3 class="w-5 h-5" />
			</div>
			<div>
				<h1 class="text-xl font-bold text-slate-900 tracking-tight">
					{t('profitability_unit_economics')}
				</h1>
				<p class="text-xs text-slate-500 mt-0.5">
					{t('reconciled_platform_pl_commission_deliveryservice')}
				</p>
			</div>
		</div>
		<div class="flex items-center gap-2">
			<select
				bind:value={days}
				onchange={loadSummary}
				class="h-9 rounded-xl border border-slate-200/80 bg-white px-3 text-xs font-semibold text-slate-700"
			>
				<option value={7}>{t('last_7_days')}</option>
				<option value={30}>{t('last_30_days')}</option>
				<option value={90}>{t('last_90_days')}</option>
				<option value={365}>{t('last_1_year')}</option>
			</select>
			<Button variant="outline" size="sm" class="rounded-xl border-slate-200/80 h-9 px-3 text-xs" onclick={loadSummary} disabled={loading}>
				<RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin' : ''}" />
			</Button>
		</div>
	</div>

	{#if loading}
		<div class="flex items-center justify-center py-20">
			<div class="w-9 h-9 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin"></div>
		</div>
	{:else if summary}
		<!-- 4 Key KPI Cards -->
		<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-5">
			<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
				<CardContent class="p-5">
					<div class="flex items-center justify-between">
						<span class="text-xs font-semibold text-slate-500">{t('delivered_gmv')}</span>
						<div class="w-9 h-9 rounded-xl bg-violet-50 text-[#5B4DFF] flex items-center justify-center">
							<ShoppingBag class="w-4 h-4" />
						</div>
					</div>
					<div class="text-2xl font-black text-slate-900 mt-3 font-mono">{formatPaisa(summary.total_gmv)}</div>
					<div class="text-[11px] text-slate-400 mt-1">
						{formatNumber(summary.order_count)} {t('delivered_orders')}
					</div>
				</CardContent>
			</Card>

			<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
				<CardContent class="p-5">
					<div class="flex items-center justify-between">
						<span class="text-xs font-semibold text-slate-500">{t('net_platform_revenue')}</span>
						<div class="w-9 h-9 rounded-xl bg-emerald-50 text-emerald-600 flex items-center justify-center">
							<TrendingUp class="w-4 h-4" />
						</div>
					</div>
					<div class="text-2xl font-black mt-3 font-mono {summary.net_revenue >= 0 ? 'text-emerald-600' : 'text-rose-600'}">
						{formatPaisa(summary.net_revenue)}
					</div>
					<div class="text-[11px] text-slate-500 mt-1 flex items-center gap-1">
						{#if summary.contribution_margin_pct >= 0}
							<ArrowUpRight class="w-3.5 h-3.5 text-emerald-500" />
						{:else}
							<ArrowDownRight class="w-3.5 h-3.5 text-rose-500" />
						{/if}
						<span>
							{t('margin')} {formatNumber(Number(summary.contribution_margin_pct.toFixed(1)))}%
						</span>
					</div>
				</CardContent>
			</Card>

			<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
				<CardContent class="p-5">
					<div class="flex items-center justify-between">
						<span class="text-xs font-semibold text-slate-500">{t('commission_service')}</span>
						<div class="w-9 h-9 rounded-xl bg-amber-50 text-amber-600 flex items-center justify-center">
							<DollarSign class="w-4 h-4" />
						</div>
					</div>
					<div class="text-2xl font-black text-slate-900 mt-3 font-mono">
						{formatPaisa(summary.total_commission + (summary.total_service_fees || 0))}
					</div>
					<div class="text-[11px] text-slate-400 mt-1">
						{t('comm')} {formatPaisa(summary.total_commission)} + {t('svc')} {formatPaisa(summary.total_service_fees)}
					</div>
				</CardContent>
			</Card>

			<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
				<CardContent class="p-5">
					<div class="flex items-center justify-between">
						<span class="text-xs font-semibold text-slate-500">{t('delivery_fee_revenue')}</span>
						<div class="w-9 h-9 rounded-xl bg-blue-50 text-blue-600 flex items-center justify-center">
							<Truck class="w-4 h-4" />
						</div>
					</div>
					<div class="text-2xl font-black text-slate-900 mt-3 font-mono">{formatPaisa(summary.total_delivery_fees)}</div>
					<div class="text-[11px] text-slate-400 mt-1">
						{t('total_collected_delivery_fees')}
					</div>
				</CardContent>
			</Card>
		</div>

		<!-- Daily GMV vs Net Revenue Chart -->
		{#if summary.daily_trend && summary.daily_trend.length > 0}
			<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
				<CardHeader class="pb-3 border-b border-slate-100 flex flex-row items-center justify-between">
					<div>
						<CardTitle class="text-sm font-bold text-slate-900">
							{t('daily_gmv_vs_net_revenue_trend')}
						</CardTitle>
						<p class="text-[11px] text-slate-400 mt-0.5">
							{t('daily_delivered_order_volume_and_platform_take_rat')}
						</p>
					</div>
					<div class="flex items-center gap-3 text-[11px] font-semibold text-slate-500">
						<span class="inline-flex items-center gap-1.5"><span class="w-2.5 h-2.5 rounded-sm bg-[#5B4DFF]"></span>GMV</span>
						<span class="inline-flex items-center gap-1.5"><span class="w-2.5 h-2.5 rounded-sm bg-emerald-500"></span>{t('net_rev')}</span>
					</div>
				</CardHeader>
				<CardContent class="pt-5">
					<div class="h-52 w-full flex items-end gap-2 sm:gap-3 pt-6 pb-2 overflow-x-auto">
						{#each summary.daily_trend as pt}
							{@const gmvPct = maxTrendGMV > 0 && pt.gmv > 0 ? Math.max(8, Math.round((pt.gmv / maxTrendGMV) * 100)) : 0}
							{@const netPct = maxTrendGMV > 0 && pt.net_revenue > 0 ? Math.max(6, Math.round((pt.net_revenue / maxTrendGMV) * 100)) : 0}
							<div class="flex-1 min-w-[36px] flex flex-col items-center gap-1.5 h-full justify-end group">
								<div class="opacity-0 group-hover:opacity-100 transition-opacity bg-slate-900 text-white text-[10px] rounded-lg py-1 px-2 pointer-events-none whitespace-nowrap shadow-md">
									GMV: {formatPaisa(pt.gmv)} • Net: {formatPaisa(pt.net_revenue)} ({formatNumber(pt.orders)})
								</div>
								<div class="w-full max-w-[36px] flex items-end justify-center gap-1 h-full">
									{#if gmvPct > 0}
										<div style="height: {gmvPct}%;" class="w-3.5 bg-[#5B4DFF] rounded-t-md transition-all"></div>
										<div style="height: {netPct}%;" class="w-3.5 bg-emerald-500 rounded-t-md transition-all"></div>
									{:else}
										<div class="w-full h-1 bg-slate-200 rounded-full"></div>
									{/if}
								</div>
								<span class="text-[10px] font-semibold text-slate-500 whitespace-nowrap">{pt.date}</span>
							</div>
						{/each}
					</div>
				</CardContent>
			</Card>
		{/if}

		<!-- Reconciled P&L Statement + Merchant Settlements & Unit Economics -->
		<div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
			<!-- Platform P&L (100% mathematically reconciled!) -->
			<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
				<CardHeader class="pb-3 border-b border-slate-100">
					<CardTitle class="text-sm font-bold text-slate-900">
						{t('platform_revenue_statement_pl')}
					</CardTitle>
				</CardHeader>
				<CardContent class="pt-5 space-y-3.5 text-xs">
					<div class="flex items-center justify-between">
						<span class="text-slate-600">{t('merchant_commission_revenue')}</span>
						<span class="font-bold text-emerald-600 font-mono">+{formatPaisa(summary.total_commission)}</span>
					</div>
					<div class="flex items-center justify-between">
						<span class="text-slate-600">{t('platform_service_fees')}</span>
						<span class="font-bold text-emerald-600 font-mono">+{formatPaisa(summary.total_service_fees)}</span>
					</div>
					<div class="flex items-center justify-between">
						<span class="text-slate-600">{t('delivery_fee_revenue')}</span>
						<span class="font-bold text-emerald-600 font-mono">+{formatPaisa(summary.total_delivery_fees)}</span>
					</div>
					<div class="border-t border-slate-100 pt-3 space-y-3">
						<div class="flex items-center justify-between">
							<span class="text-slate-600">{t('promo_coupon_discounts')}</span>
							<span class="font-bold text-rose-600 font-mono">-{formatPaisa(summary.total_discounts)}</span>
						</div>
						<div class="flex items-center justify-between">
							<span class="text-slate-600">{t('approved_refunds')}</span>
							<span class="font-bold text-rose-600 font-mono">-{formatPaisa(summary.total_refunds)}</span>
						</div>
					</div>
					<div class="border-t border-slate-200/80 pt-3.5 flex items-center justify-between">
						<span class="text-sm font-bold text-slate-900">{t('net_platform_revenue')}</span>
						<span class="text-lg font-black font-mono {summary.net_revenue >= 0 ? 'text-emerald-600' : 'text-rose-600'}">
							{formatPaisa(summary.net_revenue)}
						</span>
					</div>
				</CardContent>
			</Card>

			<!-- Unit Economics & Merchant Settlements (clearly separated from Platform P&L) -->
			<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
				<CardHeader class="pb-3 border-b border-slate-100">
					<CardTitle class="text-sm font-bold text-slate-900 flex items-center gap-2">
						<Wallet class="w-4 h-4 text-[#5B4DFF]" />
						<span>{t('unit_economics_merchant_settlements')}</span>
					</CardTitle>
				</CardHeader>
				<CardContent class="pt-5 space-y-3.5 text-xs">
					<div class="flex items-center justify-between">
						<span class="text-slate-600">{t('average_order_value_aov')}</span>
						<span class="font-bold text-slate-900 font-mono">{formatPaisa(summary.avg_order_value)}</span>
					</div>
					<div class="flex items-center justify-between">
						<span class="text-slate-600">{t('net_revenue_per_order')}</span>
						<span class="font-bold font-mono {summary.order_count > 0 && summary.net_revenue >= 0 ? 'text-emerald-600' : 'text-slate-700'}">
							{summary.order_count > 0 ? formatPaisa(Math.round(summary.net_revenue / summary.order_count)) : formatPrice(0)}
						</span>
					</div>
					<div class="flex items-center justify-between">
						<span class="text-slate-600">{t('contribution_margin')}</span>
						<Badge class="{summary.contribution_margin_pct >= 10 ? 'bg-emerald-50 text-emerald-700 border-emerald-200' : summary.contribution_margin_pct >= 0 ? 'bg-amber-50 text-amber-700 border-amber-200' : 'bg-rose-50 text-rose-700 border-rose-200'} text-[11px] font-mono font-bold">
							{formatNumber(Number(summary.contribution_margin_pct.toFixed(1)))}%
						</Badge>
					</div>
					<div class="border-t border-slate-100 pt-3 space-y-3">
						<div class="flex items-center justify-between">
							<span class="text-slate-600">{t('merchant_gross_payable')}</span>
							<span class="font-bold text-slate-900 font-mono">{formatPaisa(summary.merchant_gross_payable)}</span>
						</div>
						<div class="flex items-center justify-between">
							<span class="text-slate-600">{t('completed_merchant_payouts')}</span>
							<span class="font-bold text-indigo-600 font-mono">{formatPaisa(summary.total_payouts)}</span>
						</div>
						<div class="flex items-center justify-between">
							<span class="text-slate-600">{t('pending_payout_requests')}</span>
							<span class="font-bold text-amber-600 font-mono">{formatPaisa(summary.pending_payouts)}</span>
						</div>
					</div>
				</CardContent>
			</Card>
		</div>
	{/if}
</div>
