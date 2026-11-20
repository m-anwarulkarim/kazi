<script lang="ts">
  import { Button } from "$lib/components/ui/button/index.js";
  import { Textarea } from "$lib/components/ui/textarea/index.js";
  import { X, XCircle } from "lucide-svelte";
  import { t } from "$lib/i18n/index.svelte.js";

  interface Props {
    cancelReason: string;
    showCancelModal: boolean;
    updateOrderStatus: (...args: any[]) => any;
    updatingStatus: boolean;
  }

  let {
    cancelReason = $bindable(),
    showCancelModal = $bindable(),
    updateOrderStatus,
    updatingStatus,
  }: Props = $props();
</script>

<!-- Cancel Confirmation Modal -->
{#if showCancelModal}
	<div
		class="fixed inset-0 z-50 bg-slate-900/50 backdrop-blur-xs flex items-center justify-center p-4"
		role="dialog"
		aria-modal="true"
		aria-labelledby="cancel-modal-title"
	>
		<div class="bg-white rounded-2xl border border-slate-200 shadow-2xl max-w-md w-full overflow-hidden">
			<div class="px-6 py-4 border-b border-slate-100 flex items-center justify-between">
				<h2
					id="cancel-modal-title"
					class="text-sm font-bold text-slate-900 flex items-center gap-2"
				>
					<XCircle class="w-4 h-4 text-rose-600" />
					<span>{t('ord_detail_cancel_modal_title')}</span>
				</h2>
				<button
					type="button"
					onclick={() => (showCancelModal = false)}
					disabled={updatingStatus}
					class="text-slate-400 hover:text-slate-600 p-1 rounded-lg"
				>
					<X class="w-4 h-4" />
				</button>
			</div>

			<div class="p-6 space-y-4">
				<div>
					<label
						for="cancel-reason-input"
						class="text-xs font-semibold text-slate-700 block mb-1.5"
					>
						{t('ord_detail_cancel_reason_label')}
					</label>
					<Textarea
						id="cancel-reason-input"
						bind:value={cancelReason}
						placeholder={t('ord_detail_cancel_reason_ph')}
						class="min-h-24 text-xs rounded-xl border-slate-200 bg-slate-50 focus-visible:ring-rose-500"
					/>
				</div>

				<div class="flex items-center justify-end gap-2 pt-2">
					<Button
						variant="outline"
						class="rounded-xl border-slate-200 text-xs h-9 px-4"
						onclick={() => (showCancelModal = false)}
						disabled={updatingStatus}
					>
						{t('cancel')}
					</Button>
					<Button
						class="bg-rose-600 hover:bg-rose-700 text-white rounded-xl text-xs h-9 px-4 font-semibold"
						onclick={() => updateOrderStatus('CANCELLED', cancelReason)}
						disabled={updatingStatus}
					>
						{t('ord_detail_confirm_cancel')}
					</Button>
				</div>
			</div>
		</div>
	</div>
{/if}
