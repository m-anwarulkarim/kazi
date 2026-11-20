<script lang="ts">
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
		tr('Item out of stock', 'আইটেম স্টকে নেই'),
		tr('Kitchen too busy', 'কিচেনে অনেক চাপ'),
		tr('Closing soon', 'দোকান বন্ধ হবে'),
		tr('Cannot deliver to this address', 'এই ঠিকানায় ডেলিভারি সম্ভব নয়'),
		tr('Customer asked to cancel', 'গ্রাহক বাতিল করতে বলেছেন')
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
	confirmLabel={tr('Reject order', 'অর্ডার বাতিল করুন')}
	cancelLabel={tr('Keep order', 'অর্ডার রাখুন')}
	confirmDisabled={reason.length === 0}
	onconfirm={() => onconfirm(reason)}
	{oncancel}
>
	<p class="text-slate-600 text-xs">
		{tr('The customer will be told why. Pick a reason or write your own.', 'গ্রাহককে কারণ জানানো হবে। একটি কারণ বেছে নিন বা নিজে লিখুন।')}
	</p>
	<div class="flex flex-wrap gap-2" role="group" aria-label={tr('Reject reasons', 'বাতিলের কারণ')}>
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
		<span class="text-[11px] font-bold text-slate-500">{tr('Reason', 'কারণ')}</span>
		<textarea
			data-autofocus
			bind:value={text}
			oninput={() => (chip = CHIPS.includes(text) ? text : null)}
			rows="2"
			maxlength="200"
			placeholder={tr('Write a short reason…', 'সংক্ষেপে কারণ লিখুন…')}
			class="mt-1 w-full rounded-xl border border-slate-200 p-3 text-xs focus:outline-none focus:ring-2 focus:ring-rose-200 focus:border-rose-400"
		></textarea>
	</label>
</ConfirmDialog>
