<script lang="ts">
	import { t, formatNumber } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import { Trash2, RefreshCw, AlertTriangle } from 'lucide-svelte';
	import { ruleTypeLabel } from '../helpers';

	let { deleteModalOpen = $bindable(), deleteTarget, deleting, executeDelete } = $props();
</script>

<Dialog.Root bind:open={deleteModalOpen}>
	<Dialog.Content class="sm:max-w-md rounded-2xl p-6 bg-white">
		<Dialog.Header>
			<Dialog.Title class="text-base font-extrabold text-slate-900 flex items-center gap-2">
				<div class="w-8 h-8 rounded-xl bg-rose-50 text-rose-600 flex items-center justify-center">
					<AlertTriangle class="w-4 h-4" />
				</div>
				{t('comm_delete_title')}
			</Dialog.Title>
			<Dialog.Description class="text-xs text-slate-500 mt-1.5">
				{t('comm_delete_confirm')}
			</Dialog.Description>
		</Dialog.Header>

		{#if deleteTarget}
			<div class="p-3 rounded-xl bg-slate-50 border border-slate-200/80 text-xs mt-2">
				<div class="font-bold text-slate-800">{deleteTarget.name}</div>
				<div class="text-slate-500 mt-0.5 font-mono">
					{ruleTypeLabel(deleteTarget.rule_type)} · {formatNumber(deleteTarget.commission_pct)}%
				</div>
			</div>
		{/if}

		<Dialog.Footer class="mt-4 flex items-center justify-end gap-2">
			<Button
				variant="outline"
				class="rounded-xl text-xs cursor-pointer"
				onclick={() => (deleteModalOpen = false)}
				disabled={deleting}
			>
				{t('cancel')}
			</Button>
			<Button
				class="rounded-xl text-xs font-bold bg-rose-600 hover:bg-rose-700 text-white cursor-pointer"
				onclick={executeDelete}
				disabled={deleting}
			>
				{#if deleting}
					<RefreshCw class="w-3.5 h-3.5 mr-1.5 animate-spin" />
				{:else}
					<Trash2 class="w-3.5 h-3.5 mr-1.5" />
				{/if}
				{t('delete')}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
