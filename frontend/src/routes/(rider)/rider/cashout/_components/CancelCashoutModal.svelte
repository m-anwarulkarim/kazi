<script lang="ts">
	import { i18n, t} from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { XCircle, AlertTriangle, X, Loader2 } from 'lucide-svelte';
	import { formatMoney, getMethodConfig, getMethodLabel } from '../helpers';

	let { cancelTarget, cancelling, confirmCancelCashout, closeModals } = $props();
</script>

{#if cancelTarget}
	<div class="fixed inset-0 z-50 flex items-center justify-center p-4">
		<button
			type="button"
			aria-label={t('close_modal')}
			onclick={closeModals}
			class="fixed inset-0 bg-slate-950/60 backdrop-blur-xs cursor-default"
		></button>
		<div
			role="dialog"
			aria-modal="true"
			aria-labelledby="cancel-cashout-title"
			class="relative z-10 w-full max-w-sm rounded-3xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xl overflow-hidden"
		>
			<div
				class="px-5 py-4 border-b border-slate-100 dark:border-slate-800 flex items-center justify-between gap-2"
			>
				<div class="flex items-center gap-2">
					<AlertTriangle class="w-5 h-5 text-rose-500" />
					<h2
						id="cancel-cashout-title"
						class="text-base font-black text-slate-900 dark:text-white"
					>
						{t('cancel_cashout_request')}
					</h2>
				</div>
				<button
					type="button"
					onclick={closeModals}
					aria-label={t('close')}
					class="p-1.5 rounded-xl text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800 cursor-pointer"
				>
					<X class="w-4 h-4" />
				</button>
			</div>

			<div class="p-5 space-y-4">
				<div
					class="rounded-2xl border border-rose-200/80 dark:border-rose-500/25 bg-rose-50/50 dark:bg-rose-500/10 p-3.5 text-xs text-rose-800 dark:text-rose-200 space-y-1"
				>
					<p class="font-black font-mono text-base">{formatMoney(cancelTarget.amount)}</p>
					<p>
						{getMethodLabel(getMethodConfig(cancelTarget.method))}
						{#if cancelTarget.account_number}
							· <span class="font-mono font-bold">{cancelTarget.account_number}</span>
						{/if}
					</p>
				</div>

				<p class="text-xs text-slate-600 dark:text-slate-300 leading-relaxed">
					{t('cancelling_this_pending_request_will_immediately_r')}
				</p>

				<div class="flex items-center justify-end gap-2 pt-1">
					<Button
						type="button"
						variant="outline"
						onclick={closeModals}
						disabled={cancelling}
						class="rounded-xl text-xs font-bold cursor-pointer dark:border-slate-700"
					>
						{t('keep_request')}
					</Button>
					<Button
						type="button"
						onclick={confirmCancelCashout}
						disabled={cancelling}
						class="rounded-xl bg-rose-600 hover:bg-rose-700 text-white text-xs font-bold cursor-pointer"
					>
						{#if cancelling}
							<Loader2 class="w-3.5 h-3.5 mr-1.5 animate-spin" />
						{:else}
							<XCircle class="w-3.5 h-3.5 mr-1.5" />
						{/if}
						<span>
							{cancelling
								? t('cancelling')
								: t('yes_cancel_106')}
						</span>
					</Button>
				</div>
			</div>
		</div>
	</div>
{/if}
