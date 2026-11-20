<script lang="ts">
	import { i18n, formatNumber } from '$lib/i18n/index.svelte.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Wallet, Clock, CheckCircle2, Zap } from 'lucide-svelte';
	import { formatMoney } from '../helpers';

	let { summary, availableBalancePaisa, pendingCashoutsPaisa, totalCashedOutPaisa, walletBalancePaisa, cashHeldPaisa, cashNettedPaisa, depositRequiredPaisa, maxDailyCashoutPaisa, todayCashedOutPaisa, dailyProgressPct, pendingCount } = $props();
</script>

<div class="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-4 gap-3.5">
	<!-- 1. Available Balance + Daily Limit Progress -->
	<div
		class="rounded-2xl border border-emerald-200/80 dark:border-emerald-500/25 bg-emerald-50/50 dark:bg-emerald-500/10 p-4 shadow-xs flex flex-col justify-between gap-2.5"
	>
		<div>
			<div class="flex items-center justify-between gap-2">
				<span class="text-[11px] font-bold text-emerald-800 dark:text-emerald-300 uppercase tracking-wide">
					{i18n.isBangla ? 'উপলব্ধ ব্যালেন্স' : 'Available Balance'}
				</span>
				<span
					class="w-7 h-7 rounded-lg bg-emerald-500/15 dark:bg-emerald-500/20 text-emerald-600 dark:text-emerald-400 flex items-center justify-center"
				>
					<Wallet class="w-4 h-4" />
				</span>
			</div>
			<p class="text-2xl font-black text-emerald-700 dark:text-emerald-300 mt-1.5 tracking-tight font-mono">
				{formatMoney(availableBalancePaisa)}
			</p>
			{#if cashHeldPaisa > 0}
				<p class="text-[10px] font-semibold text-amber-700 dark:text-amber-300 mt-1">
					{i18n.isBangla
						? `হাতের নগদ ${formatMoney(cashHeldPaisa)} — এর মধ্যে ${formatMoney(cashNettedPaisa)} আপনার আয় থেকে আটকে আছে`
						: `Cash in hand ${formatMoney(cashHeldPaisa)} — ${formatMoney(cashNettedPaisa)} of it is netted from your earnings`}
				</p>
				{#if depositRequiredPaisa > 0}
					<p class="text-[10px] font-bold text-rose-600 dark:text-rose-300 mt-0.5">
						{i18n.isBangla
							? `ক্যাশআউটের আগে ${formatMoney(depositRequiredPaisa)} নগদ জমা দিতে হবে`
							: `Deposit ${formatMoney(depositRequiredPaisa)} cash before you can cash out`}
					</p>
				{/if}
			{/if}
		</div>

		<div class="space-y-1">
			<div class="flex items-center justify-between text-[10px] font-semibold text-emerald-700/80 dark:text-emerald-300/80">
				<span>
					{i18n.isBangla
						? `আজ উত্তোলন: ${formatMoney(todayCashedOutPaisa)} / ${formatMoney(maxDailyCashoutPaisa)}`
						: `Today: ${formatMoney(todayCashedOutPaisa)} / ${formatMoney(maxDailyCashoutPaisa)}`}
				</span>
				<span>{formatNumber(dailyProgressPct)}%</span>
			</div>
			<div class="w-full h-1.5 rounded-full bg-emerald-200/80 dark:bg-emerald-950/60 overflow-hidden">
				<div
					class="h-full rounded-full transition-all duration-500 {dailyProgressPct >= 90
						? 'bg-amber-500'
						: 'bg-emerald-500'}"
					style="width: {dailyProgressPct}%"
				></div>
			</div>
		</div>
	</div>

	<!-- 2. Pending Cashouts -->
	<div
		class="rounded-2xl border border-amber-200/80 dark:border-amber-500/25 bg-amber-50/50 dark:bg-amber-500/10 p-4 shadow-xs flex flex-col justify-between gap-2.5"
	>
		<div>
			<div class="flex items-center justify-between gap-2">
				<span class="text-[11px] font-bold text-amber-800 dark:text-amber-300 uppercase tracking-wide">
					{i18n.isBangla ? 'পেন্ডিং' : 'Pending'}
				</span>
				<span
					class="w-7 h-7 rounded-lg bg-amber-500/15 dark:bg-amber-500/20 text-amber-600 dark:text-amber-400 flex items-center justify-center"
				>
					<Clock class="w-4 h-4" />
				</span>
			</div>
			<p class="text-2xl font-black text-amber-700 dark:text-amber-300 mt-1.5 tracking-tight font-mono">
				{formatMoney(pendingCashoutsPaisa)}
			</p>
		</div>

		<div class="flex items-center justify-between gap-2">
			<Badge
				variant="outline"
				class="text-[10px] font-bold bg-amber-100/80 text-amber-800 border-amber-300/80 dark:bg-amber-500/20 dark:text-amber-200 dark:border-amber-500/30"
			>
				{i18n.isBangla
					? `${formatNumber(pendingCount)}টি রিকোয়েস্ট প্রক্রিয়াধীন`
					: `${pendingCount} request${pendingCount === 1 ? '' : 's'} in queue`}
			</Badge>
		</div>
	</div>

	<!-- 3. Total Cashed Out -->
	<div
		class="rounded-2xl border border-indigo-200/80 dark:border-indigo-500/25 bg-indigo-50/50 dark:bg-indigo-500/10 p-4 shadow-xs flex flex-col justify-between gap-2.5"
	>
		<div>
			<div class="flex items-center justify-between gap-2">
				<span class="text-[11px] font-bold text-indigo-800 dark:text-indigo-300 uppercase tracking-wide">
					{i18n.isBangla ? 'মোট ক্যাশআউট' : 'Total Cashed Out'}
				</span>
				<span
					class="w-7 h-7 rounded-lg bg-indigo-500/15 dark:bg-indigo-500/20 text-indigo-600 dark:text-indigo-400 flex items-center justify-center"
				>
					<CheckCircle2 class="w-4 h-4" />
				</span>
			</div>
			<p class="text-2xl font-black text-indigo-700 dark:text-indigo-300 mt-1.5 tracking-tight font-mono">
				{formatMoney(totalCashedOutPaisa)}
			</p>
		</div>

		<p class="text-[11px] font-medium text-indigo-700/80 dark:text-indigo-300/80 truncate">
			{#if typeof summary?.total_earnings === 'number'}
				{i18n.isBangla
					? `মোট আয়: ${formatMoney(summary.total_earnings)}`
					: `Total earnings: ${formatMoney(summary.total_earnings)}`}
			{:else}
				{i18n.isBangla ? 'সফলভাবে পরিশোধিত মোট অর্থ' : 'Lifetime completed payouts'}
			{/if}
		</p>
	</div>

	<!-- 4. KAZI Wallet -->
	<div
		class="rounded-2xl border border-violet-200/80 dark:border-violet-500/25 bg-violet-50/50 dark:bg-violet-500/10 p-4 shadow-xs flex flex-col justify-between gap-2.5"
	>
		<div>
			<div class="flex items-center justify-between gap-2">
				<span class="text-[11px] font-bold text-violet-800 dark:text-violet-300 uppercase tracking-wide">
					{i18n.isBangla ? 'কাজী ওয়ালেট' : 'KAZI Wallet'}
				</span>
				<span
					class="w-7 h-7 rounded-lg bg-[#5B4DFF]/15 dark:bg-violet-500/20 text-[#5B4DFF] dark:text-violet-300 flex items-center justify-center"
				>
					<Zap class="w-4 h-4" />
				</span>
			</div>
			<p class="text-2xl font-black text-[#5B4DFF] dark:text-violet-300 mt-1.5 tracking-tight font-mono">
				{formatMoney(walletBalancePaisa)}
			</p>
		</div>

		<div class="flex items-center justify-between gap-2">
			<Badge
				variant="outline"
				class="text-[10px] font-bold bg-violet-100/90 text-[#5B4DFF] border-violet-300/80 dark:bg-violet-500/20 dark:text-violet-200 dark:border-violet-500/30 gap-1"
			>
				<Zap class="w-3 h-3" />
				<span>{i18n.isBangla ? 'ইনস্ট্যান্ট ট্রান্সফার' : 'Instant Transfer'}</span>
			</Badge>
		</div>
	</div>
</div>
