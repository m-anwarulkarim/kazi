<script lang="ts">
	import { i18n, formatNumber } from '$lib/i18n/index.svelte.js';
	import { formatMoney } from '../helpers';

	let { summary } = $props();
</script>

{#if summary && (summary.reserve !== undefined || summary.instant_available !== undefined)}
	<div
		class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-4 shadow-xs space-y-3"
	>
		<div class="flex items-center justify-between gap-2">
			<h2 class="text-sm font-black text-slate-900 dark:text-white">
				{i18n.isBangla ? 'ব্যালেন্সের বিভাজন' : 'Balance breakdown'}
			</h2>
			{#if summary.settlement_cycle}
				<span class="text-[10px] font-semibold text-slate-500 dark:text-slate-400">
					{i18n.isBangla
						? `সেটেলমেন্ট চক্র: ${summary.settlement_cycle === 'daily' ? 'দৈনিক' : 'সাপ্তাহিক'}`
						: `Settlement cycle: ${summary.settlement_cycle}`}
				</span>
			{/if}
		</div>
		<div class="grid grid-cols-2 lg:grid-cols-4 gap-3">
			<div class="rounded-xl bg-emerald-50/60 dark:bg-emerald-500/10 border border-emerald-100 dark:border-emerald-500/20 p-3">
				<p class="text-[10px] font-bold uppercase tracking-wide text-emerald-700 dark:text-emerald-300">
					{i18n.isBangla ? 'ওয়ালেটে তাৎক্ষণিক' : 'Instant (to wallet)'}
				</p>
				<p class="text-lg font-black font-mono mt-1 text-emerald-700 dark:text-emerald-300">{formatMoney(summary.instant_available ?? summary.available_balance)}</p>
			</div>
			<div class="rounded-xl bg-indigo-50/60 dark:bg-indigo-500/10 border border-indigo-100 dark:border-indigo-500/20 p-3">
				<p class="text-[10px] font-bold uppercase tracking-wide text-indigo-700 dark:text-indigo-300">
					{i18n.isBangla ? 'ব্যাংক/MFS-এ (সেটলড)' : 'Bank / MFS (settled)'}
				</p>
				<p class="text-lg font-black font-mono mt-1 text-indigo-700 dark:text-indigo-300">{formatMoney(summary.settled_available ?? 0)}</p>
			</div>
			<div class="rounded-xl bg-amber-50/60 dark:bg-amber-500/10 border border-amber-100 dark:border-amber-500/20 p-3">
				<p class="text-[10px] font-bold uppercase tracking-wide text-amber-700 dark:text-amber-300">
					{i18n.isBangla ? 'রিজার্ভ (রিফান্ডের জন্য)' : 'Reserve (for refunds)'}
				</p>
				<p class="text-lg font-black font-mono mt-1 text-amber-700 dark:text-amber-300">{formatMoney(summary.reserve ?? 0)}</p>
			</div>
			<div class="rounded-xl bg-slate-50 dark:bg-slate-800/60 border border-slate-200 dark:border-slate-700 p-3">
				<p class="text-[10px] font-bold uppercase tracking-wide text-slate-600 dark:text-slate-300">
					{i18n.isBangla ? 'অপেক্ষমান পেআউট' : 'Payouts in progress'}
				</p>
				<p class="text-lg font-black font-mono mt-1 text-slate-800 dark:text-slate-100">{formatMoney(summary.pending_payouts)}</p>
			</div>
		</div>
		{#if (summary.clawback_due ?? 0) > 0}
			<p class="text-[11px] font-semibold text-rose-700 dark:text-rose-300">
				{i18n.isBangla
					? `রিফান্ডের কারণে ${formatMoney(summary.clawback_due ?? 0)} সমন্বয় বাকি — নতুন আয় থেকে আগে তা কাটা হবে।`
					: `${formatMoney(summary.clawback_due ?? 0)} is owed back from refunds and will be netted from new earnings first.`}
			</p>
		{/if}
		{#if (summary.unsettled_legacy_orders ?? 0) > 0}
			<p class="text-[11px] text-slate-500 dark:text-slate-400">
				{i18n.isBangla
					? `${formatNumber(summary.unsettled_legacy_orders ?? 0)}টি পুরনো অর্ডার এখনও হিসাবে আসেনি।`
					: `${summary.unsettled_legacy_orders} older orders are not yet included in the ledger.`}
			</p>
		{/if}
		<p class="text-[10px] text-slate-500 dark:text-slate-400">
			{i18n.isBangla
				? 'রিজার্ভ গত ১৪ দিনের নেট আয়ের একটি অংশ, রিফান্ড/ডিসপিউটের জন্য ধরে রাখা হয় এবং পরে মুক্ত হয়।'
				: "Reserve is a share of the last 14 days' net held back for refunds and disputes; it frees up automatically."}
		</p>
	</div>
{/if}
