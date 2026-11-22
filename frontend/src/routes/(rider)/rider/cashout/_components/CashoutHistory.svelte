<script lang="ts">
	import { i18n, formatNumber } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Wallet, Clock, CheckCircle2, History, AlertTriangle, Copy, Check, Ban, Landmark } from 'lucide-svelte';
	import { formatDateTime, formatMoney, getMethodConfig, getMethodLabel, getStatusBadge } from '../helpers';

	let { history, statusFilter = $bindable(), copiedId, cancelTarget = $bindable(), historyCounts, filterTabs, filteredHistory, copyReference } = $props();
</script>

<div
	class="bg-white dark:bg-slate-900 rounded-3xl border border-slate-200/80 dark:border-slate-800 shadow-xs overflow-hidden"
>
	<div
		class="p-5 border-b border-slate-100 dark:border-slate-800 flex flex-col md:flex-row md:items-center justify-between gap-3"
	>
		<div class="flex items-center gap-2.5">
			<span
				class="w-9 h-9 rounded-xl bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300 flex items-center justify-center shrink-0"
			>
				<History class="w-4 h-4" />
			</span>
			<div>
				<h2 class="text-base font-black text-slate-900 dark:text-white">
					{i18n.isBangla ? 'ক্যাশআউট ইতিহাস' : 'Cashout History'}
				</h2>
				<p class="text-[11px] text-slate-500 dark:text-slate-400">
					{i18n.isBangla
						? `মোট ${formatNumber(history.length)}টি লেনদেন`
						: `${history.length} total request${history.length === 1 ? '' : 's'}`}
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
							? 'bg-[#5B4DFF] text-white border-[#5B4DFF] shadow-xs'
							: 'bg-slate-50 dark:bg-slate-950 text-slate-600 dark:text-slate-300 border-slate-200 dark:border-slate-700 hover:bg-slate-100 dark:hover:bg-slate-800'}"
					>
						<span>{tab.label}</span>
						<span
							class="px-1.5 py-0.5 rounded-full text-[10px] font-bold {statusFilter === tab.key
								? 'bg-white/20 text-white'
								: 'bg-slate-200/80 dark:bg-slate-800 text-slate-600 dark:text-slate-400'}"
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
				class="w-14 h-14 rounded-2xl bg-slate-100 dark:bg-slate-800 text-slate-400 dark:text-slate-500 flex items-center justify-center mx-auto"
			>
				<Landmark class="w-7 h-7" />
			</div>
			<p class="text-sm font-bold text-slate-700 dark:text-slate-200">
				{i18n.isBangla
					? 'এখনো কোনো ক্যাশআউট করা হয়নি'
					: 'No cashout requests yet'}
			</p>
			<p class="text-xs text-slate-500 dark:text-slate-400 max-w-sm mx-auto">
				{i18n.isBangla
					? 'উপরের ফর্ম ব্যবহার করে আপনার প্রথম ইনস্ট্যান্ট ক্যাশআউট রিকোয়েস্ট জমা দিন।'
					: 'Use the form above to make your first instant cashout request.'}
			</p>
		</div>
	{:else if filteredHistory.length === 0}
		<div class="py-12 px-6 text-center space-y-3">
			<History class="w-10 h-10 text-slate-300 dark:text-slate-700 mx-auto" />
			<p class="text-sm font-bold text-slate-700 dark:text-slate-200">
				{i18n.isBangla
					? 'এই স্ট্যাটাসে কোনো ক্যাশআউট পাওয়া যায়নি'
					: 'No cashouts match this status filter'}
			</p>
			<Button
				variant="outline"
				size="sm"
				onclick={() => (statusFilter = 'all')}
				class="rounded-xl text-xs font-bold cursor-pointer dark:border-slate-700"
			>
				{i18n.isBangla ? 'সব দেখুন' : 'Show All'}
			</Button>
		</div>
	{:else}
		<div class="divide-y divide-slate-100 dark:divide-slate-800">
			{#each filteredHistory as req (req.id)}
				{@const mCfg = getMethodConfig(req.method)}
				{@const MIcon = mCfg.icon}
				{@const st = getStatusBadge(req.status)}
				<div
					class="p-4 sm:p-5 hover:bg-slate-50/70 dark:hover:bg-slate-800/40 transition-colors flex flex-col sm:flex-row sm:items-start justify-between gap-4"
				>
					<div class="flex items-start gap-3.5 min-w-0 flex-1">
						<div
							class="w-10 h-10 rounded-xl {mCfg.iconBg} text-white flex items-center justify-center shrink-0 shadow-xs mt-0.5"
						>
							<MIcon class="w-5 h-5" />
						</div>

						<div class="space-y-1.5 min-w-0 flex-1">
							<div class="flex items-center flex-wrap gap-2">
								<span class="text-base font-black font-mono text-slate-900 dark:text-white">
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
								class="flex items-center flex-wrap gap-x-3 gap-y-1 text-xs text-slate-600 dark:text-slate-400"
							>
								{#if req.method.toLowerCase() === 'wallet'}
									<span class="font-semibold text-[#5B4DFF] dark:text-violet-400">
										{i18n.isBangla ? 'কাজী ওয়ালেট (তাৎক্ষণিক)' : 'KAZI Wallet (Instant)'}
									</span>
								{:else}
									{#if req.account_number}
										<span class="font-mono font-bold text-slate-800 dark:text-slate-200">
											{req.account_number}
										</span>
									{/if}
									{#if req.account_name}
										<span class="text-slate-500 dark:text-slate-400">
											({req.account_name})
										</span>
									{/if}
								{/if}
							</div>

							<div
								class="flex items-center flex-wrap gap-x-4 gap-y-1 text-[11px] text-slate-500 dark:text-slate-400"
							>
								<span class="inline-flex items-center gap-1">
									<Clock class="w-3 h-3" />
									{i18n.isBangla ? 'অনুরোধ:' : 'Requested:'}
									{formatDateTime(req.created_at)}
								</span>
								{#if req.processed_at}
									<span class="inline-flex items-center gap-1 text-emerald-600 dark:text-emerald-400">
										<CheckCircle2 class="w-3 h-3" />
										{i18n.isBangla ? 'প্রসেসড:' : 'Processed:'}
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
											aria-label={i18n.isBangla ? 'TrxID কপি করুন' : 'Copy TrxID'}
											title={i18n.isBangla ? 'TrxID কপি করুন' : 'Copy TrxID'}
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
												? i18n.isBangla
													? 'বাতিলের কারণ:'
													: 'Reason:'
												: i18n.isBangla
													? 'ব্যর্থতার কারণ:'
													: 'Failure Reason:'}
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
								<span>{i18n.isBangla ? 'বাতিল করুন' : 'Cancel'}</span>
							</Button>
						</div>
					{/if}
				</div>
			{/each}
		</div>
	{/if}
</div>
