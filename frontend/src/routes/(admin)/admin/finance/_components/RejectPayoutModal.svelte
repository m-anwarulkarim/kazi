<script lang="ts">
	import { Button } from '$lib/components/ui/button/index.js';
	import { X, AlertTriangle, XCircle, Loader2 } from 'lucide-svelte';
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import { cashoutFailPresets, settlementRejectPresets } from '../constants';
	import { formatTaka } from '../helpers';

	let { modalSubmitting, rejectModal, failureReasonInput = $bindable(), closeModals, confirmRejectOrFail } = $props();
</script>

{#if rejectModal}
	<div class="fixed inset-0 z-50 flex items-center justify-center p-4">
		<button
			type="button"
			aria-label={t('ui_close_modal')}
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
							? (t('ui_reject_settlement'))
							: (t('ui_mark_cashout_as_failed'))}
					</h2>
				</div>
				<button
					type="button"
					onclick={closeModals}
					aria-label={t('close_79')}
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
						{t('ui_amount_2')} <strong class="font-mono">{formatTaka(rejectModal.payablePaisa)}</strong> · {t('p4_method')}
						<strong>{rejectModal.method}</strong>
					</p>
				</div>

				<div class="space-y-2">
					<label
						for="reject-reason-input"
						class="text-xs font-bold text-slate-700 dark:text-slate-300 block"
					>
						{rejectModal.kind === 'cashout'
							? (t('ui_reason_for_failure'))
							: (t('ui_reason_for_rejection'))}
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
							? (t('ui_specify_why_this_cashout_failed'))
							: (t('ui_reason_for_rejection_recommended'))}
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
						{t('ui_back')}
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
						{rejectModal.kind === 'settlement' ? (t('ui_confirm_rejection')) : (t('ui_confirm_failure'))}
					</Button>
				</div>
			</form>
		</div>
	</div>
{/if}
