<script lang="ts">
	import { i18n, formatNumber, t} from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Wallet, Clock, CheckCircle2, History, AlertTriangle, Copy, Check, Ban, Landmark } from 'lucide-svelte';
	import { formatDateTime, formatMoney, getMethodConfig, getMethodLabel, getStatusBadge } from '../helpers';

	let { history, statusFilter = $bindable(), copiedId, cancelTarget = $bindable(), historyCounts, filterTabs, filteredHistory, copyReference } = $props();
</script>

<div
	class="bg-background rounded-3xl border border-border shadow-xs overflow-hidden"
>
	<div
		class="p-5 border-b border-border flex flex-col md:flex-row md:items-center justify-between gap-3"
	>
		<div class="flex items-center gap-2.5">
			<span
				class="w-9 h-9 rounded-xl bg-muted text-muted-foreground dark:text-muted-foreground/70 flex items-center justify-center shrink-0"
			>
				<History class="w-4 h-4" />
			</span>
			<div>
				<h2 class="text-base font-black text-foreground dark:text-white">
					{t('cashout_history')}
				</h2>
				<p class="text-[11px] text-muted-foreground dark:text-muted-foreground">
					{`${history.length} total request${history.length === 1 ? '' : 's'}`}
				</p>
			</div>
		</div>

		<!-- Status Filter Pills -->
		<div class="flex items-center flex-wrap gap-1.5">
			{#each filterTabs as tab (tab.key)}
				{@const count = historyCounts[tab.key] ?? 0}
				{#if tab.key === 'all' || count > 0}
					<button
						type="button"
						onclick={() => (statusFilter = tab.key)}
						class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl text-xs font-bold border transition-all cursor-pointer {statusFilter ===
						tab.key
							? 'bg-primary text-white border-primary shadow-xs'
							: 'bg-muted dark:bg-slate-950 text-muted-foreground dark:text-muted-foreground/70 border-border hover:bg-muted'}"
					>
						<span>{tab.label}</span>
						<span
							class="px-1.5 py-0.5 rounded-full text-[10px] font-bold {statusFilter === tab.key
								? 'bg-background/20 text-white'
								: 'bg-slate-200/80 text-muted-foreground dark:text-muted-foreground'}"
						>
							{formatNumber(count)}
						</span>
					</button>
				{/if}
			{/each}
		</div>
	</div>

	{#if history.length === 0}
		<div class="py-14 px-6 text-center space-y-2.5">
			<div
				class="w-14 h-14 rounded-2xl bg-muted text-muted-foreground dark:text-muted-foreground flex items-center justify-center mx-auto"
			>
				<Landmark class="w-7 h-7" />
			</div>
			<p class="text-sm font-bold text-foreground">
				{t('no_cashout_requests_yet')}
			</p>
			<p class="text-xs text-muted-foreground dark:text-muted-foreground max-w-sm mx-auto">
				{t('use_the_form_above_to_make_your_first_instant_cash')}
			</p>
		</div>
	{:else if filteredHistory.length === 0}
		<div class="py-12 px-6 text-center space-y-3">
			<History class="w-10 h-10 text-muted-foreground/70 dark:text-foreground mx-auto" />
			<p class="text-sm font-bold text-foreground">
				{t('no_cashouts_match_this_status_filter')}
			</p>
			<Button
				variant="outline"
				size="sm"
				onclick={() => (statusFilter = 'all')}
				class="rounded-xl text-xs font-bold cursor-pointer"
			>
				{t('show_all')}
			</Button>
		</div>
	{:else}
		<div class="divide-y divide-border">
			{#each filteredHistory as req (req.id)}
				{@const mCfg = getMethodConfig(req.method)}
				{@const MIcon = mCfg.icon}
				{@const st = getStatusBadge(req.status)}
				<div
					class="p-4 sm:p-5 hover:bg-muted/70/40 transition-colors flex flex-col sm:flex-row sm:items-start justify-between gap-4"
				>
					<div class="flex items-start gap-3.5 min-w-0 flex-1">
						<div
							class="w-10 h-10 rounded-xl {mCfg.iconBg} text-white flex items-center justify-center shrink-0 shadow-xs mt-0.5"
						>
							<MIcon class="w-5 h-5" />
						</div>

						<div class="space-y-1.5 min-w-0 flex-1">
							<div class="flex items-center flex-wrap gap-2">
								<span class="text-base font-black font-mono text-foreground dark:text-white">
									{formatMoney(req.amount)}
								</span>
								<Badge variant="outline" class="text-[11px] font-bold {mCfg.pillCls}">
									{getMethodLabel(mCfg)}
								</Badge>
								<Badge variant="outline" class="text-[11px] font-bold {st.cls}">
									{st.label}
								</Badge>
							</div>

							<div
								class="flex items-center flex-wrap gap-x-3 gap-y-1 text-xs text-muted-foreground dark:text-muted-foreground"
							>
								{#if req.method.toLowerCase() === 'wallet'}
									<span class="font-semibold text-primary dark:text-violet-400">
										{t('kazi_wallet_instant')}
									</span>
								{:else}
									{#if req.account_number}
										<span class="font-mono font-bold text-foreground">
											{req.account_number}
										</span>
									{/if}
									{#if req.account_name}
										<span class="text-muted-foreground dark:text-muted-foreground">
											({req.account_name})
										</span>
									{/if}
								{/if}
							</div>

							<div
								class="flex items-center flex-wrap gap-x-4 gap-y-1 text-[11px] text-muted-foreground dark:text-muted-foreground"
							>
								<span class="inline-flex items-center gap-1">
									<Clock class="w-3 h-3" />
									{t('requested_112')}
									{formatDateTime(req.created_at)}
								</span>
								{#if req.processed_at}
									<span class="inline-flex items-center gap-1 text-emerald-600 dark:text-emerald-400">
										<CheckCircle2 class="w-3 h-3" />
										{t('processed')}
										{formatDateTime(req.processed_at)}
									</span>
								{/if}
							</div>

							{#if req.reference_id}
								<div class="pt-1">
									<span
										class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg bg-emerald-50 dark:bg-emerald-500/15 border border-emerald-200/80 dark:border-emerald-500/30 text-[11px] font-mono font-bold text-emerald-700 dark:text-emerald-300"
									>
										<span>TrxID: {req.reference_id}</span>
										<button
											type="button"
											onclick={() => copyReference(req.reference_id!, req.id)}
											aria-label={t('copy_trxid')}
											title={t('copy_trxid')}
											class="p-0.5 rounded hover:bg-emerald-200/60 dark:hover:bg-emerald-500/25 transition-colors cursor-pointer"
										>
											{#if copiedId === req.id}
												<Check class="w-3.5 h-3.5 text-emerald-600 dark:text-emerald-300" />
											{:else}
												<Copy class="w-3.5 h-3.5" />
											{/if}
										</button>
									</span>
								</div>
							{/if}

							{#if req.failure_reason}
								<div
									class="mt-1.5 inline-flex items-start gap-2 px-3 py-2 rounded-xl bg-rose-50 dark:bg-rose-500/15 border border-rose-200/80 dark:border-rose-500/30 text-xs text-rose-700 dark:text-rose-300"
								>
									<AlertTriangle class="w-4 h-4 shrink-0 mt-0.5" />
									<span>
										<strong>
											{req.status === 'cancelled'
												? t('reason')
												: t('failure_reason')}
										</strong>
										{req.failure_reason}
									</span>
								</div>
							{/if}
						</div>
					</div>

					{#if req.status === 'pending'}
						<div class="shrink-0 sm:self-center">
							<Button
								variant="outline"
								size="sm"
								onclick={() => (cancelTarget = req)}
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
</div>
