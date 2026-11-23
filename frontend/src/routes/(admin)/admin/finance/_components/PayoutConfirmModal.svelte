<script lang="ts">
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { CheckCircle2, X, Copy, Check, Loader2, Sparkles } from 'lucide-svelte';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { formatTaka, generateSuggestedReference, getMethodBadgeStyle } from '../helpers';

	let { copiedKey, payoutModal, referenceInput = $bindable(), modalSubmitting, copyText, closeModals, confirmMarkPaid } = $props();
</script>

{#if payoutModal}
	<div class="fixed inset-0 z-50 flex items-center justify-center p-4">
		<button
			type="button"
			aria-label={i18n.isBangla ? 'মডাল বন্ধ করুন' : 'Close modal'}
			onclick={closeModals}
			class="fixed inset-0 bg-slate-950/60 backdrop-blur-xs cursor-default"
		></button>
		<div
			role="dialog"
			aria-modal="true"
			aria-labelledby="payout-modal-title"
			class="relative z-10 w-full max-w-md rounded-3xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xl overflow-hidden"
		>
			<div
				class="px-5 py-4 border-b border-slate-100 dark:border-slate-800 flex items-center justify-between"
			>
				<div>
					<h2 id="payout-modal-title" class="text-base font-black text-slate-900 dark:text-white">
						{i18n.isBangla ? 'পে-আউট নিশ্চিত করুন' : 'Confirm Payout Request'}
					</h2>
					<p class="text-[11px] text-slate-500 dark:text-slate-400">
						{payoutModal.kind === 'settlement' ? (i18n.isBangla ? 'মার্চেন্ট সেটেলমেন্ট' : 'Merchant Settlement') : (i18n.isBangla ? 'রাইডার ক্যাশআউট' : 'Driver Cashout')} — {i18n.isBangla ? 'ট্রানজেকশন রেফারেন্স যুক্ত করুন' : 'Attach transaction reference / TrxID'}
					</p>
				</div>
				<button
					type="button"
					onclick={closeModals}
					aria-label={i18n.isBangla ? 'বন্ধ করুন' : 'Close'}
					class="p-1.5 rounded-xl text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800 cursor-pointer"
				>
					<X class="w-4 h-4" />
				</button>
			</div>

			<form onsubmit={confirmMarkPaid} class="p-5 space-y-4">
				<div
					class="rounded-2xl border border-emerald-200/80 dark:border-emerald-500/25 bg-emerald-50/50 dark:bg-emerald-500/10 p-4 space-y-2"
				>
					<div class="flex items-center justify-between gap-2">
						<span class="text-xs font-bold text-slate-800 dark:text-slate-200">
							{payoutModal.recipientName}
						</span>
						<Badge variant="outline" class="text-[11px] font-bold {getMethodBadgeStyle(payoutModal.method).cls}">
							{getMethodBadgeStyle(payoutModal.method).label}
						</Badge>
					</div>
					<p class="text-2xl font-black font-mono text-emerald-700 dark:text-emerald-300">
						{formatTaka(payoutModal.payablePaisa)}
					</p>
					{#if payoutModal.accountNumber}
						<div class="flex items-center justify-between gap-2 pt-1 text-xs text-slate-600 dark:text-slate-300">
							<span class="font-mono font-semibold">
								{i18n.isBangla ? 'অ্যাকাউন্ট:' : 'Account:'} {payoutModal.accountNumber}
								{#if payoutModal.accountName}
									({payoutModal.accountName})
								{/if}
							</span>
							<button
								type="button"
								onclick={() => copyText(payoutModal?.accountNumber, 'modal-acc', i18n.isBangla ? 'অ্যাকাউন্ট নম্বর' : 'Account Number')}
								class="inline-flex items-center gap-1 px-2 py-1 rounded-lg bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700 text-[11px] font-semibold cursor-pointer hover:bg-slate-50 dark:hover:bg-slate-700"
							>
								{#if copiedKey === 'modal-acc'}
									<Check class="w-3 h-3 text-emerald-500" /> {i18n.isBangla ? 'কপি হয়েছে' : 'Copied'}
								{:else}
									<Copy class="w-3 h-3" /> {i18n.isBangla ? 'কপি' : 'Copy'}
								{/if}
							</button>
						</div>
					{/if}
				</div>

				<div class="space-y-1.5">
					<div class="flex items-center justify-between gap-2">
						<label
							for="payout-trx-input"
							class="text-xs font-bold text-slate-700 dark:text-slate-300"
						>
							{i18n.isBangla ? 'ট্রানজেকশন রেফারেন্স / TrxID' : 'Transaction Reference / TrxID'} <span class="text-rose-500">*</span>
						</label>
						<button
							type="button"
							onclick={() => {
								if (payoutModal) referenceInput = generateSuggestedReference(payoutModal.method);
							}}
							class="inline-flex items-center gap-1 text-[11px] font-bold text-[#5B4DFF] dark:text-violet-400 hover:underline cursor-pointer"
						>
							<Sparkles class="w-3 h-3" /> {i18n.isBangla ? 'অটো-সাজেশন বসান' : 'Generate Suggested'}
						</button>
					</div>
					<input
						id="payout-trx-input"
						type="text"
						bind:value={referenceInput}
						required
						placeholder={i18n.isBangla ? 'যেমন: BKA8X92K4L বা ব্যাংক রেফারেন্স নং' : 'e.g. BKA8X92K4L or Bank Transaction Ref'}
						class="w-full h-11 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-sm font-mono text-slate-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-emerald-500/30 focus:border-emerald-500"
					/>
					<p class="text-[11px] text-slate-500 dark:text-slate-400">
						{i18n.isBangla ? 'bKash, Nagad বা ব্যাংক ট্রান্সফারের আসল TrxID লিখলে অডিট ও হিসাব মিলাতে সুবিধা হবে।' : 'Entering the real TrxID ensures accurate reconciliation and audit tracking.'}
					</p>
				</div>

				<div class="flex items-center justify-end gap-2 pt-2">
					<Button
						type="button"
						variant="outline"
						onclick={closeModals}
						disabled={modalSubmitting}
						class="rounded-xl text-xs font-bold cursor-pointer dark:border-slate-700"
					>
						{i18n.isBangla ? 'বাতিল' : 'Cancel'}
					</Button>
					<Button
						type="submit"
						disabled={modalSubmitting}
						class="rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-bold cursor-pointer"
					>
						{#if modalSubmitting}
							<Loader2 class="w-3.5 h-3.5 mr-1.5 animate-spin" />
						{:else}
							<CheckCircle2 class="w-3.5 h-3.5 mr-1.5" />
						{/if}
						{i18n.isBangla ? 'পেইড নিশ্চিত করুন' : 'Confirm Payout'}
					</Button>
				</div>
			</form>
		</div>
	</div>
{/if}
