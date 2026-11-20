<script lang="ts">
	import { i18n, formatNumber } from '$lib/i18n/index.svelte.js';
	import { Wallet, Clock, CheckCircle2, Zap, TrendingUp } from 'lucide-svelte';
	import { formatMoney } from '../helpers';

	let { summary, availableBalancePaisa, pendingPayoutsPaisa, totalPaidOutPaisa, totalFeesPaidPaisa, thisMonthRevenuePaisa, thisMonthCommissionPaisa, commissionRate, walletBalancePaisa, maxDailyPayoutPaisa, todayPayoutsPaisa, dailyProgressPct, pendingCount } = $props();
</script>

<div class="grid grid-cols-2 lg:grid-cols-5 gap-3.5">
	<!-- Card 1: Available Balance (Hero Indigo + Daily Limit Progress) -->
	<div
		class="col-span-2 lg:col-span-1 relative overflow-hidden rounded-2xl bg-gradient-to-br from-[#5B4DFF] via-indigo-600 to-violet-700 p-4 text-white shadow-lg shadow-[#5B4DFF]/20 flex flex-col justify-between"
	>
		<div class="flex items-start justify-between gap-2">
			<div>
				<p class="text-[11px] font-semibold text-white/80">
					{i18n.isBangla ? 'উত্তোলনযোগ্য ব্যালেন্স' : 'Available Balance'}
				</p>
				<p class="text-2xl font-black font-mono tracking-tight mt-1">
					{formatMoney(availableBalancePaisa)}
				</p>
			</div>
			<span class="w-8 h-8 rounded-xl bg-white/15 flex items-center justify-center shrink-0">
				<Wallet class="w-4 h-4 text-white" />
			</span>
		</div>

		<div class="mt-3.5 pt-2.5 border-t border-white/15 space-y-1.5">
			<div class="flex items-center justify-between text-[10px] font-semibold text-white/85">
				<span>{i18n.isBangla ? 'দৈনিক সীমা' : 'Daily Limit'}</span>
				<span class="font-mono">{formatNumber(dailyProgressPct)}%</span>
			</div>
			<div class="h-1.5 w-full rounded-full bg-white/20 overflow-hidden">
				<div
					class="h-full rounded-full bg-white transition-all duration-300"
					style="width: {dailyProgressPct}%"
				></div>
			</div>
			<p class="text-[10px] text-white/80 font-mono truncate">
				{formatMoney(todayPayoutsPaisa)} / {formatMoney(maxDailyPayoutPaisa)}
			</p>
		</div>
	</div>

	<!-- Card 2: Pending Payouts -->
	<div
		class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-4 flex flex-col justify-between"
	>
		<div class="flex items-start justify-between gap-2">
			<p class="text-[11px] font-semibold text-slate-500 dark:text-slate-400">
				{i18n.isBangla ? 'অপেক্ষমান পেআউট' : 'Pending Payouts'}
			</p>
			<span
				class="w-7 h-7 rounded-lg bg-amber-50 dark:bg-amber-500/15 text-amber-600 dark:text-amber-400 flex items-center justify-center shrink-0"
			>
				<Clock class="w-3.5 h-3.5" />
			</span>
		</div>
		<p class="text-xl font-black font-mono text-amber-600 dark:text-amber-400 mt-1.5">
			{formatMoney(pendingPayoutsPaisa)}
		</p>
		<div class="mt-3 flex items-center gap-1.5">
			<span
				class="inline-flex items-center px-2 py-0.5 rounded-full text-[10px] font-bold bg-amber-50 dark:bg-amber-500/15 text-amber-700 dark:text-amber-300 border border-amber-200/80 dark:border-amber-500/30"
			>
				{i18n.isBangla
					? `${formatNumber(pendingCount)} টি রিকোয়েস্ট`
					: `${pendingCount} ${pendingCount === 1 ? 'request' : 'requests'}`}
			</span>
		</div>
	</div>

	<!-- Card 3: This Month Revenue -->
	<div
		class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-4 flex flex-col justify-between"
	>
		<div class="flex items-start justify-between gap-2">
			<p class="text-[11px] font-semibold text-slate-500 dark:text-slate-400">
				{i18n.isBangla ? 'এই মাসের রেভিনিউ' : 'This Month Revenue'}
			</p>
			<span
				class="w-7 h-7 rounded-lg bg-sky-50 dark:bg-sky-500/15 text-sky-600 dark:text-sky-400 flex items-center justify-center shrink-0"
			>
				<TrendingUp class="w-3.5 h-3.5" />
			</span>
		</div>
		<p class="text-xl font-black font-mono text-slate-900 dark:text-white mt-1.5">
			{formatMoney(thisMonthRevenuePaisa)}
		</p>
		<p class="text-[10px] text-slate-500 dark:text-slate-400 mt-3 leading-snug">
			{i18n.isBangla ? 'কমিশন:' : 'Comm:'}
			<span class="font-mono font-bold text-slate-700 dark:text-slate-300">
				{formatMoney(thisMonthCommissionPaisa)}
			</span>
			<span class="text-slate-400 dark:text-slate-500">
				({formatNumber(commissionRate)}%)
			</span>
		</p>
	</div>

	<!-- Card 4: Total Paid Out -->
	<div
		class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-4 flex flex-col justify-between"
	>
		<div class="flex items-start justify-between gap-2">
			<p class="text-[11px] font-semibold text-slate-500 dark:text-slate-400">
				{i18n.isBangla ? 'সর্বমোট উত্তোলিত' : 'Total Paid Out'}
			</p>
			<span
				class="w-7 h-7 rounded-lg bg-emerald-50 dark:bg-emerald-500/15 text-emerald-600 dark:text-emerald-400 flex items-center justify-center shrink-0"
			>
				<CheckCircle2 class="w-3.5 h-3.5" />
			</span>
		</div>
		<p class="text-xl font-black font-mono text-emerald-600 dark:text-emerald-400 mt-1.5">
			{formatMoney(totalPaidOutPaisa)}
		</p>
		<p class="text-[10px] text-slate-500 dark:text-slate-400 mt-3 leading-snug">
			{#if totalFeesPaidPaisa > 0}
				{i18n.isBangla ? 'মোট প্রসেসিং ফি:' : 'Total fees paid:'}
				<span class="font-mono font-bold text-slate-700 dark:text-slate-300">
					{formatMoney(totalFeesPaidPaisa)}
				</span>
			{:else if summary?.lifetime_net && summary.lifetime_net > 0}
				{i18n.isBangla ? 'মোট নেট উপার্জন:' : 'Lifetime net:'}
				<span class="font-mono font-bold text-slate-700 dark:text-slate-300">
					{formatMoney(summary.lifetime_net)}
				</span>
			{:else}
				{i18n.isBangla ? 'সেটলড উত্তোলনসমূহ' : 'Settled withdrawals'}
			{/if}
		</p>
	</div>

	<!-- Card 5: KAZI Wallet -->
	<div
		class="rounded-2xl border border-violet-200/80 dark:border-violet-500/30 bg-violet-50/40 dark:bg-violet-500/10 p-4 flex flex-col justify-between"
	>
		<div class="flex items-start justify-between gap-2">
			<p class="text-[11px] font-semibold text-violet-700 dark:text-violet-300">
				{i18n.isBangla ? 'কাজী ওয়ালেট' : 'KAZI Wallet'}
			</p>
			<span
				class="w-7 h-7 rounded-lg bg-[#5B4DFF]/15 dark:bg-[#5B4DFF]/30 text-[#5B4DFF] dark:text-violet-300 flex items-center justify-center shrink-0"
			>
				<Zap class="w-3.5 h-3.5" />
			</span>
		</div>
		<p class="text-xl font-black font-mono text-[#5B4DFF] dark:text-violet-300 mt-1.5">
			{formatMoney(walletBalancePaisa)}
		</p>
		<div class="mt-3">
			<span
				class="inline-flex items-center px-2 py-0.5 rounded-full text-[10px] font-bold bg-[#5B4DFF]/10 dark:bg-[#5B4DFF]/25 text-[#5B4DFF] dark:text-violet-200 border border-[#5B4DFF]/20 dark:border-violet-400/30"
			>
				{i18n.isBangla ? 'তাৎক্ষণিক ⚡ • ০% ফি' : 'Instant ⚡ • 0% Fee'}
			</span>
		</div>
	</div>
</div>
