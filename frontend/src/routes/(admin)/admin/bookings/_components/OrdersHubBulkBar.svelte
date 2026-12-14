<script lang="ts">
	import { CheckCircle2, Loader2, X } from 'lucide-svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import type { OrdersHubController } from '../_lib/orders-hub.svelte';

	interface Props {
		hub: OrdersHubController;
	}

	let { hub }: Props = $props();

	const count = $derived(hub.selectedIds.size);
</script>

{#if count > 0}
	<div
		class="sticky top-16 z-30 flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-primary/30 bg-primary/10 dark:bg-primary/15 px-4 py-2.5 shadow-sm backdrop-blur-md"
		role="region"
		aria-label="Bulk order actions"
	>
		<div class="flex items-center gap-2 text-xs font-bold text-primary">
			<span class="inline-flex size-6 items-center justify-center rounded-full bg-primary text-[11px] font-black text-white">
				{count}
			</span>
			<span>
				{count} store {count === 1 ? 'order' : 'orders'} selected
			</span>
		</div>

		<div class="flex items-center gap-2">
			<Button
				type="button"
				size="sm"
				disabled={hub.bulkProcessing}
				onclick={() => hub.bulkConfirmSelected()}
				class="h-8 rounded-xl bg-primary px-3 text-xs font-bold text-white hover:bg-primary/90 cursor-pointer gap-1.5"
			>
				{#if hub.bulkProcessing}
					<Loader2 class="size-3.5 animate-spin" />
					<span>Confirming...</span>
				{:else}
					<CheckCircle2 class="size-3.5" />
					<span>Confirm Selected</span>
				{/if}
			</Button>

			<Button
				type="button"
				variant="outline"
				size="sm"
				disabled={hub.bulkProcessing}
				onclick={() => hub.clearSelection()}
				class="h-8 rounded-xl border-primary/25 bg-background/80 px-2.5 text-xs font-bold cursor-pointer gap-1"
			>
				<X class="size-3.5" />
				<span>Clear</span>
			</Button>
		</div>
	</div>
{/if}
