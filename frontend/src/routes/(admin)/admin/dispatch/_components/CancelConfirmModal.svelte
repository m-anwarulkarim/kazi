<script lang="ts">
	import ConfirmDialog from './ConfirmDialog.svelte';
	import type { CancelRequest } from '../_lib/actions.svelte';
	import { i18n } from '$lib/i18n/index.svelte.js';

	let isBn = $derived(i18n.isBangla);

	let { request = $bindable(), submitting = false, onconfirm, onclose }: { request: CancelRequest | null; submitting?: boolean; onconfirm: () => void; onclose: () => void } = $props();

	const REASONS = [
		{ en: 'Customer request', bn: 'কাস্টমারের অনুরোধ' },
		{ en: 'No rider available', bn: 'রাইডার পাওয়া যায়নি' },
		{ en: 'Merchant unavailable', bn: 'মার্চেন্ট অনুপলব্ধ' },
		{ en: 'Duplicate / wrong order', bn: 'ডুপ্লিকেট / ভুল অর্ডার' },
		{ en: 'Unreachable customer', bn: 'কাস্টমারকে পাওয়া যায়নি' }
	];
</script>

<ConfirmDialog
	open={request !== null}
	title={isBn ? 'বাতিল নিশ্চিত করুন' : 'Confirm cancellation'}
	tone="danger"
	confirmLabel={isBn ? 'হ্যাঁ, বাতিল করুন' : 'Yes, cancel'}
	cancelLabel={isBn ? 'ফিরে যান' : 'Go back'}
	busy={submitting}
	{onconfirm}
	oncancel={onclose}
>
	{#if request}
		<p>
			{#if isBn}
				আপনি কি <b class="text-slate-900 dark:text-white">{request.label}</b> বাতিল করতে চান? অ্যাসাইন করা রাইডার মুক্ত হয়ে যাবেন; রেকর্ড ও ইতিহাস সংরক্ষিত থাকবে এবং গ্রাহককে জানানো হবে।
			{:else}
				Cancel <b class="text-slate-900 dark:text-white">{request.label}</b>? The assigned rider (if any) will be freed. The record and its history are kept and the customer is notified.
			{/if}
		</p>
		<div>
			<label for="cancel-reason-input" class="text-[11px] font-bold text-slate-600 dark:text-slate-400 block mb-1">
				{isBn ? 'বাতিলের কারণ (ঐচ্ছিক)' : 'Cancellation reason (optional)'}
			</label>
			<input
				id="cancel-reason-input"
				data-autofocus
				bind:value={request.reason}
				maxlength="200"
				placeholder={isBn ? 'যেমন: কাস্টমার অনুরোধ, রাইডার পাওয়া যায়নি...' : 'E.g., Customer request, rider unavailable...'}
				class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-900 dark:text-white"
			/>
			<div class="flex flex-wrap gap-1.5 mt-2" role="group" aria-label={isBn ? 'দ্রুত কারণ' : 'Quick reasons'}>
				{#each REASONS as r (r.en)}
					<button
						type="button"
						onclick={() => request && (request.reason = isBn ? r.bn : r.en)}
						class="px-2 py-1 rounded-lg border border-slate-200 dark:border-slate-700 text-[10px] font-bold text-slate-600 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-800 cursor-pointer"
					>
						{isBn ? r.bn : r.en}
					</button>
				{/each}
			</div>
		</div>
	{/if}
</ConfirmDialog>
