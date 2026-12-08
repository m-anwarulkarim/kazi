<script lang="ts">
	import ConfirmDialog from './ConfirmDialog.svelte';
	import type { CancelRequest } from '../_lib/actions.svelte';
	import { i18n, t} from '$lib/i18n/index.svelte.js';

	let isBn = $derived(i18n.isBangla);

	let { request = $bindable(), submitting = false, onconfirm, onclose }: { request: CancelRequest | null; submitting?: boolean; onconfirm: () => void; onclose: () => void } = $props();

	const REASONS = [
		{ en: 'Customer request', bn: '' },
		{ en: 'No rider available', bn: '' },
		{ en: 'Merchant unavailable', bn: '' },
		{ en: 'Duplicate / wrong order', bn: '' },
		{ en: 'Unreachable customer', bn: '' }
	];
</script>

<ConfirmDialog
	open={request !== null}
	title={t('confirm_cancellation')}
	tone="danger"
	confirmLabel={t('yes_cancel')}
	cancelLabel={t('go_back')}
	busy={submitting}
	{onconfirm}
	oncancel={onclose}
>
	{#if request}
		<p>
			Cancel <b class="text-foreground">{request.label}</b>? The assigned rider (if any) will be freed. The record and its history are kept and the customer is notified.
		</p>
		<div>
			<label for="cancel-reason-input" class="text-[11px] font-bold text-muted-foreground block mb-1">
				{t('cancellation_reason_optional')}
			</label>
			<input
				id="cancel-reason-input"
				data-autofocus
				bind:value={request.reason}
				maxlength="200"
				placeholder={t('eg_customer_request_rider_unavailable')}
				class="w-full h-10 px-3 rounded-xl border border-border bg-muted text-foreground"
			/>
			<div class="flex flex-wrap gap-1.5 mt-2" role="group" aria-label={t('quick_reasons')}>
				{#each REASONS as r (r.en)}
					<button
						type="button"
						onclick={() => request && (request.reason = isBn ? r.bn : r.en)}
						class="px-2 py-1 rounded-lg border border-border text-[10px] font-bold text-muted-foreground hover:bg-accent cursor-pointer"
					>
						{isBn ? r.bn : r.en}
					</button>
				{/each}
			</div>
		</div>
	{/if}
</ConfirmDialog>
