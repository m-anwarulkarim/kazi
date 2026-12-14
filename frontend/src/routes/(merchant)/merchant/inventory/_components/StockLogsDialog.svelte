<script lang="ts">
	import { Badge } from '$lib/components/ui/badge/index.js';
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import { History, Loader2, Clock } from 'lucide-svelte';
	import { i18n, formatNumber, t} from '$lib/i18n/index.svelte.js';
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
		<Dialog.Header class="p-5 pb-3 border-b border-border">
			<Dialog.Title class="text-sm font-black text-foreground flex items-center gap-2">
				<History class="w-4 h-4 text-primary" />
				<span>{t('stock_change_history')}</span>
			</Dialog.Title>
			{#if productName}
				<Dialog.Description class="text-xs font-bold text-primary pt-0.5">
					{productName}
				</Dialog.Description>
			{/if}
		</Dialog.Header>

		<div class="max-h-[55vh] overflow-y-auto divide-y divide-border">
			{#if loading}
				<div class="p-8 flex items-center justify-center gap-2 text-xs text-muted-foreground">
					<Loader2 class="w-4 h-4 animate-spin text-primary" />
					<span>{t('loading')}</span>
				</div>
			{:else if logs.length === 0}
				<div class="p-8 text-center text-xs text-muted-foreground">
					{t('no_stock_changes_recorded_for_this_product_yet')}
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
									<span class="text-[10px] font-mono text-muted-foreground bg-muted px-1.5 py-0.5 rounded">
										#{log.reference_id.slice(0, 8)}
									</span>
								{/if}
							</div>
							{#if log.notes}
								<p class="text-xs text-muted-foreground">{log.notes}</p>
							{/if}
							<p class="text-[10px] text-muted-foreground inline-flex items-center gap-1">
								<Clock class="w-3 h-3" />
								{formatTimestamp(log.created_at)}
							</p>
						</div>
						<span
							class="text-sm font-black shrink-0 {log.change_qty > 0
								? 'text-emerald-600'
								: log.change_qty < 0
									? 'text-rose-600'
									: 'text-muted-foreground'}"
						>
							{log.change_qty > 0 ? '+' : ''}{formatNumber(log.change_qty)}
						</span>
					</div>
				{/each}
			{/if}
		</div>
	</Dialog.Content>
</Dialog.Root>
