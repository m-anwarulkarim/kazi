<script lang="ts">
	import { onMount } from 'svelte';
	import { api, ApiError } from '$lib/api';
	import { i18n, formatNumber } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { toast } from 'svelte-sonner';
	import { Download, Loader2, RefreshCw, Receipt } from 'lucide-svelte';

	interface StatementItem {
		order_id: string;
		order_number: string;
		at: string;
		sales: number;
		commission_rate: number;
		commission: number;
		vat: number;
		net: number;
	}

	interface StatementPayout {
		id: string;
		amount: number;
		fee: number;
		net_amount: number;
		method: string;
		status: string;
		created_at: string;
		settled_at?: string;
	}

	interface Statement {
		from: string;
		to: string;
		orders: number;
		items: StatementItem[] | null;
		total_sales: number;
		total_commission: number;
		total_vat: number;
		total_net: number;
		adjustments: number;
		payouts: StatementPayout[] | null;
		payouts_total: number;
		payout_fees: number;
		opening_balance: number;
		closing_balance: number;
	}

	const DAY = 24 * 60 * 60 * 1000;
	const dhakaDate = (d: Date) => d.toLocaleDateString('en-CA', { timeZone: 'Asia/Dhaka' });

	let preset = $state<'7' | '30' | 'month' | 'custom'>('7');
	let fromDate = $state(dhakaDate(new Date(Date.now() - 6 * DAY)));
	let toDate = $state(dhakaDate(new Date()));
	let statement = $state<Statement | null>(null);
	let loading = $state(true);
	let errorMsg = $state<string | null>(null);

	const items = $derived(statement?.items ?? []);
	const payouts = $derived(statement?.payouts ?? []);

	function formatMoney(paisa: number | null | undefined): string {
		const taka = (Number(paisa) || 0) / 100;
		return (
			(taka < 0 ? '−' : '') +
			'৳' +
			Math.abs(taka).toLocaleString(i18n.isBangla ? 'bn-BD' : 'en-US', {
				minimumFractionDigits: Math.abs(taka % 1) > 0.001 ? 2 : 0,
				maximumFractionDigits: 2
			})
		);
	}

	function fmtDay(iso: string): string {
		const d = new Date(iso);
		if (Number.isNaN(d.getTime())) return '—';
		return d.toLocaleDateString(i18n.isBangla ? 'bn-BD' : 'en-US', {
			day: '2-digit',
			month: 'short',
			timeZone: 'Asia/Dhaka'
		});
	}

	function setPreset(p: typeof preset) {
		preset = p;
		const now = new Date();
		if (p === '7') {
			fromDate = dhakaDate(new Date(now.getTime() - 6 * DAY));
			toDate = dhakaDate(now);
		} else if (p === '30') {
			fromDate = dhakaDate(new Date(now.getTime() - 29 * DAY));
			toDate = dhakaDate(now);
		} else if (p === 'month') {
			const today = dhakaDate(now);
			fromDate = today.slice(0, 8) + '01';
			toDate = today;
		}
		if (p !== 'custom') void load();
	}

	async function load() {
		loading = true;
		errorMsg = null;
		try {
			const res = await api.get<Statement>(
				`/restaurants/my/payouts/statement?from=${encodeURIComponent(fromDate)}&to=${encodeURIComponent(toDate)}`
			);
			if (res.success && res.data) statement = res.data;
		} catch (err) {
			errorMsg =
				err instanceof ApiError && err.message
					? err.message
					: i18n.isBangla
						? 'স্টেটমেন্ট লোড করা যায়নি'
						: 'Could not load the statement';
		} finally {
			loading = false;
		}
	}

	function statusLabel(s: string): string {
		const bn = i18n.isBangla;
		switch (s) {
			case 'pending':
				return bn ? 'অনুমোদনের অপেক্ষায়' : 'Awaiting approval';
			case 'processing':
				return bn ? 'প্রসেসিং' : 'Processing';
			case 'completed':
				return bn ? 'সম্পন্ন' : 'Completed';
			case 'cancelled':
				return bn ? 'বাতিল' : 'Cancelled';
			case 'failed':
			case 'rejected':
				return bn ? 'ব্যর্থ/প্রত্যাখ্যাত' : 'Failed / rejected';
			default:
				return s;
		}
	}

	function exportCsv() {
		if (!statement) return;
		const q = (v: string | number) => `"${String(v).replace(/"/g, '""')}"`;
		const rows = [
			['Order', 'Date', 'Sales', 'Commission %', 'Commission', 'VAT', 'Net'].map(q).join(','),
			...items.map((i) =>
				[
					i.order_number,
					new Date(i.at).toISOString().slice(0, 10),
					(i.sales / 100).toFixed(2),
					i.commission_rate,
					(i.commission / 100).toFixed(2),
					(i.vat / 100).toFixed(2),
					(i.net / 100).toFixed(2)
				]
					.map(q)
					.join(',')
			)
		];
		const blob = new Blob(['﻿' + rows.join('\n')], { type: 'text/csv;charset=utf-8' });
		const url = URL.createObjectURL(blob);
		const a = document.createElement('a');
		a.href = url;
		a.download = `kazi-statement-${fromDate}_${toDate}.csv`;
		a.click();
		URL.revokeObjectURL(url);
		toast.success(i18n.isBangla ? 'CSV ডাউনলোড হয়েছে' : 'CSV downloaded');
	}

	onMount(load);
</script>

<div class="p-4 sm:p-5 space-y-4">
	<div class="flex flex-wrap items-center gap-2">
		{#each [{ k: '7', bn: '৭ দিন', en: 'Last 7 days' }, { k: '30', bn: '৩০ দিন', en: 'Last 30 days' }, { k: 'month', bn: 'এই মাস', en: 'This month' }, { k: 'custom', bn: 'কাস্টম', en: 'Custom' }] as p (p.k)}
			<button
				type="button"
				onclick={() => setPreset(p.k as typeof preset)}
				aria-pressed={preset === p.k}
				class="px-3 h-8 rounded-xl text-xs font-bold border cursor-pointer transition-colors {preset === p.k
					? 'border-[#5B4DFF] bg-[#5B4DFF]/10 text-[#5B4DFF] dark:text-violet-300'
					: 'border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-300'}"
			>
				{i18n.isBangla ? p.bn : p.en}
			</button>
		{/each}
		{#if preset === 'custom'}
			<input type="date" bind:value={fromDate} max={toDate} class="h-8 px-2 rounded-lg border border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-950 text-xs" aria-label="From" />
			<span class="text-xs text-slate-400">→</span>
			<input type="date" bind:value={toDate} min={fromDate} class="h-8 px-2 rounded-lg border border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-950 text-xs" aria-label="To" />
			<Button size="sm" onclick={load} class="h-8 rounded-xl text-xs font-bold cursor-pointer">
				{i18n.isBangla ? 'দেখুন' : 'Apply'}
			</Button>
		{/if}
		<div class="ml-auto flex items-center gap-2">
			<Button variant="outline" size="sm" onclick={load} disabled={loading} class="h-8 rounded-xl text-xs font-bold cursor-pointer">
				<RefreshCw class="w-3.5 h-3.5 mr-1.5 {loading ? 'animate-spin' : ''}" />
				{i18n.isBangla ? 'রিফ্রেশ' : 'Refresh'}
			</Button>
			<Button variant="outline" size="sm" onclick={exportCsv} disabled={!statement || items.length === 0} class="h-8 rounded-xl text-xs font-bold cursor-pointer">
				<Download class="w-3.5 h-3.5 mr-1.5" />
				CSV
			</Button>
		</div>
	</div>

	{#if loading && !statement}
		<div class="flex items-center justify-center py-14 text-slate-400"><Loader2 class="w-5 h-5 animate-spin" /></div>
	{:else if errorMsg}
		<div class="rounded-xl border border-rose-200 dark:border-rose-500/30 bg-rose-50 dark:bg-rose-500/10 p-4 text-sm text-rose-700 dark:text-rose-300">{errorMsg}</div>
	{:else if statement}
		<div class="grid grid-cols-2 lg:grid-cols-4 gap-3">
			<div class="rounded-xl border border-slate-200 dark:border-slate-800 p-3">
				<p class="text-[10px] font-bold uppercase tracking-wide text-slate-500">{i18n.isBangla ? 'বিক্রি (খাবারের দাম)' : 'Sales (food subtotal)'}</p>
				<p class="text-lg font-black font-mono mt-1 text-slate-900 dark:text-white">{formatMoney(statement.total_sales)}</p>
				<p class="text-[10px] text-slate-500 mt-0.5">{i18n.isBangla ? `${formatNumber(statement.orders)}টি অর্ডার` : `${statement.orders} orders`}</p>
			</div>
			<div class="rounded-xl border border-rose-200/70 dark:border-rose-500/25 bg-rose-50/40 dark:bg-rose-500/10 p-3">
				<p class="text-[10px] font-bold uppercase tracking-wide text-rose-700 dark:text-rose-300">{i18n.isBangla ? 'কমিশন' : 'Commission'}</p>
				<p class="text-lg font-black font-mono mt-1 text-rose-700 dark:text-rose-300">−{formatMoney(statement.total_commission)}</p>
			</div>
			<div class="rounded-xl border border-slate-200 dark:border-slate-800 p-3">
				<p class="text-[10px] font-bold uppercase tracking-wide text-slate-500">{i18n.isBangla ? 'ভ্যাট (গ্রাহকের কাছ থেকে)' : 'VAT (collected)'}</p>
				<p class="text-lg font-black font-mono mt-1 text-slate-700 dark:text-slate-200">{formatMoney(statement.total_vat)}</p>
				<p class="text-[10px] text-slate-500 mt-0.5">{i18n.isBangla ? 'আপনার নেটে ধরা হয় না' : 'not part of your net'}</p>
			</div>
			<div class="rounded-xl border border-emerald-200/80 dark:border-emerald-500/25 bg-emerald-50/50 dark:bg-emerald-500/10 p-3">
				<p class="text-[10px] font-bold uppercase tracking-wide text-emerald-700 dark:text-emerald-300">{i18n.isBangla ? 'নেট প্রাপ্য' : 'Net earned'}</p>
				<p class="text-lg font-black font-mono mt-1 text-emerald-700 dark:text-emerald-300">{formatMoney(statement.total_net)}</p>
			</div>
		</div>

		<div class="rounded-xl border border-slate-200 dark:border-slate-800 divide-y divide-slate-100 dark:divide-slate-800 text-[12px]">
			<div class="flex justify-between p-2.5"><span class="text-slate-500">{i18n.isBangla ? 'শুরুর ব্যালেন্স' : 'Opening balance'}</span><span class="font-mono font-bold">{formatMoney(statement.opening_balance)}</span></div>
			<div class="flex justify-between p-2.5"><span class="text-slate-500">{i18n.isBangla ? '+ নেট আয়' : '+ Net earned'}</span><span class="font-mono font-bold text-emerald-600 dark:text-emerald-400">{formatMoney(statement.total_net)}</span></div>
			{#if statement.adjustments !== 0}
				<div class="flex justify-between p-2.5"><span class="text-slate-500">{i18n.isBangla ? '± রিফান্ড সমন্বয়' : '± Refund adjustments'}</span><span class="font-mono font-bold text-amber-600 dark:text-amber-400">{formatMoney(statement.adjustments)}</span></div>
			{/if}
			<div class="flex justify-between p-2.5"><span class="text-slate-500">{i18n.isBangla ? '− পেআউট (ফি-সহ)' : '− Payouts (incl. fees)'}</span><span class="font-mono font-bold text-rose-600 dark:text-rose-400">−{formatMoney(statement.payouts_total)}</span></div>
			<div class="flex justify-between p-2.5 bg-slate-50 dark:bg-slate-900/60"><span class="font-bold">{i18n.isBangla ? 'শেষ ব্যালেন্স' : 'Closing balance'}</span><span class="font-mono font-black">{formatMoney(statement.closing_balance)}</span></div>
		</div>

		{#if items.length === 0}
			<div class="py-10 text-center text-sm text-slate-500 flex flex-col items-center gap-2">
				<Receipt class="w-6 h-6 text-slate-300" />
				{i18n.isBangla ? 'এই সময়ে কোনো সেটলড অর্ডার নেই' : 'No settled orders in this period'}
			</div>
		{:else}
			<div class="overflow-x-auto rounded-xl border border-slate-200 dark:border-slate-800">
				<table class="w-full text-[12px] min-w-[560px]">
					<thead class="bg-slate-50 dark:bg-slate-900/60 text-slate-500">
						<tr>
							<th class="text-left font-bold p-2.5">{i18n.isBangla ? 'অর্ডার' : 'Order'}</th>
							<th class="text-left font-bold p-2.5">{i18n.isBangla ? 'তারিখ' : 'Date'}</th>
							<th class="text-right font-bold p-2.5">{i18n.isBangla ? 'বিক্রি' : 'Sales'}</th>
							<th class="text-right font-bold p-2.5">{i18n.isBangla ? 'কমিশন' : 'Commission'}</th>
							<th class="text-right font-bold p-2.5">{i18n.isBangla ? 'ভ্যাট' : 'VAT'}</th>
							<th class="text-right font-bold p-2.5">{i18n.isBangla ? 'নেট' : 'Net'}</th>
						</tr>
					</thead>
					<tbody class="divide-y divide-slate-100 dark:divide-slate-800">
						{#each items as it (it.order_id)}
							<tr>
								<td class="p-2.5 font-mono font-semibold">#{it.order_number}</td>
								<td class="p-2.5 text-slate-500">{fmtDay(it.at)}</td>
								<td class="p-2.5 text-right font-mono">{formatMoney(it.sales)}</td>
								<td class="p-2.5 text-right font-mono text-rose-600 dark:text-rose-400">
									−{formatMoney(it.commission)}
									<span class="text-[10px] text-slate-400">({formatNumber(it.commission_rate)}%)</span>
								</td>
								<td class="p-2.5 text-right font-mono text-slate-500">{formatMoney(it.vat)}</td>
								<td class="p-2.5 text-right font-mono font-bold text-emerald-700 dark:text-emerald-300">{formatMoney(it.net)}</td>
							</tr>
						{/each}
					</tbody>
				</table>
			</div>
		{/if}

		{#if payouts.length > 0}
			<div class="space-y-1.5">
				<h4 class="text-xs font-black text-slate-700 dark:text-slate-200">{i18n.isBangla ? 'এই সময়ের পেআউট' : 'Payouts in this period'}</h4>
				<ul class="rounded-xl border border-slate-200 dark:border-slate-800 divide-y divide-slate-100 dark:divide-slate-800">
					{#each payouts as p (p.id)}
						<li class="p-2.5 flex items-center justify-between gap-2 text-[12px]">
							<span class="font-mono font-bold">{formatMoney(p.amount)}
								{#if p.fee > 0}<span class="font-sans font-medium text-slate-500"> • {i18n.isBangla ? 'ফি' : 'fee'} {formatMoney(p.fee)}</span>{/if}
							</span>
							<span class="flex items-center gap-2">
								<span class="text-slate-500">{fmtDay(p.created_at)}</span>
								<Badge variant="outline" class="text-[10px] font-bold">{statusLabel(p.status)}</Badge>
							</span>
						</li>
					{/each}
				</ul>
			</div>
		{/if}
	{/if}
</div>
