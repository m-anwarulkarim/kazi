<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import { Download, RefreshCw, Loader2 } from 'lucide-svelte';
	import { bdt, pct, rangeFor, downloadAuthed } from '$lib/utils/finance-ui';

	interface Row { key: string; label: string; orders: number; gov: number; commission: number; fees: number; net_revenue: number }
	interface Point { period: string; gov: number; commission: number; fees: number; subsidy: number; promo: number; net_revenue: number; settlements: number }
	interface Report {
		from: string; to: string; group: string;
		gross_order_value: number; take_rate_bp: number; commission_revenue: number;
		commission_food: number; commission_ride: number; commission_parcel: number;
		fee_revenue: number; service_fee: number; delivery_share: number; other_fees: number; payout_fee_revenue: number;
		subsidy: number; promo_expense: number; refunds: number; tax_payable: number; net_revenue: number;
		settlements: number; reversals: number;
		series: Point[]; by_merchant: Row[]; by_zone: Row[]; by_vehicle: Row[];
		liabilities: {
			merchant_payable: number; rider_payable: number; rider_cash_liability: number; tip_payable: number;
			tax_payable: number; payouts_in_flight: number; merchant_payouts_in_flight: number; rider_cashouts_in_flight: number;
		};
	}

	const isBn = $derived(i18n.isBangla);
	let period = $state<'day' | 'week' | 'month'>('day');
	let report = $state<Report | null>(null);
	let loading = $state(true);
	let error = $state<string | null>(null);
	let tab = $state<'merchant' | 'zone' | 'vehicle'>('merchant');
	let exporting = $state(false);

	async function load() {
		loading = true;
		error = null;
		try {
			const r = rangeFor(period);
			const res = await api.get<Report>(`/admin/finance/pnl?from=${r.from}&to=${r.to}&group=${r.group}`);
			if (res.success && res.data) report = res.data;
			else error = res.error || res.message || (t('could_not_load_report'));
		} catch (e) {
			error = e instanceof Error ? e.message : String(e);
		} finally {
			loading = false;
		}
	}

	async function exportCsv(kind: 'summary' | 'series' | 'merchant' | 'zone' | 'vehicle') {
		exporting = true;
		try {
			const r = rangeFor(period);
			await downloadAuthed(`/admin/finance/pnl/export?from=${r.from}&to=${r.to}&group=${r.group}&kind=${kind}`, `kazi-pnl-${kind}.csv`);
		} catch (e) {
			toast.error(t('export_failed'));
		} finally {
			exporting = false;
		}
	}

	onMount(load);

	const kpis = $derived(
		report
			? [
					{ l: t('gross_order_value'), v: bdt(report.gross_order_value) },
					{ l: t('take_rate'), v: pct(report.take_rate_bp) },
					{ l: t('commission_revenue'), v: bdt(report.commission_revenue), sub: `${t('food')} ${bdt(report.commission_food)} · ${t('ride')} ${bdt(report.commission_ride)} · ${t('parcel')} ${bdt(report.commission_parcel)}` },
					{ l: t('fee_revenue'), v: bdt(report.fee_revenue), sub: `${t('service')} ${bdt(report.service_fee)} · ${t('otype_delivery')} ${bdt(report.delivery_share)} · ${t('payout_fee')} ${bdt(report.payout_fee_revenue)}` },
					{ l: t('subsidy_expense'), v: bdt(report.subsidy), neg: true },
					{ l: t('promo_expense'), v: bdt(report.promo_expense), neg: true },
					{ l: t('refunds'), v: bdt(report.refunds), neg: true },
					{ l: t('tax_payable'), v: bdt(report.tax_payable) },
					{ l: t('net_platform_profit'), v: bdt(report.net_revenue), strong: true }
				]
			: []
	);

	const liabilities = $derived(
		report
			? [
					{ l: t('merchant_payable'), v: report.liabilities.merchant_payable },
					{ l: t('rider_payable'), v: report.liabilities.rider_payable },
					{ l: t('cash_held_by_riders_owed_to_platform'), v: report.liabilities.rider_cash_liability },
					{ l: t('tip_payable'), v: report.liabilities.tip_payable },
					{ l: t('tax_payable'), v: report.liabilities.tax_payable },
					{ l: t('payouts_in_flight'), v: report.liabilities.payouts_in_flight }
				]
			: []
	);

	const breakdown = $derived(report ? (tab === 'merchant' ? report.by_merchant : tab === 'zone' ? report.by_zone : report.by_vehicle) : []);
	const maxNet = $derived(Math.max(1, ...(report?.series ?? []).map((p) => Math.abs(p.net_revenue))));
</script>

<svelte:head><title>{t('profit_loss')} — KAZI Admin</title></svelte:head>

<div class="p-4 sm:p-6 space-y-6 max-w-7xl mx-auto">
	<div class="flex flex-wrap items-center justify-between gap-3">
		<div>
			<h1 class="text-xl font-black text-slate-900 dark:text-white">{t('profit_loss')}</h1>
			<p class="text-xs text-slate-500">{t('all_figures_come_from_the_doubleentry_ledger')}{report ? ` · ${report.from} → ${report.to}` : ''}</p>
		</div>
		<div class="flex flex-wrap items-center gap-2">
			<div class="inline-flex rounded-lg border border-slate-200 dark:border-slate-700 overflow-hidden">
				{#each [['day', t('day')], ['week', t('week')], ['month', t('month')]] as [k, label]}
					<button class="px-3 py-1.5 text-xs font-bold {period === k ? 'bg-emerald-600 text-white' : 'bg-white dark:bg-slate-900 text-slate-600 dark:text-slate-300'}" onclick={() => { period = k as typeof period; load(); }}>{label}</button>
				{/each}
			</div>
			<Button variant="outline" size="sm" onclick={load} disabled={loading}><RefreshCw class="w-3.5 h-3.5 mr-1 {loading ? 'animate-spin' : ''}" />{t('refresh')}</Button>
			<Button variant="outline" size="sm" onclick={() => exportCsv('summary')} disabled={exporting || !report}><Download class="w-3.5 h-3.5 mr-1" />CSV</Button>
		</div>
	</div>

	{#if loading && !report}
		<div class="flex items-center justify-center py-20 text-slate-500"><Loader2 class="w-5 h-5 animate-spin mr-2" />{t('loading_1')}</div>
	{:else if error}
		<Card><CardContent class="p-6 text-sm text-rose-600">{error}</CardContent></Card>
	{:else if report}
		{#if report.settlements === 0}
			<Card><CardContent class="p-4 text-sm text-slate-500">{t('no_settlements_in_this_period_the_ledger_fills_fro')}</CardContent></Card>
		{/if}

		<div class="grid grid-cols-2 lg:grid-cols-3 gap-3">
			{#each kpis as k}
				<Card class={k.strong ? 'border-emerald-300 dark:border-emerald-600' : ''}>
					<CardContent class="p-4">
						<div class="text-[11px] font-semibold text-slate-500">{k.l}</div>
						<div class="text-xl font-black mt-1 {k.strong ? 'text-emerald-600' : k.neg ? 'text-rose-600' : 'text-slate-900 dark:text-white'}">{k.v}</div>
						{#if k.sub}<div class="text-[10px] text-slate-400 mt-1">{k.sub}</div>{/if}
					</CardContent>
				</Card>
			{/each}
		</div>

		<Card>
			<CardContent class="p-4">
				<div class="flex items-center justify-between mb-3">
					<h2 class="text-sm font-bold">{t('net_profit_over_time')}</h2>
					<button class="text-xs text-emerald-600 font-bold" onclick={() => exportCsv('series')}>CSV</button>
				</div>
				{#if report.series.length === 0}
					<p class="text-sm text-slate-500">{t('no_data')}</p>
				{:else}
					<div class="overflow-x-auto">
						<table class="w-full text-xs">
							<thead><tr class="text-left text-slate-500 border-b border-slate-200 dark:border-slate-700">
								<th class="py-2 pr-3">{t('period')}</th><th class="pr-3 text-right">GOV</th><th class="pr-3 text-right">{t('commission')}</th><th class="pr-3 text-right">{t('fees')}</th><th class="pr-3 text-right">{t('subsidy')}</th><th class="pr-3 text-right">{t('promo')}</th><th class="text-right">{t('net')}</th><th class="w-32"></th>
							</tr></thead>
							<tbody>
								{#each report.series as p (p.period)}
									<tr class="border-b border-slate-100 dark:border-slate-800">
										<td class="py-2 pr-3 font-semibold">{p.period}</td>
										<td class="pr-3 text-right">{bdt(p.gov)}</td><td class="pr-3 text-right">{bdt(p.commission)}</td><td class="pr-3 text-right">{bdt(p.fees)}</td>
										<td class="pr-3 text-right text-rose-600">{bdt(p.subsidy)}</td><td class="pr-3 text-right text-rose-600">{bdt(p.promo)}</td>
										<td class="text-right font-bold {p.net_revenue < 0 ? 'text-rose-600' : 'text-emerald-600'}">{bdt(p.net_revenue)}</td>
										<td class="pl-3"><div class="h-2 rounded {p.net_revenue < 0 ? 'bg-rose-400' : 'bg-emerald-500'}" style="width:{Math.max(2, (Math.abs(p.net_revenue) / maxNet) * 100)}%"></div></td>
									</tr>
								{/each}
							</tbody>
						</table>
					</div>
				{/if}
			</CardContent>
		</Card>

		<div class="grid lg:grid-cols-2 gap-4">
			<Card>
				<CardContent class="p-4">
					<h2 class="text-sm font-bold mb-3">{t('liabilities')}</h2>
					<div class="divide-y divide-slate-100 dark:divide-slate-800">
						{#each liabilities as l}
							<div class="flex items-center justify-between py-2 text-sm"><span class="text-slate-600 dark:text-slate-300">{l.l}</span><span class="font-bold">{bdt(l.v)}</span></div>
						{/each}
					</div>
				</CardContent>
			</Card>
			<Card>
				<CardContent class="p-4">
					<div class="flex items-center justify-between mb-3">
						<h2 class="text-sm font-bold">{t('breakdown')}</h2>
						<div class="inline-flex rounded-md border border-slate-200 dark:border-slate-700 overflow-hidden text-[11px]">
							{#each [['merchant', t('comm_type_merchant')], ['zone', t('comm_type_zone')], ['vehicle', t('vehicle_49')]] as [k, label]}
								<button class="px-2.5 py-1 font-bold {tab === k ? 'bg-emerald-600 text-white' : 'text-slate-600 dark:text-slate-300'}" onclick={() => (tab = k as typeof tab)}>{label}</button>
							{/each}
						</div>
					</div>
					{#if breakdown.length === 0}
						<p class="text-sm text-slate-500">{t('no_data')}</p>
					{:else}
						<div class="overflow-x-auto max-h-80 overflow-y-auto">
							<table class="w-full text-xs">
								<thead><tr class="text-left text-slate-500 border-b border-slate-200 dark:border-slate-700"><th class="py-2 pr-2">{t('name_47')}</th><th class="pr-2 text-right">#</th><th class="pr-2 text-right">GOV</th><th class="pr-2 text-right">{t('comm')}</th><th class="text-right">{t('net')}</th></tr></thead>
								<tbody>
									{#each breakdown as b (b.key)}
										<tr class="border-b border-slate-100 dark:border-slate-800"><td class="py-1.5 pr-2 font-semibold truncate max-w-40">{b.label || b.key}</td><td class="pr-2 text-right">{b.orders}</td><td class="pr-2 text-right">{bdt(b.gov)}</td><td class="pr-2 text-right">{bdt(b.commission)}</td><td class="text-right font-bold">{bdt(b.net_revenue)}</td></tr>
									{/each}
								</tbody>
							</table>
						</div>
						<button class="text-xs text-emerald-600 font-bold mt-2" onclick={() => exportCsv(tab)}>CSV</button>
					{/if}
				</CardContent>
			</Card>
		</div>
	{/if}
</div>
