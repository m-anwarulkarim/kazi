<script lang="ts">
	import { i18n, t} from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { ArrowDownToLine, RefreshCw, Download, Settings, ShoppingBag } from 'lucide-svelte';

	let { loading, refreshing, activeTab, loadAll, exportCsv } = $props();
</script>

<div
	class="flex flex-col md:flex-row md:items-center justify-between gap-4 pb-4 border-b border-border/80"
>
	<div>
		<h1
			class="text-2xl font-black text-foreground dark:text-white tracking-tight flex items-center gap-2.5"
		>
			<span
				class="w-10 h-10 rounded-xl bg-primary/10 dark:bg-primary/20 text-primary dark:text-violet-400 flex items-center justify-center shrink-0"
			>
				<ArrowDownToLine class="w-5 h-5" />
			</span>
			<span>{t('payouts_settlement')}</span>
		</h1>
		<p class="text-xs text-muted-foreground mt-1">
			{t('withdraw_merchant_earnings_preview_live_fees_and_a')}
		</p>
	</div>

	<div class="flex items-center flex-wrap gap-2">
		<a
			href="/merchant/settings#payout-accounts"
			class="inline-flex items-center gap-1.5 px-3 py-2 rounded-xl border border-border bg-background text-xs font-bold text-foreground hover:bg-muted transition-colors"
		>
			<Settings class="w-3.5 h-3.5 text-primary dark:text-violet-400" />
			<span>{t('payout_accounts')}</span>
		</a>
		<a
			href="/merchant/orders"
			class="inline-flex items-center gap-1.5 px-3 py-2 rounded-xl border border-border bg-background text-xs font-bold text-foreground hover:bg-muted transition-colors"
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
			class="rounded-xl text-xs font-bold h-9 px-3 border-border bg-background text-foreground hover:bg-muted cursor-pointer"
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
			class="rounded-xl text-xs font-bold h-9 px-3 border-border bg-background text-foreground hover:bg-muted cursor-pointer"
		>
			<RefreshCw class="w-3.5 h-3.5 mr-1.5 {refreshing ? 'animate-spin' : ''}" />
			<span>{t('refresh')}</span>
		</Button>
	</div>
</div>
