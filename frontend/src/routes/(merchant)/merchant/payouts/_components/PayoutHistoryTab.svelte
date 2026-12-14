<script lang="ts">
	import { i18n, formatNumber, t} from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Wallet, Clock, CheckCircle2, History, AlertTriangle, Copy, Check, Ban } from 'lucide-svelte';
	import { formatDateTime, formatMoney, getMethodConfig, getMethodLabel, getStatusBadge } from '../helpers';

	let { payouts, statusFilter = $bindable(), copiedId, cancelTarget = $bindable(), historyCounts, filterTabs, filteredPayouts, copyReference } = $props();
</script>

<!-- Status Filter Pills -->
<div
	class="px-5 py-3 border-b border-border/80 bg-muted/50/40 flex items-center flex-wrap gap-1.5"
>
	{#each filterTabs as f (f.key)}
		{@const count = historyCounts[f.key]}
		{@const isActive = statusFilter === f.key}
		<button
			type="button"
			onclick={() => (statusFilter = f.key)}
			class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl text-[11px] font-bold transition-all cursor-pointer border {isActive
				? 'bg-primary text-white border-primary shadow-xs'
				: 'bg-background text-muted-foreground border-border hover:border-border dark:hover:border-border'}"
		>
			<span>{f.label}</span>
			<span
				class="px-1.5 py-0.2 rounded-full text-[10px] font-mono {isActive
					? 'bg-background/20 text-white'
					: 'bg-muted text-muted-foreground'}"
			>
				{formatNumber(count)}
			</span>
		</button>
	{/each}
</div>

<!-- Payout History List -->
{#if filteredPayouts.length === 0}
	<div class="p-12 text-center space-y-2">
		<div
			class="w-12 h-12 rounded-2xl bg-muted text-muted-foreground flex items-center justify-center mx-auto"
		>
			<History class="w-6 h-6" />
		</div>
		<p class="text-sm font-bold text-foreground">
			{t('no_payout_records_found')}
		</p>
		<p class="text-xs text-muted-foreground">
			{statusFilter === 'all'
				? t('submit_your_first_payout_request_using_the_form_ab')
				: t('there_are_no_payouts_with_this_status')}
		</p>
	</div>
{:else}
	<div class="divide-y divide-border">
		{#each filteredPayouts as p (p.id)}
			{@const mCfg = getMethodConfig(p.method)}
			{@const MethodIcon = mCfg.icon}
			{@const st = getStatusBadge(p.status)}
			<div
				class="p-4 sm:p-5 flex flex-col sm:flex-row sm:items-start justify-between gap-4 hover:bg-muted/70/30 transition-colors"
			>
				<div class="flex items-start gap-3.5 min-w-0">
					<div
						class="w-10 h-10 rounded-xl {mCfg.iconBg} text-white flex items-center justify-center shrink-0 mt-0.5 shadow-xs"
					>
						<MethodIcon class="w-5 h-5" />
					</div>

					<div class="min-w-0 space-y-1.5">
						<div class="flex items-center flex-wrap gap-2">
							<span class="text-base font-black font-mono text-foreground dark:text-white">
								{formatMoney(p.net_amount)}
							</span>
							<Badge class="{st.cls} border text-[10px] font-bold">
								{st.label}
							</Badge>
							<span
								class="inline-flex items-center px-2 py-0.5 rounded-lg border text-[10px] font-bold {mCfg.pillCls}"
							>
								{getMethodLabel(mCfg)}
							</span>
						</div>

						<!-- Gross & Fee Breakdown when fee > 0 -->
						{#if p.fee > 0}
							<div
								class="flex items-center flex-wrap gap-x-2.5 gap-y-0.5 text-[11px] text-muted-foreground font-mono"
							>
								<span>
									{t('gross')}
									<strong class="text-foreground">
										{formatMoney(p.amount)}
									</strong>
								</span>
								<span>•</span>
								<span class="text-rose-600 dark:text-rose-400">
									{t('fee_15')} -{formatMoney(p.fee)}
								</span>
								<span>•</span>
								<span class="text-emerald-600 dark:text-emerald-400 font-bold">
									{t('net_110')} {formatMoney(p.net_amount)}
								</span>
							</div>
						{/if}

						<!-- Account Info -->
						<div class="flex items-center flex-wrap gap-x-2 gap-y-0.5 text-xs">
							{#if mCfg.value === 'wallet'}
								<span class="font-semibold text-primary dark:text-violet-300">
									{t('kazi_wallet_instant_credit_111')}
								</span>
							{:else}
								{#if p.account_number}
									<span class="font-mono font-bold text-foreground">
										{p.account_number}
									</span>
								{/if}
								{#if p.account_name}
									<span class="text-muted-foreground">
										({p.account_name})
									</span>
								{/if}
							{/if}
						</div>

						<!-- Timestamps -->
						<div
							class="flex items-center flex-wrap gap-x-4 gap-y-1 text-[11px] text-muted-foreground"
						>
							<span class="inline-flex items-center gap-1">
								<Clock class="w-3 h-3" />
								{t('requested_112')}
								{formatDateTime(p.created_at)}
							</span>
							{#if p.settled_at}
								<span class="inline-flex items-center gap-1 text-emerald-600 dark:text-emerald-400">
									<CheckCircle2 class="w-3 h-3" />
									{t('settled')}
									{formatDateTime(p.settled_at)}
								</span>
							{/if}
						</div>

						<!-- Reference ID (TrxID) with 1-click Copy -->
						{#if p.reference_id}
							<div class="pt-0.5">
								<span
									class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg bg-emerald-50 dark:bg-emerald-500/15 border border-emerald-200/80 dark:border-emerald-500/30 text-[11px] font-mono font-bold text-emerald-700 dark:text-emerald-300"
								>
									<span>TrxID: {p.reference_id}</span>
									<button
										type="button"
										onclick={() => copyReference(p.reference_id!, p.id)}
										aria-label={t('copy_trxid')}
										title={t('copy_trxid')}
										class="p-0.5 rounded hover:bg-emerald-200/60 dark:hover:bg-emerald-500/25 transition-colors cursor-pointer"
									>
										{#if copiedId === p.id}
											<Check class="w-3.5 h-3.5 text-emerald-600 dark:text-emerald-300" />
										{:else}
											<Copy class="w-3.5 h-3.5" />
										{/if}
									</button>
								</span>
							</div>
						{/if}

						<!-- Failure / Rejection Reason Callout -->
						{#if p.failure_reason}
							<div
								class="mt-1.5 inline-flex items-start gap-2 px-3 py-2 rounded-xl bg-rose-50 dark:bg-rose-500/15 border border-rose-200/80 dark:border-rose-500/30 text-xs text-rose-700 dark:text-rose-300"
							>
								<AlertTriangle class="w-4 h-4 shrink-0 mt-0.5" />
								<span>
									<strong>
										{p.status === 'cancelled'
											? t('cancel_reason_113')
											: p.status === 'rejected'
												? t('rejection_reason_66')
												: t('failure_reason')}
									</strong>
									{p.failure_reason}
								</span>
							</div>
						{/if}
					</div>
				</div>

				{#if p.status === 'pending'}
					<div class="shrink-0 sm:self-center">
						<Button
							type="button"
							variant="outline"
							size="sm"
							onclick={() => (cancelTarget = p)}
							class="rounded-xl text-xs font-bold border-rose-200 dark:border-rose-500/30 text-rose-600 dark:text-rose-400 bg-rose-50/50 dark:bg-rose-500/10 hover:bg-rose-100 dark:hover:bg-rose-500/20 cursor-pointer"
						>
							<Ban class="w-3.5 h-3.5 mr-1.5" />
							<span>{t('cancel')}</span>
						</Button>
					</div>
				{/if}
			</div>
		{/each}
	</div>
{/if}
