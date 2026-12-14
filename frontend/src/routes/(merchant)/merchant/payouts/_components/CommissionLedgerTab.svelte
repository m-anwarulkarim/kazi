<script lang="ts">
	import { i18n, formatNumber, t} from '$lib/i18n/index.svelte.js';
	import { Clock, Percent } from 'lucide-svelte';
	import { formatDateTime, formatMoney, formatOrderRef, getPaymentMethodBadge } from '../helpers';

	let { payouts, commissions, commissionTotals } = $props();
</script>

<!-- Tab 2: Commission Breakdown Ledger -->
{#if commissions.length === 0}
	<div class="p-12 text-center space-y-2">
		<div
			class="w-12 h-12 rounded-2xl bg-muted text-muted-foreground flex items-center justify-center mx-auto"
		>
			<Percent class="w-6 h-6" />
		</div>
		<p class="text-sm font-bold text-foreground">
			{t('no_commission_records_yet')}
		</p>
		<p class="text-xs text-muted-foreground">
			{t('commission_breakdown_and_net_payouts_for_delivered')}
		</p>
	</div>
{:else}
	<div class="divide-y divide-border">
		{#each commissions as c (c.id)}
			{@const pmBadge = getPaymentMethodBadge(c.payment_method)}
			<div
				class="p-4 sm:p-5 flex flex-col sm:flex-row sm:items-center justify-between gap-3 hover:bg-muted/70/30 transition-colors"
			>
				<div class="space-y-1.5 min-w-0">
					<div class="flex items-center flex-wrap gap-2">
						<span class="text-sm font-black font-mono text-foreground dark:text-white">
							{formatOrderRef(c)}
						</span>
						{#if c.payment_method}
							<span
								class="inline-flex items-center px-2 py-0.5 rounded-lg border text-[10px] font-bold {pmBadge.cls}"
							>
								{pmBadge.label}
							</span>
						{/if}
						{#if c.order_status}
							<span
								class="inline-flex items-center px-2 py-0.5 rounded-lg bg-muted text-[10px] font-bold text-muted-foreground capitalize"
							>
								{c.order_status}
							</span>
						{/if}
					</div>

					<div
						class="flex items-center flex-wrap gap-x-3 gap-y-1 text-xs text-muted-foreground"
					>
						<span>
							{t('order_total')}
							<strong class="font-mono text-foreground dark:text-white">
								{formatMoney(c.order_total)}
							</strong>
						</span>
						<span class="text-muted-foreground">|</span>
						<span class="text-rose-600 dark:text-rose-400">
							{t('ui_commission_2', { p0: c.commission_rate })}
							<strong class="font-mono">-{formatMoney(c.commission_amt)}</strong>
						</span>
						{#if c.tax_on_commission && c.tax_on_commission > 0}
							<span class="text-muted-foreground">|</span>
							<span class="text-amber-600 dark:text-amber-400">
								{t('tax_107')}
								<strong class="font-mono">-{formatMoney(c.tax_on_commission)}</strong>
							</span>
						{/if}
					</div>

					<p class="text-[11px] text-muted-foreground inline-flex items-center gap-1">
						<Clock class="w-3 h-3" />
						<span>{formatDateTime(c.created_at)}</span>
					</p>
				</div>

				<div class="sm:text-right shrink-0 flex sm:flex-col items-baseline sm:items-end justify-between gap-1 pt-2 sm:pt-0 border-t sm:border-t-0 border-border">
					<span class="text-[10px] font-bold uppercase tracking-wider text-muted-foreground">
						{t('comm_sim_net_merchant')}
					</span>
					<span class="text-base font-black font-mono text-emerald-600 dark:text-emerald-400">
						{formatMoney(c.net_to_merchant)}
					</span>
				</div>
			</div>
		{/each}
	</div>

	<!-- Commission Summary Footer -->
	<div
		class="px-5 py-4 border-t border-border bg-muted/90/70 grid grid-cols-1 sm:grid-cols-3 gap-3 text-xs"
	>
		<div>
			<p class="text-[10px] font-bold uppercase tracking-wider text-muted-foreground">
				{t('ui_total_gross_orders', { p0: commissions.length })}
			</p>
			<p class="text-sm font-black font-mono text-foreground dark:text-white mt-0.5">
				{formatMoney(commissionTotals.gross)}
			</p>
		</div>
		<div>
			<p class="text-[10px] font-bold uppercase tracking-wider text-muted-foreground">
				{t('total_commission_tax')}
			</p>
			<p class="text-sm font-black font-mono text-rose-600 dark:text-rose-400 mt-0.5">
				-{formatMoney(commissionTotals.commission + commissionTotals.tax)}
				{#if commissionTotals.tax > 0}
					<span class="text-[10px] font-semibold text-muted-foreground ml-1">
						({t('tax_107')} {formatMoney(commissionTotals.tax)})
					</span>
				{/if}
			</p>
		</div>
		<div class="sm:text-right">
			<p class="text-[10px] font-bold uppercase tracking-wider text-emerald-600 dark:text-emerald-400">
				{t('total_net_to_merchant')}
			</p>
			<p class="text-base font-black font-mono text-emerald-600 dark:text-emerald-400 mt-0.5">
				{formatMoney(commissionTotals.net)}
			</p>
		</div>
	</div>
{/if}
