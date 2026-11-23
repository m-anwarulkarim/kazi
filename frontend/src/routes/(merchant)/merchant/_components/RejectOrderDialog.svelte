<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
	/**
	 * Replaces `window.prompt` for rejecting an order: reason chips + free text.
	 * The reason is required (the customer sees it). `onconfirm` receives the final reason text.
	 */
	import ConfirmDialog from './ConfirmDialog.svelte';
	import { tr } from '../_lib/format';

	let {
		open,
		orderNumber,
		busy = false,
		onconfirm,
		oncancel
	}: {
		open: boolean;
		orderNumber: string;
		busy?: boolean;
		onconfirm: (reason: string) => void;
		oncancel: () => void;
	} = $props();

	const CHIPS = $derived([
		t('item_out_of_stock'),
		t('kitchen_too_busy'),
		t('closing_soon'),
		t('cannot_deliver_to_this_address'),
		t('customer_asked_to_cancel')
	]);

	let text = $state('');
	let chip = $state<string | null>(null);

	// reset every time the dialog opens
	$effect(() => {
		if (open) {
			text = '';
			chip = null;
		}
	});

	function pick(c: string) {
		chip = chip === c ? null : c;
		text = chip ?? '';
	}

	const reason = $derived(text.trim());
</script>

<ConfirmDialog
	{open}
	{busy}
	tone="danger"
	title={tr(`Reject order #${orderNumber}?`, `অর্ডার #${orderNumber} বাতিল করবেন?`)}
	confirmLabel={t('reject_order')}
	cancelLabel={t('keep_order')}
	confirmDisabled={reason.length === 0}
	onconfirm={() => onconfirm(reason)}
	{oncancel}
>
	<p class="text-slate-600 text-xs">
		{t('the_customer_will_be_told_why_pick_a_reason_or_wri')}
	</p>
	<div class="flex flex-wrap gap-2" role="group" aria-label={t('reject_reasons')}>
		{#each CHIPS as c}
			<button
				type="button"
				aria-pressed={chip === c}
				onclick={() => pick(c)}
				class="px-3 min-h-10 rounded-full border text-xs font-bold cursor-pointer transition-colors {chip === c
					? 'bg-rose-600 text-white border-rose-600'
					: 'bg-white text-slate-700 border-slate-200 hover:border-rose-300'}"
			>
				{c}
			</button>
		{/each}
	</div>
	<label class="block">
		<span class="text-[11px] font-bold text-slate-500">{t('minv_field_reason')}</span>
		<textarea
			data-autofocus
			bind:value={text}
			oninput={() => (chip = CHIPS.includes(text) ? text : null)}
			rows="2"
			maxlength="200"
			placeholder={t('write_a_short_reason')}
			class="mt-1 w-full rounded-xl border border-slate-200 p-3 text-xs focus:outline-none focus:ring-2 focus:ring-rose-200 focus:border-rose-400"
		></textarea>
	</label>
</ConfirmDialog>
