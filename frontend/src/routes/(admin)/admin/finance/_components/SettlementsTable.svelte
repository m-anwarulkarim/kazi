<script lang="ts">
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { CheckCircle2, Clock, Copy, Check, AlertTriangle, XCircle, Store, Loader2, CreditCard, PlayCircle } from 'lucide-svelte';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { formatDateTime, formatTaka, getMethodBadgeStyle, getSettlementNet, getStatusBadge } from '../helpers';

	let { copiedKey, actionBusyId, filteredSettlements, copyText, openPayoutModalForSettlement, openRejectModalForSettlement, markProcessing } = $props();
</script>

<!-- TAB 1: MERCHANT SETTLEMENTS -->
{#if filteredSettlements.length === 0}
	<div class="py-16 px-6 text-center space-y-2">
		<Store class="w-10 h-10 mx-auto text-slate-300 dark:text-slate-700" />
		<p class="text-sm font-bold text-slate-700 dark:text-slate-300">
			{i18n.isBangla ? 'কোনো মার্চেন্ট সেটেলমেন্ট পাওয়া যায়নি' : 'No merchant settlements found'}
		</p>
		<p class="text-xs text-slate-400 dark:text-slate-500">
			{i18n.isBangla ? 'ফিল্টার পরিবর্তন করুন অথবা রিফ্রেশ বাটনে ক্লিক করুন' : 'Change filter options or refresh the list'}
		</p>
	</div>
{:else}
	<div class="divide-y divide-slate-100 dark:divide-slate-800">
		{#each filteredSettlements as st (st.id)}
			{@const methodInfo = getMethodBadgeStyle(st.method)}
			{@const statusInfo = getStatusBadge(st.status)}
			{@const netAmount = getSettlementNet(st)}
			{@const isActionable = st.status === 'pending' || st.status === 'processing' || st.status === 'awaiting_second_approval'}
			<div
				class="p-4 sm:p-5 hover:bg-slate-50/70 dark:hover:bg-slate-800/40 transition-colors flex flex-col lg:flex-row lg:items-center justify-between gap-4"
			>
				<div class="space-y-2 min-w-0 flex-1">
					<div class="flex items-center flex-wrap gap-2">
						<h3 class="text-sm font-bold text-slate-900 dark:text-white truncate">
							{st.merchant_name}
						</h3>
						<Badge variant="outline" class="text-[11px] font-bold {statusInfo.cls}">
							{statusInfo.label}
						</Badge>
						{#if (st.required_approvals ?? 1) > 1}
							<Badge variant="outline" class="text-[11px] font-semibold border-violet-200 text-violet-700 dark:border-violet-500/30 dark:text-violet-300">
								{i18n.isBangla ? `অনুমোদন ${st.approvals_count ?? 0}/${st.required_approvals}` : `Approvals ${st.approvals_count ?? 0}/${st.required_approvals}`}
							</Badge>
						{/if}
						<Badge variant="outline" class="text-[11px] font-semibold {methodInfo.cls}">
							{methodInfo.label}
						</Badge>
					</div>

					<!-- Amounts breakdown -->
					<div class="flex items-center flex-wrap gap-x-4 gap-y-1 text-xs">
						<span
							class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg bg-[#5B4DFF]/10 dark:bg-violet-500/20 text-[#5B4DFF] dark:text-violet-300 font-black font-mono text-sm"
						>
							{i18n.isBangla ? 'নেট প্রদেয়:' : 'Net Payable:'} {formatTaka(netAmount)}
						</span>
						<span class="text-slate-600 dark:text-slate-400">
							{i18n.isBangla ? 'মোট:' : 'Gross:'} <strong class="font-mono text-slate-800 dark:text-slate-200"
								>{formatTaka(st.amount)}</strong
							>
						</span>
						{#if (st.fee || 0) > 0}
							<span class="text-rose-600 dark:text-rose-400">
								{i18n.isBangla ? 'ফি:' : 'Fee:'} <strong class="font-mono">-{formatTaka(st.fee)}</strong>
							</span>
						{/if}
					</div>

					<!-- Account details + Copy + Reference + Timestamp -->
					<div
						class="flex items-center flex-wrap gap-x-4 gap-y-1.5 text-[11px] text-slate-500 dark:text-slate-400"
					>
						{#if st.account_number}
							<span
								class="inline-flex items-center gap-1.5 px-2 py-1 rounded-lg bg-slate-100 dark:bg-slate-800 text-slate-700 dark:text-slate-200 font-mono font-semibold"
							>
								<CreditCard class="w-3.5 h-3.5 text-slate-400" />
								{st.account_number}
								<button
									type="button"
									onclick={() => copyText(st.account_number, `st-acc-${st.id}`, i18n.isBangla ? 'অ্যাকাউন্ট নম্বর' : 'Account Number')}
									title={i18n.isBangla ? 'অ্যাকাউন্ট নম্বর কপি করুন' : 'Copy account number'}
									class="p-0.5 rounded hover:bg-slate-200 dark:hover:bg-slate-700 text-slate-500 dark:text-slate-300 cursor-pointer"
								>
									{#if copiedKey === `st-acc-${st.id}`}
										<Check class="w-3.5 h-3.5 text-emerald-500" />
									{:else}
										<Copy class="w-3.5 h-3.5" />
									{/if}
								</button>
							</span>
						{/if}
						{#if st.account_name}
							<span>{i18n.isBangla ? 'অ্যাকাউন্ট নাম:' : 'Account Name:'} <strong class="text-slate-700 dark:text-slate-200">{st.account_name}</strong></span>
						{/if}
						{#if st.reference_no}
							<span class="inline-flex items-center gap-1 font-mono text-emerald-700 dark:text-emerald-400">
								TrxID: <strong>{st.reference_no}</strong>
								<button
									type="button"
									onclick={() => copyText(st.reference_no, `st-ref-${st.id}`, 'TrxID')}
									title={i18n.isBangla ? 'TrxID কপি করুন' : 'Copy TrxID'}
									class="p-0.5 rounded hover:bg-emerald-100 dark:hover:bg-emerald-500/20 cursor-pointer"
								>
									{#if copiedKey === `st-ref-${st.id}`}
										<Check class="w-3 h-3" />
									{:else}
										<Copy class="w-3 h-3" />
									{/if}
								</button>
							</span>
						{/if}
						<span class="inline-flex items-center gap-1">
							<Clock class="w-3 h-3" /> {i18n.isBangla ? 'অনুরোধ:' : 'Requested:'} {formatDateTime(st.requested_at)}
						</span>
						{#if st.completed_at}
							<span class="inline-flex items-center gap-1 text-emerald-600 dark:text-emerald-400">
								<CheckCircle2 class="w-3 h-3" /> {i18n.isBangla ? 'সম্পন্ন:' : 'Completed:'} {formatDateTime(st.completed_at)}
							</span>
						{/if}
					</div>

					{#if st.failure_reason}
						<div
							class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg border text-[11px] {st.status ===
							'cancelled'
								? 'bg-slate-100 dark:bg-slate-800 border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-300'
								: 'bg-rose-50 dark:bg-rose-500/15 border-rose-200/80 dark:border-rose-500/30 text-rose-700 dark:text-rose-300'}"
						>
							<AlertTriangle class="w-3.5 h-3.5 shrink-0" />
							<span>
								{st.status === 'cancelled'
									? (i18n.isBangla ? 'বাতিলের কারণ' : 'Cancellation Reason')
									: st.status === 'failed'
										? (i18n.isBangla ? 'ব্যর্থতার কারণ' : 'Failure Reason')
										: (i18n.isBangla ? 'রিজেক্টের কারণ' : 'Rejection Reason')}: {st.failure_reason}
							</span>
						</div>
					{/if}
				</div>

				<!-- Actions -->
				{#if isActionable}
					<div class="flex items-center flex-wrap gap-2 shrink-0">
						{#if st.status === 'pending'}
							<Button
								size="sm"
								variant="outline"
								disabled={actionBusyId === st.id}
								onclick={() => markProcessing('settlement', st.id)}
								class="rounded-xl text-xs font-bold cursor-pointer border-sky-200 dark:border-sky-500/30 text-sky-700 dark:text-sky-300 bg-sky-50/70 dark:bg-sky-500/10 hover:bg-sky-100 dark:hover:bg-sky-500/20"
							>
								{#if actionBusyId === st.id}
									<Loader2 class="w-3.5 h-3.5 mr-1 animate-spin" />
								{:else}
									<PlayCircle class="w-3.5 h-3.5 mr-1" />
								{/if}
								{i18n.isBangla ? 'প্রসেসিং' : 'Processing'}
							</Button>
						{/if}
						<Button
							size="sm"
							disabled={actionBusyId === st.id}
							onclick={() => openPayoutModalForSettlement(st)}
							class="rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-bold cursor-pointer"
						>
							<CheckCircle2 class="w-3.5 h-3.5 mr-1" /> {i18n.isBangla ? 'পেইড মার্ক করুন' : 'Mark as Paid'}
						</Button>
						<Button
							size="sm"
							variant="outline"
							disabled={actionBusyId === st.id}
							onclick={() => openRejectModalForSettlement(st)}
							class="rounded-xl text-xs font-bold cursor-pointer border-rose-200 dark:border-rose-500/30 text-rose-600 dark:text-rose-400 hover:bg-rose-50 dark:hover:bg-rose-500/15"
						>
							<XCircle class="w-3.5 h-3.5 mr-1" /> {i18n.isBangla ? 'বাতিল/রিজেক্ট' : 'Reject / Cancel'}
						</Button>
					</div>
				{/if}
			</div>
		{/each}
	</div>
{/if}
