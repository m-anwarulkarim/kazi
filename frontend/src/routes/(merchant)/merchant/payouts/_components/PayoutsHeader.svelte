<script lang="ts">
	import { i18n, t} from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { ArrowDownToLine, RefreshCw, Download, Settings, ShoppingBag } from 'lucide-svelte';

	let { loading, refreshing, activeTab, loadAll, exportCsv } = $props();
</script>

<div
	class="flex flex-col md:flex-row md:items-center justify-between gap-4 pb-4 border-b border-slate-200/80 dark:border-slate-800"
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
			<span>{t('payouts_settlement')}</span>
		</h1>
		<p class="text-xs text-slate-500 dark:text-slate-400 mt-1">
			{t('withdraw_merchant_earnings_preview_live_fees_and_a')}
		</p>
	</div>

	<div class="flex items-center flex-wrap gap-2">
		<a
			href="/merchant/settings#payout-accounts"
			class="inline-flex items-center gap-1.5 px-3 py-2 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-xs font-bold text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800 transition-colors"
		>
			<Settings class="w-3.5 h-3.5 text-[#5B4DFF] dark:text-violet-400" />
			<span>{t('payout_accounts')}</span>
		</a>
		<a
			href="/merchant/orders"
			class="inline-flex items-center gap-1.5 px-3 py-2 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-xs font-bold text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800 transition-colors"
		>
			<ShoppingBag class="w-3.5 h-3.5 text-emerald-500" />
			<span>{t('orders')}</span>
		</a>
		<Button
			type="button"
			variant="outline"
			size="sm"
			onclick={exportCsv}
			disabled={loading || activeTab === 'statement'}
			class="rounded-xl text-xs font-bold h-9 px-3 border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800 cursor-pointer"
		>
			<Download class="w-3.5 h-3.5 mr-1.5 text-sky-500" />
			<span>{t('ord_export_csv')}</span>
		</Button>
		<Button
			type="button"
			variant="outline"
			size="sm"
			onclick={() => loadAll(true)}
			disabled={refreshing || loading}
			class="rounded-xl text-xs font-bold h-9 px-3 border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800 cursor-pointer"
		>
			<RefreshCw class="w-3.5 h-3.5 mr-1.5 {refreshing ? 'animate-spin' : ''}" />
			<span>{t('refresh')}</span>
		</Button>
	</div>
</div>
