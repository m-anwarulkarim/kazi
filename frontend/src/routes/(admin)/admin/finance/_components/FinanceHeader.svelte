<script lang="ts">
	import { Button } from '$lib/components/ui/button/index.js';
	import { Landmark, RefreshCw, Download } from 'lucide-svelte';
	import { i18n, t } from '$lib/i18n/index.svelte.js';

	let { loading, loadFinance, exportCurrentTabCsv } = $props();
</script>

<div class="flex items-start sm:items-center justify-between flex-wrap gap-3">
	<div>
		<h1 class="text-2xl font-black text-slate-900 dark:text-white flex items-center gap-2.5">
			<span
				class="w-10 h-10 rounded-2xl bg-[#5B4DFF]/10 dark:bg-[#5B4DFF]/20 text-[#5B4DFF] dark:text-violet-400 flex items-center justify-center shrink-0"
			>
				<Landmark class="w-5 h-5" />
			</span>
			{t('ui_finance_ledger_payout_center')}
		</h1>
		<p class="text-xs text-slate-500 dark:text-slate-400 mt-1">
			{t('ui_platform_gmv_commission_ledger_merchant_se')}
		</p>
	</div>
	<div class="flex items-center gap-2">
		<Button
			variant="outline"
			size="sm"
			onclick={exportCurrentTabCsv}
			disabled={loading}
			class="rounded-xl text-xs font-semibold cursor-pointer border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800"
		>
			<Download class="w-3.5 h-3.5 mr-1.5" /> {t('ord_export_csv')}
		</Button>
		<Button
			variant="outline"
			size="sm"
			onclick={loadFinance}
			disabled={loading}
			class="rounded-xl text-xs font-semibold cursor-pointer border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800"
		>
			<RefreshCw class="w-3.5 h-3.5 mr-1.5 {loading ? 'animate-spin' : ''}" /> {t('refresh')}
		</Button>
	</div>
</div>
