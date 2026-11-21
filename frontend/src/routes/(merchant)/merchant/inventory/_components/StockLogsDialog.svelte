<script lang="ts">
	import { Badge } from '$lib/components/ui/badge/index.js';
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import { History, Loader2, Clock } from 'lucide-svelte';
	import { i18n, formatNumber } from '$lib/i18n/index.svelte.js';
	import { tr } from '../../_lib/format';
	import { reasonBadgeClass, reasonLabel, type StockLog } from '../shared';

	let {
		open,
		productName,
		logs,
		loading,
		onclose
	}: {
		open: boolean;
		productName: string;
		logs: StockLog[];
		loading: boolean;
		onclose: () => void;
	} = $props();

	function formatTimestamp(iso: string): string {
		const d = new Date(iso);
		if (Number.isNaN(d.getTime())) return iso;
		return d.toLocaleString(i18n.isBangla ? 'bn-BD' : 'en-US', {
			day: 'numeric',
			month: 'short',
			hour: '2-digit',
			minute: '2-digit'
		});
	}
</script>

<Dialog.Root {open} onOpenChange={(o) => !o && onclose()}>
	<Dialog.Content class="sm:max-w-lg rounded-2xl p-0 overflow-hidden">
		<Dialog.Header class="p-5 pb-3 border-b border-slate-100">
			<Dialog.Title class="text-sm font-black text-slate-900 flex items-center gap-2">
				<History class="w-4 h-4 text-[#5B4DFF]" />
				<span>{tr('Stock change history', 'স্টক পরিবর্তনের ইতিহাস')}</span>
			</Dialog.Title>
			{#if productName}
				<Dialog.Description class="text-xs font-bold text-[#5B4DFF] pt-0.5">
					{productName}
				</Dialog.Description>
			{/if}
		</Dialog.Header>

		<div class="max-h-[55vh] overflow-y-auto divide-y divide-slate-100">
			{#if loading}
				<div class="p-8 flex items-center justify-center gap-2 text-xs text-slate-500">
					<Loader2 class="w-4 h-4 animate-spin text-[#5B4DFF]" />
					<span>{tr('Loading...', 'লোড হচ্ছে...')}</span>
				</div>
			{:else if logs.length === 0}
				<div class="p-8 text-center text-xs text-slate-400">
					{tr('No stock changes recorded for this product yet', 'এই প্রোডাক্টের এখনো কোনো স্টক লগ নেই')}
				</div>
			{:else}
				{#each logs as log (log.id)}
					<div class="p-4 flex items-start justify-between gap-3">
						<div class="space-y-1 min-w-0">
							<div class="flex items-center flex-wrap gap-1.5">
								<Badge class="border text-[10px] font-bold {reasonBadgeClass(log.reason)}">
									{reasonLabel(log.reason)}
								</Badge>
								{#if log.reference_id}
									<span class="text-[10px] font-mono text-slate-500 bg-slate-100 px-1.5 py-0.5 rounded">
										#{log.reference_id.slice(0, 8)}
									</span>
								{/if}
							</div>
							{#if log.notes}
								<p class="text-xs text-slate-600">{log.notes}</p>
							{/if}
							<p class="text-[10px] text-slate-400 inline-flex items-center gap-1">
								<Clock class="w-3 h-3" />
								{formatTimestamp(log.created_at)}
							</p>
						</div>
						<span
							class="text-sm font-black shrink-0 {log.change_qty > 0
								? 'text-emerald-600'
								: log.change_qty < 0
									? 'text-rose-600'
									: 'text-slate-500'}"
						>
							{log.change_qty > 0 ? '+' : ''}{formatNumber(log.change_qty)}
						</span>
					</div>
				{/each}
			{/if}
		</div>
	</Dialog.Content>
</Dialog.Root>
