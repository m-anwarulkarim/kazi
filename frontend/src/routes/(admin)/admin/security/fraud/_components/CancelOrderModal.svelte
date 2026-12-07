<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { XCircle, AlertTriangle, Loader2 } from 'lucide-svelte';

	let {
		isBn,
		show,
		submitting,
		orderNumber,
		closeModal,
		onConfirm
	}: {
		isBn: boolean;
		show: boolean;
		submitting: boolean;
		orderNumber?: string | null;
		closeModal: () => void;
		onConfirm: (reason: string) => Promise<void>;
	} = $props();

	let reason = $state('');

	$effect(() => {
		if (show) {
			reason = t('ui_cancelled_due_to_high_fraud_risk_detection');
		}
	});
</script>

{#if show}
	<div
		class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-900/60 backdrop-blur-sm animate-in fade-in duration-200"
		onclick={(e) => {
			if (e.target === e.currentTarget && !submitting) closeModal();
		}}
		role="dialog"
		aria-modal="true"
	>
		<div class="bg-white dark:bg-slate-900 rounded-3xl max-w-md w-full border border-slate-200 dark:border-slate-800 shadow-2xl overflow-hidden animate-in zoom-in-95 duration-150">
			<!-- Header -->
			<div class="p-5 border-b border-slate-100 dark:border-slate-800 flex items-center gap-3">
				<div class="w-10 h-10 rounded-2xl bg-rose-50 dark:bg-rose-950/60 border border-rose-200 dark:border-rose-800 text-rose-600 flex items-center justify-center shrink-0">
					<XCircle class="w-5 h-5" />
				</div>
				<div>
					<h3 class="text-base font-black text-slate-900 dark:text-white">
						{t('ui_cancel_fraudulent_order')}
					</h3>
					<p class="text-xs text-slate-500 font-mono mt-0.5">
						#{orderNumber || 'Order'}
					</p>
				</div>
			</div>

			<!-- Body -->
			<div class="p-5 space-y-4 text-xs">
				<div class="p-3.5 bg-rose-50/70 dark:bg-rose-950/40 rounded-xl border border-rose-200/80 dark:border-rose-800/80 text-rose-800 dark:text-rose-300 flex items-start gap-2.5">
					<AlertTriangle class="w-4 h-4 shrink-0 mt-0.5 text-rose-600" />
					<div class="leading-relaxed text-[11px]">
						{t('ui_this_order_will_be_immediately_cancelled_t')}
					</div>
				</div>

				<!-- Reason Input -->
				<div class="space-y-1.5">
					<label class="font-bold text-slate-700 dark:text-slate-300 block">
						{t('ui_reason_for_cancellation')}
					</label>
					<Input
						bind:value={reason}
						placeholder={t('ui_enter_reason')}
						class="text-xs"
					/>
				</div>
			</div>

			<!-- Footer -->
			<div class="p-4 bg-slate-50 dark:bg-slate-800/40 border-t border-slate-100 dark:border-slate-800 flex items-center justify-end gap-2.5">
				<Button
					variant="outline"
					size="sm"
					disabled={submitting}
					onclick={closeModal}
					class="font-semibold text-xs"
				>
					{t('p4_cancel')}
				</Button>

				<Button
					size="sm"
					disabled={submitting}
					onclick={() => onConfirm(reason)}
					class="bg-rose-600 hover:bg-rose-700 text-white font-bold text-xs"
				>
					{#if submitting}
						<Loader2 class="w-3.5 h-3.5 mr-1.5 animate-spin" />
						{t('ui_cancelling')}
					{:else}
						<XCircle class="w-3.5 h-3.5 mr-1.5" />
						{t('ui_confirm_cancellation')}
					{/if}
				</Button>
			</div>
		</div>
	</div>
{/if}
