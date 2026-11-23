<script lang="ts">
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { CheckCircle2, Clock, Copy, Check, Phone, AlertTriangle, XCircle, Bike, Loader2, CreditCard, PlayCircle } from 'lucide-svelte';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { formatDateTime, formatTaka, getMethodBadgeStyle, getStatusBadge } from '../helpers';

	let { copiedKey, actionBusyId, filteredCashouts, copyText, openPayoutModalForCashout, openRejectModalForCashout, markProcessing } = $props();
</script>

<!-- TAB 2: RIDER CASHOUTS -->
{#if filteredCashouts.length === 0}
	<div class="py-16 px-6 text-center space-y-2">
		<Bike class="w-10 h-10 mx-auto text-slate-300 dark:text-slate-700" />
		<p class="text-sm font-bold text-slate-700 dark:text-slate-300">
			{i18n.isBangla ? 'কোনো রাইডার ক্যাশআউট রিকোয়েস্ট পাওয়া যায়নি' : 'No driver cashout requests found'}
		</p>
		<p class="text-xs text-slate-400 dark:text-slate-500">
			{i18n.isBangla ? 'রাইডাররা ক্যাশআউট রিকোয়েস্ট করলে এখানে প্রদর্শিত হবে' : 'Driver cashout requests will appear here'}
		</p>
	</div>
{:else}
	<div class="divide-y divide-slate-100 dark:divide-slate-800">
		{#each filteredCashouts as co (co.id)}
			{@const methodInfo = getMethodBadgeStyle(co.method)}
			{@const statusInfo = getStatusBadge(co.status)}
			{@const isActionable = co.status === 'pending' || co.status === 'processing' || co.status === 'awaiting_second_approval'}
			<div
				class="p-4 sm:p-5 hover:bg-slate-50/70 dark:hover:bg-slate-800/40 transition-colors flex flex-col lg:flex-row lg:items-center justify-between gap-4"
			>
				<div class="space-y-2 min-w-0 flex-1">
					<div class="flex items-center flex-wrap gap-2">
						<h3 class="text-sm font-bold text-slate-900 dark:text-white">
							{co.driver_name}
						</h3>
						{#if co.driver_phone}
							<a
								href="tel:{co.driver_phone}"
								class="inline-flex items-center gap-1 px-2 py-0.5 rounded-lg bg-slate-100 dark:bg-slate-800 text-[11px] font-semibold text-slate-700 dark:text-slate-300 hover:text-[#5B4DFF] dark:hover:text-violet-400 transition-colors"
							>
								<Phone class="w-3 h-3" /> {co.driver_phone}
							</a>
						{/if}
						<Badge variant="outline" class="text-[11px] font-bold {statusInfo.cls}">
							{statusInfo.label}
						</Badge>
						{#if (co.required_approvals ?? 1) > 1}
							<Badge variant="outline" class="text-[11px] font-semibold border-violet-200 text-violet-700 dark:border-violet-500/30 dark:text-violet-300">
								{i18n.isBangla ? `অনুমোদন ${co.approvals_count ?? 0}/${co.required_approvals}` : `Approvals ${co.approvals_count ?? 0}/${co.required_approvals}`}
							</Badge>
						{/if}
						<Badge variant="outline" class="text-[11px] font-semibold {methodInfo.cls}">
							{methodInfo.label}
						</Badge>
					</div>

					<div class="flex items-center flex-wrap gap-3">
						<span
							class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg bg-orange-500/10 dark:bg-orange-500/20 text-orange-700 dark:text-orange-300 font-black font-mono text-sm"
						>
							{i18n.isBangla ? 'ক্যাশআউট:' : 'Cashout:'} {formatTaka(co.amount)}
						</span>
						{#if co.account_number}
							<span
								class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg bg-slate-100 dark:bg-slate-800 text-xs font-mono font-semibold text-slate-700 dark:text-slate-200"
							>
								<CreditCard class="w-3.5 h-3.5 text-slate-400" />
								{co.account_number}
								<button
									type="button"
									onclick={() => copyText(co.account_number, `co-acc-${co.id}`, i18n.isBangla ? 'অ্যাকাউন্ট নম্বর' : 'Account Number')}
									title={i18n.isBangla ? 'অ্যাকাউন্ট নম্বর কপি করুন' : 'Copy account number'}
									class="p-0.5 rounded hover:bg-slate-200 dark:hover:bg-slate-700 text-slate-500 dark:text-slate-300 cursor-pointer"
								>
									{#if copiedKey === `co-acc-${co.id}`}
										<Check class="w-3.5 h-3.5 text-emerald-500" />
									{:else}
										<Copy class="w-3.5 h-3.5" />
									{/if}
								</button>
							</span>
						{/if}
					</div>

					<div
						class="flex items-center flex-wrap gap-x-4 gap-y-1 text-[11px] text-slate-500 dark:text-slate-400"
					>
						{#if co.account_name}
							<span>{i18n.isBangla ? 'অ্যাকাউন্ট নাম:' : 'Account Name:'} <strong class="text-slate-700 dark:text-slate-200">{co.account_name}</strong></span>
						{/if}
						{#if co.reference_id}
							<span class="inline-flex items-center gap-1 font-mono text-emerald-700 dark:text-emerald-400">
								TrxID: <strong>{co.reference_id}</strong>
								<button
									type="button"
									onclick={() => copyText(co.reference_id, `co-ref-${co.id}`, 'TrxID')}
									title={i18n.isBangla ? 'TrxID কপি করুন' : 'Copy TrxID'}
									class="p-0.5 rounded hover:bg-emerald-100 dark:hover:bg-emerald-500/20 cursor-pointer"
								>
									{#if copiedKey === `co-ref-${co.id}`}
										<Check class="w-3 h-3" />
									{:else}
										<Copy class="w-3 h-3" />
									{/if}
								</button>
							</span>
						{/if}
						<span class="inline-flex items-center gap-1">
							<Clock class="w-3 h-3" /> {i18n.isBangla ? 'রিকোয়েস্ট:' : 'Requested:'} {formatDateTime(co.created_at)}
						</span>
						{#if co.processed_at}
							<span class="inline-flex items-center gap-1 text-emerald-600 dark:text-emerald-400">
								<CheckCircle2 class="w-3 h-3" /> {i18n.isBangla ? 'প্রসেসড:' : 'Processed:'} {formatDateTime(co.processed_at)}
							</span>
						{/if}
					</div>

					{#if co.failure_reason}
						<div
							class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg bg-rose-50 dark:bg-rose-500/15 border border-rose-200/80 dark:border-rose-500/30 text-[11px] text-rose-700 dark:text-rose-300"
						>
							<AlertTriangle class="w-3.5 h-3.5 shrink-0" />
							<span>{co.status === 'cancelled' ? (i18n.isBangla ? 'বাতিলের কারণ' : 'Cancellation Reason') : (i18n.isBangla ? 'ব্যর্থতার কারণ' : 'Failure Reason')}: {co.failure_reason}</span>
						</div>
					{/if}
				</div>

				{#if isActionable}
					<div class="flex items-center flex-wrap gap-2 shrink-0">
						{#if co.status === 'pending'}
							<Button
								size="sm"
								variant="outline"
								disabled={actionBusyId === co.id}
								onclick={() => markProcessing('cashout', co.id)}
								class="rounded-xl text-xs font-bold cursor-pointer border-sky-200 dark:border-sky-500/30 text-sky-700 dark:text-sky-300 bg-sky-50/70 dark:bg-sky-500/10 hover:bg-sky-100 dark:hover:bg-sky-500/20"
							>
								{#if actionBusyId === co.id}
									<Loader2 class="w-3.5 h-3.5 mr-1 animate-spin" />
								{:else}
									<PlayCircle class="w-3.5 h-3.5 mr-1" />
								{/if}
								{i18n.isBangla ? 'প্রসেসিং' : 'Processing'}
							</Button>
						{/if}
						<Button
							size="sm"
							disabled={actionBusyId === co.id}
							onclick={() => openPayoutModalForCashout(co)}
							class="rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-bold cursor-pointer"
						>
							<CheckCircle2 class="w-3.5 h-3.5 mr-1" /> {i18n.isBangla ? 'পেইড মার্ক করুন' : 'Mark as Paid'}
						</Button>
						<Button
							size="sm"
							variant="outline"
							disabled={actionBusyId === co.id}
							onclick={() => openRejectModalForCashout(co)}
							class="rounded-xl text-xs font-bold cursor-pointer border-rose-200 dark:border-rose-500/30 text-rose-600 dark:text-rose-400 hover:bg-rose-50 dark:hover:bg-rose-500/15"
						>
							<XCircle class="w-3.5 h-3.5 mr-1" /> {i18n.isBangla ? 'ব্যর্থ/বাতিল' : 'Reject / Fail'}
						</Button>
					</div>
				{/if}
			</div>
		{/each}
	</div>
{/if}
