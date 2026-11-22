<script lang="ts">
	import ConfirmDialog from './ConfirmDialog.svelte';
	import type { ArchiveRequest } from '../_lib/actions.svelte';
	import { i18n } from '$lib/i18n/index.svelte.js';

	let isBn = $derived(i18n.isBangla);

	let {
		request = $bindable(),
		submitting = false,
		onconfirm,
		onclose
	}: { request: ArchiveRequest | null; submitting?: boolean; onconfirm: () => void; onclose: () => void } = $props();

	const REASONS = [
		{ en: 'Test order', bn: 'টেস্ট অর্ডার' },
		{ en: 'Duplicate entry', bn: 'ডুপ্লিকেট এন্ট্রি' },
		{ en: 'Error / wrong record', bn: 'ভুল রেকর্ড' },
		{ en: 'Old / no longer relevant', bn: 'পুরনো / অপ্রাসঙ্গিক' }
	];
</script>

<ConfirmDialog
	open={request !== null}
	title={isBn ? 'আর্কাইভ নিশ্চিত করুন' : 'Confirm archive'}
	tone="warn"
	confirmLabel={isBn ? 'আর্কাইভ করুন' : 'Archive'}
	cancelLabel={isBn ? 'বাতিল' : 'Cancel'}
	busy={submitting}
	{onconfirm}
	oncancel={onclose}
>
	{#if request}
		<p>
			{#if isBn}
				<b class="text-slate-900 dark:text-white">{request.label}</b> আর্কাইভ করলে এটি ডিসপ্যাচ বোর্ড থেকে সরে যাবে। রেকর্ড ও ইতিহাস নিরাপদে সংরক্ষিত থাকবে এবং আর্কাইভ পেজ থেকে পুনরুদ্ধার করা যাবে।
			{:else}
				Archive <b class="text-slate-900 dark:text-white">{request.label}</b>? It will be hidden from the dispatch board. The record and its history are kept safely and can be restored from the Archive page.
			{/if}
		</p>
		<div>
			<label for="archive-reason-input" class="text-[11px] font-bold text-slate-600 dark:text-slate-400 block mb-1">
				{isBn ? 'আর্কাইভের কারণ' : 'Reason for archiving'}
			</label>
			<input
				id="archive-reason-input"
				data-autofocus
				bind:value={request.reason}
				maxlength="200"
				placeholder={isBn ? 'যেমন: টেস্ট অর্ডার, ডুপ্লিকেট...' : 'E.g., Test order, duplicate entry...'}
				class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-900 dark:text-white text-sm focus:outline-none focus:ring-2 focus:ring-amber-400"
			/>
			<div class="flex flex-wrap gap-1.5 mt-2" role="group" aria-label={isBn ? 'দ্রুত কারণ' : 'Quick reasons'}>
				{#each REASONS as r (r.en)}
					<button
						type="button"
						onclick={() => request && (request.reason = isBn ? r.bn : r.en)}
						class="px-2 py-1 rounded-lg border border-slate-200 dark:border-slate-700 text-[10px] font-bold text-slate-600 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-800 cursor-pointer transition-colors"
					>
						{isBn ? r.bn : r.en}
					</button>
				{/each}
			</div>
		</div>
	{/if}
</ConfirmDialog>
