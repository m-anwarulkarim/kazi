<script lang="ts">
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Wallet, ArrowDownToLine, RefreshCw, TrendingUp, UserCheck } from 'lucide-svelte';

	let { loading, refreshing, loadData } = $props();
</script>

<div
	class="flex flex-col sm:flex-row sm:items-center justify-between gap-4 pb-4 border-b border-slate-200/80 dark:border-slate-800"
>
	<div>
		<h1
			class="text-2xl font-black text-slate-900 dark:text-white tracking-tight flex items-center gap-2.5"
		>
			<span
				class="w-10 h-10 rounded-xl bg-[#5B4DFF]/10 dark:bg-[#5B4DFF]/20 text-[#5B4DFF] dark:text-violet-400 flex items-center justify-center shrink-0"
			>
				<ArrowDownToLine class="w-5 h-5" />
			</span>
			<span>{i18n.isBangla ? 'ইনস্ট্যান্ট ক্যাশআউট' : 'Instant Cashout'}</span>
		</h1>
		<p class="text-xs text-slate-500 dark:text-slate-400 mt-1">
			{i18n.isBangla
				? 'আপনার আয় তাৎক্ষণিকভাবে বিকাশ, নগদ, রকেট, ব্যাংক বা কাজী ওয়ালেটে উত্তোলন করুন'
				: 'Withdraw your delivery earnings to bKash, Nagad, Rocket, Bank or KAZI Wallet'}
		</p>
	</div>

	<div class="flex items-center flex-wrap gap-2">
		<a
			href="/rider/earnings"
			class="inline-flex items-center gap-1.5 px-3 py-2 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-xs font-bold text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800 transition-colors"
		>
			<TrendingUp class="w-3.5 h-3.5 text-emerald-500" />
			<span>{i18n.isBangla ? 'আয়ের হিসাব' : 'Earnings'}</span>
		</a>
		<a
			href="/rider/profile"
			class="inline-flex items-center gap-1.5 px-3 py-2 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-xs font-bold text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800 transition-colors"
		>
			<UserCheck class="w-3.5 h-3.5 text-[#5B4DFF] dark:text-violet-400" />
			<span>{i18n.isBangla ? 'পেআউট অ্যাকাউন্ট' : 'Payout Account'}</span>
		</a>
		<Button
			variant="outline"
			size="sm"
			onclick={() => loadData(true)}
			disabled={refreshing || loading}
			class="rounded-xl text-xs font-bold h-9 px-3 border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800 cursor-pointer"
		>
			<RefreshCw class="w-3.5 h-3.5 mr-1.5 {refreshing ? 'animate-spin' : ''}" />
			<span>{i18n.isBangla ? 'রিফ্রেশ' : 'Refresh'}</span>
		</Button>
	</div>
</div>
