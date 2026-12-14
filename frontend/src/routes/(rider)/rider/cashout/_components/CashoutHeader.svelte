<script lang="ts">
	import { i18n, t} from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Wallet, ArrowDownToLine, RefreshCw, TrendingUp, UserCheck } from 'lucide-svelte';

	let { loading, refreshing, loadData } = $props();
</script>

<div
	class="flex flex-col sm:flex-row sm:items-center justify-between gap-4 pb-4 border-b border-border"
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
			<span>{t('instant_cashout')}</span>
		</h1>
		<p class="text-xs text-muted-foreground dark:text-muted-foreground mt-1">
			{t('withdraw_your_delivery_earnings_to_bkash_nagad_roc')}
		</p>
	</div>

	<div class="flex items-center flex-wrap gap-2">
		<a
			href="/rider/earnings"
			class="inline-flex items-center gap-1.5 px-3 py-2 rounded-xl border border-border bg-background text-xs font-bold text-foreground hover:bg-muted transition-colors"
		>
			<TrendingUp class="w-3.5 h-3.5 text-emerald-500" />
			<span>{t('earnings')}</span>
		</a>
		<a
			href="/rider/profile"
			class="inline-flex items-center gap-1.5 px-3 py-2 rounded-xl border border-border bg-background text-xs font-bold text-foreground hover:bg-muted transition-colors"
		>
			<UserCheck class="w-3.5 h-3.5 text-primary dark:text-violet-400" />
			<span>{t('payout_account')}</span>
		</a>
		<Button
			variant="outline"
			size="sm"
			onclick={() => loadData(true)}
			disabled={refreshing || loading}
			class="rounded-xl text-xs font-bold h-9 px-3 border-border bg-background text-foreground hover:bg-muted cursor-pointer"
		>
			<RefreshCw class="w-3.5 h-3.5 mr-1.5 {refreshing ? 'animate-spin' : ''}" />
			<span>{t('refresh')}</span>
		</Button>
	</div>
</div>
