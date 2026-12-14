<script lang="ts">
	import { i18n, formatNumber, t} from '$lib/i18n/index.svelte.js';
	import { Wallet, Clock, CheckCircle2, Zap, TrendingUp } from 'lucide-svelte';
	import { formatMoney } from '../helpers';

	let { summary, availableBalancePaisa, pendingPayoutsPaisa, totalPaidOutPaisa, totalFeesPaidPaisa, thisMonthRevenuePaisa, thisMonthCommissionPaisa, commissionRate, walletBalancePaisa, maxDailyPayoutPaisa, todayPayoutsPaisa, dailyProgressPct, pendingCount } = $props();
</script>

<div class="grid grid-cols-2 lg:grid-cols-5 gap-3.5">
	<!-- Card 1: Available Balance (Hero Indigo + Daily Limit Progress) -->
	<div
		class="col-span-2 lg:col-span-1 relative overflow-hidden rounded-2xl bg-gradient-to-br from-primary via-indigo-600 to-violet-700 p-4 text-white shadow-lg shadow-primary/20 flex flex-col justify-between"
	>
		<div class="flex items-start justify-between gap-2">
			<div>
				<p class="text-[11px] font-semibold text-white/80">
					{t('admin_courier_avail_bal')}
				</p>
				<p class="text-2xl font-black font-mono tracking-tight mt-1">
					{formatMoney(availableBalancePaisa)}
				</p>
			</div>
			<span class="w-8 h-8 rounded-xl bg-background/15 flex items-center justify-center shrink-0">
				<Wallet class="w-4 h-4 text-white" />
			</span>
		</div>

		<div class="mt-3.5 pt-2.5 border-t border-white/15 space-y-1.5">
			<div class="flex items-center justify-between text-[10px] font-semibold text-white/85">
				<span>{t('daily_limit')}</span>
				<span class="font-mono">{formatNumber(dailyProgressPct)}%</span>
			</div>
			<div class="h-1.5 w-full rounded-full bg-background/20 overflow-hidden">
				<div
					class="h-full rounded-full bg-background transition-all duration-300"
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
		class="rounded-2xl border border-border/80 bg-background p-4 flex flex-col justify-between"
	>
		<div class="flex items-start justify-between gap-2">
			<p class="text-[11px] font-semibold text-muted-foreground">
				{t('pending_payouts')}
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
				{`${pendingCount} ${pendingCount === 1 ? 'request' : 'requests'}`}
			</span>
		</div>
	</div>

	<!-- Card 3: This Month Revenue -->
	<div
		class="rounded-2xl border border-border/80 bg-background p-4 flex flex-col justify-between"
	>
		<div class="flex items-start justify-between gap-2">
			<p class="text-[11px] font-semibold text-muted-foreground">
				{t('this_month_revenue')}
			</p>
			<span
				class="w-7 h-7 rounded-lg bg-sky-50 dark:bg-sky-500/15 text-sky-600 dark:text-sky-400 flex items-center justify-center shrink-0"
			>
				<TrendingUp class="w-3.5 h-3.5" />
			</span>
		</div>
		<p class="text-xl font-black font-mono text-foreground dark:text-white mt-1.5">
			{formatMoney(thisMonthRevenuePaisa)}
		</p>
		<p class="text-[10px] text-muted-foreground mt-3 leading-snug">
			{t('comm_114')}
			<span class="font-mono font-bold text-foreground">
				{formatMoney(thisMonthCommissionPaisa)}
			</span>
			<span class="text-muted-foreground">
				({formatNumber(commissionRate)}%)
			</span>
		</p>
	</div>

	<!-- Card 4: Total Paid Out -->
	<div
		class="rounded-2xl border border-border/80 bg-background p-4 flex flex-col justify-between"
	>
		<div class="flex items-start justify-between gap-2">
			<p class="text-[11px] font-semibold text-muted-foreground">
				{t('total_paid_out')}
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
		<p class="text-[10px] text-muted-foreground mt-3 leading-snug">
			{#if totalFeesPaidPaisa > 0}
				{t('total_fees_paid')}
				<span class="font-mono font-bold text-foreground">
					{formatMoney(totalFeesPaidPaisa)}
				</span>
			{:else if summary?.lifetime_net && summary.lifetime_net > 0}
				{t('lifetime_net')}
				<span class="font-mono font-bold text-foreground">
					{formatMoney(summary.lifetime_net)}
				</span>
			{:else}
				{t('settled_withdrawals')}
			{/if}
		</p>
	</div>

	<!-- Card 5: KAZI Wallet -->
	<div
		class="rounded-2xl border border-violet-200/80 dark:border-violet-500/30 bg-violet-50/40 dark:bg-violet-500/10 p-4 flex flex-col justify-between"
	>
		<div class="flex items-start justify-between gap-2">
			<p class="text-[11px] font-semibold text-violet-700 dark:text-violet-300">
				{t('ref_method_wallet')}
			</p>
			<span
				class="w-7 h-7 rounded-lg bg-primary/15 dark:bg-primary/30 text-primary dark:text-violet-300 flex items-center justify-center shrink-0"
			>
				<Zap class="w-3.5 h-3.5" />
			</span>
		</div>
		<p class="text-xl font-black font-mono text-primary dark:text-violet-300 mt-1.5">
			{formatMoney(walletBalancePaisa)}
		</p>
		<div class="mt-3">
			<span
				class="inline-flex items-center px-2 py-0.5 rounded-full text-[10px] font-bold bg-primary/10 dark:bg-primary/25 text-primary dark:text-violet-200 border border-primary/20 dark:border-violet-400/30"
			>
				{t('instant_0_fee')}
			</span>
		</div>
	</div>
</div>
