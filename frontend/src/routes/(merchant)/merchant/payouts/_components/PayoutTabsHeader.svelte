<script lang="ts">
	import { i18n, formatNumber, t} from '$lib/i18n/index.svelte.js';
	import { History, Receipt, Calculator, Percent } from 'lucide-svelte';

	let { payouts, commissions, activeTab = $bindable() } = $props();
</script>

<div
	class="px-5 py-4 border-b border-border/80 flex flex-col sm:flex-row sm:items-center justify-between gap-3"
>
	<div
		role="tablist"
		aria-label={t('ledger_tabs')}
		class="inline-flex items-center p-1 rounded-2xl bg-muted/80 self-start"
	>
		<button
			type="button"
			role="tab"
			aria-selected={activeTab === 'history'}
			onclick={() => (activeTab = 'history')}
			class="inline-flex items-center gap-1.5 px-4 py-2 rounded-xl text-xs font-bold transition-all cursor-pointer {activeTab ===
			'history'
				? 'bg-background text-primary dark:text-violet-300 shadow-xs'
				: 'text-muted-foreground hover:text-foreground dark:hover:text-white'}"
		>
			<History class="w-3.5 h-3.5" />
			<span>{t('payout_history')}</span>
			<span
				class="ml-0.5 px-1.5 py-0.5 rounded-full text-[10px] font-mono {activeTab === 'history'
					? 'bg-primary/10 dark:bg-primary/25 text-primary dark:text-violet-300'
					: 'bg-muted/80 text-muted-foreground'}"
			>
				{formatNumber(payouts.length)}
			</span>
		</button>
		<button
			type="button"
			role="tab"
			aria-selected={activeTab === 'commission'}
			onclick={() => (activeTab = 'commission')}
			class="inline-flex items-center gap-1.5 px-4 py-2 rounded-xl text-xs font-bold transition-all cursor-pointer {activeTab ===
			'commission'
				? 'bg-background text-primary dark:text-violet-300 shadow-xs'
				: 'text-muted-foreground hover:text-foreground dark:hover:text-white'}"
		>
			<Receipt class="w-3.5 h-3.5" />
			<span>{t('commission_breakdown')}</span>
			<span
				class="ml-0.5 px-1.5 py-0.5 rounded-full text-[10px] font-mono {activeTab ===
				'commission'
					? 'bg-primary/10 dark:bg-primary/25 text-primary dark:text-violet-300'
					: 'bg-muted/80 text-muted-foreground'}"
			>
				{formatNumber(commissions.length)}
			</span>
		</button>
		<button
			type="button"
			role="tab"
			aria-selected={activeTab === 'rates'}
			onclick={() => (activeTab = 'rates')}
			class="inline-flex items-center gap-1.5 px-4 py-2 rounded-xl text-xs font-bold transition-all cursor-pointer {activeTab ===
			'rates'
				? 'bg-background text-primary dark:text-violet-300 shadow-xs'
				: 'text-muted-foreground hover:text-foreground dark:hover:text-white'}"
		>
			<Percent class="w-3.5 h-3.5" />
			<span>Commission & Rates</span>
		</button>
		<button
			type="button"
			role="tab"
			aria-selected={activeTab === 'statement'}
			onclick={() => (activeTab = 'statement')}
			class="inline-flex items-center gap-1.5 px-4 py-2 rounded-xl text-xs font-bold transition-all cursor-pointer {activeTab ===
			'statement'
				? 'bg-background text-primary dark:text-violet-300 shadow-xs'
				: 'text-muted-foreground hover:text-foreground dark:hover:text-white'}"
		>
			<Calculator class="w-3.5 h-3.5" />
			<span>{t('statement')}</span>
		</button>
	</div>

	<p class="text-[11px] font-semibold text-muted-foreground">
		{#if activeTab === 'history'}
			{t('ui_showing_latest_payout_records', { p0: payouts.length })}
		{:else if activeTab === 'rates'}
			Read-only store, category & product commission rules + negotiation
		{:else if activeTab === 'statement'}
			{t('settlement_statement_bangladesh_time')}
		{:else}
			{t('ui_showing_latest_order_commissions', { p0: commissions.length })}
		{/if}
	</p>
</div>
