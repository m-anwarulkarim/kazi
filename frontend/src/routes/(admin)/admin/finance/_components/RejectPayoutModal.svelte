<script lang="ts">
	import { Button } from '$lib/components/ui/button/index.js';
	import { X, AlertTriangle, XCircle, Loader2 } from 'lucide-svelte';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { cashoutFailPresets, settlementRejectPresets } from '../constants';
	import { formatTaka } from '../helpers';

	let { modalSubmitting, rejectModal, failureReasonInput = $bindable(), closeModals, confirmRejectOrFail } = $props();
</script>

{#if rejectModal}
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
			aria-labelledby="reject-modal-title"
			class="relative z-10 w-full max-w-md rounded-3xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xl overflow-hidden"
		>
			<div
				class="px-5 py-4 border-b border-slate-100 dark:border-slate-800 flex items-center justify-between"
			>
				<div class="flex items-center gap-2">
					<AlertTriangle class="w-5 h-5 text-rose-500" />
					<h2 id="reject-modal-title" class="text-base font-black text-slate-900 dark:text-white">
						{rejectModal.kind === 'settlement'
							? (i18n.isBangla ? 'সেটেলমেন্ট বাতিল/রিজেক্ট করুন' : 'Reject Settlement')
							: (i18n.isBangla ? 'ক্যাশআউট ব্যর্থ মার্ক করুন' : 'Mark Cashout as Failed')}
					</h2>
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

			<form onsubmit={confirmRejectOrFail} class="p-5 space-y-4">
				<div
					class="rounded-2xl border border-rose-200/80 dark:border-rose-500/25 bg-rose-50/50 dark:bg-rose-500/10 p-3.5 text-xs text-rose-800 dark:text-rose-200 space-y-1"
				>
					<p class="font-bold">{rejectModal.recipientName}</p>
					<p>
						{i18n.isBangla ? 'পরিমাণ:' : 'Amount:'} <strong class="font-mono">{formatTaka(rejectModal.payablePaisa)}</strong> · {i18n.isBangla ? 'মাধ্যম:' : 'Method:'}
						<strong>{rejectModal.method}</strong>
					</p>
				</div>

				<div class="space-y-2">
					<label
						for="reject-reason-input"
						class="text-xs font-bold text-slate-700 dark:text-slate-300 block"
					>
						{rejectModal.kind === 'cashout'
							? (i18n.isBangla ? 'ব্যর্থতার কারণ *' : 'Reason for Failure *')
							: (i18n.isBangla ? 'রিজেক্টের কারণ (Rejection Reason)' : 'Reason for Rejection')}
					</label>

					<div class="flex flex-wrap gap-1.5">
						{#each rejectModal.kind === 'cashout' ? cashoutFailPresets : settlementRejectPresets as preset (preset)}
							<button
								type="button"
								onclick={() => (failureReasonInput = preset)}
								class="px-2.5 py-1 rounded-lg text-[11px] font-semibold border transition-colors cursor-pointer {failureReasonInput ===
								preset
									? 'border-rose-400 dark:border-rose-500 bg-rose-50 dark:bg-rose-500/20 text-rose-700 dark:text-rose-200'
									: 'border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-600 dark:text-slate-300 hover:border-rose-300 dark:hover:border-rose-500/40'}"
							>
								{preset}
							</button>
						{/each}
					</div>

					<textarea
						id="reject-reason-input"
						rows="3"
						bind:value={failureReasonInput}
						required={rejectModal.kind === 'cashout'}
						placeholder={rejectModal.kind === 'cashout'
							? (i18n.isBangla ? 'কেন ক্যাশআউট ব্যর্থ হলো তা লিখুন...' : 'Specify why this cashout failed...')
							: (i18n.isBangla ? 'রিজেক্ট করার কারণ লিখুন (ঐচ্ছিক, তবে সুপারিশকৃত)...' : 'Reason for rejection (recommended)...')}
						class="w-full p-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-xs text-slate-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-rose-500/30 focus:border-rose-500"
					></textarea>
				</div>

				<div class="flex items-center justify-end gap-2 pt-2">
					<Button
						type="button"
						variant="outline"
						onclick={closeModals}
						disabled={modalSubmitting}
						class="rounded-xl text-xs font-bold cursor-pointer dark:border-slate-700"
					>
						{i18n.isBangla ? 'ফিরে যান' : 'Back'}
					</Button>
					<Button
						type="submit"
						disabled={modalSubmitting}
						class="rounded-xl bg-rose-600 hover:bg-rose-700 text-white text-xs font-bold cursor-pointer"
					>
						{#if modalSubmitting}
							<Loader2 class="w-3.5 h-3.5 mr-1.5 animate-spin" />
						{:else}
							<XCircle class="w-3.5 h-3.5 mr-1.5" />
						{/if}
						{rejectModal.kind === 'settlement' ? (i18n.isBangla ? 'রিজেক্ট নিশ্চিত করুন' : 'Confirm Rejection') : (i18n.isBangla ? 'ব্যর্থ মার্ক করুন' : 'Confirm Failure')}
					</Button>
				</div>
			</form>
		</div>
	</div>
{/if}
