<script lang="ts">
	import ConfirmDialog from './ConfirmDialog.svelte';
	import type { ArchiveRequest } from '../_lib/actions.svelte';
	import { i18n, t} from '$lib/i18n/index.svelte.js';

	let isBn = $derived(i18n.isBangla);

	let {
		request = $bindable(),
		submitting = false,
		onconfirm,
		onclose
	}: { request: ArchiveRequest | null; submitting?: boolean; onconfirm: () => void; onclose: () => void } = $props();

	const REASONS = [
		{ en: 'Test order', bn: '' },
		{ en: 'Duplicate entry', bn: '' },
		{ en: 'Error / wrong record', bn: '' },
		{ en: 'Old / no longer relevant', bn: '' }
	];
</script>

<ConfirmDialog
	open={request !== null}
	title={request?.isInProgress ? 'Force Archive Active Record' : t('confirm_archive')}
	tone={request?.isInProgress ? 'danger' : 'warn'}
	confirmLabel={request?.isInProgress ? 'Cancel & Archive' : t('archive')}
	cancelLabel={t('cancel')}
	busy={submitting}
	{onconfirm}
	oncancel={onclose}
>
	{#if request}
		{#if request.isInProgress}
			<div class="rounded-xl border border-rose-200 dark:border-rose-500/30 bg-rose-50 dark:bg-rose-950/40 px-3 py-2.5 text-xs font-semibold text-rose-700 dark:text-rose-300 mb-2">
				This record is currently in progress. Archiving will cancel it, release any assigned rider, and hide it from active dispatch lists.
			</div>
		{/if}
		<p>
			Archive <b class="text-foreground">{request.label}</b>? It will be hidden from the dispatch board. The record and its history are kept safely and can be restored from the Archive page.
		</p>
		<div>
			<label for="archive-reason-input" class="text-[11px] font-bold text-muted-foreground block mb-1">
				{t('reason_for_archiving')}
			</label>
			<input
				id="archive-reason-input"
				data-autofocus
				bind:value={request.reason}
				maxlength="200"
				placeholder={t('eg_test_order_duplicate_entry')}
				class="w-full h-10 px-3 rounded-xl border border-border bg-muted text-foreground text-sm focus:outline-none focus:ring-2 focus:ring-amber-400"
			/>
			<div class="flex flex-wrap gap-1.5 mt-2" role="group" aria-label={t('quick_reasons')}>
				{#each REASONS as r (r.en)}
					<button
						type="button"
						onclick={() => request && (request.reason = isBn && r.bn ? r.bn : r.en)}
						class="px-2 py-1 rounded-lg border border-border text-[10px] font-bold text-muted-foreground hover:bg-accent cursor-pointer transition-colors"
					>
						{isBn && r.bn ? r.bn : r.en}
					</button>
				{/each}
			</div>
		</div>
	{/if}
</ConfirmDialog>
